package main

import (
	"testing"

	"superconductor/services/knowledge"
)

// W1 (24GROUND-P33 architecture review, 2026-08-27) deleted the generative attribution turn —
// attributeByArgmax needs no model at all, only the real (or, here, the default lexical-stub) veto
// api/grounding already wires at package load, so these tests need no fake model or context.

func TestAttributeByArgmax_PicksHighestScoringChunk(t *testing.T) {
	admitted := []knowledge.Chunk{
		{ID: "aaaa", Text: "Valve B opens at 500 psi."},
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
		{ID: "cccc", Text: "The system pressure is 100 psi."},
	}
	id, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.")
	if !ok {
		t.Fatal("expected attribution to succeed: chunk bbbb is a verbatim match")
	}
	if id != "bbbb" {
		t.Fatalf("expected id bbbb (the entailing chunk), got %q", id)
	}
}

func TestAttributeByArgmax_NoCandidateEntails_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 300 psi."}}
	_, ok := attributeByArgmax(admitted, "The sky is blue.")
	if ok {
		t.Fatal("no candidate entails this claim — attribution must refuse, not guess")
	}
}

func TestAttributeByArgmax_NumericMismatchRefusesEvenWithLexicalOverlap(t *testing.T) {
	// The old failure mode this replaces would have been asked "which passage states this" over a
	// LIST; the new one asks each candidate independently. A candidate whose only numeric value
	// disagrees with the claim's must still refuse (numericGuard, unchanged, reused via
	// ChunkEntailmentScore) despite heavy lexical overlap with the claim.
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 500 psi."}}
	_, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.")
	if ok {
		t.Fatal("a numeric mismatch must refuse even though every other token matches")
	}
}

func TestAttributeByArgmax_EmptyAdmittedSet_ReturnsNoAttribution(t *testing.T) {
	_, ok := attributeByArgmax(nil, "Valve A opens at 300 psi.")
	if ok {
		t.Fatal("no candidates at all — attribution must refuse")
	}
}
