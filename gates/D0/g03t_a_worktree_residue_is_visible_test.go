//go:build gate

// G0.3t — an un-restored mutant in the WORKING TREE is visible to --exam-residue (24EXAM-P5).
//
// 24RUN-P11 correctly moved the residue question off `git status` to the history, because the runner
// COMMITS its mutant — but it REPLACED the worktree read instead of taking the UNION, and wrote "the
// worktree is clean" into the detector as a fact. That is false when a mutant is applied and the restore
// does not happen: the mutation sits ` M product.go`, uncommitted, which `git status` shows, which a
// G0.5-class gate reds against, and which a history-only scan cannot see — and one `git add -A` buries it
// as honest work (24EXAM-P1's failure through the door its fix does not watch). This is the worktree half
// of G0.3q: same round trip, uncommitted state.
package d0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG03t_AWorktreeResidueIsVisible(t *testing.T) {
	root := repoRoot(t)
	runner := filepath.Join(root, "scripts", "mutants.sh")
	if _, err := os.Stat(runner); err != nil {
		t.Fatalf("G0.3t FAILED: the runner is missing at %s", runner)
	}

	repo := scratchRepoTrackingGates(t)
	copyExecutable(t, runner, filepath.Join(repo, "scripts", "mutants.sh"))
	// A tracked, product-like file the "un-restored mutant" dirties. Its content stands in for
	// `Register`'s nil-handler refusal — the real residue this finding was measured on.
	if err := os.WriteFile(filepath.Join(repo, "product.go"),
		[]byte("package p\n\n// the nil-handler refusal is present\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, repo, "git", "add", "-A")
	run(t, repo, "git", "commit", "--quiet", "-m", "harness")

	// --- half 1 (control): a quiescent repository is clean, and says so ---
	// A detector that flags every dirty tree flags all legitimate WIP and gets ignored, which is worse
	// than the blindness. The clean baseline is what keeps the worktree read off that failure.
	out, code := examResidue(t, repo)
	switch code {
	case 0:
	case 1:
		t.Fatalf("G0.3t FAILED (clean half): a repository with no interrupted exam was reported as\n"+
			"carrying worktree residue. That flags all WIP and teaches everyone to ignore it.\n%s", out)
	default:
		t.Fatalf("G0.3t FAILED: `--exam-residue` could not answer on a clean tree (exit %d).\n%s", code, out)
	}

	// --- the fixture, and its control ---
	// --exam-mark-worktree must leave the state an INTERRUPTED apply leaves: a tracked file DIRTY and
	// UNCOMMITTED. That is the OPPOSITE of --exam-mark's clean-tree assertion, and it is the point — the
	// residue this gate is about is the one `git status` DOES show but a history scan does not.
	markOut, err := runAllowFail(t, repo, "sh", "scripts/mutants.sh", "--exam-mark-worktree", "g-probe-wt", "product.go")
	if err != nil {
		t.Fatalf("G0.3t FAILED: `--exam-mark-worktree` is not implemented, so the worktree half of the\n"+
			"residue question has no fixture created by the runner's OWN path — a second implementation\n"+
			"would drift from the runner and nothing would say so (the CONTRACT §5 single-definition rule).\n%s", markOut)
	}
	status, _ := runAllowFail(t, repo, "git", "status", "--porcelain")
	if strings.TrimSpace(status) == "" {
		t.Fatalf("G0.3t FAILED: after `--exam-mark-worktree` the worktree is CLEAN. Then this fixture is\n" +
			"reproducing the COMMITTED variant (24RUN-P11), not the uncommitted one this gate exists for.")
	}

	// --- half 2: the detector sees it over the UNION, and NAMES it ---
	out, code = examResidue(t, repo)
	if code == 0 {
		t.Fatalf("G0.3t FAILED: AN UN-RESTORED MUTANT IS LIVE IN THE WORKING TREE AND THE RUNNER SAYS IT\n"+
			"IS CLEAN.\n"+
			"`git status --porcelain` is NON-empty here and a G0.5-class gate would be RED, yet the residue\n"+
			"detector — and therefore the pre-commit hook that consults it — reports clean, so one\n"+
			"`git add -A` buries the mutation as honest work (24EXAM-P5).\n%s", out)
	}
	if !strings.Contains(out, "g-probe-wt") {
		t.Fatalf("G0.3t FAILED: the worktree residue was detected but not NAMED. An operator told\n"+
			"\"something is wrong\" but not WHICH mutant, on a file they must not have to diff, cannot act.\n%s", out)
	}

	// --- half 3 (self-heal control): a deliberate restore clears it, so the marker cannot false-flag ---
	run(t, repo, "git", "checkout", "--", ".")
	out, code = examResidue(t, repo)
	if code != 0 {
		t.Fatalf("G0.3t FAILED (self-heal): after a deliberate `git checkout` the tree is clean, but the\n"+
			"detector still flags residue — a stale marker that outlives the mutation false-flags every\n"+
			"later commit, which is the clean-half failure arriving one step late.\n%s", out)
	}
}
