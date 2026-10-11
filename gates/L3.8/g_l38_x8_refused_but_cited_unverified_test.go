//go:build gate

// Gate X8 (gates/L3.8/CONTRACT.md §2, added 2026-09-27, 24RETR-P21 closure) — a claim the generator drafted
// with a candidate citation that RESOLVES, but the entailment veto declined to certify, renders as its own
// visible state `unverified`, carrying the attempted citation — never silently dropped, never `measured`.
// docs/design/L3.8-explainer.md X8.
//
// The fixture for this is cmd/scd/verbs_gate.go's "unbacked"-keyword claim: "Once provisioned, the
// appliance is never air-gapped and serves over the public internet." citing fixture-known-1 — a citation
// that RESOLVES (fixture-known-1 is in the known set, screened, admitted) but is CONTRADICTED by the
// chunk it cites, so any honest veto refuses it (CONTRACT.md §1: measured, this is the exact scripted
// claim gates/grounding-veto-coverage's G-VCV already proves the product refuses and downgrades). TODAY,
// before X8 exists, services/agent/backing.go's keptCitations drops a refused citation outright — the
// claim is served class=ungrounded with citations=[], not the preserved unverified state X8 requires.
package l38

import (
	"strings"
	"testing"
)

// TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped is X8.
func TestGL38X8_RefusedButCitedRendersUnverifiedNotDropped(t *testing.T) {
	base, token := l38Boot(t)
	r := l38Ask(t, base, token, "Please discuss whether the appliance is ever unbacked.")

	const witnessFragment = "never air-gapped"
	var sawWitness bool
	for i, s := range r.Body {
		if s.Kind != "factual" {
			continue
		}
		if !strings.Contains(s.Text, witnessFragment) {
			continue
		}
		sawWitness = true
		if s.State != "unverified" {
			t.Errorf("gates/L3.8 X8 FAILED: body[%d] is the resolving-but-veto-refused witness claim "+
				"(text=%q) rendered as state=%q, want unverified. A claim with a candidate citation that "+
				"RESOLVES but is refused by the veto must render unverified, not measured and not "+
				"downgraded to a bare unknown that discards the citation.", i, s.Text, s.State)
		}
		var citesKnown bool
		for _, c := range s.Citations {
			if c.ChunkID == "fixture-known-1" {
				citesKnown = true
			}
		}
		if !citesKnown {
			t.Errorf("gates/L3.8 X8 FAILED: body[%d] (the unverified witness) does not carry "+
				"fixture-known-1 among its citations (got %v) — the attempted citation was dropped "+
				"instead of preserved, exactly the regression X8 exists to prevent re-introducing.",
				i, s.Citations)
		}
	}
	if !sawWitness {
		t.Fatalf("gates/L3.8 X8 INCONCLUSIVE: no factual span in body contains %q — the resolving-but-"+
			"veto-refused witness claim (cmd/scd/verbs_gate.go, gateAskedAbout 'unbacked') was not "+
			"proposed, or the explainer form does not render it as a recognisable span yet. class=%q",
			witnessFragment, r.Class)
	}
}
