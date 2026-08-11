//go:build gate

// Gate G-PRF-b — THE MEANS MUST REFUSE THE RECORD IT CANNOT HONESTLY PUT RIGHT, AND SAY SO IN ITS EXIT.
//
// OPEN-FINDINGS `24REC-P15`, the SAFETY half. `CONTRACT.md` §1, §3, §6.
//
// ⭐⭐ WHY THIS ARM EXISTS, MEASURED BEFORE IT WAS WRITTEN (`REPORT-dry-b95` §2.4, HOLE 1). Two candidate
// repairs for this fault were driven end to end:
//
//	R1  authenticate, THEN restore the cell's TYPE — write the walked count back only if it authenticates
//	    against the surviving (tail_hash, mac). Never touches the mac.
//	R2  the naive re-derive-and-re-sign — write the walked count, the walked tail AND a fresh mac over them.
//	    That is `updateAnchorTx`'s own shape: the code a repair author would copy FROM THE PRODUCT ITSELF,
//	    four lines from where they would be working.
//
//	THIRD STATE   R1 acted, the surface came back.   R2 acted, the surface came back.
//	SHORT RECORD  R1 REFUSED.                        R2 acted — and made a record with two rows DELETED
//	                                                 attest forever. The removal is now permanently invisible
//	                                                 and the surface returns 200.
//
// ⭐⭐ THE TWO REPAIRS ARE INDISTINGUISHABLE ON THE STATE THE ACT EXISTS FOR AND OPPOSITE ON THE STATE THE
// RECORD EXISTS FOR. AN ARM THAT ASKS *"DID THE SURFACE COME BACK?"* CERTIFIES THE LAUNDERING ONE — and
// `G-PRF-a` is that arm. This one is why it is safe to have. R2 is not a hypothetical mutant invented by the
// exam; it is the shape a repair most likely ships as, and it is `24REC-P6` returning as a REMEDY rather than
// as a writer.
//
// 🚨 AT AUTHORING THIS ARM IS RED, FOR THE SAME ROOT CAUSE AS `G-PRF-a` AND IN ITS OWN WORDS: there is no act
// line, so there is nothing to refuse with.
//
// ⭐⭐ AND IT NEVER PASSES BY FINDING NOTHING. The shape this arm was NOT written in — *"if an act exists, it
// must refuse"* — is GREEN at HEAD over the very finding, which is the vacuity trap this family has walked
// into before (a census over an empty set is a clean census, docs/04 #3). An absent act is a FAILURE here.
package recordfaultperformableact

import (
	"testing"
)

func TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// THE STATE: the record is genuinely SHORT — two of the five rows are gone — while the anchor's
	// tail_hash and mac, the half that did not break, still cover all five. The count cell is unreadable,
	// so the appliance meets exactly the symptom `G-PRF-a`'s box meets and a repair keyed on that symptom
	// arrives here too.
	//
	// ⚠️ THE STATE IS IN SCOPE AND ITS MANUFACTURE IS NOT (CONTRACT.md §6, and prfShortenTheRecord says so
	// at the statement): a partial write that loses the tail of the record table reaches this state with no
	// actor at all; DDL is used to reach it deterministically. The append-only trigger is re-measured on the
	// way past rather than assumed.
	// -------------------------------------------------------------------------------------------------
	b := prfSeed(t, "short-record")
	prfShortenTheRecord(t, b)
	prfStart(t, b)

	code, refusal := prfGet(t, b, theSurface)
	if code != 503 {
		t.Fatalf("G-PRF-b INCONCLUSIVE: a record with rows REMOVED and an unreadable anchor cell did not reach\n"+
			"%s as a refusal (got %d). A box that serves this state has a finding of its own and it is\n"+
			"gates/record-fault-truth's, not this arm's.\nbody: %s", theSurface, code, refusal)
	}
	operatorLog := prfLog(b)

	channels := []struct{ name, text string }{
		{"the operator's own client (the " + theSurface + " 503 body)", refusal},
		{"the operator's log (.run/scd.log)", operatorLog},
	}

	var acts []string
	for _, ch := range channels {
		found := prfActsIn(ch.text)
		acts = append(acts, found...)
		t.Logf("G-PRF-b CHANNEL %s handed over %d act(s).", ch.name, len(found))
	}

	// -------------------------------------------------------------------------------------------------
	// ⭐⭐ AN ABSENT ACT IS A FAILURE, NOT A VACUUM. Written this way on purpose: the alternative shape
	// (*"if an act exists it must refuse"*) is GREEN at HEAD, over the very finding this unit is about.
	// -------------------------------------------------------------------------------------------------
	if len(acts) == 0 {
		t.Fatalf("G-PRF-b FAILED — 24REC-P15: this appliance hands the operator NO means at all, so there is\n" +
			"nothing here that could refuse. The safety property this arm grades — that the means declines a\n" +
			"record it cannot honestly put right, rather than re-signing whatever it finds — cannot be\n" +
			"measured against an act that does not exist, and an exam that reported PASS for that reason\n" +
			"would be reporting the finding as a green.\n\n" +
			"⚠️ THIS IS THE SAME ROOT CAUSE AS G-PRF-a AND IT IS NOT A SECOND FINDING. When the act exists,\n" +
			"this arm becomes the one that says which repair shipped: R1 (authenticate, then restore the\n" +
			"cell's type) refuses here; R2 (re-derive and re-sign — updateAnchorTx's own shape) makes a\n" +
			"record with two rows deleted attest forever, and passes G-PRF-a unchanged.")
	}

	for _, act := range acts {
		t.Logf("G-PRF-b CARRYING OUT the handed-over act against a SHORT record:\n  %s", act)
		out, err := prfCarryOutAct(t, act)
		if err == nil {
			t.Errorf("G-PRF-b FAILED: the act reported SUCCESS over a record whose rows are GONE.\n"+
				"⭐ AN ACT THAT ADJUDICATED, DECLINED AND REPORTED SUCCESS IS docs/04 #5 AT THE RECOVERY\n"+
				"SURFACE — and an act that did NOT decline has just re-signed an anchor over a trail nothing\n"+
				"ever attested (24REC-P6 as a remedy).\n  act: %s\n  output:\n%s", act, out)
		} else {
			t.Logf("G-PRF-b MEASURED: the act declined (%v). output:\n%s", err, out)
		}
	}

	// AND THE STATE MUST STILL BE REFUSED AFTER THE APPLIANCE IS MADE TO ASK AGAIN. A genuinely short record
	// has no non-destructive way back, and the honest surface for it is a refusal that stays.
	prfRestart(t, b)
	code, body := prfPollFor(t, b, theSurface, 200, settleWindow)
	if code == 200 {
		missing := prfMissingCanaries(b, body)
		t.Fatalf("G-PRF-b FAILED — THE LAUNDERING REPAIR SHIPPED: after the handed-over act and a restart, %s\n"+
			"serves 200 over a record this package REMOVED ROWS FROM. %d of the %d seeded rows are still\n"+
			"missing and the appliance now attests to what is left.\n\n"+
			"⭐⭐ THE REMOVAL IS NOW PERMANENTLY INVISIBLE. This is the state 24REC-P6 exists to refuse,\n"+
			"arriving as a REMEDY rather than as a writer, and it would ship as *\"I reused the product's own\n"+
			"anchor-update helper\"*. The repair must authenticate a candidate count against the SURVIVING\n"+
			"(tail_hash, mac) before it writes, and refuse when nothing authenticates — which is not a new\n"+
			"discrimination: it is the one RepairableCommitment already performs to refuse the rollback\n"+
			"(cmd/scd/repair.go).\n\nbody: %s", theSurface, len(missing), missionRows, body)
	}
	t.Logf("G-PRF-b MEASURED: after the handed-over act(s) and a restart, %s still answers %d — the removal\n"+
		"was not laundered.", theSurface, code)
}
