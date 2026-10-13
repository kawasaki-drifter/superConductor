//go:build gate

// Shared helpers across gates/code-eval's four gates (G-CEVAL-a..d). repoRoot is defined in
// g_ceval_a_override_isolation_test.go; this file holds helpers more than one gate needs.
package codeeval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type taskManifestEntry struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

// loadTasksManifest reads eval/code-bakeoff/tasks.json (the registry's committed input_set,
// CONTRACT.md §3) and returns the task ids it lists, in file order.
func loadTasksManifest(t *testing.T, root string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "eval", "code-bakeoff", "tasks.json"))
	if err != nil {
		t.Fatalf("reading eval/code-bakeoff/tasks.json: %v", err)
	}
	var entries []taskManifestEntry
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatalf("parsing eval/code-bakeoff/tasks.json: %v", err)
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.ID == "" {
			t.Fatalf("eval/code-bakeoff/tasks.json has an entry with no id")
		}
		ids = append(ids, e.ID)
	}
	return ids
}
