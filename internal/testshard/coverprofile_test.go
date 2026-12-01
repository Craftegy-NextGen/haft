package testshard

import (
	"strings"
	"testing"
)

func lines(values ...string) string { return strings.Join(values, "\n") + "\n" }

func TestMergeUnitesBlocksOfDifferentPackages(t *testing.T) {
	t.Parallel()

	merged, err := MergeProfiles([]string{
		lines("mode: set", "example.test/b/b.go:3.10,5.2 1 1"),
		lines("mode: set", "example.test/a/a.go:7.1,9.2 2 0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := lines("mode: set", "example.test/a/a.go:7.1,9.2 2 0", "example.test/b/b.go:3.10,5.2 1 1")
	if merged != want {
		t.Fatalf("merged =\n%s\nwant\n%s", merged, want)
	}
}

func TestMergeOfSetProfilesCoversABlockCoveredAnywhere(t *testing.T) {
	t.Parallel()

	merged, err := MergeProfiles([]string{
		lines("mode: set", "p/f.go:1.1,2.2 1 0", "p/f.go:3.1,4.2 1 1"),
		lines("mode: set", "p/f.go:1.1,2.2 1 1", "p/f.go:3.1,4.2 1 0"),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := lines("mode: set", "p/f.go:1.1,2.2 1 1", "p/f.go:3.1,4.2 1 1")
	if merged != want {
		t.Fatalf("merged =\n%s\nwant\n%s", merged, want)
	}
}

func TestMergeOfCountProfilesAddsTheCounts(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"count", "atomic"} {
		merged, err := MergeProfiles([]string{
			lines("mode: "+mode, "p/f.go:1.1,2.2 1 3"),
			lines("mode: "+mode, "p/f.go:1.1,2.2 1 4"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if want := lines("mode: "+mode, "p/f.go:1.1,2.2 1 7"); merged != want {
			t.Fatalf("%s: merged = %q, want %q", mode, merged, want)
		}
	}
}

func TestMergeOrdersBlocksByPositionNotByText(t *testing.T) {
	t.Parallel()

	merged, err := MergeProfiles([]string{
		lines("mode: set", "p/f.go:10.1,11.2 1 1", "p/f.go:9.1,9.9 1 1", "p/f.go:9.10,9.20 1 1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := lines("mode: set", "p/f.go:9.1,9.9 1 1", "p/f.go:9.10,9.20 1 1", "p/f.go:10.1,11.2 1 1")
	if merged != want {
		t.Fatalf("merged =\n%s\nwant\n%s", merged, want)
	}
}

func TestMergeRefusesWhatCannotBeMergedFaithfully(t *testing.T) {
	t.Parallel()

	for name, profiles := range map[string][]string{
		"no profiles":       {},
		"mode mismatch":     {lines("mode: set", "p/f.go:1.1,2.2 1 1"), lines("mode: count", "p/f.go:1.1,2.2 1 1")},
		"statement count":   {lines("mode: set", "p/f.go:1.1,2.2 1 1"), lines("mode: set", "p/f.go:1.1,2.2 2 1")},
		"missing header":    {lines("p/f.go:1.1,2.2 1 1")},
		"unknown mode":      {lines("mode: fast", "p/f.go:1.1,2.2 1 1")},
		"malformed block":   {lines("mode: set", "p/f.go:1.1-2.2 1 1")},
		"negative count":    {lines("mode: set", "p/f.go:1.1,2.2 1 -1")},
		"empty input":       {""},
		"trailing garbage":  {lines("mode: set", "p/f.go:1.1,2.2 1 1 extra")},
		"non numeric count": {lines("mode: set", "p/f.go:1.1,2.2 1 x")},
	} {
		if merged, err := MergeProfiles(profiles); err == nil {
			t.Fatalf("%s: accepted, merged = %q", name, merged)
		}
	}
}

func TestMergeOfAHeaderOnlyProfileIsAHeaderOnlyProfile(t *testing.T) {
	t.Parallel()

	merged, err := MergeProfiles([]string{lines("mode: set"), lines("mode: set")})
	if err != nil || merged != lines("mode: set") {
		t.Fatalf("merged = %q, err = %v", merged, err)
	}
}

func TestSplittingAProfileAndMergingItBackIsTheIdentity(t *testing.T) {
	t.Parallel()

	original := lines(
		"mode: set",
		"p/a.go:1.1,2.2 1 1",
		"p/a.go:3.1,4.2 2 0",
		"p/b.go:1.1,2.2 1 1",
		"q/c.go:5.5,6.6 3 1",
	)
	body := strings.Split(strings.TrimSpace(original), "\n")[1:]
	parts := make([]string, 3)
	for index := range parts {
		parts[index] = "mode: set\n"
	}
	for index, line := range body {
		parts[index%3] += line + "\n"
	}
	merged, err := MergeProfiles(parts)
	if err != nil || merged != original {
		t.Fatalf("merged = %q, err = %v, want %q", merged, err, original)
	}
}
