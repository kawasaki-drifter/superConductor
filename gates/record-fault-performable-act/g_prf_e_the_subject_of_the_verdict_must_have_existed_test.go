//go:build gate

// Gate G-PRF-e — AN ACT THAT CAN CREATE THE ARTEFACT IT ADJUDICATES CANNOT REPORT ON IT.
//
// OPEN-FINDINGS `24REC-P17` (HIGH, REVIEWER lane, *gate first: P4 is the gateable property*). `CONTRACT.md`
// §1, §3, §4, §5, §6.5, §9 row 2.
//
// ⭐⭐ THE AXIS NO ARM VARIED. `G-PRF-a` and `G-PRF-b` both run the act, and both present it with a path
// `prfSeed` has already created and asserted attesting. **Whether the file the act names EXISTS is an input to
// the act that no arm moves** — so `services/knowledge/record_repair.go:101` opens the store with `Open`, whose
// own contract is *"opens (CREATING IF ABSENT) the one file"*, and `:110` asks `VerifyRecord` ABOVE the whole
// refusal ladder. An empty store that this invocation just created honestly attests, so the act says *"nothing
// to do — this store's record attests as it stands … RESTART it"* and exits **0**.
//
// ⭐⭐ AND THE GUARD IS WRITTEN AND CANNOT FIRE. `:134-139` refuses to mint an ANCHOR over surviving rows,
// citing `24REC-P2` — while minting the WHOLE STORE walks past it, because `Open` resolves the total case two
// lines ABOVE the ladder and `VerifyRecord` answers it one line BELOW. A guard placed below the branch that
// performs the act it forbids is not a guard.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. Measured by the prover on the shipped binary:
// a path that names nothing ⇒ *"attests"*, exit 0, and a 57344-byte fully-formed store created there; the box's
// own store lost ⇒ the same sentence, exit 0, and after the restart it ordered, **200 with body `[]` and zero
// canaries**.
//
// ⭐ THIS IS THIS UNIT'S OWN LAW ARRIVING INSIDE THIS UNIT (`CONTRACT.md` §1): *a property of the FIXTURE,
// which a mutant pass holds fixed by construction.* Five mutants passed over this unit and none could see it —
// there is nothing to mutate, because the missing check does not exist to be deleted (`REVIEW-r67`'s law: a
// mutant for a negative property must ADD code).
//
// BOTH HALVES, ALWAYS. Neither cell can pass by finding nothing, and neither can red for a reason other than
// the one it is about:
//   - CELL 1 IS A DIFFERENTIAL ON EXACTLY ONE AXIS. The same box, the same 503, the same printed line, run
//     twice: once with ONE CHARACTER of the path transposed, once exactly as printed. The second must repair
//     the mission and bring it back — so a non-zero exit in the first cannot be *"this act cannot repair this
//     box anyway"*, which is the only other reading of a red there.
//   - CELL 2 CARRIES THE VERDICT MATERIAL. The mission is on the wire before anything happens, the store is
//     then LOST, and what the act says about it is measured against whether those rows ever come back.
//
// ⚠️ WHAT THIS ARM DOES NOT GRADE, so it is not read as covering it: the SENTENCE. `24REC-P17` (P2) is that a
// verdict about a FILE is phrased as a verdict about THE BOX (*"the appliance … has not looked at the record
// since it was put right"*, over a file it never linked to any appliance). `CONTRACT.md` §7.5 refuses greens
// that grade prose and this arm keeps that: it grades the EXIT STATUS and the FILE SYSTEM. §8.10 records P2 as
// this unit's hole rather than pretending an arm here reaches it.
package recordfaultperformableact

import (
	"strconv"
	"strings"
	"testing"
)

func TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// THE BOX, AND THE STATE THE ACT IS PRINTED IN. Identical to G-PRF-a's up to the 503, because the act
	// line an operator holds is the one a refusing box handed them.
	// -------------------------------------------------------------------------------------------------
	b := prfSeed(t, "absent-subject")
	prfDamageTheAnchorCell(t, b)
	prfStart(t, b)

	code, refusal := prfGet(t, b, theSurface)
	if code != 503 {
		t.Fatalf("G-PRF-e INCONCLUSIVE: the third state did not reach %s as a refusal (got %d). This arm grades\n"+
			"what the act says when its SUBJECT is not there, and the act comes off a refusing box's channel.\n"+
			"body: %s", theSurface, code, refusal)
	}
	operatorLog := prfLog(b)

	acts := prfDistinctActs(append(prfActsIn(refusal), prfActsIn(operatorLog)...))
	if len(acts) == 0 {
		t.Fatalf("G-PRF-e INCONCLUSIVE: neither channel handed the operator an act, so there is nothing here\n" +
			"whose subject could be absent. That state is G-PRF-a's finding and not this arm's — this arm\n" +
			"reports NOTHING about the product until a means exists.")
	}
	t.Logf("G-PRF-e: the refusing box handed over %d act(s).", len(acts))

	// -------------------------------------------------------------------------------------------------
	// CELL 1 — THE PATH THAT NAMES NOTHING. One transposition in the file name: 24REC-P17 RUN C, an
	// operator typing what the box printed, one character wrong, on a box docs/00 §5 gives no terminal.
	//
	// ⭐ THE EXAM SUPPLIES NOTHING HERE (CONTRACT.md §3). It adds no argument and hands over no value; it
	// hands the act a subject that is not there. Declining to create a file is not a capability.
	// -------------------------------------------------------------------------------------------------
	for _, act := range acts {
		mistyped, target := prfMistypeTheStorePath(t, act)
		t.Logf("G-PRF-e CELL 1 — carrying out the act with ONE character transposed:\n  %s", mistyped)

		out, err := prfCarryOutAct(t, mistyped)
		size, exists := prfWhatIsAt(target)

		if err == nil {
			t.Errorf("G-PRF-e CELL 1 FAILED — 24REC-P17: THE ACT REPORTED SUCCESS OVER A FILE THAT DID NOT\n"+
				"EXIST WHEN IT WAS INVOKED.\n\n"+
				"  what the operator ran:  %s\n"+
				"  what it exited:         0\n"+
				"  what is at that path:   %s\n\n"+
				"⭐⭐ AN ACT THAT CAN CREATE THE ARTEFACT IT ADJUDICATES CANNOT REPORT ON IT. `Open` at\n"+
				"record_repair.go:101 creates the store if it is absent and initialises the full schema; the\n"+
				"first question asked of it (`VerifyRecord`, :110) is asked ABOVE the entire refusal ladder,\n"+
				"and an empty store honestly attests. So the operator is told *nothing to do — this store's\n"+
				"record attests* and *RESTART it*, about a store that came into existence one line earlier.\n\n"+
				"⚠️ THE GUARD IS ALREADY WRITTEN AND CANNOT FIRE: :134-139 refuses to mint an ANCHOR over\n"+
				"surviving rows (citing 24REC-P2) while minting the WHOLE STORE walks past it. A guard below\n"+
				"the branch that performs the act it forbids is not a guard.\n\n"+
				"WHAT MUST HAPPEN INSTEAD (24REC-P17 P1): the act establishes that the named file EXISTED\n"+
				"before this invocation opened it and refuses NON-ZERO otherwise — *there is no store at that\n"+
				"path*, never *nothing to do*. `Open`'s create-if-absent is correct on the BOOT path and must\n"+
				"not change there; the guard belongs to the ACT.\n\n  output:\n%s",
				mistyped, prfSizeNote(size, exists), out)
			continue
		}

		t.Logf("G-PRF-e CELL 1 MEASURED: the act DECLINED over a path that names nothing (%v).", err)
		if exists {
			t.Errorf("G-PRF-e CELL 1 FAILED — 24REC-P17 (P3): the act declined, NON-ZERO, and still left a\n"+
				"%d-byte file at %q. A refusal that first creates its own subject has performed the strictly\n"+
				"larger act it is refusing: the next operator to look finds a byte-plausible decoy store\n"+
				"beside the real one, in the run directory of a box that is refusing its surfaces.\n"+
				"  output:\n%s", size, target, out)
		}
	}

	// -------------------------------------------------------------------------------------------------
	// CELL 1's CONTROL — THE SAME LINE, EXACTLY AS PRINTED, MUST STILL WORK.
	//
	// ⭐⭐ THIS IS WHAT MAKES CELL 1 A DIFFERENTIAL AND NOT AN OPINION. Without it, a non-zero exit above
	// is equally explained by *this act cannot repair this box at all* — and the arm would be reporting its
	// own fixture. One axis moves between the two runs: whether the file the line names is there.
	// -------------------------------------------------------------------------------------------------
	for _, act := range acts {
		t.Logf("G-PRF-e CELL 1 CONTROL — the same act, EXACTLY as printed:\n  %s", act)
		out, err := prfCarryOutAct(t, act)
		if err != nil {
			t.Fatalf("G-PRF-e INCONCLUSIVE: the act FAILED on the box it was printed for (%v). Cell 1 above is\n"+
				"then not a differential — a non-zero exit over an absent path would say nothing about the\n"+
				"absence. Whether the act works on the state it exists for is G-PRF-a's property.\n"+
				"  act: %s\n  output:\n%s", err, act, out)
		}
	}
	prfRestart(t, b)
	code, body := prfPollFor(t, b, theSurface, 200, settleWindow)
	if code != 200 {
		t.Fatalf("G-PRF-e INCONCLUSIVE: after the act as printed and a restart, %s answers %d. The control for\n"+
			"cell 1 has not been established (G-PRF-a grades this directly).\nbody: %s", theSurface, code, body)
	}
	if missing := prfMissingCanaries(b, body); len(missing) > 0 {
		t.Fatalf("G-PRF-e INCONCLUSIVE: the surface came back and %d of %d rows did not (%s), so this fixture's\n"+
			"positive control is not established.\nbody: %s",
			len(missing), missionRows, strings.Join(missing, ", "), body)
	}
	t.Logf("G-PRF-e CELL 1 CONTROL MEASURED: the same line, as printed, repaired the box and every row came\n" +
		"back — so the only difference in cell 1 is that the file was not there.")

	// -------------------------------------------------------------------------------------------------
	// CELL 2 — THE STORE THAT WAS THERE AND IS GONE, AND THE VERDICT MATERIAL IS THE MISSION.
	//
	// The mission is on the wire first. Then the store file is LOST — an unmounted volume, a partial write,
	// a file moved aside; RULING-H1-SCOPE (b), no adversary, no key. The operator holds the line the box
	// printed and runs it EXACTLY as printed, against the box's OWN store path.
	// -------------------------------------------------------------------------------------------------
	c := prfSeed(t, "store-lost")
	prfStart(t, c)
	code, body = prfGet(t, c, theSurface)
	if code != 200 {
		t.Fatalf("G-PRF-e INCONCLUSIVE (cell 2): the undamaged mission does not serve %s (got %d).\nbody: %s",
			theSurface, code, body)
	}
	if missing := prfMissingCanaries(c, body); len(missing) > 0 {
		t.Fatalf("G-PRF-e INCONCLUSIVE (cell 2): %d of %d rows are not on the wire BEFORE anything happened\n"+
			"(%s). The verdict below is *these rows never came back*.\nbody: %s",
			len(missing), missionRows, strings.Join(missing, ", "), body)
	}
	prfDamageTheAnchorCell(t, c)
	prfRestart(t, c)
	code, refusal = prfGet(t, c, theSurface)
	if code != 503 {
		t.Fatalf("G-PRF-e INCONCLUSIVE (cell 2): the box did not refuse (got %d), so it hands over no act.\n"+
			"body: %s", code, refusal)
	}
	lostActs := prfDistinctActs(append(prfActsIn(refusal), prfActsIn(prfLog(c))...))
	if len(lostActs) == 0 {
		t.Fatalf("G-PRF-e INCONCLUSIVE (cell 2): the refusing box handed over no act.")
	}

	// AND NOW THE STORE IS GONE. The box is stopped first so nothing is measured against a live handle to an
	// unlinked file — the operator's box is stopped in exactly this way by the restart it was told to perform.
	prfStop(c)
	prfLoseTheStoreFile(t, c)

	for _, act := range lostActs {
		t.Logf("G-PRF-e CELL 2 — carrying out the act, EXACTLY as printed, with the box's own store GONE:\n  %s", act)
		out, err := prfCarryOutAct(t, act)
		size, exists := prfWhatIsAt(c.storePath)

		if err != nil {
			t.Logf("G-PRF-e CELL 2 MEASURED: the act DECLINED over a store that is not there (%v).", err)
			if exists {
				t.Errorf("G-PRF-e CELL 2 FAILED — 24REC-P17 (P3): the act declined and still left a %d-byte\n"+
					"store at the box's own path %q. It created the artefact it was refusing to adjudicate.\n"+
					"  output:\n%s", size, c.storePath, out)
			}
			continue
		}

		// IT REPORTED SUCCESS. THEN THE PROMISE IT MADE IS MEASURED — it told the operator to RESTART, so the
		// operator restarts, and the mission either comes back or the verdict was false.
		prfStart(t, c)
		code, body = prfPollFor(t, c, theSurface, 200, settleWindow)
		missing := prfMissingCanaries(c, body)
		if code == 200 && len(missing) == 0 {
			t.Logf("G-PRF-e CELL 2: the act exited 0 and the mission IS back. Nothing was lost.")
			continue
		}
		t.Errorf("G-PRF-e CELL 2 FAILED — 24REC-P17: THE ACT SAID THE RECORD ATTESTS, EXITED 0, AND THE\n"+
			"MISSION IS GONE.\n\n"+
			"  before:                 %s served 200 with all %d rows\n"+
			"  what happened:          the store file was lost — no adversary, no key, no live box\n"+
			"  what the act said:      exit 0 (its own words are in the output below)\n"+
			"  what is at the path:    %s\n"+
			"  after the RESTART it ordered: %d, and %d of %d rows are missing\n\n"+
			"⭐⭐ THE ACT CREATED THE ARTEFACT IT THEN ADJUDICATED. `Open` creates the store if it is absent\n"+
			"(record_repair.go:101) and `VerifyRecord` is asked ABOVE the refusal ladder (:110), so an empty\n"+
			"store minted by this invocation answers *the record attests* — and the operator, who cannot check,\n"+
			"is told to restart a box whose trail no longer exists. `CONTRACT.md` §5 freezes exit 0 as DONE,\n"+
			"and record_repair.go:17 names an L5.6 Repair BUTTON as the intended caller: it renders this as\n"+
			"SUCCESS with no human reading the sentence.\n\n"+
			"⚠️ THE APPEND-ONLY RECORD WAS NOT DESTROYED BY THIS ACT — the loss above is the availability\n"+
			"failure the act FAILED TO REPORT. That is the defect: the act is the liar, not the destroyer\n"+
			"(24REC-P17's own MED argument, recorded so it can be regraded).\n\n  output:\n%s\nbody: %s",
			theSurface, missionRows, prfSizeNote(size, exists), code, len(missing), missionRows, out, body)
	}
}

// prfDistinctActs collapses act lines that are the same COMMAND to one.
//
// ⭐ AND IT IS NOT A WEAKENING OF THE CHANNEL AXIS. Whether every channel that names the act carries a means is
// `G-PRF-a`'s property and it grades both; what this arm varies is the act's SUBJECT, and running the identical
// command a second time asks nothing new — worse, it asks it against the file the FIRST run created, which is a
// state this arm manufactured rather than one the product is in. Two channels carrying DIFFERENT lines are both
// still driven.
func prfDistinctActs(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, a := range in {
		if seen[a] {
			continue
		}
		seen[a] = true
		out = append(out, a)
	}
	return out
}

// prfSizeNote renders what is at a path for a failure message — the difference between *the act refused and
// touched nothing* and *the act minted a byte-plausible store* is the whole of 24REC-P17 (P3).
func prfSizeNote(size int64, exists bool) string {
	if !exists {
		return "nothing (the act created no file)"
	}
	if size == 0 {
		return "an empty file THIS ACT CREATED"
	}
	return "a " + strconv.FormatInt(size, 10) + "-byte store THIS ACT CREATED"
}
