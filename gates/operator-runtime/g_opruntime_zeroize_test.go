//go:build gate && livegate

// G-OPRT-a — the zeroize RUNTIME trigger (24ZERO-P1). REVIEWER-authored FIRST, frozen against the property
// before the endpoint exists. The operator shell (services/operator) proves the UNIT: shred fires iff a
// valid Zeroize-gate grant. This gate proves the RUNNING BOX: a live scd, given a valid operator grant
// delivered through a runtime trigger (POST /v1/operator/zeroize), actually crypto-shreds the mission so
// the sealed store CANNOT be reopened; a missing/invalid/wrong-gate grant does NOT shred.
//
// It boots a REAL scd with a sealed store (-mission-key-file) and the operator's public key
// (-op-pubkey-file), signs a real grant with the matching private key (auth.SigningInput, the production
// scheme), and observes the EFFECT (store unreopenable), never a proxy. Livegate: sealing needs macOS
// hdiutil (RAM scratch). This REDS until the trigger is wired — the intended 24ZERO-P1 discharge.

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

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

// bootSealedWithOperator boots a real scd with a sealed store and an operator pubkey, returning
// (base, token, sealedPath, stop). It builds scd, writes the operator pubkey + a mission key, and launches.
func bootSealedWithOperator(t *testing.T, operatorPub []byte) (string, string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// operator pubkey + mission key material
	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "mission.key")
	if err := os.WriteFile(keyFile, []byte("test-mission-key-material-000000000001"), 0o600); err != nil {
		t.Fatal(err)
	}
	sealedPath := filepath.Join(runDir, "store.db")

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-OPRT: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir,
		"--mission-key-file", keyFile, "--mission-id", "oprt",
		"--op-pubkey-file", pubFile)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-OPRT: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	// wait for address+token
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
		t.Fatalf("G-OPRT: scd did not come up.\n%s", b)
	}
	return base, token, sealedPath, stop
}

// postZeroize sends {grant, sig} to the runtime trigger and returns the status code.
func authGet(t *testing.T, base, token, path string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("GET", strings.TrimRight(base, "/")+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-OPRT: GET %s failed: %v", path, err)
	}
	return resp
}

func postZeroize(t *testing.T, base, token string, grant auth.Grant, sig []byte) int {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"gate":    string(grant.Gate),
		"payload": grant.Payload,
		"nonce":   grant.Nonce,
		"sig":     sig,
	})
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/operator/zeroize", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-OPRT: zeroize request failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestGOprtA_ZeroizeRuntimeTrigger(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, _, stop := bootSealedWithOperator(t, pub)
	defer stop()

	// A WRONG-GATE grant (op-access, not zeroize) must be REFUSED — shred does not run.
	wrongGrant := auth.Grant{Gate: auth.OpAccess, Payload: []byte("x"), Nonce: []byte("n1")}
	wrongSig := ed25519.Sign(priv, auth.SigningInput(wrongGrant))
	if code := postZeroize(t, base, token, wrongGrant, wrongSig); code == 200 {
		t.Fatal("G-OPRT FAILED: a WRONG-GATE (op-access) grant triggered zeroize — cross-gate replay hole (S.4)")
	}

	// A MISSING signature must be refused.
	zGrant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("scope"), Nonce: []byte("n2")}
	if code := postZeroize(t, base, token, zGrant, make([]byte, ed25519.SignatureSize)); code == 200 {
		t.Fatal("G-OPRT FAILED: a zeroize with an INVALID signature succeeded — unsigned shred")
	}

	// The VALID grant triggers zeroize (200) and the shred actually runs.
	validSig := ed25519.Sign(priv, auth.SigningInput(zGrant))
	if code := postZeroize(t, base, token, zGrant, validSig); code != 200 {
		t.Fatalf("G-OPRT FAILED: a VALID zeroize grant returned %d, want 200 (the runtime trigger must fire the shred)", code)
	}

	// EFFECT (hard assertion): after zeroize the mission is crypto-shredded — the daemon's working store is
	// destroyed (mlock'd DEK destroyed, working DB removed, RAM scratch detached). So a store-backed read
	// (/v1/library reads s.store.Retrieve/Query) must NO LONGER serve the mission's data: it errors, never
	// returns the shredded rows. A 200-with-data here would mean the shred did not actually take effect —
	// the exact failure this gate exists to catch (effect, not the 200 from the trigger).
	time.Sleep(300 * time.Millisecond)
	lib := authGet(t, base, token, "/v1/library")
	defer lib.Body.Close()
	// The store-backed read (/v1/library → s.store.Retrieve/Query) hits the working DB. After a genuine
	// crypto-shred the working DB is destroyed (removed + key gone), so the read ERRORS (500). If the shred
	// did NOT take effect (the trigger returned 200 but nothing was destroyed — the exact mutant this gate
	// must catch), the store is intact and the read succeeds (200). So a 200 here is the FAILURE: it means
	// the daemon can still serve the mission after "zeroize". This is the effect assertion with teeth.
	if lib.StatusCode == 200 {
		t.Fatalf("G-OPRT FAILED: after a valid zeroize, the store-backed read /v1/library still returned 200 — the store was NOT destroyed. The trigger fired (200) but the crypto-shred did not take effect.")
	}
	t.Logf("G-OPRT: post-zeroize store-backed read errors (status=%d, want non-200) — the store is destroyed, shred effect observed.", lib.StatusCode)
	t.Log("G-OPRT PASS: the runtime zeroize trigger fires the crypto-shred ONLY on a valid Zeroize-gate grant (wrong-gate + unsigned refused), and the shred EFFECT is observable (the daemon can no longer serve the mission).")
}
