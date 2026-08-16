//go:build gate

// G-INJ (U4 of the meaning-aware veto). UseEntailer installs the entailment specialist as the backend of
// the free ChunkBacksClaim — the ONE home the assemblers call (services/agent/backing.go). If the injected
// entailer is not actually reached, the whole redirect is inert and the product ships the lexical veto in
// production while the gates (which drive the Veto struct directly) stay green. This gate closes that gap:
// it drives the FREE function and asserts the installed backend governs it, and that the threshold is pinned.
package grounding_veto_injection

import (
	"context"
	"testing"

	"superconductor/api/grounding"
)

// neutralEntailer never entails — under it the veto must refuse every claim.
type neutralEntailer struct{}

func (neutralEntailer) Entails(context.Context, string, string) (grounding.Label, float64, error) {
	return grounding.LabelNeutral, 0, nil
}

func TestGINJ_TheInjectedVetoIsReached(t *testing.T) {
	chunk := "The primary coolant loop nominal pressure is 47.3 bar."
	claim := "The nominal pressure is 47.3 bar."

	// Baseline: the lexical default (before injection) admits this floor claim via the free function.
	if !grounding.ChunkBacksClaim(chunk, claim) {
		t.Fatal("baseline: the lexical default must admit the floor claim through the free function")
	}

	// Install a neutral entailer. The free ChunkBacksClaim must now route through it and REFUSE — proving
	// the injected backend actually governs the one home the assemblers call.
	grounding.UseEntailer(neutralEntailer{})
	if grounding.ChunkBacksClaim(chunk, claim) {
		t.Fatal("after UseEntailer(neutral), the free veto must REFUSE — the injected entailer was not reached")
	}

	if grounding.CalibratedThreshold != 0.5 {
		t.Fatalf("CalibratedThreshold must be pinned at 0.5, got %v", grounding.CalibratedThreshold)
	}
}
