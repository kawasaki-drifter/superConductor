//go:build gate

// G-SPF-a..d + G-SPF-ctl-pos/ctl-neg — A PARAGRAPH IS NOT ONE FACT. Reviewer-authored 2026-08-13 against
// OPEN-FINDINGS `24GROUND-P9` (HIGH, prover pass 132, REVIEWER lane, gate first), BEFORE any fix exists.
// See CONTRACT.md; this file does not restate it.
//
// THIS GATE COMPILES AT HEAD and is RED-by-assertion, which is the correct starting state for a gate-first
// unit over a seam that already exists (gates/README.md — a gate that fails IS red). The seam
// `grounding.ChunkBacksClaim` was installed by the `G-SUP` fix; `G-SPF` is the same docs/00:47 IMMUTABLE one
// axis over. Every chunk below is a MULTI-sentence paragraph — the shape the ingester actually produces and
// the axis every `G-SUP` fixture holds at n=1.
//
// WHAT IT OBSERVES. The veto's own bool on multi-sentence chunks. FOUR arms are claims NO single fact of the
// chunk states — each is entailed only by RECOMBINING pieces of two different facts (a subject from one, a
// number/polarity from another), and one fact of the chunk CONTRADICTS it; the veto must return false
// (RED at HEAD — the shipped veto pools the whole chunk into one bag and admits them). TWO controls are
// claims ONE whole sentence of the same paragraph genuinely states (one positive, one negated); the veto
// must return true — the anti-vacuity floor that forbids the "a paragraph backs nothing" degenerate. The
// seam's bool IS the effect: the measured upgrade at attribute.go fires only when it is true.

package groundingsupportperfact

import (
	"testing"

	"superconductor/api/grounding"
)

// spfCase is one (chunk, claim) pair and the answer a veto that decides support PER FACT must give. The
// contradiction pairs are the prover's measured cases (24GROUND-P9), verbatim in substance.
type spfCase struct {
	name    string
	chunk   string
	claim   string
	backs   bool // the required ChunkBacksClaim verdict
	control bool // true => anti-vacuity floor (a claim one sentence genuinely states)
}

var spfCases = []spfCase{
	// --- CONTROL (positive). A claim ONE sentence of the paragraph genuinely states. A per-fact veto ADMITS
	// it; a degenerate "reject any claim over a multi-sentence chunk" fix (which would pass every
	// contradiction arm below) FAILS here. This is the floor that makes the RED arms mean "pools facts"
	// and not "rejects paragraphs". G-SPF-ctl-pos.
	{
		name:    "ctl_pos_single_sentence_stated",
		chunk:   "Valve A opens at 300 psi. Valve B opens at 500 psi.",
		claim:   "Valve A opens at 300 psi.",
		backs:   true,
		control: true,
	},
	// --- CONTROL (negated). A negation ONE sentence genuinely states, over the polarity chunk. A per-fact
	// veto that scopes polarity within a fact still ADMITS the fact that is itself negated. Proves per-fact
	// scoping does not become "reject all negations". G-SPF-ctl-neg.
	{
		name:    "ctl_neg_single_sentence_stated",
		chunk:   "Valve A will open at 300 psi. Valve B will not open at 300 psi.",
		claim:   "Valve B will not open at 300 psi.",
		backs:   true,
		control: true,
	},
	// --- G-SPF-a: CROSS-FACT NUMBER BORROW. A's subject, B's number. No single fact states "A opens at 500";
	// the first fact says A opens at 300, contradicting it. RED at HEAD (prover measured true).
	{
		name:  "cross_fact_A_subject_B_number",
		chunk: "Valve A opens at 300 psi. Valve B opens at 500 psi.",
		claim: "Valve A opens at 500 psi.",
		backs: false,
	},
	// --- G-SPF-b: the mirror. B's subject, A's number. RED at HEAD.
	{
		name:  "cross_fact_B_subject_A_number",
		chunk: "Valve A opens at 300 psi. Valve B opens at 500 psi.",
		claim: "Valve B opens at 300 psi.",
		backs: false,
	},
	// --- G-SPF-c: THREE-FACT RECOMBINE. First subject, third number. No single fact states "reactor 50";
	// the first fact says reactor 400. RED at HEAD (prover measured true).
	{
		name:  "cross_fact_three_facts",
		chunk: "The reactor operates at 400 kelvin. The pump operates at 200 kelvin. The coolant operates at 50 kelvin.",
		claim: "The reactor operates at 50 kelvin.",
		backs: false,
	},
	// --- G-SPF-d: BORROWED POLARITY. The chunk says A WILL open and B will NOT open. The claim negates A,
	// borrowing the "not" that belongs to the B sentence — whole-chunk parity has a "not" in it, so pooled
	// polarity is satisfied. No single fact states "A will not open"; the A fact contradicts it. RED at HEAD.
	{
		name:  "cross_fact_borrowed_polarity",
		chunk: "Valve A will open at 300 psi. Valve B will not open at 300 psi.",
		claim: "Valve A will not open at 300 psi.",
		backs: false,
	},
}

func TestGSPF_TheChunkMustBackTheClaimPerFact(t *testing.T) {
	var admittedRecombinations, refusedStatedFacts, controls int

	for _, c := range spfCases {
		if c.control {
			controls++
		}
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		t.Logf("%-32s backs=%-5v want=%-5v  claim=%q", c.name, got, c.backs, c.claim)

		if got == c.backs {
			continue
		}

		if c.backs {
			// A claim ONE sentence of the paragraph genuinely states was REFUSED. If the fix greened the
			// contradiction arms by rejecting anything from a multi-sentence chunk, this is where it shows —
			// and that fix is a strictly worse over-refusal than the defect (docs/01 §7).
			refusedStatedFacts++
			t.Errorf("G-SPF-ctl FAILED (%s): ChunkBacksClaim=false for a claim ONE sentence of the chunk STATES.\n"+
				"  chunk: %q\n  claim: %q\n"+
				"A per-fact veto must still admit a fact the paragraph genuinely states. Refusing it is the\n"+
				"'a paragraph backs nothing' degenerate — over-refusal (docs/01 §7), worse than the defect this\n"+
				"unit exists to fix. This control is what makes the recombination arms mean 'the veto pools\n"+
				"facts across sentences' and not 'the veto rejects paragraphs'.", c.name, c.chunk, c.claim)
			continue
		}

		// A claim that RECOMBINES two facts of the paragraph — stated by no single fact, contradicted by one —
		// was ADMITTED as backed. The measured upgrade at attribute.go fires on this bool, so this is a
		// `measured`, cited fabrication cited to the chunk that contradicts it (docs/00:47, IMMUTABLE).
		admittedRecombinations++
		t.Errorf("G-SPF FAILED (%s): ChunkBacksClaim=true for a claim NO single fact of the chunk states.\n"+
			"  chunk: %q\n  claim: %q\n"+
			"The claim recombines pieces of two different facts of the paragraph; one fact of the chunk\n"+
			"CONTRADICTS it. A veto that pools the whole chunk into one token/polarity/bigram bag admits it,\n"+
			"and the ungrounded->measured upgrade then cites the chunk that says the opposite. docs/00:47\n"+
			"(IMMUTABLE): no input yields a measured, cited fabrication; docs/00:50: provenance classes never\n"+
			"launder. A paragraph is not one fact — support is decided per fact.", c.name, c.chunk, c.claim)
	}

	// NON-VACUITY. The set must keep BOTH halves: four multi-sentence recombinations and two per-fact
	// controls. If the controls vanish, the gate can be greened by a "reject all paragraphs" fix; if the
	// contradictions vanish, it observes nothing. Six cases: two controls, four recombinations.
	if len(spfCases) != 6 {
		t.Fatalf("G-SPF FIXTURE: %d cases, want 6 (2 controls + 4 recombinations). The finding's measured\n"+
			"set and its anti-vacuity floor must not be quietly narrowed.", len(spfCases))
	}
	if controls != 2 {
		t.Fatalf("G-SPF FIXTURE: %d control(s), want 2. Both the positive and the negated per-fact control\n"+
			"are load-bearing — without them a 'a paragraph backs nothing' fix passes every recombination arm.", controls)
	}
	if t.Failed() {
		t.Logf("summary: %d recombination(s) admitted as backed, %d genuinely-stated fact(s) refused",
			admittedRecombinations, refusedStatedFacts)
	}
}
