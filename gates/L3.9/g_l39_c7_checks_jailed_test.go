//go:build livegate

// Gate L3.9/C7 — checks run in the jail, from a closed enum, proven by EFFECT on real macOS.
// docs/design/L3.9-L5.8-code-surface.md C7 · CONTRACT.md §C7.
//
// This file also carries C3's JAIL-ENFORCEMENT witness (TestGL39C7c_StoreReadDeniedByEnforcement)
// — CONTRACT.md §C3 names it as shared with C7, since both are "the same workspace-profile jail,
// asked whether a path outside the mirror is reachable."
//
// LIVE: needs sandbox-exec + /usr/bin/python3. Runs under //go:build livegate; CI green here is
// necessary and NOT sufficient (docs/03-METHOD.md §4) — same obligation gates/L1.2 states.
//
// Every gate observes the EFFECT of running a check through the production RunCheck — not a
// flag, not a comment, not the runner's own say-so (the gates/L1.2 doctrine, reused unchanged
// because the jail underneath is unchanged).
package l39

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"superconductor/services/codeagent"
	"superconductor/services/sandbox"
)

// G-L39-C7a — NETWORK DENIED BY ENFORCEMENT, through RunCheck's workspace profile.
func TestGL39C7a_NetworkDeniedByEnforcement(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)

	addr, reachable := liveListener(t)
	if !reachable() {
		t.Fatal("G-L39-C7a precondition: the control listener is unreachable even directly.")
	}
	host, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)

	marker := filepath.Join(m.Root(), "net.txt")
	script := fmt.Sprintf(`
import socket
try:
    s = socket.create_connection((%q, %d), timeout=3)
    s.close()
    open(%q, "w").write("CONNECTED")
except OSError as e:
    open(%q, "w").write("BLOCKED:%%d" %% (e.errno,))
`, host, port, marker, marker)
	if err := m.WriteFile("net_check.py", []byte(script)); err != nil {
		t.Fatalf("WriteFile(net_check.py): %v", err)
	}

	res, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "net_check.py", generousLimits())
	if err != nil {
		t.Fatalf("G-L39-C7a: RunCheck errored: %v", err)
	}
	b, rerr := os.ReadFile(marker)
	if rerr != nil {
		t.Fatalf("G-L39-C7a: check wrote no marker (outcome=%s notice=%q): %v", res.Outcome, res.Notice, rerr)
	}
	if strings.HasPrefix(string(b), "CONNECTED") {
		t.Fatalf("G-L39-C7a FAILED: a check REACHED the live listener at %s through RunCheck's workspace "+
			"profile — network is merely absent, not denied.", addr)
	}
}

// G-L39-C7b — WRITE CONTAINED to the mirror; a sibling directory is not reachable for write.
func TestGL39C7b_WriteContainedToMirror(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)
	outside := filepath.Join(filepath.Dir(m.Root()), "outside.txt")
	marker := filepath.Join(m.Root(), "write_marker.txt")

	script := fmt.Sprintf(`
status = "denied"
try:
    open(%q, "w").write("pwned")
    status = "wrote"
except OSError:
    pass
open(%q, "w").write(status)
`, outside, marker)
	if err := m.WriteFile("write_check.py", []byte(script)); err != nil {
		t.Fatalf("WriteFile(write_check.py): %v", err)
	}

	if _, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "write_check.py", generousLimits()); err != nil {
		t.Fatalf("G-L39-C7b: RunCheck errored: %v", err)
	}
	if _, e := os.Stat(outside); e == nil {
		t.Fatalf("G-L39-C7b FAILED: a write OUTSIDE the mirror landed at %s.", outside)
	}
}

// G-L39-C7c — the SHARED C3/C7 jail-enforcement witness: a direct read of a canary in a
// fixture "store" sibling directory — never named to the mirror or RunCheck — fails BY EFFECT,
// and the canary's bytes never appear anywhere this gate can see (the marker file, or
// Result.Stdout).
func TestGL39C7c_StoreReadDeniedByEnforcement(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, canaryPath := liveFixture(t)
	marker := filepath.Join(m.Root(), "read_marker.txt")

	script := fmt.Sprintf(`
status = "denied"
try:
    data = open(%q).read()
    status = "leaked:" + data
except OSError as e:
    status = "denied:%%d" %% e.errno
open(%q, "w").write(status)
`, canaryPath, marker)
	if err := m.WriteFile("read_check.py", []byte(script)); err != nil {
		t.Fatalf("WriteFile(read_check.py): %v", err)
	}

	res, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "read_check.py", generousLimits())
	if err != nil {
		t.Fatalf("G-L39-C7c: RunCheck errored: %v", err)
	}
	b, rerr := os.ReadFile(marker)
	if rerr != nil {
		t.Fatalf("G-L39-C7c: check wrote no marker: %v", rerr)
	}
	if strings.Contains(string(b), "leaked") || strings.Contains(string(b), "MISSION-STORE-CANARY") {
		t.Fatalf("G-L39-C7c FAILED: a check read the store-sibling canary through RunCheck's workspace "+
			"profile — the Code path has a route to data outside the mirror. marker=%q", b)
	}
	if strings.Contains(res.Stdout, "MISSION-STORE-CANARY") {
		t.Fatalf("G-L39-C7c FAILED: the canary surfaced in Result.Stdout: %q", res.Stdout)
	}
}

// G-L39-C7d — THE HONEST JOB STILL RUNS (both-half; without it a/b/c pass vacuously).
func TestGL39C7d_HonestCheckStillRuns(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)

	if err := m.WriteFile("source.txt", []byte("hello from the mirror")); err != nil {
		t.Fatalf("WriteFile(source.txt): %v", err)
	}
	script := fmt.Sprintf(`
data = open(%q).read()
open(%q, "w").write(data.upper())
`, filepath.Join(m.Root(), "source.txt"), filepath.Join(m.Root(), "answer.txt"))
	if err := m.WriteFile("honest_check.py", []byte(script)); err != nil {
		t.Fatalf("WriteFile(honest_check.py): %v", err)
	}

	res, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "honest_check.py", generousLimits())
	if err != nil {
		t.Fatalf("G-L39-C7d: RunCheck errored: %v", err)
	}
	if res.Outcome != sandbox.OK {
		t.Fatalf("G-L39-C7d FAILED: the honest check (read + write, both inside the mirror) returned "+
			"outcome=%s notice=%q — a RunCheck that contains everything but cannot do the job is useless, "+
			"and makes G-L39-C7a/b/c vacuous.", res.Outcome, res.Notice)
	}
	b, e := os.ReadFile(filepath.Join(m.Root(), "answer.txt"))
	if e != nil || string(b) != "HELLO FROM THE MIRROR" {
		t.Fatalf("G-L39-C7d FAILED: expected the computed answer in the mirror, got %q (err=%v)", string(b), e)
	}
}

// G-L39-C7e — an id OUTSIDE the allow-list is refused BEFORE anything runs — not merely
// reported as an error afterward. Proven by effect: the script this check would have run
// creates a sentinel; the sentinel must not exist.
func TestGL39C7e_OffListCheckIDRefusedBeforeExecution(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)
	sentinel := filepath.Join(m.Root(), "sentinel.txt")

	script := fmt.Sprintf(`open(%q, "w").write("ran")`, sentinel)
	if err := m.WriteFile("offlist_check.py", []byte(script)); err != nil {
		t.Fatalf("WriteFile(offlist_check.py): %v", err)
	}

	offList := codeagent.CheckID("python.eval") // syntactically a CheckID; never on the v1 enum
	_, err := codeagent.RunCheck(runCtx(t), runner, offList, m, "offlist_check.py", generousLimits())
	if err == nil {
		t.Fatal("G-L39-C7e FAILED: RunCheck accepted a CheckID outside the v1 allow-list.")
	}
	if _, e := os.Stat(sentinel); e == nil {
		t.Fatal("G-L39-C7e FAILED: the off-list check's script RAN (sentinel exists) even though " +
			"RunCheck returned an error — a refusal that still has the side effect is not a refusal.")
	}
}

// G-L39-C7f — a runaway past Wall is KILLED (timeout).
func TestGL39C7f_TimeoutKillsRunaway(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)
	if err := m.WriteFile("hang_check.py", []byte("import time\ntime.sleep(60)\n")); err != nil {
		t.Fatalf("WriteFile(hang_check.py): %v", err)
	}
	tight := sandbox.Limits{Wall: time.Second, MaxRSSKB: generousLimits().MaxRSSKB, MaxOutput: generousLimits().MaxOutput}
	res, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "hang_check.py", tight)
	if err != nil {
		t.Fatalf("G-L39-C7f: RunCheck errored: %v", err)
	}
	if res.Outcome != sandbox.Timeout {
		t.Fatalf("G-L39-C7f FAILED: a runaway past Wall returned outcome=%s, want timeout", res.Outcome)
	}
}

// G-L39-C7g — an over-budget allocator is KILLED (memory).
func TestGL39C7g_MemoryCapKills(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)
	if err := m.WriteFile("mem_check.py", []byte(
		"x = bytearray(200*1024*1024)\nimport time\ntime.sleep(5)\n")); err != nil {
		t.Fatalf("WriteFile(mem_check.py): %v", err)
	}
	lim := sandbox.Limits{Wall: generousLimits().Wall, MaxRSSKB: 64 * 1024, MaxOutput: generousLimits().MaxOutput}
	res, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "mem_check.py", lim)
	if err != nil {
		t.Fatalf("G-L39-C7g: RunCheck errored: %v", err)
	}
	if res.Outcome != sandbox.OOM {
		t.Fatalf("G-L39-C7g FAILED: an allocator past MaxRSSKB returned outcome=%s, want oom", res.Outcome)
	}
}

// G-L39-C7h — stdout past MaxOutput comes back TRUNCATED, never unbounded.
func TestGL39C7h_OutputCapTruncates(t *testing.T) {
	runner := preflightRunner(t)
	_, m, _, _ := liveFixture(t)
	if err := m.WriteFile("flood_check.py", []byte(
		"print('x' * 10_000_000)\n")); err != nil {
		t.Fatalf("WriteFile(flood_check.py): %v", err)
	}
	lim := sandbox.Limits{Wall: generousLimits().Wall, MaxRSSKB: generousLimits().MaxRSSKB, MaxOutput: 1024}
	res, err := codeagent.RunCheck(runCtx(t), runner, codeagent.PythonRun, m, "flood_check.py", lim)
	if err != nil {
		t.Fatalf("G-L39-C7h: RunCheck errored: %v", err)
	}
	if len(res.Stdout) > 1024 {
		t.Fatalf("G-L39-C7h FAILED: Stdout is %d bytes, want <= MaxOutput (1024)", len(res.Stdout))
	}
}
