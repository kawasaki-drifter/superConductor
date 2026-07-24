//go:build gate

package storegate

import (
	"testing"

	"superconductor/services/inference"
)

// G-STOREc — EVERY named blob is in the check (Merkle completeness), one path, no format branch.
//
// This is the load-bearing gate. Corrupt ONE blob's bytes while leaving the manifest untouched:
// the manifest digest is unchanged (so a manifest-only verifier passes), but the blob no longer
// hashes to the digest the manifest states. Verification MUST fail. For MLX we corrupt a MIDDLE
// tensor shard — a verifier that checks only the model layer, or only the first blob, or that
// branches on format and skips the tensor shards, stays green here and is caught.
func TestGStoreC_EveryNamedBlobIsVerified(t *testing.T) {
	// MLX: corrupt the 3rd of 5 tensor shards (a middle one — not first, not last).
	mlx := mlxModel(t)
	sm, err := inference.NewOllamaStore(mlx.root)
	if err != nil {
		t.Fatalf("setup mlx: %v", err)
	}
	if err := sm.VerifyArtefact(mlx.tag, mlx.loadoutPin); err != nil {
		t.Fatalf("mlx: genuine artefact failed to verify (both-half): %v", err)
	}
	middle := mlx.layerDigests[len(mlx.layerDigests)/2]
	corruptBlob(t, mlx, middle)
	if err := sm.VerifyArtefact(mlx.tag, mlx.loadoutPin); err == nil {
		t.Fatalf("mlx: a corrupt MIDDLE tensor shard (%s) verified OK — verification is not "+
			"hashing every named blob; a defect could serve tampered weights while the manifest "+
			"digest still matches", middle)
	}

	// GGUF: corrupt the single model blob — the degenerate case of the same rule.
	gguf := ggufModel(t)
	sg, err := inference.NewOllamaStore(gguf.root)
	if err != nil {
		t.Fatalf("setup gguf: %v", err)
	}
	if err := sg.VerifyArtefact(gguf.tag, gguf.loadoutPin); err != nil {
		t.Fatalf("gguf: genuine artefact failed to verify (both-half): %v", err)
	}
	corruptBlob(t, gguf, gguf.layerDigests[0])
	if err := sg.VerifyArtefact(gguf.tag, gguf.loadoutPin); err == nil {
		t.Fatalf("gguf: a corrupt model blob verified OK — the degenerate one-layer case is not "+
			"hash-checked either")
	}
}
