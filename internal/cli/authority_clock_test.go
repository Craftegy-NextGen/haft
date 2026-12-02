package cli

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/m0n0x41d/haft/internal/authority"
	"github.com/m0n0x41d/haft/internal/projecttypeenvselectionauthority"
	"github.com/m0n0x41d/haft/internal/typedmemorystore"
)

// The role policy approves new writes only inside its source validity, which is
// a calendar window. Reading the wall clock would make these tests depend on
// the date, so the test binary runs the init and project-memory flows at a point
// inside that window, taken from the policy itself, and the clock advances.
func TestMain(m *testing.M) {
	epoch, err := authorityTestEpoch()
	if err != nil {
		panic(err)
	}
	authorityClock = newSteppedClock(epoch)
	os.Exit(m.Run())
}

func authorityTestEpoch() (time.Time, error) {
	policy, err := projecttypeenvselectionauthority.CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		return time.Time{}, err
	}
	return policy.SourceValidity().From().Add(time.Hour + authorityTestEpochFraction), nil
}

// authorityTestEpochFraction keeps every instant the clock returns off a whole second. The schema
// stores times in a canonical shape with a fractional second, and the clock's first reading is the
// epoch itself, so an epoch on a whole second (a policy captured at 08:37:20Z) fails the first flow
// that reads it. 123456 microseconds plus whole milliseconds never lands on a whole second.
const authorityTestEpochFraction = 123456 * time.Microsecond

// steppedClock returns a start time and then one millisecond more at every
// reading, so a reading is always strictly later than the previous one. Some
// flows require that, which rules out a frozen clock.
type steppedClock struct {
	mu   sync.Mutex
	next time.Time
}

func newSteppedClock(start time.Time) *steppedClock {
	return &steppedClock{next: start}
}

func (clock *steppedClock) Now() time.Time {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	now := clock.next
	clock.next = clock.next.Add(time.Millisecond)
	return now
}

func TestDefaultAuthorityClockIsTheSystemClock(t *testing.T) {
	if _, ok := defaultAuthorityClock().(typedmemorystore.SystemClock); !ok {
		t.Fatalf("production default clock = %T, want typedmemorystore.SystemClock", defaultAuthorityClock())
	}
}

func TestSteppedClockStartsWhereTold(t *testing.T) {
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	clock := newSteppedClock(start)
	if first := clock.Now(); !first.Equal(start) {
		t.Fatalf("first reading = %s, want %s", first, start)
	}
}

func TestSteppedClockIsStrictlyIncreasingUnderConcurrentReaders(t *testing.T) {
	clock := newSteppedClock(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	const readers, readings = 8, 200
	seen := make(chan time.Time, readers*readings)
	var wait sync.WaitGroup
	for range readers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for range readings {
				seen <- clock.Now()
			}
		}()
	}
	wait.Wait()
	close(seen)

	unique := make(map[time.Time]struct{}, readers*readings)
	for reading := range seen {
		if _, duplicate := unique[reading]; duplicate {
			t.Fatalf("two readings returned the same instant %s", reading)
		}
		unique[reading] = struct{}{}
	}
	if len(unique) != readers*readings {
		t.Fatalf("distinct readings = %d, want %d", len(unique), readers*readings)
	}
}

// The test epoch plus the Genesis review window, which is the assignment window
// the flows ask the policy to accept, must fit the policy. If a renewal ever
// narrows the validity below that, this fails here and says why.
func TestAuthorityTestEpochLetsTheReviewWindowFitThePolicy(t *testing.T) {
	policy, err := projecttypeenvselectionauthority.CurrentProjectTypeEnvHeadSelectionExecutionRolePolicy()
	if err != nil {
		t.Fatalf("current policy: %v", err)
	}
	epoch, err := authorityTestEpoch()
	if err != nil {
		t.Fatalf("test epoch: %v", err)
	}
	window, err := authority.NewTimeWindow(epoch, epoch.Add(projectTypeEnvGenesisReviewWindow))
	if err != nil {
		t.Fatalf("review window: %v", err)
	}
	if err := policy.VerifyCurrentForNewWrite(window); err != nil {
		t.Fatalf("review window starting at the test epoch is refused: %v", err)
	}
}

func TestAuthorityTestEpochIsNeverOnAWholeSecond(t *testing.T) {
	epoch, err := authorityTestEpoch()
	if err != nil {
		t.Fatalf("test epoch: %v", err)
	}
	clock := newSteppedClock(epoch)
	for reading := 0; reading < 5000; reading++ {
		if now := clock.Now(); now.Nanosecond() == 0 {
			t.Fatalf("reading %d is on a whole second (%s), which the schema's canonical time shape rejects", reading, now)
		}
	}
}
