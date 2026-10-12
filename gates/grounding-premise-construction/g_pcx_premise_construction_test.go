//go:build gate

// Gate unit gates/grounding-premise-construction (G-PCX) — a claim that asserts nothing the cited sentence
// does not also assert must not be refused by a gap in dropsFrontedAdjunct (a full designation immediately
// followed by its own parenthetical acronym), dropsScopeAdjunct (a fronted "for X" stating the sole use of
// the subject rather than merely elaborating it), or admitsBlockRelocation (an appositive clause-order
// flip), on premise text shaped the way the real ingester actually produces it. OPEN-FINDINGS 24GROUND-P45
// (HIGH); docs/00-PRODUCT.md §2-§3; gates/grounding-premise-construction/CONTRACT.md.
//
// CORRECTED under D-32 (ops/conductor/DECISIONS-LOG.md, 2026-10-12): this unit originally named ONE
// mechanism (splitSentences gluing markdown/footnote material onto a sentence, misread by
// frameGuard/adjunctGuard) for all three rows. The builder measured that false for every row
// (REPORT-24GROUND-P45-builder.md) — splitLines already isolates the glued material before
// frameGuard/adjunctGuard ever run. CONTRACT.md §0 has the full correction; this comment states only the
// conclusion.
//
// Read api/grounding/support.go's splitLines/frameGuard/adjunctGuard/dropsFrontedAdjunct/
// dropsScopeAdjunct/sentenceBacksClaim's condition (3)/admitsBlockRelocation before authoring (CONTRACT §0
// names this and why it is unavoidable for this finding specifically, the same reason
// gates/grounding-frame-precision's own §0 gives). No arm below names a function: every row is put to
// grounding.ChunkBacksClaim, the package's one exported entry point.
//
// Every premise chunk is copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json (rows
// 0, 4, 13, 14 of that file) — the ingester's actual real output for real documents, never a hand-built
// approximation of the shape (24COND-GATELIVE-1's discipline, applied here to a premise chunk).
package groundingpremiseconstruction

import (
	"testing"

	"superconductor/api/grounding"
)

type pcxCase struct {
	name  string
	chunk string
	claim string
	backs bool
}

// admitRows — CONTRACT §4's rows: the finding. Each claim asserts a strict subset of what its cited
// sentence asserts; none of them must be refused. "head" is dropsFrontedAdjunct's full-designation/
// acronym gap, "headop" is dropsScopeAdjunct's fronted essential-restriction gap, "foot" is
// admitsBlockRelocation's appositive-order-flip gap (CONTRACT §0) — three distinct mechanisms, not one.
var admitRows = []pcxCase{
	{
		name:  "head",
		chunk: "## Vision systems\n\n- Sight Unit Small Arms, Trilux (SUSAT) or SpecterOS Lightweight Day Sights (LDS) - for use with the SA80. [5]\n- Advanced Combat Optical Gunsight (ACOG) - to be used with the L129A1 Sharpshooter. [6]\n- ARILLS (Assault Rifle In-Line Low Light Sight) - new infrared / thermal imaging sight for the SA80 A3.\n- Laser Light Module (LLM Mk3 ) - used for aiming and illumination with the SA80 A3. [7]\n- Jim Compact Sight - new infared binoculars that can spot targets from more than 5 km away, have both thermal and lowlevel light capabilities and can take HD pictures and video recordings. It also has a laser positioning system. [8]\n- Magnum Universal Night Sight (MUNS) - high-resolution clip-on night vision weapon sight for the L129A1 Sharpshooter. Detects and recognizes man-size targets in excess of 800 meters. [9]\n- FIST Thermal Sight (FTS) - thermal imaging scope designed to be mounted on rifles and light machine guns. Acquired as part of the MoD's Future Integrated Soldier Technology. [10]\n- Common Weapon Sight (CWS) - image-intensification night vision scope for weapons or handheld surveillance. [11]\n- Head mounted Night Vision System (HNVS), based on the American AN/PVS-14. [12]\n- Schmidt &amp; Bender 5-25x56 PM II - 25x magnification day scope for the L115A3 Sniper Rifle. [13][14]\n- Sniper Thermal Imaging Capability (STIC) - thermal imagining sight that is mounted on the L115A3 and AX50. [15]\n- The command launch unit (CLU) of the Javelin anti-tank missile contains a sophisticated thermal imaging sensor that can double as a reconnaissance tool. [16]\n- SMASH X4 sighting system - anti-drone sight mounted on the SA80 A3 that automatically acquires a target from the sight's field-of-view, and then displays a box around the target in the shooter's reflex sight, only allowing the shooter to fire when the sight is aligned to hit the target. [17][18]",
		claim: "SUSAT is used with SA80.",
		backs: true,
	},
	{
		name:  "foot",
		chunk: "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2) | 5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted with either SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light Module Mk3 and the L123 Underslung Grenade Launcher (UGL) can also be attached. [7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog handlers. [28] As of February 2025, there was a total inventory of 125,276 SA80 A2 rifles and 40,144 SA80 A3 rifles across the MOD. [29] |",
		claim: "The L22A2 variant is used primarily by vehicle and helicopter crews for self-defence and by dog handlers.",
		backs: true,
	},
	{
		name:  "headop",
		chunk: "## Small-arms equipment\n\n## Future assault rifle, Project Grayburn\n\nProject Grayburn is the replacement project for the SA80, expected to be delivered in 2026. The current Out of Service Date (OSD) for the SA80 rifle is 2030. [275] The new weapon system will consist of a rifle using a common lower receiver group and a variable upper receiver group based on role, likely of a conventional layout rather than a bullpup, with up to four variants. [276]",
		claim: "Project Grayburn is expected to be delivered in 2026.",
		backs: true,
	},
}

// controlRows — CONTRACT §4's "⊬" row: the IDENTICAL table-row premise as "foot" above, but the claim
// itself reassigns the source's "primarily" to the wrong group — must stay REFUSED. Proves a fix for
// "foot" cannot be "treat any reordering of this chunk's tokens as a relocation"; admitsBlockRelocation
// must keep refusing a reorder that drops an argument and reassigns the predicate.
var controlRows = []pcxCase{
	{
		name:  "ctl_moved_primarily",
		chunk: "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2) | 5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted with either SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light Module Mk3 and the L123 Underslung Grenade Launcher (UGL) can also be attached. [7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog handlers. [28] As of February 2025, there was a total inventory of 125,276 SA80 A2 rifles and 40,144 SA80 A3 rifles across the MOD. [29] |",
		claim: "The L22A2 variant is used primarily by dog handlers.",
		backs: false,
	},
}

func allRows() []pcxCase {
	out := make([]pcxCase, 0, len(admitRows)+len(controlRows))
	out = append(out, admitRows...)
	out = append(out, controlRows...)
	return out
}

// census puts every row to ChunkBacksClaim and reports every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []pcxCase) {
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
			failed = append(failed, r.name+": got "+verb+", want "+want)
		}
	}
	if len(failed) > 0 {
		t.Fatalf("%s FAILED on %d/%d row(s):\n  %s\n\n"+
			"CONTRACT §1 PCX-1: a claim that asserts nothing the cited sentence does not also assert must\n"+
			"not be refused by dropsFrontedAdjunct's full-designation/acronym gap, dropsScopeAdjunct's fronted\n"+
			"essential-restriction gap, or admitsBlockRelocation's appositive-order-flip gap. PCX-2: the\n"+
			"control row must keep failing — a fix that widens a guard's discriminator unconditionally,\n"+
			"rather than drawing the same correct distinction its sibling units already certified for their\n"+
			"own trigger shapes, has not fixed this property, it has defeated it.",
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

func TestGroundingPremiseConstruction(t *testing.T) {
	// G-PCX-head / G-PCX-foot / G-PCX-headop / G-PCX-ctl, under whatever defaultVeto starts as (the
	// lexical fallback). CONTRACT §3: no real-backend arm is owed for head/headop — frameGuard/adjunctGuard
	// are backend-independent preconditions checked before either Entailer backend is consulted. foot is
	// different and UNMEASURED on the real backend (CONTRACT §3/§5 item 2) — admitsBlockRelocation is
	// reached only through the lexical backend's own sentenceBacksClaim.
	census(t, "G-PCX-lex", allRows())
}
