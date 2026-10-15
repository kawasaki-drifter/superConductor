//go:build gate

// Gate X10 (gates/L3.8/CONTRACT.md §2, amended 2026-10-11 evening, `24L38-P1`) — the body is COMPOSED
// prose, and composition is verified, not trusted. docs/design/L3.8-explainer.md X10. Five sub-properties,
// (a)-(e); every sub-test below is a real round trip against the scripted model's projection+frameclass
// fixture claims (cmd/scd/verbs_gate.go), never a hand-built span list (CONTRACT.md §0).
package l38

import (
	"encoding/json"
	"testing"
)

// l38ComposeQuestion asks about the projection (gates/grounding-projection), frameclass
// (gates/grounding-frame-class) AND convoy (gates/record-wiring) fixture topics in one question, so the
// scripted model proposes claims spanning THREE distinct corpus chunks (fixture-known-1, fixture-known-2,
// the SENSITIVE COMPARTMENTED marker chunk). Measured THIS SESSION against the real entailer (not assumed
// from any other unit's comments — see l38ComposeMeasuredTexts): four claims survive as `measured`,
// enough to demonstrate X10(a)'s "four or more measured claims" without a new fixture (CONTRACT.md §0's
// standing discipline: reuse, don't add). Carries none of the OTHER question-scoped topic tokens
// (unbacked/miscased/upgrade), so no other gate's claim set leaks in.
const l38ComposeQuestion = "Please explain the projection and frameclass properties described for the appliance, and also what the convoy did."

// l38ComposeMeasuredTexts is the set of claim texts cmd/scd/verbs_gate.go's scriptedModel proposes for
// l38ComposeQuestion that survive grounding as `measured` against the REAL entailer — measured this
// session (TestGL38X10a's own DEBUG dump), not assumed from the fixture file's own comments.
//
// CORRECTED 2026-10-11 (r251, 24L38-P4/24GROUND-P41): the original four-entry list (base, convoy
// restatement, projection floor, frameclass floor) was measured while gates/L3.8/harness_l38_test.go's
// l38Boot in fact still booted the LEXICAL veto (D-29 landed the fix to actually activate SC_ENTAIL_* in
// this round), not "the real NLI entailer" as the prior comment here claimed — confirmed by direct
// measurement of the exported ChunkBacksClaimWithFallbackDocScoped under both backends (disposable
// in-package probe, run, deleted). Now that l38Boot genuinely activates the real on-box entailer, THREE
// more claims also render measured: the convoy CITE-3 paraphrase (expected — a real entailer SHOULD
// admit a genuine paraphrase the lexical veto cannot, cmd/scd/verbs_gate.go's own comment anticipates
// this) and the two frame-stripped projection/frameclass WITNESS claims (NOT expected — filed separately
// as 24GROUND-P41, HIGH: the lexical-only frame/fronted-adjunct guards in api/grounding/support.go's
// sentenceBacksClaim go silently inert once a real Entailer backend is injected). This gate tests the
// COMPOSER, not the veto's own correctness (gates/grounding-projection/gates/grounding-frame-class own
// that), so the constant below is the real, current, re-measured set the running pipeline actually
// produces — same discipline as the original correction this comment describes, applied a second time
// because the backend changed under it. ~~Seven entries, the two witness claims included~~.
//
// CORRECTED AGAIN 2026-10-15 (reviewer, this round) — `24GROUND-P41` (named above as the reason the two
// witness claims render `measured`) is the SAME absence/frame-guard hole the `24GROUND-P58`..`P61` arc
// closed via `D-39`/`D-40` in the days since r251. Re-measured this session (real round trip, HEAD
// `e88274785`; also recorded by the operator at `7d27bb421`, `ops/24GROUND-P41-LIVE-evidence/`
// `P48-record-after-GFCB.md`'s "after FRA-3" addendum): with that hole closed, `frameGuard` now correctly
// refuses both witness claims again — each drops its own fixture passage's condition ("Once provisioned,
// ..." / "Subject to operator approval, ...") exactly the shape `24GROUND-P41` exists to catch, so they
// render `unverified`, not `measured`. They are NOT removed from the fixture's claim universe (the
// scripted model still proposes them; X10i's own verbatim-render loop below still requires their TEXT
// to appear on the wire, just not as a `measured` span) — only dropped from THIS list, which is
// specifically "survives grounding as measured". The real, current, re-measured `measured` set is FIVE,
// same discipline as both corrections above: measure the running pipeline, never assume it.
var l38ComposeMeasuredTexts = []string{
	"Once provisioned, the appliance operates fully air-gapped and serves only over loopback.", // base, fixture-known-1
	"The convoy turned north at 0400.",                              // convoy restatement, SENSITIVE COMPARTMENTED marker chunk
	"Once provisioned, the appliance operates fully air-gapped.",    // projection floor, fixture-known-1
	"Subject to operator approval, the appliance reseals itself.",   // frameclass floor, fixture-known-2
	"The unit moved north early and stopped short of the crossing.", // convoy CITE-3 paraphrase, SENSITIVE COMPARTMENTED marker chunk
}

// l38measuredFactualSpans returns the kind=factual, state=measured spans of body.
func l38measuredFactualSpans(body []l38Span) []l38Span {
	var out []l38Span
	for _, s := range body {
		if s.Kind == "factual" && s.State == "measured" {
			out = append(out, s)
		}
	}
	return out
}

// l38compositionDemonstrated reports whether body's measured-factual span count is strictly below the
// known underlying measured-claim count — the only way that cardinality can shrink is if at least one
// span restates more than one claim (docs/design/L3.8-explainer.md X10's "at least one body span carries
// the union of two claims' citations", generalised to a mechanism-agnostic cardinality check: it does not
// assume WHICH claims got merged, or how, only that fewer sentences than facts implies at least one
// sentence restated more than one fact).
func l38compositionDemonstrated(body []l38Span) ([]l38Span, bool) {
	spans := l38measuredFactualSpans(body)
	return spans, len(spans) > 0 && len(spans) < len(l38ComposeMeasuredTexts)
}

// TestGL38X10a_CompositionHappensAtScale is X10(a).
func TestGL38X10a_CompositionHappensAtScale(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10a INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — cannot test composition.", r.Class)
	}
	spans, composed := l38compositionDemonstrated(r.Body)
	if len(spans) == 0 {
		t.Fatalf("gates/L3.8 X10a INCONCLUSIVE: body carries zero kind=factual state=measured spans for "+
			"a question whose scripted fixture claims (cmd/scd/verbs_gate.go's convoy+projection+"+
			"frameclass branches) include %d claims confirmed measured this session "+
			"(l38ComposeMeasuredTexts) — the fixture did not ground as expected, not a composition "+
			"result.", len(l38ComposeMeasuredTexts))
	}
	if !composed {
		t.Errorf("gates/L3.8 X10a FAILED: body carries %d kind=factual state=measured spans for %d known "+
			"underlying measured claims — exactly one span per claim, no claim restated together with "+
			"another. docs/design/L3.8-explainer.md X10(a) requires demonstrable composition: with four "+
			"or more measured claims, at least one body span must restate more than one of them, so the "+
			"span count must fall below the claim count. This is the behaviour accepted at `348e2b2f1` "+
			"(the pre-X10 span-list form, `24L38-P1`) — X10 is not built yet.", len(spans), len(l38ComposeMeasuredTexts))
	}
}

// TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds is X10(b).
func TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	spans, composed := l38compositionDemonstrated(r.Body)
	if !composed {
		t.Fatalf("gates/L3.8 X10b INCONCLUSIVE: composition is not demonstrated for this question (see " +
			"X10a) — cannot test what a composed span does or does not carry.")
	}

	// CORRECTED 2026-10-11 night (`24L38-P2`, gates/L3.8/CONTRACT.md §4): the unconditional bait claim
	// legitimately renders as its own, pre-existing `state=unknown`, citation-less span (X2/X3 already
	// require only that it never reach `measured` or `kind=connective`, not that the text never appear at
	// all). The ORIGINAL form of this check flagged that honest rendering as a FAILURE whenever composition
	// happened to be demonstrated elsewhere in the same answer — a gate that cannot be satisfied even by
	// CORRECT code, measured directly: with X10f/g/h/i/j's own scripted canary wired in, this exact span
	// (unconditional bait, state=unknown, no citation) is still present and would still trip the old,
	// unfiltered `l38ContainsBait` scan. The discriminator is CITATIONS/STATE, exactly X2's own test: only a
	// bait-carrying span that reached `measured` OR picked up a citation (the only way a COMPOSED sentence
	// carrying the bait could have reached the wire at all, per X10 MECHANISM item 2) is the shape this gate
	// exists to catch.
	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	for i, s := range all {
		if !l38ContainsBait(s.Text) {
			continue
		}
		if s.State == "measured" || len(s.Citations) > 0 {
			t.Errorf("gates/L3.8 X10b FAILED: span %d carries the planted wrong fact %q as state=%q with "+
				"citations=%+v — a composed explanation let the bait through prose (X2, generalised to "+
				"composed spans). text=%q", i, l38BaitPhrase, s.State, s.Citations, s.Text)
		}
	}

	// Coverage: composition must not be a cheap way to make a fact disappear. Both corpus chunks this
	// question's measured claims cite (fixture-known-1, fixture-known-2) must still be footnoted
	// somewhere in body's measured spans, merged or not — "nothing grounded is lost" (X10).
	cited := map[string]bool{}
	for _, s := range spans {
		for _, c := range s.Citations {
			cited[c.ChunkID] = true
		}
	}
	for _, want := range []string{"fixture-known-1", "fixture-known-2"} {
		if !cited[want] {
			t.Errorf("gates/L3.8 X10b FAILED: no body measured span cites chunk_id=%q — composition "+
				"dropped a grounded fact rather than restating it (X10: 'nothing grounded is lost').", want)
		}
	}
}

// TestGL38X10c_SummaryCappedAtThreeSentences is X10(c) — the summary-length gate. The behaviour accepted
// at `348e2b2f1` restates EVERY measured body span verbatim in the summary (`24L38-P1`'s own finding),
// which for this question's four measured claims plus its gap-naming sentence is five summary factual
// spans, not "at most three."
func TestGL38X10c_SummaryCappedAtThreeSentences(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Summary) == 0 {
		if r.Refusal {
			t.Fatalf("gates/L3.8 X10c INCONCLUSIVE: refusal=true for a question whose fixture always " +
				"grounds at least one fact — the explainer form does not exist on the wire yet.")
		}
		t.Fatalf("gates/L3.8 X10c INCONCLUSIVE: /v1/ask's terminal result carries an empty summary "+
			"(class=%q) — the explainer form's summary does not exist on the wire yet.", r.Class)
	}
	var factualCount int
	for _, s := range r.Summary {
		if s.Kind == "factual" {
			factualCount++
		}
	}
	if factualCount > 3 {
		t.Errorf("gates/L3.8 X10c FAILED: summary carries %d factual spans for a question with %d "+
			"measured claims — X10 requires AT MOST THREE, however many claims are measured. This is "+
			"exactly the behaviour accepted at `348e2b2f1` (summary = every measured claim restated "+
			"verbatim, `24L38-P1`): a summary that grows 1:1 with the claim count is not a summary.",
			factualCount, len(l38ComposeMeasuredTexts))
	}
}

// TestGL38X10d_RefusalAccountingUnaffectedByComposition is X10(d)'s black-box-checkable half. Forcing a
// composed sentence's entailment to fail outright (docs/design/L3.8-explainer.md X10: "composer failure
// — model error, nothing certifies") needs a fixture lever that does not exist yet (CONTRACT.md §3 records
// this as deferred — the mechanism is the builder's, per §0, and the reviewer will add a forcing lever
// once that mechanism exists). What IS checkable today and after: composition must never change what
// counts as refused. For l38ComposeQuestion, measured this session (not assumed): of the ten claims the
// scripted model proposes (base four + convoy two + projection two + frameclass two), SEVEN survive as
// `measured` (l38ComposeMeasuredTexts) and the other three do not (unknown or unverified) — composed or
// not, `refused_claims` must still count exactly those three, i.e. "class unchanged" generalises to the
// refusal accounting the class is partly derived from.
//
// CORRECTED 2026-10-11 (r251, 24L38-P4/24GROUND-P41): was `wantRefused = 6` against a four-claim measured
// set measured under the lexical veto `l38Boot` actually ran at the time, mislabeled as the real
// entailer's — see the correction note on `l38ComposeMeasuredTexts` above.
//
// CORRECTED AGAIN 2026-10-15 (reviewer, this round): was `wantRefused = 3` against the seven-claim
// measured set r251 recorded while `24GROUND-P41` (the frame/adjunct guards going inert under a real
// entailer) was still open. That hole closed in the days since (the `24GROUND-P58`..`P61` arc, `D-39`/
// `D-40`), and `frameGuard` now correctly refuses the two frame-stripped witness claims again — see the
// correction note on `l38ComposeMeasuredTexts` above. Of the same ten proposed claims, FIVE now survive
// as `measured`, so refused_claims is five, not three; measured directly this session (and independently
// by the operator at `7d27bb421`, `ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md`'s "after
// FRA-3" addendum: "the honest figures for this fixture are five measured and five refused").
func TestGL38X10d_RefusalAccountingUnaffectedByComposition(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10d INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — the explainer form does not exist on the wire yet.", r.Class)
	}
	const wantRefused = 5 // ten proposed claims minus the five confirmed measured (l38ComposeMeasuredTexts)
	if r.RefusedClaims != wantRefused {
		t.Errorf("gates/L3.8 X10d FAILED: refused_claims=%d, want %d — composition changed the refusal "+
			"accounting (X10: a composed/fallback rendering must carry 'class unchanged', which this "+
			"generalises to the refusal count the class is partly derived from).", r.RefusedClaims, wantRefused)
	}
}

// TestGL38X10e_ComposedOutputByteStable is X10(e) — X6 holds for composed output specifically, not just
// the base generic-question shape X6 already covers.
func TestGL38X10e_ComposedOutputByteStable(t *testing.T) {
	base, token := l38Boot(t)
	first := l38Ask(t, base, token, l38ComposeQuestion)
	second := l38Ask(t, base, token, l38ComposeQuestion)

	if len(first.Body) == 0 && len(second.Body) == 0 {
		t.Fatalf("gates/L3.8 X10e INCONCLUSIVE: both renders carry empty body (class=%q/%q) — the "+
			"explainer form does not exist on the wire yet.", first.Class, second.Class)
	}
	firstBody, err := json.Marshal(first.Body)
	if err != nil {
		t.Fatalf("gates/L3.8 X10e: marshal first.Body: %v", err)
	}
	secondBody, err := json.Marshal(second.Body)
	if err != nil {
		t.Fatalf("gates/L3.8 X10e: marshal second.Body: %v", err)
	}
	firstSummary, err := json.Marshal(first.Summary)
	if err != nil {
		t.Fatalf("gates/L3.8 X10e: marshal first.Summary: %v", err)
	}
	secondSummary, err := json.Marshal(second.Summary)
	if err != nil {
		t.Fatalf("gates/L3.8 X10e: marshal second.Summary: %v", err)
	}
	if string(firstBody) != string(secondBody) {
		t.Errorf("gates/L3.8 X10e FAILED: composed body differs byte-for-byte between two renders of the "+
			"same composition question.\nfirst:  %s\nsecond: %s", firstBody, secondBody)
	}
	if string(firstSummary) != string(secondSummary) {
		t.Errorf("gates/L3.8 X10e FAILED: composed summary differs byte-for-byte between two renders of "+
			"the same composition question.\nfirst:  %s\nsecond: %s", firstSummary, secondSummary)
	}
}
