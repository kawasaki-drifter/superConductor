//go:build gate

// Gates G-CODEat / G-CODEau / G-CODEav — `D-C9` (`24CODE-P47`, HIGH), reviewer-authored BEFORE any of
// D-17's product change exists. `ops/conductor/DECISIONS-LOG.md` `D-C9`: the prover measured, against
// the resident `gpt-oss:20b` driving D-14/D-15's exact wire, that `H-code-m`'s universal
// `{"type":"object"}` tool schema (`services/inference/ollama_code.go`, D-16) either burns the whole
// output budget with no call emitted at all, or yields `read` called with `arguments:"{}"` — which
// `confine(m.root, "")` (`services/codeagent/codeagent.go`) resolves to the mirror ROOT itself,
// `os.ReadFile` then fails, and `agent.Loop.Run` (`services/agent/loop.go`) treats that handler error
// as FATAL, ending the whole Code Turn before, or without, a single usable tool call ever landing.
//
// D-C9's ruling, three parts, restated as D-17 (gates/code/CONTRACT.md):
//  1. Real per-tool JSON-schema `parameters`, derived from each handler's own args struct.
//  2. A tool handler error becomes a role:"tool" message carrying {"error":...}, and the loop
//     continues to the next turn — never a fatal Run error (maxSteps already bounds it).
//  3. confine(root, "") (and whitespace-only) is refused outright ("path required"), never resolved
//     to the root.
//
// G-CODEat drives NewOllamaCodeProvider against a fake engine with the REAL five-tool registry
// (codeagent.RegisterTools, not a noop fixture — the schema under test must come from the real tools'
// own args structs) and checks the wire's tools[].function.parameters against the frozen table in
// CONTRACT.md. G-CODEau drives a REAL agent.Loop (not a scripted code_gate.go fixture) over a scripted
// Model, proving a handler error does not end the loop. G-CODEav drives the real registry's "read" tool
// directly with an empty/whitespace path and checks the refusal itself, not a downstream directory-read
// failure. None needs a live model, a real jail, or a livegate tag — the same deliberate, named
// exception D-14/D-15/D-16 already established in this file's Scope section.
//
// Expected RED at authoring (verified directly, not assumed — see REVIEW-CODE-r64.md for the command
// output): every call these tests make already compiles today (no signature drift) — only the FIELDS
// and BEHAVIOR they produce are wrong: ollama_code.go's wire parameters is the hardcoded
// {"type":"object"} literal for every tool; loop.go's Run returns the registry's error directly instead
// of continuing; confine has no empty/whitespace-ref guard at all.
package code

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"superconductor/services/agent"
	"superconductor/services/codeagent"
	"superconductor/services/sandbox"
)

// =============================================================================
// Shared fixture — a REAL Workspace+Mirror+ChangeSet, the real five-tool set
// (codeagent.RegisterTools), never a noop stand-in: G-CODEat's schema and G-CODEau/av's handler error
// must come from the real tools, same discipline gates/L3.9's own toolFixture already establishes.
// =============================================================================

// atauavNoRunRunner satisfies sandbox.Runner for RegisterTools' constructor argument without ever
// running anything — none of these three gates invokes the "run_check" tool name, so Run is never
// called; it panics if it ever is, so a future edit to this file that DOES call run_check fails loudly
// rather than silently faking a result (same shape gates/L3.9's deterministicNoRunRunner already uses).
type atauavNoRunRunner struct{}

func (atauavNoRunRunner) Run(ctx context.Context, code, corpusDir, scratchDir string, lim sandbox.Limits) (sandbox.Result, error) {
	panic("g_code_at_au_av_test.go: run_check must not be invoked from this fixture")
}

var atauavNoRunLimits = sandbox.Limits{Wall: time.Second, MaxRSSKB: 1024, MaxOutput: 1024}

func atauavRealRegistry(t *testing.T) *agent.ToolRegistry {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.py"), []byte("print('a')\n"), 0o644); err != nil {
		t.Fatalf("seed a.py: %v", err)
	}
	ws, err := codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	m, err := codeagent.NewMirror(ws, t.TempDir(), 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	cs, err := codeagent.NewChangeSet(ws)
	if err != nil {
		t.Fatalf("NewChangeSet: %v", err)
	}
	reg := agent.NewToolRegistry()
	if err := codeagent.RegisterTools(reg, ws, m, cs, atauavNoRunRunner{}, atauavNoRunLimits, func(codeagent.ToolEvent) {}); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}
	return reg
}

// =============================================================================
// G-CODEat — every registered tool's wire parameters match the frozen table (properties keys +
// required), never the universal {"type":"object"} placeholder H-code-m named.
// =============================================================================

func atauavSchemaMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func atauavStringSlice(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func atauavSortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func atauavSorted(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}

func atauavEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestGCodeat_ToolsCarryRealSchemasMatchingTheFrozenTable(t *testing.T) {
	reg := atauavRealRegistry(t)

	srv, captured := apCapture(t)
	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codeat:fixture", reg)
	if _, err := model.Turn(context.Background(), []agent.Message{{Role: agent.User, Content: "probe"}}); err != nil {
		t.Fatalf("G-CODEat INCONCLUSIVE: Turn: %v", err)
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEat INCONCLUSIVE: want 1 captured request, got %d", len(bodies))
	}
	rawTools, ok := bodies[0]["tools"].([]any)
	if !ok || len(rawTools) == 0 {
		t.Fatalf("G-CODEat INCONCLUSIVE: no tools array captured in the request: %v", bodies[0])
	}

	// The frozen table (gates/code/CONTRACT.md D-17) — top-level `properties` keys and `required`
	// list, per tool, derived from each handler's own args struct (services/codeagent/tools.go).
	frozen := map[string]struct {
		properties []string
		required   []string
	}{
		"list":   {},
		"read":   {properties: []string{"path"}, required: []string{"path"}},
		"search": {properties: []string{"query"}, required: []string{"query"}},
		"edit":   {properties: []string{"ops"}, required: []string{"ops"}},
		// required widened 2026-10-15 (D-24/G-CODEbe, 24CODE-P58 item 1) -- "script" joins "required"
		// alongside "check_id"; see CONTRACT.md's reconciliation note on D-17's own run_check row.
		"run_check": {properties: []string{"check_id", "script"}, required: []string{"check_id", "script"}},
	}

	seen := map[string]bool{}
	for _, raw := range rawTools {
		entry, _ := raw.(map[string]any)
		fn, _ := entry["function"].(map[string]any)
		name, _ := fn["name"].(string)
		want, ok := frozen[name]
		if !ok {
			t.Fatalf("G-CODEat INCONCLUSIVE: tool %q is not in this test's frozen table at all", name)
		}
		seen[name] = true

		params := atauavSchemaMap(fn["parameters"])
		if params == nil {
			t.Fatalf("G-CODEat FAILED (D-C9/24CODE-P47): tool %q carries no \"parameters\" object at all", name)
		}

		gotProps := atauavSortedKeys(atauavSchemaMap(params["properties"]))
		wantProps := atauavSorted(want.properties)
		if !atauavEqual(gotProps, wantProps) {
			t.Fatalf("G-CODEat FAILED (D-C9/24CODE-P47): tool %q parameters.properties keys are %v, "+
				"want exactly %v (the frozen table) — a placeholder {\"type\":\"object\"} schema "+
				"(H-code-m) gives the engine no argument names to fill in", name, gotProps, wantProps)
		}

		gotReq := atauavSorted(atauavStringSlice(params["required"]))
		wantReq := atauavSorted(want.required)
		if !atauavEqual(gotReq, wantReq) {
			t.Fatalf("G-CODEat FAILED (D-C9/24CODE-P47): tool %q parameters.required is %v, want "+
				"exactly %v — dropping `required` lets the engine omit an argument the handler needs "+
				"and still look well-formed", name, gotReq, wantReq)
		}
	}
	for name := range frozen {
		if !seen[name] {
			t.Fatalf("G-CODEat FAILED: the frozen tool %q never appeared in the request's tools array", name)
		}
	}
}

// =============================================================================
// G-CODEau — a tool handler error becomes a role:"tool" turn, never a fatal Run error; the loop
// reaches the NEXT scripted call.
// =============================================================================

// atauavScriptedModel drives a plain func as an agent.Model — the same fnModel shape gates/L3/l31's
// own gate already uses, here so the turn function can inspect the transcript the loop built.
type atauavScriptedModel struct {
	turn func(transcript []agent.Message) (agent.Step, error)
}

func (m *atauavScriptedModel) Turn(_ context.Context, transcript []agent.Message) (agent.Step, error) {
	return m.turn(transcript)
}

func TestGCodeau_ToolHandlerErrorBecomesATurnNotADeath(t *testing.T) {
	reg := atauavRealRegistry(t)

	var mu sync.Mutex
	calls := 0
	reachedSecondCall := false

	model := &atauavScriptedModel{turn: func(transcript []agent.Message) (agent.Step, error) {
		mu.Lock()
		n := calls
		calls++
		mu.Unlock()

		switch n {
		case 0:
			// An ambiguous-schema read call with no path at all — H-code-m's own reproduced shape.
			return agent.Step{ToolCall: &agent.ToolCall{Name: "read", Args: []byte(`{}`)}}, nil
		case 1:
			last := transcript[len(transcript)-1]
			if last.Role != agent.ToolReply {
				t.Fatalf("G-CODEau FAILED (D-C9/24CODE-P47): the turn after a tool call must see a "+
					"role:\"tool\" reply, got role %q", last.Role)
			}
			var reply map[string]any
			if err := json.Unmarshal([]byte(last.Content), &reply); err != nil {
				t.Fatalf("G-CODEau FAILED: the tool reply is not valid JSON: %v (%s)", err, last.Content)
			}
			if errMsg, _ := reply["error"].(string); errMsg == "" {
				t.Fatalf("G-CODEau FAILED (D-C9/24CODE-P47): the first read's reply carries no "+
					"non-empty \"error\" field — an empty-path read must fail, and that failure must "+
					"reach the model as the tool's own result, not be swallowed: %v", reply)
			}
			reachedSecondCall = true
			return agent.Step{ToolCall: &agent.ToolCall{Name: "read", Args: []byte(`{"path":"a.py"}`)}}, nil
		default:
			return agent.Step{Final: "DONE"}, nil
		}
	}}

	loop, err := agent.NewLoop(model, reg, 5)
	if err != nil {
		t.Fatalf("NewLoop: %v", err)
	}
	result, err := loop.Run(context.Background(), "task")
	if err != nil {
		t.Fatalf("G-CODEau FAILED (D-C9/24CODE-P47): loop.Run returned an error instead of completing "+
			"— today's Loop.Run treats a tool handler error as fatal (services/agent/loop.go), so the "+
			"second scripted call never happens: %v", err)
	}
	if !reachedSecondCall {
		t.Fatal("G-CODEau FAILED: the loop never reached the second scripted call")
	}
	if result != "DONE" {
		t.Fatalf("G-CODEau FAILED: loop.Run returned %q, want \"DONE\"", result)
	}
}

// =============================================================================
// G-CODEav — confine(root, "") and confine(root, "   ") are refused outright ("path required"),
// never resolved to the mirror root.
// =============================================================================

func TestGCodeav_EmptyOrWhitespacePathIsRefusedNeverResolvesToRoot(t *testing.T) {
	reg := atauavRealRegistry(t)

	cases := []struct {
		name string
		args string
	}{
		{"empty", `{}`},
		{"whitespace", `{"path":"   "}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := reg.Invoke(context.Background(), "read", []byte(c.args))
			if err == nil {
				t.Fatalf("G-CODEav FAILED (D-C9/24CODE-P47): read(%s) SUCCEEDED — an empty/whitespace "+
					"path must never resolve to the workspace root", c.args)
			}
			if !strings.Contains(err.Error(), "path required") {
				t.Fatalf("G-CODEav FAILED (D-C9/24CODE-P47): read(%s) failed with %q, which does not "+
					"contain \"path required\" — today confine(root, \"\") resolves to the mirror root "+
					"and the failure comes from os.ReadFile on a directory downstream (a confusing, "+
					"unrelated error), not from an explicit refusal naming the actual problem", c.args, err)
			}
		})
	}
}
