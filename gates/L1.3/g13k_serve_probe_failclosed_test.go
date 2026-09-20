//go:build livegate

// Gate G1.3k — run.sh's SERVE PROBE fails closed for a non-serveable caller loadout, observed as an EFFECT.
// OPEN-FINDINGS 24LOADOUT-P3 · 24LOADOUT-P2 (fix b) · docs/00 §3 · docs/04 (timestamp-lie) · CONTRACT.md
//
// 24LOADOUT-P2 (prover round 6): run.sh's honour branch printed "+ superConductor is up." over a box that
// 503s EVERY /v1/ask (a caller SC_LOADOUT whose attested weights aren't resident, or an altered artefact).
// §2.3 (tier bound to the weights) is a SERVE-time act in scd's router, so boot only checks manifest
// STRUCTURE and comes up fine; the lie is "up" that means "will 503". Fix (b) (2b6293a) added step-7b: for a
// HONOURED caller loadout, POST a real /v1/ask and, on a 503, kill scd + tear down .run + die BEFORE the
// banner. That is a fail-closed-TIMING guarantee on a launcher seam.
//
// 24LOADOUT-P3: fix (b) is why G1.3e/G1.3b had to migrate off bootRealStack to bootDirect (their swaps
// 503, so `just run` now dies before they can observe Serve). But that migration DECOUPLES them from run.sh
// — so run.sh's step-7b serve probe, the P2 fix, would have NO livegate witness at all: a future re-drop of
// it (the same rewrite class that dropped SC_LOADOUT at 867a6ea and SCD_BUILD_TAGS, restored 88413f0) would
// red nothing. This gate is that witness. It observes the EFFECT of step-7b at the `just run` boundary:
// a non-serveable caller loadout makes `just run` REFUSE to report the box up (exit != 0, no green banner,
// no surviving .run/address). It boots `just run` RAW (not bootRealStack, which t.Fatalf's on the non-zero
// exit that is exactly this gate's PASS signal) and reads the launcher's own verdict.
//
// It also pins the 503-status coupling builder HOLE 4 names WITHOUT a separate gate: the ONLY way run.sh
// fails closed here is step-7b seeing HTTP 503 for the §2.3 refusal. If a future pipeline returned
// 200-then-an-SSE-error-event for a serve refusal, step-7b's `case 200) proceed` would print the banner and
// exit 0 — and this gate's main observer reds. So "a §2.3-refusing Ask returns 503" is observed as an
// effect here, not asserted over source text (docs/04: never a regex over the source).
//
// Both halves: TestG13k_control boots `just run` with a GENUINE serveable loadout and asserts it DOES report
// up (exit 0, banner, .run/address). Without it, "run.sh refuses" passes vacuously against a run.sh that
// always exits non-zero (a build break, a missing `just`) — the control localises the main observer's PASS
// to the serve-probe's fail-closed reaction, not to run.sh being broken for any reason.
//
// Authored at 24LOADOUT-P3 (REVIEW-24LOADOUT-P3), recorded in the CONTRACT change log. run.sh is the
// builder's; this gate is the reviewer's. Reviewer-authored.
package l13

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// bannerUp is run.sh's green "the box is up" banner (scripts/run.sh, final printf). Its ABSENCE is the
// launcher's honest refusal to report a non-serveable box up; its presence over a 503-box is the P2 lie.
const bannerUp = "superConductor is up"

// runJustRun runs `just run` with the given caller loadout the way bootRealStack does (SC_LOADOUT in env),
// but returns the launcher's raw verdict — exit code + combined output — instead of t.Fatalf'ing on a
// non-zero exit. A non-zero exit is precisely what this gate is here to observe, so it must not be fatal.
func runJustRun(t *testing.T, root, loadout string) (exitCode int, output string) {
	t.Helper()
	cmd := exec.Command("just", "run")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SC_LOADOUT="+loadout, "SC_LIVE=1")
	out, err := cmd.CombinedOutput()
	// Always tear the box down afterwards: on the fail path run.sh already rm -rf'd .run, but the control
	// leaves a live daemon, and a stray daemon would poison the next gate's boot.
	t.Cleanup(func() {
		stop := exec.Command("just", "run-stop")
		stop.Dir = root
		_ = stop.Run()
	})
	if err == nil {
		return 0, string(out)
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), string(out)
	}
	// Could not even launch `just` — that is a setup failure, not a verdict about run.sh's fail-closed.
	t.Fatalf("could not run `just run`: %v\n%s", err, out)
	return -1, string(out)
}

// TestG13k_NonServeableLoadoutFailsClosed — the main observer.
//
// A caller loadout that attests a genuine digest but resolves the tag to DIFFERENT weights (the `ollama cp`
// swap G1.3b/e stage) boots fine (§2.3 is a serve-time act) and 503s every /v1/ask. run.sh's step-7b must
// catch that and REFUSE to report the box up. RED if `just run` exits 0, prints the banner, or leaves a
// surviving .run/address — the 24LOADOUT-P2 lie, or a re-drop of the step-7b serve probe.
func TestG13k_NonServeableLoadoutFailsClosed(t *testing.T) {
	root, loadout := preflight(t)

	const tag = "sc-live-reason:probe-failclosed"
	run(t, "ollama", "cp", "gpt-oss:20b", tag)
	t.Cleanup(func() { _ = exec.Command("ollama", "rm", tag).Run() })

	swap := pointLoadoutAtTag(t, loadout, tag)     // reason-model -> our probe tag, genuine digest kept
	run(t, "ollama", "cp", "llama-guard3:1b", tag) // SWAP: the tag now resolves to different weights → 503 at Serve

	code, out := runJustRun(t, root, swap)

	if code == 0 {
		t.Fatalf("G1.3k FAILED (24LOADOUT-P2/P3): `just run` EXITED 0 for a non-serveable caller loadout — the box "+
			"503s every /v1/ask (attested weights not resident on this box), yet the launcher reported success. That "+
			"is the timestamp-lie the step-7b serve probe exists to prevent. Output:\n%s", out)
	}
	if strings.Contains(out, bannerUp) {
		t.Fatalf("G1.3k FAILED: `just run` printed the %q banner for a box that 503s every /v1/ask. run.sh's "+
			"step-7b must fail CLOSED (kill + tear down + die) BEFORE the banner. Either the serve probe was "+
			"dropped, or a §2.3 refusal stopped surfacing as HTTP 503 (step-7b's `case 200) proceed`). Output:\n%s", bannerUp, out)
	}
	if _, err := os.Stat(filepath.Join(root, ".run", "address")); err == nil {
		t.Fatalf("G1.3k FAILED: .run/address SURVIVES after `just run` on a non-serveable loadout. A box that "+
			"cannot serve must leave no address for the app to discover (docs/04 appliance track: a launcher that "+
			"leaks a broken state is a fake control). Output:\n%s", out)
	}
}

// TestG13k_control_ServeableLoadoutReportsUp — the both-half (non-vacuity control).
//
// The GENUINE, serveable loadout, honoured via SC_LOADOUT, MUST report up: `just run` exits 0, prints the
// banner, and .run/address exists. Without this, the main observer passes vacuously against any run.sh that
// exits non-zero (a build break, a missing `just`, an over-eager probe). GREEN today, which is what proves
// the main observer's PASS localises to the serve-probe catching a NON-serveable loadout — not to run.sh
// being broken.
func TestG13k_control_ServeableLoadoutReportsUp(t *testing.T) {
	root, loadout := preflight(t) // provisioning/loadout.json attests the resident gpt-oss:20b → serves

	code, out := runJustRun(t, root, loadout)

	if code != 0 {
		t.Fatalf("G1.3k control FAILED: `just run` exited %d for the GENUINE serveable loadout. If run.sh cannot "+
			"report up even an honest, resident, verifiable loadout, the main observer above passes vacuously "+
			"(it would red against any run.sh that fails for any reason). Fix this control first. Output:\n%s", code, out)
	}
	if !strings.Contains(out, bannerUp) {
		t.Fatalf("G1.3k control FAILED: `just run` exited 0 for the genuine loadout but did NOT print the %q "+
			"banner — the positive signal the main observer keys its absence on. Output:\n%s", bannerUp, out)
	}
	if _, err := os.Stat(filepath.Join(root, ".run", "address")); err != nil {
		t.Fatalf("G1.3k control FAILED: no .run/address after a successful `just run` on the genuine loadout: %v\n%s", err, out)
	}
}
