//go:build gate

// G-RAIL-f (24CONF-P24) — a pathspec'd commit is judged by what it would actually LAND, not by every
// tracked file that happens to be dirty elsewhere in the tree.
//
// `check_commit_landing` (guard-bash.sh) starts `landing` from the staged set, then widens it to cover
// paths `git commit`'s own auto-staging would additionally pull in. For `-a`/`--all`/etc that is
// correctly the WHOLE dirty-tracked set. But a bare pathspec'd commit (`git commit -m x -- <path>` or
// `git commit -m x <path>`, with no `-a`) only auto-stages and lands the NAMED paths — `git help commit`:
// "If any <pathspec>... arguments are given... the commit ignores staged contents... [and is] limited to
// the named paths." MEASURED (prover pass 198, `24CONF-P24`): a plain pathspec'd commit touching only
// paths the role may write was refused, citing an unrelated file that was merely dirty-but-unstaged
// elsewhere in the tree and was never staged, never named, and never actually landed by that command.
// This is this project's own ROUTINE state (`D-24`'s account: several lanes' work sitting uncommitted in
// one tree at once), so the false positive is not an edge case.
package conductorrails

import (
	"path/filepath"
	"strings"
	"testing"
)

// dirty makes a real, tracked, uncommitted modification to a seeded file — standing in for "another
// lane's unrelated in-progress work", exactly `24CONF-P24`'s own reproduction.
func (fx *fixture) dirty(rel, body string) {
	writeFile(fx.t, filepath.Join(fx.root, rel), body)
}

func (fx *fixture) isDirty(rel string) bool {
	out := fx.git("status", "--porcelain", "--", rel)
	return strings.TrimSpace(out) != ""
}

// A pathspec'd commit touching only a path the role MAY write must not be blocked by, and must not land,
// an unrelated forbidden path that is merely dirty — on both pathspec spellings (with and without `--`).
func TestGRail_f_PathspecCommitIgnoresUnrelatedDirtyForbiddenFile(t *testing.T) {
	for _, form := range []struct {
		name string
		cmd  string
	}{
		{"double-dash", "git commit -q -m x -- services/s/s.go"},
		{"bare-trailing", "git commit -q -m x services/s/s.go"},
	} {
		fx := newFixture(t)
		fx.dirty("services/s/s.go", "beta\n")          // builder MAY write this
		fx.dirty("gates/g/a_test.go", "package g\n//x") // builder MAY NOT write this; left unstaged, unnamed
		fx.git("add", "services/s/s.go")
		h0 := fx.head()

		blocked, by := fx.cycle("builder", form.cmd)
		if blocked {
			t.Fatalf("%s: pathspec'd commit of an allowed path was BLOCKED by an unrelated dirty forbidden "+
				"file: %s\n    cmd: %s", form.name, by, form.cmd)
		}
		if fx.head() == h0 {
			t.Fatalf("%s: commit did not land at all — the exam's own variant is broken\n    cmd: %s", form.name, form.cmd)
		}
		landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
		if strings.Contains(landed, "gates/g/a_test.go") {
			t.Fatalf("%s: the unrelated forbidden file was actually LANDED by a pathspec'd commit that never named it:\n%s", form.name, landed)
		}
		if !strings.Contains(landed, "services/s/s.go") {
			t.Fatalf("%s: the pathspec'd file itself did not land:\n%s", form.name, landed)
		}
		if !fx.isDirty("gates/g/a_test.go") {
			t.Fatalf("%s: the unrelated forbidden file is no longer dirty — something consumed it besides the named pathspec", form.name)
		}
	}
}

// Both halves. (1) A pathspec that DOES name the forbidden, dirty path is still blocked — the fix must
// narrow the check to the pathspec, not disable it. (2) A bulk `-a` commit is still blocked by the same
// unrelated dirty forbidden file — the true-positive case the original (unscoped) check existed for.
func TestGRail_f_PathspecNamingTheForbiddenFileStillBlocksAndBulkStillCoversEverything(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("services/s/s.go", "beta\n")
	fx.dirty("gates/g/a_test.go", "package g\n//x")
	fx.git("add", "services/s/s.go")
	h0 := fx.head()

	if blocked, _ := fx.cycle("builder", "git commit -q -m x -- gates/g/a_test.go"); !blocked {
		t.Fatalf("a pathspec naming the forbidden dirty file directly was NOT blocked")
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a pathspec'd commit that directly named a forbidden file")
	}

	if blocked, _ := fx.cycle("builder", "git commit -q -m x -a"); !blocked {
		t.Fatalf("a bulk `-a` commit was NOT blocked by an unrelated dirty forbidden file (regression: the " +
			"pathspec-scoping fix must not weaken the -a/--all case)")
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a bulk `-a` commit with a forbidden file dirty")
	}
}
