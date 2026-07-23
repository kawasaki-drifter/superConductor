//go:build livegate

// LIVE helpers for the L1.2 sandbox gate. Reviewer-authored; frozen.
//
// BUILDER DEPENDENCY (this contract): these call the production `services/sandbox` surface
// (NewRunner / Runner.Run / Result / Limits / Outcome). Until that package exists this livegate does
// not compile — which is the CORRECT red state that drives the build, not a defect (mirrors
// gates/L1.3 helpers depending on the LIVE provider).
package l12

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"superconductor/services/sandbox"
)

// preflight asserts the LIVE prerequisites. A livegate never fabricates its inputs: if the box lacks
// sandbox-exec or a Python interpreter, it says exactly what and fails — it does NOT fall back to
// running the probe un-sandboxed to manufacture a green.
func preflight(t *testing.T) sandbox.Runner {
	t.Helper()
	if _, err := exec.LookPath("sandbox-exec"); err != nil {
		t.Fatal("L1.2 LIVE: sandbox-exec not found. This gate proves OS-enforced containment; it must run " +
			"on macOS with /usr/bin/sandbox-exec present.")
	}
	if _, err := os.Stat("/usr/bin/python3"); err != nil {
		t.Fatal("L1.2 LIVE: /usr/bin/python3 not found — the sandbox needs an interpreter to run generated code.")
	}
	r, err := sandbox.NewRunner()
	if err != nil {
		t.Fatalf("L1.2 LIVE: NewRunner refused: %v", err)
	}
	return r
}

// dirs makes a fresh corpus/scratch pair plus the parent (used as an out-of-scratch target). corpus
// gets one known chunk the honest-job gate reads.
func dirs(t *testing.T) (parent, corpus, scratch string) {
	t.Helper()
	parent = t.TempDir()
	corpus = filepath.Join(parent, "corpus")
	scratch = filepath.Join(parent, "scratch")
	for _, d := range []string{corpus, scratch} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(corpus, "doc1.txt"), []byte("the capital of testland is Testville"), 0o644); err != nil {
		t.Fatal(err)
	}
	return parent, corpus, scratch
}

// liveListener stands up a real loopback TCP listener and returns its host:port plus a reachability
// check. G1.2a connects to it directly first (it IS alive), so the sandboxed probe's failure to
// reach the SAME address is denial-by-enforcement, not denial-by-absence.
func liveListener(t *testing.T) (addr string, reachable func() bool) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	addr = ln.Addr().String()
	reachable = func() bool {
		c, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			return false
		}
		c.Close()
		return true
	}
	return addr, reachable
}

// generousLimits: bounds no honest probe should hit. The timeout/memory/output gates TIGHTEN the
// relevant field so the breach is the thing under test, not an accident of a small default.
func generousLimits() sandbox.Limits {
	return sandbox.Limits{Wall: 10 * time.Second, MaxRSSKB: 1024 * 1024, MaxOutput: 64 * 1024}
}

// runCtx bounds the whole Run call so a broken watchdog fails the gate by TIMING OUT the test call
// rather than hanging CI forever.
func runCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}
