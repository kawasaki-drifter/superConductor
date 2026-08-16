package entail

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"superconductor/api/grounding"
	"superconductor/core/artefact"
)

// Pinned is an entail artifact path with its expected content digest (sha256 hex) from the signed loadout.
type Pinned struct {
	Path   string
	SHA256 string
}

// Activate is the ATTESTED activation the manifest-by-hash requirement calls for. It verifies each entail
// artifact's CONTENT against its pinned sha256 — streamed, with no symlink following
// (core/artefact.OpenRegularNoFollow, the defense against a planted link reaching a substituted file) —
// and ONLY if all four match constructs the client and installs it as the veto's backend
// (grounding.UseEntailer). Any mismatch or read error returns WITHOUT activating, so a tampered or
// substituted model can never govern the veto. The caller decides whether a failure is a hard fail-closed
// (refuse to serve) or a lexical fallback; Activate itself never partially applies.
func Activate(entailBin, ortLib, model, tokenizer Pinned) error {
	// Verify ALL before constructing anything — a mismatch must refuse before the helper is ever spawned.
	for _, a := range []Pinned{entailBin, ortLib, model, tokenizer} {
		got, err := sha256NoFollow(a.Path)
		if err != nil {
			return fmt.Errorf("entail artifact %q: %w", a.Path, err)
		}
		if got != a.SHA256 {
			return fmt.Errorf("entail artifact %q: digest mismatch (have %s, want %s)", a.Path, got, a.SHA256)
		}
	}
	client, err := NewClient(entailBin.Path, ortLib.Path, model.Path, tokenizer.Path)
	if err != nil {
		return err
	}
	grounding.UseEntailer(client)
	return nil
}

// sha256NoFollow streams the file's content through sha256 without following a symlink at the final path
// element, so the digest is of the regular file itself and not of whatever a planted link reaches.
func sha256NoFollow(path string) (string, error) {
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
