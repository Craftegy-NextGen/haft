package typeenv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/m0n0x41d/haft/internal/fpf"
)

// Units under testdata/fpf-9d38fbf are exact UTF-8 section bodies from FPF 9d38fbf.
// Pinned 036c056 tests remain in grammar_test.go and compiler_test.go.

func loadEditionUnit(t *testing.T, sourceID string) fpf.SourceUnit {
	t.Helper()
	name := strings.NewReplacer(":", "_", "/", "_").Replace(sourceID) + ".md"
	body, err := os.ReadFile(filepath.Join("testdata", "fpf-9d38fbf", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	parent, _, found := strings.Cut(sourceID, ":")
	if !found {
		t.Fatalf("source ID %q lacks pattern separator", sourceID)
	}
	return fpf.SourceUnit{
		UnitID:          "spec:pattern_section:" + strings.ToLower(strings.ReplaceAll(parent, ".", "-")) + ":" + sourceID,
		SourceID:        sourceID,
		Role:            fpf.SourceUnitRolePatternSection,
		ParentPatternID: parent,
		Body:            string(body),
	}
}

func assertMalformedCode(t *testing.T, outcome GrammarOutcome, code string) {
	t.Helper()
	malformed, ok := outcome.(GrammarMalformed)
	if !ok {
		t.Fatalf("outcome = %T, want GrammarMalformed(%s)", outcome, code)
	}
	for _, diagnostic := range malformed.Diagnostics() {
		if diagnostic.Code() == code {
			return
		}
	}
	t.Fatalf("diagnostics %v do not contain code %s", malformed.Diagnostics(), code)
}

func assertPanics(t *testing.T, label string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s did not panic as required", label)
		}
	}()
	fn()
}

func TestEditionA65RuleSetAcceptsDirectPredicateDefinition(t *testing.T) {
	unit := loadEditionUnit(t, "A.6.5:4.3")
	outcome := ParseStructuralUnit(unit)
	parsed, ok := outcome.(GrammarParsed)
	if !ok {
		t.Fatalf("ParseStructuralUnit(A.6.5:4.3) = %T, want GrammarParsed", outcome)
	}
	labels := map[string]string{}
	for _, declaration := range parsed.Declarations() {
		if rule, ok := declaration.(SlotRuleDeclaration); ok {
			labels[rule.RuleID()] = rule.Label()
		}
	}
	if len(labels) != 7 {
		t.Fatalf("parsed rule count = %d, want 7", len(labels))
	}
	if labels["A6.5-S5"] != "DirectPredicateDefinition" {
		t.Fatalf("A6.5-S5 label = %q, want DirectPredicateDefinition", labels["A6.5-S5"])
	}
}

func TestEditionA65RuleSetStillRejectsUnknownLabel(t *testing.T) {
	const endOfBlock = "A6.5-S7 RepresentationBoundary:\n  a representation or publication form does not become the\n  world-side participant or relation occurrence by form."
	cases := []struct {
		name   string
		before string
		after  string
	}{
		{name: "unknown label", before: "DirectPredicateDefinition", after: "DirectPredicateBogus"},
		{name: "unknown rule id with all seven present", before: endOfBlock, after: endOfBlock + "\n\nA6.5-S8 UnknownBoundary:\n  extra rule body."},
		{name: "duplicate rule id with all seven present", before: endOfBlock, after: endOfBlock + "\n\nA6.5-S1 CompleteSlotSpec:\n  duplicate rule body."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unit := loadEditionUnit(t, "A.6.5:4.3")
			if !strings.Contains(unit.Body, tc.before) {
				t.Fatalf("fixture A.6.5:4.3 lacks %q", tc.before)
			}
			unit.Body = strings.Replace(unit.Body, tc.before, tc.after, 1)
			assertMalformedCode(t, ParseStructuralUnit(unit), "slot_rule_set_mismatch")
		})
	}
}

func TestGrammarSpecsAreWellFormed(t *testing.T) {
	for _, spec := range currentRelationGrammarSpecs() {
		if len(spec.slotEditions) == 0 {
			t.Fatalf("relation spec %s has no slotEditions", spec.signatureSourceID)
		}
		for idx, slots := range spec.slotEditions {
			if len(slots) == 0 {
				t.Fatalf("relation spec %s slotEdition %d is empty", spec.signatureSourceID, idx)
			}
		}
		if len(spec.semanticWitnessEditions) == 0 {
			t.Fatalf("relation spec %s has no semanticWitnessEditions", spec.semanticsSourceID)
		}
		for idx, witnesses := range spec.semanticWitnessEditions {
			if len(witnesses) == 0 {
				t.Fatalf("relation spec %s semanticWitnessEdition %d is empty", spec.semanticsSourceID, idx)
			}
		}
	}
	for _, spec := range currentC3ContractGrammarSpecs() {
		if len(spec.editions) == 0 {
			t.Fatalf("C.3 spec %s has no editions", spec.sourceID)
		}
		for idx, edition := range spec.editions {
			if len(edition.required) == 0 {
				t.Fatalf("C.3 spec %s edition %d has no required cues", spec.sourceID, idx)
			}
			if strings.TrimSpace(edition.designator) == "" {
				t.Fatalf("C.3 spec %s edition %d has empty designator", spec.sourceID, idx)
			}
			if edition.kind.String() == "" {
				t.Fatalf("C.3 spec %s edition %d kind %d has empty name", spec.sourceID, idx, edition.kind)
			}
			if c3ContractStructuralFamily(edition.kind) == 0 {
				t.Fatalf("C.3 spec %s edition %d kind %s has zero structural family", spec.sourceID, idx, edition.kind)
			}
			if _, err := c3SourceContractSymbol(edition.kind); err != nil {
				t.Fatalf("C.3 spec %s edition %d c3SourceContractSymbol(%s): %v", spec.sourceID, idx, edition.kind, err)
			}
		}
	}
}

func TestParseC3ContractEditionsPanicsOnMalformedSpec(t *testing.T) {
	unit := fpf.SourceUnit{UnitID: "fixture:c3"}
	assertPanics(t, "empty editions", func() {
		parseC3ContractEditions(unit, c3ContractGrammarSpec{sourceID: "C.3.X:0"})
	})
	assertPanics(t, "empty required cues", func() {
		parseC3ContractEditions(unit, c3ContractGrammarSpec{
			sourceID: "C.3.X:0",
			editions: []c3ContractEdition{{kind: C3SubkindRelationContract}},
		})
	})
}

func TestParseC3ContractEditionsReportsClosestEditionAndSingleEdition(t *testing.T) {
	spec := c3ContractGrammarSpec{
		owner:    "C.3.1",
		sourceID: "C.3.1:5",
		editions: []c3ContractEdition{
			{
				kind:       C3SubkindOrderContract,
				designator: "First",
				required:   []string{"alpha", "beta"},
			},
			{
				kind:       C3RoleMaskContract,
				designator: "Second",
				required:   []string{"gamma", "delta"},
			},
		},
	}

	single := c3ContractGrammarSpec{
		owner:    "C.3.1",
		sourceID: "C.3.1:5",
		editions: []c3ContractEdition{spec.editions[0]},
	}
	if _, ok := parseC3ContractEditions(fpf.SourceUnit{UnitID: "fixture:single", Body: "alpha beta"}, single).(GrammarParsed); !ok {
		t.Fatal("single-edition spec failed to parse matching unit")
	}

	firstCloser := parseC3ContractEditions(fpf.SourceUnit{UnitID: "fixture:first", Body: "alpha"}, spec).(GrammarMalformed)
	if msg := firstCloser.Diagnostics()[0].Message(); !strings.Contains(msg, "subkind_order") || !strings.Contains(msg, "\"beta\"") {
		t.Fatalf("first-closer diagnostic = %q, want subkind_order / beta", msg)
	}

	tied := parseC3ContractEditions(fpf.SourceUnit{UnitID: "fixture:tied", Body: "alpha gamma"}, spec).(GrammarMalformed)
	if msg := tied.Diagnostics()[0].Message(); !strings.Contains(msg, "subkind_order") || !strings.Contains(msg, "\"beta\"") {
		t.Fatalf("tie-breaker diagnostic = %q, want earlier edition subkind_order / beta", msg)
	}
}

func TestAcceptsSemanticsPanicsOnEmptyWitnessSpec(t *testing.T) {
	assertPanics(t, "empty semanticWitnessEditions", func() {
		currentRelationGrammarSpec{semanticsSourceID: "C.2.1:X"}.acceptsSemantics("body")
	})
	assertPanics(t, "empty witness slice", func() {
		currentRelationGrammarSpec{
			semanticsSourceID:       "C.2.1:X",
			semanticWitnessEditions: [][]string{{}},
		}.acceptsSemantics("body")
	})
}

func TestPinned036c056ExplicitRevisionArtifactDigestUnchanged(t *testing.T) {
	snapshot, err := fpf.LoadPublicationSnapshot(
		filepath.Join("..", "..", "..", "data", "FPF", "Readme.md"),
		filepath.Join("..", "..", "..", "data", "FPF", "FPF-Spec.md"),
		"036c056e98c38522172c6b7b3ad08214281cc4e4",
	)
	if err != nil {
		t.Fatalf("LoadPublicationSnapshot(036c056): %v", err)
	}
	result, err := CompileBaseTypeEnv(snapshot)
	if err != nil {
		t.Fatalf("CompileBaseTypeEnv(036c056): %v", err)
	}
	artifact, exists := result.Artifact()
	if !exists {
		t.Fatalf("CompileBaseTypeEnv(036c056) rejected: %v", result.Diagnostics())
	}
	ref, ok := artifact.TypeEnvRef()
	if !ok {
		t.Fatal("036c056 artifact has no TypeEnvRef")
	}
	const wantRef = "typeenv:sha256:dffe960ad95df0f16c66c4040dfcb3c20ea19dc1aa1a4d506bb1dae77e514565"
	if ref.String() != wantRef || len(artifact.CanonicalBytes()) != 128624 {
		t.Fatalf("036c056 artifact = (%s, %d bytes), want (%s, 128624 bytes)",
			ref.String(), len(artifact.CanonicalBytes()), wantRef)
	}
}
