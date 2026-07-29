//go:build gate

// G-PT-h and G-PT-i — ADDED AT ACCEPTANCE, 2026-07-29, and this file records why it was allowed.
//
// gates/README.md freezes a unit's gates once its code exists. The one legitimate exception is an
// acceptance that exposes a hole in the exam itself, and this is one, filed by the BUILDER against gates
// it did not write and could not change: REPORT-24ZERO-P3 §3 / `H-pt-7` reports FOUR defect classes
// measured GREEN, 7/7, against the accepted set —
//
//	SealedStore.Zeroize returns nil unconditionally (`_ = problems; return nil`)   GREEN, 7/7
//	SealedDB.Scrub swallows the shred error   (`_ = shredDBFiles(...)`)            GREEN, 7/7
//	shredDBFiles short-circuits on the first failure (`return err` in the loop)    GREEN, 7/7
//	ShredHalf().Gone drops the scratch-volume check (`return true, nil` after it)  GREEN, 7/7
//
// The first is the one that matters, and it is this unit's OWN fix property: 24ZERO-P3 exists because a
// destroy step on the irreversible path may not have a signature with nowhere to put a failure — and a
// `Zeroize() error` that answers nil regardless has the signature and none of the property. The reviewer
// froze that contract and then wrote seven gates, none of which ever constructed a mission whose destroy
// FAILS. G-PT-a drives ShredCorpusFile directly, so the propagation
//
//	shredFile -> shredDBFiles -> SealedDB.Scrub -> SealedStore.Zeroize
//
// was gated at the bottom link and asserted at the top link ONLY IN THE SUCCEEDING DIRECTION (G-PT-g's
// anti-vacuity nil on a healthy mission). Rows 2 and 3 are the same hole at the two middle links.
//
// THE REVIEWER'S ERROR, NAMED. This is the fourth acceptance in a row where the builder's `## HOLES`
// found something the gate could not see, and the third where what it found was the reviewer's own blind
// spot. The pattern is specific enough to write down: the gate exercised the FAILING direction where a
// failure was easy to construct (a chmod on a temp dir) and the SUCCEEDING direction where it was not (a
// real mission on a real RAM disk), and the seam between them is where the property lives. Constructing
// the hard fixture is the work; skipping it and calling the composition covered is the disease.
//
// WHAT THESE TWO GATES OBSERVE, AND WHAT THEY STILL DO NOT.
//
//	G-PT-h  a REAL sealed mission whose working plaintext CANNOT be unlinked: Zeroize refuses, and names
//	        the file that is still there. Rows 1 and 2. Row 3 is closed inside G-PT-a instead (its refusal
//	        must now name EVERY survivor, not just the first) — CONTRACT.md change log entry 2.
//	G-PT-i  the state where the two conjuncts of `Gone` DISAGREE: the working files are destroyed and the
//	        scratch volume is still mounted. Row 4.
//
// Both need a mountable RAM scratch and SKIP where the host has none, exactly as G-PT-g does; G-PT-a …
// G-PT-f carry the finding deterministically without hardware. What remains unobserved is unchanged and
// is stated in CONTRACT.md §4 — `main`'s wiring, and a locked box's filesystem behaviour.

package zeroizeplaintext

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// ptOpenRealMission opens a genuine sealed mission on a genuine RAM-backed scratch, and guarantees it is
// torn down however the test ends. It SKIPS where the host cannot mount one — never fails, and never
// silently passes: G-PT-a … G-PT-f carry 24ZERO-P3 deterministically where this skips.
//
// The cleanup calls Zeroize unconditionally. That is safe BECAUSE Zeroize is idempotent (scratchStop is
// cleared on success only; a second detach of a detached device would otherwise fail), which is a real
// constraint the contract does not state — REPORT-24ZERO-P3 records it, and G-PT-g depends on it too. A
// leaked RAM disk is a plaintext leak that outlives the test run: prover pass 36 found 345 attached
// `ram://` devices on this box and read a mission canary out of one of them three days later
// (24SWEEP-P1). A gate for the crypto-shred that leaks mission scratches would be its own antipattern.
func ptOpenRealMission(t *testing.T) *knowledge.SealedStore {
	t.Helper()
	base := t.TempDir()
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("setup: dek: %v", err)
	}
	ss, err := knowledge.OpenSealed(filepath.Join(base, "corpus.sealed"), dek, "g-pt-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil. G-PT-a…G-PT-f carry "+
			"24ZERO-P3 deterministically without it.", err)
	}
	t.Cleanup(func() { _ = ss.Zeroize() })
	return ss
}

// ptLockExistingUnwritable makes every file of the working set that EXISTS non-writable, and the directory
// holding them non-unlinkable. It is ptLockUnwritable with one difference — a mission scratch holds
// whichever sidecars sqlite has actually written, so a missing one is not a broken fixture.
//
// BOTH halves are load-bearing, for the reason ptLockUnwritable's comment gives in full: shredFile
// OVERWRITES with random bytes and fsyncs BEFORE unlinking, so over a WRITABLE file in a locked directory
// the surviving file no longer carries a byte of the mission and the plaintext really was destroyed. The
// state the prover measured is `OpenFile(O_WRONLY)` itself failing.
func ptLockExistingUnwritable(t *testing.T, dir, main string) {
	t.Helper()
	locked := 0
	for _, p := range ptPaths(main) {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := os.Chmod(p, 0o400); err != nil {
			t.Fatalf("setup: chmod 0400 %s: %v", p, err)
		}
		locked++
	}
	if locked == 0 {
		t.Fatalf("SETUP BROKEN: nothing of the working set exists at %s — there is no mission plaintext to "+
			"fail to destroy, so the refusal this gate is about could not arise.", main)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("setup: chmod 0500 %s: %v", dir, err)
	}
	t.Cleanup(func() {
		// Best-effort and deliberately un-asserted: by the time this runs the volume may be detached, and
		// a chmod on a path that no longer exists is the outcome we wanted.
		_ = os.Chmod(dir, 0o700)
		for _, p := range ptPaths(main) {
			_ = os.Chmod(p, 0o600)
		}
	})
	if f, err := os.OpenFile(main, os.O_WRONLY, 0); err == nil {
		_ = f.Close()
		t.Fatalf("SETUP BROKEN: %s is still writable at 0400 — this host does not enforce file permissions "+
			"on the mission scratch (mounted `noowners`, or running as root), so the overwrite would "+
			"succeed and this gate would be asserting over a mission that WAS shredded.", main)
	}
	probe := filepath.Join(dir, "unlink-probe")
	if err := os.WriteFile(probe, []byte("x"), 0o600); err == nil {
		_ = os.Remove(probe)
		t.Fatalf("SETUP BROKEN: %s is still writable at 0500 — this host does not enforce directory "+
			"permissions here, so nothing below can fail to be unlinked and the gate would pass vacuously.", dir)
	}
}

// G-PT-h — THE FIX PROPERTY IN THE FAILING DIRECTION. A real mission whose working plaintext cannot be
// destroyed, and the destroy step SAYS SO.
//
// Every gate before this one asked the destroy chain to succeed, or asked its bottom link alone to fail.
// This asks the TOP of the chain — the function an operator's zeroize actually reaches — to carry a
// failure up from the bottom. `Zeroize() error` that answers nil regardless is measured green against all
// seven of those; it is red against this one.
func TestGPTh_AFailedScrubIsReportedByZeroize(t *testing.T) {
	ss := ptOpenRealMission(t)
	scratch := ss.WorkingDir()
	work := filepath.Join(scratch, "work.db")
	if _, err := os.Stat(work); err != nil {
		t.Fatalf("SETUP BROKEN: no working DB at %s (%v) — OpenSealed decrypts the mission to this path, so "+
			"if it is not here the fixture is not a mission.", work, err)
	}
	ptLockExistingUnwritable(t, scratch, work)

	err := ss.Zeroize()
	if err == nil {
		t.Fatalf("G-PT-h FAILED (24ZERO-P3, fix property 2): the mission's working plaintext at %s could NOT "+
			"be destroyed — it is non-writable in a non-unlinkable directory, so the overwrite is refused "+
			"and the unlink is refused — and Zeroize reported SUCCESS.\n\n"+
			"That is the whole finding, in the signature written to close it. `Zeroize() error` returning "+
			"nil over a surviving mission is what `Zeroize()` returning VOID was: shredEffect returns nil, "+
			"cryptoshred finds no survivor, /v1/operator/zeroize answers 200 {\"zeroized\":true}, and the "+
			"operator at the confirm boundary — on a box they are about to lose — is told the mission is "+
			"destroyed while it is readable on the scratch.\n\n"+
			"MEASURED GREEN against the accepted seven-gate set by the builder that wrote this code "+
			"(REPORT-24ZERO-P3 H-pt-7 row 1), which is why this gate exists.", work)
	}
	// It must name the survivor. A refusal that cannot say WHICH file is still there leaves the operator to
	// guess whether the mission is readable, and the whole point of naming halves is undone one layer down.
	if !strings.Contains(err.Error(), filepath.Base(work)) {
		t.Fatalf("G-PT-h FAILED: Zeroize refused but does not name what survived (%q). The operator reads "+
			"this string at the confirm boundary (gates/zeroize-shred/CONTRACT.md Forbidden #4).", err.Error())
	}

	// WHY THE NAME CHECK IS ALSO THE RIGHT-REASON CONTROL, and why there is no os.Stat here. Zeroize
	// attempts every step, so it detaches the scratch after the scrub fails — by the time this line runs the
	// mount point is gone and the filesystem cannot be asked whether the plaintext survived. What can be
	// asked is whether the refusal is the SHRED's: the working DB's basename reaches this string only from
	// the shred report, and the setup guards above have already established that the file genuinely could
	// not be overwritten or unlinked. The anti-vacuity direction — a Zeroize that refuses every call,
	// including on a healthy mission — is G-PT-g's, which requires a nil there, so it is not re-asserted
	// here over a fixture that cannot distinguish it.
	//
	// This gate deliberately does NOT assert on the wording of the refusal beyond the path. A gate pinned to
	// an implementation's phrasing reds on a reword and teaches the builder that the exam is about strings.
}

// G-PT-i — THE CONJUNCT. `Gone` is "the files are gone AND the volume is no longer mounted", and this is
// the only state where the two halves disagree.
//
// The contract (§3) spells the AND out; nothing observed it. G-PT-g asserts the volume is really gone
// after Zeroize, which checks the DETACH — the destruction — not the observation. Destroy and Gone being
// separable is the entire subject of this unit, so the one place they are allowed to collapse must not be
// inside the observation's own definition.
//
// AND IT IS NOT CEREMONY. An unlinked file on a mounted RAM disk is unlinked, not destroyed: the volume is
// still there to be read, and the project has measured every step of that — a sandboxed compute job read
// /Volumes/sc-*/work.db-wal out of a live mission (24SBOX-P1); a killed run left the volume mounted with a
// plaintext WAL until reboot (24L23-F2); the sweep meant to clear those unmounts without detaching and
// leaves the device attached with the mission on it, readable three days later (24SWEEP-P1).
func TestGPTi_AMountedScratchIsNotAnAbsence(t *testing.T) {
	ss := ptOpenRealMission(t)
	scratch := ss.WorkingDir()
	work := filepath.Join(scratch, "work.db")

	// Destroy the FILES and nothing else, through the product's own exported destroyer. The volume stays
	// mounted — which is the state a scrub-succeeded/detach-failed zeroize leaves behind, and the state
	// ramscratch_darwin.go's `_ = hdiutil detach -force` used to produce silently on every failure.
	if err := knowledge.ShredCorpusFile(work); err != nil {
		t.Fatalf("SETUP BROKEN: could not destroy the working set at %s (%v) — this gate is about what is "+
			"observed AFTER a successful file shred, so it has nothing to assert over.", work, err)
	}
	for _, p := range ptPaths(work) {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("SETUP BROKEN: %s is still on disk after the shred — the fixture is not the "+
				"files-gone/volume-mounted state.", p)
		}
	}
	if _, err := os.Stat(scratch); err != nil {
		t.Fatalf("SETUP BROKEN: the scratch volume %s is not mounted (%v) — there is no disagreement between "+
			"the two conjuncts to observe.", scratch, err)
	}

	gone, err := ss.ShredHalf().Gone()
	if err != nil {
		t.Fatalf("G-PT-i FAILED: the third half's observation could not be made over a mounted scratch whose "+
			"working files are gone: %v. Nothing here is unreadable; if this state cannot be described, the "+
			"box cannot describe the ordinary outcome of a failed detach either.", err)
	}
	if gone {
		t.Fatalf("G-PT-i FAILED (24ZERO-P3, fix property 3): the working files are destroyed, the mission's "+
			"scratch volume %s is STILL MOUNTED, and the third half reports the working plaintext GONE.\n\n"+
			"The contract's definition is a conjunction — nothing at the working path or its sidecars AND "+
			"the scratch volume no longer mounted — and this is the one state that tells the two apart. "+
			"\"The volume is still mounted\" is \"the plaintext is still there\": the blocks are in an "+
			"attached device that nothing has released, a sandboxed compute job has already been measured "+
			"reading a live mission off one (24SBOX-P1), and a sweep that unmounted without detaching left "+
			"a canary readable three days later (24SWEEP-P1). cryptoshred then finds no survivor and the "+
			"confirm boundary answers 200 {\"zeroized\":true} over a mission the operator can still lose.\n\n"+
			"MEASURED GREEN against the accepted seven-gate set by the builder that wrote this code "+
			"(REPORT-24ZERO-P3 H-pt-7 row 4), which is why this gate exists.", scratch)
	}
}
