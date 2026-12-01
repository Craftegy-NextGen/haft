package cli

import (
	"os"
	"path/filepath"
	"testing"
)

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
