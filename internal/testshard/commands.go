// Package testshard turns one shard of a racequalification plan into the
// `go test` commands of the plain (non-race) test contour. It only decides
// what to run: assigning work is racequalification.Build's job, and running
// the commands belongs to cmd/test-shard.
package testshard

import (
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/m0n0x41d/haft/internal/racequalification"
)

// Options are the settings every command of a run shares.
type Options struct {
	// Timeout is the per-command `go test -timeout`. It must be positive.
	Timeout time.Duration

	// CoverDir is where each command writes its coverage profile. Empty means
	// no coverage is collected.
	CoverDir string

	// PackageParallelism is `go test -p`, how many packages one command runs at
	// once. Zero leaves the Go default. It must not be negative.
	PackageParallelism int
}

// Command is one `go test` invocation.
type Command struct {
	// Label names the command in logs and names its coverage profile.
	Label string

	// Argv is the full command line, starting with "go".
	Argv []string

	// CoverProfile is the file Argv makes `go test` write, or empty.
	CoverProfile string

	// Split reports that the command runs an exact set of top-level tests of
	// one package, which is the long, serial kind of work.
	Split bool
}

// CommandsForShard returns the commands that run exactly the work of shard:
// one command for all its whole packages, and one per split package with an
// exact -run pattern for that package's top-level tests in the shard.
func CommandsForShard(
	shard racequalification.Shard,
	options Options,
) ([]Command, error) {
	if options.Timeout <= 0 {
		return nil, fmt.Errorf("test timeout must be positive")
	}
	if options.PackageParallelism < 0 {
		return nil, fmt.Errorf("package parallelism must not be negative")
	}

	var wholePackages []string
	splitTests := map[string][]racequalification.TopLevelTestID{}
	for _, item := range shard.Work {
		switch item.Kind {
		case racequalification.WholePackageWork:
			wholePackages = append(wholePackages, item.Package.String())
		case racequalification.SplitTopLevelTestWork:
			key := item.Package.String()
			splitTests[key] = append(splitTests[key], item.TopLevelTest)
		default:
			return nil, fmt.Errorf("unknown work kind %q", item.Kind)
		}
	}

	var commands []Command
	if len(wholePackages) > 0 {
		slices.Sort(wholePackages)
		label := fmt.Sprintf("shard-%d-whole", shard.Index)
		commands = append(commands, newCommand(label, options, "", wholePackages))
	}

	splitPackages := make([]string, 0, len(splitTests))
	for packageID := range splitTests {
		splitPackages = append(splitPackages, packageID)
	}
	slices.Sort(splitPackages)
	for index, packageID := range splitPackages {
		pattern, err := racequalification.ExactTopLevelPattern(splitTests[packageID])
		if err != nil {
			return nil, fmt.Errorf("split package %q: %w", packageID, err)
		}
		label := fmt.Sprintf("shard-%d-split-%d", shard.Index, index)
		commands = append(commands, newCommand(label, options, pattern, []string{packageID}))
	}
	return commands, nil
}

func newCommand(
	label string,
	options Options,
	runPattern string,
	packages []string,
) Command {
	argv := []string{
		"go",
		"test",
		"-count=1",
		"-timeout=" + options.Timeout.String(),
		"-skip",
		racequalification.ConsolidatedP13SkipPattern,
	}
	if options.PackageParallelism > 0 {
		argv = append(argv, fmt.Sprintf("-p=%d", options.PackageParallelism))
	}
	profile := ""
	if options.CoverDir != "" {
		profile = filepath.Join(options.CoverDir, label+".out")
		argv = append(argv, "-coverprofile="+profile)
	}
	if runPattern != "" {
		argv = append(argv, "-run", runPattern)
	}
	return Command{
		Label:        label,
		Argv:         append(argv, packages...),
		CoverProfile: profile,
		Split:        runPattern != "",
	}
}
