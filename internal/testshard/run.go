package testshard

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/m0n0x41d/haft/internal/racequalification"
	"github.com/m0n0x41d/haft/internal/racequalification/discovery"
)

// Executor is everything Run needs from the machine: the Go toolchain for
// discovery, and a way to run one test command.
type Executor interface {
	discovery.Executor

	// Run runs argv, writes its combined output to output, and returns the
	// exit code. A non-nil error means the command could not be run at all.
	Run(ctx context.Context, output io.Writer, argv []string) (int, error)
}

// Config describes one run of the plain test contour.
type Config struct {
	// ShardCount is how many parts the plan has.
	ShardCount int

	// ShardIndex selects one part, or -1 for all parts in this process.
	ShardIndex int

	// SplitPackages are the packages partitioned by top-level test.
	SplitPackages []string

	// Parallelism is how many commands run at the same time.
	Parallelism int

	// PackageParallelism is `go test -p` for each command; zero is the default.
	PackageParallelism int

	// Timeout is the per-command `go test -timeout`.
	Timeout time.Duration

	// CoverProfile is where the merged coverage profile is written; empty
	// collects no coverage.
	CoverProfile string

	// ScratchDir holds the per-command coverage profiles. Required with
	// CoverProfile.
	ScratchDir string

	// DryRun prints the commands that would run and runs none.
	DryRun bool
}

func (config Config) validate() error {
	switch {
	case config.ShardCount <= 0:
		return fmt.Errorf("shard count must be positive")
	case config.ShardIndex < -1 || config.ShardIndex >= config.ShardCount:
		return fmt.Errorf("shard index must be -1 or inside [0,%d)", config.ShardCount)
	case config.Parallelism <= 0:
		return fmt.Errorf("parallelism must be positive")
	case config.Timeout <= 0:
		return fmt.Errorf("timeout must be positive")
	case config.CoverProfile != "" && config.ScratchDir == "":
		return fmt.Errorf("a scratch directory is required to collect coverage")
	}
	return nil
}

// result is the outcome of one command.
type result struct {
	command  Command
	exitCode int
	err      error
	duration time.Duration
	ran      bool
}

func (outcome result) failed() bool {
	return !outcome.ran || outcome.err != nil || outcome.exitCode != 0
}

// Run discovers the work, partitions it with racequalification.Build, and runs
// the selected shards' commands, Parallelism at a time. Every command runs to
// the end and prints its whole output, so a failure never hides another one.
// With CoverProfile set it writes the merged profile even when tests fail.
func Run(
	ctx context.Context,
	executor Executor,
	config Config,
	log io.Writer,
) error {
	if err := config.validate(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	commands, err := plannedCommands(ctx, executor, config)
	if err != nil {
		return err
	}
	if config.DryRun {
		printPlan(log, commands)
		return nil
	}
	if config.CoverProfile != "" {
		if err := os.MkdirAll(config.ScratchDir, 0o755); err != nil {
			return fmt.Errorf("create scratch directory: %w", err)
		}
	}

	results := runAll(ctx, executor, commands, config.Parallelism, log)
	writeSummary(log, results)

	var coverageErr error
	if config.CoverProfile != "" {
		coverageErr = writeMergedCoverage(config.CoverProfile, results)
	}
	if failure := failureOf(results); failure != nil {
		return failure
	}
	return coverageErr
}

func plannedCommands(
	ctx context.Context,
	executor Executor,
	config Config,
) ([]Command, error) {
	found, err := discovery.Discover(ctx, executor, "./...", config.SplitPackages, false)
	if err != nil {
		return nil, err
	}
	built, err := racequalification.Build(found, config.ShardCount)
	if err != nil {
		return nil, fmt.Errorf("build test plan: %w", err)
	}

	options := Options{
		Timeout:            config.Timeout,
		PackageParallelism: config.PackageParallelism,
	}
	if config.CoverProfile != "" {
		options.CoverDir = config.ScratchDir
	}
	var commands []Command
	for index := range config.ShardCount {
		if config.ShardIndex != -1 && config.ShardIndex != index {
			continue
		}
		shard, err := built.Shard(index)
		if err != nil {
			return nil, err
		}
		more, err := CommandsForShard(shard, options)
		if err != nil {
			return nil, err
		}
		commands = append(commands, more...)
	}
	// Longest chains first. A command runs its packages one after another when
	// PackageParallelism is 1, so a shard's whole-package command (dozens of
	// packages) is a longer chain than one split package's tests. Starting the
	// long chains first keeps the tail short; the split commands then fill the
	// workers that free up.
	slices.SortStableFunc(commands, func(left, right Command) int {
		return boolRank(left.Split) - boolRank(right.Split)
	})
	return commands, nil
}

func boolRank(value bool) int {
	if value {
		return 1
	}
	return 0
}

func runAll(
	ctx context.Context,
	executor Executor,
	commands []Command,
	parallelism int,
	log io.Writer,
) []result {
	results := make([]result, len(commands))
	for index, command := range commands {
		results[index].command = command
	}
	var logMutex sync.Mutex
	jobs := make(chan int)
	var workers sync.WaitGroup
	for range min(parallelism, max(len(commands), 1)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for index := range jobs {
				results[index] = runOne(ctx, executor, commands[index], log, &logMutex)
			}
		}()
	}
	for index := range commands {
		if ctx.Err() != nil {
			break
		}
		jobs <- index
	}
	close(jobs)
	workers.Wait()
	return results
}

func runOne(
	ctx context.Context,
	executor Executor,
	command Command,
	log io.Writer,
	logMutex *sync.Mutex,
) result {
	logMutex.Lock()
	_, _ = fmt.Fprintf(log, "start %s: %s\n", command.Label, strings.Join(command.Argv[1:], " "))
	logMutex.Unlock()

	var output bytes.Buffer
	started := time.Now()
	exitCode, err := executor.Run(ctx, &output, command.Argv)
	outcome := result{
		command:  command,
		exitCode: exitCode,
		err:      err,
		duration: time.Since(started),
		ran:      true,
	}

	logMutex.Lock()
	defer logMutex.Unlock()
	_, _ = fmt.Fprintf(log, "=== %s exit=%d in %s ===\n", command.Label, exitCode, outcome.duration.Round(time.Second))
	_, _ = log.Write(output.Bytes())
	if err != nil {
		_, _ = fmt.Fprintf(log, "%s could not run: %v\n", command.Label, err)
	}
	return outcome
}

func writeSummary(log io.Writer, results []result) {
	_, _ = fmt.Fprintln(log, "--- test shard summary ---")
	for _, outcome := range results {
		status := "ok"
		switch {
		case !outcome.ran:
			status = "NOT RUN"
		case outcome.failed():
			status = "FAILED"
		}
		_, _ = fmt.Fprintf(log, "%-8s %-22s %s\n", status, outcome.command.Label, outcome.duration.Round(time.Second))
	}
}

func failureOf(results []result) error {
	var failed []string
	for _, outcome := range results {
		if outcome.failed() {
			failed = append(failed, outcome.command.Label)
		}
	}
	if len(failed) == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d test commands failed or did not run: %s", len(failed), len(results), strings.Join(failed, ", "))
}

func writeMergedCoverage(path string, results []result) error {
	var profiles []string
	for _, outcome := range results {
		content, err := os.ReadFile(outcome.command.CoverProfile)
		if err != nil {
			continue // a command that did not get far enough to write one
		}
		profiles = append(profiles, string(content))
	}
	if len(profiles) == 0 {
		return fmt.Errorf("no command wrote a coverage profile")
	}
	merged, err := MergeProfiles(profiles)
	if err != nil {
		return fmt.Errorf("merge coverage: %w", err)
	}
	return os.WriteFile(path, []byte(merged), 0o644)
}

func printPlan(log io.Writer, commands []Command) {
	for _, command := range commands {
		_, _ = fmt.Fprintf(log, "%s: %s\n", command.Label, strings.Join(command.Argv, " "))
	}
}
