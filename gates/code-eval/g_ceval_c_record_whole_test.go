//go:build gate

// G-CEVAL-c (CONTRACT.md §2/§4) — the record is whole: a scripted-model run through the real driver
// (the docs/08 §3 carve-out, as COMPUTE's gate does — reusing the EXISTING cmd/scd/code_gate.go
// scripted fixture, never reinventing one) yields one JSONL row per task x run with every §2 field
// present and plausible.
//
// RED until eval/code_bakeoff.py exists at all (TODO-CODE-EVAL.md, builder work) AND
// cmd/scd/code_gate.go gains the CODE_GATE_EVALSTRESS marker this CONTRACT adds to its scripted
// vocabulary (the same way codeZeroizeMarker/codeRefsMarker/codeADTaskCheckMarker were each added by
// a different gate unit's CONTRACT in an earlier round, gates/code/CONTRACT.md's own amendment log).
// That is the correct state this round, not a defect (the gates/L1.3 G1.3j precedent for this
// phrasing: a builder dependency named, not invented around).
//
// Both shapes driven through ONE committed, gate-local task tree (under t.TempDir(), never under
// eval/code-bakeoff/ — this gate never depends on the real task set's content):
//   - the EXISTING default 3-turn scripted completion (no marker) -> terminal=="answered", loop==false
//   - CODE_GATE_EVALSTRESS (new) -> terminal=="step_cap", loop==true (both of item 5's triggers fire on
//     the SAME shape: a scripted turn that repeats the identical `read` call on "a.py" every step and
//     never finalizes)
package codeeval

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// cevalRow mirrors CONTRACT.md §2's frozen row schema.
type cevalRow struct {
	Task                 string  `json:"task"`
	Model                string  `json:"model"`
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

// writeGateLocalTask builds a one-task manifest + tree under dir/tasks, with a.py present (the
// default scripted plan's own hardcoded target, cmd/scd/code_gate.go:236) so its edit/run_check calls
// have something to act on regardless of which scripted shape fires.
func writeGateLocalTask(t *testing.T, dir, id, taskText string) (tasksRoot, manifestPath string) {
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
	if err := os.WriteFile(filepath.Join(taskDir, "task.txt"), []byte(taskText), 0o644); err != nil {
		t.Fatal(err)
	}
	// Not what this gate scores on; `success` comes from the row's own field, not a real grading
	// need here — this gate asserts record SHAPE, not task-solving correctness.
	checkScript := "#!/usr/bin/env python3\nimport sys\nsys.exit(0)\n"
	if err := os.WriteFile(filepath.Join(taskDir, "check.py"), []byte(checkScript), 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath = filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(manifestPath, []byte(`[{"id":"`+id+`","description":"G-CEVAL-c gate-local"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	return tasksRoot, manifestPath
}

// bootGateFixtureCode builds scd -tags gate (cmd/scd/code_gate.go's scripted fixture — SC_LOADOUT is
// never consulted under this tag, so no loadout file is needed) and boots it, returning (base, token).
func bootGateFixtureCode(t *testing.T) (base, token string, stop func()) {
	t.Helper()
	root := repoRoot(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "scd")
	build := exec.Command("go", "build", "-tags", "gate", "-o", bin, "./cmd/scd")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("G-CEVAL-c: go build -tags gate: %v\n%s", err, out)
	}
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--run-dir", runDir)
	logPath := filepath.Join(dir, "scd.log")
	logf, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		t.Fatalf("G-CEVAL-c: start scd: %v", err)
	}
	stop = func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		a, e1 := os.ReadFile(filepath.Join(runDir, "address"))
		tk, e2 := os.ReadFile(filepath.Join(runDir, "token"))
		if e1 == nil && e2 == nil && len(a) > 0 && len(tk) > 0 {
			return strings.TrimSpace(string(a)), strings.TrimSpace(string(tk)), stop
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := os.ReadFile(logPath)
	stop()
	t.Fatalf("G-CEVAL-c: scd did not come up within 30s.\n%s", b)
	return "", "", nil
}

func runDriverAttach(t *testing.T, root, tasksRoot, manifestPath, taskID, model, base, token, outPath string, run, seed int) (err error, stdout, stderr string) {
	t.Helper()
	args := []string{
		filepath.Join(root, "eval", "code_bakeoff.py"),
		"--model", model, "--run", strconv.Itoa(run), "--seed", strconv.Itoa(seed),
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

func readRows(t *testing.T, path string) []cevalRow {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("G-CEVAL-c: opening %s: %v", path, err)
	}
	defer f.Close()
	var rows []cevalRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var row cevalRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("G-CEVAL-c: row %q is not valid JSON: %v", line, err)
		}
		rows = append(rows, row)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("G-CEVAL-c: scanning %s: %v", path, err)
	}
	return rows
}

func assertRowPlausible(t *testing.T, row cevalRow, wantTerminal string, wantLoop bool) {
	t.Helper()
	if row.Terminal != wantTerminal {
		t.Fatalf("G-CEVAL-c FAILED: row.terminal=%q, want %q: %+v", row.Terminal, wantTerminal, row)
	}
	if row.Loop != wantLoop {
		t.Fatalf("G-CEVAL-c FAILED: row.loop=%v, want %v: %+v", row.Loop, wantLoop, row)
	}
	if row.Steps <= 0 {
		t.Fatalf("G-CEVAL-c FAILED: row.steps=%d, want > 0: %+v", row.Steps, row)
	}
	if row.ToolCalls < 0 || row.SchemaValidToolCalls < 0 || row.SchemaValidToolCalls > row.ToolCalls {
		t.Fatalf("G-CEVAL-c FAILED: tool_calls=%d schema_valid_tool_calls=%d — want 0 <= schema_valid <= tool_calls: %+v",
			row.ToolCalls, row.SchemaValidToolCalls, row)
	}
	if row.WallClockS <= 0 {
		t.Fatalf("G-CEVAL-c FAILED: row.wall_clock_s=%v, want > 0: %+v", row.WallClockS, row)
	}
	if row.PeakRSSBytes <= 0 {
		t.Fatalf("G-CEVAL-c FAILED: row.peak_rss_bytes=%d, want > 0: %+v", row.PeakRSSBytes, row)
	}
	if row.SampleIntervalS <= 0 {
		t.Fatalf("G-CEVAL-c FAILED: row.sample_interval_s=%v, want > 0: %+v", row.SampleIntervalS, row)
	}
}

func TestCeval_c_DefaultScriptedCompletion(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-c FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}
	base, token, stop := bootGateFixtureCode(t)
	defer stop()

	dir := t.TempDir()
	taskID := "ceval-c-default"
	tasksRoot, manifestPath := writeGateLocalTask(t, dir, taskID, "ceval default happy-path probe, no marker")
	outPath := filepath.Join(dir, "rows.jsonl")

	err, stdout, stderr := runDriverAttach(t, root, tasksRoot, manifestPath, taskID, "fixture-code", base, token, outPath, 0, 0)
	if err != nil {
		t.Fatalf("G-CEVAL-c FAILED: driver attach run: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	rows := readRows(t, outPath)
	if len(rows) != 1 {
		t.Fatalf("G-CEVAL-c FAILED: %d rows written, want 1.", len(rows))
	}
	assertRowPlausible(t, rows[0], "answered", false)
	if rows[0].ToolCalls < 2 {
		t.Fatalf("G-CEVAL-c FAILED: the default 3-turn script issues edit+run_check (2 tool calls); "+
			"row reports tool_calls=%d: %+v", rows[0].ToolCalls, rows[0])
	}
}

func TestCeval_c_EvalstressHitsStepCapAndLoop(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-c FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}
	base, token, stop := bootGateFixtureCode(t)
	defer stop()

	dir := t.TempDir()
	taskID := "ceval-c-evalstress"
	tasksRoot, manifestPath := writeGateLocalTask(t, dir, taskID, "CODE_GATE_EVALSTRESS")
	outPath := filepath.Join(dir, "rows.jsonl")

	err, stdout, stderr := runDriverAttach(t, root, tasksRoot, manifestPath, taskID, "fixture-code", base, token, outPath, 0, 0)
	if err != nil {
		t.Fatalf("G-CEVAL-c FAILED (BUILDER DEPENDENCY, cmd/scd/code_gate.go CODE_GATE_EVALSTRESS marker "+
			"not yet implemented — correct RED this round): driver attach run: %v\nstdout:\n%s\nstderr:\n%s",
			err, stdout, stderr)
	}
	rows := readRows(t, outPath)
	if len(rows) != 1 {
		t.Fatalf("G-CEVAL-c FAILED: %d rows written, want 1.", len(rows))
	}
	assertRowPlausible(t, rows[0], "step_cap", true)
}
