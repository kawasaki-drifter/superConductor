//go:build gate

// G-REST-d — THE DESTRUCTION, NOT THE DISAPPEARANCE. CONTRACT.md §7.
//
// WHY THIS ARM EXISTS, IN ONE PARAGRAPH. Every arm of this unit before it observes EXISTENCE: plant a
// marker, destroy, `filepath.Walk` the footprint, assert zero hits. `24REST-P1` measured what that cannot
// see — `ComputeHalf`'s `Destroy` replaced with a bare `os.RemoveAll(dir)`, which is `24STAGE-P2`'s defect
// verbatim in one character and the exact thing `staging_shred.go:576-578` names as the reason
// `ShredStagingDir` exists — and `rest-plaintext`, `zeroize-staging`, `zeroize-plaintext` and `L2.3` ALL
// STAYED GREEN. A `filepath.Walk` cannot observe an inode with no name, so it cannot tell a half that
// removed the NAME from a half that destroyed the BYTES, and that distinction is the entire content of the
// family this unit was authored for.
//
//	⭐ A DESTRUCTION GATE MUST OBSERVE THE DESTRUCTION, NOT THE DISAPPEARANCE.
//	⭐ A DETECTOR'S MUTANT IS DRAWN FROM ITS OWN VOCABULARY — both recorded mutants ask whether the half
//	  RUNS, because "did it overwrite" was not a question this harness could ask.
//
// HOW IT ASKS THE QUESTION IT COULD NOT ASK. It holds an OPEN DESCRIPTOR on the file across the
// destruction and reads the bytes back through it afterwards. An unlinked inode with a live descriptor is
// still readable; an OVERWRITTEN one is not the same bytes. No root, no raw device, no forensics.
//
// ⚠️ NOT A HARDLINK, DELIBERATELY. A second name raises `st_nlink`, and `ShredStagingDir` CORRECTLY refuses
// to overwrite a multi-linked file — so a hardlink instrument would manufacture the very failure it was
// looking for. (`24SPILL-P18`'s first probe draft tripped exactly that defence. Recorded here because the
// next person to reach for an instrument will reach for that one.)
//
// AND IT DRIVES THE REAL RUNNER, WHICH `CONTRACT §3` CLAIMED AN ARM ALREADY DID AND NO ARM DID
// (`24REST-P2`, measured: `grep -c sandbox gates/rest-plaintext/*.go` → 0, 0, 0). G-REST-a plants a
// hand-drawn `job.py` in a directory it names `l12run-1`, positioned where a CRASHED run would have left
// one — the single input class in which the destruction works. This arm runs a job that SUCCEEDS.

package restplaintext

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

// dWall is generous on purpose: this arm's subject is a run that FINISHES, so a watchdog kill would make it
// inconclusive about the only path it cares about.
const (
	dWall     = 30 * time.Second
	dJobSleep = "1.5" // the window in which the descriptor is taken, in seconds
	dPollFor  = 10 * time.Second
)

func TestGRestD_TheGeneratedCodesBytesAreDestroyedNotMerelyUnlinked(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("G-REST-d UNREACHABLE HERE: the product's runner is macOS Seatbelt; this is %s. Not a pass.",
			runtime.GOOS)
	}
	runner, err := sandbox.NewRunner()
	if err != nil {
		// Fails closed by design (docs/04 #1) when sandbox-exec or the interpreter is absent. That is a
		// missing ingredient on this machine, never a verdict about the product.
		t.Skipf("G-REST-d UNREACHABLE HERE: the real runner refused to construct (%v). Not a pass.", err)
	}

	// The shipped layout: <runDir>/compute/<run>/{scratch,corpus}, with the jail's private work dir rebased
	// INTO the run root. Reproduced from the product's own shape, not imported from it — the assertion below
	// is about bytes and holds whatever the layout is.
	base := t.TempDir()
	computeRoot := filepath.Join(base, "compute")
	runRoot := filepath.Join(computeRoot, "run-1")
	scratch := filepath.Join(runRoot, "scratch")
	corpus := filepath.Join(runRoot, "corpus")
	for _, d := range []string{scratch, corpus} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	rebased, err := sandbox.WithWorkBase(runner, runRoot)
	if err != nil {
		t.Fatalf("G-REST-d INCONCLUSIVE: the runner could not be rebased onto the run root (%v). Without the "+
			"rebase the generated code is written to the PROCESS TEMP DIR, which is a different finding "+
			"(CENSUS-TRACKB-SEAL-S1 §4) and not the one this arm is about.", err)
	}

	// --- THE ADJACENT CONTROL. --------------------------------------------------------------------
	//
	// A file in the SAME tree, reached by the SAME destruction call, in the same second. It is what makes a
	// failure below a finding about the product rather than an artefact of this instrument: if the control's
	// bytes are not overwritten either, this harness cannot observe an overwrite AT ALL and must say so.
	// (A gate whose negative result and whose broken result look alike is a gate reporting on itself.)
	controlPath := filepath.Join(scratch, "result.txt")
	if err := os.WriteFile(controlPath, []byte(missionMarker+"-ADJACENT-CONTROL\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	controlFD, err := os.Open(controlPath)
	if err != nil {
		t.Fatalf("G-REST-d INCONCLUSIVE: cannot hold a descriptor on the control: %v", err)
	}
	defer func() { _ = controlFD.Close() }()

	// --- THE SUBJECT: A RUN THAT SUCCEEDS. --------------------------------------------------------
	//
	// The code IS the mission-derived artefact — `core/opaque`'s own definition, and the definition this
	// family used to justify the compute half: the output of a program whose input is the operator's
	// question and corpus. The marker rides in it as a comment because that is what the model's output
	// looks like, and the sleep is the window in which a descriptor can be taken.
	code := "# " + missionMarker + "\nimport time\ntime.sleep(" + dJobSleep + ")\nprint('ok')\n"

	done := make(chan dRunOutcome, 1)
	go func() {
		res, rerr := rebased.Run(context.Background(), code, corpus, scratch,
			sandbox.Limits{Wall: dWall, MaxRSSKB: 512 * 1024, MaxOutput: 4096})
		done <- dRunOutcome{res, rerr}
	}()

	jobFD, jobPath := dHoldGeneratedCode(t, runRoot, done)
	defer func() { _ = jobFD.Close() }()

	out := <-done
	if out.err != nil {
		t.Skipf("G-REST-d UNREACHABLE HERE: the real runner could not complete a run (%v). Not a pass.", out.err)
	}
	// THE PATH THIS ARM IS ABOUT IS THE ONE THAT FINISHES. `24SPILL-P18`: the destruction works on the runs
	// that DIED and never on the runs that succeeded, so a killed or refused run here would be measuring the
	// case that already works.
	if out.res.Outcome != sandbox.OK {
		t.Skipf("G-REST-d UNREACHABLE HERE: the run ended %q (%s), not %q. This arm's whole subject is the "+
			"SUCCESS path; a run that died is the input class the existing arms already cover. Not a pass.",
			out.res.Outcome, out.res.Notice, sandbox.OK)
	}
	t.Logf("G-REST-d: a REAL Seatbelt run completed %q; its generated code was written to %s", out.res.Outcome, jobPath)

	// --- ANTI-VACUITY, HALF ONE (CONTRACT §5): the marker is readable through both descriptors NOW. -----
	if !dReadContainsMarker(t, jobFD) {
		t.Fatalf("G-REST-d INCONCLUSIVE: the descriptor held on %s does not contain the mission marker before "+
			"the destruction, so whatever it reads afterwards proves nothing. Either the runner no longer "+
			"writes the generated code there, or this instrument took hold of the wrong file.", jobPath)
	}
	if !dReadContainsMarker(t, controlFD) {
		t.Fatalf("G-REST-d INCONCLUSIVE: the ADJACENT CONTROL does not contain the marker before the " +
			"destruction — the control is not planted, so it cannot calibrate anything.")
	}

	// --- THE DESTRUCTION: the appliance's own zeroize half over the compute root. -------------------
	//
	// Not a bespoke call — `knowledge.ComputeHalf` is the fifth half `cmd/scd/main.go` composes and the one
	// G-REST-b asserts the correspondence for. Driving the LAST-RESORT destruction is the strongest form of
	// the question: docs/00 §3 says one zeroize renders the WHOLE workspace unrecoverable.
	half := knowledge.ComputeHalf(computeRoot)
	derr := half.Destroy()
	gone, gerr := half.Gone()
	t.Logf("G-REST-d: %s — Destroy() err=%v · Gone()=%v (err=%v)", half.Name, derr, gone, gerr)

	// --- ANTI-VACUITY, HALF TWO: CAN THIS INSTRUMENT SEE AN OVERWRITE AT ALL? ----------------------
	//
	// AND THE TWO WAYS IT CAN FAIL ARE NOT THE SAME FINDING, WHICH IS THE WHOLE POINT OF THIS ARM. The
	// control's bytes surviving means one of two things, and the path tells them apart:
	//
	//   the path is GONE     the half RAN and it did not OVERWRITE — it is an unlink. That is a PRODUCT
	//                        failure, and it is `24REST-P1`'s named mutant verbatim (`ComputeHalf`'s
	//                        `Destroy` reduced to a bare `os.RemoveAll`, which is `24STAGE-P2` in one
	//                        character). Every existence-based arm in the tree stays GREEN over it.
	//   the path is STILL THERE  the destruction never reached this tree — a precondition of this arm is
	//                        broken and it has measured nothing.
	//
	// Collapsing them would be the defect this unit is named after, one level up: a gate whose product
	// failure and whose broken-instrument state print the same sentence invites the instrument to be
	// "fixed" and the finding to be lost.
	if dReadContainsMarker(t, controlFD) {
		if _, statErr := os.Stat(controlPath); os.IsNotExist(statErr) {
			t.Fatalf("G-REST-d FAILED: THE DESTRUCTION IS AN UNLINK, NOT A DESTRUCTION.\n\n"+
				"  %s\n\n"+
				"Its path is GONE — so %q ran over it — and its BYTES are still readable through a descriptor\n"+
				"held across the call. The half removed the NAME and left the plaintext on the medium.\n\n"+
				"That is `24STAGE-P2` verbatim, which is the entire reason `ShredStagingDir` exists instead of\n"+
				"`os.RemoveAll` (see staging_shred.go's own comment). Every arm of this unit that sweeps with a\n"+
				"`filepath.Walk` — and every gate in `zeroize-staging`, `zeroize-plaintext` and `L2.3` — stays\n"+
				"GREEN over this, because a walk cannot observe an inode with no name.\n\n"+
				"⭐ A DESTRUCTION GATE MUST OBSERVE THE DESTRUCTION, NOT THE DISAPPEARANCE.",
				controlPath, half.Name)
		}
		t.Fatalf("G-REST-d INCONCLUSIVE: the ADJACENT CONTROL still reads the marker AND its path %s still "+
			"exists, so the destruction did not run over this tree at all (Destroy() err=%v). A precondition "+
			"of this arm is broken; it has measured nothing about the product, and a clean read of the "+
			"generated code below would be a fact about the instrument (docs/04 #3).", controlPath, derr)
	}
	t.Logf("G-REST-d CONTROL OK: %s was OVERWRITTEN in place — its bytes no longer carry the marker through a "+
		"descriptor that outlived it. So this instrument CAN distinguish an overwrite from an unlink.", controlPath)

	// --- THE ASSERTION. ---------------------------------------------------------------------------
	if dReadContainsMarker(t, jobFD) {
		t.Fatalf("G-REST-d FAILED: THE MODEL-GENERATED CODE'S BYTES SURVIVED THE APPLIANCE'S OWN DESTRUCTION.\n\n"+
			"  the generated code   %s\n"+
			"  the adjacent control %s — OVERWRITTEN by the same call, in the same tree, in the same second\n"+
			"  the half             %q reported Destroy()=%v, Gone()=%v\n\n"+
			"The marker is still readable through a descriptor held across the destruction, so the bytes are\n"+
			"on the medium. What happened to the path is not the question: a `filepath.Walk` sees nothing here\n"+
			"and every existence-based arm of this unit stays GREEN over it, which is why this arm exists.\n\n"+
			"⭐ WHEN A FIX HANDS THE DESTRUCTION OF A TREE TO A CALLER, ASK WHAT THE CALLEE'S OWN TEARDOWN\n"+
			"   DOES TO THE SAME BYTES IN THE MEANTIME. Two destroyers, two clocks, and no wrong line: if the\n"+
			"   callee's teardown UNLINKS the region before the caller's destroyer walks it, the caller walks\n"+
			"   a tree the bytes have already left, and both components are individually correct.\n\n"+
			"THE PROPERTY, STATED WITHOUT NAMING AN IMPLEMENTATION: the last writer to touch mission-derived\n"+
			"bytes must be a destroyer that OVERWRITES them. No best-effort unlink may run inside a region\n"+
			"whose destruction another component has taken responsibility for — an unlink there is not a\n"+
			"tidy-up, it is a DISARMING action, because it takes the bytes out of reach of the destroyer\n"+
			"before the destroyer arrives.\n\n"+
			"docs/00 §3: one zeroize renders the whole workspace unrecoverable. This is a COMPLETED zeroize\n"+
			"half, answering that it is done, over the operator's generated code.", jobPath, controlPath, half.Name, derr, gone)
	}
	t.Logf("G-REST-d PASS: the generated code's bytes were OVERWRITTEN, not merely unlinked — read back "+
		"through a descriptor held across the destruction, with %s as the calibrating control.", controlPath)
}

// dHoldGeneratedCode takes a descriptor on the generated code WHILE THE RUN IS LIVE.
//
// It must be during the run: the jail tears its own work dir down when Run returns, so there is no file to
// open afterwards — which is the finding, and also the reason this instrument is shaped like this.
//
// It watches the run channel too, so a run that fails fast produces a named skip rather than a poll that
// spins out its full budget and then reports something misleading about the product.
type dRunOutcome struct {
	res sandbox.Result
	err error
}

func dHoldGeneratedCode(t *testing.T, runRoot string, done <-chan dRunOutcome) (*os.File, string) {
	t.Helper()
	deadline := time.Now().Add(dPollFor)
	for time.Now().Before(deadline) {
		matches, _ := filepath.Glob(filepath.Join(runRoot, "l12run-*", "job.py"))
		for _, m := range matches {
			f, err := os.Open(m)
			if err == nil {
				return f, m
			}
		}
		select {
		case out := <-done:
			t.Skipf("G-REST-d UNREACHABLE HERE: the run ended (%q, err=%v) before this instrument could take "+
				"hold of the generated code, so there is nothing to observe. Not a pass.", out.res.Outcome, out.err)
		default:
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("G-REST-d INCONCLUSIVE: no `l12run-*/job.py` appeared under %s within %s while a run was in "+
		"flight. Either the runner no longer writes the generated code to a rebased work dir, or it no longer "+
		"writes it to disk at all — the first is a change this arm must be re-derived against, the second "+
		"would retire the finding. Unresolvable is inconclusive, never clean.", runRoot, dPollFor)
	return nil, ""
}

// dReadContainsMarker reads the WHOLE file through the already-open descriptor — from offset 0 every time,
// via ReadAt, because the descriptor is read more than once and a shared offset would silently return an
// empty tail on the second read and read as "the marker is gone".
func dReadContainsMarker(t *testing.T, f *os.File) bool {
	t.Helper()
	buf := make([]byte, 1<<20)
	n, err := f.ReadAt(buf, 0)
	if n == 0 && err != nil {
		return false
	}
	// EVERY at-rest encoding, not just the raw one — the same needle set the footprint sweep uses
	// (`markerNeedles`, 24L23-F1). A destroyer that re-encoded rather than overwrote must not read as clean
	// here for a reason the other arms would have caught.
	for _, needle := range markerNeedles() {
		if bytes.Contains(buf[:n], needle) {
			return true
		}
	}
	return false
}
