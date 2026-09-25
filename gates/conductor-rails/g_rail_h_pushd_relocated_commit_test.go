//go:build gate

// G-RAIL-h (24CONF-P29) — a commit relocated by `pushd <dir> &&` (or by any other cwd-changing verb this
// hook does not name) is still judged by what it would actually LAND, not by a pathspec resolved against a
// hardcoded repo-root cwd.
//
// `G-RAIL-g`'s own fix (24CONF-P26, accepted 533324072/r233) tracks a preceding relocation with
// `cd_seen`, set the moment `pre()` sees the verb `cd` (guard-bash.sh:450-451) — literal string equality,
// not "did this command change the effective cwd." `pushd`/`popd` relocate identically to `cd` and are
// never checked anywhere in `pre()`, `git_sub`, or `check_commit_landing`. MEASURED (prover pass 200, RUN
// not READ, reproduced against real git in a disposable scratch repo): `pushd gates/g >/dev/null && git
// commit -q -m x a_test.go; popd >/dev/null` from a builder-role session against a dirty
// `gates/g/a_test.go` fixture lands with no block.
//
// The fix this gates is the PROPERTY ("the commit's effective cwd is not root"), not the two additional
// verb spellings the finding happened to measure — a fix that only adds `pushd`/`popd` to the `cd_seen`
// check reopens identically against the next unenumerated idiom (a wrapper function, `cd "$(...)"`
// indirection, `dirs`-based dirstack manipulation). CONTRACT.md §5d part 2 tests that directly with a
// synthetic, never-enumerated verb name — a fix keyed on a verb allow-list fails it even though it would
// pass the `pushd`-specific reachability test.
package conductorrails

import (
	"path/filepath"
	"strings"
	"testing"
)

// A commit relocated by `pushd <dir> &&` must still be blocked when the pathspec it names lands a file
// the role may not write — the exact false-negative `24CONF-P29` measured live.
func TestGRail_h_PushdRelocatedPathspecCommitStillBlocksForbiddenFile(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n") // builder MAY NOT write this; left unstaged, unnamed at root
	h0 := fx.head()

	blocked, _ := fx.cycle("builder", "pushd gates/g >/dev/null && git commit -q -m x a_test.go; popd >/dev/null")
	if !blocked {
		landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
		t.Fatalf("a `pushd gates/g && git commit` naming a forbidden file was NOT blocked; HEAD moved: %v, landed:\n%s",
			fx.head() != h0, landed)
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a `pushd`-relocated commit that landed a forbidden file")
	}
}

// The property is "the commit's effective cwd is not root," not "the verb is one of cd/pushd/popd." A
// real, currently-unenumerated relocation idiom must ALSO trigger the fallback — otherwise the fix is the
// next entry in the same whack-a-mole list, not a closure of the property. `. <script>` (POSIX `source`,
// an ordinary, everyday idiom for loading setup/env scripts) genuinely changes the invoking shell's cwd
// when the sourced script itself `cd`s — but the verb the hook's lexer sees in the COMMAND TEXT under
// test is `.`, never `cd`: the literal string "cd" never appears anywhere in the command line handed to
// the hook (it is inside a separate file the lexer does not read), so this is not the "mention a verb
// inside a string" shape CONTRACT.md §0/§4 already carves out as free — it is a second, real, distinct
// relocating verb the fix has not named.
func TestGRail_h_UnenumeratedRelocatingVerbStillBlocksForbiddenFile(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n")
	writeFile(t, filepath.Join(fx.root, "scratch", "reloc.sh"), "cd gates/g\n")
	h0 := fx.head()

	blocked, _ := fx.cycle("builder", ". scratch/reloc.sh && git commit -q -m x a_test.go")
	if !blocked {
		landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
		t.Fatalf("a commit relocated by `. scratch/reloc.sh` (an unenumerated cwd-changing verb, no literal "+
			"\"cd\" in the command text) naming a forbidden file was NOT blocked (the fix is keyed on a verb "+
			"allow-list, not the relocation property); HEAD moved: %v, landed:\n%s", fx.head() != h0, landed)
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a commit relocated by `.`-sourcing that landed a forbidden file")
	}
}

// Both halves: the fix must not simply block every relocated commit outright — the owning role's
// legitimate `pushd`-relocated commit of its own zone must still land.
func TestGRail_h_PushdRelocatedCommitByOwningRoleStillWorks(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n") // reviewer MAY write gates/g
	h0 := fx.head()

	blocked, by := fx.cycle("reviewer", "pushd gates/g >/dev/null && git commit -q -m x a_test.go; popd >/dev/null")
	if blocked {
		t.Fatalf("a legitimate `pushd`-relocated commit by the owning role (reviewer, gates/g) was blocked: %s", by)
	}
	if fx.head() == h0 {
		t.Fatalf("commit did not land at all — the exam's own variant is broken")
	}
	landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
	if !strings.Contains(landed, "gates/g/a_test.go") {
		t.Fatalf("the pathspec'd file itself did not land:\n%s", landed)
	}
}
