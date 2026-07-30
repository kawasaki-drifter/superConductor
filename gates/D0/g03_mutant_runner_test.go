//go:build gate

// Gate G0.3 — the mutant runner catches a vacuous gate.  docs/02-DELIVERABLES.md D0.3
//
// Calibrated on two REAL historical tests. A synthetic fixture is a thing we invented in
// order to be caught; these are the actual defect that fooled us and the actual fix. The
// repository they came from no longer exists — gates/D0/fixtures/ is the only surviving copy.
//
//   vacuous — the SOLE GUARD on "no free-form shell in self-heal". Passed an EMPTY playbook
//     map, so every id is off-list and it passes WITH THE ALLOW-LIST DELETED. Nine days live,
//     green the whole time, guarding nothing.
//
//   sound — the fix. rm_rf_everything is REGISTERED in the map, so the allow-list must refuse
//     a playbook that is PRESENT, and it asserts the refusal preceded execution.
//
// Both directions are required: a runner that flags everything is useless in exactly the way
// a rule that rejects everything is (G0.2a).
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG03a_RunnerDistinguishesVacuousFromSound(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	if _, err := os.Stat(runner); err != nil {
		t.Fatalf("G0.3a FAILED: no mutant runner at %s", runner)
	}

	// VACUOUS: the gate stays green under its mutant ⇒ the runner must say so.
	out, _ := runAllowFail(t, root, "sh", runner, "--calibrate",
		filepath.Join(root, "gates/D0/fixtures/vacuous_broker_test.go.fixture"))
	if !strings.Contains(strings.ToUpper(out), "VACUOUS") {
		t.Fatalf("G0.3a FAILED: the runner did not report VACUOUS for the empty-playbook-map test — "+
			"the sole guard on \"no free-form shell\", which passed with the allow-list deleted and was "+
			"live for nine days guarding nothing. If the runner cannot catch that, it cannot catch "+
			"anything.\n%s", out)
	}

	// SOUND: the gate goes red under the same mutant ⇒ the runner must pass it.
	out, _ = runAllowFail(t, root, "sh", runner, "--calibrate",
		filepath.Join(root, "gates/D0/fixtures/sound_broker_test.go.fixture"))
	if !strings.Contains(strings.ToUpper(out), "SOUND") {
		t.Fatalf("G0.3a FAILED: the runner did not report SOUND for the FIXED version. A runner that "+
			"flags everything is useless in the same way a rule that rejects everything is.\n%s", out)
	}
}

// G0.3c — the runner APPLIES a mutant and asserts the gate goes RED.
//
// ADDED AT ACCEPTANCE. This is the reviewer's hole, not the builder's: G0.3a/b only required
// --calibrate and --verify-coverage, so the runner was built with exactly those, correctly.
//
// The gap they leave is fatal to the whole protocol:
//
//   --verify-coverage checks that a mutant FILE EXISTS. A mutant that mutates nothing
//   satisfies it. That is a name pointing at nothing — docs/04 #3 — inside the mechanism
//   whose entire job is to catch names pointing at nothing.
//
//   And without an apply mode, "the reviewer's mutant pass" reduces to the reviewer SAYING he
//   ran them. That is a report. docs/03-METHOD.md: the builder's report is not evidence — and
//   the reviewer's isn't either. The rule constrains both. An acceptance step that rests on
//   somebody's word is the exact failure that let four consecutive green reports through.
//
// So the mutant pass must be MECHANICAL.
//
// Format (reviewer-authored, in gates/<unit>/mutants/):
//   <gateid>-<slug>.sh    applies the mutation; run from the repo root; exit 0 on success
//   <gateid>-<slug>.gate  one line: the `go test -run` pattern that MUST go red
//
// `mutants.sh --apply <mutant>` must: apply → run that gate → assert RED → restore the tree
// (git checkout) → exit 0 only if the gate went red. `--apply-all <gatesdir>` runs every one.
func TestG03c_RunnerAppliesMutantsAndAssertsRed(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")

	out, err := runAllowFail(t, root, "sh", runner, "--apply-all", "gates/D0")
	if err != nil {
		t.Fatalf("G0.3c FAILED: --apply-all did not pass for gates/D0.\n"+
			"Every recorded mutant must make its gate RED. A mutant that leaves its gate green means the "+
			"gate is vacuous and does not count.\n%s", out)
	}
	if strings.Contains(strings.ToUpper(out), "NOT SUPPORTED") || strings.Contains(out, "usage:") {
		t.Fatalf("G0.3c FAILED: the runner has no --apply-all mode.\n"+
			"Without it, --verify-coverage is satisfied by a mutant that mutates nothing, and the "+
			"acceptance step rests on somebody's word.\n%s", out)
	}
}

// G0.3b — a gate with no recorded mutant is not done.
//
// Mutants are written by the REVIEWER at acceptance, against the now-existing implementation
// (docs/03-METHOD.md §3) — so an empty mutants/ is CORRECT before the gates go green, and a
// hard stop after. This asserts the runner enforces that rather than shrugging.
//
// REVISED AT ACCEPTANCE — this was the reviewer's own bug, and it is recorded as such in
// REVIEW-D0.md. The first version ran --verify-coverage against the LIVE gates/D0 and REQUIRED
// the word MISSING in the output. That made the gate pass ONLY while D0 was INCOMPLETE: the
// moment the reviewer did their job and wrote every mutant, verify-coverage correctly reported
// full coverage and this gate flipped red — directly contradicting G0.3c (which requires every
// mutant present and RED) and docs/02-DELIVERABLES.md §0 #2. The two could never be green on
// the same tree. That is measuring a proxy (the transient state of the live tree) instead of
// the EFFECT (does the runner report MISSING for an uncovered gate, and covered for a covered
// one). The revision tests both halves against SYNTHETIC scratch dirs, so it is deterministic
// and independent of how far acceptance has progressed.
func TestG03b_GateWithoutMutantIsNotDone(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")

	// verify-coverage prepends ${root}/ to its dir arg, so the scratch dir must live under root.
	scratch, err := os.MkdirTemp(root, "g03cov")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	rel := filepath.Base(scratch)

	// A gate file with the g*_*.go shape the runner globs. Its contents are never compiled by
	// verify-coverage — it only inventories the gate ids and looks for a matching mutant.
	if err := os.WriteFile(filepath.Join(scratch, "g99_synthetic_test.go"), []byte("// synthetic gate for G0.3b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// HALF 1 — a gate with NO mutant must be reported MISSING (and must be a hard stop, exit != 0).
	out, err := runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)
	if err == nil {
		t.Fatalf("G0.3b FAILED: verify-coverage exited 0 for a gate (g99) with no recorded mutant. "+
			"A gate with no recorded RED mutant does not count — it is the difference between green and "+
			"done, and it must be a hard stop.\n%s", out)
	}
	if !strings.Contains(strings.ToUpper(out), "MISSING") {
		t.Fatalf("G0.3b FAILED: verify-coverage did not report MISSING for the uncovered gate g99.\n%s", out)
	}

	// HALF 2 — the other direction, or the check is a runner that flags everything (the same
	// uselessness G0.2a and G0.3a guard against). Add the matching mutant; coverage must pass.
	mutDir := filepath.Join(scratch, "mutants")
	if err := os.MkdirAll(mutDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// AND THE SYNTHETIC MUTANT PERFORMS A REAL MUTATION OF A TRACKED FILE, which for one round it did not
	// (it was `#!/bin/sh` + `exit 0`). That is the reviewer's change, made at the 24COST-P1 acceptance, and
	// the reason is not tidiness — it is the last carve-out for `a mutant that mutates nothing and reports
	// success`, which is docs/04 #3 and this reviewer's own first-round defect, sitting inside the mechanism
	// built to catch it. Coverage is keyed on `mutant_applies`, which asks whether the mutation still LANDS;
	// a no-op lands nothing, so scripts/mutants.sh:115-124 had to exempt no-ops from disqualifying COVERAGE
	// **because doing otherwise reds this gate**. The builder recorded that three times (H-p5-6, H-r8-3,
	// H-r9-7), named the one-line change that would unblock it, and could not make it: gates/ is not the
	// builder's to edit. This is that line. Nothing G0.3b observes changes; the fixture stops being the
	// exception that keeps the rule off.
	//
	// The target is TRACKED (gates/D0/fixtures/g99-synthetic-target.txt) so the mutation shows up in
	// `git diff HEAD` and `restore_tree` puts it back, exactly as for every other mutant in the tree. The
	// script asserts its own anchor and its own landing, because a synthetic mutant that silently did
	// nothing would recreate the thing it exists to stop.
	synthetic := "#!/bin/sh\n" +
		"set -eu\n" +
		"f=\"gates/D0/fixtures/g99-synthetic-target.txt\"\n" +
		"[ -f \"$f\" ] || { echo \"g99-synthetic: $f missing\" >&2; exit 1; }\n" +
		"grep -q 'UNMUTATED' \"$f\" || { echo \"g99-synthetic: anchor absent — the target is already mutated\" >&2; exit 1; }\n" +
		"perl -pi -e 's/UNMUTATED/MUTATED-BY-G99/' \"$f\"\n" +
		"grep -q 'MUTATED-BY-G99' \"$f\" || { echo \"g99-synthetic: the mutation did not land\" >&2; exit 1; }\n" +
		"exit 0\n"
	if err := os.WriteFile(filepath.Join(mutDir, "g99-synthetic.sh"), []byte(synthetic), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err = runAllowFail(t, root, "sh", runner, "--verify-coverage", rel)
	if err != nil {
		t.Fatalf("G0.3b FAILED: verify-coverage reported a gate uncovered even though g99 now has a "+
			"recorded mutant. A runner that reports MISSING no matter what is as useless as a rule that "+
			"rejects everything.\n%s", out)
	}
	if strings.Contains(strings.ToUpper(out), "MISSING") {
		t.Fatalf("G0.3b FAILED: verify-coverage still said MISSING after the mutant was added.\n%s", out)
	}
}
