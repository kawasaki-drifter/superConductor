//go:build gate

// G-BR-b/c — THE SEAL'S OWN READ, AND THE VOLUME THE UNWINDING EXIT LEAVES BEHIND. Reviewer-authored
// 2026-07-30 against OPEN-FINDINGS `24COST-P2` (MED, prover pass 44), BEFORE any fix exists. See
// CONTRACT.md §2 (BR-2, BR-4) and §3 for why these are two gates over one fixture.
//
// MEASURED by the prover with a volume census around one call:
//
//	OpenSealedDB(sealed, work, key)   PANIC: runtime error: makeslice: cap out of range
//	volumes before: []
//	volumes after:  [/Volumes/sc-p44probe-f0e1fc74]      <- nobody holding a handle
//
// `OpenSealed` mounts the RAM scratch BEFORE it reads the sealed ciphertext and joins `detachOnFailure()`
// into every RETURN-based refusal — four of them, each one built as a fail-closed path was added. THE PANIC
// JOINS NOTHING. That is `24ZERO-P3` fix property 3 (a mounted volume nobody now holds a handle to) on the
// one exit the enumeration does not have, which is `24COST-P1`'s own lesson — *a destruction enumerated
// per-exit is short by whichever exit is added next* — one file over.
//
// THE HONEST LIMIT, and it is why the row is MED and not HIGH: the leaked volume is EMPTY. The panic
// precedes `Decrypt`, so this arm leaks a device, not mission plaintext, and the confidentiality half of
// the tripwire HOLDS. What fails is the refusal being a refusal.
package boundedread

import (
	"crypto/rand"
	"path/filepath"
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// The mission ids are distinctive so a census is about ONE call and nothing else on the operator's box. The
// scratch is mounted at /Volumes/sc-<missionID>-<8 hex> (services/knowledge/ramscratch_darwin.go).
//
// G-BR-b AND G-BR-c HAVE DIFFERENT IDS, AND THAT IS A CORRECTION — builder hole `H-r10-5`, and it is right.
// They shared `gbrprobe`, and G-BR-c's census asserts `len(before) == 0` as a FIXTURE FAILED. Sharing the id
// means the two gates cannot tell each other's scratch from a leak: run without `-p 1`, or concurrently with
// anything else globbing `/Volumes/sc-*`, and G-BR-c reports a fixture failure where there is no defect. It
// behaved correctly under `just gates` and was one flag from a confusing red — which is the same family as
// the recorded gotcha that hdiutil probes collide. A gate whose failure mode is "somebody used a different
// flag" spends its credibility on noise, and the census is the only thing G-BR-c has.
const (
	brScratchMissionID  = "gbrprobe"  // G-BR-b's: the refusal arm, which never censuses
	brScratchMissionIDc = "gbrcprobe" // G-BR-c's: the census arm, which must own its glob
)

// brVolumeCensus lists the mission scratches ONE gate's own calls could have created. It globs the
// filesystem rather than asking the product, because "did the teardown run" answered by the thing that was
// supposed to run it is the shape 24ZERO-P3 exists to stop accepting.
func brVolumeCensus(missionID string) []string {
	got, _ := filepath.Glob("/Volumes/sc-" + missionID + "-*")
	return got
}

// brSweep is the CLEANUP, not the observation. A gate that leaves a RAM disk mounted on the operator's box
// has done the thing it is complaining about; the product's own sweeper is used because it detaches WITHOUT
// -force, so a scratch some other gate is holding is refused rather than pulled out from under it.
func brSweep(t *testing.T, missionID string) {
	t.Helper()
	if leaked := brVolumeCensus(missionID); len(leaked) > 0 {
		detached, errs := knowledge.SweepOrphanedScratch()
		t.Logf("G-BR cleanup: leaked=%v detached=%v errs=%v", leaked, detached, errs)
	}
}

// brOpenSealedSafely calls OpenSealed and CATCHES what escapes, because at HEAD what escapes is a panic and
// a gate whose own process dies reports nothing legible — and, worse here, leaves the volume mounted with
// no cleanup having run.
func brOpenSealedSafely(sealedPath, missionID string) (err error, escaped any) {
	defer func() {
		if r := recover(); r != nil {
			escaped = r
		}
	}()
	dek := make([]byte, 32)
	if _, rerr := rand.Read(dek); rerr != nil {
		return rerr, nil
	}
	ss, oerr := knowledge.OpenSealed(sealedPath, dek, missionID, 64)
	if ss != nil {
		_ = ss.Zeroize()
	}
	return oerr, nil
}

func TestG_BR_b_ASizeTamperedSealedStoreIsRefusedNotUnwound(t *testing.T) {
	base := t.TempDir()
	sealedPath := filepath.Join(base, "corpus.sealed")
	// Real ciphertext-shaped bytes in block 0: the artefact must be a plausible sealed store, so that "it
	// did not decrypt" and "it was never read" stay different statements.
	brPlantSparse(t, sealedPath, []byte("\x00\x01nonce+ciphertext the seal would have to authenticate"))

	t.Cleanup(func() { brSweep(t, brScratchMissionID) })

	err, escaped := brOpenSealedSafely(sealedPath, brScratchMissionID)

	if escaped != nil {
		t.Fatalf("G-BR-b FAILED (24COST-P2): OpenSealed PANICKED over a sealed store claiming %d bytes and "+
			"occupying one block — %v.\n\n"+
			"THIS IS THE SEAL TRIPWIRE'S OWN READ (services/knowledge/seal_db.go:560, `ct, err := "+
			"os.ReadFile(sealedPath)`), and it is on the BOOT PATH under superd/launchd KeepAlive. "+
			"gates/L2.3 tampers with this artefact's CONTENT — seven arms, all refusing correctly — and no "+
			"fixture has ever varied its apparent SIZE, because \"is it a valid ciphertext\" is "+
			"scale-invariant exactly as 24STAGE-P5 recorded \"is it gone\" to be.\n\n"+
			"A REFUSAL IS A RETURN (BR-2). The content-tamper arms produce a legible refusal; this one "+
			"produces a stack trace on a failure path, which docs/00 §5 names directly.", int64(brSparseApparentBytes), escaped)
	}
	if err == nil {
		t.Fatalf("G-BR-b FAILED: OpenSealed returned NO ERROR over a sealed store claiming %d bytes. An "+
			"artefact this box cannot hold is not a mission it may report having opened.", int64(brSparseApparentBytes))
	}
	if !strings.Contains(err.Error(), sealedPath) {
		t.Errorf("G-BR-b FAILED (the honesty half): the open was refused and the refusal never names the "+
			"sealed store: %v.\n\nAn operator reading this at boot has to be told WHICH artefact stopped the "+
			"appliance; a refusal that names nothing is a crash with better manners.", err)
	}
}

// G-BR-c — BR-4, and it is a SEPARATE gate from G-BR-b on purpose (CONTRACT.md §3).
//
// One gate over a two-half fix can see neither half. The bound and the teardown are different halves: the
// first stops the exit being reached, the second makes the exit safe when something else reaches it. This
// gate asserts the second and says nothing about the first — it recovers the panic itself, exactly so that
// a product which still unwinds can still be asked whether it cleaned up on the way out.
func TestG_BR_c_TheUnwindingExitLeavesNoMountedVolume(t *testing.T) {
	base := t.TempDir()
	sealedPath := filepath.Join(base, "corpus.sealed")
	brPlantSparse(t, sealedPath, []byte("\x00\x01nonce+ciphertext the seal would have to authenticate"))

	before := brVolumeCensus(brScratchMissionIDc)
	t.Cleanup(func() { brSweep(t, brScratchMissionIDc) })

	err, escaped := brOpenSealedSafely(sealedPath, brScratchMissionIDc)
	after := brVolumeCensus(brScratchMissionIDc)

	if len(before) != 0 {
		t.Fatalf("G-BR-c FIXTURE FAILED: %d scratch volume(s) named for this gate's mission were already "+
			"mounted before the call (%v), so \"after\" cannot be attributed to it. Detach them and re-run.",
			len(before), before)
	}
	if len(after) == 0 {
		return // Whatever the call did, it left nothing behind. That is the property.
	}

	t.Errorf("G-BR-c FAILED (24COST-P2, BR-4): OpenSealed left %d RAM scratch volume(s) mounted that nobody "+
		"holds a handle to: %v.\n\n"+
		"escaped=%v err=%v\n\n"+
		"MEASURED by the prover as `volumes before: [] -> volumes after: [/Volumes/sc-p44probe-f0e1fc74]`. "+
		"OpenSealed mounts the scratch BEFORE reading the sealed store and joins detachOnFailure() into every "+
		"RETURN-based refusal — the panic joins nothing, because a named-return teardown is only reached if "+
		"the function returns. It is 24ZERO-P3 fix property 3 verbatim on the one exit the enumeration does "+
		"not have.\n\n"+
		"THE TEARDOWN MUST COVER THE NON-RETURN EXIT — a defer, not a fifth copy joined into a fifth return. "+
		"That is 24COST-P1's own lesson (`a destruction enumerated per-exit is short by whichever exit is "+
		"added next`) applied next door, and it is why this gate stays meaningful after the bound lands: with "+
		"BR-1 in place nothing reaches this exit today, and BR-4 is what makes the exit safe for whatever "+
		"reaches it next.\n\n"+
		"This gate has swept them; on the operator's box nothing would have.", len(after), after, escaped, err)
}
