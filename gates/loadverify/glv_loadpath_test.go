//go:build gate

// gates/loadverify — §2.3 step (2) is REACHED from the load path, and fails closed (23STORE-F3).
//
// This package is compile-isolated from every other gate package, so it carries its own Ollama-layout
// fixture builder rather than importing one. It plants a real on-disk `~/.ollama/models`-shaped store
// (manifests + content-addressed blobs) and drives the PRODUCTION router over it — no Ollama, no real
// weights.
//
// Authored against the frozen CONTRACT before the wiring exists (docs/03-METHOD §4): it references
// router.NewVerifying (the default step-(2) seam), which does not exist yet, so the package does not
// compile — and that is RED, exactly as intended. See CONTRACT.md for the builder-revisable-signature
// latitude; the EFFECT and REACHABILITY it observes are the frozen, non-negotiable part.
package loadverifygate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/inference"
	"superconductor/services/router"
)

// Ollama layer mediaTypes (docs/01 §2.3). GGUF weights live in one image.model layer; MLX/NVFP4
// weights shard across many image.tensor layers. Step (2) is format-agnostic — it hashes every
// named blob — so both layouts exercise the same one path.
const (
	mtModel  = "application/vnd.ollama.image.model"
	mtTensor = "application/vnd.ollama.image.tensor"
	mtConfig = "application/vnd.ollama.image.config"
)

type layerSpec struct {
	mediaType string
	content   []byte
}

type jsonLayer struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int    `json:"size"`
}

type jsonManifest struct {
	SchemaVersion int         `json:"schemaVersion"`
	MediaType     string      `json:"mediaType"`
	Config        jsonLayer   `json:"config"`
	Layers        []jsonLayer `json:"layers"`
}

// fixtureModel: the store root, the tag that resolves it, the loadout pin (BARE hex of the manifest
// bytes — exactly what provision-loadout.sh emits and Entry.Digest carries), and the "sha256:<hex>"
// digest of each named layer (so a gate can corrupt one in place).
type fixtureModel struct {
	root         string
	tag          string
	loadoutPin   string
	layerDigests []string
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// blobPath is the content-addressed path Ollama uses: <root>/blobs/sha256-<hex>.
func blobPath(root, digest string) string {
	return filepath.Join(root, "blobs", "sha256-"+digest[len("sha256:"):])
}

func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// writeModel plants a model (config + layers as content-addressed blobs, manifest at the documented
// default path) into a fresh store root. The manifest bytes are hashed AS WRITTEN, so loadoutPin is
// the exact digest a correct step (1) reproduces and a correct step (2) verifies against.
func writeModel(t *testing.T, name, version string, config layerSpec, layers []layerSpec) fixtureModel {
	t.Helper()
	root := t.TempDir()

	writeBlob := func(spec layerSpec) jsonLayer {
		d := "sha256:" + sha256Hex(spec.content)
		writeFile(t, blobPath(root, d), spec.content)
		return jsonLayer{MediaType: spec.mediaType, Digest: d, Size: len(spec.content)}
	}

	man := jsonManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.docker.distribution.manifest.v2+json",
		Config:        writeBlob(config),
	}
	var digs []string
	for _, l := range layers {
		jl := writeBlob(l)
		man.Layers = append(man.Layers, jl)
		digs = append(digs, jl.Digest)
	}

	manBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	writeFile(t, filepath.Join(root, "manifests", "registry.ollama.ai", "library", name, version), manBytes)

	return fixtureModel{
		root:         root,
		tag:          name + ":" + version,
		loadoutPin:   sha256Hex(manBytes), // bare hex — the loadout pin form (Entry.Digest)
		layerDigests: digs,
	}
}

func ggufModel(t *testing.T) fixtureModel {
	t.Helper()
	return writeModel(t, "olmo3-instruct", "7b",
		layerSpec{mtConfig, []byte(`{"engine":"gguf"}`)},
		[]layerSpec{{mtModel, []byte("GGUF-weights-blob-for-olmo3-instruct-7b")}},
	)
}

func mlxModel(t *testing.T) fixtureModel {
	t.Helper()
	var shards []layerSpec
	for i := 0; i < 5; i++ {
		shards = append(shards, layerSpec{mtTensor, []byte("nvfp4-tensor-shard-" + string(rune('A'+i)))})
	}
	return writeModel(t, "qwen3-coder-nvfp4", "32b",
		layerSpec{mtConfig, []byte(`{"engine":"mlx"}`)},
		shards,
	)
}

// corruptBlob overwrites one named blob's bytes IN PLACE (non-empty, so it stays present and
// Available==true) WITHOUT touching the manifest — the manifest still hashes to loadoutPin, so step
// (1) is invariant and any refusal is step (2)'s. This is the name-not-artefact corruption §2.3
// rejects, one level below the `ollama cp` swap (which rewrites the manifest and step (1) catches).
func corruptBlob(t *testing.T, f fixtureModel, digest string) {
	t.Helper()
	writeFile(t, blobPath(f.root, digest), []byte("CORRUPTED-does-not-match-stated-digest"))
}

func loadoutFor(f fixtureModel) router.Manifest {
	return router.Manifest{Entries: []router.Entry{{
		Name: f.tag, Capability: router.Reason, Tier: router.T1,
		Origin: "AI2", License: "Apache-2.0", Digest: f.loadoutPin, Priority: 1,
	}}}
}

func serve(t *testing.T, rtr *router.Router) error {
	t.Helper()
	_, err := rtr.Serve(context.Background(), router.Reason, "unclassified")
	return err
}

// G-LVa — the load path REACHES §2.3 step (2) and fails closed on in-place blob corruption.
//
// Genuine artefact ⇒ serves (anti-vacuous: a verify seam that refuses everything cannot pass this).
// One named blob corrupted in place, manifest untouched ⇒ a FRESH router (fresh-process cache) refuses.
// Step (1) is invariant across the corruption (identical manifest bytes, already accepted above), so
// the refusal is attributable to step (2) — the tier 23STORE-F3 exists to wire.
func TestG_LVa_LoadPathVerifiesBlobContent(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fixture func(*testing.T) fixtureModel
	}{
		{"gguf", ggufModel},
		{"mlx", mlxModel},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.fixture(t)
			store, err := inference.NewOllamaStore(f.root)
			if err != nil {
				t.Fatalf("NewOllamaStore: %v", err)
			}
			loadout := loadoutFor(f)

			// FROZEN 23STORE-F3 seam (default — CONTRACT grants the builder latitude to counter-propose
			// an importable equivalent). Serve runs verify(name, digest) once per (name,digest), cached
			// for the process lifetime. 23STORE-F5: the seam stays string-typed (router cannot import
			// inference — import cycle), and the LoadoutPin conversion happens at the wiring boundary,
			// exactly as production's cmd/scd sites now do. This wrapper IS that boundary.
			rtr, err := router.NewVerifying(loadout, store.Available, store.Open,
				func(name, pinnedDigest string) error {
					return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest))
				})
			if err != nil {
				t.Fatalf("NewVerifying: %v", err)
			}
			if err := serve(t, rtr); err != nil {
				t.Fatalf("genuine artefact refused by the load path: %v", err)
			}

			corruptBlob(t, f, f.layerDigests[0])

			// Fresh router = fresh process cache: first use of (tag,digest) must run step (2) and REFUSE.
			// (The residual — a blob corrupted AFTER first-use, once cached — is accepted per docs/01
			// §2.3 H1 and deliberately NOT asserted; corrupting before first use is the detectable case.)
			rtr2, err := router.NewVerifying(loadout, store.Available, store.Open,
				func(name, pinnedDigest string) error {
					return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest))
				})
			if err != nil {
				t.Fatalf("NewVerifying (post-corrupt): %v", err)
			}
			if err := serve(t, rtr2); err == nil {
				t.Fatal("load path SERVED a tag whose named blob was corrupted in place (manifest intact) — " +
					"§2.3 step (2) blob-content verification is unwired (23STORE-F3): the router trusts the name, not the artefact")
			}
		})
	}
}

// G-LVb — step (1) ALONE is blind to in-place blob corruption, which is what makes G-LVa mean something.
//
// The frozen 3-arg router.New (manifest-identity hash only, no verify seam) SERVES the same corrupted
// blob: step (1) verifies the tag→manifest binding, not the manifest→blobs binding. So G-LVa's refusal
// is step (2)'s work, not step (1) over-firing. This also guards the operator's cost decision: a build
// that folds a blob hash into the per-request router.New path would refuse here and red this gate,
// surfacing the ~9 s/request posture docs/01 §2.3 H1 rejected on the merits.
func TestG_LVb_ManifestOnlyIsBlindToBlobCorruption(t *testing.T) {
	f := ggufModel(t)
	store, err := inference.NewOllamaStore(f.root)
	if err != nil {
		t.Fatalf("NewOllamaStore: %v", err)
	}
	rtr, err := router.New(loadoutFor(f), store.Available, store.Open)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	corruptBlob(t, f, f.layerDigests[0])

	if err := serve(t, rtr); err != nil {
		t.Fatalf("step (1) alone refused an in-place-corrupted blob (%v) — if the manifest hash already "+
			"caught this, §2.3 step (2)/23STORE-F3 would be redundant; the two-tier split (docs/01 §2.3) "+
			"says it does not", err)
	}
}
