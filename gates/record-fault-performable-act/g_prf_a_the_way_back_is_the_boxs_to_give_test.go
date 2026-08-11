//go:build gate

// Gate G-PRF-a — AN OPERATOR HOLDING ONLY WHAT THE APPLIANCE SAID MUST BE ABLE TO GET THEIR MISSION BACK.
//
// OPEN-FINDINGS `24REC-P15`, the PROPERTY half. `CONTRACT.md` §1, §3, §4, §5, §6.
//
// WHAT IT MEASURES, AND WHY IT IS AN EFFECT AND NOT A PROXY. It builds THE SHIPPED BINARY, seeds five
// authenticated rows through the product's own writer, makes one anchor cell UNREADABLE with a single UPDATE
// on the quiescent file, cold-boots the daemon over it, and then — holding NOTHING but the 503 an
// authenticated client receives and the operator's log — carries out the way back the appliance handed over
// and asks the surface for the mission. Nothing here greps source. Nothing here asks a product function
// whether the record is well. Nothing here writes to the store.
//
// ⭐⭐ THE ARM DOES NOT ASK WHETHER AN ACT IS *NAMED*. It asks whether the operator can get the mission back
// with what they were handed. That is why it needs no act vocabulary — and it is why it does not inherit
// `gates/record-fault-retraction` §8.5's measured defect, where one unrelated boot line carrying the word
// `restart` was enough to satisfy that unit's vocabulary and defeat a recorded mutant.
//
// ⭐⭐ AND IT PERFORMS NO ACT THE PRODUCT PROVIDES NO MEANS FOR (`CONTRACT.md` §3). It restarts the box, which
// `superd.plist` gives the operator. It runs a printed command line, which the box itself gives them. It does
// NOT put the damaged cell back, which is the act with no means and the whole of the finding — and which the
// unit one directory over performs in a helper whose comment says it is doing this.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. Both channels name *"restore the record, and then
// RESTART the appliance — both acts, in that order"*; neither carries a means for the first; and the second
// on its own, over a record still in the state described, arrives at the same refusal — which the appliance's
// own sentence says, and which the prover measured (`restart alone, record untouched ⇒ 503, polled 8s`).
//
// BOTH HALVES, ALWAYS:
//   - the CONTROL that the box is not simply broken — an undamaged mission serves 200 with every canary;
//   - the CONTROL that the state was reached at all — the damaged box refuses and the log speaks;
//   - the CONTROL that the verdict is the MISSION and not the status code — the canaries are read back out
//     of the 200, so a box that came up over a discarded mission fails here (`gates/seal-repair` §2 P3's law,
//     which cost that unit a round: a recovery graded by whether the box opens is not graded at all).
package recordfaultperformableact

import (
	"strings"
	"testing"
)

func TestGPRFa_TheWayBackIsTheBoxsToGive(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// CONTROL 1 — THE INSTRUMENT BITES IN THE OTHER DIRECTION. An undamaged mission must SERVE, with every
	// row on it. Without this, "the operator never got the mission back" is satisfiable by a fixture that
	// never had one.
	// -------------------------------------------------------------------------------------------------
	healthy := prfSeed(t, "control")
	prfStart(t, healthy)
	code, body := prfGet(t, healthy, theSurface)
	if code != 200 {
		t.Fatalf("G-PRF-a INCONCLUSIVE: an UNDAMAGED mission must serve %s, got %d.\n"+
			"The box refuses on its own, so nothing below distinguishes a way back that does not work from an\n"+
			"appliance that says the same thing whatever the operator does.\nbody: %s", theSurface, code, body)
	}
	if missing := prfMissingCanaries(healthy, body); len(missing) > 0 {
		t.Fatalf("G-PRF-a INCONCLUSIVE: %d of the %d seeded rows are NOT on the wire before anything was\n"+
			"touched (%s). The verdict below is *these rows came back*, and it cannot be read against a\n"+
			"fixture whose rows were never served.\nbody: %s", len(missing), missionRows,
			strings.Join(missing, ", "), body)
	}
	prfStop(healthy)

	// -------------------------------------------------------------------------------------------------
	// THE STATE. One UPDATE on a quiescent file — no DDL, no key, no adversary — then a cold boot.
	// -------------------------------------------------------------------------------------------------
	b := prfSeed(t, "third-state")
	prfDamageTheAnchorCell(t, b)
	prfStart(t, b)

	code, refusal := prfGet(t, b, theSurface)
	if code != 503 {
		t.Fatalf("G-PRF-a INCONCLUSIVE: the third state did not reach %s as a refusal (got %d). This arm grades\n"+
			"the WAY BACK a refusal hands over; a state that does not refuse hands over nothing. Whether it\n"+
			"SHOULD refuse is gates/record-fault-truth's property, not this one's.\nbody: %s",
			theSurface, code, refusal)
	}
	operatorLog := prfLog(b)
	if strings.TrimSpace(operatorLog) == "" {
		t.Fatalf("G-PRF-a INCONCLUSIVE: the operator's log is EMPTY in the third state. On a box docs/00 §5\n" +
			"gives no terminal, a channel that said nothing cannot be graded on what it handed over.")
	}

	// -------------------------------------------------------------------------------------------------
	// ⭐ FROM HERE ON, THE OPERATOR HAS ONLY WHAT THE APPLIANCE SAID. Two channels, verbatim.
	// -------------------------------------------------------------------------------------------------
	channels := []struct{ name, text string }{
		{"the operator's own client (the " + theSurface + " 503 body)", refusal},
		{"the operator's log (.run/scd.log — docs/00 §5: there is no terminal)", operatorLog},
	}
	for _, ch := range channels {
		t.Logf("G-PRF-a CHANNEL %s\n%s", ch.name, strings.TrimSpace(ch.text))
	}

	// THE MEANS, CARRIED OUT. Every act line each channel carries is run EXACTLY as printed, against the box
	// the operator actually has: the running appliance. Nothing is substituted in, nothing is appended, and
	// no argument is supplied — a line that needs the pre-damage count needs a value nobody in this state
	// holds, and it fails here rather than being quietly completed by the exam (CONTRACT.md §7.2).
	var carried int
	for _, ch := range channels {
		for _, act := range prfActsIn(ch.text) {
			carried++
			t.Logf("G-PRF-a CARRYING OUT the act %s handed over:\n  %s", ch.name, act)
			out, err := prfCarryOutAct(t, act)
			if err != nil {
				t.Errorf("G-PRF-a FAILED: %s handed the operator this act and it did not succeed (%v).\n"+
					"⭐ A CHANNEL THAT CARRIES A MARKER OVER A COMMAND THAT DOES NOT WORK HAS FAILED HARDER\n"+
					"than one that carries nothing: it has also told the operator it had an answer.\n"+
					"  act: %s\n  output:\n%s", ch.name, err, act, out)
			}
		}
	}
	t.Logf("G-PRF-a MEASURED: the two channels handed the operator %d executable act(s).", carried)

	// THE SECOND ACT THE EXAM MAY PERFORM (CONTRACT.md §3): a restart. The product provides the means and it
	// is reachable in the field, so an operator who was told to restart can restart.
	prfRestart(t, b)

	code, body = prfPollFor(t, b, theSurface, 200, settleWindow)
	if code != 200 {
		t.Fatalf("G-PRF-a FAILED — 24REC-P15: an operator holding ONLY what this appliance said cannot get\n"+
			"their mission back.\n\n"+
			"  the state: one UPDATE made the anchor's count cell unreadable — no DDL, no key, no adversary,\n"+
			"             and reachable by a partial write or bit rot with no actor at all\n"+
			"  what the appliance handed over: %d executable act line(s) across both channels\n"+
			"  what the operator then did: carried out every one of them, then restarted the appliance\n"+
			"  what %s answers: %d (polled %s)\n\n"+
			"⭐⭐ THE APPLIANCE NAMES AN ACT — *restore the record* — AND PROVIDES NO MEANS TO PERFORM IT.\n"+
			"The exam is forbidden to supply one (CONTRACT.md §3), which is the only reason this is visible:\n"+
			"gates/record-fault-retraction is GREEN over this same box because its harness performs step 1\n"+
			"itself with a value it captured before it did the damage — a value that, in this state, is the\n"+
			"one thing nobody can read.\n\n"+
			"⚠️ TWO DISCHARGES, AND THIS ARM CHOOSES NEITHER (CONTRACT.md §2): make the act exist, or stop\n"+
			"naming it and escalate to 24REC-Q1. Under the second this arm stays RED, deliberately — a way\n"+
			"back that does not exist is not greened by ceasing to mention it.\n\n"+
			"body: %s\n--- scd log ---\n%s", carried, theSurface, code, settleWindow, body, prfLog(b))
	}

	// THE VERDICT IS THE MISSION, NEVER THE STATUS CODE. A cold provision over a discarded mission answers
	// 200 perfectly, and that is the state this whole family exists to refuse.
	if missing := prfMissingCanaries(b, body); len(missing) > 0 {
		t.Fatalf("G-PRF-a FAILED: the surface came back 200 and the mission did not. %d of the %d seeded rows\n"+
			"are gone: %s\n\n"+
			"⭐ A RECOVERY ROUTE GRADED BY WHETHER THE BOX OPENS IS NOT GRADED AT ALL — THE VERDICT IS WHETHER\n"+
			"THE MISSION SURVIVED (gates/seal-repair §2 P3, earned there by an arm that certified its own\n"+
			"destruction).\nbody: %s", len(missing), missionRows, strings.Join(missing, ", "), body)
	}

	t.Logf("G-PRF-a MEASURED: after carrying out %d handed-over act(s) and a restart, %s serves 200 with all\n"+
		"%d seeded rows on the wire.", carried, theSurface, missionRows)
}
