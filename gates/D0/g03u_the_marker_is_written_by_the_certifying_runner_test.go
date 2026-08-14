//go:build gate

// G0.3u — THE WORKTREE-RESIDUE MARKER IS WRITTEN BY THE RUNNER THAT CERTIFIES, NOT ONLY BY THE ONE THAT
// CHECKS ROT. Reviewer-authored 2026-08-14 (r129) against OPEN-FINDINGS `24EXAM-P6` (LOW–MED, prover pass
// 155), gate-first: nothing in `scripts/mutants.sh` is read to write this file, and no arm greps it.
//
// WHAT WENT WRONG. `24EXAM-P5` gave `--exam-residue` a worktree half: a mutation left live and UNCOMMITTED
// is invisible to the history scan (`24RUN-P11`), so the runner leaves a marker on such an apply and the
// detector answers over the union. `mutants.sh:216-222` states that as a fact about "the runner". **CENSUS
// (the prover's, and this gate does not restate it — it OBSERVES it): every marker write is inside
// `mutant_applies`, the `--verify-applies` path. `apply_one` — what `--apply`, `--apply-all` and
// `--apply-live` call, i.e. the runner EVERY mutant certification and EVERY acceptance in this project uses,
// including the one that accepted `G-FPP` in this same review — writes none.**
//
// WHY G0.3t CANNOT SEE IT, WHICH IS THE POINT AND NOT A COMPLAINT. `G0.3t` creates the state it detects by
// calling `--exam-mark-worktree`, a helper shipped for the purpose, and never invokes a real runner. It
// therefore certifies *the detector READS the marker* and is structurally incapable of observing *which
// runners WRITE it*. That is prover pass 154's law one turn on: **a fixture that manufactures the state
// under test can only certify the half of the mechanism that reads it.** So this gate manufactures nothing.
// It drives the REAL runner over a REAL mutant in a throwaway repo and asks what the runner left behind
// while the mutation was live — and the observation is made BY THE GATE THE RUNNER ITSELF INVOKES, at the
// instant it invokes it, so there is no sampling race to lose (the prover ran one at 1 Hz for 12 s and lost
// it; the uncommitted windows are sub-second).
//
// THE ONE MECHANISM THIS FILE NAMES, DECLARED RATHER THAN HIDDEN. The probe reads the marker file at
// `$(git rev-parse --absolute-git-dir)/exam-worktree-active`. The effect it stands for — an INTERRUPTED
// apply being visible to `--exam-residue` — is not reachable without winning that sub-second race, and while
// the runner's own temp-commit is HEAD the detector's HISTORY half answers first and would green this gate
// for the wrong reason. `gates/D0/CONTRACT.md`'s change-log row for this gate records that trade and the
// residual it leaves (the `restore_tree`-failure arm, which needs no race and which this gate does NOT
// cover).
//
// BOTH HALVES. Halves 1 and 2 require the marker to EXIST while a mutation is live, on each of the two
// dispatch routes an acceptance uses. Half 3 requires it to be GONE after a confirmed restore, and the
// restored tree to answer CLEAN — because a runner that writes a marker and never clears it passes halves 1
// and 2 and flags every legitimate commit afterwards, which is the failure `G0.3t`'s own clean-half exists
// to prevent and the one that teaches everyone to ignore the detector.
package d0

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// markerObservationEnv carries the path of the observation file into the gate the runner invokes. It is read
// by the probe test written into the scratch repo below; the file lives OUTSIDE that repo so the runner's
// own `git add -A` cannot commit it and its content cannot be mistaken for the mutation.
const markerObservationEnv = "SC_D0_MARKER_OBSERVATION"

func TestG03u_TheCertifyingRunnerMarksALiveMutation(t *testing.T) {
	root := repoRoot(t)
	obs := filepath.Join(t.TempDir(), "observations.txt")
	t.Setenv(markerObservationEnv, obs)

	repo := scratchMarkerRepo(t, root)
	runner := filepath.Join(repo, "scripts", "mutants.sh")

	// ---- HALF 1: the per-mutant route (`--apply`), which is what `--apply-live` and every hand check use.
	out, err := runAllowFail(t, repo, "sh", runner, "--apply",
		filepath.Join(repo, "gates", "probe", "mutants", "p01-break.sh"))
	if err != nil {
		t.Fatalf("G0.3u INCONCLUSIVE: the harness is broken, not the runner — `--apply` did not certify a\n"+
			"mutant that is green at baseline and red under its mutation, so nothing below adjudicates\n"+
			"anything.\n%s", out)
	}
	assertMarkerSeenWhileMutated(t, obs, "half 1", "--apply")

	// ---- HALF 2: the pass route (`--apply-all`), which is what every acceptance in this project runs.
	if err := os.Remove(obs); err != nil && !os.IsNotExist(err) {
		t.Fatalf("clearing the observation file between halves: %v", err)
	}
	out, err = runAllowFail(t, repo, "sh", runner, "--apply-all", "gates/probe")
	if err != nil {
		t.Fatalf("G0.3u INCONCLUSIVE: `--apply-all` failed on a unit whose single mutant is sound, so the\n"+
			"harness — not the property — is what this run measured.\n%s", out)
	}
	assertMarkerSeenWhileMutated(t, obs, "half 2", "--apply-all")

	// ---- HALF 3: the marker does not OUTLIVE the mutation, and the restored tree answers CLEAN.
	//
	// This is what stops the cheapest green for halves 1 and 2 — write a marker on entry and never remove
	// it. A stale marker over a clean tree makes `--exam-residue` flag legitimate work, everyone learns to
	// ignore it, and the detector is worth less than nothing. It is GREEN today (no marker is written at
	// all, so none can be stale) and it must STAY green under the fix.
	gitDir := strings.TrimSpace(run(t, repo, "git", "rev-parse", "--absolute-git-dir"))
	if _, err := os.Stat(filepath.Join(gitDir, "exam-worktree-active")); err == nil {
		t.Fatalf("G0.3u FAILED (half 3): the runner completed two passes, restored the tree, and LEFT the\n" +
			"worktree-residue marker behind. A marker that outlives its mutation flags every later commit,\n" +
			"which is exactly how a detector stops being read (G0.3t half 3, this side of the same coin).")
	}
	if st := gitStatusShort(t, repo); st != "" {
		t.Fatalf("G0.3u FAILED (half 3): the runner left the scratch tree dirty:\n%s", st)
	}
	if out, code := examResidue(t, repo); code != 0 {
		t.Fatalf("G0.3u FAILED (half 3): after two completed passes the detector reports RESIDUE on a tree\n"+
			"the runner itself restored. Whatever the runner leaves must be cleared on a CONFIRMED restore,\n"+
			"or the next honest commit is refused by the pre-commit hook.\nexit %d\n%s", code, out)
	}
}

// assertMarkerSeenWhileMutated grades the observation the runner's OWN gate run recorded. The probe writes
// one line per invocation — the state it found the subject in, and whether the marker was there at that
// instant — so this reads a measurement taken inside the window, never a sample taken from outside it.
func assertMarkerSeenWhileMutated(t *testing.T, obs, half, route string) {
	t.Helper()
	b, err := os.ReadFile(obs)
	if err != nil {
		t.Fatalf("G0.3u INCONCLUSIVE (%s): the probe gate wrote no observation at all, so the runner\n"+
			"either never invoked it or invoked it without the environment. This arm adjudicated nothing\n"+
			"and must not be read as a pass: %v", half, err)
	}
	var mutated []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if strings.HasPrefix(line, "mutated ") {
			mutated = append(mutated, line)
		}
	}
	if len(mutated) == 0 {
		t.Fatalf("G0.3u INCONCLUSIVE (%s, vacuous): the probe gate ran but never saw the MUTATED subject,\n"+
			"so no observation was taken while a mutation was live. Recorded:\n%s", half, string(b))
	}
	for _, line := range mutated {
		if strings.Contains(line, "marker=present") {
			continue
		}
		t.Fatalf("G0.3u FAILED (%s) — A MUTATION WAS LIVE IN THE WORKING TREE AND THE RUNNER MARKED\n"+
			"NOTHING.\n  route      : %s\n  observation: %s\n\n"+
			"This observation was taken BY THE GATE THE RUNNER ITSELF INVOKED, while the runner held the\n"+
			"tree mutated — so it is not a sample that lost a race. `scripts/mutants.sh:216-222` says the\n"+
			"runner leaves a marker on such an apply and that `--exam-residue` answers over the UNION of\n"+
			"history and worktree; on THIS route it leaves none, so the worktree half of the detector is\n"+
			"installed on `--verify-applies` alone and blind on the path every certification uses\n"+
			"(OPEN-FINDINGS 24EXAM-P6). An interrupted or half-restored apply on this route is then\n"+
			"invisible to `--exam-residue` AND to the pre-commit hook that consults it, and one `git add -A`\n"+
			"buries a mutation authored to make a gate red as honest work — measured live in prover pass\n"+
			"154, where an un-reverted mutant sat in the worktree with every guard reading EXIT=0.",
			half, route, line)
	}
}

// scratchMarkerRepo builds a throwaway git repo holding a COPY of the runner under test and ONE synthetic
// unit: a gate that is green at baseline, red under its mutant, and that RECORDS what the runner left in the
// git directory at the instant it ran. The subject lives outside the gate dir because a mutant that edits
// the gate it certifies is refused, correctly, by the runner itself.
//
// Nothing here touches this repository, and nothing in it is a fixture for the state under test: the state
// is produced by the real runner, on a real mutant, through the real dispatch.
func scratchMarkerRepo(t *testing.T, root string) string {
	t.Helper()
	dir := t.TempDir()

	runner, err := os.ReadFile(filepath.Join(root, "scripts", "mutants.sh"))
	if err != nil {
		t.Fatalf("reading the runner under test: %v", err)
	}
	write(t, filepath.Join(dir, "scripts", "mutants.sh"), string(runner))
	write(t, filepath.Join(dir, "go.mod"), "module markerscratch\n\ngo 1.26\n")
	write(t, filepath.Join(dir, "subject", "probe.txt"), "SOUND\n")

	probe := fmt.Sprintf(`//go:build gate

package probe

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestP01Sound is green at baseline and red under the mutation — the one state the runner may certify —
// and on its way past it records, from INSIDE the runner's own window, whether a live mutation was marked.
func TestP01Sound(t *testing.T) {
	b, err := os.ReadFile("../../subject/probe.txt")
	if err != nil {
		t.Fatalf("reading the subject: %%v", err)
	}
	state := "baseline"
	if strings.TrimSpace(string(b)) != "SOUND" {
		state = "mutated"
	}
	if obs := os.Getenv(%q); obs != "" {
		marker := "unlocatable"
		out, err := exec.Command("git", "rev-parse", "--absolute-git-dir").Output()
		if err == nil {
			marker = "absent"
			if _, err := os.Stat(filepath.Join(strings.TrimSpace(string(out)), "exam-worktree-active")); err == nil {
				marker = "present"
			}
		}
		f, ferr := os.OpenFile(obs, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if ferr == nil {
			fmt.Fprintf(f, "%%s marker=%%s\n", state, marker)
			f.Close()
		}
	}
	if state == "mutated" {
		t.Fatalf("subject is mutated")
	}
}
`, markerObservationEnv)

	write(t, filepath.Join(dir, "gates", "probe", "p01_sound_test.go"), probe)
	write(t, filepath.Join(dir, "gates", "probe", "mutants", "p01-break.sh"),
		"#!/usr/bin/env sh\nset -e\nprintf 'BROKEN\\n' > subject/probe.txt\ngrep -q BROKEN subject/probe.txt\n")
	write(t, filepath.Join(dir, "gates", "probe", "mutants", "p01-break.gate"), "TestP01Sound\n")

	run(t, dir, "git", "init", "--quiet")
	run(t, dir, "git", "config", "user.email", "gate@example.invalid")
	run(t, dir, "git", "config", "user.name", "gate")
	run(t, dir, "git", "add", "-A")
	run(t, dir, "git", "commit", "--quiet", "--no-verify", "-m", "scratch marker harness")
	return dir
}
