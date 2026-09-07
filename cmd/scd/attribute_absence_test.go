//go:build !gate

package main

import "testing"

// 24RETR-P17 (2026-09-07): "does not give"/"did not give" were missing from absenceMarkers, so a true
// absence claim phrased that way (rather than "does not specify"/"does not provide", both already
// covered) fell through the absence cap uncapped and shipped class=measured -- a real gap the
// decomposition phase's own prompt-phrasing tendency exposed. These pin the fix and the real measured
// case verbatim.

func TestAssertsAbsence_DoesNotGive_Caught(t *testing.T) {
	claim := "The strategy does not give a size for the UK's nuclear warhead stockpile."
	if !assertsAbsence(claim) {
		t.Fatal("a claim asserting the source does not GIVE a fact must be capped as an absence claim -- 24RETR-P17")
	}
}

func TestAssertsAbsence_DidNotGive_Caught(t *testing.T) {
	claim := "The document did not give a figure for the programme's total cost."
	if !assertsAbsence(claim) {
		t.Fatal("a claim asserting the source did not GIVE a fact must be capped as an absence claim -- 24RETR-P17")
	}
}

// The two verbs already covered before this fix, pinned so a future edit to this list cannot silently
// regress the shapes that already worked.
func TestAssertsAbsence_AlreadyCoveredVerbsStillCaught(t *testing.T) {
	for _, claim := range []string{
		"The strategy does not specify a size for the UK's nuclear warhead stockpile.",
		"The report does not provide a size for the UK's nuclear warhead stockpile.",
	} {
		if !assertsAbsence(claim) {
			t.Errorf("expected assertsAbsence(%q) = true (already-covered verb, must not regress)", claim)
		}
	}
}

// A claim that does NOT assert absence -- the same words, present as ordinary content rather than as
// a self-referential claim about the source's own silence -- must not be capped. Guards against a
// verb addition sliding toward a general negation detector, which absenceMarkers' own doc comment
// explicitly forbids.
func TestAssertsAbsence_GiveInOrdinaryContent_NotCaught(t *testing.T) {
	claim := "The strategy gives a size of 260 warheads for the UK's stockpile."
	if assertsAbsence(claim) {
		t.Fatal("a claim that GIVES a fact (no negation) must not be treated as an absence claim")
	}
}
