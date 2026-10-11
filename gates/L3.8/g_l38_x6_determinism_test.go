//go:build gate

// Gate X6 (gates/L3.8/CONTRACT.md §2) — determinism of form: the same envelope renders the same
// prose+footnotes twice, no per-render re-synthesis. docs/design/L3.8-explainer.md X6: "GATE: byte-stable
// render." Asked twice in the same booted session against the deterministic scripted model.
package l38

import (
	"encoding/json"
	"testing"
)

// TestGL38X6_SameQuestionTwiceByteStableSpans is X6.
func TestGL38X6_SameQuestionTwiceByteStableSpans(t *testing.T) {
	base, token := l38Boot(t)
	first := l38Ask(t, base, token, l38GenericQuestion)
	second := l38Ask(t, base, token, l38GenericQuestion)

	if len(first.Body) == 0 && len(second.Body) == 0 {
		t.Fatalf("gates/L3.8 X6 INCONCLUSIVE: both renders carry empty body (class=%q/%q) — the explainer "+
			"form does not exist on the wire yet, so there is nothing non-trivial to compare for "+
			"byte-stability (two empty slices are trivially equal and would prove nothing).",
			first.Class, second.Class)
	}

	firstSummary, err := json.Marshal(first.Summary)
	if err != nil {
		t.Fatalf("gates/L3.8 X6: marshal first.Summary: %v", err)
	}
	secondSummary, err := json.Marshal(second.Summary)
	if err != nil {
		t.Fatalf("gates/L3.8 X6: marshal second.Summary: %v", err)
	}
	firstBody, err := json.Marshal(first.Body)
	if err != nil {
		t.Fatalf("gates/L3.8 X6: marshal first.Body: %v", err)
	}
	secondBody, err := json.Marshal(second.Body)
	if err != nil {
		t.Fatalf("gates/L3.8 X6: marshal second.Body: %v", err)
	}

	if string(firstSummary) != string(secondSummary) {
		t.Errorf("gates/L3.8 X6 FAILED: the same question's summary differs byte-for-byte between two "+
			"renders in the same session.\nfirst:  %s\nsecond: %s", firstSummary, secondSummary)
	}
	if string(firstBody) != string(secondBody) {
		t.Errorf("gates/L3.8 X6 FAILED: the same question's body differs byte-for-byte between two "+
			"renders in the same session.\nfirst:  %s\nsecond: %s", firstBody, secondBody)
	}
}
