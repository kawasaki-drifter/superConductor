//go:build gate

// G0.12 — the FROZEN-LEDGER DELTA DETECTOR must itself be a per-round tripwire.
//
// Authored r116 (2026-08-13) for OPEN-FINDINGS `24TRIP-P16` (MED, REVIEWER lane), Property 1 (observability).
// GATE-FIRST: RED at HEAD, before the tripwire selection is fixed.
//
// WHAT IS DOWN, MEASURED (RUN). `TestA03Ledger_TheStandingSetIsFrozen` (gates/antipattern) is the project's
// `24SPILL-P21` detector: it reds when a tracked export silently loses its only production caller — the
// one-line `cmd/scd` change that compiles, leaves 64 of 65 exam packages `ok`, and restores a closed HIGH.
// It is the meta-tripwire that guards the OTHER tripwires (the seal wiring `24WIRE-P1`, the injection guard
// `24INJ-P1`) against being un-called. And it is observed by NOTHING per round:
//   - `just gates` runs the whole `./gates/antipattern/` package, which is permanently FAIL by design
//     (`TestA03_NoTestOnlyExports`, the governance-precedes-consumer census). A delta going red is camouflaged
//     behind that baseline red — a reader cannot tell "the always-red census" from "the frozen set moved".
//   - `just tripwire` (24TRIP-P2's de-camouflage) selects "every one but A03" (justfile:206). MEASURED:
//     `grep -c A03Ledger scripts/tripwire-observe.sh justfile` = 0, 0; `just tripwire` = exit 0 GREEN while
//     `TestA03Ledger_TheStandingSetIsFrozen` = RED. The green-lie detector has a green-lie of its own. A03
//     has two tests of OPPOSITE polarity; excluding "all A03" by name dropped the one that carries a signal.
//
// THE FIX THIS GATE REQUIRES (24TRIP-P16 Property 1). Select the frozen-ledger test into the tripwire recipe
// the way A04 already is — a dedicated `obs --run 'TestA03Ledger_TheStandingSetIsFrozen' --pkg
// ./gates/antipattern/` line. A `-run`-isolated selection ESCAPES the permanent-red baseline (only the named
// test runs, `TestA03_NoTestOnlyExports` does not), so its exit code tracks the ledger's own verdict. That is
// the exact mechanism A04/A01/A02/A05 use to be observed from inside a package whose whole-package verdict is
// FAIL. (Landing that line also forces a `declaredIndex` entry in g10 — G0.10 enforces recipe<->declaration.)
//
// BOTH HALVES.
//   - Half A (REGISTRATION — RED at HEAD): the executed `tripwire` block makes an observation whose `--run`
//     is exactly `TestA03Ledger_TheStandingSetIsFrozen` on `./gates/antipattern/`, `--want 1`, unconditional,
//     and NOT `--skip unreachable`. The presence of that obs call IS the round observing the detector; a
//     conditional or unreachable-skipped line would turn the delta into an exit-0 non-observation, so those
//     escape hatches are closed here. Read with G0.10's own recipe scanner (`observedIndex`), not a grep.
//   - Half B (TEETH — proves the requirement is meaningful, RUN): the `-run` selection genuinely
//     de-camouflages. (1) A04 selected alone greens through the baseline-FAIL package. (2) the whole package
//     is genuinely FAIL (the camouflage is real — Half A is not busywork). (3) the observer script, given the
//     ledger selection, TRACKS the ledger test's own verdict rather than masking it behind the baseline.
//
// A frozen gate. Retiring this observation edits `declaredIndex` and this file with a recorded reason
// (gates/D0/CONTRACT.md change log), not a justfile edit — the same bound G0.10 places on every tripwire.

package d0

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	frozenLedgerRun = "TestA03Ledger_TheStandingSetIsFrozen"
	antipatternPkg  = "./gates/antipattern/"
)

func TestG12_FrozenLedgerDeltaDetectorIsCarried(t *testing.T) {
	root := repoRoot(t)

	// --- Half A: the recipe registers the observation. ------------------------------------------------
	b, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatalf("G0.12 FAILED: no justfile: %v", err)
	}
	recipe := justRecipe(t, string(b), "tripwire")
	if recipe == "" {
		t.Fatal("G0.12 FAILED: no `tripwire` recipe in the justfile — there is no per-round block for the\n" +
			"frozen-ledger delta detector to be carried by.")
	}

	var carrier *declaredObs
	for _, o := range observedIndex(recipe) {
		if o.run == frozenLedgerRun && o.pkg == antipatternPkg {
			oo := o
			carrier = &oo
			break
		}
	}
	if carrier == nil {
		t.Fatalf("G0.12 FAILED — the `tripwire` recipe makes NO observation of `%s` on `%s`.\n\n"+
			"That test is the 24SPILL-P21 frozen-ledger delta detector — the meta-tripwire that reds when a\n"+
			"tracked export silently loses its only production caller (the seal wiring, the injection guard).\n"+
			"`just gates` cannot surface it (the whole antipattern package is FAIL by design and camouflages\n"+
			"the delta), and `just tripwire` excludes it (\"every one but A03\"). So a caller-removal delta\n"+
			"reds the ledger while every routine run stays green — MEASURED to have ridden 33 commits unseen\n"+
			"(OPEN-FINDINGS 24TRIP-P16).\n\n"+
			"Add a dedicated line — `obs --label \"...\" --want 1 --run '%s' --pkg %s` — exactly as A04 is\n"+
			"selected out of the same baseline-FAIL package, and declare it in g10's `declaredIndex`.",
			frozenLedgerRun, antipatternPkg, frozenLedgerRun, antipatternPkg)
	}
	if carrier.want != 1 {
		t.Errorf("G0.12 FAILED — the frozen-ledger observation declares `--want %d`; it selects exactly one\n"+
			"test and must declare 1, or the count stops being a claim about what ran.", carrier.want)
	}
	if carrier.cond {
		t.Errorf("G0.12 FAILED — the frozen-ledger observation sits inside a shell conditional, so the round\n"+
			"may not make it at all. The delta detector must red `just tripwire` every round; a conditional\n"+
			"carrier is a silent non-observation (the 24SEAL-P4 shape).")
	}
	if carrier.skip == "unreachable" {
		t.Errorf("G0.12 FAILED — the frozen-ledger observation carries `--skip unreachable`, which turns a RED\n"+
			"into an exit-0 UNREACHABLE. This tripwire needs no host capability (no hdiutil, no Enclave); it is\n"+
			"a pure `go test`. `--skip unreachable` here is the escape hatch 24SEAL-P4 named, defeating the fix.")
	}

	// --- Half B: the `-run` selection genuinely de-camouflages, and the observer tracks the verdict. ---
	//
	// These three facts are what make Half A's requirement meaningful rather than a magic string: a
	// dedicated `-run` line is the ONLY way to observe a live signal from inside a package whose
	// whole-package verdict is permanently FAIL.

	// (1) A04 selected alone greens through the baseline-FAIL package — the `-run` isolation works.
	if rc := goTestRC(t, root, "TestA04_NoFakeControls", antipatternPkg); rc != 0 {
		t.Errorf("G0.12 FAILED (teeth 1) — `go test -run TestA04_NoFakeControls %s` exited %d, expected 0.\n"+
			"If a green antipattern test cannot green when selected alone, the de-camouflage mechanism this\n"+
			"gate requires does not work and Half A is asking for something that cannot carry a signal.",
			antipatternPkg, rc)
	}

	// (2) the whole package is genuinely FAIL — the camouflage Half A works around is real.
	if rc := goTestRC(t, root, "", antipatternPkg); rc == 0 {
		t.Errorf("G0.12 FAILED (teeth 2) — the whole `%s` package exited 0. It is supposed to be permanently\n"+
			"FAIL by design (TestA03_NoTestOnlyExports). If it greens, the premise of this gate — that a delta\n"+
			"is camouflaged behind a baseline red — no longer holds and this gate needs re-examination.",
			antipatternPkg)
	}

	// (3) the observer script, given the ledger selection, TRACKS the ledger test's own verdict — it does
	//     not mask the delta behind the package baseline. Robust across the census fix: at HEAD both are red
	//     (false positive), after the fix both are green; the observer must agree with the test either way.
	ledgerRC := goTestRC(t, root, frozenLedgerRun, antipatternPkg)
	obsRC := observerRC(t, root, frozenLedgerRun, antipatternPkg)
	if (obsRC == 0) != (ledgerRC == 0) {
		t.Errorf("G0.12 FAILED (teeth 3) — the observer's verdict does not track the frozen-ledger test's.\n"+
			"`go test -run %s %s` exited %d (%s); the observer over the same selection exited %d (%s).\n"+
			"If they disagree, the observer is masking the delta behind the always-red package baseline — the\n"+
			"exact failure that would make the carrier line green over a real caller-removal.",
			frozenLedgerRun, antipatternPkg, ledgerRC, greenRed(ledgerRC), obsRC, greenRed(obsRC))
	}
}

// goTestRC runs `go test -tags gate -count=1 [-run pat] pkg` from root and returns the process exit code
// (0 green, non-zero red). A run pattern of "" runs the whole package. It NEVER selects a test that drives
// the mutant runner — the ledger/A04/census tests are pure and commit nothing.
func goTestRC(t *testing.T, root, pat, pkg string) int {
	t.Helper()
	args := []string{"test", "-tags", "gate", "-count=1"}
	if pat != "" {
		args = append(args, "-run", pat)
	}
	args = append(args, pkg)
	return runRC(t, root, "go", args...)
}

// observerRC runs the real tripwire observer over one selection and returns its exit code. This is the
// script the `tripwire` recipe calls; running it directly proves what that recipe line would do.
func observerRC(t *testing.T, root, pat, pkg string) int {
	t.Helper()
	return runRC(t, root, "bash", "scripts/tripwire-observe.sh",
		"--label", "frozen-ledger-delta (G0.12 teeth)", "--want", "1", "--run", pat, "--pkg", pkg)
}

func runRC(t *testing.T, root, name string, args ...string) int {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	t.Fatalf("G0.12: could not run `%s %s`: %v\n%s", name, strings.Join(args, " "), err, out)
	return -1
}

func greenRed(rc int) string {
	if rc == 0 {
		return "green"
	}
	return "red"
}
