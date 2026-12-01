package typeenv

import (
	"strings"
	"testing"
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
