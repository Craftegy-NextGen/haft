package testshard

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeExecutor stands in for the Go toolchain: it lists a fixed module and
// "runs" go test commands by recording them, optionally failing some.
type fakeExecutor struct {
	mu        sync.Mutex
	runs      [][]string
	active    int
	maxActive int
	failOn    string // a substring of the argv that makes a command exit 1
}

func (fake *fakeExecutor) Output(_ context.Context, _ string, args ...string) ([]byte, error) {
	if len(args) > 0 && args[0] == "list" {
		return []byte("example.test/a\nexample.test/b\nexample.test/c\nexample.test/split\nexample.test/app/desktop\n"), nil
	}
	return []byte("TestA\nTestB\nTestC\nTestD\n"), nil
}

func (fake *fakeExecutor) Run(_ context.Context, output io.Writer, argv []string) (int, error) {
	fake.mu.Lock()
	fake.runs = append(fake.runs, argv)
	fake.active++
	fake.maxActive = max(fake.maxActive, fake.active)
	fake.mu.Unlock()
	time.Sleep(20 * time.Millisecond)
	fake.mu.Lock()
	fake.active--
	fake.mu.Unlock()

	joined := strings.Join(argv, " ")
	for _, argument := range argv {
		if path, found := strings.CutPrefix(argument, "-coverprofile="); found {
			profile := "mode: set\n"
			if strings.Contains(joined, "-run") {
				profile += "example.test/split/s.go:1.1,2.2 1 1\n"
			} else {
				profile += "example.test/a/a.go:1.1,2.2 1 1\n"
			}
			if err := os.WriteFile(path, []byte(profile), 0o644); err != nil {
				return 0, err
			}
		}
	}
	if fake.failOn != "" && strings.Contains(joined, fake.failOn) {
		fmt.Fprintln(output, "--- FAIL: TestDeliberate (0.00s)")
		return 1, nil
	}
	fmt.Fprintln(output, "ok  \t"+argv[len(argv)-1])
	return 0, nil
}

func baseConfig(t *testing.T) Config {
	t.Helper()

	return Config{
		ShardCount:    3,
		SplitPackages: []string{"example.test/split"},
		ShardIndex:    -1,
		Parallelism:   2,
		Timeout:       time.Minute,
		ScratchDir:    t.TempDir(),
	}
}

func TestRunExecutesEveryDiscoveredItemOnceAndNeverMoreThanParallelismAtATime(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{}
	if err := Run(context.Background(), fake, baseConfig(t), io.Discard); err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, argv := range fake.runs {
		packages, tests := selected(t, Command{Argv: argv})
		if len(tests) == 0 {
			for _, pkg := range packages {
				seen[pkg]++
			}
			continue
		}
		for _, test := range tests {
			seen[packages[0]+"#"+test]++
		}
	}
	if len(seen) != 3+4 {
		t.Fatalf("%d distinct items %v, want 3 whole packages and 4 split tests", len(seen), seen)
	}
	for item, count := range seen {
		if count != 1 {
			t.Fatalf("%s ran %d times", item, count)
		}
	}
	if fake.maxActive != 2 {
		t.Fatalf("max concurrent commands = %d, want exactly the parallelism 2", fake.maxActive)
	}
}

func TestRunOfOneShardRunsOnlyThatShardsWork(t *testing.T) {
	t.Parallel()

	all := &fakeExecutor{}
	if err := Run(context.Background(), all, baseConfig(t), io.Discard); err != nil {
		t.Fatal(err)
	}
	total := 0
	for index := range 3 {
		fake := &fakeExecutor{}
		config := baseConfig(t)
		config.ShardIndex = index
		if err := Run(context.Background(), fake, config, io.Discard); err != nil {
			t.Fatal(err)
		}
		total += len(fake.runs)
	}
	if total != len(all.runs) {
		t.Fatalf("single shard runs add up to %d commands, all-shards run has %d", total, len(all.runs))
	}
}

func TestRunFailsWhenAnyCommandFailsButStillRunsAndShowsEveryCommand(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{failOn: "-run"}
	var log strings.Builder
	err := Run(context.Background(), fake, baseConfig(t), &log)
	if err == nil {
		t.Fatal("a failing command did not fail the run")
	}
	if !strings.Contains(log.String(), "--- FAIL: TestDeliberate") {
		t.Fatalf("log hides the failing output:\n%s", log.String())
	}
	if !strings.Contains(log.String(), "ok  \texample.test/") {
		t.Fatalf("log hides the passing commands:\n%s", log.String())
	}
}

func TestRunWritesOneMergedCoverageProfile(t *testing.T) {
	t.Parallel()

	config := baseConfig(t)
	config.CoverProfile = filepath.Join(t.TempDir(), "coverage.out")
	if err := Run(context.Background(), &fakeExecutor{}, config, io.Discard); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(config.CoverProfile)
	if err != nil {
		t.Fatal(err)
	}
	want := "mode: set\nexample.test/a/a.go:1.1,2.2 1 1\nexample.test/split/s.go:1.1,2.2 1 1\n"
	if string(content) != want {
		t.Fatalf("coverage =\n%s\nwant\n%s", content, want)
	}
}

func TestRunStillWritesCoverageWhenACommandFails(t *testing.T) {
	t.Parallel()

	config := baseConfig(t)
	config.CoverProfile = filepath.Join(t.TempDir(), "coverage.out")
	err := Run(context.Background(), &fakeExecutor{failOn: "-run"}, config, io.Discard)
	if err == nil {
		t.Fatal("failure was lost")
	}
	if _, statErr := os.Stat(config.CoverProfile); statErr != nil {
		t.Fatalf("no coverage after a test failure: %v", statErr)
	}
}

func TestRunRefusesAnInvalidConfiguration(t *testing.T) {
	t.Parallel()

	for name, edit := range map[string]func(*Config){
		"zero shards":         func(c *Config) { c.ShardCount = 0 },
		"index out of range":  func(c *Config) { c.ShardIndex = 3 },
		"index below all":     func(c *Config) { c.ShardIndex = -2 },
		"no parallelism":      func(c *Config) { c.Parallelism = 0 },
		"no timeout":          func(c *Config) { c.Timeout = 0 },
		"coverage no scratch": func(c *Config) { c.CoverProfile = "x.out"; c.ScratchDir = "" },
	} {
		config := baseConfig(t)
		edit(&config)
		fake := &fakeExecutor{}
		if err := Run(context.Background(), fake, config, io.Discard); err == nil {
			t.Fatalf("%s: accepted", name)
		}
		if len(fake.runs) != 0 {
			t.Fatalf("%s: ran %d commands before refusing", name, len(fake.runs))
		}
	}
}

func TestRunStopsDispatchingWhenTheContextIsCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fake := &fakeExecutor{}
	err := Run(ctx, fake, baseConfig(t), io.Discard)
	if err == nil || len(fake.runs) != 0 {
		t.Fatalf("err = %v, runs = %d, want an error and no commands", err, len(fake.runs))
	}
}

func TestRunCreatesTheScratchDirectoryItWritesProfilesTo(t *testing.T) {
	t.Parallel()

	config := baseConfig(t)
	config.ScratchDir = filepath.Join(t.TempDir(), "does", "not", "exist")
	config.CoverProfile = filepath.Join(t.TempDir(), "coverage.out")
	if err := Run(context.Background(), &fakeExecutor{}, config, io.Discard); err != nil {
		t.Fatal(err)
	}
}

func TestDryRunPrintsEveryCommandAndRunsNone(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{}
	config := baseConfig(t)
	config.DryRun = true
	var log strings.Builder
	if err := Run(context.Background(), fake, config, &log); err != nil {
		t.Fatal(err)
	}
	if len(fake.runs) != 0 {
		t.Fatalf("a dry run executed %d commands", len(fake.runs))
	}
	for _, want := range []string{"shard-0-whole", "go test", "example.test/split"} {
		if !strings.Contains(log.String(), want) {
			t.Fatalf("dry run output lacks %q:\n%s", want, log.String())
		}
	}
}

func TestRunStartsTheLongestSerialChainsFirst(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{}
	config := baseConfig(t)
	config.Parallelism = 1
	if err := Run(context.Background(), fake, config, io.Discard); err != nil {
		t.Fatal(err)
	}
	seenSplit := false
	for _, argv := range fake.runs {
		isSplit := slices.Contains(argv, "-run")
		if seenSplit && !isSplit {
			t.Fatalf("a whole-package command started after a split command: %v", fake.runs)
		}
		seenSplit = seenSplit || isSplit
	}
	if !seenSplit {
		t.Fatal("no split command ran")
	}
}
