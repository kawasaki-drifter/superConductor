//go:build gate && livegate

// G-PROV-b (refresh) + G-PROV-c (dark) — the rest of the provision surface (Phase 4 part 2), REVIEWER-
// authored FIRST, frozen against docs/07 §3 + docs/02 L5.5 before the handlers exist.
//
// refresh (G-PROV-b): POST /v1/provision/refresh atomically swaps the LOADOUT manifest (the signed model
// portfolio the roster reads). Token-gated. ATOMIC + fail-closed: a malformed loadout is REFUSED and the
// PREVIOUS loadout survives intact — never a half-swapped portfolio (docs/07 §3 "loadout refresh atomicity").
//
// dark (G-PROV-c): POST /v1/provision/dark is the unambiguous return-to-resting-state transition
// (docs/02 §D-L5, docs/01 §4 "provision while briefly online, THEN run dark"). PROPOSED OBSERVABLE
// EFFECT (docs-gap — dark's concrete effect is unspecified; this gate encodes the most defensible reading
// for Dave's ratification): dark CLOSES THE PROVISIONING WINDOW — after dark, the mutating provision
// endpoints (ingest, refresh) REFUSE, and the box is serving-only at rest. This is the observable, gateable
// meaning of "return to resting state" on an air-gapped appliance whose only "online" activity is provisioning.

package provision

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bootProvisionableWithLoadout boots scd with a staging dir AND a loadout path, returning the loadout path
// so the gate can observe the atomic swap. Reuses bootProvisionable's build+launch but adds -loadout-file.
func bootProvisionableWithLoadout(t *testing.T, initialLoadout string) (string, string, string, func()) {
	// Delegate to a small inline boot (bootProvisionable doesn't take a loadout path); build once here.
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	stagingDir := filepath.Join(dir, "staging")
	_ = os.MkdirAll(runDir, 0o755)
	_ = os.MkdirAll(stagingDir, 0o755)
	loadoutPath := filepath.Join(dir, "loadout.json")
	if initialLoadout != "" {
		if err := os.WriteFile(loadoutPath, []byte(initialLoadout), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, "scd")
	build := execCommand(root, "go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-PROV: build scd: %v\n%s", err, out)
	}
	cmd := execCommand(root, bin, "--run-dir", runDir, "--provision-staging-dir", stagingDir, "--loadout-file", loadoutPath)
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-PROV: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	base, token := waitAddrToken(t, runDir, dir, stop)
	return base, token, loadoutPath, stop
}

func postProvision(t *testing.T, base, token, path, body string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+path, bytes.NewReader([]byte(body)))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-PROV: POST %s failed: %v", path, err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// a minimal VALID loadout manifest (one entry) — shape per router.Manifest / provision-loadout.sh output.
const validLoadout = `{"entries":[{"name":"reason-model","ollama_tag":"olmo3-instruct:7b","capability":"reason","tier":"T1","origin":"AI2","license":"Apache-2.0","digest":"sha256:abc","engine":"gguf","priority":1,"resident":false}]}`

// G-PROV-b — refresh atomically swaps the loadout; a malformed loadout is refused and the old one survives.
func TestGProvB_RefreshAtomic(t *testing.T) {
	base, token, loadoutPath, stop := bootProvisionableWithLoadout(t, validLoadout)
	defer stop()

	// (1) Unauthenticated refresh is refused.
	if code := postProvision(t, base, "", "/v1/provision/refresh", validLoadout); code != 401 {
		t.Fatalf("G-PROV-b FAILED: unauthenticated refresh returned %d, want 401", code)
	}

	// (2) A MALFORMED loadout is refused (4xx) AND the previous loadout file is untouched (atomicity).
	before, _ := os.ReadFile(loadoutPath)
	if code := postProvision(t, base, token, "/v1/provision/refresh", "{not valid json"); code < 400 || code >= 500 {
		t.Fatalf("G-PROV-b FAILED: a malformed refresh returned %d, want a legible 4xx", code)
	}
	after, _ := os.ReadFile(loadoutPath)
	if !bytes.Equal(before, after) {
		t.Fatal("G-PROV-b FAILED: a REFUSED (malformed) refresh changed the loadout file — not atomic/fail-closed (a half-swapped portfolio)")
	}

	// (3) A VALID refresh swaps the loadout (200) and the file reflects the new content.
	newLoadout := strings.Replace(validLoadout, "reason-model", "reason-model-v2", 1)
	if code := postProvision(t, base, token, "/v1/provision/refresh", newLoadout); code != 200 {
		t.Fatalf("G-PROV-b FAILED: a valid refresh returned %d, want 200", code)
	}
	swapped, _ := os.ReadFile(loadoutPath)
	if !strings.Contains(string(swapped), "reason-model-v2") {
		t.Fatal("G-PROV-b FAILED: after a 200 refresh the loadout file does not contain the new entry — the swap did not take effect")
	}
}

// G-PROV-c — dark is the token-gated end-of-provisioning acknowledgment. Per docs/00 ("'Air-gapped' means
// no internet ... provisioned while briefly online, and then runs dark") and docs/02 L5.1 ("offline is the
// resting state ('Dark'), never an error"), DARK IS AN ENVIRONMENTAL PROPERTY — no route to the internet,
// which the OPERATOR establishes — NOT an action the box takes. The box does NOT touch/sever/probe the
// network, and no doc gives dark a server behavioral effect (no provisioning lockout). So this gate proves
// exactly what the docs support: dark requires the token (401 without) and acknowledges the transition
// (200), and — crucially — it does NOT change provisioning behavior (refresh still works after dark, since
// the box never invented a lockout).
func TestGProvC_DarkAcknowledgesTransition(t *testing.T) {
	base, token, _, stop := bootProvisionableWithLoadout(t, validLoadout)
	defer stop()

	// Unauthenticated dark is refused (token-gated write, docs/07 §3).
	if code := postProvision(t, base, "", "/v1/provision/dark", ""); code != 401 {
		t.Fatalf("G-PROV-c FAILED: unauthenticated dark returned %d, want 401", code)
	}

	// Authenticated dark acknowledges the transition → 200. No network action, no lockout.
	if code := postProvision(t, base, token, "/v1/provision/dark", ""); code != 200 {
		t.Fatalf("G-PROV-c FAILED: authenticated dark returned %d, want 200", code)
	}

	// dark does NOT gate provisioning: the docs give it no server behavioral effect, so refresh must STILL
	// work after dark. A refusal here would mean the box invented a provisioning lockout the docs never
	// specify (the exact error corrected 2026-07-27 — dark is the UI resting state, not a box action).
	if code := postProvision(t, base, token, "/v1/provision/refresh", validLoadout); code != 200 {
		t.Fatalf("G-PROV-c FAILED: post-dark refresh returned %d, want 200 — dark must NOT lock out provisioning (no doc gives dark a server behavioral effect; it is the environmental resting state, docs/00 + docs/02 L5.1)", code)
	}

	// Idempotent: dark again is still 200.
	if code := postProvision(t, base, token, "/v1/provision/dark", ""); code != 200 {
		t.Fatalf("G-PROV-c FAILED: a second dark returned %d, want 200 (idempotent acknowledgment)", code)
	}
}
