//go:build gate

// Shared helpers for the L4.2 gate. Reviewer-authored, like everything under gates/. Each gate
// package is compile-isolated, so it carries its own copy of repoRoot/mustTool rather than importing
// across gate packages (same reasoning as gates/L4/l41/helpers_test.go).
package l42

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"superconductor/services/agent"
)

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

func echo(_ context.Context, args []byte) ([]byte, error) { return args, nil }

func mustTool(t *testing.T, name, desc string) agent.Tool {
	t.Helper()
	tool, err := agent.NewTool(name, desc, echo)
	if err != nil {
		t.Fatalf("NewTool(%q): %v", name, err)
	}
	return tool
}
