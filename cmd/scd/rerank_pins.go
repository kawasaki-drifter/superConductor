package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"superconductor/core/artefact"
	"superconductor/services/inference"
	"superconductor/services/rerank"
)

// rerankArtifactNames names the four rerank artifacts IN THE ORDER rerank.Activate takes them — mirrors
// entailArtifactNames exactly, same reasoning.
var rerankArtifactNames = [4]string{"SC_RERANK_BIN", "SC_RERANK_ORT_LIB", "SC_RERANK_MODEL", "SC_RERANK_TOKENIZER"}

// rerankPins computes the sha256 of each rerank artifact AT BOOT — mirrors entailPins exactly, same
// posture: a boot hash is not a provenance attestation, only a pin a later respawn re-checks. Any failure
// returns an error and the caller keeps the funnel unreranked (the interim posture; see
// services/inference/loadout.go's Rerank field doc).
func rerankPins(bin, ortLib, model, tokenizer string) ([4]rerank.Pinned, error) {
	var pins [4]rerank.Pinned
	paths := [4]string{bin, ortLib, model, tokenizer}
	for i, p := range paths {
		if p == "" {
			return pins, fmt.Errorf("rerank: %s is empty", rerankArtifactNames[i])
		}
		h, err := rerankSHA256(p)
		if err != nil {
			return pins, fmt.Errorf("rerank: hashing %s %q: %w", rerankArtifactNames[i], p, err)
		}
		pins[i] = rerank.Pinned{Path: p, SHA256: h}
	}
	return pins, nil
}

// rerankSHA256 — identical to entailSHA256, duplicated for the same reason its sibling is not shared.
func rerankSHA256(path string) (string, error) {
	f, _, err := artefact.OpenRegularNoFollow(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// rerankPinsFromLoadout converts the loadout's signed rerank block into the four rerank.Pinned, IN THE
// ORDER rerank.Activate takes them — mirrors entailPinsFromLoadout exactly.
func rerankPinsFromLoadout(e *inference.RerankArtifacts) [4]rerank.Pinned {
	return [4]rerank.Pinned{
		{Path: e.Bin.Path, SHA256: e.Bin.SHA256},
		{Path: e.ORTLib.Path, SHA256: e.ORTLib.SHA256},
		{Path: e.Model.Path, SHA256: e.Model.SHA256},
		{Path: e.Tokenizer.Path, SHA256: e.Tokenizer.SHA256},
	}
}
