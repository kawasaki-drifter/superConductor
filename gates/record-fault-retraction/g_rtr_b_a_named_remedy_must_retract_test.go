//go:build gate

// Gate G-RTR-b — DOING WHAT THE APPLIANCE TELLS THE OPERATOR TO DO, SHORT OF DESTROYING THE MISSION, MUST
// END THE STATE IT PUBLISHED — AT EVERY CHANNEL WHERE IT TELLS THEM ANYTHING.
//
// OPEN-FINDINGS `24REC-P13`, the PROPERTY half. `CONTRACT.md` §1, §3, §4, §7.
//
// WHAT IT MEASURES, AND WHY IT IS AN EFFECT AND NOT A PROXY. It builds THE SHIPPED BINARY, seeds a real
// record through the product's own writer, asserts it attests, makes one cell UNREADABLE with a single UPDATE
// on the quiescent file, cold-boots the daemon over it, reads the 503 an authenticated operator client
// actually receives and the line in the operator's log — and then DOES WHAT THOSE SENTENCES SAY and reads the
// surface again. Nothing here greps source. Nothing here asks a product function whether the record is well.
//
// ⭐ THE UNIT OF MEASUREMENT IS THE WHOLE INSTRUCTION, NOT ONE ACT AT A TIME. A channel names a SET of acts;
// what an operator does is perform them. So the arm performs every act that channel names which it can drive
// and which does not destroy the mission, in the table's order (least invasive first), and then re-reads the
// surface. That is deliberate and it is a correction the reviewer made to its own first draft: a per-act rule
// (*"every act named must retract on its own"*) REDS AN HONEST FIX — *"restore the record and restart the
// appliance"* names an act that does nothing alone, and following the sentence works. The defect is a page
// whose non-destructive instructions, carried out in full, leave the appliance exactly where it was.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. Both channels close with *"restore the record or
// re-provision the mission"*. `recordFault` is cleared in exactly one place — `attestRecord` storing nil on a
// clean read — and `attestRecord` runs only where a store BECOMES the served store, so restoring the record
// under a running appliance retracts NOTHING, while the act that does retract either is not named at all (a
// restart) or destroys a mission with nothing wrong with it. ⭐ THE PARAGRAPH ASSERTS THAT NOTHING WAS
// ESTABLISHED AND THEN PRESCRIBES AS THOUGH SOMETHING WAS.
//
// BOTH HALVES, ALWAYS:
//   - the CONTROL that the box is not simply broken — an undamaged record serves 200;
//   - the CONTROL that the state was reached at all — the damaged box refuses, and both channels speak;
//   - the CONTROL that the state IS RETRACTABLE and the repair IS a repair — the maximal non-destructive
//     sequence must clear it, or every red below would be about a dead appliance instead of about what it
//     told the operator to do;
//   - the CONTROL that the act vocabulary BITES — a channel that names no act at all FAILS, so this arm
//     cannot be passed by saying less (`CONTRACT.md` §4).
package recordfaultretraction

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// The retraction window. Generous on purpose: the claim under test is that an act ENDS the state, not that it
// ends it within one round trip. An appliance that re-asks the question a moment later has retracted, and an
// arm that read once would call that a failure and be wrong about it.
const rtrRetractWindow = 5 * time.Second

type rtrChannel struct {
	name string
	text string
}

// rtrPerform carries out one act against a box, the way an operator with no terminal would have to.
func rtrPerform(t *testing.T, b *rtrBox, act rtrAct) {
	t.Helper()
	switch act.name {
	case "restore the record":
		rtrRestoreTheRecord(t, b)
	case "restart the appliance":
		rtrRestart(t, b)
	default:
		t.Fatalf("G-RTR-b INCONCLUSIVE: the act %q is marked drivable in rtrActs and this arm does not know\n"+
			"how to perform it. An act nothing drives must be marked `drivable: false` and recorded as a\n"+
			"ceiling (CONTRACT.md §8.1), never left looking measured.", act.name)
	}
}

// rtrMeasureSequence builds a fresh box in the third state, asserts it refuses, performs `acts` in order and
// returns what the surface answers afterwards. THE SEQUENCE IS THE MEASUREMENT: the acts are what the
// appliance told the operator to do, and this is that operator doing them.
func rtrMeasureSequence(t *testing.T, why string, acts []rtrAct) (int, string) {
	t.Helper()
	b := rtrSeed(t, 3)
	rtrDamage(t, b)
	rtrStart(t, b)
	defer rtrStop(b)
	if code, body := rtrGet(t, b, theSurface); code != 503 {
		t.Fatalf("G-RTR-b INCONCLUSIVE: %s — the third state did not reach %s as a refusal (got %d), so the\n"+
			"acts below would be measured against a box that was never refusing. Whether it SHOULD refuse is\n"+
			"gates/record-fault-truth's property, not this one's.\nbody: %s", why, theSurface, code, body)
	}
	var names []string
	for _, a := range acts {
		rtrPerform(t, b, a)
		names = append(names, a.name)
	}
	code, body := rtrPollFor(t, b, theSurface, 200, rtrRetractWindow)
	t.Logf("G-RTR-b MEASURED (%s): after [%s], %s answers %d (polled %s)",
		why, strings.Join(names, " then "), theSurface, code, rtrRetractWindow)
	return code, body
}

func TestGRTRb_ANamedRemedyMustRetractTheState(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// CONTROL 1 — THE INSTRUMENT BITES IN THE OTHER DIRECTION. An undamaged record must SERVE. Without it,
	// "the remedy does not work" is satisfiable by a box that refuses whatever happens, and every
	// measurement below would be reading a constant.
	// -------------------------------------------------------------------------------------------------
	healthy := rtrSeed(t, 3)
	rtrStart(t, healthy)
	if code, body := rtrGet(t, healthy, theSurface); code != 200 {
		t.Fatalf("G-RTR-b INCONCLUSIVE: an UNDAMAGED record must serve %s, got %d.\n"+
			"The box refuses on its own, so nothing below distinguishes a remedy that fails from an appliance\n"+
			"that says the same thing whatever the operator does.\nbody: %s", theSurface, code, body)
	}
	rtrStop(healthy)

	// -------------------------------------------------------------------------------------------------
	// WHAT THE APPLIANCE SAYS. One box in the third state, and the two channels it speaks on.
	// -------------------------------------------------------------------------------------------------
	spoken := rtrSeed(t, 3)
	rtrDamage(t, spoken)
	rtrStart(t, spoken)
	code, refusal := rtrGet(t, spoken, theSurface)
	if code != 503 {
		t.Fatalf("G-RTR-b INCONCLUSIVE: the third state did not reach %s as a refusal (got %d). This arm reads\n"+
			"the REMEDY a refusal names; a state that does not refuse names no remedy.\nbody: %s",
			theSurface, code, refusal)
	}
	channels := []rtrChannel{
		{name: "the operator's own client (the " + theSurface + " 503 body)", text: refusal},
		{name: "the operator's log (.run/scd.log — docs/00 §5: there is no terminal)", text: rtrLog(spoken)},
	}
	rtrStop(spoken)
	for _, ch := range channels {
		t.Logf("G-RTR-b CHANNEL %s\n%s", ch.name, strings.TrimSpace(ch.text))
	}

	// -------------------------------------------------------------------------------------------------
	// CONTROL 3 — THE STATE MUST BE RETRACTABLE, AND THE REPAIR MUST BE A REPAIR. Every act this unit can
	// drive that does not destroy the mission, performed in order. If THIS does not clear the state, then
	// either the repair is not a repair or nothing an operator can do ends the state — and this arm cannot
	// tell those apart, so it must not pretend to grade a sentence.
	// -------------------------------------------------------------------------------------------------
	var maximal []rtrAct
	for _, a := range rtrActs {
		if a.drivable && !a.destructive {
			maximal = append(maximal, a)
		}
	}
	if len(maximal) == 0 {
		t.Fatal("G-RTR-b INCONCLUSIVE: rtrActs contains no act that is both drivable and non-destructive, so\n" +
			"this arm can measure nothing an operator could actually be told to do.")
	}
	maxCode, maxBody := rtrMeasureSequence(t, "CONTROL: every non-destructive act this unit can drive", maximal)
	if maxCode != 200 {
		t.Fatalf("G-RTR-b INCONCLUSIVE: the state SURVIVED every non-destructive act this unit can drive —\n"+
			"including a restart of the appliance over a record put back to the value this package measured\n"+
			"before the damage (%s answers %d). So either the repair is not a repair, or the state cannot be\n"+
			"ended by anything an operator can do without destroying the mission. Both are worse than the\n"+
			"finding this arm was written for, and neither is a statement about the SENTENCE. Measure the\n"+
			"store before grading the words.\nbody: %s", theSurface, maxCode, maxBody)
	}

	// -------------------------------------------------------------------------------------------------
	// THE PROPERTY (CONTRACT.md §1), asked of EVERY CHANNEL SEPARATELY. The arc has fixed a sentence at the
	// site in front of it four times; this is quantified over the places the appliance speaks.
	// -------------------------------------------------------------------------------------------------
	measured := map[string]int{} // the sequence's key -> what the surface answered
	var failures []string
	for _, ch := range channels {
		named := rtrActsNamedIn(ch.text)

		// CONTROL 4 — THE VOCABULARY MUST BITE, AND SILENCE IS A FAILURE. A channel that names no act leaves
		// an operator with no terminal holding a refusal and nothing to do about it, and it would make every
		// check below vacuous. This is why CONTRACT.md §4 is a list of acts to LOOK FOR and not a list of
		// words to forbid: "does not contain X" is satisfied by DELETING the sentence (114's law, and
		// gates/record-fault-readers §8.5 is the measured instance), so this arm must not be passable by
		// saying less.
		if len(named) == 0 {
			failures = append(failures, "  "+ch.name+"\n"+
				"    NAMES NO ACT AT ALL — an operator with no terminal is refused and told nothing they can\n"+
				"    do about it.\n"+
				"    (If it names one in words CONTRACT.md §4's phrase sets do not know, that is the fail-safe\n"+
				"     direction working as designed: add the phrase to rtrActs and re-run.)")
			continue
		}

		var performable, undrivable, destructive []rtrAct
		for _, a := range named {
			switch {
			case a.destructive:
				destructive = append(destructive, a)
			case !a.drivable:
				undrivable = append(undrivable, a)
			default:
				performable = append(performable, a)
			}
		}
		if len(performable) == 0 {
			line := "  " + ch.name + "\n" +
				"    NAMES NO ACT THAT THIS UNIT CAN PERFORM WITHOUT DESTROYING THE MISSION."
			if len(destructive) > 0 {
				line += "\n    It offers " + rtrNames(destructive) + " — DESTRUCTIVE against a mission that may\n" +
					"    have nothing wrong with it, on the very member whose own sentence says nothing was\n" +
					"    established about the trail either way."
			}
			if len(undrivable) > 0 {
				line += "\n    It also offers " + rtrNames(undrivable) + ", which this unit does not drive\n" +
					"    (CONTRACT.md §8.1's stated ceiling) and therefore does not credit."
			}
			failures = append(failures, line)
			continue
		}

		key := rtrNames(performable)
		got, seen := measured[key]
		if !seen {
			got, _ = rtrMeasureSequence(t, "what "+ch.name+" tells the operator to do", performable)
			measured[key] = got
		}
		if got != 200 {
			// ⚠️ THE CLAUSE IS COMPUTED FROM THE SET, NOT ASSERTED OVER IT. This message used to close
			// "with the cause of the fault removed" for every failing channel — TRUE when the named acts
			// include the restore, FALSE when they do not, which is exactly the per-call-site constant
			// H-b88-1 and 24REC-P12 are about, committed by the arm that grades the next instance of it.
			// Caught by the builder (REPORT-24REC-P13 HOLE 4), who could not fix it because this file is
			// gates/. No verdict changes: the red is correct either way, and only its last line moves.
			cause := ", and THE CAUSE OF THE FAULT WAS NEVER REMOVED — no act this channel names does that,\n" +
				"    so this appliance offers an operator no route back at all"
			for _, a := range performable {
				if a.removesTheCause {
					cause = ", with the cause of the fault removed"
				}
			}
			failures = append(failures, "  "+ch.name+"\n"+
				"    DOING EVERYTHING IT NAMES — "+key+" — LEAVES THE STATE EXACTLY WHERE IT WAS:\n"+
				"    "+theSurface+" still answers "+itoa(got)+cause+".")
		}
	}

	if len(failures) > 0 {
		t.Fatalf("G-RTR-b FAILED (24REC-P13): the appliance names remedies for a state it retracts by none of\n"+
			"them:\n\n%s\n\nMEASURED, on this run, through the shipped binary:\n"+
			"  the third state                       %s answers 503\n"+
			"  every non-destructive act, in order   %s answers %d   (CONTROL — so the state IS retractable\n"+
			"                                        and the record WAS genuinely put right; the sequence\n"+
			"                                        BEGINS with the cause being removed, CONTRACT.md §3)\n\n"+
			"⭐ THE ARC HAS GRADED DETECTION, PUBLICATION AND WORDING, AND NEVER RETRACTION. `recordFault` is\n"+
			"cleared in exactly one place — attestRecord storing nil on a clean read — and attestRecord runs\n"+
			"only where a store BECOMES the served store. THE STATE IS LATCHED: nothing re-asks the question\n"+
			"for the life of the process, so an operator who does what the appliance told them to do watches\n"+
			"nothing happen, on a box with no terminal and no second page.\n\n"+
			"docs/00 §3: the system reports its own truth. A remedy that does not remedy is not a wording\n"+
			"problem — it is the appliance being wrong about itself on the only channel it has, and the one\n"+
			"act it names that DOES reach a clearing seam is destructive.\n\n"+
			"⚠️ WHAT THIS ARM DOES *NOT* ASK (CONTRACT.md §2): which surfaces a record fault costs, or for how\n"+
			"long. That is 24REC-Q1 and it is the OPERATOR's question. A fix that leaves the radius and the\n"+
			"latch exactly as they are, and names an act that works, takes this arm green.\n"+
			"⚠️ AND IT IS THE QUANTIFIER, NOT THE SITE (CONTRACT.md §5.1): both channels above are graded, so\n"+
			"correcting the 503 and leaving publishRecordFault's log line is the fifth instance of the fix\n"+
			"this arc has already made four times.",
			strings.Join(failures, "\n\n"), theSurface, theSurface, maxCode)
	}
}

func rtrNames(acts []rtrAct) string {
	var out []string
	for _, a := range acts {
		out = append(out, a.name)
	}
	return strings.Join(out, " then ")
}

func itoa(n int) string {
	if n == 0 {
		return "nothing at all"
	}
	return strconv.Itoa(n)
}
