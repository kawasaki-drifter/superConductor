//go:build gate

// G-CEVAL-h (CONTRACT.md §4) — `24CODE-P50`/`D-C11` item 3: the provisioning digest for a
// multi-layer manifest (a `projector` layer alongside the `model` layer — `gemma4:31b-it-qat`'s own
// named shape) must be the SAME digest the appliance's real verifier accepts, driven through the
// REAL `scripts/provision-loadout.sh` subprocess, not a Go-only stand-in for it.
//
// Nothing in this tree drives that script as a subprocess against a multi-layer fixture today:
// `gates/STORE/gstorea_multilayer_test.go` (the OTHER tree's unit, not touched here —
// `ops/conductor/ADDENDUM.md` §0's tree-scope rule) proves the Go-side resolver handles an
// MLX/multi-shard manifest, but it never shells out to `provision-loadout.sh`; every seam that DOES
// call the script (`eval/code_bakeoff.py`'s `run_entrant`, this CONTRACT's own §1) hands it a REAL
// Ollama tag on a REAL box, never a fixture this gate controls.
//
// MEASURED before writing this gate (recorded here, not merely asserted): a disposable probe built
// a synthetic multi-layer manifest (config + model + projector layers, the exact layer set
// `24CODE-P50`'s own repro names) under a temp `OLLAMA_MODELS` root, ran the REAL
// `scripts/provision-loadout.sh` against it, and fed the script's own emitted digest to the REAL
// `inference.(*OllamaStore).VerifyArtefact` over the SAME fixture — it ACCEPTED. The script and the
// Go verifier already agree, end to end, for a multi-layer manifest, via the same whole-manifest-
// file-sha256 convention this CONTRACT's own header comment documents ("Generalised from the old
// single image.model-layer digest..."). This gate FREEZES that already-correct property against
// regression (the mutant below is the non-vacuity control: an old-convention digest — hashing only
// the `model` layer's blob, the shape the script's own header says it moved away from — must be
// REJECTED, proving this gate would catch a regression back to it) rather than inventing a defect
// that could not be reproduced inside this sandbox.
//
// WHAT THIS GATE DOES NOT REACH, NAMED RATHER THAN GUESSED AT: `24CODE-P50` item 3's own repro
// compared the script's digest against "Ollama's manifest id" as reported by the live daemon on the
// real box for the real `gemma4:31b-it-qat` tag — a live value this sandbox cannot read (no access
// to `~/.ollama` or a running Ollama outside this repo). If that live comparison still disagrees
// once this gate is green, the disagreement is not reachable through `scripts/provision-loadout.sh`
// disagreeing with `inference.VerifyArtefact` (this gate would have caught that) — it is a question
// about what the LIVE daemon reports as a model's "id" versus what the on-disk manifest FILE hashes
// to, which is the box's own to measure, not a deterministic fixture's. Recorded as a HOLE in
// CONTRACT.md §5, not silently closed.
package codeeval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"superconductor/services/inference"
)

// cevalHLayer/cevalHManifest mirror an Ollama manifest file on disk — declared locally per this
// package's own convention (gates/STORE/helpers_test.go's header: "each gate package is
// compile-isolated... carries its own fixture builder rather than importing across gate packages").
type cevalHLayer struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int    `json:"size"`
}
type cevalHManifest struct {
	SchemaVersion int           `json:"schemaVersion"`
	MediaType     string        `json:"mediaType"`
	Config        cevalHLayer   `json:"config"`
	Layers        []cevalHLayer `json:"layers"`
}

func cevalHSha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func cevalHBlobPath(root, digest string) string {
	return filepath.Join(root, "blobs", "sha256-"+digest[len("sha256:"):])
}

func cevalHWrite(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-CEVAL-h: mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("G-CEVAL-h: write %s: %v", path, err)
	}
}

// cevalHFixture is one on-disk store root + tag + the manifest's whole-file digest (bare hex, the
// loadout wire form) + the model layer's own blob digest (for the old-convention mutant below).
type cevalHFixture struct {
	root         string
	tag          string
	wholeFileHex string
	modelBlobHex string // bare hex of the model LAYER's blob content, not the manifest
}

// writeCevalHFixture writes a manifest naming config + the given layers (in order) into a fresh
// store root at manifests/registry.ollama.ai/library/<name>/<version>, the script's own default
// path derivation (scripts/provision-loadout.sh's registry/namespace defaulting, mirrored exactly).
func writeCevalHFixture(t *testing.T, name, version string, layers map[string][]byte, modelKey string) cevalHFixture {
	t.Helper()
	root := t.TempDir()

	mkBlob := func(mediaType string, content []byte) cevalHLayer {
		d := "sha256:" + cevalHSha(content)
		cevalHWrite(t, cevalHBlobPath(root, d), content)
		return cevalHLayer{MediaType: mediaType, Digest: d, Size: len(content)}
	}

	man := cevalHManifest{
		SchemaVersion: 2,
		MediaType:     "application/vnd.docker.distribution.manifest.v2+json",
		Config:        mkBlob("application/vnd.ollama.image.config", []byte(`{"engine":"gguf"}`)),
	}
	var modelBlobHex string
	// Deterministic order: model, then projector, then anything else — matters only for readability,
	// never for the digest (the digest is over the whole manifest FILE, not layer order semantics).
	order := []string{"model", "projector"}
	for _, key := range order {
		content, ok := layers[key]
		if !ok {
			continue
		}
		mt := "application/vnd.ollama.image." + key
		jl := mkBlob(mt, content)
		man.Layers = append(man.Layers, jl)
		if key == modelKey {
			modelBlobHex = cevalHSha(content)
		}
	}

	manBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("G-CEVAL-h: marshal manifest: %v", err)
	}
	manPath := filepath.Join(root, "manifests", "registry.ollama.ai", "library", name, version)
	cevalHWrite(t, manPath, manBytes)

	return cevalHFixture{
		root:         root,
		tag:          name + ":" + version,
		wholeFileHex: cevalHSha(manBytes),
		modelBlobHex: modelBlobHex,
	}
}

// runProvisionLoadout drives the REAL scripts/provision-loadout.sh as a subprocess against root,
// and returns the ONE entry's emitted digest (bare hex).
func runProvisionLoadout(t *testing.T, root, tag, name string) string {
	t.Helper()
	script := filepath.Join(repoRoot(t), "scripts", "provision-loadout.sh")
	cmd := exec.Command("bash", script, tag, name, "T2", "gguf", "code")
	cmd.Env = append(os.Environ(), "OLLAMA_MODELS="+root)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("G-CEVAL-h: provision-loadout.sh %s: %v\nstderr=%s", tag, err, errb.String())
	}
	var loadout struct {
		Entries []struct {
			Digest string `json:"digest"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(out.Bytes(), &loadout); err != nil {
		t.Fatalf("G-CEVAL-h: parsing loadout JSON: %v\nraw=%s", err, out.String())
	}
	if len(loadout.Entries) != 1 {
		t.Fatalf("G-CEVAL-h: want 1 loadout entry, got %d: %s", len(loadout.Entries), out.String())
	}
	return loadout.Entries[0].Digest
}

// TestGCevalH_MultiLayerProvisioningDigestRoundTrips drives the real script against a multi-layer
// (model+projector) fixture AND a single-layer (model-only, GGUF) fixture, and asserts the script's
// own emitted digest is exactly what the real Go verifier accepts for that same on-disk artefact —
// in BOTH shapes, so the multi-layer case cannot pass merely because every shape happens to.
func TestGCevalH_MultiLayerProvisioningDigestRoundTrips(t *testing.T) {
	cases := []struct {
		name   string
		layers map[string][]byte
	}{
		{"single-layer (GGUF, non-vacuity control)", map[string][]byte{
			"model": []byte("model-weights-blob-single-layer"),
		}},
		{"multi-layer (model+projector, 24CODE-P50's own named shape)", map[string][]byte{
			"model":     []byte("model-weights-blob-multi-layer"),
			"projector": []byte("projector-weights-blob-multi-layer"),
		}},
	}

	for i, tc := range cases {
		name := "zzceval-h-" + string(rune('a'+i))
		fx := writeCevalHFixture(t, name, "9b", tc.layers, "model")

		digest := runProvisionLoadout(t, fx.root, fx.tag, name)
		if digest != fx.wholeFileHex {
			t.Fatalf("G-CEVAL-h FAILED [%s]: script emitted digest %s, want the manifest FILE's own "+
				"whole-file sha256 %s", tc.name, digest, fx.wholeFileHex)
		}

		store, err := inference.NewOllamaStore(fx.root)
		if err != nil {
			t.Fatalf("G-CEVAL-h [%s]: NewOllamaStore: %v", tc.name, err)
		}
		if verr := store.VerifyArtefact(fx.tag, inference.LoadoutPin(digest)); verr != nil {
			t.Fatalf("G-CEVAL-h FAILED [%s] (24CODE-P50/D-C11 item 3): the appliance's own verifier "+
				"REJECTED the script's own digest for this artefact: %v", tc.name, verr)
		}

		// THE MUTANT / NON-VACUITY CONTROL: the OLD convention this script's own header comment says
		// it moved away from ("the old single image.model-layer digest") hashed just the model
		// layer's blob content, not the whole manifest file. For the multi-layer fixture that value
		// is DIFFERENT from the whole-file hash (a projector layer changes the file without changing
		// the model blob) — so if a regression reintroduced that convention, VerifyArtefact must
		// REJECT it, proving this gate is not merely "whatever the script emits, accept it".
		if fx.modelBlobHex != fx.wholeFileHex {
			if verr := store.VerifyArtefact(fx.tag, inference.LoadoutPin(fx.modelBlobHex)); verr == nil {
				t.Fatalf("G-CEVAL-h FAILED [%s]: VerifyArtefact ACCEPTED the OLD single-model-layer "+
					"digest (%s) for a manifest whose real whole-file identity is %s — a regression to "+
					"the retired per-layer convention would pass unnoticed", tc.name, fx.modelBlobHex, fx.wholeFileHex)
			}
		}
	}
}
