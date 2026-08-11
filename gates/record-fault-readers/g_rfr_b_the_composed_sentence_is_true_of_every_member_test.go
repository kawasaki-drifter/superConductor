//go:build gate

// Gate G-RFR-b — THE TEXT A READER COMPOSES IDENTICALLY FOR EVERY MEMBER OF THE PUBLISHED SET MAY NOT
// ASSERT A FINDING ABOUT THE TRAIL.
//
// OPEN-FINDINGS `24REC-P12`, the PROPERTY half. `CONTRACT.md` §1–§4.
//
// WHAT IT MEASURES, AND WHY IT IS AN EFFECT AND NOT A PROXY. It builds THE SHIPPED BINARY, seeds a real
// record through the product's own writer, verifies it healthy, damages the QUIESCENT store file with the
// box stopped, COLD BOOTS the daemon over it, and reads the body an authenticated operator client actually
// receives. Nothing here greps source; nothing here asks a product function what it thinks of the record
// afterwards.
//
// ⭐ HOW THE READER'S OWN CONSTANTS ARE ISOLATED WITHOUT PARSING PROSE. The response is
// `PREFIX + <the published fault> + SUFFIX`. PREFIX and SUFFIX are per-call-site CONSTANTS; the fault
// travels with its member. So drive the SAME surface twice, changing only which member of the published set
// is installed, and the constants are exactly the longest common prefix and longest common suffix of the two
// bodies. THE FINDING VOCABULARY IS THEN APPLIED ONLY TO THAT COMMON PART. This is not the *"does sentence A
// contradict sentence B"* grep `24SPILL-P43` forbids and `H-b89-3` correctly flinched from: it is a closed
// list of claims (`CONTRACT.md` §4) tested against text that has been MECHANICALLY PROVEN not to vary with
// the member it is describing.
//
// 🚨 AT AUTHORING THIS ARM IS RED, AND THAT IS THE FINDING. `recordBacked` opens
// *"the appliance's append-only record does not verify, so this surface is refused: "* — a completed check
// with a bad answer — and prints it verbatim for a record the appliance never managed to READ. The producer
// was corrected for exactly this (`24REC-P10` renamed the internal prefix `record verify:` → `record read:`;
// `services/knowledge/record_chain.go:911` condemns this sentence in this case by name; `H-b88-1` reworded
// both publishers at `cfe47287`). The PUBLISHER, one composition layer up, was not.
//
// BOTH HALVES, ALWAYS:
//   - the CONTROL that the box is not simply broken — an undamaged record serves 200;
//   - the CONTROL that each member really does reach the reader — both damaged records serve 503;
//   - the CONTROL that the vocabulary BITES — the VERDICT member's own DIFFERING text must match it, or a
//     list that catches nothing would be certifying nothing (`CONTRACT.md` §4).
package recordfaultreaders

import (
	"strings"
	"testing"
)

func TestGRFRb_TheComposedSentenceIsTrueOfEveryMember(t *testing.T) {
	for _, reader := range rfrReaders {
		reader := reader
		t.Run(reader.fn, func(t *testing.T) {
			// ---------------------------------------------------------------------------------------
			// CONTROL 1 — THE INSTRUMENT BITES IN THE OTHER DIRECTION. An undamaged record must SERVE.
			// Without this, "the refusal's wording is fine" is satisfiable by a box that refuses always,
			// and every cell below would be reading a constant that describes nothing.
			// ---------------------------------------------------------------------------------------
			healthyBase, healthyToken := rfrBox(t, rfrMember{name: "nothing was done to it"})
			for _, surface := range reader.surfaces {
				code, body := rfrGet(t, healthyBase, healthyToken, surface)
				if code != 200 {
					t.Fatalf("G-RFR-b INCONCLUSIVE: an UNDAMAGED record must serve %s, got %d.\n"+
						"The box refuses on its own, so nothing below distinguishes a described fault from a\n"+
						"box that says the same thing whatever happened.\nbody: %s", surface, code, body)
				}
			}

			// ---------------------------------------------------------------------------------------
			// THE MEMBERS. One box per member, one variable between them: what this package did to the
			// store (CONTRACT.md §3).
			// ---------------------------------------------------------------------------------------
			bodies := map[string]map[string]string{} // member name -> surface -> body
			var verdicts []rfrMember
			var third rfrMember
			for _, m := range rfrMembers {
				base, token := rfrBox(t, m)
				bodies[m.name] = map[string]string{}
				for _, surface := range reader.surfaces {
					code, body := rfrGet(t, base, token, surface)
					if code != 503 {
						t.Fatalf("G-RFR-b INCONCLUSIVE: member %q did not reach %s as a refusal (got %d).\n"+
							"This arm reads the sentence a REFUSAL carries; a member that does not refuse\n"+
							"exercises no sentence, and whether it SHOULD refuse is\n"+
							"gates/record-fault-truth's property, not this one's.\nbody: %s",
							m.name, surface, code, body)
					}
					bodies[m.name][surface] = body
				}
				if m.finding {
					verdicts = append(verdicts, m)
				} else {
					third = m
				}
			}
			if len(verdicts) == 0 || third.name == "" {
				t.Fatal("G-RFR-b INCONCLUSIVE: the member axis must contain BOTH a record the appliance read\n" +
					"and rejected AND one it could not read. With one kind alone there is no differential,\n" +
					"and the reader's constants cannot be told apart from the publisher's sentence.")
			}

			// CONTROL 3 — THE VOCABULARY MUST BITE. If none of CONTRACT.md §4's phrases appears in what the
			// appliance writes for ANY record it genuinely read and rejected, the list is mis-calibrated and
			// its silence over the constants below would be a pass for free. It is asked of the UNION across
			// the verdict members, never of one sentence, so the list is not calibrated to a single wording.
			vocabularyBit := false

			for _, surface := range reader.surfaces {
				b := bodies[third.name][surface]

				for _, verdict := range verdicts {
					a := bodies[verdict.name][surface]

					// The two members must produce DIFFERENT text, or the constants cannot be isolated at
					// all — and a fault sentence that does not vary with the member is
					// gates/record-fault-truth's property (G-RFT-a), regressed, not this arm's to report.
					if a == b {
						t.Fatalf("G-RFR-b INCONCLUSIVE: %s answered BYTE-IDENTICALLY for %q and for a record the\n"+
							"appliance could not read. The published fault does not vary with its member, so\n"+
							"this arm cannot separate the reader's constants from the publisher's sentence.\n"+
							"That is gates/record-fault-truth G-RFT-a's property and it must be repaired\n"+
							"there first.\nbody: %s", surface, verdict.name, a)
					}

					prefix, suffix, verdictOnly := rfrSplit(a, b)
					if len(rfrFindingHits(verdictOnly)) > 0 {
						vocabularyBit = true
					}

					// THE ISOLATION MUST HAVE ISOLATED SOMETHING. If the two bodies shared nothing, there
					// is no constant to grade and every check below passes over the empty string.
					if prefix == "" && suffix == "" {
						t.Fatalf("G-RFR-b INCONCLUSIVE: %s's answers for %q and for the unreadable record share\n"+
							"NO text at all, so this arm isolated no constant and graded nothing.\n"+
							"  verdict: %s\n  third state: %s", surface, verdict.name, a, b)
					}

					t.Logf("G-RFR-b %s %s\n  member: %s\n  CONSTANT PREFIX: %q\n  CONSTANT SUFFIX: %q\n"+
						"  varies with the member: %q", reader.fn, surface, verdict.name, prefix, suffix, verdictOnly)

					var bad []string
					for _, part := range []struct{ where, text string }{
						{"the constant PREFIX", prefix},
						{"the constant SUFFIX", suffix},
					} {
						if hits := rfrFindingHits(part.text); len(hits) > 0 {
							bad = append(bad, "  "+part.where+" asserts "+strings.Join(hits, ", ")+":\n    "+
								strings.TrimSpace(part.text))
						}
					}
					if len(bad) > 0 {
						t.Fatalf("G-RFR-b FAILED (24REC-P12): %s composes a FINDING about the trail into text\n"+
							"that is byte-identical for EVERY member of the published set — including %q, for\n"+
							"which the appliance did not get far enough to have a finding at all:\n\n%s\n\n"+
							"⭐ A PER-CALL-SITE CONSTANT SAYS WHAT THE APPLIANCE DID, NEVER WHAT IT FOUND. The\n"+
							"finding travels in the part that VARIES (%q here) — that part is the publisher's\n"+
							"and it is not this arm's subject. The constants above are asserted over the whole\n"+
							"set and must be true of all of it.\n\n"+
							"docs/00 §3: the system reports its own truth. docs/00 §5: this box has no terminal\n"+
							"and no second page — the operator's own client is where this sentence lands, and\n"+
							"the only act the appliance goes on to name is destructive.\n\n"+
							"⚠️ REWORDING THIS ONE SITE IS NOT THE FIX (CONTRACT.md §5.1). G-RFR-a is the arm\n"+
							"that says so: the property is quantified over the READERS of the state, and the\n"+
							"next one added inherits this by default.\n"+
							"⚠️ AND THE REMEDY CLAUSE IS NOT THIS ARM'S (CONTRACT.md §2): what a record fault\n"+
							"should COST is 24REC-Q1, the operator's open question. No remedy word is in the\n"+
							"vocabulary, so a fix that touches only the finding clause takes this green.",
							reader.fn, third.name, strings.Join(bad, "\n\n"), verdictOnly)
					}
				}
			}

			if !vocabularyBit {
				t.Fatalf("G-RFR-b INCONCLUSIVE: the finding vocabulary matched NOTHING in what the appliance\n"+
					"writes for ANY record it genuinely read and rejected, so its silence over the constants\n"+
					"above was a pass for free. Re-calibrate CONTRACT.md §4 against the text this appliance\n"+
					"actually produces.\nvocabulary: %v", rfrFindingWords)
			}
		})
	}
}
