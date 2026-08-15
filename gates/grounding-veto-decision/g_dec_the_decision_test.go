//go:build gate

// G-DEC (U3 of the meaning-aware veto, docs/design/meaning-aware-veto.md). The per-sentence decision:
// entailment must clear the THRESHOLD, an Entailer error FAILS CLOSED (refuse), and a chunk that both
// entails and CONTRADICTS the claim does not ground it (the stricter contradiction guard). A scripted
// stub Entailer exercises each deterministically — no model.
package grounding_veto_decision

import (
	"context"
	"errors"
	"strings"
	"testing"

	"superconductor/api/grounding"
)

type scriptedEntailer struct {
	fn func(p, h string) (grounding.Label, float64, error)
}

func (s scriptedEntailer) Entails(_ context.Context, p, h string) (grounding.Label, float64, error) {
	return s.fn(p, h)
}

func veto(fn func(p, h string) (grounding.Label, float64, error)) grounding.Veto {
	return grounding.Veto{Entailer: scriptedEntailer{fn}, Threshold: 0.50}
}

func TestGDEC_TheDecision(t *testing.T) {
	ctx := context.Background()

	// 1. THRESHOLD — entailment below the threshold refuses.
	below := veto(func(p, h string) (grounding.Label, float64, error) { return grounding.LabelEntailment, 0.30, nil })
	if below.ChunkBacksClaim(ctx, "The widget spins.", "The widget spins.") {
		t.Fatal("G-DEC threshold: entailment prob 0.30 < threshold 0.50 must REFUSE")
	}

	// 2. FAIL-CLOSED — an Entailer error refuses (under-claim, never over-claim).
	failing := veto(func(p, h string) (grounding.Label, float64, error) {
		return grounding.LabelNeutral, 0, errors.New("model unavailable")
	})
	if failing.ChunkBacksClaim(ctx, "The widget spins.", "The widget spins.") {
		t.Fatal("G-DEC fail-closed: an Entailer error must REFUSE")
	}

	// 3. CONTRADICTION GUARD — one sentence entails, another contradicts ⇒ the chunk must refuse.
	poison := veto(func(p, h string) (grounding.Label, float64, error) {
		switch {
		case strings.Contains(p, "Alpha"):
			return grounding.LabelEntailment, 1, nil
		case strings.Contains(p, "Beta"):
			return grounding.LabelContradiction, 1, nil
		}
		return grounding.LabelNeutral, 0, nil
	})
	if poison.ChunkBacksClaim(ctx, "Alpha holds. Beta fails.", "Gamma occurs.") {
		t.Fatal("G-DEC contradiction: a sentence entails but another CONTRADICTS the claim — the chunk must REFUSE")
	}
}
