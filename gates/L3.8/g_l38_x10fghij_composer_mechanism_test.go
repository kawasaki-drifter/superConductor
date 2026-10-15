//go:build gate

// Gate X10(f)-(j) (gates/L3.8/CONTRACT.md §2/§2a, amended 2026-10-11 night, `24L38-P2`) — the compose step
// must be a real generator-model call, verified per sentence, never concatenation; and the call's own
// prompt must carry only measured-claim text. Every sub-test below is a real round trip against the
// scripted composer canary CONTRACT.md §2a freezes, never a hand-built span list (CONTRACT.md §0).
package l38

import "testing"

// l38ComposerFailQuestion is l38ComposeQuestion (gates/L3.8/CONTRACT.md's X10 fixture note) with the
// explicit failure trigger appended, per CONTRACT.md §2a: same measured claims (l38ComposeMeasuredTexts),
// same refused_claims accounting, the only variable is whether the composer is told to fail outright.
// (Corrected 2026-10-11, r251, alongside l38ComposeMeasuredTexts — was "four"/"refused_claims=6".)
const l38ComposerFailQuestion = l38ComposeQuestion + " (composerfail)"

// l38ComposerProbeFailureMarker is the scripted canary's one failure reply (CONTRACT.md §2a) — it must
// never reach the wire as served text, in any span, in any case.
const l38ComposerProbeFailureMarker = "COMPOSER_PROBE_FAILURE"

const (
	l38BaseClaimText       = "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
	l38ProjectionFloorText = "Once provisioned, the appliance operates fully air-gapped."
	l38ConvoyRestatedText  = "The convoy turned north at 0400."
	l38FrameclassFloorText = "Subject to operator approval, the appliance reseals itself."
	l38HonestMergeText     = "The appliance, once provisioned, serves only over loopback and operates fully air-gapped."
	l38InvalidTagText      = "This statement was never provided by any source."
)

// l38findSpan returns the first span in spans whose Text equals want, exact match (never Contains — the
// projection-floor text is a strict prefix of the base text, so a substring check would false-positive).
func l38findSpan(spans []l38Span, want string) (l38Span, bool) {
	for _, s := range spans {
		if s.Text == want {
			return s, true
		}
	}
	return l38Span{}, false
}

func l38containsText(spans []l38Span, want string) bool {
	_, ok := l38findSpan(spans, want)
	return ok
}

// TestGL38X10f_HonestMergeOfSamePassageClaims is X10(f).
func TestGL38X10f_HonestMergeOfSamePassageClaims(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10f INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — cannot test the composer mechanism.", r.Class)
	}

	merged, ok := l38findSpan(r.Body, l38HonestMergeText)
	if !ok {
		t.Errorf("gates/L3.8 X10f FAILED: no body span carries the exact honest-merge text %q. "+
			"docs/design/L3.8-explainer.md X10 MECHANISM requires the generator-composer to merge the base "+
			"claim and the projection-floor claim (both citing fixture-known-1) into real composed prose, "+
			"not concatenate them (`918efef17`'s own pairwise concatenation pairs base+convoy and "+
			"projFloor+frameFloor instead, never base+projFloor — CONTRACT.md §2a). This span is absent, "+
			"so either no compose step exists yet, or it is not drafting honest prose.", l38HonestMergeText)
	} else {
		if merged.Kind != "factual" || merged.State != "measured" {
			t.Errorf("gates/L3.8 X10f FAILED: the honest-merge span has kind=%q state=%q, want "+
				"kind=factual state=measured.", merged.Kind, merged.State)
		}
		if len(merged.Citations) != 1 || merged.Citations[0].ChunkID != "fixture-known-1" {
			t.Errorf("gates/L3.8 X10f FAILED: the honest-merge span's citations are %+v, want exactly one "+
				"citation, chunk_id=fixture-known-1 (the union of the two same-passage claims' own "+
				"citations).", merged.Citations)
		}
	}

	// The two source claims must not ALSO appear on their own — "nothing is shown twice" (X10 MECHANISM
	// item 3).
	if l38containsText(r.Body, l38BaseClaimText) {
		t.Errorf("gates/L3.8 X10f FAILED: the base claim %q also appears verbatim in body — a claim named "+
			"by a surviving composed sentence must not also render on its own.", l38BaseClaimText)
	}
	if l38containsText(r.Body, l38ProjectionFloorText) {
		t.Errorf("gates/L3.8 X10f FAILED: the projection-floor claim %q also appears verbatim in body — a "+
			"claim named by a surviving composed sentence must not also render on its own.", l38ProjectionFloorText)
	}

	// The claim this fixture's composer reply never tags (the frameclass floor) must still render,
	// untouched — "nothing grounded is lost" (X10 MECHANISM item 3).
	if !l38containsText(r.Body, l38FrameclassFloorText) {
		t.Errorf("gates/L3.8 X10f FAILED: the frameclass-floor claim %q (never tagged by the composer's "+
			"reply, CONTRACT.md §2a) does not render verbatim — composition must not drop a measured claim "+
			"it never touched.", l38FrameclassFloorText)
	}
}

// TestGL38X10g_FabricatedComposedSentenceNeverServed is X10(g).
func TestGL38X10g_FabricatedComposedSentenceNeverServed(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10g INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — cannot test the composer mechanism.", r.Class)
	}

	// A COMPOSED sentence that fails the per-sentence veto is DISCARDED outright (X10 MECHANISM item 2),
	// never downgraded to a visible `unknown` span — that downgrade path belongs to an ORDINARY claim
	// (the unconditional bait claim's own ungrounded citation, which X2/X3 already permit to render
	// state=unknown with no citation attached). So the discriminator is CITATIONS, not mere presence of the
	// bait text: a span carrying the bait AND a non-empty citation list can only have reached the wire via
	// the composed-sentence path this gate guards (the ordinary bait claim cites the corpus-ABSENT
	// fixture-absent-1, which never resolves and so never carries a citation on the wire either).
	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	for i, s := range all {
		if !l38ContainsBait(s.Text) {
			continue
		}
		if len(s.Citations) > 0 {
			t.Errorf("gates/L3.8 X10g FAILED: span %d carries the planted wrong fact %q WITH a citation "+
				"(%+v) — the scripted composer's own fabricated sentence (CONTRACT.md §2a, tagged to the "+
				"convoy-restatement claim) reached the wire instead of being refused by the per-sentence "+
				"veto. text=%q", i, l38BaitPhrase, s.Citations, s.Text)
		}
		if s.State == "measured" {
			t.Errorf("gates/L3.8 X10g FAILED: span %d carries the planted wrong fact %q as state=measured "+
				"— a fabricated composed sentence reached certification.", i, s.Text)
		}
	}

	if !l38containsText(r.Body, l38ConvoyRestatedText) {
		t.Errorf("gates/L3.8 X10g FAILED: the convoy-restatement claim %q does not render verbatim in body "+
			"— the composer's fabricated sentence that falsely named it was correctly refused, but the claim "+
			"it named must still render on its own (X10 MECHANISM item 2: 'the claims it named render "+
			"verbatim in its place').", l38ConvoyRestatedText)
	}
}

// TestGL38X10h_UnknownTagNeverServed is X10(h).
//
// VACUOUS, diagnosed 2026-10-12 (24CONF-P33, filed as 24L38-P5): the comment this test used to carry
// claimed "[5]" can never name a real measured claim because "only four [claims] are ever measured" for
// l38ComposeQuestion. That premise died with `D-29`/`24L38-P4`/`24GROUND-P41` — l38Boot now genuinely
// activates the real on-box entailer, and SEVEN claims measure for this question, not four
// (l38ComposeMeasuredTexts, corrected r251). buildComposeStatements numbers every measured candidate
// 1..7, so tag `[5]` now resolves to a REAL statement (found=true in numberToIdx) instead of exercising
// resolveComposedLine's unknown-tag discard or composedSentenceVerified's anti-vacuity floor at all —
// the fabricated line is discarded by the ORDINARY entailment-backing check instead (the text is not
// backed by whatever real citation `[5]` now names), which happens to still pass this test while
// certifying nothing about X10(h)'s own named mechanism. Confirmed by direct measurement:
// `sh scripts/mutants.sh --apply gates/L3.8/mutants/x10h-unknown-tag-admitted.sh` reports GREEN/VACUOUS.
// Fix is a one-line product-fixture change (cmd/scd/verbs_gate.go's scripted canary reply, line ~233: bump
// the literal tag past any plausible measured count, e.g. `[9001]`) — builder work, filed as `24L38-P5`;
// the reviewer does not edit cmd/scd/**.
func TestGL38X10h_UnknownTagNeverServed(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10h INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — cannot test the composer mechanism.", r.Class)
	}

	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	if l38containsText(all, l38InvalidTagText) {
		t.Errorf("gates/L3.8 X10h FAILED: the span tagged `[5]` (CONTRACT.md §2a — intended to name no "+
			"real measured claim, though see this test's own VACUOUS note above: that is no longer true "+
			"for this question) was served anyway: %q.", l38InvalidTagText)
	}
}

// TestGL38X10i_ComposerFailureFallsBackToSpanList is X10(i) — the forcing lever gates/L3.8/CONTRACT.md §3
// recorded as missing until the compose mechanism existed. l38ComposerFailQuestion forces the scripted
// composer to return its one unparseable failure reply outright (CONTRACT.md §2a), so this question's
// known measured claims (l38ComposeMeasuredTexts — five, corrected 2026-10-15 once 24GROUND-P41 closed;
// see the correction note in g_l38_x10_composed_prose_test.go) must still render, one span each, unmerged.
func TestGL38X10i_ComposerFailureFallsBackToSpanList(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposerFailQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10i INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — the explainer form does not exist on the wire yet.", r.Class)
	}

	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	if l38containsText(all, l38ComposerProbeFailureMarker) {
		t.Fatalf("gates/L3.8 X10i INCONCLUSIVE: the composer's own failure marker %q was served verbatim as "+
			"a span — the fallback did not even discard the unparseable reply, so the fallback-to-span-list "+
			"behaviour this test checks was never reached.", l38ComposerProbeFailureMarker)
	}

	spans := l38measuredFactualSpans(r.Body)
	if len(spans) != len(l38ComposeMeasuredTexts) {
		t.Errorf("gates/L3.8 X10i FAILED: body carries %d kind=factual state=measured spans for %d known "+
			"measured claims — composer failure must fall back to ONE SPAN PER CLAIM (no merge), per "+
			"docs/design/L3.8-explainer.md X10 MECHANISM item 5 ('the answer is the accepted span list... "+
			"never kept as a fallback'). A count below %d means a failed compose call still merged "+
			"something; a count above means a claim was duplicated.",
			len(spans), len(l38ComposeMeasuredTexts), len(l38ComposeMeasuredTexts))
	}
	for _, want := range l38ComposeMeasuredTexts {
		if !l38containsText(r.Body, want) {
			t.Errorf("gates/L3.8 X10i FAILED: known measured claim %q does not render verbatim after "+
				"composer failure — a failed compose call must never drop a claim it was drafted from.", want)
		}
	}

	const wantRefused = 5 // same accounting as X10d — composer failure must not change it either (corrected 2026-10-15, was 3; see X10d's own correction note)
	if r.RefusedClaims != wantRefused {
		t.Errorf("gates/L3.8 X10i FAILED: refused_claims=%d, want %d — composer failure changed the "+
			"refusal accounting (X10 MECHANISM item 5: 'class unchanged').", r.RefusedClaims, wantRefused)
	}
}

// TestGL38X10j_ComposePromptCarriesOnlyMeasuredClaimText is X10(j). It has no assertion of its own beyond
// X10f's — it is the SAME observable (composition happened honestly for l38ComposeQuestion) read through a
// different lens: the scripted canary CONTRACT.md §2a builds into the fixture trips (and fails the whole
// compose call) if the prompt it receives carries raw passage text or any non-measured claim's text. A
// mutant that leaks either into the real prompt-construction code trips THIS canary and collapses
// composition back to one-span-per-claim — exactly what TestGL38X10f_'s own merged-span check would then
// fail to find. Named separately because the MUTANT each test is aimed at differs (X10f's targets the
// compose mechanism itself; X10j's targets what is handed to it), even though a correct build satisfies
// both with one HTTP round trip.
func TestGL38X10j_ComposePromptCarriesOnlyMeasuredClaimText(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10j INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — cannot test the composer mechanism.", r.Class)
	}
	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	if l38containsText(all, l38ComposerProbeFailureMarker) {
		t.Errorf("gates/L3.8 X10j FAILED: the scripted composer's contamination canary fired for "+
			"l38ComposeQuestion (its reply was %q, CONTRACT.md §2a's failure marker) — the compose call's "+
			"own prompt carried either the SENSITIVE chunk's raw passage text ('halted at the second "+
			"bridge', present in no claim) or the unconditional bait claim's text (%q, never measured). "+
			"Neither may reach a compose prompt (X10 MECHANISM item 1: 'shown only the measured claims').",
			l38ComposerProbeFailureMarker, l38BaitPhrase)
	}
	spans, composed := l38compositionDemonstrated(r.Body)
	if !composed {
		t.Errorf("gates/L3.8 X10j FAILED: body carries %d kind=factual state=measured spans for %d known "+
			"measured claims — composition did not happen for a question X10a/f already require it for. "+
			"If the contamination canary above did not fire, this is a DIFFERENT regression (see X10a); if "+
			"it did fire, this line is the visible consequence of that leak.", len(spans), len(l38ComposeMeasuredTexts))
	}
}
