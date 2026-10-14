//go:build gate

// Gate G-POST-model-server-* — amending the frozen gates/posture contract (CONTRACT.md, "Amendment
// (2026-10-14): the `model_server` field (24SERVE-P1, the verdict half)"). Boots the REAL scd binary
// against a REAL fixture HTTP server standing in for the appliance's configured model server, and reads
// GET /v1/posture over the wire — never a hand-built response.
//
// Written against the amendment, which names the mechanism from 24SERVE-P1's own text ("a budgeted
// /api/ps + 1-token generate under a timeout") without prescribing anything beyond the two paths and the
// SC_MODEL_SERVER_PROBE_BUDGET override. No `model_server` field, probe, or env var exists on `scd` today
// — `model_server` decodes as the Go zero value `""`, matching neither "ok" nor "unresponsive", so every
// test below is RED by construction until the builder lands the probe.
//
// Amendment (2026-10-15, 24SERVE-P3): reopens this already-ACCEPTED amendment (docs/06 §3's own escape
// hatch — the acceptance itself did not expose this hole, an operator-run LIVE measurement did:
// ops/24SERVE-P3-probe-body-evidence/README.md). newModelServerFixture's own /api/generate handler used
// to accept ANY request body (CONTRACT.md's own named hole at authoring, under-weighted); it now rejects
// one with no non-empty "model" field, HTTP 404, the exact response a REAL Ollama gives — confirmed
// live, not assumed. The shipped probe (cmd/scd/model_server_probe.go:58) sends a literal `{}`, so EVERY
// test below is RED again by construction until the builder adds a `model` field naming some model the
// loadout guarantees resident: a verdict field that is always "unresponsive" on a healthy appliance is
// worse than no field at all (the row's own severity note).
package posture

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// probeBudget is the SC_MODEL_SERVER_PROBE_BUDGET we hand scd, short so the unresponsive arms are not
// slow. readTimeout bounds OUR OWN client's wait on GET /v1/posture: an scd that fails to bound its own
// model-server probe (the exact regression this amendment exists to catch) must not be able to hang this
// gate forever — it fails loudly, with a clear message, instead.
const (
	probeBudget = 300 * time.Millisecond
	readTimeout = 5 * time.Second
)

// modelServerFixture stands in for the appliance's configured model server, serving Ollama's native
// /api/ps and /api/generate at its root (never under /v1 — that suffix is the OpenAI-compatible layer
// applianceEndpoint() already returns; the probe this amendment pins strips it). mode controls behaviour
// atomically so the live-transition test can flip it on a running fixture without racing the handler.
type modelServerFixture struct {
	srv  *httptest.Server
	mode int32 // 0 = healthy (both paths fast); 1 = generate hangs (the measured incident shape)
}

func newModelServerFixture(t *testing.T) *modelServerFixture {
	t.Helper()
	f := &modelServerFixture{}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ps", func(w http.ResponseWriter, _ *http.Request) {
		// /api/ps answers fast REGARDLESS of mode — the measured incident had the server itself up,
		// tracking models, while generation alone was wedged. A probe relying on this path alone must
		// still see "ok" here; G-POST-model-server-unresponsive-generate is what catches that gap.
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[]}`))
	})
	mux.HandleFunc("/api/generate", func(w http.ResponseWriter, r *http.Request) {
		// Rejects a body with no non-empty "model" field, mirroring a REAL Ollama's live-confirmed
		// behaviour (24SERVE-P3, operator-run 2026-10-14, ops/24SERVE-P3-probe-body-evidence/README.md:
		// POST /api/generate {} -> HTTP 404 {"error":"model '' not found"}). Before this amendment this
		// fixture accepted ANY body (CONTRACT.md's own named hole, "the gate's fixture accepts any
		// request body... so it exercises *does scd attempt a real generate call*, not *would a REAL
		// Ollama accept this exact body*") — which is why every test below passed against the shipped
		// probe's literal `{}` body despite that body being rejected by a real server every time.
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(raw, &body)
		if strings.TrimSpace(body.Model) == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"model '' not found"}`))
			return
		}
		if atomic.LoadInt32(&f.mode) == 1 {
			// Hangs far past probeBudget. A correctly-bounded probe times out around probeBudget; an
			// unbounded one is caught by THIS TEST's own readTimeout on /v1/posture, not by this fixture
			// ever giving up.
			time.Sleep(30 * time.Second)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"response":"ok","done":true}`))
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *modelServerFixture) setHangs(hangs bool) {
	if hangs {
		atomic.StoreInt32(&f.mode, 1)
	} else {
		atomic.StoreInt32(&f.mode, 0)
	}
}

// ollamaEndpointEnv is the SC_OLLAMA_ENDPOINT value for a fixture at base (applianceEndpoint()'s own
// convention: the OpenAI-compatible base ends in /v1; the model-server probe this amendment pins strips
// that suffix back off to reach /api/ps and /api/generate at the root).
func ollamaEndpointEnv(base string) string {
	return "SC_OLLAMA_ENDPOINT=" + strings.TrimRight(base, "/") + "/v1"
}

// deadPortEndpoint returns an SC_OLLAMA_ENDPOINT pointed at a port nothing listens on — a connection
// refused on BOTH /api/ps and /api/generate, the "fully down" arm, distinct from "up but generation
// hangs."
func deadPortEndpoint(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("G-POST-model-server: reserving a dead port: %v", err)
	}
	addr := l.Addr().String()
	_ = l.Close() // closed immediately: the address is now refusing connections, not merely idle.
	return "SC_OLLAMA_ENDPOINT=http://" + addr + "/v1"
}

// getModelServer issues GET /v1/posture with its own bounded client (readTimeout) and decodes only the
// field this amendment adds — an scd that hangs past readTimeout fails this helper loudly, which is
// itself a finding (an unbounded probe blocks the whole posture route, not just this one field).
func getModelServer(t *testing.T, base, token string) string {
	t.Helper()
	client := &http.Client{Timeout: readTimeout}
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/posture", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("G-POST-model-server FAILED: GET /v1/posture did not return within %s: %v — an scd that "+
			"does not bound its own model-server probe to SC_MODEL_SERVER_PROBE_BUDGET blocks the whole "+
			"posture route, not just the new field.", readTimeout, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-POST-model-server FAILED: GET /v1/posture status %d, want 200", resp.StatusCode)
	}
	var doc struct {
		ModelServer string `json:"model_server"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("G-POST-model-server FAILED: decoding /v1/posture response: %v", err)
	}
	return doc.ModelServer
}

// G-POST-model-server-ok — both /api/ps and /api/generate answer fast: model_server must be "ok".
func TestGPOSTModelServerOK(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	fixture := newModelServerFixture(t)

	base, token, stop := bootScd(t, root, bin, []string{
		ollamaEndpointEnv(fixture.srv.URL),
		"SC_MODEL_SERVER_PROBE_BUDGET=" + probeBudget.String(),
	})
	defer stop()

	if got := getModelServer(t, base, token); got != "ok" {
		t.Fatalf("G-POST-model-server-ok FAILED: model_server=%q, want \"ok\" — the fixture answers both "+
			"/api/ps and /api/generate fast, well within the probe budget.", got)
	}
}

// G-POST-model-server-unresponsive-generate — THE MEASURED INCIDENT SHAPE: /api/ps answers fast (the
// server itself is up), but /api/generate hangs past the probe budget (generation itself is wedged).
// model_server must be "unresponsive" — a probe that only checks /api/ps passes this exact incident and
// is the regression this gate exists to catch.
func TestGPOSTModelServerUnresponsiveGenerate(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	fixture := newModelServerFixture(t)
	fixture.setHangs(true)

	base, token, stop := bootScd(t, root, bin, []string{
		ollamaEndpointEnv(fixture.srv.URL),
		"SC_MODEL_SERVER_PROBE_BUDGET=" + probeBudget.String(),
	})
	defer stop()

	if got := getModelServer(t, base, token); got != "unresponsive" {
		t.Fatalf("G-POST-model-server-unresponsive-generate FAILED: model_server=%q, want \"unresponsive\" "+
			"— /api/ps answers fast (the server is up) but /api/generate hangs past the %s probe budget "+
			"(generation itself is wedged). This is the measured incident (2026-10-14, a foreign job left "+
			"a shared Ollama wedged for ~2h while the server itself kept answering). A probe that checks "+
			"only /api/ps would read this exact incident as \"ok\".", got, probeBudget)
	}
}

// G-POST-model-server-unresponsive-down — the simpler arm: the configured address refuses the connection
// outright on both paths. model_server must be "unresponsive".
func TestGPOSTModelServerUnresponsiveDown(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)

	base, token, stop := bootScd(t, root, bin, []string{
		deadPortEndpoint(t),
		"SC_MODEL_SERVER_PROBE_BUDGET=" + probeBudget.String(),
	})
	defer stop()

	if got := getModelServer(t, base, token); got != "unresponsive" {
		t.Fatalf("G-POST-model-server-unresponsive-down FAILED: model_server=%q, want \"unresponsive\" — "+
			"the configured model-server address refuses the connection outright.", got)
	}
}

// G-POST-model-server-live — model_server reflects the MOST RECENT probe, not a boot-time-only value.
// Polled, not a single fixed-delay read: gates/superd's own change log already named and fixed the
// identical flake shape (a one-shot read racing an async effect) for its own re-spawn observation.
func TestGPOSTModelServerLive(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	fixture := newModelServerFixture(t)

	base, token, stop := bootScd(t, root, bin, []string{
		ollamaEndpointEnv(fixture.srv.URL),
		"SC_MODEL_SERVER_PROBE_BUDGET=" + probeBudget.String(),
	})
	defer stop()

	if got := getModelServer(t, base, token); got != "ok" {
		t.Fatalf("G-POST-model-server-live FAILED: before the fixture is flipped, model_server=%q, want "+
			"\"ok\" — the harness-sanity arm; without it a stuck-at-\"unresponsive\" implementation would "+
			"pass the rest of this test vacuously.", got)
	}

	fixture.setHangs(true)

	deadline := time.Now().Add(probeBudget*4 + 3*time.Second)
	var last string
	for time.Now().Before(deadline) {
		last = getModelServer(t, base, token)
		if last == "unresponsive" {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("G-POST-model-server-live FAILED: the fixture was flipped to hang on /api/generate, but "+
		"repeated GET /v1/posture reads over %s still reported model_server=%q, never \"unresponsive\" — "+
		"the field is boot-time-only (or cached past the probe budget), not a live reflection of the "+
		"model server's current state. The SAME scd process, no restart.", deadline, last)
}
