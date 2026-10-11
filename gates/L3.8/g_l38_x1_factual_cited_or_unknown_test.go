//go:build gate

// Gate X1 (gates/L3.8/CONTRACT.md §2) — every factual span is cited-or-UNKNOWN; none is bare. docs/design/
// L3.8-explainer.md X1: "GATE: parse the envelope's spans; every factual span has a citation or UNKNOWN;
// zero bare factual spans." `unverified` (X8) also counts as non-bare — it carries an attempted citation.
package l38

import "testing"

// TestGL38X1_FactualSpanNeverBare is X1.
func TestGL38X1_FactualSpanNeverBare(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, l38GenericQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X1 INCONCLUSIVE: /v1/ask's terminal result carries no `body` spans at all "+
			"(class=%q, refused_claims=%d) — the explainer form (docs/design/L3.8-explainer.md X1) does "+
			"not exist on the wire yet.", r.Class, r.RefusedClaims)
	}

	var sawFactual bool
	for i, s := range r.Body {
		if s.Kind != "factual" {
			continue
		}
		sawFactual = true
		switch s.State {
		case "measured":
			if len(s.Citations) == 0 {
				t.Errorf("gates/L3.8 X1 FAILED: body[%d] is kind=factual state=measured with ZERO "+
					"citations — a bare factual span, text=%q", i, s.Text)
			}
		case "unverified":
			if len(s.Citations) == 0 {
				t.Errorf("gates/L3.8 X1 FAILED: body[%d] is kind=factual state=unverified with ZERO "+
					"citations — X8 requires an unverified span to carry its attempted citation, text=%q",
					i, s.Text)
			}
		case "unknown":
			// correct: no citation reached certification, none required.
		default:
			t.Errorf("gates/L3.8 X1 FAILED: body[%d] is kind=factual with an unrecognised state=%q "+
				"(want measured|unknown|unverified) — text=%q", i, s.State, s.Text)
		}
	}
	if !sawFactual {
		t.Fatalf("gates/L3.8 X1 INCONCLUSIVE: no span in body is kind=factual — cannot test the " +
			"cited-or-unknown dichotomy with nothing factual in the answer.")
	}
}
