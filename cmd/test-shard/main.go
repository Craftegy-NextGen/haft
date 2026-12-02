// Command test-shard runs the repository's plain (non-race) Go tests as
// several `go test` commands at once, using the same partition as the race
// qualification, and writes one merged coverage profile.
//
// It exists because internal/cli is one serial chain of about 25 minutes inside
// a single `go test ./...`; see plans/ci/test-sharding.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"time"

	"github.com/m0n0x41d/haft/internal/racequalification"
	"github.com/m0n0x41d/haft/internal/testshard"
)

// localExecutor runs the real Go toolchain in one directory.
type localExecutor struct {
	directory string
}

func (executor localExecutor) Output(
	ctx context.Context,
	name string,
	args ...string,
) ([]byte, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = executor.directory
	return command.Output()
}

func (executor localExecutor) Run(
	ctx context.Context,
	output io.Writer,
	argv []string,
) (int, error) {
	command := exec.CommandContext(ctx, argv[0], argv[1:]...)
	command.Dir = executor.directory
	command.Stdout = output
	command.Stderr = output
	err := command.Run()
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode(), nil
	}
	return 0, err
}

func main() {
	os.Exit(realMain())
}

// realMain exists so that the deferred signal cleanup runs before the process
// exits with the code it returns.
func realMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	directory, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return run(ctx, os.Args[1:], localExecutor{directory: directory}, os.Stdout, os.Stderr)
}

// run parses args, runs the contour, and returns the process exit code:
// 0 all commands passed, 1 a command failed or could not run, 2 bad usage.
func run(
	ctx context.Context,
	args []string,
	executor testshard.Executor,
	stdout io.Writer,
	stderr io.Writer,
) int {
	config, err := parseConfig(args, stderr)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stderr, err)
		}
		return 2
	}
	return runConfigured(ctx, config, executor, stdout, stderr)
}

func runConfigured(
	ctx context.Context,
	config testshard.Config,
	executor testshard.Executor,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if err := testshard.Run(ctx, executor, config, stdout); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func parseConfig(args []string, output io.Writer) (testshard.Config, error) {
	flags := flag.NewFlagSet("test-shard", flag.ContinueOnError)
	flags.SetOutput(output)
	config := testshard.Config{
		SplitPackages: racequalification.CurrentSplitPackagePaths(),
	}
	flags.IntVar(&config.ShardCount, "shard-count", 4, "number of parts the work is partitioned into")
	flags.IntVar(&config.ShardIndex, "shard-index", -1, "run only this part; -1 runs all parts in this process")
	flags.IntVar(&config.Parallelism, "parallelism", runtime.NumCPU(), "number of go test commands that run at the same time")
	flags.IntVar(&config.PackageParallelism, "package-parallelism", 1, "go test -p for each command; 0 keeps the Go default")
	flags.DurationVar(&config.Timeout, "timeout", 90*time.Minute, "go test -timeout for each command")
	flags.BoolVar(&config.DryRun, "dry-run", false, "print the commands that would run and run none")
	flags.StringVar(&config.CoverProfile, "coverprofile", "", "write the merged coverage profile here; empty collects none")
	flags.StringVar(&config.ScratchDir, "scratch-dir", filepath.Join(os.TempDir(), "test-shard"), "where per-command coverage profiles are written")
	if err := flags.Parse(args); err != nil {
		return testshard.Config{}, err
	}
	if flags.NArg() != 0 {
		return testshard.Config{}, fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	return config, nil
}
