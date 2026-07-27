//go:build gate && livegate

// G-OPRT-b — the op-access ENGAGE runtime trigger (24OPACC-P1). REVIEWER-authored FIRST, frozen against
// the contract before the endpoint exists. Contract: docs/02 S.4 "Operator auth (SE) + audit. Guards
// zeroize AND op-access. Signature bound to what was authorised ... domain-separated per gate"; docs/02 S.5
// "Op-access mode — turns off content refusals + redaction, nothing else. Engagement logged"; docs/01 §6
// "Gated behind SE identity; engagement logged — who, when." The operator shell proves the UNIT
// (EngageOpAccess engages iff a valid OpAccess grant). This proves the RUNNING BOX: a live scd, given a
// valid operator grant through POST /v1/operator/op-access, actually flips the op-access state that the
// verb-path content guard reads; a missing/invalid/WRONG-GATE (zeroize) grant does NOT engage.
//
// It boots a real scd with the operator pubkey (NO sealed mission needed — op-access is not zeroize),
// signs a real grant with the matching private key (auth.SigningInput, the production scheme), and
// observes the EFFECT. REDS until the trigger is wired — the intended 24OPACC-P1 discharge.

package opruntime

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/core/auth"
)

// bootWithOperatorNoSeal boots a real scd with an operator pubkey but NO sealed mission (a cold box —
// op-access must still arm; only zeroize needs something to shred).
func bootWithOperatorNoSeal(t *testing.T, operatorPub []byte) (string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-OPRT-b: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir, "-op-pubkey-file", pubFile)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-OPRT-b: start scd: %v", err)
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
		t.Fatalf("G-OPRT-b: scd did not come up.\n%s", b)
	}
	return base, token, stop
}

// signGrant builds + signs a grant for gate g with priv (the production scheme).
func signGrant(g auth.Gate, priv ed25519.PrivateKey) (auth.Grant, []byte) {
	grant := auth.Grant{Gate: g, Payload: []byte("engage"), Nonce: []byte("nonce-opaccess-1")}
	sig := ed25519.Sign(priv, auth.SigningInput(grant))
	return grant, sig
}

// postOpAccess POSTs a grant to /v1/operator/op-access and returns the status code.
func postOpAccess(t *testing.T, base, token string, grant auth.Grant, sig []byte) int {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"gate": string(grant.Gate), "payload": grant.Payload, "nonce": grant.Nonce, "sig": sig,
	})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/operator/op-access", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-OPRT-b: POST /v1/operator/op-access: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// opAccessState reads the op-access engaged state the box reports (GET /v1/operator/op-access).
func opAccessState(t *testing.T, base, token string) (int, bool) {
	t.Helper()
	req, _ := http.NewRequest("GET", strings.TrimRight(base, "/")+"/v1/operator/op-access", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-OPRT-b: GET /v1/operator/op-access: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return resp.StatusCode, false
	}
	var out struct {
		Engaged bool `json:"engaged"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return 200, out.Engaged
}

// G-OPRT-b — a valid OpAccess grant ENGAGES op-access; the state flips from false to true.
func TestGOPRTb_ValidGrantEngagesOpAccess(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	base, token, stop := bootWithOperatorNoSeal(t, pub)
	defer stop()

	// Before: not engaged.
	if code, engaged := opAccessState(t, base, token); code != 200 || engaged {
		t.Fatalf("G-OPRT-b FAILED: before engage, state must be 200 + engaged=false, got %d/%v", code, engaged)
	}
	// A valid OpAccess grant engages.
	grant, sig := signGrant(auth.OpAccess, priv)
	if code := postOpAccess(t, base, token, grant, sig); code != 200 {
		t.Fatalf("G-OPRT-b FAILED: a valid OpAccess grant must engage (200), got %d", code)
	}
	// After: engaged.
	if code, engaged := opAccessState(t, base, token); code != 200 || !engaged {
		t.Fatalf("G-OPRT-b FAILED: after a valid engage, state must be engaged=true, got %d/%v", code, engaged)
	}
}

// G-OPRT-b2 — a WRONG-GATE grant (a valid Zeroize grant) does NOT engage op-access (S.4 domain separation).
func TestGOPRTb2_CrossGateReplayRefused(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	base, token, stop := bootWithOperatorNoSeal(t, pub)
	defer stop()

	// A grant validly signed but FOR THE ZEROIZE GATE must not engage op-access.
	grant, sig := signGrant(auth.Zeroize, priv)
	if code := postOpAccess(t, base, token, grant, sig); code != 401 {
		t.Fatalf("G-OPRT-b2 FAILED: a Zeroize-gate grant must be REFUSED (401) at the op-access trigger, got %d", code)
	}
	if _, engaged := opAccessState(t, base, token); engaged {
		t.Fatal("G-OPRT-b2 FAILED: a cross-gate replay must NOT engage op-access (S.4 domain separation)")
	}
}

// G-OPRT-b3 — an unsigned / garbage grant does NOT engage.
func TestGOPRTb3_UnsignedRefused(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(nil)
	base, token, stop := bootWithOperatorNoSeal(t, pub)
	defer stop()
	grant := auth.Grant{Gate: auth.OpAccess, Payload: []byte("engage"), Nonce: []byte("n")}
	if code := postOpAccess(t, base, token, grant, make([]byte, ed25519.SignatureSize)); code != 401 {
		t.Fatalf("G-OPRT-b3 FAILED: a zero/garbage signature must be refused (401), got %d", code)
	}
	if _, engaged := opAccessState(t, base, token); engaged {
		t.Fatal("G-OPRT-b3 FAILED: an unsigned grant must NOT engage")
	}
}
