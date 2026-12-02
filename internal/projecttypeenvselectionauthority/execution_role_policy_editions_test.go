package projecttypeenvselectionauthority

import (
	"strings"
	"testing"
	"time"

	"github.com/m0n0x41d/haft/internal/authority"
)

func TestExecutionRolePolicyRegistryListsEachEditionOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, record := range executionRolePolicyEditionRecords() {
		if seen[record.edition] {
			t.Fatalf("edition %q is registered twice", record.edition)
		}
		seen[record.edition] = true
	}
	if !seen[executionRolePolicyEditionV1] {
		t.Fatal("v1 left the registry, so its stored records would stop decoding")
	}
	if !seen[currentExecutionRolePolicy] {
		t.Fatalf("current edition %q is not in the registry", currentExecutionRolePolicy)
	}
}

func TestExecutionRolePolicyV2IsTheCurrentEdition(t *testing.T) {
	policy, err := CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		t.Fatalf("CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy: %v", err)
	}
	if got := policy.Edition().String(); got != executionRolePolicyEditionV2 {
		t.Fatalf("current edition = %q, want %q", got, executionRolePolicyEditionV2)
	}
	if policy.Digest() == buildFrozenV1(t).Digest() {
		t.Fatal("v2 reuses the v1 digest, so stored records could not tell the editions apart")
	}
}

func TestExecutionRolePolicyV1CannotAuthorizeANewWrite(t *testing.T) {
	v1 := buildFrozenV1(t)
	validity := v1.SourceValidity()
	window, err := authority.NewTimeWindow(validity.From(), validity.From().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewTimeWindow: %v", err)
	}

	err = v1.VerifyCurrentForNewWrite(window)
	if err == nil || !strings.Contains(err.Error(), "historical") {
		t.Fatalf("v1 authorized a new write, or failed for another reason: %v", err)
	}
}

func TestExecutionRolePolicyCurrentEditionAcceptsAWindowInsideItsValidity(t *testing.T) {
	policy, err := CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		t.Fatalf("CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy: %v", err)
	}
	validity := policy.SourceValidity()
	window, err := authority.NewTimeWindow(validity.From(), validity.From().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewTimeWindow: %v", err)
	}

	if err := policy.VerifyCurrentForNewWrite(window); err != nil {
		t.Fatalf("a window inside the current validity was refused: %v", err)
	}
}
