package fpf

import (
	"strings"
	"testing"
)

// The legacy block is shaped like G.0:Ext.SpecRefSurfaces at ailev/FPF 036c056.
// The current block is shaped like G.12:Ext.SoTAPalette at 9d38fbf, which no
// longer carries a GPatternExtensionId line.

const legacyPatternScopeFixture = `## G.0 - Governance Hub

Text of the pattern.

#### G.0:4.6 - Extensions (pattern-scoped; non-core)

**GPatternExtension: SpecRefSurfaces**

* **PatternScopeId:** ` + "`G.0:Ext.SpecRefSurfaces`" + `
* **GPatternExtensionId:** ` + "`SpecRefSurfaces`" + `
* **GPatternExtensionKind:** ` + "`InteropSpecific`" + `
* **GoverningPatternId:** ` + "`A.19`" + `
`

const currentPatternScopeFixture = `## G.12 - DHC Dashboards

Text of the pattern.

#### G.12:4.9 - Optional Extensions

##### G.12:4.9.1 - ` + "`G.12:Ext.SoTAPalette`" + ` - SoTA palette alignment

* ` + "`PatternScopeId`: `G.12:Ext.SoTAPalette`" + `
* ` + "`GPatternExtensionKind`: `InteropSpecific`" + `
* ` + "`GoverningPatternId`: `G.2`" + `
`

func scopeDeclarationsOf(t *testing.T, markdown string) ([]patternScopeDeclaration, error) {
	t.Helper()
	atlas, err := BuildPatternAtlas([]byte(markdown), "FPF-Spec.md", "fixture")
	if err != nil {
		t.Fatalf("BuildPatternAtlas() error: %v", err)
	}
	return parsePatternScopeDeclarations(splitPatternAtlasLines([]byte(markdown)), atlas)
}

func TestParsePatternScopeDeclarations_AcceptsLegacyAndCurrentBlocks(t *testing.T) {
	tests := []struct {
		name       string
		markdown   string
		wantSource string
		wantParent string
	}{
		{"legacy block with an explicit extension id", legacyPatternScopeFixture, "G.0:Ext.SpecRefSurfaces", "G.0"},
		{"current block derives the extension id from the scope id", currentPatternScopeFixture, "G.12:Ext.SoTAPalette", "G.12"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			declarations, err := scopeDeclarationsOf(t, test.markdown)
			if err != nil {
				t.Fatalf("parsePatternScopeDeclarations() error: %v", err)
			}
			if len(declarations) != 1 {
				t.Fatalf("declarations = %d, want 1", len(declarations))
			}
			if declarations[0].sourceID != test.wantSource || declarations[0].parentPatternID != test.wantParent {
				t.Fatalf("declaration = (%q, %q), want (%q, %q)",
					declarations[0].sourceID, declarations[0].parentPatternID, test.wantSource, test.wantParent)
			}
		})
	}
}

func TestParsePatternScopeDeclarations_RejectsDisagreeingExtensionID(t *testing.T) {
	markdown := strings.Replace(
		legacyPatternScopeFixture,
		"* **GPatternExtensionId:** `SpecRefSurfaces`",
		"* **GPatternExtensionId:** `SomethingElse`",
		1,
	)

	_, err := scopeDeclarationsOf(t, markdown)
	if err == nil || !strings.Contains(err.Error(), "disagrees with GPatternExtensionId") {
		t.Fatalf("parsePatternScopeDeclarations() error = %v, want a disagreement error", err)
	}
}
