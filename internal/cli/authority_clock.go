package cli

import (
	"time"

	"github.com/m0n0x41d/haft/internal/typedmemorystore"
)

// authorityClock is the one clock the init and project-memory flows read when
// they seal a new authority window. It is the system clock. It is a variable
// only so that the cli test binary can run those flows at a point inside the
// role policy's validity window; nothing at runtime assigns it.
var authorityClock = defaultAuthorityClock()

// authorityNow is "now" for the same flows, in UTC. Code that compares a sealed
// authority or review window with the present must read it here, not from
// time.Now, so it agrees with the clock that sealed the window.
func authorityNow() time.Time {
	return authorityClock.Now().UTC()
}

func defaultAuthorityClock() typedmemorystore.Clock {
	return typedmemorystore.SystemClock{}
}
