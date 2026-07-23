//go:build gate

// Gate STORE — the artefact resolver: manifest + every blob it names.
// docs/02-DELIVERABLES.md L1.1/L1.3 · docs/01 §2.3 (DECISION 2026-07-23) · OPEN-FINDINGS 23STORE-F1.
//
// EVERY GATE HERE IS A MEASURED DEFECT. 23STORE-F1 was found on the live store.
package storegate

import (
	"testing"

	"superconductor/services/inference"
)

// blobDigests projects a resolved artefact's blob set to the set of digests it names.
func blobDigests(a inference.Artefact) []string {
	out := make([]string, 0, len(a.Blobs))
	for _, b := range a.Blobs {
		out = append(out, b.Digest)
	}
	return out
}

// G-STOREa — an MLX/multi-layer artefact is resolvable and available. THE 23STORE-F1 BUG.
//
// The live resolver matched a SINGLE application/vnd.ollama.image.model layer — the GGUF layout.
// An MLX/NVFP4 artefact has no such layer; its weights shard across many image.tensor layers, so
// it resolved to Available()==false and the router silently never selected it. Since Ollama 0.30
// MLX is the DEFAULT Apple-Silicon engine, so that pinned the box to llama.cpp and negated §1's
// "LLM on the GPU / MLX." docs/01 §2.3: the artefact is the manifest and every blob it names —
// GGUF is the degenerate one-layer case of the same rule.
func TestGStoreA_MultiLayerArtefactResolves(t *testing.T) {
	mlx := mlxModel(t)
	s, err := inference.NewOllamaStore(mlx.root)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// EFFECT: the MLX artefact is available — presence/parse of the manifest and its blobs, with
	// no image.model layer anywhere.
	if !s.Available(mlx.tag) {
		t.Fatalf("MLX artefact %s resolved to Available==false — 23STORE-F1: resolver is GGUF-only "+
			"(matches only image.model); MLX weights shard across image.tensor layers", mlx.tag)
	}

	// EFFECT: Resolve returns a blob SET naming EVERY tensor shard — not one blob, not some.
	art, err := s.Resolve(mlx.tag)
	if err != nil {
		t.Fatalf("Resolve(%s): %v", mlx.tag, err)
	}
	got := blobDigests(art)
	for _, d := range mlx.layerDigests {
		if !hasDigest(got, d) {
			t.Fatalf("Resolve returned a blob set missing tensor shard %s (got %d blobs) — the "+
				"resolver must return every blob the manifest names, not the single model layer", d, len(got))
		}
	}
	if art.ManifestDigest != mlx.pin {
		t.Fatalf("Resolve reported manifest identity %q, want the manifest's own digest %q",
			art.ManifestDigest, mlx.pin)
	}

	// BOTH-HALF: a genuine GGUF (one image.model layer) is ALSO available and resolves its one
	// layer — so a resolver that is merely permissive-for-everything cannot pass vacuously, and
	// the one-path rule holds for the degenerate case too.
	gguf := ggufModel(t)
	sg, err := inference.NewOllamaStore(gguf.root)
	if err != nil {
		t.Fatalf("setup gguf: %v", err)
	}
	if !sg.Available(gguf.tag) {
		t.Fatalf("genuine GGUF %s is not Available — the one path must handle the degenerate case", gguf.tag)
	}
	gart, err := sg.Resolve(gguf.tag)
	if err != nil {
		t.Fatalf("Resolve(gguf): %v", err)
	}
	if !hasDigest(blobDigests(gart), gguf.layerDigests[0]) {
		t.Fatalf("GGUF resolve missed its model layer %s", gguf.layerDigests[0])
	}
}
