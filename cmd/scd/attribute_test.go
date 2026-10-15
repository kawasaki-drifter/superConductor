package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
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
	id, score, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "", "")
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
	// 24RETR-P4 Phase 1, 2026-09-03 unblock directive Step B1: challenger mode ON must route through
	// WholeChunkEntailmentScoreWithFallback instead of ChunkEntailmentScoreWithFallback's per-sentence
	// decomposition. The default lexical veto's Entails is byte-identical either way (sentenceBacksClaim
	// on the whole string), so the observable difference this test can assert without a real Entailer
	// swap is that argmax still correctly picks the entailing chunk under the challenger code path —
	// proving the branch is reachable and doesn't break the ordinary case, not proving score parity
	// against a different backend (that's the production-pattern latency check, run separately).
	//
	// 24RETR-P7 (hardening arc STEP 4): this used to flip the branch via
	// t.Setenv("SC_ENTAIL_CHALLENGER_BIN", ...) directly — the exact independent-reader pattern that
	// caused the original 59% stage-1/stage-2 disagreement (see grounding.ChallengerWholeChunkModeActive's
	// own doc comment). attributeByArgmax no longer reads that env var; it reads the single-sourced flag,
	// set here the same way activateEntail (cmd/scd/main.go) sets it in production.
	grounding.SetChallengerWholeChunkMode(true)
	t.Cleanup(func() { grounding.SetChallengerWholeChunkMode(false) })
	admitted := []knowledge.Chunk{
		{ID: "aaaa", Text: "Valve B opens at 500 psi."},
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, score, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "", "")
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

func TestAttributeByArgmax_ChallengerModeOff_UsesDefaultPath(t *testing.T) {
	// The inverse check: confirms the flag is read fresh per call (not cached at package init) and that
	// leaving it off reproduces the exact pre-existing behaviour — the whole point of gating this
	// additively rather than replacing the default path outright.
	grounding.SetChallengerWholeChunkMode(false)
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, _, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "", "")
	if !ok || id != "bbbb" {
		t.Fatalf("expected the default (off) path to still entail correctly, got id=%q ok=%v", id, ok)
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
	claim := "The total staff headcount is 238." // never names an entity
	question := "What is NCSC's total staff headcount, per the 2024 Annual Review?"

	id, _, ok, _, _ := attributeByArgmax(admitted, claim, question, "")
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

	id, _, ok, _, _ := attributeByArgmax(admitted, claim, question, "")
	if !ok || id != "right-body" {
		t.Fatalf("the question's own entity IS in the winning chunk; this must still certify, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuard_NoEntityButRelatedContentDoesNotBlock(t *testing.T) {
	// A2 (2026-09-11): a question naming no capitalized/acronym entity, but WITH ordinary content words
	// the candidate actually shares ("soldiers", "needed"), must not be blocked — the content-fallback
	// (constraint b) requires SOME lexical relation, not an entity, and this candidate has it. Renamed
	// from "EmptyQuestionIsVacuouslyTrue": the old fixture's question ("how many soldiers were needed")
	// was never actually content-empty, so under A2's real vacuity check (QuestionHasContent) it no
	// longer takes the vacuous path at all — it takes content-fallback, correctly, and must still pass
	// here because the candidate is genuinely on-topic.
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "12 soldiers were needed to crew the station."},
	}
	id, _, ok, _, _ := attributeByArgmax(admitted, "12 soldiers were needed to crew the station.", "how many soldiers were needed", "")
	if !ok || id != "bbbb" {
		t.Fatalf("a question with real content and a genuinely related candidate must not be blocked, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuard_TrulyEmptyQuestionIsVacuouslyTrue(t *testing.T) {
	// A2 (2026-09-11): a question with NO content at all (QuestionHasContent false) takes the genuinely
	// vacuous path — there is nothing here for any guard to check, entity-match or content-fallback,
	// and it must not block an unrelated candidate either: vacuity means "nothing to verify", not
	// "refuse by default".
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, _, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "?", "")
	if !ok || id != "bbbb" {
		t.Fatalf("a truly content-empty question must not block a genuine match, got id=%q ok=%v", id, ok)
	}
}

func TestAttributeByArgmax_QuestionEntityGuard_UnrelatedContentIsRefused(t *testing.T) {
	// A2 constraint (b), the actual fix: a question WITH content words but naming no entity, matched
	// against a candidate that shares NONE of them, is now refused by the content-fallback rather than
	// silently passed — the exact silent-fail-open gap A2 closes. Before A2 this candidate would have
	// been admitted (the guard never engaged), the same shape the pinned counterexamples exploited.
	admitted := []knowledge.Chunk{
		{ID: "bbbb", Text: "Valve A opens at 300 psi."},
	}
	id, _, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "how many soldiers were needed", "")
	if ok || id != "" {
		t.Fatalf("a content-bearing question with a wholly unrelated candidate must be refused, got id=%q ok=%v", id, ok)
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

	id, _, ok, _, _ := attributeByArgmax(admitted, claim, question, "")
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

	id, _, ok, _, _ := attributeByArgmax(admitted, claim, question, "")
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
		id, _, ok, _, _ := attributeByArgmax(admitted, c.Claim, c.Question, "")
		if c.ExpectedVerdict == "reject" && ok {
			t.Errorf("%s: expected reject, attributeByArgmax certified it (id=%q)", c.ID, id)
		}
	}
	if found < 7 {
		t.Fatalf("expected at least 7 cross-entity cases in the verifier set, found %d — set shrank?", found)
	}
}

func TestQuestionPremiseMismatch_FrozenOnVerifierSet(t *testing.T) {
	// 24RETR-P4 Phase 2b: the deterministic fallback's own calibration, re-run against the SHIPPED
	// function rather than trusted from the one-off calibration pass that chose it. Frozen: 5 of the
	// 6 premise-mismatch cases caught, verif-premisemismatch-01 (neg56 itself) a NAMED, uncaught
	// residual — if a future change to questionPremiseMismatch starts catching it, that's worth
	// noticing (update this test deliberately), not a silent behaviour change. Zero false positives
	// across every accept-shape case in the set.
	data, err := os.ReadFile("../../eval/goldset/verifier/cases.json")
	if err != nil {
		t.Fatalf("reading cases.json: %v", err)
	}
	var cases []struct {
		ID              string `json:"id"`
		Claim           string `json:"claim"`
		Question        string `json:"question"`
		Shape           string `json:"shape"`
		ExpectedVerdict string `json:"expected_verdict"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("parsing cases.json: %v", err)
	}

	caught := 0
	total := 0
	for _, c := range cases {
		if c.Shape != "premise-mismatch" {
			continue
		}
		total++
		mismatch, _ := questionPremiseMismatch(c.Question, c.Claim)
		if c.ID == "verif-premisemismatch-01" {
			if mismatch {
				t.Errorf("%s: expected the NAMED residual to stay uncaught, but questionPremiseMismatch now catches it — this is a real behaviour change, update this test deliberately if intended", c.ID)
			}
			continue
		}
		if !mismatch {
			t.Errorf("%s: expected questionPremiseMismatch to catch this premise-mismatch case, it did not", c.ID)
		} else {
			caught++
		}
	}
	if total < 6 {
		t.Fatalf("expected at least 6 premise-mismatch cases in the verifier set, found %d — set shrank?", total)
	}
	if caught < 5 {
		t.Fatalf("expected at least 5 of 6 premise-mismatch cases caught (all but verif-premisemismatch-01), got %d", caught)
	}

	falsePositives := 0
	checked := 0
	for _, c := range cases {
		if c.Shape == "premise-mismatch" || c.ExpectedVerdict != "accept" || c.Question == "" {
			continue
		}
		checked++
		if mismatch, reason := questionPremiseMismatch(c.Question, c.Claim); mismatch {
			falsePositives++
			t.Errorf("false positive on accept-shape case %s (%s): %s", c.ID, c.Shape, reason)
		}
	}
	if checked < 30 {
		t.Fatalf("expected at least 30 accept-shape cases to check against, found %d — set shrank?", checked)
	}
	if falsePositives > 0 {
		t.Fatalf("expected 0 false positives across %d accept-shape cases, got %d", checked, falsePositives)
	}
}

func TestAttributeByArgmax_NoCandidateEntails_ReturnsNoAttribution(t *testing.T) {
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 300 psi."}}
	_, _, ok, _, _ := attributeByArgmax(admitted, "The sky is blue.", "", "")
	if ok {
		t.Fatal("no candidate entails this claim — attribution must refuse, not guess")
	}
}

func TestAttributeByArgmax_RefusalStillReportsNearestScore(t *testing.T) {
	// 24RETR-P4 Phase 1 Step 1: a refused claim's per-claim trace line still needs to say how close
	// the nearest admitted candidate came, not just that nothing won — so bestScore must come back
	// even on the ok=false path, and it must be the real sub-threshold score, not a zeroed/discarded one.
	admitted := []knowledge.Chunk{{ID: "aaaa", Text: "Valve A opens at 500 psi."}}
	_, score, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "", "")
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
	_, _, ok, _, _ := attributeByArgmax(admitted, "Valve A opens at 300 psi.", "", "")
	if ok {
		t.Fatal("a numeric mismatch must refuse even though every other token matches")
	}
}

func TestAttributeByArgmax_EmptyAdmittedSet_ReturnsNoAttribution(t *testing.T) {
	_, _, ok, _, _ := attributeByArgmax(nil, "Valve A opens at 300 psi.", "", "")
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
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "", nil)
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
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "", nil)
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
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "", nil)
	if len(got[0].Citations) != 1 || got[0].Citations[0] != "bbbb" {
		t.Fatalf("a correct self-citation should still end up cited via argmax's own verdict, got %v", got[0].Citations)
	}
}

func TestAttribute_CollapseRescue_MentionMatchIsNotAName_NoRescue(t *testing.T) {
	// 24VSUB-P1, adjudicated 8c6284bdf: "the collapse-rescue may only rescue a chunk the model
	// explicitly NAMED under attributePrompt's grammar — the strict attribution resolver's own naming
	// test, not mention-matching." A self-citation string that MENTIONS a real admitted id as a
	// substring, but is not itself the bare id (or this package's own [id] label) — the shape an
	// echoed/quoted-back reply would carry — must NOT be resolved to that id, so the collapse-rescue
	// (attribute.go's threading of selfCited into attributeByArgmax) has nothing to rescue with, and a
	// genuinely unrelated question (content-fallback collapses to zero candidates, same shape as
	// TestAttributeByArgmax_QuestionEntityGuard_UnrelatedContentIsRefused) is refused exactly as if no
	// self-citation had ever been proposed.
	admitted := []knowledge.Chunk{
		{ID: "targetid", Text: "Valve A opens at 300 psi."},
	}
	proposed := []proposedClaim{
		{Text: "Valve A opens at 300 psi.", Citations: []string{"please see targetid for details"}, Class: "measured"},
	}
	e := &verbEngine{}
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "how many soldiers were needed", nil)
	// Citations only, matching TestAttribute_SelfCitationWithNoBackingCandidate_Discarded's own pattern
	// above: Class is not attribute()'s to downgrade (AssembleAnswer is the served-class authority,
	// per envClass's own doc comment) — this claim's proposed Class stays whatever the model said until
	// then, same as any other discarded-citation claim at this layer.
	if len(got[0].Citations) != 0 {
		t.Fatalf("a citation string that MENTIONS an id without NAMING it (not the bare id, not this "+
			"package's own [id] label) must not be rescued from a genuinely unrelated content-fallback "+
			"collapse — got %v", got[0].Citations)
	}
}

func TestAttribute_CollapseRescue_ExactNameIsRescued(t *testing.T) {
	// The positive control for the test above: a self-citation that IS the bare admitted id (a genuine
	// NAME, not a mention) still gets its one independent shot at Tier 3 when content-fallback would
	// otherwise collapse the pool to zero — this is 24VSUB-P1's actual fix, and this test is what keeps
	// the strict-naming check above from also silently disabling the rescue entirely.
	admitted := []knowledge.Chunk{
		{ID: "targetid", Text: "Valve A opens at 300 psi."},
	}
	proposed := []proposedClaim{
		{Text: "Valve A opens at 300 psi.", Citations: []string{"targetid"}, Class: "measured"},
	}
	e := &verbEngine{}
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", "how many soldiers were needed", nil)
	if len(got[0].Citations) != 1 || got[0].Citations[0] != "targetid" {
		t.Fatalf("an EXACT self-cited name must still be rescued from a content-fallback collapse and "+
			"independently reconfirmed by the real Tier-3 scorer, got %v", got[0].Citations)
	}
	if got[0].Class != string(envelope.Measured) {
		t.Fatalf("expected class measured, got %q", got[0].Class)
	}
}

func TestAttribute_PremiseMismatch_WiredEndToEnd(t *testing.T) {
	// 24RETR-P4 Phase 2b: confirms questionPremiseMismatch is actually reached through attribute()'s
	// real call path, not just correct in isolation — verif-premisemismatch-02's real shape (a
	// question asking for GCHQ's budget outturn, a claim that genuinely entails a real chunk but
	// answers with a staff headcount instead). The chunk-backing checks (entityGuard, numericGuard,
	// entailment) would all correctly PASS this claim — GCHQ is named in both, the numbers agree,
	// it's a real, accurate restatement of the chunk's content — so a citation reaching this test
	// proves the premise-mismatch gate, specifically, is what drops it, not an upstream check.
	// "ISC expenditure annex" is included in the chunk text itself so the PRE-EXISTING question-entity
	// guard (Phase 2's own v1.1, wired earlier in this same function) passes both entities the question
	// names (GCHQ, ISC) — isolating this test to the premise-mismatch gate specifically, not a mixture
	// of two different gates each independently capable of dropping the citation.
	claimText := "GCHQ had 68 staff in the Senior Civil Service (SCS) grade, out of a total staff headcount of 5,988."
	admitted := []knowledge.Chunk{
		{ID: "gchq-staff", Text: "ISC expenditure annex. " + claimText},
	}
	proposed := []proposedClaim{
		{Text: claimText, Class: "ungrounded"},
	}
	e := &verbEngine{}
	question := "What was GCHQ's total budget outturn for 2016/17, per the ISC's expenditure annex?"
	got, _ := e.attribute(context.Background(), nil, proposed, admitted, "", question, nil)
	if len(got[0].Citations) != 0 {
		t.Fatalf("expected the premise-mismatch gate to drop this citation (money asked, headcount given), got %v", got[0].Citations)
	}
	if got[0].Class == string(envelope.Measured) {
		t.Fatalf("expected class NOT measured after the premise-mismatch gate fires, got %q", got[0].Class)
	}
}
