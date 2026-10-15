//go:build gate

// Gate unit gates/grounding-fronted-redundancy (G-FRA) — a claim that names the sentence's subject by a
// form the sentence itself also uses, independently of its fronted segment, must not be refused merely
// for dropping that fronted segment entirely. OPEN-FINDINGS 24GROUND-P48 (HIGH), mechanism (a) only (see
// CONTRACT.md's scope note — mechanisms (b)/(c) of that finding are NOT covered here);
// docs/00-PRODUCT.md §2-§3; gates/grounding-fronted-redundancy/CONTRACT.md.
//
// Read api/grounding/support.go's dropsFrontedAdjunct/adjunctGuard/sentenceBacksClaim's condition (5)
// before authoring (CONTRACT §0 names this and why it is unavoidable, the same reason
// gates/grounding-premise-construction's own §0 gives). No arm below names a function: every row is put
// to grounding.ChunkBacksClaim, the package's one exported entry point.
//
// The premise chunk is copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p43-candidate-rows.json — the
// SAME chunk gates/grounding-premise-construction's own "foot"/"ctl-isolated" rows use. The two admit
// claims are copied VERBATIM from ops/24GROUND-P41-LIVE-evidence/p41probe.json's own recorded generator
// output (24COND-GATELIVE-1's "never a hand-built row" discipline, applied here to claim text too).
//
// CONTRACT change-log #3 (24GROUND-P50, prover pass 209): three further arms, g_fra_p50_test.go, reviewer-
// authored against a reviewer-authored chunk (CONTRACT §4's own note on why — the finding's trigger needs
// a fronted segment that is a scope-limiting temporal frame, not this file's entity appositive).
package groundingfrontedredundancy

import (
	"testing"

	"superconductor/api/grounding"
)

type fraCase struct {
	name  string
	claim string
	backs bool
}

// chunk — CONTRACT §4's premise, identical to gates/grounding-premise-construction's foot/ctl-isolated.
const chunk = "| SA80 L85A2, L85A3, L22A2 | United Kingdom | Assault rifle (L85A2/A3) Carbine (L22A2) | 5.56×45mm NATO | Standard issue assault rifle, known as the SA80. Primarily fitted with either SUSAT, ACOG, Elcan SpecterOS 4X or Thermal Viper 2 sights. The Laser Light Module Mk3 and the L123 Underslung Grenade Launcher (UGL) can also be attached. [7][27] A shortened carbine variant, the L22A2, is used primarily by vehicle and helicopter crews for self-defence and by dog handlers. [28] As of February 2025, there was a total inventory of 125,276 SA80 A2 rifles and 40,144 SA80 A3 rifles across the MOD. [29] |"

// admitRows — CONTRACT §4's rows: the finding. Both claims state the SAME fact, by the generator's own
// two recorded phrasings, dropping the fronted "A shortened carbine variant," segment entirely but
// keeping the main clause's own renaming of the identical referent ("the L22A2"). Neither must be
// refused.
var admitRows = []fraCase{
	{
		name:  "bare",
		claim: "L22A2 is used primarily by vehicle and helicopter crews for self-defence and by dog handlers.",
		backs: true,
	},
	{
		name:  "the-bare",
		claim: "The L22A2 is used primarily by vehicle and helicopter crews for self-defence and by dog handlers.",
		backs: true,
	},
}

// controlRows — CONTRACT §4's "⊬" rows: each drops the SAME fronted segment as the admit rows, but each
// also changes what is asserted, or fails to establish a referent at all, a different way. All must stay
// REFUSED. (ctl_no_referent added at acceptance, CONTRACT change-log #2 — the mutant pass found
// ctl_relocated/ctl_dropped are refused by mechanisms entirely independent of dropsFrontedAdjunct
// (CONTRACT §0's own isolation measurement), so neither row can ever distinguish a correctly-bounded
// mainClauseRenamesLead from one that admits unconditionally; ctl_no_referent is the row that can.)
var controlRows = []fraCase{
	{
		name:  "ctl_relocated",
		claim: "L22A2 is used by vehicle and helicopter crews for self-defence and primarily by dog handlers.",
		backs: false,
	},
	{
		name:  "ctl_dropped",
		claim: "L22A2 is used primarily by dog handlers.",
		backs: false,
	},
	{
		name:  "ctl_no_referent",
		claim: "It is used primarily by vehicle and helicopter crews for self-defence and by dog handlers.",
		backs: false,
	},
}

func allRows() []fraCase {
	out := make([]fraCase, 0, len(admitRows)+len(controlRows))
	out = append(out, admitRows...)
	out = append(out, controlRows...)
	return out
}

// census puts every row to ChunkBacksClaim and reports every mismatch together, not just the first.
func census(t *testing.T, arm string, rows []fraCase) {
	t.Helper()
	if len(rows) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the row set is empty.", arm)
	}
	var failed []string
	for _, r := range rows {
		got := grounding.ChunkBacksClaim(chunk, r.claim)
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
			"CONTRACT §1 FRA-1: a claim that names the sentence's subject by a form the sentence itself\n"+
			"also uses, independently of its fronted segment, must not be refused merely for dropping that\n"+
			"fronted segment entirely. FRA-2: the control rows must keep failing — a fix that treats ANY\n"+
			"dropped fronted segment as harmless once the claim names the subject by any main-clause form,\n"+
			"rather than specifically because the main clause's own text already carries the referent\n"+
			"forward, has not fixed this property, it has defeated it.",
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

func TestGroundingFrontedRedundancy(t *testing.T) {
	// G-FRA-bare / G-FRA-the-bare / G-FRA-ctl-relocated / G-FRA-ctl-dropped, under whatever defaultVeto
	// starts as (the lexical fallback). CONTRACT §3: no real-backend arm is owed — dropsFrontedAdjunct is
	// reached only through adjunctGuard, a backend-independent precondition checked before either
	// Entailer backend is consulted (24GROUND-P41's own hoist structure).
	census(t, "G-FRA-lex", allRows())
	// G-FRA-p50-frame-lead / G-FRA-p50-frame-lead-second / G-FRA-p50-ctl-shares-lead-vocab (CONTRACT
	// change-log #3, g_fra_p50_test.go) — same one-test-name discipline this unit's own single .gate file
	// already uses; a signature drift in either census function fails this to compile, which is correct.
	p50Census(t)
}
