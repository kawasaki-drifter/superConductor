//go:build gate

// G-REOPEN-a + G-REOPEN-b — BUILD-QUEUE Q2 (online store/loadout reopen), REVIEWER-authored FIRST,
// frozen against docs/07 §3 + docs/01 §4 + docs/00 §2-§3 before the reopen exists.
//
// Property (see gates/provision-reopen/CONTRACT.md): a successful POST /v1/provision/refresh atomically
// swaps the SERVED loadout in the running process, so GET /v1/roster reflects the new portfolio WITHOUT a
// restart. Today refresh renames a file on disk (cmd/scd/provision_refresh_dark.go) and the served
// s.loadout (read by handleRoster) is never updated — a docs/04 timestamp-lie ("refreshed" = "true next
// boot"). These two gates observe the SERVED surface (/v1/roster), never the loadout FILE — the file is
// the proxy G-PROV-b already owns, and it is blind to exactly the Q2 gap. They are deterministic (a
// loadout refresh needs no embedder); the store half (ingest) is the livegate G-REOPEN-c.
//
// RED until the reopen is built: today refresh returns 200 but /v1/roster stays [] (s.loadout untouched).

package reopen

import (
	"bytes"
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

// loadoutWithEntry builds a minimal VALID loadout manifest (inference.LoadManifest shape, per
// gates/provision validLoadout) whose single entry carries the given name — so the served roster's
// `name` field (handleRoster reads router.Entry.Name) is a stable, distinguishable oracle.
func loadoutWithEntry(name string) string {
	return `{"entries":[{"name":"` + name + `","ollama_tag":"olmo3-instruct:7b","capability":"reason",` +
		`"tier":"T1","origin":"AI2","license":"Apache-2.0","digest":"sha256:abc","engine":"gguf",` +
		`"priority":1,"resident":false}]}`
}

// bootWithLoadout boots a real scd with a loadout file (seeded valid) and a staging dir, returning
// (base, token, loadoutPath, stop). Self-contained (does not import the frozen gates/provision helpers).
func bootWithLoadout(t *testing.T, initial string) (string, string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	stagingDir := filepath.Join(dir, "staging")
	_ = os.MkdirAll(runDir, 0o755)
	_ = os.MkdirAll(stagingDir, 0o755)
	loadoutPath := filepath.Join(dir, "loadout.json")
	if err := os.WriteFile(loadoutPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-REOPEN: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir, "--provision-staging-dir", stagingDir, "--loadout-file", loadoutPath)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-REOPEN: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	base, token := waitAddrToken(t, runDir, dir, stop)
	return base, token, loadoutPath, stop
}

func waitAddrToken(t *testing.T, runDir, logDir string, stop func()) (string, string) {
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
	t.Fatalf("G-REOPEN: scd did not come up.\n%s", b)
	return "", ""
}

func refresh(t *testing.T, base, token, body string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", strings.TrimRight(base, "/")+"/v1/provision/refresh", bytes.NewReader([]byte(body)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-REOPEN: refresh POST failed: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// rosterNames returns the SERVED loadout entry names from GET /v1/roster (the observable Q2 effect).
func rosterNames(t *testing.T, base, token string) []string {
	t.Helper()
	req, _ := http.NewRequest("GET", strings.TrimRight(base, "/")+"/v1/roster", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-REOPEN: roster GET failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-REOPEN: GET /v1/roster returned %d, want 200 (authed read, docs/07 §2)", resp.StatusCode)
	}
	var rows []struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		t.Fatalf("G-REOPEN: roster did not decode: %v", err)
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, r.Name)
	}
	return names
}

func contains(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

// G-REOPEN-a — the loadout reopen takes effect on the SERVED roster without a restart, and it is a LIVE
// re-read (refresh→B ⇒ roster==B; refresh→C ⇒ roster==C and no longer B). Distinct names, so "serves B"
// is not satisfiable by the boot state, and C-replaces-B rejects a one-shot boot load.
func TestGReopenA_LoadoutServedSwap(t *testing.T) {
	base, token, _, stop := bootWithLoadout(t, loadoutWithEntry("reopen-boot"))
	defer stop()

	// refresh to loadout B — a successful refresh must make the served roster reflect B.
	if code := refresh(t, base, token, loadoutWithEntry("reopen-bravo")); code != 200 {
		t.Fatalf("G-REOPEN-a FAILED: refresh to loadout B returned %d, want 200", code)
	}
	names := rosterNames(t, base, token)
	if !contains(names, "reopen-bravo") {
		t.Fatalf("G-REOPEN-a FAILED: after a 200 refresh, GET /v1/roster does not serve the new entry "+
			"'reopen-bravo' (served %v). The refresh renamed the loadout FILE but the running process's "+
			"served loadout (s.loadout) was not reopened — the reopen took effect only at next boot "+
			"(docs/04 timestamp-lie; 24PROV-P1 'STILL UNBUILT').", names)
	}

	// refresh to loadout C — the served roster must now reflect C and NO LONGER B (a live re-read, not a
	// one-shot boot load, not a merge).
	if code := refresh(t, base, token, loadoutWithEntry("reopen-charlie")); code != 200 {
		t.Fatalf("G-REOPEN-a FAILED: refresh to loadout C returned %d, want 200", code)
	}
	names = rosterNames(t, base, token)
	if !contains(names, "reopen-charlie") {
		t.Fatalf("G-REOPEN-a FAILED: after a second refresh, /v1/roster does not serve 'reopen-charlie' "+
			"(served %v) — the reopen is not a live re-read.", names)
	}
	if contains(names, "reopen-bravo") {
		t.Fatalf("G-REOPEN-a FAILED: after refreshing to C, /v1/roster still serves the PREVIOUS entry "+
			"'reopen-bravo' (served %v) — the served loadout is merged/appended, not atomically replaced.", names)
	}
	t.Logf("G-REOPEN-a PASS: refresh reopens the SERVED loadout in the running process (B then C, atomic replace, no restart).")
}

// G-REOPEN-b — the loadout reopen is fail-closed: a malformed refresh is a legible 4xx AND leaves the
// SERVED snapshot byte-intact (exactly the previously-reopened loadout), never emptied, never half-swapped.
func TestGReopenB_LoadoutFailClosedServedIntact(t *testing.T) {
	base, token, _, stop := bootWithLoadout(t, loadoutWithEntry("reopen-boot"))
	defer stop()

	// Establish a known served snapshot: refresh to B.
	if code := refresh(t, base, token, loadoutWithEntry("reopen-bravo")); code != 200 {
		t.Fatalf("G-REOPEN-b FAILED: setup refresh to B returned %d, want 200", code)
	}
	if names := rosterNames(t, base, token); !contains(names, "reopen-bravo") {
		t.Fatalf("G-REOPEN-b FAILED: setup — served roster is not B after refresh (served %v). "+
			"The loadout reopen is unbuilt (see G-REOPEN-a).", names)
	}

	// A MALFORMED refresh must be refused (4xx) and must NOT touch the served snapshot.
	if code := refresh(t, base, token, "{not valid json"); code < 400 || code >= 500 {
		t.Fatalf("G-REOPEN-b FAILED: a malformed refresh returned %d, want a legible 4xx", code)
	}
	names := rosterNames(t, base, token)
	if !contains(names, "reopen-bravo") {
		t.Fatalf("G-REOPEN-b FAILED: after a REFUSED (malformed) refresh, /v1/roster no longer serves the "+
			"previous loadout B (served %v) — the reopen half-swapped/cleared the served snapshot on a bad "+
			"input instead of leaving it byte-intact (fail-closed violated).", names)
	}
	// And the refusal must not have introduced anything new (no partial parse leaking through).
	if len(names) != 1 {
		t.Fatalf("G-REOPEN-b FAILED: after a refused refresh the served roster is %v (want exactly the one "+
			"prior entry) — a malformed loadout partially mutated the served snapshot.", names)
	}
	t.Logf("G-REOPEN-b PASS: a malformed refresh is a legible 4xx and the SERVED loadout is byte-intact (fail-closed, no half-swap).")
}
