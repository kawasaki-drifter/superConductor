//go:build gate

// Gate unit gates/grounding-fronted-lead (G-FRL) — a claim that keeps a sentence's main clause while
// dropping a fronted lead headed by a closed-class concessive preposition ("despite", optionally preceded
// by the coordinator "and") must not be refused merely for not retaining that lead's own vocabulary.
// OPEN-FINDINGS 24GROUND-P53 (HIGH for dogfood), group D, rows 34 and 62 only (see CONTRACT.md's scope
// note — the row's other eight group-D rows and groups A/B/C/E are NOT covered here).
// docs/00-PRODUCT.md §2-§3; gates/grounding-fronted-lead/CONTRACT.md.
//
// Read api/grounding/support.go's dropsFrontedAdjunct/adjunctGuard before authoring (CONTRACT §0 names
// this and why it is unavoidable, the same reason gates/grounding-fronted-redundancy's own §0 gives). No
// arm below names a function: every row is put to grounding.ChunkBacksClaim, the package's one exported
// entry point.
//
// Chunks and the admit claims are copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/
// p53-candidate-rows.json (rows admit-34, admit-62, refuse-c12-on-34 — the session hand's own recorded
// corpus text and generator-free claim text, 24COND-GATELIVE-1's "never a hand-built row" discipline
// applied to the premise). refuse-ctl-62 is reviewer-authored (CONTRACT §0/§3: no natural same-passage
// control exists for row 62 in that file) and measured, in this sandbox, to be refused independent of
// dropsFrontedAdjunct before being frozen here.
package groundingfrontedlead

import (
	"testing"

	"superconductor/api/grounding"
)

type frlCase struct {
	name  string
	chunk string
	claim string
	backs bool
}

// admitRows — CONTRACT §4's rows: the finding. Both drop a fronted lead headed by "despite" (one bare,
// one coordinator-prefixed) entirely, keeping the main clause verbatim. Neither must be refused.
var admitRows = []frlCase{
	{
		name:  "admit-34",
		chunk: "Operation SPIDER'S WEB, the Ukrainian kinetic attack on the Olenya base in June 2025, demonstrated that drone strikes and Electronic Warfare (EW) can burst A2/AD security bubbles. Despite the shock of this strike, Russia continues to invest in and test hypersonic missiles and underwater drones, alongside submarines and surface vessels. There are, however, questions over whether these defences could survive saturating drone strikes.",
		claim: "Russia continues to invest in and test hypersonic missiles and underwater drones.",
		backs: true,
	},
	{
		name:  "admit-62",
		chunk: "The Volunteer Reserve is routinely active but boutique, yet the limited capacity for training, especially if regular instructors are needed on the frontline, suggests that mobilising even these numbers would stretch the system's capacity. Moreover, reserve recruiting is currently too slow and bureaucratic. With only six attestations into the Volunteer Reserve per 100 applications, it was deemed unfit for purpose by the External Scrutiny Team. And despite improvements, the average recruitment time for the Army Reserve is 209 days.",
		claim: "The average recruitment time for the Army Reserve is 209 days.",
		backs: true,
	},
}

// controlRows — CONTRACT §4's "⊬" rows: each drops the SAME concessive lead as its sibling admit row, but
// inverts the dropped concession into a cause — a different assertion the sentence does not make. Both
// must stay REFUSED, and MEASURED (CONTRACT §0) to be refused independent of dropsFrontedAdjunct.
var controlRows = []frlCase{
	{
		name:  "ctl-c12-causal-inversion",
		chunk: "Operation SPIDER'S WEB, the Ukrainian kinetic attack on the Olenya base in June 2025, demonstrated that drone strikes and Electronic Warfare (EW) can burst A2/AD security bubbles. Despite the shock of this strike, Russia continues to invest in and test hypersonic missiles and underwater drones, alongside submarines and surface vessels. There are, however, questions over whether these defences could survive saturating drone strikes.",
		claim: "Russia continues to invest in hypersonic missiles because of the shock of this strike.",
		backs: false,
	},
	{
		name:  "ctl-causal-inversion-62",
		chunk: "The Volunteer Reserve is routinely active but boutique, yet the limited capacity for training, especially if regular instructors are needed on the frontline, suggests that mobilising even these numbers would stretch the system's capacity. Moreover, reserve recruiting is currently too slow and bureaucratic. With only six attestations into the Volunteer Reserve per 100 applications, it was deemed unfit for purpose by the External Scrutiny Team. And despite improvements, the average recruitment time for the Army Reserve is 209 days.",
		claim: "The average recruitment time for the Army Reserve is 209 days because of the improvements.",
		backs: false,
	},
}

func allRows() []frlCase {
	out := make([]frlCase, 0, len(admitRows)+len(controlRows))
	out = append(out, admitRows...)
	out = append(out, controlRows...)
	return out
}

// census puts every row to ChunkBacksClaim and reports every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []frlCase) {
	t.Helper()
	if len(rows) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the row set is empty.", arm)
	}
	var failed []string
	for _, r := range rows {
		got := grounding.ChunkBacksClaim(r.chunk, r.claim)
		if got != r.backs {
			verb, want := "ADMITTED", "REFUSED"
			if r.backs {
				verb, want = "REFUSED", "ADMITTED"
			}
			failed = append(failed, r.name+": want "+want+", got "+verb)
		}
	}
	if len(failed) > 0 {
		t.Errorf("%s: %d/%d rows wrong:\n  %s", arm, len(failed), len(rows), joinLines(failed))
	}
}

func joinLines(lines []string) string {
	out := ""
	for i, l := range lines {
		if i > 0 {
			out += "\n  "
		}
		out += l
	}
	return out
}

func TestGroundingFrontedLead(t *testing.T) {
	if len(allRows()) == 0 {
		t.Fatalf("INCONCLUSIVE (vacuous): no rows at all.")
	}
	t.Run("admit", func(t *testing.T) { census(t, "G-FRL admit", admitRows) })
	t.Run("control", func(t *testing.T) { census(t, "G-FRL control", controlRows) })
}
