//go:build gate

// Gate G-L58-a — gates/L5.8/CONTRACT.md: GET /v1/code's `serving`/`model` fields track the artefact's
// REAL bind state across the process lifetime, never a cached flag from a past successful bind.
//
// Written against docs/design/L3.9-L5.8-code-surface.md (S1) and cmd/scd/code.go's own status()
// comment (lines 781-797, "must not report serving:true from a stale memory of a past bind"). The
// lever this gate needs (a sentinel that makes the gate-build fixture's artefact verification fail)
// does not exist yet in cmd/scd/code_gate.go — CONTRACT.md H-L58-2 names it as builder work. Until it
// lands, the armed call below still reports serving:true, and this gate is correctly RED
// (gates/README.md: the gate is frozen from here; the builder builds to it).
package l58

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// codeArtifactUnavailableSentinel is the lever CONTRACT.md specifies for code_gate.go to add: while
// this file exists under the run dir, the fixture's artefact verification must fail (serving:false).
// Named here, independently of any builder implementation, so this gate cannot be satisfied by a
// lever that merely echoes this test's own expectation.
const codeArtifactUnavailableSentinel = "code-gate-artifact-unavailable"

const bootBudget = 90 * time.Second

func TestGL58A_ServingReprobedNeverCached(t *testing.T) {
	base, token, clone := bootFixtureBinary(t)
	sentinel := filepath.Join(clone, ".run", codeArtifactUnavailableSentinel)

	// Call 1 — no lever armed: serving:true, a non-empty model.
	st := getCodeStatus(t, base, token)
	if !st.Serving || strings.TrimSpace(st.Model) == "" {
		t.Fatalf("G-L58-a FAILED: baseline GET /v1/code reported serving=%v model=%q, want serving=true\n"+
			"with a non-empty model (the fixture artefact verifies by construction with no lever armed).",
			st.Serving, st.Model)
	}

	// Call 2 — arm the lever: the VERY NEXT call must flip to serving:false, model:"".
	if err := os.WriteFile(sentinel, []byte("unavailable"), 0o644); err != nil {
		t.Fatalf("G-L58-a: writing the lever sentinel: %v", err)
	}
	st = getCodeStatus(t, base, token)
	if st.Serving {
		t.Fatalf("G-L58-a FAILED: with %s armed, GET /v1/code still reports serving=true, model=%q.\n"+
			"cmd/scd/code.go's status() must re-probe bind() on every call (24LOADOUT-P6/AA-1, 'EVERY\n"+
			"Serve, NEVER CACHED') — CONTRACT.md H-L58-2 names the lever code_gate.go's wireCode() needs\n"+
			"to add (its open/available closures are unconditional today).", codeArtifactUnavailableSentinel, st.Model)
	}
	if st.Model != "" {
		t.Fatalf("G-L58-a FAILED: with the artefact unavailable, GET /v1/code still names model=%q — a\n"+
			"model name with nothing verified behind it is exactly the docs/04 #3 shape.", st.Model)
	}

	// Call 3 — disarm: the VERY NEXT call must flip back to serving:true with no restart. This third
	// state is what proves re-probe rather than a flag that only ever flips once (e.g. at boot).
	if err := os.Remove(sentinel); err != nil {
		t.Fatalf("G-L58-a: removing the lever sentinel: %v", err)
	}
	st = getCodeStatus(t, base, token)
	if !st.Serving || strings.TrimSpace(st.Model) == "" {
		t.Fatalf("G-L58-a FAILED: after disarming %s, GET /v1/code reported serving=%v model=%q, want\n"+
			"serving=true again with no restart — a status that does not recover proves it was never a\n"+
			"live probe, only a flag.", codeArtifactUnavailableSentinel, st.Serving, st.Model)
	}
}

// --- harness ---------------------------------------------------------------------------------

type wireCodeStatus struct {
	Serving bool   `json:"serving"`
	Model   string `json:"model"`
}

func getCodeStatus(t *testing.T, base, token string) wireCodeStatus {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/code", nil)
	if err != nil {
		t.Fatalf("G-L58-a: building GET /v1/code: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // loopback address from .run/address
	if err != nil {
		t.Fatalf("G-L58-a: GET /v1/code errored at the transport level: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-L58-a: GET /v1/code returned %d, want 200.\nbody: %s", resp.StatusCode, body)
	}
	var st wireCodeStatus
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatalf("G-L58-a: GET /v1/code body did not decode: %v\nbody: %s", err, body)
	}
	return st
}

// bootFixtureBinary clones HEAD and `just run`s it under SCD_BUILD_TAGS=gate — the same seam
// gates/code/g_code_test.go's own helper of the same name uses, copied rather than imported (the two
// packages are siblings, neither exports test helpers to the other).
func bootFixtureBinary(t *testing.T) (base, token, clone string) {
	t.Helper()
	root := repoRoot(t)
	clone = filepath.Join(t.TempDir(), "clone")
	if out, err := runIn(t, root, nil, "git", "clone", "--quiet", "--no-hardlinks", root, clone); err != nil {
		t.Fatalf("l58: git clone failed: %v\n%s", err, out)
	}
	env := append(os.Environ(), "SCD_BUILD_TAGS=gate")
	if out, err := runInTimeout(t, clone, env, bootBudget, "just", "run"); err != nil {
		t.Fatalf("l58: `just run` (SCD_BUILD_TAGS=gate) did not succeed from a clean clone within %s.\n%s",
			bootBudget, out)
	}
	t.Cleanup(func() { _, _ = runIn(t, clone, nil, "just", "run-stop") })

	base = strings.TrimSpace(readRunFile(t, clone, "address"))
	if base == "" {
		t.Fatal("l58: .run/address is empty after `just run`.")
	}
	token = strings.TrimSpace(readRunFile(t, clone, "token"))
	if token == "" {
		t.Fatal("l58: .run/token missing/empty after `just run`.")
	}
	return base, token, clone
}

func readRunFile(t *testing.T, clone, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(clone, ".run", name))
	if err != nil {
		t.Fatalf("l58: .run/%s missing after `just run` (%v).", name, err)
	}
	return string(b)
}

func runIn(t *testing.T, dir string, env []string, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func runInTimeout(t *testing.T, dir string, env []string, budget time.Duration, name string, args ...string) (string, error) {
	t.Helper()
	type res struct {
		out string
		err error
	}
	done := make(chan res, 1)
	go func() {
		out, err := runIn(t, dir, env, name, args...)
		done <- res{out, err}
	}()
	select {
	case r := <-done:
		return r.out, r.err
	case <-time.After(budget):
		return "", fmt.Errorf("timed out after %s", budget)
	}
}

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
			t.Fatal("l58: could not find repo root (no go.mod above the test dir).")
		}
		dir = parent
	}
}
