package projecttypeenvselectionauthority

import (
	"strings"
	"testing"
	"time"

	"github.com/m0n0x41d/haft/internal/authority"
)

// The policy owns the window a new assignment must fit. Callers that need a
// point in time inside it (a test clock, for example) read it from the policy
// instead of copying its dates.
func TestExecutionRolePolicySourceValidityIsTheWindowNewWritesMustFit(t *testing.T) {
	policy, err := CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		t.Fatalf("CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy: %v", err)
	}
	validity := policy.SourceValidity()

	fits := []struct {
		name  string
		from  time.Time
		until time.Time
	}{
		{"the whole validity", validity.From(), validity.Until()},
		{"inside", validity.From().Add(time.Hour), validity.From().Add(25 * time.Hour)},
	}
	for _, tc := range fits {
		window := mustTimeWindow(t, tc.from, tc.until)
		if err := policy.VerifyCurrentForNewWrite(window); err != nil {
			t.Errorf("%s: window inside the validity was refused: %v", tc.name, err)
		}
	}

	refused := []struct {
		name  string
		from  time.Time
		until time.Time
	}{
		{"starts before", validity.From().Add(-time.Second), validity.From().Add(time.Hour)},
		{"ends after", validity.Until().Add(-time.Hour), validity.Until().Add(time.Second)},
	}
	for _, tc := range refused {
		window := mustTimeWindow(t, tc.from, tc.until)
		err := policy.VerifyCurrentForNewWrite(window)
		if err == nil || !strings.Contains(err.Error(), "policy_source_not_current_for_new_write") {
			t.Errorf("%s: window outside the validity was accepted: %v", tc.name, err)
			continue
		}
		// The refusal must tell the operator what is stale and what to do.
		for _, want := range []string{
			validity.From().UTC().Format(time.RFC3339),
			validity.Until().UTC().Format(time.RFC3339),
			"re-approval",
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: refusal %q does not mention %q", tc.name, err.Error(), want)
			}
		}
	}
}

func mustTimeWindow(t *testing.T, from time.Time, until time.Time) authority.TimeWindow {
	t.Helper()
	window, err := authority.NewTimeWindow(from, until)
	if err != nil {
		t.Fatalf("NewTimeWindow(%s, %s): %v", from, until, err)
	}
	return window
}
