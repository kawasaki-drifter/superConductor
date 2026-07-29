//go:build gate

// G-PT-a … G-PT-g — OPEN-FINDINGS 24ZERO-P3: THE CRYPTO-SHRED'S THIRD HALF REPORTS NOTHING BECAUSE IT
// CANNOT.
//
// REVIEWER-AUTHORED FIRST. The frozen signatures, the full table and the caller obligations are
// gates/zeroize-plaintext/CONTRACT.md. Three of the five signatures this file uses return `void` today, so
// this package does not compile — that is correct and it is the point: `err := knowledge.ShredCorpusFile(p)`
// is a compile error against a function with nowhere to put a failure, and the compile error IS the
// finding.
//
// THE DEFECT, MEASURED (prover pass 35), all RUN in a throwaway clone:
//
//	knowledge.ShredCorpusFile over a non-writable file in a non-unlinkable dir  -> returns VOID; the main
//	                                                                              file AND -wal survive
//	                                                                              byte-identical, canary
//	                                                                              present
//	SealedDB.Scrub() on a REAL RAM-backed mission scratch                       -> returns VOID;
//	                                                                              /Volumes/sc-*/work.db
//	                                                                              61440 bytes, canary
//	                                                                              present
//	main.go's shredEffect, BOTH cryptoshred halves succeeding                   -> <nil> -> 200
//	                                                                              {"zeroized":true} over a
//	                                                                              readable mission
//
// WHY NOTHING SAW IT, AND WHAT THAT DICTATES ABOUT THIS FILE'S SHAPE. 24ZERO-P2's fix installed a rule
// about ERROR VALUES — "its error is never discarded" — and `SealedStore.Zeroize`, `SealedDB.Scrub`,
// `shredDBFiles` and `shredFile` all return VOID. A function with no error to discard cannot be caught by
// a rule about discarded errors, so G-SHRED-a…h are complete against a contract that was short by one
// half, A04 is Go-blind, and there is no `|| true` to match. Three mechanisms, none of which could see an
// absent return type. Hence: the destroy steps gain error returns, the observation becomes a function of
// its own, and both are gated where a gate can DRIVE them rather than wait for a box to fail.
//
// THE ORACLE IS ALWAYS THE FILESYSTEM, NEVER THE RETURN OF THE DESTRUCTION. Every assertion below asks
// what is still on disk. "Scrub returned" is precisely the evidence 24ZERO-P3 is about accepting.
//
// THE ANTI-VACUITY HALVES ARE G-PT-b AND G-PT-f, AND WITHOUT THEM THE REST IS THEATRE. A
// `ShredCorpusFile` that always errors satisfies G-PT-a; a `WorkingPlaintextGone` hard-wired to `false`
// satisfies G-PT-c, G-PT-d and G-PT-e. Each of those is an appliance that can NEVER complete a zeroize,
// and an operator who cannot destroy a box they are about to lose has the worst version of this finding,
// not the cautious one.

package zeroizeplaintext

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/core/cryptoshred"
	"superconductor/services/knowledge"
)

// The sqlite sidecars. `-wal` is not one of three equals here: it is where the prover's canary actually
// was — 103032 bytes of mission plaintext with the main DB already gone.
var ptSidecars = []string{"-wal", "-shm", "-journal"}

// ptCanary is written into every fixture file so a survivor can be shown to still CARRY mission plaintext
// rather than merely to exist. A constant, not random: when a gate reds, the operator reads it in the
// failure and sees at a glance that this is the mission's own bytes.
var ptCanary = []byte("CANARY-24ZERO-P3-8f1c-working-plaintext-must-not-survive-zeroize")

// ptWriteWorkingSet lays down a working DB and its sidecars, each carrying the canary, and returns the
// main path. Every file is 0600 and the directory is writable — the ordinary state.
func ptWriteWorkingSet(t *testing.T, dir string) string {
	t.Helper()
	main := filepath.Join(dir, "work.db")
	for _, p := range append([]string{main}, ptPaths(main)[1:]...) {
		body := append(append([]byte(nil), ptCanary...), []byte(" "+filepath.Base(p))...)
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatalf("setup: write %s: %v", p, err)
		}
	}
	return main
}

// ptPaths is the working set: the main path followed by its sidecars.
func ptPaths(main string) []string {
	out := []string{main}
	for _, s := range ptSidecars {
		out = append(out, main+s)
	}
	return out
}

// ptLockUnwritable is the prover's fixture and BOTH halves of it are load-bearing: the files become
// NON-WRITABLE and the directory becomes non-unlinkable (0500 — readable and traversable, not writable).
//
// Measured while authoring this gate, and it is why the fixture is not simply a locked directory:
// `shredFile` OVERWRITES a file with random bytes and fsyncs BEFORE unlinking it. Over a WRITABLE file in
// a locked directory the overwrite succeeds, the unlink fails, and the surviving file no longer carries a
// byte of the mission — the plaintext really is destroyed and the only thing left is litter. That is not
// this finding. The state the prover measured is `OpenFile(path, O_WRONLY)` itself failing, which drops
// `shredFile` into its `os.Remove` fallback, which fails too — and then the file survives BYTE-IDENTICAL
// with the canary in it. A gate that locked only the directory would be asserting over a mission that was
// successfully shredded, which is the fixture-that-is-not-the-state failure (docs/04 #3).
func ptLockUnwritable(t *testing.T, dir, main string) {
	t.Helper()
	for _, p := range ptPaths(main) {
		if err := os.Chmod(p, 0o400); err != nil {
			t.Fatalf("setup: chmod 0400 %s: %v", p, err)
		}
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("setup: chmod 0500 %s: %v", dir, err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(dir, 0o700)
		for _, p := range ptPaths(main) {
			_ = os.Chmod(p, 0o600)
		}
	})
	// The files must genuinely refuse a write, or shredFile's overwrite succeeds and the plaintext is
	// destroyed after all — see the note above.
	if f, err := os.OpenFile(main, os.O_WRONLY, 0); err == nil {
		_ = f.Close()
		t.Fatalf("SETUP BROKEN: %s is still writable at 0400 — this host does not enforce file "+
			"permissions for this user (running as root?), so the overwrite would succeed and this gate "+
			"would be asserting over a mission that WAS shredded.", main)
	}
	// The fixture must actually BE the state the finding is about, or every assertion below is an
	// assertion about nothing (docs/04 #3).
	probe := filepath.Join(dir, "unlink-probe")
	if err := os.WriteFile(probe, []byte("x"), 0o600); err == nil {
		_ = os.Remove(probe)
		t.Fatalf("SETUP BROKEN: %s is still writable at 0500 — this host does not enforce directory "+
			"permissions for this user (running as root?), so nothing below can fail to be unlinked and "+
			"the gate would pass vacuously.", dir)
	}
}

// G-PT-a — THE FINDING, the destroy half. The plaintext cannot be removed and the destruction says so.
func TestGPTa_AFailedShredIsReported(t *testing.T) {
	dir := t.TempDir()
	main := ptWriteWorkingSet(t, dir)
	ptLockUnwritable(t, dir, main)

	err := knowledge.ShredCorpusFile(main)
	if err == nil {
		t.Fatal("G-PT-a FAILED (24ZERO-P3): the working plaintext could not be removed and ShredCorpusFile " +
			"reported SUCCESS.\n\n" +
			"MEASURED (prover pass 35): over a non-writable file in a non-unlinkable directory this returns " +
			"and the main file AND its -wal survive BYTE-IDENTICAL with the mission canary in them. It is " +
			"the one step that destroys the mission's working plaintext, and 24ZERO-P2's discipline — `its " +
			"error is never discarded` — could never reach it, because a function returning nothing has no " +
			"error to discard. `SealedStore.Zeroize` then returns nil, `shredEffect` returns nil, and " +
			"/v1/operator/zeroize answers 200 {\"zeroized\":true} while the plaintext is readable on the " +
			"still-mounted scratch. docs/00 §3.")
	}
	// EVERY survivor, not just the first — AMENDED AT ACCEPTANCE, 2026-07-29 (CONTRACT.md change log #2).
	// This asserted only `filepath.Base(main)`, which the FIRST survivor satisfies, and the builder
	// measured the consequence: `shredDBFiles` short-circuiting on the first failure (`return err` inside
	// the loop) left all seven gates GREEN (REPORT-24ZERO-P3, H-pt-7 row 3). That is the idiomatic Go loop,
	// it is the most likely of these defects to arrive in a real commit, and it costs two things — every
	// path skipped is a piece of the mission that stays readable (a main DB that cannot be unlinked is not
	// a reason to leave the -wal beside it), and a refusal assembled from a partial attempt reads like a
	// complete list to the operator holding it. `core/cryptoshred`'s G-SHRED-f gates exactly this one layer
	// up; the layer below had no counterpart.
	//
	// The -wal check is the discriminating one: "work.db" is a substring of "work.db-wal", so a refusal
	// naming only the main file passes a naive check on the main file's name alone.
	for _, p := range ptPaths(main) {
		if !strings.Contains(err.Error(), filepath.Base(p)) {
			t.Fatalf("G-PT-a FAILED: %s survived the shred and the refusal does not name it (%q). A partial "+
				"shred that cannot say WHICH files are still there leaves the operator to guess whether the "+
				"mission is readable, and a shred that stops at the first survivor leaves the rest of the "+
				"mission on disk as well (gates/zeroize-shred/CONTRACT.md Forbidden #4 and G-SHRED-f, the "+
				"same two rules one half over).", p, err.Error())
		}
	}

	// CONTROL: the plaintext really is still there, and it really is still the mission's. Without this the
	// gate would pass over a ShredCorpusFile that erred for some unrelated reason having destroyed
	// everything — a refusal that is right about the outcome for the wrong reason is not evidence.
	for _, p := range ptPaths(main) {
		body, rerr := os.ReadFile(p)
		if rerr != nil {
			t.Fatalf("G-PT-a SETUP: %s was removed after all (%v) — the fixture did not construct the "+
				"unremovable state, so the refusal above is about something else.", p, rerr)
		}
		if !bytes.Contains(body, ptCanary) {
			t.Fatalf("G-PT-a SETUP: %s survives but no longer carries the canary — the fixture is not the "+
				"state the finding is about.", p)
		}
	}
}

// G-PT-b — THE ANTI-VACUITY HALF of the destroy. Without it, a ShredCorpusFile that refuses every call
// satisfies G-PT-a, and an appliance that cannot scrub its own plaintext is the worst version of this
// finding rather than a safe one.
func TestGPTb_AnOrdinaryShredSucceedsAndTakesTheSidecars(t *testing.T) {
	dir := t.TempDir()
	main := ptWriteWorkingSet(t, dir)

	if err := knowledge.ShredCorpusFile(main); err != nil {
		t.Fatalf("G-PT-b FAILED (anti-vacuity): an ordinary working DB in a writable directory could not be "+
			"shredded: %v.\n\nAn operator who cannot destroy a box they are about to lose has the worst "+
			"version of 24ZERO-P3, not a cautious one. Every refusal gate in this file is satisfied by a "+
			"shred that always fails; this is the one that is not.", err)
	}
	for _, p := range ptPaths(main) {
		if _, serr := os.Stat(p); serr == nil {
			t.Fatalf("G-PT-b FAILED: ShredCorpusFile reported success and %s is STILL THERE. Reporting a "+
				"destruction it did not perform is 24ZERO-P3 from the other end.", p)
		}
	}
}

// G-PT-c — the observation, with the plaintext present.
func TestGPTc_PresentPlaintextIsObservedPresent(t *testing.T) {
	dir := t.TempDir()
	main := ptWriteWorkingSet(t, dir)

	gone, err := knowledge.WorkingPlaintextGone(main)
	if err != nil {
		t.Fatalf("G-PT-c FAILED: the observation could not be made over an ordinary readable working set: %v", err)
	}
	if gone {
		t.Fatal("G-PT-c FAILED (24ZERO-P3): the working DB and all three sidecars are on disk carrying the " +
			"mission canary, and the observation reports the plaintext GONE.\n\n" +
			"This is the half that gives `cryptoshred.Shred` something to be right about. An observation " +
			"that answers a constant makes the whole composition — nine certified mutants of it — correct " +
			"over nothing, and the confirm boundary answers {\"zeroized\":true} on no evidence at all.")
	}
}

// G-PT-d — THE MEASURED SHAPE. The main DB is gone and the WAL is not.
//
// This is where the prover's canary actually was: 103032 bytes in `/Volumes/sc-*/work.db-wal`, read out
// of a live mission by a sandboxed compute job (24SBOX-P1). An observation that stats the main path and
// stops answers "gone" over the entire mission, and it answers it to the one caller that cannot be told
// twice.
func TestGPTd_ASurvivingSidecarIsSurvivingPlaintext(t *testing.T) {
	for _, sidecar := range ptSidecars {
		t.Run(strings.TrimPrefix(sidecar, "-"), func(t *testing.T) {
			dir := t.TempDir()
			main := filepath.Join(dir, "work.db")
			leftover := main + sidecar
			if err := os.WriteFile(leftover, ptCanary, 0o600); err != nil {
				t.Fatalf("setup: write %s: %v", leftover, err)
			}
			// The main DB is genuinely absent: this is a scrub that got the file it aimed at and left the
			// sidecar behind, which is the outcome the prover measured, not a hypothetical one.
			if _, err := os.Stat(main); err == nil {
				t.Fatalf("SETUP BROKEN: %s exists; this subtest is about the MAIN file being gone.", main)
			}

			gone, err := knowledge.WorkingPlaintextGone(main)
			if err != nil {
				t.Fatalf("G-PT-d FAILED: the observation could not be made: %v", err)
			}
			if gone {
				t.Fatalf("G-PT-d FAILED (24ZERO-P3): %s carries the mission canary and the observation "+
					"reports the working plaintext GONE.\n\n"+
					"MEASURED on a real mission scratch: work.db-wal, 103032 bytes, canary present, with "+
					"the main DB already removed — and a sandboxed compute job read it (24SBOX-P1). "+
					"sqlite's write-ahead log holds committed mission content that has not been "+
					"checkpointed into the main file, so `-wal` is not debris beside the plaintext, it IS "+
					"the plaintext. An observation that stats one path answers for a mission it never "+
					"looked at.", leftover)
			}
		})
	}
}

// G-PT-e — "I cannot tell whether it is gone" is never "it is gone". The same rule as
// gates/zeroize-shred's G-SHRED-e and gates/provision-dek's row 7, in the direction where being wrong is
// unrecoverable.
func TestGPTe_AnUnobservablePathIsNotAnAbsence(t *testing.T) {
	dir := t.TempDir()
	inner := filepath.Join(dir, "scratch")
	if err := os.Mkdir(inner, 0o700); err != nil {
		t.Fatalf("setup: mkdir: %v", err)
	}
	main := ptWriteWorkingSet(t, inner)
	if err := os.Chmod(inner, 0o000); err != nil {
		t.Fatalf("setup: chmod 0000: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(inner, 0o700) })
	if _, err := os.Stat(main); err == nil {
		t.Fatal("SETUP BROKEN: the working DB is still stat-able under a 0000 directory — this host does " +
			"not enforce directory permissions for this user (running as root?), so there is no " +
			"cannot-tell state to observe.")
	}

	gone, err := knowledge.WorkingPlaintextGone(main)
	if gone {
		t.Fatalf("G-PT-e FAILED (24ZERO-P3): the working path could not be examined and the observation "+
			"reported the plaintext GONE (err=%v).\n\n"+
			"The plaintext is sitting there, unchanged, behind a directory this process cannot enter. Only "+
			"POSITIVE evidence of absence may be reported as absence — a confirm boundary that answers "+
			"{\"zeroized\":true} because it could not look is worse than one that answers nothing.", err)
	}
	if err == nil {
		t.Fatal("G-PT-e FAILED: the observation reported (false, nil) — still there, no problem — when the " +
			"truth is that it could not tell. cryptoshred records both as survivors, so the endpoint " +
			"refuses either way; what is lost is the CAUSE, and an operator told `the plaintext is still " +
			"there` goes looking for a file, while one told `EACCES on the scratch directory` fixes the " +
			"box. The two are different situations and the error is where the difference lives.")
	}
}

// G-PT-f — THE ANTI-VACUITY HALF of the observation. Absence must be establishable, or no zeroize ever
// completes: cryptoshred reads a half whose Gone says otherwise as a SURVIVOR, so an observation that can
// only ever answer "still there" turns every successful shred into a 500.
func TestGPTf_AGenuinelyEmptyWorkingPathIsGone(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "work.db")

	gone, err := knowledge.WorkingPlaintextGone(main)
	if err != nil {
		t.Fatalf("G-PT-f FAILED: the observation errored over an empty, readable directory: %v.\n\n"+
			"Nothing is there and nothing is wrong; if this cannot be said, the box can never report a "+
			"completed zeroize.", err)
	}
	if !gone {
		t.Fatal("G-PT-f FAILED (anti-vacuity): an empty working path is reported as STILL THERE. Every " +
			"other observation gate in this file is satisfied by a WorkingPlaintextGone hard-wired to " +
			"`false`; this is the one that is not. An appliance that cannot confirm its own shred is the " +
			"worst version of 24ZERO-P3, not the safe one.")
	}
}

// G-PT-g — THE REAL THING, both directions. A genuine sealed mission on a genuine RAM scratch: the third
// half's own observation must say "still there" while the mission is open and "gone" after Zeroize, and
// the canary must really be off the volume.
//
// This is the gate that makes the scratch-volume half of the observation more than frozen text. It needs a
// mountable scratch (`OpenSealed`) and skips where the host has none — the same host reason
// `record-survives-reopen sealed` carries `--skip unreachable` for. G-PT-a … G-PT-f are pure filesystem
// and carry the finding on their own where it skips.
func TestGPTg_TheThirdHalfObservesARealMission(t *testing.T) {
	base := t.TempDir()
	sealedPath := filepath.Join(base, "corpus.sealed")

	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("setup: dek: %v", err)
	}
	ss, err := knowledge.OpenSealed(sealedPath, dek, "g-pt-g-probe", 64)
	if err != nil {
		t.Skipf("OpenSealed unavailable (%v) — the RAM scratch needs macOS hdiutil. G-PT-a…G-PT-f carry "+
			"24ZERO-P3 deterministically without it; what is skipped here is only the SCRATCH VOLUME half "+
			"of the observation.", err)
	}
	zeroized := false
	t.Cleanup(func() { // a leaked RAM disk is a plaintext leak, on every path including a failing one
		if !zeroized {
			_ = ss.Zeroize()
		}
	})
	scratch := ss.WorkingDir()

	half := ss.ShredHalf()
	if half.Name != "working plaintext" {
		t.Fatalf("G-PT-g FAILED: the third half is named %q, want \"working plaintext\" verbatim. The name "+
			"is what an operator reads in the 500 body when this half survives, and it is the only thing "+
			"telling them their mission is still READABLE rather than merely still WRAPPED — the two have "+
			"opposite consequences (gates/zeroize-shred/CONTRACT.md, G-SHRED-d).", half.Name)
	}
	if half.Destroy == nil || half.Gone == nil {
		t.Fatalf("G-PT-g FAILED: the third half is not wired (Destroy==nil: %v, Gone==nil: %v). "+
			"cryptoshred records that as a survivor (G-SHRED-g), which is correct and is not a substitute "+
			"for the half being real.", half.Destroy == nil, half.Gone == nil)
	}

	// (1) The mission is open and its working plaintext is on a mounted volume. The observation must be
	// able to SAY SO — this is the half of the discrimination that a constant `true` destroys, and a
	// constant `true` is 24ZERO-P3 exactly.
	gone, gerr := half.Gone()
	if gerr != nil {
		t.Fatalf("G-PT-g FAILED: the third half's observation could not be made over an OPEN mission: %v", gerr)
	}
	if gone {
		t.Fatalf("G-PT-g FAILED (24ZERO-P3): the mission is open, its scratch is mounted at %s, and the "+
			"third half reports the working plaintext GONE.\n\nThen `cryptoshred.Shred` finds no survivor "+
			"however the scrub went, `shredEffect` returns nil and /v1/operator/zeroize answers 200 "+
			"{\"zeroized\":true} over a readable mission — which is the measurement in the finding, "+
			"verbatim.", scratch)
	}

	// (2) The destruction, through the shipping path, with its error no longer discarded.
	if zerr := ss.Zeroize(); zerr != nil {
		t.Fatalf("G-PT-g FAILED (anti-vacuity): Zeroize could not destroy the working plaintext of a "+
			"healthy mission: %v", zerr)
	}
	zeroized = true

	// (3) ...and the observation agrees, independently. `Gone` is asked AFTER `Destroy` ran — the ordering
	// G-SHRED-h gates in the composition, executed here for real.
	gone, gerr = half.Gone()
	if gerr != nil {
		t.Fatalf("G-PT-g FAILED: the observation could not be made after a successful Zeroize: %v", gerr)
	}
	if !gone {
		t.Fatal("G-PT-g FAILED: Zeroize reported success and the third half's own observation still reports " +
			"the working plaintext present. One of the two is wrong, and the observation is the one the " +
			"confirm boundary is entitled to believe.")
	}

	// (4) THE EFFECT ITSELF, not the report of it. `docs/00` §3 is about bytes, and a scratch volume that
	// is still mounted is plaintext at rest whatever any function returned.
	if _, serr := os.Stat(scratch); serr == nil {
		t.Fatalf("G-PT-g FAILED: the mission scratch %s is STILL MOUNTED after Zeroize, and both the "+
			"destruction and the observation called it destroyed. `_ = hdiutil detach -force` "+
			"(ramscratch_darwin.go:39) is on the irreversible path: \"the volume is still mounted\" is "+
			"\"the plaintext is still there\" (24ZERO-P3 fix property 3).", scratch)
	}

	// And the composition, over the real half: a shred containing only this half must now report success,
	// which is the end-to-end anti-vacuity control for wiring it in at all.
	if serr := cryptoshred.Shred(ss.ShredHalf()); serr != nil {
		t.Fatalf("G-PT-g FAILED: cryptoshred.Shred over the working-plaintext half of a destroyed mission "+
			"refused: %v (survived: %q). This is the PBKDF2-mode shred in full — one half, genuinely "+
			"attempted, honestly reported — and if it cannot succeed on a mission that is demonstrably "+
			"gone, that mode can never complete a zeroize.", serr, cryptoshred.Survived(serr))
	}
}
