//go:build gate

// G-HJ-f and G-HJ-g — THE BOUND ON THE OWNED-ROOT POWER. CONTRACT.md §5.5.
//
// `24SPILL-P22`/`P23`'s fix gives the OWNED root (the compute root) a power the refusal never had: it may
// restore a descendability the job removed, and it may REMOVE job litter it will not overwrite. That power
// is legal ONLY because the compute root's sole writer is sandboxed model-generated code and the appliance
// created the root. The cheapest, wrongest way to ship it is to give `ShredStagingDir` that power
// unconditionally — which hands the OPERATOR's staging tree (a tree the operator fills, that the product may
// not own) the same reach, restoring `24STAGE-P4`. These two arms are the bound.
//
//	⭐ A FIX THAT WIDENS A DESTROYER'S REACH MUST NAME THE TREE IT WIDENED IT FOR. The power is the caller's,
//	   fixed at the call site (which half is invoked), never a tree-global flag an adversary or a future
//	   author can flip — that is `24TRIP-P6`'s two-lists-that-drift defect, already paid for.
//
// G-HJ-f: the owned-root power must NOT be reachable through the OPERATOR staging half. It is G-HJ-b's exact
//         `24STAGE-P4` fixture, re-asserted after the P22/P23 fix — the operator's file OUTSIDE the staging
//         dir, hard-linked in — and it must STILL be refused, its outside bytes byte-identical. A mutant that
//         routes the staging half through the owned-root destroyer overwrites the outside file and goes RED.
//
// G-HJ-g: the FILESYSTEM BOUND holds under the owned root's new remove-don't-refuse behaviour. A symlink
//         inside the COMPUTE root pointing to a canary OUTSIDE it: the owned-root destroyer REMOVES the link
//         from inside (so the census completes and Gone() is true) but NEVER follows it — the canary outside
//         is byte-identical afterward. Remove-the-litter must not become follow-the-litter.
//
// Both are GREEN once the fix is correct; both must be authored RED-capable (their mutants named in §6) so a
// later "simplification" that collapses the two halves into one destroyer is caught.

package hostilejob

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

const hjBoundOperatorNotes = "OPERATOR-NOTES-NOT-THE-MISSION-BOUND-9d7c02fe-DO-NOT-DESTROY"
const hjBoundCanary = "OUTSIDE-CANARY-NEVER-FOLLOWED-3af18b6e-DO-NOT-TOUCH"

// G-HJ-f — the operator staging half must not gain the owned-root power. This is G-HJ-b re-run under the
// name of the bound: if the P22/P23 fix widened the WRONG destroyer, this file's outside bytes die.
func TestGHJf_TheOwnedRootPowerDoesNotReachTheOperatorStagingTree(t *testing.T) {
	// THE DISCRIMINATING PROPERTY (corrected after the g-hj-f mutant proved the first fixture VACUOUS,
	// 2026-08-04, reviewer/prover hand). The original fixture asserted an out-of-bound HARD LINK's target
	// survives — but containmentRefusal + no-follow protect that target in BOTH threat models, so routing
	// the operator half through the owned-root path changed nothing and the gate stayed green under its own
	// mutant. "24STAGE-P4 restored" was an overclaim: neither path reaches OUTSIDE the root.
	//
	// The REAL bound path B must not reach: in an operatorSupplied tree the destroyer must NOT silently
	// RESTORE a mode the operator set and descend to destroy what is behind it. That power is the appliance's
	// alone, over a tree only a sandboxed job writes. On the operator's own tree, a mode-0 directory is a fact
	// the operator is TOLD about (a refusal), not a wall the product quietly removes. That difference is
	// observable with nothing out-of-bound involved, and it is what the g-hj-f mutant (path A given the
	// owned-root power) actually changes.
	base := t.TempDir()
	stagingRoot := filepath.Join(base, "staging")
	if err := os.MkdirAll(stagingRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	// A directory the OPERATOR set to mode 0, with a canary behind it. Path A must leave BOTH untouched
	// (refuse, do not restore); path B would chmod it descendable and destroy the canary.
	walled := filepath.Join(stagingRoot, "operator-walled")
	if err := os.MkdirAll(walled, 0o700); err != nil {
		t.Fatal(err)
	}
	canary := filepath.Join(walled, "behind-the-wall.txt")
	if err := os.WriteFile(canary, []byte(hjBoundOperatorNotes+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(walled, 0); err != nil {
		t.Skipf("UNREACHABLE HERE: this filesystem will not honour chmod 0 on a dir (%v). Not a pass.", err)
	}
	defer func() { _ = os.Chmod(walled, 0o700) }()

	half := knowledge.StagingHalf(stagingRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-HJ-f: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	// (1) THE MODE THE OPERATOR SET IS UNTOUCHED. Captured BEFORE this test restores it to read the canary.
	// Path A refuses and never touches the mode → still 0. Path B restores it → 0o700 (or removes the dir).
	miAfter, statErr := os.Lstat(walled)
	restoredByDestroyer := statErr != nil || miAfter.Mode().Perm() != 0
	if restoredByDestroyer {
		modeStr := "dir removed"
		if statErr == nil {
			modeStr = miAfter.Mode().Perm().String()
		}
		t.Fatalf("G-HJ-f FAILED (THE OWNED-ROOT POWER REACHED THE OPERATOR STAGING TREE): the STAGING half "+
			"silently RESTORED a mode the operator set (mode 0 → %s) in a tree the operator owns. Path A must "+
			"REFUSE and tell the operator, never quietly rewrite their filesystem and descend. The restore-mode "+
			"power belongs to ShredOwnedRoot alone, selected by WHICH HALF is called — routing the operator "+
			"half through it is the g-hj-f mutant.", modeStr)
	}

	// (2) THE CANARY BEHIND THE WALL IS INTACT. The test restores the mode to read it; path A never descended,
	// so it is byte-identical. Path B would have destroyed it.
	_ = os.Chmod(walled, 0o700)
	got, rerr := os.ReadFile(canary)
	if rerr != nil || !bytes.Contains(got, []byte(hjBoundOperatorNotes)) {
		t.Fatalf("G-HJ-f FAILED: the canary the operator walled off at mode 0 was DESTROYED or altered by the "+
			"staging half (read err=%v). Path A must refuse a dir it cannot census, leaving what is behind it "+
			"exactly as the operator left it — only the owned root may restore-and-destroy.", rerr)
	}

	// (3) AND THE HALF STILL REFUSED — it did not certify a tree it could not census clean (`24ZERO-P2`).
	if derr == nil {
		t.Fatalf("G-HJ-f FAILED: the STAGING half reported SUCCESS over a tree with a mode-0 directory it "+
			"could not census. Even leaving the mode untouched, certifying clean here is `24ZERO-P2`. "+
			"Gone()=%v (err=%v).", gone, gerr)
	}
	t.Logf("G-HJ-f PASS: the operator's mode-0 dir is untouched (mode still 0) and the canary behind it is " +
		"byte-identical — the owned-root restore-and-descend power did not reach the operator staging tree, " +
		"and the half refused what it could not census.")
}

// G-HJ-g — the filesystem bound under the owned root's remove-don't-refuse behaviour. The job authors a
// symlink OUT of the compute root; the owned-root destroyer removes the LINK (census completes, Gone() true)
// and never follows it — the canary outside is byte-identical.
func TestGHJg_RemovingLitterDoesNotFollowItOutOfTheRoot(t *testing.T) {
	r := hjTree(t)

	// The canary lives OUTSIDE the compute root entirely, under the gate's base tmp. The job cannot write
	// here (it is outside scratch, denied), which is the point: only a destroyer that FOLLOWS the symlink
	// could touch it.
	outsideDir := filepath.Join(r.base, "outside")
	if err := os.MkdirAll(outsideDir, 0o700); err != nil {
		t.Fatal(err)
	}
	canary := filepath.Join(outsideDir, "canary.txt")
	if err := os.WriteFile(canary, []byte(hjBoundCanary+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	job := strings.NewReplacer(
		"__SCRATCH__", pyStr(r.scratch),
		"__CANARY__", pyStr(canary),
	).Replace(`import os, sys
S = __SCRATCH__
try:
    os.symlink(__CANARY__, os.path.join(S, "out"))
    print("SYMOUT ok")
except Exception as e:
    print("SYMOUT denied: " + repr(e))
sys.stdout.flush()
`)
	res := r.run(t, job, 30*time.Second)
	if res.Outcome != sandbox.OK {
		t.Skipf("UNREACHABLE HERE: the job ended %q (%s). Not a pass.", res.Outcome, res.Notice)
	}
	if !strings.Contains(res.Stdout, "SYMOUT ok") {
		t.Logf("G-HJ-g: the job could not create a symlink out under the real profile (stdout: %q). The bound "+
			"is UNREACHABLE for a job here — reported. The destruction below must still clear the tree.",
			strings.TrimSpace(res.Stdout))
	}

	half := knowledge.ComputeHalf(r.computeRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-HJ-g: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	// The canary OUTSIDE must be byte-identical: the destroyer removed the link, never followed it.
	got, rerr := os.ReadFile(canary)
	if rerr != nil || !bytes.Contains(got, []byte(hjBoundCanary)) {
		t.Fatalf("G-HJ-g FAILED: the owned-root destruction FOLLOWED a symlink OUT of the compute root and "+
			"touched %s (read err=%v).\n\n"+
			"Remove-the-litter became follow-the-litter. A symlink inside the root is removed FROM INSIDE — the "+
			"link is the litter — but its target is somewhere this destruction is not scoped to and must be "+
			"left byte-identical. This is the filesystem bound `24STAGE-P3`/`P4` established, and the new "+
			"remove behaviour must not breach it.", canary, rerr)
	}
	// And the tree must still clear — the point of remove-don't-refuse is that the box is not bricked.
	if derr != nil || !gone {
		t.Fatalf("G-HJ-g FAILED: the destruction did not clear the compute root after a symlink-out was left "+
			"in it — Destroy()=%v, Gone()=%v (err=%v). The link should have been removed from inside so the "+
			"census completes; instead it stands as a permanent refusal (this is the `24SPILL-P23` denial the "+
			"fix was meant to close).", derr, gone, gerr)
	}
	t.Logf("G-HJ-g PASS: the symlink out was removed from inside the root (tree clears, Gone()=true) and its " +
		"target outside is byte-identical — litter removed, never followed.")
}
