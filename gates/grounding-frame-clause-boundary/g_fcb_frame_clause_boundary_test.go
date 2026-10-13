//go:build gate

// Gate unit gates/grounding-frame-clause-boundary (G-FCB) — a frame operator present in one comma-bounded
// sub-clause of a sentence must not be required of a claim that states only a different sub-clause's
// fact. OPEN-FINDINGS 24GROUND-P48 (HIGH), the frame-guard clause-boundary half of mechanism (c) only
// (see CONTRACT.md's scope note — mechanism (a) is gates/grounding-fronted-redundancy (G-FRA, ACCEPTED);
// mechanism (b) is gates/grounding-coordinated-disjunct (G-CLD); typographic folding is NOT covered
// here); gates/grounding-frame-clause-boundary/CONTRACT.md.
//
// Read api/grounding/support.go's frameGuard/frameOperatorsIn/splitClauseUnits before authoring
// (CONTRACT §0 names this and why it is unavoidable, the same reason every sibling unit in this arc
// gives). No arm below names a function: every row is put to grounding.ChunkBacksClaim, the package's
// one exported entry point. CONTRACT §3: this unit needs no real-backend arm — frameGuard/adjunctGuard
// are backend-independent preconditions, confirmed by direct re-measurement under both backends before
// authoring.
//
// The premise chunk is copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json rows
// 12/13's own shared premise_chunks[0] (24COND-GATELIVE-1's "never a hand-built row" discipline). The
// admit row's claim and the regression control are copied VERBATIM from the same file's rows 12 and 13.
// The remaining controls are reviewer-authored against the same verbatim premise, the same discipline
// every sibling unit's own controls already use.
//
// Amendment (FCB-3, 24GROUND-P56, 2026-10-13): fresh minimal pairs against OPEN-FINDINGS 24GROUND-P56 —
// a TRAILING CONDITION-class operator ("provided"), found and excluded during gates/grounding-frame-
// precision's own FPR-4 authoring. No accepted unit varies a trailing CONDITION operator; CONTRACT §0
// amendment section names why this is CONTRACT.md's own unit and not a sibling's.
package groundingframeclauseboundary

import (
	"testing"

	"superconductor/api/grounding"
)

type fcbCase struct {
	name    string
	premise string // empty means "chunk", the shared Project Grayburn premise
	claim   string
	backs   bool
}

// chunk — CONTRACT §4's premise, verbatim from p43-candidate-rows.json rows 12/13's shared premise_chunks[0].
const chunk = "## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject Grayburn is the replacement project for the SA80, expected to be delivered in 2026. The current Out of Service Date (OSD) for the SA80 rifle is 2030. [275] The new weapon system will consist of a rifle using a common lower receiver group and a variable upper receiver group based on role, likely of a conventional layout rather than a bullpup, with up to four variants. [276]"

// trailingConditionChunk — CONTRACT §4 amendment (FCB-3)'s premise: a trailing CONDITION clause with NO
// token overlap with the main clause it conditions, fresh, minimal, reviewer-authored (24GROUND-P56).
const trailingConditionChunk = "The device will restart automatically, provided the fault clears within 30 seconds."

// leadingConditionChunk — the SAME condition, fronted. frameClauseSplit puts it in `lead`, so it is
// already required unconditionally (FCB-1's own carve-out never applies to `lead`) — a regression control
// confirming this amendment does not touch the leading-condition path, which was never broken.
const leadingConditionChunk = "Provided the fault clears within 30 seconds, the device will restart automatically."

// rows — CONTRACT §4's arms: one admit row (the finding) and four control rows. ctl_overclaim_isolated
// (CONTRACT change-log #2, added at acceptance) is NOT redundant with ctl_overclaim: the latter is
// independently refused by condition (1) COVERAGE alone (its claim's "will" has no match anywhere in the
// chunk), so it cannot certify the owed widening mutant (CONTRACT §6 item 2) — measured directly, not
// assumed. ctl_overclaim_isolated keeps every claim token present in the chunk (coverage passes, order
// passes via admitsBlockRelocation) so only the clause-boundary scoping this unit is about stands between
// it and a wrong admission.
var rows = []fcbCase{
	{"first_fact", "", "Project Grayburn is the replacement project for SA80.", true},
	{"ctl_second_fact", "", "Project Grayburn is expected to be delivered in 2026.", true},
	{"ctl_overclaim", "", "Project Grayburn will be delivered in 2026.", false},
	{"ctl_overclaim_isolated", "", "Project Grayburn is delivered in 2026.", false},
	{"ctl_unrelated", "", "The current Out of Service Date for the SA80 rifle is 2030.", true},
	// Amendment (FCB-3, 24GROUND-P56): the finding — a trailing CONDITION operator with no lexical
	// overlap between its own clause and the claim still conditions the WHOLE preceding clause and must
	// not be dropped, unlike the ATTRIBUTION/EVIDENTIALITY-class trailing hedge `first_fact` tests above.
	{"trailing_condition", trailingConditionChunk, "The device will restart automatically.", false},
	// Regression control: the SAME condition, fronted — must stay refused exactly as it already is
	// (FCB-1's own `lead` requirement, untouched by this amendment).
	{"ctl_leading_condition", leadingConditionChunk, "The device will restart automatically.", false},
}

func TestGroundingFrameClauseBoundary(t *testing.T) {
	var failed []string
	for _, r := range rows {
		premise := r.premise
		if premise == "" {
			premise = chunk
		}
		got := grounding.ChunkBacksClaim(premise, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		out := failed[0]
		for _, s := range failed[1:] {
			out += "\n  " + s
		}
		t.Fatalf("FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 FCB-1: a frame operator present in one comma-bounded sub-clause of a sentence\n"+
			"must not be required of a claim that states only a different sub-clause's fact. FCB-3: a\n"+
			"TRAILING CONDITION-class operator conditions the WHOLE preceding clause regardless of token\n"+
			"overlap, unlike an ATTRIBUTION/EVIDENTIALITY-class trailing hedge, and must not be dropped.",
			len(failed), len(rows), out)
	}
}
