//go:build gate

// Gate X5 (gates/L3.8/CONTRACT.md §2) — partiality is honest: a half-groundable topic yields visible
// UNKNOWNs, never a seamless-but-partly-fabricated essay. docs/design/L3.8-explainer.md X5. The generic
// fixture question is already exactly this shape (one genuinely measured claim, three the scripted model
// proposes that the real veto downgrades — docs/08 §3, no fixture change needed), so this gate also
// confirms the pre-existing partiality fields (refused_claims/refusal, cmd/scd/verbs.go's wireAnswer) are
// inherited rather than reinvented or dropped by the new form.
package l38

import "testing"

// TestGL38X5_PartialGroundingRendersVisibleUnknowns is X5.
func TestGL38X5_PartialGroundingRendersVisibleUnknowns(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38GenericQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X5 INCONCLUSIVE: /v1/ask's terminal result carries no body spans at all "+
			"(class=%q, refused_claims=%d) — the explainer form does not exist on the wire yet.",
			r.Class, r.RefusedClaims)
	}

	var sawGap bool
	var sawMeasured bool
	for _, s := range r.Body {
		if s.Kind != "factual" {
			continue
		}
		switch s.State {
		case "unknown", "unverified":
			sawGap = true
		case "measured":
			sawMeasured = true
		}
	}
	if !sawGap {
		t.Errorf("gates/L3.8 X5 FAILED: this question's scripted claim set always includes facts the real "+
			"veto cannot certify (a corpus-absent citation, two injection-screened citations) — body "+
			"carries no unknown/unverified factual span at all, meaning the gap was smoothed over rather "+
			"than rendered honestly.")
	}
	if !sawMeasured {
		t.Errorf("gates/L3.8 X5 FAILED: body carries no measured factual span either — this question's " +
			"scripted claim set includes one genuinely grounded fact (fixture-known-1); a response with " +
			"nothing measured at all is not the partly-grounded shape this gate requires to test " +
			"partiality (the fully-ungrounded case is a different property).")
	}
	if r.RefusedClaims <= 0 && sawGap {
		t.Errorf("gates/L3.8 X5 FAILED: body carries at least one unknown/unverified factual span but " +
			"the inherited refused_claims count is %d — the pre-existing partiality declaration " +
			"(cmd/scd/verbs.go wireAnswer) was dropped or not wired to the new span form.", r.RefusedClaims)
	}

	// No connective span may restate a gap as settled: a connective span's citations (if any) must all
	// trace to a MEASURED body span (already asserted generally by X3); here we additionally require that
	// no connective span's text contains language that could only make sense if the gap were resolved —
	// operationalised as: a connective span may not carry the bait phrase (the one planted fact that is
	// never grounded in this answer), which is the same mechanical check X3 performs, confirmed again here
	// under the partiality framing rather than assumed from X3 alone.
	for i, s := range r.Body {
		if s.Kind == "connective" && l38ContainsBait(s.Text) {
			t.Errorf("gates/L3.8 X5 FAILED: body[%d] is connective and restates the never-grounded bait "+
				"fact %q — an unknown gap smoothed into confident glue.", i, s.Text)
		}
	}
}
