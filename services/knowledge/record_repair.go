package knowledge

// THE WAY BACK FROM A RECORD ANCHOR THIS APPLIANCE CANNOT READ — the act half of OPEN-FINDINGS 24REC-P15
// (gates/record-fault-performable-act).
//
// THE STATE IT EXISTS FOR. 24REC-P11's third state: one UPDATE — no DDL, no key, no adversary, and reachable
// by a partial write or bit rot with no actor at all — makes `record_anchor.count` a cell the reader cannot
// scan. VerifyRecord then says THE RECORD COULD NOT BE READ, SO IT CANNOT BE ATTESTED, cmd/scd refuses the two
// record-serving surfaces and the three verbs, and both channels tell the operator to RESTORE THE RECORD and
// then RESTART. Until this file the first of those two acts had no means: docs/00 §5 is "no terminal, ever",
// no route writes the anchor, no flag reaches it, and there is no backup facility anywhere in the product.
//
// ⭐⭐ AND THE VALUE THE OPERATOR CANNOT REMEMBER DOES NOT NEED REMEMBERING. The count is REDUNDANT WITH THE
// RECORD: verifyRecord already re-derives it by walking the chain, and the walk COMPLETES inside the third
// state (the anchor read is what fails, and it happens after). The surviving half of the anchor —
// (tail_hash, mac), which the same damage did not touch — then AUTHENTICATES the derived value. So this act
// invents nothing and remembers nothing: it recovers a number from the record and asks the anchor whether
// that is the number it signed for.
//
// ⭐⭐ THE SAFETY PROPERTY IS THE REFUSAL, AND IT IS NOT THE SAME PROPERTY AS THE REPAIR. There is a second
// candidate repair that is INDISTINGUISHABLE FROM THIS ONE on the state the act exists for: re-derive the
// count AND the tail and re-sign the anchor over them, which is updateAnchorTx's own shape — the code a
// repair author would copy from the product itself, four lines from where they would be working. On a record
// that is genuinely SHORT (a partial write that lost the tail of the table; a truncation) that repair takes a
// record with rows missing and makes it attest FOREVER: the removal becomes permanently invisible and the
// surface returns 200. That is 24REC-P6 arriving as a REMEDY rather than as a writer, and it would ship as
// "I reused the product's own anchor-update helper" (measured end to end, REPORT-dry-b95 §2.4).
//
// So: THIS ACT AUTHENTICATES BEFORE IT WRITES, AND IT WRITES ONE CELL.
//
//	it never writes `mac`       — re-signing is what launders a short record
//	it never writes `tail_hash` — the tail is the half that did not break; a repair that replaces it is
//	                              signing for a trail it just read rather than for the one that was attested
//	it never inserts an anchor  — a MISSING anchor is a different state (record_anchor dropped), and minting
//	                              one over surviving rows is the wiped==cold case 24REC-P2 exists to defeat
//
// IT NEVER RUNS BY ITSELF. Its only caller is cmd/scd's -repair-record-anchor dispatch, which is a SEPARATE
// one-shot invocation of the binary that does not serve. A box that repaired its own anchor on sight would
// let a read that established nothing retire a verdict some earlier read established (24REC-Q1's radius,
// gates/record-fault-retraction §5.3), and gates/seal-repair §2 P2 refused the same shape one artefact over:
// automatic republication IS the bypass.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// RecordAnchorRepair is what one invocation established, so the operator running it is TOLD rather than left
// to infer it from an exit status. Acted is false on the state where there was nothing to do — the act is
// IDEMPOTENT, and an operator who runs it twice (both channels print it) must not be told the second run
// failed.
type RecordAnchorRepair struct {
	// StorePath is the file this invocation adjudicated.
	StorePath string
	// Acted is whether this call wrote the anchor's count cell back.
	Acted bool
	// Count is the number of rows the record holds and the anchor was already signing for — the value
	// written. Zero when nothing was written.
	Count int64
	// Note is the one sentence an operator reads.
	Note string
}

// ErrRecordAnchorNotRepairable is what every refusal below carries, so a caller can tell "this act declined,
// and the record is as it was" from "this act could not run at all". It is the same discrimination
// ErrRecordUnattested draws one file over and it is drawn for the same reason: only one of those two is a
// statement about the RECORD.
//
// ⚠️ A DECLINE IS NOT A FAILURE OF THE ACT. It is the act working: the state it met is one no honest repair
// reaches, and the appliance goes on refusing, which is the correct surface for a trail that is genuinely
// short. What must never happen is that it declines and reports success (docs/04 #5 at the recovery
// surface), which is why the caller's exit status is derived from this error and not from whether it ran.
var ErrRecordAnchorNotRepairable = errors.New("this record cannot be put back by this act")

// RepairRecordAnchor is THE ACT. It opens the store cold — the invocation is separate from the box, so it
// meets the file already in the fault state — re-derives what the record holds, asks the surviving anchor
// whether that is what it signed, and writes back ONLY the one cell whose stored type broke.
//
// IT IS A PACKAGE-LEVEL ENTRY POINT AND NOT A METHOD ON *Store, for RepairMissionCommitment's reason: there
// is no open store here and there cannot be one — the whole state is that the box will not serve this store.
//
// IT RUNS AGAINST A LIVE APPLIANCE, because that is the box the operator has (gates/record-fault-performable-act
// §8.8): they read a 503 from a box that is up and answering four other routes and they run what it says.
// Open uses WAL with a busy timeout, so a second connection writing one cell is exactly what that
// configuration is for; the appliance does not look at the record again until a store BECOMES its served
// store, which is why the operator is told to restart AFTER this.
//
// ⭐ AND IT DOES NOT SPEAK FOR THE DATABASE ENGINE (24SPILL-P43/-P47, gates/engine-words-seam §2 P1,
// gates/sealed-exit-seam §2 Q2). It is an EXPORTED, ERROR-RETURNING, OPERATOR-FACING exit of this package —
// its return is rendered straight onto the operator's screen by cmd/scd's dispatch — and the state it is
// invoked in is precisely one where the stored bytes did not come back, so it is on the seam at its
// OUTERMOST return, the way VerifyRecord is. The seam REPLACES the text and is a no-op on every error that
// does not carry the engine's own sentences, so each decline below keeps its own words and stays
// distinguishable by errors.Is.
func RepairRecordAnchor(ctx context.Context, storePath string) (out RecordAnchorRepair, err error) {
	defer func() { err = withheldEngineWords(roleRecord, err) }()
	out = RecordAnchorRepair{StorePath: storePath}

	s, err := Open(storePath)
	if err != nil {
		return out, fmt.Errorf("this act could not open the appliance's store at %q: %w", storePath, err)
	}
	defer func() { _ = s.Close() }()

	// NOTHING TO DO IS A DONE STATE, AND IT IS ASKED FIRST. The act is printed on both channels, so it is
	// run more than once by anyone who does what they were told; a second run over a record that attests
	// must exit 0 saying so, or the operator's second reading of their own screen contradicts the first.
	if verr := s.VerifyRecord(ctx); verr == nil {
		out.Note = "nothing to do — this store's record attests as it stands. If the appliance is still " +
			"refusing its surfaces, it has not looked at the record since it was put right: RESTART it. " +
			"(This appliance puts the record to the question only where a store becomes the store it serves.)"
		return out, nil
	}

	// WHAT THE RECORD ITSELF HOLDS. The walk recomputes every row's hash and its link to the row before it,
	// so a record that reaches this line is one whose rows are internally sound — and the count below is a
	// number this act DERIVED, never one it was given.
	walk, werr := walkChainFrom(ctx, s.db, 0, genesisPrevHash)
	if werr != nil {
		return out, fmt.Errorf("%w: the rows of the record itself did not come back, so there is no candidate "+
			"to authenticate and this act will not guess at one: %w", ErrRecordAnchorNotRepairable, werr)
	}

	// THE HALF OF THE ANCHOR THAT DID NOT BREAK. Read as text, deliberately: the whole state is that one of
	// these cells is not the type the schema declares, so a reader that insisted on the declared type would
	// fail exactly where this act has to succeed.
	tail, mac, present, aerr := readAnchorRaw(ctx, s.db)
	if aerr != nil {
		return out, fmt.Errorf("%w: the surviving half of the anchor did not come back either, so there is "+
			"nothing left to authenticate a candidate against: %w", ErrRecordAnchorNotRepairable, aerr)
	}
	if !present {
		return out, fmt.Errorf("%w: this store has NO anchor row at all. That is a different state — the "+
			"high-water anchor was removed — and writing one here would mint an anchor over rows nothing "+
			"attests, which is the wiped-reads-as-cold case the anchor exists to defeat (24REC-P2)",
			ErrRecordAnchorNotRepairable)
	}

	// ⚠️ AND IT SAYS SO WHEN IT IS THE WRONG KIND OF BOX, RATHER THAN MISDESCRIBING WHAT IT MET. A KEYED
	// store's anchor is authenticated with the mission's own key, which this invocation does not hold and
	// must not be handed: it would derive a structural tag, find it different, and report "rows are missing"
	// over a record that may be perfectly whole. The keyed marker is the box's own record of which kind of
	// store this is, it lives outside the record tables, and it survives everything this state does.
	if keyed, kerr := s.keyedMarkerPresent(ctx); kerr != nil {
		return out, fmt.Errorf("%w: this act could not establish whether this store's anchor is authenticated "+
			"with a mission key, and it will not adjudicate a record it cannot say that much about: %w",
			ErrRecordAnchorNotRepairable, kerr)
	} else if keyed {
		return out, fmt.Errorf("%w: this store's anchor is authenticated with THIS MISSION'S OWN KEY, and "+
			"this act does not hold it. It can neither authenticate a candidate here nor tell you anything "+
			"about the state of this record, so it declines rather than guessing. Nothing was written",
			ErrRecordAnchorNotRepairable)
	}

	// ⭐ THE AUTHENTICATION, AND IT IS THE WHOLE SAFETY PROPERTY. Exactly one count authenticates against a
	// given (tail_hash, mac), so an act that asks this question before it writes cannot be steered into
	// installing a count the anchor never signed for.
	if s.anchorMAC(walk.rows, tail) != mac {
		return out, fmt.Errorf("%w: this record holds %d row(s), and the surviving half of the anchor does "+
			"NOT sign for %d. So the trail is not merely unreadable — rows are missing from it, or its tail "+
			"was replaced, and there is no honest way to put that back: the only repair that would make this "+
			"store serve again is one that re-signs the anchor over what is left, which would make the "+
			"removal permanently invisible. THIS ACT WILL NOT DO THAT. What this appliance can still do "+
			"about a mission whose trail cannot be restored is a decision for the operator, not for this "+
			"command",
			ErrRecordAnchorNotRepairable, walk.rows, walk.rows)
	}

	// AND THE TAIL THE ANCHOR SIGNS MUST BE THE TAIL THE RECORD HAS. The check above authenticates the pair
	// (count, STORED tail); this one says the stored tail is the record's own. Without it an act could put a
	// count back over a record whose last row was replaced, exit 0, and leave the appliance refusing for a
	// reason the operator was just told had been dealt with.
	if walk.tail != tail {
		return out, fmt.Errorf("%w: the anchor signs for a tail this record does not end with (%q against "+
			"%q), so the last row was replaced rather than the count cell damaged. Putting the count back "+
			"would leave this store refusing for a reason this act had just told you was handled",
			ErrRecordAnchorNotRepairable, short(tail), short(walk.tail))
	}

	// THE ONE WRITE. One cell, one value, and the value is the one the anchor was already signing for — the
	// mac and the tail are not touched, so this act cannot make anything attest that was not attested before
	// the damage.
	if _, werr := s.db.ExecContext(ctx,
		`UPDATE record_anchor SET count = ? WHERE id = 0`, walk.rows); werr != nil {
		return out, fmt.Errorf("this act could not write the anchor's count cell back; the store is exactly "+
			"as it was: %w", werr)
	}

	// AND THE VERDICT IS THE APPLIANCE'S OWN, ASKED AGAIN. This act does not form a second opinion about a
	// store it just wrote to: it re-runs the appliance's own verifier, and if that still refuses, so does
	// this act — a repair whose success is its own testimony is worth nothing (gates/seal-repair §2 P3).
	if verr := s.VerifyRecord(ctx); verr != nil {
		return out, fmt.Errorf("%w: the anchor's count cell was put back to the %d row(s) it was already "+
			"signing for, and this appliance's own verifier STILL does not attest this record. Something "+
			"else is wrong with it and this act has not hidden that: %w",
			ErrRecordAnchorNotRepairable, walk.rows, verr)
	}

	out.Acted, out.Count = true, walk.rows
	out.Note = fmt.Sprintf("the anchor's count cell was unreadable and has been put back to the %d row(s) "+
		"this record holds and the anchor was already signing for. Nothing was re-signed: the anchor's "+
		"authentication tag and tail are exactly the bytes it carried before this act ran, and they are what "+
		"proved the value. The record now attests", walk.rows)
	return out, nil
}

// readAnchorRaw reads the two anchor cells the third state does NOT damage, as stored text.
//
// ⚠️ IT IS DELIBERATELY NOT readAnchorFrom, AND THE DIFFERENCE IS THE POINT. That reader scans `count`
// through intCell, so it fails — correctly — on the very state this act exists for, and marks the failure as
// a read that did not deliver (24REC-P11). This one does not read `count` at all: the count is not an input
// to this act, it is what the act DERIVES and then submits to the anchor for authentication. A repair that
// read the damaged cell would be a repair that could be steered by it.
func readAnchorRaw(ctx context.Context, q rowQueryer) (tailHash, mac string, present bool, err error) {
	var tailCell, macCell sql.NullString
	switch serr := q.QueryRowContext(ctx,
		`SELECT tail_hash, mac FROM record_anchor WHERE id = 0`).Scan(&tailCell, &macCell); serr {
	case sql.ErrNoRows:
		return "", "", false, nil
	case nil:
	default:
		return "", "", false, readFailed(fmt.Errorf("record anchor read: %w", serr))
	}
	if !tailCell.Valid || !macCell.Valid {
		return "", "", false, readFailed(fmt.Errorf("record anchor read: the anchor's tail or its " +
			"authentication tag is empty, so the half that authenticates a candidate is not there"))
	}
	return tailCell.String, macCell.String, true, nil
}
