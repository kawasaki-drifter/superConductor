//go:build gate

// Gate STORE — the artefact resolver: manifest + every blob it names.
// docs/01 §2.3 (DECISION 2026-07-23) · docs/04 #6 (vacuous artefact) · OPEN-FINDINGS 23GATE-F1.
//
// EVERY GATE HERE IS A MEASURED DEFECT. 23GATE-F1 was re-measured at HEAD 84f0d1a by execution:
// a manifest naming a present-but-ZERO-BYTE blob read Available==true.
package storegate

import (
	"testing"

	"superconductor/services/inference"
)

// G-STOREh — an AVAILABLE artefact's every named blob is PRESENT AND NON-EMPTY.
//
// 23GATE-F1 (OPEN · REVIEWER lane): after the F2 rewire, Open() returns the MANIFEST bytes and
// Available() parses the same manifest, so both hinge on loadManifest and G-STOREg's
// Available⇒Open implication went near-tautological — it no longer observes the WEIGHT
// REACHABILITY it was written for. The property that still bites is the one Available's bare
// os.Stat cannot see: a named blob can be PRESENT as a zero-byte directory entry yet carry no
// content. That is docs/04 #6 (an empty/partial artefact reads as loadable) one level below the
// blobless-manifest guard G-STOREf already installed — the manifest names ≥1 blob, the blob file
// exists, but it holds nothing. The router's performance oracle then advertises for serving an
// artefact whose weights are empty; the failure surfaces only later at VerifyArtefact/load time.
//
// This gate observes the EFFECT on the routing oracle: a manifest naming a present-but-empty blob
// must NOT be Available. It is format-agnostic — it fixes an MLX tensor shard to zero bytes and a
// GGUF model blob to zero bytes, and asserts BOTH read Available==false — so it exercises the one
// path (loadManifest + per-blob presence), never a branch on which mediaType "counts".
//
// It stays within the frozen Available semantics: presence and parse ONLY, never a content hash.
// "Non-empty" is os.Stat's Size() — file metadata the presence stat already returns — not a read
// or a hash of the blob's bytes. A content MISMATCH (right size, wrong bytes) remains VerifyArtefact's
// load-time Merkle job (G-STOREd asserts Available stays true over a present-but-corrupt blob); this
// gate draws the line at CONTENT PRESENCE, the cheap half os.Stat can honestly establish.
func TestGStoreH_AvailableImpliesNonEmptyBlobs(t *testing.T) {
	// --- MLX/NVFP4: zero out one present tensor shard (the measured case shape). ---
	mlx := mlxModel(t)
	sm, err := inference.NewOllamaStore(mlx.root)
	if err != nil {
		t.Fatalf("setup mlx: %v", err)
	}

	// Both-half / anti-vacuous: the genuine artefact (every blob non-empty) IS available. Without
	// this a Size()>0 check that rejected EVERYTHING would pass the negative assertion below
	// vacuously.
	if !sm.Available(mlx.tag) {
		t.Fatalf("precondition: genuine MLX artefact %s (all blobs non-empty) must be Available", mlx.tag)
	}

	// Zero one middle shard IN PLACE: the file still exists (os.Stat succeeds), but it holds no
	// content. This is an interrupted/partial provisioning write at the content-addressed path.
	zeroBlob(t, mlx, mlx.layerDigests[2])
	if sm.Available(mlx.tag) {
		t.Fatalf("Available(%s)==true over a present-but-ZERO-BYTE tensor shard (%s) — the router "+
			"advertises an artefact whose weights are empty; Available's bare os.Stat sees the "+
			"directory entry, not content (23GATE-F1, docs/04 #6). Every named blob must be present "+
			"AND non-empty.", mlx.tag, mlx.layerDigests[2])
	}

	// --- GGUF degenerate case: zero the single model blob. Same one path, no format branch. ---
	gguf := ggufModel(t)
	sg, err := inference.NewOllamaStore(gguf.root)
	if err != nil {
		t.Fatalf("setup gguf: %v", err)
	}
	if !sg.Available(gguf.tag) {
		t.Fatalf("precondition: genuine GGUF %s must be Available", gguf.tag)
	}
	zeroBlob(t, gguf, gguf.layerDigests[0])
	if sg.Available(gguf.tag) {
		t.Fatalf("Available(%s)==true over a present-but-ZERO-BYTE model blob (%s) — an empty GGUF "+
			"weights blob must read as unavailable, exactly as the MLX empty-shard case; one path, "+
			"no branch on which layer is 'the weights'.", gguf.tag, gguf.layerDigests[0])
	}
}
