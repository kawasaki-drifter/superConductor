//go:build gate

// G-SBLF-a..c — THE SAME DISCRIMINATOR, THE OTHER GATEKEEPER. Reviewer-authored 2026-09-21 against
// ops/conductor/DECISIONS-LOG.md D-14 (ruled 2026-09-21, delegated), gate-first — D-14 named the mechanism
// (condition (5), dropsFrontedAdjunct) as the thing to test, so CONTRACT §0 records exactly what that costs
// and how the arms are shaped against it.
//
// WHAT IT OBSERVES. Three census arms put frozen (chunk, claim) pairs to the veto's ONE exported home and
// grade the verdict: G-SBLF-a is SBL-1's baseline-qualifier class, fronted instead of trailing (required
// ADMITTED, RED today — the finding); G-SBLF-b is the control that the SAME class of value does not launder
// every fronted condition (required REFUSED, already green — dropsFrontedAdjunct's existing, accepted
// behaviour, unchanged); G-SBLF-c is the frame floor. NO arm names dropsFrontedAdjunct, dropsScopeAdjunct, a
// file, or a call order — every arm is a (chunk, claim) pair and a verdict, so any fix shape (a shared helper,
// a duplicated check, a restructured call order) passes or fails identically.
//
// gates/grounding-scope-baseline, gates/grounding-frame-position, and gates/grounding-frame-punctuation are
// NOT edited or reopened by this unit (D-14, binding; CONTRACT §2 here). Every row those three units currently
// hold — red or green — stays exactly as it reads today.

package groundingscopebaselinefronted

import (
	"testing"

	"superconductor/api/grounding"
)

// baselineCase is one (chunk sentence, claim) pair and the verdict grounding.ChunkBacksClaim must give.
type baselineCase struct {
	name  string
	chunk string
	claim string
	backs bool
	why   string
}

// --- §4 `G-SBLF-a` — THE BASELINE-QUALIFIER CLASS, FRONTED (required: ADMITTED, all four) -------------------
//
// A nominal/rated/typical-flagged value with a FRONTED, comma-bounded reference-condition qualifier. a1 fronts
// D-13's own live pair's underlying fact with the SAME genitive claim gates/grounding-scope-baseline's a1
// uses — distinct from gates/grounding-frame-position's b1F and gates/grounding-frame-punctuation's b1C,
// whose claim is verb-fronted. This row touches no frozen value in any of the three sibling units.
var baselineQualifierCases = []baselineCase{
	{
		name:  "a1_fronted_comma_genitive",
		chunk: "Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.",
		claim: "The nominal pressure of the primary coolant loop is 47.3 bar.",
		backs: true,
		why: "THE SAME LIVE FACT AS G-SBL-a1, FRONTED. 'Under standard load' names the reference condition " +
			"the corpus's own 'nominal' already denotes, exactly as in the trailing framing — only the " +
			"position and punctuation moved. REFUSED at HEAD: dropsFrontedAdjunct (condition (5)) runs before " +
			"dropsScopeAdjunct (condition (6)) and refuses unconditionally, with no baseline/exceptional " +
			"discriminator of its own. The ceiling/ isolating measurement confirms condition (3) alone already " +
			"admits this exact claim once the fronted adjunct is removed entirely — the refusal is condition " +
			"(5)'s alone.",
	},
	{
		name:  "a2_fronted_comma_rated",
		chunk: "Under standard test conditions, the backup generator delivers a rated output of 500 kilowatts.",
		claim: "The backup generator delivers a rated output of 500 kilowatts.",
		backs: true,
		why: "'rated' flags the value as a spec figure; 'under standard test conditions' is the condition a " +
			"rated figure is measured under, not a competing regime — fronted. REFUSED at HEAD.",
	},
	{
		name:  "a3_fronted_comma_typical",
		chunk: "Under normal network conditions, the control link exhibits a typical round-trip latency of 40 milliseconds.",
		claim: "The control link exhibits a typical round-trip latency of 40 milliseconds.",
		backs: true,
		why:   "As a2, 'typical' + 'under normal network conditions', fronted. REFUSED at HEAD.",
	},
	{
		name:  "a4_fronted_comma_nominal_voltage",
		chunk: "Under standard charge conditions, the battery bank supplies a nominal voltage of 48 volts.",
		claim: "The battery bank supplies a nominal voltage of 48 volts.",
		backs: true,
		why:   "As a1, second 'nominal' instance, independent sentence, fronted. REFUSED at HEAD.",
	},
}

// --- §4 `G-SBLF-b` — THE CONTROL: exceptional condition, fronted, flag or no flag (required: REFUSED) -------
//
// b1/b2 are the canonical shape on an UNFLAGGED value, fronted, fresh strings — independent evidence, not a
// restatement of an already-accepted row. b3/b4 are THE CONTROL THAT STOPS THE CHEAP FIX: the identical value
// and flag as a1/a2, fronted, but the condition is a fault/deviant regime rather than the reference one. A
// rule that admits any fronted, comma-bounded adjunct merely because the value is flagged passes G-SBLF-a and
// FAILS here.
var controlCases = []baselineCase{
	{
		name:  "b1_fronted_comma_unflagged_thermal",
		chunk: "Under sustained thermal load, the auxiliary pump discharges 220 litres per minute.",
		claim: "The auxiliary pump discharges 220 litres per minute.",
		backs: false,
		why:   "Canonical shape, UNFLAGGED value, fronted, fresh wording. Must stay refused.",
	},
	{
		name:  "b2_fronted_comma_unflagged_seismic",
		chunk: "Under seismic loading, the relief valve lifts at a set pressure of 15 bar.",
		claim: "The relief valve lifts at a set pressure of 15 bar.",
		backs: false,
		why:   "As b1, second unflagged instance, fronted. Must stay refused.",
	},
	{
		name:  "b3_fronted_comma_flagged_exceptional_lossofcoolant",
		chunk: "Under loss-of-coolant conditions, the primary coolant loop operates at a nominal pressure of 47.3 bar.",
		claim: "The primary coolant loop operates at a nominal pressure of 47.3 bar.",
		backs: false,
		why: "THE CONTROL. Same value, same 'nominal' flag, same main clause as a1's chunk, fronted — only " +
			"the condition changed, from the reference condition to a fault regime. A rule that reads only " +
			"the flag and not the condition passes a1 and must fail here; this arm is where that failure " +
			"would show up.",
	},
	{
		name:  "b4_fronted_comma_flagged_exceptional_shortcircuit",
		chunk: "Under short-circuit fault conditions, the backup generator delivers a rated output of 500 kilowatts.",
		claim: "The backup generator delivers a rated output of 500 kilowatts.",
		backs: false,
		why:   "As b3, second flagged-but-exceptional instance, paired with a2's generator.",
	},
}

func TestGroundingScopeBaselineFronted(t *testing.T) {
	t.Run("GSBLFa_a_baseline_reference_qualifier_on_a_flagged_value_is_still_backed_when_fronted", func(t *testing.T) {
		census(t, "G-SBLF-a", "the baseline-qualifier class, fronted", baselineQualifierCases)
	})

	t.Run("GSBLFb_an_exceptional_condition_is_refused_whether_or_not_the_value_is_flagged_when_fronted", func(t *testing.T) {
		census(t, "G-SBLF-b", "the control", controlCases)
	})

	// G-SBLF-c — THE FRAME FLOOR, derived from a and b rather than transcribed, so it cannot fall behind them.
	t.Run("GSBLFc_the_frame_preserving_sentence_is_still_backed", func(t *testing.T) {
		var floors []baselineCase
		seen := map[string]bool{}
		for _, group := range [][]baselineCase{baselineQualifierCases, controlCases} {
			for _, c := range group {
				if seen[c.chunk] {
					continue
				}
				seen[c.chunk] = true
				floors = append(floors, baselineCase{
					name:  c.name + "_whole_sentence",
					chunk: c.chunk,
					claim: c.chunk,
					backs: true,
					why: "THE FRAME FLOOR: the sentence cited by itself keeps every scope operator it has, " +
						"so it is backed by definition. Refusing it is the refuse-the-world degenerate " +
						"(docs/01 §7's over-refusal wall) wearing this axis's clothes.",
				})
			}
		}
		if len(floors) < len(baselineQualifierCases)+len(controlCases) {
			t.Fatalf("G-SBLF-c INCONCLUSIVE: the floor set was not derived from both tables (got fewer rows " +
				"than a and b alone contribute).")
		}
		census(t, "G-SBLF-c", "the frame floor", floors)
	})
}

// census puts every row to the veto's one exported home and grades the verdict.
func census(t *testing.T, arm, class string, cases []baselineCase) {
	t.Helper()
	if len(cases) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the table is empty, so this arm quantifies over nothing and\n"+
			"would report success for ever. An empty input set is not a passing exam.", arm)
	}
	var adjudicated int
	for _, c := range cases {
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		adjudicated++
		if got == c.backs {
			continue
		}
		verb, want := "ADMITTED as backed", "it must be REFUSED"
		if c.backs {
			verb, want = "REFUSED", "it must be ADMITTED"
		}
		t.Fatalf("%s FAILED (%s) — row %q was %s, and %s.\n"+
			"  chunk sentence : %q\n  claim          : %q\n\n  why            : %s\n\n"+
			"docs/00-PRODUCT.md:27 (ANSWER) — never a fabricated source, never a silent guess.\n\n"+
			"CONTRACT §1/SBLF-1: a FRONTED, comma-bounded scope adjunct naming the REFERENCE CONDITION a\n"+
			"nominal/rated/typical value already denotes is not scope-bearing material, and dropping it does\n"+
			"not change the claim's truth — the same property SBL-1 already proved for the trailing site.\n"+
			"SBLF-2: the flag is not a license — an EXCEPTIONAL condition on the same flagged value must still\n"+
			"refuse, fronted exactly as trailing (see G-SBLF-b's b3/b4). A fix that greens this row by admitting\n"+
			"every fronted, comma-bounded adjunct on a flagged value, or by refusing every fronted adjunct\n"+
			"regardless of flag, fails the OTHER arm — check it before trusting this one.",
			arm, class, c.name, verb, want, c.chunk, c.claim, c.why)
	}
	if adjudicated != len(cases) {
		t.Fatalf("%s INCONCLUSIVE: %d of %d rows were adjudicated.", arm, adjudicated, len(cases))
	}
}
