//go:build gate

package storegate

import (
	"testing"

	"superconductor/services/inference"
)

// G-STOREd — Available stays CHEAP: presence/parse only, never a content hash.
//
// docs/01 §2.3 implementation constraint (a trap, not a suggestion): Available is the router's
// performance oracle, consulted per routing decision, so it must NOT hash blobs — verification is
// a load-time act. The effect that separates them: a blob that is PRESENT but CORRUPT keeps
// Available==true (it only checks presence and parse) while VerifyArtefact FAILS (it hashes). A
// resolver that folds the hash into Available would flip Available to false here — putting a
// full-artefact hash on every routing decision, the exact thing §2.3 forbids.
func TestGStoreD_AvailableIsCheap(t *testing.T) {
	mlx := mlxModel(t)
	s, err := inference.NewOllamaStore(mlx.root)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// Corrupt a shard's bytes: still present on disk, manifest still parses and names it.
	corruptBlob(t, mlx, mlx.layerDigests[0])

	if !s.Available(mlx.tag) {
		t.Fatalf("Available==false over a present-but-corrupt blob — Available is hashing content; "+
			"it must be presence/parse only (§2.3: verification is a load-time act, not an "+
			"availability act)")
	}
	if err := s.VerifyArtefact(mlx.tag, mlx.loadoutPin); err == nil {
		t.Fatalf("VerifyArtefact accepted a corrupt blob — the load-time content check is absent, "+
			"so nothing hashes the artefact at all")
	}
}
