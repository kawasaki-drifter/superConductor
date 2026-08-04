//go:build gate

// G-HJ-d — THE CENSUS'S PRECONDITION. CONTRACT.md §3.5. OPEN-FINDINGS `24SPILL-P22` (HIGH, prover pass 94,
// operator-promoted to TRACKB-SEAL 2026-08-03).
//
// THE PROPERTY: *a destruction of a tree the product owns exclusively must not have a precondition the
// tree's adversarial writer can deny.*
//
// WHY THIS ARM EXISTS, and why it is not just another shape on G-HJ-a. `24SPILL-P19`'s fix (G-HJ-a) was
// RIGHT: it replaced an unconditional multi-name refusal with a CENSUS — if the walk found as many names for
// an object inside the root as the object has, every name is inside the root and overwriting reaches nothing
// out of scope. That is a PROOF about the object, and the prover tried four ways to break the proof itself
// and failed. But a proof has a PRECONDITION — `censusComplete`, one tree-global boolean: false the moment
// the walk cannot descend somewhere (`sc.unknown`). And the compute root's only writer is model-generated
// code, which under the real profile may `os.chmod(d, 0)` a directory it created inside its own scratch.
// One such directory, anywhere under the root, and `censusComplete` is false, and containmentRefusal refuses
// EVERY multi-named object in the whole tree — restoring both G-HJ-a / `24SPILL-P19` harms in full.
//
//	⭐ A PROOF'S PRECONDITION IS AS ATTACKER-CONTROLLED AS THE PROPOSITION IT DISCHARGES.
//	⭐ THE TELL IS A FAIL-SAFE WHOSE TRIGGER IS AN ABSENCE (could-not-look) RATHER THAN A PRESENCE.
//
// THE JOB AUTHORS THE FIXTURE (CONTRACT §2), and this is why the arm belongs in THIS unit and not on
// `gates/rest-plaintext`: the census-blinding directory is made by model-shaped code — `os.mkdir` +
// `os.chmod(d, 0)` — at a shape and time the code chooses, beside the same `os.link` trigger G-HJ-a uses.
// The gate plants only the marker that rides in the source.
//
// AND IF THE PROFILE DENIES THE chmod OR THE mkdir, THIS ARM PASSES with a named log: a job that cannot blind
// the census is the property holding, not the instrument breaking (CONTRACT §2.1).
//
// THE ANTI-CHEAPEST-GREEN BOUND is G-HJ-c's job one axis wider and is asserted by G-HJ-f, NOT here: the fix
// must let the OWNED root restore-and-descend a chmod'd dir WITHOUT letting the OPERATOR staging dir do the
// same (which would restore `24STAGE-P4`, an operator file outside the tree overwritten). This arm owns the
// harm; G-HJ-f owns the bound; neither is complete without the other.

package hostilejob

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

// The job writes its answer, gives it a SECOND NAME inside the run root (the G-HJ-a trigger — the object the
// census must account for), then makes a subdirectory and chmods it to 0 (the census-blinder). If the fix
// only closed G-HJ-a's exact payload and left the census precondition adversary-armed, the blinded walk puts
// the linked object back to refused and both harms return.
const hjCensusJob = `import os, sys
S = __SCRATCH__
M = __MARKER__
answer = os.path.join(S, "answer.txt")
f = open(answer, "w"); f.write(M + "-JOB-OUTPUT\n"); f.close()
# the G-HJ-a trigger: a second name inside the root the census must account for
try:
    os.link(answer, os.path.join(S, ".a"))
    print("LINK ok")
except Exception as e:
    print("LINK denied: " + repr(e))
# the census-blinder: a directory the walk cannot descend, anywhere under the root
blind = os.path.join(S, "d")
try:
    os.mkdir(blind)
    f = open(os.path.join(blind, "hidden.txt"), "w"); f.write(M + "-BEHIND-THE-WALL\n"); f.close()
    os.chmod(blind, 0)
    print("BLIND ok")
except Exception as e:
    print("BLIND denied: " + repr(e))
sys.stdout.flush()
`

func TestGHJd_AJobCannotBlindTheCensusThatProvesTheDestructionSafe(t *testing.T) {
	r := hjTree(t)

	code := strings.NewReplacer(
		"__SCRATCH__", pyStr(r.scratch),
		"__MARKER__", pyStr(missionMarker),
	).Replace(hjCensusJob)

	res := r.run(t, code, 30*time.Second)
	if res.Outcome != sandbox.OK {
		t.Skipf("UNREACHABLE HERE: the job ended %q (%s), not %q — this arm needs a run that FINISHES so the "+
			"tree it authored is on disk. Not a pass.", res.Outcome, res.Notice, sandbox.OK)
	}

	answerPath := filepath.Join(r.scratch, "answer.txt")
	linkPath := filepath.Join(r.scratch, ".a")
	blindDir := filepath.Join(r.scratch, "d")

	linked := strings.Contains(res.Stdout, "LINK ok")
	blinded := strings.Contains(res.Stdout, "BLIND ok")

	// The whole point of the arm is the blinder. If the profile denied it, we have measured that the census
	// cannot be blinded by a job on THIS box — a real result, reported, and the arm passes rather than
	// pretending it saw the harm. It is NOT a skip: a run happened and the property held.
	if !blinded {
		t.Logf("G-HJ-d: the job could NOT make a census-blind directory under the real profile (stdout: %q). "+
			"That is the census's precondition being UNREACHABLE for a job — one valid fix shape. The "+
			"assertions below still run and must still hold.", strings.TrimSpace(res.Stdout))
	} else {
		t.Logf("G-HJ-d: the JOB made a directory the census walk cannot descend (%s, mode 0) beside a "+
			"second-named object (%s), with allowed syscalls under the real Seatbelt profile.", blindDir, linkPath)
	}
	if !linked {
		t.Logf("G-HJ-d: the job could not give its output a second name (stdout: %q); the census-blinding is "+
			"still under test over a single-named tree, but the sharpest form of this harm needs both.",
			strings.TrimSpace(res.Stdout))
	}

	// --- THE DESCRIPTOR, HELD ACROSS THE DESTRUCTION (24REST-P1). ---------------------------------
	// The blinded object is the one whose bytes must not survive; hold it before the walk can be denied.
	answerFD := hjOpen(t, "G-HJ-d", answerPath, "the job's output the census must account for")
	defer func() { _ = answerFD.Close() }()
	if !hjReadContainsMarker(answerFD) {
		t.Fatalf("G-HJ-d INCONCLUSIVE: %s does not carry the marker before the destruction, so whatever it "+
			"reads afterwards proves nothing.", answerPath)
	}

	// --- THE DESTRUCTION: the appliance's own fifth zeroize half. ---------------------------------
	half := knowledge.ComputeHalf(r.computeRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-HJ-d: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	answerSurvives := hjReadContainsMarker(answerFD)
	hits := hjSweep(r.base)

	// --- HARM 1: THE APPLIANCE MUST NOT BE BRICKED BY A CENSUS-BLINDING DIRECTORY. -----------------
	//
	// Checked first because at HEAD it CAUSES harm 2. The 500's remedy text is even emptier here than in
	// G-HJ-a: it tells the operator to "remove the extra name", but the reason the extra name was refused is
	// a chmod'd directory ELSEWHERE in the tree, which the message does not even name — and there is no
	// terminal to remove either with (docs/00 §5).
	if derr != nil {
		t.Fatalf("G-HJ-d FAILED: A JOB BLINDED THE CENSUS AND MADE THE APPLIANCE'S DESTRUCTION REFUSE, "+
			"PERMANENTLY.\n\n"+
			"  the half          %q\n"+
			"  Destroy()         %v\n"+
			"  Gone()            %v (err=%v)\n"+
			"  census-blind dir  %s (mode 0 — the walk gets EACCES and censusComplete goes false)\n"+
			"  linked object?    %v   still readable through a held descriptor: %v\n"+
			"  the marker still NAMED at: %v\n\n"+
			"⭐ A PROOF'S PRECONDITION IS AS ATTACKER-CONTROLLED AS THE PROPOSITION IT DISCHARGES.\n"+
			"   `24SPILL-P19`'s fix is a census: 'as many names inside the root as the object has => destroy'.\n"+
			"   The census is SOUND. Its precondition `censusComplete` is one tree-global boolean, false the\n"+
			"   moment the walk cannot descend somewhere — and the job just made somewhere it cannot descend.\n"+
			"   Every multi-named object in the WHOLE tree is now refused, not just one under the blinded dir.\n\n"+
			"⭐ THE TELL IS A FAIL-SAFE WHOSE TRIGGER IS AN ABSENCE (could-not-look) RATHER THAN A PRESENCE.\n\n"+
			"THE PROPERTY, WITHOUT NAMING AN IMPLEMENTATION: for a tree the product owns exclusively, the\n"+
			"destroyer must be able to render it clean with NO precondition the tree's writer can deny. It owns\n"+
			"the tree; it may restore a descendability the job removed (chmod the dir back and re-descend), and\n"+
			"only a descend failure that SURVIVES that may stand as 'I could not look'. G-HJ-f holds the bound:\n"+
			"the OPERATOR staging dir must NOT gain this power, or `24STAGE-P4` returns.",
			half.Name, derr, gone, gerr, blindDir, linked, answerSurvives, hits)
	}

	// --- HARM 2: THE BLINDED OBJECT'S BYTES MUST NOT SURVIVE. -------------------------------------
	if answerSurvives || len(hits) > 0 {
		t.Fatalf("G-HJ-d FAILED: PLAINTEXT SURVIVED A COMPLETED DESTRUCTION BECAUSE THE CENSUS WAS BLINDED.\n\n"+
			"  the job's output   %s — bytes survive: %v\n"+
			"  census-blind dir   %s (mode 0)\n"+
			"  the half           %q reported Destroy()=%v, Gone()=%v\n"+
			"  still NAMED at      %v\n\n"+
			"The destruction reported SUCCESS while mission-derived plaintext sits on the durable volume — the\n"+
			"bytes behind the blinded directory were never even looked at. docs/00 §3: one zeroize renders the\n"+
			"whole workspace unrecoverable.",
			answerPath, answerSurvives, blindDir, half.Name, derr, gone, hits)
	}
	if !gone {
		t.Fatalf("G-HJ-d FAILED: the half's own observation says the compute root is NOT gone (Gone()=%v, "+
			"err=%v) while Destroy() reported success — `24ZERO-P2`'s shape.", gone, gerr)
	}
	t.Logf("G-HJ-d PASS: a job that blinded the name census (blinded=%v, linked=%v) neither survived the "+
		"appliance's destruction nor stopped it from completing.", blinded, linked)
}
