package fpf

import "strings"

// sourceLayout is one published carrier grammar of the ailev/FPF sources.
// The adapter accepts every layout listed in sourceLayouts, so a new upstream
// layout or the retirement of an obsolete one is an edit of this table only.
type sourceLayout struct {
	name string
	// standaloneReadmeH1 holds lowercase substrings of the standalone README H1.
	standaloneReadmeH1 []string
	// prefaceH1 holds lowercase prefixes of the specification Preface H1.
	prefaceH1 []string
	// cardCollections holds lowercase headings of a node that directly holds
	// practical-use cards: the H2 root, or an H3 collection inside that root.
	cardCollections []string
}

// sourceLayouts is ordered oldest first. The legacy row exists for the pins
// that predate 2026-08-25 and may be dropped once none is supported.
var sourceLayouts = []sourceLayout{
	{
		name:               "legacy",
		standaloneReadmeH1: []string{"core conceptual specification"},
		prefaceH1:          []string{"preface"},
		cardCollections:    []string{"practical-use cards", "practical use cards"},
	},
	{
		name:               "fpf-library",
		standaloneReadmeH1: []string{"fpf library"},
		prefaceH1:          []string{"first principles framework architectural reference"},
		cardCollections:    []string{"practical entries", "practical-use cards", "practical use cards"},
	},
}

func layoutHeading(node PatternAtlasNode) string {
	return strings.ToLower(cleanMarkdownText(node.Heading))
}

func anyLayoutMatches(pick func(sourceLayout) []string, matches func(candidate string) bool) bool {
	for _, layout := range sourceLayouts {
		for _, candidate := range pick(layout) {
			if matches(candidate) {
				return true
			}
		}
	}
	return false
}

func isStandaloneReadmeRoot(node PatternAtlasNode) bool {
	heading := layoutHeading(node)
	return node.Level == 1 && anyLayoutMatches(
		func(layout sourceLayout) []string { return layout.standaloneReadmeH1 },
		func(candidate string) bool { return strings.Contains(heading, candidate) },
	)
}

func isPrefaceRoot(node PatternAtlasNode) bool {
	heading := layoutHeading(node)
	return node.Level == 1 && anyLayoutMatches(
		func(layout sourceLayout) []string { return layout.prefaceH1 },
		func(candidate string) bool { return strings.HasPrefix(heading, candidate) },
	)
}

func isPracticalUseCollection(node PatternAtlasNode) bool {
	heading := layoutHeading(node)
	return anyLayoutMatches(
		func(layout sourceLayout) []string { return layout.cardCollections },
		func(candidate string) bool { return heading == candidate },
	)
}

func isPracticalUseRoot(node PatternAtlasNode) bool {
	return node.Level == 2 && isPracticalUseCollection(node)
}

// practicalUseCollections maps the node id of the card root, and of every
// collection nested directly inside it, to its heading level. A card is a node
// one level below such a collection that is not itself a collection.
func practicalUseCollections(nodes []PatternAtlasNode, root PatternAtlasNode) map[string]int {
	collections := map[string]int{root.NodeID: root.Level}
	for _, node := range nodes {
		if node.ParentNodeID == root.NodeID && isPracticalUseCollection(node) {
			collections[node.NodeID] = node.Level
		}
	}
	return collections
}

func isPracticalUseCard(node PatternAtlasNode, collections map[string]int) bool {
	level, parentIsCollection := collections[node.ParentNodeID]
	_, isCollection := collections[node.NodeID]
	return parentIsCollection && !isCollection && node.Level == level+1
}

// referenceRowIDPrefix starts the id of a Table of Contents row that points at a
// section of the Architectural Reference. Such a row is not a pattern, so a
// pattern-like token in its title (for example a bare B2) must not name one.
const referenceRowIDPrefix = "FPF.Reference:"

func isReferenceRowCell(cell string) bool {
	return strings.HasPrefix(cell, referenceRowIDPrefix)
}
