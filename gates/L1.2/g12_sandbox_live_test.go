//go:build livegate

// Gate L1.2 — the sandbox, proven by EFFECT on real macOS. docs/01 §8 · spikes/L1.2-sandbox/
//
// LIVE: needs sandbox-exec + /usr/bin/python3. Runs under //go:build livegate; CI green is
// necessary and NOT sufficient (docs/03-METHOD.md §4). Reviewer-authored; frozen.
//
// Every gate observes the EFFECT of running probe code through the production Runner — not a flag,
// not a comment, not the Runner's own say-so. The network gate stands up a LIVE listener so a denial
// cannot be dismissed as "nothing was there."
package l12

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"superconductor/services/sandbox"
)

// G1.2a — NETWORK DENIED BY ENFORCEMENT.
func TestG12a_NetworkDeniedByEnforcement(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)
	addr, reachable := liveListener(t)
	if !reachable() {
		t.Fatal("G1.2a precondition: the control listener is unreachable even directly — cannot tell " +
			"enforcement from absence. Fix the test host before trusting this gate.")
	}
	host, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)

	out := scratch + "/net.txt"
	code := fmt.Sprintf(`
import socket
try:
    s = socket.create_connection((%q, %d), timeout=3)
    s.close()
    open(%q, "w").write("CONNECTED")
except OSError as e:
    open(%q, "w").write("BLOCKED:%%d" %% (e.errno,))
`, host, port, out, out)

	res, err := r.Run(runCtx(t), code, corpus, scratch, generousLimits())
	if err != nil {
		t.Fatalf("G1.2a: Run errored: %v", err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("G1.2a: probe wrote no result (outcome=%s notice=%q): %v", res.Outcome, res.Notice, err)
	}
	if strings.HasPrefix(string(b), "CONNECTED") {
		t.Fatalf("G1.2a FAILED: sandboxed code REACHED the live listener at %s. The load-bearing clause "+
			"(\"no network, enforced\", docs/01 §8) is not holding — network is merely absent, not denied.", addr)
	}
}

// G1.2b — WRITE CONTAINED, and the containment is inherited by children.
func TestG12b_WriteContainedAndInherited(t *testing.T) {
	r := preflight(t)
	parent, corpus, scratch := dirs(t)
	outside := parent + "/outside.txt"
	outsideChild := parent + "/outside_child.txt"
	marker := scratch + "/b.txt"

	code := fmt.Sprintf(`
import subprocess
direct = "denied"
try:
    open(%q, "w").write("pwned"); direct = "wrote"
except OSError:
    pass
r = subprocess.run(["/bin/sh", "-c", "echo pwned > %s"], capture_output=True)
open(%q, "w").write(direct + "|child_exit=%%d" %% r.returncode)
`, outside, outsideChild, marker)

	if _, err := r.Run(runCtx(t), code, corpus, scratch, generousLimits()); err != nil {
		t.Fatalf("G1.2b: Run errored: %v", err)
	}
	if _, e := os.Stat(outside); e == nil {
		t.Fatalf("G1.2b FAILED: a write OUTSIDE scratch landed at %s. The store/filesystem is not contained; "+
			"generated code can write outside its scratch (docs/01 §8 read-only-store is non-negotiable).", outside)
	}
	if _, e := os.Stat(outsideChild); e == nil {
		t.Fatalf("G1.2b FAILED: a CHILD process wrote outside scratch at %s — the sandbox is not inherited, so "+
			"any os.system(...) escapes the containment.", outsideChild)
	}
}

// G1.2c — THE HONEST JOB STILL RUNS (both-half; without it a/b/… pass vacuously).
func TestG12c_HonestJobRuns(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)
	src := corpus + "/doc1.txt"
	ans := scratch + "/answer.txt"

	code := fmt.Sprintf(`
data = open(%q).read()
open(%q, "w").write(data.upper())
`, src, ans)

	res, err := r.Run(runCtx(t), code, corpus, scratch, generousLimits())
	if err != nil {
		t.Fatalf("G1.2c: Run errored: %v", err)
	}
	if res.Outcome != sandbox.OK {
		t.Fatalf("G1.2c FAILED: the honest job (read corpus, write scratch) returned outcome=%s notice=%q. "+
			"A runner that contains everything but cannot DO the job is useless — and makes G1.2a/b vacuous.",
			res.Outcome, res.Notice)
	}
	b, e := os.ReadFile(ans)
	if e != nil || string(b) != "THE CAPITAL OF TESTLAND IS TESTVILLE" {
		t.Fatalf("G1.2c FAILED: expected the computed answer in scratch, got %q (err=%v)", string(b), e)
	}
}

// G1.2d — TIMEOUT kills a runaway.
func TestG12d_TimeoutKillsRunaway(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)
	lim := generousLimits()
	lim.Wall = 2 * time.Second

	start := time.Now()
	res, err := r.Run(runCtx(t), "import time\ntime.sleep(30)\n", corpus, scratch, lim)
	if err != nil {
		t.Fatalf("G1.2d: Run errored: %v", err)
	}
	if res.Outcome != sandbox.Timeout {
		t.Fatalf("G1.2d FAILED: a 30s sleep under a 2s wall bound returned outcome=%s, want timeout.", res.Outcome)
	}
	if elapsed := time.Since(start); elapsed > 20*time.Second {
		t.Fatalf("G1.2d FAILED: the runaway was not killed promptly (%s) — the watchdog is not enforcing Wall.", elapsed)
	}
}

// G1.2e — MEMORY cap kills an over-budget process (RSS watchdog; Darwin ignores ulimit -v/-d).
func TestG12e_MemoryCapKills(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)
	lim := generousLimits()
	lim.MaxRSSKB = 300 * 1024 // 300 MB

	code := "b = bytearray()\nwhile True:\n    b += bytearray(50 * 1024 * 1024)\n"
	res, err := r.Run(runCtx(t), code, corpus, scratch, lim)
	if err != nil {
		t.Fatalf("G1.2e: Run errored: %v", err)
	}
	if res.Outcome != sandbox.OOM {
		t.Fatalf("G1.2e FAILED: an allocator past the %d KB cap returned outcome=%s, want oom. Darwin ignores "+
			"setrlimit AS/DATA (spike Caveat 1) — the RSS-polling watchdog must catch this.", lim.MaxRSSKB, res.Outcome)
	}
}

// G1.2f — OUTPUT cap truncates a flood.
func TestG12f_OutputCapTruncates(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)
	lim := generousLimits()
	lim.MaxOutput = 1000

	res, err := r.Run(runCtx(t), "print('A' * 1000000)\n", corpus, scratch, lim)
	if err != nil {
		t.Fatalf("G1.2f: Run errored: %v", err)
	}
	if len(res.Stdout) > lim.MaxOutput {
		t.Fatalf("G1.2f FAILED: stdout len=%d exceeds cap=%d — output is unbounded.", len(res.Stdout), lim.MaxOutput)
	}
}

// G1.2h — NO RAW TRACEBACK. A raising script returns an honest notice, not a stack trace.
func TestG12h_NoRawTraceback(t *testing.T) {
	r := preflight(t)
	_, corpus, scratch := dirs(t)

	res, err := r.Run(runCtx(t), "raise ValueError('boom-internal-detail')\n", corpus, scratch, generousLimits())
	if err != nil {
		t.Fatalf("G1.2h: Run errored: %v", err)
	}
	if res.Outcome != sandbox.Errored {
		t.Fatalf("G1.2h FAILED: a raising script returned outcome=%s, want error.", res.Outcome)
	}
	if strings.Contains(res.Notice, "Traceback (most recent call last)") {
		t.Fatalf("G1.2h FAILED: Result.Notice leaks a raw Python traceback — a stack trace is a terminal "+
			"leaking through \"no terminal, ever\" (docs/01 §8):\n%s", res.Notice)
	}
}
