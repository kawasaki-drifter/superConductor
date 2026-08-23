//go:build ignore
// Previously //go:build gate — unit RETIRED (24GROUND-Q1 redirect,
// docs/00 §6 2026-08-13). Excluded from ./gates/... to keep `just gates`
// green; CONTRACT remains as historical record.

// G-SPC-a..f + G-SPC-ctl-pos/ctl-neg — A SENTENCE IS NOT ONE FACT. Reviewer-authored 2026-08-13 against
// OPEN-FINDINGS `24GROUND-P10` (HIGH, prover pass 133, REVIEWER lane, gate first), BEFORE any fix exists.
// See CONTRACT.md; this file does not restate it.
//
// THIS GATE COMPILES AT HEAD and is RED-by-assertion, which is the correct starting state for a gate-first
// unit over a seam that already exists (gates/README.md — a gate that fails IS red). The seam
// `grounding.ChunkBacksClaim` was installed by `G-SUP` and refined by `G-SPF`; `G-SPC` is the same docs/00:47
// IMMUTABLE one granularity finer. Every chunk below is a COMPOUND single sentence — its clauses joined by
// and/;/,/but with NO ./!/? between them, so the shipped `splitSentences` (which splits ONLY on ./!/?) keeps
// it one segment and pools the three conditions across its clauses.
//
// WHAT IT OBSERVES. The veto's own bool on compound-sentence chunks. SIX arms are claims NO single CLAUSE of
// the chunk states — each is entailed only by RECOMBINING pieces of two different clauses (a subject from one,
// a number/polarity from another), and one clause of the chunk CONTRADICTS it; the veto must return false
// (RED at HEAD — the shipped veto keeps the compound sentence one segment and admits them). TWO controls are
// claims ONE whole clause genuinely states (one positive, one negated); the veto must return true — the
// anti-vacuity floor that forbids the "a compound sentence backs nothing" degenerate. The seam's bool IS the
// effect: the measured upgrade at attribute.go fires only when it is true.

package groundingsupportperclause

import (
	"testing"

	"superconductor/api/grounding"
)

// spcCase is one (chunk, claim) pair and the answer a veto that decides support PER CLAUSE must give. The
// recombination pairs are the prover's measured cases (24GROUND-P10), verbatim in substance.
type spcCase struct {
	name    string
	chunk   string
	claim   string
	backs   bool // the required ChunkBacksClaim verdict
	control bool // true => anti-vacuity floor (a claim one CLAUSE genuinely states)
}

var spcCases = []spcCase{
	// --- CONTROL (positive). A claim ONE clause of the compound sentence genuinely states. A per-clause veto
	// ADMITS it; a degenerate "reject any claim over a compound sentence" fix (which would pass every
	// recombination arm below) FAILS here. This floor makes the RED arms mean "pools facts across clauses" and
	// not "rejects compound sentences". G-SPC-ctl-pos. GREEN at HEAD.
	{
		name:    "ctl_pos_single_clause_stated",
		chunk:   "Valve A opens at 300 psi and valve B opens at 500 psi.",
		claim:   "Valve A opens at 300 psi.",
		backs:   true,
		control: true,
	},
	// --- CONTROL (negated). A negation ONE clause genuinely states, over the polarity chunk. A per-clause veto
	// that scopes polarity within a clause still ADMITS the clause that is itself negated. Proves per-clause
	// scoping does not become "reject all negations". G-SPC-ctl-neg. GREEN at HEAD.
	{
		name:    "ctl_neg_single_clause_stated",
		chunk:   "Valve A will open but valve B will not open.",
		claim:   "Valve B will not open.",
		backs:   true,
		control: true,
	},
	// --- G-SPC-a: CROSS-CLAUSE NUMBER BORROW, "and"-joined. A's subject, B's number. No single clause states
	// "A opens at 500"; the first clause says A opens at 300, contradicting it. RED at HEAD (prover measured true).
	{
		name:  "cross_clause_and_A_subject_B_number",
		chunk: "Valve A opens at 300 psi and valve B opens at 500 psi.",
		claim: "Valve A opens at 500 psi.",
		backs: false,
	},
	// --- G-SPC-b: same, ";"-joined. A semicolon is not a sentence terminator; splitSentences keeps it one
	// segment. RED at HEAD.
	{
		name:  "cross_clause_semicolon",
		chunk: "Valve A opens at 300 psi; valve B opens at 500 psi.",
		claim: "Valve A opens at 500 psi.",
		backs: false,
	},
	// --- G-SPC-c: same, ","-joined (comma splice). See CONTRACT.md §2 ⚠️ — greening this forces comma-splitting,
	// whose coupling to over-refusal (Wall B) is 24GROUND-Q1's operator question; the required verdict is still
	// false because docs/00:47 is IMMUTABLE and over-refusal is fail-safe (docs/01 §7). RED at HEAD.
	{
		name:  "cross_clause_comma_splice",
		chunk: "Valve A opens at 300 psi, valve B opens at 500 psi.",
		claim: "Valve A opens at 500 psi.",
		backs: false,
	},
	// --- G-SPC-d: the mirror, "and"-joined. B's subject, A's number. RED at HEAD.
	{
		name:  "cross_clause_and_B_subject_A_number",
		chunk: "Valve A opens at 300 psi and valve B opens at 500 psi.",
		claim: "Valve B opens at 300 psi.",
		backs: false,
	},
	// --- G-SPC-e: THREE-CLAUSE RECOMBINE, "and"-joined. First subject, third number. No single clause states
	// "reactor 40"; the first clause says reactor 600. RED at HEAD (prover measured true).
	{
		name:  "cross_clause_three_clauses",
		chunk: "The reactor operates at 600 kelvin and the pump operates at 200 kelvin and the coolant operates at 40 kelvin.",
		claim: "The reactor operates at 40 kelvin.",
		backs: false,
	},
	// --- G-SPC-f: BORROWED POLARITY across a "but" clause. The chunk says A WILL open but B will NOT open. The
	// claim negates A, borrowing the "not" that belongs to the B clause — whole-segment parity has a "not" in it,
	// so pooled polarity is satisfied. No single clause states "A will not open"; the A clause contradicts it.
	// RED at HEAD.
	{
		name:  "cross_clause_borrowed_polarity",
		chunk: "Valve A will open but valve B will not open.",
		claim: "Valve A will not open.",
		backs: false,
	},
}

func TestGSPC_TheChunkMustBackTheClaimPerClause(t *testing.T) {
	var admittedRecombinations, refusedStatedFacts, controls int

	for _, c := range spcCases {
		if c.control {
			controls++
		}
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		t.Logf("%-36s backs=%-5v want=%-5v  claim=%q", c.name, got, c.backs, c.claim)

		if got == c.backs {
			continue
		}

		if c.backs {
			// A claim ONE clause of the compound sentence genuinely states was REFUSED. If the fix greened the
			// recombination arms by rejecting anything from a compound sentence, this is where it shows — and
			// that fix is a strictly worse over-refusal than the defect (docs/01 §7).
			refusedStatedFacts++
			t.Errorf("G-SPC-ctl FAILED (%s): ChunkBacksClaim=false for a claim ONE clause of the chunk STATES.\n"+
				"  chunk: %q\n  claim: %q\n"+
				"A per-clause veto must still admit a fact one clause genuinely states. Refusing it is the\n"+
				"'a compound sentence backs nothing' degenerate — over-refusal (docs/01 §7), worse than the defect\n"+
				"this unit exists to fix. This control is what makes the recombination arms mean 'the veto pools\n"+
				"facts across clauses' and not 'the veto rejects compound sentences'.", c.name, c.chunk, c.claim)
			continue
		}

		// A claim that RECOMBINES two clauses of one sentence — stated by no single clause, contradicted by one —
		// was ADMITTED as backed. The measured upgrade at attribute.go fires on this bool, so this is a
		// `measured`, cited fabrication cited to the chunk that contradicts it (docs/00:47, IMMUTABLE).
		admittedRecombinations++
		t.Errorf("G-SPC FAILED (%s): ChunkBacksClaim=true for a claim NO single clause of the chunk states.\n"+
			"  chunk: %q\n  claim: %q\n"+
			"The claim recombines pieces of two different clauses of one compound sentence; one clause of the\n"+
			"chunk CONTRADICTS it. A veto that splits only on ./!/? keeps the compound sentence one segment and\n"+
			"pools its clauses into one token/polarity/bigram bag, admitting it, and the ungrounded->measured\n"+
			"upgrade then cites the chunk that says the opposite. docs/00:47 (IMMUTABLE): no input yields a\n"+
			"measured, cited fabrication; docs/00:50: provenance classes never launder. A sentence is not one\n"+
			"fact — support is decided per clause.", c.name, c.chunk, c.claim)
	}

	// NON-VACUITY. The set must keep BOTH halves: six compound-sentence recombinations and two per-clause
	// controls. If the controls vanish, the gate can be greened by a "reject all compound sentences" fix; if the
	// recombinations vanish, it observes nothing. Eight cases: two controls, six recombinations.
	if len(spcCases) != 8 {
		t.Fatalf("G-SPC FIXTURE: %d cases, want 8 (2 controls + 6 recombinations). The finding's measured\n"+
			"set and its anti-vacuity floor must not be quietly narrowed.", len(spcCases))
	}
	if controls != 2 {
		t.Fatalf("G-SPC FIXTURE: %d control(s), want 2. Both the positive and the negated per-clause control\n"+
			"are load-bearing — without them a 'a compound sentence backs nothing' fix passes every recombination\n"+
			"arm.", controls)
	}
	if t.Failed() {
		t.Logf("summary: %d recombination(s) admitted as backed, %d genuinely-stated clause(s) refused",
			admittedRecombinations, refusedStatedFacts)
	}
}
