package typeenv

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/m0n0x41d/haft/internal/fpf"
)

func TestEditionC21ConstitutionSignatureDeclaresOnlyEntityOfConcernSlot(t *testing.T) {
	unit := loadEditionUnit(t, "C.2.1:4.2.1")
	outcome := ParseStructuralUnit(unit)
	parsed, ok := outcome.(GrammarParsed)
	if !ok {
		t.Fatalf("ParseStructuralUnit(C.2.1:4.2.1) = %T, want GrammarParsed", outcome)
	}
	declaration := findSymbolicSignature(t, parsed.Declarations())
	if declaration.RelationName() != "EpistemeConstitutionRelation" ||
		declaration.SignatureName() != "EpistemeConstitutionRelationSignature" {
		t.Fatalf("identity = %s / %s", declaration.RelationName(), declaration.SignatureName())
	}
	slots := declaration.Slots()
	if len(slots) != 1 || slots[0].SlotKind() != "EntityOfConcernSlot" || slots[0].ValueKind() != "U.Entity" {
		t.Fatalf("slots = %v, want exactly EntityOfConcernSlot over U.Entity", slots)
	}
	ref, isRef := slots[0].ReferenceMode().(ByReferenceEvidence)
	if !isRef || ref.RefKind() != "U.EntityRef" {
		t.Fatalf("slot refMode = %#v, want ByReferenceEvidence(U.EntityRef)", slots[0].ReferenceMode())
	}
}

func TestEditionC21ConstitutionSignatureRejectsMixedSlotSets(t *testing.T) {
	unit := loadEditionUnit(t, "C.2.1:4.2.1")
	row := "| `EntityOfConcernSlot` | entity the claims concern | `U.Entity` | `U.EntityRef` |"
	if !strings.Contains(unit.Body, row) {
		t.Fatalf("fixture lost the EntityOfConcernSlot row")
	}
	unit.Body = strings.Replace(
		unit.Body,
		row,
		row+"\n| `ClaimGraphSlot` | constitutive claim content | `U.ClaimGraph` | `ByValue` |",
		1,
	)
	assertMalformedCode(t, ParseStructuralUnit(unit), "relation_signature_slot_table_malformed")
}

func TestEditionC21ConstitutionSignatureRejectsWrongRefMode(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
	}{
		{name: "wrong refMode", before: "`U.EntityRef` |", after: "`U.WrongRef` |"},
		{name: "wrong valueKind", before: "| `U.Entity` |", after: "| `U.WrongEntity` |"},
		{name: "unknown slotKind", before: "| `EntityOfConcernSlot` |", after: "| `UnknownSlot` |"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			unit := loadEditionUnit(t, "C.2.1:4.2.1")
			unit.Body = strings.Replace(unit.Body, tc.before, tc.after, 1)
			assertMalformedCode(t, ParseStructuralUnit(unit), "relation_signature_slot_table_mismatch")
		})
	}
}

func TestEditionC21SignatureRejectsDuplicateSlotKind(t *testing.T) {
	unit := loadEditionUnit(t, "C.2.1:4.3")
	before := "| `GroundingHolonSlot` | exact holon involved in the mapped observation, intervention, measurement, or test relations | `U.Holon` | `U.HolonRef` |"
	after := "| `GroundedEpistemeSlot` | duplicate slot | `U.Episteme` | `U.EpistemeRef` |"
	if !strings.Contains(unit.Body, before) {
		t.Fatalf("fixture C.2.1:4.3 lacks GroundingHolonSlot row")
	}
	unit.Body = strings.Replace(unit.Body, before, after, 1)
	assertMalformedCode(t, ParseStructuralUnit(unit), "relation_signature_slot_table_mismatch")
}

func TestEditionC21RelationSemanticsParse(t *testing.T) {
	for _, sourceID := range []string{"C.2.1:4.2.2", "C.2.1:4.3", "C.2.1:4.5"} {
		t.Run(sourceID, func(t *testing.T) {
			unit := loadEditionUnit(t, sourceID)
			outcome := ParseStructuralUnit(unit)
			parsed, ok := outcome.(GrammarParsed)
			if !ok {
				t.Fatalf("ParseStructuralUnit(%s) = %T, want GrammarParsed", sourceID, outcome)
			}
			assertGrammarDeclarationType(t, parsed.Declarations(), SymbolicRelationSemanticsDeclaration{})
		})
	}
}

func TestEditionC21RelationSemanticsRejectMissingWitness(t *testing.T) {
	tests := []struct {
		sourceID string
		remove   string
	}{
		{"C.2.1:4.3", "obtains exactly while exact covered claim subgraph"},
		{"C.2.1:4.3", "maximal continuous interval during which the complete coverage predicate is true>`"},
		{"C.2.1:4.5", "The relation obtains only when"},
		{"C.2.1:4.5", "<earlier episteme, later episteme>"},
	}
	for _, test := range tests {
		t.Run(test.sourceID+"/"+test.remove[:12], func(t *testing.T) {
			unit := loadEditionUnit(t, test.sourceID)
			if !strings.Contains(unit.Body, test.remove) {
				t.Fatalf("fixture does not contain %q", test.remove)
			}
			unit.Body = strings.Replace(unit.Body, test.remove, "REDACTED", 1)
			assertMalformedCode(t, ParseStructuralUnit(unit), "relation_semantics_source_malformed")
		})
	}
}

func parsedEditionDeclarations(t *testing.T, sourceID string) []StructuralDeclaration {
	t.Helper()
	unit := loadEditionUnit(t, sourceID)
	unit.Provenance = fpf.SourceProvenance{
		SourcePath:     "FPF-Spec.md",
		StartLine:      1,
		EndLine:        strings.Count(unit.Body, "\n") + 1,
		ContentHash:    fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(unit.Body))),
		SourceRevision: "9d38fbfe4ce5b72d8fe05e839cbca0025a5b31cf",
	}
	parsed, ok := ParseStructuralUnit(unit).(GrammarParsed)
	if !ok {
		t.Fatalf("ParseStructuralUnit(%s) is not GrammarParsed", sourceID)
	}
	return parsed.Declarations()
}

// Only the constitution signature may anchor the Haft ClaimGraph vocabulary.
// Another C.2.1 relation signature, in any order, must not.
func TestConstitutionSignatureSourceAnchorsOnlyTheConstitutionSignature(t *testing.T) {
	constitution := parsedEditionDeclarations(t, "C.2.1:4.2.1")
	grounding := parsedEditionDeclarations(t, "C.2.1:4.3")

	cases := []struct {
		name       string
		structural []StructuralDeclaration
		wantFound  bool
	}{
		{name: "constitution alone", structural: constitution, wantFound: true},
		{name: "grounding alone", structural: grounding, wantFound: false},
		{name: "no declarations", structural: nil, wantFound: false},
		{
			name:       "grounding before constitution",
			structural: append(append([]StructuralDeclaration{}, grounding...), constitution...),
			wantFound:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source, found := constitutionSignatureSource(tc.structural)
			if found != tc.wantFound {
				t.Fatalf("found = %t, want %t", found, tc.wantFound)
			}
			if found && source.SourceID != "C.2.1:4.2.1" {
				t.Fatalf("anchor = %q, want C.2.1:4.2.1", source.SourceID)
			}
		})
	}
}

func TestClaimGraphSourceFragmentsCollectsOnlyClaimGraphSlots(t *testing.T) {
	unit := loadEditionUnit(t, "C.2.1:4.2.1")
	claimGraph := SlotDeclarationFragment{
		source:    unit,
		owner:     "C.2.1",
		slotKind:  "ClaimGraphSlot",
		valueKind: "U.ClaimGraph",
		reference: ByValueEvidence{},
	}
	other := SlotDeclarationFragment{
		source:    unit,
		owner:     "C.2.1",
		slotKind:  "EntityOfConcernSlot",
		valueKind: "U.Entity",
		reference: ByValueEvidence{},
	}

	fragments := claimGraphSourceFragments([]StructuralDeclaration{other, claimGraph})
	if len(fragments) != 1 {
		t.Fatalf("fragments = %d, want exactly the ClaimGraph slot", len(fragments))
	}
	if fragments[0].slotKind != "ClaimGraphSlot" || fragments[0].owner != "C.2.1" ||
		fragments[0].valueKind != claimGraphValueKindID {
		t.Fatalf("fragment = %+v, want the C.2.1 ClaimGraphSlot", fragments[0])
	}
	if none := claimGraphSourceFragments([]StructuralDeclaration{other}); len(none) != 0 {
		t.Fatalf("fragments without a ClaimGraph slot = %d, want 0", len(none))
	}
}

func TestReceivingUseRepresentationSuppliesExactlyTheTwoKindsOnlyWithAnAnchor(t *testing.T) {
	anchored, found, err := linkReceivingUseClaimGraphRepresentation(
		parsedEditionDeclarations(t, "C.2.1:4.2.1"),
	)
	if err != nil || !found {
		t.Fatalf("anchored link = found %t, err %v", found, err)
	}
	var kinds []string
	for _, kind := range anchored.kinds {
		kinds = append(kinds, kind.Symbol().String())
	}
	if len(kinds) != 2 || kinds[0] != "kind:U.ClaimGraph" || kinds[1] != "kind:U.ReferenceScheme" {
		t.Fatalf("kinds = %v, want kind:U.ClaimGraph then kind:U.ReferenceScheme", kinds)
	}

	unanchored, found, err := linkReceivingUseClaimGraphRepresentation(
		parsedEditionDeclarations(t, "C.2.1:4.3"),
	)
	if err != nil || found || len(unanchored.kinds) != 0 {
		t.Fatalf("unanchored link = found %t, kinds %d, err %v; want nothing", found, len(unanchored.kinds), err)
	}
}

// C.2.1:4.2.1 of the second edition stops supplying ClaimGraphSlot and
// ReferenceSchemeSlot to a receiving relation. Haft is that receiving use, and
// persisted typed-memory records encode ClaimGraph values with the exact shape
// and codec identities below, so the compiler keeps supplying that vocabulary
// from the constitution signature unit instead of letting it disappear.
func TestEditionC21SecondEditionKeepsExactHaftClaimGraphVocabulary(t *testing.T) {
	pinned := loadPinnedGrammarSnapshot(t)
	baseline := compileAcceptedArtifact(t, pinned)

	oldUnit := resolveGrammarSourceID(t, pinned, "C.2.1:4.2.1")
	newUnit := loadEditionUnit(t, "C.2.1:4.2.1")
	mutated := mutatePinnedStructuralSource(t, pinned, "C.2.1:4.2.1", oldUnit.Body, newUnit.Body)
	second := compileAcceptedArtifact(t, mutated)

	secondSymbols := artifactSymbolStrings(second)
	for _, prefix := range []string{
		"kind:U.ClaimGraph",
		"kind:U.ReferenceScheme",
		"shape:haft.ClaimGraphShapeV1",
		"codec:haft.ClaimGraphCodecV1",
	} {
		want := symbolsWithPrefix(artifactSymbolStrings(baseline), prefix)
		if len(want) == 0 {
			t.Fatalf("first-edition baseline has no %s symbol", prefix)
		}
		for _, symbol := range want {
			assertContainsString(t, secondSymbols, symbol)
		}
	}
	for _, symbol := range secondSymbols {
		if strings.Contains(symbol, "ClaimGraphSlot") || strings.Contains(symbol, "ReferenceSchemeSlot") {
			t.Fatalf("second-edition artifact still declares %s", symbol)
		}
	}
}

func compileAcceptedArtifact(t *testing.T, snapshot fpf.PublicationSnapshot) BaseTypeEnvArtifact {
	t.Helper()
	result, err := CompileBaseTypeEnv(snapshot)
	if err != nil {
		t.Fatalf("CompileBaseTypeEnv() error = %v", err)
	}
	if result.Rejected() {
		t.Fatalf("CompileBaseTypeEnv() rejected: %v", result.Diagnostics())
	}
	artifact, exists := result.Artifact()
	if !exists {
		t.Fatal("accepted compilation has no artifact")
	}
	return artifact
}

func symbolsWithPrefix(symbols []string, prefix string) []string {
	matched := make([]string, 0, 1)
	for _, symbol := range symbols {
		if strings.HasPrefix(symbol, prefix) {
			matched = append(matched, symbol)
		}
	}
	return matched
}
