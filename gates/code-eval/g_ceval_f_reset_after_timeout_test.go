//go:build gate

// G-CEVAL-f — `24CODE-P40` (HIGH) / D-14 item 3, TODO-CODE-EVAL.md's 2026-10-14 09:23 amendment:
// "When a task run is stopped by the [per-task] limit, the driver issues `ollama stop <tag>` for THAT
// entrant's tag before starting the next task... and records `reset_after_timeout: true` on the
// stopped task's row." Run-1 lost its remaining 39 rows to exactly this gap: a timed-out task's dead
// generation held the inference slot and every later task queued behind it, void.
//
// Reviewer-authored BEFORE either half exists: `eval/code_bakeoff.py`'s attach-mode CLI (`cmd_run`)
// takes no `--task-timeout` flag at all, `run_one_task` never returns whether its own `TaskWatchdog`
// fired, and nothing in the driver shells out to `ollama stop`. Expected RED (the new flag does not
// parse) until the builder lands it. This is NEW CONTRACT, not a restatement — gates/code-eval's §2
// row schema (CONTRACT.md) gains a `reset_after_timeout` key, the same way `24CODE-P31` once added
// `bound_model` to the same frozen schema.
//
// The scripted shape that "exceeds the per-task timeout" needs no new product code: it reuses
// `cmd/scd/code_gate.go`'s EXISTING `codePauseMarker` ("CODE_GATE_PAUSE") lever, matched by value (the
// same convention every codePauseMarker/codeZeroizeMarker sibling in this tree already uses) — a task
// whose text is exactly that marker pauses the scripted model's first turn until a resume sentinel
// appears under the run dir, which this gate deliberately never writes. `pausedTurn` (code_gate.go) also
// already returns promptly on `ctx.Done()`, so once the driver's own watchdog closes its SSE read (the
// client disconnecting), scd's own handler context ends and the scripted turn unblocks quickly too —
// this gate does not depend on scd ever reaching its own internal `codePauseBound` (10s).
package codeeval

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// cevalFPauseMarker mirrors cmd/scd/code_gate.go's unexported codePauseMarker by VALUE — two separate
// packages, matched by string content, the same convention gates/code's own fixture tests already use.
const cevalFPauseMarker = "CODE_GATE_PAUSE"

// cevalFRow is this gate's own minimal row shape — deliberately not gates/code-eval's shared cevalRow
// (g_ceval_c_record_whole_test.go): this gate adds a field (§2 amendment) no other gate's struct needs,
// and declaring it locally avoids touching another gate's already-frozen file for a field only this one
// reads.
type cevalFRow struct {
	Task               string `json:"task"`
	Terminal           string `json:"terminal"`
	ResetAfterTimeout  *bool  `json:"reset_after_timeout"`
	ResetAfterTimeoutP bool   `json:"-"`
}

// writeCevalFTasks builds a TWO-task gate-local tree (never under eval/code-bakeoff/ — this gate does
// not depend on the real task set's content) sharing ONE manifest, so a single driver invocation (no
// `--task` flag) processes both in order within one process, exactly as `run_entrant`'s real per-entrant
// loop does. Task 1's text is the pause marker (hangs); task 2 is an ordinary quick probe.
func writeCevalFTasks(t *testing.T, dir string) (tasksRoot, manifestPath string) {
	t.Helper()
	tasksRoot = filepath.Join(dir, "tasks")
	write := func(id, taskText string) {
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
		// Written with NO trailing newline: code_gate.go's Turn matches the transcript's trailing
		// "Task: "+codePauseMarker exactly, which a stray '\n' in task.txt would break.
		if err := os.WriteFile(filepath.Join(taskDir, "task.txt"), []byte(taskText), 0o644); err != nil {
			t.Fatal(err)
		}
		checkScript := "#!/usr/bin/env python3\nimport sys\nsys.exit(0)\n"
		if err := os.WriteFile(filepath.Join(taskDir, "check.py"), []byte(checkScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write("ceval-f-timeout", cevalFPauseMarker)
	write("ceval-f-followup", "ceval-f ordinary quick probe, no marker")

	manifestPath = filepath.Join(dir, "tasks.json")
	manifest := `[{"id":"ceval-f-timeout","description":"G-CEVAL-f: hangs until the driver's own watchdog fires"},` +
		`{"id":"ceval-f-followup","description":"G-CEVAL-f: an ordinary task run immediately after"}]`
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return tasksRoot, manifestPath
}

// writeOllamaStopShim puts a fake `ollama` executable at the front of PATH that appends its full argv
// to logPath on every invocation -- the one `ollama` command the driver may issue mid-run, per D-14
// item 3 / TODO-CODE-EVAL.md's own words ("the driver issues `ollama stop <tag>`").
func writeOllamaStopShim(t *testing.T, dir, logPath string) (pathPrefix string) {
	t.Helper()
	binDir := filepath.Join(dir, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho \"$@\" >> " + shellQuote(logPath) + "\nexit 0\n"
	binPath := filepath.Join(binDir, "ollama")
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return binDir
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

func runCevalFDriver(t *testing.T, root, tasksRoot, manifestPath, model, base, token, outPath, stopLog, fakeBinDir string, taskTimeoutS float64) (err error, stdout, stderr string) {
	t.Helper()
	args := []string{
		filepath.Join(root, "eval", "code_bakeoff.py"),
		"--model", model, "--run", "0", "--seed", "0",
		"--base", base, "--token", token, "--out", outPath,
		"--tasks-root", tasksRoot, "--manifest", manifestPath,
		// NOT yet a real flag (G-CEVAL-f's own obligation, D-14 item 3) -- argparse refuses this
		// until the builder adds it, which is the correct starting RED.
		"--task-timeout", strconv.FormatFloat(taskTimeoutS, 'f', -1, 64),
	}
	cmd := exec.Command("python3", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+fakeBinDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	return err, out.String(), errb.String()
}

func readCevalFRows(t *testing.T, path string) []cevalFRow {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("G-CEVAL-f: opening %s: %v", path, err)
	}
	defer f.Close()
	var rows []cevalFRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var row cevalFRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("G-CEVAL-f: row %q is not valid JSON: %v", line, err)
		}
		if row.ResetAfterTimeout != nil {
			row.ResetAfterTimeoutP = *row.ResetAfterTimeout
		}
		rows = append(rows, row)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("G-CEVAL-f: scanning %s: %v", path, err)
	}
	return rows
}

func TestGCevalF_TimedOutTaskResetsBeforeTheNextOne(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("G-CEVAL-f: shell-script PATH shim, not written for Windows")
	}
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-f FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}
	base, token, stop := bootGateFixtureCode(t)
	defer stop()

	dir := t.TempDir()
	tasksRoot, manifestPath := writeCevalFTasks(t, dir)
	outPath := filepath.Join(dir, "rows.jsonl")
	stopLog := filepath.Join(dir, "ollama-stop.log")
	fakeBinDir := writeOllamaStopShim(t, dir, stopLog)

	// 2s: comfortably below code_gate.go's own 10s codePauseBound, so THIS driver's watchdog -- not
	// scd's own internal bound -- is what fires first and closes the SSE read.
	err, stdout, stderr := runCevalFDriver(t, root, tasksRoot, manifestPath, "fixture-code", base, token, outPath, stopLog, fakeBinDir, 2.0)
	if err != nil {
		t.Fatalf("G-CEVAL-f FAILED: driver run: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}

	rows := readCevalFRows(t, outPath)
	if len(rows) != 2 {
		t.Fatalf("G-CEVAL-f FAILED: %d rows written, want 2 (one per task, in manifest order).\n"+
			"stdout:\n%s\nstderr:\n%s", len(rows), stdout, stderr)
	}

	timedOut, followUp := rows[0], rows[1]
	if timedOut.Task != "ceval-f-timeout" || followUp.Task != "ceval-f-followup" {
		t.Fatalf("G-CEVAL-f INCONCLUSIVE: rows are not in manifest order: %+v", rows)
	}
	if timedOut.Terminal != "error" {
		t.Fatalf("G-CEVAL-f INCONCLUSIVE: the timed-out task's row.terminal=%q, want \"error\" -- the "+
			"watchdog may not have fired within the 2s bound. Row: %+v", timedOut.Terminal, timedOut)
	}
	if !timedOut.ResetAfterTimeoutP {
		t.Fatalf("G-CEVAL-f FAILED (24CODE-P40/D-14 item 3): the task that exceeded its timeout does not "+
			"carry reset_after_timeout:true. Row: %+v", timedOut)
	}
	if followUp.ResetAfterTimeoutP {
		t.Fatalf("G-CEVAL-f FAILED: the SECOND task (which did not time out) carries "+
			"reset_after_timeout:true -- the flag must be true only on the row that actually timed out, "+
			"not sticky across the rest of the run. Row: %+v", followUp)
	}

	logBytes, rerr := os.ReadFile(stopLog)
	if rerr != nil || strings.TrimSpace(string(logBytes)) == "" {
		t.Fatalf("G-CEVAL-f FAILED (24CODE-P40/D-14 item 3): no `ollama stop <tag>` reached the PATH-shimmed "+
			"ollama binary between the timed-out task and the next one -- a dead generation keeps holding "+
			"the inference slot exactly as run-1 measured. stop log: %v (%q)", rerr, logBytes)
	}
	if !strings.Contains(string(logBytes), "fixture-code") {
		t.Fatalf("G-CEVAL-f FAILED: the ollama invocation does not name the entrant's own tag "+
			"(\"fixture-code\"): %q", string(logBytes))
	}
}
