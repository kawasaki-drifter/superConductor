//go:build gate

// G0.14 — the verdict's membership BACKSTOP must observe that the meta-gate RAN, not trust an exit code.
//
// OPEN-FINDINGS 24TRIP-P19 (prover 150). r120 made the `tripwire` verdict carry the membership meta-gate
// G0.10 by calling `scripts/tripwire-membership.sh` coupled to `exit 1` (G0.13). That closed the asymmetric
// obs-line deletion — Case C — but the backstop itself trusts a PROXY: `go test -run PATTERN` matching NO
// test EXITS 0. That is 24TRIP-P6, the defect this whole meta-gate arc began with, reborn in the far end of
// its own fix. MEASURED by the prover: `go test -tags gate -run 'TestG10_NoSuchTestNameXYZ' ./gates/D0/` →
// `ok … [no tests to run]`, EXIT 0. So if `TestG10_EverySection3TripwireHasALine` ever fails to RESOLVE —
// an incomplete rename, a move behind another build tag, a deletion — the backstop passes VACUOUSLY and the
// verdict certifies a round in which membership was never checked.
//
// WHY IT IS NOT LIVE TODAY, AND WHY THAT IS NOT SAFETY. What actually catches a vanished `TestG10…` today is
// the `meta-gate-membership` obs line's `observe.sh` RUN COUNT — the one line REVIEW-r120's HOLE 2 calls
// "redundant". The prover measured both halves on the real recipe: rename the test but KEEP the obs line →
// `just tripwire` EXIT 1 (`0 ran, 0 skipped, 1 declared`) while the backstop, the same round, was blind;
// rename the test AND delete the obs line (keeping its `declaredIndex` entry) → `just tripwire` EXIT 0
// `deterministic subset GREEN`, membership silently retired for EVERY tripwire. Both steps are ordinary
// good-faith edits — removing a line a review called redundant, and an incomplete rename — and neither is a
// frozen-gate edit. The two G0.10 runs are COMPLEMENTARY, not redundant: the backstop covers
// obs-line-deleted, the obs line covers TestG10-did-not-run. HOLE 2 was wrong in the dangerous direction.
//
// WHY G0.13 CANNOT SEE IT. G0.13's `backstopProblems` checks that the script's executable lines CONTAIN the
// constant `membershipTest` — script text against the gate's own constant, a self-consistent pair that says
// nothing about whether a test of that name exists. Under the rename, G0.13 stays GREEN (the renamed
// function runs perfectly well under its new name), so the whole silent state is clean at `just gates` too.
// The four r120 mutants certify that scanner over recipe and script TEXT; none asserts the referenced test
// RESOLVES to a running function. G0.11 checks exactly this binding — but only for obs LINES, and the
// backstop is not an obs line. It is the one membership-carrying run with no per-round referent check.
//
// WHAT THIS GATE ASSERTS, AND WHY BY EXECUTION. The property is remedy (A) from the finding: the backstop
// must fail when the meta-gate DID NOT RUN. A text scan for a run-count guard would be another proxy — the
// same class of check that produced the defect — so this gate RUNS the backstop, twice:
//
//   - CONTROL: the script exactly as it ships must exit 0. This is the half that makes the other half mean
//     something (`gates/README.md`: a backstop that always fails passes "reds when the test is missing").
//     It also gives the referent check remedy (B) would give: if `TestG10_EverySection3TripwireHasALine` is
//     renamed or deleted in the tree, the control run reds HERE, at `just gates`.
//   - PROBE: a byte-copy of the script with the membership test name replaced by a name that resolves to
//     nothing — the incomplete rename, reproduced — must exit NON-ZERO. At HEAD it exits 0, which is the
//     finding, and this gate is RED until the backstop counts the run.
//
// The probe mutates a COPY in a temp dir and never touches the tree, so this gate leaves the worktree
// byte-clean. Both runs are scoped `-run TestG10…` selections inside the copied script: they do not drive
// gates/D0's tree-mutating TestG03c (the gatesD0-test-makes-commits hazard).
//
// NOT A PER-ROUND TRIPWIRE, DELIBERATELY, AND FOR THE SAME REASON G0.13 IS NOT. This is a frozen ACCEPTANCE
// gate asserting a structural property of the backstop, adding no `obs` line and no `declaredIndex` entry.
// A per-round carrier watching the backstop would itself be an unobserved gates/D0 meta-gate needing a
// watcher — the tower r118/r119 refused. The finding says the same: P19 is "a small robustness gap in the
// fix's far end, NOT another tower level."
package d0

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// probeTest is a name chosen to resolve to NOTHING in ./gates/D0/. It is the incomplete rename in one
// token: `-run` on it selects no test, and `go test` reports `ok … [no tests to run]` with exit 0.
const probeTest = "TestG10_ThisNameResolvesToNoTestG14Probe"

// runBackstop runs a membership-backstop script from the repo root and returns its exit code and combined
// output. It reports the exit code rather than an error because the exit code IS the subject: this gate is
// about a script whose exit code lies.
func runBackstop(t *testing.T, root, script string) (int, string) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("G0.14 FAILED: no `bash` on PATH to run the membership backstop with: %v\n"+
			"The verdict invokes this script as `bash scripts/tripwire-membership.sh`; a host that cannot\n"+
			"run it cannot judge it, and a SKIP here would be a gate that disappears on the machine that\n"+
			"needs it (docs/06 never-fired vs working).", err)
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Fatalf("G0.14 FAILED: no `go` on PATH; the backstop's own run cannot be exercised: %v", err)
	}
	cmd := exec.Command(bash, script)
	cmd.Dir = root // the script's `./gates/D0/` is relative to the repo root, as in the verdict
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("G0.14 FAILED: could not execute %s: %v", script, err)
		}
	}
	return code, string(out)
}

func TestG14_MembershipBackstopObservesTheRun(t *testing.T) {
	root := repoRoot(t)
	scriptPath := filepath.Join(root, backstopScript)
	src, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("G0.14 FAILED: no `%s` to judge — the membership backstop the verdict calls is missing: %v",
			backstopScript, err)
	}

	// --- Half one, the CONTROL: the backstop as it ships must SUCCEED. Without this, "the backstop reds
	// when the meta-gate does not run" is satisfied by a backstop that reds always, and the round could
	// never go green — a gate must not accept the mirror-image defect it exists to reject. This half is
	// also the referent check: it reds if `membershipTest` no longer names a test in ./gates/D0/. ---------
	code, out := runBackstop(t, root, scriptPath)
	if code != 0 {
		t.Fatalf("G0.14 FAILED (control): `bash %s` exited %d from the repo root, so the tripwire verdict\n"+
			"cannot go green at all. Either the membership meta-gate %s is genuinely red, or it no longer\n"+
			"resolves to a test in ./gates/D0/, or the backstop is broken. Output:\n\n%s",
			backstopScript, code, membershipTest, out)
	}

	// --- Half two, the FINDING: a backstop whose selected test resolves to nothing must NOT report
	// success. The probe is the incomplete rename reproduced on a COPY — the tree is untouched. -----------
	probe := strings.ReplaceAll(string(src), membershipTest, probeTest)
	if probe == string(src) {
		t.Fatalf("G0.14 FAILED: `%s` does not mention `%s` anywhere, so the probe could not substitute an\n"+
			"unresolvable test name. The backstop selects some other test (or none): G0.13's\n"+
			"backstopProblems is the gate for that, and this one cannot judge a script it cannot probe.",
			backstopScript, membershipTest)
	}
	if strings.Contains(probe, membershipTest) {
		t.Fatalf("G0.14 FAILED: the probe substitution left `%s` in the copied script — the mutation did not\n"+
			"take, and a probe that does not probe reports success over the defect (docs/04 #3).", membershipTest)
	}
	probePath := filepath.Join(t.TempDir(), "tripwire-membership-probe.sh")
	if err := os.WriteFile(probePath, []byte(probe), 0o755); err != nil {
		t.Fatalf("G0.14 FAILED: could not write the probe copy: %v", err)
	}
	code, out = runBackstop(t, root, probePath)
	if code == 0 {
		t.Fatalf("G0.14 FAILED — THE MEMBERSHIP BACKSTOP TRUSTS AN EXIT CODE (24TRIP-P19).\n\n"+
			"A copy of `%s` selecting `%s` — a name that resolves to NO test in ./gates/D0/ — exited 0.\n"+
			"`go test -run PATTERN` matching nothing exits 0 (`ok … [no tests to run]`), so the verdict's\n"+
			"`|| { …; exit 1; }` never fires and the round certifies a membership check that never ran.\n"+
			"An incomplete rename of `%s` is enough; G0.13 stays green through it, because it compares the\n"+
			"script's text to its own constant and never asks whether a test of that name EXISTS.\n\n"+
			"The backstop must assert the meta-gate RAN — count the top-level pass event for the selected\n"+
			"test the way scripts/tripwire-observe.sh does, and exit non-zero on a run count of zero.\n"+
			"See gates/D0/CONTRACT.md's 24TRIP-P19 row.\n\nProbe output:\n\n%s",
			backstopScript, probeTest, membershipTest, out)
	}
}
