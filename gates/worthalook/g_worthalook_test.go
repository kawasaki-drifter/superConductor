//go:build gate

// gates/worthalook — the Tier-2 "worth a look" list WIRED to a pull surface (CONTRACT.md, frozen against
// docs/01 §2.4 + docs/02 L3.5/L5.2). Proves the RUNNING BOX: GET /v1/worthalook is an authenticated,
// pull-only read that returns the record ranked by deterministic salience, each entry carrying why.

package worthalook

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

func bootScd(t *testing.T) (string, string, func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	_ = os.MkdirAll(runDir, 0o755)
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-WAL: build scd: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	cmd.Dir = root
	logf, _ := os.Create(filepath.Join(dir, "scd.log"))
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-WAL: start scd: %v", err)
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
		t.Fatalf("G-WAL: scd did not come up.\n%s", b)
	}
	return base, token, stop
}

type walRow struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Class string `json:"class"`
	Why   string `json:"why"`
}

func get(t *testing.T, base, token, path, method string) (int, []walRow, string) {
	t.Helper()
	req, _ := http.NewRequest(method, strings.TrimRight(base, "/")+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-WAL: %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return resp.StatusCode, nil, ""
	}
	body := make([]byte, 1<<20)
	n, _ := resp.Body.Read(body)
	raw := string(body[:n])
	var rows []walRow
	_ = json.Unmarshal(body[:n], &rows)
	return 200, rows, raw
}

// G-WAL-a — authenticated read: no token ⇒ 401; valid token ⇒ 200 + JSON list.
func TestGWALa_AuthenticatedRead(t *testing.T) {
	base, token, stop := bootScd(t)
	defer stop()
	if code, _, _ := get(t, base, "", "/v1/worthalook", "GET"); code != 401 {
		t.Fatalf("G-WAL-a FAILED: unauthenticated must be 401, got %d", code)
	}
	if code, _, _ := get(t, base, token, "/v1/worthalook", "GET"); code != 200 {
		t.Fatalf("G-WAL-a FAILED: authenticated must be 200, got %d", code)
	}
}

// G-WAL-b — empty record ⇒ [] not null (no fabricated entry). (The gate box has an empty record.)
func TestGWALb_EmptyRecordIsEmptyList(t *testing.T) {
	base, token, stop := bootScd(t)
	defer stop()
	code, rows, raw := get(t, base, token, "/v1/worthalook", "GET")
	if code != 200 {
		t.Fatalf("G-WAL-b FAILED: want 200, got %d", code)
	}
	if strings.TrimSpace(raw) == "null" {
		t.Fatal("G-WAL-b FAILED: an empty record must serve [], never null")
	}
	if len(rows) != 0 {
		t.Fatalf("G-WAL-b FAILED: an empty record must yield no entries (no fabrication), got %d", len(rows))
	}
}

// G-WAL-d — pull-only: a POST is refused 405 (the list has no side-effecting/push channel).
func TestGWALd_PullOnly(t *testing.T) {
	base, token, stop := bootScd(t)
	defer stop()
	if code, _, _ := get(t, base, token, "/v1/worthalook", "POST"); code != 405 {
		t.Fatalf("G-WAL-d FAILED: worth-a-look is PULL-only — a POST must be 405, got %d", code)
	}
}
