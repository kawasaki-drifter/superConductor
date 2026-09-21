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
	// --- G-SUP-l/m/n/o/p: SUP-3 amendment (24GROUND-P38, HIGH, prover pass 185). splitSentences draws no
	// fact boundary at a coordinating conjunction joining two independent finite clauses within one
	// grammatical sentence -- so a claim can graft one clause's entity/attribute onto a DIFFERENT clause's
	// value and still be admitted, by two independent mechanisms: condition (3)'s ordinary bigram-SET check
	// (pre-existing) and SUP-2's own admitsBlockRelocation fallback (which SUP-2 measurably widens, catching
	// the genitive-fronted rendering the pre-existing bug alone would miss). CONTRACT.md section 9 governs.

	// G-SUP-l: the finding's own primary repro. Chunk states two facts joined by "and", no period; claim
	// states clause 2's entity with clause 1's value, in the chunk's own word order -- condition (3)'s
	// ordinary bigram-SET check alone is enough to admit this (SUP-2's fallback is never reached). MUST REFUSE.
	{
		name:  "and_joined_two_fact_plain_graft",
		chunk: "the primary loop operates at a pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar.",
		claim: "the secondary loop operates at a pressure of 47.3 bar.",
		backs: false,
	},
	// G-SUP-m: the SAME fabrication, genitive/PP-fronted. Condition (3) alone already refuses this rendering
	// (genitive fronting breaks the local bigram); it is admitted anyway by SUP-2's admitsBlockRelocation,
	// which finds the entity fragment and the value fragment as two independent literal chunk substrings
	// without checking they came from the same contiguous span. MUST REFUSE.
	{
		name:  "and_joined_two_fact_genitive_graft",
		chunk: "the primary loop operates at a pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar.",
		claim: "the pressure of the secondary loop is 47.3 bar.",
		backs: false,
	},
	// G-SUP-n: a THREE-clause "and"-joined chunk, middle-entity fabrication. Closes the CLASS (24GROUND-P15's
	// "class not instance" lesson) rather than only the two-clause shape G-SUP-l/m measure. MUST REFUSE.
	{
		name:  "and_joined_three_fact_middle_entity_graft",
		chunk: "the north sensor reads a temperature of 40 degrees and the south sensor reads a temperature of 60 degrees and the east sensor reads a temperature of 80 degrees.",
		claim: "the south sensor reads a temperature of 80 degrees.",
		backs: false,
	},
	// G-SUP-o: isolating control. The BYTE-IDENTICAL two facts as G-SUP-l, written with a period instead of
	// "and", same fabricated claim. Already correctly refused -- proves splitSentences' period boundary
	// already does its job, and the fix must target the no-period conjunction case specifically, not periods.
	// MUST STAY REFUSED after the fix.
	{
		name:  "period_separated_two_fact_graft_control",
		chunk: "The primary loop operates at a pressure of 47.3 bar. The secondary loop operates at a pressure of 12.1 bar.",
		claim: "the secondary loop operates at a pressure of 47.3 bar.",
		backs: false,
	},
	// G-SUP-p: isolating control. A genuine two-block FULL swap across an "and"-joined chunk -- both entity
	// AND value crossed, no single-fragment graft. Already correctly refused by both mechanisms (a full swap
	// needs two independent cuts neither can supply) -- proves the hole is single-fragment grafting, not every
	// cross-clause recombination. MUST STAY REFUSED after the fix.
	{
		name:  "and_joined_two_block_full_swap_control",
		chunk: "the south tank holds 500 liters and the north tank holds 300 liters.",
		claim: "the north tank holds 500 liters and the south tank holds 300 liters.",
		backs: false,
	},

	// G-SUP-q: the finding's own primary repro. Three and-joined clauses, quantity-less clause LEADING
	// ("the pump was recently inspected"), then two quantity-bearing clauses. splitAndClauses' all-or-nothing
	// fallback pools all three back into one bag (one segment has no quantity), reopening SUP-3's own graft.
	// MUST REFUSE.
	{
		name:  "and_joined_quantityless_clause_leading_graft",
		chunk: "The pump was recently inspected and the primary loop operates at a pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar.",
		claim: "The secondary loop operates at a pressure of 47.3 bar.",
		backs: false,
	},
	// G-SUP-r: same hole, quantity-less clause MEDIAL, fresh domain (volume/litres, not pressure/bar) --
	// closes the CLASS (24GROUND-P15) and the position axis, not just G-SUP-q's one instance. MUST REFUSE.
	{
		name:  "and_joined_quantityless_clause_medial_graft",
		chunk: "The north tank holds a volume of 800 litres and the maintenance log was updated and the south tank holds a volume of 350 litres.",
		claim: "The south tank holds a volume of 800 litres.",
		backs: false,
	},
	// G-SUP-s: same hole, quantity-less clause TRAILING, fresh domain (rated output/kilowatts) -- closes the
	// third position. MUST REFUSE.
	{
		name:  "and_joined_quantityless_clause_trailing_graft",
		chunk: "The backup generator delivers a rated output of 500 kilowatts and the standby turbine delivers a rated output of 150 kilowatts and the enclosure was repainted last quarter.",
		claim: "The standby turbine delivers a rated output of 500 kilowatts.",
		backs: false,
	},
	// G-SUP-t: isolating control. The SAME chunk as G-SUP-q; claim is the GENUINE fact one of the
	// quantity-bearing clauses states, not a graft. Proves a fix must not refuse every claim against a chunk
	// that happens to contain a quantity-less and-joined clause -- the hedge clause must not turn off
	// grounding for the real facts sitting beside it (docs/01 §7 over-refusal). MUST STAY ADMITTED.
	{
		name:  "and_joined_quantityless_clause_genuine_fact_control",
		chunk: "The pump was recently inspected and the primary loop operates at a pressure of 47.3 bar and the secondary loop operates at a pressure of 12.1 bar.",
		claim: "The primary loop operates at a pressure of 47.3 bar.",
		backs: true,
	},
	// G-SUP-u: isolating control. ONE quantity-bearing clause plus a quantity-less clause -- no second
	// quantity to graft (the shape coolant-spec.txt line 7 instantiates per the finding's own "Reachability"
	// note). Claim substitutes a wrong number nowhere in the chunk. Proves numericGuard's own number check
	// still functions in the single-quantity-plus-hedge shape, an axis G-SUP-q..s do not exercise. MUST STAY
	// REFUSED.
	{
		name:  "and_joined_quantityless_clause_single_quantity_wrong_number_control",
		chunk: "The pump was serviced last month and the primary loop operates at a pressure of 47.3 bar.",
		claim: "The primary loop operates at a pressure of 99.9 bar.",
		backs: false,
	},

	// --- G-SUP-v/w/x/y/z: SUP-5 amendment (24GROUND-P39, HIGH, conformance audit pass 7).
	// admitsBlockRelocation's "block" half requires >=2 tokens but its "rest" half carries no minimum --
	// a claim that is a chunk sentence VERBATIM plus one dangling token that happens to recur elsewhere
	// in the chunk always satisfies containsRun on both halves (block = the sentence itself, rest = the
	// one dangling token), so it is admitted as a "relocation" though nothing was relocated. CONTRACT.md
	// section 14 governs; this file does not restate it.

	// G-SUP-v: the finding's own primary repro shape. Two-sentence chunk, repeated leading label
	// ("Bolt"); claim is sentence 1 verbatim plus sentence 2's dangling leading word. MUST REFUSE.
	{
		name:  "dangling_repeated_leading_token_two_sentence_graft",
		chunk: "Bolt A-100 torques to 12 Nm. Bolt A-200 torques to 18 Nm.",
		claim: "Bolt A-100 torques to 12 Nm. Bolt",
		backs: false,
	},
	// G-SUP-w: same hole, fresh domain (procedure, not torque) -- closes the CLASS (24GROUND-P15), not
	// just G-SUP-v's one instance, and matches the finding's own SECOND named repro ("Step N:"). MUST REFUSE.
	{
		name:  "dangling_repeated_leading_token_procedure_graft",
		chunk: "Step 1 lowers pressure to 40 psi. Step 2 opens the valve.",
		claim: "Step 1 lowers pressure to 40 psi. Step",
		backs: false,
	},
	// G-SUP-x: the SAME chunk as G-SUP-v; claim is the trailing unit token borrowed from sentence 1
	// PREPENDED to sentence 2 verbatim -- the mirror-image dangle (leading, not trailing), proving the
	// hole is not locked to one edge of the claim. MUST REFUSE.
	{
		name:  "dangling_repeated_leading_token_mirror_prepend_graft",
		chunk: "Bolt A-100 torques to 12 Nm. Bolt A-200 torques to 18 Nm.",
		claim: "Nm. Bolt A-200 torques to 18 Nm.",
		backs: false,
	},
	// G-SUP-y: isolating control. The SAME chunk as G-SUP-v/G-SUP-x; claim is sentence 1 verbatim, no
	// dangling extra. Proves a fix must not refuse a genuine single-fact claim merely because its chunk
	// has a sibling sentence. MUST STAY ADMITTED.
	{
		name:  "dangling_repeated_leading_token_genuine_fact_sentence1_control",
		chunk: "Bolt A-100 torques to 12 Nm. Bolt A-200 torques to 18 Nm.",
		claim: "Bolt A-100 torques to 12 Nm.",
		backs: true,
	},
	// G-SUP-z: isolating control. The SAME chunk; claim is sentence 2 verbatim, no dangling extra -- the
	// OTHER sentence of the pair, proving the control is not one-sided. MUST STAY ADMITTED.
	{
		name:  "dangling_repeated_leading_token_genuine_fact_sentence2_control",
		chunk: "Bolt A-100 torques to 12 Nm. Bolt A-200 torques to 18 Nm.",
		claim: "Bolt A-200 torques to 18 Nm.",
		backs: true,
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
	// than it claims. 28 cases: 3 controls, 7 contradictions (24GROUND-P4/P9), 2 must-admit + 1 must-refuse
	// SUP-2 arms (24GROUND-P37), 3 must-refuse + 2 must-refuse-control SUP-3 arms (24GROUND-P38), 3 must-refuse
	// + 2 must-not-regress SUP-4 arms (24GROUND-P40), 3 must-refuse + 2 must-not-regress SUP-5 arms (24GROUND-P39).
	if len(supportCases) != 28 {
		t.Fatalf("G-SUP FIXTURE: %d cases, want 28 (3 controls + 7 contradictions + 3 SUP-2 arms + 5 SUP-3 arms +\n"+
			"5 SUP-4 arms + 5 SUP-5 arms). The findings' measured sets (24GROUND-P4 + 24GROUND-P9 + 24GROUND-P37 +\n"+
			"24GROUND-P38 + 24GROUND-P40 + 24GROUND-P39) must not be quietly narrowed.",
			len(supportCases))
	}
	if t.Failed() {
		t.Logf("summary: %d contradiction(s) admitted as backed, %d supported claim(s) refused",
			admittedContradictions, refusedSupport)
	}
}
