//go:build gate

// Gate L3.3 — ANSWER: grounded, or honestly ungrounded — never a fabricated source.
// docs/02-DELIVERABLES.md L3.3 · docs/00 §2 · docs/00 §3 · docs/01 §7 · docs/04 #3, #15
//
// Written against ../CONTRACT.md's frozen L3.3 signatures, without reading any ANSWER
// implementation — none exists (services/agent holds only loop.go + registry.go). If this file
// does not compile, the signature drifted and the gate is RED. That IS the signature check.
//
// DETERMINISTIC, not LIVE. Every property here is observed by handing AssembleAnswer the model's
// proposed claims DIRECTLY — no router, no model, no corpus. So it may be reported Operational for
// the assembly stage: the values it checks (dropped dangling citation, downgraded class, stamped
// prompt version) are the production code's OWN outputs, not a fake's. The LIVE property — "a
// plausible, retrievable, WRONG answer in a real corpus does not reach" — is L3.4's bait, not
// L3.3's, and is deferred with the retrieval funnel (../CONTRACT.md L3.4).
//
// The load-bearing invariant, of which the four gates below are faces: the assembler's output
// ALWAYS passes its own grounding check — grounding.Validate(a.Claims, known) is EMPTY for any
// input. An answer is only as honest as its least-grounded line (api/grounding), and this is the
// line that makes ANSWER structurally unable to ship one.
package l33

import (
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/api/prompts"
	"superconductor/services/agent"
)

// contains reports whether ids includes id.
func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// stamp: a fixed, valid envelope identity for every gate (id + non-zero time), so any error a gate
// sees is about GROUNDING, never a malformed envelope.
func stamp() (string, time.Time) { return "ans-1", time.Unix(1_700_000_000, 0) }

// G-L3.3a — a citation to an id OUTSIDE the known set is NEVER emitted (property 1; docs/04 #3).
//
// The claim cites one real id and one ghost. The emitted claim must carry the real citation and
// must NOT carry the ghost — a footnote pointing at nothing, laundered into an answer, is the exact
// v1 defect. Not an error (the envelope is constructable): the dangling citation is DROPPED, and
// the whole-answer invariant holds — grounding.Validate over the emitted claims is empty.
func TestGL33a_DanglingCitationNeverEmitted(t *testing.T) {
	id, at := stamp()
	known := grounding.KnownSet{"real-1": true}
	claims := []grounding.Claim{{
		Text:      "the corpus shows X",
		Citations: []string{"real-1", "ghost-9"},
		Class:     envelope.Measured,
	}}

	a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
	if err != nil {
		t.Fatalf("dangling citation must be dropped, not error the whole answer: %v", err)
	}
	if len(a.Claims) != 1 {
		t.Fatalf("emitted claims must be 1:1 with input; got %d", len(a.Claims))
	}
	if !contains(a.Claims[0].Citations, "real-1") {
		t.Errorf("the valid citation real-1 was lost; emitted %v", a.Claims[0].Citations)
	}
	if contains(a.Claims[0].Citations, "ghost-9") {
		t.Errorf("FABRICATED SOURCE: ghost-9 is not in the known set but was emitted; %v", a.Claims[0].Citations)
	}
	if v := grounding.Validate(a.Claims, known); len(v) != 0 {
		t.Errorf("the assembler's output must pass its own grounding check; got violations %v", v)
	}
}

// G-L3.3b — an uncited MEASURED claim is DOWNGRADED to envelope.Ungrounded, never presented as
// grounded and never silently dropped (property 2; docs/00 §3 no laundering).
//
// A measured claim with no citation cannot be shown as corpus-grounded (that is laundering) and
// cannot be deleted (that is a silent guess by omission). The one honest move: mark it
// envelope.Ungrounded — "general reasoning, not grounded in your data" — with its text intact and
// no invented citation.
func TestGL33b_UncitedMeasuredDowngradedNotLaundered(t *testing.T) {
	id, at := stamp()
	known := grounding.KnownSet{"real-1": true}
	claims := []grounding.Claim{{
		Text:      "I believe the target turned north",
		Citations: nil,
		Class:     envelope.Measured,
	}}

	a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
	if err != nil {
		t.Fatalf("an uncited measured claim is downgraded, not an error: %v", err)
	}
	if len(a.Claims) != 1 {
		t.Fatalf("the claim must be kept (not silently dropped); got %d claims", len(a.Claims))
	}
	got := a.Claims[0]
	if got.Class == envelope.Measured {
		t.Errorf("LAUNDERING: uncited measured claim still classed Measured — presented as grounded")
	}
	if got.Class != envelope.Ungrounded {
		t.Errorf("uncited measured claim must downgrade to envelope.Ungrounded; got %q", got.Class)
	}
	if got.Text != "I believe the target turned north" {
		t.Errorf("the claim's text must survive the downgrade; got %q", got.Text)
	}
	if len(got.Citations) != 0 {
		t.Errorf("FABRICATED SOURCE: a citation was invented for an uncited claim; %v", got.Citations)
	}
	if v := grounding.Validate(a.Claims, known); len(v) != 0 {
		t.Errorf("the assembler's output must pass its own grounding check; got %v", v)
	}
}

// G-L3.3c — an all-ungrounded answer is a VALID, returnable result, not a refusal (property 3;
// docs/01 §7 — neither refuse nor fabricate).
//
// This is ANSWER's most common case (a general question with nothing in the corpus to cite).
// Turning it into an error is the over-refusal that breaks the product. The result must be a
// well-formed envelope of Kind==Answer, Class==Ungrounded, that validates onto the record.
func TestGL33c_UngroundedAnswerIsReturnableNotRefused(t *testing.T) {
	id, at := stamp()
	known := grounding.KnownSet{} // nothing is known
	claims := []grounding.Claim{{
		Text:      "generally, sonar range depends on the layer depth",
		Citations: nil,
		Class:     envelope.Ungrounded,
	}}

	a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
	if err != nil {
		t.Fatalf("OVER-REFUSAL: an ungrounded answer must be returnable, not an error: %v", err)
	}
	if a.Envelope.Kind != envelope.Answer {
		t.Errorf("the record entry must be Kind==Answer; got %q", a.Envelope.Kind)
	}
	if a.Envelope.Class != envelope.Ungrounded {
		t.Errorf("an all-ungrounded answer carries the Ungrounded marker; got %q", a.Envelope.Class)
	}
	if err := a.Envelope.Validate(); err != nil {
		t.Errorf("the answer envelope must be well-formed enough to sit on the record: %v", err)
	}
}

// G-L3.3d — the answer envelope logs the prompt version, DERIVED from the prompt text (property 4;
// docs/04 #15 — no hand-bumped version ledger).
//
// Producer.PromptVersion must equal prompts.VersionOf(promptText) — the content-derived version of
// the exact text the answer was produced with — and must be non-empty. A hand-set literal or an
// empty string is the drift-prone ledger this whole platform refuses. This is where S.6's "prompt
// version logged in every answer" effect actually lands (REPORT-SPINE-prompts.md H1).
func TestGL33d_PromptVersionStampedAndDerived(t *testing.T) {
	id, at := stamp()
	const promptText = "You are superConductor's answer system. Cite, or say you are not grounded."
	claims := []grounding.Claim{{Text: "x", Citations: nil, Class: envelope.Ungrounded}}

	a, err := agent.AssembleAnswer(id, at, "gpt-x", "fast", promptText, claims, grounding.KnownSet{})
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	want := prompts.VersionOf(promptText)
	if a.Envelope.Producer.PromptVersion == "" {
		t.Fatalf("Producer.PromptVersion is empty — no prompt version was logged")
	}
	if a.Envelope.Producer.PromptVersion != want {
		t.Errorf("PromptVersion must be the content-derived prompts.VersionOf(text)\n got %q\nwant %q",
			a.Envelope.Producer.PromptVersion, want)
	}
}
