//go:build gate

// G-CEVAL-b (CONTRACT.md §1/§4) — a task's check discriminates: it fails on the untouched fixture and
// passes once the reference solution is overlaid. RED until eval/code_bakeoff.py exists at all
// (builder work, TODO-CODE-EVAL.md) — this gate shells out to the real, frozen `--selfcheck` entry
// point (CONTRACT.md §1), never reimplements the copy/overlay/run logic itself, so a driver bug shows
// up here exactly as it would in a real run.
//
// Both halves: the real, committed eval/code-bakeoff/tasks.json must selfcheck clean (every task
// fixture=fail reference=pass), AND a deliberately-broken gate-local task (check.py that always exits
// 0) must be REPORTED as a violation by the same --selfcheck entry point — proving it can actually say
// "this task is broken," not only "every task I was handed happens to be fine."
package codeeval

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var selfcheckLineRE = regexp.MustCompile(`^SELFCHECK (\S+) fixture=(pass|fail) reference=(pass|fail)$`)

func runSelfcheck(t *testing.T, root string, taskID string) (exitErr error, stdout, stderr string) {
	t.Helper()
	args := []string{filepath.Join(root, "eval", "code_bakeoff.py"), "--selfcheck"}
	if taskID != "" {
		args = append(args, "--task", taskID)
	}
	cmd := exec.Command("python3", args...)
	cmd.Dir = root
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	return err, out.String(), errb.String()
}

// TestCeval_b_RealTaskSetSelfchecksClean drives the real, committed task set (eval/code-bakeoff/).
func TestCeval_b_RealTaskSetSelfchecksClean(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-b FAILED (honest RED): eval/code_bakeoff.py does not exist yet — "+
			"TODO-CODE-EVAL.md's builder bullet. (%v)", err)
	}

	err, stdout, stderr := runSelfcheck(t, root, "")
	if err != nil {
		t.Fatalf("G-CEVAL-b FAILED: --selfcheck over the real task set exited non-zero: %v\nstdout:\n%s\nstderr:\n%s",
			err, stdout, stderr)
	}

	lines := nonEmptyLines(stdout)
	if len(lines) == 0 {
		t.Fatalf("G-CEVAL-b FAILED: --selfcheck printed no SELFCHECK lines at all.\nstdout:\n%s", stdout)
	}
	seen := map[string]bool{}
	for _, line := range lines {
		m := selfcheckLineRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("G-CEVAL-b FAILED: line %q does not match the frozen `SELFCHECK <id> fixture=<pass|fail> "+
				"reference=<pass|fail>` shape (CONTRACT.md §1).", line)
		}
		id, fixture, reference := m[1], m[2], m[3]
		seen[id] = true
		if fixture != "fail" || reference != "pass" {
			t.Fatalf("G-CEVAL-b FAILED: task %q reported fixture=%s reference=%s, want fixture=fail "+
				"reference=pass — its check.py does not discriminate (CONTRACT.md §1/§3).",
				id, fixture, reference)
		}
	}

	manifest := loadTasksManifest(t, root)
	for _, id := range manifest {
		if !seen[id] {
			t.Fatalf("G-CEVAL-b FAILED: eval/code-bakeoff/tasks.json lists task %q but --selfcheck "+
				"printed no line for it.", id)
		}
	}
}

// TestCeval_b_control_BrokenCheckIsReported is the non-vacuity half. The gate authors its OWN
// throwaway task (never under eval/code-bakeoff/) whose check.py always exits 0 — if --selfcheck
// still reports fixture=fail for it, --selfcheck is lying (or not actually running the check).
func TestCeval_b_control_BrokenCheckIsReported(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-b FAILED (honest RED): eval/code_bakeoff.py does not exist yet.")
	}

	// A throwaway task tree under t.TempDir() — CONTRACT.md §4 is explicit this control must live
	// outside eval/code-bakeoff/ so the real task set is never touched by this gate.
	taskRoot := t.TempDir()
	taskID := "ceval-b-control-always-passes"
	taskDir := filepath.Join(taskRoot, "tasks", taskID)
	wsDir := filepath.Join(taskDir, "workspace")
	refDir := filepath.Join(taskDir, "reference")
	if err := os.MkdirAll(wsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wsDir, "x.txt"), []byte("untouched\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refDir, "x.txt"), []byte("solved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	checkScript := "#!/usr/bin/env python3\nimport sys\nsys.exit(0)\n"
	if err := os.WriteFile(filepath.Join(taskDir, "check.py"), []byte(checkScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(taskDir, "task.txt"), []byte("control task — never solve this for real.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(taskRoot, "tasks.json")
	if err := os.WriteFile(manifestPath, []byte(`[{"id":"`+taskID+`","description":"always-pass control"}]`), 0o644); err != nil {
		t.Fatal(err)
	}

	args := []string{
		filepath.Join(root, "eval", "code_bakeoff.py"), "--selfcheck",
		"--task", taskID,
		"--tasks-root", filepath.Join(taskRoot, "tasks"),
		"--manifest", manifestPath,
	}
	cmd := exec.Command("python3", args...)
	cmd.Dir = root
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()

	stdout := out.String()
	if err == nil {
		t.Fatalf("G-CEVAL-b FAILED (control): --selfcheck exited 0 for a task whose check.py always "+
			"passes — a broken task must make it exit non-zero (CONTRACT.md §4's non-vacuity control).\nstdout:\n%s",
			stdout)
	}
	m := selfcheckLineRE.FindStringSubmatch(strings.TrimSpace(firstLine(stdout)))
	if m == nil || m[2] != "pass" {
		t.Fatalf("G-CEVAL-b FAILED (control): expected a SELFCHECK line reporting fixture=pass for the "+
			"always-passing check, got stdout:\n%s", stdout)
	}
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func firstLine(s string) string {
	lines := nonEmptyLines(s)
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}
