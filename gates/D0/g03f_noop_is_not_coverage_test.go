//go:build gate

// Gate G0.3f — A MUTANT THAT MUTATES NOTHING IS NOT COVERAGE, ON EVERY ROUTE.
//
// OPEN-FINDINGS 24MUT-P9. Reviewer-authored at the pass-51 review.
//
// `mutant_applies`' header, rewritten on 2026-07-30, declares:
//
//	ALL THREE ARE NOW DISQUALIFYING … NO-OP (3) … A DISQUALIFICATION FROM COVERAGE as of 2026-07-30
//
// and calls the exemption it removed *"the last carve-out for a mutant that mutates nothing and reports
// success — docs/04 #3 — sitting inside the mechanism built to catch it."*
//
// THE CARVE-OUT IS STILL THERE. The change landed in the producer and in two of its three consumers.
// `verify_coverage`'s per-GATE route disqualifies only rc 1; rc 3 (NO-OP) passes straight through, and the
// comment one line above it still reads *"3 (NO-OP) still counts"* — now the opposite of what the producer
// says. MEASURED, two-arm control on a synthetic 1 gate : 1 mutant unit identical but for the mutant's exit
// mode: ROT (exit 1) -> `MISSING mutants for: …`; NO-OP (exit 0, tree unchanged) -> `all gates in … have a
// recorded mutant that still applies`, printed IN THE SAME RUN as the disqualification notice.
//
// WHY THIS ROUTE AND NOT THE OTHER. The per-GATE route is not a corner: it takes every gate file whose name
// carries no id (bare `g` — 21 of 33 gate directories by the runner's own measurement, gates/L2.3 twelve
// files, gates/guard-output five) AND every gate whose id-prefixed evidence fails, because `id_evidence`
// returning false falls THROUGH to here rather than to MISSING. So the strict rc-0 rule added to
// `id_evidence` on the same day is bypassable one line later. That is the gap this gate stands in.
//
// WHY IT HAD NO OBSERVER TO INHERIT. G0.3b's own synthetic mutant USED to be `#!/bin/sh` + `exit 0` — the
// per-GATE route was previously DEFINED by this behaviour, so there is no existing arm that exercises the
// no-op direction. G0.3b now mutates a tracked fixture, which is what made the producer change possible;
// this is the consumer half of the same lesson.
//
// WHAT THIS GATE DOES NOT ASSERT, deliberately: the exit code. `--verify-coverage` runs the rot sweep
// first, and the sweep already fails on a no-op — so rc is 1 today and would be 1 after the fix, and an
// assertion on rc would be green over the defect. The observation is the VERDICT LINE: a run must not
// print `MISSING` and `have a recorded mutant that still applies` about the same unit, and for a gate whose
// only evidence is a no-op the surviving line must be MISSING. Two adjacent lines of one run contradicting
// each other is the exact shape id_evidence was rewritten to remove; this is that shape one route over.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A NO-OP by construction: exits 0, touches nothing. This is `docs/04` #3 wearing a mutant's name, and it
// is not a straw man — F-r16-4 measured one behaviour-preserving rename turning three of ten gates/STORE
// mutants into two rots and ONE NO-OP, and a guard-reverting mutant becomes a no-op exactly when the guard
// it reverts has already been reverted in production.
const g03fNoOp = "#!/bin/sh\nset -eu\nexit 0\n"

func TestG03f_ANoOpIsNotCoverageOnThePerGateRoute(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	defer g03RepairFixtures(t, root)

	// A gate file whose name carries NO id: `g_synthetic_test.go` -> `sed 's/_.*//'` -> `g`. That is the
	// discriminator the runner itself uses to send a directory down the per-GATE route.
	unitDir, rel := g03WriteUnit(t, root, "g03f", "g_synthetic_test.go", "TestG03fPerGateRouteGate")
	g03WriteMutant(t, unitDir, "g-noop", g03fNoOp, "TestG03fPerGateRouteGate")

	out, _ := runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)

	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3f FAILED: the per-GATE route reported the unit COVERED off a mutant that exits 0 "+
			"and changes nothing.\n"+
			"`mutant_applies` classified it NO-OP and says so in this very output; the coverage route "+
			"then counted it anyway, because it drops only rc 1. A mutant that mutates nothing certifies "+
			"nothing — docs/04 #3, inside the mechanism built to catch it, and one line after the rule "+
			"that was written to close it.\n\n%s", out)
	}
	if !strings.Contains(out, "MISSING") || !strings.Contains(out, "TestG03fPerGateRouteGate") {
		t.Errorf("G0.3f FAILED: verify-coverage did not report TestG03fPerGateRouteGate MISSING although "+
			"its only recorded evidence is a no-op.\n"+
			"MISSING is the set this project's standing instruction says to diff between rounds; a "+
			"disqualification that never reaches that set is a disqualification nobody reads.\n\n%s", out)
	}
}

// The other direction, or this is a runner that flags everything — the same uselessness G0.2a and G0.3a
// guard against. Same route, same unit shape, same gate name: the ONLY difference is that the mutant
// really mutates.
func TestG03f2_AnApplyingMutantIsStillCoverageOnThePerGateRoute(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	defer g03RepairFixtures(t, root)

	unitDir, rel := g03WriteUnit(t, root, "g03f2", "g_synthetic_test.go", "TestG03f2PerGateRouteGate")
	g03WriteMutant(t, unitDir, "g-applies", g03ApplyingMutant("G03F2"), "TestG03f2PerGateRouteGate")

	out, err := runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)
	if err != nil {
		t.Fatalf("G0.3f2 FAILED: verify-coverage did not pass over a gate whose recorded mutant really "+
			"applies. A disqualification rule that also disqualifies the honest case has not narrowed "+
			"anything — it has stopped the check meaning anything.\n\n%s", out)
	}
	if strings.Contains(out, "MISSING") {
		t.Errorf("G0.3f2 FAILED: verify-coverage reported MISSING for a gate certified by an applying "+
			"mutant.\n\n%s", out)
	}
	if !strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3f2 FAILED: verify-coverage printed no covered verdict for a covered unit.\n\n%s", out)
	}
	// And the fixture is back, because the applying mutant really did mutate a tracked file.
	b, readErr := os.ReadFile(filepath.Join(root, g03ApplyTgt))
	if readErr != nil || !strings.Contains(string(b), "UNMUTATED") {
		t.Errorf("G0.3f2 FAILED: %s was left mutated after the sweep (err=%v) — the mutation was real "+
			"and the restore was not.", g03ApplyTgt, readErr)
	}
}
