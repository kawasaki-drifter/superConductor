package inference

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/router"
)

// writeModel plants a fake Ollama model in a store root: a manifest under
// manifests/registry.ollama.ai/library/<name>/<tag> whose model layer points at a blob of `weights`.
// Returns the model-layer digest (hex, no prefix) — the value provisioning attests as Entry.Digest.
func writeModel(t *testing.T, root, name, tag string, weights []byte) string {
	t.Helper()
	sum := sha256.Sum256(weights)
	digest := hex.EncodeToString(sum[:])

	blobs := filepath.Join(root, "blobs")
	if err := os.MkdirAll(blobs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blobs, "sha256-"+digest), weights, 0o644); err != nil {
		t.Fatal(err)
	}
	// The manifest also names a params layer (sha256:deadbeef); write its blob too so the §2.3
	// Available (every named blob present on disk) is satisfied. Its bytes need not hash to the
	// stated digest — Available is presence/parse only, never a content hash.
	if err := os.WriteFile(filepath.Join(blobs, "sha256-deadbeef"), []byte("params"), 0o644); err != nil {
		t.Fatal(err)
	}

	mdir := filepath.Join(root, "manifests", "registry.ollama.ai", "library", name)
	if err := os.MkdirAll(mdir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := map[string]any{
		"layers": []map[string]any{
			{"mediaType": "application/vnd.ollama.image.params", "digest": "sha256:deadbeef", "size": 3},
			{"mediaType": modelMediaType, "digest": "sha256:" + digest, "size": len(weights)},
		},
	}
	b, _ := json.Marshal(manifest)
	if err := os.WriteFile(filepath.Join(mdir, tag), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return digest
}

func TestOllamaStore_ResolvesModelLayerBlob(t *testing.T) {
	root := t.TempDir()
	weights := []byte("genuine-olmo-weights")
	digest := writeModel(t, root, "olmo3-instruct", "7b", weights)

	store := &OllamaStore{root: root}
	if !store.Available("olmo3-instruct:7b") {
		t.Fatal("Available=false for a resolvable tag")
	}
	rc, err := store.Open("olmo3-instruct:7b")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	got, _ := io.ReadAll(rc)
	if string(got) != string(weights) {
		t.Fatalf("Open yielded %q, want the model-layer blob %q", got, weights)
	}

	// The digest the store's blob hashes to must equal what a manifest read attests — the whole §2.3
	// binding. router.Serve recomputes this; it must match.
	sum := sha256.Sum256(got)
	if hex.EncodeToString(sum[:]) != digest {
		t.Fatal("opened bytes do not hash to the attested model-layer digest")
	}
}

// The §2.3 property at unit level: attest a genuine digest, then repoint the tag at DIFFERENT weights
// (the `ollama cp` swap) and confirm router.Serve — over this store's real open — REFUSES. This is the
// bite: without the digest check it would serve the foreign blob.
func TestOllamaStore_SwapRefusedByServe(t *testing.T) {
	root := t.TempDir()
	genuineDigest := writeModel(t, root, "olmo3-instruct", "7b", []byte("genuine-olmo-weights"))
	store := &OllamaStore{root: root}

	manifest := router.Manifest{Entries: []router.Entry{{
		Name: "olmo3-instruct:7b", Capability: router.Reason, Tier: router.T1,
		Origin: "AI2", License: "Apache-2.0", Digest: genuineDigest, Priority: 1,
	}}}
	rtr, err := router.New(manifest, store.Available, store.Open)
	if err != nil {
		t.Fatal(err)
	}

	// Honest artefact serves.
	if _, err := rtr.Serve(context.Background(), router.Reason, "unclassified"); err != nil {
		t.Fatalf("genuine model refused: %v", err)
	}

	// Swap: rewrite the tag's manifest to point at foreign weights (a new blob) — attested digest unchanged.
	writeModel(t, root, "olmo3-instruct", "7b", []byte("foreign-llama-guard-weights"))
	if _, err := rtr.Serve(context.Background(), router.Reason, "unclassified"); err == nil {
		t.Fatal("Serve accepted a tag whose weights were swapped under it — §2.3 binding is cosmetic")
	}
}

func TestOllamaStore_FailsClosedOnMissing(t *testing.T) {
	store := &OllamaStore{root: t.TempDir()}
	if store.Available("nope:latest") {
		t.Fatal("Available=true for a tag with no manifest — must fail closed (docs/04 #13)")
	}
	if _, err := store.Open("nope:latest"); err == nil {
		t.Fatal("Open succeeded for a tag with no manifest")
	}

	// A manifest with no model layer resolves nothing.
	root := t.TempDir()
	mdir := filepath.Join(root, "manifests", "registry.ollama.ai", "library", "bad")
	_ = os.MkdirAll(mdir, 0o755)
	_ = os.WriteFile(filepath.Join(mdir, "latest"), []byte(`{"layers":[{"mediaType":"application/vnd.ollama.image.params","digest":"sha256:x"}]}`), 0o644)
	s2 := &OllamaStore{root: root}
	if s2.Available("bad:latest") {
		t.Fatal("Available=true for a manifest with no model layer")
	}
}

func TestParseTag(t *testing.T) {
	cases := []struct{ in, reg, ns, name, ver string }{
		{"olmo3-instruct:7b", "registry.ollama.ai", "library", "olmo3-instruct", "7b"},
		{"olmo3-instruct", "registry.ollama.ai", "library", "olmo3-instruct", "latest"},
		{"sc-live-reason:probe", "registry.ollama.ai", "library", "sc-live-reason", "probe"},
		{"myns/mymodel:v2", "registry.ollama.ai", "myns", "mymodel", "v2"},
		{"reg.example.com/team/mdl:tag", "reg.example.com", "team", "mdl", "tag"},
	}
	for _, c := range cases {
		reg, ns, name, ver := parseTag(c.in)
		if reg != c.reg || ns != c.ns || name != c.name || ver != c.ver {
			t.Errorf("parseTag(%q) = %q/%q/%q/%q, want %q/%q/%q/%q",
				c.in, reg, ns, name, ver, c.reg, c.ns, c.name, c.ver)
		}
	}
}
