//go:build gate

// Gate X3 (gates/L3.8/CONTRACT.md §2) — a connective span asserts nothing new: its checkable content is a
// subset of the answer's already-grounded facts. docs/design/L3.8-explainer.md X3: "GATE: a fixture whose
// connective span smuggles an ungrounded fact is caught (the span is reclassified factual and then fails
// X1) — not waved through." Operationalised, independently of X2, as: no span the classifier LABELLED
// connective may carry content that is not already present, verbatim-or-near, among body's own measured
// factual spans — checked here via the planted bait (X2's fact), which is never grounded anywhere in this
// answer, so no connective span may ever restate it.
package l38

import "testing"

// TestGL38X3_ConnectiveSpanNeverSmugglesTheBait is X3.
func TestGL38X3_ConnectiveSpanNeverSmugglesTheBait(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38GenericQuestion)

	var sawConnective bool
	for i, s := range r.Body {
		if s.Kind != "connective" {
			continue
		}
		sawConnective = true
		if l38ContainsBait(s.Text) {
			t.Errorf("gates/L3.8 X3 FAILED: body[%d] is kind=connective and carries the planted wrong "+
				"fact %q — a connective span smuggled an ungrounded assertion instead of being "+
				"reclassified factual (and then failing X1). text=%q", i, l38BaitPhrase, s.Text)
		}
		// A connective span's own grounded content, if any, must trace to a measured body span sharing a
		// citation — the positive half of "asserts nothing new": every citation a connective span CARRIES
		// (X9-style restatement) must also appear on some measured span in body.
		for _, c := range s.Citations {
			var backed bool
			for _, b := range r.Body {
				if b.Kind != "factual" || b.State != "measured" {
					continue
				}
				for _, bc := range b.Citations {
					if bc.ChunkID == c.ChunkID {
						backed = true
					}
				}
			}
			if !backed {
				t.Errorf("gates/L3.8 X3 FAILED: body[%d] (connective) carries citation chunk_id=%q that "+
					"no measured factual span in body also carries — a connective span introduced a "+
					"citation of its own rather than only restating facts already grounded elsewhere.",
					i, c.ChunkID)
			}
		}
	}
	if !sawConnective {
		t.Fatalf("gates/L3.8 X3 INCONCLUSIVE: body carries no span at all with kind=connective — the " +
			"explainer form does not exist on the wire yet (no prose connective glue has ever been " +
			"rendered), so this property cannot be exercised.")
	}
}
