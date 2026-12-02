package projecttypeenvselectionauthority_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/m0n0x41d/haft/internal/project"
	"github.com/m0n0x41d/haft/internal/project/specflow"
	"github.com/m0n0x41d/haft/internal/projecttypeenvselectionauthority"
)

type pinnedSection struct {
	SectionRef    string `json:"section_ref"`
	SectionDigest string `json:"section_digest"`
	ValidUntil    string `json:"valid_until"`
}

// The policy pins the SS.role.001 and TS.role.001 sections it was approved against. A pin that no
// longer equals the committed section means the approval covers text nobody approved. Nothing
// checked this before, and the TS pin of the first edition matched no committed version.
func TestCurrentRolePolicyPinsEqualTheCommittedSpecSections(t *testing.T) {
	sections := committedSections(t)

	for _, pin := range currentPolicyPins(t) {
		section, found := sections[pin.SectionRef]
		if !found {
			t.Fatalf("pinned section %s is not in the committed specs", pin.SectionRef)
		}
		if want := "sha256:" + specflow.HashSection(section); pin.SectionDigest != want {
			t.Errorf("%s pin = %s, committed section hashes to %s", pin.SectionRef, pin.SectionDigest, want)
		}
		if got := pin.ValidUntil[:len("2006-01-02")]; got != section.ValidUntil {
			t.Errorf("%s pin valid until %s, committed section says %s", pin.SectionRef, got, section.ValidUntil)
		}
	}
}

func currentPolicyPins(t *testing.T) []pinnedSection {
	t.Helper()

	policy, err := projecttypeenvselectionauthority.CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		t.Fatalf("current role policy: %v", err)
	}
	var projection struct {
		SourcePins []pinnedSection `json:"source_pins"`
	}
	if err := json.Unmarshal(policy.CanonicalJSON(), &projection); err != nil {
		t.Fatalf("decode policy source pins: %v", err)
	}
	if len(projection.SourcePins) == 0 {
		t.Fatal("the current role policy pins no source section")
	}
	return projection.SourcePins
}

func committedSections(t *testing.T) map[string]project.SpecSection {
	t.Helper()

	loaded, err := project.LoadSpecSections(repositoryRoot(t))
	if err != nil {
		t.Fatalf("load committed spec sections: %v", err)
	}
	byID := make(map[string]project.SpecSection, len(loaded))
	for _, section := range loaded {
		byID[section.ID] = section
	}
	return byID
}

func repositoryRoot(t *testing.T) string {
	t.Helper()

	directory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			t.Fatal("go.mod not found above the test directory")
		}
		directory = parent
	}
}
