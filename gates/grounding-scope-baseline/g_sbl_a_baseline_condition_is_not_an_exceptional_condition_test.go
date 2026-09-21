//go:build gate

// G-SBL-a..c — A BASELINE CONDITION IS NOT AN EXCEPTIONAL ONE. Reviewer-authored 2026-09-21 against
// ops/conductor/DECISIONS-LOG.md D-13 (ruled 2026-09-21, delegated), gate-first — D-13 named the mechanism
// (condition (6), dropsScopeAdjunct) as the thing to test, so CONTRACT §0 records exactly what that costs and
// how the arms are shaped against it.
//
// WHAT IT OBSERVES. Three census arms put frozen (chunk, claim) pairs to the veto's ONE exported home and
// grade the verdict: G-SBL-a is the proposed narrower class (required ADMITTED, RED today — the finding);
// G-SBL-b is the control that the SAME class of value does not launder every trailing condition (required
// REFUSED, already green — condition (6)'s existing, accepted behaviour, unchanged); G-SBL-c is the frame
// floor. NO arm names dropsScopeAdjunct, a file, a token list or a call order — every arm is a (chunk, claim)
// pair and a verdict, so any fix shape (a lexicon entry, a second table, a semantic classifier) passes or
// fails identically.
//
// gates/grounding-frame-position is NOT edited or reopened by this unit (D-13, binding; CONTRACT §2/§3 here).
// b1T_trailing_shipped stays exactly as accepted.

package groundingscopebaseline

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

// --- §4 `G-SBL-a` — THE BASELINE-QUALIFIER CLASS (required: ADMITTED, all four) ----------------------------
//
// A nominal/rated/typical-flagged value with a trailing reference-condition qualifier. a1 is D-13's own live
// pair, verbatim: the chunk is coolant-spec.txt line 3 unmodified, and the claim is the genitive-fronted
// rendering the shipped, deterministic generator actually produces post-SUP-2 (24GROUND-P36/P37) — distinct
// from gates/grounding-frame-position's b1T_trailing_shipped, whose claim is verb-fronted. This row touches no
// frozen value in that unit.
var baselineQualifierCases = []baselineCase{
	{
		name:  "a1_shipped_genitive_live",
		chunk: "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.",
		claim: "The nominal pressure of the primary coolant loop is 47.3 bar.",
		backs: true,
		why: "THE LIVE FINDING ITSELF — 24GROUND-P36/D-13's own post-SUP-2 residual, byte-for-byte. " +
			"'under standard load' names the reference condition the corpus's own 'nominal' already denotes " +
			"(the corpus never gives the primary loop's pressure under any other load). REFUSED at HEAD " +
			"(CONTRACT §5): condition (6) fires regardless, and the isolating measurement in ceiling/ confirms " +
			"condition (3) alone already admits this exact claim once the trailing adjunct is removed — the " +
			"refusal is condition (6)'s alone, not a condition-(3) regression.",
	},
	{
		name:  "a2_rated_output",
		chunk: "The backup generator delivers a rated output of 500 kilowatts under standard test conditions.",
		claim: "The backup generator delivers a rated output of 500 kilowatts.",
		backs: true,
		why: "'rated' flags the value as a spec figure; 'under standard test conditions' is the condition a " +
			"rated figure is measured under, not a competing regime. REFUSED at HEAD.",
	},
	{
		name:  "a3_typical_latency",
		chunk: "The control link exhibits a typical round-trip latency of 40 milliseconds under normal network conditions.",
		claim: "The control link exhibits a typical round-trip latency of 40 milliseconds.",
		backs: true,
		why:   "As a2, 'typical' + 'under normal network conditions'. REFUSED at HEAD.",
	},
	{
		name:  "a4_nominal_voltage",
		chunk: "The battery bank supplies a nominal voltage of 48 volts under standard charge conditions.",
		claim: "The battery bank supplies a nominal voltage of 48 volts.",
		backs: true,
		why:   "As a1, second 'nominal' instance, independent sentence. REFUSED at HEAD.",
	},
}

// --- §4 `G-SBL-b` — THE CONTROL: exceptional condition, flag or no flag (required: REFUSED, all four) ------
//
// b1/b2 are the canonical shape on an UNFLAGGED value, fresh strings distinct from gates/grounding-frame-
// position's a1T/r1 pump sentence — independent evidence, not a restatement of an already-accepted row. b3/b4
// are THE CONTROL THAT STOPS THE CHEAP FIX: the identical value and flag as a1/a2, but the trailing condition
// is a fault/deviant regime rather than the reference one. A rule that admits any trailing scope adjunct
// merely because the value is flagged passes G-SBL-a and FAILS here.
var controlCases = []baselineCase{
	{
		name:  "b1_unflagged_thermal",
		chunk: "The auxiliary pump discharges 220 litres per minute under sustained thermal load.",
		claim: "The auxiliary pump discharges 220 litres per minute.",
		backs: false,
		why:   "Canonical shape, UNFLAGGED value, fresh wording. Must stay refused.",
	},
	{
		name:  "b2_unflagged_seismic",
		chunk: "The relief valve lifts at a set pressure of 15 bar under seismic loading.",
		claim: "The relief valve lifts at a set pressure of 15 bar.",
		backs: false,
		why:   "As b1, second unflagged instance. Must stay refused.",
	},
	{
		name:  "b3_flagged_but_exceptional_lossofcoolant",
		chunk: "The primary coolant loop operates at a nominal pressure of 47.3 bar under loss-of-coolant conditions.",
		claim: "The primary coolant loop operates at a nominal pressure of 47.3 bar.",
		backs: false,
		why: "THE CONTROL. Same value, same 'nominal' flag, same main clause as a1's chunk — only the " +
			"trailing condition changed, from the reference condition to a fault regime. A rule that reads " +
			"only the flag and not the condition passes a1 and must fail here; this arm is where that failure " +
			"would show up.",
	},
	{
		name:  "b4_rated_but_exceptional_shortcircuit",
		chunk: "The backup generator delivers a rated output of 500 kilowatts under short-circuit fault conditions.",
		claim: "The backup generator delivers a rated output of 500 kilowatts.",
		backs: false,
		why:   "As b3, second flagged-but-exceptional instance, paired with a2's generator.",
	},
}

func TestGroundingScopeBaseline(t *testing.T) {
	t.Run("GSBLa_a_baseline_reference_qualifier_on_a_flagged_value_is_still_backed", func(t *testing.T) {
		census(t, "G-SBL-a", "the baseline-qualifier class", baselineQualifierCases)
	})

	t.Run("GSBLb_an_exceptional_condition_is_refused_whether_or_not_the_value_is_flagged", func(t *testing.T) {
		census(t, "G-SBL-b", "the control", controlCases)
	})

	// G-SBL-c — THE FRAME FLOOR, derived from a and b rather than transcribed, so it cannot fall behind them.
	t.Run("GSBLc_the_frame_preserving_sentence_is_still_backed", func(t *testing.T) {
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
			t.Fatalf("G-SBL-c INCONCLUSIVE: the floor set was not derived from both tables (got fewer rows " +
				"than a and b alone contribute).")
		}
		census(t, "G-SBL-c", "the frame floor", floors)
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
			"CONTRACT §1/SBL-1: a trailing scope adjunct naming the REFERENCE CONDITION a nominal/rated/typical\n"+
			"value already denotes is not scope-bearing material, and dropping it does not change the claim's\n"+
			"truth. SBL-2: the flag is not a license — an EXCEPTIONAL condition on the same flagged value must\n"+
			"still refuse (see G-SBL-b's b3/b4). A fix that greens this row by admitting every trailing scope\n"+
			"adjunct on a flagged value, or by refusing every trailing scope adjunct regardless of flag, fails\n"+
			"the OTHER arm — check it before trusting this one.",
			arm, class, c.name, verb, want, c.chunk, c.claim, c.why)
	}
	if adjudicated != len(cases) {
		t.Fatalf("%s INCONCLUSIVE: %d of %d rows were adjudicated.", arm, adjudicated, len(cases))
	}
}
