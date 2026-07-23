package inference

import (
	"encoding/json"
	"fmt"
	"os"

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
func LoadManifest(path string) (router.Manifest, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- operator-provisioned loadout path (SC_LOADOUT)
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
