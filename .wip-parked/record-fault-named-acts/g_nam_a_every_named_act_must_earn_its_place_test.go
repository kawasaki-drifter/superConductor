//go:build gate

// Gate G-NAM-a — EVERY ACT THE APPLIANCE NAMES MUST EARN ITS PLACE IN THE INSTRUCTION, AT EVERY MEMBER OF
// THE STATE IT PUBLISHED, ON EVERY CHANNEL WHERE IT NAMES ONE.
//
// OPEN-FINDINGS `24REC-P14`, the PROPERTY half. `CONTRACT.md` §1, §3, §4, §7.
//
// THE RULE, AND WHY IT IS THIS RULE. An act earns its place if it RETRACTS THE STATE ON ITS OWN, or if THE
// REST OF THE INSTRUCTION DOES NOT RETRACT THE STATE WITHOUT IT. Both legs are EXECUTED against a real daemon
// over a real store; nothing here greps source and nothing here asks a product function for a second opinion.
//
//   - the first leg is what makes the arm catch an act named as a self-sufficient way back that is not one;
//   - the second leg is what stops it redding an HONEST fix. *"restore the record, and then RESTART"* names
//     an act that does nothing alone, and an operator who follows the sentence is served — a per-act
//     "everything named must work alone" rule would refuse that, which is `REVIEW-r80`'s
//     gate-that-agrees-with-a-fix in the form that also refuses the good ones.
//
// ⭐ AND THE GENERALISATION WAS DRAFTED AND REFUSED (`CONTRACT.md` §5.3). *"`a` is pivotal for SOME subset"*
// looks like the right rule and it GREENS THE FINDING: `[restore the record, then re-provision the mission]`
// does retract — the restore removes the cause and the ingest's swap seam re-runs the attestation — so the
// destructive act would be credited through a route that BEGINS with the act `24REC-P15` measured to have no
// means at all. Hence the narrow rule, and hence `CONTRACT.md` §7's exclusion of destructive acts from every
// `WITHOUT` sequence.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. `re-provision the mission` is named at both
// channels and at both members. Driven ALONE, in exactly the state its own sentence names it for, it retracts
// nothing: on a record that cannot be read the appliance's own door refuses it, and on a record that reads and
// disagrees the door answers 200, the swap commits, the mission's corpus is REPLACED — and the surface goes on
// refusing, because `carryRecord` carries the record VERBATIM. And it is not necessary either: the rest of the
// instruction works without it.
//
// ⚠️ WHAT A GREEN HERE IS NOT (`CONTRACT.md` §2, §8.6). This arm performs `restore the record` by writing back
// a cell it measured before it did the damage. No operator has that number, and the state the product
// publishes is the one in which that cell cannot be read. THIS UNIT INHERITS `24REC-P15` AND DOES NOT REPAIR
// IT. A green means the instruction is honest about what each named act DOES — never that an operator can
// carry it out.
package recordfaultnamedacts

import (
	"strconv"
	"strings"
	"testing"
)

func TestGNAMa_EveryActTheApplianceNamesMustEarnItsPlace(t *testing.T) {
	// -------------------------------------------------------------------------------------------------
	// CONTROL 0 — THIS EXAM CAN DRIVE EVERY ACT IT IS ABOUT TO JUDGE. One ingest on an UNDAMAGED box must
	// answer 200. Without it, an absent embedder reads as "the appliance's own door refused the remedy",
	// which is a true sentence about a different world. CONTRACT.md §6.
	// -------------------------------------------------------------------------------------------------
	namIngestControl(t)

	memo := map[string]namOutcome{}
	spoken := map[string]string{} // member -> the detector's own sentence, for CONTROL 1
	var failures []string

	for _, m := range namMembers {
		refusal, channels := namSpeak(t, m)
		spoken[m.name] = refusal
		for _, ch := range channels {
			t.Logf("G-NAM-a CHANNEL [%s] %s\n%s", m.name, ch.name, strings.TrimSpace(ch.text))
		}

		for _, ch := range channels {
			named := namActsNamedIn(ch.text)
			// A channel that names NOTHING is gates/record-fault-named-acts `G-NAM-b`'s failure, not this
			// arm's: here it would only make the universal below vacuous, and CONTRACT.md §4 puts the
			// anti-vacuity cell in the other arm on purpose so neither arm can be passed by the move that
			// passes the other.
			if len(named) == 0 {
				continue
			}

			for _, act := range named {
				// LEG 1 — SUFFICIENT? The act, alone, from the published state.
				alone := namMeasure(t, memo, m, "ALONE — only "+act.name, []namAct{act})
				if alone.code == 200 {
					continue
				}

				// LEG 2 — NECESSARY? Every OTHER act this channel names that does not destroy the mission,
				// in table order. A destructive act is never placed here (CONTRACT.md §7, §5.3).
				var others []namAct
				for _, o := range named {
					if o.name != act.name && !o.destructive {
						others = append(others, o)
					}
				}
				without := namMeasure(t, memo, m, "WITHOUT "+act.name, others)
				if without.code != 200 {
					continue
				}

				what := "It retracts nothing on its own"
				if act.destructive {
					what = "It DISCARDS WHAT THE MISSION HAS STORED and retracts nothing on its own"
				}
				failures = append(failures, "  ["+m.name+"] "+ch.name+"\n"+
					"    NAMES "+act.name+", WHICH EARNS NOTHING.\n"+
					"    "+what+" — performed alone from the published state, "+theSurface+" answers "+
					itoa(alone.code)+":\n"+
					"      "+strings.Join(alone.notes, "\n      ")+"\n"+
					"    And the instruction does not need it: ["+namNames(others)+"] alone brings "+
					theSurface+" back to "+itoa(without.code)+".\n"+
					"    So the appliance prints an act that changes nothing whichever way an operator reads it.")
			}
		}
	}

	// -------------------------------------------------------------------------------------------------
	// CONTROL 1 — THE MEMBER AXIS IS TWO STATES AND NOT ONE STATE TWICE. The 503 body embeds the detector's
	// own sentence, so two members that produce identical bodies are one member measured twice and every
	// "at both members" above would be one measurement wearing two names. CONTRACT.md §8.1.
	// -------------------------------------------------------------------------------------------------
	if len(namMembers) >= 2 {
		a, b := spoken[namMembers[0].name], spoken[namMembers[1].name]
		if a == b {
			t.Fatalf("G-NAM-a INCONCLUSIVE: the two members produce the SAME refusal body, so this arm has\n"+
				"measured one state twice and its quantifier over members is decoration:\n%s", a)
		}
	}

	if len(failures) > 0 {
		t.Fatalf("G-NAM-a FAILED (24REC-P14): the appliance names acts that earn nothing:\n\n%s\n\n"+
			"⭐⭐ THE NEIGHBOUR'S §1 IS A CONJUNCTION AND ITS ARMS GRADE ONE CONJUNCT.\n"+
			"gates/record-fault-retraction §1 requires that EVERY named act retract AND that at least one\n"+
			"named act retract without destroying the mission. G-RTR-b grades the second. The first is graded\n"+
			"by nothing, and that unit's own §8.1 says so about the act it excludes — \"does not credit it\n"+
			"either way\" — on the DESTRUCTIVE one. That exclusion is what this arm exists to close.\n\n"+
			"⭐ AND `undrivable` IS A FACT ABOUT AN INSTRUMENT. It was recorded in a column beside the act and\n"+
			"then read as a fact about the act. There is no such column in this unit: an act this exam cannot\n"+
			"perform is a fatal INCONCLUSIVE naming the exam (harness_test.go, namPerform's default branch),\n"+
			"and the environment that would make one undrivable is converted into a RED by CONTROL 0 rather\n"+
			"than into a skip.\n\n"+
			"docs/00 §3: the system reports its own truth. docs/00 §5: there is no terminal, so the sentence\n"+
			"above is the whole of what an operator has. An act printed on it is an act they will attempt.\n\n"+
			"TWO DISCHARGES, AND THIS ARM PICKS NEITHER (24REC-P14's row states both): make the act retract,\n"+
			"or stop naming it. ⚠️ IF YOU STOP NAMING IT, `G-NAM-b` STILL REQUIRES WHAT REMAINS TO WORK AT\n"+
			"EVERY MEMBER — this arm must not be discharged by deleting the instruction (CONTRACT.md §5.1).\n\n"+
			"⚠️ WHAT THIS ARM DOES *NOT* ASK (CONTRACT.md §2): which surfaces the fault costs or for how long\n"+
			"(24REC-Q1, the operator's), and whether an operator can perform `restore the record` at all\n"+
			"(24REC-P15 — and this arm performs it with a number no operator has, which is that row verbatim).",
			strings.Join(failures, "\n\n"))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "nothing at all"
	}
	return strconv.Itoa(n)
}
