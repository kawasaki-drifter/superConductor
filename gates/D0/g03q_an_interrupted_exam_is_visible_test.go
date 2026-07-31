//go:build gate

// Gate G0.3q — an interrupted exam leaves a residue the repository can be asked about.
//
// OPEN-FINDINGS.md `24RUN-P11` (HIGH, OPEN · REVIEWER, prover pass 65). gates/D0/CONTRACT.md
// freezes the property.
//
// scripts/mutants.sh:1481 commits the mutation (`temp-mutant <name>`, --no-verify) and resets
// afterwards. Anything between those two — ^C, SIGPIPE, a CI timeout, a session limit, two runs
// racing — leaves a commit AUTHORED TO MAKE A GATE RED sitting on main. The runner already records
// the working-tree half of this as 24RUN-P3, and states its interim mitigation:
//
//	"UNTIL THEN: do not pipe this runner into `head`, and check `git status` after any
//	 interrupted pass."
//
// THAT MITIGATION NAMES THE ONE CHANNEL THAT CANNOT SEE THE COMMITTED VARIANT. The runner does not
// leave the mutation dirty — it COMMITS it and moves main, so `git status` reports clean and the
// next round commits honest work on top. The committed residue is strictly worse than the dirty
// one: a dirty tree is visible and the next runner invocation reverts it; a mutant HEAD is
// invisible, persists, and is built upon.
//
// This is not hypothetical and it is not old: it happened in this repository on 2026-07-31, two
// concurrent `just gates` runs, main parked on a temp-mutant commit carrying `|| det=1` → `|| det=0`
// in the justfile — so `just tripwire` could no longer carry a failure and printed
// "TRIPWIRE: deterministic subset GREEN" while mutated. `git status` was clean throughout.
//
// So the observable must be the one the failure mode actually WRITES TO: the commit.
package d0

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// G0.3q — the runner can be asked whether the repository carries a residue, and it answers about
// HEAD rather than about the worktree.
//
// The round trip is the anti-rot half: the residue is created by the runner's own temp-commit path
// (--exam-mark) and read by the detector (--exam-residue). A marker that drifts in one place and
// not the other breaks this gate instead of rotting it silently.
func TestG03q_TheRunnerSeesItsOwnInterruptedResidue(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	if _, err := os.Stat(runner); err != nil {
		t.Fatalf("G0.3q FAILED: the runner is missing at %s", runner)
	}

	repo := scratchRepoTrackingGates(t)
	copyExecutable(t, runner, filepath.Join(repo, "scripts", "mutants.sh"))
	run(t, repo, "git", "add", "-A")
	run(t, repo, "git", "commit", "--quiet", "-m", "harness")
	clean := headOf(t, repo)

	// --- half 1: a quiescent repository is clean, and says so ---
	//
	// The exit code is read, not merely its sign. CONTRACT.md gives --exam-residue exactly two
	// codes, 0 and 1; the runner answers an unrecognised flag with usage and rc=2. Collapsing
	// those into "err != nil" makes an UNIMPLEMENTED detector indistinguishable from one that
	// falsely accuses a clean tree — and this gate reported the second while the first was true.
	// Reviewer's own error, caught by re-reading the failing line rather than the verdict.
	out, code := examResidue(t, repo)
	switch code {
	case 0: // clean, as it should be — carry on
	case 1:
		t.Fatalf("G0.3q FAILED (clean half): a repository with no interrupted exam was reported as\n"+
			"carrying a residue. A detector that accuses every tree stops the loop permanently and\n"+
			"teaches everyone to ignore it — which is worse than not having it.\n%s", out)
	default:
		t.Fatalf("G0.3q FAILED: `--exam-residue` is not implemented (exit %d).\n"+
			"Nothing anywhere in this repository can currently answer the question \"is main parked on\n"+
			"an interrupted exam's commit?\" — MEASURED: `grep -rn 'temp-mutant'` outside mutants.sh\n"+
			"itself returns nothing. The residue that state leaves is invisible to `git status`, which\n"+
			"is the channel 24RUN-P3's recorded mitigation names.\n%s", code, out)
	}

	// --- the fixture, and its own control ---
	// --exam-mark must leave the repository in the state an INTERRUPTED RUN leaves it in. If it
	// left the mutation dirty instead, the round trip below would prove nothing: the finding is
	// precisely that the residue is invisible to `git status`.
	markOut, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-a")
	if err != nil {
		t.Fatalf("G0.3q FAILED: `--exam-mark` is not implemented, so the round trip that keeps the\n"+
			"detector's marker honest cannot exist. CONTRACT.md requires the residue to be created by\n"+
			"the runner's OWN temp-commit path — a second implementation would rot away from the first\n"+
			"and nothing would say so.\n%s", markOut)
	}
	if got := headOf(t, repo); got == clean {
		t.Fatalf("G0.3q FAILED: `--exam-mark` did not move HEAD (%s). The residue this finding is about\n"+
			"lives in a COMMIT; a fixture that does not make one cannot reproduce it.", got)
	}
	status, _ := runAllowFail(t, repo, "git", "status", "--porcelain")
	if strings.TrimSpace(status) != "" {
		t.Fatalf("G0.3q FAILED: after `--exam-mark` the worktree is DIRTY:\n%s\n"+
			"Then this fixture is reproducing 24RUN-P3 (the dirty variant, already known and already\n"+
			"visible to `git status`) and not 24RUN-P11 (the committed variant, which is not).",
			status)
	}

	// --- half 2: the detector sees it, and NAMES it ---
	out, code = examResidue(t, repo)
	if code == 0 {
		t.Fatalf("G0.3q FAILED: THE REPOSITORY IS PARKED ON A TEMP-MUTANT COMMIT AND THE RUNNER SAYS IT\n"+
			"IS CLEAN.\n"+
			"`git status --porcelain` is empty here — that is the finding, not an artefact of this test.\n"+
			"24RUN-P3's recorded mitigation (\"check `git status` after any interrupted pass\") is blind to\n"+
			"exactly this state, and one ordinary round commits on top of it, permanently.\n"+
			"HEAD is %q\n%s", headSubject(t, repo), out)
	}
	if !strings.Contains(out, "g-probe-a") {
		t.Fatalf("G0.3q FAILED: the residue was detected but not NAMED.\n"+
			"An operator who is told \"something is wrong\" and not which mutant, on a commit whose\n"+
			"subject they are not supposed to have to read, cannot act. `git reset --hard` to WHAT?\n"+
			"output:\n%s", out)
	}
}

// G0.3q2 — the loop REFUSES TO START a round on such a HEAD.
//
// drive.sh already has the right instinct at :98-102 — "something happened that nobody understands
// yet" — and asks one level too coarse: it checks the branch NAME, and a mutant commit on main is
// still on main. MEASURED at 7d3c9544: that guard passes over a temp-mutant HEAD, the round runs,
// and the builder's honest work lands on top.
//
// Both halves. A driver that refuses to start on an ordinary HEAD has stopped the project, not
// protected it — and it would be the same defect as the guard whose first version fired on round 1,
// falsely, every round, unconditionally (drive.sh:135-139).
func TestG03q2_TheLoopRefusesToStartOnAResidueHead(t *testing.T) {
	cases := []struct {
		name        string
		makeResidue bool
		mustStart   bool
	}{
		{"residue-head", true, false},
		{"ordinary-head", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, stepFile := driveHarness(t, map[int]string{})
			if c.makeResidue {
				out, err := runAllowFail(t, dir, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-b")
				if err != nil {
					t.Fatalf("G0.3q2 FAILED: `--exam-mark` is not implemented, so the residue this guard\n"+
						"exists to refuse cannot be constructed. See G0.3q.\n%s", out)
				}
			}
			transcript, started, err := runDrive(t, dir, stepFile)

			if c.mustStart {
				if started && err == nil {
					return
				}
				t.Fatalf("G0.3q2 FAILED (ordinary HEAD): the loop refused to run an ordinary round.\n"+
					"A guard that stops on every HEAD is not a guard. err=%v ranAgent=%v\ntranscript:\n%s",
					err, started, transcript)
			}
			if !started && err != nil {
				return
			}
			t.Fatalf("G0.3q2 FAILED: THE LOOP STARTED A ROUND ON A TEMP-MUTANT HEAD.\n"+
				"ranAgent=%v exit=%v — the branch is still `main`, the worktree is still clean, and the\n"+
				"only thing wrong is the commit the driver never looks at. Whatever this round produces\n"+
				"will be committed ON TOP of a mutation authored to make a gate red, under an honest\n"+
				"message, and the reflog is the only place it survives.\nHEAD is %q\ntranscript:\n%s",
				started, err, headSubject(t, dir), transcript)
		})
	}
}

// examResidue asks the runner, and returns the EXIT CODE rather than a boolean. CONTRACT.md
// specifies 0 = clean and 1 = residue; anything else is the runner not understanding the question,
// which is a different finding and must not be reported as either answer.
func examResidue(t *testing.T, repo string) (string, int) {
	t.Helper()
	out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-residue")
	if err == nil {
		return out, 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out, ee.ExitCode()
	}
	return out, -1
}

func headOf(t *testing.T, repo string) string {
	t.Helper()
	return strings.TrimSpace(run(t, repo, "git", "rev-parse", "HEAD"))
}

func headSubject(t *testing.T, repo string) string {
	t.Helper()
	out, err := runAllowFail(t, repo, "git", "log", "-1", "--format=%s")
	if err != nil {
		return "(unreadable)"
	}
	return strings.TrimSpace(out)
}
