//go:build gate && livegate

// Gate G-CODEaz — D-21 (`24CODE-P54`, HIGH), reviewer-authored BEFORE Property 1's fix or either lever
// exists. `gates/code/CONTRACT.md` D-21: the measured cause (`SUMMARY-run-3.md`'s addendum,
// operator's hand, 2026-10-15 03:50) is that `services/agent/loop.go`'s transcript carries no
// `tool_calls`/`tool_call_id` pairing, so a real engine cannot tell a tool result apart from an
// unanswered call and re-issues its first tool call every turn until `codeMaxSteps` is hit — measured
// on gpt-oss:20b and gemma4:26b alike, 0/120 served bake-off rows reaching a Final answer.
//
// `G-CODEaq`'s own widening (same CONTRACT amendment, `g_code_ap_aq_test.go`) proves the WIRE shape
// against a deterministic fake engine. This gate is the one place in the unit that asks the question no
// fake engine can answer: once Property 1 is built, does a REAL resident model actually converge on a
// real task within the real step cap? It reuses `G-CODEay`'s own boot shape
// (`bootFixtureBinaryWithEnv`) with D-20's existing endpoint lever pointed at Ollama's real
// OpenAI-compatible socket, PLUS D-21's new `SC_CODE_GATE_PROVIDER_MODEL` lever naming the resident
// `gpt-oss:20b` — the deliberate, named LIVE-model exception this package otherwise avoids throughout
// (D-16's own doc comment).
//
// Expected RED at authoring, verified directly (not assumed — see REVIEW-CODE-r75.md for the command
// output): this file introduces no new Go symbol (`codeGateProviderModelEnv` is read as a bare string;
// `cmd/scd/code_gate.go` does not act on it yet), so it compiles clean today against the CURRENT,
// unfixed tree. It fails FAST, not after a full step-capped conversation: `wireCode` ignores the new
// env var, the fixture router's roster entry stays `Name: "fixture-code"`, and the REAL Ollama endpoint
// this gate points at 404s a model tag it does not have.
//
// MEASURED, NOT ASSUMED, WHAT "FAILS" LOOKS LIKE ON THE WIRE (caught before this gate was committed):
// `streamTask` (`cmd/scd/code.go`'s own comment, "the honest incomplete terminal") never emits an SSE
// `error` EVENT for a bounded loop that did not reach Final — `agent.Loop.Run`'s error becomes an
// ORDINARY `result` event whose JSON body carries `"finished":false` and `"reason":"<the error text>"`.
// A first draft of this gate checked `eventsNamed(events, "error")` and PASSED VACUOUSLY — the fake
// 404 produced a `result` event, same as a real success, and the draft never looked inside it. Fixed to
// parse the `result` event's own JSON and assert `finished == true`, the one field this verb actually
// uses to distinguish the two.
package code

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// azStreamBudget is this gate's OWN HTTP client timeout, deliberately wider than the shared
// `streamBudget` (45s) every other gate in this package reuses via `postSSE` -- that constant was
// calibrated for a fake engine's one scripted turn or a fast-404 RED, never for a REAL resident model
// completing up to `codeMaxSteps` (8) full tool-calling turns. Measured directly (this round): a live
// run against the 45s budget produced "[stage stage tool stage tool stage tool stage tool]" with no
// `result` event at all -- the client's own Timeout fired mid-stream, not the property under test.
// The builder's own throwaway debug harness (REPORT-CODE-b72.md §3, 180s client timeout) observed a
// legitimate five-turn conversation reach ITS OWN terminal (an empty-content Final) well inside that
// window. Scoped to this one file: the shared `streamBudget` stays 45s for every other (fake-engine,
// fast) gate in this package -- this is a harness fix for the one gate whose workload is genuinely
// different, not a widening of what any gate asserts.
const azStreamBudget = 240 * time.Second

// postSSEWithBudget is `postSSE` (g_code_test.go) with a caller-supplied client timeout instead of the
// shared `streamBudget` -- see azStreamBudget's own comment for why this one gate needs it.
func postSSEWithBudget(t *testing.T, base, path, token, body string, budget time.Duration) []sseEvent {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("G-CODEaz: building POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: budget}
	resp, err := client.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("G-CODEaz: POST %s did not stream a response within %s: %v", path, budget, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return parseSSE(string(raw))
}

// azResult is the subset of cmd/scd/code.go's wireCodeResult this gate reads.
type azResult struct {
	Finished bool   `json:"finished"`
	Reason   string `json:"reason"`
	Body     string `json:"body"`
}

// codeGateProviderModelEnv is D-21's own frozen name (gates/code/CONTRACT.md, Amendment round 75/r75)
// — the second gate-build-only lever `cmd/scd/code_gate.go`'s `wireCode` must read, alongside the
// existing `codeGateProviderEndpointEnv` (D-20, defined identically in `g_code_ay_test.go`, this same
// package — two independent copies of the same literal, since this test boots a SEPARATE binary over
// HTTP rather than importing `cmd/scd`, exactly as that file's own copy of the endpoint constant does).
const codeGateProviderModelEnv = "SC_CODE_GATE_PROVIDER_MODEL"

// azOllamaEndpoint is Ollama's real OpenAI-compatible socket on this box — the same address
// `services/inference/ollama.go`'s own doc comment names ("http://127.0.0.1:11434/v1") and the
// operator's hand's own probe used. Not a fixture, not an httptest server: this gate's whole point is
// that nothing else in this package reaches this address.
const azOllamaEndpoint = "http://127.0.0.1:11434/v1"

// azResidentModel is the Code capability's resident model for this tree (`ops/conductor/ADDENDUM.md`
// §0, operator word 2026-10-11) — the ONLY model tag this gate is permitted to ask Ollama to serve.
const azResidentModel = "gpt-oss:20b"

func TestGCodeaz_OneRealTaskConvergesOnTheResidentModel(t *testing.T) {
	base, token, _, stop := bootFixtureBinaryWithEnv(t,
		codeGateProviderEndpointEnv+"="+azOllamaEndpoint,
		codeGateProviderModelEnv+"="+azResidentModel,
	)
	t.Cleanup(stop)

	workspaceRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspaceRoot, "greeting.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	regOut := postJSON(t, base, "/v1/code/workspace", token, fmt.Sprintf(`{"path":%q}`, workspaceRoot))
	if regOut.status != 200 {
		t.Fatalf("G-CODEaz setup: POST /v1/code/workspace returned %d (body: %s).", regOut.status, regOut.body)
	}

	task := `{"task":"Read greeting.txt. If it does not already end with an exclamation mark, edit ` +
		`it to add one at the end. Reply with the single word DONE once you have checked (and fixed, ` +
		`if needed)."}`
	events := postSSEWithBudget(t, base, "/v1/code/task", token, task, azStreamBudget)

	results := eventsNamed(events, "result")
	if len(results) == 0 {
		t.Fatalf("G-CODEaz INCONCLUSIVE: the task produced no `result` event at all (not even an "+
			"unfinished one) -- the harness itself may be broken, not just the property under test. "+
			"Events: %s", summarize(events))
	}

	var res azResult
	if err := json.Unmarshal([]byte(results[len(results)-1].data), &res); err != nil {
		t.Fatalf("G-CODEaz INCONCLUSIVE: the `result` event's data is not the JSON this gate expected: "+
			"%v (data: %s)", err, results[len(results)-1].data)
	}

	if !res.Finished {
		t.Fatalf("G-CODEaz FAILED (D-21/24CODE-P54): the task ended with \"finished\":false, reason "+
			"%q -- the exact shape measured live in run-3 (every served row ended step_cap or error, "+
			"zero reached a Final answer). If the reason names an Ollama 404/\"model not found\", "+
			"D-21's two gate-build-only levers (SC_CODE_GATE_PROVIDER_ENDPOINT, "+
			"SC_CODE_GATE_PROVIDER_MODEL) are not yet wired into cmd/scd/code_gate.go's wireCode -- "+
			"the correct starting RED. Full events: %s", res.Reason, summarize(events))
	}
}
