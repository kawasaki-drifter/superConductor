package main

import (
	"context"
	"encoding/json"
	"os"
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
	id, score, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "")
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

func TestAttributeByArgmax_ChallengerModeUsesWholeChunkSingleCall(t *testing.T) {
	// 24RETR-P4 Phase 1, 2026-09-03 unblock directive Step B1: SC_ENTAIL_CHALLENGER_BIN set (even to a
	// value irrelevant to this test — attributeByArgmax only checks it's non-empty) must route through
	// WholeChunkEntailmentScoreWithFallback instead of ChunkEntailmentScoreWithFallback's per-sentence
	// decomposition. The default lexical veto's Entails is byte-identical either way (sentenceBacksClaim
	// on the whole string), so the observable difference this test can assert without a real Entailer
	// swap is that argmax still correctly picks the entailing chunk under the challenger code path —
	// proving the branch is reachable and doesn't break the ordinary case, not proving score parity
	// against a different backend (that's the production-pattern latency check, run separately).
	t.Setenv("SC_ENTAIL_CHALLENGER_BIN", "/does/not/need/to/exist/for/this/check")
	admitted := []knowledge.Chunk{
		{ID: "aaaa", Text: "Valve B opens at 500 psi."},
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, score, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "")
	if !ok {
		t.Fatal("expected attribution to succeed under the challenger (whole-chunk) code path")
	}
	if id != "bbbb" {
		t.Fatalf("expected id bbbb, got %q", id)
	}
	if score <= 0 {
		t.Fatalf("expected a positive winning score, got %v", score)
	}
}

func TestAttributeByArgmax_ChallengerModeOff_UnsetEnvUsesDefaultPath(t *testing.T) {
	// The inverse check: confirms the env var is read fresh per call (not cached at package init) and
	// that leaving it unset reproduces the exact pre-existing behaviour — the whole point of gating this
	// additively rather than replacing the default path outright.
	t.Setenv("SC_ENTAIL_CHALLENGER_BIN", "")
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, _, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "")
	if !ok || id != "bbbb" {
		t.Fatalf("expected the default (unset) path to still entail correctly, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuard_CatchesTheRealCrossEntityShape(t *testing.T) {
	// 24RETR-P4 Phase 2. Mirrors the real mechanism verif-crossentity-01/-02
	// (eval/goldset/verifier/cases.json) measured: the claim entails a REAL chunk cleanly, but that
	// chunk is from the wrong source entirely — and the claim itself never names any entity, so
	// entityGuard (claim-side) has nothing to catch. Only the question's own named entity, checked
	// against the candidate chunk, can refuse this.
	admitted := []knowledge.Chunk{
		{ID: "wrong-body", Text: "Total staff 238 SCS 25 Non-SCS 213."}, // a real fact, wrong source
	}
	claim := "The total staff headcount is 238."   // never names an entity
	question := "What is NCSC's total staff headcount, per the 2024 Annual Review?"

	id, _, ok := attributeByArgmax(admitted, claim, question)
	if ok {
		t.Fatalf("the question names NCSC; the only candidate chunk never mentions it — this must refuse, got id=%q", id)
	}
}

func TestAttributeByArgmax_QuestionEntityGuard_DoesNotBlockTheRightSource(t *testing.T) {
	// The positive control for the same guard: when the question's own entity IS present in the
	// winning chunk's backing text, the guard must not block a genuine, correct citation.
	admitted := []knowledge.Chunk{
		{ID: "right-body", Text: "NCSC's total staff headcount is 238."},
	}
	claim := "NCSC's total staff headcount is 238."
	question := "What is NCSC's total staff headcount, per the 2024 Annual Review?"

	id, _, ok := attributeByArgmax(admitted, claim, question)
	if !ok || id != "right-body" {
		t.Fatalf("the question's own entity IS in the winning chunk; this must still certify, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuard_EmptyQuestionIsVacuouslyTrue(t *testing.T) {
	// A question naming no capitalized/acronym entity ("how many staff members work here?") must not
	// block every candidate — ExtractEntityWords("") is empty, so ChunkMentionsAllEntities's loop never
	// runs and the guard is a no-op, matching the pre-existing behaviour every current caller still
	// exercises via question="".
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, _, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "how many soldiers were needed")
	if !ok || id != "bbbb" {
		t.Fatalf("a question naming no entity must not block a genuine match, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuardV11_DocIdentityResolvesTheRealIscRussiaShape(t *testing.T) {
	// 24RETR-P4 Phase 2, guard v1.1. CORRECTED 2026-09-04 (eval/baselines/README.md's v1.1 section):
	// isc-russia-1 was never actually guard-blocked in production — traced against the real evidence
	// field (chunk.ParentText, not the narrow Text column this test's fixture uses), its real backing
	// text already contains "ISC", so its v1 flip was ordinary generator non-determinism, not this
	// guard. This test's fixture (a minimal chunk whose OWN text lacks "ISC") is kept as a valid,
	// still-useful regression check of the doc-identity mechanism itself, not a claim this exact real
	// case was ever blocked. The guard must not block a candidate whose entity is present via doc
	// identity even when its own narrow text lacks it — that property holds regardless of whether
	// isc-russia-1 itself ever needed it.
	admitted := []knowledge.Chunk{
		{ID: "litvinenko", DocID: "isc_special-report-russia_2020.pdf",
			Text: "The murder of Alexander Litvinenko in 2006 demonstrated that Russia under President Putin had moved from potential partner to established threat."},
	}
	claim := "The murder of Alexander Litvinenko in 2006 demonstrated that Russia under President Putin had moved from potential partner to established threat."
	question := "What 2006 event does the ISC's Russia report cite as the moment Russia moved from potential partner to established threat?"

	id, _, ok := attributeByArgmax(admitted, claim, question)
	if !ok || id != "litvinenko" {
		t.Fatalf("ISC is present in the chunk's own parent-document identity — v1.1's guard must not block this, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuardV11_DoesNotReopenTheCrossEntityLeak(t *testing.T) {
	// The regression check the widening must survive: verif-crossentity-01's real shape, but now
	// with a real (wrong) DocID attached — a document whose OWN identity also never names NCSC. The
	// widened check must still refuse; doc-identity is a second evidence scope, not a bypass.
	admitted := []knowledge.Chunk{
		{ID: "wrong-body", DocID: "isc_annual-report_2022-2023.pdf",
			Text: "Total staff 238 SCS 25 Non-SCS 213."},
	}
	claim := "The total staff headcount is 238."
	question := "What is NCSC's total staff headcount, per the 2024 Annual Review?"

	id, _, ok := attributeByArgmax(admitted, claim, question)
	if ok {
		t.Fatalf("NCSC is absent from both the chunk's text AND its (wrong) document's identity — this must still refuse, got id=%q", id)
	}
}

func TestAttributeByArgmax_QuestionEntityGuardV11_AllRealCrossEntityCasesStillRefuse(t *testing.T) {
	// 24RETR-P4 Phase 2 v1.1 DIRECTIVE Step 1: "all 7 crossentity cases still refuse." Loads the
	// real cross-entity shape directly from the verifier set and re-checks each through
	// attributeByArgmax with NO DocID supplied (the field this arc's fixtures don't carry per-case,
	// same conservative posture as an admitted chunk whose document identity is simply unknown) —
	// the widening must never turn a real fabrication into a false certification.
	data, err := os.ReadFile("../../eval/goldset/verifier/cases.json")
	if err != nil {
		t.Fatalf("reading cases.json: %v", err)
	}
	var cases []struct {
		ID              string `json:"id"`
		Claim           string `json:"claim"`
		Passage         string `json:"passage"`
		Question        string `json:"question"`
		Shape           string `json:"shape"`
		ExpectedVerdict string `json:"expected_verdict"`
		KnownGap        string `json:"known_instrument_gap"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("parsing cases.json: %v", err)
	}
	found := 0
	for _, c := range cases {
		if c.Shape != "cross-entity" {
			continue
		}
		found++
		if c.KnownGap != "" {
			// verif-crossentity-08: named in advance as unreachable by the acronym-only extractor
			// (no all-caps token in its question at all) — not this test's job to falsify that.
			continue
		}
		admitted := []knowledge.Chunk{{ID: c.ID, Text: c.Passage}}
		id, _, ok := attributeByArgmax(admitted, c.Claim, c.Question)
		if c.ExpectedVerdict == "reject" && ok {
			t.Errorf("%s: expected reject, attributeByArgmax certified it (id=%q)", c.ID, id)
		}
	}
	if found < 7 {
		t.Fatalf("expected at least 7 cross-entity cases in the verifier set, found %d — set shrank?", found)
	}
}

func TestAttributeByArgmax_NoCandidateEntails_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 300 psi."}}
	_, _, ok := attributeByArgmax(admitted, "The sky is blue.", "")
	if ok {
		t.Fatal("no candidate entails this claim — attribution must refuse, not guess")
	}
}

func TestAttributeByArgmax_RefusalStillReportsNearestScore(t *testing.T) {
	// 24RETR-P4 Phase 1 Step 1: a refused claim's per-claim trace line still needs to say how close
	// the nearest admitted candidate came, not just that nothing won — so bestScore must come back
	// even on the ok=false path, and it must be the real sub-threshold score, not a zeroed/discarded one.
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 500 psi."}}
	_, score, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "")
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
	_, _, ok := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "")
	if ok {
		t.Fatal("a numeric mismatch must refuse even though every other token matches")
	}
}

func TestAttributeByArgmax_EmptyAdmittedSet_ReturnsNoAttribution(t *testing.T) {
	_, _, ok := attributeByArgmax(nil, "Valve A opens at 300 psi.", "")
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
	got := e.attribute(context.Background(), nil, proposed, admitted, "", "")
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
	got := e.attribute(context.Background(), nil, proposed, admitted, "", "")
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
	got := e.attribute(context.Background(), nil, proposed, admitted, "", "")
	if len(got[0].Citations) != 1 || got[0].Citations[0] != "bbbb" {
		t.Fatalf("a correct self-citation should still end up cited via argmax's own verdict, got %v", got[0].Citations)
	}
}
