package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

// Role tags a transcript turn. The loop drives a conversation; these are its speakers.
type Role string

const (
	System    Role = "system"
	User      Role = "user"
	Assistant Role = "assistant"
	ToolReply Role = "tool" // a tool result fed BACK into the transcript
)

// Message is one turn of the running transcript.
type Message struct {
	Role    Role
	Content string
	// ToolCalls is non-nil only on an Assistant turn that IS itself a tool-call request — the wire
	// layer echoes it as that turn's own "tool_calls" array (D-21, 24CODE-P54), never a plain-string
	// stand-in. A slice rather than a single field only to avoid a second Message shape; this tree's
	// own loop below ever populates exactly one entry.
	ToolCalls []ToolCall
	// ToolCallID is non-empty only on a ToolReply turn — the id of the ToolCall this result answers,
	// echoed as the wire layer's "tool_call_id" (D-21, 24CODE-P54) so the engine can pair the two.
	ToolCallID string
	// NoTools marks a User turn the Model must answer WITHOUT being offered any tool to call (D-C15,
	// G-CODEbk) — the loop's own step-cap closing turn. A Model implementation that offers tools reads
	// this and omits them (and sends "tool_choice":"none") instead; a Model with no concept of tools
	// (every fake in this tree's other gates) simply never inspects it.
	NoTools bool
}

// ToolCall is the model's request to invoke a named tool with typed args (docs/02 L3.1).
type ToolCall struct {
	// ID is the engine's own identifier for this call (D-21, 24CODE-P54) — carried through verbatim,
	// never re-derived or renamed, so the transcript can echo it back on both halves of the pairing.
	// Empty when the driving Model never supplied one (the ask/report path's registry is always
	// empty, so this field is reachable only through the Code-bound provider, D-16).
	ID   string
	Name string
	Args []byte
}

// Step is the model's next move: EXACTLY ONE of a final answer or a tool call.
//   - Final != ""     ⇒ the loop stops and returns Final.
//   - ToolCall != nil ⇒ the loop dispatches it THROUGH the registry and feeds the result back.
type Step struct {
	Final    string
	ToolCall *ToolCall
}

// Model is the ONLY thing the loop talks to (docs/02 L3.1: "talks only to the L1 capability API").
// The L1 origin-aware router implements it; a gate fakes it. The loop holds this INTERFACE — not a
// concrete router, not an *http.Client — so swapping a model touches nothing here (docs/01 §4).
type Model interface {
	// Turn returns the model's next Step given the running transcript.
	Turn(ctx context.Context, transcript []Message) (Step, error)
}

// Loop is the thin agent. Both dependencies are required and injected; the loop constructs neither
// (docs/04 #1 — the opposite of v1's test that supplied its own provision: hook while the shipped
// path defaulted to a no-op).
type Loop struct {
	model    Model
	registry *ToolRegistry
	maxSteps int
}

// NewLoop requires a Model, a *ToolRegistry, and a positive step bound. A nil Model or nil registry
// is refused at construction (Go cannot make a nil interface a compile error — the constructor is the
// only door, same limit as capability.New). maxSteps <= 0 is refused: an UNBOUNDED agent loop is
// v1's double-Wait defect wearing a while(true) — the loop must terminate.
func NewLoop(m Model, r *ToolRegistry, maxSteps int) (*Loop, error) {
	if m == nil {
		return nil, fmt.Errorf("agent: nil Model — the loop must be handed its model; a loop that " +
			"defaults or constructs its own is docs/04 #1")
	}
	if r == nil {
		return nil, fmt.Errorf("agent: nil registry — the loop must be handed its tool registry")
	}
	if maxSteps <= 0 {
		return nil, fmt.Errorf("agent: maxSteps=%d — an agent loop must be bounded (docs/04: an "+
			"unbounded loop is v1's double-Wait as a while(true))", maxSteps)
	}
	return &Loop{model: m, registry: r, maxSteps: maxSteps}, nil
}

// oldToolResultByteBudget caps a stale `role:"tool"` result's echoed body (D-23, `D-C13`,
// `24CODE-P57`) — named explicitly next to `maxTurnTokens`'s own precedent
// (`services/inference/ollama.go`), not an inlined literal. The hand's own suggested default.
const oldToolResultByteBudget = 4096

// editDataWindowRef stands in for an older "edit" op's own "data" field once it is no longer the most
// recent exchange (D-23, widened 24CODE-P62 item 1): the model already saw the real data when it issued
// the call and already saw the tool's result in the reply that followed — re-sending the full payload
// every later round is what made growth linear (D-21's echo, 24CODE-P54/24CODE-P57). D-C13's own ruling
// names only "data" as shrinking ("ids and names stay, only payload bodies shrink") — everything else in
// the args, and every non-"edit" tool's args, is left untouched.
//
// `D-C15`'s own fix: the text must be a positive-fact VALUE, nothing a reader could parse as a
// negation — measured live, the prior "[omitted: ... earlier ...]" shape made the model conclude the
// edit had NOT happened and re-issue it. No "omitted", "tool_call_id", or "earlier" appears here.
func editDataWindowRef(path string, byteLen int) string {
	return fmt.Sprintf("<applied: %d bytes to %s>", byteLen, path)
}

// windowEditArgs returns tc.Args with every ops[].data field (and only that field) replaced by a short
// reference, leaving "op"/"path", any other op field, and the ops array's own length untouched
// byte-for-byte. Args that are not a well-formed {"ops":[...]} payload are returned unchanged — a call
// this loop cannot parse is left exactly as the model sent it, never guessed at.
func windowEditArgs(tc ToolCall) []byte {
	var parsed struct {
		Ops []map[string]json.RawMessage `json:"ops"`
	}
	if err := json.Unmarshal(tc.Args, &parsed); err != nil || parsed.Ops == nil {
		return tc.Args
	}
	for _, op := range parsed.Ops {
		data, hasData := op["data"]
		if !hasData {
			continue
		}
		var path string
		if rawPath, hasPath := op["path"]; hasPath {
			_ = json.Unmarshal(rawPath, &path)
		}
		var dataStr string
		_ = json.Unmarshal(data, &dataStr)
		ref, err := json.Marshal(editDataWindowRef(path, len(dataStr)))
		if err != nil {
			continue
		}
		op["data"] = ref
	}
	out, err := json.Marshal(parsed)
	if err != nil {
		return tc.Args
	}
	return out
}

// windowTranscript returns a copy of full with stale tool-exchange payloads shrunk (D-23, `D-C13`,
// `24CODE-P57`, widened 24CODE-P62 item 1): once a tool-call exchange (an Assistant turn carrying
// ToolCalls, paired with the ToolReply that answers it) is no longer the single most recent one, an
// "edit" call's own "data" field (and only that field — op/path and every non-"edit" tool's arguments
// are left untouched) is replaced by a short reference to what was applied; once an exchange is older
// than the two most recent, its tool result is additionally capped at oldToolResultByteBudget with an
// explicit truncation marker. The most recent exchange is always carried whole. full itself is never
// mutated.
func windowTranscript(full []Message) []Message {
	type exchange struct{ assistantIdx, replyIdx int }
	var exchanges []exchange
	for i := 0; i+1 < len(full); i++ {
		if full[i].Role == Assistant && len(full[i].ToolCalls) > 0 && full[i+1].Role == ToolReply {
			exchanges = append(exchanges, exchange{i, i + 1})
		}
	}
	if len(exchanges) == 0 {
		return full
	}

	out := make([]Message, len(full))
	copy(out, full)

	for idx, ex := range exchanges {
		fromEnd := len(exchanges) - 1 - idx // 0 == the single most recent exchange
		if fromEnd >= 1 {
			windowed := make([]ToolCall, len(out[ex.assistantIdx].ToolCalls))
			for i, tc := range out[ex.assistantIdx].ToolCalls {
				if tc.Name == "edit" {
					tc.Args = windowEditArgs(tc)
				}
				windowed[i] = tc
			}
			msg := out[ex.assistantIdx]
			msg.ToolCalls = windowed
			out[ex.assistantIdx] = msg
		}
		if fromEnd >= 2 && len(out[ex.replyIdx].Content) > oldToolResultByteBudget {
			msg := out[ex.replyIdx]
			dropped := len(msg.Content) - oldToolResultByteBudget
			msg.Content = fmt.Sprintf("%s...[truncated, %d bytes dropped]", msg.Content[:oldToolResultByteBudget], dropped)
			out[ex.replyIdx] = msg
		}
	}
	return out
}

// Run drives the loop over a task: it asks the Model for a Step; on a ToolCall it invokes the tool
// through the registry and appends the result (or, on a handler error, that error as the tool's own
// reply, D-17) to the transcript; on a Final it returns that text. It returns an error if the model
// itself errors, the step is malformed, or maxSteps is exhausted without a Final — never because a
// tool handler failed. The returned answer is the MODEL's — the loop never fabricates one.
//
// The Model only ever sees a WINDOWED view of the transcript (windowTranscript, D-23/D-C13/24CODE-P57)
// — the full, unwindowed history is what this method keeps appending to, so every send re-derives its
// windowing fresh rather than compounding an already-shrunk reference into a shorter one.
func (l *Loop) Run(ctx context.Context, task string) (string, error) {
	transcript := []Message{{Role: User, Content: task}}

	for step := 0; step < l.maxSteps; step++ {
		s, err := l.model.Turn(ctx, windowTranscript(transcript))
		if err != nil {
			return "", fmt.Errorf("agent: model turn %d: %w", step, err)
		}

		if s.Final != "" {
			// The model spoke; return its exact words. The loop never rewrites, templates, or
			// fabricates the answer (docs/00 §2: never a silent guess).
			return s.Final, nil
		}

		if s.ToolCall == nil {
			// Neither a final nor a tool call: the model returned nothing to act on. Erroring here
			// (rather than looping) keeps the bound honest and refuses to invent a next move.
			return "", fmt.Errorf("agent: model turn %d returned neither a final answer nor a tool call", step)
		}

		tc := s.ToolCall
		// Dispatch THROUGH the registry — the only path to a tool. A call routed anywhere else would
		// bypass the no-phantom guarantee the registry exists to hold (docs/02 L3.2).
		result, err := l.registry.Invoke(ctx, tc.Name, tc.Args)
		var reply string
		if err != nil {
			// A tool handler error (refusal, bad arguments, missing path, an escape attempt, a check
			// failure) is reported back to the model as that tool's OWN result, not treated as fatal to
			// the whole Turn — maxSteps already bounds the loop, so a tool that errors every single time
			// still terminates honestly (D-17, `D-C9`, `24CODE-P47`). Only a model/transport error above
			// ends the loop early.
			errJSON, marshalErr := json.Marshal(struct {
				Error string `json:"error"`
			}{Error: err.Error()})
			if marshalErr != nil {
				return "", fmt.Errorf("agent: tool %q: marshalling error reply: %w", tc.Name, marshalErr)
			}
			reply = string(errJSON)
		} else {
			reply = string(result)
		}

		// Record the model's request and the tool's result, so the next turn SEES what the tool
		// returned. An agent blind to its tools' output is no agent at all. The assistant turn carries
		// the call itself (ToolCalls, not a bare string) and the reply carries the matching
		// ToolCallID — a real engine cannot pair a result against an unanswered call otherwise, and
		// re-issues its first call every turn until maxSteps (D-21, 24CODE-P54, measured live).
		transcript = append(transcript,
			Message{Role: Assistant, ToolCalls: []ToolCall{*tc}},
			Message{Role: ToolReply, Content: reply, ToolCallID: tc.ID},
		)
	}

	// maxSteps is exhausted. D-C15's own measured defect: a task whose real work is already done gets
	// swallowed by the cap anyway, because every ordinary turn still offers the model a tool to call and
	// it spends its last turns re-checking rather than answering. One more turn, with NO tool offered
	// (so the model cannot itself extend the loop) and a closing user turn asking for a plain-text
	// summary — a real finish there is the task's final answer, never an error; getting nothing back
	// leaves the terminal exactly the step-cap shape it is today.
	capTranscript := append(transcript, Message{Role: User, Content: stepCapSummaryPrompt, NoTools: true})
	if s, err := l.model.Turn(ctx, windowTranscript(capTranscript)); err == nil && s.Final != "" {
		return s.Final, nil
	}

	return "", fmt.Errorf("agent: reached maxSteps=%d without a final answer", l.maxSteps)
}

// stepCapSummaryPrompt is the frozen closing turn's own text (D-C15's own ruling, quoted verbatim —
// `gates/code/g_code_bj_bk_test.go`'s bkCapSummaryPrompt must match this exactly).
const stepCapSummaryPrompt = "You have used all tool steps. Write the plain-text summary of what you did and why now."
