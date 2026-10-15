//go:build gate

// G-CEVAL-a (CONTRACT.md §0/§2/§4, amended 2026-10-13 under `24CODE-P31`) — the attach-mode driver
// proves which model it measured from the running instance's own `GET /v1/code`, never from the
// `--model` argument it was given, and the withdrawn `codeeval` override lever stays withdrawn.
//
// Replaces g_ceval_a_override_isolation_test.go (deleted, not kept alongside): that file gated a
// build-tag override (`-tags codeeval`, `SC_CODEEVAL_MODEL`) whose own confirmation route compared a
// value with itself and could never detect a mis-provisioned `code` capability (24CODE-P30, prover
// pass ten, HIGH). 24CODE-P31 ruled the lever withdrawn; this file gates its replacement.
//
// RED against 71cec7bc5 (REPORT-CODE-b41): eval/code_bakeoff.py's run_one_task never calls GET
// /v1/code and never compares anything against the --model argument it was handed — a mismatched
// entrant proceeds exactly like a matched one, writing a row that simply echoes the argument.
package codeeval

import (
	"bufio"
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

// cevalARow mirrors CONTRACT.md §2's frozen row schema, including the bound_model field this
// amendment adds. Kept local to this file (rather than sharing g_ceval_c's cevalRow) so this gate
// does not depend on another gate file's type surviving unchanged.
type cevalARow struct {
	Task                 string  `json:"task"`
	Model                string  `json:"model"`
	BoundModel           string  `json:"bound_model"`
	Run                  int     `json:"run"`
	Seed                 int     `json:"seed"`
	Success              bool    `json:"success"`
	Terminal             string  `json:"terminal"`
	Steps                int     `json:"steps"`
	ToolCalls            int     `json:"tool_calls"`
	SchemaValidToolCalls int     `json:"schema_valid_tool_calls"`
	Loop                 bool    `json:"loop"`
	WallClockS           float64 `json:"wall_clock_s"`
	PeakRSSBytes         int64   `json:"peak_rss_bytes"`
	SampleIntervalS      float64 `json:"sample_interval_s"`
}

// writeCevalATask builds a one-task manifest + tree under dir/tasks, with a.py present (the default
// scripted plan's own hardcoded target, cmd/scd/code_gate.go:236). Mirrors G-CEVAL-c's gate-local task
// builder; kept local so this file does not depend on that gate's own helper surviving unchanged.
func writeCevalATask(t *testing.T, dir, id string) (tasksRoot, manifestPath string) {
	t.Helper()
	tasksRoot = filepath.Join(dir, "tasks")
	taskDir := filepath.Join(tasksRoot, id)
	wsDir := filepath.Join(taskDir, "workspace")
	refDir := filepath.Join(taskDir, "reference")
	if err := os.MkdirAll(wsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wsDir, "a.py"), []byte("print('placeholder')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refDir, "a.py"), []byte("print('CODE_GATE_OK')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(taskDir, "task.txt"), []byte("ceval-a model-confirmation probe, no marker"), 0o644); err != nil {
		t.Fatal(err)
	}
	checkScript := "#!/usr/bin/env python3\nimport sys\nsys.exit(0)\n"
	if err := os.WriteFile(filepath.Join(taskDir, "check.py"), []byte(checkScript), 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath = filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(manifestPath, []byte(`[{"id":"`+id+`","description":"G-CEVAL-a gate-local"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	return tasksRoot, manifestPath
}

// buildScdNoTags builds the ordinary production composition (no build tags at all) — the binary (c)
// asserts the withdrawn lever is absent from.
func buildScdNoTags(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-o", bin, "./cmd/scd")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CEVAL-a: go build (no tags): %v\n%s", err, out)
	}
	return bin
}

// bootGateFixtureCode (cmd/scd/code_gate.go's scripted fixture, bound-model name "fixture-code") is
// shared with G-CEVAL-c (gates/code-eval/g_ceval_c_record_whole_test.go) — same package, same build,
// not redefined here.

// fetchCodeModel confirms, independently of anything the driver does, what the fixture itself
// reports as bound — the ground truth this gate's assertions below are checked against.
func fetchCodeModel(t *testing.T, base, token string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+"/v1/code", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-CEVAL-a: GET /v1/code: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("G-CEVAL-a: GET /v1/code returned %d", resp.StatusCode)
	}
	var body struct {
		Model string `json:"model"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.Model
}

func runCevalADriverAttach(t *testing.T, root, tasksRoot, manifestPath, taskID, model, base, token, outPath string) (err error, stdout, stderr string) {
	t.Helper()
	args := []string{
		filepath.Join(root, "eval", "code_bakeoff.py"),
		"--model", model, "--run", "0", "--seed", "0",
		"--base", base, "--token", token, "--out", outPath,
		"--task", taskID, "--tasks-root", tasksRoot, "--manifest", manifestPath,
	}
	cmd := exec.Command("python3", args...)
	cmd.Dir = root
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	return err, out.String(), errb.String()
}

func readCevalARows(t *testing.T, path string) []cevalARow {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("G-CEVAL-a: opening %s: %v", path, err)
	}
	defer f.Close()
	var rows []cevalARow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var row cevalARow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("G-CEVAL-a: row %q is not valid JSON: %v", line, err)
		}
		rows = append(rows, row)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("G-CEVAL-a: scanning %s: %v", path, err)
	}
	return rows
}

// TestCeval_a_MatchedModelProceeds is the non-vacuity control for TestCeval_a_MismatchedModelRefuses
// below: a correctly-bound entrant must not be refused by an over-eager or inverted comparison.
func TestCeval_a_MatchedModelProceeds(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-a FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}
	base, token, stop := bootGateFixtureCode(t)
	defer stop()

	if got := fetchCodeModel(t, base, token); got != "fixture-code" {
		t.Fatalf("G-CEVAL-a: fixture's own GET /v1/code reports model=%q, want \"fixture-code\" "+
			"(cmd/scd/code_gate.go's scripted bind name) — this gate's ground truth assumption is wrong.", got)
	}

	dir := t.TempDir()
	taskID := "ceval-a-match"
	tasksRoot, manifestPath := writeCevalATask(t, dir, taskID)
	outPath := filepath.Join(dir, "rows.jsonl")

	err, stdout, stderr := runCevalADriverAttach(t, root, tasksRoot, manifestPath, taskID, "fixture-code", base, token, outPath)
	if err != nil {
		t.Fatalf("G-CEVAL-a FAILED: driver attach run (matched model): %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	rows := readCevalARows(t, outPath)
	if len(rows) != 1 {
		t.Fatalf("G-CEVAL-a FAILED: %d rows written for a matched entrant, want 1.", len(rows))
	}
	row := rows[0]
	if row.Terminal != "answered" {
		t.Fatalf("G-CEVAL-a FAILED: a matched entrant was not left to complete normally: terminal=%q, want \"answered\": %+v", row.Terminal, row)
	}
	if row.Model != "fixture-code" {
		t.Fatalf("G-CEVAL-a FAILED: row.model=%q, want \"fixture-code\": %+v", row.Model, row)
	}
	if row.BoundModel != "fixture-code" {
		t.Fatalf("G-CEVAL-a FAILED: row.bound_model=%q, want \"fixture-code\" (CONTRACT.md §0/§2: read "+
			"from GET /v1/code, not copied from --model): %+v", row.BoundModel, row)
	}
}

// TestCeval_a_MismatchedModelRefuses is G-CEVAL-a's core assertion: an entrant name that does not
// match what the instance actually reports must be refused before any task runs, and the refusal row
// must name both the requested and the actually-bound model, with the bound value read from the
// instance rather than echoed from the argument.
//
// This single case kills all three mutants 24CODE-P31 names, because each collapses to the same
// observable here: skipping the comparison, or comparing the argument with itself, both let the
// mismatched run proceed (terminal != "refused", steps/tool_calls > 0); copying bound_model from the
// argument instead of reading it from the instance reports bound_model=="gpt-oss:20b" (the driver's
// own wrong source) instead of the fixture's real "fixture-code", visible even if the comparison
// itself happens to be right.
func TestCeval_a_MismatchedModelRefuses(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-a FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}
	base, token, stop := bootGateFixtureCode(t)
	defer stop()

	if got := fetchCodeModel(t, base, token); got != "fixture-code" {
		t.Fatalf("G-CEVAL-a: fixture's own GET /v1/code reports model=%q, want \"fixture-code\" — "+
			"this gate's ground truth assumption is wrong.", got)
	}

	dir := t.TempDir()
	taskID := "ceval-a-mismatch"
	tasksRoot, manifestPath := writeCevalATask(t, dir, taskID)
	outPath := filepath.Join(dir, "rows.jsonl")

	const askedFor = "gpt-oss:20b"
	// A mismatch is not a driver crash — the driver's job is to record the refusal and move on to
	// the next task/row, so a nonzero exit here would itself be a finding, not expected behaviour.
	err, stdout, stderr := runCevalADriverAttach(t, root, tasksRoot, manifestPath, taskID, askedFor, base, token, outPath)
	if err != nil {
		t.Fatalf("G-CEVAL-a FAILED: driver attach run (mismatched model) exited nonzero instead of "+
			"recording a refusal row: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	rows := readCevalARows(t, outPath)
	if len(rows) != 1 {
		t.Fatalf("G-CEVAL-a FAILED: %d rows written for a mismatched entrant, want exactly 1 refusal row.", len(rows))
	}
	row := rows[0]
	if row.Terminal != "refused" {
		t.Fatalf("G-CEVAL-a FAILED: a mismatched entrant was not refused: terminal=%q, want \"refused\" "+
			"(CONTRACT.md §0: GET /v1/code reported \"fixture-code\", driver was asked for %q): %+v",
			row.Terminal, askedFor, row)
	}
	if row.Success {
		t.Fatalf("G-CEVAL-a FAILED: a refused row reported success=true: %+v", row)
	}
	if row.Model != askedFor {
		t.Fatalf("G-CEVAL-a FAILED: row.model=%q, want %q (what was asked for): %+v", row.Model, askedFor, row)
	}
	if row.BoundModel != "fixture-code" {
		t.Fatalf("G-CEVAL-a FAILED: row.bound_model=%q, want \"fixture-code\" (what GET /v1/code actually "+
			"reported) — a value of %q here means bound_model was copied from the --model argument "+
			"instead of read from the running instance: %+v", row.BoundModel, askedFor, row)
	}
	if row.Steps != 0 || row.ToolCalls != 0 {
		t.Fatalf("G-CEVAL-a FAILED: a refused-before-running row reports steps=%d tool_calls=%d, want "+
			"both 0 — the task must never have been submitted: %+v", row.Steps, row.ToolCalls, row)
	}
}

// TestCeval_a_control_CodeevalLeverAbsent is (c): the withdrawn codeeval build tag, env var, and route
// must be gone from the tree, not merely untagged-out of this particular build.
func TestCeval_a_control_CodeevalLeverAbsent(t *testing.T) {
	bin := buildScdNoTags(t)

	raw, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("SC_CODEEVAL_MODEL")) {
		t.Fatalf("G-CEVAL-a FAILED: the ordinary production binary contains the literal string " +
			"\"SC_CODEEVAL_MODEL\" — 24CODE-P31 withdrew the codeeval override lever; it must be deleted " +
			"from cmd/scd, not merely excluded by this build's tag combination.")
	}

	dir := t.TempDir()
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	logf, err := os.Create(filepath.Join(dir, "scd.log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CEVAL-a: start scd: %v", err)
	}
	stop := func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }
	defer stop()

	deadline := time.Now().Add(30 * time.Second)
	var base, token string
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
		t.Fatalf("G-CEVAL-a: scd did not come up within 30s.\n%s", b)
	}

	req, err := http.NewRequest(http.MethodGet, base+"/v1/code/_codeeval_models", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("G-CEVAL-a: GET /v1/code/_codeeval_models: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("G-CEVAL-a FAILED: GET /v1/code/_codeeval_models returned %d on the ordinary "+
			"production binary, want 404 (nothing should register this route under any tag).", resp.StatusCode)
	}
}
