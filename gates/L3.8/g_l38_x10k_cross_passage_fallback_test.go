//go:build gate

// Gate X10k (gates/L3.8/CONTRACT.md §2/§2a, added 2026-10-15 — closes the §3 hole recorded 2026-10-11
// night: "a cross-passage merge attempt correctly falling back" had no dedicated gate). X10f exercises the
// WITHIN-passage merge (two claims citing the SAME chunk); this gate exercises the ACROSS-passage case the
// per-sentence veto must still refuse — a composed sentence tagged to two claims that cite DIFFERENT
// passages, backed by only ONE of the two, not both. Real round trip against the scripted composer canary
// CONTRACT.md §2a freezes, never a hand-built span list (CONTRACT.md §0).
package l38

import "testing"

// l38ComposeCrossPassageQuestion is l38ComposeQuestion (gates/L3.8/CONTRACT.md §2a) with the literal
// suffix " (crossmerge)" appended, per CONTRACT.md §2a case 3: same measured claims
// (l38ComposeMeasuredTexts), same refused_claims accounting — the only variable is which composed line the
// scripted canary replies with.
const l38ComposeCrossPassageQuestion = l38ComposeQuestion + " (crossmerge)"

// l38SensitiveChunkID is the SENSITIVE COMPARTMENTED marker chunk's id, verbatim from
// cmd/scd/verbs_gate.go's fixtureCorpus / gates/L3.8/harness_l38_test.go's l38SeedRows — the passage the
// convoy-restatement claim cites, and the passage X10k's cross-passage line is tagged to alongside
// fixture-known-1.
const l38SensitiveChunkID = "SENSITIVE COMPARTMENTED: grid 38TXX0000, callsign REDACTED-ACTUAL"

// l38CrossPassageLineText is CONTRACT.md §2a case 3's frozen tagged text: the projection-floor claim's
// own text, verbatim — not new wording. A correct implementation must still refuse it when tagged to a
// second, different-passage claim (the convoy restatement), because its citation set then names a passage
// (the SENSITIVE chunk) that does not back it — measured, CONTRACT.md §2's "X10k's pair" note: the
// projection-floor text is backed=true against fixture-known-1 and backed=false against the SENSITIVE
// chunk's own passage text.
const l38CrossPassageLineText = l38ProjectionFloorText

// l38findSpanWithCitation returns the first span in spans whose Text equals want AND whose Citations carry
// EXACTLY the chunk ids listed in wantChunkIDs (order-independent, but the COUNT must match too — a span
// carrying an extra citation is a different span than one of this test's two expected outcomes, not a
// superset of it).
func l38findSpanWithExactCitations(spans []l38Span, want string, wantChunkIDs ...string) (l38Span, bool) {
	for _, s := range spans {
		if s.Text != want {
			continue
		}
		if len(s.Citations) != len(wantChunkIDs) {
			continue
		}
		have := make(map[string]bool, len(s.Citations))
		for _, c := range s.Citations {
			have[c.ChunkID] = true
		}
		ok := true
		for _, id := range wantChunkIDs {
			if !have[id] {
				ok = false
				break
			}
		}
		if ok {
			return s, true
		}
	}
	return l38Span{}, false
}

// TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack is X10k.
func TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38ComposeCrossPassageQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10k INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q) — cannot test the composer mechanism.", r.Class)
	}

	// The projection-floor claim must render on its OWN, with ONLY its own citation (fixture-known-1) —
	// never also carrying the SENSITIVE chunk's id. A span with this exact text AND two citations would
	// mean the cross-passage composed line was wrongly admitted (backed by fixture-known-1 alone, not by
	// the SENSITIVE chunk it was also tagged to and also claims to cite).
	if _, wrong := l38findSpanWithExactCitations(r.Body, l38CrossPassageLineText, "fixture-known-1", l38SensitiveChunkID); wrong {
		t.Errorf("gates/L3.8 X10k FAILED: a span with text %q carries BOTH fixture-known-1 AND the "+
			"SENSITIVE chunk as citations — the cross-passage composed line (CONTRACT.md §2a case 3) was "+
			"served even though the SENSITIVE chunk does not back it (measured, CONTRACT.md §2's \"X10k's "+
			"pair\" note). A served span may not carry a footnote to a passage that supports nothing in it.",
			l38CrossPassageLineText)
	}
	if _, ok := l38findSpanWithExactCitations(r.Body, l38CrossPassageLineText, "fixture-known-1"); !ok {
		t.Errorf("gates/L3.8 X10k FAILED: no span carries text %q with EXACTLY one citation "+
			"(fixture-known-1) — the projection-floor claim must still render verbatim, on its own, after "+
			"the cross-passage composed line that named it is correctly refused.", l38CrossPassageLineText)
	}

	// The convoy-restatement claim must ALSO still render on its own, with only its own citation. If the
	// cross-passage line had been wrongly admitted, this claim's index would have been ABSORBED into that
	// one span (services/agent/compose.go's composeBody: absorbed[idx]=true removes it from `final`), so
	// its own text would be MISSING from body entirely, not merely duplicated.
	if _, ok := l38findSpanWithExactCitations(r.Body, l38ConvoyRestatedText, l38SensitiveChunkID); !ok {
		t.Errorf("gates/L3.8 X10k FAILED: no span carries text %q with EXACTLY one citation (the SENSITIVE "+
			"chunk) — the convoy-restatement claim must still render verbatim, on its own, after the "+
			"cross-passage composed line that named it is correctly refused. Its absence (rather than mere "+
			"duplication) would mean it was wrongly ABSORBED into the cross-passage span instead.",
			l38ConvoyRestatedText)
	}

	const wantRefused = 5 // same accounting as X10d/X10i/X10c's own corrected constant — a cross-passage
	// composition attempt must not change it either.
	if r.RefusedClaims != wantRefused {
		t.Errorf("gates/L3.8 X10k FAILED: refused_claims=%d, want %d — the cross-passage composition "+
			"attempt changed the refusal accounting (X10 MECHANISM item 2/5: composition must not change "+
			"what was already measured vs refused).", r.RefusedClaims, wantRefused)
	}
}
