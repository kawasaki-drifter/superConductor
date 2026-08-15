//go:build gate

// G-SEAM (U1 of the meaning-aware veto, docs/design/meaning-aware-veto.md). The Entailer seam EXISTS, is
// LOAD-BEARING (the veto's decision flows through the Entailer, not around it), and the lexical default
// preserves the pre-seam behaviour. This is the foundation every later unit builds on, so it is authored
// and built by hand before the loop takes U2-U5.
package grounding_veto_seam

import (
	"context"
	"testing"

	"superconductor/api/grounding"
)

// neutralEntailer always abstains. A veto that consults the Entailer must REFUSE under it.
type neutralEntailer struct{}

func (neutralEntailer) Entails(context.Context, string, string) (grounding.Label, float64, error) {
	return grounding.LabelNeutral, 0, nil
}

func TestGSEAM_TheEntailerIsLoadBearing(t *testing.T) {
	ctx := context.Background()
	const floorChunk = "The primary coolant loop nominal pressure is 47.3 bar."
	const floorClaim = "The nominal pressure is 47.3 bar."

	lex := grounding.NewLexicalVeto()

	// Behaviour preserved: the lexical default admits the paraphrase floor and refuses a negation.
	if !lex.ChunkBacksClaim(ctx, floorChunk, floorClaim) {
		t.Fatal("G-SEAM: the lexical default must ADMIT the floor case — behaviour not preserved")
	}
	if lex.ChunkBacksClaim(ctx, "Relief valve A opens at 300 psi under load.", "Relief valve A does not open at 300 psi under load.") {
		t.Fatal("G-SEAM: the lexical default must REFUSE the negation — behaviour not preserved")
	}

	// LOAD-BEARING: with an Entailer that always says Neutral, the veto MUST refuse the floor — proving the
	// decision flows THROUGH the Entailer. A mutant that bypasses the seam (calls the lexical logic directly)
	// reds here.
	stub := grounding.Veto{Entailer: neutralEntailer{}, Threshold: 0.5}
	if stub.ChunkBacksClaim(ctx, floorChunk, floorClaim) {
		t.Fatal("G-SEAM: a Neutral Entailer must make the veto REFUSE — else the Entailer is bypassed (seam not load-bearing)")
	}

	// The free shim still exists and agrees with the lexical Veto (call sites unchanged in U1).
	if grounding.ChunkBacksClaim(floorChunk, floorClaim) != lex.ChunkBacksClaim(ctx, floorChunk, floorClaim) {
		t.Fatal("G-SEAM: the free ChunkBacksClaim shim must agree with the lexical Veto")
	}
}
