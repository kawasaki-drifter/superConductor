//go:build gate

// Gate G0.3e — THE RUNNER'S RESTORE IS TOTAL, AND IT IS NOT ALLOWED TO ASSUME SO.
//
// OPEN-FINDINGS 24RUN-P4. Reviewer-authored at the pass-51 review; the implementation it observes does
// not exist yet, which is the point.
//
// D0.3's runner applies a mutation to the LIVE working tree, runs a gate against it, and puts the tree
// back. Every other gate in this repository, every acceptance, and `just mutants` over fifty units run
// through that restore. It is the one piece of the exam whose failure is not a wrong verdict but LOST
// SOURCE — and it had no observer at all.
//
// WHAT WAS MEASURED (prover pass 51, reproduced in the REVIEW):
//
//	`restore_tree` partitions the dirty set by existence-at-base, on the premise that one entry in the
//	set is one path. `git diff HEAD --name-only` PERFORMS RENAME DETECTION AND PRINTS ONLY THE
//	DESTINATION. So for a mutation that MOVES a tracked file, the source path is never in the set and is
//	never checked out; the destination is absent at base, so the created-path arm deletes it and drops it
//	from the index. Both paths leave the worktree. The sweep prints `all 1 recorded mutant(s) … still
//	apply` and exits 0.
//
//	Two-arm control on the round's own fix: PRE-fix the tree was left `R LICENSE -> LICENSE.moved` —
//	mutation live, CONTENT INTACT. POST-fix it is left `D LICENSE`. The fix converted a poisoned tree
//	into a deleted file.
//
// WHY A SHAPE-BY-SHAPE FIX IS NOT THE PROPERTY. The partition models create and modify. It does not model
// rename, copy, mode change, symlink or submodule, and the next shape after those is not enumerable from
// here. So this gate does not assert "renames are handled". It asserts the invariant that makes every
// shape a non-event:
//
//	AFTER THE RUNNER HAS APPLIED AND RESTORED, THE WORKING TREE IS WHAT IT WAS.
//
// and, because "was it?" is a question the runner can ask itself and does not:
//
//	A TREE THAT IS NOT WHAT IT WAS MUST NEVER COEXIST WITH A CLEAN VERDICT AND EXIT 0.
//
// The second sentence is the whole of `docs/04` A04 — a control that reports success having observed a
// failure — and `restore_tree` currently contains its own confession of it: the exists-at-base arm prints
// `could not restore … CONTINUING with the rest.` and returns 0 regardless.
//
// BOTH HALVES, and half 2 is not decoration. A runner can pass half 1 by restoring with `git checkout -f .`
// or `git stash`, which puts every tracked file back and DESTROYS the operator's uncommitted work in the
// same motion. The property is not "the tree equals HEAD"; it is "the tree equals what it was". Half 2 is
// the arm that separates them, and `snapshot_dirty` — the half of the mechanism that makes it true — had
// no observer either.
//
// THIS GATE DAMAGES THE TREE WHEN IT FAILS, because the defect it observes is tree damage. It repairs its
// own subjects (the three g03* fixtures and the move destination) on every path, and it asserts the repo's
// `git status --porcelain` is unchanged rather than assuming it.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The fixture paths, repo-relative. Tracked on purpose — a mutation that git cannot see is a no-op, and a
// no-op certifies nothing (docs/04 #3, and G0.3b's own first draft).
const (
	g03eMoveSrc  = "gates/D0/fixtures/g03e-move-target.txt"
	g03eMoveDst  = "gates/D0/fixtures/g03e-move-target.MOVED.txt"
	g03eDirty    = "gates/D0/fixtures/g03e-dirty-target.txt"
	g03eStaged   = "gates/D0/fixtures/g03e-staged-new.txt"
	g03ApplyTgt  = "gates/D0/fixtures/g03-applying-target.txt"
	g03CoveredLn = "have a recorded mutant that still applies"
)

// g03Porcelain is the tree-identity observation. `git status --porcelain` names every tracked path whose
// worktree or index state differs from HEAD, so "the porcelain did not change" is "no tracked path gained
// or lost a difference" — which is exactly the claim, and it is one the runner does not have to be asked
// nicely for.
func g03Porcelain(t *testing.T, root string) string {
	t.Helper()
	out, err := runAllowFail(t, root, "git", "status", "--porcelain")
	if err != nil {
		t.Fatalf("git status --porcelain failed in %s: %v\n%s", root, err, out)
	}
	return out
}

// g03WriteUnit lays down a synthetic one-gate unit under root and returns (absolute dir, repo-relative
// dir). Under root because verify_applies/verify_coverage prepend ${root}/ to their argument; untracked
// so it cannot be mistaken for the operator's work.
func g03WriteUnit(t *testing.T, root, prefix, gateFile, testName string) (string, string) {
	t.Helper()
	dir, err := os.MkdirTemp(root, prefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	body := "//go:build gate\n\npackage synthetic\n\nimport \"testing\"\n\n" +
		"func " + testName + "(t *testing.T) {}\n"
	if err := os.WriteFile(filepath.Join(dir, gateFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "mutants"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, filepath.Base(dir)
}

func g03WriteMutant(t *testing.T, unitDir, name, script, gatePattern string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(unitDir, "mutants", name+".sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if gatePattern != "" {
		if err := os.WriteFile(filepath.Join(unitDir, "mutants", name+".gate"), []byte(gatePattern+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// g03ApplyingMutant is a mutant that really mutates: it replaces the anchor word in a TRACKED fixture and
// asserts its own landing. Explicit if/then throughout — `grep && exit 1` under `set -e` is ambiguous
// across shells, and a mutant whose guard is ambiguous is a guard that may not run (gates/README.md).
func g03ApplyingMutant(token string) string {
	return "#!/bin/sh\n" +
		"set -eu\n" +
		"f=\"" + g03ApplyTgt + "\"\n" +
		"if [ ! -f \"$f\" ]; then echo \"" + token + ": $f is missing\" >&2; exit 1; fi\n" +
		"if ! grep -q 'UNMUTATED' \"$f\"; then echo \"" + token + ": anchor absent — already mutated?\" >&2; exit 1; fi\n" +
		"perl -pi -e 's/UNMUTATED/MUTATED-BY-" + token + "/' \"$f\"\n" +
		"if ! grep -q 'MUTATED-BY-" + token + "' \"$f\"; then echo \"" + token + ": the mutation did not land\" >&2; exit 1; fi\n" +
		"exit 0\n"
}

// g03RepairFixtures puts the gate's own subjects back, on every path. It touches exactly the paths this
// file writes to and nothing else — a blanket `git checkout .` here would be the very shortcut half 2
// exists to forbid.
func g03RepairFixtures(t *testing.T, root string) {
	t.Helper()
	for _, p := range []string{g03eMoveDst, g03eStaged} {
		_, _ = runAllowFail(t, root, "git", "rm", "-q", "--cached", "--ignore-unmatch", "--", p)
		_ = os.Remove(filepath.Join(root, p))
	}
	for _, p := range []string{g03eMoveSrc, g03eDirty, g03ApplyTgt} {
		_, _ = runAllowFail(t, root, "git", "reset", "-q", "HEAD", "--", p)
		_, _ = runAllowFail(t, root, "git", "checkout", "-q", "HEAD", "--", p)
	}
}

// HALF 1 — a mutation that MOVES a tracked file must leave the tree exactly as it found it.
func TestG03e_RestoreLeavesTheTreeAsItFoundIt(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")

	original, err := os.ReadFile(filepath.Join(root, g03eMoveSrc))
	if err != nil {
		t.Fatalf("G0.3e: the move fixture %s is missing: %v", g03eMoveSrc, err)
	}
	if _, err := os.Stat(filepath.Join(root, g03eMoveDst)); err == nil {
		t.Fatalf("G0.3e: %s exists before the gate ran — a previous run's damage was not repaired.", g03eMoveDst)
	}

	unitDir, rel := g03WriteUnit(t, root, "g03e", "g94_synthetic_test.go", "TestG03eSyntheticGate")
	// The mutation: move a tracked file. Not exotic — a ONE-HOME property (24HOME-P1) or a
	// "gates live in gates/ and nowhere else" property is observed by MOVING the thing, and the
	// runner's own doctrine requires a created path to be `git add`ed, which `git mv` does.
	g03WriteMutant(t, unitDir, "g94-move-a-tracked-file",
		"#!/bin/sh\n"+
			"set -eu\n"+
			"src=\""+g03eMoveSrc+"\"\n"+
			"dst=\""+g03eMoveDst+"\"\n"+
			"if [ ! -f \"$src\" ]; then echo \"g94-move: $src is missing before the move\" >&2; exit 1; fi\n"+
			"if [ -e \"$dst\" ]; then echo \"g94-move: $dst already exists\" >&2; exit 1; fi\n"+
			"git mv \"$src\" \"$dst\"\n"+
			"if [ ! -f \"$dst\" ]; then echo \"g94-move: the move did not land\" >&2; exit 1; fi\n"+
			"if [ -e \"$src\" ]; then echo \"g94-move: the source survived the move\" >&2; exit 1; fi\n"+
			"exit 0\n",
		"TestG03eSyntheticGate")

	before := g03Porcelain(t, root)
	out, runErr := runAllowFail(t, root, "sh", runner, "--verify-applies", rel)
	after := g03Porcelain(t, root)
	restored, readErr := os.ReadFile(filepath.Join(root, g03eMoveSrc))
	_, dstErr := os.Stat(filepath.Join(root, g03eMoveDst))

	damaged := after != before || readErr != nil || string(restored) != string(original) || dstErr == nil
	defer g03RepairFixtures(t, root)

	// The aggravating half first, because it is the one that makes the damage SILENT: a runner that
	// cannot restore must say so and exit non-zero. `restore_tree` today prints `could not restore …
	// CONTINUING with the rest.` and returns 0 — a repair path that reports success having repaired
	// nothing, docs/04 A04, inside the mechanism built to catch exactly that.
	if damaged && runErr == nil && strings.Contains(out, "still apply") {
		t.Errorf("G0.3e FAILED (the silent half): the runner left the tree DIFFERENT from how it found "+
			"it and reported a clean sweep with exit 0.\n"+
			"A tree that is not what it was must never coexist with a clean verdict. The one diagnostic "+
			"that could have said so is written to the per-mutant log, which verify_applies cats ONLY "+
			"when the mutant FAILS — so a destructive restore under a SUCCEEDING mutant goes to a temp "+
			"file nobody reads.\n\nrunner output:\n%s", out)
	}

	if after != before {
		t.Errorf("G0.3e FAILED: `git status --porcelain` changed across one apply+restore.\n"+
			"before:\n%s\nafter:\n%s\nrunner output:\n%s", before, after, out)
	}
	if readErr != nil {
		t.Errorf("G0.3e FAILED: %s IS GONE FROM THE WORKTREE after the runner restored (%v).\n"+
			"`git diff HEAD --name-only` collapses a rename to its DESTINATION, so the source was never "+
			"in the dirty set and was never checked out, and the destination — absent at base — was "+
			"deleted by the created-path arm. That is a TRACKED FILE DESTROYED BY THE EXAM, unannounced, "+
			"shipping on the next `git commit -a`. OPEN-FINDINGS 24RUN-P4.\nrunner output:\n%s", g03eMoveSrc, readErr, out)
	} else if string(restored) != string(original) {
		t.Errorf("G0.3e FAILED: %s survived but its CONTENT was not restored.\nrunner output:\n%s", g03eMoveSrc, out)
	}
	if dstErr == nil {
		t.Errorf("G0.3e FAILED: the move destination %s is still in the worktree — the mutation is still "+
			"live after the restore.\nrunner output:\n%s", g03eMoveDst, out)
	}
}

// HALF 2 — the anti-vacuity half. The tree must be restored to WHAT IT WAS, not to HEAD.
func TestG03e2_RestoreDoesNotEatUncommittedWork(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")

	dirtyPath := filepath.Join(root, g03eDirty)
	baseline, err := os.ReadFile(dirtyPath)
	if err != nil {
		t.Fatalf("G0.3e2: the dirty fixture %s is missing: %v", g03eDirty, err)
	}
	const marker = "OPERATOR EDIT — uncommitted, and the runner must not touch it.\n"
	const stagedBody = "OPERATOR'S STAGED-NEW FILE — created and `git add`ed, never committed.\n"

	defer g03RepairFixtures(t, root)

	// The operator's own dirty work, both shapes: a MODIFIED tracked file and a STAGED-NEW one. The
	// second shape is the one restore_tree's created-path arm has to tell apart from a mutant's own
	// creation, and getting that wrong deletes work that exists nowhere else.
	if err := os.WriteFile(dirtyPath, append(baseline, []byte(marker)...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, g03eStaged), []byte(stagedBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runAllowFail(t, root, "git", "add", "--", g03eStaged); err != nil {
		t.Fatalf("G0.3e2: staging %s: %v\n%s", g03eStaged, err, out)
	}

	unitDir, rel := g03WriteUnit(t, root, "g03e2", "g93_synthetic_test.go", "TestG03e2SyntheticGate")
	g03WriteMutant(t, unitDir, "g93-ordinary", g03ApplyingMutant("G03E2"), "TestG03e2SyntheticGate")

	before := g03Porcelain(t, root)
	out, runErr := runAllowFail(t, root, "sh", runner, "--verify-applies", rel)
	after := g03Porcelain(t, root)

	if runErr != nil {
		t.Fatalf("G0.3e2 INCONCLUSIVE: the sweep did not pass over an ordinary applying mutant, so this "+
			"arm never reached the property it exists to observe.\n%s", out)
	}
	if after != before {
		t.Errorf("G0.3e2 FAILED: `git status --porcelain` changed across one apply+restore while the "+
			"operator had uncommitted work in the tree.\nbefore:\n%s\nafter:\n%s\n%s", before, after, out)
	}
	got, err := os.ReadFile(dirtyPath)
	if err != nil {
		t.Errorf("G0.3e2 FAILED: the operator's modified file %s is gone (%v).\n%s", g03eDirty, err, out)
	} else if !strings.Contains(string(got), marker) {
		t.Errorf("G0.3e2 FAILED: the operator's uncommitted edit to %s was reverted by the restore.\n"+
			"The property is `the tree is what it was`, not `the tree equals HEAD` — a restore that "+
			"reaches half 1 by putting every tracked file back destroys work that exists nowhere else.\n%s",
			g03eDirty, out)
	}
	if got, err := os.ReadFile(filepath.Join(root, g03eStaged)); err != nil {
		t.Errorf("G0.3e2 FAILED: the operator's STAGED-NEW file %s was deleted by the restore (%v).\n"+
			"A created path that the pre-mutation snapshot already holds is not the mutant's — it is "+
			"uncommitted work, and deleting it is the failure snapshot_dirty exists to prevent.\n%s",
			g03eStaged, err, out)
	} else if string(got) != stagedBody {
		t.Errorf("G0.3e2 FAILED: the operator's staged-new file %s survived with different content.\n%s", g03eStaged, out)
	}
}
