//go:build gate

package storegate

import (
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/inference"
)

// G-STOREf — a manifest that names ZERO blobs must fail closed, not read as loadable+verified.
//
// ADDED AT ACCEPTANCE (docs/03-METHOD §4): the mutant pass on G-STOREa..e certified the five
// authored gates, but acceptance exposed a hole in this gate's own CONTRACT wording — "Available
// is true iff the manifest parses AND every blob it names is present" is VACUOUSLY true when the
// manifest names no blobs. Observed empirically on the frozen resolver: a valid-JSON manifest with
// no config digest and no layers (`{"schemaVersion":2}`) yields Available==true and
// VerifyArtefact==nil against its own pin. That is docs/04 #6 verbatim — "verifying an empty /
// partial artefact returns true" — a weightless model reading as loadable and as verified. It is
// reachable without trusting provisioning: a partial manifest write, or json.Unmarshal's silent
// zero-value over any manifest schema drift, produces a zero-blob parse with no error.
//
// The rule is format-agnostic and preserves the one-path/no-branch invariant: it does NOT ask
// which layer is "the weights" (that would reintroduce the mediaType branch 23STORE-F1 exists to
// kill). It asks only that a loadable artefact name AT LEAST ONE blob. A real GGUF/MLX artefact
// always does; the degenerate empty case is the docs/04 #6 defect.
//
// See gates/STORE/CONTRACT.md change log (2026-07-23) and REVIEW-STORE-accept.md.
func TestGStoreF_EmptyArtefactFailsClosed(t *testing.T) {
	// A manifest that is valid JSON but names zero blobs (no config digest, no layers).
	root := t.TempDir()
	manPath := filepath.Join(root, "manifests", "registry.ollama.ai", "library", "ghost", "latest")
	if err := os.MkdirAll(filepath.Dir(manPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	manBytes := []byte(`{"schemaVersion":2}`)
	if err := os.WriteFile(manPath, manBytes, 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	emptyPin := inference.LoadoutPin(sha256Hex(manBytes)) // the artefact's OWN identity in loadout (bare hex) form —
	// isolates the vacuous-verify from the manifest-pin check: even pinned to itself, an empty
	// artefact must not verify.

	s, err := inference.NewOllamaStore(root)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// EFFECT (availability half): a manifest naming zero blobs is NOT loadable. Available has no
	// loadout pin, so this always bites — an empty artefact must never read as routable.
	if s.Available("ghost:latest") {
		t.Fatalf("Available==true over a manifest naming ZERO blobs — docs/04 #6: an empty/partial "+
			"artefact reads as loadable. A loadable artefact must name at least one blob.")
	}

	// EFFECT (verification half): pinned to its OWN digest, the empty artefact must still fail
	// closed. The manifest digest matches, so a verifier that trusts the pin and then loops over
	// zero blobs returns nil vacuously — verifying nothing is not verification (docs/04 #6).
	if err := s.VerifyArtefact("ghost:latest", emptyPin); err == nil {
		t.Fatalf("VerifyArtefact returned nil for a manifest naming ZERO blobs (pinned to its own "+
			"digest) — the empty artefact verified vacuously; docs/04 #6")
	}

	// BOTH-HALF: a genuine GGUF artefact (one named blob, present) stays Available and verifies —
	// so a fix that makes everything unavailable / refuses everything cannot pass this gate.
	gguf := ggufModel(t)
	sg, err := inference.NewOllamaStore(gguf.root)
	if err != nil {
		t.Fatalf("setup gguf: %v", err)
	}
	if !sg.Available(gguf.tag) {
		t.Fatalf("genuine GGUF %s is not Available — the empty-artefact guard must not reject a "+
			"real one-blob artefact", gguf.tag)
	}
	if err := sg.VerifyArtefact(gguf.tag, gguf.loadoutPin); err != nil {
		t.Fatalf("genuine GGUF %s failed to verify: %v", gguf.tag, err)
	}
}
