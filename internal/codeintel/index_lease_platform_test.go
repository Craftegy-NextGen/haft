package codeintel

import (
	"runtime"
	"testing"
)

// requireCodeIndexLeasePlatform skips a test that needs a working rebuild lease
// on a platform that has none. Windows has no lease implementation yet, so the
// coordinator can never take one; see
// https://github.com/Craftegy-NextGen/haft/issues/9. Remove this helper and its
// calls when that issue lands.
func requireCodeIndexLeasePlatform(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("code-index rebuild lease is not implemented on Windows (issue #9)")
	}
}
