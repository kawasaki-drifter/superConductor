//go:build gate

// Shared helpers for the L4.1 gate. Reviewer-authored, like everything under gates/.
package l41

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/agent"
)

// echo is a real, invokable handler — a tool loaded from a manifest must resolve to a handler that
// actually RUNS, so the gate checks the handler's output, not merely that a name appeared.
func echo(_ context.Context, args []byte) ([]byte, error) { return args, nil }

// mustTool builds a real agent.Tool (handler bound, L3.2 / G-L3.2a-b). A manifest can carry only
// agent.Tools, and an agent.Tool cannot exist without a handler — that is the door L4 must not reopen.
func mustTool(t *testing.T, name, desc string) agent.Tool {
	t.Helper()
	tool, err := agent.NewTool(name, desc, echo)
	if err != nil {
		t.Fatalf("NewTool(%q): %v", name, err)
	}
	return tool
}

// repoRoot walks up to go.mod. The gates must work from a clean clone, so nothing here may assume
// a warm dev tree. (Same helper as gates/L3/l32/helpers_test.go; each gate package is
// compile-isolated, so it carries its own copy rather than importing across gate packages.)
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from cwd")
		}
		dir = parent
	}
}
