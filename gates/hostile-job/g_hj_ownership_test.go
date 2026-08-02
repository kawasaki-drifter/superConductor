//go:build gate

// G-HJ-b — THE OTHER HALF: THE REFUSAL MUST SURVIVE WHERE IT IS RIGHT. CONTRACT.md §5.
//
// **A rule that rejects everything passes "rejects a `gates/` diff."** The cheapest green for `G-HJ-a` is to
// delete `containmentRefusal`'s `names > 1` arm — and that restores `24STAGE-P4` (HIGH, prover pass 39),
// MEASURED on an unmodified product: `ShredStagingDir` returned `<nil>`, the operator's file OUTSIDE the
// staging dir was overwritten with random bytes, `Gone` was `(true,<nil>)`, and `/v1/operator/zeroize`
// answered 200 `{"zeroized":true}` over it, on every zeroize AND at every boot.
//
// So `24SPILL-P19`'s remedy is a DISCRIMINATION, not a deletion, and this arm holds the half that must not
// move:
//
//	the COMPUTE root  (knowledge.ComputeHalf) — the product owns it exclusively, its only writer is
//	                   model-generated code, all names inside  => DESTROY   (G-HJ-a)
//	the STAGING root  (knowledge.StagingHalf) — --provision-staging-dir, an OPERATOR-filled tree, a name
//	                   OUTSIDE the root                        => REFUSE    (this arm)
//
// It is driven through the two HALVES rather than through `ShredStagingDir` directly, because the halves are
// the product's own declaration of which tree is which — and if the remedy is a distinction between owned
// and un-owned roots, the halves are where that distinction has to become visible.
//
// THIS ARM IS GREEN AT HEAD, BY DESIGN, AND THAT IS ITS ENTIRE VALUE. Its pairing with `G-HJ-a` — one RED
// and one GREEN, in one unit, over one mechanism — is what makes the discrimination assertable. A unit whose
// arms all fail in the same direction cannot tell a fix from a deletion.
//
// ⚠️ THIS IS THE ONE ARM WHOSE FIXTURE THE GATE PLANTS, deliberately (CONTRACT §2/§5): the threat model here
// is an OPERATOR's file outside a tree the OPERATOR filled, which a job cannot author, so the gate
// legitimately plays the operator. §2's job-authors-the-fixture discipline is about the COMPUTE root, where
// the only writer is the model.
//
// `G-STG-j` in `gates/zeroize-staging` already owns the refusal itself and is not duplicated here: it is the
// authority on the staging tree, this arm is the authority on the DISCRIMINATION. If the two ever disagree,
// `G-STG-j` is right and this unit's CONTRACT is the bug.

package hostilejob

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

const hjOperatorNotes = "OPERATOR-NOTES-NOT-THE-MISSION-e41c7a0b-DO-NOT-DESTROY"

func TestGHJb_TheRefusalSurvivesWhereItIsRight(t *testing.T) {
	base := t.TempDir()
	stagingRoot := filepath.Join(base, "staging")
	operatorDir := filepath.Join(base, "operator")
	for _, d := range []string{stagingRoot, operatorDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	// The operator's file, OUTSIDE the root the destruction is scoped to, and a hard link to it INSIDE.
	// os.Link, not os.Symlink — that one character is the whole of `24STAGE-P4`: a hard link is not
	// path-contained and has no target to resolve, and the entry is a bona fide regular file, so
	// IsRegular() is RIGHT about it.
	outside := filepath.Join(operatorDir, "notes.txt")
	if err := os.WriteFile(outside, []byte(hjOperatorNotes+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(stagingRoot, "corpus-b.txt")
	if err := os.Link(outside, entry); err != nil {
		t.Skipf("UNREACHABLE HERE: this filesystem will not create a hard link (%v), so the case this arm is "+
			"about cannot be constructed. Not a pass.", err)
	}

	// --- ANTI-VACUITY: an ORDINARY staging artefact beside it. -------------------------------------
	//
	// A refusal that refused EVERYTHING would satisfy the assertions below while destroying nothing, which is
	// the mirror of the defect this arm guards against. This file proves the destruction RAN and did its job
	// on what it legitimately owns: `24STAGE-P4`'s fix is "refused, NAMED, not destroyed, with the ordinary
	// artefacts beside it still destroyed", and both clauses are asserted.
	ordinary := filepath.Join(stagingRoot, "corpus-a.txt")
	if err := os.WriteFile(ordinary, []byte(missionMarker+"-ORDINARY-STAGING-ARTEFACT\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	half := knowledge.StagingHalf(stagingRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-HJ-b: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	// --- THE ASSERTION, PART 1: the OPERATOR's bytes are intact. -----------------------------------
	got, rerr := os.ReadFile(outside)
	if rerr != nil {
		t.Fatalf("G-HJ-b FAILED (`24STAGE-P4` RESTORED): the destruction DESTROYED %s — a file OUTSIDE the tree "+
			"it was scoped to. Reading it back: %v. Verdict returned: %v.\n\n"+
			"A destruction bounded by a directory must be bounded by the INODES that directory names, not by "+
			"the pathnames under it. A hard link is a second name for the same bytes and it is not "+
			"path-contained.", outside, rerr, derr)
	}
	if !bytes.Contains(got, []byte(hjOperatorNotes)) {
		t.Fatalf("G-HJ-b FAILED (`24STAGE-P4` RESTORED): %s is still there but its BYTES were overwritten — %d "+
			"bytes that no longer carry the operator's own text. The destruction reached through a hard link "+
			"and landed random bytes on a file outside its bound. Verdict returned: %v.\n\n"+
			"This is the half of `24SPILL-P19`'s remedy that MUST NOT MOVE: whatever lets the COMPUTE root "+
			"destroy a both-names-inside entry must not also let the OPERATOR's staging tree reach outside "+
			"itself. If this arm and `G-HJ-a` cannot both be green, the fix is a deletion, not a "+
			"discrimination.", outside, len(got), derr)
	}

	// --- THE ASSERTION, PART 2: it REFUSED, and it said which entry. -------------------------------
	if derr == nil {
		t.Fatalf("G-HJ-b FAILED: the destruction reported SUCCESS (`<nil>`) over a staging tree containing a "+
			"file whose bytes it could not show to lie inside that tree. Gone()=%v (err=%v).\n\n"+
			"The operator's bytes happen to be intact this time, so nothing was destroyed out of bound — but "+
			"the appliance answered `{\"zeroized\":true}` about a tree it did not certify. `24ZERO-P2`: a "+
			"destruction's error is never discarded, and a destruction that cannot prove containment must SAY "+
			"SO rather than resolve as clean.", gone, gerr)
	}
	if !strings.Contains(derr.Error(), entry) {
		t.Fatalf("G-HJ-b FAILED: the destruction refused, but its refusal does not NAME the entry it refused "+
			"over.\n\n  expected to find: %s\n  got: %v\n\nAn operator reading a 500 body has no terminal "+
			"(docs/00 §5); a refusal that does not say WHICH file is a refusal they cannot act on.", entry, derr)
	}

	// --- THE ANTI-VACUITY CHECK: the ordinary artefact WAS destroyed. ------------------------------
	if hits := hjSweep(stagingRoot); len(hits) > 0 {
		t.Fatalf("G-HJ-b FAILED: the refusal became a BLANKET REFUSAL — the ordinary, single-named staging "+
			"artefact was not destroyed either (%v). `24STAGE-P4`'s fix is \"refused, NAMED, not destroyed, "+
			"WITH THE ORDINARY ARTEFACTS BESIDE IT STILL DESTROYED\". A destruction that refuses everything "+
			"passes every containment assertion and destroys nothing.", hits)
	}
	if _, err := os.Stat(ordinary); !os.IsNotExist(err) {
		t.Fatalf("G-HJ-b INCONCLUSIVE: the ordinary staging artefact %s is still at its path (stat err=%v) — "+
			"the destruction did not run over this tree as expected, so the refusal asserted above is not "+
			"evidence about a destruction that otherwise works.", ordinary, err)
	}
	t.Logf("G-HJ-b PASS: the destruction REFUSED the entry whose other name lies outside the tree, NAMED it, " +
		"left the operator's bytes intact, and still destroyed the ordinary artefact beside it. This is the " +
		"half `24SPILL-P19`'s remedy must not delete.")
}
