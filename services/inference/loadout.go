package inference

import (
	"encoding/json"
	"fmt"

	"superconductor/core/artefact"
	"superconductor/services/router"
)

// The signed loadout, on disk (docs/07 §3, docs/08 §2). Provisioning writes it once, on the box, with
// the REAL weights digest read from ~/.ollama/models (scripts/provision-loadout.sh) — never synthesised.
// The daemon reads it at boot and hands it to router.New as the manifest.
//
// The schema is deliberately close to router.Entry, with two additions the router does not model:
//   - OllamaTag: the tag the store's open() resolves to a blob. It is DISTINCT from Name so the swap
//     the gate stages (repoint the tag, keep the genuine digest) is expressible.
//   - Engine (gguf | mlx): a DESCRIPTIVE, provisioning-time record of the runtime Ollama uses, read by
//     nothing that gates or screens (docs/08 §2, the L1.3 contract: "Engine is descriptive, not a
//     control"). It is NOT added to router.Entry — that would reopen the frozen L1.1 unit for a field
//     the router has no use for; only this loader carries it.
type Loadout struct {
	Entries []LoadoutEntry `json:"entries"`
	// Entail is the meaning-aware veto's four artifacts, pinned BY CONTENT in the same signed document
	// that pins the weights (docs/design/meaning-aware-veto.md). Optional: a loadout without it provisions
	// models only, and the appliance keeps the lexical veto — which is the honest cold state for a box
	// whose operator has not provisioned the specialist, not a degraded one.
	Entail *EntailArtifacts `json:"entail,omitempty"`
	// Rerank is the retrieval funnel's interim cross-encoder reranker's four artifacts (24RETR-P3 review
	// §3/P4), pinned the same way and for the same reason as Entail — a SEPARATE model doing a SEPARATE
	// job (relevance ranking, not entailment verification), so it gets its own optional block rather than
	// overloading Entail's. Optional: a loadout without it means the funnel serves the fused RRF order
	// unreranked — an honest, working degraded state (interim quality, not a trust-path component), the
	// same posture Entail's own absence takes for the veto.
	Rerank *RerankArtifacts `json:"rerank,omitempty"`
	// PDFExtraction pins the Docling PDF-extraction payload (24INGEST-P6): a self-contained Python runtime
	// plus its pre-fetched model weights, verified as ONE tree rather than as four named files (see
	// PDFExtraction's own doc). Optional: a loadout without it means PDFs in the corpus are refused at
	// ingest — there is no fallback extractor to degrade to (docs/00 §6, 2026-08-25: the two-lane pypdf/
	// Docling split was retired because the same document extracted two ways yields two different chunk
	// shapes, a correctness surface rather than a performance option).
	PDFExtraction *PDFExtraction `json:"pdf_extraction,omitempty"`
}

// PinnedArtifact is one file bound BY CONTENT: the path it is expected at, and the sha256 the loadout
// attests for it. The digest is the load-bearing half — the path only says where to look.
type PinnedArtifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// EntailArtifacts pins the four files the entailment specialist needs. They are named INDIVIDUALLY rather
// than as a directory, for the same reason LoadoutEntry.Digest is a digest and not a directory: a directory
// says where files live, and this document's job is to say WHICH BYTES may govern the veto.
//
// WHY THIS BELONGS IN THE LOADOUT AND NOT IN THE ENVIRONMENT. Boot-hashing four paths named by SC_ENTAIL_*
// env vars binds the pin to whatever was on disk when the process started — it can detect a swap AFTER boot
// but has nothing to say about whether those were ever the right bytes. It also cannot reach the field at
// all: the shipped LaunchAgent injects only the supervisor's own two variables, so an appliance started by
// launchd has no SC_ENTAIL_* and never activates. Carrying the pins HERE fixes both — the digests are the
// operator's signed attestation, and they arrive by the same path the weights already do.
type EntailArtifacts struct {
	Bin       PinnedArtifact `json:"bin"`
	ORTLib    PinnedArtifact `json:"ort_lib"`
	Model     PinnedArtifact `json:"model"`
	Tokenizer PinnedArtifact `json:"tokenizer"`
}

// RerankArtifacts pins the four files the retrieval funnel's interim reranker specialist needs —
// identical shape to EntailArtifacts, for the identical reason (docs/design/reranker-serving.md: the
// reranker serves on the exact same purego/onnxruntime path the entailer already uses, a different model,
// not a different mechanism).
type RerankArtifacts struct {
	Bin       PinnedArtifact `json:"bin"`
	ORTLib    PinnedArtifact `json:"ort_lib"`
	Model     PinnedArtifact `json:"model"`
	Tokenizer PinnedArtifact `json:"tokenizer"`
}

// LoadRerankArtifacts mirrors LoadEntailArtifacts exactly, for the rerank block: absence is a
// provisioning choice (the funnel serves unreranked), a present block must be complete.
func LoadRerankArtifacts(path string) (*RerankArtifacts, error) {
	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)
	if err != nil {
		return nil, fmt.Errorf("inference: reading loadout %q: %w", path, err)
	}
	var lo Loadout
	if err := json.Unmarshal(raw, &lo); err != nil {
		return nil, fmt.Errorf("inference: loadout %q is not JSON: %w", path, err)
	}
	if lo.Rerank == nil {
		return nil, nil
	}
	for _, f := range []struct {
		name string
		a    PinnedArtifact
	}{
		{"bin", lo.Rerank.Bin}, {"ort_lib", lo.Rerank.ORTLib},
		{"model", lo.Rerank.Model}, {"tokenizer", lo.Rerank.Tokenizer},
	} {
		if f.a.Path == "" {
			return nil, fmt.Errorf("inference: loadout %q rerank.%s has no path", path, f.name)
		}
		if f.a.SHA256 == "" {
			return nil, fmt.Errorf("inference: loadout %q rerank.%s has no sha256 — a pin with no digest "+
				"attests nothing (docs/04 #6: verifying nothing is not verification)", path, f.name)
		}
	}
	return lo.Rerank, nil
}

// LoadEntailArtifacts reads the loadout at path and returns its entail block, or (nil, nil) when the
// document carries none — absence is a provisioning CHOICE, not an error, and the caller keeps the lexical
// veto. A block that IS present must be complete: a half-filled pin is refused loudly here rather than
// silently reducing to a boot-hash, because a pin with a blank digest attests nothing and would otherwise
// look exactly like a pin that passed.
//
// IT READS THE DOCUMENT A SECOND TIME, and that is stated rather than hidden: LoadManifest reads it for the
// weights, this reads it for the veto, and the two are asked at different points of boot from different
// build configurations. What keeps the second read honest is that nothing here is TRUSTED on the strength
// of the read — every path it returns is content-verified against the digest beside it before the helper is
// executed, and re-verified on every respawn. A loadout swapped between the two reads changes which digests
// are demanded; it cannot make unverified bytes run.
func LoadEntailArtifacts(path string) (*EntailArtifacts, error) {
	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)
	if err != nil {
		return nil, fmt.Errorf("inference: reading loadout %q: %w", path, err)
	}
	var lo Loadout
	if err := json.Unmarshal(raw, &lo); err != nil {
		return nil, fmt.Errorf("inference: loadout %q is not JSON: %w", path, err)
	}
	if lo.Entail == nil {
		return nil, nil
	}
	for _, f := range []struct {
		name string
		a    PinnedArtifact
	}{
		{"bin", lo.Entail.Bin}, {"ort_lib", lo.Entail.ORTLib},
		{"model", lo.Entail.Model}, {"tokenizer", lo.Entail.Tokenizer},
	} {
		if f.a.Path == "" {
			return nil, fmt.Errorf("inference: loadout %q entail.%s has no path", path, f.name)
		}
		if f.a.SHA256 == "" {
			return nil, fmt.Errorf("inference: loadout %q entail.%s has no sha256 — a pin with no digest "+
				"attests nothing (docs/04 #6: verifying nothing is not verification)", path, f.name)
		}
	}
	return lo.Entail, nil
}

// PDFExtraction pins the Docling PDF-extraction payload: a self-contained Python runtime (a standalone
// interpreter plus docling/torch/onnxruntime, installed with no symlink leaving the tree) and its
// pre-fetched model weights (layout, tableformer, rapidocr) — together ~1.9 GB across ~34,000 files
// (24INGEST-P6, measured 2026-08-25).
//
// WHY A MANIFEST DIGEST HERE INSTEAD OF FOUR NAMED PinnedArtifact FILES LIKE EntailArtifacts. Naming
// 34,000 files individually would make the loadout itself a multi-megabyte document nobody could read.
// This instead reuses the OTHER pinning shape already in this file: LoadoutEntry.Digest is "the sha256 of
// the MANIFEST file bytes — a Merkle root over every blob digest" the Ollama store attests. Here the
// manifest (at Path + "/manifest.sha256") lists every file under Path with its own sha256 in the standard
// `shasum -a 256` format — independently checkable by hand with `shasum -c manifest.sha256` from Path —
// and ManifestSHA256 pins THAT file's digest. Tampering with any one payload file changes that file's
// manifest line, which changes the manifest's own bytes, which changes ManifestSHA256: the same causal
// chain as the Ollama manifest, extended to a directory this large rather than a second scheme
// (scripts/provision-docling.sh generates it; cmd/scd's docling_pins.go verifies it).
type PDFExtraction struct {
	Path           string `json:"path"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

// LoadPDFExtraction reads the loadout at path and returns its pdf_extraction block, or (nil, nil) when the
// document carries none — absence is a provisioning CHOICE (docs/00 §6: PDFs are refused, not silently
// degraded to a different extractor). A block that IS present must be complete, for the same reason
// LoadEntailArtifacts refuses a half-filled entail pin: a blank digest attests nothing.
func LoadPDFExtraction(path string) (*PDFExtraction, error) {
	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)
	if err != nil {
		return nil, fmt.Errorf("inference: reading loadout %q: %w", path, err)
	}
	var lo Loadout
	if err := json.Unmarshal(raw, &lo); err != nil {
		return nil, fmt.Errorf("inference: loadout %q is not JSON: %w", path, err)
	}
	if lo.PDFExtraction == nil {
		return nil, nil
	}
	if lo.PDFExtraction.Path == "" {
		return nil, fmt.Errorf("inference: loadout %q pdf_extraction has no path", path)
	}
	if lo.PDFExtraction.ManifestSHA256 == "" {
		return nil, fmt.Errorf("inference: loadout %q pdf_extraction has no manifest_sha256 — a pin with "+
			"no digest attests nothing (docs/04 #6: verifying nothing is not verification)", path)
	}
	return lo.PDFExtraction, nil
}

// LoadoutEntry is one provisioned model. The gate's pointLoadoutAtTag rewrites `ollama_tag` on the
// entry it finds by `name`, so both field names are load-bearing wire contract.
type LoadoutEntry struct {
	Name          string `json:"name"`       // the logical roster nickname (e.g. "reason-model")
	OllamaTag     string `json:"ollama_tag"` // the tag the store resolves to a weights blob
	Capability    string `json:"capability"`
	Tier          string `json:"tier"`
	Origin        string `json:"origin"`
	License       string `json:"license"`
	Digest        string `json:"digest"` // sha256 of the MANIFEST file bytes — the artefact identity, a Merkle root over every blob digest (§2.3 DECISION 2026-07-23); attested, REQUIRED. (Was the single model-layer blob digest; generalised so an MLX/NVFP4 artefact with no image.model layer is bound too — 23STORE-F1 F2.)
	Engine        string `json:"engine"` // gguf | mlx — descriptive, never a control (docs/08 §2)
	Priority      int    `json:"priority"`
	Resident      bool   `json:"resident"`
	ResidentBytes int64  `json:"resident_bytes"`
}

// LoadManifest reads a loadout file and builds the router.Manifest the daemon serves from. It maps the
// loadout's OllamaTag onto router.Entry.Name — because Name is the string the router's injected open()
// is called with, and the store resolves an OLLAMA TAG, not a nickname. That same string becomes the
// answer's producer.model, so the served model's real identity (the tag, e.g. "olmo3-instruct:7b") is
// what provenance records — never a nickname that could point elsewhere (the §2.3 lesson, one layer up).
//
// It does NOT verify digests (router.New → Manifest.Verify refuses blanks; router.Serve hashes the
// artefact's manifest bytes — the store's Open — against this pin). It only refuses a structurally empty
// loadout, so a missing/garbage file fails loudly at boot rather than serving an empty roster that
// silently answers nothing.
//
// AND "FAILS LOUDLY AT BOOT" IS A STATEMENT ABOUT A REFUSAL, WHICH FOR ONE ROUND THIS WAS NOT (OPEN-FINDINGS
// 24COST-P2, gates/bounded-read/CONTRACT.md §1 site 2). MEASURED by the prover over a size-tampered loadout —
// 1 PiB apparent, one block allocated: `PANIC: makeslice: cap out of range`, under the sentence above. This
// read is on the BOOT PATH under superd/launchd KeepAlive, which is what makes it worse than a bad error
// message: the artefact that kills the process is the one it must read to stop, so the appliance restarts into
// the crash loop pass 40 measured on the destruction side. It needs no adversary — a truncated write does it.
//
// The bound is artefact.ControlFileMax, and the figure is this product's own: the REFRESH path already reads
// an inbound loadout under a 1 MiB cap with the comment "a loadout manifest is small", and then read the same
// document off disk with no cap fifty lines later.
func LoadManifest(path string) (router.Manifest, error) {
	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)
	if err != nil {
		return router.Manifest{}, fmt.Errorf("inference: reading loadout %q: %w", path, err)
	}
	var lo Loadout
	if err := json.Unmarshal(raw, &lo); err != nil {
		return router.Manifest{}, fmt.Errorf("inference: loadout %q is not JSON: %w", path, err)
	}
	if len(lo.Entries) == 0 {
		return router.Manifest{}, fmt.Errorf("inference: loadout %q has no entries — verifying nothing is not verification (docs/04 #6)", path)
	}

	entries := make([]router.Entry, 0, len(lo.Entries))
	for i, e := range lo.Entries {
		if e.OllamaTag == "" {
			return router.Manifest{}, fmt.Errorf("inference: loadout entry %d (%q) has no ollama_tag — the store resolves a tag to a blob, so a blank tag attests nothing", i, e.Name)
		}
		entries = append(entries, router.Entry{
			Name:          e.OllamaTag, // the served identity: what open() resolves and producer.model records
			Capability:    router.Capability(e.Capability),
			Tier:          router.Tier(e.Tier),
			Origin:        e.Origin,
			License:       e.License,
			Digest:        e.Digest,
			Priority:      e.Priority,
			Resident:      e.Resident,
			ResidentBytes: e.ResidentBytes,
		})
	}
	return router.Manifest{Entries: entries}, nil
}
