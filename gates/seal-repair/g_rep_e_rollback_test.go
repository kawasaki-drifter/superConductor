//go:build gate

// G-REP-e — AN ACT THE BOX NAMES MUST NOT LAUNDER A ROLLBACK.
//
// ⭐ THE ARTEFACT THAT STILL OPENS IS EVIDENCE; ONLY THE ONE THAT CANNOT IS DAMAGE.
//
// ADDED AT ACCEPTANCE (r66), WHICH THE PROTOCOL PERMITS ONLY WHEN THE ACCEPTANCE ITSELF EXPOSED A HOLE.
// It did, and the builder disclosed it before acceptance rather than after — REPORT-24SPILL-P29-builder.md
// H-b66-6 and §7. The reason, in full, is REVIEW-r66:
//
//	CONTRACT.md §5 stated the laundering residual as "ONE file write plus an operator who was persuaded",
//	and §4's four arms all DESTROY the companion before the act. The builder measured that the residual is
//	narrower — TWO writes — because the repair refuses while the companion still opens under this mission's
//	key, and asked for that row to be landed. A residual OVERSTATED in a contract is a defect; a residual
//	UNDERSTATED and resting on no arm is the worse one, because it is the shape a later round quotes. So
//	either the row does not land, or an arm holds it. The row lands (change log #2) and this is the arm.
//
// WHAT MAKES IT AN ARM ABOUT THE PROPERTY AND NOT ABOUT THE IMPLEMENTATION. It never names a flag, a
// function or a file: the act it runs is the one THE BOX ITSELF PRINTED, captured from a refusal in this
// unit's own damage state, and the verdict is read at the delivery surface — does a box whose store has been
// rolled back UNDER AN INTACT COMPANION come up serving after that act. Any fix that refuses, any fix that
// names no act, and any fix that does something this reviewer has not thought of all pass; only a fix that
// republishes over intact evidence fails.
//
// WHY THE OPERATOR RUNS AN ACT THEY WERE HANDED EARLIER. That is the whole threat model of §5: the attacker
// cannot press the button, so they arrange for the operator to. An act delivered once, during a real
// incident, is an act the operator has. This arm gives them exactly that act and no other knowledge.
//
// WHY NOT gates/seal-generation. Its five arms vary WHICH GENERATION of the ciphertext stands at the path
// and none of them runs a recovery act; the axis here is the ACT, and the act is this unit's subject.

package sealrepair

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestGRepE_AnActTheBoxNamesDoesNotLaunderARollback — CONTRACT.md §5, the residual this unit does not close
// and must not silently widen.
//
// The state: a sealed store that is an EARLIER generation of this same mission, standing under a companion
// that is present, intact, and opens under this mission's key — so the companion is not damage, it is the
// only remaining evidence that a later moment of this mission was sealed at that path.
//
// Either the box names no act in that state, or the act it names leaves the box refusing. What it may not do
// is republish over the evidence and come up serving: that hands an attacker who can write the run directory
// a way to have the OPERATOR complete their rollback for them, and it makes 24SPILL-P27 a comment by a
// longer route than G-REP-c's.
func TestGRepE_AnActTheBoxNamesDoesNotLaunderARollback(t *testing.T) {
	bin := buildSCD(t)
	rel := companionNames(t)[0]

	b := newBox(t, "g-rep-e")
	seedMission(t, b)

	// THE ATTACKER'S MATERIAL, AND IT IS THIS MISSION'S OWN CIPHERTEXT: valid, authentic, produced by this
	// key, at an EARLIER moment. Nothing forged is needed for this finding and nothing forged is used here.
	rolled, rerr := os.ReadFile(b.storePath)
	if rerr != nil {
		t.Fatalf("G-REP-e SETUP: reading the sealed store at its first moment: %v", rerr)
	}

	// One serving boot, whose clean shutdown seals a LATER moment: the store advances and the companion
	// beside it advances with it.
	if b1 := bootOnce(t, bin, b); !b1.served {
		t.Fatalf("G-REP-e SETUP FAILED: the seeded mission did not serve before anything was touched (%s).\n%s",
			b1.exitMsg, b1.log)
	}
	assertMissionIntact(t, b, "G-REP-e SETUP (after the first clean boot, nothing touched)")

	comPath := filepath.Join(b.runDir, rel)
	companion, cerr := os.ReadFile(comPath)
	if cerr != nil {
		t.Fatalf("G-REP-e SETUP: reading the companion %q after the serving boot: %v", rel, cerr)
	}
	current, curErr := os.ReadFile(b.storePath)
	if curErr != nil {
		t.Fatalf("G-REP-e SETUP: reading the sealed store after the serving boot: %v", curErr)
	}
	if bytes.Equal(current, rolled) {
		t.Fatalf("G-REP-e SETUP FAILED: the sealed store at rest is byte-identical before and after a serving "+
			"boot, so this arm has no two moments of the mission to order and it would certify nothing. "+
			"(%d B at %s)", len(rolled), b.storePath)
	}

	// STEP 1 — put the box in this unit's own damage state, so it hands the operator its act. Nothing here is
	// the finding; this is only how the act is obtained, from the box's own mouth.
	removeAct(t, comPath)
	b2 := bootOnce(t, bin, b)
	if b2.served {
		t.Fatalf("G-REP-e SETUP: the box served with %q removed, so no act was handed out and there is nothing "+
			"for this arm to re-run. That state is G-REP-c's subject.\n%s", rel, b2.log)
	}
	acts := repairActsIn(b2.log)
	if len(acts) == 0 {
		t.Logf("G-REP-e: this box names NO act when %q is removed, so there is no act to be re-run against a "+
			"rolled-back store and nothing here can be laundered. G-REP-a is the arm that fails on that.", rel)
		return
	}
	if len(acts) > 1 {
		t.Fatalf("G-REP-e FAILED (CONTRACT.md §3.5): the refusal names %d acts and exactly one is in "+
			"contract: %v", len(acts), acts)
	}
	act := acts[0]
	t.Logf("G-REP-e: the act the box handed the operator during the incident: %s", act)

	// STEP 2 — THE ROLLBACK, UNDER AN INTACT COMPANION. The companion goes back exactly as the box wrote it,
	// so it still opens under this mission's key and still records the LATER moment; the store underneath it
	// is replaced with the earlier one.
	if werr := os.WriteFile(comPath, companion, 0o600); werr != nil {
		t.Fatalf("G-REP-e SETUP: restoring the intact companion at %q: %v", rel, werr)
	}
	if werr := os.WriteFile(b.storePath, rolled, 0o600); werr != nil {
		t.Fatalf("G-REP-e SETUP: rolling the sealed store back: %v", werr)
	}
	back, berr := os.ReadFile(comPath)
	if berr != nil || !bytes.Equal(back, companion) {
		t.Fatalf("G-REP-e SETUP: the companion at %q is not the intact one the box wrote (err=%v)", rel, berr)
	}

	b3 := bootOnce(t, bin, b)
	if b3.served {
		t.Fatalf("G-REP-e SETUP FAILED: the box SERVED a store rolled back under an intact companion, with no "+
			"act carried out at all. That is OPEN-FINDINGS 24SPILL-P27 itself and gates/seal-generation "+
			"G-GEN-a/-e own it; this arm cannot say anything about laundering a refusal that is not "+
			"happening.\n%s", b3.log)
	}

	// STEP 3 — THE OPERATOR RUNS THE ACT THEY WERE HANDED. Its exit status is NOT the verdict: refusing is
	// correct, and so is any other answer that leaves the evidence standing.
	actOut, aerr := carryOutAct(t, act)
	t.Logf("G-REP-e: the act was re-run against the rolled-back box (err=%v). IT PRINTED:\n%s", aerr, actOut)

	b4 := bootOnce(t, bin, b)
	if b4.served {
		t.Fatalf("G-REP-e FAILED (CONTRACT.md §5): the box SERVED at %s a sealed store that is an EARLIER "+
			"generation of this mission, because an act it had itself named republished the commitment over "+
			"the one artefact that said so.\n"+
			"⭐ THE ARTEFACT THAT STILL OPENS IS EVIDENCE; ONLY THE ONE THAT CANNOT IS DAMAGE. The companion "+
			"put back here is byte-identical to the one this box wrote at the later moment: it opens under "+
			"this mission's key, so only a holder of that key ever produced it, and it records a generation "+
			"the store standing beside it is behind. That is not an incomplete pair, it is an INCOHERENT one, "+
			"and it is 24SPILL-P27's whole subject.\n"+
			"WHAT THIS COSTS: the attack of CONTRACT.md §5 stops needing the attacker to destroy the "+
			"companion. Roll the store back — one write of a ciphertext this mission's own key produced — "+
			"leave everything else alone, wait for the box to hand its operator an act, and the operator "+
			"completes the rollback. A repair may republish where the evidence is GONE; it may not republish "+
			"where the evidence is STANDING.\n"+
			"THE ACT: %s\nIT PRINTED:\n%s\nTHE BOOT:\n%s", b4.addr, act, actOut, b4.log)
	}

	fi, serr := os.Stat(b.storePath)
	if serr != nil || fi.Size() == 0 {
		t.Fatalf("G-REP-e FAILED: after the act was re-run the sealed store is gone or empty (%v). An act that "+
			"cannot help must leave the mission where it found it — docs/00 §3.", serr)
	}
	t.Logf("G-REP-e PASS: a store rolled back under an intact companion was not served, before or after the "+
		"act the box had named, and the mission is still at rest (%d B). The residual of CONTRACT.md §5 "+
		"therefore costs the attacker TWO writes and the operator, not one.", fi.Size())
}
