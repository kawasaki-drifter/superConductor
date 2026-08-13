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
