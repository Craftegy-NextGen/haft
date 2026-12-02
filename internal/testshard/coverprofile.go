package testshard

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// position is where a coverage block lies; it is the block's identity.
type position struct {
	file                                 string
	startLine, startCol, endLine, endCol int
}

type block struct {
	position
	statements int
	count      int
}

func comparePositions(left, right position) int {
	return cmp.Or(
		strings.Compare(left.file, right.file),
		cmp.Compare(left.startLine, right.startLine),
		cmp.Compare(left.startCol, right.startCol),
		cmp.Compare(left.endLine, right.endLine),
		cmp.Compare(left.endCol, right.endCol),
	)
}

// MergeProfiles merges Go coverage profiles that were written by separate
// `go test -coverprofile` runs into the one profile a single run would have
// written. All profiles must use the same mode. A block present in several
// profiles keeps one entry: in set mode it is covered when any profile covers
// it, in count and atomic mode the counts add. The result is ordered by file
// and position, so the same inputs always give the same text.
func MergeProfiles(profiles []string) (string, error) {
	if len(profiles) == 0 {
		return "", fmt.Errorf("no coverage profiles to merge")
	}

	mode := ""
	merged := map[position]block{}
	for index, profile := range profiles {
		profileMode, blocks, err := parseProfile(profile)
		if err != nil {
			return "", fmt.Errorf("coverage profile %d: %w", index, err)
		}
		if mode != "" && profileMode != mode {
			return "", fmt.Errorf(
				"coverage profile %d uses mode %q, earlier profiles use %q",
				index, profileMode, mode,
			)
		}
		mode = profileMode
		if err := mergeBlocks(merged, blocks, mode); err != nil {
			return "", fmt.Errorf("coverage profile %d: %w", index, err)
		}
	}
	return formatProfile(mode, merged), nil
}

func mergeBlocks(into map[position]block, blocks []block, mode string) error {
	for _, next := range blocks {
		current, seen := into[next.position]
		if !seen {
			into[next.position] = next
			continue
		}
		if current.statements != next.statements {
			return fmt.Errorf(
				"block %v has %d and %d statements",
				next.position, current.statements, next.statements,
			)
		}
		if mode == "set" {
			current.count = max(current.count, next.count)
		} else {
			current.count += next.count
		}
		into[next.position] = current
	}
	return nil
}

func formatProfile(mode string, blocks map[position]block) string {
	ordered := make([]block, 0, len(blocks))
	for _, entry := range blocks {
		ordered = append(ordered, entry)
	}
	slices.SortFunc(ordered, func(left, right block) int {
		return comparePositions(left.position, right.position)
	})

	var text strings.Builder
	text.WriteString("mode: " + mode + "\n")
	for _, entry := range ordered {
		fmt.Fprintf(
			&text, "%s:%d.%d,%d.%d %d %d\n",
			entry.file, entry.startLine, entry.startCol,
			entry.endLine, entry.endCol, entry.statements, entry.count,
		)
	}
	return text.String()
}

func parseProfile(profile string) (string, []block, error) {
	rows := strings.Split(strings.TrimRight(profile, "\n"), "\n")
	mode, found := strings.CutPrefix(rows[0], "mode: ")
	if !found || !slices.Contains([]string{"set", "count", "atomic"}, mode) {
		return "", nil, fmt.Errorf("first line %q is not a mode header", rows[0])
	}
	blocks := make([]block, 0, len(rows)-1)
	for _, row := range rows[1:] {
		parsed, err := parseBlock(row)
		if err != nil {
			return "", nil, err
		}
		blocks = append(blocks, parsed)
	}
	return mode, blocks, nil
}

// parseBlock reads `file:startLine.startCol,endLine.endCol statements count`.
func parseBlock(row string) (block, error) {
	malformed := fmt.Errorf("malformed coverage block %q", row)
	file, rest, found := cutLast(row, ":")
	fields := strings.Fields(rest)
	if !found || len(fields) != 3 {
		return block{}, malformed
	}
	numbers, err := parseNumbers(strings.NewReplacer(",", " ", ".", " ").Replace(fields[0]))
	if err != nil || len(numbers) != 4 {
		return block{}, malformed
	}
	statements, errStatements := strconv.Atoi(fields[1])
	count, errCount := strconv.Atoi(fields[2])
	if errStatements != nil || errCount != nil || statements < 0 || count < 0 {
		return block{}, malformed
	}
	return block{
		position: position{
			file: file, startLine: numbers[0], startCol: numbers[1],
			endLine: numbers[2], endCol: numbers[3],
		},
		statements: statements,
		count:      count,
	}, nil
}

func cutLast(value, separator string) (string, string, bool) {
	index := strings.LastIndex(value, separator)
	if index < 0 {
		return "", "", false
	}
	return value[:index], value[index+len(separator):], true
}

func parseNumbers(text string) ([]int, error) {
	fields := strings.Fields(text)
	numbers := make([]int, len(fields))
	for index, field := range fields {
		number, err := strconv.Atoi(field)
		if err != nil {
			return nil, err
		}
		numbers[index] = number
	}
	return numbers, nil
}
