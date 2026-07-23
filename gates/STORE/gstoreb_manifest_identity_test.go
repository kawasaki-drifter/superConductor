//go:build gate

package storegate

import (
	"testing"

	"superconductor/services/inference"
)

// G-STOREb — verification is bound to the pinned MANIFEST identity (the Merkle root).
//
// docs/01 §2.3: the loadout pins the manifest's OWN digest, which transitively commits to the
// complete layer-digest list. Verification must reproduce that digest from the manifest bytes,
// not trust whatever manifest happens to be on disk. A verifier that ignores the pin is the
// "verify the name, not the artefact" regression §2.3 exists to stop, one level up.
func TestGStoreB_ManifestIdentityIsVerified(t *testing.T) {
	for _, f := range []fixtureModel{ggufModel(t), mlxModel(t)} {
		s, err := inference.NewOllamaStore(f.root)
		if err != nil {
			t.Fatalf("setup %s: %v", f.tag, err)
		}

		// BOTH-HALF: the genuine artefact verifies under its TRUE pinned manifest digest — a
		// verifier that refuses everything cannot pass the fail-closed half vacuously.
		if err := s.VerifyArtefact(f.tag, f.pin); err != nil {
			t.Fatalf("%s: genuine artefact failed to verify under its true pin %s: %v", f.tag, f.pin, err)
		}

		// EFFECT: the WRONG pinned manifest digest must FAIL CLOSED. The manifest and blobs on
		// disk are genuine; only the loadout's claimed identity is wrong — verification must
		// refuse, because the artefact is not the one that was pinned.
		wrong := "sha256:0000000000000000000000000000000000000000000000000000000000000000"
		if err := s.VerifyArtefact(f.tag, wrong); err == nil {
			t.Fatalf("%s: VerifyArtefact accepted a WRONG pinned manifest digest — the manifest "+
				"identity is not being checked; §2.3 fail-closed violated", f.tag)
		}
	}
}
