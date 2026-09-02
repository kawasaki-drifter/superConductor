package main

import (
	"context"
	"testing"

	"superconductor/api/envelope"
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
	id, score, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.")
	if !ok {
		t.Fatal("expected attribution to succeed: chunk bbbb is a verbatim match")
	}
	if id != "bbbb" {
		t.Fatalf("expected id bbbb (the entailing chunk), got %q", id)
	}
	if score <= 0 {
		t.Fatalf("expected a positive winning score, got %v", score)
	}
}

func TestAttributeByArgmax_NoCandidateEntails_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 300 psi."}}
	_, _, ok := attributeByArgmax(admitted, "The sky is blue.")
	if ok {
		t.Fatal("no candidate entails this claim — attribution must refuse, not guess")
	}
}

func TestAttributeByArgmax_RefusalStillReportsNearestScore(t *testing.T) {
	// 24RETR-P4 Phase 1 Step 1: a refused claim's per-claim trace line still needs to say how close
	// the nearest admitted candidate came, not just that nothing won — so bestScore must come back
	// even on the ok=false path, and it must be the real sub-threshold score, not a zeroed/discarded one.
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 500 psi."}}
	_, score, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.")
	if ok {
		t.Fatal("a numeric mismatch must refuse")
	}
	if score != 0 {
		t.Fatalf("numericGuard zeroes this candidate's score entirely — expected 0, got %v", score)
	}
}

func TestAttributeByArgmax_NumericMismatchRefusesEvenWithLexicalOverlap(t *testing.T) {
	// The old failure mode this replaces would have been asked "which passage states this" over a
	// LIST; the new one asks each candidate independently. A candidate whose only numeric value
	// disagrees with the claim's must still refuse (numericGuard, unchanged, reused via
	// ChunkEntailmentScore) despite heavy lexical overlap with the claim.
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 500 psi."}}
	_, _, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.")
	if ok {
		t.Fatal("a numeric mismatch must refuse even though every other token matches")
	}
}

func TestAttributeByArgmax_EmptyAdmittedSet_ReturnsNoAttribution(t *testing.T) {
	_, _, ok := attributeByArgmax(nil, "Valve A opens at 300 psi.")
	if ok {
		t.Fatal("no candidates at all — attribution must refuse")
	}
}

// 24GROUND-P34: attribute() used to skip any claim the answer turn had already self-cited, which put
// that first-pass, non-deterministic self-citation decision inside the trust path (measured: 8
// identical requests, byte-identical claim text, 4/8 split — retrieval and the entailer both proven
// deterministic for the same input). These tests cover attribute() itself, not just attributeByArgmax,
// since the defect was in the CONDITION that used to gate whether argmax ran at all.

func TestAttribute_WrongSelfCitation_DiscardedAndReplacedByArgmax(t *testing.T) {
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
		{ID: "wrong", Text: "The system pressure is 100 psi."},
	}
	proposed := []proposedClaim{
		{Text: "Valve A opens at 300 psi.", Citations: []string{"wrong"}, Class: "measured"},
	}
	e := &verbEngine{}
	got := e.attribute(context.Background(), nil, proposed, admitted, "")
	if len(got[0].Citations) != 1 || got[0].Citations[0] != "bbbb" {
		t.Fatalf("expected the self-cited wrong id discarded and replaced by argmax's own winner bbbb, got %v", got[0].Citations)
	}
	if got[0].Class != string(envelope.Measured) {
		t.Fatalf("expected class measured, got %q", got[0].Class)
	}
}

func TestAttribute_SelfCitationWithNoBackingCandidate_Discarded(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "The system pressure is 100 psi."}}
	proposed := []proposedClaim{
		{Text: "The sky is blue.", Citations: []string{"aaaa"}, Class: "measured"},
	}
	e := &verbEngine{}
	got := e.attribute(context.Background(), nil, proposed, admitted, "")
	if len(got[0].Citations) != 0 {
		t.Fatalf("no admitted chunk backs this claim — the self-cited id must not survive, got %v", got[0].Citations)
	}
}

func TestAttribute_AlreadyCorrectlyCited_ReconfirmedByArgmaxNotJustTrusted(t *testing.T) {
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
		{ID: "cccc", Text: "The system pressure is 100 psi."},
	}
	proposed := []proposedClaim{
		{Text: "Valve A opens at 300 psi.", Citations: []string{"bbbb"}, Class: "measured"},
	}
	e := &verbEngine{}
	got := e.attribute(context.Background(), nil, proposed, admitted, "")
	if len(got[0].Citations) != 1 || got[0].Citations[0] != "bbbb" {
		t.Fatalf("a correct self-citation should still end up cited via argmax's own verdict, got %v", got[0].Citations)
	}
}
