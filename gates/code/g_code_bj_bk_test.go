//go:build gate

// Gates G-CODEbj / G-CODEbk — `D-C15` (`ops/conductor/DECISIONS-LOG.md`, `24CODE-P62` third
// measurement, ruled 2026-10-15 14:10, operator's session hand), reviewer-authored BEFORE either of
// D-C15's two product properties exists. With `24CODE-P62` items 1+2 built (`gates/code/CONTRACT.md`
// D-23/D-27, accepted round 86/r86), the hand measured, on the SAME build, that the model keeps every
// argument, edits correctly, and gets `python.unittest` to pass — and STILL hits `maxSteps=8` with
// `finished: false`, for two further, narrower reasons:
//
//  1. (`G-CODEbj`) the windowed `edit` reference text itself. `editDataWindowRef`
//     (`services/agent/loop.go`, as b82 committed it) reads
//     `"[omitted: data applied earlier, tool_call_id %q op %d]"` — turn 6's own reasoning on seeing it:
//     *"data: [omitted: ...]. That seems wrong. We didn't actually modify the file."* — the model reads
//     "omitted" as "not done" and re-edits. D-C15's own fix: the reference is a VALUE stating the fact,
//     with no word a reader could parse as a negation — `"<applied: N bytes to <path>>"` and NOTHING
//     else (no `tool_call_id`, no "earlier", no "omitted").
//
//  2. (`G-CODEbk`) the step cap swallows a task whose real work is already done — at turn 7 the model
//     itself reasons "We need to produce final answer" and then spends the remaining turns re-reading
//     and re-checking rather than answering, because every turn still offers it a tool to call. D-C15's
//     own fix: once `maxSteps` is exhausted, ONE more model turn, with NO tools offered (so it cannot
//     itself call one, so this turn can never loop) and a closing user turn asking for a plain-text
//     summary; content there is a real finish, not an error; no content leaves the terminal exactly as
//     it is today (`eval/code_bakeoff.py`'s own `STEP_CAP_MARKER = "reached maxSteps"` must still match).
//
// Neither property needs a live model or the `livegate` tag — deterministic fake engines, same family
// as every other logic-only amendment in this package. Neither gate below references a new Go symbol —
// G-CODEbj drives the EXISTING `windowEditArgs`/`editDataWindowRef` machinery and only checks its
// output TEXT; G-CODEbk drives the existing single-method `agent.Model`/`Turn` interface through the
// REAL `ollamaCodeModel` (`codeApAqProvider`) and a fake HTTP engine, observing the WIRE EFFECT of
// whatever mechanism the builder chooses to signal "this is the tool-less closing turn" — per this
// role's own discipline, "observe the effect, not a proxy," the mechanism (an added `Message` field, a
// second Model capability, or something else) is the builder's choice; this gate only freezes what a
// real engine must receive and what `Loop.Run` must return.
//
// Expected RED at authoring, verified directly against the real, unfixed tree (see
// `REVIEW-CODE-r86.md` for the verbatim run): G-CODEbj fails because the windowed data field still
// reads `"[omitted: ... tool_call_id ...]"`; G-CODEbk fails because `Loop.Run` returns its ordinary
// "reached maxSteps" error immediately after the `maxSteps`-th request — no extra request is ever
// made, so the fake engine never sees one.
package code

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"superconductor/services/agent"
)

// =============================================================================
// G-CODEbj — the windowed "edit" reference is a positive-fact VALUE, never a word a model could read
// as a negation.
// =============================================================================

// bjEditPath/bjEditSize name three successive edit rounds' own path and exact byte size — distinct
// sizes so a reference naming the wrong round's own byte count is distinguishable from the right one.
var bjEditPath = [3]string{"bj-file-a.txt", "bj-file-b.txt", "bj-file-c.txt"}
var bjEditSize = [3]int{1193, 1511, 1877}

// bjForbiddenSubstrings are words the pre-fix reference carried that a model could read as "this
// didn't happen" — measured live (D-C15's own turn-6 quote) to cause exactly that misreading.
var bjForbiddenSubstrings = []string{"omitted", "tool_call_id", "earlier"}

func TestGCodebj_WindowedEditReferenceIsAPositiveValueNotANegation(t *testing.T) {
	reg, _, _ := awaxSeededFixture(t)

	var mu sync.Mutex
	var bodies [][]byte
	call := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, raw)
		n := call
		call++
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if n < 3 {
			editJSON, err := json.Marshal(map[string]any{
				"ops": []map[string]any{{"op": "create", "path": bjEditPath[n], "data": bcEditPayload(n, bjEditSize[n])}},
			})
			if err != nil {
				t.Errorf("marshal edit args: %v", err)
				return
			}
			resp, err := json.Marshal(map[string]any{
				"choices": []map[string]any{{
					"message": map[string]any{
						"content": "",
						"tool_calls": []map[string]any{{
							"id":       fmt.Sprintf("call_bj_%d", n),
							"type":     "function",
							"function": map[string]any{"name": "edit", "arguments": string(editJSON)},
						}},
					},
					"finish_reason": "tool_calls",
				}},
			})
			if err != nil {
				t.Errorf("marshal response: %v", err)
				return
			}
			_, _ = w.Write(resp)
			return
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(srv.Close)

	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codebj:fixture", reg)
	loop, err := agent.NewLoop(model, reg, 6)
	if err != nil {
		t.Fatalf("agent.NewLoop: %v", err)
	}

	result, err := loop.Run(context.Background(), "edit three files")
	if err != nil {
		t.Fatalf("G-CODEbj INCONCLUSIVE: loop.Run: %v", err)
	}
	if result != "done" {
		t.Fatalf("G-CODEbj INCONCLUSIVE: want \"done\", got %q", result)
	}

	mu.Lock()
	if len(bodies) == 0 {
		mu.Unlock()
		t.Fatalf("G-CODEbj INCONCLUSIVE: no requests captured")
	}
	last := bodies[len(bodies)-1]
	mu.Unlock()

	var wire struct {
		Messages []struct {
			Role      string `json:"role"`
			ToolCalls []struct {
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(last, &wire); err != nil {
		t.Fatalf("G-CODEbj INCONCLUSIVE: final request is not valid JSON: %v (%s)", err, last)
	}

	type parsedEditOp struct {
		Op   string `json:"op"`
		Path string `json:"path"`
		Data string `json:"data"`
	}
	type parsedEditArgs struct {
		Ops []parsedEditOp `json:"ops"`
	}

	checked := 0
	for _, m := range wire.Messages {
		for _, tc := range m.ToolCalls {
			if tc.Function.Name != "edit" {
				continue
			}
			var parsed parsedEditArgs
			if err := json.Unmarshal([]byte(tc.Function.Arguments), &parsed); err != nil {
				continue // the newest edit's own raw args may legitimately not round-trip this shape check
			}
			if len(parsed.Ops) != 1 {
				continue
			}
			op := parsed.Ops[0]
			idx := -1
			for i, p := range bjEditPath {
				if p == op.Path {
					idx = i
				}
			}
			if idx == -1 || idx == 2 { // skip the newest edit — carried whole, not windowed
				continue
			}
			checked++
			want := fmt.Sprintf("<applied: %d bytes to %s>", bjEditSize[idx], op.Path)
			if op.Data != want {
				t.Errorf("G-CODEbj FAILED (D-C15): older edit %q's windowed \"data\" is %q, want "+
					"exactly %q — the reference must be a positive-fact VALUE, nothing else", op.Path, op.Data, want)
			}
			lower := strings.ToLower(op.Data)
			for _, bad := range bjForbiddenSubstrings {
				if strings.Contains(lower, bad) {
					t.Errorf("G-CODEbj FAILED (D-C15): older edit %q's windowed \"data\" (%q) still "+
						"contains %q — D-C15's own measured defect is the model reading a word like this "+
						"as \"this did not happen\"", op.Path, op.Data, bad)
				}
			}
		}
	}
	if checked != 2 {
		t.Fatalf("G-CODEbj INCONCLUSIVE: expected to check 2 older edits' windowed data, checked %d — "+
			"cannot assess the reference text's shape", checked)
	}
}

// =============================================================================
// G-CODEbk — the step cap gets ONE tool-less, forced-answer turn before giving up; a voluntary answer
// there finishes the task, never an error; no answer leaves the terminal exactly as it is today.
// =============================================================================

// bkMaxSteps is kept small — the property is about the ONE extra turn, not about codeMaxSteps's own
// production value (unchanged by D-C15, per the ruling's own closing line).
const bkMaxSteps = 3

// bkCapSummaryPrompt is the frozen closing turn's own text (D-C15's own ruling, quoted verbatim).
const bkCapSummaryPrompt = "You have used all tool steps. Write the plain-text summary of what you did and why now."

// bkListArgs is a small, valid "list" call the fake engine scripts for every one of the first
// bkMaxSteps turns — any registered tool would do; "list" is the cheapest real one `awaxSeededFixture`
// already wires.
const bkListArgs = `{"filter":"zz-bk-marker"}`

// bkRunToCap drives a REAL agent.Loop (bounded at bkMaxSteps) through a fake engine that always
// answers with a "list" tool call for the first bkMaxSteps requests, then answers the request AFTER
// that (the one and only extra turn, if the product makes it) with finalReply — returning every
// captured raw request body, loop.Run's own result, and loop.Run's own error.
func bkRunToCap(t *testing.T, finalReply string) (bodies [][]byte, result string, runErr error) {
	t.Helper()
	reg, _, _ := awaxSeededFixture(t)

	var mu sync.Mutex
	var captured [][]byte
	call := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		captured = append(captured, raw)
		n := call
		call++
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if n < bkMaxSteps {
			resp, err := json.Marshal(map[string]any{
				"choices": []map[string]any{{
					"message": map[string]any{
						"content": "",
						"tool_calls": []map[string]any{{
							"id":       fmt.Sprintf("call_bk_%d", n),
							"type":     "function",
							"function": map[string]any{"name": "list", "arguments": bkListArgs},
						}},
					},
					"finish_reason": "tool_calls",
				}},
			})
			if err != nil {
				t.Errorf("marshal response: %v", err)
				return
			}
			_, _ = w.Write(resp)
			return
		}
		// The n == bkMaxSteps request, if it ever arrives, is the ONE extra turn G-CODEbk exists to
		// certify — answered with finalReply (possibly empty, the "no content" arm).
		resp, err := json.Marshal(map[string]any{
			"choices": []map[string]any{{
				"message":       map[string]any{"content": finalReply},
				"finish_reason": "stop",
			}},
		})
		if err != nil {
			t.Errorf("marshal response: %v", err)
			return
		}
		_, _ = w.Write(resp)
	}))
	t.Cleanup(srv.Close)

	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codebk:fixture", reg)
	loop, err := agent.NewLoop(model, reg, bkMaxSteps)
	if err != nil {
		t.Fatalf("agent.NewLoop: %v", err)
	}

	result, runErr = loop.Run(context.Background(), "do a bounded task")

	mu.Lock()
	bodies = append([][]byte(nil), captured...)
	mu.Unlock()
	return bodies, result, runErr
}

// bkLastMessage decodes a captured request body's own LAST message plus whether "tools"/"tool_choice"
// were present on the wire.
func bkLastMessage(t *testing.T, raw []byte) (lastRole, lastContent string, hasTools bool, toolChoice string) {
	t.Helper()
	var wire struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		Tools      json.RawMessage `json:"tools"`
		ToolChoice string          `json:"tool_choice"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("G-CODEbk INCONCLUSIVE: request is not valid JSON: %v (%s)", err, raw)
	}
	if len(wire.Messages) == 0 {
		t.Fatalf("G-CODEbk INCONCLUSIVE: request carries no messages at all")
	}
	last := wire.Messages[len(wire.Messages)-1]
	hasTools = len(wire.Tools) > 0 && string(wire.Tools) != "null" && string(wire.Tools) != "[]"
	return last.Role, last.Content, hasTools, wire.ToolChoice
}

func TestGCodebk_CapTurnOffersNoToolsAndFinishesWhenTheModelAnswers(t *testing.T) {
	bodies, result, runErr := bkRunToCap(t, "fixed the bug: swapped the operator back to +")

	if len(bodies) != bkMaxSteps+1 {
		t.Fatalf("G-CODEbk FAILED (D-C15): the fake engine received %d request(s), want exactly "+
			"bkMaxSteps+1=%d — one, and only one, extra turn once the cap is reached", len(bodies), bkMaxSteps+1)
	}

	for i := 0; i < bkMaxSteps; i++ {
		_, _, hasTools, choice := bkLastMessage(t, bodies[i])
		if !hasTools {
			t.Errorf("G-CODEbk INCONCLUSIVE: ordinary turn %d carries no \"tools\" at all — cannot "+
				"isolate the cap turn's own no-tools property against a baseline that has tools", i)
		}
		if choice == "none" {
			t.Errorf("G-CODEbk INCONCLUSIVE: ordinary turn %d already has tool_choice \"none\" — cannot "+
				"isolate the cap turn's own property against this baseline", i)
		}
	}

	capRole, capContent, capHasTools, capChoice := bkLastMessage(t, bodies[bkMaxSteps])
	if capHasTools {
		t.Fatalf("G-CODEbk FAILED (D-C15): the cap turn's own request still carries \"tools\" — the " +
			"model must not be offered a tool to call on this turn (it must be forced to answer)")
	}
	if capChoice != "none" {
		t.Fatalf("G-CODEbk FAILED (D-C15): the cap turn's own \"tool_choice\" is %q, want \"none\"", capChoice)
	}
	if capRole != "user" {
		t.Fatalf("G-CODEbk FAILED (D-C15): the cap turn's own last message has role %q, want \"user\"", capRole)
	}
	if capContent != bkCapSummaryPrompt {
		t.Fatalf("G-CODEbk FAILED (D-C15): the cap turn's own closing user message is %q, want exactly %q",
			capContent, bkCapSummaryPrompt)
	}

	if runErr != nil {
		t.Fatalf("G-CODEbk FAILED (D-C15): loop.Run returned an error (%v) even though the cap turn "+
			"answered with real content — a model that finishes its real work at the cap must not be "+
			"reported as failed", runErr)
	}
	if result != "fixed the bug: swapped the operator back to +" {
		t.Fatalf("G-CODEbk FAILED (D-C15): want the cap turn's own content as the task's final answer, "+
			"got %q", result)
	}
}

func TestGCodebk_CapTurnNoContentLeavesTheStepCapTerminalUnchanged(t *testing.T) {
	bodies, result, runErr := bkRunToCap(t, "")

	if len(bodies) != bkMaxSteps+1 {
		t.Fatalf("G-CODEbk FAILED (D-C15): the fake engine received %d request(s), want exactly "+
			"bkMaxSteps+1=%d — the cap turn must still be ATTEMPTED even though this test's engine "+
			"answers it with no content", len(bodies), bkMaxSteps+1)
	}
	if result != "" {
		t.Fatalf("G-CODEbk FAILED (D-C15): want an empty result when the cap turn returns no content, "+
			"got %q", result)
	}
	if runErr == nil {
		t.Fatalf("G-CODEbk FAILED (D-C15): loop.Run returned no error even though the cap turn produced " +
			"no content — the terminal must stay the same honest step-cap shape as today")
	}
	// eval/code_bakeoff.py's own STEP_CAP_MARKER = "reached maxSteps" is what turns Result.Reason into
	// terminal=="step_cap" today — D-C15's own closing line ("the terminal stays step_cap as today")
	// requires this marker to survive untouched, not merely "some error."
	if !strings.Contains(runErr.Error(), "reached maxSteps") {
		t.Fatalf("G-CODEbk FAILED (D-C15): error (%v) does not contain \"reached maxSteps\" — "+
			"eval/code_bakeoff.py's own STEP_CAP_MARKER classifies a row as terminal==\"step_cap\" by "+
			"this exact substring; losing it would silently reclassify every step-capped row as "+
			"terminal==\"error\" in the bake-off", runErr)
	}
}
