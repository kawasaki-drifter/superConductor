//go:build gate

// Gate SPINE S.2 — grounding validation.  docs/02-DELIVERABLES.md §D-SPINE S.2 · docs/01 §7
//
// Written before the implementation, against ../CONTRACT.md, without reading any code.
// PER-CLAIM, not per-answer: one uncited assertion fails even if every other claim is cited.
// A citation to an id nobody knows is dangling. And — the other half — a claim explicitly
// marked "general reasoning, not grounded" needs no citation and must NOT be rejected, or the
// validator becomes an over-refuser and the most-used capability's most-common case breaks.
package s2

import (
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
)

func known(ids ...string) grounding.KnownSet {
	k := grounding.KnownSet{}
	for _, id := range ids {
		k[id] = true
	}
	return k
}

// G-S2a — PER-CLAIM. One uncited grounded claim fails even when every other claim is cited.
//
// The v1 failure this forbids is a whole-answer verdict: "the report is 90% cited, pass." A
// report is only as honest as its least-grounded line, and a confabulated line hides best
// among cited ones.
func TestGS2a_UncitedClaimFailsPerClaim(t *testing.T) {
	claims := []grounding.Claim{
		{Text: "cited fact", Citations: []string{"doc-1"}, Class: envelope.Measured},
		{Text: "smuggled fabrication", Citations: nil, Class: envelope.Measured}, // grounded class, NO citation
		{Text: "another cited fact", Citations: []string{"doc-2"}, Class: envelope.Measured},
	}
	v := grounding.Validate(claims, known("doc-1", "doc-2"))

	if !hasViolationAt(v, 1) {
		t.Fatalf("G-S2a FAILED: the uncited grounded claim (index 1) was NOT flagged, though claims 0 and 2 "+
			"are cited. Got violations: %+v\n"+
			"Grounding is per-claim, not per-answer: an uncited assertion fails even if every other claim is "+
			"cited. A whole-answer pass is how a fabricated line rides in among honest ones.", v)
	}
	if hasViolationAt(v, 0) || hasViolationAt(v, 2) {
		t.Fatalf("G-S2a INCONCLUSIVE: a properly cited claim was flagged (violations %+v). Then the gate would "+
			"pass by flagging everything, which is the vacuous half.", v)
	}
}

// G-S2b — a citation to an id NOBODY knows is DANGLING and fails.
//
// "The known-set covers every id space in play, or valid citations read as dangling." A
// citation the known-set cannot resolve is a source that does not exist — a fabricated footnote.
func TestGS2b_DanglingCitationFails(t *testing.T) {
	claims := []grounding.Claim{
		{Text: "cites a ghost", Citations: []string{"doc-ghost"}, Class: envelope.Measured},
	}
	if v := grounding.Validate(claims, known("doc-1")); !hasViolationAt(v, 0) {
		t.Fatalf("G-S2b FAILED: a citation to an id absent from the known-set was accepted. Got: %+v\n"+
			"A dangling citation is a footnote pointing at nothing — the citation equivalent of docs/04 #3.", v)
	}
}

// G-S2c — an UNGROUNDED-class claim needs no citation. THE OTHER HALF.
//
// docs/01 §7: the policy for a general question with nothing to cite is NEITHER refuse NOR
// fabricate — answer, and mark it "general reasoning, not grounded in your data." A validator
// that flags this is an over-refuser, and over-refusal breaks the most-used capability.
func TestGS2c_UngroundedNeedsNoCitation(t *testing.T) {
	claims := []grounding.Claim{
		{Text: "In general, bridges of this type carry heavy loads.", Citations: nil, Class: envelope.Ungrounded},
	}
	if v := grounding.Validate(claims, known()); hasViolationAt(v, 0) {
		t.Fatalf("G-S2c FAILED: an explicitly ungrounded claim was flagged for lacking a citation. Got: %+v\n"+
			"An answer marked 'general reasoning, not grounded' is honest, not a violation. Rejecting it makes "+
			"the validator an over-refuser — the failure that breaks ANSWER's most common case.", v)
	}
}

// G-S2d — a fully, validly cited answer produces NO violations. Vacuity guard.
//
// If this fails, Validate flags legitimate answers and G-S2a/b passed only because the
// validator rejects everything.
func TestGS2d_ValidAnswerPasses(t *testing.T) {
	claims := []grounding.Claim{
		{Text: "a", Citations: []string{"doc-1"}, Class: envelope.Measured},
		{Text: "b", Citations: []string{"doc-2"}, Class: envelope.Inferred},
	}
	if v := grounding.Validate(claims, known("doc-1", "doc-2")); len(v) != 0 {
		t.Fatalf("G-S2d FAILED: a fully and validly cited answer produced violations: %+v\n"+
			"Then the two gates above passed by flagging everything. A grounding check that never passes a "+
			"good answer is as useless as one that never fails a bad one.", v)
	}
}

func hasViolationAt(vs []grounding.Violation, idx int) bool {
	for _, v := range vs {
		if v.ClaimIndex == idx {
			return true
		}
	}
	return false
}
