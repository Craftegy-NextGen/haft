//go:build !windows

package initplanning

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"
)

// On Linux and macOS the permission bits are meaningful, so a preserved file
// must keep exactly the planned mode.
func TestCoreFilePreserveRequiresTheExactPlannedMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	content := []byte("same bytes\n")
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(content))

	cases := []struct {
		name     string
		observed uint32
		wantErr  bool
	}{
		{"exactly the planned mode", 0o644, false},
		{"a different mode is a real change", 0o666, true},
		{"a private mode is a real change", 0o600, true},
	}
	for _, tc := range cases {
		_, err := NewCoreFileEffect(CoreFilePreserve, path, content, 0o644, digest, digest, modeOf(tc.observed))
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v, want error = %v", tc.name, err, tc.wantErr)
		}
	}
}
