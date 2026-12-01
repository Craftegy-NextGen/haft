package typeenv

import (
	"slices"
	"strings"
	"testing"
)

type c3EditionCase struct {
	sourceID   string
	kindName   string
	designator string
	// mustHave and mustLack pin the semantic decisions of the second edition: coordinates it now states
	// and coordinates the first edition stated that the new text no longer supports.
	mustHave []string
	mustLack []string
	// redactCues lists cues whose removal or mutation must make the unit malformed.
	redactCues []struct {
		before string
		after  string
	}
}

func c3EditionCases() []c3EditionCase {
	return []c3EditionCase{
		{
			sourceID: "C.3.1:4", kindName: "subkind_relation", designator: "U.SubkindOf",
			mustHave: []string{"narrower_kind", "broader_kind", "participant_occurrence_identity"},
			mustLack: []string{"effective_reference_scheme_edition", "participant_and_reference_scheme_occurrence_identity"},
			redactCues: []struct{ before, after string }{
				{before: "The ordered kind participants determine occurrence identity", after: "REDACTED"},
			},
		},
		{
			sourceID: "C.3.1:5", kindName: "subkind_order", designator: "SubkindOfObtains",
			mustHave: []string{"reflexive", "transitive", "classification_equivalence_for_alignment"},
			mustLack: []string{"antisymmetric"},
			redactCues: []struct{ before, after string }{
				{before: "Keep a preorder over obtaining facts.", after: "REDACTED"},
			},
		},
		{
			sourceID: "C.3.2:5", kindName: "kind_signature", designator: "KindSignature",
			mustHave: []string{"membership_condition", "expression_properties", "optional_extent_rule"},
			mustLack: []string{"formality", "direct_feature_criterion"},
			redactCues: []struct{ before, after string }{
				{before: "an optional `ExtentRule`", after: "REDACTED"},
			},
		},
		{
			sourceID: "C.3.2:6", kindName: "kind_classification_judgement", designator: "J",
			mustHave: []string{"admissibility", "true", "false", "unknown", "guard_disposition_separate"},
			redactCues: []struct{ before, after string }{
				{before: "**Check admissibility.**", after: "REDACTED"},
				{before: "`A(candidate, kind, signatureEdition, slice) ∈ {admissible, not-applicable}`", after: "REDACTED"},
				{before: "`J(candidate, kind, signatureEdition, slice) ∈ {true, false, unknown}`", after: "REDACTED"},
			},
		},
		{
			sourceID: "C.3.2:7", kindName: "kind_extension", designator: "KindExtension",
			mustHave: []string{"true_candidates_only", "named_receiving_use"},
			redactCues: []struct{ before, after string }{
				{before: "Pin the signature edition", after: "REDACTED"},
			},
		},
		{
			sourceID: "C.3.3:5", kindName: "kind_bridge", designator: "KindBridge",
			mustHave: []string{"source_local_kind", "target_local_kind", "distinct_kinds_only", "receiving_candidate_evaluation"},
			mustLack: []string{"fresh_target_judgement"},
			redactCues: []struct{ before, after string }{
				{before: "**Open a bridge only for two distinct kinds.**", after: "REDACTED"},
			},
		},
		{
			sourceID: "C.3.4:5", kindName: "kind_use_adaptation", designator: "KindUseAdaptationDeclaration",
			mustHave: []string{"adaptation_declaration_edition", "additional_candidate_conditions", "adaptation_type", "true_false_unknown"},
			mustLack: []string{"role_mask_edition"},
			redactCues: []struct{ before, after string }{
				{before: "A vocabulary-only declaration adds no predicate and preserves the base judgment.", after: "REDACTED"},
				{before: "∈ {true, false, unknown}`", after: "∈ {allow}`"},
			},
		},
		{
			sourceID: "C.3.A:3", kindName: "kind_guard_separation", designator: "GuardDisposition",
			mustHave: []string{"candidate_admissibility", "action_disposition", "r_only_consequences"},
			mustLack: []string{"evidence_freshness"},
			redactCues: []struct{ before, after string }{
				{before: "**Separate guard disposition.**", after: "REDACTED"},
			},
		},
	}
}

func TestEditionC3ContractsParseWithNewEditionCoordinates(t *testing.T) {
	for _, test := range c3EditionCases() {
		t.Run(test.sourceID, func(t *testing.T) {
			unit := loadEditionUnit(t, test.sourceID)
			outcome := ParseStructuralUnit(unit)
			parsed, ok := outcome.(GrammarParsed)
			if !ok {
				t.Fatalf("ParseStructuralUnit(%s) = %T, want GrammarParsed", test.sourceID, outcome)
			}
			var contract C3ContractDeclaration
			found := false
			for _, declaration := range parsed.Declarations() {
				if candidate, ok := declaration.(C3ContractDeclaration); ok {
					contract, found = candidate, true
				}
			}
			if !found {
				t.Fatalf("%s parsed no C3ContractDeclaration", test.sourceID)
			}
			if contract.Kind().String() != test.kindName || contract.Designator() != test.designator {
				t.Fatalf("%s = %q/%q, want %q/%q", test.sourceID,
					contract.Kind().String(), contract.Designator(), test.kindName, test.designator)
			}
			for _, want := range test.mustHave {
				if !slices.Contains(contract.Coordinates(), want) {
					t.Errorf("%s coordinates %v lack %q", test.sourceID, contract.Coordinates(), want)
				}
			}
			for _, unwanted := range test.mustLack {
				if slices.Contains(contract.Coordinates(), unwanted) {
					t.Errorf("%s coordinates %v still carry %q", test.sourceID, contract.Coordinates(), unwanted)
				}
			}
		})
	}
}

func TestEditionC3ContractsRejectMissingCue(t *testing.T) {
	for _, test := range c3EditionCases() {
		for _, redact := range test.redactCues {
			t.Run(test.sourceID+"/"+redact.before, func(t *testing.T) {
				unit := loadEditionUnit(t, test.sourceID)
				if !strings.Contains(unit.Body, redact.before) {
					t.Fatalf("fixture %s does not contain %q", test.sourceID, redact.before)
				}
				unit.Body = strings.Replace(unit.Body, redact.before, redact.after, 1)
				assertMalformedCode(t, ParseStructuralUnit(unit), "current_c3_contract_malformed")
			})
		}
	}
}

func TestEditionC34KindUseAdaptationLinksAsDedicatedShapeSymbol(t *testing.T) {
	pinned := loadPinnedGrammarSnapshot(t)
	oldC34 := resolveGrammarSourceID(t, pinned, "C.3.4:5")
	newC34 := loadEditionUnit(t, "C.3.4:5")
	mutated := mutatePinnedStructuralSource(t, pinned, "C.3.4:5", oldC34.Body, newC34.Body)

	result, err := CompileBaseTypeEnv(mutated)
	if err != nil {
		t.Fatalf("CompileBaseTypeEnv(second-edition C.3.4:5) error = %v", err)
	}
	if result.Rejected() {
		t.Fatalf("CompileBaseTypeEnv(second-edition C.3.4:5) rejected: %v", result.Diagnostics())
	}
	artifact, exists := result.Artifact()
	if !exists {
		t.Fatal("accepted compilation has no artifact")
	}
	symbols := artifactSymbolStrings(artifact)
	const wantSymbol = "shape:FPF.C3.KindUseAdaptationDeclaration"
	assertContainsString(t, symbols, wantSymbol)
	assertNotContainsString(t, symbols, "shape:FPF.C3.RoleMaskDeclaration")

	var found bool
	for _, declaration := range artifact.Declarations() {
		if declaration.Symbol().String() != wantSymbol {
			continue
		}
		found = true
		kindVal, err := declarationTextField(declaration, "contract_kind")
		if err != nil || kindVal != "kind_use_adaptation" {
			t.Fatalf("contract_kind = %q (err=%v), want kind_use_adaptation", kindVal, err)
		}
		designatorVal, err := declarationTextField(declaration, "designator")
		if err != nil || designatorVal != "KindUseAdaptationDeclaration" {
			t.Fatalf("designator = %q (err=%v), want KindUseAdaptationDeclaration", designatorVal, err)
		}
	}
	if !found {
		t.Fatalf("artifact missing declaration %s", wantSymbol)
	}
}
