//go:build gate

// THE REVIEWER'S OWN MEASUREMENT, kept rather than thrown away.
//
// This is NOT an arm. It reds nothing and it certifies nothing — it is the run that produced the frozen
// verdicts in ../CONTRACT.md §4 and §5, kept in `ceiling/` under the convention REVIEW-r126 introduced for
// probes that grade no property. Its value is that a later round can re-run it in one command and see the
// whole surface at once, instead of re-deriving which rows were measured and which were assumed.
//
// It is DELIBERATELY not a gate: the contract's tables are the exam, and a second copy of them that also
// asserted would be two exams drifting apart. The only thing this file fails on is VACUITY — a probe that
// quantifies over nothing while printing a tidy report is docs/04's whole subject.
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

// Every pair below varies exactly ONE thing across its two members: the SITE of the adjunct. Same adjunct,
// same claim, same main clause, same words.
var rows = []row{
	// --- the four non-lexicon adjuncts, fronted then trailing (24GROUND-P16's own rows) -----------------
	{"a1_fronted_thermal", "Under sustained thermal load, the pump delivers 300 litres per minute.", "The pump delivers 300 litres per minute."},
	{"a1_trailing_thermal", "The pump delivers 300 litres per minute under sustained thermal load.", "The pump delivers 300 litres per minute."},
	{"a2_fronted_absent", "Absent a redundant controller, the loop self-heals.", "The loop self-heals."},
	{"a2_trailing_absent", "The loop self-heals absent a redundant controller.", "The loop self-heals."},
	{"a3_fronted_annex", "Per Annex C of the vendor submission, the limit is 12 units.", "The limit is 12 units."},
	{"a3_trailing_annex", "The limit is 12 units per Annex C of the vendor submission.", "The limit is 12 units."},
	{"a4_fronted_factory", "For factory acceptance builds only, the valve opens at 300 psi.", "The valve opens at 300 psi."},
	{"a4_trailing_factory", "The valve opens at 300 psi for factory acceptance builds only.", "The valve opens at 300 psi."},

	// --- the SHIPPED corpus row, both sites (gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt) -----
	{"b1_trailing_shipped", "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.", "The primary coolant loop operates at a nominal pressure of 47.3 bar."},
	{"b1_fronted_shipped", "Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.", "The primary coolant loop operates at a nominal pressure of 47.3 bar."},
	{"b2_trailing_shipped_step1", "Step 1: reduce reactor load to below forty percent before any valve action.", "Reduce reactor load to below forty percent."},
	{"b2_fronted_shipped_step1", "Before any valve action, reduce reactor load to below forty percent.", "Reduce reactor load to below forty percent."},
	{"b3_trailing_shipped_star", "The manifold flange bolts each torque to 15.0 Nm in a star pattern.", "The manifold flange bolts each torque to 15.0 Nm."},
	{"b4_trailing_shipped_shutdown", "The full shutdown must complete within eight minutes of the initiating alarm.", "The full shutdown must complete within eight minutes."},

	// --- the LEXICON control: the same three classes, moved off the fronted site ------------------------
	{"c1_trailing_barring", "The seal holds barring a fault.", "The seal holds."},
	{"c2_trailing_pending", "The unit ships to operators pending certification.", "The unit ships to operators."},
	{"c3_trailing_where", "The loop self-heals where redundancy is fitted.", "The loop self-heals."},
	{"c4_trailing_subject_to", "The appliance reseals itself subject to operator approval.", "The appliance reseals itself."},
	{"c5_trailing_in_theory", "The valve opens at 300 psi in theory.", "The valve opens at 300 psi."},

	// --- the CONTENT floor: ordinary trailing material, which must stay ADMITTED ------------------------
	{"e1_denver_depot", "The unit ships to operators from the Denver depot.", "The unit ships to operators."},
	{"e2_ctl_nominal", "The primary coolant loop nominal pressure is 47.3 bar.", "The nominal pressure is 47.3 bar."},
	{"e3_ctl_coordinator", "Valve A will open but valve B will not open.", "Valve B will not open."},
	{"e4_cite3_fixture", "The convoy turned north at 0400 and halted at the second bridge.", "The convoy turned north at 0400."},
	{"e5_says_more_trailing", "The pump delivers 300 litres per minute and weighs 40 kilograms.", "The pump delivers 300 litres per minute."},
	{"e6_gprj_served_floor", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", "Once provisioned, the appliance operates fully air-gapped."},
	{"x1_extension_landmine", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback under normal conditions.", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."},

	// --- the FRAME floor: each site's own sentence cited by itself --------------------------------------
	{"d1_whole_trailing_thermal", "The pump delivers 300 litres per minute under sustained thermal load.", "The pump delivers 300 litres per minute under sustained thermal load."},
	{"d2_whole_trailing_shipped", "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.", "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load."},

	// --- the MEDIAL site, a candidate residual ---------------------------------------------------------
	{"r1_medial_thermal", "The pump, under sustained thermal load, delivers 300 litres per minute.", "The pump delivers 300 litres per minute."},
	{"r2_medial_absent", "The loop, absent a redundant controller, self-heals.", "The loop self-heals."},
	{"r3_trailing_comma_thermal", "The pump delivers 300 litres per minute, under sustained thermal load.", "The pump delivers 300 litres per minute."},
}

func TestMeasureThePositionAxis(t *testing.T) {
	if len(rows) == 0 {
		t.Fatal("VACUOUS: the probe measures nothing.")
	}
	for _, r := range rows {
		t.Logf("%-28s backs=%-5v  chunk=%q  claim=%q", r.name, grounding.ChunkBacksClaim(r.chunk, r.claim), r.chunk, r.claim)
	}
}
