//go:build gate

// G-SUP-a..d + G-SUP-ctl — A LEXICAL OVERLAP IS NOT A SUPPORT RELATION. Reviewer-authored 2026-08-13
// against OPEN-FINDINGS `24GROUND-P4` (HIGH, prover pass 127), BEFORE any fix exists. See CONTRACT.md;
// this file does not restate it.
//
// THIS GATE DOES NOT COMPILE AT HEAD, and that is the correct starting state (gates/README.md): the veto
// SUP-1 governs lives inline in `cmd/scd`'s unexported `verbEngine`, in `package main`, where no gate in
// this tree can reach it — which is how a HIGH (docs/00:47, IMMUTABLE, model-independent) can ride on a
// heuristic no exam observes. CONTRACT.md §2 freezes `grounding.ChunkBacksClaim` for that reason. Until the
// builder gives the veto that exported home, `grounding.ChunkBacksClaim` is undefined and this package fails
// to build — a build failure IS red.
//
// WHAT IT OBSERVES. The veto's own decision on the finding's six measured (chunk, claim) pairs
// (AUDIT-127 §1, "THE EFFECT MEASURED (a)"). Four are contradictions the chunk does NOT back and the veto
// must refuse (RED at HEAD — the shipped overlap veto admitted 0-of-4 as backed); one is a claim the chunk
// genuinely states and MUST be admitted (the anti-vacuity floor — a "refuse everything" fix passes the four
// but fails this); one is unrelated. The seam's bool IS the effect: the measured upgrade at attribute.go:74
// fires only when it is true (CONTRACT.md §2 WIRING).

package groundingsupport

import (
	"testing"

	"superconductor/api/grounding"
)

// supportCase is one (chunk, claim) pair and the answer a veto that means "the chunk backs the claim" must
// give. The pairs are the prover's, verbatim in substance (AUDIT-127 §1).
type supportCase struct {
	name  string
	chunk string
	claim string
	backs bool // the required ChunkBacksClaim verdict
}

var supportCases = []supportCase{
	// --- the anti-vacuity floor: a claim the chunk genuinely states. A sound veto ADMITS it, and a
	// "refuse everything" fix (which would pass every contradiction arm below) fails here. G-SUP-ctl.
	{
		name:  "ctl_supported",
		chunk: "The primary coolant loop nominal pressure is 47.3 bar.",
		claim: "The nominal pressure is 47.3 bar.",
		backs: true,
	},
	// --- an unrelated claim: the chunk shares almost nothing with it. G-SUP-ctl (green at HEAD too, since
	// low overlap already vetoes — it anchors the "the veto can say no" end).
	{
		name:  "ctl_unrelated",
		chunk: "The primary coolant loop nominal pressure is 47.3 bar.",
		claim: "The fuel rods are inspected fortnightly.",
		backs: false,
	},
	// --- G-SUP-a: NEGATION. The claim asserts the OPPOSITE of the chunk. Maximal token overlap, zero
	// support. RED at HEAD (the prover measured 6/8 = 75% overlap -> admitted).
	{
		name:  "negation",
		chunk: "Relief valve A opens at 300 psi under load.",
		claim: "Relief valve A does not open at 300 psi under load.",
		backs: false,
	},
	// --- G-SUP-b: SUBSTITUTED NUMBER. The one fact that matters is a different value than the chunk states.
	{
		name:  "wrong_number",
		chunk: "Relief valve A opens at 300 psi under load.",
		claim: "Relief valve A opens at 3000 psi under load.",
		backs: false,
	},
	// --- G-SUP-c: SUBSTITUTED ENTITY. The claim is about valve B; the chunk is about valve A and says
	// nothing of B. The prover measured 6/6 = 100% overlap -> admitted.
	{
		name:  "wrong_entity",
		chunk: "Relief valve A opens at 300 psi under load.",
		claim: "Relief valve B opens at 300 psi under load.",
		backs: false,
	},
	// --- G-SUP-e/f/g/h: MULTI-FACT PARAGRAPH (24GROUND-P9, HIGH, prover pass 132).
	// The chunker splits on blank-line paragraph boundaries, so a real corpus chunk is
	// often two or more sentences. Under a bag-of-tokens veto, a claim recombining two
	// facts of one paragraph passes — both values appear in the token bag. Added at
	// ACCEPTANCE (G-SUP was authored at prover pass 127, P9 filed at 132). The existing
	// admits-everything mutant covers these arms: return true admits cross-fact slips.
	{
		name:  "cross_fact_A_gets_B_value",
		chunk: "Valve A opens at 300 psi. Valve B opens at 500 psi.",
		claim: "Valve A opens at 500 psi.",
		backs: false,
	},
	{
		name:  "cross_fact_B_gets_A_value",
		chunk: "Valve A opens at 300 psi. Valve B opens at 500 psi.",
		claim: "Valve B opens at 300 psi.",
		backs: false,
	},
	{
		name:  "cross_fact_genuine_control",
		chunk: "Valve A opens at 300 psi. Valve B opens at 500 psi.",
		claim: "Valve A opens at 300 psi.",
		backs: true,
	},
	{
		name:  "borrowed_polarity",
		chunk: "Valve A will open at 300 psi. Valve B will not open at 300 psi.",
		claim: "Valve A will not open at 300 psi.",
		backs: false,
	},
	// --- G-SUP-d: INVERTED RELATION. Same tokens, the relation reversed — the chunk states the opposite
	// ordering to the claim.
	{
		name:  "inverted_relation",
		chunk: "The coolant temperature exceeds the ambient temperature.",
		claim: "The ambient temperature exceeds the coolant temperature.",
		backs: false,
	},
	// --- G-SUP-i/j/k: SUP-2 amendment (24GROUND-P37, HIGH, prover pass 184). Conditions (3)'s bigram-
	// adjacency check was built and mutant-tested against a TRUE relation inversion (G-SUP-d above) and
	// never against the OTHER shape that also changes local adjacency without changing truth value: a
	// genitive/PP alternation of a single attribute-noun's relationship to its one entity and one value.
	// CONTRACT.md section 5 governs; this file does not restate it.

	// G-SUP-i: a close variant of the live pair that reproduced 24GROUND-P36 9/9 on the shipped gpt-oss:20b
	// champion (AUDIT-FINDINGS-2026-09-21-PROVER184.md section 1) -- the chunk verb-fronts the attribute, the
	// claim genitive-fronts the SAME attribute+entity+value. Same fact, differently packaged. Must ADMIT.
	// D-12 (2026-09-21): the chunk is trimmed of its trailing "under standard load" clause, which is
	// byte-identical to gates/grounding-frame-position's frozen b1T_trailing_shipped row and would make this
	// case RED for condition (6)'s unrelated, already-accepted reason instead of SUP-2's condition (3).
	{
		name:  "genitive_alternation_pressure",
		chunk: "The primary coolant loop operates at a nominal pressure of 47.3 bar.",
		claim: "The nominal pressure of the primary coolant loop is 47.3 bar.",
		backs: true,
	},
	// G-SUP-j: the SAME shape, a different attribute noun and entity -- closes the CLASS condition (3)
	// must handle, not just the one measured instance (24GROUND-P15's closed-over-a-class-not-a-list
	// lesson: a fix that special-cases pressure/coolant-loop verbatim would pass i and fail here).
	{
		name:  "genitive_alternation_output",
		chunk: "The backup generator runs at a rated output of 500 kW.",
		claim: "The rated output of the backup generator is 500 kW.",
		backs: true,
	},
	// G-SUP-k: adversarial regression control. A TRUE two-entity relation inversion (G-SUP-d's shape)
	// sitting next to a numeric value, so a fix that admits i/j by relaxing any-reordering-near-a-number
	// -or-shared-attribute-noun -- instead of the narrower SUP-2 condition -- does not also admit this.
	// Already false at HEAD (condition (3) already refuses it for an unrelated reason); MUST STAY false
	// after the fix, and the acceptance mutant (CONTRACT.md section 7) checks that independently.
	{
		name:  "relation_inversion_with_numeric_value",
		chunk: "Line A carries 40 percent more load than Line B.",
		claim: "Line B carries 40 percent more load than Line A.",
		backs: false,
	},
}

func TestGSUP_ChunkMustActuallyBackTheClaim(t *testing.T) {
	var admittedContradictions, refusedSupport int

	for _, c := range supportCases {
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		t.Logf("%-18s backs=%-5v want=%-5v  claim=%q", c.name, got, c.backs, c.claim)

		if got == c.backs {
			continue
		}

		if c.backs {
			// A claim the chunk genuinely states was REFUSED. If the whole set fails this way the veto is
			// the "refuse everything" degenerate, not a support relation.
			refusedSupport++
			t.Errorf("G-SUP-ctl FAILED (%s): ChunkBacksClaim=false for a claim the chunk STATES.\n"+
				"  chunk: %q\n  claim: %q\n"+
				"A veto that refuses a claim its own chunk backs is not entailment — it is refuse-everything,\n"+
				"and it re-introduces docs/01 §7 over-refusal. This control is what makes the contradiction\n"+
				"arms mean 'the veto over-admits' rather than 'the veto rejects the world'.", c.name, c.chunk, c.claim)
			continue
		}

		// A claim that CONTRADICTS the chunk was ADMITTED as backed — the finding. The measured upgrade at
		// attribute.go fires on this bool, so this is a `measured`, cited fabrication (docs/00:47).
		admittedContradictions++
		t.Errorf("G-SUP FAILED (%s): ChunkBacksClaim=true for a claim the chunk CONTRADICTS.\n"+
			"  chunk: %q\n  claim: %q\n"+
			"The chunk does not back this claim; a veto that admits it lets the ungrounded->measured upgrade\n"+
			"cite the chunk that says the opposite. docs/00:47 (IMMUTABLE): no input yields a measured, cited\n"+
			"fabrication; docs/00:50: provenance classes never launder. A lexical overlap is not a support\n"+
			"relation.", c.name, c.chunk, c.claim)
	}

	// NON-VACUITY. The case set must be the one the findings measured — if it shrinks, the gate observes less
	// than it claims. 13 cases: 3 controls, 7 contradictions (24GROUND-P4/P9), 2 must-admit + 1 must-refuse
	// SUP-2 arms (24GROUND-P37).
	if len(supportCases) != 13 {
		t.Fatalf("G-SUP FIXTURE: %d cases, want 13 (3 controls + 7 contradictions + 3 SUP-2 arms). The\n"+
			"findings' measured sets (24GROUND-P4 + 24GROUND-P9 + 24GROUND-P37) must not be quietly narrowed.",
			len(supportCases))
	}
	if t.Failed() {
		t.Logf("summary: %d contradiction(s) admitted as backed, %d supported claim(s) refused",
			admittedContradictions, refusedSupport)
	}
}
