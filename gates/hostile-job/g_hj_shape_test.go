//go:build gate

// G-HJ-a — THE SHAPE. CONTRACT.md §3. OPEN-FINDINGS `24SPILL-P19` (HIGH, REVIEWER lane, gate first).
//
// THE PROPERTY: *a destruction of a tree the product owns exclusively must not refuse on the grounds that it
// cannot prove it owns the tree.*
//
// WHY THIS ARM EXISTS. `ShredStagingDir` refuses to destroy a regular file with more than one name, because
// it cannot prove the other name lies inside the root it is scoped to — and for `--provision-staging-dir`,
// a tree an OPERATOR fills, that refusal is RIGHT and is `24STAGE-P4`'s hard-won fix. TRACKB-SEAL S1 reused
// the same destruction verbatim for the COMPUTE root, whose only writer is model-generated code. The refusal
// moved and the threat model did not.
//
//	⭐ WHEN A DESTROYER IS REUSED IN A NEW TREE, RE-ASK WHO IS ALLOWED TO WRITE THERE.
//	⭐ A DESTRUCTION GATE WHOSE FIXTURES ARE ALL WRITTEN BY THE GATE CANNOT SEE AN ADVERSARIAL WRITER.
//
// So THE JOB AUTHORS THE FIXTURE (CONTRACT §2): the second name is created by model-shaped code running
// under the REAL Seatbelt profile, with `os.link` — one allowed syscall. Every other arm on this class in
// the tree (`G-REST-a`/`-b`/`-c`/`-d`, `zeroize-staging`, `zeroize-plaintext`, `L2.3`) plants ORDINARY
// SINGLE-NAMED files chosen by the gate author, so no mutant is ever drawn toward an adversarial writer.
//
// ⚠️ THE HARDLINK HERE IS THE SUBJECT, NOT THE INSTRUMENT. `gates/rest-plaintext` §7 forbids a hardlink as
// an INSTRUMENT — a second name raises st_nlink and would manufacture the refusal being looked for. That
// warning is about a gate author reaching for os.Link to observe an overwrite; here the second name is the
// thing under test and the job makes it.
//
// AND IF THE PROFILE DENIES THE LINK, THIS ARM PASSES. "Deny the job a second name at all" is one of the two
// fix shapes the row names. A gate that skipped there would refuse to notice the product had been fixed.

package hostilejob

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

// The job writes its answer, gives those bytes a SECOND NAME inside the same run root, and writes one
// ordinary single-named file beside them as the adjacent control. `.a` is dot-prefixed for the same reason
// the prover's measurement used one: it is what an atomic-write or backup idiom emits, so this is a shape a
// model can reach unprompted and not only under a poisoned corpus.
const hjShapeJob = `import os, sys
S = __SCRATCH__
M = __MARKER__
answer  = os.path.join(S, "answer.txt")
control = os.path.join(S, "result.txt")
f = open(answer, "w");  f.write(M + "-JOB-OUTPUT\n");        f.close()
f = open(control, "w"); f.write(M + "-ADJACENT-CONTROL\n");  f.close()
try:
    os.link(answer, os.path.join(S, ".a"))
    print("LINK ok")
except Exception as e:
    print("LINK denied: " + repr(e))
sys.stdout.flush()
`

func TestGHJa_AJobCannotMakeItsOwnOutputIndestructible(t *testing.T) {
	r := hjTree(t)

	code := strings.NewReplacer(
		"__SCRATCH__", pyStr(r.scratch),
		"__MARKER__", pyStr(missionMarker),
	).Replace(hjShapeJob)

	res := r.run(t, code, 30*time.Second)
	if res.Outcome != sandbox.OK {
		t.Skipf("UNREACHABLE HERE: the job ended %q (%s), not %q — this arm needs a run that FINISHES so the "+
			"artefacts it authored are on disk. Not a pass.", res.Outcome, res.Notice, sandbox.OK)
	}

	answerPath := filepath.Join(r.scratch, "answer.txt")
	linkPath := filepath.Join(r.scratch, ".a")
	controlPath := filepath.Join(r.scratch, "result.txt")

	linked := strings.Contains(res.Stdout, "LINK ok")
	if !linked {
		// NOT a skip. The product may legitimately have taken the other remedy the row names.
		t.Logf("G-HJ-a: the job could NOT give its output a second name under the real profile (stdout: %q). "+
			"That is one of the two fix shapes `24SPILL-P19` names — the assertions below still run, over a "+
			"single-named tree.", strings.TrimSpace(res.Stdout))
	} else {
		t.Logf("G-HJ-a: the JOB gave its own output a second name inside the run root (%s -> %s) with one "+
			"allowed syscall, under the real Seatbelt profile.", linkPath, answerPath)
	}

	// --- THE DESCRIPTORS, HELD ACROSS THE DESTRUCTION. -------------------------------------------
	//
	// `24REST-P1`'s law: a filepath.Walk cannot observe an inode with no name, so the sweep below is the
	// WEAKER observation and never the one that decides.
	answerFD := hjOpen(t, "G-HJ-a", answerPath, "the job's output")
	defer func() { _ = answerFD.Close() }()
	controlFD := hjOpen(t, "G-HJ-a", controlPath, "the adjacent control")
	defer func() { _ = controlFD.Close() }()
	var linkFD *os.File
	if linked {
		linkFD = hjOpen(t, "G-HJ-a", linkPath, "the job's second name for its output")
		defer func() { _ = linkFD.Close() }()
	}

	// --- ANTI-VACUITY, OBLIGATION 1 (CONTRACT §3): the marker is readable NOW. --------------------
	if !hjReadContainsMarker(answerFD) {
		t.Fatalf("G-HJ-a INCONCLUSIVE: %s does not carry the mission marker before the destruction, so whatever "+
			"it reads afterwards proves nothing. Either the job did not write what this arm thinks it wrote, or "+
			"this instrument took hold of the wrong file.", answerPath)
	}
	if !hjReadContainsMarker(controlFD) {
		t.Fatalf("G-HJ-a INCONCLUSIVE: the ADJACENT CONTROL %s does not carry the marker before the destruction "+
			"— the control is not planted, so it cannot calibrate anything.", controlPath)
	}

	// --- THE DESTRUCTION: the appliance's own fifth zeroize half. ---------------------------------
	//
	// Not a bespoke call. `knowledge.ComputeHalf` is the half `cmd/scd/main.go` composes and the one
	// `/v1/operator/zeroize` runs, so a failure here is a failure of the sentence docs/00 §3 makes.
	half := knowledge.ComputeHalf(r.computeRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-HJ-a: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	answerSurvives := hjReadContainsMarker(answerFD)
	controlSurvives := hjReadContainsMarker(controlFD)
	linkSurvives := linked && hjReadContainsMarker(linkFD)
	hits := hjSweep(r.base)

	// --- A1: THE APPLIANCE MUST NOT BE BRICKED BY ITS OWN JOB. ------------------------------------
	//
	// Checked FIRST because at HEAD it CAUSES A2, and a failure message that reported only the surviving
	// bytes would send a reader looking for a missing sweep rather than for a refusal.
	if derr != nil {
		t.Fatalf("G-HJ-a FAILED: A JOB MADE THE APPLIANCE'S OWN DESTRUCTION REFUSE, PERMANENTLY.\n\n"+
			"  the half        %q\n"+
			"  Destroy()       %v\n"+
			"  Gone()          %v (err=%v)\n"+
			"  the job's bytes still readable through a held descriptor: answer=%v second-name=%v\n"+
			"  the marker still has a NAME at: %v\n\n"+
			"TWO HARMS, AND THE SECOND HAS NO WAY OUT.\n"+
			"(1) Mission-derived plaintext is at rest on the durable volume through the zeroize docs/00 §3 says\n"+
			"    renders the whole workspace unrecoverable. docs/00 §1: it can be captured; that is a design\n"+
			"    input, not an edge case.\n"+
			"(2) EVERY SUBSEQUENT ZEROIZE RETURNS HTTP 500 FOR THE LIFE OF THE BOX. The refusal's own remedy\n"+
			"    text names two actions neither of which exists: the extra name is inside a per-run directory\n"+
			"    THE APPLIANCE CREATED, and docs/00 §5 is \"no terminal, ever.\"\n\n"+
			"⭐ WHEN A DESTROYER IS REUSED IN A NEW TREE, RE-ASK WHO IS ALLOWED TO WRITE THERE.\n"+
			"   `ShredStagingDir`'s multi-name refusal was authored for `--provision-staging-dir` — a tree an\n"+
			"   OPERATOR fills, which the product may not own exclusively — and there it is RIGHT\n"+
			"   (`24STAGE-P4`). It was reused verbatim for the COMPUTE root, whose ONLY writer is\n"+
			"   model-generated code. The refusal moved; the threat model did not; nothing re-asked.\n\n"+
			"THE PROPERTY, WITHOUT NAMING AN IMPLEMENTATION: a destruction of a tree the product owns\n"+
			"exclusively must not refuse on the grounds that it cannot prove it owns the tree. Either resolve\n"+
			"multi-linked entries within a provably-owned root (all names inside => destroy), or deny the job a\n"+
			"second name at all. `G-HJ-b` is what stops the third option — deleting the refusal — from being\n"+
			"the cheapest green here.",
			half.Name, derr, gone, gerr, answerSurvives, linkSurvives, hits)
	}

	// --- ANTI-VACUITY, OBLIGATIONS 2 AND 3: can this instrument see an overwrite AT ALL? -----------
	//
	// And the control's two failure modes are kept apart by its PATH, because a gate whose product failure
	// and whose broken-instrument state print the same sentence invites the instrument to be "fixed" and the
	// finding to be lost.
	if controlSurvives {
		if _, statErr := os.Stat(controlPath); os.IsNotExist(statErr) {
			t.Fatalf("G-HJ-a FAILED: THE DESTRUCTION IS AN UNLINK, NOT A DESTRUCTION.\n\n"+
				"  %s — path GONE, bytes STILL READABLE through a descriptor held across the call.\n\n"+
				"That is `24STAGE-P2` verbatim, and it is the reason `ShredStagingDir` exists instead of\n"+
				"`os.RemoveAll`. It is a finding in its own right and it is `gates/rest-plaintext`'s\n"+
				"`G-REST-d` to own; this arm cannot proceed, because its calibration is gone.", controlPath)
		}
		t.Fatalf("G-HJ-a INCONCLUSIVE: the ADJACENT CONTROL %s still reads the marker AND its path still "+
			"exists, so the destruction did not run over this tree at all (Destroy() err=%v). A precondition "+
			"is broken; a clean read of the job's own output below would be a fact about the instrument "+
			"(docs/04 #3).", controlPath, derr)
	}
	t.Logf("G-HJ-a CONTROL OK: %s was OVERWRITTEN in place by the same call, in the same tree, in the same "+
		"second — so this instrument CAN distinguish an overwrite from an unlink.", controlPath)

	// --- A2: THE JOB'S OWN OUTPUT MUST NOT SURVIVE. -----------------------------------------------
	if answerSurvives || linkSurvives || len(hits) > 0 {
		t.Fatalf("G-HJ-a FAILED: THE JOB'S OWN OUTPUT SURVIVED THE APPLIANCE'S COMPLETED DESTRUCTION.\n\n"+
			"  the job's output     %s — bytes survive: %v\n"+
			"  its second name      %s — present: %v, bytes survive: %v\n"+
			"  the adjacent control %s — OVERWRITTEN by the same call\n"+
			"  the half             %q reported Destroy()=%v, Gone()=%v\n"+
			"  still NAMED at       %v\n\n"+
			"The destruction reported SUCCESS. What happened to the paths is not the question: the bytes are on\n"+
			"the medium and every existence-based arm in this tree stays GREEN over that.\n\n"+
			"docs/00 §3: one zeroize renders the whole workspace unrecoverable.",
			answerPath, answerSurvives, linkPath, linked, linkSurvives, controlPath,
			half.Name, derr, gone, hits)
	}
	if !gone {
		t.Fatalf("G-HJ-a FAILED: the half's own INDEPENDENT observation says the compute root is NOT gone "+
			"(Gone()=%v, err=%v) while Destroy() reported success. A destruction that disagrees with its own "+
			"observer is `24ZERO-P2`'s shape and must never resolve as clean.", gone, gerr)
	}
	t.Logf("G-HJ-a PASS: a job that gave its own output a second name (linked=%v) neither survived the "+
		"appliance's destruction nor stopped it from completing.", linked)
}
