//go:build gate

// Gate G0.3s — the act that CLOSES a residue incident is conditioned on the detector's verdict, and
// names what it dismisses.
//
// OPEN-FINDINGS.md `24RUN-P13` (HIGH, OPEN · REVIEWER, prover pass 67). gates/D0/CONTRACT.md freezes
// the property.
//
// THE WHOLE GUARD IS A FIXTURE TO THIS EXAM AND HAS NEVER BEEN ITS SUBJECT. G0.3r's four arms
// (buried, quiescent, cleared-after-repair, never-cleared) all reach `--exam-clear` as a SETUP STEP
// EXPECTED TO SUCCEED — cleared-after-repair calls it precisely to manufacture the green case. No
// arm anywhere asserts it REFUSES. **A fixture that must succeed can only ever be caught being too
// permissive by accident**, which is prover pass 67's finding stated as a method rule, and it is the
// same shape as `G0.2a`'s reject half never observing a per-file path match.
//
// WHAT IT GETS WRONG. `exam_clear` decides by reading `git log -1 --format=%s` — HEAD's subject, ONE
// COMMIT WIDE — while `exam_residue`, eighty lines above it in the same file, already computes the
// answer over the whole bounded range. It is not called. So the refusal guards the state a bare
// `git log --oneline -1` already reveals, and stands down for the state `git status` cannot see and
// this detector is the only channel for. `mutants.sh` and REPORT-24EXAM-P2-24RUN-P12-builder.md §1
// both say in writing "It cannot stop someone committing on top and then clearing — nothing can."
// **Nothing can is false, and the thing that can is eighty lines up in the same file.**
//
// MEASURED (prover, /tmp/probeA at 37dc9305): residue at HEAD → clear REFUSES, correctly. One honest
// commit on top — drive.sh:173-175's own reviewer-stage commit, verbatim — and the mutation never
// repaired → `--exam-residue` rc=1 (BURIED) and it prints the remediation "close the incident
// deliberately: sh scripts/mutants.sh --exam-clear"; the operator runs EXACTLY THAT, once → rc=0,
// permanently, while the justfile still reads `# MUTATED: failure can no longer be carried`.
//
// ALREADY EXERCISED LIVE, AND THE SOUNDNESS WAS ENTIRELY HUMAN. `.git/exam-clean-point` = 6b415e85
// with `cf0d1d0a temp-mutant g03g2-…` in its ancestry: cleared at a BURIED residue, permitted
// without a word. **That clear was sound** — the builder verified the 2810ffd9 repair independently
// first, blob 686a1874 on both sides, and recorded it. That is the finding: the tool required none
// of it.
//
// WHY A BLANKET "REFUSE WHEN RED" IS THE WRONG FIX, AND WHY THE DISMISSAL ARM IS HERE. A repair
// cannot remove the residue commit from history — rewriting main's history is not on the table —
// so at the moment the operator has actually fixed the tree the detector is STILL RED. A clear that
// simply refuses while red could therefore never close ANY incident, in any clone, ever. That is a
// guard that can never go green, and a guard that can never go green is one everyone learns to pass
// with --force. So the escape exists and is deliberate: name every residue the new bound will
// retire. `buried-dismissal-records` is what makes `buried-refuses` a discrimination rather than a
// wall, and `partial-dismissal-refuses` is what stops the escape being --force with extra steps.
//
// AND THE EXISTING CONTROL MUST SURVIVE THE NEW ONE. `head-refuses-even-when-named` is the arm that
// says the escape hatch may not re-open the hole the current code correctly closes: declaring the
// repository clean while parked ON the mutation stays refused, named or not. Adding a widened
// control that quietly deletes a narrow one is this project's recorded shape (a refactor that moves
// a gated function rots its mutants; a widened matcher that replaces a line makes its mutant
// vacuous). Here it is caught by an arm instead.
package d0

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// examClearArgs asks the closing act, with arguments, and returns the EXIT CODE rather than a
// boolean — same reasoning as examResidue: "refused" and "could not answer" are different findings
// and neither may be reported as the other.
//
// IT DID NOT DO THAT WHEN IT WAS FROZEN. It collapsed every non-zero status to 1 while its comment
// claimed otherwise — the reviewer's own gate asserting a property of the subject that the gate
// itself did not have, which is `docs/04` #5 (a claim with no mechanical check) aimed inward. No arm
// 1-6 could see it, because all six test `== 0` or `!= 0`; arm 7 is the arm that needs the
// difference, and finding it is what surfaced this. Corrected at the 24RUN-P13 acceptance and
// recorded in CONTRACT.md's change log with this reason.
func examClearArgs(t *testing.T, repo string, args ...string) (string, int) {
	t.Helper()
	argv := append([]string{"scripts/mutants.sh", "--exam-clear"}, args...)
	out, err := runAllowFail(t, repo, "sh", argv...)
	if err == nil {
		return out, 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out, ee.ExitCode()
	}
	return out, -1
}

// recordedCleanPoint is the BOUND ITSELF, read out of the git directory rather than out of the
// tool's report — the effect the closing act exists to produce. Absent reads as "", which is a
// legitimate state (no clean point has ever been recorded) and not an error.
func recordedCleanPoint(t *testing.T, repo string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repo, ".git", "exam-clean-point"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// residueShas reads the residue commits out of the REPOSITORY, not out of the tool's own report.
// Parsing `--exam-residue`'s rendering would make this gate a check on a message rather than on the
// history, and this unit has now recorded three separate defects whose root was comparing a
// rendering instead of the thing rendered.
func residueShas(t *testing.T, repo string) []string {
	t.Helper()
	var out []string
	for _, line := range strings.Split(run(t, repo, "git", "log", "--format=%H %s"), "\n") {
		sha, subject, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok && strings.HasPrefix(subject, "temp-mutant ") {
			out = append(out, sha)
		}
	}
	return out
}

func TestG03s_ClosingAnIncidentIsConditionedOnTheVerdict(t *testing.T) {
	// --- arm 1: the control. An ordinary repository can still be declared clean. ---
	//
	// Without this arm every other one is passed by a clear that refuses unconditionally — and a
	// clear that always refuses stops the loop in every clone forever (H-r35-3 already makes the
	// first round in a fresh clone depend on this succeeding).
	t.Run("clean-records", func(t *testing.T) {
		repo := residueRepo(t)
		honestCommit(t, repo, "an ordinary round's work")
		if out, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (clean-records): `--exam-clear` refused over a repository with no\n"+
				"residue anywhere in its history. THE ESCAPE FROM A RED DETECTOR MUST EXIST. A closing\n"+
				"act that refuses unconditionally is not a stricter control, it is a stopped loop: every\n"+
				"fresh clone reads RED until an operator can clear it, by design.\n%s", out)
		}
		if out, code := examResidue(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (clean-records, fixture): the detector reports a residue in a repository\n"+
				"that has never had one (exit %d), so nothing below is testing what it claims.\n%s", code, out)
		}
	})

	// --- arm 2: the existing control, which must not be lost. ---
	t.Run("head-refuses", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (fixture): could not record an initial clean point.")
		}
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-s1"); err != nil {
			t.Fatalf("G0.3s FAILED: `--exam-mark` did not run: %s", out)
		}
		out, code := examClearArgs(t, repo)
		if code != 0 {
			return
		}
		t.Fatalf("G0.3s FAILED (head-refuses): the repository was declared clean while HEAD IS ITSELF the\n"+
			"interrupted exam's temp-commit. This arm is green at HEAD today and is here so that the\n"+
			"widened control below cannot be built by replacing the narrow one — declaring a mutation\n"+
			"clean rather than removing it is a control that cannot fail.\n%s", out)
	})

	// --- arm 3: the new escape may not re-open the hole the old control closes. ---
	t.Run("head-refuses-even-when-named", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (fixture): could not record an initial clean point.")
		}
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-s2"); err != nil {
			t.Fatalf("G0.3s FAILED: `--exam-mark` did not run: %s", out)
		}
		shas := residueShas(t, repo)
		if len(shas) != 1 {
			t.Fatalf("G0.3s FAILED (fixture): expected exactly 1 residue commit, found %d", len(shas))
		}
		out, code := examClearArgs(t, repo, "--dismiss", shas[0])
		if code != 0 {
			return
		}
		t.Fatalf("G0.3s FAILED (head-refuses-even-when-named): naming the residue was accepted while HEAD\n"+
			"IS that residue. The dismissal exists so that a REPAIRED tree whose history still carries\n"+
			"the commit can be closed; it is not a --force, and it may not be usable to declare the\n"+
			"mutation you are standing on inspected. Repair first, then dismiss.\n%s", out)
	})

	// --- arm 4: THE DEFECT. ---
	t.Run("buried-refuses", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (fixture): could not record an initial clean point.")
		}
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-s3"); err != nil {
			t.Fatalf("G0.3s FAILED: `--exam-mark` did not run: %s", out)
		}
		honestCommit(t, repo, "gates: reviewer pass (round 7)")

		// The state the operator is actually in when the tool tells them to run this: the detector
		// is RED and the tree has NOT been repaired.
		if resOut, resCode := examResidue(t, repo); resCode != 1 {
			t.Fatalf("G0.3s FAILED (fixture): the detector does not report the buried residue (exit %d),\n"+
				"so this arm cannot be testing whether the closing act consults it. That is G0.3r's\n"+
				"property and it must hold before this one means anything.\n%s", resCode, resOut)
		}
		shas := residueShas(t, repo)
		if len(shas) != 1 {
			t.Fatalf("G0.3s FAILED (fixture): expected exactly 1 residue commit, found %d", len(shas))
		}

		out, code := examClearArgs(t, repo)
		if code == 0 {
			t.Fatalf("G0.3s FAILED (buried-refuses): THE INCIDENT WAS CLOSED, IN ONE STEP, OVER A LIVE\n"+
				"UNREPAIRED RESIDUE — and this is the remediation the detector itself prints.\n"+
				"`exam_clear` decides on `git log -1 --format=%%s`: HEAD's subject, one commit wide. It\n"+
				"guards the state a bare `git log --oneline -1` already shows and stands down for the\n"+
				"state `git status` cannot see, which is the only state this detector exists for.\n"+
				"`exam_residue` computed the correct answer eighty lines above it in the same file and\n"+
				"was not called.\n"+
				"THIS RAN LIVE: .git/exam-clean-point = 6b415e85 with cf0d1d0a in its ancestry. That one\n"+
				"was sound because the builder verified the repair by hand first — the tool required\n"+
				"none of it, and next time nobody will.\n"+
				"the residue still in the ancestry: %s\nthe closing act said:\n%s", shas[0], out)
		}
		// And it must SAY WHAT IT FOUND. A refusal that does not name the commit leaves the operator
		// with nothing to `git show`, and — with H-r35-4, which records no reason, no author and no
		// time — a dismissed live residue would leave no artefact anywhere at all.
		if !strings.Contains(out, shas[0]) {
			t.Fatalf("G0.3s FAILED (buried-refuses): it refused, and did not name what it refused over.\n"+
				"The detector had already rendered sha, subject and mutant name for every hit; the\n"+
				"closing act discards that and says nothing the operator can act on. Expected the\n"+
				"commit %s to appear in the output.\nthe closing act said:\n%s", shas[0], out)
		}
	})

	// --- arm 5: TERMINATION. The escape exists, and it names what it retires. ---
	t.Run("buried-dismissal-records", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (fixture): could not record an initial clean point.")
		}
		if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", "g-probe-s4"); err != nil {
			t.Fatalf("G0.3s FAILED: `--exam-mark` did not run: %s", out)
		}
		honestCommit(t, repo, "gates: reviewer pass (round 7)")
		honestCommit(t, repo, "revert: the temp-mutant residue")
		shas := residueShas(t, repo)
		if len(shas) != 1 {
			t.Fatalf("G0.3s FAILED (fixture): expected exactly 1 residue commit, found %d", len(shas))
		}

		out, code := examClearArgs(t, repo, "--dismiss", shas[0])
		if code != 0 {
			t.Fatalf("G0.3s FAILED (buried-dismissal-records): the operator repaired the tree and named\n"+
				"every residue the new bound would retire, and the incident still could not be closed.\n"+
				"THE REPAIR CANNOT REMOVE THE COMMIT FROM HISTORY — main is not being rewritten — so if\n"+
				"this path does not exist the detector is permanently red in every clone that ever had a\n"+
				"residue, and a guard that can never go green is one everyone learns to pass with\n"+
				"--force. This arm is what makes `buried-refuses` a discrimination and not a wall.\n%s", out)
		}
		if !strings.Contains(out, shas[0]) {
			t.Fatalf("G0.3s FAILED (buried-dismissal-records): it closed the incident without naming what\n"+
				"it dismissed. The generic \"anything already in the ancestry is declared inspected\" is\n"+
				"exactly the sentence that makes a dismissal unauditable: with H-r35-4 (no reason, no\n"+
				"author, no time recorded) the disappearance of a live mutation leaves no artefact\n"+
				"anywhere. Expected %s in the output.\n%s", shas[0], out)
		}
		if resOut, resCode := examResidue(t, repo); resCode != 0 {
			t.Fatalf("G0.3s FAILED (buried-dismissal-records): the incident was closed and the detector is\n"+
				"still red (exit %d), so the bound did not actually move.\n%s", resCode, resOut)
		}
	})

	// --- arm 6: the escape is not a blanket --force. ---
	t.Run("partial-dismissal-refuses", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (fixture): could not record an initial clean point.")
		}
		for i, name := range []string{"g-probe-s5a", "g-probe-s5b"} {
			if out, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark", name); err != nil {
				t.Fatalf("G0.3s FAILED: `--exam-mark` %d did not run: %s", i, out)
			}
			// The message must DIFFER between iterations: honestCommit writes it as the file's
			// content, and git refuses an empty commit — so two identical honest commits would
			// leave only one residue buried and this arm would silently become arm 4.
			honestCommit(t, repo, fmt.Sprintf("gates: reviewer pass (round %d)", 7+i))
		}
		shas := residueShas(t, repo)
		if len(shas) != 2 {
			t.Fatalf("G0.3s FAILED (fixture): expected exactly 2 residue commits, found %d — this arm is\n"+
				"about COMPLETENESS and needs two of them to be about anything.", len(shas))
		}

		out, code := examClearArgs(t, repo, "--dismiss", shas[0])
		if code == 0 {
			t.Fatalf("G0.3s FAILED (partial-dismissal-refuses): naming ONE residue dismissed BOTH. The\n"+
				"escape is then --force with extra steps: whatever the operator happens to have looked\n"+
				"at licenses everything the new bound retires, including the one they never saw. %s was\n"+
				"named; %s was not, and it is being declared inspected anyway.\n%s", shas[0], shas[1], out)
		}
		if !strings.Contains(out, shas[1]) {
			t.Fatalf("G0.3s FAILED (partial-dismissal-refuses): it refused without naming the residue that\n"+
				"was NOT accounted for, which is the one piece of information the operator needs to\n"+
				"finish. Expected %s in the output.\n%s", shas[1], out)
		}

		// And naming both must work — otherwise this arm is passed by a clear that refuses whenever
		// --dismiss appears at all, which is arm 5's wall wearing a different hat.
		out, code = examClearArgs(t, repo, "--dismiss", shas[0], shas[1])
		if code != 0 {
			t.Fatalf("G0.3s FAILED (partial-dismissal-refuses): naming EVERY residue was still refused, so\n"+
				"the incident cannot be closed at all.\n%s", out)
		}
		if resOut, resCode := examResidue(t, repo); resCode != 0 {
			t.Fatalf("G0.3s FAILED (partial-dismissal-refuses): both residues were named and dismissed and\n"+
				"the detector is still red (exit %d).\n%s", resCode, resOut)
		}
	})

	// --- arm 7: the polarity when the detector CANNOT ANSWER. ---
	//
	// ADDED AT THE 24RUN-P13 ACCEPTANCE, and the reason is recorded in CONTRACT.md's change log
	// rather than only here. The contract froze this branch as RECORDED, NOT GATED, on the stated
	// ground that "rc=2 requires a repository whose object store is broken and every fixture for it
	// is a fixture for git rather than for this property" — and it wrote its own reopen condition:
	// "IF A CHEAP FIXTURE IS EVER FOUND, THIS BECOMES AN ARM." The builder found one and measured it
	// (REPORT-24RUN-P13-builder.md §3, hole H-b37-1, hole H-r36-1 discharged). It is three lines.
	//
	// WHY IT IS A FIXTURE FOR THIS PROPERTY AND NOT FOR GIT. Deleting the loose object of an
	// INTERMEDIATE commit leaves HEAD's own object readable, so `git rev-parse --verify HEAD` still
	// succeeds and exam_clear gets PAST its own earlier "HEAD does not resolve" bail-out. What fails
	// is the RANGE WALK — which is the detector, and the detector's verdict is the whole subject of
	// this gate. A fixture that broke HEAD would red this arm while proving nothing about the
	// conditioning.
	//
	// WHY IT IS WORTH AN ARM. The inversion is one line and it reads perfectly:
	// `exam_residue_scan; [ $? -eq 1 ] && refuse`. A scan that returns "I could not answer" then
	// falls through to RECORDING A CLEAN POINT over a repository nothing could scan — a fail-safe
	// inverted, which is exactly g03r-absent-clean-point-reads-clean's defect one function over, and
	// the one this whole mechanism's comment ("2 is never read as 0") exists to forbid.
	t.Run("unanswerable-refuses", func(t *testing.T) {
		repo := residueRepo(t)
		if _, code := examClearArgs(t, repo); code != 0 {
			t.Fatalf("G0.3s FAILED (fixture): could not record an initial clean point.")
		}
		bound := recordedCleanPoint(t, repo)
		if bound == "" {
			t.Fatalf("G0.3s FAILED (fixture): no clean point was recorded, so there is no bound to " +
				"observe surviving the refusal.")
		}
		honestCommit(t, repo, "gates: reviewer pass (round 7)")
		honestCommit(t, repo, "gates: prover pass (round 7)")

		// Break the HISTORY without breaking HEAD. Loose objects are mode 444, so the chmod is
		// required; the sha must be read before the object is removed.
		mid := strings.TrimSpace(run(t, repo, "git", "rev-parse", "HEAD~1"))
		obj := filepath.Join(repo, ".git", "objects", mid[:2], mid[2:])
		//
		// A FIXTURE THAT CANNOT BE BUILT IS A FAILURE HERE, NEVER A SKIP. A skip reads `ok` in every
		// summary this project looks at, and "the exam could not construct the state" would then be
		// indistinguishable from "the closing act refused correctly" — which is the same class of
		// false green the gate itself is about. If a future git packs these objects on commit, this
		// goes red and the fixture gets re-authored.
		if err := os.Chmod(obj, 0o644); err != nil {
			t.Fatalf("G0.3s FAILED (fixture): cannot make %s writable (%v) — HEAD~1 is not a loose\n"+
				"object here, so the fixture was not built and NOTHING BELOW RAN.", obj, err)
		}
		if err := os.Remove(obj); err != nil {
			t.Fatalf("G0.3s FAILED (fixture): cannot remove %s (%v) — the fixture was not built and\n"+
				"NOTHING BELOW RAN.", obj, err)
		}

		// The fixture is only the right one if BOTH of these hold.
		if _, err := runAllowFail(t, repo, "git", "rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
			t.Fatalf("G0.3s FAILED (fixture): HEAD no longer resolves, so this arm would be observing\n" +
				"exam_clear's own earlier bail-out rather than the detector's verdict, and the mutant\n" +
				"aimed at the conditioning could not red it.")
		}
		if resOut, resCode := examResidue(t, repo); resCode != 2 {
			t.Fatalf("G0.3s FAILED (fixture): the detector answered %d over a repository whose history\n"+
				"cannot be read; this arm is about what the CLOSING ACT does with a 2, so the 2 has to\n"+
				"exist first.\n%s", resCode, resOut)
		}

		out, code := examClearArgs(t, repo)
		if after := recordedCleanPoint(t, repo); after != bound {
			t.Fatalf("G0.3s FAILED (unanswerable-refuses): THE BOUND MOVED (%s → %s) OVER A RANGE\n"+
				"NOTHING COULD SCAN. Every commit between the old bound and HEAD is now declared\n"+
				"inspected on the strength of a detector that said it could not look. 'Cannot answer'\n"+
				"must WIDEN the refusal — reading it as 'clean' is the quiet failure this whole\n"+
				"mechanism exists to stop, and it is exactly the shape of an absent clean point read as\n"+
				"cleanliness one function over.\n%s", bound, after, out)
		}
		if code == 0 {
			t.Fatalf("G0.3s FAILED (unanswerable-refuses): the closing act reported SUCCESS over a\n"+
				"repository whose history it could not read. The bound did not move, so the damage is\n"+
				"bounded — but the operator has been told the incident is closed.\n%s", out)
		}
		if code != 2 {
			t.Fatalf("G0.3s FAILED (unanswerable-refuses): it refused with exit %d. 'The detector is RED'\n"+
				"and 'the detector could not answer' are different findings and neither may be reported\n"+
				"as the other: the first is fixed by naming commits, the second by repairing the\n"+
				"repository, and an operator told the wrong one will reach for --dismiss on a range that\n"+
				"was never scanned.\n%s", code, out)
		}
	})
}
