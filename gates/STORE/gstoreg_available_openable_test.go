//go:build gate

// Gate STORE — the artefact resolver: manifest + every blob it names.
// docs/02-DELIVERABLES.md L1.1/L1.3 · docs/01 §2.3 (DECISION 2026-07-23) · OPEN-FINDINGS 23STORE-F1 (F2 addendum).
//
// EVERY GATE HERE IS A MEASURED DEFECT. 23STORE-F1 F2 was re-measured on the live store after round 5.
package storegate

import (
	"io"
	"testing"

	"superconductor/services/inference"
)

// G-STOREg — an AVAILABLE artefact is OPENABLE. THE 23STORE-F1 F2 split-brain.
//
// Re-measured (OPEN-FINDINGS 23STORE-F1, ADDENDUM F2): only the permissive half of the §2.3
// generalisation shipped. Available() was widened to "manifest parses AND every named blob is
// present" (no image.model requirement), but Open() — the seam L1.1's Router.Serve consumes to
// pull the bytes it hashes — still resolves the SINGLE image.model layer via resolveModelBlob.
// So an MLX/NVFP4 artefact (0 image.model, K image.tensor shards, all present) now reports
// Available==true while Open() fails "lists no image.model layer": the router selects an artefact
// it cannot serve. A silent unavailability became a hard serve-time failure — reachability
// regressed even as availability was fixed.
//
// The other STORE gates never call Open(); they certify Resolve/VerifyArtefact/Available as
// FUNCTIONS. This gate certifies the SEAM's REACHABILITY: whatever a routing decision is told is
// available, the serving path must be able to open. That is the invariant the loop's DONE verdict
// did not cover.
//
// This gate observes the EFFECT (Open succeeds / yields bytes) and does NOT pre-decide HOW the
// builder composes the multi-blob artefact into a single served stream — the CONTRACT leaves that
// composition (VerifyArtefact ⟷ Router.Serve) builder/operator-owned. It asserts only the floor:
// Available(tag) ⇒ Open(tag) returns a usable, non-empty reader.
func TestGStoreG_AvailableImpliesOpenable(t *testing.T) {
	// The measured case: MLX/NVFP4 — no image.model layer, several present tensor shards.
	mlx := mlxModel(t)
	s, err := inference.NewOllamaStore(mlx.root)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// Precondition (and anti-vacuous guard): the router IS told this artefact is available. If this
	// were false the Available⇒Open implication would hold vacuously — so we pin it. A regression
	// that flips Available back to false for MLX is G-STOREa's to catch, not a way to green this.
	if !s.Available(mlx.tag) {
		t.Fatalf("precondition: MLX artefact %s must be Available (see G-STOREa); "+
			"the reachability seam is only meaningful over an available artefact", mlx.tag)
	}

	// EFFECT: because it is available, the serving path must open it. At HEAD this FAILS —
	// Open() -> resolveModelBlob() rejects the manifest for having no image.model layer, so the
	// router can select qwen3-coder-nvfp4 but never serve it. Fail closed, but hard-fail.
	rc, err := s.Open(mlx.tag)
	if err != nil {
		t.Fatalf("Available(%s)==true but Open failed: %v — 23STORE-F1 F2 split-brain: "+
			"Available uses the generalised manifest+every-blob rule while Open still resolves the "+
			"single image.model layer; the router selects an artefact it cannot serve", mlx.tag, err)
	}
	if rc == nil {
		t.Fatalf("Open(%s) returned a nil reader with nil error", mlx.tag)
	}
	defer func() { _ = rc.Close() }()

	// A servable artefact yields bytes — kills a green-by-empty-reader cheat (Open returning an
	// empty NopCloser to satisfy the nil-error check without actually reaching the weights).
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("reading opened MLX artefact %s: %v", mlx.tag, err)
	}
	if len(b) == 0 {
		t.Fatalf("Open(%s) yielded zero bytes — an available artefact must be servable, not empty", mlx.tag)
	}

	// BOTH-HALF: the degenerate GGUF case (one image.model layer) is available AND openable today —
	// so this gate is not asserting an impossibility, and a defect cannot pass it by making Open
	// fail for everything. The seam demonstrably CAN succeed; the MLX failure is a real gap.
	gguf := ggufModel(t)
	sg, err := inference.NewOllamaStore(gguf.root)
	if err != nil {
		t.Fatalf("setup gguf: %v", err)
	}
	if !sg.Available(gguf.tag) {
		t.Fatalf("precondition: genuine GGUF %s must be Available", gguf.tag)
	}
	grc, err := sg.Open(gguf.tag)
	if err != nil {
		t.Fatalf("GGUF %s is Available but Open failed: %v — the seam must succeed for the "+
			"degenerate one-layer case at minimum", gguf.tag, err)
	}
	defer func() { _ = grc.Close() }()
	gb, err := io.ReadAll(grc)
	if err != nil {
		t.Fatalf("reading opened GGUF artefact %s: %v", gguf.tag, err)
	}
	if len(gb) == 0 {
		t.Fatalf("Open(%s) yielded zero bytes for a genuine GGUF artefact", gguf.tag)
	}
}
