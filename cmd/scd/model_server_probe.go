package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

// modelServerProbeBudget is the per-call budget for each half of the model-server probe
// (gates/posture/CONTRACT.md, "Amendment (2026-10-14): the `model_server` field", 24SERVE-P1).
// Overridable via SC_MODEL_SERVER_PROBE_BUDGET (a Go duration string) so gates can keep the
// unresponsive arms fast; production's default, absent the override, is 5 seconds — reusing the bound
// gates/ask-liveness already froze for the SSE liveness marker (R3-5(a)'s maxSilenceSeconds) rather than
// inventing a second number for the same "how long is too long to wait" question.
func modelServerProbeBudget() time.Duration {
	if raw := strings.TrimSpace(os.Getenv("SC_MODEL_SERVER_PROBE_BUDGET")); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil {
			return d
		}
	}
	return 5 * time.Second
}

// modelServerRoot derives Ollama's native API root from applianceEndpoint() — THE ONE RESOLUTION
// (24SPILL-P14) — by stripping the OpenAI-compatible "/v1" suffix the engine endpoint layers over it.
// This is not a second endpoint knob; it is the same one with the known, fixed suffix removed.
func modelServerRoot() string {
	return strings.TrimSuffix(strings.TrimRight(applianceEndpoint(), "/"), "/v1")
}

// modelServerProbeModel names the model the probe's /api/generate leg asks for. A real Ollama rejects a
// body with no (or empty) "model" field outright (24SERVE-P3, measured: POST {} -> 404 "model '' not
// found"), so the probe must name one the loadout actually guarantees is loaded, not an arbitrary string
// — a cold model load on an otherwise-healthy server would blow modelServerProbeBudget() for a reason
// unrelated to the thing being measured. Reuses SCD_EMBED_MODEL (same env var and default scd's own
// embedder resolves, verbs_prod.go) rather than inventing a second knob for "which model is pinned
// resident": the embed model is the one this appliance already keeps loaded via keep_alive (docs/05 §3.1,
// "Embed model always-resident").
func modelServerProbeModel() string {
	if m := strings.TrimSpace(os.Getenv("SCD_EMBED_MODEL")); m != "" {
		return m
	}
	return "nomic-embed-text"
}

// probeModelServer reports "ok" iff a budgeted GET {root}/api/ps (is the server itself up and tracking
// models) AND a budgeted POST {root}/api/generate (does generation actually complete) both succeed
// within modelServerProbeBudget(); "unresponsive" otherwise. /api/ps alone is not sufficient — the
// measured incident (24SERVE-P1, 2026-10-14) had the server answering at all while generation itself
// hung; a probe that only checks /api/ps passes that exact incident and is the regression this exists to
// catch. Called fresh on every /v1/posture read (gates/posture G-POST-model-server-live) rather than
// cached, so the field reflects the model server's CURRENT state, not its state at boot.
func probeModelServer() string {
	budget := modelServerProbeBudget()
	root := modelServerRoot()
	client := &http.Client{Timeout: budget}

	psReq, err := http.NewRequest(http.MethodGet, root+"/api/ps", nil)
	if err != nil {
		return "unresponsive"
	}
	psResp, err := client.Do(psReq)
	if err != nil {
		return "unresponsive"
	}
	_ = psResp.Body.Close()
	if psResp.StatusCode != http.StatusOK {
		return "unresponsive"
	}

	genBody, err := json.Marshal(struct {
		Model   string `json:"model"`
		Prompt  string `json:"prompt"`
		Stream  bool   `json:"stream"`
		Options struct {
			NumPredict int `json:"num_predict"`
		} `json:"options"`
	}{Model: modelServerProbeModel(), Prompt: "", Stream: false, Options: struct {
		NumPredict int `json:"num_predict"`
	}{NumPredict: 1}})
	if err != nil {
		return "unresponsive"
	}
	genReq, err := http.NewRequest(http.MethodPost, root+"/api/generate", bytes.NewReader(genBody))
	if err != nil {
		return "unresponsive"
	}
	genReq.Header.Set("Content-Type", "application/json")
	genResp, err := client.Do(genReq)
	if err != nil {
		return "unresponsive"
	}
	_ = genResp.Body.Close()
	if genResp.StatusCode != http.StatusOK {
		return "unresponsive"
	}
	return "ok"
}
