//go:build gate

// G-CEVAL-g (CONTRACT.md §2/§4) — `24CODE-P50`/`D-C11` item (2): every row carries `status`/`detail`
// so a row's own cause is legible without re-running anything, AND the driver closes the session
// after EVERY task — success, error, refusal or timeout — before the next task's own workspace POST,
// so one task's failure cannot leave the next task's row `refused` behind it.
//
// Run-2 (`ops/CODE-EVAL-evidence/run-2.txt`) was VOID for exactly this shape: once a task's own result
// went un-closed, every later row on that entrant was `refused` (422 "named session is not the one
// currently open") in ~10ms, mute about the real cause. `24CODE-P50`'s own repro was a 503 at the
// task POST; this gate reaches the SAME downstream defect (an opened-but-never-closed session) via a
// different, deterministic route that needs no product bug to exist: `eval/code_bakeoff.py`'s own
// `--task-timeout` watchdog (G-CEVAL-f's lever, reused rather than reinvented) severs the SSE read
// before the server ever sends a terminal `result`, so `run_one_task`'s `session_id` stays unset and
// `close` is never called today — MEASURED below, against the real, unmodified driver, before writing
// this gate: the follow-up task's own `/v1/code/workspace` POST comes back `refused` in the SAME
// two-task shape `G-CEVAL-f` already drives, because nothing closed the first task's session.
//
// G-CEVAL-f's own assertions never looked at the follow-up row's `terminal` (only `reset_after_timeout`)
// — this gate is the one that does, and it is RED today for that reason, not a new one.
package codeeval

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// cevalGRow is this gate's own minimal row shape (declared locally, G-CEVAL-f's own convention:
// avoids touching another gate's already-frozen struct for fields only this gate reads). Status is a
// pointer so "the key is present but zero" is distinguishable from "the key is absent" — the whole
// point of this gate is that the field EXISTS, not merely that some int happens to unmarshal as 0.
type cevalGRow struct {
	Task     string  `json:"task"`
	Terminal string  `json:"terminal"`
	Status   *int    `json:"status"`
	Detail   *string `json:"detail"`
}

func readCevalGRows(t *testing.T, path string) []cevalGRow {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("G-CEVAL-g: opening %s: %v", path, err)
	}
	defer f.Close()
	var rows []cevalGRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var row cevalGRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("G-CEVAL-g: row %q is not valid JSON: %v", line, err)
		}
		rows = append(rows, row)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("G-CEVAL-g: scanning %s: %v", path, err)
	}
	return rows
}

// TestGCevalG_ErroredTaskIsClosedBeforeTheNextWorkspacePOST is the core property named in D-C11 item
// (2) and OPEN-FINDINGS.md 24CODE-P50: a task that ends in error (here, the driver's own
// --task-timeout watchdog severing the SSE read, G-CEVAL-f's shape, never reinvented) is followed by
// a close, so the NEXT task's own workspace POST succeeds rather than finding a session still open
// with nobody able to name it in `supersedes`.
func TestGCevalG_ErroredTaskIsClosedBeforeTheNextWorkspacePOST(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("G-CEVAL-g: shell-script PATH shim (reused from G-CEVAL-f), not written for Windows")
	}
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-g FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}
	base, token, stop := bootGateFixtureCode(t)
	defer stop()

	dir := t.TempDir()
	// Reused verbatim from G-CEVAL-f (g_ceval_f_reset_after_timeout_test.go, same package): task 1
	// hangs on codePauseMarker until the driver's own 2s --task-timeout watchdog cuts the SSE read;
	// task 2 is an ordinary quick probe. This gate does not depend on the real task set's content.
	tasksRoot, manifestPath := writeCevalFTasks(t, dir)
	outPath := filepath.Join(dir, "rows.jsonl")
	stopLog := filepath.Join(dir, "ollama-stop.log")
	fakeBinDir := writeOllamaStopShim(t, dir, stopLog)

	err, stdout, stderr := runCevalFDriver(t, root, tasksRoot, manifestPath, "fixture-code", base, token, outPath, stopLog, fakeBinDir, 2.0)
	if err != nil {
		t.Fatalf("G-CEVAL-g FAILED: driver run: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}

	rows := readCevalGRows(t, outPath)
	if len(rows) != 2 {
		t.Fatalf("G-CEVAL-g FAILED: %d rows written, want 2 (one per task, in manifest order).\n"+
			"stdout:\n%s\nstderr:\n%s", len(rows), stdout, stderr)
	}
	timedOut, followUp := rows[0], rows[1]
	if timedOut.Task != "ceval-f-timeout" || followUp.Task != "ceval-f-followup" {
		t.Fatalf("G-CEVAL-g INCONCLUSIVE: rows are not in manifest order: %+v / %+v", timedOut, followUp)
	}
	if timedOut.Terminal != "error" {
		t.Fatalf("G-CEVAL-g INCONCLUSIVE: the timed-out task's row.terminal=%q, want \"error\" — the "+
			"watchdog may not have fired within the 2s bound: %+v", timedOut.Terminal, timedOut)
	}

	// THE PROPERTY: the first task's own error must not leave the second task's workspace POST
	// refused. Today, with no close-after-every-task fix, this is "refused" — measured against the
	// real driver before writing this test (see the file header).
	if followUp.Terminal == "refused" {
		t.Fatalf("G-CEVAL-g FAILED (24CODE-P50/D-C11 item 2): the task AFTER the errored one was "+
			"refused — the errored task's session was never closed, so the follow-up's own "+
			"POST /v1/code/workspace found a session still open with nothing naming it in "+
			"`supersedes`. Row: %+v", followUp)
	}
	if followUp.Terminal != "answered" {
		t.Fatalf("G-CEVAL-g INCONCLUSIVE: the follow-up task's row.terminal=%q, want \"answered\" "+
			"(it is an ordinary quick probe with nothing scripted to make it fail on its own merits): %+v",
			followUp.Terminal, followUp)
	}

	// THE SCHEMA: status/detail exist on EVERY row (the *int/*string pointer catches an absent key,
	// not merely a zero/empty value) and the errored row's detail actually names why — a 0/8 must
	// never be mute again.
	if timedOut.Status == nil {
		t.Fatalf("G-CEVAL-g FAILED (24CODE-P50/D-C11 item 2): the errored row has no `status` key: %+v", timedOut)
	}
	if timedOut.Detail == nil {
		t.Fatalf("G-CEVAL-g FAILED (24CODE-P50/D-C11 item 2): the errored row has no `detail` key: %+v", timedOut)
	}
	if strings.TrimSpace(*timedOut.Detail) == "" {
		t.Fatalf("G-CEVAL-g FAILED (24CODE-P50/D-C11 item 2): the errored row's `detail` is empty — "+
			"a reader cannot tell why from the row alone: %+v", timedOut)
	}
	if !strings.Contains(strings.ToLower(*timedOut.Detail), "timeout") {
		t.Fatalf("G-CEVAL-g FAILED: the errored row's `detail` (%q) does not name the timeout that "+
			"actually happened — this is the specific cause this row's own `reset_after_timeout:true` "+
			"already identifies, `detail` must say so too, not just something else that is also true.",
			*timedOut.Detail)
	}

	if followUp.Status == nil {
		t.Fatalf("G-CEVAL-g FAILED: the follow-up row has no `status` key: %+v", followUp)
	}
	if *followUp.Status != 200 {
		t.Fatalf("G-CEVAL-g FAILED: the follow-up row answered normally but `status`=%d, want 200 "+
			"(the task POST that actually ran to completion): %+v", *followUp.Status, followUp)
	}
	if followUp.Detail == nil {
		t.Fatalf("G-CEVAL-g FAILED: the follow-up row has no `detail` key: %+v", followUp)
	}
	if strings.TrimSpace(*followUp.Detail) != "" {
		t.Fatalf("G-CEVAL-g FAILED: the follow-up row succeeded but `detail` is non-empty (%q) — "+
			"`detail` must be empty on an ordinary success, not carry stale text from a prior call.",
			*followUp.Detail)
	}
}
