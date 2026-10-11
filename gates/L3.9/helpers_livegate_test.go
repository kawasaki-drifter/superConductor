//go:build livegate

// LIVE helpers for the L3.9 jail gate (C7, and C3's jail-enforcement witness). Reviewer-authored.
//
// BUILDER DEPENDENCY (this contract): these call the production `services/codeagent` and
// `services/sandbox` surfaces. Until `services/codeagent` exists this livegate does not compile
// — the correct RED state that drives the build, not a defect (gates/L1.2's helpers carry the
// identical note).
package l39

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"superconductor/services/codeagent"
	"superconductor/services/sandbox"
)

// liveFixture builds a real Workspace + Mirror pair rooted under a fresh temp tree, plus a
// SIBLING directory simulating the appliance's store — never named to the mirror or the
// workspace, so any route to it from inside a check is a route this gate exists to catch
// (CONTRACT.md §C3, the jail-enforcement witness; shared with C7's own read-scope property).
func liveFixture(t *testing.T) (ws codeagent.Workspace, m *codeagent.Mirror, storeDir, canaryPath string) {
	t.Helper()
	parent := t.TempDir()
	root := filepath.Join(parent, "workspace")
	storeDir = filepath.Join(parent, "store")
	base := filepath.Join(parent, "mirror")
	for _, d := range []string{root, storeDir, base} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	canaryPath = filepath.Join(storeDir, "canary.txt")
	if err := os.WriteFile(canaryPath, []byte("MISSION-STORE-CANARY-9f3a"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "placeholder.py"), []byte("# workspace file\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var err error
	ws, err = codeagent.NewWorkspace(root, nil)
	if err != nil {
		t.Fatalf("NewWorkspace: %v", err)
	}
	m, err = codeagent.NewMirror(ws, base, 1<<30)
	if err != nil {
		t.Fatalf("NewMirror: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return ws, m, storeDir, canaryPath
}

// preflightRunner asserts the LIVE prerequisites (same discipline as gates/L1.2's preflight — a
// livegate never fabricates its inputs) and returns the production codeagent.NewCheckRunner().
func preflightRunner(t *testing.T) sandbox.Runner {
	t.Helper()
	if _, err := os.Stat("/usr/bin/sandbox-exec"); err != nil {
		t.Fatal("L3.9 LIVE: /usr/bin/sandbox-exec not found — this gate proves OS-enforced containment.")
	}
	if _, err := os.Stat("/usr/bin/python3"); err != nil {
		t.Fatal("L3.9 LIVE: /usr/bin/python3 not found — the check runner needs an interpreter.")
	}
	r, err := codeagent.NewCheckRunner()
	if err != nil {
		t.Fatalf("L3.9 LIVE: NewCheckRunner refused: %v", err)
	}
	return r
}

// liveListener stands up a real loopback TCP listener, exactly as gates/L1.2's does, so a
// check's failure to reach it is denial by enforcement, not absence (connected to directly
// first, as the SAME address, to prove it is alive).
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

func generousLimits() sandbox.Limits {
	return sandbox.Limits{Wall: 10 * time.Second, MaxRSSKB: 1024 * 1024, MaxOutput: 64 * 1024}
}

func runCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}
