//go:build gate

// Gates G-CODEbc / G-CODEbd — `D-C13` (`24CODE-P57`, HIGH), reviewer-authored BEFORE any of D-C13's
// product change exists. `ops/conductor/DECISIONS-LOG.md` `D-C13`: the prover (pass 21, fake engine,
// real `agent.Loop`→`ollamaCodeModel.Turn` chain) measured LINEAR, UNBOUNDED growth of the outgoing
// request — ~23.6 KB per `edit` turn, one echoed argument payload retained FOREVER — with no check
// anywhere against the pinned 32768-token `num_ctx` (D-15): by turn 5 of 8 the request already sits at
// ~90% of budget. The ruling's own two-part fix shape, restated as the frozen properties below:
//
//  1. (transcript side, `services/agent/loop.go`) once a tool call has been answered and at least one
//     later model turn has been made, an older `edit` op's echoed `data` is replaced by a short
//     reference, and any `role:"tool"` result older than the two most recent exchanges is capped at a
//     fixed byte budget — `tool_call_id` pairing (D-21) is never broken, only payload BODIES shrink.
//     Property: a loop of several edits on a file of size S sends O(S) bytes per request, not
//     O(S·steps).
//  2. (wire side, `services/inference/ollama_code.go`) before every request the provider estimates the
//     prompt and REFUSES to send, pre-flight, once the estimate exceeds the output-reserved budget —
//     visible Turn error, never a silent send that Ollama might truncate from the front (which would
//     drop the original task message with no error signal at all — the prover's own named worst case).
//
// Neither needs a live model or the `livegate` tag — a deterministic fake engine, same family as every
// other logic-only amendment in this package (`G-CODEaq`, `G-CODEaw/ax`, …).
//
// G-CODEbc drives a REAL `agent.Loop` + the REAL `codeagent` tool registry (`awaxSeededFixture`,
// `g_code_aw_ax_test.go`, reused unchanged — so each "edit" call actually writes a real file) through
// several successive large `edit` rounds and asserts the OBSERVABLE wire effect: request size growth
// must stop tracking payload size once more than two exchanges exist, and the final request must stay
// within a small, fixed multiple of one payload — never asserting the exact byte-budget constant or
// reference-string wording, which are the builder's own choice (this role's "observe the effect, not a
// proxy").
//
// G-CODEbd drives `ollamaCodeModel.Turn` (via `codeApAqProvider`, `g_code_ap_aq_test.go`) directly with
// a transcript comfortably over ANY plausible bytes-per-token estimate of the pinned budget, and
// asserts: the fake engine receives ZERO requests (the refusal is pre-send, not a wire-level rejection
// after the fact), the returned error names the frozen phrase "exceed the context budget", and the same
// property holds when driven through a real `agent.Loop.Run` (the task-level caller must see a clean,
// named error, never a hang or a silently-truncated-but-served answer).
//
// Expected RED at authoring, verified directly (see `REVIEW-CODE-r78.md` for the command output):
// neither test introduces a new Go symbol (`agent.NewLoop`, `agent.Message`, `codeApAqProvider`,
// `awaxSeededFixture` all already exist, used unchanged), so both compile clean today against the real,
// unfixed `services/agent/loop.go` and `services/inference/ollama_code.go`. They fail at runtime:
// G-CODEbc because nothing windows the transcript (growth tracks payload size every round, and the
// final request is far over the 4x-one-payload ceiling); G-CODEbd because nothing estimates or bounds
// the outgoing request pre-send (the fake engine receives the oversized request and answers normally,
// Turn returns no error at all).
//
// WIDENED round 84/r84 (`24CODE-P62` item 1, hand 2026-10-15 11:25, split and deferred at r83): the
// built `windowTranscript` (`services/agent/loop.go`, b75's `9f91e87c6`) replaces an older exchange's
// ENTIRE `ToolCall.Args` with `toolCallArgsReference` — every tool, not only `edit`'s own `data` —
// which both (a) blanks `list`/`read`/`run_check`'s small, already-cheap arguments the model needs to
// remember which file it last touched or which check it last ran (measured live, `24CODE-P62`'s own
// 8-request probe: the model re-derived the task from a stale pre-edit `read` result because the
// `edit` it had already issued was blanked into an unrelated sentence), and (b) replaces `edit`'s own
// `op`/`path` along with `data`, though D-C13's own ruling text (quoted above, item 1) names only
// `data` as the thing that shrinks — "ids and names stay, only payload bodies shrink." Per this role's
// §4/§6 (widen rather than re-author when a second measurement shows the frozen bar was insufficient,
// the r77/r82 precedent): one new subtest below, same helpers, no new lever. Verified RED against the
// real, unfixed `windowTranscript` (see `REVIEW-CODE-r84.md` for the verbatim run): today's
// `toolCallArgsReference` call in `windowTranscript` has no tool-name branch at all, so an older
// `list`/`run_check` call's arguments come back as the literal reference-note JSON, not the original
// bytes, and an older `edit` call's `op`/`path` are gone along with `data`. No mutant added this round
// — nothing built yet against this widened bar, same precedent every other pre-fix amendment in this
// file follows.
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
// G-CODEbc — the real wire request's size stops tracking payload size once more than two tool
// exchanges exist in the transcript (D-C13 item 1, the windowing half).
// =============================================================================

// bcPayloadSize matches the order of magnitude of the prover's own measured fixture (pass 21: a
// synthetic-but-ordinary 300-line/23,151-byte file) — an everyday real-source-file size, not a worst
// case engineered to trip a narrow threshold.
const bcPayloadSize = 23000

// bcRounds is the number of successive large `edit` calls the fake engine scripts before answering
// with a final "done" — enough rounds that, unwindowed, growth is unmistakably linear and, windowed,
// the plateau is unmistakably flat; not tied to `codeMaxSteps` (a product constant this gate does not
// read).
const bcRounds = 6

// bcEditPayload returns a deterministic bytes-exact string embedding the round index, so a failing
// gate's error message can show WHICH round's payload is still present verbatim in a later request
// (the unwindowed defect), never two rounds colliding on identical bytes.
func bcEditPayload(round, size int) string {
	body := fmt.Sprintf("# round %d marker\n", round)
	line := "x = 1  # padding padding padding padding padding padding padding padding\n"
	for len(body) < size {
		body += line
	}
	return body[:size]
}

func TestGCodebc_ToolCallEchoWindowsOldPayloadsNotLinearGrowth(t *testing.T) {
	reg, _, _ := awaxSeededFixture(t)

	var mu sync.Mutex
	var sizes []int
	call := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		sizes = append(sizes, len(raw))
		n := call
		call++
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if n < bcRounds {
			argsJSON, err := json.Marshal(map[string]any{
				"ops": []map[string]any{{"op": "modify", "path": "existing.txt", "data": bcEditPayload(n, bcPayloadSize)}},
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
							"id":       fmt.Sprintf("call_%d", n),
							"type":     "function",
							"function": map[string]any{"name": "edit", "arguments": string(argsJSON)},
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

	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codebc:fixture", reg)
	loop, err := agent.NewLoop(model, reg, bcRounds+2)
	if err != nil {
		t.Fatalf("agent.NewLoop: %v", err)
	}

	result, err := loop.Run(context.Background(), "edit the file repeatedly")
	if err != nil {
		t.Fatalf("G-CODEbc INCONCLUSIVE: loop.Run: %v", err)
	}
	if result != "done" {
		t.Fatalf("G-CODEbc INCONCLUSIVE: want \"done\", got %q", result)
	}

	mu.Lock()
	got := append([]int(nil), sizes...)
	mu.Unlock()
	if len(got) != bcRounds+1 {
		t.Fatalf("G-CODEbc INCONCLUSIVE: want %d captured requests, got %d (%v)", bcRounds+1, len(got), got)
	}

	// Property: once more than two tool exchanges exist, per-round growth must stop scaling with
	// payload size. Unwindowed, EVERY round grows the request by ~bcPayloadSize bytes (measured:
	// prover pass 21, ~23.6 KB/turn, exactly one echoed argument, growth never amortizing). The last
	// two requests both have several exchanges older than the two most recent — windowing must be
	// active well before then.
	last, prev := got[len(got)-1], got[len(got)-2]
	delta := last - prev
	if delta < 0 {
		delta = -delta
	}
	if delta > bcPayloadSize/4 {
		t.Fatalf("G-CODEbc FAILED (D-C13/24CODE-P57): the request grew by %d bytes between the last two "+
			"rounds (all round sizes: %v) — over a quarter of one payload (%d bytes). D-C13's own "+
			"windowing property requires that once a tool call has been answered and at least one later "+
			"model turn has been made, an older edit's full \"data\" is replaced by a short reference and "+
			"old tool results are capped, so per-round growth must stop scaling with payload size once "+
			"the transcript holds more than two exchanges. This still tracks one full payload per round "+
			"— exactly the \"retains every argument payload forever\" shape the prover measured.",
			delta, got, bcPayloadSize/4)
	}

	// Absolute ceiling: unwindowed, the final request would be roughly
	// baseline + bcRounds*bcPayloadSize (~140 KB here); windowed (two full exchanges kept whole, the
	// rest capped at a small reference + a fixed per-result byte budget), it must stay within a small,
	// fixed multiple of ONE payload — a generous 4x ceiling, far below no-windowing-at-all and far
	// above any reasonable windowed shape's actual size.
	ceiling := bcPayloadSize * 4
	if last > ceiling {
		t.Fatalf("G-CODEbc FAILED (D-C13/24CODE-P57): the final request is %d bytes, over the %d-byte "+
			"ceiling (4x one payload) — %d rounds of a %d-byte edit have not been windowed at all. "+
			"Sizes across all rounds: %v", last, ceiling, bcRounds, bcPayloadSize, got)
	}
}

// =============================================================================
// G-CODEbc widening (24CODE-P62 item 1) — windowing touches ONLY an older edit's own "data"; a
// non-edit tool's arguments and an edit's own "op"/"path" survive byte-for-byte.
// =============================================================================

// ncListArgs/ncRunCheckArgs are small, ordinary, already-cheap arguments — exactly the shape D-C13's
// own ruling text says windowing was never meant to touch ("edit op's echoed data", nothing else).
// Each carries a distinctive marker so a mutated/blanked copy cannot be confused with a fresh one.
const ncListArgs = `{"filter":"zz-nc-list-marker-8f2a91"}`
const ncRunCheckArgs = `{"check_id":"python.syntax","script":"zz-nc-runcheck-marker-5d1e73.py"}`

// ncEditPath names the three `edit` rounds' own paths — distinct from `bcEditPayload`'s round-marker
// convention, used here to identify WHICH edit call a parsed arguments object belongs to once its
// "data" has (correctly) been windowed away.
var ncEditPath = [3]string{"nc-file-a.txt", "nc-file-b.txt", "nc-file-c.txt"}

type ncEditOp struct {
	Op   string `json:"op"`
	Path string `json:"path"`
	Data string `json:"data"`
}
type ncEditArgs struct {
	Ops []ncEditOp `json:"ops"`
}

func TestGCodebc_NonEditArgumentsAndEditOpPathSurviveWindowingByteForByte(t *testing.T) {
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

		var toolName, argsJSON string
		switch n {
		case 0:
			toolName, argsJSON = "list", ncListArgs
		case 1:
			toolName, argsJSON = "run_check", ncRunCheckArgs
		case 2, 3, 4:
			editJSON, err := json.Marshal(ncEditArgs{Ops: []ncEditOp{{
				Op: "create", Path: ncEditPath[n-2], Data: bcEditPayload(n, bcPayloadSize),
			}}})
			if err != nil {
				t.Errorf("marshal edit args: %v", err)
				return
			}
			toolName, argsJSON = "edit", string(editJSON)
		default:
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`)
			return
		}

		resp, err := json.Marshal(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{
					"content": "",
					"tool_calls": []map[string]any{{
						"id":       fmt.Sprintf("call_nc_%d", n),
						"type":     "function",
						"function": map[string]any{"name": toolName, "arguments": argsJSON},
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
	}))
	t.Cleanup(srv.Close)

	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codebc-nc:fixture", reg)
	loop, err := agent.NewLoop(model, reg, 8)
	if err != nil {
		t.Fatalf("agent.NewLoop: %v", err)
	}

	result, err := loop.Run(context.Background(), "list, check, then edit three files")
	if err != nil {
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: loop.Run: %v", err)
	}
	if result != "done" {
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: want \"done\", got %q", result)
	}

	mu.Lock()
	if len(bodies) == 0 {
		mu.Unlock()
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: no requests captured")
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
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: final request is not valid JSON: %v (%s)", err, last)
	}

	var sawList, sawRunCheck, sawOldEdit, sawNewestEdit bool
	for _, m := range wire.Messages {
		for _, tc := range m.ToolCalls {
			switch tc.Function.Name {
			case "list":
				sawList = true
				if tc.Function.Arguments != ncListArgs {
					t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): the \"list\" call's arguments were "+
						"altered by windowing even though D-C13's own ruling scopes windowing to an "+
						"edit's own \"data\" field — want %q, got %q", ncListArgs, tc.Function.Arguments)
				}
			case "run_check":
				sawRunCheck = true
				if tc.Function.Arguments != ncRunCheckArgs {
					t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): the \"run_check\" call's arguments "+
						"were altered by windowing even though D-C13's own ruling scopes windowing to "+
						"an edit's own \"data\" field — want %q, got %q", ncRunCheckArgs, tc.Function.Arguments)
				}
			case "edit":
				var parsed ncEditArgs
				if err := json.Unmarshal([]byte(tc.Function.Arguments), &parsed); err != nil {
					t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): an \"edit\" call's arguments are not "+
						"valid JSON after windowing (op/path must survive even once data is windowed): "+
						"%v (%q)", err, tc.Function.Arguments)
					continue
				}
				if len(parsed.Ops) != 1 {
					t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): an \"edit\" call's windowed "+
						"arguments carry %d ops, want 1 — the \"ops\" array shape itself must survive, "+
						"only \"data\" may shrink: %q", len(parsed.Ops), tc.Function.Arguments)
					continue
				}
				op := parsed.Ops[0]
				if op.Op != "create" {
					t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): windowing changed an edit op's own "+
						"\"op\" field from %q to %q — D-C13's ruling names only \"data\" as shrinking "+
						"(\"ids and names stay, only payload bodies shrink\")", "create", op.Op)
				}
				switch op.Path {
				case ncEditPath[2]: // the newest edit — carried whole, data untouched
					sawNewestEdit = true
					want := bcEditPayload(4, bcPayloadSize)
					if op.Data != want {
						t.Errorf("G-CODEbc widening INCONCLUSIVE: the MOST RECENT edit exchange's own "+
							"data was altered — this subtest only tests OLDER exchanges' survival; "+
							"got %d bytes, want the full %d-byte payload", len(op.Data), len(want))
					}
				case ncEditPath[0], ncEditPath[1]: // either older edit — op/path intact, data windowed
					sawOldEdit = true
					if op.Path != ncEditPath[0] && op.Path != ncEditPath[1] {
						t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): windowing changed an older "+
							"edit's own \"path\" from %q/%q to %q — D-C13's ruling names only \"data\" as "+
							"shrinking", ncEditPath[0], ncEditPath[1], op.Path)
					}
					if len(op.Data) >= bcPayloadSize/2 {
						t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): an older edit exchange's "+
							"\"data\" (path %q) is still %d bytes (full payload %d) — windowing is not "+
							"shrinking an old edit's own data at all, only the surrounding op/path", op.Path, len(op.Data), bcPayloadSize)
					}
				default:
					t.Errorf("G-CODEbc FAILED (24CODE-P62 item 1): windowing changed an edit's own "+
						"\"path\" to an unrecognized value %q — D-C13's ruling names only \"data\" as "+
						"shrinking, \"path\" must survive verbatim", op.Path)
				}
			}
		}
	}
	if !sawList {
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: no \"list\" tool call found in the final request's " +
			"message history at all")
	}
	if !sawRunCheck {
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: no \"run_check\" tool call found in the final " +
			"request's message history at all")
	}
	if !sawOldEdit {
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: the oldest edit call's own path %q never appeared "+
			"in the final request — cannot assess whether op/path survived windowing", ncEditPath[0])
	}
	if !sawNewestEdit {
		t.Fatalf("G-CODEbc widening INCONCLUSIVE: the newest edit call's own path %q never appeared "+
			"in the final request", ncEditPath[2])
	}
}

// =============================================================================
// G-CODEbd — a request whose estimated size exceeds the context budget is refused PRE-SEND, visibly,
// never silently sent for the engine to truncate (D-C13 item 2, the pre-send bound half).
// =============================================================================

// bdOverBudgetSize is comfortably over the pinned budget (D-15: num_ctx 32768, maxTurnTokens 16384,
// an output reserve of 16384 tokens) under ANY plausible bytes-per-token estimate a correct
// implementation might use: even the most generous divisor named in the ruling's own discussion (4
// bytes/token, explicitly called OUT as under-counting code and rejected in favor of 3) puts the
// refusal threshold at 16384*4 = 65536 bytes. This gate does not assert the exact divisor (3, per the
// ruling) — only the observable refusal — so it uses a size comfortably past even the generous 65536
// bound, never engineered to land exactly at either candidate threshold.
const bdOverBudgetSize = 100_000

func bdLargeText(size int) string {
	line := "the quick brown fox jumps over the lazy dog, sixty some bytes of padding\n"
	var b strings.Builder
	for b.Len() < size {
		b.WriteString(line)
	}
	return b.String()[:size]
}

func TestGCodebd_OversizedRequestIsRefusedPreSendNeverSentToTheEngine(t *testing.T) {
	reg, _, _ := awaxSeededFixture(t)

	var mu sync.Mutex
	requestsReceived := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestsReceived++
		mu.Unlock()
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"should never be reached"},"finish_reason":"stop"}]}`)
	}))
	t.Cleanup(srv.Close)

	model := codeApAqProvider(t, context.Background(), srv.URL, "gate-codebd:fixture", reg)
	oversized := bdLargeText(bdOverBudgetSize)

	_, err := model.Turn(context.Background(), []agent.Message{{Role: agent.User, Content: oversized}})
	if err == nil {
		t.Fatalf("G-CODEbd FAILED (D-C13/24CODE-P57): a %d-byte transcript — comfortably over the "+
			"pinned context budget (num_ctx 32768, maxTurnTokens 16384, D-15) under any plausible "+
			"bytes-per-token estimate — was sent to the engine with no error at all. D-C13's own "+
			"pre-send bound requires the provider to estimate the outgoing prompt and refuse BEFORE "+
			"sending once the estimate exceeds the budget, rather than letting the engine silently "+
			"front-truncate the prompt (which would drop the original task message with no error signal "+
			"at all — the prover's own named worst case, pass 21).", bdOverBudgetSize)
	} else if !strings.Contains(err.Error(), "exceed the context budget") {
		t.Fatalf("G-CODEbd FAILED (D-C13/24CODE-P57): Turn returned an error, but it does not contain "+
			"the frozen phrase \"exceed the context budget\" — D-C13's own named error shape is "+
			"\"inference: request would exceed the context budget (N est. tokens > M)\", so a caller (or "+
			"a human reading a task's terminal detail) can tell this apart from an ordinary transport or "+
			"engine failure. Got: %v", err)
	}

	// Through the real loop too — the task-level caller must see this as a clean, named Turn error,
	// never a panic, a hang, or a silently-truncated-but-still-served answer.
	loop, err := agent.NewLoop(model, reg, 4)
	if err != nil {
		t.Fatalf("agent.NewLoop: %v", err)
	}
	_, runErr := loop.Run(context.Background(), oversized)
	if runErr == nil {
		t.Fatalf("G-CODEbd FAILED (D-C13/24CODE-P57): loop.Run over an oversized task returned no error " +
			"at all — the budget refusal must surface as the task's own terminal error (D-C11's own " +
			"status/detail plumbing reports whatever Run returns), never swallowed")
	} else if !strings.Contains(runErr.Error(), "exceed the context budget") {
		t.Fatalf("G-CODEbd FAILED (D-C13/24CODE-P57): loop.Run's error (%v) does not carry the frozen "+
			"\"exceed the context budget\" phrase through from Turn", runErr)
	}

	mu.Lock()
	got := requestsReceived
	mu.Unlock()
	if got != 0 {
		t.Fatalf("G-CODEbd FAILED (D-C13/24CODE-P57): the fake engine received %d request(s) across both "+
			"calls — the refusal must happen BEFORE any network call, never as a post-hoc check on a "+
			"request already sent (by then the engine may already have silently truncated the prompt)", got)
	}
}
