//go:build gate

// A05's OLD top-level skips — `.git`, `.venv`, `ingestion`, `sandbox`, `eval` — as exact segments.
//
// REVIEW r153 hole 1, measured then and closed here. TestA05_PythonZoning used `strings.HasPrefix(rel, "eval")`
// (and the same for the other four), so `evaluator/`, `ingestion-old/`, `sandboxes/` and `.github/` were
// exempt from "the core is Python-free" too: the name-keyed looseness D-3 (DECISIONS-LOG, delegated
// 2026-09-19) refused for its own new clause and ruled "a separate unit" for these. It is the `gate/`
// (singular) shape one level up — drop a Python file under `evaluator/` and A05 stayed green.
//
// Measured before the change: no directory in the tree matches a loose prefix without being the exact
// name, so tightening reds nothing that is green today. What it removes is the door.
//
// The rule is unchanged in what it exempts — the five names, at the repo root — and only stops
// forgiving their look-alikes. `.venv` keeps its hyphenated form (`.venv-py313`) because that is how a
// second interpreter's venv is named beside it; `.venvs`, `.venv3` and bare `.venv` prefixing anything
// else are not exempt. That hyphen arm is a reading, not a ruling — recorded in REVIEW-r154.
package antipattern

import (
	"path/filepath"
	"strings"
	"testing"
)

// a05SkippedTopDir reports whether `rel` (repo-relative) is a directory TestA05_PythonZoning does not
// descend into: exactly `.git`, `ingestion`, `sandbox` or `eval` at the repo root, `.venv` or `.venv-<x>` at
// the repo root. Nested paths (`services/eval`, `cmd/sandbox`) are NOT skipped — `rel` is the whole
// relative path, so a nested look-alike never matched the old prefix rule either, and must not now.
func a05SkippedTopDir(rel string) bool {
	rel = filepath.ToSlash(rel)
	switch rel {
	case ".git", "ingestion", "sandbox", "eval", ".venv":
		return true
	}
	return strings.HasPrefix(rel, ".venv-") && !strings.Contains(rel, "/")
}

func TestA05_TopLevelSkipsAreExactSegments(t *testing.T) {
	cases := []struct {
		rel  string
		want bool
	}{
		{".git", true},
		{"ingestion", true},
		{"sandbox", true},
		{"eval", true},
		{".venv", true},
		{".venv-py313", true},
		// NOT skipped — each is one way the old HasPrefix rule forgave a look-alike.
		{"evaluator", false},
		{"eval-old", false},
		{"ingestion-old", false},
		{"ingestions", false},
		{"sandboxes", false},
		{"sandbox2", false},
		{".github", false},
		{".gitmodules-dir", false},
		{".venvs", false},
		{".venv3", false},
		{".venv-a/b", false},
		// nested — never skipped, before or after.
		{"services/eval", false},
		{"cmd/sandbox", false},
		{"core/ingestion", false},
		{"ops/eval", false},
		{"", false},
		{".", false},
	}
	for _, c := range cases {
		if got := a05SkippedTopDir(c.rel); got != c.want {
			t.Errorf("a05SkippedTopDir(%q) = %v, want %v — A05's top-level skips must be exact "+
				"segments (REVIEW r153 hole 1); a look-alike name must not be forgiven Python.", c.rel, got, c.want)
		}
	}
}
