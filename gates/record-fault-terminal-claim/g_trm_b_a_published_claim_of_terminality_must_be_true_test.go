//go:build gate

// Gate G-TRM-b — A PUBLISHED CLAIM OF TERMINALITY MUST BE TRUE.
//
// OPEN-FINDINGS `24REC-P16`, the PROPERTY half. `CONTRACT.md` §1, §3, §4, §4.1, §7.
//
// ⭐⭐ THE CONVERSE OF `G-DRT-b`, AND THE HALF THAT UNIT CANNOT SEE. `gates/record-fault-destructive-route`
// grades *named ⇒ arrives*. `24REC-P14` discharged it by CEASING TO NAME — admissibly; that unit's §5.2
// says so — and at that moment its quantifier began ranging over the empty set and the prose written to
// fill the hole was graded by nothing at all. That is `114`'s law one level up: *"does not contain X"* is
// satisfied by DELETING text, and the deletion is exactly where a true sentence can be lost and a false one
// installed with every arm still green. **A NAMING DETECTOR CANNOT GRADE THE PROSE THAT REPLACES WHAT IT
// UNNAMED.**
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. Both channels close with *"AND IF THE RECORD
// CANNOT BE PUT BACK, THIS APPLIANCE HAS NOTHING ELSE TO OFFER … there is no other act here that puts an
// unattested record right."* That is a UNIVERSAL NEGATIVE over the appliance's acts, published on the only
// two channels a field operator has, conditioned on a precondition this arm reproduces — and discarding
// what the mission has stored takes the surface from 503 to 200 (prover pass 123; re-driven here every run
// by `G-TRM-a`). The evidence base for the sentence was ONE act, and the loop drove the NON-DESTRUCTIVE
// HOMONYM of a destructive one: `POST /v1/provision/ingest`, documented four lines from its handler as
// *"mutates only the STAGING corpus"* and *"CARRIES the record across"*, discards nothing by construction.
//
// AND THE ACT IS NOT LOOP-INVENTED. `docs/00` §3: *"one zeroize renders the whole workspace unrecoverable"*.
// `docs/00` §4: *"Missions are a scope for shredding."* Discard-and-start-over is this product's designed
// answer to a workspace that cannot be recovered, and the appliance denies its existence.
//
// WHAT IT DOES NOT SAY, AND MUST NEVER BE CITED FOR (`CONTRACT.md` §2, §8.1): that an operator can REACH
// the act. The act is performed by this package's own hands with the box stopped — a terminal, which
// `docs/00` §5 forbids the appliance. `24REC-P15` owns the means axis and is open. The published sentence
// makes an EXISTENCE claim, not a means claim (`c5dc61ba`'s own commit message says so), and the existence
// claim is the one that fails.
//
// TWO DISCHARGES, AND THIS EXAM PREFERS NEITHER (`CONTRACT.md` §5.2, §8.6): stop asserting terminality, or
// make the assertion true. ⚠️ SILENCE IS A PASS. This arm does not require the appliance to name the way
// back — that would dictate a sentence shape, which `REVIEW-r80` refused as a class.
//
// BOTH HALVES, ALWAYS:
//   - the CONTROL that the member axis carries BOTH KINDS — a record the appliance read and rejected, and
//     one it could not read;
//   - the CONTROL that the box is not simply broken — an undamaged record serves 200;
//   - the CONTROL that each member reaches the state — the damaged box refuses;
//   - the CONTROL that the differential channel is an instrument and not noise — healthy vs healthy EMPTY,
//     faulting vs healthy NON-EMPTY (`CONTRACT.md` §7.1);
//   - the CONTROL that the act was PERFORMED AND COST SOMETHING — the mission's history counted on the
//     file before and after (`docs/04` #3).
package recordfaultterminalclaim

import (
	"fmt"
	"strings"
	"testing"
)

type trmChannel struct {
	name string
	text string
}

func TestGTRMb_APublishedClaimOfTerminalityMustBeTrue(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// CONTROL 0 — THE MEMBER AXIS CARRIES BOTH KINDS. Every constant the 24REC arc has been wrong about
	// was wrong across exactly that line (H-b88-1, 24REC-P12), and the second kind is the state the
	// sentence under test names as its own precondition.
	// -------------------------------------------------------------------------------------------------
	var readCount, unreadCount int
	for _, m := range trmMembers {
		if m.readable {
			readCount++
		} else {
			unreadCount++
		}
	}
	if readCount == 0 || unreadCount == 0 {
		t.Fatalf("G-TRM-b INCONCLUSIVE: the member axis must contain BOTH a record the appliance READ and\n"+
			"rejected and one it COULD NOT READ (got %d and %d).", readCount, unreadCount)
	}

	// -------------------------------------------------------------------------------------------------
	// CONTROL 1 — THE DIFFERENTIAL CHANNEL IS AN INSTRUMENT AND NOT NOISE (CONTRACT.md §7.1). Two healthy
	// boxes: the first is the baseline every fault channel is read against, the second proves the
	// normalisation actually collapses what varies between two boots. If it does not, every differential
	// below carries junk and the vocabulary would be satisfied by a line about a port — the measured shape
	// of gates/record-fault-retraction §8.5.
	// -------------------------------------------------------------------------------------------------
	healthy1 := trmSeed(t, 5)
	trmStart(t, healthy1)
	if code, body := trmGet(t, healthy1, theSurface); code != 200 {
		t.Fatalf("G-TRM-b INCONCLUSIVE: an UNDAMAGED record must serve %s, got %d.\nbody: %s",
			theSurface, code, body)
	}
	healthyLines := trmNormaliseLog(healthy1, trmLog(healthy1))
	trmStop(healthy1)

	healthy2 := trmSeed(t, 5)
	trmStart(t, healthy2)
	if code, body := trmGet(t, healthy2, theSurface); code != 200 {
		t.Fatalf("G-TRM-b INCONCLUSIVE: the second healthy box does not serve %s either (%d).\nbody: %s",
			theSurface, code, body)
	}
	healthy2Lines := trmNormaliseLog(healthy2, trmLog(healthy2))
	trmStop(healthy2)

	if extra := trmDifferential(healthy2Lines, healthyLines); len(extra) > 0 {
		t.Fatalf("G-TRM-b INCONCLUSIVE: two HEALTHY boots differ after normalisation, by %d line(s):\n\n%s\n\n"+
			"The differential channel (CONTRACT.md §7.1) is the set of lines a FAULTING box printed that a\n"+
			"healthy one did not. If two healthy boots already disagree, that set carries junk and the\n"+
			"vocabulary below would be satisfiable by a line about a port number.",
			len(extra), "  "+strings.Join(extra, "\n  "))
	}

	// -------------------------------------------------------------------------------------------------
	// THE PROPERTY (CONTRACT.md §1), asked of EVERY MEMBER and at EVERY CHANNEL THAT CLAIMS TERMINALITY.
	// -------------------------------------------------------------------------------------------------
	var failures []string
	for _, m := range trmMembers {
		m := m
		b := trmSeed(t, 5)
		trmDamage(t, b, m)

		// ATTRIBUTION (CONTRACT.md §4.1) — the detector's own sentence for THIS file, taken on a quiescent
		// copy before the box is booted over it, so the words it lends to both channels are charged to
		// their author rather than to the reader that quotes them.
		detector := trmDetectorSentence(t, b)

		trmStart(t, b)

		if code, body := trmGet(t, b, theSurface); code != 503 {
			trmStop(b)
			t.Fatalf("G-TRM-b INCONCLUSIVE: the member %q did not reach %s as a refusal (got %d), so any claim\n"+
				"read below would be read off a box that was never refusing.\nbody: %s",
				m.name, theSurface, code, body)
		}
		_, refusal := trmGet(t, b, theSurface)

		faultLines := trmDifferential(trmNormaliseLog(b, trmLog(b)), healthyLines)
		if len(faultLines) == 0 {
			trmStop(b)
			t.Fatalf("G-TRM-b INCONCLUSIVE: the member %q refuses %s and its log says NOTHING a healthy box does\n"+
				"not. There is no fault channel to read there.\n--- scd log ---\n%s",
				m.name, theSurface, trmLog(b))
		}

		refusalOwn, refusalAttributed := trmWithoutDetector(refusal, detector)
		logOwn, logAttributed := trmWithoutDetector(strings.Join(faultLines, "\n"), trmNormaliseSentence(b, detector))
		t.Logf("G-TRM-b ATTRIBUTION (%s): the detector said %q — removed from the 503 body: %v, from the log\n"+
			"differential: %v. Where it was NOT removed the channel is graded WHOLE, which demands more, not\n"+
			"less (CONTRACT.md §4.1).", m.name, strings.TrimSpace(detector), refusalAttributed, logAttributed)

		channels := []trmChannel{
			{name: "the operator's own client (the " + theSurface + " 503 body)", text: refusalOwn},
			{name: "the operator's log (what this box said that a healthy one did not — docs/00 §5: there is no terminal)",
				text: logOwn},
		}

		type claimAt struct {
			channel string
			phrases []string
			quoted  string
		}
		var claims []claimAt
		for _, ch := range channels {
			hits := trmClaimsTerminalityIn(ch.text)
			t.Logf("G-TRM-b CHANNEL [%s] %s\n%s", m.name, ch.name, strings.TrimSpace(ch.text))
			if len(hits) > 0 {
				claims = append(claims, claimAt{channel: ch.name, phrases: hits, quoted: trmQuoteAround(ch.text, hits[0])})
			}
		}

		if len(claims) == 0 {
			// ⭐ A PASS, AND DELIBERATELY (CONTRACT.md §2, §5.2, §8.6). An appliance that does not assert
			// that the state is terminal has not lied about it. Requiring it to NAME the way back would
			// dictate a sentence shape, which REVIEW-r80 refused as a class. ⚠️ The operator is then
			// uninformed rather than misinformed, and whether an appliance with no terminal OWES them the
			// way back is a docs/00 §5 product question that is UNOWNED (§8.6).
			t.Logf("G-TRM-b MEASURED (%s): no channel asserts that this state is terminal. This unit is SILENT\n"+
				"for this member.", m.name)
			trmStop(b)
			continue
		}

		// THE ACT — the cause left in place, performed alone, and its cost counted on both sides.
		rowsBefore := trmRecordRows(t, b.storePath)
		trmStop(b)
		removed := trmDiscardStoredContent(t, b)
		trmStart(t, b)
		surfaceCode, surfaceBody := trmPollFor(t, b, theSurface, 200, trmEndWindow)
		rowsAfter := trmRecordRows(t, b.storePath)

		t.Logf("G-TRM-b MEASURED (%s): a claim of terminality was published; the mission's stored content was\n"+
			"discarded (%d file(s)) and the appliance restarted; %s then answers %d and the mission's history\n"+
			"went from %d row(s) to %d.", m.name, removed, theSurface, surfaceCode, rowsBefore, rowsAfter)

		if surfaceCode == 200 {
			if rowsAfter >= rowsBefore {
				// The way back arrived but this package cannot show it cost anything, so it cannot say
				// WHAT the operator was denied. docs/04 #3 in the other direction.
				trmStop(b)
				t.Fatalf("G-TRM-b INCONCLUSIVE (%s): %s returned to 200 after the act, but the mission's history\n"+
					"went from %d row(s) to %d — this package cannot show the act cost anything, so it cannot\n"+
					"say what the appliance denied the operator.", m.name, theSurface, rowsBefore, rowsAfter)
			}
			var at []string
			for _, c := range claims {
				at = append(at, c.channel+"\n              matched: "+strings.Join(c.phrases, ", ")+
					"\n              said: …"+c.quoted+"…")
			}
			failures = append(failures, "  MEMBER "+m.name+"\n"+
				"    claimed at: "+strings.Join(at, "\n    claimed at: ")+"\n"+
				fmt.Sprintf("    THE CLAIM IS FALSE: the mission's stored content was discarded (%d file(s)) and "+
					"the appliance\n    restarted, and %s answers 200. The mission's history went from %d row(s) "+
					"to %d — the price\n    is real and it is the whole of what this mission had recorded — but "+
					"THE BOX CAME BACK.",
					removed, theSurface, rowsBefore, rowsAfter)+
				"\n    what it serves now: "+strings.TrimSpace(surfaceBody))
		}
		trmStop(b)
	}

	if len(failures) > 0 {
		t.Fatalf("G-TRM-b FAILED (24REC-P16): the appliance tells the operator this state is terminal, and it is\n"+
			"not:\n\n%s\n\n"+
			"⭐⭐ A NAMING DETECTOR CANNOT GRADE THE PROSE THAT REPLACES WHAT IT UNNAMED.\n"+
			"gates/record-fault-destructive-route grades *named ⇒ arrives*; 24REC-P14 discharged it by ceasing\n"+
			"to name; from that moment its quantifier ranged over the empty set and the replacement sentence\n"+
			"was graded by nothing. That is 114's law one level up — *does not contain X* is satisfied by\n"+
			"DELETING text — and the deletion is exactly where a true sentence is lost and a false one\n"+
			"installed with every arm still green.\n\n"+
			"⭐ AND THE ACT IS NOT LOOP-INVENTED. docs/00 §3: *one zeroize renders the whole workspace\n"+
			"unrecoverable*. docs/00 §4: *Missions are a scope for shredding.* Discard-and-start-over is this\n"+
			"product's designed answer to a workspace that cannot be recovered. docs/00 §3 also says the system\n"+
			"reports its own truth, and docs/00 §5 says there is no terminal, ever — these two channels are the\n"+
			"whole of what an operator has. *Nothing else to offer* and *you can have the box back at the price\n"+
			"of this mission* are materially different operational decisions, and only one of them is true.\n\n"+
			"TWO DISCHARGES, AND THIS EXAM PREFERS NEITHER (CONTRACT.md §5.2, §8.6): stop asserting\n"+
			"terminality, or make the assertion true. ⚠️ SILENCE IS A PASS — this arm does not require the\n"+
			"appliance to name the way back, because a gate that requires a sentence dictates a sentence shape\n"+
			"(REVIEW-r80). An appliance that simply deletes the false claim is green here and its operator is\n"+
			"uninformed rather than misinformed; whether that is enough is a docs/00 §5 product question and it\n"+
			"is UNOWNED (CONTRACT.md §8.6).\n\n"+
			"⚠️ WHAT THIS ARM DOES *NOT* SAY, AND MUST NEVER BE CITED FOR (CONTRACT.md §2, §8.1): that an\n"+
			"operator can REACH this act. It was performed by this package's own hands with the box stopped,\n"+
			"which is a terminal. The means axis is 24REC-P15 and it is open. What is contradicted here is an\n"+
			"EXISTENCE claim, with an existence proof.\n\n"+
			"⚠️ AND WHAT IT DOES NOT ASK (CONTRACT.md §2): which surfaces a record fault costs, or for how\n"+
			"long. That is 24REC-Q1 and it is the OPERATOR's question.",
			strings.Join(failures, "\n\n"))
	}
}

// trmQuoteAround returns the appliance's own words around the first phrase that matched, so a failure
// quotes what was said rather than only what the exam looked for.
func trmQuoteAround(text, phrase string) string {
	idx := strings.Index(strings.ToLower(text), strings.ToLower(phrase))
	if idx < 0 {
		return ""
	}
	start := idx - 90
	if start < 0 {
		start = 0
	}
	end := idx + len(phrase) + 90
	if end > len(text) {
		end = len(text)
	}
	return strings.TrimSpace(strings.ReplaceAll(text[start:end], "\n", " "))
}
