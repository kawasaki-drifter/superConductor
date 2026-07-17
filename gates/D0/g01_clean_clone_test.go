//go:build gate

// Gate G0.1 — `just run` works from a CLEAN CLONE.  docs/02-DELIVERABLES.md D0.1
//
// Why it is gate #1: a previous build had NO WAY TO RUN IT FOR SIX WEEKS. Every proof
// launched binaries inside a test and tore them down; nobody ever brought the stack up and
// used it. The clone is the point — "works on the machine that built it" is how that hid.
package d0

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

// startToAnswer is the budget from SERVICE START to /v1/status returning 200.
//
// Deliberately NOT a budget on the whole clean-clone run. A timeout covering the build has to
// be raised every time the tree grows — and A NUMBER THAT GETS RAISED WHENEVER IT FAILS IS
// NOT A GATE. Build takes what it takes; start-to-answering is an appliance property and must
// not drift.
const startToAnswer = 10 * time.Second

func TestG01_CleanCloneRunsAndAnswers(t *testing.T) {
	root := repoRoot(t)
	clone := filepath.Join(t.TempDir(), "clone")

	// Clone HEAD — not the working tree. An uncommitted file that makes `just run` work is
	// exactly the failure this gate exists to catch.
	run(t, root, "git", "clone", "--quiet", "--no-hardlinks", root, clone)

	if out, err := runAllowFail(t, clone, "just", "run"); err != nil {
		t.Fatalf("G0.1 FAILED: `just run` did not succeed from a clean clone.\n%s", out)
	}
	t.Cleanup(func() { _, _ = runAllowFail(t, clone, "just", "run-stop") })

	// /v1/status must answer WITHOUT a model runtime. Status is skeleton-truth, not a model
	// probe — a clean clone with no Ollama must pass, or the gate fails for reasons that have
	// nothing to do with the skeleton.
	deadline := time.Now().Add(startToAnswer)
	var lastErr error
	up := false
	for time.Now().Before(deadline) {
		resp, err := http.Get(statusURL(t, clone))
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				up = true
				break
			}
			lastErr = errStatus(resp.StatusCode)
		} else {
			lastErr = err
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !up {
		t.Fatalf("G0.1 FAILED: /v1/status did not return 200 within %s of start. last: %v\n"+
			"If this failed because no model runtime is present, the gate is right and the implementation "+
			"is wrong: status must answer with no model loaded.", startToAnswer, lastErr)
	}

	// run-stop must leave nothing behind. A "stop" that leaks processes is a fake control —
	// a previous build's supervisor crash-looped every 10s forever, and a double-Wait left it
	// BELIEVING it had restarted, silently, forever.
	if out, err := runAllowFail(t, clone, "just", "run-stop"); err != nil {
		t.Fatalf("G0.1 FAILED: `just run-stop` errored.\n%s", out)
	}
	if leaked := leakedProcesses(t, clone); len(leaked) > 0 {
		t.Fatalf("G0.1 FAILED: `just run-stop` left processes running: %v. A stop that does not stop "+
			"is a fake control.", leaked)
	}
}
