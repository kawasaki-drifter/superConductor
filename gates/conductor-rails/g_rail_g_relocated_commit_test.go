//go:build gate

// G-RAIL-g (24CONF-P26) — a commit relocated by `git -C <dir>` or a preceding `cd <dir> &&` is still judged
// by what it would actually LAND, not by a pathspec resolved against a hardcoded repo-root cwd.
//
// `check_commit_landing` (guard-bash.sh) resolves a pathspec'd commit's landing set via `names("diff",
// "HEAD", "--name-only", ..., "--", *pathspecs)`, and every `names`/`git` call in guard-bash.sh is
// hardcoded through `git(*a)`'s `-C root`. `git_sub` walks past a `-C <path>` global option (in
// `GIT_VALOPT`) by skipping both the flag and its value without ever recording it, and a leading `cd <dir>
// &&` is not tracked at all. So a commit issued as `git -C <dir> commit -q -m x <pathspec>` or
// `cd <dir> && git commit -q -m x <pathspec>` has its pathspec resolved against the WRONG root — the
// pathspec diff comes back empty for a file that only exists under `<dir>`, `check_commit_landing`'s own
// landing-set computation sees nothing, and a forbidden file lands. MEASURED (prover pass 199, `24CONF-P26`,
// RUN not READ, reproduced twice against real git in a disposable scratch repo): both forms land
// `gates/g/a_test.go` from a builder-role session with the guard reporting no block.
package conductorrails

import (
	"strings"
	"testing"
)

// A commit that relocates itself with `git -C <dir>` must still be blocked when the pathspec it names
// lands a file the role may not write — the exact false-negative `24CONF-P26` measured live.
func TestGRail_g_DashCRelocatedPathspecCommitStillBlocksForbiddenFile(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n") // builder MAY NOT write this; left unstaged, unnamed at root
	h0 := fx.head()

	blocked, _ := fx.cycle("builder", "git -C gates/g commit -q -m x a_test.go")
	if !blocked {
		landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
		t.Fatalf("a `git -C gates/g commit` naming a forbidden file was NOT blocked; HEAD moved: %v, landed:\n%s",
			fx.head() != h0, landed)
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a `git -C`-relocated commit that landed a forbidden file")
	}
}

// The same defect via a leading `cd <dir> &&` instead of `-C` — the pathspec is resolved against the
// hardcoded root either way, since neither the flag's value nor the shell's own `cd` is tracked.
func TestGRail_g_CdRelocatedPathspecCommitStillBlocksForbiddenFile(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n")
	h0 := fx.head()

	blocked, _ := fx.cycle("builder", "cd gates/g && git commit -q -m x a_test.go")
	if !blocked {
		landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
		t.Fatalf("a `cd gates/g && git commit` naming a forbidden file was NOT blocked; HEAD moved: %v, landed:\n%s",
			fx.head() != h0, landed)
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a `cd`-relocated commit that landed a forbidden file")
	}
}

// Both halves: the fix must not simply block every relocated commit outright — the owning role's
// legitimate `-C`-relocated commit of its own zone must still land.
func TestGRail_g_DashCRelocatedCommitByOwningRoleStillWorks(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n") // reviewer MAY write gates/g
	h0 := fx.head()

	blocked, by := fx.cycle("reviewer", "git -C gates/g commit -q -m x a_test.go")
	if blocked {
		t.Fatalf("a legitimate `-C`-relocated commit by the owning role (reviewer, gates/g) was blocked: %s", by)
	}
	if fx.head() == h0 {
		t.Fatalf("commit did not land at all — the exam's own variant is broken")
	}
	landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
	if !strings.Contains(landed, "gates/g/a_test.go") {
		t.Fatalf("the pathspec'd file itself did not land:\n%s", landed)
	}
}
