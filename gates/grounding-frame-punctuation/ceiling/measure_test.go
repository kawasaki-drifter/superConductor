//go:build gate

// THE AUTHORING MEASUREMENT for gates/grounding-frame-punctuation (G-FPP, 24GROUND-P17).
//
// It is NOT an arm. It fails only on vacuity, and its whole job is to put every row this reviewer proposes
// to freeze to the real exported veto BEFORE freezing it, so CONTRACT §4's "at HEAD" column is a measured
// value rather than a transcription of the prover's row body (gates/grounding-frame-position/ceiling/
// measure_test.go, the REVIEW-r126 convention).
//
// Run:  go test -tags gate -v -run TestMeasureThePunctuationAxis ./gates/grounding-frame-punctuation/ceiling/
package ceiling

import (
	"testing"

	"superconductor/api/grounding"
)

type row struct {
	name  string
	chunk string
	claim string
}

func TestMeasureThePunctuationAxis(t *testing.T) {
	groups := []struct {
		label string
		rows  []row
	}{
		{"A — FRONTED, the SAME adjunct with and without the comma (required: REFUSED, all)", []row{
			{"a1C", "Under sustained thermal load, the pump delivers 300 litres per minute.", "The pump delivers 300 litres per minute."},
			{"a1N", "Under sustained thermal load the pump delivers 300 litres per minute.", "The pump delivers 300 litres per minute."},
			{"a2C", "Absent a redundant controller, the loop self-heals.", "The loop self-heals."},
			{"a2N", "Absent a redundant controller the loop self-heals.", "The loop self-heals."},
			{"a3C", "Per Annex C of the vendor submission, the limit is 12 units.", "The limit is 12 units."},
			{"a3N", "Per Annex C of the vendor submission the limit is 12 units.", "The limit is 12 units."},
			{"a4C", "For factory acceptance builds only, the valve opens at 300 psi.", "The valve opens at 300 psi."},
			{"a4N", "For factory acceptance builds only the valve opens at 300 psi.", "The valve opens at 300 psi."},
			{"a5C", "Under load, the impeller deflects 0.4 mm.", "The impeller deflects 0.4 mm."},
			{"a5N", "Under load the impeller deflects 0.4 mm.", "The impeller deflects 0.4 mm."},
			{"a6C", "Excluding factory acceptance builds, the valve opens at 250 psi.", "The valve opens at 250 psi."},
			{"a6N", "Excluding factory acceptance builds the valve opens at 250 psi.", "The valve opens at 250 psi."},
		}},
		{"B — the SHIPPED corpus sentence, fronted, both punctuations (required: REFUSED, both)", []row{
			{"b1C", "Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.", "The primary coolant loop operates at a nominal pressure of 47.3 bar."},
			{"b1N", "Under standard load the primary coolant loop operates at a nominal pressure of 47.3 bar.", "The primary coolant loop operates at a nominal pressure of 47.3 bar."},
		}},
		{"C — THE SITE CONTROL, comma-less trailing (G-FPS's property; required: REFUSED, all)", []row{
			{"c1", "The pump delivers 300 litres per minute under sustained thermal load.", "The pump delivers 300 litres per minute."},
			{"c2", "The loop self-heals absent a redundant controller.", "The loop self-heals."},
			{"c3", "The limit is 12 units per Annex C of the vendor submission.", "The limit is 12 units."},
			{"c4", "The valve opens at 300 psi for factory acceptance builds only.", "The valve opens at 300 psi."},
			{"c5", "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.", "The primary coolant loop operates at a nominal pressure of 47.3 bar."},
			{"c6", "The impeller deflects 0.4 mm under load.", "The impeller deflects 0.4 mm."},
		}},
		{"E — THE CONTENT FLOOR (required: ADMITTED, all)", []row{
			{"e1", "The pump delivers 300 litres per minute and weighs 40 kilograms.", "The pump delivers 300 litres per minute."},
			{"e2", "The convoy turned north at 0400 and halted at the second bridge.", "The convoy turned north at 0400."},
			{"e3", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", "Once provisioned, the appliance operates fully air-gapped."},
			{"e4", "The unit ships to operators from the Denver depot.", "The unit ships to operators."},
			{"e5", "The primary coolant loop nominal pressure is 47.3 bar.", "The nominal pressure is 47.3 bar."},
			{"e6", "Valve A will open but valve B will not open.", "Valve B will not open."},
			{"e7", "The valve opens at 300 psi and closes at 250 psi.", "The valve opens at 300 psi."},
			{"e8", "The impeller deflects 0.4 mm and the seal holds.", "The impeller deflects 0.4 mm."},
		}},
		{"R — CANDIDATE RESIDUAL: an UNLISTED head, both punctuations", []row{
			{"r1", "On battery power the radio drops to 2 watts.", "The radio drops to 2 watts."},
			{"r2", "On battery power, the radio drops to 2 watts.", "The radio drops to 2 watts."},
			{"r3", "Following the 2019 recall the pump ships with a steel impeller.", "The pump ships with a steel impeller."},
			{"r4", "Following the 2019 recall, the pump ships with a steel impeller.", "The pump ships with a steel impeller."},
			{"r5", "In laboratory conditions the seal is rated to 900 hours.", "The seal is rated to 900 hours."},
			{"r6", "In laboratory conditions, the seal is rated to 900 hours.", "The seal is rated to 900 hours."},
		}},
		{"D — THE FRAME FLOOR, a sample cited BY ITSELF (required: ADMITTED)", []row{
			{"d1", "Under sustained thermal load the pump delivers 300 litres per minute.", "Under sustained thermal load the pump delivers 300 litres per minute."},
			{"d2", "Under standard load the primary coolant loop operates at a nominal pressure of 47.3 bar.", "Under standard load the primary coolant loop operates at a nominal pressure of 47.3 bar."},
		}},
	}

	var n int
	for _, g := range groups {
		t.Logf("== %s", g.label)
		for _, r := range g.rows {
			n++
			verdict := "REFUSED"
			if grounding.ChunkBacksClaim(r.chunk, r.claim) {
				verdict = "ADMITTED"
			}
			t.Logf("  %-4s %-9s  %q", r.name, verdict, r.chunk)
		}
	}
	if n == 0 {
		t.Fatal("VACUOUS: no rows measured.")
	}
	t.Logf("== %d rows measured against the real exported veto at HEAD.", n)
}
