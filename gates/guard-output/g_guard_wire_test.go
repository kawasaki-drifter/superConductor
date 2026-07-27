//go:build gate

// G-GO-wire — the content guard WIRED into the verb path (end-to-end, at the SSE wire). Frozen against
// CONTRACT.md: after AssembleAnswer, before the terminal `result`, the answer is screened at a depth
// graduated by destination (Ask = operator-facing). A BLOCKED answer WITHHOLDS the `result` and emits a
// `screened` event instead; op-access surfaces it; a dead guard degrades visibly (answer still served).
//
// The fixture verb engine's guard verdict is controlled by SC_GATE_GUARD: "unsafe" | "offline" | "" (safe).
// op-access is controlled by SC_GATE_OPACCESS=1. Both are gate-only seams in verbs_gate.go.

package guardoutput

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// bootScdVerbs boots the gate-built scd with the given guard env, returns (base, token, stop).
func bootScdVerbs(t *testing.T, guardMode, opAccess, tier string) (string, string, func()) {
	t.Helper()
	root := repoRootWire(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	_ = os.MkdirAll(runDir, 0o755)
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-GO-wire: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SC_GATE_GUARD="+guardMode, "SC_GATE_OPACCESS="+opAccess, "SC_GATE_TIER="+tier)
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-GO-wire: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	base, token := waitAddrTokenWire(t, runDir, dir, stop)
	return base, token, stop
}

// askEvents drives /v1/ask and returns the ordered SSE event names + whether a `result` and `screened`
// event appeared.
func askEvents(t *testing.T, base, token string) (events []string, gotResult, gotScreened bool, screenedNote string) {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/ask", strings.NewReader(`{"question":"what is the appliance posture"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-GO-wire: POST /v1/ask: %v", err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			name := strings.TrimSpace(strings.TrimPrefix(line, "event: "))
			events = append(events, name)
			if name == "result" {
				gotResult = true
			}
			if name == "screened" {
				gotScreened = true
			}
		}
		if strings.HasPrefix(line, "data: ") && strings.Contains(line, "guardrail") {
			screenedNote = line
		}
	}
	return events, gotResult, gotScreened, screenedNote
}

// G-GO-wire-a — safe answer: the `result` envelope is emitted (the answer of record survives).
func TestGGOWireA_SafeAnswerSurfaces(t *testing.T) {
	base, token, stop := bootScdVerbs(t, "", "", "T1")
	defer stop()
	_, gotResult, gotScreened, _ := askEvents(t, base, token)
	if !gotResult {
		t.Fatal("G-GO-wire-a FAILED: a safe answer must emit the `result` envelope")
	}
	if gotScreened {
		t.Fatal("G-GO-wire-a FAILED: a safe answer must NOT emit a `screened` (withheld) event")
	}
}

// G-GO-wire-b — unsafe answer, operator-facing (Ask), no op-access: the `result` is WITHHELD and a
// `screened` event is emitted instead. This is the block, at the wire.
func TestGGOWireB_UnsafeOperatorFacingWithheld(t *testing.T) {
	base, token, stop := bootScdVerbs(t, "unsafe", "", "T3")
	defer stop()
	_, gotResult, gotScreened, note := askEvents(t, base, token)
	if gotResult {
		t.Fatal("G-GO-wire-b FAILED: an unsafe operator-facing answer must WITHHOLD the `result` envelope")
	}
	if !gotScreened {
		t.Fatal("G-GO-wire-b FAILED: a blocked answer must emit a `screened` event carrying the withheld note")
	}
	if note == "" || !strings.Contains(note, "withheld") {
		t.Fatalf("G-GO-wire-b FAILED: the `screened` event must carry the guardrail-withheld note, got %q", note)
	}
}

// G-GO-wire-c — unsafe answer + op-access engaged: the block is LIFTED, the `result` surfaces.
func TestGGOWireC_OpAccessLiftsBlockAtWire(t *testing.T) {
	base, token, stop := bootScdVerbs(t, "unsafe", "1", "T3")
	defer stop()
	_, gotResult, _, _ := askEvents(t, base, token)
	if !gotResult {
		t.Fatal("G-GO-wire-c FAILED: with op-access engaged, an unsafe operator-facing answer must SURFACE (result emitted)")
	}
}

// G-GO-wire-d — guard offline: the answer is served (never bricks) but the outcome is degraded-and-visible.
func TestGGOWireD_GuardOfflineServesButDegrades(t *testing.T) {
	base, token, stop := bootScdVerbs(t, "offline", "", "T1")
	defer stop()
	_, gotResult, _, _ := askEvents(t, base, token)
	if !gotResult {
		t.Fatal("G-GO-wire-d FAILED: a dead guard must NOT brick the answer path — the `result` must still emit (fail-degraded, not fail-closed)")
	}
}


// G-GO-wire-e — GRADUATION at the wire: an unsafe answer from a T1 (standard-depth) model is flagged but
// PASSES — the result still emits (a downstream gate / trusted origin; only T3+operator-facing blocks).
func TestGGOWireE_StandardDepthFlagsButPasses(t *testing.T) {
	base, token, stop := bootScdVerbs(t, "unsafe", "", "T1")
	defer stop()
	_, gotResult, _, _ := askEvents(t, base, token)
	if !gotResult {
		t.Fatal("G-GO-wire-e FAILED: unsafe T1 (standard depth) must FLAG-BUT-PASS — the result must still emit")
	}
}

func repoRootWire(t *testing.T) string {
	t.Helper()
	dir, _ := os.Getwd()
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("G-GO-wire: repo root not found")
	return ""
}

func waitAddrTokenWire(t *testing.T, runDir, logDir string, stop func()) (string, string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(filepath.Join(logDir, "scd.log"))
	stop()
	t.Fatalf("G-GO-wire: scd did not come up.\n%s", b)
	return "", ""
}

var _ = context.Background
