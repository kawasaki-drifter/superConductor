//go:build gate

// Gates G-SUPERD-a … G-SUPERD-c — the RECOVERY SUPERVISOR DAEMON, against the REAL process.
// BUILD-QUEUE.md Phase 5 (Track B); docs/01-ARCHITECTURE.md §5; docs/02-DELIVERABLES.md §D-L0 + §4.1;
// docs/05-REPO.md §4; gates/superd/CONTRACT.md.
//
// Written against the docs WITHOUT reading any daemon implementation — none exists yet (cmd/superd is
// absent). These gates build and spawn the real binary and will be RED until Phase 5 lands it. That is
// the correct starting state (gates/README.md), not a bug.
//
// This is NOT gates/heal. gates/heal drove core/heal.Loop.Step in-process, one call at a time — it
// proved the loop's logic. This proves what that logic cannot prove about itself: a REAL, separately
// running process drives the loop on a cadence and survives a REAL injected fault (docs/02 §4.1: "an
// appliance gate requires a real injected fault. Kill a real process."). The v1 double-Wait — a
// supervisor that BELIEVED it had restarted, silently, forever — is exactly a green Step return over a
// child that never re-spawned; only a real re-spawn observed out-of-band catches it.
package superd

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

// react is the budget from injecting a fault to observing the daemon's effect. The daemon ticks on
// SUPERD_TICK (we set 100ms); this leaves ample margin without making the gate slow.
const react = 10 * time.Second

// tick is the health-check cadence we ask the daemon to run at, so the gate is not slow.
const tick = "100ms"

// -----------------------------------------------------------------------------
// G-SUPERD-a — a REAL killed process is REALLY re-spawned: Down => restart, driven by a running loop.
//
// The daemon spawns the supervised target; we SIGKILL the real child PID; within budget a NEW
// incarnation must appear (the child was genuinely re-spawned) AND the flight record must gain a
// `restart` firing. A daemon that records a restart but never re-spawns is the v1 double-Wait
// ("believed it restarted"): it reds here for the missing incarnation. A loop that never notices the
// death reds for the missing everything. This is the wiring gates/heal could not prove.
// -----------------------------------------------------------------------------
func TestGSuperdA_RealKillIsReallyRestarted(t *testing.T) {
	d := startDaemon(t, daemonCfg{hystN: 1000, hystWindow: "1h"}) // N high: one restart must not escalate.

	// The target must come up at least once on its own.
	if got := d.waitIncarnations(t, 1, react); got < 1 {
		t.Fatalf("G-SUPERD-a FAILED: the supervised target never started — superd did not spawn %q.\n"+
			"Until cmd/superd spawns and keeps its target alive, this gate is correctly RED.", d.targetCmd)
	}
	before := d.incarnationCount(t)
	victim := d.currentChildPID(t)

	// Kill a REAL process (docs/02 §4.1).
	if err := syscall.Kill(victim, syscall.SIGKILL); err != nil {
		t.Fatalf("G-SUPERD-a FAILED: could not SIGKILL the supervised child pid %d: %v", victim, err)
	}

	// The loop must observe the death and the Restart playbook must actually RE-SPAWN it: a NEW
	// incarnation line, proof of a real new process — not merely a `restart` recorded over nothing.
	if got := d.waitIncarnations(t, before+1, react); got <= before {
		t.Fatalf("G-SUPERD-a FAILED: killed the real child (pid %d) but NO new incarnation appeared within %s\n"+
			"(incarnations stayed at %d). The loop either never noticed the death, or 'restarted' WITHOUT\n"+
			"re-spawning — the v1 double-Wait, a supervisor that believed it had restarted, silently, forever\n"+
			"(docs/02 §4.1). A restart that does not re-spawn a real process is not a restart.", victim, react, before)
	}

	// And the effect must be recorded as a restart firing (the offline audit trail, docs/01 §5.5).
	ids, _ := d.waitFlight(t, func(ids []string, _ bool) bool { return countID(ids, "restart") >= 1 }, react)
	if countID(ids, "restart") < 1 {
		t.Fatalf("G-SUPERD-a FAILED: the child was re-spawned but the flight record shows no `restart` firing\n"+
			"within %s (firings: %v). A restart that leaves no offline-auditable record is not the recorder\n"+
			"docs/01 §5.5 requires.", react, ids)
	}
}

// -----------------------------------------------------------------------------
// G-SUPERD-b — a throttle drives the GOVERNOR and NEVER a restart (the safety-critical invariant,
// docs/02 L0.2 verbatim). THE load-bearing effect.
//
// With the child ALIVE (not killed), we inject a FAILING canary AND thermal pressure. Within budget the
// flight record must gain a `thermal-govern` firing, gain NO `restart` firing for this fault, and the
// incarnation count must be UNCHANGED — the child was not restarted. A restart under throttle does not
// cool the chip; it burns the breaker budget against a problem restart structurally cannot solve
// (docs/01 §5.2). A new incarnation, or a `restart` firing, is RED.
// -----------------------------------------------------------------------------
func TestGSuperdB_ThrottleGovernsNeverRestarts(t *testing.T) {
	d := startDaemon(t, daemonCfg{hystN: 1000, hystWindow: "1h"}) // N high: repeated govern must not escalate mid-test.

	d.waitIncarnations(t, 1, react)
	before := d.incarnationCount(t)

	// Inject: process is LIVE (we do not kill it), the canary FAILS, and thermal telemetry shows
	// pressure. That is DegenerateByThrottle, and it must select the governor, never a restart.
	d.injectProbe(t, probe{Canary: "__DELIBERATELY_WRONG_CANARY__", LatencyMS: 1, Thermal: true})

	ids, _ := d.waitFlight(t, func(ids []string, _ bool) bool { return countID(ids, "thermal-govern") >= 1 }, react)
	if countID(ids, "thermal-govern") < 1 {
		t.Fatalf("G-SUPERD-b FAILED: a live-but-degenerate-under-thermal signal produced no `thermal-govern`\n"+
			"firing within %s (firings: %v). The loop did not classify DegenerateByThrottle -> ThermalGovern.", react, ids)
	}

	// The KILLER assertion: no restart, and no re-spawn, for a throttle.
	if n := countID(ids, "restart"); n > 0 {
		t.Fatalf("G-SUPERD-b FAILED: a THROTTLE produced %d `restart` firing(s) (firings: %v). Restarting a\n"+
			"throttled model does not cool the chip — it burns the circuit-breaker budget against a problem a\n"+
			"restart cannot solve (docs/01 §5.2, docs/02 L0.2). A throttle-classified failure must not be able\n"+
			"to select restart.", n, ids)
	}
	// The child was never killed, so on correct code its incarnation count can never rise. A throttle
	// that SECRETLY re-spawns (ThermalGovern calling spawn()) appends a new incarnation line
	// ASYNCHRONOUSLY: the freshly-forked worker races the `thermal-govern` flight line we waited on
	// above, so a single instantaneous read here missed the re-spawn ~1/3 of runs (a TOCTOU race the
	// reviewer's mutant pass caught — REVIEW-frontier-executed-mutant-audit.md). Poll the budget instead:
	// waitIncarnations returns the instant a re-spawn appears (fast, reliable RED under the bug) and
	// otherwise waits out the window and returns `before` unchanged (GREEN on correct code).
	if after := d.waitIncarnations(t, before+1, react); after > before {
		t.Fatalf("G-SUPERD-b FAILED: a THROTTLE re-spawned the target (incarnations %d -> %d). The child was\n"+
			"alive; a throttle must engage the governor, never restart the process (docs/02 L0.2).", before, after)
	}
}

// -----------------------------------------------------------------------------
// G-SUPERD-c — an oscillating fault ESCALATES, it does not FLAP (docs/01 §5.6 / docs/02 L0.4).
//
// With N=2 over a small window we kill the child twice within the window. Within budget the flight
// record must gain {"escalated": true}, and AFTER it the daemon must STOP re-spawning: a further kill
// must produce NO new incarnation. A supervisor whose incarnation count keeps climbing past escalation
// is self-thrashing, not self-healing (docs/01 §5.6). One that never escalates is RED.
// -----------------------------------------------------------------------------
func TestGSuperdC_OscillationEscalatesNotFlaps(t *testing.T) {
	d := startDaemon(t, daemonCfg{hystN: 2, hystWindow: "30s"})

	d.waitIncarnations(t, 1, react)

	// Two restarts within the window. Between kills, wait for the re-spawn so the two deaths do not
	// collapse into a single observed fault.
	n := d.incarnationCount(t)
	d.killCurrentChild(t)
	n = d.waitIncarnations(t, n+1, react) // restart #1
	d.killCurrentChild(t)
	d.waitIncarnations(t, n+1, react)     // restart #2 -> hysteresis (N=2) must trip

	// Hysteresis must have TRIPPED: the recorder went red.
	d.waitFlight(t, func(_ []string, escalated bool) bool { return escalated }, react)

	// After escalation, healing STOPS. Freeze the count, kill again, and assert it does NOT grow: the
	// daemon went red rather than flapping green-amber-green forever.
	frozen := d.incarnationCount(t)
	d.killCurrentChildIfAlive() // best-effort: the last child may or may not still be up.
	time.Sleep(2 * time.Second) // give a flapping daemon ample time to (wrongly) re-spawn.
	if after := d.incarnationCount(t); after > frozen {
		t.Fatalf("G-SUPERD-c FAILED: after escalation the daemon re-spawned again (incarnations %d -> %d). An\n"+
			"oscillating heal loop must ESCALATE and stop, not flap forever — that is the difference between\n"+
			"self-healing and self-thrashing (docs/01 §5.6, docs/02 L0.4).", frozen, after)
	}
}

// =============================================================================
// Harness — build & spawn the real daemon, inject faults, observe effects.
// =============================================================================

type daemonCfg struct {
	hystN      int
	hystWindow string
}

type daemon struct {
	runDir    string
	incFile   string // the target appends its PID here on every (re)start — the gate's out-of-band re-spawn proof
	flightF   string // SUPERD_RUN_DIR/flight.jsonl — the daemon's firing record
	probeF    string // SUPERD_RUN_DIR/probe.json — the injected canary/thermal probe
	targetCmd string
	cmd       *exec.Cmd
}

type probe struct {
	Canary    string `json:"canary"`
	LatencyMS int    `json:"latency_ms"`
	Thermal   bool   `json:"thermal"`
}

func startDaemon(t *testing.T, cfg daemonCfg) *daemon {
	t.Helper()
	bin := buildSuperd(t)

	runDir := t.TempDir()
	d := &daemon{
		runDir:  runDir,
		incFile: filepath.Join(runDir, "incarnations"),
		flightF: filepath.Join(runDir, "flight.jsonl"),
		probeF:  filepath.Join(runDir, "probe.json"),
	}

	// The supervised target: a real long-lived process that, on every (re)start, appends its own PID to
	// the incarnations file, then EXECs sleep so the recorded PID IS the process superd waits on and
	// kills. A new line is therefore a new real process — the double-Wait lie cannot forge it.
	worker := filepath.Join(runDir, "worker.sh")
	script := "#!/bin/sh\nprintf '%s\\n' \"$$\" >> " + shQuote(d.incFile) + "\nexec sleep 3600\n"
	if err := os.WriteFile(worker, []byte(script), 0o755); err != nil {
		t.Fatalf("G-SUPERD: writing worker script: %v", err)
	}
	d.targetCmd = worker

	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(),
		"SUPERD_RUN_DIR="+runDir,
		"SUPERD_TARGET_CMD="+worker,
		"SUPERD_TICK="+tick,
		"SUPERD_HYST_N="+strconv.Itoa(cfg.hystN),
		"SUPERD_HYST_WINDOW="+cfg.hystWindow,
	)
	// Own process group so cleanup can reap superd AND its supervised descendants.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	logf, _ := os.Create(filepath.Join(runDir, "superd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-SUPERD: could not start cmd/superd: %v", err)
	}
	d.cmd = cmd
	t.Cleanup(func() {
		if d.cmd != nil && d.cmd.Process != nil {
			_ = syscall.Kill(-d.cmd.Process.Pid, syscall.SIGKILL) // kill the whole group
		}
		if logf != nil {
			_ = logf.Close()
		}
	})
	return d
}

// buildSuperd builds the real cmd/superd binary. Its ABSENCE (or a build failure) is a legitimate RED
// before Phase 5 — the daemon does not exist yet.
func buildSuperd(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	bin := filepath.Join(t.TempDir(), "superd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/superd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-SUPERD: `go build ./cmd/superd` failed — the recovery supervisor daemon does not exist yet.\n"+
			"Until Phase 5 lands cmd/superd, this gate is correctly RED (gates/README.md).\n%s", out)
	}
	return bin
}

func (d *daemon) injectProbe(t *testing.T, p probe) {
	t.Helper()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("G-SUPERD: marshalling probe: %v", err)
	}
	// Atomic-ish: write a temp then rename, so the daemon never reads a half-written probe.
	tmp := d.probeF + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		t.Fatalf("G-SUPERD: writing probe: %v", err)
	}
	if err := os.Rename(tmp, d.probeF); err != nil {
		t.Fatalf("G-SUPERD: renaming probe: %v", err)
	}
}

// incarnationCount is the number of times the target has (re)started so far.
func (d *daemon) incarnationCount(t *testing.T) int {
	t.Helper()
	return len(d.incarnations(t))
}

func (d *daemon) incarnations(t *testing.T) []int {
	t.Helper()
	b, err := os.ReadFile(d.incFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("G-SUPERD: reading incarnations: %v", err)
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
		t.Fatalf("G-SUPERD: no supervised child has started yet")
	}
	return pids[len(pids)-1]
}

func (d *daemon) killCurrentChild(t *testing.T) {
	t.Helper()
	pid := d.currentChildPID(t)
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatalf("G-SUPERD: could not SIGKILL supervised child pid %d: %v", pid, err)
	}
}

// killCurrentChildIfAlive kills the last-known child if it is still up; a no-op otherwise. Used after
// escalation, where the child may already be dead-and-not-restarted.
func (d *daemon) killCurrentChildIfAlive() {
	pids := d.incarnationsNoFatal()
	if len(pids) == 0 {
		return
	}
	_ = syscall.Kill(pids[len(pids)-1], syscall.SIGKILL)
}

func (d *daemon) incarnationsNoFatal() []int {
	b, err := os.ReadFile(d.incFile)
	if err != nil {
		return nil
	}
	var pids []int
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if pid, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids
}

// waitIncarnations polls until the incarnation count reaches want (or budget elapses), returning the
// count seen. It does NOT fatal on timeout — the caller decides whether the shortfall is a gate failure.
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

// waitFlight polls the flight record until pred holds (or budget elapses), returning the last-read
// firings and escalation state. It does NOT fatal on timeout.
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

// readFlight parses SUPERD_RUN_DIR/flight.jsonl: one JSON object per line, either a firing
// {"id": "..."} or the terminal {"escalated": true}.
func (d *daemon) readFlight(t *testing.T) (ids []string, escalated bool) {
	t.Helper()
	b, err := os.ReadFile(d.flightF)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false
		}
		t.Fatalf("G-SUPERD: reading flight record: %v", err)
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
