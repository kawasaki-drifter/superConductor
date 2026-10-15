//go:build gate

// Gates G-CODEap / G-CODEaq — `D-C7` (`24CODE-P46`, HIGH), reviewer-authored BEFORE any of D-16's
// product change exists. `ops/conductor/DECISIONS-LOG.md` `D-C7`: the prover measured, via an httptest
// probe on the real provider (not the gate fixture), that `ollamaModel.Turn` sends no `tools`/
// `tool_choice` on ANY call, forces `claimsSchema`/`response_format`/`systemGuide` unconditionally, and
// has no field to receive `message.tool_calls` — so `agent.Step{ToolCall: ...}` is constructed nowhere
// outside `cmd/scd/code_gate.go`'s `//go:build gate` fixture, and a real `code` session's
// `agent.Loop.Run` terminates after exactly one model turn with the whole registered tool set
// unreachable. That is the Code capability not existing live.
//
// D-C7's ruling: the Code capability binds a Code-bound Turn (a distinct mode or type on the same
// provider, builder's design) that sends the registered tool set as native `tools`, `tool_choice:
// "auto"`, NO `response_format`; a `tool_calls` reply becomes a ToolCall step and the tool result goes
// back as a `role:"tool"` message; D-14/D-15's fields stay unchanged. This CONTRACT (D-16,
// `gates/code/CONTRACT.md`) freezes the one new entry point these two gates call —
// `inference.NewOllamaCodeProvider(endpoint string, tools *agent.ToolRegistry) (agent.ModelProvider,
// error)` — additive: `NewOllamaProvider`/`ollamaModel` (the ask/report path) are untouched.
//
// G-CODEap drives the new provider directly against a fake `/chat/completions` responder, the same
// roster-entry shape `akalamTurn` (g_code_ak_al_am_test.go, this package) already uses for the ask/report
// path. G-CODEaq drives it through a REAL `agent.Loop` (not `cmd/scd/code_gate.go`'s scripted fixture),
// because the property under test — the loop actually invoking the registered tool and the SECOND
// request actually carrying the tool's result — is a round-trip, not a single request's shape. Neither
// needs a live model, a real jail, or a `livegate` tag: the engine host is a deterministic fake.
//
// Expected RED at authoring: `services/inference.NewOllamaCodeProvider` does not exist
// (`grep -n "NewOllamaCodeProvider" services/inference/*.go` → no match at authoring time), so this file
// does not compile — the correct starting RED for a unit whose implementation is not yet built
// (`gates/L3.9/CONTRACT.md`'s r1/r3 precedent: a signature drift or an absent implementation is a
// compile failure, not a passing assertion).
package code

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"

	"superconductor/services/agent"
	"superconductor/services/inference"
	"superconductor/services/router"
)

// codeApAqProvider dials a fake engine at srvURL and binds tools into a Code-bound Model, the
// NewOllamaCodeProvider analogue of akalamTurn's NewOllamaProvider call.
func codeApAqProvider(t *testing.T, ctx context.Context, srvURL, tag string, tools *agent.ToolRegistry) agent.Model {
	t.Helper()
	p, err := inference.NewOllamaCodeProvider(srvURL, tools)
	if err != nil {
		t.Fatalf("NewOllamaCodeProvider: %v", err)
	}
	m, err := p.For(ctx, router.Session{Model: router.Entry{Name: tag}})
	if err != nil {
		t.Fatalf("For: %v", err)
	}
	return m
}

// =============================================================================
// G-CODEap — every Code-bound Turn request carries native `tools` naming exactly the registered set,
// and no `response_format` at all.
// =============================================================================

func apCapture(t *testing.T) (*httptest.Server, func() []map[string]any) {
	t.Helper()
	var mu sync.Mutex
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("G-CODEap INCONCLUSIVE: the request body is not JSON: %v (%s)", err, raw)
		}
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()
		return append([]map[string]any(nil), bodies...)
	}
}

// fixtureToolSchema is a well-formed placeholder `parameters` object for fixtures in this file. Neither
// G-CODEap nor G-CODEaq inspects a tool's parameters -- they assert on tools[].function.name/type and
// on the request's tools/response_format shape -- so any well-formed schema satisfies them; D-17
// (24CODE-P47) made `NewOllamaCodeProvider` refuse construction over an unschemed tool, which these two
// fixtures predate.
var fixtureToolSchema = agent.ToolSchema(`{"type":"object","properties":{},"required":[]}`)

func noopTool(t *testing.T, name, desc string) agent.Tool {
	t.Helper()
	tool, err := agent.NewTool(name, desc, func(context.Context, []byte) ([]byte, error) {
		return []byte(`{}`), nil
	})
	if err != nil {
		t.Fatalf("agent.NewTool(%q): %v", name, err)
	}
	return tool
}

func TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat(t *testing.T) {
	reg := agent.NewToolRegistry()
	for _, name := range []string{"read", "edit"} {
		if err := reg.RegisterWithSchema(noopTool(t, name, "fixture tool "+name), fixtureToolSchema); err != nil {
			t.Fatalf("RegisterWithSchema(%q): %v", name, err)
		}
	}

	srv, captured := apCapture(t)
	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codeap:fixture", reg)
	if _, err := model.Turn(context.Background(), []agent.Message{{Role: agent.User, Content: "probe"}}); err != nil {
		t.Fatalf("G-CODEap INCONCLUSIVE: Turn: %v", err)
	}

	bodies := captured()
	if len(bodies) != 1 {
		t.Fatalf("G-CODEap INCONCLUSIVE: want 1 captured request, the fake engine recorded %d", len(bodies))
	}
	body := bodies[0]

	rawTools, ok := body["tools"]
	if !ok {
		t.Fatalf("G-CODEap FAILED (D-C7/24CODE-P46): the request carries no \"tools\" field at all. C11 "+
			"requires the loop to drive the model through the provider's NATIVE tool-calling -- today's "+
			"Turn never tells the engine it may call a tool. Request body: %v", body)
	}
	toolsArr, ok := rawTools.([]any)
	if !ok {
		t.Fatalf("G-CODEap FAILED: \"tools\" is %#v, want a JSON array", rawTools)
	}

	gotNames := make([]string, 0, len(toolsArr))
	for i, raw := range toolsArr {
		entry, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("G-CODEap FAILED: tools[%d] is %#v, want an object", i, raw)
		}
		if typ, _ := entry["type"].(string); typ != "function" {
			t.Fatalf("G-CODEap FAILED: tools[%d][\"type\"] is %#v, want \"function\" (Ollama's "+
				"OpenAI-compatible endpoint's own native tool-calling shape, docs/08 §2)", i, entry["type"])
		}
		fn, ok := entry["function"].(map[string]any)
		if !ok {
			t.Fatalf("G-CODEap FAILED: tools[%d][\"function\"] is %#v, want an object", i, entry["function"])
		}
		name, ok := fn["name"].(string)
		if !ok || name == "" {
			t.Fatalf("G-CODEap FAILED: tools[%d][\"function\"][\"name\"] is %#v, want a non-empty string",
				i, fn["name"])
		}
		gotNames = append(gotNames, name)
	}
	sort.Strings(gotNames)
	want := reg.Names()
	if len(gotNames) != len(want) {
		t.Fatalf("G-CODEap FAILED (D-C7/24CODE-P46): the request's tools name %v, the registry holds %v -- "+
			"EXACTLY the registered set must reach the wire, no fewer and no more", gotNames, want)
	}
	for i := range want {
		if gotNames[i] != want[i] {
			t.Fatalf("G-CODEap FAILED: the request's tool names %v do not match the registered set %v",
				gotNames, want)
		}
	}

	if rf, ok := body["response_format"]; ok {
		t.Fatalf("G-CODEap FAILED (D-C7/24CODE-P46): the request carries a \"response_format\" field (%v) "+
			"-- the Code-bound Turn must never force the ask/report path's claims-JSON schema; a request "+
			"that carries both tools AND response_format sends the engine conflicting instructions about "+
			"what shape to answer in", rf)
	}
}

// =============================================================================
// G-CODEaq — a `tool_calls` reply becomes a ToolCall step, the real agent.Loop invokes the registered
// tool through the registry (never bypassed), and the NEXT request carries the tool's result as a
// role:"tool" message.
// =============================================================================

func TestGCodeaq_ToolCallsRoundTripThroughTheRealLoop(t *testing.T) {
	var invoked int
	var gotArgs []byte
	tool, err := agent.NewTool("probe_tool", "fixture tool", func(_ context.Context, args []byte) ([]byte, error) {
		invoked++
		gotArgs = append([]byte(nil), args...)
		return []byte(`{"ok":true}`), nil
	})
	if err != nil {
		t.Fatalf("agent.NewTool: %v", err)
	}
	reg := agent.NewToolRegistry()
	if err := reg.RegisterWithSchema(tool, fixtureToolSchema); err != nil {
		t.Fatalf("RegisterWithSchema: %v", err)
	}

	var mu sync.Mutex
	var bodies []map[string]any
	call := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("G-CODEaq INCONCLUSIVE: the request body is not JSON: %v (%s)", err, raw)
		}
		mu.Lock()
		bodies = append(bodies, body)
		n := call
		call++
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if n == 0 {
			// First turn: the engine asks to call the one registered tool.
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"",`+
				`"tool_calls":[{"id":"call_1","type":"function","function":{"name":"probe_tool",`+
				`"arguments":"{\"x\":1}"}}]},"finish_reason":"tool_calls"}]}`)
			return
		}
		// Second turn: an ordinary finished answer.
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(srv.Close)

	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codeaq:fixture", reg)
	loop, err := agent.NewLoop(model, reg, 4)
	if err != nil {
		t.Fatalf("agent.NewLoop: %v", err)
	}

	result, err := loop.Run(context.Background(), "task")
	if err != nil {
		t.Fatalf("G-CODEaq FAILED (D-C7/24CODE-P46): loop.Run over a real tool_calls reply returned an "+
			"error instead of completing the round trip: %v -- today's Turn has no field to receive "+
			"message.tool_calls at all, so a real engine's tool-call reply is either dropped (Loop.Run's "+
			"own \"neither a final nor a tool call\" error) or misread as a finished answer", err)
	}
	if result != "done" {
		t.Fatalf("G-CODEaq FAILED: loop.Run returned %q, want the second turn's \"done\"", result)
	}

	if invoked != 1 {
		t.Fatalf("G-CODEaq FAILED (D-C7/24CODE-P46): the registered tool was invoked %d times, want "+
			"exactly 1 -- a tool_calls reply must dispatch THROUGH the registry (agent.Loop.Run's own "+
			"path), never be silently dropped or answered without ever calling the tool", invoked)
	}
	if string(gotArgs) != `{"x":1}` {
		t.Fatalf("G-CODEaq FAILED: the tool was invoked with args %q, want the engine-supplied %q -- the "+
			"ToolCall's arguments must survive the round trip intact", gotArgs, `{"x":1}`)
	}

	mu.Lock()
	got := append([]map[string]any(nil), bodies...)
	mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("G-CODEaq INCONCLUSIVE: want 2 captured requests (the tool-call turn and the follow-up "+
			"turn), the fake engine recorded %d", len(got))
	}

	msgsRaw, ok := got[1]["messages"]
	if !ok {
		t.Fatalf("G-CODEaq FAILED: the second request carries no \"messages\" field at all: %v", got[1])
	}
	msgs, ok := msgsRaw.([]any)
	if !ok {
		t.Fatalf("G-CODEaq FAILED: the second request's \"messages\" is %#v, want an array", msgsRaw)
	}

	foundToolMessage := false
	for _, raw := range msgs {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		role, _ := m["role"].(string)
		content, _ := m["content"].(string)
		if role == "tool" && content == `{"ok":true}` {
			foundToolMessage = true
			break
		}
	}
	if !foundToolMessage {
		t.Fatalf("G-CODEaq FAILED (D-C7/24CODE-P46): the second request's messages carry no entry with "+
			"role \"tool\" and the tool's own result (%q) as content -- the engine is never told what the "+
			"tool it asked to call actually returned, so its next reply is reasoning blind to the tool's "+
			"effect. Second request's messages: %v", `{"ok":true}`, msgs)
	}

	// Amendment (round 75/r75, 24CODE-P54): the two checks above pass today even though the wire is
	// malformed -- they ask only "is there SOME assistant text and SOME role:tool message with the
	// right content", never "are the two PAIRED the way the OpenAI/Ollama tool-calling protocol
	// requires". Measured live (SUMMARY-run-3.md's addendum, operator's hand, 2026-10-15 03:50):
	// Loop.Run records the assistant's own tool-call turn as the bare string content
	// "tool_call:probe_tool" (no `tool_calls` array, no id) and the tool's reply with no
	// `tool_call_id` -- so a real engine (gpt-oss:20b, gemma4:26b) has no way to tell that the
	// `role:"tool"` message answers the call it just made, and re-issues the identical call every
	// turn until the step cap. This fixture's own first response already carries a real `id`
	// ("call_1") -- the gap is that nothing downstream ever asks the second request for it.
	foundToolCallsAssistantMessage := false
	var pairedToolCallID string
	for _, raw := range msgs {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if role, _ := m["role"].(string); role != "assistant" {
			continue
		}
		tcs, ok := m["tool_calls"].([]any)
		if !ok || len(tcs) == 0 {
			continue
		}
		entry, ok := tcs[0].(map[string]any)
		if !ok {
			continue
		}
		id, _ := entry["id"].(string)
		fn, _ := entry["function"].(map[string]any)
		name, _ := fn["name"].(string)
		if id == "call_1" && name == "probe_tool" {
			foundToolCallsAssistantMessage = true
			pairedToolCallID = id
		}
	}
	if !foundToolCallsAssistantMessage {
		t.Fatalf("G-CODEaq FAILED (24CODE-P54): the second request's messages carry no \"assistant\" "+
			"entry whose \"tool_calls\" array names the id the engine returned (%q) and the tool it "+
			"called (%q) -- today Loop.Run records that turn as the bare string content "+
			"%q, so the OpenAI/Ollama tool-calling protocol this engine implements has no "+
			"`role:\"assistant\", tool_calls:[...]` entry for a tool result to be paired against. "+
			"Second request's messages: %v", "call_1", "probe_tool", "tool_call:probe_tool", msgs)
	}

	foundPairedToolCallID := false
	for _, raw := range msgs {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		role, _ := m["role"].(string)
		content, _ := m["content"].(string)
		tcid, _ := m["tool_call_id"].(string)
		if role == "tool" && content == `{"ok":true}` && tcid != "" && tcid == pairedToolCallID {
			foundPairedToolCallID = true
			break
		}
	}
	if !foundPairedToolCallID {
		t.Fatalf("G-CODEaq FAILED (24CODE-P54): the second request's \"tool\" message carries no "+
			"\"tool_call_id\" matching the assistant's own tool_calls[0].id (%q) -- without this "+
			"pairing the engine cannot tell WHICH of its own prior tool calls this result answers, "+
			"which is exactly the gap measured live: gpt-oss:20b and gemma4:26b each re-issued their "+
			"first tool call on every one of 8 turns (SUMMARY-run-3.md's addendum). Second request's "+
			"messages: %v", pairedToolCallID, msgs)
	}
}
