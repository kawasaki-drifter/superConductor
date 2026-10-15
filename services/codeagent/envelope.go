package codeagent

import (
	"encoding/json"
	"fmt"
	"time"

	"superconductor/api/envelope"
)

// Ref is a locator into the workspace — structurally NOT a citation: it carries no chunk id, no doc
// id, no store name, and is never checked against any grounding.KnownSet. It is never resolvable
// through /v1/library.
type Ref struct {
	Path      string `json:"path"`
	LineStart int    `json:"line_start"`
	LineEnd   int    `json:"line_end"`
	Digest    string `json:"digest"`
}

// CheckSummary is one check's result as it appears inside a Code envelope's body. Class is ALWAYS
// "computed" — there is no parameter to set it to anything else; NewCheckSummary is the only door.
type CheckSummary struct {
	CheckID CheckID `json:"check_id"`
	Outcome string  `json:"outcome"`
	Class   string  `json:"class"`
	Body    string  `json:"body"`
}

// NewCheckSummary hardcodes Class to "computed" — the second line, actually run, same shape as
// checkAllowList (C7).
func NewCheckSummary(id CheckID, outcome, body string) CheckSummary {
	return CheckSummary{CheckID: id, Outcome: outcome, Class: "computed", Body: body}
}

// ChangeSetView is the wire-facing projection of a ChangeSet's current Files() — carried in a
// Result, never the *ChangeSet itself (session-held, mutable, not a wire value).
type ChangeSetView struct {
	ID    string       `json:"id"`
	Files []ChangeFile `json:"files"`
}

// ToolCallSummary is one completed tool call as it appears inside a Code envelope's RECORDED body
// (C9, 24CODE-P16 ruling 3) — name, target path, argument digest (the SAME content-digest
// convention Refs/Checks already use: the SHA-256 of the bytes the call actually touched, never a
// hash of the call's JSON arguments) and outcome. Record-only: it is not served on the SSE
// `result` event (C9 is a record requirement, not a new terminal-event field).
type ToolCallSummary struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Digest  string `json:"digest"`
	Outcome string `json:"outcome"`
}

// Result is the agent-half's terminal payload for one task turn — what NewEnvelope marshals into
// the envelope's Body (docs/07 "Code (L3.9/L5.8)": Text rides the wire's `body` key). Result
// carries NO Class field: a Code result's class is not a choice this package ever makes. Task and
// ToolCalls (C9, 24CODE-P16 ruling 3) are record-only — they ride the SAME marshaled body as every
// other field here, but streamTask's own SSE `result` event does not carry them.
type Result struct {
	Text      string            `json:"body"`
	Refs      []Ref             `json:"refs"`
	ChangeSet *ChangeSetView    `json:"change_set"`
	Checks    []CheckSummary    `json:"checks"`
	Finished  bool              `json:"finished"`
	Reason    string            `json:"reason"`
	Task      string            `json:"task"`
	ToolCalls []ToolCallSummary `json:"tool_calls"`
}

// NewEnvelope stamps the Code envelope: Kind is ALWAYS envelope.Code and Class is ALWAYS
// envelope.Inferred — both hardcoded here, not parameters. There is no argument through which a
// caller can set Class to envelope.Measured or Kind to anything but "code": the door does not exist.
func NewEnvelope(id string, t time.Time, p envelope.Producer, r Result) (envelope.Envelope, error) {
	body, err := json.Marshal(r)
	if err != nil {
		return envelope.Envelope{}, fmt.Errorf("codeagent: NewEnvelope: marshaling Result: %w", err)
	}
	return envelope.New(id, t, envelope.Code, envelope.Inferred, p, body)
}
