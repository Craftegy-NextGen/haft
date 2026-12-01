package streamtruth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// lostTests runs the unix-compare filter: given the (package, test) pairs that
// pass at head and at base, it prints the base tests that no longer pass.
func lostTests(t *testing.T, head []string, base []string) string {
	t.Helper()

	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("awk is unavailable")
	}
	directory := t.TempDir()
	write := func(name string, pairs []string) string {
		path := filepath.Join(directory, name)
		content := strings.Join(pairs, "\n")
		if content != "" {
			content += "\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	script := filepath.Join(truthRepoRoot(t), "scripts", "ci", "lost-tests.awk")
	command := exec.Command("awk", "-F", "\t", "-f", script, write("head", head), write("base", base))
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("awk: %v\n%s", err, output)
	}
	return string(output)
}

func pair(pkg, test string) string { return pkg + "\t" + test }

func TestUnixCompareReportsNothingWhenEveryTestStillPasses(t *testing.T) {
	t.Parallel()

	same := []string{pair("a", "TestOne"), pair("b", "TestTwo")}
	if got := lostTests(t, same, same); got != "" {
		t.Fatalf("lost = %q, want none", got)
	}
	extra := append([]string{pair("c", "TestNew")}, same...)
	if got := lostTests(t, extra, same); got != "" {
		t.Fatalf("a new test was reported lost: %q", got)
	}
}

func TestUnixCompareAcceptsATestThatMovedToAnotherPackage(t *testing.T) {
	t.Parallel()

	base := []string{pair("cmd/race-shard", "TestParse"), pair("cmd/race-shard", "TestKept")}
	head := []string{pair("internal/discovery", "TestParse"), pair("cmd/race-shard", "TestKept")}
	if got := lostTests(t, head, base); got != "" {
		t.Fatalf("a moved test was reported lost: %q", got)
	}
}

func TestUnixCompareStillReportsATestThatIsGone(t *testing.T) {
	t.Parallel()

	base := []string{pair("a", "TestGone"), pair("a", "TestKept")}
	head := []string{pair("a", "TestKept")}
	if got, want := lostTests(t, head, base), pair("a", "TestGone")+"\n"; got != want {
		t.Fatalf("lost = %q, want %q", got, want)
	}
}

func TestUnixCompareLetsOneNewTestAbsorbOnlyOneLostTest(t *testing.T) {
	t.Parallel()

	// TestX passed in two packages at base; only one of them has a successor.
	base := []string{pair("a", "TestX"), pair("b", "TestX")}
	head := []string{pair("c", "TestX")}
	got := lostTests(t, head, base)
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("lost = %q, want exactly one of the two TestX", got)
	}
}

func TestUnixCompareDoesNotLetAnExistingTestStandInForALostOne(t *testing.T) {
	t.Parallel()

	// TestX still passes in b, where it passed before. Its loss in a is real.
	base := []string{pair("a", "TestX"), pair("b", "TestX")}
	head := []string{pair("b", "TestX")}
	if got, want := lostTests(t, head, base), pair("a", "TestX")+"\n"; got != want {
		t.Fatalf("lost = %q, want %q", got, want)
	}
}

func TestUnixCompareListsLostTestsInBaseOrder(t *testing.T) {
	t.Parallel()

	base := []string{pair("a", "TestA"), pair("b", "TestB"), pair("c", "TestC")}
	if got, want := lostTests(t, nil, base), strings.Join(base, "\n")+"\n"; got != want {
		t.Fatalf("lost = %q, want %q", got, want)
	}
}

func TestUnixCompareWorkflowUsesTheFilter(t *testing.T) {
	workflow := readTruthRepoFile(t, ".github/workflows/cross-platform.yml")
	for _, required := range []string{
		"scripts/ci/lost-tests.awk",
		"sparse-checkout: scripts/ci",
	} {
		if !strings.Contains(workflow, required) {
			t.Fatalf("cross-platform.yml omits %q", required)
		}
	}
	if strings.Contains(workflow, `comm -23 "$os-base-pass" "$os-head-pass"`) {
		t.Fatal("unix-compare again compares by package and test name only, so a moved test looks lost")
	}
}

// A stacked pull request has the previous pull request's branch as its base. A branch
// filter on the pull_request trigger would give that PR no checks at all until its base
// is merged into main, so neither workflow may restrict the base branch.
func TestPullRequestChecksRunForAnyBaseBranchSoStackedPullRequestsAreChecked(t *testing.T) {
	for _, file := range []string{".github/workflows/ci.yml", ".github/workflows/cross-platform.yml"} {
		workflow := readTruthRepoFile(t, file)
		start := strings.Index(workflow, "\n  pull_request:")
		if start < 0 {
			t.Fatalf("%s has no pull_request trigger", file)
		}
		end := strings.Index(workflow[start+1:], "\n  push:")
		if end < 0 {
			end = strings.Index(workflow[start+1:], "\n  workflow_dispatch:")
		}
		trigger := workflow[start : start+1+end]
		if !strings.Contains(trigger, "branches: ['**']") {
			t.Fatalf("%s pull_request trigger does not accept every base branch:\n%s", file, trigger)
		}
	}
}
