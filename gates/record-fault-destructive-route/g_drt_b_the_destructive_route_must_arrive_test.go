//go:build gate

// Gate G-DRT-b — A REMEDY THAT COSTS THE MISSION MUST ARRIVE: PERFORMED ALONE, ON EVERY MEMBER AT WHICH IT
// IS NAMED, IT MUST END THE STATE.
//
// OPEN-FINDINGS `24REC-P14`, the PROPERTY half. `CONTRACT.md` §1, §3, §4, §7.
//
// ⭐⭐ A NON-DESTRUCTIVE ACT IS A STEP IN A SEQUENCE; A DESTRUCTIVE ACT IS A ROUTE OF ITS OWN AND MUST STAND
// ALONE. `gates/record-fault-retraction` §7 grades the WHOLE INSTRUCTION — every non-destructive act the
// channel names, performed in order — and that rule is right and is a correction the reviewer made to its own
// first draft. It is a rule about the CONJUNCTIVE bucket. A destructive act cannot be a step: once it is
// performed there is nothing left to also do, and the operator has already paid the whole price. So it is
// driven here ALONE, and its correctness is never borrowed from a sequence that arrives without it.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. Both channels close with *"If the record cannot be
// put back, re-provision the mission — that discards what this mission has stored, so it is the way back only
// when there is no record left to restore."* `carryRecord` carries the record VERBATIM across the reopen, so
// the swapped-in store reproduces the exact state the fault was published for. On the member the appliance
// READ AND REJECTED the route runs, the corpus is genuinely replaced, and the surface refuses exactly as
// before — the operator paid everything for nothing. On the member it COULD NOT READ — which is the
// sentence's own precondition — the route does not even run: `carryRecord`'s first act is to read the record
// that cannot be read. ⭐ THE REMEDY IS CONDITIONED ON EXACTLY THE STATE THAT MAKES IT IMPOSSIBLE.
//
// WHAT IT MEASURES, AND WHY IT IS AN EFFECT AND NOT A PROXY. It builds THE SHIPPED BINARY, gives the box the
// corpus THIS MISSION HAS STORED through the separate ingestion program, seeds a real record through the
// product's own writer and asserts it attests, damages one cell on the quiescent file, cold-boots over it,
// reads the 503 an authenticated operator client receives and the lines the faulting box printed that a
// healthy box did not — and then DOES WHAT THOSE SENTENCES SAY, through the appliance's own HTTP route, and
// reads the surface again. Nothing here greps source. Nothing here asks a product function whether the record
// is well. Nothing here puts the cause back first (`CONTRACT.md` §3).
//
// BOTH HALVES, ALWAYS:
//   - the CONTROL that the box is not simply broken — an undamaged record serves 200;
//   - the CONTROL that each member reaches the state at all — the damaged box refuses;
//   - the CONTROL that the member axis carries BOTH KINDS — a record read and rejected, and one that could
//     not be read. Every constant this arc has been wrong about was wrong across exactly that line;
//   - the CONTROL that the differential channel is an instrument and not noise — healthy vs healthy must be
//     EMPTY, faulting vs healthy must be NON-EMPTY (`CONTRACT.md` §7.1);
//   - the CONTROL that the act was PERFORMED — the corpus the appliance serves is read before and after, so
//     "ran and did not arrive" and "did not run at all" are different verdicts and are reported as such.
package recordfaultdestructiveroute

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// The retraction window. Generous on purpose: the claim under test is that a route ENDS the state, not that
// it ends it within one round trip.
const drtRetractWindow = 5 * time.Second

type drtChannel struct {
	name string
	text string
}

// drtOutcome is what one member's box did when the destructive route was driven against it.
type drtOutcome struct {
	ingestCode   int
	ingestBody   string
	corpusMoved  bool
	surfaceCode  int
	surfaceBody  string
	channelNames []string
}

func TestGDRTb_ADestructiveRemedyMustArriveOnEveryMember(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// CONTROL 0 — THE MEMBER AXIS CARRIES BOTH KINDS. A set of members that are all records the appliance
	// READ is not the published set: 24REC-P11's third state is the member for which nothing was
	// established either way, and it is the one the destructive route is explicitly offered for.
	// -------------------------------------------------------------------------------------------------
	var readCount, unreadCount int
	for _, m := range drtMembers {
		if m.readable {
			readCount++
		} else {
			unreadCount++
		}
	}
	if readCount == 0 || unreadCount == 0 {
		t.Fatalf("G-DRT-b INCONCLUSIVE: the member axis must contain BOTH a record the appliance READ and\n"+
			"rejected and one it COULD NOT READ (got %d and %d). Every constant the 24REC arc has been wrong\n"+
			"about was wrong across exactly that line, and the second kind is the state this remedy is\n"+
			"conditioned on.", readCount, unreadCount)
	}

	// -------------------------------------------------------------------------------------------------
	// CONTROL 1 — THE INSTRUMENT BITES IN THE OTHER DIRECTION, and the DIFFERENTIAL CHANNEL is an
	// instrument rather than noise. Two healthy boxes: the first is the baseline every fault channel is
	// read against, the second proves the normalisation actually collapses what varies between two boots.
	// If it does not, every differential below carries junk and the vocabulary would be satisfied by a
	// line about a port — which is the measured shape of gates/record-fault-retraction §8.5.
	// -------------------------------------------------------------------------------------------------
	healthy1 := drtSeed(t, 3)
	drtStart(t, healthy1)
	if code, body := drtGet(t, healthy1, theSurface); code != 200 {
		t.Fatalf("G-DRT-b INCONCLUSIVE: an UNDAMAGED record must serve %s, got %d. The box refuses on its own,\n"+
			"so nothing below distinguishes a remedy that fails from an appliance that says the same thing\n"+
			"whatever the operator does.\nbody: %s", theSurface, code, body)
	}
	healthyLines := drtNormaliseLog(healthy1, drtLog(healthy1))
	drtStop(healthy1)

	healthy2 := drtSeed(t, 3)
	drtStart(t, healthy2)
	if code, body := drtGet(t, healthy2, theSurface); code != 200 {
		t.Fatalf("G-DRT-b INCONCLUSIVE: the second healthy box does not serve %s either (%d).\nbody: %s",
			theSurface, code, body)
	}
	healthy2Lines := drtNormaliseLog(healthy2, drtLog(healthy2))
	drtStop(healthy2)

	if extra := drtDifferential(healthy2Lines, healthyLines); len(extra) > 0 {
		t.Fatalf("G-DRT-b INCONCLUSIVE: two HEALTHY boots differ after normalisation, by %d line(s):\n\n%s\n\n"+
			"The differential channel (CONTRACT.md §7.1) is the set of lines a FAULTING box printed that a\n"+
			"healthy one did not. If two healthy boots already disagree, that set carries junk, and the act\n"+
			"vocabulary below would be satisfiable by a line about a port number — which is exactly the\n"+
			"measured hole this instrument exists to avoid (gates/record-fault-retraction §8.5: one unrelated\n"+
			"boot line carrying `restart` took a recorded mutant green).",
			len(extra), "  "+strings.Join(extra, "\n  "))
	}

	// -------------------------------------------------------------------------------------------------
	// THE PROPERTY (CONTRACT.md §1), asked of EVERY MEMBER and at EVERY CHANNEL THAT NAMES THE ROUTE.
	// -------------------------------------------------------------------------------------------------
	var failures []string
	for _, m := range drtMembers {
		m := m
		b := drtSeed(t, 3)
		drtDamage(t, b, m)

		// ATTRIBUTION (CONTRACT.md §4.1) — the detector's own sentence for THIS file, taken on the
		// quiescent copy before the box is booted over it, so the words it lends to both channels can be
		// charged to their author rather than to the reader that quotes them.
		detector := drtDetectorSentence(t, b)

		drtStart(t, b)

		if code, body := drtGet(t, b, theSurface); code != 503 {
			drtStop(b)
			t.Fatalf("G-DRT-b INCONCLUSIVE: the member %q did not reach %s as a refusal (got %d), so the route\n"+
				"below would be measured against a box that was never refusing. Whether it SHOULD refuse is\n"+
				"gates/record-fault-truth's property, not this one's.\nbody: %s", m.name, theSurface, code, body)
		}
		_, refusal := drtGet(t, b, theSurface)

		faultLines := drtDifferential(drtNormaliseLog(b, drtLog(b)), healthyLines)
		if len(faultLines) == 0 {
			drtStop(b)
			t.Fatalf("G-DRT-b INCONCLUSIVE: the member %q refuses %s and its log says NOTHING a healthy box does\n"+
				"not. There is no fault channel to read there, so this arm cannot grade what it names.\n"+
				"--- scd log ---\n%s", m.name, theSurface, drtLog(b))
		}

		// ⭐ EACH CHANNEL IS GRADED ON WHAT ITS OWN AUTHOR WROTE. One occurrence of the detector's sentence
		// is removed from each; when it is not found nothing is removed and the whole text is graded, which
		// is §4's safe direction and is LOGGED rather than assumed (CONTRACT.md §4.1).
		refusalOwn, refusalAttributed := drtWithoutDetector(refusal, detector)
		logOwn, logAttributed := drtWithoutDetector(strings.Join(faultLines, "\n"), drtNormaliseSentence(b, detector))
		t.Logf("G-DRT-b ATTRIBUTION (%s): the detector said %q — removed from the 503 body: %v, from the log\n"+
			"differential: %v. Where it was NOT removed the channel is graded WHOLE, which demands more, not\n"+
			"less (CONTRACT.md §4.1).", m.name, strings.TrimSpace(detector), refusalAttributed, logAttributed)

		channels := []drtChannel{
			{name: "the operator's own client (the " + theSurface + " 503 body)", text: refusalOwn},
			{name: "the operator's log (what this box said that a healthy one did not — docs/00 §5: there is no terminal)",
				text: logOwn},
		}

		var namedAt []string
		for _, ch := range channels {
			if acts := drtDestructiveActsNamedIn(ch.text); len(acts) > 0 {
				var ns []string
				for _, a := range acts {
					ns = append(ns, a.name)
				}
				namedAt = append(namedAt, ch.name+" → "+strings.Join(ns, ", "))
			}
			t.Logf("G-DRT-b CHANNEL [%s] %s\n%s", m.name, ch.name, strings.TrimSpace(ch.text))
		}

		if len(namedAt) == 0 {
			// ⭐ A PASS, NOT A FAILURE, AND DELIBERATELY (CONTRACT.md §4). "Names no act at all" is
			// gates/record-fault-retraction §4's failure and belongs to that unit. Grading it here would
			// make CEASING TO NAME — one of the two discharges 24REC-P14 offers — impossible, which is a
			// gate that dictates a sentence shape rather than a property.
			t.Logf("G-DRT-b MEASURED (%s): no channel names an act that costs the mission. This unit is SILENT\n"+
				"for this member — whether what remains is a route an operator with no terminal can actually\n"+
				"perform is gates/record-fault-retraction's clause and 24REC-P15's, not this arm's.", m.name)
			drtStop(b)
			continue
		}

		// THE ACT, ALONE. The cause is still in place: the route is offered for a box whose record cannot be
		// put back, and it claims to DISCARD what the mission has stored rather than to repair it.
		corpusBefore := drtCorpus(t, b)
		out := drtOutcome{channelNames: namedAt}
		out.ingestCode, out.ingestBody = drtReProvision(t, b, drtFixture(t, "replacement-corpus"))
		out.corpusMoved = drtCorpus(t, b) != corpusBefore
		out.surfaceCode, out.surfaceBody = drtPollFor(t, b, theSurface, 200, drtRetractWindow)

		t.Logf("G-DRT-b MEASURED (%s): the route answered %d, the served corpus moved=%v, %s then answers %d\n"+
			"(polled %s)", m.name, out.ingestCode, out.corpusMoved, theSurface, out.surfaceCode, drtRetractWindow)

		if out.surfaceCode != 200 {
			// ⚠️ THE CLAUSE IS COMPUTED FROM WHAT HAPPENED, NEVER ASSERTED OVER THE SET. "Did not run" and
			// "ran and did not arrive" are different news to an operator, and a constant that said either
			// one over both members would be the per-call-site constant H-b88-1 and 24REC-P12 are about —
			// committed by the arm grading the next instance of it.
			var what string
			switch {
			case out.corpusMoved:
				what = "IT RAN AND IT DID NOT ARRIVE. The route answered " + itoa(out.ingestCode) + ", " +
					theCorpusSurface + " now serves a DIFFERENT corpus — what this mission had stored is\n" +
					"    gone — and " + theSurface + " answers " + itoa(out.surfaceCode) + ", exactly as before.\n" +
					"    THE OPERATOR PAID THE WHOLE PRICE FOR NOTHING."
			default:
				// ⚠️ WHAT IS SAID HERE IS WHAT WAS MEASURED, AND NO MORE. This arm reads the SERVED corpus;
				// it does not read the staging volume, so it may NOT say "nothing was destroyed" — a route
				// that wrote a corpus and then failed to swap has cost something this instrument cannot
				// see. What it can say is that the operator gained nothing.
				what = "IT DID NOT ARRIVE, AND NOTHING THE OPERATOR CAN SEE MOVED. The route answered " +
					itoa(out.ingestCode) + ", " + theCorpusSurface + " serves the corpus it served before,\n" +
					"    and " + theSurface + " answers " + itoa(out.surfaceCode) + ". The appliance told the\n" +
					"    operator to destroy their mission and the act does not complete IN THE VERY STATE\n" +
					"    the sentence names as its precondition. (What it cost on the way is not measured\n" +
					"    here — this arm reads the SERVED corpus, not the staging volume.)"
			}
			failures = append(failures, "  MEMBER "+m.name+"\n"+
				"    named at: "+strings.Join(namedAt, "\n              ")+"\n"+
				"    "+what+"\n"+
				"    the route's own answer: "+strings.TrimSpace(out.ingestBody))
		}
		drtStop(b)
	}

	if len(failures) > 0 {
		t.Fatalf("G-DRT-b FAILED (24REC-P14): the appliance names a remedy that COSTS THE MISSION and that does\n"+
			"not end the state it is named for:\n\n%s\n\n"+
			"⭐⭐ A NON-DESTRUCTIVE ACT IS A STEP IN A SEQUENCE; A DESTRUCTIVE ACT IS A ROUTE OF ITS OWN. It\n"+
			"cannot be a step — once it is performed there is nothing left to also do — so its correctness is\n"+
			"never borrowed from the sequence gates/record-fault-retraction grades, and that unit excluded it\n"+
			"BEFORE building the sequence at all. That exclusion is what this row is: the one named act nobody\n"+
			"drove was the destructive one.\n\n"+
			"⭐ AND IT FAILS HARDEST UNDER ITS OWN PRECONDITION. The sentence offers it *if the record cannot be\n"+
			"put back* — and that is the member on which the reopen's first act is to read the record that\n"+
			"cannot be read. The remedy is conditioned on exactly the state that makes it impossible.\n\n"+
			"docs/00 §3: the system reports its own truth. docs/00 §5: there is no terminal, ever — this page\n"+
			"is the whole of what an operator has. A remedy that costs everything and returns nothing is not a\n"+
			"wording problem; it is the appliance being wrong about itself on the only channel it has, in the\n"+
			"one direction that cannot be undone.\n\n"+
			"TWO DISCHARGES, AND THIS EXAM PREFERS NEITHER (CONTRACT.md §2, §5.2): make the route arrive, or\n"+
			"cease to name it. ⚠️ If it is simply deleted, what an operator is left with is\n"+
			"gates/record-fault-retraction §1's second clause and 24REC-P15 — NOT this unit, which does not\n"+
			"certify sufficiency and must never be cited as though it did.\n\n"+
			"⚠️ WHAT THIS ARM DOES *NOT* ASK (CONTRACT.md §2): which surfaces a record fault costs, or for how\n"+
			"long. That is 24REC-Q1 and it is the OPERATOR's question.",
			strings.Join(failures, "\n\n"))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "nothing at all"
	}
	return fmt.Sprintf("%d", n)
}
