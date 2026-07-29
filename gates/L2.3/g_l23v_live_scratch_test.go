//go:build gate

// G-L23v — THE ORPHAN SWEEP DOES NOT RELEASE A SCRATCH SOMETHING IS SERVING OFF. Reviewer-authored
// 2026-07-29 against OPEN-FINDINGS 24SWEEP-P3 (MED, prover pass 39), BEFORE any fix exists. See CONTRACT.md
// change log; this file does not restate it.
//
// THE FINDING: the sweep's entire ownership test is `strings.HasPrefix(name, scratchVolumePrefix)` — the
// volume NAME. A LIVE mission scratch is RAM-backed and `sc-`-named, so it satisfies the bound exactly, and
// `hdiutil detach -force` takes it out from under whatever is using it.
//
// MEASURED (prover pass 39, RUN): a live mission scratch mounted at /Volumes/sc-p39live-5ab32e91 with an
// open read/write handle on work.db ->
//
//	SweepOrphanedScratch -> detached=[/Volumes/sc-p39live-5ab32e91] errs=[]
//	the live mount point is GONE
//	write to the live open handle after the sweep: input/output error
//	device still attached? false
//
// — reported as a successfully released orphan. At shutdown `Close()` -> `Store.Close()` -> `Seal()` reads
// the working file OFF that scratch (sealed_open.go:256-266), so a mid-flight detach means the mission's
// data since the last seal is NEVER SEALED and the at-rest store is silently stale.
//
// WHY G-L23t AND G-L23u CANNOT SEE IT: both construct their subject as an orphan BY FIXTURE. G-L23t asserts
// an unmounted `sc-` orphan IS released; G-L23u asserts a device with a FOREIGN name is NOT. So the
// leave-it-alone direction is gated only for foreign-named devices — G-L23u varies the NAME, which is why
// it cannot see a defect about the name being the wrong question. This gate holds the volume NAME constant
// (both scratches below are minted by the product's own newRAMScratch, so both are `sc-`-named and
// RAM-backed and indistinguishable to the current test) and varies LIVENESS.
//
// AND NO MUTANT CAN PERTURB THE ARGUMENT THAT STANDS IN FOR THE MISSING OBSERVATION. The sweep's safety
// rests on a CALL-ORDERING claim — `OpenSealed` sweeps before attaching its own scratch — which is sound
// in-process and says nothing about any other process, and lives in a comment. The reach is the
// supervisor's own recovery path: `superd` is under launchd KeepAlive and spawns `scd` with no `Setpgid`,
// and `scd` never watches its parent, so a SIGKILLed `superd` leaves a LIVE, SERVING, orphaned `scd` with
// its scratch mounted; launchd restarts `superd`; the new `scd`'s boot sweep (main.go:139, unconditional,
// ahead of the mission-key branch) detaches the live one's working store. scripts/run.sh:60 guards the
// shell path with a pidfile. Nothing guards this one.
//
// THE CLASS IS PRE-EXISTING and the fix AMPLIFIED the effect, which is why this is a MED and not a
// regression report: `diskutil unmount force` over /Volumes/sc-* would also have broken a live sibling, but
// recoverably (an unprivileged `diskutil mount` brought it back). Now the device is gone and the handles
// are dead.
//
// FIX-AGNOSTIC. "Is this scratch an orphan?" must be answered by an OBSERVATION of liveness rather than
// inferred from the volume name; this gate does not say which observation. MEASURED on this box while
// authoring the gate, so that it is known to be satisfiable rather than merely required: with one open
// handle held on a file on the volume, `hdiutil detach <dev>` (no -force) fails `Resource busy` (rc=16) and
// the device stays attached; with the handle closed, the same command ejects it. An interlock the sweep is
// downstream of would satisfy this gate too.
package l23gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

const (
	l23vLiveCanary   = "L23V-CANARY-this-mission-is-LIVE-and-serving-8ab4"
	l23vOrphanCanary = "L23V-CANARY-this-one-really-is-an-orphan-11c7"
)

func TestG_L23v_SweepLeavesALiveMissionScratchAlone(t *testing.T) {
	// ---- the LIVE scratch: `sc-`-named, RAM-backed, and something is serving off it -------------------
	liveDir, _, ok := knowledge.MakeOrphanScratchForTest(t, []byte(l23vLiveCanary))
	if !ok {
		t.Skip("RAM scratch unavailable (needs macOS hdiutil) — the sweep is darwin-specific")
	}
	liveDev := deviceNodeFor(t, liveDir)
	if liveDev == "" {
		t.Fatalf("G-L23v SETUP: could not resolve the device node for %s — the gate's subject is the DEVICE "+
			"and without its name a pass would mean nothing.", liveDir)
	}
	t.Cleanup(func() { forceDetach(liveDev) })

	// THE ONE THING THAT MAKES IT LIVE, and it is the state sqlite holds a working store in for the whole
	// life of a mission: an OPEN read/write handle. Registered for close AFTER the detach nets above so it
	// runs BEFORE them (t.Cleanup is LIFO) — a handle held across the detach would make the teardown noisy
	// for a reason that is not this gate's subject.
	work := filepath.Join(liveDir, "work.db")
	f, oerr := os.OpenFile(work, os.O_RDWR|os.O_CREATE, 0o600)
	if oerr != nil {
		t.Fatalf("G-L23v SETUP: could not open a working file on the live scratch: %v", oerr)
	}
	t.Cleanup(func() { _ = f.Close() })
	if _, werr := f.WriteString(l23vLiveCanary); werr != nil {
		t.Fatalf("G-L23v SETUP: could not write the live mission's working data: %v", werr)
	}
	if serr := f.Sync(); serr != nil {
		t.Fatalf("G-L23v SETUP: could not flush the live mission's working data: %v", serr)
	}

	// ---- and a REAL orphan beside it, identical in every respect the sweep currently examines ---------
	orphanDir, _, ok2 := knowledge.MakeOrphanScratchForTest(t, []byte(l23vOrphanCanary))
	if !ok2 {
		t.Skip("G-L23v: could not attach a second RAM scratch — the anti-vacuity half cannot be built, and " +
			"without it a fix that sweeps NOTHING would pass.")
	}
	orphanDev := deviceNodeFor(t, orphanDir)
	if orphanDev == "" {
		t.Fatalf("G-L23v SETUP: could not resolve the device node for the orphan at %s.", orphanDir)
	}
	t.Cleanup(func() { forceDetach(orphanDev) })

	if !deviceAttached(t, liveDev) || !deviceAttached(t, orphanDev) {
		t.Fatalf("G-L23v SETUP: live=%s attached=%v, orphan=%s attached=%v — the fixture did not build the "+
			"thing under test.", liveDev, deviceAttached(t, liveDev), orphanDev, deviceAttached(t, orphanDev))
	}
	t.Logf("G-L23v fixture: LIVE %s (%s, one open handle held) and ORPHAN %s (%s, no holder). Both are "+
		"RAM-backed and both carry an `sc-` volume name: the two are indistinguishable to a name test.",
		liveDir, liveDev, orphanDir, orphanDev)

	// ---- the sweep runs, exactly as cmd/scd/main.go:139 runs it at every boot -------------------------
	detached, errs := knowledge.SweepOrphanedScratch()
	for _, e := range errs {
		t.Logf("sweep note: %v", e)
	}

	// Every observation is taken BEFORE anything is reported, and every report is t.Errorf rather than
	// t.Fatalf: the too-strong direction and the anti-vacuity half must both be visible in one run, or a
	// fix that trades one for the other looks like progress.
	liveAttached := deviceAttached(t, liveDev)
	orphanAttached := deviceAttached(t, orphanDev)
	_, mountErr := os.Stat(liveDir)
	_, writeErr := f.WriteAt([]byte(l23vLiveCanary), 0)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	readBack, readErr := os.ReadFile(work)
	liveName := ""
	for _, e := range errs {
		if strings.Contains(e.Error(), liveDev) || strings.Contains(e.Error(), filepath.Base(liveDir)) {
			liveName = e.Error()
		}
	}

	if !liveAttached {
		t.Errorf("G-L23v FAILED (24SWEEP-P3): SweepOrphanedScratch DETACHED the scratch this process is "+
			"serving off — %s (%s) — and reported it as a released orphan (detached=%v).\n\n"+
			"The ownership test is `strings.HasPrefix(name, \"sc-\")`: the volume NAME. That is a proxy for a "+
			"LIFETIME property, and a live mission scratch is RAM-backed and `sc-`-named, so it satisfies "+
			"the bound exactly. The orphan beside it in this fixture differs from it in nothing the sweep "+
			"looks at.\n\n"+
			"Effects, in this run: mount point stat: %v · write to the held handle afterwards: %v · reading "+
			"the working data back: %v.\n\n"+
			"AT SHUTDOWN this is silent data loss, not just an I/O error: Close() -> Store.Close() -> Seal() "+
			"reads the working file OFF this scratch (sealed_open.go:256-266), so everything since the last "+
			"seal is never sealed to ciphertext and the at-rest store is stale with nothing saying so.\n\n"+
			"REACH: `superd` is under launchd KeepAlive and spawns `scd` with no Setpgid; `scd` never watches "+
			"its parent. SIGKILL `superd` and a LIVE, SERVING `scd` is orphaned with its scratch mounted; "+
			"launchd restarts `superd`; the new `scd`'s BOOT sweep (main.go:139 — unconditional, before the "+
			"mission-key branch, so it runs even in the cold state) detaches the live one's working store.\n\n"+
			"Liveness must be OBSERVED, not inferred from a name. Measured while authoring this gate: with "+
			"one open handle held, `hdiutil detach <dev>` without -force fails `Resource busy` and the device "+
			"stays attached; with the handle closed it ejects. An interlock the sweep is downstream of would "+
			"answer it too.",
			liveDir, liveDev, detached, mountErr, writeErr, readErr)
	} else {
		if mountErr != nil {
			t.Errorf("G-L23v FAILED: the live scratch's DEVICE survived the sweep but its mount point %s is "+
				"gone (%v). The mission is serving off a volume that is no longer there; the plaintext is "+
				"still on the device, recoverable, and the mission is broken. Both halves of a release are a "+
				"release.", liveDir, mountErr)
		}
		if writeErr != nil {
			t.Errorf("G-L23v FAILED: the live mission's held handle no longer works after the sweep (%v). "+
				"The mission's data since the last Seal() cannot be written, and Close() -> Seal() reads the "+
				"working file off this volume.", writeErr)
		}
		if readErr != nil || !strings.Contains(string(readBack), l23vLiveCanary) {
			t.Errorf("G-L23v FAILED: the live mission's working data is not readable back off %s after the "+
				"sweep (err=%v). The scratch was left attached and its contents were not.", work, readErr)
		}
	}

	// A scratch the sweep DECLINED to release must be reported, for the reason 24SWEEP-P1 fix property 3
	// gives: a teardown the operator cannot see is not one they can rely on, and here the report is also
	// the single-instance signal — "another appliance process appears to be alive" is exactly what an
	// operator needs to be told before they go looking for a stuck orphan. t.Errorf, not Fatalf: leaving it
	// attached is the property that matters and this is the lesser, second defect.
	if liveAttached && liveName == "" {
		t.Errorf("G-L23v: the live scratch %s (%s) was left attached (correct) and the sweep said NOTHING "+
			"about it — detached=%v, errs=%v. An operator cannot tell 'left alone because it is in use' from "+
			"'never looked at', and the sweep's own contract is that a device it declines to release is "+
			"reported.", liveDir, liveDev, detached, errs)
	}

	// ANTI-VACUITY, and it is the whole reason this gate cannot be passed by not sweeping: the REAL orphan
	// must be released by the SAME call. Never-sweep-anything is 24SWEEP-P1 and 24SWEEP-P2 undone at once —
	// 375 attached ram:// devices holding prior missions' plaintext was the measured cost of a sweep that
	// could not see its subject.
	if orphanAttached {
		t.Errorf("G-L23v FAILED (anti-vacuity): the genuine orphan %s (%s) is STILL ATTACHED after the sweep "+
			"(detached=%v, errs=%v). Nothing holds it open, nothing is serving off it, and its volume name is "+
			"a mission scratch's. Whatever distinguishes a live scratch from a dead one, this is the dead one "+
			"— and an orphan sweep that releases nothing is how this box accumulated 375 RAM-backed devices "+
			"holding prior missions' decrypted plaintext.", orphanDir, orphanDev, detached, errs)
	}
}
