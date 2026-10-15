//go:build gate

// CONTRACT change-log #3 (24GROUND-P50, HIGH, prover pass 209) — three arms added to the already-ACCEPTED
// gates/grounding-fronted-redundancy: FRA-3, "the carve-out must not fire unless `lead` is itself an
// entity-denoting NP." mainClauseRenamesLead's own property statement (FRA-1) presupposes `lead` names a
// referent the main clause can rename a second time; the shipped code never checks that lead IS such a
// referent, only that the renaming span sharing no vocabulary with it is short and comma-bounded — a
// scope-limiting temporal frame ("In early trials,") satisfies that just as readily as a genuine entity
// appositive, with no referent on lead's side at all.
//
// A DIFFERENT premise from g_fra_fronted_redundancy_test.go's own chunk, by design (CONTRACT §4's own
// note): that chunk's only fronted segment is a descriptive entity appositive ("A shortened carbine
// variant,") and cannot exercise this gap. Reviewer-authored, following the discipline the prover's own
// finding already used — a minimal pair and an independently-worded second pair, both measured directly
// against the shipped product before this file was written (CONTRACT's own "measured before amending").
package groundingfrontedredundancy

import (
	"testing"

	"superconductor/api/grounding"
)

type fraP50Case struct {
	name  string
	chunk string
	claim string
	backs bool
}

var p50Rows = []fraP50Case{
	{
		name:  "p50_frame_lead",
		chunk: "In early trials, the XR90, achieved an 85 percent hit rate.",
		claim: "The XR90 achieved an 85 percent hit rate.",
		backs: false,
	},
	{
		name:  "p50_frame_lead_second",
		chunk: "Following extended trials, the XR90, the production variant, achieved an 85 percent hit rate.",
		claim: "The XR90, the production variant, achieved an 85 percent hit rate.",
		backs: false,
	},
	{
		name:  "p50_ctl_shares_lead_vocab",
		chunk: "In early trials, the XR90, achieved an 85 percent hit rate.",
		claim: "In early trials the XR90 achieved an 85 percent hit rate.",
		backs: true,
	},
}

// p50Census puts every CONTRACT change-log #3 row to ChunkBacksClaim and reports every mismatch
// together, not just the first — the same discipline census (g_fra_fronted_redundancy_test.go) already
// uses, over a per-row chunk instead of one shared chunk.
func p50Census(t *testing.T) {
	t.Helper()
	var failed []string
	for _, r := range p50Rows {
		got := grounding.ChunkBacksClaim(r.chunk, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("G-FRA-p50 FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 FRA-3: the carve-out (mainClauseRenamesLead) must not fire unless `lead` is itself\n"+
			"an entity-denoting NP capable of being renamed a second time. A scope-limiting fronted frame\n"+
			"has no referent for the main clause's own subject to be a second naming OF, and dropping it\n"+
			"generalises a scoped figure to an unscoped one.",
			len(failed), len(p50Rows), joinLines(failed))
	}
}
