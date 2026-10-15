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

// Run drives the loop over a task: it asks the Model for a Step; on a ToolCall it invokes the tool
// through the registry and appends the result (or, on a handler error, that error as the tool's own
// reply, D-17) to the transcript; on a Final it returns that text. It returns an error if the model
// itself errors, the step is malformed, or maxSteps is exhausted without a Final — never because a
// tool handler failed. The returned answer is the MODEL's — the loop never fabricates one.
func (l *Loop) Run(ctx context.Context, task string) (string, error) {
	transcript := []Message{{Role: User, Content: task}}

	for step := 0; step < l.maxSteps; step++ {
		s, err := l.model.Turn(ctx, transcript)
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

	return "", fmt.Errorf("agent: reached maxSteps=%d without a final answer", l.maxSteps)
}
