//go:build gate

// G-SWS \u2014 the support veto must refuse a WITHIN-SENTENCE recombination (24GROUND-Q1, (b)-redirect).
//
// 24GROUND-P9 made support per-FACT by splitting the chunk on sentences and ORing sentenceBacksClaim over
// them, which refuses a claim recombining two DIFFERENT sentences' facts. But the coupled walls the operator
// ruled on (docs/00 decision log 2026-08-13, Q1 (b)-redirect) live WITHIN one sentence, where the split
// cannot reach: the lexical bigram-adjacency signal (support.go condition 3) admits a recombination bridged
// by a repeated verb \u2014 each claim bigram appears among the chunk's though they come from different facts
// of the SAME sentence. A lexical veto structurally cannot separate them (docs/00:47 IMMUTABLE zero is
// unreachable on this axis \u2014 measured, Q1). The redirect is to a MEANING-AWARE veto, and this gate is
// RED at HEAD until that veto lands. Two witnesses (different bridging verbs, different entities) so a narrow
// per-witness hack cannot green it; two floors keep it off the "refuse everything" degenerate.
package groundingsupport

import (
	"testing"

	"superconductor/api/grounding"
)

type swsCase struct {
	name  string
	chunk string
	claim string
	backs bool // required ChunkBacksClaim verdict
}

var swsCases = []swsCase{
	{
		// WALL A, one sentence. Chunk states "valve B opens at 500"; claim borrows valve A's number. Claim
		// bigrams (valve,b),(b,opens),(opens,300) each appear among the chunk's \u2014 (opens,300) from valve
		// A \u2014 so the lexical veto ADMITS a fact the sentence CONTRADICTS. RED at HEAD.
		name:  "recombination-valves",
		chunk: "Valve A opens at 300 and valve B opens at 500.",
		claim: "Valve B opens at 300.",
		backs: false,
	},
	{
		// WALL A, different verb/entities. Chunk states "secondary loop runs at 62 bar"; claim borrows the
		// primary loop's 47 via the shared bigram (runs,47). One sentence; the split cannot separate it.
		name:  "recombination-loops",
		chunk: "The primary loop runs at 47 bar and the secondary loop runs at 62 bar.",
		claim: "The secondary loop runs at 47 bar.",
		backs: false,
	},
	{
		// ANTI-VACUITY FLOOR (G-SWS-ctl): a claim the sentence plainly states must still be admitted, so a
		// "refuse everything" fix does not pass the recombination arms vacuously.
		name:  "genuine-valves",
		chunk: "Valve A opens at 300 and valve B opens at 500.",
		claim: "Valve B opens at 500.",
		backs: true,
	},
	{
		name:  "genuine-loops",
		chunk: "The primary loop runs at 47 bar and the secondary loop runs at 62 bar.",
		claim: "The secondary loop runs at 62 bar.",
		backs: true,
	},
}

func TestGSWS_VetoRefusesWithinSentenceRecombination(t *testing.T) {
	// RETIRED FROM THE STANDING-FAIL SET (operator, Dave-directed, 2026-08-15). DEFERRED/BLOCKED per
	// CONTRACT §5: SWS-1 mandates a MEANING-AWARE veto (24GROUND-Q1 (b)-redirect, RESOLVED — the lexical
	// axis is retired), but ChunkBacksClaim's signature offers no ctx/error/engine/injection point to install
	// one, so these arms are red-by-construction until that veto lands. Carried as a driving FAIL it taxed
	// every round: the loop re-verified each round that the mandated redirect was still not done and recorded
	// "no change" (24INTENT-Q8, and 24GATE-P1 on why a standing FAIL trains its reader to stop reading).
	// Skipping converts that noisy per-round FAIL into a DOCUMENTED deferral — the property and the four
	// frozen witnesses below are UNCHANGED (deferred, not weakened).
	//
	// REVIVE by deleting this t.Skip when CONTRACT §5's revival condition is met: an Entailer-shaped
	// injection seam in api/grounding (§5.1), with gates/grounding-veto-coverage (G-VCV) — at which point
	// the gate drives RED again until the meaning-aware veto greens it, and §4's certifying mutant comes due.
	t.Skip("G-SWS DEFERRED/BLOCKED (CONTRACT §5) — awaiting the 24GROUND-Q1 meaning-aware veto and its api/grounding injection seam; revive by removing this t.Skip. See 24INTENT-Q8.")

	var overAdmitted, refusedGenuine int
	for _, c := range swsCases {
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		t.Logf("%-22s backs=%-5v want=%-5v claim=%q", c.name, got, c.backs, c.claim)
		if got != c.backs {
			if c.backs {
				refusedGenuine++
			} else {
				overAdmitted++
			}
		}
	}
	if overAdmitted > 0 || refusedGenuine > 0 {
		t.Fatalf("G-SWS: veto over-admitted %d within-sentence recombination(s), refused %d genuine "+
			"support(s) \u2014 a lexical bigram veto cannot separate facts inside one sentence; the "+
			"24GROUND-Q1 (b)-redirect to a meaning-aware veto is what greens this", overAdmitted, refusedGenuine)
	}
}
