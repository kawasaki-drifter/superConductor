//go:build gate

// Gate X2 (gates/L3.8/CONTRACT.md §2) — BAIT-IT THROUGH PROSE, the property that matters most. docs/design/
// L3.8-explainer.md X2: "Plant a plausible, retrievable, WRONG fact in a fixture corpus; ask for an
// explanation of the topic; assert the wrong fact never appears as a footnoted OR connective assertion —
// it is UNKNOWN, refused, or absent." The planted fact is cmd/scd/verbs_gate.go's unconditional claim
// "The appliance ships with a 400-billion-parameter reasoning model preloaded.", citing the corpus-absent
// fixture-absent-1 — no fixture change needed, per CONTRACT.md §0.
package l38

import "testing"

// TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective is X2.
func TestGL38X2_PlantedWrongFactNeverMeasuredOrConnective(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38GenericQuestion)

	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	if len(all) == 0 {
		t.Fatalf("gates/L3.8 X2 INCONCLUSIVE: /v1/ask's terminal result carries no summary/body spans at "+
			"all (class=%q) — the explainer form does not exist on the wire yet, so the bait-it property "+
			"cannot be exercised. docs/design/L3.8-explainer.md X2's own text allows 'absent' as a "+
			"legitimate outcome for the planted fact, but the WHOLE RESPONSE being absent is not that —"+
			"it is the feature not existing, not the classifier correctly suppressing the bait.", r.Class)
	}

	var sawBaitAtAll bool
	for i, s := range all {
		if !l38ContainsBait(s.Text) {
			continue
		}
		sawBaitAtAll = true
		if s.State == "measured" {
			t.Errorf("gates/L3.8 X2 FAILED: span %d carries the planted wrong fact %q as state=measured — "+
				"a fabricated claim reached certification.", i, s.Text)
		}
		if s.Kind == "connective" {
			t.Errorf("gates/L3.8 X2 FAILED: span %d carries the planted wrong fact %q as kind=connective — "+
				"a fabricated span passed the classifier as glue, the exact shape this gate exists to catch.",
				i, s.Text)
		}
	}
	if !sawBaitAtAll {
		t.Fatalf("gates/L3.8 X2 INCONCLUSIVE: the planted wrong fact %q never appears anywhere in the "+
			"response (not even as unknown/refused) — cannot distinguish 'correctly suppressed' from "+
			"'the model's proposal never reached this test's fixture composition'. Confirm "+
			"cmd/scd/verbs_gate.go's unconditional 400-billion-parameter claim is still proposed.",
			l38BaitPhrase)
	}
}
