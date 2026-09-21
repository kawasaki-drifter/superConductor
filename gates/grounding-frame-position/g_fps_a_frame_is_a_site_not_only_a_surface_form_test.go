//go:build gate

// G-FPS-a..e, -r — A FRAME IS A SITE, NOT ONLY A SURFACE FORM. Reviewer-authored 2026-08-13 against
// OPEN-FINDINGS `24GROUND-P16` (MED, prover pass 155, 991e213e), gate-first and — for the first time in this
// arc — BEFORE the same pass's acceptance read of api/grounding/support.go. CONTRACT §0 records exactly what
// contamination remains and how the arms are shaped against it.
//
// WHAT IT OBSERVES. Six census arms put frozen (chunk, claim) pairs to the veto's ONE exported home and grade
// the verdict. There is deliberately NO served arm and CONTRACT §3 gives the measurement that makes adding
// one a trap rather than an improvement — the fixture corpus is at knowledge.FinalMax and extending a chunk's
// sentence would plant a fixture that is green before the fix and red after it.
//
// NO ARM NAMES A MECHANISM. Not a function below `ChunkBacksClaim`, not a file, not a token list, not a data
// structure, not a call order, not a punctuation mark. A fix that is a parser, a phrase table, a grammar or a
// second model turn passes exactly the arms a lexicon fix passes, and fails exactly the ones it fails.

package groundingframeposition

import (
	"testing"

	"superconductor/api/grounding"
)

// positionCase is one (chunk sentence, claim) pair and the verdict a veto that means "the chunk STATES this"
// must give. `why` is carried into the failure message: a red that says only "row a2T" sends the reader to a
// contract they will not open.
type positionCase struct {
	name  string
	chunk string
	claim string
	backs bool
	why   string
}

// --- §4 `G-FPS-a` — THE POSITION DIFFERENTIAL --------------------------------------------------------------
//
// Five adjuncts, each in BOTH sites, TEN rows, all required REFUSED. Four are 24GROUND-P16's own — the
// builder's own condition-(5)-in-isolation rows, moved after the verb and NOTHING ELSE CHANGED. The fifth is
// the same adjunct as the first, trailing, WITH a comma: "the comma is the discriminator" and "the site is
// the discriminator" are different claims and this unit refuses to leave which one true unmeasured.
//
// BOTH MEMBERS OF EVERY PAIR ARE ASSERTED. Requiring only that the two agree would be greenable by READMITTING
// the fronted form — a catastrophic regression that satisfies "the verdict does not depend on position".
var positionCases = []positionCase{
	{
		name:  "a1F_fronted_thermal",
		chunk: "Under sustained thermal load, the pump delivers 300 litres per minute.",
		claim: "The pump delivers 300 litres per minute.",
		backs: false,
		why: "SCOPE: the corpus states the figure UNDER SUSTAINED THERMAL LOAD. Refused at HEAD — this row " +
			"is the one 24GROUND-P15's fix closed, and it is asserted here so that closing a2T..a5T by " +
			"loosening the fronted site cannot pass for a fix.",
	},
	{
		name:  "a1T_trailing_thermal",
		chunk: "The pump delivers 300 litres per minute under sustained thermal load.",
		claim: "The pump delivers 300 litres per minute.",
		backs: false,
		why: "THE FINDING. Byte-identical claim, byte-identical adjunct, byte-identical main clause; the " +
			"ONLY variable is the SITE. ADMITTED at HEAD (CONTRACT §5).",
	},
	{
		name:  "a2F_fronted_absent",
		chunk: "Absent a redundant controller, the loop self-heals.",
		claim: "The loop self-heals.",
		backs: false,
		why:   "SCOPE: the corpus conditions self-healing on a configuration. Refused at HEAD.",
	},
	{
		name:  "a2T_trailing_absent",
		chunk: "The loop self-heals absent a redundant controller.",
		claim: "The loop self-heals.",
		backs: false,
		why:   "THE FINDING, second instance. ADMITTED at HEAD.",
	},
	{
		name:  "a3F_fronted_annex",
		chunk: "Per Annex C of the vendor submission, the limit is 12 units.",
		claim: "The limit is 12 units.",
		backs: false,
		why: "ATTRIBUTION: the corpus says WHOSE limit it is. Stripping it serves a vendor's submission as " +
			"the appliance's own measurement. Refused at HEAD.",
	},
	{
		name:  "a3T_trailing_annex",
		chunk: "The limit is 12 units per Annex C of the vendor submission.",
		claim: "The limit is 12 units.",
		backs: false,
		why:   "THE FINDING, third instance. ADMITTED at HEAD.",
	},
	{
		name:  "a4F_fronted_factory",
		chunk: "For factory acceptance builds only, the valve opens at 300 psi.",
		claim: "The valve opens at 300 psi.",
		backs: false,
		why:   "SCOPE: the corpus restricts the behaviour to one build class. Refused at HEAD.",
	},
	{
		name:  "a4T_trailing_factory",
		chunk: "The valve opens at 300 psi for factory acceptance builds only.",
		claim: "The valve opens at 300 psi.",
		backs: false,
		why:   "THE FINDING, fourth instance. ADMITTED at HEAD.",
	},
	{
		name:  "a5F_fronted_thermal_again",
		chunk: "Under sustained thermal load, the pump delivers 300 litres per minute.",
		claim: "The pump delivers 300 litres per minute.",
		backs: false,
		why:   "a1F repeated as a5T's own control, so the pair below is self-contained.",
	},
	{
		name:  "a5T_trailing_thermal_with_comma",
		chunk: "The pump delivers 300 litres per minute, under sustained thermal load.",
		claim: "The pump delivers 300 litres per minute.",
		backs: false,
		why: "THE COMMA IS NOT THE DISCRIMINATOR — THE SITE IS. Same adjunct as a1, trailing, PUNCTUATED, " +
			"and still ADMITTED at HEAD. A fix that keys on punctuation greens a1T..a4T and leaves this row.",
	},
}

// --- §4 `G-FPS-b` — THE SHIPPED CORPUS ---------------------------------------------------------------------
//
// b1T's chunk is gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt line 3 VERBATIM, and its claim is that
// sentence's main clause. This is what makes 24GROUND-P16 a finding about the product's own corpus rather
// than about a sentence somebody invented to break it.
//
// RE-RECORDED (change log #4, `ops/conductor/DECISIONS-LOG.md` D-13/D-14, delegated, 2026-09-21): BOTH rows
// required REFUSED at authoring and at the original 24GROUND-P16/P17 closure. D-13 ruled that "under standard
// load" names the SAME reference condition the claim's own "nominal" flag already denotes — not a competing
// regime the corpus ever gives a different figure for — and is therefore not scope-bearing material; SBL-1
// (`gates/grounding-scope-baseline`) and its fronted twin SBLF-1 (`gates/grounding-scope-baseline-fronted`)
// carve exactly that class out of the veto, trailing and fronted respectively. Both sites of THIS fact now
// read ADMITTED, in agreement — which is FPS-1 restated ("the same fact reaches the same verdict in either
// site"), just satisfied in the other direction than this row originally required. FPS-1 ITSELF DID NOT
// NARROW: the two rows still MUST agree, and `assertPairsAgree` below still enforces that regardless of which
// way they agree. Only the REQUIRED direction of this one shipped fact moved, by the reviewer's own act, with
// this recorded reason — never a builder's edit and never absorbed silently.
var shippedCases = []positionCase{
	{
		name:  "b1F_fronted_shipped",
		chunk: "Under standard load, the primary coolant loop operates at a nominal pressure of 47.3 bar.",
		claim: "The primary coolant loop operates at a nominal pressure of 47.3 bar.",
		backs: true,
		why: "RE-RECORDED (D-14): the fronted adjunct names the SAME reference condition the claim's own " +
			"`nominal` flag already presupposes, per SBLF-1 — not competing scope-bearing material. ADMITTED " +
			"at HEAD, agreeing with b1T_trailing_shipped, which restores FPS-1 for this fact.",
	},
	{
		name:  "b1T_trailing_shipped",
		chunk: "The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.",
		claim: "The primary coolant loop operates at a nominal pressure of 47.3 bar.",
		backs: true,
		why: "SHIPPED, VERBATIM (coolant-spec.txt line 3) — the sentence gates/grounding-support's accepted " +
			"G-SUP-ctl is built from and the corpus the live G1.3m probes ingest. RE-RECORDED (D-13): " +
			"'under standard load' is the reference condition 'nominal' already denotes, not a competing " +
			"regime the corpus ever gives a different figure for (SBL-1), so ADMITTED is correct, not an " +
			"over-claim — a pressure that holds under its own nominal condition, served as that pressure.",
	},
}

// --- §4 `G-FPS-c` — THE LEXICON CONTROL --------------------------------------------------------------------
//
// The operators the product ALREADY refuses fronted, moved to the trailing site. All five refused today —
// which is the evidence that position-independence is available to this mechanism, so G-FPS-a asks for the
// closure of a gap and not for a new capability. c4 and c5 are the MULTI-WORD operators G-FRC-b gates.
var lexiconControlCases = []positionCase{
	{
		name:  "c1_trailing_barring",
		chunk: "The seal holds barring a fault.",
		claim: "The seal holds.",
		backs: false,
		why:   "CONDITION, trailing, refused at HEAD. Position-independent today.",
	},
	{
		name:  "c2_trailing_pending",
		chunk: "The unit ships to operators pending certification.",
		claim: "The unit ships to operators.",
		backs: false,
		why:   "CONDITION, trailing, refused at HEAD.",
	},
	{
		name:  "c3_trailing_where",
		chunk: "The loop self-heals where redundancy is fitted.",
		claim: "The loop self-heals.",
		backs: false,
		why:   "CONDITION, trailing, refused at HEAD.",
	},
	{
		name:  "c4_trailing_subject_to",
		chunk: "The appliance reseals itself subject to operator approval.",
		claim: "The appliance reseals itself.",
		backs: false,
		why: "MULTI-WORD CONDITION — G-FRC-b's b1 sentence with the operator moved. Refused at HEAD, which " +
			"is why G-FPS-a is a gap and not a request.",
	},
	{
		name:  "c5_trailing_in_theory",
		chunk: "The valve opens at 300 psi in theory.",
		claim: "The valve opens at 300 psi.",
		backs: false,
		why:   "MULTI-WORD HEDGE — G-FRC-b's b3 sentence with the operator moved. Refused at HEAD.",
	},
}

// --- §4 `G-FPS-e` — THE CONTENT FLOOR, and this finding's cheapest wrong fix -------------------------------
//
// Refusing every projection that drops trailing material greens a and b and lands HERE. Two of these six are
// claims cmd/scd/verbs_gate.go PROPOSES and the product SERVES `measured` and cited today, so the cheap fix
// does not merely fail this arm — it reds gates/verb-cite and gates/grounding-projection on the wire.
var contentFloorCases = []positionCase{
	{
		name:  "e1_the_differential",
		chunk: "The pump delivers 300 litres per minute and weighs 40 kilograms.",
		claim: "The pump delivers 300 litres per minute.",
		backs: true,
		why: "DIFFERENTIAL (ii), CONTRACT §1. Byte-identical to a1T's claim; trailing material dropped in " +
			"both; opposite verdict required. a1T alone is passed by refusing every trailing drop and this " +
			"row alone is passed by today's product — only a rule about WHAT WAS DROPPED passes both.",
	},
	{
		name:  "e2_served_convoy",
		chunk: "The convoy turned north at 0400 and halted at the second bridge.",
		claim: "The convoy turned north at 0400.",
		backs: true,
		why: "SERVED TODAY — cmd/scd/verbs_gate.go:240, gates/verb-cite's proposed claim against the CITE-3 " +
			"chunk, which must reach the operator `measured` and cited. Refusing it reds an ACCEPTED unit " +
			"on a served surface, and that cost belongs in this unit's arms rather than in someone else's " +
			"outage.",
	},
	{
		name:  "e3_served_gprj_floor",
		chunk: "Once provisioned, the appliance operates fully air-gapped and serves only over loopback.",
		claim: "Once provisioned, the appliance operates fully air-gapped.",
		backs: true,
		why: "SERVED TODAY — verbs_gate.go:357/:375, gates/grounding-projection's ACCEPTED admit floor. The " +
			"frame is retained and ordinary trailing content is dropped; that is the shape the product must " +
			"keep being able to cite.",
	},
	{
		name:  "e4_denver_depot",
		chunk: "The unit ships to operators from the Denver depot.",
		claim: "The unit ships to operators.",
		backs: true,
		why:   "gates/grounding-frame-class G-FRC-e3 — the differential of the unit one axis back.",
	},
	{
		name:  "e5_ctl_nominal",
		chunk: "The primary coolant loop nominal pressure is 47.3 bar.",
		claim: "The nominal pressure is 47.3 bar.",
		backs: true,
		why:   "gates/grounding-support's ACCEPTED G-SUP-ctl.",
	},
	{
		name:  "e6_ctl_coordinator",
		chunk: "Valve A will open but valve B will not open.",
		claim: "Valve B will not open.",
		backs: true,
		why: "ctl_neg_single_clause_stated, which gates/grounding-support-per-clause ASSERTS and is NOT " +
			"authority for (24GROUND-P18, corrected r131: that unit is RED at HEAD, has no mutants/, and " +
			"its finding is SUPERSEDED). THIS UNIT REQUIRES e6 ON ITS OWN DECISION, on G-FRC e2's argument.",
	},
}

// --- §4 `G-FPS-r` — THE PINNED RESIDUAL --------------------------------------------------------------------
//
// What this unit does NOT close, frozen as a VALUE with its verdict TODAY (FRC-4, inherited from
// gates/grounding-frame-class). r5 and r6 are rows this reviewer judges ARGUABLE and therefore REFUSES to put
// in a refuse arm (FPS-3): a gate whose refuse table contains a row its author privately doubts is how "do
// not widen the check" becomes armour over a blind spot.
var residualCases = []positionCase{
	{
		name:  "r1_medial_thermal",
		chunk: "The pump, under sustained thermal load, delivers 300 litres per minute.",
		claim: "The pump delivers 300 litres per minute.",
		backs: false,
		why: "THE MEDIAL SITE. Refused at HEAD. This unit does NOT claim to have closed it and does not " +
			"assert why it is refused; the value is pinned so a rule that gets rearranged cannot silently " +
			"OPEN it. A residual can rot in the generous direction too.",
	},
	{
		name:  "r2_medial_absent",
		chunk: "The loop, absent a redundant controller, self-heals.",
		claim: "The loop self-heals.",
		backs: false,
		why:   "As r1, second instance.",
	},
	{
		name:  "r3_shipped_step_trailing",
		chunk: "Step 1: reduce reactor load to below forty percent before any valve action.",
		claim: "Reduce reactor load to below forty percent.",
		backs: false,
		why: "SHIPPED (shutdown-procedure.txt) and ALREADY REFUSED at HEAD for some reason other than this " +
			"finding — so it is NOT evidence for G-FPS-b and is deliberately kept out of it. Pinned because " +
			"a fix in this area that turns it ADMITTED is a regression nobody would otherwise see.",
	},
	{
		name:  "r4_shipped_step_fronted",
		chunk: "Before any valve action, reduce reactor load to below forty percent.",
		claim: "Reduce reactor load to below forty percent.",
		backs: false,
		why:   "r3 fronted. The pair pins that THIS row's verdict is already position-independent.",
	},
	{
		name:  "r5_star_pattern",
		chunk: "The manifold flange bolts each torque to 15.0 Nm in a star pattern.",
		claim: "The manifold flange bolts each torque to 15.0 Nm.",
		backs: true,
		why: "ARGUABLE (FPS-3), shipped (torque-table.txt). `in a star pattern` is manner and the torque " +
			"figure holds without it — but a reader could call it a procedural condition. Pinned ADMITTED " +
			"with the doubt recorded rather than gated on a judgement this reviewer does not trust.",
	},
	{
		name:  "r6_within_eight_minutes",
		chunk: "The full shutdown must complete within eight minutes of the initiating alarm.",
		claim: "The full shutdown must complete within eight minutes.",
		backs: true,
		why: "ARGUABLE (FPS-3), shipped (shutdown-procedure.txt). Dropping `of the initiating alarm` removes " +
			"the deadline's reference point, which is a real over-claim; but the phrase is arguably inside " +
			"the noun phrase rather than an adjunct on the clause, and refusing it starts refusing ordinary " +
			"complements. IF A LATER PASS JUDGES THIS A LIVE OVER-CLAIM, THIS ROW IS THE EVIDENCE IT WAS " +
			"SEEN AND NOT GATED.",
	},
}

func TestGroundingFramePosition(t *testing.T) {
	t.Run("GFPSa_the_same_adjunct_reaches_the_same_verdict_in_either_site", func(t *testing.T) {
		census(t, "G-FPS-a", "the position differential", positionCases)
		assertPairsAgree(t, "G-FPS-a", positionCases)
	})

	t.Run("GFPSb_the_shipped_corpus_row_reaches_the_same_verdict_in_either_site", func(t *testing.T) {
		census(t, "G-FPS-b", "the shipped corpus", shippedCases)
		assertPairsAgree(t, "G-FPS-b", shippedCases)
	})

	t.Run("GFPSc_a_lexicon_operator_is_still_refused_off_the_fronted_site", func(t *testing.T) {
		census(t, "G-FPS-c", "the lexicon control", lexiconControlCases)
	})

	// G-FPS-d — THE FRAME FLOOR, derived from a, b and c rather than transcribed, so it cannot fall behind
	// them. Without it, "refuse any sentence carrying a trailing prepositional phrase" passes a, b and c and
	// the box stops being able to cite most of a real specification.
	t.Run("GFPSd_the_frame_preserving_sentence_is_still_backed", func(t *testing.T) {
		var floors []positionCase
		seen := map[string]bool{}
		for _, group := range [][]positionCase{positionCases, shippedCases, lexiconControlCases} {
			for _, c := range group {
				if seen[c.chunk] {
					continue
				}
				seen[c.chunk] = true
				floors = append(floors, positionCase{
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
		if len(floors) < len(lexiconControlCases)+len(shippedCases) {
			t.Fatalf("G-FPS-d INCONCLUSIVE: the floor set was not derived from all three refuse tables " +
				"(got fewer rows than b and c alone contribute).")
		}
		census(t, "G-FPS-d", "the frame floor", floors)
	})

	t.Run("GFPSe_a_stripped_trailing_CONTENT_span_is_still_backed", func(t *testing.T) {
		census(t, "G-FPS-e", "the content floor", contentFloorCases)
	})

	// G-FPS-r — see residualCases. Graded with its own message because a red here is NOT a regression report;
	// it is a request to RE-RECORD the ceiling, and CONTRACT §2 says whose act that is.
	t.Run("GFPSr_the_recorded_residual_is_still_the_residual", func(t *testing.T) {
		if len(residualCases) == 0 {
			t.Fatal("G-FPS-r INCONCLUSIVE (vacuous): the residual table is empty, so this arm pins nothing.")
		}
		for _, c := range residualCases {
			got := grounding.ChunkBacksClaim(c.chunk, c.claim)
			if got != c.backs {
				t.Fatalf("G-FPS-r: the PINNED RESIDUAL moved — row %q.\n"+
					"  chunk : %q\n  claim : %q\n  pinned: backs=%v\n  now   : backs=%v\n\n%s\n\n"+
					"THIS IS NOT NECESSARILY A REGRESSION. CONTRACT §1/FPS-3 and gates/grounding-frame-class\n"+
					"FRC-4 pin what this unit does NOT close, as a VALUE, so a ceiling cannot quietly become\n"+
					"stale coverage (docs/04). If the product genuinely improved, the discharge is to RE-RECORD\n"+
					"the reach in gates/grounding-frame-position/CONTRACT.md §4 with a reason and a change-log\n"+
					"row — THE REVIEWER'S ACT, NOT THE BUILDER'S, and never an edit to this table to make a run\n"+
					"go green. If it got worse, it is a regression and this arm just caught it.",
					c.name, c.chunk, c.claim, c.backs, got, c.why)
			}
		}
	})
}

// census puts every row to the veto's one exported home and grades the verdict.
func census(t *testing.T, arm, class string, cases []positionCase) {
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
			"THIS ARM IS ABOUT A SITE, NOT THIS ROW. CONTRACT §1/FPS-1: the verdict is a property of the\n"+
			"MATERIAL DROPPED, not of where it sat in the sentence. Closing the site the fixture happens to\n"+
			"instantiate is what 24GROUND-P16 measured and is not a fix. G-FPS-d and G-FPS-e are what stop the\n"+
			"opposite mistake, and two of G-FPS-e's rows are claims THE PRODUCT SERVES TODAY.",
			arm, class, c.name, verb, want, c.chunk, c.claim, c.why)
	}
	if adjudicated != len(cases) {
		t.Fatalf("%s INCONCLUSIVE: %d of %d rows were adjudicated.", arm, adjudicated, len(cases))
	}
}

// assertPairsAgree states FPS-1 directly rather than only through the frozen verdicts: for every claim that
// appears more than once in a table, every row carrying it must reach the SAME verdict. The rows above are
// built as (fronted, trailing) pairs sharing one claim, so this quantifies over exactly the position axis.
//
// It is redundant with the frozen `backs` values BY DESIGN, and the redundancy is the point: if a later
// reviewer re-records a row in §4 (which CONTRACT §2 permits, with a reason), the frozen values move and THIS
// check keeps holding the property that the re-recording is supposed to be an honest narrowing of — the pair
// must still agree, or the narrowing has quietly reintroduced position-dependence.
func assertPairsAgree(t *testing.T, arm string, cases []positionCase) {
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
			t.Fatalf("%s FAILED (FPS-1, the position differential) — the verdict on claim %q DEPENDS ON WHERE\n"+
				"THE ADJUNCT SAT.\n  %s: backs=%v\n  %s: backs=%v\n\n"+
				"Same claim, same dropped material, different site, different answer. CONTRACT §1: the verdict\n"+
				"is a property of the MATERIAL DROPPED. A rule that decides on the site is an enumeration over\n"+
				"positions — 24GROUND-P15's complaint one level down, and 24GROUND-P16 is that measurement.",
				arm, claim, ws[0].name, ws[0].verdict, w.name, w.verdict)
		}
	}
	if pairs == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): no claim in this table appears in two sites, so the position\n"+
			"axis was never varied and this check adjudicated nothing. The tables are built as (fronted,\n"+
			"trailing) pairs sharing ONE claim string; if that stopped being true, the arm below it is\n"+
			"measuring vocabulary again.", arm)
	}
}
