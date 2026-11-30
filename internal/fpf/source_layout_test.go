package fpf

import (
	"reflect"
	"strings"
	"testing"
)

// Headings are copied from ailev/FPF at 036c056 (legacy) and 9d38fbf (current).

func TestSourceLayoutRoots_AcceptLegacyAndCurrentHeadings(t *testing.T) {
	tests := []struct {
		name      string
		predicate func(PatternAtlasNode) bool
		node      PatternAtlasNode
		want      bool
	}{
		{"readme legacy H1", isStandaloneReadmeRoot, PatternAtlasNode{Level: 1, Heading: "First Principles Framework (FPF) - Core Conceptual Specification"}, true},
		{"readme current H1", isStandaloneReadmeRoot, PatternAtlasNode{Level: 1, Heading: "FPF Library"}, true},
		{"readme current heading at H2 is not a root", isStandaloneReadmeRoot, PatternAtlasNode{Level: 2, Heading: "FPF Library"}, false},
		{"readme unrelated H1", isStandaloneReadmeRoot, PatternAtlasNode{Level: 1, Heading: "Citation"}, false},
		{"preface legacy H1", isPrefaceRoot, PatternAtlasNode{Level: 1, Heading: "**Preface** (non-normative)"}, true},
		{"preface current H1", isPrefaceRoot, PatternAtlasNode{Level: 1, Heading: "First Principles Framework Architectural Reference (non-normative)"}, true},
		{"preface unrelated H1", isPrefaceRoot, PatternAtlasNode{Level: 1, Heading: "Part A - Kernel Architecture Cluster"}, false},
		{"preface current heading at H2 is not a root", isPrefaceRoot, PatternAtlasNode{Level: 2, Heading: "First Principles Framework Architectural Reference"}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.predicate(test.node); got != test.want {
				t.Fatalf("predicate(%+v) = %v, want %v", test.node, got, test.want)
			}
		})
	}
}

func TestPracticalUseCardSources_ReadsEveryLayout(t *testing.T) {
	legacy := strings.Join([]string{
		"# First Principles Framework (FPF) Readme",
		"",
		"## Practical-Use Cards",
		"",
		"### ARCHITECTURE - Shape architecture from problem pressure",
		"",
		"- **Situation and question.** The exact system is explicit.",
		"- **Result test.** One card comes back.",
		"",
		"## One-Minute Example",
		"",
	}, "\n")

	current := strings.Join([]string{
		"# First Principles Framework (FPF) Readme",
		"",
		"## Practical entries",
		"",
		"### NAMING — Give one identified thing a usable name",
		"",
		"- **Situation:** A thing needs a name.",
		"- **Question:** What should it be called?",
		"- **First useful result or blocker:** One usable name.",
		"- **Start with:** `A.1`.",
		"- **Stop or return:** Stop when named.",
		"",
		"### Practical-Use Cards",
		"",
		"#### UNFAMILIAR-THEORY - Make an unfamiliar theory usable",
		"",
		"- **Situation:** A theory is new.",
		"- **Question:** How is it used?",
		"- **First useful result or blocker:** One use.",
		"- **Start with:** `A.2`.",
		"- **Stop or return:** Stop when used.",
		"- **Mantra:** Use it first.",
		"",
		"## Decide Whether FPF Fits",
		"",
	}, "\n")

	tests := []struct {
		name         string
		markdown     string
		wantSourceID []string
	}{
		{"legacy H2 with H3 cards", legacy, []string{"ARCHITECTURE"}},
		{"current H2 entries and nested H3 collection with H4 cards", current, []string{"NAMING", "UNFAMILIAR-THEORY"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			document := SourceDocument{Path: "FPF-Spec.md", SourceRevision: "fixture", Markdown: []byte(test.markdown)}
			atlas, err := BuildPatternAtlas(document.Markdown, document.Path, document.SourceRevision)
			if err != nil {
				t.Fatalf("BuildPatternAtlas() error: %v", err)
			}

			sources, err := practicalUseCardSources(document, atlas)
			if err != nil {
				t.Fatalf("practicalUseCardSources() error: %v", err)
			}

			got := make([]string, 0, len(sources))
			for _, source := range sources {
				got = append(got, source.SourceID)
			}
			if !reflect.DeepEqual(got, test.wantSourceID) {
				t.Fatalf("card source ids = %v, want %v", got, test.wantSourceID)
			}
		})
	}
}

func TestPracticalUseCardSources_DocumentWithoutCardRootStillFails(t *testing.T) {
	document := SourceDocument{
		Path:           "FPF-Spec.md",
		SourceRevision: "fixture",
		Markdown:       []byte("# First Principles Framework (FPF) Readme\n\n## One-Minute Example\n\ntext\n"),
	}
	atlas, err := BuildPatternAtlas(document.Markdown, document.Path, document.SourceRevision)
	if err != nil {
		t.Fatalf("BuildPatternAtlas() error: %v", err)
	}

	_, err = practicalUseCardSources(document, atlas)
	if err == nil || !strings.Contains(err.Error(), "Practical-Use Cards") {
		t.Fatalf("practicalUseCardSources() error = %v, want a missing card root error", err)
	}
}

func TestTOCRowPatternID_ReferenceRowsDoNotBorrowAPatternIDFromTheirTitle(t *testing.T) {
	catalog := map[string]SpecCatalogEntry{"B.2": {}}

	tests := []struct {
		name  string
		cells []string
		want  string
	}{
		{
			"architectural reference row with a bare B2 in its title",
			[]string{"FPF.Reference:16.9.7 - 7. Compare A, B, B2, and R across the structures that change the decision", ""},
			"",
		},
		{
			"architectural reference row naming B2 in a deeper title",
			[]string{"FPF.Reference:16.9.7.1 - Signed-delta preparation for B2", ""},
			"",
		},
		{
			"plain pattern row keeps its own id",
			[]string{"B.2", "**Meta-Holon Transition - Whole Reidentification**", "Stable"},
			"B.2",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := tocRowPatternID(test.cells, catalog); got != test.want {
				t.Fatalf("tocRowPatternID(%q) = %q, want %q", test.cells, got, test.want)
			}
		})
	}
}
