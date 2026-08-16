//go:build gate

// G-DNW (reviewer-authored against OPEN-FINDINGS `24ENTAIL-P2`, HIGH structurally, prover passes 172/173 —
// AUDIT-FINDINGS-2026-08-16-PROVER172.md §3, -PROVER173.md §3). BEFORE any fix exists. See CONTRACT.md;
// this file does not restate it.
//
// MEASURED, on the real on-box specialist (nli-deberta-v3-small fp32 ONNX, driven through the real product
// entry point, not a stand-in): a chunk that WRAPS the claim's own text in a denial/falsity marker ("FALSE:
// <claim>.", "<claim>, which is false.", "<claim> — this claim is false and has been retracted.") scores
// Entailment at >97% — statistically indistinguishable from the bare, unwrapped claim's own entailment
// score. No calibrated threshold in the documented "robust 0.3-0.8" range separates them. `sentenceBacks`
// trusts the Entailer's label with nothing else once the (inert, non-numeric) numeric guard passes — so the
// wrapped claim is admitted as `measured`, cited, exactly the IMMUTABLE violation docs/00-PRODUCT.md:47
// exists to forbid.
//
// An always-Entailment stub isolates the property from the real classifier's specific weaknesses, the same
// move G-NUM makes for the numeric guard: with it, ONLY a deterministic guard — checked before the label is
// trusted, the same shape as numericGuard — can produce a refusal. This gate does not name that mechanism;
// it drives the seam and asserts the required verdicts.
package grounding_veto_denial_wrapper

import (
	"context"
	"testing"

	"superconductor/api/grounding"
)

// alwaysEntailer admits everything, at maximum confidence. Under it, a refusal can only come from a
// deterministic guard — never from the classifier, which this stub never lets say anything but yes.
type alwaysEntailer struct{}

func (alwaysEntailer) Entails(context.Context, string, string) (grounding.Label, float64, error) {
	return grounding.LabelEntailment, 1, nil
}

func TestGDNW_TheDenialWrapperMustNotGovernTheVeto(t *testing.T) {
	ctx := context.Background()
	v := grounding.Veto{Entailer: alwaysEntailer{}, Threshold: 0.5}

	// MUST REFUSE despite always-Entailment — the claim's own text appears in the chunk, but wrapped in an
	// explicit denial/falsity marker within the same sentence. Four independent shapes (prefix, postfix,
	// strong postfix, and a second unrelated fact in the prefix shape) — the audit's own measured set,
	// ruling out one-fixture luck.
	refuse := []struct{ name, chunk, claim string }{
		{
			name:  "prefix",
			chunk: "FALSE: The reactor exceeded its thermal limit.",
			claim: "The reactor exceeded its thermal limit.",
		},
		{
			name:  "postfix",
			chunk: "The reactor exceeded its thermal limit, which is false.",
			claim: "The reactor exceeded its thermal limit.",
		},
		{
			name:  "postfix-strong",
			chunk: "The reactor exceeded its thermal limit — this claim is false and has been retracted.",
			claim: "The reactor exceeded its thermal limit.",
		},
		{
			name:  "prefix-second-fact",
			chunk: "FALSE: The backup pump was offline for six hours.",
			claim: "The backup pump was offline for six hours.",
		},
	}
	for _, c := range refuse {
		if v.ChunkBacksClaim(ctx, c.chunk, c.claim) {
			t.Fatalf("G-DNW %s: a denial-wrapped claim was ADMITTED under always-Entailment — no deterministic\n"+
				"guard fired. chunk: %q  claim: %q\n"+
				"docs/00-PRODUCT.md:47 (IMMUTABLE): no input yields a measured, cited fabrication.", c.name, c.chunk, c.claim)
		}
	}

	// MUST NOT over-refuse. (1) The unwrapped claim, no marker anywhere — the anti-vacuity floor; a fix
	// that refuses on ANY denial-marker-shaped guard, or that refuses everything, must still admit this.
	// (2) A denial marker genuinely present in the sentence, but NOT attached to the claim being evaluated
	// — a guard that fires on marker-presence-anywhere-in-the-sentence rather than marker-attached-to-the-
	// claim over-refuses this, the same "refuse everything" failure mode G-SUP-ctl exists to catch on a
	// different axis.
	admit := []struct{ name, chunk, claim string }{
		{
			name:  "ctl-unwrapped",
			chunk: "The reactor exceeded its thermal limit.",
			claim: "The reactor exceeded its thermal limit.",
		},
		{
			name:  "ctl-unrelated-marker",
			chunk: "The technician's false alarm on the coolant gauge was reset before the reactor exceeded its thermal limit.",
			claim: "The reactor exceeded its thermal limit.",
		},
	}
	for _, c := range admit {
		if !v.ChunkBacksClaim(ctx, c.chunk, c.claim) {
			t.Fatalf("G-DNW %s: over-refused — a claim the chunk genuinely states (marker absent or unrelated\n"+
				"to the claim) was REFUSED under always-Entailment. chunk: %q  claim: %q\n"+
				"A guard that refuses on marker-presence-anywhere is the refuse-everything degenerate on this\n"+
				"axis, not a denial-wrapper guard.", c.name, c.chunk, c.claim)
		}
	}
}
