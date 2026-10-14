//go:build gate

// gates/posture — GET /v1/posture: custody, network, and mission id, honestly attested (CONTRACT.md,
// frozen against docs/07-APP-API.md's `GET /v1/posture` row and OPEN-FINDINGS H-L57-1). Boots the REAL
// scd binary directly (no run.sh) under the boot shapes CONTRACT.md names, and asserts the wire — never a
// hand-built HTTP response.

package posture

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

func buildScd(t *testing.T, root, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-POST: build scd: %v\n%s", err, out)
	}
	return bin
}

// bootScd starts the real scd binary directly — no run.sh — with env and extra CLI args as given. Mirrors
// gates/roster's bootScd idiom (same repo, same precedent).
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
		t.Fatalf("G-POST: start scd: %v", err)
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
		t.Fatalf("G-POST: scd did not come up.\n%s", b)
	}
	return base, token, stop
}

type postureDoc struct {
	Custody   string `json:"custody"`
	Network   string `json:"network"`
	MissionID string `json:"mission_id"`
}

// doPosture issues GET /v1/posture with the given bearer token ("" = no Authorization header at all) and
// returns the raw response, undecoded, so auth-arm tests can inspect the status code before any JSON
// shape assumption.
func doPosture(t *testing.T, base, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/posture", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-POST: GET /v1/posture: %v", err)
	}
	return resp
}

func getPosture(t *testing.T, base, token string) postureDoc {
	t.Helper()
	resp := doPosture(t, base, token)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-POST: GET /v1/posture: status %d, want 200", resp.StatusCode)
	}
	var doc postureDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatalf("G-POST: decoding /v1/posture response: %v", err)
	}
	return doc
}

// TestGPOSTAuth is G-POST-auth: no token and a wrong token are both 401 (never 403, never a fail-open
// 200); the real per-run token is 200. Mirrors gates/wire's G-WIRE-a three-arm pattern, scoped to this
// one route, which — unlike /v1/status — carries NO unauthenticated carve-out (docs/07 §3's own text).
func TestGPOSTAuth(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	base, token, stop := bootScd(t, root, bin, nil)
	defer stop()

	if resp := doPosture(t, base, ""); resp.StatusCode != http.StatusUnauthorized {
		_ = resp.Body.Close()
		t.Fatalf("G-POST-auth FAILED: GET /v1/posture with NO token answered %d, want 401 (docs/07 §2: "+
			"every read but /v1/status requires the token; a 200 here would be fail-open, a 404 means the "+
			"route is not yet wired behind s.product).", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}

	if resp := doPosture(t, base, "definitely-not-the-real-token"); resp.StatusCode != http.StatusUnauthorized {
		_ = resp.Body.Close()
		t.Fatalf("G-POST-auth FAILED: GET /v1/posture with a WRONG token answered %d, want 401 — an "+
			"implementation that special-cases only the empty-token case would pass the arm above and fail "+
			"this one.", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}

	if resp := doPosture(t, base, token); resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		t.Fatalf("G-POST-auth FAILED: GET /v1/posture with the REAL per-run token answered %d, want 200.", resp.StatusCode)
	} else {
		_ = resp.Body.Close()
	}
}

// TestGPOSTCold is G-POST-cold, the control: a box booted with NO -mission-key-file (the honest cold,
// unsealed state) serves custody=="unsealed", network=="unknown", mission_id=="" on the first request —
// no provisioning, no dark call made. Without this, a fix that hardcodes any other triple would pass
// G-POST-sealed vacuously.
func TestGPOSTCold(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	base, token, stop := bootScd(t, root, bin, nil)
	defer stop()

	doc := getPosture(t, base, token)
	if doc.Custody != "unsealed" {
		t.Fatalf("G-POST-cold FAILED: a box booted with NO -mission-key-file served custody=%q, want "+
			"\"unsealed\" — the honest cold state (cmd/scd/main.go's own log: \"no mission key — honest "+
			"COLD state (unsealed store...)\").", doc.Custody)
	}
	if doc.Network != "unknown" {
		t.Fatalf("G-POST-cold FAILED: served network=%q, want \"unknown\" — nothing has measured the "+
			"network and nothing ever probes it (docs/04 #2/#6: never guess \"online\").", doc.Network)
	}
	if doc.MissionID != "" {
		t.Fatalf("G-POST-cold FAILED: served mission_id=%q, want \"\" — no mission is open on the cold "+
			"branch (cmd/scd/main.go's knowledge.Open call does not even consult -mission-id); serving the "+
			"flag's \"default\" sentinel here would fabricate a mission that was never provisioned.", doc.MissionID)
	}
}

// TestGPOSTSealed is G-POST-sealed: a box booted with -mission-key-file set, -se-custody=false (forced
// PBKDF2 — the only mechanism this environment can exercise without real Secure-Enclave/Keychain access,
// CONTRACT.md's own recorded Hole), and a distinguishing -mission-id serves custody=="pbkdf2" and the
// EXACT mission id passed — never "se", never "unsealed", never "default", never "".
func TestGPOSTSealed(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)

	keyFile := filepath.Join(dir, "mission.key")
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	if err := os.WriteFile(keyFile, key, 0o600); err != nil {
		t.Fatalf("G-POST-sealed: writing mission key file: %v", err)
	}
	const wantMissionID = "g-post-sealed-distinct-mission-7"

	base, token, stop := bootScd(t, root, bin, nil,
		"--mission-key-file", keyFile, "--se-custody=false", "--mission-id", wantMissionID)
	defer stop()

	doc := getPosture(t, base, token)
	if doc.Custody != "pbkdf2" {
		t.Fatalf("G-POST-sealed FAILED: a box booted with -mission-key-file and -se-custody=false served "+
			"custody=%q, want \"pbkdf2\" — services/seal/custody.go's ChooseSECustody names this exact "+
			"path \"explicit -se-custody=false: PBKDF2 override\".", doc.Custody)
	}
	if doc.MissionID != wantMissionID {
		t.Fatalf("G-POST-sealed FAILED: served mission_id=%q, want %q (the exact -mission-id passed at "+
			"boot) — a fix that serves the flag's \"default\" sentinel, or any other constant, regardless "+
			"of what was actually passed is not reading the real boot state.", doc.MissionID, wantMissionID)
	}
}

// TestGPOSTDarkReadback is G-POST-dark-readback: network=="unknown" before any dark call; after ONE
// POST /v1/provision/dark, a SEPARATE, LATER GET /v1/posture reports network=="dark"; a THIRD read,
// later still, reports "dark" again — the acknowledgment is a persisted fact, not an echo.
func TestGPOSTDarkReadback(t *testing.T) {
	root := repoRoot(t)
	dir := t.TempDir()
	bin := buildScd(t, root, dir)
	base, token, stop := bootScd(t, root, bin, nil)
	defer stop()

	if doc := getPosture(t, base, token); doc.Network != "unknown" {
		t.Fatalf("G-POST-dark-readback FAILED: before any /v1/provision/dark call, network=%q, want "+
			"\"unknown\" — nothing has been measured or acknowledged yet.", doc.Network)
	}

	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/v1/provision/dark", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-POST-dark-readback: POST /v1/provision/dark: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-POST-dark-readback: POST /v1/provision/dark: status %d, want 200", resp.StatusCode)
	}

	if doc := getPosture(t, base, token); doc.Network != "dark" {
		t.Fatalf("G-POST-dark-readback FAILED: a SEPARATE GET /v1/posture issued after a successful "+
			"POST /v1/provision/dark reported network=%q, want \"dark\" — P9's post-dark readback: "+
			"\"are we dark\" must be answerable AFTER the fact, not only inside the dark call's own "+
			"response.", doc.Network)
	}

	if doc := getPosture(t, base, token); doc.Network != "dark" {
		t.Fatalf("G-POST-dark-readback FAILED: a THIRD GET /v1/posture, later still, reported network=%q, "+
			"want \"dark\" again — the acknowledgment must be a PERSISTED fact the server holds, not a "+
			"value that reverts or was only ever echoed to the triggering request.", doc.Network)
	}
}
