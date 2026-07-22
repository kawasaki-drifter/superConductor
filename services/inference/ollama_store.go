// Package inference is the production model boundary: the LIVE Ollama ModelProvider (docs/08 §2,
// docs/02 L1.3) and the on-disk resolver that binds an Ollama tag to the WEIGHTS-LAYER BLOB the router
// hash-verifies (docs/01 §2.3). It is the counterpart to the //go:build gate fixture provider — the
// real engine that drives real weights — and its conformance gate is LIVE (gates/L1.3, //go:build
// livegate). Nothing here re-verifies a blob: router.Serve already did (§2.3) and refused otherwise.
package inference

import (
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

// ollamaManifest is the subset of an Ollama manifest we read: the layer list. Each layer carries a
// mediaType and a content-addressed digest (`sha256:<hex>`).
type ollamaManifest struct {
	Layers []struct {
		MediaType string `json:"mediaType"`
		Digest    string `json:"digest"`
	} `json:"layers"`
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

// Available reports whether the tag is resolvable to a weights blob on disk — the router's PERFORMANCE
// oracle (docs/01 §2, applied after tier eligibility). It fails closed: any resolution error (no
// manifest, no model layer, missing blob) is "not available", never an assumed-loadable default (the
// L1.1 `available == nil` disease, docs/04 #13).
func (s *OllamaStore) Available(tag string) bool {
	path, err := s.resolveModelBlob(tag)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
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
