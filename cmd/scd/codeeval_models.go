//go:build codeeval

package main

// The //go:build codeeval composition of the code-model bake-off override lever
// (gates/code-eval/CONTRACT.md §0, Q-CODE-EVAL). Registers ONE extra diagnostic route,
// GET /v1/code/_codeeval_models, computed purely from inference.LoadManifest — no store, no engine,
// no attestation — with SC_CODEEVAL_MODEL applied to the `code` capability's resolved tag when set.
// This file, and the literal env var name, exist ONLY under this build tag: an untagged binary (any
// other tag combination, `gate` included) does not compile this file at all, so the lever is
// physically absent from a production build, not merely inert (CONTRACT.md §0's own security
// invariant, checked by gates/code-eval/g_ceval_a_override_isolation_test.go via a raw byte search
// over the built binary).

import (
	"encoding/json"
	"net/http"
	"os"

	"superconductor/services/inference"
	"superconductor/services/router"
)

// codeevalOverrideEnvVar is CONTRACT.md §0's frozen name. Referenced nowhere outside this
// codeeval-tagged file — its absence from an untagged binary's raw bytes is the whole point.
const codeevalOverrideEnvVar = "SC_CODEEVAL_MODEL"

// registerCodeEvalRoutes is called once from main.go's registerRoutes, alongside the stub
// (codeeval_models_stub.go, //go:build !codeeval) which registers nothing — the hook itself is
// unconditional, only its two implementations differ by build tag.
func registerCodeEvalRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/v1/code/_codeeval_models", requireMethod(http.MethodGet, s.product(handleCodeevalModels)))
}

// handleCodeevalModels computes the manifest's per-capability resolved tag directly from
// SC_LOADOUT, the same pure parse LoadManifest performs on every boot (services/inference/loadout.go
// doc comment: file read + JSON parse, no store, no engine, no attestation) — then overlays
// SC_CODEEVAL_MODEL onto the `code` key alone, iff both the tag and the env var are present. It never
// itself drives a model: the response reports what the override WOULD bind.
func handleCodeevalModels(w http.ResponseWriter, r *http.Request) {
	manifest, err := inference.LoadManifest(os.Getenv("SC_LOADOUT"))
	if err != nil {
		http.Error(w, "codeeval: loading manifest: "+err.Error(), http.StatusInternalServerError)
		return
	}

	models := map[string]string{}
	for _, e := range manifest.Entries {
		cap := string(e.Capability)
		if _, ok := models[cap]; ok {
			continue // first entry per capability wins — matches LoadManifest's own manifest-order preservation
		}
		models[cap] = e.Name
	}

	if override := os.Getenv(codeevalOverrideEnvVar); override != "" {
		if _, ok := models[string(router.Code)]; ok {
			models[string(router.Code)] = override
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(models)
}
