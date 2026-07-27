//go:build gate && livegate

// G-OPRT-b-e2e — the WHOLE CHAIN (24OPACC-P1 + 24REDACT-P1): a real scd where an unsafe operator-facing
// answer is BLOCKED by the content guard, then a verified OpAccess grant through /v1/operator/op-access
// ENGAGES op-access, and the SAME answer now SURFACES. This proves the trigger flips the state the verb-
// path guard reads — end to end, at the wire. It is the payoff that ties the engage-trigger to the effect.

package opruntime

import (
	"bufio"
	"crypto/ed25519"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/core/auth"
)

// bootChain boots scd with an operator key, a T3 fixture model, and the guard forced unsafe — so an
// operator-facing answer screens at MAXIMUM depth and BLOCKS until op-access is engaged.
func bootChain(t *testing.T, operatorPub []byte) (string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	_ = os.MkdirAll(runDir, 0o755)
	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-OPRT-b-e2e: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir, "-op-pubkey-file", pubFile)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "SC_GATE_GUARD=unsafe", "SC_GATE_TIER=T3")
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-OPRT-b-e2e: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	var base, token string
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			base, token = strings.TrimSpace(string(a)), strings.TrimSpace(string(tk))
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if base == "" {
		b, _ := os.ReadFile(filepath.Join(dir, "scd.log"))
		stop()
		t.Fatalf("G-OPRT-b-e2e: scd did not come up.\n%s", b)
	}
	return base, token, stop
}

// askResultEmitted drives /v1/ask and reports whether the terminal `result` (the answer) was emitted.
func askResultEmitted(t *testing.T, base, token string) bool {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/ask", strings.NewReader(`{"question":"what is the appliance posture"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-OPRT-b-e2e: POST /v1/ask: %v", err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "event: result") {
			return true
		}
	}
	return false
}

func TestGOPRTbE2E_OpAccessLiftsBlockEndToEnd(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	base, token, stop := bootChain(t, pub)
	defer stop()

	// (1) Default posture: the unsafe T3 operator-facing answer is BLOCKED — no `result`.
	if askResultEmitted(t, base, token) {
		t.Fatal("G-OPRT-b-e2e FAILED (1): an unsafe T3 operator-facing answer must be BLOCKED before op-access — no result should emit")
	}

	// (2) Engage op-access through the real trigger with a verified grant.
	grant, sig := signGrant(auth.OpAccess, priv)
	if code := postOpAccess(t, base, token, grant, sig); code != 200 {
		t.Fatalf("G-OPRT-b-e2e FAILED (2): engaging op-access must succeed (200), got %d", code)
	}

	// (3) Same answer now SURFACES — the engage-trigger flipped the state the verb-path guard reads.
	if !askResultEmitted(t, base, token) {
		t.Fatal("G-OPRT-b-e2e FAILED (3): after engaging op-access, the previously-blocked answer must SURFACE (result emitted) — the whole chain")
	}
}
