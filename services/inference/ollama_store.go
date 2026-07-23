// Package inference is the production model boundary: the LIVE Ollama ModelProvider (docs/08 §2,
// docs/02 L1.3) and the on-disk resolver that binds an Ollama tag to the WEIGHTS-LAYER BLOB the router
// hash-verifies (docs/01 §2.3). It is the counterpart to the //go:build gate fixture provider — the
// real engine that drives real weights — and its conformance gate is LIVE (gates/L1.3, //go:build
// livegate). Nothing here re-verifies a blob: router.Serve already did (§2.3) and refused otherwise.
package inference

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// modelMediaType is the layer mediaType of the weights blob in an Ollama manifest. A model manifest
// lists several layers (the weights, the params, a template); the WEIGHTS are the layer with this
// type, and content-addressing makes its blob filename `sha256-<hex>` equal to its own digest. The
// tier is bound to THAT blob (§2.3): `ollama cp` writes a new manifest pointing at different layer
// blobs, so resolving the model layer of the tag yields different bytes and Serve's hash breaks.
const modelMediaType = "application/vnd.ollama.image.model"

// OllamaStore resolves an Ollama tag to the bytes of its model-layer blob, reading the real
// content-addressed store under root (default ~/.ollama/models). It supplies the router's two injected
// seams (router.New): Available (is the tag's manifest on disk?) and Open (a reader over the exact
// weights blob the tag currently resolves to). The router hashes what Open yields and compares it to
// the attested digest — so this type is where "the tag can lie; the blob cannot" becomes filesystem
// reality, not a naming convention.
type OllamaStore struct {
	root string // ~/.ollama/models, or an override (tests, non-default OLLAMA_MODELS)
}

// NewOllamaStore roots the store at models. An empty models resolves to $OLLAMA_MODELS, else
// ~/.ollama/models (Ollama's default). It never creates the directory — it reads an already-populated
// store the operator provisioned; an absent store surfaces as Available==false, not a fabricated blob.
func NewOllamaStore(models string) (*OllamaStore, error) {
	root := models
	if root == "" {
		root = os.Getenv("OLLAMA_MODELS")
	}
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("inference: cannot locate ~/.ollama/models: %w", err)
		}
		root = filepath.Join(home, ".ollama", "models")
	}
	return &OllamaStore{root: root}, nil
}

// ollamaManifest is the subset of an Ollama manifest we read: the config blob and the layer list.
// Each entry carries a mediaType and a content-addressed digest (`sha256:<hex>`). Under §2.3 the
// artefact is the manifest and EVERY blob it names — its config blob and every layers[] entry — so
// this struct reads both, format-agnostic (nothing branches on which mediaType "counts").
type ollamaManifest struct {
	Config struct {
		MediaType string `json:"mediaType"`
		Digest    string `json:"digest"`
	} `json:"config"`
	Layers []struct {
		MediaType string `json:"mediaType"`
		Digest    string `json:"digest"`
	} `json:"layers"`
}

// Artefact is the resolved identity of a model in the Ollama store. docs/01 §2.3 (DECISION
// 2026-07-23): the artefact is the MANIFEST and every blob it names — GGUF's single image.model
// layer is the degenerate one-layer case of the same rule.
type Artefact struct {
	// ManifestDigest is "sha256:<hex>" of the manifest FILE's raw bytes — the Merkle root the
	// loadout pins (it transitively commits to the complete layer-digest list).
	ManifestDigest string
	// Blobs is the COMPLETE content-addressed set the manifest references: its config blob and
	// EVERY layers[] entry. One image.model layer (GGUF) yields one weights blob; hundreds of
	// image.tensor layers (MLX/NVFP4) yield hundreds. The set is just longer; nothing branches.
	Blobs []BlobRef
}

// BlobRef names one content-addressed blob the manifest references. Digest is the frozen field the
// gate reads.
type BlobRef struct {
	Digest string // "sha256:<hex>" the manifest states for this blob
}

// blobPath maps a content-addressed digest ("sha256:<hex>") to its on-disk file
// (blobs/sha256-<hex>). It is the single place `:` → `-` happens.
func (s *OllamaStore) blobPath(digest string) string {
	return filepath.Join(s.root, "blobs", strings.Replace(digest, ":", "-", 1))
}

// loadManifest reads the tag's manifest file and returns its raw bytes and the COMPLETE set of
// blobs it names (config, if present, then every layer), in manifest order. It fails closed on a
// missing manifest, an unparseable manifest, OR a manifest that names ZERO blobs — the three
// states docs/04 #6 forbids reading as "available". The zero-blob case is a partial/weightless
// artefact (an interrupted provisioning write, or json.Unmarshal's silent zero-value over a schema
// drift): valid JSON, no error, but nothing to load. A loadable artefact names at least one blob;
// this is format-agnostic (it does NOT ask which layer is "the weights" — that would reintroduce
// the mediaType branch 23STORE-F1 exists to kill). No branch on engine or mediaType decides which
// blobs count: every named blob is in the set.
func (s *OllamaStore) loadManifest(tag string) (raw []byte, blobs []BlobRef, err error) {
	path := s.manifestPath(tag)
	raw, err = os.ReadFile(path) // #nosec G304 -- manifest path derived from the tag, in the operator store
	if err != nil {
		return nil, nil, fmt.Errorf("inference: no Ollama manifest for %q (looked in %s): %w", tag, path, err)
	}
	var m ollamaManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, nil, fmt.Errorf("inference: Ollama manifest for %q is not JSON: %w", tag, err)
	}
	if m.Config.Digest != "" {
		blobs = append(blobs, BlobRef{Digest: m.Config.Digest})
	}
	for _, l := range m.Layers {
		blobs = append(blobs, BlobRef{Digest: l.Digest})
	}
	if len(blobs) == 0 {
		return nil, nil, fmt.Errorf("inference: Ollama manifest for %q names zero blobs — a partial/weightless artefact, not loadable (docs/04 #6)", tag)
	}
	return raw, blobs, nil
}

// Resolve returns the artefact identity for a tag. CHEAP: it parses the manifest and records the
// blobs it names, and hashes the MANIFEST bytes for the pinned identity — it does NOT hash blob
// contents (that is VerifyArtefact, a load-time act). Fails closed if the manifest is absent or
// unparseable.
func (s *OllamaStore) Resolve(tag string) (Artefact, error) {
	raw, blobs, err := s.loadManifest(tag)
	if err != nil {
		return Artefact{}, err
	}
	return Artefact{ManifestDigest: "sha256:" + hashBytes(raw), Blobs: blobs}, nil
}

// VerifyArtefact is the LOAD-TIME act (docs/01 §2.3 — "verification is a load-time act, never an
// availability act"). It returns nil iff BOTH hold, and an error (fail closed) otherwise:
//
//	(1) the manifest FILE's bytes hash to pinnedManifestDigest, AND
//	(2) every blob the manifest names is present AND hashes to the digest the manifest states.
//
// ONE path: GGUF's single model layer is the degenerate case of "every named blob"; there is no
// branch on engine or format that decides WHETHER, or WHICH blobs, to verify.
func (s *OllamaStore) VerifyArtefact(tag, pinnedManifestDigest string) error {
	raw, blobs, err := s.loadManifest(tag)
	if err != nil {
		return err
	}
	if got := "sha256:" + hashBytes(raw); got != pinnedManifestDigest {
		return fmt.Errorf("inference: manifest identity for %q is %s, loadout pinned %s — not the pinned artefact", tag, got, pinnedManifestDigest)
	}
	for _, b := range blobs {
		if err := s.verifyBlob(b.Digest); err != nil {
			return fmt.Errorf("inference: artefact %q: %w", tag, err)
		}
	}
	return nil
}

// verifyBlob checks one named blob is present on disk AND that its bytes hash to the digest the
// manifest states. A missing blob and a content mismatch are both fail-closed errors.
func (s *OllamaStore) verifyBlob(digest string) error {
	f, err := os.Open(s.blobPath(digest)) // #nosec G304 -- content-addressed path from the store, not user input
	if err != nil {
		return fmt.Errorf("named blob %s absent: %w", digest, err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("named blob %s unreadable: %w", digest, err)
	}
	if got := "sha256:" + hex.EncodeToString(h.Sum(nil)); got != digest {
		return fmt.Errorf("named blob content mismatch: file hashes to %s, manifest states %s", got, digest)
	}
	return nil
}

// hashBytes is the sha256 hex of b, without the "sha256:" prefix.
func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// manifestPath maps an Ollama tag to its manifest file. A tag is `[registry/][namespace/]name:tag`;
// Ollama defaults the registry to registry.ollama.ai and the namespace to library, and stores the
// manifest at manifests/<registry>/<namespace>/<name>/<tag>. A tag with no colon defaults to :latest,
// matching `ollama run name`.
func (s *OllamaStore) manifestPath(tag string) string {
	registry, namespace, name, version := parseTag(tag)
	return filepath.Join(s.root, "manifests", registry, namespace, name, version)
}

// parseTag splits `[registry/][namespace/]name:tag` into its parts, applying Ollama's defaults. It is
// a pure string split — the same one `ollama cp sc-live-reason:probe` produces, so the swap the gate
// stages (a probe tag with olmo3's attested digest) resolves through exactly this path.
func parseTag(tag string) (registry, namespace, name, version string) {
	registry, namespace = "registry.ollama.ai", "library"

	repo, version, hasVersion := strings.Cut(tag, ":")
	if !hasVersion || version == "" {
		version = "latest"
	}

	parts := strings.Split(repo, "/")
	switch len(parts) {
	case 1:
		name = parts[0]
	case 2:
		namespace, name = parts[0], parts[1]
	default:
		registry = parts[0]
		namespace = strings.Join(parts[1:len(parts)-1], "/")
		name = parts[len(parts)-1]
	}
	return registry, namespace, name, version
}

// resolveModelBlob reads the tag's manifest and returns the on-disk path of its model-layer blob. A
// missing manifest, unparseable manifest, or a manifest with no model layer is an error — the store
// never guesses a blob, because a guessed blob is a digest the router would hash and compare against a
// lie. blobs/ names each blob `sha256-<hex>` (the manifest digest with `:` → `-`).
func (s *OllamaStore) resolveModelBlob(tag string) (string, error) {
	raw, err := os.ReadFile(s.manifestPath(tag))
	if err != nil {
		return "", fmt.Errorf("inference: no Ollama manifest for %q (looked in %s): %w", tag, s.manifestPath(tag), err)
	}
	var m ollamaManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("inference: Ollama manifest for %q is not JSON: %w", tag, err)
	}
	for _, l := range m.Layers {
		if l.MediaType != modelMediaType {
			continue
		}
		blobName := strings.Replace(l.Digest, ":", "-", 1) // sha256:<hex> -> sha256-<hex>
		return filepath.Join(s.root, "blobs", blobName), nil
	}
	return "", fmt.Errorf("inference: Ollama manifest for %q lists no %s layer — cannot resolve weights", tag, modelMediaType)
}

// Available reports whether the tag's artefact is loadable — the router's PERFORMANCE oracle
// (docs/01 §2, applied after tier eligibility), consulted per routing decision. §2.3: it is
// true iff the manifest parses AND every blob it names is present on disk — presence and parse
// ONLY, never a content hash (that is VerifyArtefact, a load-time act; hashing here would put a
// full-artefact hash on every routing decision). It no longer requires an image.model layer
// (that requirement WAS 23STORE-F1 — it made every MLX/NVFP4 artefact read as unavailable). It
// fails closed: a missing manifest, an unparseable manifest, or any absent named blob is "not
// available", never an assumed-loadable default (the L1.1 `available == nil` disease, docs/04 #13).
func (s *OllamaStore) Available(tag string) bool {
	_, blobs, err := s.loadManifest(tag)
	if err != nil {
		return false
	}
	for _, b := range blobs {
		if _, err := os.Stat(s.blobPath(b.Digest)); err != nil {
			return false
		}
	}
	return true
}

// Open returns a reader over the tag's model-layer blob — the bytes the router hashes to verify the
// artefact against the attested digest (router.Serve, §2.3). The caller closes it. It resolves the
// blob through the manifest EVERY call, so a mid-run `ollama cp` that repoints the tag is observed: the
// next Open yields the new tag's different bytes, and the hash breaks.
func (s *OllamaStore) Open(tag string) (io.ReadCloser, error) {
	path, err := s.resolveModelBlob(tag)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path) // #nosec G304 -- path derived from the content-addressed store, not user input
	if err != nil {
		return nil, fmt.Errorf("inference: cannot open weights blob for %q: %w", tag, err)
	}
	return f, nil
}
