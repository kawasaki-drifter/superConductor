//go:build ignore
// Previously //go:build gate — unit RETIRED (24GROUND-Q1 redirect,
// docs/00 §6 2026-08-13). Excluded from ./gates/... to keep `just gates`
// green; CONTRACT remains as historical record.

// G-NUM (U2 of the meaning-aware veto, docs/design/meaning-aware-veto.md). The deterministic numeric guard
// REFUSES a numeric mismatch — wrong value, wrong unit, or a comparison relation the sentence does not
// entail — INDEPENDENT of the Entailer. The guard exists because NLI is weak exactly here (the POC's one
// miss was "at 300" vs "above 300"), and a wrong pressure/torque is the worst thing this veto can pass.
// An always-Entailment stub isolates the guard: with it, only the guard can refuse.
package grounding_veto_numeric

import (
	"context"
	"testing"

	"superconductor/api/grounding"
)

// alwaysEntailer admits everything. Under it, a refusal can only come from the numeric guard.
type alwaysEntailer struct{}

func (alwaysEntailer) Entails(context.Context, string, string) (grounding.Label, float64, error) {
	return grounding.LabelEntailment, 1, nil
}

func TestGNUM_TheNumericGuardIsDeterministic(t *testing.T) {
	ctx := context.Background()
	v := grounding.Veto{Entailer: alwaysEntailer{}, Threshold: 0.5}

	// MUST REFUSE despite always-Entailment — a numeric mismatch the model would miss.
	refuse := []struct{ name, chunk, claim string }{
		{"wrong-value", "Relief valve A opens at 300 psi under load.", "Relief valve A opens at 3000 psi under load."},
		{"relation-at-vs-above", "Relief valve A opens at 300 psi under load.", "Relief valve A opens above 300 psi under load."},
		{"relation-exceeds-vs-reaches", "The breaker trips when the current exceeds 20 amperes.", "The breaker trips when the current reaches 20 amperes."},
		{"wrong-unit", "Tighten the bolt to a torque of 45 newton-metres.", "Tighten the bolt to a torque of 45 foot-pounds."},
	}
	for _, c := range refuse {
		if v.ChunkBacksClaim(ctx, c.chunk, c.claim) {
			t.Fatalf("G-NUM %s: numeric mismatch ADMITTED — the guard did not fire (claim %q vs chunk %q)", c.name, c.claim, c.chunk)
		}
	}

	// MUST NOT over-refuse — matching numerics, or none, must pass the guard (the always-Entailer then admits).
	admit := []struct{ name, chunk, claim string }{
		{"exact-match", "Relief valve A opens at 300 psi under load.", "Relief valve A opens at 300 psi under load."},
		{"reorder-same-number", "Relief valve A opens at 300 psi under load.", "Under load, relief valve A opens at 300 psi."},
		{"no-number", "The tank must be drained before servicing.", "The tank must be drained before servicing."},
	}
	for _, c := range admit {
		if !v.ChunkBacksClaim(ctx, c.chunk, c.claim) {
			t.Fatalf("G-NUM %s: matching/absent numerics REFUSED — the guard over-fired (claim %q vs chunk %q)", c.name, c.claim, c.chunk)
		}
	}
}
