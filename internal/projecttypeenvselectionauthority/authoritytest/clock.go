// Package authoritytest holds the one test helper that places an instant inside the window a new
// head-selection assignment must fit. Tests read that window from the current policy instead of
// copying its dates, so renewing the approval does not mean editing every test.
package authoritytest

import (
	"testing"
	"time"

	"github.com/m0n0x41d/haft/internal/projecttypeenvselectionauthority"
)

// legacyOrigin is when the first approval window opened. Test instants were first written as
// offsets from it, so an instant keeps its offset when it moves to the current window.
var legacyOrigin = time.Date(2026, 7, 15, 19, 44, 27, 46111000, time.UTC)

// WindowTime returns legacy shifted from the first approval window into the current one. The
// distance from the window start is unchanged, so the order and spacing of a test's instants stay.
func WindowTime(t testing.TB, legacy time.Time) time.Time {
	t.Helper()

	policy, err := projecttypeenvselectionauthority.CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		t.Fatalf("current head-selection execution RolePolicy: %v", err)
	}
	return policy.SourceValidity().From().Add(legacy.Sub(legacyOrigin))
}
