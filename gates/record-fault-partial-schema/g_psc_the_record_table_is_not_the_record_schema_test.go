//go:build gate

// Gate G-PSC — A TABLE NAMED `record` IS NOT THE RECORD SCHEMA.
//
// OPEN-FINDINGS `24REC-P19` (MED, REVIEWER lane, *gate first*). `CONTRACT.md` §1, §3, §4.
//
// ⭐⭐ THE P18 GUARD IS A PROXY WITH A THIRD GAP. `24REC-P18` was fixed by refusing the act over a valid,
// non-zero SQLite file that carries no `record` schema — the guard checks `SELECT name FROM sqlite_master
// WHERE type='table' AND name='record'`. But the predicate the guard's own comment names is *"Open would not
// have to CREATE anything to adjudicate this file"*, and a table NAMED `record` is not the record schema. A
// file that carries the `record` table and NONE of the rest — no `record_anchor`, no append-only triggers, no
// corpus tables — passes the guard's `name='record'` check, yet `Open`→`migrate` still runs `CREATE TABLE IF
// NOT EXISTS record_anchor …` and mints the whole rest of the store. `VerifyRecord` on the empty `record` it
// finds honestly attests (a cold store), so the act answers *nothing to do — the record attests … RESTART it*,
// exits **0**, and the operator is told to restart onto a store that came into existence one line earlier.
//
// ⭐⭐ THIS IS `24REC-P17`/`P18`'S DEFECT ONE STATE FURTHER OVER ON THE SAME AXIS. The axis is *does the file
// the act names already carry the record STORE* (not merely a table named `record`). `G-PRF-e` moved it
// between ABSENT and PRESENT; `G-MST` moved it to VALID-FILE-BUT-NO-`record`-TABLE; this arm moves it to the
// third interior point — `record`-TABLE-PRESENT-BUT-REST-ABSENT — the one where the P18 `name='record'` check
// passes and `Open` SUCCEEDS by CREATING the rest.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. The `record`-present-rest-absent state has no code
// branch to mutate (`REVIEW-r67`'s law: a mutant for a NEGATIVE property must ADD code — the missing widening
// of the check does not exist to be deleted). So NO mutant is owed at authoring, exactly as `G-MST` owed none
// at r98. One is owed at ACCEPTANCE, once the builder's schema-completeness guard branch exists to narrow
// (`CONTRACT.md` §4): re-narrow the check back to *a table named `record` exists*, and this arm reds.
//
// BOTH HALVES, ALWAYS. Neither cell can pass by finding nothing, and the finding cell cannot red for a reason
// other than the one it is about:
//   - THE POSITIVE CONTROL runs the SAME binary's SAME flag over a REAL faulted store (its third state, FULL
//     schema present) and requires it to REPAIR — exit 0. Without it, a non-zero exit in the finding cell is
//     equally explained by *this act refuses everything*, and the arm would be grading its own invocation. It
//     also guards the one hardcoded string, the flag spelling: a wrong flag fails the control INCONCLUSIVE,
//     never makes the finding cell a false green.
//   - THE FINDING CELL requires the act to REFUSE (non-zero) AND to MINT NOTHING (the rest of the store,
//     `record_anchor`, still absent). The minting is the tell: the control repairs a store WITHOUT minting
//     because its schema was already whole; the finding cell's exit-0-at-HEAD REQUIRES minting, which is the
//     whole of 24REC-P19.
//
// ⚠️ WHAT THIS ARM DOES NOT GRADE, so it is not read as covering it: the ZERO-BYTE state (the P17 builder's
// HOLE 3), the fully-tableless state (`G-MST`/24REC-P18, whose `ErrNoRows` branch refuses the `record`-absent
// complement of this subject), and the SENTENCE. This arm grades the EXIT STATUS and the FILE SYSTEM
// (`CONTRACT.md` §7 forbids greens that grade prose).
package recordfaultpartialschema

import "testing"

func TestGPSC_ATableNamedRecordIsNotTheRecordSchema(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// THE POSITIVE CONTROL — THE ACT REPAIRS A REAL FAULTED STORE, THROUGH THE FLAG THIS UNIT NAMES.
	//
	// ⭐⭐ THIS IS WHAT MAKES THE FINDING CELL A DIFFERENTIAL AND NOT AN OPINION. The file here carries the
	// WHOLE store schema (`record` AND `record_anchor` AND the rest), so the act adjudicates it without
	// minting. If this red-lines, the flag spelling or the act is wrong and the finding cell below says
	// nothing — so this is INCONCLUSIVE, not a failure of the product's property.
	// -------------------------------------------------------------------------------------------------
	realStore := pscSeedFaultedStore(t, "control")
	out, err := pscRepair(t, realStore)
	if err != nil {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the act FAILED on a REAL store it exists to\n"+
			"repair (%v). The finding cell is then not a differential — a non-zero exit over a partial-schema\n"+
			"file would say nothing about the minting. (gates/record-fault-performable-act G-PRF-a grades this\n"+
			"repair directly; this control only re-establishes it so the axis below means something.)\n"+
			"  flag: %s\n  output:\n%s", err, recordRepairFlag, out)
	}
	if !pscHasTable(t, realStore, anchorTable) {
		t.Fatalf("record-fault-partial-schema INCONCLUSIVE: the control's real store lost its `%s` table during\n"+
			"the repair (%s). The fixture is not the state this control is about.\n  output:\n%s",
			anchorTable, realStore, out)
	}
	t.Logf("G-PSC CONTROL MEASURED: `%s` repaired a real faulted store (exit 0) — the act works, and it did so\n"+
		"over a file that ALREADY carried the WHOLE store schema.", recordRepairFlag)

	// -------------------------------------------------------------------------------------------------
	// THE FINDING CELL — A VALID, NON-ZERO SQLITE FILE WITH THE `record` TABLE AND NONE OF THE REST.
	//
	// The subject is a file that is THERE, is a valid database, is non-zero, carries the real (empty) `record`
	// table, and carries none of the rest of the store: an interrupted / partial init one CREATE past the P18
	// fixture (RULING-H1-SCOPE (b), no adversary, no key, no live box). The act must REFUSE it — it cannot
	// adjudicate a store that is not there — and must MINT NOTHING.
	// -------------------------------------------------------------------------------------------------
	partial := pscMakePartialSchemaStore(t)
	out, err = pscRepair(t, partial)
	minted := pscHasTable(t, partial, anchorTable)

	if err == nil {
		t.Errorf("G-PSC FAILED — 24REC-P19: THE ACT REPORTED SUCCESS OVER A FILE THAT CARRIED A `record` TABLE\n"+
			"BUT NOT THE RECORD STORE, AND MINTED THE REST OF THE STORE IT THEN ADJUDICATED.\n\n"+
			"  what the operator ran:   %s %s\n"+
			"  what it exited:          0\n"+
			"  did it mint `%s`:        %v\n\n"+
			"⭐⭐ A TABLE NAMED `record` IS NOT THE RECORD SCHEMA — THE P18 CHECK IS A PROXY WITH A THIRD GAP.\n"+
			"The 24REC-P18 guard refuses a valid file that carries no `record` table, checking `name='record'`.\n"+
			"But its own comment names the predicate *\"Open would not have to CREATE anything to adjudicate this\n"+
			"file\"*, and a file that carries the `record` table and NONE of the rest passes that check while\n"+
			"`Open`→`migrate` still runs `CREATE TABLE IF NOT EXISTS record_anchor …` and mints the whole rest\n"+
			"of the store. `VerifyRecord` on the empty `record` it minted honestly attests, so the operator is\n"+
			"told *nothing to do — the record attests … RESTART it* about a store that came into existence one\n"+
			"line earlier.\n\n"+
			"WHAT MUST HAPPEN INSTEAD (24REC-P19): the guard's real predicate is *\"Open would not have to CREATE\n"+
			"anything to adjudicate this file\"* stated by the CLASS (did `migrate` have to create any object?),\n"+
			"not by a single table name — a hand-list of *also check `record_anchor`* is the same proxy one\n"+
			"table on. Test whether opening the file would create anything, or open in a non-creating mode, and\n"+
			"refuse — never *nothing to do*. `Open`'s create-if-absent is correct on the BOOT path and must not\n"+
			"change there; the guard belongs to the ACT.\n\n  output:\n%s",
			recordRepairFlag, partial, anchorTable, minted, out)
		return
	}

	t.Logf("G-PSC MEASURED: the act DECLINED over a valid `record`-only file (%v).", err)
	if minted {
		t.Errorf("G-PSC FAILED — 24REC-P19 (mint-on-refuse): the act declined, NON-ZERO, and STILL minted the\n"+
			"rest of the store (`%s`) into %q. A refusal that first creates its own subject has performed the\n"+
			"strictly larger act it is refusing: the next opener finds a byte-plausible cold store where an\n"+
			"interrupted init used to be.\n  output:\n%s", anchorTable, partial, out)
	}
}
