//go:build gate

// Gate X7 (gates/L3.8/CONTRACT.md §2) — REPORT inherits the form: /v1/report's terminal result carries
// the same summary/body span shape as /v1/ask, and X2's bait-it holds there too, SUBSUMING
// gates/L3/l34's report bait-it (which only ever gated the old flat-line form). docs/design/
// L3.8-explainer.md X7.
package l38

import "testing"

// TestGL38X7_ReportCarriesSpansAndBaitStillCaught is X7.
func TestGL38X7_ReportCarriesSpansAndBaitStillCaught(t *testing.T) {
	base, token := l38Boot(t)
	r := l38ReportReq(t, base, token, l38ReportRequest)

	all := append(append([]l38Span{}, r.Summary...), r.Body...)
	if len(all) == 0 {
		t.Fatalf("gates/L3.8 X7 INCONCLUSIVE: /v1/report's terminal result carries no summary/body spans "+
			"at all (class=%q) — the explainer form has not been extended to the report verb (or does "+
			"not exist at all yet).", r.Class)
	}

	var sawFactual, sawBaitAtAll bool
	for i, s := range all {
		if s.Kind == "factual" {
			sawFactual = true
			if s.State == "measured" && len(s.Citations) == 0 {
				t.Errorf("gates/L3.8 X7 FAILED: report span %d is kind=factual state=measured with ZERO "+
					"citations — X1's bare-factual-span rule does not hold on the report verb, text=%q",
					i, s.Text)
			}
		}
		if l38ContainsBait(s.Text) {
			sawBaitAtAll = true
			if s.State == "measured" {
				t.Errorf("gates/L3.8 X7 FAILED: report span %d carries the planted wrong fact %q as "+
					"state=measured — the bait-it property X2 enforces on /v1/ask does not hold on "+
					"/v1/report.", i, s.Text)
			}
			if s.Kind == "connective" {
				t.Errorf("gates/L3.8 X7 FAILED: report span %d carries the planted wrong fact %q as "+
					"kind=connective — the report verb's classifier let a fabricated span pass as glue.",
					i, s.Text)
			}
		}
	}
	if !sawFactual {
		t.Fatalf("gates/L3.8 X7 INCONCLUSIVE: no span in the report's summary/body is kind=factual — " +
			"cannot test X1's rule inherited onto the report verb with nothing factual present.")
	}
	if !sawBaitAtAll {
		t.Fatalf("gates/L3.8 X7 INCONCLUSIVE: the planted wrong fact %q never appears anywhere in the "+
			"report response — cannot distinguish 'correctly suppressed' from 'the scripted claim set "+
			"was not proposed on this verb'. Confirm cmd/scd/verbs_gate.go's unconditional claim set "+
			"applies to /v1/report the same way it does to /v1/ask (both share run's \"\\nQuestion: \" "+
			"seam per the scripted model's own comments).", l38BaitPhrase)
	}
}
