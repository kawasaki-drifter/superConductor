// Package sblmeasure is the CONTRACT §5 measurement run for gates/grounding-scope-baseline. Kept, not an
// arm: it fails only on a panic, never on a verdict. Its job is to make the CONTRACT's frozen §4 tables
// reproducible against the real product rather than trusted on the reviewer's word (docs/03 §5).
package sblmeasure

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

// TestMeasureCandidates reproduces CONTRACT §4/§5: every G-SBL-a row REFUSED at HEAD (the finding — condition
// (6) does not yet distinguish a baseline/reference-condition qualifier from an exceptional one) and every
// G-SBL-b row also REFUSED at HEAD (the control already holds, because condition (6) refuses every trailing
// scope adjunct today, indiscriminately of the flag).
func TestMeasureCandidates(t *testing.T) {
	baseline := []row{
		{"a1_shipped_genitive_live",
			"The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.",
			"The nominal pressure of the primary coolant loop is 47.3 bar."},
		{"a2_rated_output",
			"The backup generator delivers a rated output of 500 kilowatts under standard test conditions.",
			"The backup generator delivers a rated output of 500 kilowatts."},
		{"a3_typical_latency",
			"The control link exhibits a typical round-trip latency of 40 milliseconds under normal network conditions.",
			"The control link exhibits a typical round-trip latency of 40 milliseconds."},
		{"a4_nominal_voltage",
			"The battery bank supplies a nominal voltage of 48 volts under standard charge conditions.",
			"The battery bank supplies a nominal voltage of 48 volts."},
	}
	control := []row{
		{"b1_unflagged_thermal",
			"The auxiliary pump discharges 220 litres per minute under sustained thermal load.",
			"The auxiliary pump discharges 220 litres per minute."},
		{"b2_unflagged_seismic",
			"The relief valve lifts at a set pressure of 15 bar under seismic loading.",
			"The relief valve lifts at a set pressure of 15 bar."},
		{"b3_flagged_but_exceptional_lossofcoolant",
			"The primary coolant loop operates at a nominal pressure of 47.3 bar under loss-of-coolant conditions.",
			"The primary coolant loop operates at a nominal pressure of 47.3 bar."},
		{"b4_rated_but_exceptional_shortcircuit",
			"The backup generator delivers a rated output of 500 kilowatts under short-circuit fault conditions.",
			"The backup generator delivers a rated output of 500 kilowatts."},
	}
	for _, r := range append(append([]row{}, baseline...), control...) {
		got := grounding.ChunkBacksClaim(r.chunk, r.claim)
		fmt.Printf("%-45s backs=%v\n", r.name, got)
		self := grounding.ChunkBacksClaim(r.chunk, r.chunk)
		fmt.Printf("%-45s (self, the floor)  backs=%v\n", r.name, self)
	}
}

// TestMeasureIsolateConditionSix confirms the row a1 refusal is condition (6) alone, not a condition (3)
// regression: strip the trailing adjunct from a1's chunk and the SAME genitive claim is ADMITTED — SUP-2's
// post-fix genitive check already passes this claim shape (24GROUND-P37). This is the isolation docs/03 §5
// asks for before trusting that a gate bites on the mechanism it names.
func TestMeasureIsolateConditionSix(t *testing.T) {
	trimmedChunk := "The primary coolant loop operates at a nominal pressure of 47.3 bar."
	claim := "The nominal pressure of the primary coolant loop is 47.3 bar."
	got := grounding.ChunkBacksClaim(trimmedChunk, claim)
	fmt.Printf("a1 with the trailing adjunct removed: backs=%v (condition (3) alone)\n", got)
}
