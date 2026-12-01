// Package discovery finds the Go packages and top-level tests that a
// racequalification plan partitions. It is the one adapter between the Go
// toolchain and racequalification.Discovery, shared by the race and the plain
// test contours so that both partition exactly the same work.
package discovery

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/m0n0x41d/haft/internal/racequalification"
)

// listParallelism bounds concurrent `go test -list` processes.
const listParallelism = 4

// Executor runs a command and returns its standard output. It is the only
// side effect discovery needs.
type Executor interface {
	Output(context.Context, string, ...string) ([]byte, error)
}

// buildFlags returns the go flags that change which files are compiled. The
// race contour must list exactly what the race detector build sees.
func buildFlags(race bool) []string {
	if race {
		return []string{"-race"}
	}
	return nil
}

// Discover lists the packages matching packagePattern, excludes the desktop
// packages, and lists the top-level tests of each split package. With race set
// the toolchain is asked as `go ... -race`, as the race contour needs.
func Discover(
	ctx context.Context,
	executor Executor,
	packagePattern string,
	splitPackagePaths []string,
	race bool,
) (racequalification.Discovery, error) {
	packageOutput, err := executor.Output(
		ctx,
		"go",
		append(append([]string{"list"}, buildFlags(race)...), packagePattern)...,
	)
	if err != nil {
		return racequalification.Discovery{}, fmt.Errorf(
			"discover Go package closure: %w",
			err,
		)
	}
	rawPackages := NonEmptyLines(packageOutput)
	wholePackages := make(
		[]racequalification.PackageID,
		0,
		len(rawPackages),
	)
	requestedSplitPackages, err := canonicalSplitPackageSet(splitPackagePaths)
	if err != nil {
		return racequalification.Discovery{}, err
	}
	discoveredSplitPackages := make(map[string]struct{}, len(requestedSplitPackages))
	for _, rawPackage := range rawPackages {
		if IsDesktopPackage(rawPackage) {
			continue
		}
		if _, split := requestedSplitPackages[rawPackage]; split {
			discoveredSplitPackages[rawPackage] = struct{}{}
			continue
		}
		packageID, err := racequalification.NewPackageID(rawPackage)
		if err != nil {
			return racequalification.Discovery{}, fmt.Errorf(
				"discover package %q: %w",
				rawPackage,
				err,
			)
		}
		wholePackages = append(wholePackages, packageID)
	}
	splitPackages := make(
		[]racequalification.SplitPackageDiscovery,
		0,
		len(requestedSplitPackages),
	)
	for _, splitPackagePath := range splitPackagePaths {
		if _, found := discoveredSplitPackages[splitPackagePath]; !found {
			return racequalification.Discovery{}, fmt.Errorf(
				"split package %q is absent from the Go package closure",
				splitPackagePath,
			)
		}
	}
	testLists, err := discoverSplitPackageTests(
		ctx,
		executor,
		splitPackagePaths,
		race,
	)
	if err != nil {
		return racequalification.Discovery{}, err
	}
	for index, splitPackagePath := range splitPackagePaths {
		splitPackage, err := racequalification.NewPackageID(splitPackagePath)
		if err != nil {
			return racequalification.Discovery{}, err
		}
		splitPackages = append(
			splitPackages,
			racequalification.SplitPackageDiscovery{
				Package:       splitPackage,
				TopLevelTests: testLists[index],
			},
		)
	}
	return racequalification.Discovery{
		WholePackages: wholePackages,
		SplitPackages: splitPackages,
	}, nil
}

type splitPackageTestResult struct {
	index  int
	output []byte
	err    error
}

func discoverSplitPackageTests(
	ctx context.Context,
	executor Executor,
	packagePaths []string,
	race bool,
) ([][]racequalification.TopLevelTestID, error) {
	jobs := make(chan int)
	results := make(chan splitPackageTestResult, len(packagePaths))
	workerCount := min(listParallelism, len(packagePaths))
	var workers sync.WaitGroup
	for range workerCount {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for index := range jobs {
				arguments := append([]string{"test"}, buildFlags(race)...)
				arguments = append(
					arguments,
					"-list",
					"^(Test|Example|Fuzz)",
					packagePaths[index],
				)
				output, err := executor.Output(ctx, "go", arguments...)
				results <- splitPackageTestResult{
					index:  index,
					output: output,
					err:    err,
				}
			}
		}()
	}
	go func() {
		for index := range packagePaths {
			jobs <- index
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()

	rawResults := make([]splitPackageTestResult, len(packagePaths))
	for result := range results {
		rawResults[result.index] = result
	}
	testLists := make(
		[][]racequalification.TopLevelTestID,
		len(packagePaths),
	)
	for index, result := range rawResults {
		packagePath := packagePaths[index]
		if result.err != nil {
			return nil, fmt.Errorf(
				"discover platform-visible tests for %q: %w",
				packagePath,
				result.err,
			)
		}
		testIDs, err := parseTopLevelTests(result.output, packagePath)
		if err != nil {
			return nil, err
		}
		testLists[index] = testIDs
	}
	return testLists, nil
}

func canonicalSplitPackageSet(
	packagePaths []string,
) (map[string]struct{}, error) {
	if len(packagePaths) == 0 {
		return nil, fmt.Errorf("at least one split package is required")
	}
	if !slices.IsSorted(packagePaths) {
		return nil, fmt.Errorf("split packages must be canonically sorted")
	}
	result := make(map[string]struct{}, len(packagePaths))
	for _, packagePath := range packagePaths {
		if _, exists := result[packagePath]; exists {
			return nil, fmt.Errorf("split package %q is repeated", packagePath)
		}
		result[packagePath] = struct{}{}
	}
	return result, nil
}

func NonEmptyLines(output []byte) []string {
	lines := strings.Split(strings.ReplaceAll(string(output), "\r\n", "\n"), "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}

func IsDesktopPackage(packagePath string) bool {
	return strings.HasSuffix(packagePath, "/desktop") ||
		strings.Contains(packagePath, "/desktop/")
}

func parseTopLevelTests(
	output []byte,
	splitPackagePath string,
) ([]racequalification.TopLevelTestID, error) {
	lines := NonEmptyLines(output)
	tests := make([]racequalification.TopLevelTestID, 0, len(lines))
	for _, line := range lines {
		if !strings.HasPrefix(line, "Test") &&
			!strings.HasPrefix(line, "Example") &&
			!strings.HasPrefix(line, "Fuzz") {
			continue
		}
		testID, err := racequalification.NewTopLevelTestID(line)
		if err != nil {
			return nil, fmt.Errorf(
				"discover top-level test %q: %w",
				line,
				err,
			)
		}
		tests = append(tests, testID)
	}
	if len(tests) == 0 {
		return nil, fmt.Errorf(
			"split package %q exposed no top-level Test, Example, or Fuzz target",
			splitPackagePath,
		)
	}
	return tests, nil
}
