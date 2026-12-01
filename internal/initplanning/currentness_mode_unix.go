//go:build !windows

package initplanning

import "io/fs"

func observedModeDiffersFromManifest(observation PathObservation, manifest ManifestPath) bool {
	return uint32(observation.mode.Perm()) != manifest.Mode
}

// ObservedModeMatches reports whether an observed file mode already satisfies a
// planned or recorded mode. On Linux and macOS the permission bits are
// meaningful, so it is exact equality.
func ObservedModeMatches(observed fs.FileMode, planned fs.FileMode) bool {
	return observed.Perm() == planned.Perm()
}
