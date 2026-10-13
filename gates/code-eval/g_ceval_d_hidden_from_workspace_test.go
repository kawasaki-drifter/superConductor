//go:build gate

// G-CEVAL-d (CONTRACT.md §3/§4) — the model never sees the answer: no task's `workspace/` contains
// `check.py` or any file byte-identical to one of its own `reference/` files, and `reference/` is never
// nested inside `workspace/`. Two halves that read neither's result:
//   - static: walks the real, committed eval/code-bakeoff/tasks/ directly (no driver, no process)
//   - dynamic: runs the real `--prep-workspace` entry point (CONTRACT.md §1) for every task and
//     re-checks the SAME three properties against what the driver actually copies — the non-vacuity
//     control: a --prep-workspace that silently also copied the task root would pass the static half
//     (which never runs the driver) and fail only this one.
//
// RED until eval/code_bakeoff.py exists at all (the dynamic half; TODO-CODE-EVAL.md builder work). The
// static half runs regardless (it needs no driver) and is expected to PASS today — the task set itself
// was authored clean (verified by hand before this gate existed, CONTRACT.md §3).
package codeeval

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// leakCheck walks root and fails t if any file under it is named check.py, or any regular file's
// content matches a reference file's content, or reference/ is nested anywhere inside it (a
// path-prefix check on directory NAMES, so a future task's own workspace subdirectory named
// "reference" cannot slip past a name-only check by accident).
func leakCheck(t *testing.T, label, workspaceDir string, referenceFiles map[string][]byte) {
	t.Helper()
	err := filepath.Walk(workspaceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == "reference" {
				t.Fatalf("G-CEVAL-d FAILED [%s]: %q is a `reference` directory nested inside the "+
					"workspace tree — CONTRACT.md §3 requires reference/ never be copied/nested there.",
					label, path)
			}
			return nil
		}
		if info.Name() == "check.py" {
			t.Fatalf("G-CEVAL-d FAILED [%s]: %q is a check.py file inside the workspace tree — "+
				"CONTRACT.md §3 requires the hidden grader live only at the task root.", label, path)
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for refPath, refContent := range referenceFiles {
			if string(content) == string(refContent) {
				t.Fatalf("G-CEVAL-d FAILED [%s]: workspace file %q is byte-identical to reference file "+
					"%q — the reference solution leaked into what the agent is handed.", label, path, refPath)
			}
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("G-CEVAL-d: walking %q: %v", workspaceDir, err)
	}
}

func loadReferenceFiles(t *testing.T, referenceDir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.Walk(referenceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		b, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		out[path] = b
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("G-CEVAL-d: walking %q: %v", referenceDir, err)
	}
	return out
}

func TestCeval_d_static_RealTaskSetIsClean(t *testing.T) {
	root := repoRoot(t)
	ids := loadTasksManifest(t, root)
	if len(ids) == 0 {
		t.Fatal("G-CEVAL-d: eval/code-bakeoff/tasks.json lists no tasks.")
	}
	for _, id := range ids {
		taskDir := filepath.Join(root, "eval", "code-bakeoff", "tasks", id)
		wsDir := filepath.Join(taskDir, "workspace")
		refDir := filepath.Join(taskDir, "reference")
		if _, err := os.Stat(wsDir); err != nil {
			t.Fatalf("G-CEVAL-d FAILED: task %q has no workspace/ directory: %v", id, err)
		}
		refs := loadReferenceFiles(t, refDir)
		leakCheck(t, "static/"+id, wsDir, refs)
	}
}

func TestCeval_d_dynamic_PrepWorkspaceCopiesOnlyWorkspace(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "eval", "code_bakeoff.py")); err != nil {
		t.Fatalf("G-CEVAL-d FAILED (honest RED): eval/code_bakeoff.py does not exist yet — the dynamic " +
			"half (--prep-workspace, CONTRACT.md §1) cannot run without it.")
	}
	ids := loadTasksManifest(t, root)
	for _, id := range ids {
		dest := filepath.Join(t.TempDir(), "prepped")
		cmd := exec.Command("python3", filepath.Join(root, "eval", "code_bakeoff.py"),
			"--prep-workspace", "--task", id, "--dest", dest)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("G-CEVAL-d FAILED: --prep-workspace --task %s: %v\n%s", id, err, out)
		}
		refDir := filepath.Join(root, "eval", "code-bakeoff", "tasks", id, "reference")
		refs := loadReferenceFiles(t, refDir)
		leakCheck(t, "dynamic/"+id, dest, refs)
	}
}
