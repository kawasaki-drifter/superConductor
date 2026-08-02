package main

// BUILDER DRIVER — SESSION-TRACKB-SEAL Session 1, the compute member (CENSUS §4). Not a gate;
// decides nothing (docs/03 §2). It re-runs the observation that PRODUCED the finding, so the fix is
// measured by the same instrument that measured the defect.
//
// Run: go test -count=1 -run TestDrive_Compute -v ./cmd/scd/

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
	"superconductor/services/sandbox"
)

const computeCanary = "OPERATION-CLEARWATER-38SMB4471-COMPUTE-DRIVE"

// 1 — the run dirs are under the appliance's own root, not $TMPDIR.
func TestDrive_Compute_RunDirsAreUnderTheApplianceRoot(t *testing.T) {
	runDir := t.TempDir()
	runRoot, corpusDir, scratchDir, cleanup, err := runDirs(runDir)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	// NOTE: a naive "not under os.TempDir()" assertion is worthless here — t.TempDir() puts the fake run
	// dir under $TMPDIR itself, so it would fail on a correct fix. The property that matters is CONTAINMENT
	// in a root the sweep and the half can name, which is what is asserted.
	root := computeRoot(runDir)
	for name, d := range map[string]string{"runRoot": runRoot, "corpus": corpusDir, "scratch": scratchDir} {
		if !strings.HasPrefix(d, root+string(os.PathSeparator)) {
			t.Fatalf("DRIVE FAILED: the %s dir is %s — NOT under the compute root %s. Nothing can sweep or "+
				"zeroize what it cannot name.", name, d, root)
		}
	}
	for name, d := range map[string]string{"corpus": corpusDir, "scratch": scratchDir} {
		if filepath.Dir(d) != runRoot {
			t.Fatalf("DRIVE FAILED: the %s dir %s is not a child of the run root %s — cleanup() shreds the run "+
				"root, so anything outside it is missed.", name, d, runRoot)
		}
	}
	t.Logf("runRoot = %s", runRoot)
	t.Logf("corpus  = %s", corpusDir)
	t.Logf("scratch = %s", scratchDir)
}

// 2 — the per-run cleanup DESTROYS the plaintext (it was `_ = os.RemoveAll`, an unlink).
func TestDrive_Compute_CleanupDestroysThePlaintext(t *testing.T) {
	runDir := t.TempDir()
	_, _, scratchDir, cleanup, err := runDirs(runDir)
	if err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(scratchDir, "result.txt")
	if err := os.WriteFile(planted, []byte(computeCanary), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, rerr := os.ReadFile(planted); rerr != nil || !strings.Contains(string(b), computeCanary) {
		t.Fatalf("SETUP: canary not readable before cleanup (%v)", rerr)
	}

	cleanup()

	if b, rerr := os.ReadFile(planted); rerr == nil && strings.Contains(string(b), computeCanary) {
		t.Fatalf("DRIVE FAILED: the compute run's plaintext is STILL READABLE at %s after cleanup.", planted)
	}
	t.Logf("cleanup destroyed %s", planted)
}

// 3 — the BOOT SWEEP reaches what a crashed predecessor left (the half a defer structurally cannot be).
func TestDrive_Compute_BootSweepReachesACrashedPredecessorsLeftovers(t *testing.T) {
	runDir := t.TempDir()
	// Exactly what a SIGKILLed run leaves: a run dir with plaintext in it and no cleanup ever called.
	orphan := filepath.Join(computeRoot(runDir), "run-crashed", "scratch")
	if err := os.MkdirAll(orphan, 0o700); err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(orphan, "job.py")
	if err := os.WriteFile(planted, []byte("# "+computeCanary), 0o600); err != nil {
		t.Fatal(err)
	}

	if serr := cryptoshred.Shred(knowledge.ComputeHalf(computeRoot(runDir))); serr != nil {
		t.Fatalf("DRIVE FAILED: the boot sweep refused over a crashed predecessor's leftovers: %v", serr)
	}
	if b, rerr := os.ReadFile(planted); rerr == nil && strings.Contains(string(b), computeCanary) {
		t.Fatalf("DRIVE FAILED: the boot sweep left the predecessor's generated code readable at %s.", planted)
	}
	t.Logf("boot sweep destroyed %s", planted)
}

// 4 — the sweep/half is a no-op on a blank box (it is UNCONDITIONAL, so it must not refuse when absent).
func TestDrive_Compute_SweepIsQuietOnABlankBox(t *testing.T) {
	runDir := t.TempDir() // no compute root has ever been created under it
	if serr := cryptoshred.Shred(knowledge.ComputeHalf(computeRoot(runDir))); serr != nil {
		t.Fatalf("DRIVE FAILED: the unconditional sweep REFUSED on a blank box: %v. Every boot would log a "+
			"false alarm, and the real one would not be believed.", serr)
	}
}

// 5 — THE ORIGINAL OBSERVATION, RE-RUN: job.py (the generated code) is no longer written to $TMPDIR.
func TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR(t *testing.T) {
	if _, err := os.Stat("/usr/bin/python3"); err != nil {
		t.Skip("needs /usr/bin/python3")
	}
	runDir := t.TempDir()
	root := computeRoot(runDir)
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	r, err := sandbox.NewRunner()
	if err != nil {
		t.Skipf("NewRunner refused: %v", err)
	}
	runRoot, corpusDir, scratchDir, cleanup, err := runDirs(runDir)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	// EXACTLY what the handler does — without this the work dir is a SIBLING of runRoot and the per-run
	// shred misses job.py. This assertion is the one that caught that.
	r, err = sandbox.WithWorkBase(r, runRoot)
	if err != nil {
		t.Fatalf("WithWorkBase refused: %v", err)
	}

	// A job that sleeps, so the work dir is observable WHILE it exists — the same instrument that measured
	// the defect. The canary is in the code itself, which is what job.py holds.
	code := "# " + computeCanary + "\nimport time\ntime.sleep(3)\n"

	found := make(chan string, 1)
	go func() {
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			hits, _ := filepath.Glob(filepath.Join(runRoot, "l12run-*", "job.py"))
			if len(hits) > 0 {
				found <- hits[0]
				return
			}
			// And assert the OLD location is not being used, in the same loop.
			if old, _ := filepath.Glob(filepath.Join(os.TempDir(), "l12run-*", "job.py")); len(old) > 0 {
				found <- "TMPDIR:" + old[0]
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		found <- ""
	}()

	lim := sandbox.Limits{Wall: 10 * time.Second, MaxRSSKB: 512 * 1024, MaxOutput: 64 * 1024}
	if _, rerr := r.Run(context.Background(), code, corpusDir, scratchDir, lim); rerr != nil {
		t.Fatalf("Run refused: %v", rerr)
	}

	got := <-found
	switch {
	case got == "":
		t.Fatal("DRIVE INCONCLUSIVE: never observed job.py in either location — the poll lost the race.")
	case strings.HasPrefix(got, "TMPDIR:"):
		t.Fatalf("DRIVE FAILED: the generated code is STILL being written to $TMPDIR at %s — the defect is "+
			"unmoved.", strings.TrimPrefix(got, "TMPDIR:"))
	}
	t.Logf("job.py observed at %s (under the compute root, not $TMPDIR)", got)

	// And it is gone after the run.
	if hits, _ := filepath.Glob(filepath.Join(runRoot, "l12run-*", "job.py")); len(hits) > 0 {
		t.Fatalf("DRIVE FAILED: job.py survived the run at %v", hits)
	}
}

// 6 — WithWorkBase REFUSES rather than silently leaving the work dir in the process temp dir. This is the
// arm that stops the fix rotting: the fallback is $TMPDIR, i.e. the defect itself.
func TestDrive_Compute_WithWorkBaseRefusesRatherThanSilentlyFallingBack(t *testing.T) {
	r, err := sandbox.NewRunner()
	if err != nil {
		t.Skipf("NewRunner refused: %v", err)
	}
	if _, werr := sandbox.WithWorkBase(r, ""); werr == nil {
		t.Fatal("DRIVE FAILED: WithWorkBase accepted an EMPTY base — that is the process temp dir, so the " +
			"generated code would go back to the durable volume with nothing saying so.")
	}
	if _, werr := sandbox.WithWorkBase(stubRunner{}, "/tmp/whatever"); werr == nil {
		t.Fatal("DRIVE FAILED: WithWorkBase accepted a runner it cannot rebase — where that runner writes " +
			"the generated code is unknown and would not be inside any destroyable tree.")
	}
}

type stubRunner struct{}

func (stubRunner) Run(context.Context, string, string, string, sandbox.Limits) (sandbox.Result, error) {
	return sandbox.Result{}, nil
}
