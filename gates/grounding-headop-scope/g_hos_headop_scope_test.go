//go:build gate

// Gate unit gates/grounding-headop-scope (G-HOS) — the predicate-noun carve-out
// (copulaPrecedesThroughDeterminer, accepted at r263/3b245f239 as G-PCX-headop) must fire only when "for"
// is the immediate complement of the noun phrase the determiner introduces, not whenever a copula and a
// determiner both occur somewhere earlier in the same clause, however many words apart. OPEN-FINDINGS
// 24GROUND-P49 (HIGH, prover pass 208); docs/00-PRODUCT.md §2-§3, §47; gates/grounding-headop-scope/
// CONTRACT.md.
//
// Read api/grounding/support.go's copulaPrecedesThroughDeterminer/dropsScopeAdjunct before authoring
// (CONTRACT §0 names this and why it is unavoidable — the function already shipped, accepted, and this
// gate is against ITS OWN defect, not a property of code yet to be written). No arm below names a
// function: every row is put to grounding.ChunkBacksClaim, the package's one exported entry point.
//
// All five rows are hand-built minimal pairs (CONTRACT §3/§4: no corpus/retrieval/server needed,
// ChunkBacksClaim takes two strings directly — the same posture every sibling unit in this arc takes).
package groundingheadopscope

import (
	"testing"

	"superconductor/api/grounding"
)

type hosCase struct {
	name    string
	premise string
	claim   string
	backs   bool
}

// admitRows — CONTRACT §4: the carve-out's own accepted shape, must stay ADMITTED under any fix (HOS-2).
var admitRows = []hosCase{
	{
		name:    "admit_1",
		premise: "Project Falcon is the designated backup generator for the main switchgear, commissioned in 2019.",
		claim:   "Project Falcon is the designated backup generator, commissioned in 2019.",
		backs:   true,
	},
	{
		name:    "admit_2",
		premise: "Project Falcon is the designated backup generator unit for the main switchgear, commissioned in 2019.",
		claim:   "Project Falcon is the designated backup generator unit, commissioned in 2019.",
		backs:   true,
	},
}

// controlRows — CONTRACT §4: the carve-out's own already-established control (support.go's doc comment),
// unaffected by this mechanism either way (CONTRACT §0's isolation measurement). Must stay REFUSED.
var controlRows = []hosCase{
	{
		name:    "ctl",
		premise: "The valve is rated for a maximum pressure of 200 bar, per the inspection log.",
		claim:   "The valve is rated, per the inspection log.",
		backs:   false,
	},
}

// findingRows — CONTRACT §1/§4: 24GROUND-P49's finding. Must be REFUSED; wrongly ADMITTED at HEAD.
var findingRows = []hosCase{
	{
		name:    "find_1",
		premise: "The valve is a component rated for a maximum pressure of 200 bar, per the inspection log.",
		claim:   "The valve is a component that is rated, per the inspection log.",
		backs:   false,
	},
	{
		name:    "find_2",
		premise: "The gauge is a sensor calibrated for readings up to 500 degrees, per the maintenance log.",
		claim:   "The gauge is a sensor that is calibrated, per the maintenance log.",
		backs:   false,
	},
}

func allRows() []hosCase {
	out := make([]hosCase, 0, len(admitRows)+len(controlRows)+len(findingRows))
	out = append(out, admitRows...)
	out = append(out, controlRows...)
	out = append(out, findingRows...)
	return out
}

// census puts every row to ChunkBacksClaim and reports every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []hosCase) {
	t.Helper()
	if len(rows) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the row set is empty.", arm)
	}
	var failed []string
	for _, r := range rows {
		got := grounding.ChunkBacksClaim(r.premise, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("%s FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 HOS-1: the predicate-noun carve-out must fire only when \"for\" is the immediate\n"+
			"complement of the noun phrase the determiner introduces, not whenever a copula and a determiner\n"+
			"both occur somewhere earlier in the same clause. HOS-2: the bound must not narrow the carve-out\n"+
			"below its own accepted shape — a fix that rejects a multi-word noun phrase with no participle in\n"+
			"it has not fixed this property, it has defeated it in the other direction.",
			arm, len(failed), len(rows), joinLines(failed))
	}
}

func joinLines(ss []string) string {
	out := ss[0]
	for _, s := range ss[1:] {
		out += "\n  " + s
	}
	return out
}

func TestGroundingHeadopScope(t *testing.T) {
	// G-HOS-admit-1 / G-HOS-admit-2 / G-HOS-ctl / G-HOS-find-1 / G-HOS-find-2, under whatever defaultVeto
	// starts as (the lexical fallback). CONTRACT §3: no real-backend arm is owed —
	// copulaPrecedesThroughDeterminer is reached only through dropsScopeAdjunct, a backend-independent
	// precondition checked before either Entailer backend is consulted (24GROUND-P41's own hoist
	// structure).
	census(t, "G-HOS-lex", allRows())
}
