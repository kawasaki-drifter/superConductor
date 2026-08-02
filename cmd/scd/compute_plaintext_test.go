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
//
// ⚠️ ITS CLOSING ASSERTION USED TO BE THE DEFECT, WRITTEN DOWN AS A PASS (OPEN-FINDINGS 24SPILL-P18). It
// ended with *"And it is gone after the run"* — a `filepath.Glob` for job.py immediately after `Run`
// returned, expecting zero hits. That is EXACTLY the observation the finding is about: the hits were zero
// because the jail's own `defer os.RemoveAll(work)` had UNLINKED the file, taking its bytes out of reach of
// the per-run shred that had not run yet, and an unlinked inode has no name for a Glob to find. The
// instrument that measured the defect scored it as the fix. It is re-derived below against the BYTES —
// through a descriptor held across the destruction — and against the mechanism `compute.go:317` actually
// names, which is `cleanup()`, not `Run`'s return. See item 6 of TODO-24SPILL-P18-builder.md.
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
	// EXACTLY what the handler does — without this the work dir is a SIBLING of runRoot and the per-run
	// shred misses job.py. This assertion is the one that caught that.
	r, err = sandbox.WithWorkBase(r, runRoot)
	if err != nil {
		t.Fatalf("WithWorkBase refused: %v", err)
	}

	// A job that sleeps, so the work dir is observable WHILE it exists — the same instrument that measured
	// the defect. The canary is in the code itself, which is what job.py holds.
	code := "# " + computeCanary + "\nimport time\ntime.sleep(3)\n"

	// The poll takes a DESCRIPTOR as well as the path, while the run is still live. The path is what
	// answers the $TMPDIR question; the descriptor is what makes the closing assertion about the BYTES
	// rather than about the name, and it must be taken here because nothing else in this test can
	// distinguish "overwritten" from "unlinked" after the fact.
	type sighting struct {
		path string
		fd   *os.File
	}
	found := make(chan sighting, 1)
	go func() {
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			hits, _ := filepath.Glob(filepath.Join(runRoot, "l12run-*", "job.py"))
			if len(hits) > 0 {
				f, oerr := os.Open(hits[0])
				if oerr != nil {
					// It was there a moment ago and cannot be opened now. Report the path with no
					// descriptor; the assertions below say what that costs rather than guessing.
					found <- sighting{path: hits[0]}
					return
				}
				found <- sighting{path: hits[0], fd: f}
				return
			}
			// And assert the OLD location is not being used, in the same loop.
			if old, _ := filepath.Glob(filepath.Join(os.TempDir(), "l12run-*", "job.py")); len(old) > 0 {
				found <- sighting{path: "TMPDIR:" + old[0]}
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		found <- sighting{}
	}()

	lim := sandbox.Limits{Wall: 10 * time.Second, MaxRSSKB: 512 * 1024, MaxOutput: 64 * 1024}
	if _, rerr := r.Run(context.Background(), code, corpusDir, scratchDir, lim); rerr != nil {
		t.Fatalf("Run refused: %v", rerr)
	}

	got := <-found
	switch {
	case got.path == "":
		t.Fatal("DRIVE INCONCLUSIVE: never observed job.py in either location — the poll lost the race.")
	case strings.HasPrefix(got.path, "TMPDIR:"):
		t.Fatalf("DRIVE FAILED: the generated code is STILL being written to $TMPDIR at %s — the defect is "+
			"unmoved.", strings.TrimPrefix(got.path, "TMPDIR:"))
	case got.fd == nil:
		t.Fatalf("DRIVE INCONCLUSIVE: job.py was seen at %s but could not be opened, so this run cannot say "+
			"anything about its bytes. Unresolvable is inconclusive, never clean.", got.path)
	}
	defer func() { _ = got.fd.Close() }()
	t.Logf("job.py observed at %s (under the compute root, not $TMPDIR)", got.path)

	// --- ANTI-VACUITY: the canary is readable through the descriptor NOW. -------------------------
	if !driveFDHasCanary(t, got.fd) {
		t.Fatalf("DRIVE INCONCLUSIVE: the descriptor held on %s does not carry the canary before the "+
			"destruction, so whatever it reads afterwards proves nothing about it.", got.path)
	}

	// --- THE GENERATED CODE IS STILL AT A PATH WHEN Run RETURNS, AND THAT IS THE FIX. -------------
	//
	// The inverted assertion is deliberate and it is 24SPILL-P18's whole content. This test used to demand
	// that job.py be GONE here, and it passed for the wrong reason: the jail unlinked it, which put the
	// bytes beyond every destroyer the product has, all three of which run later. `Run` now leaves the work
	// dir standing whenever it was given a base, so the per-run shred below has something to overwrite.
	if hits, _ := filepath.Glob(filepath.Join(runRoot, "l12run-*", "job.py")); len(hits) == 0 {
		t.Fatalf("DRIVE FAILED: job.py is already gone from %s the moment Run returned, and cleanup() has "+
			"not run yet. Something removed it before the appliance's own destroyer could reach it — which "+
			"is OPEN-FINDINGS 24SPILL-P18 restored: the bytes are unlinked, not destroyed, and no sweep in "+
			"this product can see an inode with no name. (This assertion reads backwards on purpose; see the "+
			"note on this test.)", runRoot)
	}

	// --- THE DESTRUCTION: the per-run shred, which is the mechanism compute.go:317 names. ----------
	//
	// gates/rest-plaintext G-REST-d drives the ZEROIZE HALF over the same seam. This drives the OTHER
	// mechanism the fix's comment claims — cleanup() — so the two are measured separately rather than one
	// being assumed from the other.
	cleanup()

	if driveFDHasCanary(t, got.fd) {
		_, statErr := os.Stat(got.path)
		t.Fatalf("DRIVE FAILED: the generated code's BYTES survived the per-run shred at %s (path still "+
			"present: %v). The canary is readable through a descriptor held across cleanup(), so what "+
			"happened to the name is not the question — an unlink here is not a destruction.",
			got.path, statErr == nil)
	}
	t.Logf("job.py's bytes were OVERWRITTEN by cleanup() at %s — read back through a descriptor held across "+
		"the destruction, not inferred from the path being gone.", got.path)
}

// driveFDHasCanary reads the whole file through an already-open descriptor, from offset 0 every time — via
// ReadAt, because this descriptor is read more than once and a shared offset would return an empty tail on
// the second read and be scored as "the canary is gone".
func driveFDHasCanary(t *testing.T, f *os.File) bool {
	t.Helper()
	buf := make([]byte, 1<<16)
	n, err := f.ReadAt(buf, 0)
	if n == 0 && err != nil {
		return false
	}
	return strings.Contains(string(buf[:n]), computeCanary)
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
