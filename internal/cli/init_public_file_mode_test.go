package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Windows has no POSIX permission bits: os.FileInfo reports 0666 for a writable
// file and 0444 for a read-only one, whatever mode it was created with. Comparing
// the full permission set therefore planned every unchanged file as a replace,
// and a second init was never a no-op.
func TestPublicExactFileModeCurrent(t *testing.T) {
	cases := []struct {
		name     string
		goos     string
		existing fs.FileMode
		desired  fs.FileMode
		want     bool
	}{
		{"unix equal", "linux", 0o644, 0o644, true},
		{"unix differs", "linux", 0o666, 0o644, false},
		{"unix private differs", "linux", 0o644, 0o600, false},
		{"darwin equal", "darwin", 0o600, 0o600, true},
		{"windows writable matches writable", "windows", 0o666, 0o644, true},
		{"windows writable matches private", "windows", 0o666, 0o600, true},
		{"windows read-only matches read-only", "windows", 0o444, 0o444, true},
		{"windows read-only is not writable", "windows", 0o444, 0o644, false},
		{"windows writable is not read-only", "windows", 0o666, 0o444, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := publicExactFileModeCurrentFor(tc.goos, tc.existing, tc.desired); got != tc.want {
				t.Fatalf(
					"publicExactFileModeCurrentFor(%s, %#o, %#o) = %v, want %v",
					tc.goos, tc.existing, tc.desired, got, tc.want,
				)
			}
		})
	}
}

// An unchanged file must be preserved on every OS, so that re-running init is
// idempotent.
func TestPlanPublicExactFilePreservesAnUnchangedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "SKILL.md")
	content := []byte("same bytes\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	effect, err := planPublicExactFile(path, content, 0o644)
	if err != nil {
		t.Fatalf("planPublicExactFile: %v", err)
	}
	if effect.kind != publicExactFilePreserve {
		t.Fatalf("effect kind = %q, want %q for an unchanged file", effect.kind, publicExactFilePreserve)
	}
}
