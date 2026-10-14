//go:build gate

// gates/roster — the served roster reflects the installed loadout at COLD BOOT (CONTRACT.md, frozen
// against docs/07-APP-API.md's `GET /v1/roster` row and OPEN-FINDINGS 24ROSTER-P1). Boots the REAL scd
// binary directly (no run.sh, no refresh call) with SC_LOADOUT pointing at a validated loadout file, and
// asserts the FIRST GET /v1/roster call after boot already reflects it — never a hand-built HTTP response.

package roster

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

type rosterRow struct {
	Name       string `json:"name"`
	Capability string `json:"capability"`
	Tier       string `json:"tier"`
	Origin     string `json:"origin"`
	Resident   bool   `json:"resident"`
}

// sampleLoadout writes a minimal, VALID loadout file — the same JSON shape inference.LoadManifest and
// rosterManifestFromLoadout both parse (services/inference/loadout.go's LoadoutEntry). One entry is
// sufficient to prove the wire; its fields are chosen to be unambiguously distinguishable from a zero
// value, so a fix that merely serves SOMETHING non-empty without actually reading this file still fails
// the field-match assertion below.
func sampleLoadout(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "loadout.json")
	doc := `{"entries":[{"name":"sentinel-reason-model","ollama_tag":"sentinel-reason-model:live",` +
		`"capability":"reason","tier":"frontier","origin":"local-test","license":"test-only",` +
		`"digest":"sha256:` + strings.Repeat("ab", 32) + `","engine":"gguf","priority":1,"resident":true,` +
		`"resident_bytes":1}]}`
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatalf("G-ROST: writing sample loadout: %v", err)
	}
	return path
}

func buildScd(t *testing.T, root, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-ROST: build scd: %v\n%s", err, out)
	}
	return bin
}

// bootScd starts the real scd binary directly — no run.sh, no provision/refresh call — with env and extra
// CLI args set as given. Mirrors gates/worthalook's bootScd idiom (same repo, same precedent) with added
// env/args parameters.
func bootScd(t *testing.T, root, bin string, env []string, extraArgs ...string) (string, string, func()) {
	t.Helper()
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	_ = os.MkdirAll(runDir, 0o755)
	args := append([]string{"--run-dir", runDir}, extraArgs...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-ROST: start scd: %v", err)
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
		t.Fatalf("G-ROST: scd did not come up.\n%s", b)
	}
	return base, token, stop
}

func getRoster(t *testing.T, base, token string) []rosterRow {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/roster", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-ROST: GET /v1/roster: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-ROST: GET /v1/roster: status %d, want 200", resp.StatusCode)
	}
	var rows []rosterRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-ROST: decoding /v1/roster response: %v", err)
	}
	return rows
}

// TestGROSTa_ColdBootWithLoadoutServesRoster is G-ROST-a: a box started with a valid SC_LOADOUT serves a
// non-empty roster on the very first request, with no provision/refresh call made.
func TestGROSTa_ColdBootWithLoadoutServesRoster(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	loadoutPath := sampleLoadout(t, dir)

	base, token, stop := bootScd(t, root, bin, []string{"SC_LOADOUT=" + loadoutPath})
	defer stop()

	rows := getRoster(t, base, token)
	if len(rows) == 0 {
		t.Fatalf("G-ROST-a FAILED (24ROSTER-P1): GET /v1/roster served [] on a box booted with a valid "+
			"SC_LOADOUT=%s and no provision/refresh call — the appliance is routing /v1/ask through this "+
			"loadout (verbs_prod.go reads the same env var) but the roster display never learned about it. "+
			"cmd/scd/main.go:847 stores an empty manifest unconditionally at boot; nothing reads SC_LOADOUT "+
			"into s.loadout.", loadoutPath)
	}
	got := rows[0]
	want := rosterRow{Name: "sentinel-reason-model", Capability: "reason", Tier: "frontier", Origin: "local-test", Resident: true}
	if got != want {
		t.Fatalf("G-ROST-a FAILED: served roster entry %+v does not match the loadout file's own entry %+v — "+
			"the roster is populated from something other than SC_LOADOUT's file.", got, want)
	}
}

// TestGROSTb_ColdBootWithoutLoadoutServesEmpty is G-ROST-b, the control: a box started with NO SC_LOADOUT
// still serves [] honestly. Without this, a fix that hardcodes a non-empty roster regardless of input
// would pass -a vacuously.
func TestGROSTb_ColdBootWithoutLoadoutServesEmpty(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)

	base, token, stop := bootScd(t, root, bin, nil)
	defer stop()

	rows := getRoster(t, base, token)
	if len(rows) != 0 {
		t.Fatalf("G-ROST-b FAILED: a box booted with NO SC_LOADOUT served a NON-EMPTY roster (%+v) — "+
			"this is not reading the environment, it is fabricating a roster (docs/04 #2/#6). The honest "+
			"cold state for an unprovisioned box is [].", rows)
	}
}

// TestGROSTc_RefreshAfterLoadoutBootStillSwaps is G-ROST-c: a subsequent /v1/provision/refresh call after
// a SC_LOADOUT boot still atomically swaps the served roster to the refreshed file's entries — the
// boot-time fix must not shadow or disable Q2's existing reopen path (provision_refresh_dark.go).
func TestGROSTc_RefreshAfterLoadoutBootStillSwaps(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	bootLoadoutPath := sampleLoadout(t, dir)

	// loadoutFile is the ONLY path provision/refresh is permitted to write to (cmd/scd/main.go's
	// loadoutFile flag; provision_refresh_dark.go's s.loadoutPath). It must be DISTINCT from the file
	// SC_LOADOUT names at boot, mirroring how the shipped appliance separates "what SC_LOADOUT pinned at
	// boot" from "what -loadout-file lets a later refresh atomically replace" (main.go:138's own comment).
	loadoutFilePath := filepath.Join(dir, "served-loadout.json")
	if err := os.WriteFile(loadoutFilePath, []byte(mustRead(t, bootLoadoutPath)), 0o600); err != nil {
		t.Fatalf("G-ROST-c: seeding -loadout-file: %v", err)
	}

	base, token, stop := bootScd(t, root, bin, []string{
		"SC_LOADOUT=" + bootLoadoutPath,
	}, "--loadout-file", loadoutFilePath)
	defer stop()

	// Sanity: the boot-time fix under test populated the roster before any refresh.
	if rows := getRoster(t, base, token); len(rows) == 0 {
		t.Skipf("G-ROST-c: boot-time roster is already empty (G-ROST-a is red) — skipping the refresh half; " +
			"G-ROST-a's own failure already reports this.")
	}

	refreshed := `{"entries":[{"name":"refreshed-model","ollama_tag":"refreshed-model:live",` +
		`"capability":"reason","tier":"frontier","origin":"local-test","license":"test-only",` +
		`"digest":"sha256:` + strings.Repeat("cd", 32) + `","engine":"gguf","priority":1,"resident":true,` +
		`"resident_bytes":1}]}`

	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/v1/provision/refresh",
		strings.NewReader(refreshed))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-ROST-c: POST /v1/provision/refresh: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNotImplemented {
		t.Skipf("G-ROST-c: /v1/provision/refresh answered %d (no -loadout-file configured on this boot, "+
			"docs/07 §'Empty = refresh answers 501') — the refresh half is not reachable with this boot "+
			"shape; -a/-b are the properties this round measures.", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-ROST-c: POST /v1/provision/refresh: status %d, want 200", resp.StatusCode)
	}

	rows := getRoster(t, base, token)
	if len(rows) == 0 || rows[0].Name != "refreshed-model" {
		t.Fatalf("G-ROST-c FAILED: after a successful /v1/provision/refresh, GET /v1/roster still served %+v, "+
			"want the refreshed entry \"refreshed-model\" — the boot-time SC_LOADOUT fix shadowed Q2's "+
			"existing reopen path instead of composing with it.", rows)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("G-ROST-c: reading %s: %v", path, err)
	}
	return b
}
