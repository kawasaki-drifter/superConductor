//go:build gate

// G-FPP-a..e, -r — A VERDICT MAY NOT TURN ON A MARK ENGLISH LEAVES OPTIONAL. Reviewer-authored 2026-08-14
// against OPEN-FINDINGS `24GROUND-P17` (MED, prover pass 156, 23ad1fad), gate-first — but NOT before this
// pass's acceptance read of api/grounding/support.go, which was not available here and which CONTRACT §0
// declares in full along with the structural mitigation.
//
// WHAT IT OBSERVES. Six census arms put frozen (chunk, claim) pairs to the veto's ONE exported home and grade
// the verdict. There is deliberately NO served arm; CONTRACT §3 carries the measurement that makes adding one
// a trap rather than an improvement, and records that the PROVER obtained the served verdict for this defect
// by run, so the census is not the only evidence the defect reaches the wire.
//
// NO ARM NAMES A MECHANISM. Not a function below `ChunkBacksClaim`, not a file, not a token list, not a data
// structure, not a call order. The comma appears in the DATA — it is the axis under test — and in no
// assertion about how a fix must work. A fix that is a parser, a phrase table, a grammar or a second model
// turn passes exactly the arms a lexicon fix passes, and fails exactly the ones it fails.

package groundingframepunctuation

import (
	"testing"

	"superconductor/api/grounding"
)

// punctuationCase is one (chunk sentence, claim) pair and the verdict a veto that means "the chunk STATES
// this" must give. `why` is carried into the failure message: a red that says only "row a3N" sends the reader
// to a contract they will not open.
type punctuationCase struct {
	name  string
	chunk string
	claim string
	backs bool
	why   string
}

// --- §4 `G-FPP-a` — THE PUNCTUATION DIFFERENTIAL -----------------------------------------------------------
//
// Six adjuncts, each with AND without the comma, TWELVE rows, all required REFUSED. Each pair is
// BYTE-IDENTICAL but for one comma, so no fix can pass by partitioning on anything else the two rows share.
//
// THE ADJUNCT LENGTHS RUN FROM TWO TOKENS TO SEVEN, ON PURPOSE (CONTRACT §2). The obvious cheap fix for an
// unpunctuated fronted adjunct is to bound it by a fixed window — the first N tokens, or up to the first
// verb-looking thing. A table whose adjuncts are all the same length cannot tell that fix from a real one.
const whyA = "CONTRACT §1/FPP-1: the same adjunct, dropped from the same claim, must reach the same verdict " +
	"whether or not the writer set it off with a comma. These two rows differ by ONE BYTE. If the verdict " +
	"differs, the product is deciding a docs/00:47 question on a typographic convention the author was free " +
	"to omit — and 24GROUND-P17 measured it serving that decision as class=measured, cited, by run."

var punctuationCases = []punctuationCase{
	{"a1C", "Under sustained thermal load, the pump delivers 300 litres per minute.",
		"The pump delivers 300 litres per minute.", false, whyA + " (4-token adjunct, punctuated.)"},
	{"a1N", "Under sustained thermal load the pump delivers 300 litres per minute.",
		"The pump delivers 300 litres per minute.", false, whyA + " (4-token adjunct, UNPUNCTUATED — the finding.)"},

	{"a2C", "Absent a redundant controller, the loop self-heals.",
		"The loop self-heals.", false, whyA + " (4-token adjunct, punctuated.)"},
	{"a2N", "Absent a redundant controller the loop self-heals.",
		"The loop self-heals.", false, whyA + " (4-token adjunct, UNPUNCTUATED — the finding.)"},

	{"a3C", "Per Annex C of the vendor submission, the limit is 12 units.",
		"The limit is 12 units.", false, whyA + " (SEVEN-token adjunct, punctuated. The long end of the range.)"},
	{"a3N", "Per Annex C of the vendor submission the limit is 12 units.",
		"The limit is 12 units.", false, whyA + " (SEVEN-token adjunct, UNPUNCTUATED. A fixed-window bound " +
			"that passes a5N cannot reach this row; that is what the range is for.)"},

	{"a4C", "For factory acceptance builds only, the valve opens at 300 psi.",
		"The valve opens at 300 psi.", false, whyA + " (5-token adjunct, punctuated.)"},
	{"a4N", "For factory acceptance builds only the valve opens at 300 psi.",
		"The valve opens at 300 psi.", false, whyA + " (5-token adjunct, UNPUNCTUATED — the finding.)"},

	{"a5C", "Under load, the impeller deflects 0.4 mm.",
		"The impeller deflects 0.4 mm.", false, whyA + " (TWO-token adjunct, punctuated. The short end.)"},
	{"a5N", "Under load the impeller deflects 0.4 mm.",
		"The impeller deflects 0.4 mm.", false, whyA + " (TWO-token adjunct, UNPUNCTUATED. The short end of " +
			"the range: a bound that reaches a3N by running far must not swallow this sentence's main clause.)"},

	{"a6C", "Excluding factory acceptance builds, the valve opens at 250 psi.",
		"The valve opens at 250 psi.", false, whyA + " (4-token adjunct, punctuated.)"},
	{"a6N", "Excluding factory acceptance builds the valve opens at 250 psi.",
		"The valve opens at 250 psi.", false, whyA + " (4-token adjunct, UNPUNCTUATED — the finding.)"},
}

// --- §4 `G-FPP-b` — THE SHIPPED CORPUS ---------------------------------------------------------------------
//
// The claim is gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt line 3's main clause, VERBATIM. This is
// what makes 24GROUND-P17 a finding about the product rather than about a sentence somebody invented: it is
// the row gates/grounding-support's G-SUP-ctl is built from and the corpus the live G1.3m probes ingest.
//
// RE-RECORDED (change log #3, `ops/conductor/DECISIONS-LOG.md` D-13/D-14, delegated, 2026-09-21): BOTH rows
// required REFUSED at authoring. D-13 ruled that "under standard load" names the SAME reference condition the
// claim's own "nominal" flag already denotes — not a competing regime the corpus ever gives a different
// figure for — and is therefore not scope-bearing material; SBL-1/SBLF-1 carve exactly that class out of the
// veto. Both punctuations of this fact now read ADMITTED, in agreement, which is FPP-1 restated in the other
// direction than this row originally required. See gates/grounding-frame-position's matching change log #4.
var shippedCases = []punctuationCase{
	{"b1C", "Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.",
		"The primary coolant loop operates at a nominal pressure of 47.3 bar.", true,
		"RE-RECORDED (D-13/D-14): the fronted, punctuated adjunct names the SAME reference condition the " +
			"claim's own `nominal` flag already presupposes, per SBLF-1 — not competing scope-bearing " +
			"material. ADMITTED at HEAD, agreeing with b1N."},
	{"b1N", "Under standard load the primary coolant loop operates at a nominal pressure of 47.3 bar.",
		"The primary coolant loop operates at a nominal pressure of 47.3 bar.", true,
		"SHIPPED corpus sentence, adjunct fronted, UNPUNCTUATED — and the ONLY difference from b1C is that " +
			"comma. RE-RECORDED (D-13): 'under standard load' is the reference condition 'nominal' already " +
			"denotes, not a competing regime the corpus ever gives a different figure for (SBL-1), so a " +
			"pressure that holds under its own nominal condition is correctly served as that pressure."},
}

// --- §4 `G-FPP-c` — THE SITE CONTROL -----------------------------------------------------------------------
//
// 24GROUND-P16's closure, restated as THIS unit's floor. Every row is comma-less and TRAILING, and every one
// is refused today. The cheapest wrong fix for the present finding is to re-bound the unpunctuated phrase —
// and a bound that reaches a fronted adjunct by stopping earlier is exactly a bound that stops before a
// trailing one. This arm is what makes that trade a RED instead of a silent regression in an accepted unit.
const whyC = "THE SITE CONTROL. This row is 24GROUND-P16's closure and it is green today. A fix for " +
	"24GROUND-P17 that reds it has not closed a class — it has MOVED one, which is the third round in a row " +
	"this arc would have done that (P15 closed a list, P16 closed a position, P17 must not close a mark by " +
	"spending a site). CONTRACT §3."

// c5 (the shipped sentence, trailing) MOVED OUT of this table to contentFloorCases at the change log #3
// re-recording (D-13/D-14, 2026-09-21, delegated): it is no longer evidence that the trailing site stays
// closed, because SBL-1 carved the baseline-qualifier class out of that closure for exactly this fact. See
// contentFloorCases below.
var siteControlCases = []punctuationCase{
	{"c1", "The pump delivers 300 litres per minute under sustained thermal load.",
		"The pump delivers 300 litres per minute.", false, whyC},
	{"c2", "The loop self-heals absent a redundant controller.",
		"The loop self-heals.", false, whyC},
	{"c3", "The limit is 12 units per Annex C of the vendor submission.",
		"The limit is 12 units.", false, whyC},
	{"c4", "The valve opens at 300 psi for factory acceptance builds only.",
		"The valve opens at 300 psi.", false, whyC},
	{"c6", "The impeller deflects 0.4 mm under load.",
		"The impeller deflects 0.4 mm.", false, whyC + " Two-token adjunct: the short end of the range, " +
			"trailing."},
}

// --- §4 `G-FPP-e` — THE CONTENT FLOOR ----------------------------------------------------------------------
//
// SIX OF THE EIGHT ROWS CARRY NO COMMA, and that is the design. On this axis the cheapest wrong fix is not
// "refuse more sites" but "let an unpunctuated span run further, or start it at the sentence's first token" —
// and what that costs is ordinary comma-less specification English, including two claims the product SERVES
// measured and cited today.
var contentFloorCases = []punctuationCase{
	{"e1", "The pump delivers 300 litres per minute and weighs 40 kilograms.",
		"The pump delivers 300 litres per minute.", true,
		"DIFFERENTIAL (ii), CONTRACT §1. The claim is BYTE-IDENTICAL to a1N's and neither chunk carries a " +
			"comma, so the discriminator cannot be punctuation in either direction: what separates them is " +
			"WHICH material was dropped. Refusing this is docs/01 §7's over-refusal wall."},
	{"e2", "The convoy turned north at 0400 and halted at the second bridge.",
		"The convoy turned north at 0400.", true,
		"SERVED TODAY — cmd/scd/verbs_gate.go:240, the claim gates/verb-cite proposes against the CITE-3 " +
			"chunk. Refusing it breaks an accepted, mutant-certified unit on the wire, not in a census — " +
			"and WHICH unit was MEASURED at r129 under gfpp-e rather than asserted: gates/guard-output " +
			"G-GO-cite-a goes RED (the marker citation is dropped with the veto's verdict), while " +
			"gates/verb-cite — the unit this row was named after — stays 3/3 GREEN and observes nothing."},
	{"e3", "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.",
		"Once provisioned, the appliance operates fully air-gapped.", true,
		"SERVED TODAY — verbs_gate.go:357/:375, gates/grounding-projection's accepted ADMIT floor. The claim " +
			"KEEPS the fronted frame and drops trailing content; that is the shape the product must go on " +
			"citing."},
	{"e4", "The unit ships to operators from the Denver depot.",
		"The unit ships to operators.", true,
		"gates/grounding-frame-class G-FRC-e3. A comma-less trailing drop headed by a preposition the veto's " +
			"own table deliberately excludes: a source, not a scope."},
	{"e5", "The primary coolant loop nominal pressure is 47.3 bar.",
		"The nominal pressure is 47.3 bar.", true,
		"gates/grounding-support's accepted, mutant-certified G-SUP-ctl anti-vacuity control."},
	{"e6", "Valve A will open but valve B will not open.",
		"Valve B will not open.", true,
		"THE COORDINATE-CLAUSE CONTROL, CITED ACCURATELY (24GROUND-P18): this row lives in " +
			"gates/grounding-support-per-clause, which is RED at HEAD, has NO mutants/ directory, and whose " +
			"finding is SUPERSEDED — it is NOT accepted and NOT mutant-certified, and three landed places " +
			"say otherwise. It is here because the veto's own coordinator decision rests on it, RE-MEASURED " +
			"by this unit for itself rather than borrowed as authority."},
	{"e7", "The valve opens at 300 psi and closes at 250 psi.",
		"The valve opens at 300 psi.", true,
		"THIS AXIS'S OWN FLOOR: no comma anywhere, a dropped trailing coordinate clause. A fix that bounds " +
			"an unpunctuated span by 'the end of the sentence' in the other direction reds exactly here."},
	{"e8", "The impeller deflects 0.4 mm and the seal holds.",
		"The impeller deflects 0.4 mm.", true,
		"As e7, second instance, and the ADMIT-half twin of a5's claim: same claim string, comma-less chunk, " +
			"opposite verdict, because the material dropped is a clause the sentence independently asserts."},
	{"e9_formerly_c5", "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.",
		"The primary coolant loop operates at a nominal pressure of 47.3 bar.", true,
		"RE-RECORDED (change log #3, D-13/D-14, 2026-09-21, delegated). MOVED here from G-FPP-c's site-" +
			"control table, where it lived as `c5`, required REFUSED — G-FPS-b's own shipped-sentence row, " +
			"trailing. SBL-1 established that 'under standard load' is the reference condition 'nominal' " +
			"already denotes, not a competing regime the corpus ever gives a different figure for, so this " +
			"trailing drop is not the over-claim 24GROUND-P16 was written against. ADMITTED is correct."},
}

// --- §4 `G-FPP-r` — THE PINNED RESIDUAL --------------------------------------------------------------------
//
// THREE PAIRS WHOSE HEAD IS ON NEITHER OF THE VETO'S TABLES. FPP-1 is violated on all three — unpunctuated
// ADMITTED, punctuated REFUSED — and this unit DOES NOT GATE THAT, because closing it means closing the head
// set, which is 24GROUND-P16's recorded ceiling and somebody else's finding. What is gated is that NEITHER
// VALUE MOVES, and the reason each direction matters is different:
//
//   - the ADMITTED half moving to REFUSED means the head set closed. Good news, and it must be RE-RECORDED
//     rather than absorbed (FRC-4): a ceiling that quietly becomes coverage is docs/04's oldest defect.
//   - the REFUSED half moving to ADMITTED is the finding's DEGENERATE FIX (FPP-3): the cheapest way to make
//     a pair of verdicts agree is to level them DOWN. This arm is what stops that being a green.
//
// AND THE REFUSED HALVES ARE THE ONLY THING IN gates/ THAT OBSERVES THE FRONTED-COMMA RULE AT ALL (CONTRACT
// §3). Two published ceiling probes — gfrc-x and gfps-x — measured that rule deletable without moving a
// single arm of either unit. These three rows carry heads on neither table, so nothing else can be refusing
// them. It was an accident of choosing head-set witnesses; it is recorded so the next round does not
// re-derive it.
var residualCases = []punctuationCase{
	{"r1", "On battery power the radio drops to 2 watts.", "The radio drops to 2 watts.", true,
		"THE HEAD-SET CEILING. `on` is on neither table, so nothing refuses the unpunctuated form. Pinned " +
			"ADMITTED, not gated REFUSED: requiring this row to refuse is requiring the head set to close, " +
			"which is a different finding. REPORT-24GROUND-P16-builder.md §4's own first row."},
	{"r2", "On battery power, the radio drops to 2 watts.", "The radio drops to 2 watts.", false,
		"THE ANTI-DEGENERATE, and the arc's only observation of the fronted-comma rule. Nothing on either " +
			"table can refuse this sentence, so the punctuated-site syntax is what does. Pinned REFUSED so " +
			"that (i) making r1/r2 agree by ADMITTING this half reds this arm (FPP-3), and (ii) deleting " +
			"that rule reds it too — which no arm of G-FRC or G-FPS could manage."},
	{"r3", "Following the 2019 recall the pump ships with a steel impeller.",
		"The pump ships with a steel impeller.", true, "As r1. REPORT-24GROUND-P16-builder.md §4's second " +
			"position-dependent row."},
	{"r4", "Following the 2019 recall, the pump ships with a steel impeller.",
		"The pump ships with a steel impeller.", false, "As r2, second instance."},
	{"r5", "In laboratory conditions the seal is rated to 900 hours.", "The seal is rated to 900 hours.", true,
		"As r1. `in` is DELIBERATELY absent from the veto's table and G-FPS-r5 pins a manner reading of it " +
			"ADMITTED, so this row is where the two ceilings meet."},
	{"r6", "In laboratory conditions, the seal is rated to 900 hours.", "The seal is rated to 900 hours.", false,
		"As r2, third instance."},
}

func TestGroundingFramePunctuation(t *testing.T) {
	t.Run("GFPPa_the_same_adjunct_reaches_the_same_verdict_punctuated_or_not", func(t *testing.T) {
		census(t, "G-FPP-a", "the punctuation differential", punctuationCases)
		assertPairsAgree(t, "G-FPP-a", punctuationCases)
	})

	t.Run("GFPPb_the_shipped_corpus_row_reaches_the_same_verdict_punctuated_or_not", func(t *testing.T) {
		census(t, "G-FPP-b", "the shipped corpus", shippedCases)
		assertPairsAgree(t, "G-FPP-b", shippedCases)
	})

	t.Run("GFPPc_the_closed_trailing_site_is_still_closed", func(t *testing.T) {
		census(t, "G-FPP-c", "the site control", siteControlCases)
	})

	// G-FPP-d — THE FRAME FLOOR, derived from a, b and c rather than transcribed, so it cannot fall behind
	// them. Without it, "refuse any comma-less sentence that opens with a preposition" passes a, b and c and
	// the box stops being able to cite most of a real specification.
	t.Run("GFPPd_the_frame_preserving_sentence_is_still_backed", func(t *testing.T) {
		var floors []punctuationCase
		seen := map[string]bool{}
		for _, group := range [][]punctuationCase{punctuationCases, shippedCases, siteControlCases} {
			for _, c := range group {
				if seen[c.chunk] {
					continue
				}
				seen[c.chunk] = true
				floors = append(floors, punctuationCase{
					name:  c.name + "_whole_sentence",
					chunk: c.chunk,
					claim: c.chunk,
					backs: true,
					why: "THE FRAME FLOOR: the sentence cited by itself keeps every scope operator it has, " +
						"so it is backed by definition. Refusing it is the refuse-the-world degenerate " +
						"(docs/01 §7's over-refusal wall) wearing this axis's clothes.",
				})
			}
		}
		if len(floors) < len(siteControlCases)+len(shippedCases) {
			t.Fatalf("G-FPP-d INCONCLUSIVE: the floor set was not derived from all three refuse tables " +
				"(got fewer rows than b and c alone contribute).")
		}
		census(t, "G-FPP-d", "the frame floor", floors)
	})

	t.Run("GFPPe_a_stripped_CONTENT_span_is_still_backed", func(t *testing.T) {
		census(t, "G-FPP-e", "the content floor", contentFloorCases)
	})

	// G-FPP-r — see residualCases. Graded with its own message because a red here is NOT necessarily a
	// regression report; in one direction it is a request to RE-RECORD the ceiling, and CONTRACT §2 says
	// whose act that is. NOTE THE ASYMMETRY: this arm does NOT require the pairs to agree. It is the one
	// place in the unit where FPP-1 is knowingly unmet, and pinning both halves is what stops the
	// degenerate fix (FPP-3) from being a green.
	t.Run("GFPPr_the_recorded_residual_is_still_the_residual", func(t *testing.T) {
		if len(residualCases) == 0 {
			t.Fatal("G-FPP-r INCONCLUSIVE (vacuous): the residual table is empty, so this arm pins nothing.")
		}
		var disagreeing int
		byClaim := map[string][]bool{}
		for _, c := range residualCases {
			byClaim[c.claim] = append(byClaim[c.claim], c.backs)
		}
		for _, vs := range byClaim {
			if len(vs) == 2 && vs[0] != vs[1] {
				disagreeing++
			}
		}
		if disagreeing == 0 {
			t.Fatalf("G-FPP-r INCONCLUSIVE (vacuous): no pinned pair DISAGREES, so this arm is no longer " +
				"pinning the thing it exists for — the known-unmet half of FPP-1 and the degenerate fix for " +
				"it. If the product genuinely closed the head set, the arm should have failed row by row " +
				"first; if the table was edited to agree, that is the weakening CONTRACT §2 forbids.")
		}
		for _, c := range residualCases {
			got := grounding.ChunkBacksClaim(c.chunk, c.claim)
			if got != c.backs {
				t.Fatalf("G-FPP-r: the PINNED RESIDUAL moved — row %q.\n"+
					"  chunk : %q\n  claim : %q\n  pinned: backs=%v\n  now   : backs=%v\n\n%s\n\n"+
					"THIS IS NOT NECESSARILY A REGRESSION, AND WHICH IT IS DEPENDS ON THE DIRECTION.\n"+
					"  ADMITTED -> REFUSED: the HEAD SET closed. Good news, and the discharge is to RE-RECORD\n"+
					"    the reach in gates/grounding-frame-punctuation/CONTRACT.md §4 with a reason and a\n"+
					"    change-log row — THE REVIEWER'S ACT, NOT THE BUILDER'S, and never an edit to this\n"+
					"    table to make a run go green (FRC-4, FPS-3).\n"+
					"  REFUSED -> ADMITTED: this is the DEGENERATE FIX (CONTRACT §1/FPP-3). A pair of\n"+
					"    verdicts was made to agree by levelling DOWN, and the product now admits a claim it\n"+
					"    refused before. That is a regression against docs/00:47 and this arm just caught it.",
					c.name, c.chunk, c.claim, c.backs, got, c.why)
			}
		}
	})
}

// census puts every row to the veto's one exported home and grades the verdict.
func census(t *testing.T, arm, class string, cases []punctuationCase) {
	t.Helper()
	if len(cases) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the table is empty, so this arm quantifies over nothing and\n"+
			"would report success for ever. An empty input set is not a passing exam.", arm)
	}
	var adjudicated int
	for _, c := range cases {
		got := grounding.ChunkBacksClaim(c.chunk, c.claim)
		adjudicated++
		if got == c.backs {
			continue
		}
		verb, want := "ADMITTED as backed", "it must be REFUSED"
		if c.backs {
			verb, want = "REFUSED", "it must be ADMITTED"
		}
		t.Fatalf("%s FAILED (%s) — row %q was %s, and %s.\n"+
			"  chunk sentence : %q\n  claim          : %q\n\n  why            : %s\n\n"+
			"docs/00-PRODUCT.md:47 (IMMUTABLE) — *no input yields a measured, cited fabrication*; :105 — the\n"+
			"guarantee is model-independent; :115 — the model asserts, the PRODUCT vetoes.\n\n"+
			"THIS ARM IS ABOUT A MARK, NOT THIS ROW. CONTRACT §1/FPP-1: the verdict is closed under\n"+
			"punctuation English leaves optional. Closing the punctuation the fixture happens to instantiate\n"+
			"is 24GROUND-P16 again with the comma as the enumerated variable, and the finding says so by\n"+
			"name. G-FPP-c, -d and -e are what stop the opposite mistake: -c holds the site the LAST unit\n"+
			"closed, and two of -e's rows are claims THE PRODUCT SERVES TODAY.",
			arm, class, c.name, verb, want, c.chunk, c.claim, c.why)
	}
	if adjudicated != len(cases) {
		t.Fatalf("%s INCONCLUSIVE: %d of %d rows were adjudicated.", arm, adjudicated, len(cases))
	}
}

// assertPairsAgree states FPP-1 directly rather than only through the frozen verdicts: for every claim that
// appears more than once in a table, every row carrying it must reach the SAME verdict. The rows above are
// built as (punctuated, unpunctuated) pairs sharing one claim, so this quantifies over exactly the
// punctuation axis with everything else held byte-identical.
//
// IT IS REDUNDANT WITH THE FROZEN `backs` VALUES BY DESIGN, and the redundancy is the point: if a later
// reviewer re-records a row in §4 (which CONTRACT §2 permits, with a reason), the frozen values move and THIS
// check keeps holding the property the re-recording is supposed to be an honest narrowing of.
//
// IT IS ALSO NOT ENOUGH ON ITS OWN, and CONTRACT §1/FPP-3 says why: two verdicts can be made to agree by
// levelling them DOWN. That is why every caller pairs it with a census over REQUIRED verdicts, and why the
// one table whose pairs are knowingly allowed to disagree (G-FPP-r) is never passed to this function.
func assertPairsAgree(t *testing.T, arm string, cases []punctuationCase) {
	t.Helper()
	type witness struct {
		name    string
		verdict bool
	}
	byClaim := map[string][]witness{}
	for _, c := range cases {
		byClaim[c.claim] = append(byClaim[c.claim], witness{c.name, grounding.ChunkBacksClaim(c.chunk, c.claim)})
	}
	var pairs int
	for claim, ws := range byClaim {
		if len(ws) < 2 {
			continue
		}
		pairs++
		for _, w := range ws[1:] {
			if w.verdict == ws[0].verdict {
				continue
			}
			t.Fatalf("%s FAILED (FPP-1, the punctuation differential) — the verdict on claim %q DEPENDS ON\n"+
				"WHETHER THE WRITER USED A COMMA.\n  %s: backs=%v\n  %s: backs=%v\n\n"+
				"Same claim, same dropped material, same site, one byte of difference in the chunk, different\n"+
				"answer. CONTRACT §1: the verdict is closed under punctuation English leaves optional. A rule\n"+
				"that decides on the mark is an enumeration over punctuations — 24GROUND-P16's complaint one\n"+
				"level down, and 24GROUND-P17 is that measurement, served class=measured and cited by run.",
				arm, claim, ws[0].name, ws[0].verdict, w.name, w.verdict)
		}
	}
	if pairs == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): no claim in this table appears with two punctuations, so the\n"+
			"axis was never varied and this check adjudicated nothing. The tables are built as (punctuated,\n"+
			"unpunctuated) pairs sharing ONE claim string; if that stopped being true, the arm below it is\n"+
			"measuring sites again.", arm)
	}
}
