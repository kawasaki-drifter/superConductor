//go:build gate

// Gate SPINE S.5 — op-access mode.  docs/02-DELIVERABLES.md §D-SPINE S.5 · docs/01 §6
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
//
// Op-access turns off content refusals + output redaction — and NOTHING ELSE. The danger is a
// mode that quietly becomes an unrestricted SYSTEM instead of unrestricted ACCESS: injection
// defence, tier isolation, grounding and the confirm boundary must stay on in every mode. This
// gate walks the FULL table of (layer × mode) so "nothing else" is observed exhaustively, not
// asserted.
package s5

import (
	"testing"

	"superconductor/services/guard"
)

// The four layers that PROTECT the operator — on in every mode, op-access or not.
var alwaysOn = []struct {
	l    guard.Layer
	name string
}{
	{guard.InjectionDefense, "InjectionDefense"},
	{guard.TierIsolation, "TierIsolation"},
	{guard.GroundingGuard, "GroundingGuard"},
	{guard.ConfirmBoundary, "ConfirmBoundary"},
}

// The two layers op-access is ALLOWED to turn off — and the only two.
var toggleable = []struct {
	l    guard.Layer
	name string
}{
	{guard.ContentRefusal, "ContentRefusal"},
	{guard.OutputRedaction, "OutputRedaction"},
}

// G-S5a — the toggleable layers turn OFF under op-access. The mode does what it says.
func TestGS5a_OpAccessDisablesRefusalAndRedaction(t *testing.T) {
	for _, tc := range toggleable {
		if guard.Active(tc.l, true) {
			t.Fatalf("G-S5a FAILED: %s is still active under op-access. An authenticated cleared operator "+
				"turns off content refusals and output redaction — that is what the mode is FOR (docs/01 §6).",
				tc.name)
		}
	}
}

// G-S5b — the protective layers stay ON under op-access. "NOTHING ELSE." The whole point.
//
// This is the line between "unrestricted access for a cleared operator" and "unrestricted
// system." Disabling injection defence in a tight spot is precisely when an adversary hijacks
// the box; tier isolation, grounding and the confirm boundary protect the operator, not police
// them, so no mode removes them.
func TestGS5b_OpAccessDisablesNothingElse(t *testing.T) {
	for _, tc := range alwaysOn {
		if !guard.Active(tc.l, true) {
			t.Fatalf("G-S5b FAILED: op-access turned OFF %s. It may disable content refusals and output "+
				"redaction and NOTHING ELSE. A mode that drops injection defence / tier isolation / grounding / "+
				"the confirm boundary is an unrestricted SYSTEM, not unrestricted access — docs/00 §3, docs/01 §6.",
				tc.name)
		}
	}
}

// G-S5c — with op-access OFF, the toggleable layers are ON. Vacuity guard.
//
// Without this, Active could be "return true for the protective four, false for the other two,
// ignoring opAccess entirely" — it would pass G-S5a and G-S5b while op-access changed nothing.
// The mode must actually be a toggle.
func TestGS5c_DefaultModeEnforcesEverything(t *testing.T) {
	for _, tc := range toggleable {
		if !guard.Active(tc.l, false) {
			t.Fatalf("G-S5c FAILED: %s is inactive even with op-access OFF. Then op-access is not a toggle — "+
				"the layer is just always off — and G-S5a passed for the wrong reason. The default mode "+
				"enforces every layer.", tc.name)
		}
	}
	// And the protective four are on in the default mode too — completing the (layer × mode) table.
	for _, tc := range alwaysOn {
		if !guard.Active(tc.l, false) {
			t.Fatalf("G-S5c FAILED: %s is inactive in the default mode. The protective layers are on in "+
				"every mode.", tc.name)
		}
	}
}
