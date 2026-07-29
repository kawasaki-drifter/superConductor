//go:build gate

// Gate G0.3d — the mutant runner requires a GREEN BASELINE, and keeps three verdicts apart.
//
// ADDED 2026-07-29, at the reviewer's own instrument. OPEN-FINDINGS 24RUN-P1 (HIGH), prover
// pass 27. This is a hole in the protocol exposed by an out-of-loop measurement, not a gate
// written around an implementation — the change to scripts/mutants.sh and this gate were
// authored together from the finding's stated fix property, and the finding is the record.
//
// WHAT WENT WRONG. `apply_one` derived its entire verdict from ONE post-mutation `go test`
// run. "The gate went red under the mutant" is only evidence if the gate was GREEN without
// one — an already-RED gate reds for EVERY mutant, so it certifies all of them and the pass
// exits 0. Measured by the prover: in a clone where one plausible rot made TestGRetB fail at
// HEAD, `--apply-all gates/retraction` printed `MUTANT PASS`, 4/4, exit 0 — including both
// mutants of that unit's ANTI-VACUITY half, the half that makes the other half mean anything.
// And a gate that SKIPPED (a throwaway clone missing the gitignored operator loadout) was
// reported "GREEN … the gate is VACUOUS": a machine's missing ingredient read as a defective
// gate. The `ran -eq 0` backstop is blind to both — a t.Fatalf in a preflight and a t.Skip
// both emit `=== RUN`.
//
// WHY NOTHING CAUGHT IT. The runner's own `calibrate()` has always had this check, and says
// why in the source: "the fixture MUST pass on the UNMUTATED broker, or the calibration means
// nothing". It was enforced on the synthetic 40-line broker that certifies nothing and omitted
// from the production path that certifies all 33 units. And G0.3c — the gate ON the runner —
// asserts only that `--apply-all gates/D0` EXITS 0, so it is satisfied by exactly the wrong
// behaviour: the more thoroughly the runner false-certifies, the greener G0.3c gets. A gate
// whose only oracle is "the instrument reported success" cannot observe the instrument lying.
//
// HOW THIS OBSERVES THE EFFECT. Not by reading mutants.sh, and not by running it against this
// repo (where every gate is green, so the false-RED path is unreachable by construction — the
// same reason the defect survived). It builds a THROWAWAY GIT REPO containing a copy of the
// runner and three synthetic gates whose baselines are known by construction — one GREEN, one
// RED-at-HEAD, one that SKIPs — each with a recorded mutant, and requires the runner to reach
// three DIFFERENT verdicts. That is the project's own rule for proving a harness (prove it in
// a throwaway clone: scratch impl green, then N defect classes N/N red), applied to the
// instrument that decides every other acceptance. Nothing here touches this repository.
//
// Both halves, as always: half 1 requires the runner to FAIL a pass containing an already-red
// gate (a runner that certifies everything), half 2 requires it to PASS a genuinely sound
// mutant (a runner that flags everything is useless in the same way a rule that rejects
// everything is — G0.2a, G0.3a).
package d0

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestG03d_RunnerRequiresGreenBaseline(t *testing.T) {
	root := repoRoot(t)
	scratch := scratchRunnerRepo(t, root)

	// ---- HALF 1: a pass containing an ALREADY-RED gate must FAIL, and must say so per mutant.
	out, err := runAllowFail(t, scratch, "sh", filepath.Join(scratch, "scripts", "mutants.sh"),
		"--apply-all", "gates/alpha")
	if err == nil {
		t.Fatalf("G0.3d FAILED (half 1): --apply-all exited 0 on a unit whose gate TestA02AlreadyRed "+
			"was RED before any mutation. An already-failing gate goes red for ANY mutant — including "+
			"one that mutates the wrong thing entirely — so it certifies nothing, and a pass that "+
			"counts it has certified nothing either. This is 24RUN-P1: measured at HEAD, a rotted "+
			"gates/retraction certified 4/4 and exited 0.\n%s", out)
	}
	if !strings.Contains(out, "MUTANT PASS FAILED") {
		t.Fatalf("G0.3d FAILED (half 1): the pass did not report MUTANT PASS FAILED.\n%s", out)
	}

	// The already-red gate: INCONCLUSIVE, never counted as caught.
	if !strings.Contains(out, "g02-touch.sh: INCONCLUSIVE") {
		t.Fatalf("G0.3d FAILED: the mutant of an ALREADY-RED gate was not reported INCONCLUSIVE. The "+
			"runner must run the gate on the PRE-MUTATION tree and distinguish "+
			"\"red because of the mutant\" from \"red already\".\n%s", out)
	}
	if strings.Contains(out, "g02-touch.sh: RED") {
		t.Fatalf("G0.3d FAILED: an already-red gate was reported RED (caught it) — the false "+
			"certification 24RUN-P1 measured, verbatim.\n%s", out)
	}

	// The skipping gate: UNREACHABLE HERE, never VACUOUS. A missing ingredient on this machine is
	// not a defective gate, and calling it one sends the reviewer to fix a gate that is fine.
	if !strings.Contains(out, "g03-touch.sh: UNREACHABLE HERE") {
		t.Fatalf("G0.3d FAILED: a gate whose selected tests all SKIPPED was not reported UNREACHABLE "+
			"HERE. Measured in a clone without the (gitignored) operator loadout: TestG13h/TestG13i "+
			"were `--- SKIP` and the runner called them VACUOUS.\n%s", out)
	}
	if strings.Contains(out, "g03-touch.sh: GREEN") || strings.Contains(out, "g03-touch.sh: RED") {
		t.Fatalf("G0.3d FAILED: a SKIPPED gate was reported GREEN/VACUOUS or RED. It observed "+
			"nothing; both verdicts are inventions.\n%s", out)
	}

	// The sound gate, inside the SAME failing pass: still correctly certified. A runner that
	// downgrades everything once one mutant is inconclusive has just moved the blindness.
	if !strings.Contains(out, "g01-break.sh: RED") {
		t.Fatalf("G0.3d FAILED: the genuinely sound mutant (green before, red after) was not reported "+
			"RED. A runner that flags everything is as useless as a rule that rejects everything.\n%s", out)
	}

	// ---- HALF 2: a sound mutant on its own must PASS, exit 0.
	out, err = runAllowFail(t, scratch, "sh", filepath.Join(scratch, "scripts", "mutants.sh"),
		"--apply", filepath.Join(scratch, "gates", "alpha", "mutants", "g01-break.sh"))
	if err != nil {
		t.Fatalf("G0.3d FAILED (half 2): --apply rejected a sound mutant — the gate was green on the "+
			"unmutated tree and red under the mutation, which is the one state that must pass.\n%s", out)
	}
	if !strings.Contains(out, "RED") {
		t.Fatalf("G0.3d FAILED (half 2): --apply exited 0 without reporting RED.\n%s", out)
	}

	// The tree the runner ran against must be exactly as it was. A restore that leaves the mutation
	// behind is how the runner's first snapshot draft shipped a fake control into the working tree.
	if st := gitStatusShort(t, scratch); st != "" {
		t.Fatalf("G0.3d FAILED: the runner left the tree dirty after its passes:\n%s", st)
	}
}

// scratchRunnerRepo builds a throwaway git repo holding a COPY of the runner under test and three
// synthetic gates whose baselines are known by construction. The subject the gates observe lives
// OUTSIDE the gate dir, because a mutant that edits the gate it certifies is refused (correctly).
func scratchRunnerRepo(t *testing.T, root string) string {
	t.Helper()
	dir := t.TempDir()

	runner, err := os.ReadFile(filepath.Join(root, "scripts", "mutants.sh"))
	if err != nil {
		t.Fatalf("reading the runner under test: %v", err)
	}
	write(t, filepath.Join(dir, "scripts", "mutants.sh"), string(runner))

	write(t, filepath.Join(dir, "go.mod"), "module gatescratch\n\ngo 1.26\n")

	// The subjects. Only alpha.txt is observed; beta/gamma exist so their mutants make a REAL
	// tracked change (a no-op mutation is refused, also correctly).
	write(t, filepath.Join(dir, "subject", "alpha.txt"), "SOUND\n")
	write(t, filepath.Join(dir, "subject", "beta.txt"), "beta\n")
	write(t, filepath.Join(dir, "subject", "gamma.txt"), "gamma\n")

	gates := filepath.Join(dir, "gates", "alpha")

	// GREEN at baseline, red once its subject is broken: the one state that may be certified.
	write(t, filepath.Join(gates, "g01_sound_test.go"), `//go:build gate

package alpha

import (
	"os"
	"strings"
	"testing"
)

func TestA01Sound(t *testing.T) {
	b, err := os.ReadFile("../../subject/alpha.txt")
	if err != nil {
		t.Fatalf("reading the subject: %v", err)
	}
	if strings.TrimSpace(string(b)) != "SOUND" {
		t.Fatalf("subject is %q, want SOUND", strings.TrimSpace(string(b)))
	}
}
`)

	// RED at baseline, mutation or not — the rotted gate whose mutants must certify nothing.
	write(t, filepath.Join(gates, "g02_red_test.go"), `//go:build gate

package alpha

import "testing"

func TestA02AlreadyRed(t *testing.T) {
	t.Fatal("this gate is RED before any mutation")
}
`)

	// SKIPs at baseline — the machine is missing an ingredient. Never VACUOUS, never RED.
	write(t, filepath.Join(gates, "g03_skip_test.go"), `//go:build gate

package alpha

import "testing"

func TestA03Skips(t *testing.T) {
	t.Skip("the ingredient this gate needs is not present on this machine")
}
`)

	muts := filepath.Join(gates, "mutants")
	write(t, filepath.Join(muts, "g01-break.sh"), "#!/usr/bin/env sh\nset -e\nprintf 'BROKEN\\n' > subject/alpha.txt\ngrep -q BROKEN subject/alpha.txt\n")
	write(t, filepath.Join(muts, "g01-break.gate"), "TestA01Sound\n")
	write(t, filepath.Join(muts, "g02-touch.sh"), "#!/usr/bin/env sh\nset -e\nprintf 'MUTATED\\n' > subject/beta.txt\ngrep -q MUTATED subject/beta.txt\n")
	write(t, filepath.Join(muts, "g02-touch.gate"), "TestA02AlreadyRed\n")
	write(t, filepath.Join(muts, "g03-touch.sh"), "#!/usr/bin/env sh\nset -e\nprintf 'MUTATED\\n' > subject/gamma.txt\ngrep -q MUTATED subject/gamma.txt\n")
	write(t, filepath.Join(muts, "g03-touch.gate"), "TestA03Skips\n")

	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "--no-verify", "-m", "scratch runner harness")
	return dir
}

func gitStatusShort(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git status in %s: %v\n%s", dir, err, out)
	}
	return strings.TrimSpace(string(out))
}
