// Package sblfmeasure is the CONTRACT §5 measurement run for gates/grounding-scope-baseline-fronted. Kept,
// not an arm: it fails only on a panic, never on a verdict. Its job is to make the CONTRACT's frozen §4
// tables reproducible against the real product rather than trusted on the reviewer's word (docs/03 §5).
package sblfmeasure

import (
	"fmt"
	"testing"

	"superconductor/api/grounding"
)

type row struct {
	name  string
	chunk string
	claim string
}

// TestMeasureCandidates reproduces CONTRACT §4/§5: every G-SBLF-a row is predicted REFUSED at HEAD (the
// finding — dropsFrontedAdjunct has no baseline/exceptional discriminator at all, unlike dropsScopeAdjunct
// post-SBL-1) and every G-SBLF-b row is predicted REFUSED at HEAD (the control — dropsFrontedAdjunct refuses
// every fronted, comma-bounded adjunct indiscriminately today, so the exceptional-condition control already
// holds without any new work).
func TestMeasureCandidates(t *testing.T) {
	baseline := []row{
		{"a1_fronted_comma_genitive",
			"Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.",
			"The nominal pressure of the primary coolant loop is 47.3 bar."},
		{"a2_fronted_comma_rated",
			"Under standard test conditions, the backup generator delivers a rated output of 500 kilowatts.",
			"The backup generator delivers a rated output of 500 kilowatts."},
		{"a3_fronted_comma_typical",
			"Under normal network conditions, the control link exhibits a typical round-trip latency of 40 milliseconds.",
			"The control link exhibits a typical round-trip latency of 40 milliseconds."},
		{"a4_fronted_comma_nominal_voltage",
			"Under standard charge conditions, the battery bank supplies a nominal voltage of 48 volts.",
			"The battery bank supplies a nominal voltage of 48 volts."},
	}
	control := []row{
		{"b1_fronted_comma_unflagged_thermal",
			"Under sustained thermal load, the auxiliary pump discharges 220 litres per minute.",
			"The auxiliary pump discharges 220 litres per minute."},
		{"b2_fronted_comma_unflagged_seismic",
			"Under seismic loading, the relief valve lifts at a set pressure of 15 bar.",
			"The relief valve lifts at a set pressure of 15 bar."},
		{"b3_fronted_comma_flagged_exceptional_lossofcoolant",
			"Under loss-of-coolant conditions, the primary coolant loop operates at a nominal pressure of 47.3 bar.",
			"The primary coolant loop operates at a nominal pressure of 47.3 bar."},
		{"b4_fronted_comma_flagged_exceptional_shortcircuit",
			"Under short-circuit fault conditions, the backup generator delivers a rated output of 500 kilowatts.",
			"The backup generator delivers a rated output of 500 kilowatts."},
	}
	for _, r := range append(append([]row{}, baseline...), control...) {
		got := grounding.ChunkBacksClaim(r.chunk, r.claim)
		fmt.Printf("%-55s backs=%v\n", r.name, got)
		self := grounding.ChunkBacksClaim(r.chunk, r.chunk)
		fmt.Printf("%-55s (self, the floor)  backs=%v\n", r.name, self)
	}
}

// TestMeasureIsolateConditionFive confirms the a1 refusal is condition (5) (dropsFrontedAdjunct) alone, not a
// condition (3) regression: strip the fronted adjunct entirely and the SAME genitive claim is ADMITTED —
// SUP-2's post-fix genitive check already passes this claim shape against the bare main clause (mirrors
// gates/grounding-scope-baseline's own isolating measurement for the trailing site).
func TestMeasureIsolateConditionFive(t *testing.T) {
	trimmedChunk := "The primary coolant loop operates at a nominal pressure of 47.3 bar."
	claim := "The nominal pressure of the primary coolant loop is 47.3 bar."
	got := grounding.ChunkBacksClaim(trimmedChunk, claim)
	fmt.Printf("a1 with the fronted adjunct removed entirely: backs=%v (condition (3) alone)\n", got)
}
