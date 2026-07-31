//go:build gate

// Gate G0.3g — A ROT REACHES THE `MISSING` LINE, EVEN IN A MULTI-MUTANT GATE.
//
// OPEN-FINDINGS 24RUN-P5, fix shape (3). Reviewer-authored at the pass-51 review.
//
// This is the reason a real rot went unseen for a whole round while the round reported `0 rot`.
//
// WHAT WAS MEASURED. At HEAD-of-round, `gates/D0`'s g03b mutant had rotted (a doc comment defeated its
// census). `--verify-coverage gates/D0` printed the ROT line from the sweep and then
//
//	all gates in gates/D0 have a recorded mutant that still applies
//
// IN THE SAME RUN — because `G0.3b` has two mutants naming the same gate and the other one still applied.
// So the rot never entered the `MISSING` set, and the `MISSING` set is the set this project's own standing
// instruction says to diff between rounds ("MEASURE THE COVERAGE DELTA, NEVER THE EXIT CODE"). A rot that
// cannot reach the line everyone reads is a rot nobody reads.
//
// THE QUESTION BOTH ROUTES ASK IS THE WRONG ONE. `id_evidence` returns COVERED on the FIRST id-matching
// `.sh` that applies; the per-GATE route `break`s on the first `.gate` whose `.sh` applies. Both ask
//
//	does SOME recorded mutant naming this gate still apply?
//
// and the honest question, given that two mutants on one gate exist precisely because they observe two
// DIFFERENT halves of its property, is
//
//	does EVERY recorded mutant naming this gate still apply?
//
// G0.3b is the case in point: half 1 asserts the word MISSING, half 2 asserts the hard stop, and one
// applying mutant certifies neither of the other's halves. `H-p4-5` already settled what happens to a
// rotted mutant — it is RE-AUTHORED, not deleted — and MISSING is the only line that ever asks for that.
//
// WHY NOT ASSERT THE EXIT CODE. `coverage_and_rot` runs the rot sweep first and rc is already 1 whenever
// anything rotted, before and after any fix. An assertion on rc would be green over this defect. The
// observation is the VERDICT LINE.
//
// BOTH ROUTES, because the defect is in the question and not in the route: arm 1 is the id route (where it
// was measured), arm 2 the per-GATE route (bare `g`, 21 of 33 gate directories). And the control arm — all
// mutants applying must still read covered — because a coverage check that reports MISSING no matter what
// is as useless as a rule that rejects everything (G0.2a, G0.3a, and this reviewer's own recorded error).
//
// ── ARM 1 RE-POINTED 2026-07-31, at the r19 acceptance. A FROZEN GATE CHANGED, AND THIS IS THE REASON. ──
//
// `24MUT-P10` (G0.3i, this reviewer's own gate) narrowed the id route out of the coverage decision on every
// unit that declares a gate. Arm 1's original fixture — an id-carrying gate FILE declaring one gate, two
// mutants, one rotted — is now judged by the per-GATE loop, which is arm 2's subject. So arm 1 had stopped
// observing the route its name claimed, and its recorded mutant `g03g-first-hit-returns-covered` (which
// restores `id_evidence`'s first-hit `return 0`) went VACUOUS. MEASURED at fcacfac2, not reasoned:
//
//	g03g-first-hit-returns-covered.sh: GREEN (gate TestG03g_ARotReachesMissingOnTheIdRoute STAYED GREEN
//	                                          under this mutant — the gate is VACUOUS)
//
// The builder predicted that in `TODO-r19` BEFORE writing the fix, measured it after, and handed it back
// under `H-r19-1` rather than touching `gates/`. It also recorded, under `H-r19-2`, that the one route where
// `id_evidence` STILL decides — a directory holding a single gate file that declares no gate at all, where
// there is no gate name for the per-GATE rule to ask about — has its ROT direction observed by NO gate. That
// is the same shape `24RUN-P5` cost a round on, one route over.
//
// One re-point closes both: the property arm 1 claimed no longer exists, the property nothing observes is
// the same property one route along, and the mutant script needs no edit — only this arm and the `.gate`
// beside it. The per-GATE rot denial that arm 1 used to duplicate is still observed by arm 2 and still
// certified by `g03g2-break-on-the-first-applying-mutant`. Recorded in REVIEW-r19-accept.md §2.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A ROTTED mutant, modelled the way rot actually arrives: the script's own guard finds the source is no
// longer the shape it anchored on and REFUSES. That is not a straw man — it is g03b's message verbatim
// from the run that reddened gates/D0 at HEAD, and it is the mode all six of 24STAGE-P5's rots took.
const g03gRotted = "#!/bin/sh\n" +
	"set -eu\n" +
	"echo 'g03g-rotted: the anchor no longer matches the source it targets — re-author this mutant.' >&2\n" +
	"exit 1\n"

// ARM 1 — THE ZERO-ENUMERABLE-GATES CARVE-OUT, the last route on which `id_evidence`'s answer decides
// coverage, and the one the re-point moved this arm onto (see the header, and `H-r19-2`).
//
// The shape is not an invention for this gate: `G0.3b`'s own synthetic unit is a directory holding exactly
// one `g*_test.go` whose contents are a one-line comment. `gate_count` is 1 and `gate_tests` yields nothing,
// so the per-GATE rule — *which gate does this mutant name* — cannot be put at all, and `verify_coverage`
// falls back on *does EVERY id-family mutant still apply*. `G0.3b` observes both ABSENCE directions of that
// branch (no mutant → MISSING; a mutant → covered). Neither of its halves has a rot in it.
//
// BOTH HALVES HERE, IN ORDER, because the fix for a false COVER must not ship as a false ACCUSATION — that
// is the r19 builder's own words for the `G0.3b` red this carve-out exists to prevent, and a gate that only
// demanded MISSING would be satisfied by a runner that flags everything.
func TestG03g_ARotReachesMissingWhereNoGateCanBeNamed(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	defer g03RepairFixtures(t, root)

	dir, err := os.MkdirTemp(root, "g03g")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	rel := filepath.Base(dir)

	// `g98_synthetic_test.go` -> id `g98`, so id_evidence globs mutants/g98* — and the file declares no
	// gate, which is what puts the verdict on the carve-out rather than on the per-GATE loop.
	if err := os.WriteFile(filepath.Join(dir, "g98_synthetic_test.go"),
		[]byte("// synthetic gate file for G0.3g — declares no gate\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "mutants"), 0o755); err != nil {
		t.Fatal(err)
	}

	// No `.gate` sibling, and that is the point rather than a shortcut: a file declaring no gate has no
	// name a `.gate` could carry. It is also why this route cannot be folded into the per-GATE rule.
	g03WriteMutant(t, dir, "g98-first", g03ApplyingMutant("G03GA"), "")
	g03WriteMutant(t, dir, "g98-second", g03ApplyingMutant("G03GB"), "")

	// HALF 1 — THE CONTROL. Two id-family mutants, both applying, nothing rotted: covered, and a hard 0.
	out, err := runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)
	if err != nil {
		t.Fatalf("G0.3g FAILED (control): verify-coverage refused a directory whose single gate file "+
			"declares no gate and whose TWO recorded id-family mutants BOTH apply. A coverage check that "+
			"reports MISSING no matter what has not been made strict, it has been made useless — and this "+
			"is the exact red the r19 fix hit on G0.3b, which is why the carve-out exists.\n\n%s", out)
	}
	if strings.Contains(out, "MISSING") {
		t.Fatalf("G0.3g FAILED (control): MISSING was reported although every recorded mutant "+
			"applies.\n\n%s", out)
	}

	// HALF 2 — ONE BYTE OF DIFFERENCE: the second mutant rots. Same directory, same first mutant, same
	// route. The rot must reach the MISSING line, which is the only line this project's standing
	// instruction ("MEASURE THE COVERAGE DELTA, NEVER THE EXIT CODE") ever asks anyone to read.
	g03WriteMutant(t, dir, "g98-second", g03gRotted, "")

	out, _ = runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)

	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3g FAILED: one of this unit's two recorded mutants has ROTTED and the run still "+
			"printed a covered verdict — the ROT line and the covered line, two adjacent lines of one "+
			"run contradicting each other, and the covered one is the false one.\n"+
			"A second mutant exists because it observes a DIFFERENT half of the property; an applying "+
			"sibling certifies its own half and nothing else.\n\n%s", out)
	}
	// NOT the bare word MISSING, and NOT the bare id: the ROT line names the rotted script, whose filename
	// contains `g98`, so either of those weaker assertions would pass off the sweep alone while the
	// coverage verdict stayed covered — which is precisely the defect. The whole emitted line, or nothing.
	if !strings.Contains(out, "MISSING mutants for: g98") {
		t.Errorf("G0.3g FAILED: the rot never reached the MISSING line on the zero-enumerable-gates "+
			"route, so it is absent from the one set this project's standing instruction says to diff "+
			"between rounds. That is how a real rot rode through a whole round under a report of "+
			"`0 rot`.\n\n%s", out)
	}
}

// ARM 2 — the per-GATE route (bare `g`), which asks the same wrong question by a different mechanism: it
// breaks out of the mutant loop on the first `.gate` whose `.sh` applies.
func TestG03g2_ARotReachesMissingOnThePerGateRoute(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	defer g03RepairFixtures(t, root)

	unitDir, rel := g03WriteUnit(t, root, "g03g2", "g_synthetic_test.go", "TestG03g2PerGateRouteGate")
	g03WriteMutant(t, unitDir, "g-applies", g03ApplyingMutant("G03G2"), "TestG03g2PerGateRouteGate")
	g03WriteMutant(t, unitDir, "g-rotted", g03gRotted, "TestG03g2PerGateRouteGate")

	out, _ := runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)

	if strings.Contains(out, g03CoveredLn) {
		t.Errorf("G0.3g2 FAILED: the per-GATE route reported COVERED with one of the gate's two recorded "+
			"mutants ROTTED. The loop stops at the first mutant that applies, so the second one can rot "+
			"silently forever — and gates/L2.3's twelve gate files and gates/guard-output's five all take "+
			"this route.\n\n%s", out)
	}
	if !strings.Contains(out, "MISSING") || !strings.Contains(out, "TestG03g2PerGateRouteGate") {
		t.Errorf("G0.3g2 FAILED: the rot never reached the MISSING line on the per-GATE route.\n\n%s", out)
	}
}

// THE CONTROL — the same units, the same routes, nothing rotted. A coverage check that reports MISSING no
// matter what has not been made strict; it has been made useless.
func TestG03g3_NoRotStillReadsCovered(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	defer g03RepairFixtures(t, root)

	for _, arm := range []struct{ prefix, gateFile, gateName, mut1, mut2 string }{
		{"g03g3id", "g91_synthetic_test.go", "TestG03g3IdRouteGate", "g91-applies-a", "g91-applies-b"},
		{"g03g3pg", "g_synthetic_test.go", "TestG03g3PerGateRouteGate", "g-applies-a", "g-applies-b"},
	} {
		unitDir, rel := g03WriteUnit(t, root, arm.prefix, arm.gateFile, arm.gateName)
		// Two mutants, both real. They must mutate DIFFERENT things or the second would find the first's
		// anchor already consumed — but each runs against a restored tree, so the same target is correct
		// and it is the restore between them that this also leans on.
		g03WriteMutant(t, unitDir, arm.mut1, g03ApplyingMutant("G03G3A"), arm.gateName)
		g03WriteMutant(t, unitDir, arm.mut2, g03ApplyingMutant("G03G3B"), arm.gateName)

		out, err := runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)
		if err != nil {
			t.Errorf("G0.3g3 FAILED (%s): verify-coverage did not pass over a gate whose TWO recorded "+
				"mutants both apply.\n\n%s", arm.prefix, out)
			continue
		}
		if strings.Contains(out, "MISSING") {
			t.Errorf("G0.3g3 FAILED (%s): verify-coverage reported MISSING although every recorded "+
				"mutant applies.\n\n%s", arm.prefix, out)
		}
		if !strings.Contains(out, g03CoveredLn) {
			t.Errorf("G0.3g3 FAILED (%s): no covered verdict was printed for a fully covered unit.\n\n%s",
				arm.prefix, out)
		}
	}
}
