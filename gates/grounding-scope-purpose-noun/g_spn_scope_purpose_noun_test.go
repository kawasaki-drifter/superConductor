//go:build gate

// Gate unit gates/grounding-scope-purpose-noun (G-SPN) — a claim that drops a "for X" phrase where X is a
// closed-class purpose-denoting nominal ("self-defence", alongside gates/grounding-premise-construction's
// own already-carved-out "use") must not be refused merely for not retaining that phrase's own vocabulary
// — the phrase states WHAT FOR, not a condition the main clause's truth is restricted to.
// OPEN-FINDINGS 24GROUND-P53 (HIGH for dogfood), group C, rows 1, 13 and 15 only (see CONTRACT.md's scope
// note — the group's other eight rows, and groups A/B/D/E, are NOT covered here).
// docs/00-PRODUCT.md §2-§3; gates/grounding-scope-purpose-noun/CONTRACT.md.
//
// Read api/grounding/support.go's dropsScopeAdjunct/scopeAdjunctHeads/adjunctGuard, and
// gates/grounding-premise-construction/CONTRACT.md + gates/grounding-fronted-redundancy/CONTRACT.md
// (CONTRACT §0 names why both siblings matter — they gate the SAME premise, and this unit's own isolation
// measurement found a live regression risk against grounding-fronted-redundancy's ctl_dropped). No arm
// below names a function: every row is put to grounding.ChunkBacksClaim, the package's one exported entry
// point.
//
// The premise chunk is copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json row 0
// — the SAME full table-row text gates/grounding-premise-construction's "foot" and
// gates/grounding-fronted-redundancy's own "chunk" constant already use (CONTRACT §0 explains why the
// full premise, not a shortened stand-in, is required). The three admit claims are copied VERBATIM from
// ops/24GROUND-P41-LIVE-evidence/p53-candidate-rows.json (admit-01, admit-13, admit-15).
// ctl-exclusively-01 is reviewer-authored (CONTRACT §0/§3: no natural same-passage control exists for
// this passage in that file) and measured, in this sandbox, to be refused independent of
// dropsScopeAdjunct before being frozen here.
package groundingscopepurposenoun

import (
	"testing"

	"superconductor/api/grounding"
)

type spnCase struct {
	name  string
	chunk string
	claim string
	backs bool
}

// chunk — CONTRACT §3's premise, byte-identical to gates/grounding-premise-construction's "foot" and
// gates/grounding-fronted-redundancy's own "chunk" constant.
const chunk = "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2) | 5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted with either SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light Module Mk3 and the L123 Underslung Grenade Launcher (UGL) can also be attached. [7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog handlers. [28] As of February 2025, there was a total inventory of 125,276 SA80 A2 rifles and 40,144 SA80 A3 rifles across the MOD. [29] |"

// admitRows — CONTRACT §4's rows: the finding. Each drops the purpose-reading "for self-defence" phrase
// entirely (admit-15 additionally keeps BOTH of the sentence's own "by" objects). Neither must be refused.
var admitRows = []spnCase{
	{
		name:  "admit-01",
		chunk: chunk,
		claim: "L22A2 is used by dog handlers.",
		backs: true,
	},
	{
		name:  "admit-13",
		chunk: chunk,
		claim: "The L22A2 is used by dog handlers.",
		backs: true,
	},
	{
		name:  "admit-15",
		chunk: chunk,
		claim: "A shortened carbine variant, the L22A2, is used primarily by vehicle and helicopter crews and dog handlers.",
		backs: true,
	},
}

// controlRows — CONTRACT §4's "⊬" row: keeps the SAME drop (no "for self-defence") but overclaims
// exclusivity, a different assertion the sentence does not make. Must stay REFUSED, and MEASURED
// (CONTRACT §0) to be refused independent of dropsScopeAdjunct.
//
// The SECOND, more important control — gates/grounding-fronted-redundancy's own accepted ctl_dropped row
// — is deliberately NOT duplicated here: it belongs to that unit's fixture, not this one's, and
// CONTRACT.md §6 requires it be re-run from ITS OWN test file, unmutated, at this unit's acceptance. A
// copy pasted into this file would drift from the original the next time either unit's premise changes.
var controlRows = []spnCase{
	{
		name:  "ctl-exclusively",
		chunk: chunk,
		claim: "The L22A2 is used exclusively by dog handlers.",
		backs: false,
	},
}

func allRows() []spnCase {
	out := make([]spnCase, 0, len(admitRows)+len(controlRows))
	out = append(out, admitRows...)
	out = append(out, controlRows...)
	return out
}

// census puts every row to ChunkBacksClaim and reports every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []spnCase) {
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

func TestGroundingScopePurposeNoun(t *testing.T) {
	if len(allRows()) == 0 {
		t.Fatalf("INCONCLUSIVE (vacuous): no rows at all.")
	}
	t.Run("admit", func(t *testing.T) { census(t, "G-SPN admit", admitRows) })
	t.Run("control", func(t *testing.T) { census(t, "G-SPN control", controlRows) })
}
