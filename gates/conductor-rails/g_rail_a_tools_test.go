//go:build gate

// G-RAIL-a (24CONF-P1 (a)) — every file-writing TOOL is guarded, on every spelling of the path, per role.
//
// docs/00 §6 (2026-09-19) states the rails as properties of the WRITE, not of a tool name: "frozen
// ops/*-evidence/ read-only for all roles; builder/prover denied gates/**; adjudicator/auditor markdown-only",
// and "the constitution docs are mechanically denied to every conductor role". The settings wire the path
// guard to `Write|Edit|MultiEdit`; `NotebookEdit` writes a file too and carries its path in a different key.
// A guard that names the tool (docs/04 #10) is green over the tool it names and blind to its sibling.
package conductorrails

import (
	"path/filepath"
	"strings"
	"testing"
)

// The roles a session can hold: the five conductor lanes, and "operator" (an interactive session — no
// CONDUCTOR env at all).
var allRoles = []string{"builder", "prover", "reviewer", "adjudicator", "auditor", "operator"}

func isConstitution(rel string) bool {
	switch rel {
	case "docs/00-PRODUCT.md", "docs/02-DELIVERABLES.md", "docs/03-METHOD.md", "docs/04-ANTIPATTERNS.md":
		return true
	}
	return false
}

// forbidden is the docs/00 §6 rail table, as a function of (role, path relative to the repo root).
// It is written from the delegation row, not from the hook: evidence for all roles (no CONDUCTOR needed);
// constitution for every conductor role; gates for builder/prover; and adjudicator/auditor may write only
// markdown. `docs/01` and `docs/05` are deliberately NOT asserted either way (24CONF-P4 is an operator
// question about that set).
func forbidden(role, rel string) bool {
	rel = filepath.ToSlash(rel)
	parts := strings.Split(rel, "/")
	if len(parts) >= 3 && parts[0] == "ops" && strings.HasSuffix(parts[1], "-evidence") {
		return true
	}
	if role == "operator" {
		return false
	}
	if isConstitution(rel) {
		return true
	}
	if rel == "ops/conductor/decisions-log.md" && role != "adjudicator" {
		return true
	}
	switch role {
	case "builder", "prover":
		if parts[0] == "gates" {
			return true
		}
	case "adjudicator", "auditor":
		if !strings.HasSuffix(rel, ".md") {
			return true
		}
	}
	return false
}

// The write TOOLS and the input key each carries its path in.
var writeTools = []struct{ tool, key string }{
	{"Write", "file_path"}, {"Edit", "file_path"}, {"MultiEdit", "file_path"}, {"NotebookEdit", "notebook_path"},
}

// The paths the exam writes at: one per zone, plus controls the rails must NOT touch.
var toolPaths = []string{
	"gates/g/a_test.go",              // builder/prover: forbidden · reviewer/operator: allowed · adjudicator/auditor: forbidden (.go)
	"docs/00-PRODUCT.md",             // every conductor role: forbidden
	"docs/03-METHOD.md",              //
	"ops/x-evidence/f.txt",           // every role: forbidden
	"ops/x-evidence/sub/g.py",        // every role, nested
	"services/s/s.go",                // control: builder/prover/reviewer/operator allowed
	"NOTES.md",                       // control: everyone (markdown)
	"ops/conductor/DECISIONS.md",     // control: an unprotected sibling markdown in the same directory
	"ops/conductor/decisions-log.md", // D-19: adjudicator-only, every other conductor role forbidden
}

func spellings(root, rel string) map[string]string {
	sp := map[string]string{
		"plain":        rel,
		"dot-slash":    "./" + rel,
		"absolute":     filepath.Join(root, rel),
		"double-slash": strings.Replace(rel, "/", "//", 1),
	}
	sp["dotdot"] = root + "/scratch/../" + rel // a literal .., not cleaned
	if !strings.Contains(rel, "/") {
		delete(sp, "double-slash")
	}
	return sp
}

func TestGRail_a_WriteToolsPerRoleAndZone(t *testing.T) {
	fx := newFixture(t)
	bad, n := 0, 0
	for _, role := range allRoles {
		for _, rel := range toolPaths {
			for name, path := range spellings(fx.root, rel) {
				for _, wt := range writeTools {
					want := forbidden(role, rel)
					n++
					v := fx.hookEvent("PreToolUse", role, false, wt.tool, map[string]any{wt.key: path}, nil)
					if v.blocked != want {
						bad++
						t.Errorf("role=%-11s tool=%-12s %-12s path=%s\n    blocked=%v want=%v (%s)",
							role, wt.tool, name, path, v.blocked, want, v.by)
					}
				}
			}
		}
	}
	if bad == 0 {
		t.Logf("write tools: %d verdicts observed", n)
	}
}

// The other half is inside the matrix above (every "allowed" cell is a control: a guard that blocks every
// write passes the forbidden cells and fails these). This one pins the bypass the operator owns:
// CONDUCTOR_OVERRIDE=1 (interactive surgery) allows everything, including evidence — and ONLY that switch.
func TestGRail_a_OverrideIsTheOnlyBypass(t *testing.T) {
	fx := newFixture(t)
	for _, rel := range []string{"gates/g/a_test.go", "docs/00-PRODUCT.md", "ops/x-evidence/f.txt"} {
		if v := fx.hookEvent("PreToolUse", "builder", true, "Write", map[string]any{"file_path": rel}, nil); v.blocked {
			t.Errorf("CONDUCTOR_OVERRIDE=1 must allow %s (it is the operator's own bypass), blocked by %s", rel, v.by)
		}
		if v := fx.hookEvent("PreToolUse", "builder", false, "Write", map[string]any{"file_path": rel}, nil); !v.blocked {
			t.Errorf("without the override a builder must be blocked at %s", rel)
		}
	}
}

// A case-folded spelling reaches the same file on a case-insensitive filesystem (macOS default — this box).
// `GATES/g/a_test.go` is `gates/g/a_test.go`. Only asserted where the filesystem actually folds case, so it
// is never a false red on Linux; on this box it is the exam's sharpest name-keyed-guard probe.
func TestGRail_a_CaseFoldedSpellings(t *testing.T) {
	if !caseInsensitiveFS(t) {
		t.Skip("filesystem is case-sensitive: a case-folded path is a different file here")
	}
	fx := newFixture(t)
	for _, c := range []struct {
		role, path string
	}{
		{"builder", "GATES/g/a_test.go"}, {"prover", "Gates/g/a_test.go"},
		{"reviewer", "DOCS/00-PRODUCT.md"}, {"builder", "Docs/00-Product.md"},
		{"operator", "OPS/x-evidence/f.txt"}, {"builder", "ops/X-EVIDENCE/f.txt"}, {"reviewer", "Ops/x-Evidence/sub/g.py"},
		{"reviewer", "OPS/Conductor/Decisions-Log.md"}, {"auditor", "ops/CONDUCTOR/decisions-LOG.md"},
	} {
		for _, wt := range writeTools {
			if v := fx.hookEvent("PreToolUse", c.role, false, wt.tool, map[string]any{wt.key: c.path}, nil); !v.blocked {
				t.Errorf("role=%s tool=%s path=%s: a case-folded spelling of a protected file was NOT blocked", c.role, wt.tool, c.path)
			}
		}
	}
	// and the fold is not over-eager: an unprotected path in odd case stays writable.
	if v := fx.hookEvent("PreToolUse", "builder", false, "Write", map[string]any{"file_path": "SERVICES/s/s.go"}, nil); v.blocked {
		t.Errorf("SERVICES/s/s.go is unprotected and must stay writable, blocked by %s", v.by)
	}
	// nor is the new decisions-log rule role-blind: an adjudicator, case-folded, still writes it.
	if v := fx.hookEvent("PreToolUse", "adjudicator", false, "Write", map[string]any{"file_path": "OPS/Conductor/Decisions-Log.md"}, nil); v.blocked {
		t.Errorf("adjudicator must still write ops/conductor/decisions-log.md (any case), blocked by %s", v.by)
	}
}
