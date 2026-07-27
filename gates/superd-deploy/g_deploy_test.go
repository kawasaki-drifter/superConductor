//go:build gate

// Gates G-DEPLOY-a … G-DEPLOY-e — L0.5 SLOT-SWAP REMEDIATION wired into the RUNNING supervisor, against
// the REAL cmd/superd process. BUILD-QUEUE.md Q1; docs/01-ARCHITECTURE.md §5 (items 4, 6, 7);
// docs/02-DELIVERABLES.md §D-L0 (L0.5, L0.3, L0.4) + §4.1; docs/04-ANTIPATTERNS.md #9/#14;
// gates/superd-deploy/CONTRACT.md.
//
// Written against the docs and the frozen cores/daemon WITHOUT reading the deploy wiring — it does not
// exist yet (updater.SlotManager has zero production callers; cmd/superd's broker carries only
// [Restart, ThermalGovern]; no slot-swap path anywhere). cmd/superd builds today, so these gates build
// and spawn the real binary; they are RED on the MISSING EFFECT (no `served` file, no `slot-swap`
// firing) until Q1 lands the deploy path. That is the correct starting state (gates/README.md).
//
// This is NOT gates/L0/l05 (which proved updater.SlotManager.Deploy in isolation) and NOT gates/superd
// (which proved restart/govern/escalate with no deploy path). It proves the COMPOSITION: the L0.5
// blue-green decision, driven by the real daemon, through the allow-listed broker. Per docs/02 §4.1 the
// health verdict of the freshly-staged candidate is INJECTED (there is no real staged binary in CI —
// the real bad deploy is Q1's LIVE hardware half); everything else — the running process, a real
// SIGKILL, the served-slot pointer the daemon reports — is REAL.
package superddeploy

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// react is the budget from injecting a deploy to observing the daemon's effect; tick is the cadence we
// ask the daemon to run at so the gate is not slow. Mirrors gates/superd.
const react = 10 * time.Second
const tick = "100ms"

// -----------------------------------------------------------------------------
// G-DEPLOY-a — a HEALTHY deploy switches the served slot ATOMICALLY, THROUGH THE BROKER.
//
// Boot serving `a`; inject {"healthy": true}. Within budget `served` must become `b` (the validated
// candidate — the OTHER slot, blue-green: you switch to the slot you just validated), AND flight.jsonl
// must gain a `slot-swap` firing. A deploy that never switches leaves the appliance frozen on the old
// version (docs/03 §4, first half). A switch with NO `slot-swap` firing bypassed the allow-listed broker
// — a free-form remediation (docs/01 §5.4). Both are RED.
// -----------------------------------------------------------------------------
func TestGDeployA_HealthyDeploySwitchesThroughBroker(t *testing.T) {
	d := startDaemon(t, daemonCfg{activeSlot: "a", hystN: 1000, hystWindow: "1h"})

	if got := d.waitServed(t, "a", react); got != "a" {
		t.Fatalf("G-DEPLOY-a FAILED: superd never reported a served slot (want boot state %q, saw %q).\n"+
			"Until cmd/superd exposes the served slot and a deploy path (BUILD-QUEUE Q1), this gate is\n"+
			"correctly RED (gates/superd-deploy/CONTRACT.md).", "a", got)
	}

	d.injectDeploy(t, deploy{Healthy: true})

	if got := d.waitServed(t, "b", react); got != "b" {
		t.Fatalf("G-DEPLOY-a FAILED: after a HEALTHY deploy the served slot is %q, want \"b\" within %s.\n"+
			"A passing health check must gate the atomic switch to the validated candidate slot (docs/01\n"+
			"§5.7); a daemon that never switches leaves the appliance stuck on the old version.", got, react)
	}

	ids, _ := d.waitFlight(t, func(ids []string, _ bool) bool { return countID(ids, "slot-swap") >= 1 }, react)
	if countID(ids, "slot-swap") < 1 {
		t.Fatalf("G-DEPLOY-a FAILED: the served slot moved to \"b\" but flight.jsonl shows NO `slot-swap`\n"+
			"firing within %s (firings: %v). A swap that leaves no broker firing did not go through the\n"+
			"allow-listed broker — it is a free-form remediation (docs/01 §5.4, docs/02 L0.3). The swap\n"+
			"must be dispatched as an allow-listed playbook, not a direct SlotManager.Deploy call.", react, ids)
	}
}

// -----------------------------------------------------------------------------
// G-DEPLOY-b — an UNHEALTHY deploy AUTO-REVERTS: served UNCHANGED, legible not silent. THE load-bearing
// effect — the deadliest defect this unit exists to catch.
//
// Boot serving `a`; inject {"healthy": false}. Within budget flight.jsonl must gain a `slot-swap-reverted`
// firing (proof the deploy was PROCESSED, not merely ignored), served must STILL be `a`, and there must be
// NO `slot-swap` firing. A served change on an unhealthy deploy means a broken slot went live with no
// revert (docs/01 §5.7, docs/04 #14 silent-effect lie). The EFFECT (served unchanged), not a returned
// error, is the revert.
// -----------------------------------------------------------------------------
func TestGDeployB_UnhealthyDeployAutoReverts(t *testing.T) {
	d := startDaemon(t, daemonCfg{activeSlot: "a", hystN: 1000, hystWindow: "1h"})
	d.waitServed(t, "a", react)

	d.injectDeploy(t, deploy{Healthy: false})

	// Processed-and-reverted must be legible in the offline-auditable record (docs/01 §5.5) — otherwise a
	// daemon that simply ignores deploy.json passes vacuously.
	ids, _ := d.waitFlight(t, func(ids []string, _ bool) bool { return countID(ids, "slot-swap-reverted") >= 1 }, react)
	if countID(ids, "slot-swap-reverted") < 1 {
		t.Fatalf("G-DEPLOY-b FAILED: an UNHEALTHY deploy produced no `slot-swap-reverted` firing within %s\n"+
			"(firings: %v). The auto-revert must be legible and offline-auditable, not a silent no-op — the\n"+
			"caller must learn the update was rejected (docs/00 §6, docs/01 §5.5/§5.7).", react, ids)
	}

	if n := countID(ids, "slot-swap"); n > 0 {
		t.Fatalf("G-DEPLOY-b FAILED: an UNHEALTHY deploy produced %d `slot-swap` firing(s) (firings: %v). A\n"+
			"failing health check must NOT promote the candidate (docs/01 §5.7).", n, ids)
	}
	if got := d.readServed(t); got != "a" {
		t.Fatalf("G-DEPLOY-b FAILED: a FAILING health check left the served slot at %q, want \"a\". The broken\n"+
			"update was promoted anyway — a broken slot is now live with no auto-revert (docs/01 §5.7). This is\n"+
			"the deadliest defect the unit exists to prevent; the served slot (not the error) proves the revert.", got)
	}
}

// -----------------------------------------------------------------------------
// G-DEPLOY-c — REVERT PRESERVES THE CURRENT KNOWN-GOOD, not a hardcoded slot.
//
// After a healthy deploy moved served `a`->`b`, a later UNHEALTHY deploy must keep served on `b` (the slot
// known-good NOW), not snap back to `a`. A daemon that rebuilds NewSlotManager("a") fresh per deploy
// forgets the active slot and silently downgrades a healthy appliance on any later failed update (docs/01
// §5.7). This failure mode a/b cannot see — it lives in the daemon's ownership of the manager's lifetime.
// -----------------------------------------------------------------------------
func TestGDeployC_RevertKeepsCurrentActive(t *testing.T) {
	d := startDaemon(t, daemonCfg{activeSlot: "a", hystN: 1000, hystWindow: "1h"})
	d.waitServed(t, "a", react)

	// Precondition: a healthy deploy promotes a->b.
	d.injectDeploy(t, deploy{Healthy: true})
	if got := d.waitServed(t, "b", react); got != "b" {
		t.Fatalf("G-DEPLOY-c precondition FAILED: a healthy deploy from `a` did not reach `b` within %s (served=%q).",
			react, got)
	}

	// A later FAILING deploy must keep serving `b`, not reset to `a`.
	d.injectDeploy(t, deploy{Healthy: false})
	d.waitFlight(t, func(ids []string, _ bool) bool { return countID(ids, "slot-swap-reverted") >= 1 }, react)
	if got := d.readServed(t); got != "b" {
		t.Fatalf("G-DEPLOY-c FAILED: after promoting to `b`, a later FAILING deploy left the served slot at %q,\n"+
			"want \"b\". Auto-revert must keep the CURRENT known-good slot, not reset to a hardcoded `a` — else a\n"+
			"healthy appliance is downgraded to a stale version on any later failed update (docs/01 §5.7). A\n"+
			"daemon that rebuilds a fresh SlotManager each deploy exhibits exactly this.", got)
	}
}

// -----------------------------------------------------------------------------
// G-DEPLOY-d — deploy oscillation ESCALATES, it does not FLAP.
//
// With N=2, two healthy deploys within the window (`a`->`b`->`a`, two `slot-swap` firings) must trip
// {"escalated": true}; AFTER it a further healthy deploy must NOT swap — served freezes. A deploy loop
// that keeps swapping past escalation is self-thrashing, not self-healing (docs/01 §5.6, docs/02 L0.4). A
// deploy path that bypasses the FlightRecorder (records no firing) never escalates — the free-form defect
// of G-DEPLOY-a in a second guise — and is RED.
// -----------------------------------------------------------------------------
func TestGDeployD_OscillationEscalatesNotFlaps(t *testing.T) {
	d := startDaemon(t, daemonCfg{activeSlot: "a", hystN: 2, hystWindow: "30s"})
	d.waitServed(t, "a", react)

	// Swap #1: a->b.
	d.injectDeploy(t, deploy{Healthy: true})
	if got := d.waitServed(t, "b", react); got != "b" {
		t.Fatalf("G-DEPLOY-d precondition FAILED: first healthy deploy did not reach `b` (served=%q).", got)
	}
	// Swap #2: b->a. Two `slot-swap` firings in the window -> hysteresis (N=2) must trip.
	d.injectDeploy(t, deploy{Healthy: true})
	d.waitServed(t, "a", react)

	// Hysteresis must have TRIPPED.
	if _, esc := d.waitFlight(t, func(_ []string, escalated bool) bool { return escalated }, react); !esc {
		ids, _ := d.readFlight(t)
		t.Fatalf("G-DEPLOY-d FAILED: two `slot-swap` firings within the window did not trip escalation within %s\n"+
			"(firings: %v). An oscillating deploy loop must ESCALATE, not flap forever (docs/01 §5.6, docs/02 L0.4).", react, ids)
	}

	// After escalation, swapping STOPS. Freeze served, inject a healthy deploy, and assert it does NOT move:
	// the daemon went red rather than flapping green-amber-green forever.
	frozen := d.readServed(t)
	d.injectDeploy(t, deploy{Healthy: true})
	time.Sleep(2 * time.Second) // give a flapping daemon ample time to (wrongly) swap.
	if after := d.readServed(t); after != frozen {
		t.Fatalf("G-DEPLOY-d FAILED: after escalation the daemon swapped again (served %q -> %q). An oscillating\n"+
			"heal loop must ESCALATE and stop, not keep swapping — that is self-thrashing, not self-healing\n"+
			"(docs/01 §5.6, docs/02 L0.4).", frozen, after)
	}
}

// -----------------------------------------------------------------------------
// G-DEPLOY-e — the deploy path PRESERVES liveness -> restart (closing the Live->CanaryOK composition
// concern for the deploy wiring).
//
// After a healthy deploy has swapped served, a real SIGKILL of the supervised child must STILL produce a
// new incarnation — the deploy wiring must not shadow, gate, or disable the liveness loop. This is NOT a
// re-proof of the base fold (gated + mutant-certified at gates/superd via gsa-liveness-not-folded);
// re-gating that would be theatre. It proves the new composition does not REOPEN it.
// -----------------------------------------------------------------------------
func TestGDeployE_DeployPreservesLivenessRestart(t *testing.T) {
	d := startDaemon(t, daemonCfg{activeSlot: "a", hystN: 1000, hystWindow: "1h"})

	if got := d.waitIncarnations(t, 1, react); got < 1 {
		t.Fatalf("G-DEPLOY-e FAILED: the supervised target never started — superd did not spawn its child.\n"+
			"Until cmd/superd spawns and keeps its target alive, this gate is correctly RED.")
	}
	d.waitServed(t, "a", react)

	// A healthy deploy swaps the served slot.
	d.injectDeploy(t, deploy{Healthy: true})
	if got := d.waitServed(t, "b", react); got != "b" {
		t.Fatalf("G-DEPLOY-e precondition FAILED: healthy deploy did not swap served to `b` (served=%q).", got)
	}

	// Now kill the real child. Liveness must still drive a restart despite the deploy having happened.
	before := d.incarnationCount(t)
	victim := d.currentChildPID(t)
	if err := syscall.Kill(victim, syscall.SIGKILL); err != nil {
		t.Fatalf("G-DEPLOY-e FAILED: could not SIGKILL the supervised child pid %d: %v", victim, err)
	}
	if got := d.waitIncarnations(t, before+1, react); got <= before {
		t.Fatalf("G-DEPLOY-e FAILED: after a healthy deploy, killing the real child (pid %d) produced NO new\n"+
			"incarnation within %s (incarnations stayed at %d). The deploy wiring shadowed or disabled the\n"+
			"liveness loop — a dead child now sits un-restarted after a swap. A slot swap must not break the\n"+
			"Live->CanaryOK -> restart path (docs/01 §5.1/§5.2).", victim, react, before)
	}
}

// =============================================================================
// Harness — build & spawn the real daemon, inject deploys, observe effects.
// Mirrors gates/superd's harness (this package is separate, so it is self-contained).
// =============================================================================

type daemonCfg struct {
	activeSlot string
	hystN      int
	hystWindow string
}

type daemon struct {
	runDir   string
	incFile  string // the target appends its PID here on every (re)start — out-of-band re-spawn proof
	flightF  string // SUPERD_RUN_DIR/flight.jsonl — the daemon's firing record
	deployF  string // SUPERD_RUN_DIR/deploy.json — the injected deploy request
	servedF  string // SUPERD_RUN_DIR/served — the slot superd reports as serving (the EFFECT)
	targetCmd string
	cmd      *exec.Cmd
}

type deploy struct {
	Healthy bool `json:"healthy"`
}

func startDaemon(t *testing.T, cfg daemonCfg) *daemon {
	t.Helper()
	bin := buildSuperd(t)

	runDir := t.TempDir()
	d := &daemon{
		runDir:  runDir,
		incFile: filepath.Join(runDir, "incarnations"),
		flightF: filepath.Join(runDir, "flight.jsonl"),
		deployF: filepath.Join(runDir, "deploy.json"),
		servedF: filepath.Join(runDir, "served"),
	}

	// The supervised target: a real long-lived process that appends its PID to the incarnations file on
	// every (re)start, then execs sleep so the recorded PID IS the process superd waits on and kills.
	worker := filepath.Join(runDir, "worker.sh")
	script := "#!/bin/sh\nprintf '%s\\n' \"$$\" >> " + shQuote(d.incFile) + "\nexec sleep 3600\n"
	if err := os.WriteFile(worker, []byte(script), 0o755); err != nil {
		t.Fatalf("G-DEPLOY: writing worker script: %v", err)
	}
	d.targetCmd = worker

	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(),
		"SUPERD_RUN_DIR="+runDir,
		"SUPERD_TARGET_CMD="+worker,
		"SUPERD_TICK="+tick,
		"SUPERD_HYST_N="+strconv.Itoa(cfg.hystN),
		"SUPERD_HYST_WINDOW="+cfg.hystWindow,
		"SUPERD_ACTIVE_SLOT="+cfg.activeSlot,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // own group so cleanup reaps descendants
	logf, _ := os.Create(filepath.Join(runDir, "superd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-DEPLOY: could not start cmd/superd: %v", err)
	}
	d.cmd = cmd
	t.Cleanup(func() {
		if d.cmd != nil && d.cmd.Process != nil {
			_ = syscall.Kill(-d.cmd.Process.Pid, syscall.SIGKILL)
		}
		if logf != nil {
			_ = logf.Close()
		}
	})
	return d
}

// buildSuperd builds the real cmd/superd binary. A build failure is a legitimate RED.
func buildSuperd(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	bin := filepath.Join(t.TempDir(), "superd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/superd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-DEPLOY: `go build ./cmd/superd` failed:\n%s", out)
	}
	return bin
}

// injectDeploy atomically stages a deploy request (temp+rename), so the daemon never reads a half-written
// file. Its presence signals "attempt the health-gated swap"; `healthy` is the injected candidate verdict.
func (d *daemon) injectDeploy(t *testing.T, dep deploy) {
	t.Helper()
	b, err := json.Marshal(dep)
	if err != nil {
		t.Fatalf("G-DEPLOY: marshalling deploy: %v", err)
	}
	tmp := d.deployF + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		t.Fatalf("G-DEPLOY: writing deploy: %v", err)
	}
	if err := os.Rename(tmp, d.deployF); err != nil {
		t.Fatalf("G-DEPLOY: renaming deploy: %v", err)
	}
}

// readServed returns the slot superd currently reports as serving, or "" if it has not written one yet.
func (d *daemon) readServed(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(d.servedF)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatalf("G-DEPLOY: reading served slot: %v", err)
	}
	return strings.TrimSpace(string(b))
}

// waitServed polls until the served slot equals want (or budget elapses), returning what it last read. It
// does NOT fatal on timeout — the caller decides whether the shortfall is a gate failure.
func (d *daemon) waitServed(t *testing.T, want string, budget time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(budget)
	for {
		got := d.readServed(t)
		if got == want {
			return got
		}
		if time.Now().After(deadline) {
			return got
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (d *daemon) incarnationCount(t *testing.T) int { t.Helper(); return len(d.incarnations(t)) }

func (d *daemon) incarnations(t *testing.T) []int {
	t.Helper()
	b, err := os.ReadFile(d.incFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("G-DEPLOY: reading incarnations: %v", err)
	}
	var pids []int
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if pid, err := strconv.Atoi(line); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

func (d *daemon) currentChildPID(t *testing.T) int {
	t.Helper()
	pids := d.incarnations(t)
	if len(pids) == 0 {
		t.Fatalf("G-DEPLOY: no supervised child has started yet")
	}
	return pids[len(pids)-1]
}

func (d *daemon) waitIncarnations(t *testing.T, want int, budget time.Duration) int {
	t.Helper()
	deadline := time.Now().Add(budget)
	for {
		if n := d.incarnationCount(t); n >= want {
			return n
		}
		if time.Now().After(deadline) {
			return d.incarnationCount(t)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (d *daemon) waitFlight(t *testing.T, pred func(ids []string, escalated bool) bool, budget time.Duration) ([]string, bool) {
	t.Helper()
	deadline := time.Now().Add(budget)
	for {
		ids, esc := d.readFlight(t)
		if pred(ids, esc) {
			return ids, esc
		}
		if time.Now().After(deadline) {
			return ids, esc
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// readFlight parses SUPERD_RUN_DIR/flight.jsonl: one JSON object per line, either a firing {"id":"..."} or
// the terminal {"escalated": true}.
func (d *daemon) readFlight(t *testing.T) (ids []string, escalated bool) {
	t.Helper()
	b, err := os.ReadFile(d.flightF)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false
		}
		t.Fatalf("G-DEPLOY: reading flight record: %v", err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var rec struct {
			ID        string `json:"id"`
			Escalated bool   `json:"escalated"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue // a partially-written trailing line during a concurrent append is not a gate failure
		}
		if rec.Escalated {
			escalated = true
		}
		if rec.ID != "" {
			ids = append(ids, rec.ID)
		}
	}
	return ids, escalated
}

func countID(ids []string, want string) int {
	n := 0
	for _, id := range ids {
		if id == want {
			n++
		}
	}
	return n
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal(fmt.Errorf("go.mod not found walking up from cwd"))
		}
		dir = parent
	}
}
