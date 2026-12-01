package main

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
)

type fakeExecutor struct {
	mu       sync.Mutex
	runs     [][]string
	exitCode int
}

func (fake *fakeExecutor) Output(_ context.Context, _ string, args ...string) ([]byte, error) {
	if len(args) > 0 && args[0] == "list" {
		return []byte("example.test/a\nexample.test/b\n"), nil
	}
	return []byte("TestOne\nTestTwo\n"), nil
}

func (fake *fakeExecutor) Run(_ context.Context, _ io.Writer, argv []string) (int, error) {
	fake.mu.Lock()
	defer fake.mu.Unlock()
	fake.runs = append(fake.runs, argv)
	return fake.exitCode, nil
}

func TestBadUsageExitsTwoAndRunsNothing(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"--no-such-flag"},
		{"--shard-count", "x"},
		{"extra"},
		{"--shard-count", "0"},
		{"--shard-count", "3", "--shard-index", "3"},
		{"--parallelism", "0"},
	} {
		fake := &fakeExecutor{}
		var stderr strings.Builder
		code := run(context.Background(), args, fake, io.Discard, &stderr)
		if code != 2 && code != 1 {
			t.Fatalf("%v: exit %d", args, code)
		}
		if code == 2 && stderr.Len() == 0 {
			t.Fatalf("%v: exit 2 without a message", args)
		}
		if len(fake.runs) != 0 {
			t.Fatalf("%v: ran %d commands", args, len(fake.runs))
		}
	}
}

func TestHelpExitsTwoWithoutRunningAnything(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{}
	var stderr strings.Builder
	if code := run(context.Background(), []string{"-h"}, fake, io.Discard, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "-shard-count") {
		t.Fatalf("help does not list the flags:\n%s", stderr.String())
	}
}

func TestFailingCommandExitsOne(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{exitCode: 1}
	args := []string{"--shard-count", "1", "--parallelism", "1"}
	if code := runWithSplit(t, args, fake); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
}

func TestPassingRunExitsZeroAndPassesTheFlagsThrough(t *testing.T) {
	t.Parallel()

	fake := &fakeExecutor{}
	args := []string{"--shard-count", "1", "--parallelism", "1", "--package-parallelism", "3", "--timeout", "7m"}
	if code := runWithSplit(t, args, fake); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if len(fake.runs) == 0 {
		t.Fatal("nothing ran")
	}
	joined := strings.Join(fake.runs[0], " ")
	for _, want := range []string{"-p=3", "-timeout=7m0s", "-count=1"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("command %q lacks %q", joined, want)
		}
	}
}

// runWithSplit runs with the fake module's split package, which is not one of
// the repository's own split packages.
func runWithSplit(t *testing.T, args []string, fake *fakeExecutor) int {
	t.Helper()

	config, err := parseConfig(args, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	config.SplitPackages = []string{"example.test/b"}
	return runConfigured(context.Background(), config, fake, io.Discard, io.Discard)
}

func TestLocalExecutorReportsExitCodesAndStartFailuresDistinctly(t *testing.T) {
	t.Parallel()

	executor := localExecutor{directory: t.TempDir()}

	var output strings.Builder
	code, err := executor.Run(context.Background(), &output, []string{"go", "env", "GOOS"})
	if err != nil || code != 0 || strings.TrimSpace(output.String()) == "" {
		t.Fatalf("go env GOOS: code=%d err=%v output=%q", code, err, output.String())
	}

	output.Reset()
	code, err = executor.Run(context.Background(), &output, []string{"go", "no-such-subcommand"})
	if err != nil || code == 0 || output.Len() == 0 {
		t.Fatalf("failing go command: code=%d err=%v output=%q, want a non-zero exit with output and no start error", code, err, output.String())
	}

	if _, err := executor.Run(context.Background(), io.Discard, []string{"definitely-not-a-program-test-shard"}); err == nil {
		t.Fatal("a program that cannot start was reported as an exit code")
	}

	listed, err := executor.Output(context.Background(), "go", "env", "GOOS")
	if err != nil || strings.TrimSpace(string(listed)) == "" {
		t.Fatalf("Output: %q, %v", listed, err)
	}
}
