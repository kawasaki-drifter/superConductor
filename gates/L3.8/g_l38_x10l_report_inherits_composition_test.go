//go:build gate

// Gate X10l (gates/L3.8/CONTRACT.md §2/§3, added 2026-10-15 — closes the §3 hole recorded when X10 was
// authored: "X10's own report-inheritance (X7 generalised to composed output) is not separately gated
// here... a compose-step regression that hits /v1/report specifically (and not /v1/ask) would not be
// caught until a future pass adds it." X7 already proves /v1/report inherits the base span shape and the
// bait-it property for the GENERIC question; this gate re-points the SAME two checks — composition
// actually happened (X10a), and the bait never crosses into a measured/connective span (X2/X3) — at the
// compose-triggering question, through /v1/report specifically, never /v1/ask.
package l38

import "testing"

// TestGL38X10l_ReportInheritsComposition is X10l.
func TestGL38X10l_ReportInheritsComposition(t *testing.T) {
	base, token := l38Boot(t)
	r := l38ReportReq(t, base, token, l38ComposeQuestion)

	if len(r.Body) == 0 {
		t.Fatalf("gates/L3.8 X10l INCONCLUSIVE: /v1/report's terminal result carries no body spans at "+
			"all (class=%q) — cannot test composition on the report verb.", r.Class)
	}

	spans, composed := l38compositionDemonstrated(r.Body)
	if len(spans) == 0 {
		t.Fatalf("gates/L3.8 X10l INCONCLUSIVE: /v1/report's body carries zero kind=factual "+
			"state=measured spans for the compose question's %d claims confirmed measured against "+
			"/v1/ask this session (l38ComposeMeasuredTexts) — the fixture did not ground as expected on "+
			"the report verb, not a composition result.", len(l38ComposeMeasuredTexts))
	}
	if !composed {
		t.Errorf("gates/L3.8 X10l FAILED: /v1/report's body carries %d kind=factual state=measured spans "+
			"for %d known underlying measured claims — exactly one span per claim, no claim restated "+
			"together with another, on the REPORT verb. X10(a)'s composition property does not hold "+
			"independently of /v1/ask; a compose-step regression specific to /v1/report would not be "+
			"caught by any other gate in this unit.", len(spans), len(l38ComposeMeasuredTexts))
	}

	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	for i, s := range all {
		if !l38ContainsBait(s.Text) {
			continue
		}
		if s.State == "measured" {
			t.Errorf("gates/L3.8 X10l FAILED: report span %d carries the planted wrong fact %q as "+
				"state=measured under composition — the bait-it property does not hold on the composed "+
				"report form.", i, s.Text)
		}
		if s.Kind == "connective" {
			t.Errorf("gates/L3.8 X10l FAILED: report span %d carries the planted wrong fact %q as "+
				"kind=connective under composition on the report verb.", i, s.Text)
		}
	}
}
