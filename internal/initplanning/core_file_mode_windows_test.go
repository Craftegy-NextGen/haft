//go:build windows

package initplanning

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"
)

// Windows reports 0o666 for a writable file and 0o444 for a read-only one, so a
// file published with the planned mode 0o644 is observed as 0o666. Preserving
// it must not be refused because the two mode numbers differ.
func TestCoreFilePreserveAcceptsTheWindowsImageOfThePlannedMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	content := []byte("same bytes\n")
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(content))

	cases := []struct {
		name     string
		observed uint32
		wantErr  bool
	}{
		{"writable file observed as 0666", 0o666, false},
		{"exactly the planned mode", 0o644, false},
		{"read-only file is a real change", 0o444, true},
	}
	for _, tc := range cases {
		_, err := NewCoreFileEffect(CoreFilePreserve, path, content, 0o644, digest, digest, modeOf(tc.observed))
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v, want error = %v", tc.name, err, tc.wantErr)
		}
	}
}
