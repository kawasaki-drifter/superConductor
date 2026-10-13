//go:build gate

// Gate unit gates/grounding-acronym-lead-scope (G-ALS) — the acronym-continuation carve-out
// (leadNamesOwnAcronym, part of dropsFrontedAdjunct) must fire only when `lead` (the text before the
// fronted segment's own comma) itself denotes an entity capable of continuing its own name past that
// comma — not whenever the text after the comma happens to contain a parenthesised acronym the claim
// names, however unrelated `lead` is to that acronym's own entity. OPEN-FINDINGS 24GROUND-P55 (HIGH,
// prover pass 212); docs/00-PRODUCT.md §2-§3, §3; gates/grounding-acronym-lead-scope/CONTRACT.md.
//
// Read api/grounding/support.go's dropsFrontedAdjunct/leadNamesOwnAcronym/leadDenotesEntity before
// authoring (CONTRACT §0 names this and why it is unavoidable — the function already shipped, accepted,
// and this gate is against ITS OWN defect, not a property of code yet to be written). No arm below names
// a function: every row is put to grounding.ChunkBacksClaim, the package's one exported entry point.
//
// All three rows are hand-built minimal pairs (CONTRACT §3/§4: no corpus/retrieval/server needed,
// ChunkBacksClaim takes two strings directly — the same posture every sibling unit in this arc takes).
package groundingacronymleadscope

import (
	"testing"

	"superconductor/api/grounding"
)

type alsCase struct {
	name    string
	premise string
	claim   string
	backs   bool
}

// controlRows — CONTRACT §4: the carve-out's own accepted shape, must stay ADMITTED under any fix (ALS-2).
var controlRows = []alsCase{
	{
		name:    "ctl",
		premise: "The Sight Unit Small Arms, Trilux (SUSAT), is used with the SA80.",
		claim:   "SUSAT is used with the SA80.",
		backs:   true,
	},
}

// findingRows — CONTRACT §1/§4: 24GROUND-P55's finding. Must be REFUSED; wrongly ADMITTED at HEAD.
var findingRows = []alsCase{
	{
		name:    "find_1",
		premise: "In early trials, the targeting pod (TGP) achieved an 85 percent hit rate.",
		claim:   "TGP achieved an 85 percent hit rate.",
		backs:   false,
	},
	{
		name:    "find_2",
		premise: "Following extended trials, the sensor module (SM2) achieved a 90 percent reliability score.",
		claim:   "SM2 achieved a 90 percent reliability score.",
		backs:   false,
	},
}

func allRows() []alsCase {
	out := make([]alsCase, 0, len(controlRows)+len(findingRows))
	out = append(out, controlRows...)
	out = append(out, findingRows...)
	return out
}

// census puts every row to ChunkBacksClaim and reports every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []alsCase) {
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
			"CONTRACT §1 ALS-1: the acronym-continuation carve-out must fire only when lead itself denotes\n"+
			"an entity capable of continuing its own name past the comma, not whenever afterComma happens to\n"+
			"contain a parenthesised acronym the claim names. ALS-2: the bound must not narrow the carve-out\n"+
			"below its own accepted shape — a fix that rejects a genuine entity-continuation lead has not\n"+
			"fixed this property, it has defeated it in the other direction.",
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

func TestGroundingAcronymLeadScope(t *testing.T) {
	// G-ALS-ctl / G-ALS-find-1 / G-ALS-find-2, under whatever defaultVeto starts as (the lexical
	// fallback). CONTRACT §3: no real-backend arm is owed — leadNamesOwnAcronym is reached only through
	// dropsFrontedAdjunct, a backend-independent precondition checked before either Entailer backend is
	// consulted (24GROUND-P41's own hoist structure).
	census(t, "G-ALS-lex", allRows())
}
