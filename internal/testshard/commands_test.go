package testshard

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/m0n0x41d/haft/internal/racequalification"
)

func discoveryFixture(t *testing.T) racequalification.Discovery {
	t.Helper()

	var wholes []racequalification.PackageID
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		id, err := racequalification.NewPackageID("example.test/" + name)
		if err != nil {
			t.Fatal(err)
		}
		wholes = append(wholes, id)
	}
	splitID, err := racequalification.NewPackageID("example.test/split")
	if err != nil {
		t.Fatal(err)
	}
	var tests []racequalification.TopLevelTestID
	for _, name := range []string{"TestA", "TestB", "TestC", "TestD", "TestE", "TestF"} {
		id, err := racequalification.NewTopLevelTestID(name)
		if err != nil {
			t.Fatal(err)
		}
		tests = append(tests, id)
	}
	return racequalification.Discovery{
		WholePackages: wholes,
		SplitPackages: []racequalification.SplitPackageDiscovery{
			{Package: splitID, TopLevelTests: tests},
		},
	}
}

func allCommands(
	t *testing.T,
	discovery racequalification.Discovery,
	shardCount int,
) []Command {
	t.Helper()

	built, err := racequalification.Build(discovery, shardCount)
	if err != nil {
		t.Fatal(err)
	}
	var commands []Command
	for index := range shardCount {
		shard, err := built.Shard(index)
		if err != nil {
			t.Fatal(err)
		}
		more, err := CommandsForShard(shard, Options{Timeout: 90 * time.Minute, CoverDir: "cov"})
		if err != nil {
			t.Fatal(err)
		}
		commands = append(commands, more...)
	}
	return commands
}

// selected reads what a command would run, from its argv alone: the
// packages it names, and the exact top-level tests of a -run pattern.
func selected(t *testing.T, command Command) (packages []string, tests []string) {
	t.Helper()

	for index := 0; index < len(command.Argv); index++ {
		argument := command.Argv[index]
		switch {
		case argument == "-run" || argument == "-skip":
			index++
			if argument == "-run" {
				pattern := command.Argv[index]
				inner := strings.TrimSuffix(strings.TrimPrefix(pattern, "^(?:"), ")$")
				for _, name := range strings.Split(inner, "|") {
					tests = append(tests, regexp.QuoteMeta(name))
				}
			}
		case strings.HasPrefix(argument, "example.test/"):
			packages = append(packages, argument)
		}
	}
	return packages, tests
}

func TestEveryDiscoveredItemRunsExactlyOnceAcrossAnyShardCount(t *testing.T) {
	t.Parallel()

	discovery := discoveryFixture(t)
	for _, shardCount := range []int{1, 2, 3, 4, 5, 9} {
		seen := map[string]int{}
		for _, command := range allCommands(t, discovery, shardCount) {
			packages, tests := selected(t, command)
			if len(tests) == 0 {
				for _, pkg := range packages {
					seen[pkg]++
				}
				continue
			}
			for _, test := range tests {
				seen[packages[0]+"#"+test]++
			}
		}
		want := 7 + 6
		if len(seen) != want {
			t.Fatalf("shards=%d: %d distinct items, want %d: %v", shardCount, len(seen), want, seen)
		}
		for item, count := range seen {
			if count != 1 {
				t.Fatalf("shards=%d: %s ran %d times, want 1", shardCount, item, count)
			}
		}
	}
}

func TestEveryCommandIsAPlainTestRunWithTheSoleSkipAndNoRace(t *testing.T) {
	t.Parallel()

	for _, command := range allCommands(t, discoveryFixture(t), 3) {
		argv := command.Argv
		if len(argv) < 2 || argv[0] != "go" || argv[1] != "test" {
			t.Fatalf("argv = %v, want go test", argv)
		}
		for _, want := range []string{"-count=1", "-timeout=1h30m0s"} {
			if !slices.Contains(argv, want) {
				t.Fatalf("argv %v lacks %q", argv, want)
			}
		}
		if slices.Contains(argv, "-race") {
			t.Fatalf("argv %v must not use -race", argv)
		}
		skip := slices.Index(argv, "-skip")
		if skip < 0 || argv[skip+1] != racequalification.ConsolidatedP13SkipPattern {
			t.Fatalf("argv %v lacks the sole P13 skip", argv)
		}
	}
}

func TestWholePackagesOfOneShardShareOneCommand(t *testing.T) {
	t.Parallel()

	built, err := racequalification.Build(discoveryFixture(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	shard, err := built.Shard(0)
	if err != nil {
		t.Fatal(err)
	}
	commands, err := CommandsForShard(shard, Options{Timeout: time.Minute, CoverDir: "cov"})
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 2 {
		t.Fatalf("%d commands, want one for 7 whole packages and one for the split package", len(commands))
	}
}

func TestCoverProfilesAreDistinctPerCommandAndOptional(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}
	for _, command := range allCommands(t, discoveryFixture(t), 4) {
		if command.CoverProfile == "" || seen[command.CoverProfile] {
			t.Fatalf("cover profile %q is empty or repeated", command.CoverProfile)
		}
		seen[command.CoverProfile] = true
		if !slices.Contains(command.Argv, "-coverprofile="+command.CoverProfile) {
			t.Fatalf("argv %v does not write %q", command.Argv, command.CoverProfile)
		}
	}

	built, err := racequalification.Build(discoveryFixture(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	shard, _ := built.Shard(0)
	commands, err := CommandsForShard(shard, Options{Timeout: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.CoverProfile != "" || strings.Contains(strings.Join(command.Argv, " "), "-coverprofile") {
			t.Fatalf("command %v writes coverage without a cover directory", command.Argv)
		}
	}
}

func TestAnEmptyShardHasNoCommands(t *testing.T) {
	t.Parallel()

	commands, err := CommandsForShard(racequalification.Shard{Index: 0, Work: []racequalification.WorkItem{}}, Options{Timeout: time.Minute})
	if err != nil || len(commands) != 0 {
		t.Fatalf("commands = %v, err = %v, want none", commands, err)
	}
}

func TestANonPositiveTimeoutIsRefused(t *testing.T) {
	t.Parallel()

	_, err := CommandsForShard(racequalification.Shard{}, Options{})
	if err == nil {
		t.Fatal("zero timeout accepted")
	}
}

func TestPackageParallelismIsPassedToGoTestOnlyWhenSet(t *testing.T) {
	t.Parallel()

	built, err := racequalification.Build(discoveryFixture(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	shard, _ := built.Shard(0)
	for _, parallel := range []int{0, 2} {
		commands, err := CommandsForShard(shard, Options{Timeout: time.Minute, PackageParallelism: parallel})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			has := slices.Contains(command.Argv, "-p=2")
			if has != (parallel == 2) || (parallel == 0 && slices.ContainsFunc(command.Argv, func(a string) bool { return strings.HasPrefix(a, "-p=") })) {
				t.Fatalf("parallel=%d: argv %v", parallel, command.Argv)
			}
		}
	}
	if _, err := CommandsForShard(shard, Options{Timeout: time.Minute, PackageParallelism: -1}); err == nil {
		t.Fatal("negative package parallelism accepted")
	}
}
