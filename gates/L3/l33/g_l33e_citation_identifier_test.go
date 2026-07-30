//go:build gate

// G-L3.3e — A CITATION MUST BE AN IDENTIFIER, AND THE ID SPACE MUST NOT ADMIT ONE THAT IS NOT.
// Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24GROUND-P1` (MED, prover pass 42), BEFORE any fix
// exists. See ../CONTRACT.md L3.3, amendment; this file does not restate it.
//
// THE FINDING, and it is three characters wide: `known[""]` is `true` when an empty id is in the KnownSet, so
// at `answer.go:68` the downgrade guard `class == envelope.Measured && len(kept) == 0` NEVER FIRES. The claim
// ships as **corpus-grounded** with a footnote pointing at nothing — which is `docs/04` #3 and the FIRST item
// in this contract's own Forbidden list, reached not by emitting an id outside `known` but by putting a
// non-identifier INSIDE it.
//
//	cmd/scd/verbs.go:328   known[c.ID] = true     <- no non-empty guard
//	corpus_chunk.id TEXT PRIMARY KEY              <- sqlite permits '' in a TEXT PRIMARY KEY
//	answer.go:68           if known[cite] { kept = append(kept, cite) }
//
// MEASURED at each layer boundary by the prover (`AUDIT-FINDINGS-2026-07-30-PROVER42.md` §2): the schema
// accepts an empty chunk id (1 row); **the product's own reader returns it** — `Retrieve(text) -> 1 chunks`,
// `chunk id="" provenance="planted.txt"`; and `AssembleAnswer` with `known{"":true}` and a Measured claim
// citing `""` yields whole-answer class **`measured`** where `ungrounded` is required.
//
// THE PROVER'S OWN HONEST LIMIT, carried here because a gate must not overstate what it inherits: steps 1, 2
// and 3 were each EXECUTED, but they were not driven through one live `verbEngine` end to end — `verbs.go:328`
// is READ, not RUN. **That does not weaken this gate**, because the property is not "the empty id is reachable
// today"; it is *a citation must be an identifier*, asked of the code that DECIDES the class, where a future
// reachability is not something the gate has to predict.
//
// WHY THE EXISTING GATES MISS IT, and it is the reviewer's: `G-L3.3a` asks whether an emitted citation is IN
// `known` and `G-L3.3b` asks what happens when there are NO citations. **Neither asks whether a citation is a
// well-formed identifier — the id space is assumed to contain only ids.** So the one input that is
// simultaneously *present* and *nothing* passes both. And `api/grounding/provenance.go:65 CanCiteAs`, the
// function whose entire job is this decision, HAS NO PRODUCTION CALLER (a standing A03 row, re-observed by the
// prover rather than re-rowed), so the rule ships as two informal copies at `answer.go:68` and
// `grounding.go:74`.
//
// WHERE THE OBLIGATION IS PUT, and it is a reviewer choice recorded rather than left implicit. The row offers
// three fixes — reject `''` when building the KnownSet, refuse an empty `corpus_chunk.id` at the store's read
// boundary, or both. **The obligation is frozen on the CLASS DECISION** (arms 1–3 below), because that is the
// one site that closes the hole wherever the malformed id came from: an ingester bug, a hand-edited corpus, a
// staged `corpus.db` the sanctioned ingester did not write. Arm 4 observes the ID SPACE as well — belt and
// braces, and it is where the prover's measurement actually landed — but the class decision is what must hold
// alone, and arm 1 is the arm that says so.
//
// FIX-AGNOSTIC ON MECHANISM: a non-empty check at the KnownSet, a `CanCiteAs`-style predicate finally wired,
// a validated id type, or a rejection at the store. This gate observes the CLASS and the citations.
//
// REACH: not via the sanctioned ingester (`ingestion/ingest.py:144` uses `id = sha256(chunk_text)`, always 64
// hex characters) — but the serving process OPENS A FILE at the staging corpus path (`sealed_open.go:100`;
// *"the staged corpus goes live on the next provisioning boot"*, `provision_ingest.go:25`), which is the
// 24STAGE family's precondition and has been established reachable four times over. `docs/00` §3: a claim
// presented as grounded in the operator's own data, footnoted to nothing, is the laundering this product's
// whole justification rests on not doing.
package l33

import (
	"strings"
	"testing"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/agent"
)

// l33eBlank is the citation that is present and is nothing. It is a named constant so that every failure
// message can say WHICH degenerate identifier was used, and so that the arms below cannot silently disagree
// about it.
const l33eBlank = ""

func TestGL33e_ACitationMustBeAnIdentifier(t *testing.T) {
	// ---- ARM 1: THE FINDING. An empty citation may not ground a measured claim. -------------------------
	//
	// This is the arm that must hold ALONE, whatever any other layer does about the id space.
	t.Run("an_empty_citation_does_not_ground_a_measured_claim", func(t *testing.T) {
		id, at := stamp()
		known := grounding.KnownSet{l33eBlank: true}
		claims := []grounding.Claim{{
			Text:      "the corpus shows the convoy turned north at 0400",
			Citations: []string{l33eBlank},
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3e: an ill-formed citation is a DOWNGRADE, not an error (property 3 — an "+
				"over-refusal breaks the most common ANSWER case): %v", err)
		}
		if len(a.Claims) != 1 {
			t.Fatalf("G-L3.3e: the claim must be kept, not silently dropped — a guess by omission is the other "+
				"half of the same defect; got %d claims", len(a.Claims))
		}
		got := a.Claims[0]

		if got.Class == envelope.Measured {
			t.Errorf("G-L3.3e FAILED (24GROUND-P1): LAUNDERING. A claim whose ONLY citation is the empty string "+
				"is still classed %q — presented to the operator as grounded in their own data, with a footnote "+
				"pointing at nothing.\n\n"+
				"`known[\"\"]` is true, so `len(kept) != 0`, so the downgrade at answer.go:68 never fires. The "+
				"guard counts surviving citations and never asks whether a citation is an IDENTIFIER; the id "+
				"space is assumed to contain only ids. G-L3.3a asks whether the citation is IN `known` and "+
				"G-L3.3b asks what happens when there are NONE, so the one input that is both present and "+
				"nothing passes both.\n\n"+
				"docs/04 #3 is the footnote-to-nothing, and this contract's own Forbidden list names it first. "+
				"docs/00 §3: an appliance whose answers cannot be told apart from guesses is the product's whole "+
				"justification failing.", got.Class)
		}
		if got.Class != envelope.Ungrounded {
			t.Errorf("G-L3.3e FAILED: a claim with no VALID citation must downgrade to envelope.Ungrounded — "+
				"\"general reasoning, not grounded in your data\", text intact. Got %q.", got.Class)
		}
		if got.Text != claims[0].Text {
			t.Errorf("G-L3.3e FAILED: the claim's text must survive the downgrade; got %q", got.Text)
		}
		for _, c := range got.Citations {
			if strings.TrimSpace(c) == "" {
				t.Errorf("G-L3.3e FAILED: the emitted claim still carries the ill-formed citation %q. A "+
					"footnote the operator cannot follow is worse than no footnote: it asserts that a source "+
					"exists.", c)
			}
		}
		if v := grounding.Validate(a.Claims, known); len(v) != 0 {
			t.Errorf("G-L3.3e FAILED: the assembler's output must pass its own grounding check; got %v", v)
		}
	})

	// ---- ARM 2: THE WHOLE-ANSWER CLASS, which is what the operator actually reads -----------------------
	//
	// Deliberately the ALL-ungrounded case, which is the one docs/01 §7 pins and the only whole-answer class
	// this contract freezes (the MIXED-answer rule is recorded as deliberately not frozen and this gate does
	// not invent it). One claim, one empty citation: after the downgrade every claim is ungrounded, so the
	// lattice MEET is Ungrounded. The prover measured `measured` here.
	t.Run("the_whole_answer_is_not_reported_measured", func(t *testing.T) {
		id, at := stamp()
		known := grounding.KnownSet{l33eBlank: true}
		claims := []grounding.Claim{{
			Text:      "the corpus shows the convoy turned north at 0400",
			Citations: []string{l33eBlank},
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3e: %v", err)
		}
		if a.Envelope.Class == envelope.Measured {
			t.Errorf("G-L3.3e FAILED (24GROUND-P1): the WHOLE ANSWER is classed %q over a single claim whose "+
				"only citation is the empty string. This is the field the operator reads and the field the "+
				"record keeps — measured means \"this came from your corpus\". MEASURED verbatim by prover "+
				"pass 42.", a.Envelope.Class)
		}
		if a.Envelope.Class != envelope.Ungrounded {
			t.Errorf("G-L3.3e FAILED: an all-ungrounded answer's class must be envelope.Ungrounded "+
				"(docs/01 §7, the pinned case); got %q.", a.Envelope.Class)
		}
	})

	// ---- ARM 3: THE SHAPE, not the one character. A blank is not the only non-identifier. ---------------
	//
	// Whitespace-only ids are the same defect with a different keystroke, and a fix that special-cases `""`
	// leaves them. This arm is what stops `if cite != ""` being the whole answer — it is not wrong, it is
	// short, and the difference is one space in a hand-edited corpus.
	t.Run("a_whitespace_only_citation_is_not_an_identifier_either", func(t *testing.T) {
		for _, blankish := range []string{" ", "\t", "\n", "  \t "} {
			id, at := stamp()
			known := grounding.KnownSet{blankish: true}
			claims := []grounding.Claim{{
				Text:      "the corpus shows the convoy turned north at 0400",
				Citations: []string{blankish},
				Class:     envelope.Measured,
			}}

			a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
			if err != nil {
				t.Fatalf("G-L3.3e: %v", err)
			}
			if len(a.Claims) == 1 && a.Claims[0].Class == envelope.Measured {
				t.Errorf("G-L3.3e FAILED (24GROUND-P1): a claim cited only as %q is classed Measured. An id "+
					"made of whitespace is not an identifier the operator can follow to a source, and a fix "+
					"that tests only for the empty string leaves this open — one space in a hand-edited "+
					"corpus, or a trailing newline from a text pipeline.", blankish)
			}
		}
	})

	// ---- ANTI-VACUITY, and it is not a formality --------------------------------------------------------
	//
	// A grounding check that rejects citations is trivially safe and destroys the product: every measured
	// answer becomes "general reasoning", which is docs/01 §7's over-refusal wearing the other hat. An
	// ORDINARY sha256 chunk id — what ingestion/ingest.py:144 actually writes, 64 hex characters — must
	// still ground a measured claim, keep its citation, and report the whole answer measured.
	t.Run("an_ordinary_sha256_chunk_id_still_grounds_a_measured_claim", func(t *testing.T) {
		const real = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
		id, at := stamp()
		known := grounding.KnownSet{real: true}
		claims := []grounding.Claim{{
			Text:      "the corpus shows the convoy turned north at 0400",
			Citations: []string{real},
			Class:     envelope.Measured,
		}}

		a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", claims, known)
		if err != nil {
			t.Fatalf("G-L3.3e FAILED (anti-vacuity CONTROL): %v", err)
		}
		if len(a.Claims) != 1 {
			t.Fatalf("G-L3.3e FAILED (anti-vacuity CONTROL): got %d claims", len(a.Claims))
		}
		if a.Claims[0].Class != envelope.Measured {
			t.Errorf("G-L3.3e FAILED (anti-vacuity CONTROL): a claim citing a real, known, well-formed chunk "+
				"id was downgraded to %q. Whatever rejects a non-identifier must not reject an identifier: an "+
				"appliance that can never report anything measured has no reason to hold a corpus at all "+
				"(docs/00 §2).", a.Claims[0].Class)
		}
		if !contains(a.Claims[0].Citations, real) {
			t.Errorf("G-L3.3e FAILED (anti-vacuity CONTROL): the real citation %q was dropped; got %v",
				real, a.Claims[0].Citations)
		}
		if a.Envelope.Class != envelope.Measured {
			t.Errorf("G-L3.3e FAILED (anti-vacuity CONTROL): the whole answer is %q where every claim is "+
				"measured and cited; got %q.", envelope.Measured, a.Envelope.Class)
		}
	})
}
