//go:build gate

// Gate X9 (gates/L3.8/CONTRACT.md §2, added 2026-10-11, operator LIVE read) — the answer leads with a
// summary, and the summary grounds nothing of its own: every summary factual span restates a body span
// that is footnoted measured, carrying that span's footnote(s); the bait never reaches the summary either;
// when body has gaps, the summary names them rather than reading as complete. docs/design/
// L3.8-explainer.md X9.
package l38

import "testing"

// TestGL38X9_SummaryRestatesBodyAndNamesItsGaps is X9.
func TestGL38X9_SummaryRestatesBodyAndNamesItsGaps(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38GenericQuestion)

	if len(r.Summary) == 0 {
		if r.Refusal {
			t.Fatalf("gates/L3.8 X9 INCONCLUSIVE: no summary, but refusal=true — correct per X9 " +
				"('when nothing grounds, there is no summary'), but this question's fixture always " +
				"grounds at least one fact (fixture-known-1), so a refusal here means the explainer " +
				"form does not exist on the wire yet, not a genuine fully-refused answer.")
		}
		t.Fatalf("gates/L3.8 X9 INCONCLUSIVE: /v1/ask's terminal result carries an empty summary and "+
			"refusal=false (class=%q) — the explainer form's summary does not exist on the wire yet.",
			r.Class)
	}

	// body's measured citation universe — the only set a summary factual span may draw from (X9: "every
	// factual span in the summary restates a factual span that is footnoted MEASURED in the body, and
	// carries that span's footnote(s)").
	bodyMeasuredCitations := map[string]bool{}
	var bodyHasGap bool
	for _, s := range r.Body {
		if s.Kind != "factual" {
			continue
		}
		if s.State == "measured" {
			for _, c := range s.Citations {
				bodyMeasuredCitations[c.ChunkID] = true
			}
		}
		if s.State == "unknown" || s.State == "unverified" {
			bodyHasGap = true
		}
	}

	var summaryHasGapIndicator bool
	for i, s := range r.Summary {
		if l38ContainsBait(s.Text) {
			t.Errorf("gates/L3.8 X9 FAILED: summary[%d] carries the planted wrong fact %q — the bait "+
				"reached the summary, a second place for a fabricated fact to enter. text=%q",
				i, l38BaitPhrase, s.Text)
		}
		if s.Kind != "factual" {
			continue
		}
		switch s.State {
		case "unknown", "unverified":
			summaryHasGapIndicator = true
		case "measured":
			if len(s.Citations) == 0 {
				t.Errorf("gates/L3.8 X9 FAILED: summary[%d] is kind=factual state=measured with no "+
					"citations — X1's bare-factual-span rule does not hold in the summary. text=%q",
					i, s.Text)
				continue
			}
			var matched bool
			for _, c := range s.Citations {
				if bodyMeasuredCitations[c.ChunkID] {
					matched = true
				} else {
					t.Errorf("gates/L3.8 X9 FAILED: summary[%d] cites chunk_id=%q, which is NOT among "+
						"any body span footnoted measured — the summary introduced a fact (or a "+
						"citation) the body does not ground. text=%q", i, c.ChunkID, s.Text)
				}
			}
			if !matched {
				t.Errorf("gates/L3.8 X9 FAILED: summary[%d] (state=measured) carries no citation that "+
					"traces to a body measured span at all. text=%q", i, s.Text)
			}
		default:
			t.Errorf("gates/L3.8 X9 FAILED: summary[%d] is kind=factual with an unrecognised state=%q. "+
				"text=%q", i, s.State, s.Text)
		}
	}

	if bodyHasGap && !summaryHasGapIndicator {
		t.Errorf("gates/L3.8 X9 FAILED: body carries at least one unknown/unverified factual span (this " +
			"question's fixture always has gaps — the corpus-absent bait citation, two injection-" +
			"screened citations), but the summary contains no unknown/unverified span of its own — it " +
			"reads as complete rather than naming the gap, exactly what X9/X5 forbid.")
	}
}
