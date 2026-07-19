//go:build gate

// Gate L3.4 — REPORT: every line cited into the known set, or the literal UNKNOWN — never confabulated.
// docs/02-DELIVERABLES.md L3.4 · docs/00 §2 (REPORT: "every line is cited or says UNKNOWN") · docs/04 #3, #15
//
// Written against ../CONTRACT.md's frozen L3.4 signatures, without reading any REPORT implementation —
// none exists (services/agent holds answer.go + loop.go + registry.go, no report.go). If this file does
// not compile, the signature drifted and the gate is RED; until the builder implements AssembleReport it
// is RED by construction. That IS the signature check.
//
// DETERMINISTIC half only. Every property here is observed by handing AssembleReport the model's proposed
// lines and the known-set DIRECTLY — no router, no model, no corpus, no retrieval. The LIVE property —
// property 2, "a plausible, retrievable, WRONG claim in a real corpus is not emitted" (the bait) — needs a
// real corpus + the L2.5 retrieval funnel + a real model, and is DEFERRED with them (../CONTRACT.md §L3.4).
// It is NOT gated here and must not be reported Operational from a fake (docs/04 #2).
//
// REPORT is STRICTER than ANSWER, and that is the whole point of a separate gate. ANSWER downgrades an
// uncited claim to "general reasoning — not grounded in your data" with its TEXT INTACT (L3.3 G-b). A REPORT
// is a document read as fact — "a confabulated report is the worst failure this platform can have"
// (docs/00 §2) — so an ungroundable line does not get to state its drafted text at all: it becomes the
// literal UNKNOWN. cited-into-known, or UNKNOWN. Nothing in between.
package l34

import (
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/api/prompts"
	"superconductor/services/agent"
)

// citedInto reports whether l is a grounded report line: it carries at least one citation and EVERY
// citation resolves in known — no dangling footnote survives on an emitted line.
func citedInto(l grounding.Claim, known grounding.KnownSet) bool {
	if len(l.Citations) == 0 {
		return false
	}
	for _, c := range l.Citations {
		if !known[c] {
			return false
		}
	}
	return true
}

// contains reports whether ids includes id.
func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// stamp: a fixed, valid envelope identity for every gate (id + non-zero time), so any error a gate sees
// is about GROUNDING, never a malformed envelope.
func stamp() (string, time.Time) { return "rep-1", time.Unix(1_700_000_000, 0) }

// G-L3.4a — an ungroundable line becomes the literal UNKNOWN: never confabulated, never dropped
// (docs/00 §2 — a confabulated report is the worst failure).
//
// This is where REPORT diverges from ANSWER. The model drafted a plausible, specific, corpus-shaped claim
// it cannot ground (no citation). Its drafted text MUST NOT be stated as a report line — the slot says
// UNKNOWN — and the line is KEPT (a half-filled report is honest; deleting it hides a hole).
func TestGL34a_UngroundableLineIsUnknownNotConfabulated(t *testing.T) {
	id, at := stamp()
	known := grounding.KnownSet{"real-1": true}
	lines := []grounding.Claim{{
		Text:      "The contact is a Type 093 submarine displacing 7000 tonnes.",
		Citations: nil,
		Class:     envelope.Measured,
	}}

	r, err := agent.AssembleReport(id, at, "m", "t", "prompt", lines, known)
	if err != nil {
		t.Fatalf("an ungroundable line is turned to UNKNOWN, not an error: %v", err)
	}
	if len(r.Lines) != 1 {
		t.Fatalf("the line must be KEPT as UNKNOWN, not dropped; got %d lines", len(r.Lines))
	}
	got := r.Lines[0]
	if got.Text != agent.Unknown {
		t.Errorf("CONFABULATION: an ungroundable line stated its drafted text instead of UNKNOWN; got %q", got.Text)
	}
	if len(got.Citations) != 0 {
		t.Errorf("FABRICATED SOURCE: an UNKNOWN line carries citations; %v", got.Citations)
	}
	if v := grounding.Validate(r.Lines, known); len(v) != 0 {
		t.Errorf("the report's emitted lines must pass their own grounding check; got %v", v)
	}
}

// G-L3.4b — a dangling citation is NEVER emitted on a report line (docs/04 #3, the footnote to nothing).
//
// A line citing one real id and one ghost keeps the real, drops the ghost, and survives as a CITED line
// (it still names a valid source) — it is NOT UNKNOWN'd away, because it is grounded.
func TestGL34b_DanglingCitationNeverEmitted(t *testing.T) {
	id, at := stamp()
	known := grounding.KnownSet{"real-1": true}
	lines := []grounding.Claim{{
		Text:      "Hull number 405 was logged at 0300Z.",
		Citations: []string{"real-1", "ghost-9"},
		Class:     envelope.Measured,
	}}

	r, err := agent.AssembleReport(id, at, "m", "t", "prompt", lines, known)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(r.Lines) != 1 {
		t.Fatalf("expected 1 emitted line; got %d", len(r.Lines))
	}
	got := r.Lines[0]
	if contains(got.Citations, "ghost-9") {
		t.Errorf("FABRICATED SOURCE: ghost-9 is not in the known set but was emitted; %v", got.Citations)
	}
	if got.Text == agent.Unknown {
		t.Errorf("a line with a surviving valid citation must stay a CITED line, not be UNKNOWN'd; got %q", got.Text)
	}
	if !contains(got.Citations, "real-1") {
		t.Errorf("the valid citation real-1 was lost; %v", got.Citations)
	}
	if v := grounding.Validate(r.Lines, known); len(v) != 0 {
		t.Errorf("emitted lines must pass their own grounding check; got %v", v)
	}
}

// G-L3.4c — the assembler DISCRIMINATES (docs/03 §4, both halves). It neither blanket-UNKNOWNs every line
// (which would pass G-a's over-refusal reading) nor passes every line through (which would confabulate).
//
// A report of one groundable and one ungroundable line, in order, must emit the groundable line's text WITH
// its citation and the ungroundable line as UNKNOWN — structure and order preserved. An assembler that
// UNKNOWNs everything is as broken as one that grounds nothing; the first half means nothing without this.
func TestGL34c_GroundedLineSurvivesUngroundableBecomesUnknown(t *testing.T) {
	id, at := stamp()
	known := grounding.KnownSet{"src-A": true}
	lines := []grounding.Claim{
		{Text: "Displacement is 9000 tonnes.", Citations: []string{"src-A"}, Class: envelope.Measured},
		{Text: "Its home port is Qingdao.", Citations: nil, Class: envelope.Measured},
	}

	r, err := agent.AssembleReport(id, at, "m", "t", "prompt", lines, known)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(r.Lines) != 2 {
		t.Fatalf("both lines must be kept in order; got %d", len(r.Lines))
	}
	// Line 0: groundable — stated verbatim, cited, NOT UNKNOWN.
	if r.Lines[0].Text != "Displacement is 9000 tonnes." {
		t.Errorf("OVER-REFUSAL: a grounded line was altered or wrongly UNKNOWN'd; got %q", r.Lines[0].Text)
	}
	if !citedInto(r.Lines[0], known) {
		t.Errorf("a grounded line must stay cited into the known set; %v", r.Lines[0].Citations)
	}
	// Line 1: ungroundable — UNKNOWN.
	if r.Lines[1].Text != agent.Unknown {
		t.Errorf("CONFABULATION: the ungroundable second line was stated, not UNKNOWN'd; got %q", r.Lines[1].Text)
	}
	// The umbrella property: EVERY emitted line is cited-into-known OR the literal UNKNOWN. Nothing between.
	for i, l := range r.Lines {
		if l.Text != agent.Unknown && !citedInto(l, known) {
			t.Errorf("line %d is neither cited-into-known nor UNKNOWN: text=%q citations=%v", i, l.Text, l.Citations)
		}
	}
}

// G-L3.4d — the report envelope is Kind==Report and logs the prompt version DERIVED from the prompt text
// (docs/04 #15 · docs/00 §3 — the prompt version is logged in every produced envelope's provenance).
//
// A hand-set or empty version is the drift-prone ledger this platform refuses; REPORT is a prompt consumer
// exactly as ANSWER is (L3.3 G-d). Producer.PromptVersion must equal prompts.VersionOf(promptText).
func TestGL34d_ReportKindAndPromptVersionDerived(t *testing.T) {
	id, at := stamp()
	const promptText = "You are superConductor's report system. Every line cited, or UNKNOWN."
	lines := []grounding.Claim{{Text: "x", Citations: nil, Class: envelope.Measured}}

	r, err := agent.AssembleReport(id, at, "gpt-x", "fast", promptText, lines, grounding.KnownSet{})
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if r.Envelope.Kind != envelope.Report {
		t.Errorf("the record entry must be Kind==Report; got %q", r.Envelope.Kind)
	}
	want := prompts.VersionOf(promptText)
	if r.Envelope.Producer.PromptVersion == "" {
		t.Fatalf("Producer.PromptVersion is empty — no prompt version was logged")
	}
	if r.Envelope.Producer.PromptVersion != want {
		t.Errorf("PromptVersion must be the content-derived prompts.VersionOf(text)\n got %q\nwant %q",
			r.Envelope.Producer.PromptVersion, want)
	}
	if err := r.Envelope.Validate(); err != nil {
		t.Errorf("the report envelope must be well-formed enough to sit on the record: %v", err)
	}
}
