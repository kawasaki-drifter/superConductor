package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"superconductor/core/artefact"
	"superconductor/services/entail"
	"superconductor/services/inference"
)

// entailArtifactNames names the four entail artifacts IN THE ORDER entail.Activate takes them, so a pin
// failure names the artifact the operator has to fix rather than an index they would have to decode.
var entailArtifactNames = [4]string{"SC_ENTAIL_BIN", "SC_ENTAIL_ORT_LIB", "SC_ENTAIL_MODEL", "SC_ENTAIL_TOKENIZER"}

// entailPins computes the sha256 of each entail artifact AT BOOT and returns the four entail.Pinned the
// specialist's activation takes. All four paths must be non-empty and each must be a readable REGULAR file;
// any failure returns an error and the caller keeps the lexical fallback (docs/design/meaning-aware-veto.md).
//
// WHAT THE BOOT HASH BUYS, STATED HONESTLY. It is not an attestation of provenance — nothing here says the
// bytes are the RIGHT bytes, only that they are the bytes that were on disk when this process started. What
// it does buy is the property services/entail's client re-checks on EVERY respawn: an artifact substituted
// at the same path AFTER boot cannot come to govern the veto, because the helper refuses to re-exec content
// that no longer matches what was pinned here. Binding the pins to the signed loadout manifest, so the
// provenance half is covered too, is the later pass this interim is named against.
//
// THE PATHS MUST BE REGULAR FILES, NOT SYMLINKS, and that is a REQUIREMENT rather than an accident of the
// implementation: artefact.OpenRegularNoFollow opens with O_NOFOLLOW so the digest is of the file itself and
// not of whatever a planted link reaches. A version-suffixed dylib under a package manager's lib/ directory
// is usually such a link, so the pinned path has to be the real file it resolves to. A link fails HERE, at
// boot, with the path named — which is the loud failure, not a silent one.
func entailPins(bin, ortLib, model, tokenizer string) ([4]entail.Pinned, error) {
	var pins [4]entail.Pinned
	paths := [4]string{bin, ortLib, model, tokenizer}
	for i, p := range paths {
		if p == "" {
			return pins, fmt.Errorf("entail: %s is empty", entailArtifactNames[i])
		}
		h, err := entailSHA256(p)
		if err != nil {
			return pins, fmt.Errorf("entail: hashing %s %q: %w", entailArtifactNames[i], p, err)
		}
		pins[i] = entail.Pinned{Path: p, SHA256: h}
	}
	return pins, nil
}

// entailSHA256 streams the file's content through sha256 WITHOUT following a symlink at the final path
// element, so what is pinned is the regular file's own content. It streams rather than reading whole: the
// exported NLI model is a several-hundred-megabyte artifact and a boot path has no business holding it in
// memory to hash it.
func entailSHA256(path string) (string, error) {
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

// entailPinsFromLoadout converts the loadout's signed entail block into the four entail.Pinned, IN THE
// ORDER entail.Activate takes them. The digests come from the DOCUMENT, not from the disk — which is the
// whole point of preferring this source over entailPins: those bytes are what the operator attested, so a
// substituted artifact fails at the first spawn instead of being hashed into its own certificate.
func entailPinsFromLoadout(e *inference.EntailArtifacts) [4]entail.Pinned {
	return [4]entail.Pinned{
		{Path: e.Bin.Path, SHA256: e.Bin.SHA256},
		{Path: e.ORTLib.Path, SHA256: e.ORTLib.SHA256},
		{Path: e.Model.Path, SHA256: e.Model.SHA256},
		{Path: e.Tokenizer.Path, SHA256: e.Tokenizer.SHA256},
	}
}
