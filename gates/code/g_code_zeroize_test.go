//go:build gate && livegate

// G-CODEs — ZEROIZE DESTROYS AN OPEN CODE MIRROR (24CODE-P3 item 3, C2). Reviewer-authored against
// OPEN-FINDINGS 24CODE-P3, BEFORE any fix exists. The boot-sweep half of the same promise is G-CODEr
// (gate-only, no sealed mission needed); this half needs a REAL sealed mission + RAM scratch (the same
// reason `gates/operator-runtime`'s G-OPRT-a is `gate && livegate`), so it is a separate file rather than
// a second subtest crammed into a gate-only one.
//
// It needs no HTTP code route: a code session's mirror lives at a fixed path (codeRoot() under the run
// dir, cmd/scd/code.go), so real content is planted there directly AFTER a sealed boot — standing in for
// an open session's model-generated edits — then a VALID operator zeroize grant is fired over the real
// runtime trigger (POST /v1/operator/zeroize), and the mirror content's survival is the effect this gate
// observes, never the 200 status alone (the same discipline G-OPRT-a's own header names).
package code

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

const zeroizeCanary = "G-CODEs-OPEN-MIRROR-CANARY"

// bootSealedForZeroize boots a real, unmodified scd with a sealed store and an operator pubkey —
// g_opruntime_zeroize_test.go's own bootSealedWithOperator, copied rather than imported (that function
// lives in a different test package, gates/operator-runtime, and gate test packages do not import one
// another — gates/README.md's "one place for tests to live" is about product code, not a licence to
// reach across gate units for harness plumbing).
func bootSealedForZeroize(t *testing.T, operatorPub []byte) (base, token, runDir string, stop func()) {
	t.Helper()
	root := sweepRepoRoot(t)
	dir := t.TempDir()
	runDir = filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pubFile := filepath.Join(dir, "op.pub")
	if err := os.WriteFile(pubFile, operatorPub, 0o600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "mission.key")
	if err := os.WriteFile(keyFile, []byte("test-mission-key-material-g-codes-0001"), 0o600); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CODEs: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir,
		"--mission-key-file", keyFile, "--mission-id", "g-codes",
		"--op-pubkey-file", pubFile)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CODEs: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(20 * time.Second)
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
		t.Fatalf("G-CODEs: scd did not come up (sealed mission + op-pubkey).\n%s", b)
	}
	return base, token, runDir, stop
}

func postZeroizeGrant(t *testing.T, base, token string, grant auth.Grant, sig []byte) int {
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
		t.Fatalf("G-CODEs: zeroize request failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestGCodes_ZeroizeDestroysAnOpenMirror(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	base, token, runDir, stop := bootSealedForZeroize(t, pub)
	defer stop()

	// Real content in a mirror directory, planted AFTER boot — standing in for an open session's
	// model-generated edits, the mission-adjacent content C2's own CONTRACT text (and ComputeHalf's
	// identical argument for the compute root) says a zeroize must reach.
	codeRootDir := filepath.Join(runDir, "code")
	if err := os.MkdirAll(codeRootDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mirrorDir, err := os.MkdirTemp(codeRootDir, "mirror-")
	if err != nil {
		t.Fatalf("G-CODEs: planting the open mirror: %v", err)
	}
	canaryPath := filepath.Join(mirrorDir, "session_edit.py")
	if err := os.WriteFile(canaryPath, []byte(zeroizeCanary), 0o644); err != nil {
		t.Fatal(err)
	}

	grant := auth.Grant{Gate: auth.Zeroize, Payload: []byte("g-codes-scope"), Nonce: []byte("g-codes-n1")}
	sig := ed25519.Sign(priv, auth.SigningInput(grant))
	if code := postZeroizeGrant(t, base, token, grant, sig); code != 200 {
		t.Fatalf("G-CODEs: a VALID zeroize grant returned %d, want 200", code)
	}

	// Give the shred composition a moment to run (same margin G-OPRT-a's own effect check uses).
	time.Sleep(300 * time.Millisecond)

	if b, rerr := os.ReadFile(canaryPath); rerr == nil && strings.Contains(string(b), zeroizeCanary) {
		t.Fatalf("G-CODEs FAILED (24CODE-P3 item 3): /v1/operator/zeroize answered 200 {\"zeroized\":true} "+
			"and a code session's mirror content at %s is STILL READABLE. main()'s zeroize composition "+
			"(shredHalves) appends knowledge.StagingHalf/knowledge.ComputeHalf/sealed.ShredHalf and the key "+
			"halves, but nothing appends a half for codeRoot() — docs/00 §3's \"one zeroize renders the "+
			"whole workspace unrecoverable\" is false for this root, the identical shape CENSUS-TRACKB-"+
			"SEAL-S1 closed for computeRoot().", canaryPath)
	}
	t.Log("G-CODEs PASS: zeroize destroyed the open code mirror's content.")
}
