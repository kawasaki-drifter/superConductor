//go:build gate

// G-SPC-e — OPEN-FINDINGS 24SPILL-P42 (MED): THE PRESENT-BUT-UNREADABLE ARM IS A SWITCH ON "DID THE READ
// SUCCEED", AND THE COMPLEMENT OF THAT IS NOT A CENSUS.
//
// REVIEWER-AUTHORED, GATE FIRST, BEFORE THE FIX.
//
// G-SPC-c's five states are ones where artefact.ReadWhole returned err == nil (the buffer was delivered and
// Decrypt then failed). Every other state ReadWhole/OpenRegular can produce falls through to
// `default: return nil, fmt.Errorf("knowledge: sealed store: %w", err)` — a raw wrap that:
//
//   (a) does not name the commitment (worse than absentStoreRefusal, by G-SPC-c's own observable)
//   (b) for oversized artefacts, forwards artefact.ReadWhole's own "take it out of the path" advice —
//       the sentence absentStoreRefusal and unreadableStoreRefusal exist to intercept (P-c)
//
// TWO STATES MEASURED BY 24SPILL-P42'S PROVER PASS (and the first of the two IS a call to remove the
// mission in the existing code):
//
//   PRESENT, mode 0000 (EACCES) → "knowledge: open sealed db: knowledge: sealed store: open .../store.db:
//   permission denied" — does not name the commitment, gives no recovery.
//
//   PRESENT and a directory → "knowledge: open sealed db: knowledge: sealed store: open .../store.db:
//   is a directory" — same defect.
//
// THE FIX: the default arm now checks os.Stat(sealedPath). If the file is present, it routes to
// unreadableStoreRefusal (naming the commitment, same standard G-SPC-c established). For oversized
// artefacts, the cause is reworded to remove "take it out of the path".
//
// WHAT THIS ARM DOES NOT DRIVE, SAID OUT LOUD:
//   - EIO (disk hardware error): not producible in a unit fixture.
//   - Oversized apparent size: requires sparse file creation or a fixture larger than bound.
//     The structural fix (routing all default-arm cases through unreadableStoreRefusal) closes the
//     path regardless; the oversized-specific P-c wording is verified by code review.
//
// MUTANT: revert the default arm to `return nil, fmt.Errorf("knowledge: sealed store: %w", err)`.
// The EACCES case produces a refusal that does NOT name the commitment → the arm goes RED.

package sealspace

import (
	"os"
	"strings"
	"testing"
)

func TestGSpcE_ReadFailArmsNamingCommitmentAndNotTellingOperatorToRemove(t *testing.T) {
	dir := t.TempDir()
	m := newMission(t, "e", dir, scratchMB)
	provisionAndSeal(t, m)

	intact, err := os.ReadFile(m.sealedPath)
	if err != nil || len(intact) == 0 {
		t.Fatalf("G-SPC-e SETUP: no sealed artefact after honest boot (%d B, %v)", len(intact), err)
	}
	commitment := commitmentBeside(t, m.sealedPath)

	restore := func() {
		// chmod first (EACCES case leaves mode 0000), remove before write (directory case).
		_ = os.Chmod(m.sealedPath, 0o600)
		_ = os.RemoveAll(m.sealedPath)
		if werr := os.WriteFile(m.sealedPath, intact, 0o600); werr != nil {
			t.Fatalf("G-SPC-e FIXTURE: restoring artefact: %v", werr)
		}
	}

	// THE STANDARD — same as G-SPC-c: the removed state names the commitment.
	if rerr := os.Remove(m.sealedPath); rerr != nil {
		t.Fatalf("G-SPC-e FIXTURE: removing for standard: %v", rerr)
	}
	_, absentErr := m.open()
	if absentErr == nil {
		t.Fatalf("G-SPC-e SETUP: removed sealed store opened — cannot establish standard")
	}
	if !strings.Contains(absentErr.Error(), commitment) {
		t.Fatalf("G-SPC-e SETUP: absent refusal does not name commitment — no standard: %v", absentErr)
	}
	restore()

	for _, tc := range []struct {
		name  string
		setup func()
	}{
		{"EACCES — present, mode 0000 (permission denied)", func() {
			if err := os.Chmod(m.sealedPath, 0o000); err != nil {
				t.Fatalf("G-SPC-e FIXTURE: chmod 0000: %v", err)
			}
		}},
		{"directory — sealed path replaced by a directory", func() {
			if err := os.Remove(m.sealedPath); err != nil {
				t.Fatalf("G-SPC-e FIXTURE: remove for dir: %v", err)
			}
			if err := os.Mkdir(m.sealedPath, 0o755); err != nil {
				t.Fatalf("G-SPC-e FIXTURE: mkdir: %v", err)
			}
		}},
	} {
		tc.setup()
		_, err := m.open()
		if err == nil {
			restore()
			t.Fatalf("G-SPC-e FAILED (%s): the mission opened — fixture had no effect", tc.name)
		}

		// P-a: must name the commitment (same standard as absentStoreRefusal).
		if !strings.Contains(err.Error(), commitment) {
			restore()
			t.Fatalf("24SPILL-P42 (P-a): state %q does not name the commitment %q.\n"+
				"  refusal:  %v\n  standard: %v\n\n"+
				"A present-but-unreadable store must reach the standard absentStoreRefusal sets: name the "+
				"commitment so the operator knows a mission was sealed here.", tc.name, commitment, err, absentErr)
		}

		// CONTRACT §3.7: must not be IDENTICAL to absentStoreRefusal.
		if err.Error() == absentErr.Error() {
			restore()
			t.Fatalf("24SPILL-P42 (P-b): state %q is answered word-for-word as the absent state. "+
				"CONTRACT §3.7: routing a present artefact into absentStoreRefusal conflates presence and "+
				"absence (24SPILL-P24 from the other side). refusal: %v", tc.name, err)
		}

		// P-c: must NOT tell the operator to remove the sealed store.
		if strings.Contains(err.Error(), "take it out of the path") {
			restore()
			t.Fatalf("24SPILL-P42 (P-c): state %q tells the operator to remove the sealed store — "+
				"'take it out of the path the appliance was pointed at'. That is exactly what "+
				"absentStoreRefusal exists to prevent. refusal: %v", tc.name, err)
		}

		t.Logf("G-SPC-e PASS state %q => (commitment named, distinct from absent, no remove-advice) %v",
			tc.name, err)
		restore()
	}
}
