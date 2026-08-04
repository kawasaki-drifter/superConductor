//go:build gate

// G-DEK-i — OPEN-FINDINGS 24SPILL-P24: THE STORE AXIS IS NOT A WILDCARD.
//
// REVIEWER-AUTHORED, added by amendment to a frozen unit (CONTRACT.md §3 row 1, change log #4). RED at
// HEAD. The reason it is an amendment and not a new unit is the whole finding: this contract's truth table
// wrote `anything` over the store axis on the one row that reaches the corner —
//
//	| blob at blobPath         | store at storePath | result               | gate    |
//	| present, readable, n > 0 | anything           | (bytes, Reopen, nil) | G-DEK-d |
//
// — and every OTHER row varies that axis or refuses. A gate cannot reach a corner a frozen contract has
// declared irrelevant, and a mutant is drawn from the gate's own vocabulary, so g-dek-b (the OTHER
// diagonal, blob absent + store present) is as close as this unit ever got.
//
// ⭐ AN AXIS A FROZEN CONTRACT WRITES AS `anything` IS AN AXIS NO GATE OR MUTANT CAN REACH. A wildcard in
// a frozen table is not a statement that the axis does not matter — it is a statement that no one will
// ever look.
//
// WHAT IS BEHIND IT, MEASURED (prover pass 95 §1). In SE custody — the STRONGEST configuration — the
// wrapped DEK survives at <sealedPath>.dek while the sealed store is unlinked; Inspect answers Reopen, the
// DEK unwraps correctly, OpenSealedDB's fs.ErrNotExist arm opens cold, and the appliance re-seals a fresh
// EMPTY store under that same DEK. The box looks provisioned and healthy over a destroyed audit trail.
//
// THIS ARM DOES NOT DEMAND A REFUSAL, AND THAT IS DELIBERATE. Refusing here would brick the window between
// dekblob.Create publishing the blob (cmd/scd/provision.go:~105) and the mission's FIRST Seal, which is a
// whole session long — and docs/00 §5 is "no terminal, ever". What is required is weaker and sufficient:
// the ADJUDICATOR MUST CARRY THE DISTINCTION ITS CALLER NEEDS. Today the two blob-present corners are
// returned byte-identically, so no caller — however careful — can tell a reopen from a wipe. Whether the
// answer becomes a third State, a distinct error, or a refusal is the builder's; that the caller can tell
// them apart is not. The consequence is gated at gates/seal-absence.

package provisiondek

import (
	"testing"

	"superconductor/core/dekblob"
)

// verdict is what a caller can actually read off one Inspect call. If two materially different on-disk
// states produce the same verdict, the caller cannot distinguish them — whatever it does next.
type verdict struct {
	blobLen int
	state   dekblob.State
	refused bool
	errText string
}

func inspectVerdict(store, blob string) verdict {
	b, st, err := dekblob.Inspect(store, blob)
	v := verdict{blobLen: len(b), state: st, refused: err != nil}
	if err != nil {
		v.errText = err.Error()
	}
	return v
}

// distinguishable is the question the caller has to be able to answer. The blob BYTES are identical in
// both corners by construction, so the only discriminators available are the State and whether the call
// refused — comparing the error TEXT as well only makes the test more generous to the fix.
func distinguishable(a, b verdict) bool {
	return a.state != b.state || a.refused != b.refused || a.errText != b.errText
}

// TestGDekI_TheStoreAxisIsNotAWildcard — 24SPILL-P24's evidence half.
//
// Four corners, two axes, printed as a matrix — because a contract that quantified one axis away is
// exactly what this arm exists to stop happening again. The assertion is on the blob-PRESENT diagonal;
// the blob-ABSENT diagonal is the control that proves the comparison can see a difference when there is
// one.
func TestGDekI_TheStoreAxisIsNotAWildcard(t *testing.T) {
	realBlob := []byte("WRAPPED-DEK-FOR-A-REAL-MISSION")
	sealed := []byte("sealed store ciphertext bytes")

	// (blob present, store present) — an ordinary reopen.
	sBothStore, sBothBlob := dekPaths(t)
	writeFileOrFatal(t, sBothStore, sealed, 0o600)
	writeFileOrFatal(t, sBothBlob, realBlob, 0o600)
	blobPresentStorePresent := inspectVerdict(sBothStore, sBothBlob)

	// (blob present, store ABSENT) — THE CORNER. A mission was provisioned; its sealed store is gone.
	sGoneStore, sGoneBlob := dekPaths(t)
	writeFileOrFatal(t, sGoneBlob, realBlob, 0o600)
	blobPresentStoreAbsent := inspectVerdict(sGoneStore, sGoneBlob)

	// (blob absent, store present) — the diagonal g-dek-b already covers: a refusal.
	sLostStore, sLostBlob := dekPaths(t)
	writeFileOrFatal(t, sLostStore, sealed, 0o600)
	blobAbsentStorePresent := inspectVerdict(sLostStore, sLostBlob)

	// (blob absent, store absent) — a genuine first provision.
	sNoneStore, sNoneBlob := dekPaths(t)
	blobAbsentStoreAbsent := inspectVerdict(sNoneStore, sNoneBlob)

	t.Logf("Inspect 2x2 — blob x store:\n"+
		"  present x present : blobLen=%d state=%d refused=%v\n"+
		"  present x ABSENT  : blobLen=%d state=%d refused=%v\n"+
		"  absent  x present : blobLen=%d state=%d refused=%v\n"+
		"  absent  x absent  : blobLen=%d state=%d refused=%v",
		blobPresentStorePresent.blobLen, blobPresentStorePresent.state, blobPresentStorePresent.refused,
		blobPresentStoreAbsent.blobLen, blobPresentStoreAbsent.state, blobPresentStoreAbsent.refused,
		blobAbsentStorePresent.blobLen, blobAbsentStorePresent.state, blobAbsentStorePresent.refused,
		blobAbsentStoreAbsent.blobLen, blobAbsentStoreAbsent.state, blobAbsentStoreAbsent.refused)

	// THE CONTROL, FIRST. On the blob-absent diagonal this unit already varies the store axis, and the two
	// corners are distinguishable. If they were not, the comparison below would be vacuous and the arm
	// would be certifying nothing.
	if !distinguishable(blobAbsentStorePresent, blobAbsentStoreAbsent) {
		t.Fatalf("G-DEK-i SETUP FAILED: the blob-ABSENT diagonal is itself indistinguishable "+
			"(store present: state=%d refused=%v / store absent: state=%d refused=%v). That is G-DEK-b's and "+
			"G-DEK-c's subject and it must hold before this arm's own comparison means anything.",
			blobAbsentStorePresent.state, blobAbsentStorePresent.refused,
			blobAbsentStoreAbsent.state, blobAbsentStoreAbsent.refused)
	}

	// THE ARM. The blob-present diagonal must vary with the store axis too.
	if !distinguishable(blobPresentStorePresent, blobPresentStoreAbsent) {
		t.Fatalf("G-DEK-i FAILED (24SPILL-P24): Inspect returns the SAME verdict for an ordinary reopen and "+
			"for a mission whose sealed store has been removed — blobLen=%d state=%d refused=%v in both "+
			"corners. No caller can tell them apart, however careful it is, because the distinction is not in "+
			"what it is handed.\n"+
			"CONTRACT.md §3 row 1 wrote the store axis as `anything` here, so until this amendment no gate and "+
			"no mutant in this unit could reach the corner; g-dek-b mutates the OTHER diagonal. Every other "+
			"row in that table varies the axis or refuses.\n"+
			"What is behind it (prover pass 95 §1): in SE custody the wrapped DEK survives at <store>.dek, "+
			"Inspect says Reopen, the DEK unwraps, seal_db.go:732-737 opens the absent store COLD, and the box "+
			"re-seals a fresh EMPTY store under the same DEK — provisioned-and-healthy over a destroyed audit "+
			"trail. This contract's own sentence at row 4 convicts it: \"A missing blob beside a live store is "+
			"evidence of loss, not of newness — it must be exactly as loud as a truncated one.\" A live blob "+
			"beside a missing store is evidence of loss too.\n"+
			"A REFUSAL IS NOT REQUIRED HERE and must not be the reflex: the blob is published BEFORE the "+
			"mission's first Seal, so refusing this corner bricks a box interrupted during its first session, "+
			"and docs/00 §5 is \"no terminal, ever\". What is required is that the caller can TELL. A third "+
			"State, a distinct error, or a refusal all satisfy this arm.",
			blobPresentStorePresent.blobLen, blobPresentStorePresent.state, blobPresentStorePresent.refused)
	}

	t.Logf("G-DEK-i PASS: the store axis is consulted on BOTH diagonals — a live blob beside a missing store " +
		"is distinguishable from a live blob beside a live store.")
}
