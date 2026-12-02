package discovery

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
)

const currentCLIPackage = "github.com/m0n0x41d/haft/internal/cli"

func TestParseTopLevelTestsRejectsSubtestIdentity(t *testing.T) {
	t.Parallel()

	_, err := parseTopLevelTests(
		[]byte("TestParent/child\n"),
		currentCLIPackage,
	)
	if err == nil || !strings.Contains(err.Error(), "subtests remain") {
		t.Fatalf("error = %v, want subtest rejection", err)
	}
}

func TestParseTopLevelTestsIncludesFuzzTargets(t *testing.T) {
	t.Parallel()

	tests, err := parseTopLevelTests(
		[]byte("TestParent\nExample_partition\nFuzzRoundTrip\n"),
		currentCLIPackage,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := tests[len(tests)-1].String(); got != "FuzzRoundTrip" {
		t.Fatalf("last discovered target = %q, want FuzzRoundTrip", got)
	}
}

func TestDesktopExclusionUsesAnExactPathSegment(t *testing.T) {
	t.Parallel()

	for _, packagePath := range []string{
		"github.com/m0n0x41d/haft/desktop",
		"github.com/m0n0x41d/haft/desktop/backend",
	} {
		if !IsDesktopPackage(packagePath) {
			t.Fatalf("%q was not excluded", packagePath)
		}
	}
	for _, packagePath := range []string{
		"github.com/m0n0x41d/haft/desktopish",
		"github.com/m0n0x41d/haft/internal/desktop_adapter",
	} {
		if IsDesktopPackage(packagePath) {
			t.Fatalf("%q was excluded without a desktop path segment", packagePath)
		}
	}
}

func TestCanonicalSplitPackageSetRejectsMissingOrderAndDuplicates(t *testing.T) {
	t.Parallel()

	for _, packagePaths := range [][]string{
		nil,
		{"example.test/zeta", "example.test/alpha"},
		{"example.test/same", "example.test/same"},
	} {
		if _, err := canonicalSplitPackageSet(packagePaths); err == nil {
			t.Fatalf("canonicalSplitPackageSet(%#v) error = nil", packagePaths)
		}
	}
}

type recordingExecutor struct {
	mu    sync.Mutex
	calls [][]string
}

func (executor *recordingExecutor) Output(
	_ context.Context,
	name string,
	args ...string,
) ([]byte, error) {
	executor.mu.Lock()
	executor.calls = append(
		executor.calls,
		append([]string{name}, args...),
	)
	executor.mu.Unlock()
	if len(args) > 0 && args[0] == "list" {
		return []byte(
			"example.test/whole\n" +
				"example.test/split\n" +
				"example.test/app/desktop\n",
		), nil
	}
	return []byte("TestOne\nTestTwo\nBenchmarkIgnored\n"), nil
}

func TestDiscoverAsksTheToolchainForRaceOnlyWhenTheContourIsRace(t *testing.T) {
	t.Parallel()

	for _, race := range []bool{true, false} {
		executor := &recordingExecutor{}
		found, err := Discover(
			context.Background(),
			executor,
			"./...",
			[]string{"example.test/split"},
			race,
		)
		if err != nil {
			t.Fatal(err)
		}
		if len(executor.calls) != 2 {
			t.Fatalf("race=%v: %d toolchain calls, want 2", race, len(executor.calls))
		}
		for _, call := range executor.calls {
			if got := slices.Contains(call, "-race"); got != race {
				t.Fatalf("race=%v: call %v has -race = %v", race, call, got)
			}
		}
		if len(found.WholePackages) != 1 ||
			found.WholePackages[0].String() != "example.test/whole" {
			t.Fatalf("race=%v: whole packages = %v, want [example.test/whole]", race, found.WholePackages)
		}
		if len(found.SplitPackages) != 1 ||
			len(found.SplitPackages[0].TopLevelTests) != 2 {
			t.Fatalf("race=%v: split packages = %v, want one with TestOne and TestTwo", race, found.SplitPackages)
		}
	}
}
