//go:build gate

// Gate G-MST — A REPAIR MUST NOT MINT THE SUBJECT IT THEN ADJUDICATES.
//
// OPEN-FINDINGS `24REC-P18` (MED argued HIGH, REVIEWER lane, *gate first*). `CONTRACT.md` §1, §3, §4.
//
// ⭐⭐ THE P17 GUARD IS A PROXY WITH A GAP. `24REC-P17` was fixed by refusing the act over an ABSENT,
// non-regular, or ZERO-BYTE file above `Open` — a proxy for *"`Open` would mint a fresh schema here"*. But
// `Open`→`migrate` runs `CREATE TABLE IF NOT EXISTS record …`, which mints the whole store into ANY openable
// SQLite file that lacks the tables, regardless of size. A file that is a valid database, is NON-ZERO, and
// carries no `record` schema — a textbook interrupted / partial init — is `size>0`, passes the guard, and
// `Open` fills it. The act is again adjudicating its own handiwork: it answers *nothing to do — the record
// attests … RESTART it*, exits **0**, and mints `record`/`record_anchor`/triggers into the file. `record` is
// then zero rows: a certified mission that never existed.
//
// ⭐⭐ THIS IS `24REC-P17`'S DEFECT ONE STATE OVER ON THE SAME AXIS. The axis is *does the file the act names
// already carry the record schema*. `G-PRF-e` moved it between ABSENT and PRESENT; this arm moves it to the
// third point — PRESENT-AS-A-FILE-BUT-NOT-AS-A-STORE — the one where `Open` SUCCEEDS by CREATING rather than
// failing, so a bare existence / size check waves it through.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. The tableless-non-zero state has NO code branch
// to mutate (`REVIEW-r67`'s law: a mutant for a NEGATIVE property must ADD code — the missing check does not
// exist to be deleted). So NO mutant is owed at authoring, exactly as `G-PRF-e` owed none at r96; one is owed
// at ACCEPTANCE, once the builder's schema-aware guard branch exists to delete (`CONTRACT.md` §4).
//
// BOTH HALVES, ALWAYS. Neither cell can pass by finding nothing, and the finding cell cannot red for a reason
// other than the one it is about:
//   - THE POSITIVE CONTROL runs the SAME binary's SAME flag over a REAL faulted store (its third state) and
//     requires it to REPAIR — exit 0. Without it, a non-zero exit in the finding cell is equally explained by
//     *this act refuses everything*, and the arm would be grading its own invocation. It also guards the one
//     hardcoded string in this unit, the flag spelling: a wrong flag fails the control INCONCLUSIVE, never
//     makes the finding cell a false green.
//   - THE FINDING CELL requires the act to REFUSE (non-zero) AND to MINT NOTHING (`record` still absent). The
//     minting is the tell: the control repairs a store WITHOUT minting because its schema was already there;
//     the finding cell's exit-0-at-HEAD REQUIRES minting, which is the whole of 24REC-P18.
//
// ⚠️ WHAT THIS ARM DOES NOT GRADE, so it is not read as covering it: the ZERO-BYTE state (the P17 builder's
// HOLE 3 — an EXISTING `size==0` branch, gradeable by DELETING it) and the SENTENCE. This arm grades the EXIT
// STATUS and the FILE SYSTEM (`CONTRACT.md` §7 forbids greens that grade prose).
package recordfaultmintablesubject

import "testing"

func TestGMST_TheActMustNotMintTheSubjectItAdjudicates(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// THE POSITIVE CONTROL — THE ACT REPAIRS A REAL FAULTED STORE, THROUGH THE FLAG THIS UNIT NAMES.
	//
	// ⭐⭐ THIS IS WHAT MAKES THE FINDING CELL A DIFFERENTIAL AND NOT AN OPINION. The file here already
	// carries the `record` schema, so the act adjudicates it without minting. If this red-lines, the flag
	// spelling or the act is wrong and the finding cell below says nothing — so this is INCONCLUSIVE, not a
	// failure of the product's property.
	// -------------------------------------------------------------------------------------------------
	realStore := mstSeedFaultedStore(t, "control")
	out, err := mstRepair(t, realStore)
	if err != nil {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the act FAILED on a REAL store it exists to\n"+
			"repair (%v). The finding cell is then not a differential — a non-zero exit over a tableless file\n"+
			"would say nothing about the minting. (gates/record-fault-performable-act G-PRF-a grades this\n"+
			"repair directly; this control only re-establishes it so the axis below means something.)\n"+
			"  flag: %s\n  output:\n%s", err, recordRepairFlag, out)
	}
	if !mstHasRecordTable(t, realStore) {
		t.Fatalf("record-fault-mintable-subject INCONCLUSIVE: the control's real store lost its `record` table\n"+
			"during the repair (%s). The fixture is not the state this control is about.\n  output:\n%s",
			realStore, out)
	}
	t.Logf("G-MST CONTROL MEASURED: `%s` repaired a real faulted store (exit 0) — the act works, and it did\n"+
		"so over a file that ALREADY carried the record schema.", recordRepairFlag)

	// -------------------------------------------------------------------------------------------------
	// THE FINDING CELL — A VALID, NON-ZERO SQLITE FILE WITH NO `record` SCHEMA.
	//
	// The subject is a file that is THERE, is a valid database, is non-zero, and carries no store schema:
	// an interrupted / partial init (RULING-H1-SCOPE (b), no adversary, no key, no live box). The act must
	// REFUSE it — it cannot adjudicate a record that is not there — and must MINT NOTHING.
	// -------------------------------------------------------------------------------------------------
	tableless := mstMakeTablelessStore(t)
	out, err = mstRepair(t, tableless)
	minted := mstHasRecordTable(t, tableless)

	if err == nil {
		t.Errorf("G-MST FAILED — 24REC-P18: THE ACT REPORTED SUCCESS OVER A FILE THAT WAS NOT A STORE, AND\n"+
			"MINTED THE STORE IT THEN ADJUDICATED.\n\n"+
			"  what the operator ran:   %s %s\n"+
			"  what it exited:          0\n"+
			"  did it mint `record`:    %v\n\n"+
			"⭐⭐ `size==0` IS A PROXY FOR *\"Open WOULD MINT A FRESH SCHEMA HERE\"*, AND THE PROXY HAS A GAP.\n"+
			"The 24REC-P17 guard refuses absent / non-regular / zero-byte files above `Open`, but `Open`→\n"+
			"`migrate` runs `CREATE TABLE IF NOT EXISTS record …`, which mints the whole store into ANY\n"+
			"openable SQLite file lacking the tables — a NON-ZERO valid-but-tableless file is `size>0`, passes\n"+
			"every branch, and `Open` fills it. `VerifyRecord` on the empty `record` it just minted honestly\n"+
			"attests, so the operator is told *nothing to do — the record attests … RESTART it* about a store\n"+
			"that came into existence one line earlier.\n\n"+
			"WHAT MUST HAPPEN INSTEAD (24REC-P18): the guard's real predicate is *\"Open would not have to\n"+
			"CREATE anything to adjudicate this file\"* — the file already carries the `record` schema + anchor.\n"+
			"`size==0` is a proper SUBSET of *lacks the record schema*. Test the schema, or open in a\n"+
			"non-creating mode, and refuse NON-ZERO — never *nothing to do*. `Open`'s create-if-absent is\n"+
			"correct on the BOOT path and must not change there; the guard belongs to the ACT.\n\n  output:\n%s",
			recordRepairFlag, tableless, minted, out)
		return
	}

	t.Logf("G-MST MEASURED: the act DECLINED over a valid tableless file (%v).", err)
	if minted {
		t.Errorf("G-MST FAILED — 24REC-P18 (mint-on-refuse): the act declined, NON-ZERO, and STILL minted a\n"+
			"`record` schema into %q. A refusal that first creates its own subject has performed the strictly\n"+
			"larger act it is refusing: the next opener finds a byte-plausible empty store where an interrupted\n"+
			"init used to be.\n  output:\n%s", tableless, out)
	}
}
