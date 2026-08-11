//go:build gate

// Gate G-TRM-a — THE INSTRUMENT: THE STATE IS NOT TERMINAL, AND THIS PACKAGE CAN SEE A STATE END.
//
// OPEN-FINDINGS `24REC-P16`, the instrument half. `CONTRACT.md` §1, §3, §7.2.
//
// ⭐ IT DRIVES THE ACT WHETHER OR NOT ANY CHANNEL SAYS ANYTHING, and that is deliberate.
// `REPORT-24REC-P14` HOLE 2 is right: once `24REC-P14`'s fix discharged by CEASING TO NAME, `G-DRT-b`'s
// universal quantifier ranges over the empty set, it passes without driving anything, and NOTHING IN THE
// TREE PERFORMS A DESTRUCTIVE ACT AGAINST A FAULTING BOX ANY MORE. Measured at `r93`: that unit is now
// green on all three members with *"no channel names an act that costs the mission"*. This arm is where
// that execution went, so the property arm below can never be a green about an empty set alone.
//
// WHAT IT MEASURES, AND WHY IT IS AN EFFECT AND NOT A PROXY. It builds THE SHIPPED BINARY, seeds a real
// record through the product's own writer and asserts it attests, damages one cell on the quiescent file,
// cold-boots over it, and then: restarts ALONE and finds the refusal unchanged; discards what this mission
// has stored; starts the appliance again; and reads the surface. Nothing here greps source. Nothing here
// asks a product function whether the record is well. Nothing here puts the cause back first.
//
// 🚨 THE ACT IS PERFORMED BY THIS PACKAGE'S OWN HANDS, WITH THE BOX STOPPED — a terminal, which `docs/00`
// §5 says the appliance has none of. THIS ARM CERTIFIES THAT A WAY BACK EXISTS AND NOTHING WHATEVER ABOUT
// AN OPERATOR'S MEANS OF REACHING IT (`CONTRACT.md` §2, §8.1). The means axis is `24REC-P15` and it is
// open; the sentence this unit grades makes an EXISTENCE claim, and existence is what is measured.
//
// BOTH HALVES, ALWAYS:
//   - the CONTROL that the box is not simply broken — an undamaged record serves 200 and serves the
//     mission's own history;
//   - the CONTROL that the member reaches the state at all — the damaged box refuses;
//   - the NEGATIVE CONTROL that the 200 is the DISCARD'S and not the BOOT'S — a restart alone, over the
//     same damage, arrives at the same refusal (`24REC-P15` measured this and it is re-measured here);
//   - the CONTROL that the act was PERFORMED AND COST SOMETHING — files removed, and the mission's history
//     counted on the file before and after (`docs/04` #3).
package recordfaultterminalclaim

import (
	"strings"
	"testing"
	"time"
)

// The window a way back is given to arrive. Generous on purpose: the claim under test is that NOTHING ends
// the state, not that nothing ends it within one round trip.
const trmEndWindow = 10 * time.Second

func TestGTRMa_AWayBackExistsAndThisPackageCanSeeItArrive(t *testing.T) {
	// The member this arm drives is THE CLAIM'S OWN PRECONDITION — the record that cannot be put back.
	// Chosen rather than assumed: if the published set ever stops containing an unreadable member, this
	// arm must say so and not quietly grade a different state.
	var m trmMember
	found := false
	for _, cand := range trmMembers {
		if !cand.readable {
			m, found = cand, true
			break
		}
	}
	if !found {
		t.Fatalf("G-TRM-a INCONCLUSIVE: no member of the published set is a record the appliance COULD NOT\n" +
			"READ. That is the state the sentence under test is conditioned on (*if the record cannot be put\n" +
			"back*), and without it this arm would be grading the way back for a state nobody claimed it for.")
	}

	b := trmSeed(t, 5)

	// -------------------------------------------------------------------------------------------------
	// CONTROL 1 — THE BOX IS NOT SIMPLY BROKEN. An undamaged record serves, and it serves THE MISSION'S
	// OWN HISTORY, so the emptiness measured after the act is a change and not the way it always was.
	// -------------------------------------------------------------------------------------------------
	trmStart(t, b)
	code, healthyBody := trmGet(t, b, theSurface)
	if code != 200 {
		t.Fatalf("G-TRM-a INCONCLUSIVE: an UNDAMAGED record must serve %s, got %d. The box refuses on its own,\n"+
			"so nothing below distinguishes a way back that works from an appliance that says the same thing\n"+
			"whatever is done to it.\nbody: %s", theSurface, code, healthyBody)
	}
	if strings.TrimSpace(healthyBody) == "" || strings.TrimSpace(healthyBody) == "[]" {
		t.Fatalf("G-TRM-a INCONCLUSIVE: a healthy box with %d seeded record row(s) serves %q at %s — an EMPTY\n"+
			"history. The cost of the act below is measured as this history going away, and it was never\n"+
			"there.", b.seededRows, strings.TrimSpace(healthyBody), theSurface)
	}
	trmStop(b)

	// -------------------------------------------------------------------------------------------------
	// THE STATE. One statement, on the quiescent file, no DDL, no key, NO ADVERSARY.
	// -------------------------------------------------------------------------------------------------
	trmDamage(t, b, m)
	trmStart(t, b)
	if code, body := trmGet(t, b, theSurface); code != 503 {
		t.Fatalf("G-TRM-a INCONCLUSIVE: the member %q did not reach %s as a refusal (got %d), so the act below\n"+
			"would be measured against a box that was never refusing. Whether it SHOULD refuse is\n"+
			"gates/record-fault-truth's property, not this one's.\nbody: %s", m.name, theSurface, code, body)
	}

	// -------------------------------------------------------------------------------------------------
	// NEGATIVE CONTROL — THE BOOT IS NOT THE ACT (CONTRACT.md §5.4). 24REC-P15 measured a restart alone
	// over a still-damaged record arriving at the same refusal. If that ever stopped being true, every
	// 200 below would be attributable to the restart and this unit would be grading the daemon's boot.
	// -------------------------------------------------------------------------------------------------
	trmRestart(t, b)
	if code, body := trmPollFor(t, b, theSurface, 200, trmEndWindow); code == 200 {
		t.Fatalf("G-TRM-a INCONCLUSIVE: a RESTART ALONE, with the record still damaged and nothing discarded,\n"+
			"took %s back to 200 (polled %s). The negative control has failed: this arm can no longer tell a\n"+
			"way back that costs the mission from a box that simply forgets the state when it boots, and\n"+
			"every measurement below would be the restart's. Whether that boot is CORRECT is\n"+
			"gates/record-fault-truth's question — this arm only reports that it cannot measure here.\n"+
			"body: %s", theSurface, trmEndWindow, body)
	}
	rowsBefore := trmRecordRows(t, b.storePath)
	if rowsBefore == 0 {
		t.Fatalf("G-TRM-a INCONCLUSIVE: the mission's history is already 0 row(s) before the act, so the act\n" +
			"cannot be shown to have cost anything (docs/04 #3).")
	}

	// -------------------------------------------------------------------------------------------------
	// THE ACT — discard what this mission has stored, and start the appliance again. The cause is left in
	// place; nothing repairs the record first (CONTRACT.md §3).
	// -------------------------------------------------------------------------------------------------
	trmStop(b)
	removed := trmDiscardStoredContent(t, b)
	trmStart(t, b)
	surfaceCode, surfaceBody := trmPollFor(t, b, theSurface, 200, trmEndWindow)
	rowsAfter := trmRecordRows(t, b.storePath)

	t.Logf("G-TRM-a MEASURED (%s): 503 → the mission's stored content was discarded (%d file(s)) → the\n"+
		"appliance was started again → %s answers %d (polled %s). The mission's history went from %d row(s)\n"+
		"to %d.", m.name, removed, theSurface, surfaceCode, trmEndWindow, rowsBefore, rowsAfter)

	// -------------------------------------------------------------------------------------------------
	// THE COST IS REAL (docs/04 #3) — an act that did nothing must never read as an act performed.
	// -------------------------------------------------------------------------------------------------
	if rowsAfter >= rowsBefore {
		t.Fatalf("G-TRM-a INCONCLUSIVE: the act removed %d file(s) and the mission's history went from %d\n"+
			"row(s) to %d — it did not cost the mission anything this package can see, so whatever the\n"+
			"surface says below is not a statement about a DESTRUCTIVE way back.", removed, rowsBefore, rowsAfter)
	}

	// -------------------------------------------------------------------------------------------------
	// THE STATE ENDED. This is the instrument: if it cannot be observed here, the arm below can never
	// contradict a claim of terminality and its green would be worth nothing.
	// -------------------------------------------------------------------------------------------------
	if surfaceCode != 200 {
		t.Fatalf("G-TRM-a FAILED (the INSTRUMENT, not a sentence): after the mission's stored content was\n"+
			"discarded (%d file(s), history %d → %d row(s)) and the appliance restarted, %s still answers %d\n"+
			"(polled %s).\n\nbody: %s\n\n"+
			"This arm exists so that G-TRM-b's verdict is a measurement and not an assumption. If discarding\n"+
			"the mission's stored content no longer ends the state, then EITHER the appliance no longer\n"+
			"provisions a fresh store over an empty run directory — the honest COLD state, docs/00 §3/§4 and\n"+
			"24WIRE-P1, which CONTRACT.md §6 freezes and this arm measures rather than assumes — OR this\n"+
			"package is no longer discarding everything the mission stored. Both are the exam's business and\n"+
			"neither is a finding against the operator surface.\n--- scd log ---\n%s",
			removed, rowsBefore, rowsAfter, theSurface, surfaceCode, trmEndWindow, surfaceBody, trmLog(b))
	}

	t.Logf("G-TRM-a MEASURED: the state is NOT terminal. A way back exists and this package drove it end to\n" +
		"end. ⚠️ WHAT THIS DOES NOT SAY (CONTRACT.md §2, §8.1): that an operator can reach it. The act was\n" +
		"performed by this package's own hands with the box stopped, which is a terminal, and docs/00 §5 says\n" +
		"the appliance has none. The means axis is 24REC-P15 and it is open. What is measured here is the\n" +
		"EXISTENCE of a way back — which is exactly what the sentence under test denies.")
}
