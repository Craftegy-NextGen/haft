package fpfrefresh

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The check must predict the apply-time rebase proof. A carrier that cannot
// link against the candidate Base TypeEnv (the 9d38fbf shape: U.ClaimGraph has
// no provider) used to pass the check as eligible and fail only after apply had
// already rewritten the source, database and lock.
func TestCompareLocalPracticeCandidateRejectsCarrierThatCannotLinkAgainstCandidateBase(
	t *testing.T,
) {
	t.Parallel()

	database := filepath.Join("..", "cli", "fpf.db")
	index, err := loadAnalysisIndex(database)
	if err != nil {
		t.Fatalf("load current FPF index: %v", err)
	}
	carrier := filepath.Join(
		"..", "..", "data", "haft", "local-practice", "typed-memory", "candidates", "1.6.0.yaml",
	)
	original, err := os.ReadFile(carrier)
	if err != nil {
		t.Fatalf("read production carrier: %v", err)
	}
	ghost := strings.Replace(
		string(original),
		"value_kind: U.ClaimGraph",
		"value_kind: U.GhostGraph",
		1,
	)
	if ghost == string(original) {
		t.Fatal("fixture mutation did not apply")
	}
	path := filepath.Join(t.TempDir(), "ghost.yaml")
	if err := os.WriteFile(path, []byte(ghost), 0o600); err != nil {
		t.Fatalf("write ghost carrier: %v", err)
	}

	_, _, diagnostics, err := compareLocalPracticeCandidate(
		path,
		database,
		database,
		index.meta["fpf_commit"],
		index.meta["spec_document_digest"],
	)
	if err != nil {
		t.Fatalf("compareLocalPracticeCandidate() error = %v", err)
	}
	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics = %d, want 1 rejection for the unlinkable carrier", len(diagnostics))
	}
	diagnostic := diagnostics[0]
	if diagnostic.Code() != DiagnosticCandidateVerificationFailed {
		t.Fatalf("diagnostic code = %s, want %s",
			diagnostic.Code().String(), DiagnosticCandidateVerificationFailed.String())
	}
	if disposition, err := diagnostic.Code().disposition(); err != nil || disposition != dispositionReject {
		t.Fatalf("diagnostic disposition = %v (%v), want reject", disposition, err)
	}
	if !strings.Contains(diagnostic.Message(), "U.GhostGraph") {
		t.Fatalf("diagnostic message %q does not name the missing kind", diagnostic.Message())
	}
}
