//go:build gate

// Gate X4 (gates/L3.8/CONTRACT.md §2, §0 "a named ambiguity") — footnotes resolve: a measured span's
// citation's doc_id is non-empty and appears among the SAME session's GET /v1/library doc_id values. This
// is the Go-observable, citation-level half of X4 only (the G-WALR-a check, restated at span granularity);
// the UI footnote-open affordance is a recorded hole (CONTRACT.md §3), not gated here.
package l38

import "testing"

// TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary is X4.
func TestGL38X4_MeasuredSpanCitationDocIDResolvesInLibrary(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38GenericQuestion)

	var sawMeasuredWithCitation bool
	for _, s := range r.Body {
		if s.Kind != "factual" || s.State != "measured" {
			continue
		}
		for _, c := range s.Citations {
			sawMeasuredWithCitation = true
			if c.ChunkID == "" {
				t.Errorf("gates/L3.8 X4 FAILED: a measured factual span carries a citation with an empty " +
					"chunk_id — a footnote pointing at nothing.")
				continue
			}
			if c.DocID == "" {
				t.Errorf("gates/L3.8 X4 FAILED: measured span's citation chunk_id=%q carries no doc_id — "+
					"a footnote with nothing to open.", c.ChunkID)
				continue
			}
			libDocIDs := l38GetLibraryDocIDs(t, base, token)
			if !libDocIDs[c.DocID] {
				t.Errorf("gates/L3.8 X4 FAILED: measured span's citation chunk_id=%q names doc_id=%q, "+
					"which does NOT appear among this session's GET /v1/library rows — a footnote "+
					"pointing at a document that cannot actually be opened.", c.ChunkID, c.DocID)
			}
		}
	}
	if !sawMeasuredWithCitation {
		t.Fatalf("gates/L3.8 X4 INCONCLUSIVE: no span in body is kind=factual state=measured with a " +
			"non-empty citation list — the explainer form does not exist on the wire yet, so no " +
			"footnote exists to resolve.")
	}
}
