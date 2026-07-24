//go:build gate

// Helpers for gate STORE. Each gate package is compile-isolated, so this file carries its own
// Ollama-layout fixture builder rather than importing across gate packages. It writes a real
// on-disk `~/.ollama/models`-shaped store — manifests + content-addressed blobs — so the gate
// drives the PRODUCTION resolver over real files, with no Ollama and no real weights. GGUF and
// MLX/NVFP4 layouts differ only in which layers the manifest names, which is the whole point of
// 23STORE-F1.
//
// Authored against the frozen CONTRACT before the resolver extension exists (docs/03-METHOD §4):
// it references inference.Artefact / (*OllamaStore).Resolve / VerifyArtefact, which do not exist
// yet, so the package does not compile — and that is RED, exactly as intended.
package storegate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/inference"
)

// Ollama layer mediaTypes (docs/01 §2.3, AUDIT STORE F1). The GGUF weights live in one
// image.model layer; MLX/NVFP4 weights shard across many image.tensor layers.
const (
	mtModel  = "application/vnd.ollama.image.model"
	mtTensor = "application/vnd.ollama.image.tensor"
	mtConfig = "application/vnd.ollama.image.config"
)

// layerSpec is one blob to write into the store.
type layerSpec struct {
	mediaType string
	content   []byte
}

// jsonLayer mirrors an Ollama manifest layer/config entry on disk.
type jsonLayer struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int    `json:"size"`
}

// jsonManifest mirrors an Ollama model manifest file.
type jsonManifest struct {
	SchemaVersion int         `json:"schemaVersion"`
	MediaType     string      `json:"mediaType"`
	Config        jsonLayer   `json:"config"`
	Layers        []jsonLayer `json:"layers"`
}

// fixtureModel is a model written into an on-disk store: its root, the tag that resolves it, the
// manifest digest in BOTH forms the system uses, and the digests of the blobs its manifest names
// (in layer order).
//
// The two pin forms are not redundancy — they are the two genuinely different formats 23STORE-F4
// surfaced, and the gate must mirror production faithfully rather than mint one form for both:
//   - pin        is the store-INTERNAL identity in Ollama's native "sha256:<hex>" form — what
//     (*OllamaStore).Resolve reports as Artefact.ManifestDigest (gstorea reads it). It never
//     crosses the loadout seam.
//   - loadoutPin is the SAME digest in the LOADOUT's wire form — BARE hex, exactly what
//     scripts/provision-loadout.sh emits (hashlib.sha256(manifest).hexdigest()) and what
//     router.Serve compares (hex.EncodeToString). This is the pin VerifyArtefact receives in
//     production, so EVERY gate that drives VerifyArtefact feeds THIS, not the prefixed pin —
//     the seam observes the producer's actual format, not a test-minted prefixed value.
type fixtureModel struct {
	root string
	tag  string
	// pin is the store-INTERNAL identity Resolve reports (Artefact.ManifestDigest), so it carries
	// that field's frozen type. 23STORE-F5: pin (a resolved identity) and loadoutPin (an operator
	// attestation) are DISTINCT named types, so the compiler refuses feeding one where the other is
	// wanted — the fixture mirrors production's two types, it does not mint one string for both.
	pin inference.ManifestDigest // "sha256:<hex>" — store identity (Resolve().ManifestDigest); gstorea only
	// loadoutPin is what VerifyArtefact takes, so it carries VerifyArtefact's frozen argument type.
	loadoutPin   inference.LoadoutPin // bare hex — the loadout pin (provision-loadout.sh); what VerifyArtefact takes
	layerDigests []string             // "sha256:<hex>" of each layers[] entry
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// blobPath is the content-addressed path Ollama uses: <root>/blobs/sha256-<hex>.
func blobPath(root, digest string) string {
	// digest is "sha256:<hex>"; the on-disk file is "sha256-<hex>".
	name := "sha256-" + digest[len("sha256:"):]
	return filepath.Join(root, "blobs", name)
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

// writeModel writes a model (its config + layers as content-addressed blobs, and its manifest at
// the documented default path manifests/registry.ollama.ai/library/<name>/<version>) into a
// fresh store root and returns the resolvable fixture. The manifest bytes are hashed AS WRITTEN,
// so `loadoutPin` (bare hex) is the exact digest a correct VerifyArtefact must reproduce, and
// `pin` (prefixed) is the store-internal identity Resolve reports.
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
	manPath := filepath.Join(root, "manifests", "registry.ollama.ai", "library", name, version)
	writeFile(t, manPath, manBytes)

	return fixtureModel{
		root:         root,
		tag:          name + ":" + version,
		pin:          inference.ManifestDigest("sha256:" + sha256Hex(manBytes)),
		loadoutPin:   inference.LoadoutPin(sha256Hex(manBytes)),
		layerDigests: digs,
	}
}

// ggufModel is the degenerate one-layer case: a single image.model weights blob.
func ggufModel(t *testing.T) fixtureModel {
	t.Helper()
	return writeModel(t, "olmo3-instruct", "7b",
		layerSpec{mtConfig, []byte(`{"engine":"gguf"}`)},
		[]layerSpec{
			{mtModel, []byte("GGUF-weights-blob-for-olmo3-instruct-7b")},
		},
	)
}

// mlxModel is the general case: NO image.model layer, several image.tensor shards — the exact
// shape that 23STORE-F1 resolved to Available==false.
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

// corruptBlob overwrites the on-disk bytes of one named blob WITHOUT touching the manifest, so
// the manifest digest is unchanged but the blob no longer hashes to what the manifest states.
func corruptBlob(t *testing.T, f fixtureModel, digest string) {
	t.Helper()
	writeFile(t, blobPath(f.root, digest), []byte("CORRUPTED-does-not-match-stated-digest"))
}

// zeroBlob truncates one named blob to zero bytes IN PLACE — the file still exists (os.Stat
// succeeds) but holds no content, the shape an interrupted/partial provisioning write leaves at a
// content-addressed path. The manifest is untouched, so this is present-but-empty, not absent.
func zeroBlob(t *testing.T, f fixtureModel, digest string) {
	t.Helper()
	if err := os.WriteFile(blobPath(f.root, digest), []byte{}, 0o644); err != nil {
		t.Fatalf("truncate blob to zero: %v", err)
	}
}

// removeBlob deletes one named blob, leaving the manifest naming an absent shard.
func removeBlob(t *testing.T, f fixtureModel, digest string) {
	t.Helper()
	if err := os.Remove(blobPath(f.root, digest)); err != nil {
		t.Fatalf("remove blob: %v", err)
	}
}

// hasDigest reports whether the set of resolved blob digests contains the given digest.
func hasDigest(digests []string, want string) bool {
	for _, d := range digests {
		if d == want {
			return true
		}
	}
	return false
}
