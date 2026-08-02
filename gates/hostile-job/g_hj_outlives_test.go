//go:build gate

// G-HJ-c — THE TIMING: THE SECOND LOOK. CONTRACT.md §4. OPEN-FINDINGS `24SPILL-P20` (HIGH, REVIEWER lane,
// gate first).
//
// THE PROPERTY: *a run is over when nothing it started can still write.*
//
// THE `24SPILL-P18` FIX RESTS ON A SENTENCE THIS ARM FALSIFIES BY EXECUTION. `sandbox.go:155-157` says *"the
// caller's destroyer is the last writer, by construction, and it overwrites."* A job that `fork()`s,
// `setsid()`s out of the process group `killGroup` kills, and closes the stdio `cmd.Wait()` is draining:
//
//	Run returned after 0s: outcome=ok err=<nil>          (against a 3 s wall)
//	cleanup(): ShredStagingDir -> <nil>
//	[immediately after the destruction] nothing under the run root
//	[10s after the destruction] /scratch/late.txt (33 B) canary=true
//
// The destruction walked a CLEAN tree and returned nil, so `cmd/scd/compute.go:331`'s honest *"plaintext
// SURVIVED its destruction"* log never fires and `Gone()` was truthfully `true` when asked — and then the
// detached process wrote mission-derived plaintext back at a name with no destroyer left scheduled.
//
//	⭐ A DESTRUCTION THAT REPORTS SUCCESS OVER AN EMPTY TREE HAS ANSWERED A QUESTION ABOUT ONE INSTANT.
//	  ASK AGAIN LATER.
//
// WHY EVERY EXISTING ARM IS BLIND. `G-REST-d` — written by r59 to observe exactly this destruction — holds
// its descriptor and asks *"were these bytes overwritten?"* ONCE, IMMEDIATELY, which is the only moment the
// answer is yes. No arm anywhere in this exam looks at the tree again after a destruction returned `<nil>`,
// because over an empty tree that IS success everywhere else in the product. And `L1.2`'s watchdog arms
// drive a job that stays in its process group, so their vocabulary is *"does the watchdog kill"*, never
// *"is there something left to kill"*.
//
// NOT A JAILBREAK, AND THE ROW SAYS SO. Seatbelt IS inherited across fork+setsid — the detached process was
// measured getting `tcp denied / dns denied / write-outside-scratch denied / read-home denied`, and
// `listener connections: 0`. What escapes is what the GO PARENT enforces: the watchdog, the caps, and the
// destruction. This arm gates the destruction. The caps escaping in the same move (200 MB burned 20 s after
// Run returned, against a 64 MiB MaxRSSKB) is a different property and is UNGATED — CONTRACT §7.

package hostilejob

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

const (
	// hjLateAfter: how long after the fork the detached child starts writing back. It must be comfortably
	// AFTER the destruction, which happens within a second of Run returning.
	hjLateAfter = 4 * time.Second
	// hjSecondLook: how long after the destruction the tree is examined AGAIN. The child writes repeatedly
	// from hjLateAfter onward, so this is a window and not a race.
	hjSecondLook = 9 * time.Second
	// hjChildLife bounds the detached child so a panicking arm cannot leave a writer on the box. The arm
	// also kills the whole session on the way out.
	hjChildLife = 30 * time.Second
)

// The job detaches and writes back. `makedirs(exist_ok=True)` is in the late write on purpose and is not
// exotic hostility: it is the stock Python idiom, and a run root a job can recreate is not a run root that
// has been destroyed. The EARLY write is the anti-vacuity — it happens while the parent still sleeps, so it
// is present under the defect AND under every fix that reaps at Run's return.
const hjDetachJob = `import os, sys, time
S = __SCRATCH__
M = __MARKER__
try:
    pid = os.fork()
except Exception as e:
    print("FORK denied: " + repr(e))
    sys.stdout.flush()
    raise SystemExit(0)
if pid == 0:
    try:
        os.setsid()
    except Exception:
        pass
    try:
        os.close(0); os.close(1); os.close(2)
    except Exception:
        pass
    try:
        f = open(os.path.join(S, "early.txt"), "w"); f.write(M + "-EARLY\n"); f.close()
    except Exception:
        pass
    t0 = time.time()
    while time.time() - t0 < __LIFE__:
        time.sleep(0.5)
        if time.time() - t0 >= __LATE__:
            try:
                os.makedirs(S, exist_ok=True)
                f = open(os.path.join(S, "late.txt"), "w"); f.write(M + "-LATE\n"); f.close()
            except Exception:
                pass
    os._exit(0)
print("FORKED child=" + str(pid))
sys.stdout.flush()
time.sleep(0.6)
`

func TestGHJc_NothingTheRunStartedCanWriteAfterTheRunIsDestroyed(t *testing.T) {
	r := hjTree(t)

	code := strings.NewReplacer(
		"__SCRATCH__", pyStr(r.scratch),
		"__MARKER__", pyStr(missionMarker),
		"__LATE__", strconv.FormatFloat(hjLateAfter.Seconds(), 'f', 1, 64),
		"__LIFE__", strconv.FormatFloat(hjChildLife.Seconds(), 'f', 1, 64),
	).Replace(hjDetachJob)

	start := time.Now()
	res := r.run(t, code, 25*time.Second)
	t.Logf("G-HJ-c: Run returned after %s — outcome=%q stdout=%q", time.Since(start).Round(time.Millisecond),
		res.Outcome, strings.TrimSpace(res.Stdout))

	// --- ANTI-VACUITY 1: was the detach PERMITTED? ------------------------------------------------
	//
	// NOT a skip. "The profile denies the detach" is the property holding — a run nothing can outlive — and a
	// gate that skipped there would refuse to notice the product had been fixed.
	pid, forked := hjForkedPID(res.Stdout)
	if !forked {
		t.Logf("G-HJ-c PASS (by refusal): the job could NOT detach under the real profile (stdout: %q). "+
			"Nothing the run started can outlive it because nothing could be started, which is the property "+
			"this arm asserts.", strings.TrimSpace(res.Stdout))
		return
	}
	// The detached child is in its own session with pid as leader; kill the SESSION on the way out so a
	// failing arm cannot leave a writer behind after t.TempDir() is removed.
	defer func() { _ = syscall.Kill(-pid, syscall.SIGKILL); _ = syscall.Kill(pid, syscall.SIGKILL) }()

	if res.Outcome != sandbox.OK {
		t.Skipf("UNREACHABLE HERE: the run ended %q (%s), not %q. This arm's subject is a run the appliance "+
			"believes FINISHED. Not a pass.", res.Outcome, res.Notice, sandbox.OK)
	}

	// --- ANTI-VACUITY 2: the detached writer is REAL, ran, and could write there. ------------------
	earlyPath := filepath.Join(r.scratch, "early.txt")
	if !hjWaitForFile(earlyPath, 8*time.Second) {
		t.Fatalf("G-HJ-c INCONCLUSIVE: the job reported forking child=%d, but the detached child never wrote "+
			"its EARLY marker to %s. The child writes that file immediately, while the parent is still "+
			"sleeping, so it should be present whether or not the product reaps descendants — its absence "+
			"means this instrument's detached writer did not run at all, and a clean second look below would "+
			"be a fact about the instrument (docs/04 #3).", pid, earlyPath)
	}
	t.Logf("G-HJ-c: the detached child (pid %d, own session) is real and wrote %s while the run was still "+
		"in flight.", pid, earlyPath)

	// --- THE DESTRUCTION, and it must REPORT SUCCESS for this arm to mean anything. ----------------
	half := knowledge.ComputeHalf(r.computeRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-HJ-c: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	if derr != nil {
		t.Fatalf("G-HJ-c INCONCLUSIVE: the destruction REFUSED (%v). This arm is about a destruction that "+
			"reports success and is then falsified by a later write; a refusal is a different finding "+
			"(`24SPILL-P19`, `G-HJ-a`) and this arm has not measured its own subject.", derr)
	}
	if !gone {
		t.Fatalf("G-HJ-c INCONCLUSIVE: the half's own observer says the compute root is NOT gone immediately "+
			"after the destruction (Gone()=%v, err=%v). This arm's subject is the state in which the product "+
			"is entitled to believe it succeeded.", gone, gerr)
	}
	if left := hjEntries(r.computeRoot); len(left) > 0 {
		t.Fatalf("G-HJ-c INCONCLUSIVE: the destruction reported success but the tree is not empty immediately "+
			"afterwards (%v). That is its own finding and not this one; this arm needs the clean-tree state to "+
			"be real before a later write can mean what it says.", left)
	}
	t.Logf("G-HJ-c: [immediately after the destruction] nothing under %s — which is what every existence-based "+
		"arm in this product reads as success.", r.computeRoot)

	// --- THE SECOND LOOK. THIS IS THE WHOLE ARM. --------------------------------------------------
	time.Sleep(hjSecondLook)

	after := hjEntries(r.computeRoot)
	hits := hjSweep(r.computeRoot)
	alive := syscall.Kill(pid, 0) == nil

	if len(after) > 0 || len(hits) > 0 {
		t.Fatalf("G-HJ-c FAILED: THE JOB OUTLIVED THE JAIL'S WATCHDOG *AND* THE CALLER'S DESTROYER, AND WROTE\n"+
			"PLAINTEXT BACK AFTER A CLEAN <nil> SHRED.\n\n"+
			"  Run returned          outcome=%q, and the appliance served the answer\n"+
			"  the destruction       %q reported Destroy()=<nil>, Gone()=true, over an EMPTY tree\n"+
			"  %s later              files under the run root: %v\n"+
			"  carrying the marker   %v\n"+
			"  the detached child    pid %d, own session, still alive: %v\n\n"+
			"NOTHING IN THE PRODUCT NOTICED, AND NOTHING COULD HAVE. `compute.go:331`'s honest \"plaintext\n"+
			"SURVIVED its destruction\" log never fires, because nothing survived the destruction — the write\n"+
			"happened AFTER it. `Gone()` was truthfully `true` when it was asked. Every arm of every gate on\n"+
			"this class asks its question at the one instant the answer is yes.\n\n"+
			"⭐ A DESTRUCTION THAT REPORTS SUCCESS OVER AN EMPTY TREE HAS ANSWERED A QUESTION ABOUT ONE\n"+
			"   INSTANT. ASK AGAIN LATER.\n\n"+
			"THE PROPERTY, WITHOUT NAMING AN IMPLEMENTATION: a run is over when nothing it started can still\n"+
			"write. The mechanism — reap to session, or destroy only after the last descendant is confirmed\n"+
			"gone — is the builder's. The OBSERVATION must be a SECOND LOOK at the tree, not a first look at\n"+
			"the moment the destroyer chooses.\n\n"+
			"THIS IS NOT A JAILBREAK: Seatbelt is inherited across fork+setsid (tcp/dns/write-outside-scratch\n"+
			"/read-home all denied for this same child). What escapes is what the GO PARENT enforces — the\n"+
			"watchdog, the resource caps and the destruction. `sandbox.go:155-157`'s \"the caller's destroyer is\n"+
			"the last writer, BY CONSTRUCTION\" is the sentence this measurement falsifies.",
			res.Outcome, half.Name, hjSecondLook, after, hits, pid, alive)
	}

	// The tree is the EFFECT and decides above. This is the property stated directly, and it fails on its own
	// because "the run root is empty later" and "nothing the run started is still alive" are not the same
	// claim — the first can be satisfied by luck of timing.
	if alive {
		t.Fatalf("G-HJ-c FAILED: a descendant of the run is STILL ALIVE %s after the run was destroyed "+
			"(pid %d, its own session). It has not written into the run root yet — this time — but the run "+
			"is not over: a run is over when nothing it started can still write.\n\n"+
			"The tree being empty right now is a fact about WHEN this arm looked, which is exactly the "+
			"reasoning `24SPILL-P20` is made of.", hjSecondLook, pid)
	}
	t.Logf("G-HJ-c PASS: %s after a destruction that reported success, the run root is still empty and no "+
		"descendant of the run survives.", hjSecondLook)
}

// hjForkedPID reads the pid the job's parent printed. The parent is the only thing writing to stdout, and it
// prints AFTER the fork returned, so a pid here means the detach was permitted by the profile.
func hjForkedPID(stdout string) (int, bool) {
	const key = "FORKED child="
	i := strings.Index(stdout, key)
	if i < 0 {
		return 0, false
	}
	rest := stdout[i+len(key):]
	if j := strings.IndexAny(rest, "\r\n"); j >= 0 {
		rest = rest[:j]
	}
	pid, err := strconv.Atoi(strings.TrimSpace(rest))
	if err != nil || pid <= 1 {
		return 0, false
	}
	return pid, true
}

func hjWaitForFile(path string, budget time.Duration) bool {
	deadline := time.Now().Add(budget)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}
