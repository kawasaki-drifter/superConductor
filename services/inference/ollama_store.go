// Package inference is the production model boundary: the LIVE Ollama ModelProvider (docs/08 §2,
// docs/02 L1.3) and the on-disk resolver that binds an Ollama tag to the WEIGHTS-LAYER BLOB the router
// hash-verifies (docs/01 §2.3). It is the counterpart to the //go:build gate fixture provider — the
// real engine that drives real weights — and its conformance gate is LIVE (gates/L1.3, //go:build
// livegate). Nothing here re-verifies a blob: router.Serve already did (§2.3) and refused otherwise.
package inference

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"superconductor/core/artefact"
)

// OllamaStore resolves an Ollama tag to its artefact — the manifest and every blob it names (§2.3,
// DECISION 2026-07-23) — reading the real content-addressed store under root (default
// ~/.ollama/models). It supplies the router's two injected seams (router.New): Available (does the
// tag's manifest parse and is every named blob present?) and Open (a reader over the manifest bytes,
// the artefact's identity — the Merkle root over every blob digest — which the router hashes against
// the attested manifest digest). So this type is where "the tag can lie; the artefact cannot" becomes
// filesystem reality: an `ollama cp` rewrites the manifest, its bytes change, and Serve's hash breaks.
// There is ONE resolution path (loadManifest) with no branch on engine or mediaType — a GGUF artefact
// (one image.model layer) and an MLX/NVFP4 artefact (many image.tensor shards, no image.model) are the
// same rule, so whatever is Available is Openable (23STORE-F1 F2).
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

// LoadoutPin (23STORE-F5) is the operator's ATTESTATION of an artefact's identity: the bare
// lowercase-hex sha256 of the manifest file, exactly as scripts/provision-loadout.sh emits
// (hexdigest()) and router.Serve compares (Entry.Digest). It is the ONLY thing VerifyArtefact
// checks the on-disk artefact against.
type LoadoutPin string

// ManifestDigest (23STORE-F5) is the identity Resolve COMPUTES from the on-disk manifest bytes:
// "sha256:"+hex, Ollama's native prefixed form — a resolved FACT, not an attestation. It is a
// DISTINCT type from LoadoutPin: the two are byte-different formats (prefixed vs bare) produced by
// different parties (the store vs the operator), so passing a ManifestDigest where a LoadoutPin is
// wanted — VerifyArtefact(tag, Resolve(tag).ManifestDigest) — is 23STORE-F4/F5 and, with these
// types, a COMPILE ERROR (G-STOREj) rather than a fail-closed-on-everything runtime bug.
type ManifestDigest string

// Artefact is the resolved identity of a model in the Ollama store. docs/01 §2.3 (DECISION
// 2026-07-23): the artefact is the MANIFEST and every blob it names — GGUF's single image.model
// layer is the degenerate one-layer case of the same rule.
type Artefact struct {
	// ManifestDigest is "sha256:<hex>" of the manifest FILE's raw bytes — the Merkle root the
	// loadout pins (it transitively commits to the complete layer-digest list).
	ManifestDigest ManifestDigest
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
	path, err := s.manifestPath(tag)
	if err != nil {
		return nil, nil, err
	}
	// BOUNDED BEFORE IT IS ATTEMPTED (OPEN-FINDINGS 24COST-P2, gates/bounded-read/CONTRACT.md §1 site 3).
	// MEASURED by the prover: `PANIC: makeslice: cap out of range` over a manifest of 1 PiB apparent size and
	// one allocated block. Containment to the store root — which manifestPath does establish, 24SEC-1 — says
	// where the artefact may be; it says nothing about what reading it costs, and those are different
	// questions asked of the same path.
	raw, err = artefact.ReadWhole(path, artefact.ControlFileMax)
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
	return Artefact{ManifestDigest: ManifestDigest("sha256:" + hashBytes(raw)), Blobs: blobs}, nil
}

// VerifyArtefact is the LOAD-TIME act (docs/01 §2.3 — "verification is a load-time act, never an
// availability act"). It returns nil iff BOTH hold, and an error (fail closed) otherwise:
//
//	(1) the manifest FILE's bytes hash to pinnedManifestDigest, AND
//	(2) every blob the manifest names is present AND hashes to the digest the manifest states.
//
// ONE path: GGUF's single model layer is the degenerate case of "every named blob"; there is no
// branch on engine or format that decides WHETHER, or WHICH blobs, to verify.
func (s *OllamaStore) VerifyArtefact(tag string, pin LoadoutPin) error {
	raw, blobs, err := s.loadManifest(tag)
	if err != nil {
		return err
	}
	// The loadout pin is bare lowercase hex (provision-loadout.sh's hexdigest(), the same form
	// router.Serve compares against Entry.Digest). Compare bare hex to bare hex — do NOT prepend
	// "sha256:" and do NOT normalise-to-accept-both (gates/STORE/CONTRACT.md, 23STORE-F4). The pin
	// is a LoadoutPin (23STORE-F5) — a distinct type from Resolve().ManifestDigest so the natural
	// mis-wire will not compile — converted to string only for the bare-hex comparison here.
	if got := hashBytes(raw); got != string(pin) {
		return fmt.Errorf("inference: manifest identity for %q is %s, loadout pinned %s — not the pinned artefact", tag, got, string(pin))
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
//
// THE ENTRY TYPE IS DECIDED BEFORE THE HASH, AND THIS FUNCTION IS WHY THAT DECISION IS NOT INSIDE
// ReadWhole (OPEN-FINDINGS 24COST-P7, HIGH, prover pass 47; gates/bounded-read/CONTRACT.md §5 BR-7).
// It used to be a bare os.Open, which is O_RDONLY with no O_NONBLOCK: open(2) on a fifo waits for a
// peer, so a blob planted as a named pipe hung the LOAD PATH — MEASURED three times independently,
// by the builder, then the prover, then G-BR-h, all of them "DID NOT RETURN". `24COST-P4` had already
// closed exactly this at core/artefact.ReadWhole one round earlier, and this site did not inherit it
// for a reason that is the finding rather than an oversight: BR-1's class was whole-FILE reads, a
// streaming digest read is not one, so the site was invisible to a grep for the class AND ineligible
// for the class's own fix — a 21 GB NVFP4 shard must never be buffered, and buffering is all
// ReadWhole does. **The precondition is separable from the buffering strategy**, so it now lives
// alone in artefact.OpenRegular and this function takes it and streams.
//
// AND THE REFUSAL IS A DECISION, NOT A READ. A fifo WITH a writer opens fine even under O_NONBLOCK,
// and io.Copy over one never reaches EOF while the writer lives — so an entry-type check that ran
// after the first byte moved would still hang, and one that merely produced SOME error would be the
// vacuity G-BR-f was measured to have. OpenRegular fstats the descriptor and consumes nothing, which
// is what G-BR-i asserts by counting the bytes still in the pipe afterwards.
func (s *OllamaStore) verifyBlob(digest string) error {
	f, _, err := artefact.OpenRegular(s.blobPath(digest))
	if err != nil {
		return fmt.Errorf("named blob %s cannot be hashed: %w", digest, err)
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
//
// It fails closed on a tag that would escape the store root (24SEC-1, 2026-07-24). parseTag is a pure
// string split with no ".." rejection, and filepath.Join cleans traversal AFTER the segments resolve,
// so a tag like "../../../../etc/hosts" would otherwise map to /etc/hosts. Two independent guards,
// defence in depth: validateTag rejects a traversal/separator/NUL/leading-slash segment at the
// boundary, and the containment check confirms the built path is still under the store root — so
// confinement does not depend on every future caller validating the tag first. This is the single
// tag→filesystem-path derivation; every public method (Available/Open/Resolve/VerifyArtefact) reaches
// it through loadManifest, so guarding here closes the primitive for all of them.
func (s *OllamaStore) manifestPath(tag string) (string, error) {
	if err := validateTag(tag); err != nil {
		return "", fmt.Errorf("inference: refusing tag %q: %w", tag, err)
	}
	registry, namespace, name, version := parseTag(tag)
	path := filepath.Join(s.root, "manifests", registry, namespace, name, version)
	root := filepath.Clean(s.root)
	if clean := filepath.Clean(path); clean != root && !strings.HasPrefix(clean, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("inference: refusing tag %q: manifest path %q escapes store root %q", tag, path, s.root)
	}
	return path, nil
}

// validateTag rejects any tag whose '/'-delimited segments (plus the ':'-suffixed version) could
// traverse out of the store root when joined into a filesystem path (24SEC-1). A tag is
// `[registry/][namespace/]name[:version]` over a plain-path-element charset; a ".." or "." segment, a
// segment carrying its own path separator, a NUL, or a leading separator is not a tag. An empty
// segment is left to parseTag/filepath.Join (which drop it) and to the containment check.
func validateTag(tag string) error {
	if tag == "" {
		return fmt.Errorf("empty tag")
	}
	if strings.ContainsRune(tag, 0) {
		return fmt.Errorf("tag contains NUL")
	}
	if strings.HasPrefix(tag, "/") {
		return fmt.Errorf("tag has a leading path separator")
	}
	repo, version, _ := strings.Cut(tag, ":")
	for _, seg := range append(strings.Split(repo, "/"), version) {
		if seg == ".." || seg == "." {
			return fmt.Errorf("tag segment %q is a path-traversal element", seg)
		}
		if strings.ContainsAny(seg, `/\`) {
			return fmt.Errorf("tag segment %q contains a path separator", seg)
		}
	}
	return nil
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

// Available reports whether the tag's artefact is loadable — the router's PERFORMANCE oracle
// (docs/01 §2, applied after tier eligibility), consulted per routing decision. §2.3: it is
// true iff the manifest parses AND every blob it names is present on disk AND non-empty —
// presence and parse ONLY, never a content hash (that is VerifyArtefact, a load-time act; hashing
// here would put a full-artefact hash on every routing decision). It no longer requires an
// image.model layer (that requirement WAS 23STORE-F1 — it made every MLX/NVFP4 artefact read as
// unavailable). It fails closed: a missing manifest, an unparseable manifest, or any absent named
// blob is "not available", never an assumed-loadable default (the L1.1 `available == nil` disease,
// docs/04 #13).
//
// "Non-empty" is os.Stat's Size()>0 — the file metadata the presence stat ALREADY returns, not a
// read or hash of the blob's bytes, so it stays inside the frozen presence-and-parse semantics.
// A present-but-ZERO-BYTE named blob (an interrupted/partial provisioning write at the
// content-addressed path) would otherwise pass the bare os.Stat directory-entry check while
// holding no weights — docs/04 #6, one level below G-STOREf's blobless-manifest guard (23GATE-F1).
// Content MISMATCH (right size, wrong bytes) stays VerifyArtefact's load-time Merkle job — G-STOREd
// deliberately keeps Available==true over a present-but-corrupt blob — so this draws the line at
// content PRESENCE (size), never content CORRECTNESS (hash).
func (s *OllamaStore) Available(tag string) bool {
	_, blobs, err := s.loadManifest(tag)
	if err != nil {
		return false
	}
	for _, b := range blobs {
		info, err := os.Stat(s.blobPath(b.Digest))
		if err != nil || info.Size() == 0 {
			return false
		}
	}
	return true
}

// Open returns a reader over the tag's artefact IDENTITY — the manifest file bytes, which are the
// Merkle root over every blob digest the artefact names (§2.3). This is the stream router.Serve hashes
// against the attested digest: the pinned digest is the MANIFEST digest, so a matching hash proves the
// tag still resolves to the attested artefact. It resolves through the SAME loadManifest as
// Available/Resolve/VerifyArtefact — ONE path, no image.model/mediaType branch — so an MLX/NVFP4
// artefact (no image.model layer, K image.tensor shards) is as openable as a GGUF one: whatever is
// Available is Openable (23STORE-F1 F2). loadManifest fails closed on a missing/unparseable/blobless
// manifest, so Open never yields an identity for a partial artefact.
//
// This is CHEAP by construction (the manifest is a few KB, not the ~21 GB of weights) and it is the
// anti-SWAP check: a mid-run `ollama cp` rewrites the manifest to list different blob digests, so the
// next Open yields different bytes and Serve's hash breaks. It is NOT the anti-CORRUPTION check — a blob
// tampered without touching the manifest is caught by VerifyArtefact's load-time Merkle pass (§2.3:
// "verification is a load-time act"), which hashes every named blob's contents. Serve verifies the
// tag→manifest binding; VerifyArtefact verifies the manifest→blobs binding. The caller closes the reader.
func (s *OllamaStore) Open(tag string) (io.ReadCloser, error) {
	raw, _, err := s.loadManifest(tag)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(raw)), nil
}
