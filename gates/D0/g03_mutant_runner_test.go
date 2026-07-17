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

// G0.3b — a gate with no recorded mutant is not done.
//
// Mutants are written by the REVIEWER at acceptance, against the now-existing implementation
// (docs/03-METHOD.md §3) — so an empty mutants/ is CORRECT before the gates go green, and a
// hard stop after. This asserts the runner enforces that rather than shrugging.
func TestG03b_GateWithoutMutantIsNotDone(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")

	out, err := runAllowFail(t, root, "sh", runner, "--verify-coverage", "gates/D0")
	if err == nil && !strings.Contains(strings.ToUpper(out), "MISSING") {
		t.Fatalf("G0.3b FAILED: the runner reported full mutant coverage for gates/D0, but not every "+
			"gate has a recorded mutant. A gate with no recorded RED mutant does not count — it is the "+
			"difference between green and done.\n%s", out)
	}
}
