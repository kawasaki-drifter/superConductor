//go:build gate

// Shared helpers for the L3.2 gate. Reviewer-authored, like everything under gates/.
package l32

import (
	"os"
	"path/filepath"
	"testing"
)

// repoRoot walks up to go.mod. The gates must work from a clean clone, so nothing here may assume
// a warm dev tree. (Same helper as gates/D0/helpers_test.go; each gate package is compile-isolated,
// so it carries its own copy rather than importing across gate packages.)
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
