//go:build gate

// Gate G-AMW-a — a second manifest SHAPE, the same AB-1 binding question.
//
// OPEN-FINDINGS `24CODE-P67` (HIGH, main-tree product). `CONTRACT.md` is the specification and
// `docs/01` §2.3 + `docs/00` §3 are what it serves. EXPECTED AT HEAD: RED. This gate reports a live
// finding; it is not green-at-head insurance.
//
// THE FINDING, IN ONE SENTENCE. Ollama >= 0.40 writes an extra manifest layer whose mediaType is
// `application/vnd.docker.distribution.manifest.v2+json` (the wrapped original registry manifest) and
// reports THAT layer's digest from `/api/tags`, not the manifest file's own sha256. The appliance's
// `heldByEngine`/`EstablishAtEngine` (services/inference/artefact_binding.go) compare the engine's report
// against the manifest-file hash unconditionally, so a genuinely correct, fully hash-verified artefact
// under this shape is refused as if it were laundered.
//
// WHY THIS CALLS `services/inference` DIRECTLY, NOT A BOOTED `scd`. CONTRACT.md §1: the defect is not a
// wiring gap (the store and the engine ARE joined; `gates/artefact-binding` proved that, frozen, and is
// not re-litigated here) -- it compares the wrong VALUE for one manifest shape, entirely inside this
// package. So this plants a real on-disk store and a real httptest engine and drives the real, exported
// NewOllamaStore / BindStoreToEngine / VerifyOnDisk / EstablishAtEngine -- no stub of the package under
// test, no scd binary boot to re-prove wiring this unit does not touch.
package artefactmanifestwrap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/inference"
)

const (
	mtConfig     = "application/vnd.ollama.image.config"
	mtModel      = "application/vnd.ollama.image.model"
	mtWrappedMan = "application/vnd.docker.distribution.manifest.v2+json"
)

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

// fixtureModel is one planted artefact: where it lives, the tag that resolves it, the bare-hex pin of
// the manifest FILE (what provision-loadout.sh emits and VerifyOnDisk checks, unchanged by this unit),
// and -- when the fixture was planted with a wrapped layer -- that layer's own bare-hex digest, which is
// the value a >= 0.40 engine reports instead of the file hash.
type fixtureModel struct {
	root          string
	tag           string
	pin           string
	wrappedDigest string // "" when this artefact has no wrapped layer
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func blobPath(root, digest string) string {
	return filepath.Join(root, "blobs", "sha256-"+strings.TrimPrefix(digest, "sha256:"))
}

func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("GAMW INCONCLUSIVE: mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("GAMW INCONCLUSIVE: write %s: %v", path, err)
	}
}

// plantArtefact writes a self-consistent GGUF-shaped artefact: a config blob, one weights layer, and --
// when wrapped is true -- a further layer whose mediaType is the Docker-distribution-manifest wrapper,
// exactly the shape `24CODE-P67` measured on `gemma4:31b-it-qat` and `gpt-oss-safeguard:20b`: a layer
// `application/vnd.docker.distribution.manifest.v2+json`, present as an ORDINARY content-addressed blob
// like any other layer (OllamaStore has no mediaType branch -- "ONE path", so step (2) verifies it
// exactly as it verifies the weights layer; this fixture does not special-case it either).
func plantArtefact(t *testing.T, root, name, version, marker string, wrapped bool) fixtureModel {
	t.Helper()
	writeBlob := func(mediaType string, content []byte) jsonLayer {
		d := "sha256:" + sha256Hex(content)
		writeFile(t, blobPath(root, d), content)
		return jsonLayer{MediaType: mediaType, Digest: d, Size: len(content)}
	}

	man := jsonManifest{
		SchemaVersion: 2,
		MediaType:     mtWrappedMan,
		Config:        writeBlob(mtConfig, []byte(`{"engine":"gguf"}`)),
	}
	man.Layers = append(man.Layers, writeBlob(mtModel, []byte("WEIGHTS-BLOB "+marker)))

	var wrappedDigest string
	if wrapped {
		l := writeBlob(mtWrappedMan, []byte(`{"schemaVersion":2,"config":{},"layers":[]}`+
			` -- the wrapped registry manifest for `+marker))
		man.Layers = append(man.Layers, l)
		wrappedDigest = strings.TrimPrefix(l.Digest, "sha256:")
	}

	manBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("GAMW INCONCLUSIVE: marshal manifest: %v", err)
	}
	writeFile(t, filepath.Join(root, "manifests", "registry.ollama.ai", "library", name, version), manBytes)

	return fixtureModel{root: root, tag: name + ":" + version, pin: sha256Hex(manBytes), wrappedDigest: wrappedDigest}
}

// newFakeEngine answers /api/tags the way a real Ollama engine does, reporting exactly the digest this
// gate chooses for the tag -- the one surface this comparison reads (services/inference/artefact_binding.go
// heldByEngine). It does not need to answer anything else: EstablishAtEngine asks only this.
func newFakeEngine(t *testing.T, tag, reportedDigest string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(r.URL.Path, "/api/tags") {
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{
				{"name": tag, "model": tag, "digest": reportedDigest},
			}})
			return
		}
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestGAMWa_WrappedManifestLayerShapeBinds is G-AMW-a. See CONTRACT.md §2/§3: the required outcome is a
// function of whether the engine's reported digest matches the identity that shape states -- the
// manifest file's hash when unwrapped, the wrapped layer's own digest when wrapped -- and nothing else.
func TestGAMWa_WrappedManifestLayerShapeBinds(t *testing.T) {
	const name, version = "amw-model", "1b"

	// CLAUSE 0: the wrapped layer's digest must genuinely differ from the manifest file's own hash, or
	// the "wrapped, consistent" cell below would pass by COINCIDENCE -- the OLD comparison (always
	// against the file hash) would accept it too, and the cell would measure nothing about this unit.
	probe := plantArtefact(t, t.TempDir(), name, version, "probe", true)
	if probe.wrappedDigest == "" || probe.wrappedDigest == probe.pin {
		t.Fatalf("GAMW-a INCONCLUSIVE: the wrapped layer's digest (%q) is empty or equal to the manifest "+
			"file's own hash (%q) -- the two values this gate exists to distinguish are the same value. "+
			"RE-DERIVE the fixture; do NOT read any cell below as evidence.", probe.wrappedDigest, probe.pin)
	}
	t.Logf("GAMW-a clause 0 -- one artefact, two distinct identities: manifest-file hash %s, wrapped-layer "+
		"digest %s", probe.pin, probe.wrappedDigest)

	cells := []struct {
		name          string
		wrapped       bool
		engineReports func(f fixtureModel) string
		mustBind      bool
		why           string
	}{
		{
			name:          "CONTROL -- old shape (no wrapped layer); engine reports the manifest file hash",
			wrapped:       false,
			engineReports: func(f fixtureModel) string { return f.pin },
			mustBind:      true,
			why:           "the shape every rostered model (gpt-oss:20b, gemma4:26b) was pulled under (24CODE-P67) -- must keep binding",
		},
		{
			name:          "CONTROL -- old shape; engine reports a digest that is not the manifest file hash",
			wrapped:       false,
			engineReports: func(f fixtureModel) string { return strings.Repeat("a", 64) },
			mustBind:      false,
			why:           "AB-1 (gates/artefact-binding, frozen) already requires a refusal here, untouched by this unit",
		},
		{
			name:          "THE PROPERTY -- wrapped shape (Ollama >= 0.40); engine reports the WRAPPED LAYER's digest, consistent with disk",
			wrapped:       true,
			engineReports: func(f fixtureModel) string { return f.wrappedDigest },
			mustBind:      true,
			why:           "24CODE-P67: a genuinely correct artefact, hash-verified end to end, refused only because of which value the engine's self-report happens to carry under this shape",
		},
		{
			name:          "THE MIRROR -- wrapped shape; engine reports a digest that is NOT the wrapped layer's (laundered)",
			wrapped:       true,
			engineReports: func(f fixtureModel) string { return sha256Hex([]byte("a different artefact entirely, under the wrapped shape")) },
			mustBind:      false,
			why:           "widening the comparison to admit the wrapped shape must not widen it into accepting ANY digest once a wrapped layer exists on disk",
		},
	}

	for _, c := range cells {
		root := t.TempDir()
		f := plantArtefact(t, root, name, version, "m", c.wrapped)

		store, err := inference.NewOllamaStore(root)
		if err != nil {
			t.Fatalf("GAMW-a INCONCLUSIVE (%s): NewOllamaStore: %v", c.name, err)
		}

		reported := c.engineReports(f)
		eng := newFakeEngine(t, f.tag, reported)

		binding, err := inference.BindStoreToEngine(store, eng.URL)
		if err != nil {
			t.Fatalf("GAMW-a INCONCLUSIVE (%s): BindStoreToEngine: %v", c.name, err)
		}

		// Step (1)+(2) must pass for every cell -- this gate is not about VerifyOnDisk (frozen, owned by
		// gates/loadverify); a cell where this fails has a harness bug, not a product finding.
		if err := binding.VerifyOnDisk(f.tag, f.pin); err != nil {
			t.Fatalf("GAMW-a INCONCLUSIVE (%s): the planted artefact does not pass its OWN pin: %v. "+
				"Harness bug, not a product finding.", c.name, err)
		}

		bindErr := binding.EstablishAtEngine(f.tag, f.pin)
		bound := bindErr == nil

		if bound == c.mustBind {
			continue
		}
		if c.mustBind {
			t.Errorf("GAMW-a FAILED (24CODE-P67) at cell %q: required to BIND and did not.\n"+
				"  wrapped layer present on disk: %v\n"+
				"  manifest-file pin:              %s\n"+
				"  wrapped-layer digest on disk:   %q\n"+
				"  the engine reported:            %s\n"+
				"  EstablishAtEngine refused:       %v\n"+
				"  required because: %s\n\n"+
				"The appliance's §2.3 identity rule still assumes the engine's /api/tags digest is always the "+
				"manifest FILE's own hash. Ollama >= 0.40 wraps the registry manifest as a layer and reports "+
				"THAT layer's digest instead, so a genuinely correct, hash-verified artefact is refused as if "+
				"it were laundered. See services/inference/artefact_binding.go heldByEngine/EstablishAtEngine.",
				c.name, c.wrapped, f.pin, f.wrappedDigest, reported, bindErr, c.why)
		} else {
			t.Errorf("GAMW-a FAILED at cell %q: required to REFUSE and BOUND instead.\n"+
				"  wrapped layer present on disk: %v\n"+
				"  the engine reported:            %s\n"+
				"  required because: %s\n\n"+
				"A fix that widens the comparison to admit the wrapped-manifest shape must still refuse a "+
				"digest that does not match that specific layer -- accepting any digest once a wrapped layer "+
				"is present would defeat AB-1 for every model pulled under Ollama >= 0.40, not repair it for them.",
				c.name, c.wrapped, reported, c.why)
		}
	}
}
