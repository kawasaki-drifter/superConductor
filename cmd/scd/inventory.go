package main

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"

	"superconductor/services/inference"
)

// GET /v1/inventory — what this appliance is running, for the System surface: the models it uses with the
// provenance the loadout records for each, and the versions of the open-source components underneath.
// Read-only. Operator's request of 2026-10-12 ("a list of the loaded models and their provenance and the
// versions of any open source tools like Ollama").
//
// THE RULE FOR EVERY VALUE HERE: it is served with where it came from, and a value nothing on this box
// records is served EMPTY — the shell prints "not recorded". Nothing is filled in from general knowledge
// of what a file probably is. An origin or a licence appears only when the loadout carries it, which today
// it does for the Ollama-served entries and for nothing else; the empty cells are the appliance's real
// bill-of-materials gap, shown rather than papered over.
//
// WHAT IS A FACT AND WHAT IS A CHECK. `digest` with `digest_source: "loadout"` is the pin the operator
// provisioned. `state` says what this process established about it: "verified" means the engine that
// answers the verbs holds exactly the pinned artefact under that tag RIGHT NOW (the same question Serve
// asks before every answer); "active" means the specialist was started against its pins at boot. A model
// the appliance uses that NO pin covers (the content guard) says so in `pinned_by`.

type inventoryModel struct {
	Role         string `json:"role"`          // what the model does here: reason, guard, entail, rerank, pdf extraction, …
	Name         string `json:"name"`          // the engine tag, or the artefact's file name
	Runtime      string `json:"runtime"`       // what executes it
	Tier         string `json:"tier"`          // loadout tier; empty when the loadout records none
	Origin       string `json:"origin"`        // as the loadout records it; empty = not recorded
	License      string `json:"license"`       // as the loadout records it; empty = not recorded
	Digest       string `json:"digest"`        // sha256, lowercase hex; empty = none established
	DigestSource string `json:"digest_source"` // "loadout" | "boot" (hashed at start) | "engine" (the engine's own report) | ""
	PinnedBy     string `json:"pinned_by"`     // "loadout" | "environment" | "none" | "built in"
	State        string `json:"state"`         // closed vocabulary, see inventoryStates
}

type inventoryTool struct {
	Name    string `json:"name"`
	Version string `json:"version"` // empty = not established
	Kind    string `json:"kind"`    // "runtime" | "go-module" | "python-package"
	Source  string `json:"source"`  // how this process knows the version
}

type inventoryDoc struct {
	// Loadout: "loaded" (SC_LOADOUT names a readable loadout), "none" (unprovisioned), "unreadable".
	Loadout string           `json:"loadout"`
	Models  []inventoryModel `json:"models"`
	Tools   []inventoryTool  `json:"tools"`
}

// The closed vocabulary of inventoryModel.State.
const (
	invVerified     = "verified"          // the engine holds exactly the pinned artefact under this tag
	invMismatch     = "mismatch"          // the engine holds a different artefact under this tag
	invNotConfirmed = "not confirmed"     // the engine did not answer the question
	invHeld         = "held by engine"    // unpinned model: the engine has it; nothing attests which bytes
	invActive       = "active"            // specialist started against its pins at boot
	invInactive     = "inactive"          // specialist named but not running; the fallback is in use
	invAtIngest     = "checked at ingest" // pinned tree, verified each time documents are ingested
)

// specialistActivation is what activateEntail / activateRerank established at boot, kept so the inventory
// reports the process's own record instead of re-deriving it from the environment a second time.
type specialistActivation struct {
	Attempted   bool
	Active      bool
	Source      string // "loadout" | "environment"
	ModelPath   string
	ModelSHA256 string
	ORTLibPath  string
}

var (
	entailActivation specialistActivation
	rerankActivation specialistActivation
)

func noteSpecialist(dst *specialistActivation, source string, active bool, modelPath, modelSHA256, ortLibPath string) {
	*dst = specialistActivation{Attempted: true, Active: active, Source: source,
		ModelPath: modelPath, ModelSHA256: modelSHA256, ORTLibPath: ortLibPath}
}

func (s *server) handleInventory(w http.ResponseWriter, r *http.Request) {
	doc := inventoryDoc{Loadout: "none", Models: []inventoryModel{}, Tools: []inventoryTool{}}

	// The engine is asked for its version FIRST and once. If it does not answer, the per-model questions
	// below are not asked at all: each would wait out its own timeout to learn the same thing.
	engineVersion, engineUp := "", false
	if s.engine != nil {
		engineVersion, engineUp = s.engine.EngineVersion(r.Context())
	}
	held := func(tag string) (string, bool) {
		if !engineUp {
			return "", false
		}
		return s.engine.HeldDigest(tag)
	}

	loadoutPath := os.Getenv("SC_LOADOUT")
	listed := map[string]bool{} // engine tags already given a row
	if loadoutPath != "" {
		if manifest, err := inference.LoadManifest(loadoutPath); err != nil {
			doc.Loadout = "unreadable"
		} else {
			doc.Loadout = "loaded"
			inLoadout := map[string]bool{}
			for _, e := range manifest.Entries {
				inLoadout[e.Name+"|"+e.Digest] = true
			}
			// The entries the verbs actually route by: the loadout's, with the bake-off challenger seam
			// applied exactly as wireVerbs applies it — so a challenger run cannot show the loadout's
			// model while a different one answers.
			served, cerr := applyGeneratorChallenger(manifest)
			if cerr != nil {
				served = manifest
			}
			for _, e := range served.Entries {
				pin := normaliseDigest(e.Digest)
				m := inventoryModel{Role: string(e.Capability), Name: e.Name, Runtime: "Ollama",
					Tier: string(e.Tier), Origin: e.Origin, License: e.License,
					Digest: pin, DigestSource: "loadout", PinnedBy: "loadout", State: invNotConfirmed}
				if !inLoadout[e.Name+"|"+e.Digest] {
					m.DigestSource, m.PinnedBy = "environment", "environment"
				}
				if d, ok := held(e.Name); ok {
					m.State = invMismatch
					if d == pin {
						m.State = invVerified
					}
				}
				listed[e.Name] = true
				doc.Models = append(doc.Models, m)
			}
		}
	}

	// The content guard runs on the same engine under a tag NO loadout pins (verbs_prod.go: SC_GUARD_MODEL
	// or the built-in default). Its digest here is the engine's own report and is labelled as that.
	if s.guardModel != "" && !listed[s.guardModel] {
		m := inventoryModel{Role: "guard", Name: s.guardModel, Runtime: "Ollama", PinnedBy: "none", State: invNotConfirmed}
		if d, ok := held(s.guardModel); ok {
			m.Digest, m.DigestSource, m.State = d, "engine", invHeld
		}
		doc.Models = append(doc.Models, m)
	}

	doc.Models = append(doc.Models, specialistRows("entail", "scd-entail on ONNX Runtime", entailActivation)...)
	if !entailActivation.Active {
		// What actually vetoes claims when no specialist is running.
		doc.Models = append(doc.Models, inventoryModel{Role: "entail", Name: "lexical veto", Runtime: "scd",
			PinnedBy: "built in", State: invActive})
	}
	doc.Models = append(doc.Models, specialistRows("rerank", "scd-rerank on ONNX Runtime", rerankActivation)...)

	var doclingRoot string
	if loadoutPath != "" {
		if pdf, err := inference.LoadPDFExtraction(loadoutPath); err == nil && pdf != nil {
			doclingRoot = pdf.Path
			doc.Models = append(doc.Models, inventoryModel{Role: "pdf extraction",
				Name: "Docling runtime and models (one pinned tree)", Runtime: "Docling",
				Digest: normaliseDigest(pdf.ManifestSHA256), DigestSource: "loadout", PinnedBy: "loadout",
				State: invAtIngest})
		}
	}

	// --- open-source components and their versions -----------------------------------------------------
	if s.engine != nil {
		t := inventoryTool{Name: "Ollama", Version: engineVersion, Kind: "runtime",
			Source: "reported by the engine at " + s.engine.EngineRoot()}
		if !engineUp {
			t.Source = "the engine at " + s.engine.EngineRoot() + " did not answer"
		}
		doc.Tools = append(doc.Tools, t)
	}
	seenORT := map[string]bool{}
	for _, a := range []specialistActivation{entailActivation, rerankActivation} {
		if v := ortVersionFromPath(a.ORTLibPath); a.Active && v != "" && !seenORT[v] {
			seenORT[v] = true
			doc.Tools = append(doc.Tools, inventoryTool{Name: "ONNX Runtime", Version: v, Kind: "runtime",
				Source: "file name of the pinned library"})
		}
	}
	py, pkgs := doclingTreeVersions(doclingRoot)
	for _, p := range pkgs {
		if p.Name == "docling" {
			doc.Tools = append(doc.Tools, inventoryTool{Name: "Docling", Version: p.Version, Kind: "runtime",
				Source: "package metadata in the pinned Docling tree"})
		}
	}
	if py != "" {
		doc.Tools = append(doc.Tools, inventoryTool{Name: "Python (Docling's own)", Version: py, Kind: "runtime",
			Source: "directory name in the pinned Docling tree"})
	}
	doc.Tools = append(doc.Tools,
		inventoryTool{Name: "SQLite", Version: sqliteLibraryVersion, Kind: "runtime", Source: "compiled into scd"},
		inventoryTool{Name: "Go", Version: strings.TrimPrefix(runtime.Version(), "go"), Kind: "runtime", Source: "compiled into scd"})
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Replace != nil {
				d = d.Replace
			}
			doc.Tools = append(doc.Tools, inventoryTool{Name: d.Path, Version: strings.TrimPrefix(d.Version, "v"),
				Kind: "go-module", Source: "compiled into scd"})
		}
	}
	for _, p := range pkgs {
		doc.Tools = append(doc.Tools, inventoryTool{Name: p.Name, Version: p.Version, Kind: "python-package",
			Source: "package metadata in the pinned Docling tree"})
	}
	writeJSON(w, doc)
}

func specialistRows(role, runtimeName string, a specialistActivation) []inventoryModel {
	if !a.Attempted {
		return nil
	}
	m := inventoryModel{Role: role, Name: filepath.Base(a.ModelPath), Runtime: runtimeName,
		Digest: normaliseDigest(a.ModelSHA256), PinnedBy: a.Source, State: invInactive}
	if a.ModelPath == "" {
		m.Name = "specialist model"
	}
	switch {
	case m.Digest == "":
	case a.Source == "loadout":
		m.DigestSource = "loadout"
	default:
		m.DigestSource = "boot"
	}
	if a.Active {
		m.State = invActive
	}
	return []inventoryModel{m}
}

func normaliseDigest(d string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "sha256:")
}

var ortLibVersion = regexp.MustCompile(`^libonnxruntime\.([0-9]{1,4}(?:\.[0-9]{1,4}){1,3})\.(?:dylib|so)$`)

// ortVersionFromPath reads ONNX Runtime's version out of the pinned library's file name
// (libonnxruntime.1.29.0.dylib). The file's bytes are pinned by sha256; its name is what the build that
// produced it called it, and the Source column says that is where the version comes from.
func ortVersionFromPath(p string) string {
	if p == "" {
		return ""
	}
	if m := ortLibVersion.FindStringSubmatch(filepath.Base(p)); m != nil {
		return m[1]
	}
	return ""
}

type pyPackage struct{ Name, Version string }

var (
	distInfoName = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.]{0,63})-([0-9][0-9A-Za-z.+!_]{0,39})\.dist-info$`)
	cpythonDir   = regexp.MustCompile(`^cpython-([0-9]{1,2}\.[0-9]{1,3}\.[0-9]{1,3})-`)
)

// doclingTreeVersions reads versions out of DIRECTORY NAMES under the loadout's pdf_extraction path — the
// interpreter's own directory and each installed package's `<name>-<version>.dist-info`. No file in the
// tree is opened and nothing in it is executed. Names that are not version-shaped are skipped.
func doclingTreeVersions(root string) (python string, pkgs []pyPackage) {
	if root == "" {
		return "", nil
	}
	if ents, err := os.ReadDir(filepath.Join(root, "python")); err == nil {
		for _, e := range ents {
			if m := cpythonDir.FindStringSubmatch(e.Name()); m != nil {
				python = m[1]
				break
			}
		}
	}
	libs, err := os.ReadDir(filepath.Join(root, "venv", "lib"))
	if err != nil {
		return python, nil
	}
	for _, lib := range libs {
		if !strings.HasPrefix(lib.Name(), "python") {
			continue
		}
		ents, err := os.ReadDir(filepath.Join(root, "venv", "lib", lib.Name(), "site-packages"))
		if err != nil {
			continue
		}
		for _, e := range ents {
			if m := distInfoName.FindStringSubmatch(e.Name()); m != nil && len(pkgs) < 1000 {
				pkgs = append(pkgs, pyPackage{Name: m[1], Version: m[2]})
			}
		}
	}
	sort.Slice(pkgs, func(i, j int) bool { return strings.ToLower(pkgs[i].Name) < strings.ToLower(pkgs[j].Name) })
	return python, pkgs
}
