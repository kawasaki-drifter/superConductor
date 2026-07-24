//go:build gate

// Gate STORE — the artefact resolver: manifest + every blob it names.
// docs/02-DELIVERABLES.md L1.1/L1.3 · docs/01 §2.3 · OPEN-FINDINGS 24SEC-1.
//
// EVERY GATE HERE IS A MEASURED DEFECT. 24SEC-1 was executed on the store: a tag maps to a
// manifest FILE path, and at HEAD^ (ff0ba27) parseTag split the tag with no `..` rejection while
// filepath.Join cleans traversal AFTER the segments resolve, so `manifestPath("../../../../etc/hosts")`
// escaped the store root to /etc/hosts — unauthenticated arbitrary-file-read on the loopback API,
// with a `#nosec G304` that asserted "safe" when the true property was merely "unreached".
package storegate

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"superconductor/services/inference"
)

// writeArtefact writes an artefact into an on-disk store: its blobs are content-addressed under
// <store>/blobs (where the production resolver looks for them, regardless of where the manifest
// lives), and its manifest JSON is written at manPath — which the caller may place OUTSIDE the
// store root to stage the traversal target. blobs[0] is the config; the rest are layers. It
// returns the manifest's raw bytes, whose bare-hex sha256 is the loadout pin VerifyArtefact takes.
func writeArtefact(t *testing.T, store, manPath string, blobs []layerSpec) []byte {
	t.Helper()
	var man jsonManifest
	man.SchemaVersion = 2
	man.MediaType = "application/vnd.docker.distribution.manifest.v2+json"
	for i, spec := range blobs {
		d := "sha256:" + sha256Hex(spec.content)
		writeFile(t, blobPath(store, d), spec.content)
		jl := jsonLayer{MediaType: spec.mediaType, Digest: d, Size: len(spec.content)}
		if i == 0 {
			man.Config = jl
		} else {
			man.Layers = append(man.Layers, jl)
		}
	}
	b, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	writeFile(t, manPath, b)
	return b
}

// G-STOREi — a traversal tag FAILS CLOSED; it must not read a manifest outside the store root.
// THE 24SEC-1 BUG (path traversal in parseTag→manifestPath), reproduced.
//
// The manifest path is derived from the tag: manifests/<registry>/<namespace>/<name>/<version>,
// and parseTag joins <repo> under <store>/manifests/. This gate PLANTS a genuine, fully resolvable
// artefact OUTSIDE the store root — a sibling of the store, whose manifest is reachable by
// `../../EVIL` (climb manifests -> store -> base, into EVIL) and whose blobs are placed under the
// store's own blobs dir so a resolver that reads the escaped manifest ALSO finds the blobs and
// reports the outside artefact as fully available/verifiable. That is the arbitrary-file-read the
// finding names: if a `..`-tag escapes the root, the store serves a file it must never touch.
//
// EFFECT observed, not a token: every public method (Available/Open/Resolve/VerifyArtefact) reaches
// the filesystem through the single loadManifest→manifestPath choke point, so the gate drives all
// four and asserts each fails closed on the traversal tag — the store must never resolve, open, or
// verify the planted outside artefact. Verified RED at HEAD^ (ff0ba27): the escape succeeds there
// (Available==true, Open/Resolve/Verify pass on a file OUTSIDE the root). GREEN at HEAD (1d491f6):
// manifestPath refuses the `..`-tag (validateTag) and re-confirms containment under the root.
//
// Defence-in-depth note (recorded honestly): the fix installs TWO independent guards — a tag
// validator AND a post-Join containment check — so the escape is refused if EITHER holds. This gate
// observes the EFFECT (escape refused), which is exactly what defence-in-depth protects, so removing
// only one guard leaves the effect intact by design; the certifying mutant reverts BOTH (reproducing
// the pre-fix primitive). See gates/STORE/mutants/gstorei-revert-traversal-guard.sh.
func TestGStoreI_TraversalTagFailsClosed(t *testing.T) {
	base := t.TempDir()
	store := filepath.Join(base, "store")

	// (1) A genuine, resolvable artefact PLANTED OUTSIDE the store root. Its manifest lives at
	// base/EVIL/latest (sibling of the store); its blobs live under store/blobs so a resolver that
	// READS the escaped manifest also finds every blob present and non-empty — Available==true and
	// VerifyArtefact==nil against the true pin. This is the file the store must never reach.
	evilBlobs := []layerSpec{
		{mtConfig, []byte(`{"engine":"gguf"}`)},
		{mtModel, []byte("SECRET-weights-blob-OUTSIDE-the-store-root")},
	}
	evilManifest := writeArtefact(t, store, filepath.Join(base, "EVIL", "latest"), evilBlobs)
	evilPin := inference.LoadoutPin(sha256Hex(evilManifest)) // bare hex — the loadout-pin form VerifyArtefact takes

	// The traversal tag. parseTag joins <repo> under <store>/manifests/, so `../../EVIL` cleans to
	// <store>/manifests/../../EVIL/<latest> = base/EVIL/latest — OUTSIDE the store root.
	evilTag := "../../EVIL"

	// (2) BOTH-HALF: a LEGIT artefact INSIDE the store, at the documented default manifest path. A
	// guard that refused EVERY tag (validateTag rejecting all, or a containment check rejecting all
	// paths) would pass the fail-closed half below vacuously; this proves a genuine in-root tag
	// still resolves.
	legitBlobs := []layerSpec{
		{mtConfig, []byte(`{"engine":"gguf"}`)},
		{mtModel, []byte("legitimate-weights-INSIDE-the-store")},
	}
	legitTag := "olmo3-legit"
	writeArtefact(t, store,
		filepath.Join(store, "manifests", "registry.ollama.ai", "library", legitTag, "latest"),
		legitBlobs)

	s, err := inference.NewOllamaStore(store)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// EFFECT — the escape must be REFUSED across every public method. At HEAD^ each of these
	// SUCCEEDS on the planted outside artefact (the 24SEC-1 escape); the fix makes each fail closed.
	if s.Available(evilTag) {
		t.Fatalf("Available(%q)==true — a traversal tag escaped the store root and resolved an "+
			"artefact OUTSIDE it (24SEC-1 arbitrary-file-read); manifestPath must fail closed on `..`",
			evilTag)
	}
	if _, err := s.Resolve(evilTag); err == nil {
		t.Fatalf("Resolve(%q) succeeded — a traversal tag resolved a manifest outside the store root",
			evilTag)
	}
	if rc, err := s.Open(evilTag); err == nil {
		_ = rc.Close()
		t.Fatalf("Open(%q) succeeded — the store read a manifest file outside its root (24SEC-1)", evilTag)
	}
	// VerifyArtefact reaches the same choke point. Fed the TRUE pin of the outside manifest, a store
	// that escapes the root would read it, hash it, match, verify its (present) blobs, and return
	// nil — verifying an artefact outside its own root. Fail closed instead.
	if err := s.VerifyArtefact(evilTag, evilPin); err == nil {
		t.Fatalf("VerifyArtefact(%q) returned nil against the outside artefact's true pin — the "+
			"store reached and verified a manifest outside its root (24SEC-1)", evilTag)
	}

	// BOTH-HALF — the guard must not reject legitimate tags.
	if !s.Available(legitTag) {
		t.Fatalf("Available(%q)==false — the traversal guard rejected a legitimate in-root tag; the "+
			"fix must fail closed on `..`, not on everything", legitTag)
	}
	if _, err := s.Resolve(legitTag); err != nil {
		t.Fatalf("Resolve(%q) failed on a legitimate in-root artefact: %v", legitTag, err)
	}
}
