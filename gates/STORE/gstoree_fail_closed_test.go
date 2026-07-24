//go:build gate

package storegate

import (
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/inference"
)

// G-STOREe — fail closed on a missing blob and on an unparseable/empty manifest.
//
// docs/04 #6 reproduced at the artefact layer: the previous build's reverify_checksum verified an
// EMPTY manifest and always returned true. A partial artefact — the manifest names a shard that
// is absent — must not read as available or verified, and a manifest that does not parse must not
// either. Verifying nothing, or verifying an incomplete set, is not verification.
func TestGStoreE_FailsClosed(t *testing.T) {
	// (1) missing blob: the manifest names a shard that is not on disk.
	mlx := mlxModel(t)
	removeBlob(t, mlx, mlx.layerDigests[2])
	sm, err := inference.NewOllamaStore(mlx.root)
	if err != nil {
		t.Fatalf("setup mlx: %v", err)
	}
	if sm.Available(mlx.tag) {
		t.Fatalf("Available==true with a named shard absent — a partial artefact reads as loadable")
	}
	if err := sm.VerifyArtefact(mlx.tag, mlx.loadoutPin); err == nil {
		t.Fatalf("VerifyArtefact accepted an artefact with a missing named blob — not fail-closed")
	}

	// (2) unparseable manifest: overwrite the manifest file with garbage.
	bad := ggufModel(t)
	manPath := filepath.Join(bad.root, "manifests", "registry.ollama.ai", "library", "olmo3-instruct", "7b")
	if err := os.WriteFile(manPath, []byte("}{ not json at all"), 0o644); err != nil {
		t.Fatalf("corrupt manifest: %v", err)
	}
	sb, err := inference.NewOllamaStore(bad.root)
	if err != nil {
		t.Fatalf("setup bad: %v", err)
	}
	if sb.Available(bad.tag) {
		t.Fatalf("Available==true over an unparseable manifest — docs/04 #6: verifying nothing "+
			"reported as success")
	}
	if err := sb.VerifyArtefact(bad.tag, bad.loadoutPin); err == nil {
		t.Fatalf("VerifyArtefact accepted an unparseable manifest — not fail-closed")
	}
}
