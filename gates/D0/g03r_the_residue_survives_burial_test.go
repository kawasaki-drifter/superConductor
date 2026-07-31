//go:build gate

// Gate G0.3r — an interrupted exam's residue is still found after an honest commit has BURIED it.
//
// OPEN-FINDINGS.md `24RUN-P12` (HIGH, OPEN · REVIEWER, prover pass 66). gates/D0/CONTRACT.md freezes
// the property.
//
// THE GUARD'S PRECONDITION IS DESTROYED BY ITS OWN CALLER, IN THE SAME ROUND. `--exam-residue`
// answers about HEAD, and the bound is deliberate and reasoned: its consumer is a guard that refuses
// to START an unmanned round, so HEAD is what that guard needs. THAT REASONING ASSUMES THE RESIDUE
// SURVIVES TO THE NEXT ROUND START. It does not — drive.sh commits at the reviewer stage and again
// at the prover stage, both within the round, so HEAD moves off the residue before the guard can
// ever be asked again.
//
// MEASURED at 4be26bf8: --exam-mark → rc=1 DETECTED; one honest `git commit` on top → rc=0 CLEAN,
// while `git show HEAD:.exam-residue` still returns the payload and the residue commit is still in
// HEAD's ancestry.
//
// AND IT IS NOT HYPOTHETICAL: cf0d1d0a (a temp-mutant of scripts/mutants.sh itself, stopping the
// per-gate walk at the first applying mutant so a rotted sibling is never reached — rot silently
// UNDER-reported, tree-wide) was buried by 9591c320 in this repository, in the very round that filed
// the row. The reviewer restored it at 2810ffd9 by hand, because nothing in the tree could see it.
//
// THIS IS A SEAM DEFECT: the detector is correct, the driver is correct, and the join is owned by
// neither. It is the reviewer's own hole H-24EXAM-4 ("the harness proves drive.sh at ROUND scope,
// not at SESSION scope") predicting the class, with this as the measured instance inside it.
//
// WHY THE BOUND IS THE WHOLE DESIGN PROBLEM, and why `never-cleared` and `cleared-after-repair` are
// both here. An unbounded ancestry scan is PERMANENTLY RED in this repository — cf0d1d0a is in
// main's ancestry and history is not being rewritten — which is the reviewer's own recorded
// objection to a history scan, and it is correct. A HEAD-only scan is the defect. So the answer is a
// recorded clean point that a deliberate act moves, and these two arms are what force it: one
// forbids defaulting to clean, the other forbids defaulting to red.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// residueRepo is a scratch repository holding the real runner, with one honest commit.
func residueRepo(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	repo := scratchRepoTrackingGates(t)
	copyExecutable(t, filepath.Join(root, "scripts", "mutants.sh"),
		filepath.Join(repo, "scripts", "mutants.sh"))
	run(t, repo, "git", "add", "-A")
	run(t, repo, "git", "commit", "--quiet", "-m", "harness")
	return repo
}

func examClear(t *testing.T, repo string) (string, int) {
	t.Helper()
	out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-clear")
	if err == nil {
		return out, 0
	}
	return out, 1
}

// honestCommit is what drive.sh does at its reviewer and prover stages — the act that buries the
// residue. It is deliberately an ORDINARY commit with an honest message, because that is the whole
// finding: nothing about it looks wrong.
func honestCommit(t *testing.T, repo, msg string) {
	t.Helper()
	write(t, filepath.Join(repo, "REVIEW-probe.md"), msg+"\n")
	run(t, repo, "git", "add", "-A")
	run(t, repo, "git", "commit", "--quiet", "-m", msg)
}

func TestG03r_ABuriedResidueIsStillFound(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "scripts", "mutants.sh")); err != nil {
		t.Fatalf("G0.3r FAILED: the runner is missing")
	}

	// --- arm 1: BURIED. The defect itself. ---
	t.Run("buried", func(t *testing.T) {
		repo := residueRepo(t)
		if out, code := examClear(t, repo); code != 0 {
			t.Fatalf("G0.3r FAILED: `--exam-clear` is not implemented, so there is no way to record a\n"+
				"last-known-clean point — and without one the question \"has a residue entered history\n"+
				"SINCE we were clean?\" cannot be asked at all. An unbounded scan is permanently red in\n"+
				"the live repository (cf0d1d0a is in main's ancestry); a HEAD-only scan is the defect\n"+
				"this gate exists for. CONTRACT.md freezes both subcommands.\n%s", out)
		}
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-c"); err != nil {
			t.Fatalf("G0.3r FAILED: `--exam-mark` did not run: %s", out)
		}
		honestCommit(t, repo, "gates: reviewer pass (round 6)")

		status, _ := runAllowFail(t, repo, "git", "status", "--porcelain")
		if strings.TrimSpace(status) != "" {
			t.Fatalf("G0.3r FAILED (fixture): the worktree is dirty, so this is not the state under\n"+
				"test:\n%s", status)
		}
		out, code := examResidue(t, repo)
		if code == 1 {
			return
		}
		if code != 0 {
			t.Fatalf("G0.3r FAILED: `--exam-residue` answered %d, which is neither 0 nor 1.\n%s", code, out)
		}
		buried, _ := runAllowFail(t, repo, "git", "log", "--oneline")
		payload, _ := runAllowFail(t, repo, "git", "show", "HEAD:.exam-residue")
		t.Fatalf("G0.3r FAILED: ONE HONEST COMMIT BURIED THE RESIDUE AND THE RUNNER NOW SAYS CLEAN.\n"+
			"The HEAD-only bound is destroyed by the detector's OWN CALLER: drive.sh commits at the\n"+
			"reviewer stage and again at the prover stage, IN THE SAME ROUND, so HEAD moves off the\n"+
			"residue before the round-start guard can ever be asked again. The mutation is still in the\n"+
			"tree and still in HEAD's ancestry; nothing will ever mention it again.\n"+
			"THIS HAPPENED HERE: cf0d1d0a was buried by 9591c320, carrying a mutation to the exam\n"+
			"instrument itself that made rot silently UNDER-report tree-wide.\n"+
			"history:\n%s\nthe payload still in HEAD:\n%s\nrunner said:\n%s", buried, payload, out)
	})

	// --- arm 2: the control. A quiescent repository is clean and says so. ---
	t.Run("quiescent", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClear(t, repo); code != 0 {
			t.Fatalf("G0.3r FAILED: `--exam-clear` is not implemented — see the buried arm for why the\n" +
				"bound is required. Reported here too rather than skipped: a SKIP reads as `ok`.")
		}
		honestCommit(t, repo, "an ordinary round's work")
		out, code := examResidue(t, repo)
		if code == 0 {
			return
		}
		t.Fatalf("G0.3r FAILED (quiescent): a repository that never carried a residue was reported as\n"+
			"carrying one (exit %d). A detector that accuses every tree stops the loop permanently and\n"+
			"teaches everyone to ignore it, which is worse than not having it. This is the arm that\n"+
			"catches a fix that simply greps all of history.\n%s", code, out)
	})

	// --- arm 3: the bound. A repair that leaves the commit in the ancestry must be clearable. ---
	t.Run("cleared-after-repair", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClear(t, repo); code != 0 {
			t.Fatalf("G0.3r FAILED: `--exam-clear` is not implemented — see the buried arm for why the\n" +
				"bound is required. Reported here too rather than skipped: a SKIP reads as `ok`.")
		}
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-d"); err != nil {
			t.Fatalf("G0.3r FAILED: `--exam-mark` did not run: %s", out)
		}
		honestCommit(t, repo, "gates: reviewer pass (round 6)")
		// The operator repairs the tree IN PLACE and declares it clean. The residue commit is
		// deliberately still in HEAD's ancestry — that is this arm's whole point, and it is the live
		// repository's own situation.
		honestCommit(t, repo, "revert: the temp-mutant residue")
		// THE RESIDUE IS NAMED HERE, AND THE `--dismiss` IS NOT DECORATION — see CONTRACT.md's
		// 24RUN-P13 section and the change-log row dated 2026-08-01. This arm's SUBJECT is
		// exam_residue's bound: a repair that cannot remove the commit from history must still be
		// declarable clean. Its FIXTURE is the closing act, and 24RUN-P13 is precisely that a BARE
		// closing act may not be permitted in this state. Measured: under a reference fix for that
		// row, the bare form used here refused and took this arm red — a gate collision the builder
		// could not have resolved, because the file is the reviewer's. Naming the residue is what
		// the operator is required to do from here on, so it is what the fixture does.
		// At HEAD the extra argument is inert (the dispatch does not forward it), so this arm is
		// green both before and after the fix — measured both ways, which is what stops a fixture
		// change from being decoration.
		if out, code := examClearArgs(t, repo, "--dismiss", residueShas(t, repo)[0]); code != 0 {
			t.Fatalf("G0.3r FAILED: `--exam-clear` did not run after a repair: %s", out)
		}
		ancestry, _ := runAllowFail(t, repo, "git", "log", "--oneline")
		if !strings.Contains(ancestry, "temp-mutant") {
			t.Fatalf("G0.3r FAILED (fixture): the residue commit left HEAD's ancestry, so this arm is\n"+
				"not testing the bound at all — an unbounded ancestry scan would pass it.\n%s", ancestry)
		}
		out, code := examResidue(t, repo)
		if code == 0 {
			return
		}
		t.Fatalf("G0.3r FAILED (cleared-after-repair): the repository was repaired and explicitly\n"+
			"declared clean, and the runner still reports a residue (exit %d).\n"+
			"THIS IS THE ARM THAT MAKES THE BOUND NECESSARY RATHER THAN DECORATIVE. An unbounded\n"+
			"ancestry scan is PERMANENTLY RED in the live repository — cf0d1d0a is in main's ancestry\n"+
			"and history is not being rewritten — and a guard that can never go green is a guard\n"+
			"everyone learns to pass with --force.\n"+
			"the residue commit is still in the ancestry, deliberately:\n%s\nrunner said:\n%s",
			code, ancestry, out)
	})

	// --- arm 4: fail-safe. No recorded clean point must NOT read as clean. ---
	t.Run("never-cleared", func(t *testing.T) {
		repo := residueRepo(t)
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-e"); err != nil {
			t.Fatalf("G0.3r FAILED: `--exam-mark` did not run: %s", out)
		}
		honestCommit(t, repo, "gates: reviewer pass (round 6)")
		out, code := examResidue(t, repo)
		if code == 1 {
			return
		}
		t.Fatalf("G0.3r FAILED (never-cleared): a repository that has NEVER recorded a clean point, and\n"+
			"whose history contains a buried residue, was reported CLEAN (exit %d).\n"+
			"ABSENCE OF THE BOUND MUST NOT READ AS ABSENCE OF THE DEFECT. The escape from a red\n"+
			"detector is a deliberate act (`--exam-clear`), never a default — otherwise a fresh clone,\n"+
			"a wiped state file or a renamed marker silently disarms the whole control, which is the\n"+
			"shape of every fake control docs/04 records.\n%s", code, out)
	})
}

// G0.3r2 — the LIVE loop asks the widened question.
//
// NOT SUBSUMED BY G0.3r. A detector that answers correctly behind a flag drive.sh never calls is the
// A03 / 24HOME-P1 shape — a declared wire with no wiring observer — and this unit has recorded that
// failure three times. G0.3q2 proves the loop refuses a residue AT HEAD; this proves it refuses one
// that an in-round commit has already buried, which is the state the loop actually reaches.
func TestG03r2_TheLoopRefusesToStartOnABuriedResidue(t *testing.T) {
	cases := []struct {
		name      string
		bury      bool
		mustStart bool
	}{
		{"buried-residue", true, false},
		{"ordinary-history", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, stepFile := driveHarness(t, map[int]string{})
			if out, code := examClear(t, dir); code != 0 {
				t.Fatalf("G0.3r2 FAILED: `--exam-clear` is not implemented — see G0.3r.\n%s", out)
			}
			if c.bury {
				if out, err := runAllowFail(t, dir, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-f"); err != nil {
					t.Fatalf("G0.3r2 FAILED: `--exam-mark` did not run: %s", out)
				}
				honestCommit(t, dir, "gates: reviewer pass (round 6)")
			}
			transcript, started, err := runDrive(t, dir, stepFile)

			if c.mustStart {
				if started && err == nil {
					return
				}
				t.Fatalf("G0.3r2 FAILED (ordinary history): the loop refused to run an ordinary round.\n"+
					"A guard that stops on every history is not a guard. err=%v ranAgent=%v\n"+
					"transcript:\n%s", err, started, transcript)
			}
			if !started && err != nil {
				return
			}
			ancestry, _ := runAllowFail(t, dir, "git", "log", "--oneline")
			t.Fatalf("G0.3r2 FAILED: THE LOOP STARTED A ROUND OVER A BURIED RESIDUE.\n"+
				"ranAgent=%v exit=%v — HEAD is an honest commit, the branch is main, the worktree is\n"+
				"clean, and a mutation authored to make a gate red is sitting one commit down, in the\n"+
				"history this round is about to add to. The driver asks a question the runner can now\n"+
				"answer and is not asking it.\nancestry:\n%s\ntranscript:\n%s",
				started, err, ancestry, transcript)
		})
	}
}
