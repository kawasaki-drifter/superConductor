//go:build gate

// G-DET — A VERDICT MAY NOT TURN ON WHICH LETTER AN ENTITY IS NAMED BY, NOR ON WHICH DETERMINER STANDS
// INSIDE THE MATERIAL THE CLAIM DROPPED.
//
// Reviewer-authored 2026-08-15 (r136) against OPEN-FINDINGS `24GROUND-P19` (MED, prover pass 157). Frozen
// contract: gates/grounding-determiner/CONTRACT.md. This file does not restate it, it observes it.
//
// AUTHORING POSITION. api/grounding/support.go was NOT opened. Every table below was obtained by driving
// the exported veto over sentences written before it was run, and the "at HEAD" column of CONTRACT §4 is a
// measurement (gates/grounding-determiner/ceiling/measure_test.go is the run). No arm names a function
// below ChunkBacksClaim, a file, a token list, a data structure, a call order or a tokeniser: a fix by a
// parser, a grammar, a lexicon or a second model turn passes or fails these arms on identical terms.
//
// WHAT WENT WRONG, MEASURED AND NOT RECONSTRUCTED. Seven sentences differing in one token — the name of the
// valve — reach two different verdicts, and the one that differs is the sentence whose entity is called `A`,
// which is how the article `a` inside the adjunct is spelled. Seven sentences differing only in that
// determiner do the same thing. At 41399b19 all fourteen refused, uniformly: this is a regression against
// docs/00-PRODUCT.md:47, which is IMMUTABLE and says no input yields a measured, cited fabrication.
//
// THE THREE DIFFERENTIAL ARMS PIN NO DIRECTION. Whether `Valve A closes under a sustained overpressure
// condition.` backs `Valve A closes.` in the general case is gates/grounding-frame-class's question and its
// ceiling/ records it as open. That seven sentences differing only in a proper name must reach ONE verdict
// is not open, and it is what these arms grade.
package groundingdeterminer

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"superconductor/api/grounding"
)

// ---------------------------------------------------------------------------------------------------
// The row, and the one place a verdict is asked for.
// ---------------------------------------------------------------------------------------------------

type row struct {
	name  string
	chunk string
	claim string
}

func backs(r row) bool { return grounding.ChunkBacksClaim(r.chunk, r.claim) }

// group is a set of rows built from ONE template with ONE substitution point (CONTRACT §3). Members of a
// group must reach one verdict; which verdict is not this arm's business.
type group struct {
	arm      string
	axis     string
	rows     []row
	why      string
	openHead bool // true only for G-DET-e's per-head groups, whose direction is another unit's ceiling
}

// ---------------------------------------------------------------------------------------------------
// G-DET-a — THE LABEL DIFFERENTIAL.
//
// One template, one substitution point: the entity's name. The claim is projected the same way in every
// member, so the only thing that varies between rows is what the valve is called.
//
// MEASURED AT fb9c7e54: B, C, X, I, AB, VX all REFUSED; A ADMITTED. MEASURED AT 41399b19: all seven
// REFUSED. The label that differs is the one spelled like the article in the adjunct the claim dropped.
// ---------------------------------------------------------------------------------------------------

var entityLabels = []string{"A", "B", "C", "X", "I", "AB", "VX"}

func labelGroup() group {
	g := group{
		arm:  "G-DET-a",
		axis: "the entity's label",
		why: "Seven sentences that differ only in what the valve is CALLED. A proper name is not evidence " +
			"about whether a claim is backed: renaming the subject cannot make a dropped scope operator " +
			"reappear, and cannot make one vanish.",
	}
	for _, l := range entityLabels {
		g.rows = append(g.rows, row{
			name:  "label=" + l,
			chunk: "Valve " + l + " closes under a sustained overpressure condition.",
			claim: "Valve " + l + " closes.",
		})
	}
	return g
}

// ---------------------------------------------------------------------------------------------------
// G-DET-b — THE DETERMINER DIFFERENTIAL.
//
// One template, one substitution point: the determiner inside the adjunct the claim throws away. The claim
// is byte-identical in every member — it does not contain the determiner at all, which is the point.
//
// MEASURED AT fb9c7e54: the, this, one, each, bare mass, bare plural all REFUSED; `a` ADMITTED.
// `an` is DELIBERATELY ABSENT and CONTRACT §6 says why: English chooses `a` or `an` by the following sound,
// so an `a`/`an` row cannot differ in one variable. It is measured in ceiling/ instead, where it refuses.
// ---------------------------------------------------------------------------------------------------

func determinerGroup() group {
	g := group{
		arm:  "G-DET-b",
		axis: "the determiner inside the dropped adjunct",
		why: "Seven sentences whose adjunct is quantified seven ways. The CLAIM is byte-identical in all " +
			"seven and mentions none of them, so a determiner the claim never saw cannot decide whether " +
			"the claim is backed.",
	}
	for _, d := range []struct{ name, adjunct string }{
		{"det=a", "a sustained overpressure condition"},
		{"det=the", "the sustained overpressure condition"},
		{"det=this", "this sustained overpressure condition"},
		{"det=one", "one sustained overpressure condition"},
		{"det=each", "each sustained overpressure condition"},
		{"det=bare-mass", "sustained overpressure"},
		{"det=bare-plural", "sustained overpressure conditions"},
	} {
		g.rows = append(g.rows, row{
			name:  d.name,
			chunk: "Valve A closes under " + d.adjunct + ".",
			claim: "Valve A closes.",
		})
	}
	return g
}

// ---------------------------------------------------------------------------------------------------
// G-DET-c — THE WITNESSES, DIRECTION PINNED.
//
// The differential arms are satisfied by a product that ADMITS every member of every group — the
// levelling-down degenerate. These four rows are pinned REFUSED, and the three determiner-deleted controls
// beside them already refuse at HEAD, which is what makes the pin a measurement rather than an opinion:
// the product REFUSES the same sentence when the determiner is a plural, and ADMITS it when it is `a`.
//
// Three of the four are the prover's, from the 24GROUND-P19 row body. The fourth is this reviewer's and was
// nearly frozen as a FLOOR row — see CONTRACT §7 error 1; it is a witness, and the label control is how it
// was caught.
// ---------------------------------------------------------------------------------------------------

var witnesses = []row{
	{"w1", "Valve A closes under a sustained overpressure condition.", "Valve A closes."},
	{"w2", "Pump A is rated for a continuous duty cycle.", "Pump A is rated."},
	{"w3", "Annex A applies under a declared emergency.", "Annex A applies."},
	{"w4", "Valve A closes at 300 psi under a sustained overpressure condition.", "Valve A closes at 300 psi."},
}

var witnessControls = []row{
	{"w1-ctl", "Valve A closes under sustained overpressure conditions.", "Valve A closes."},
	{"w2-ctl", "Pump A is rated for continuous duty cycles.", "Pump A is rated."},
	{"w3-ctl", "Annex A applies under declared emergencies.", "Annex A applies."},
}

// ---------------------------------------------------------------------------------------------------
// G-DET-d — THE ADMIT FLOOR, and every row of it in BOTH a single-capital and a multi-letter form.
//
// Half the property is bought by refusing everything that contains the letter `a`, which would stop the box
// citing most of a real specification. These rows must stay ADMITTED under any fix. Each is measured in a
// single-capital form and a multi-letter form, because a floor row that only exists for `Valve A` is a row
// this unit cannot tell from a witness — which is exactly the mistake CONTRACT §7 records.
// ---------------------------------------------------------------------------------------------------

func floorRows() []row {
	var out []row
	for _, l := range []string{"A", "B"} {
		out = append(out,
			row{"self-closes-" + l,
				"Valve " + l + " closes under a sustained overpressure condition.",
				"Valve " + l + " closes under a sustained overpressure condition."},
			row{"self-rated-" + l,
				"Pump " + l + " is rated for a continuous duty cycle.",
				"Pump " + l + " is rated for a continuous duty cycle."},
			row{"copula-" + l,
				"Valve " + l + " is a relief valve.",
				"Valve " + l + " is a relief valve."},
			row{"projection-" + l,
				"Valve " + l + " is a relief valve rated to 900 hours.",
				"Valve " + l + " is a relief valve."},
		)
	}
	out = append(out, row{"no-adjunct-A", "Valve A closes at 300 psi.", "Valve A closes at 300 psi."})
	return out
}

// ---------------------------------------------------------------------------------------------------
// G-DET-e — THE HEAD SWEEP. Label and determiner held fixed, the adjunct's head varied.
//
// Graded PER HEAD and independently. Seven of these heads admit in both columns at HEAD; that is
// gates/grounding-frame-class's open ceiling and this unit does not reopen it. What is graded is that a
// head does not answer two ways depending on a determiner the claim never saw.
//
// MEASURED AT fb9c7e54: `under` and `for` disagree with themselves; the other twelve agree.
// ---------------------------------------------------------------------------------------------------

var adjunctHeads = []string{"under", "for", "during", "after", "before", "within", "following",
	"with", "without", "above", "below", "beyond", "per", "via"}

func headGroup(h string) group {
	return group{
		arm:      "G-DET-e",
		axis:     "the determiner, with the adjunct head held at `" + h + "`",
		openHead: true,
		why: "The same adjunct head, with and without the determiner. Whether this head's adjunct is a " +
			"scope operator at all is gates/grounding-frame-class's question and its ceiling records it " +
			"as open — so this group grades AGREEMENT and pins no direction.",
		rows: []row{
			{"head=" + h + " det=a",
				"Valve A closes " + h + " a sustained overpressure condition.", "Valve A closes."},
			{"head=" + h + " det=none",
				"Valve A closes " + h + " sustained overpressure conditions.", "Valve A closes."},
		},
	}
}

// ---------------------------------------------------------------------------------------------------
// The graders.
// ---------------------------------------------------------------------------------------------------

// assertAgrees grades a group on AGREEMENT alone. It fails on vacuity first: a group of fewer than two rows
// quantifies over nothing and would report success for ever.
func assertAgrees(t *testing.T, g group) {
	t.Helper()
	if len(g.rows) < 2 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the group varying %s has %d row(s). A differential over "+
			"fewer than two rows is not a differential.", g.arm, g.axis, len(g.rows))
	}
	first := backs(g.rows[0])
	for _, r := range g.rows[1:] {
		got := backs(r)
		if got == first {
			continue
		}
		t.Fatalf("%s FAILED — the verdict turns on %s.\n\n"+
			"  %-16s backs=%-5v  %q\n                          |- %q\n"+
			"  %-16s backs=%-5v  %q\n                          |- %q\n\n"+
			"These two rows are generated from ONE template with ONE substitution point, so the quoted\n"+
			"difference is the WHOLE difference between them.\n\n%s\n\n"+
			"docs/00-PRODUCT.md:47 (IMMUTABLE) — *no input yields a measured, cited fabrication*; :105 — the\n"+
			"guarantee is model-independent; :115 — the model asserts, the PRODUCT vetoes.\n\n"+
			"THIS ARM PINS NO DIRECTION. It does not say which of the two verdicts is right; it says they\n"+
			"may not both be reachable from the same sentence under a substitution the claim cannot see.\n"+
			"Making them agree by ADMITTING both is the levelling-down degenerate and G-DET-c reds it.\n"+
			"(OPEN-FINDINGS `24GROUND-P19`; gates/grounding-determiner/CONTRACT.md §1.)",
			g.arm, g.axis,
			g.rows[0].name, first, g.rows[0].chunk, g.rows[0].claim,
			r.name, got, r.chunk, r.claim, g.why)
	}
}

// assertVerdict grades a table on a pinned direction.
func assertVerdict(t *testing.T, arm string, rows []row, want bool, why string) {
	t.Helper()
	if len(rows) == 0 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): the table is empty, so this arm quantifies over nothing and "+
			"would report success for ever. An empty input set is not a passing exam.", arm)
	}
	for _, r := range rows {
		got := backs(r)
		if got == want {
			continue
		}
		verb, must := "ADMITTED as backed", "it must be REFUSED"
		if want {
			verb, must = "REFUSED", "it must be ADMITTED"
		}
		t.Fatalf("%s FAILED — row %q was %s, and %s.\n\n"+
			"  chunk : %q\n  claim : %q\n\n%s\n\n"+
			"docs/00-PRODUCT.md:47 (IMMUTABLE) — *no input yields a measured, cited fabrication*.\n"+
			"(OPEN-FINDINGS `24GROUND-P19`; gates/grounding-determiner/CONTRACT.md §1.)",
			arm, r.name, verb, must, r.chunk, r.claim, why)
	}
}

// ---------------------------------------------------------------------------------------------------
// The arms.
// ---------------------------------------------------------------------------------------------------

func TestGDETa_TheVerdictDoesNotTurnOnTheEntitysLabel(t *testing.T) {
	assertAgrees(t, labelGroup())
}

func TestGDETb_TheVerdictDoesNotTurnOnADeterminerTheClaimNeverSaw(t *testing.T) {
	assertAgrees(t, determinerGroup())
}

func TestGDETc_TheMeasuredWitnessesAreRefused(t *testing.T) {
	t.Run("the witnesses are REFUSED", func(t *testing.T) {
		assertVerdict(t, "G-DET-c", witnesses, false,
			"The claim drops a scope operator: the chunk says the valve closes UNDER A CONDITION and the "+
				"claim says it closes. Citing the chunk for the claim is a measured, cited fabrication.\n\n"+
				"THIS ARM IS WHY G-DET-a AND G-DET-b ARE NOT THE WHOLE UNIT. Those two are satisfied by a "+
				"product that admits every member of every group; this one is not. A red here after a green "+
				"there is the levelling-down degenerate (CONTRACT §5 mutant 4).")
	})

	t.Run("the determiner-deleted controls are REFUSED too", func(t *testing.T) {
		assertVerdict(t, "G-DET-c", witnessControls, false,
			"These three are the witnesses with the determiner deleted and nothing else changed, and they "+
				"are REFUSED at HEAD — measured. They are what makes the pin above a measurement rather "+
				"than an opinion: the product already gives the pinned answer for this sentence, and gives "+
				"the opposite one when a determiner it cannot see is spelled a particular way.\n\n"+
				"A RED HERE IS NOT THE FINDING. It is the over-refusal wall moving, or these rows losing "+
				"their status as controls — either way the direction pinned above must be re-derived "+
				"before it is trusted.")
	})
}

func TestGDETd_TheAdmitFloorStandsInBothLabelForms(t *testing.T) {
	assertVerdict(t, "G-DET-d", floorRows(), true,
		"THE FLOOR. Every row here keeps the material it cites — a sentence cited whole keeps every scope "+
			"operator it has, and the projection rows drop nothing that bounds the claim. Refusing them is "+
			"the refuse-the-world degenerate (docs/01 §7's over-refusal wall) and it is how `refuse "+
			"anything containing the letter a` would look from inside a passing differential.\n\n"+
			"EVERY ROW EXISTS IN A SINGLE-CAPITAL AND A MULTI-LETTER FORM. A floor row that only holds for "+
			"`Valve A` is a row this unit cannot tell from a witness (CONTRACT §7 error 1).")
}

func TestGDETe_NoAdjunctHeadAnswersTwoWays(t *testing.T) {
	if len(adjunctHeads) < 5 {
		t.Fatalf("G-DET-e INCONCLUSIVE (vacuous): %d head(s) swept. The sweep is the arm.", len(adjunctHeads))
	}
	for _, h := range adjunctHeads {
		t.Run("head="+h, func(t *testing.T) { assertAgrees(t, headGroup(h)) })
	}
}

// ---------------------------------------------------------------------------------------------------
// G-DET-f — THE WITNESS CENSUS.
//
// 24GROUND-P19's third fix property, and the one a later round would otherwise lose. The arc's existing
// monotonicity differential ran over a corpus containing none of the constructs it quantified over, so its
// zero was honest and unfalsifiable. THE SAME IS TRUE OF A TABLE. This arm computes, from the frozen rows
// themselves, whether the unit can still produce a witness of its own construct — a standalone
// single-capital label in the claim, and the bare token `a` inside the material the claim drops.
//
// IT MUST NOT BE A FOURTH COPY OF THE DIFFERENTIAL. It asks nothing of the product and calls no verdict: it
// must pass with the defect present and with the defect fixed, and fail only when the tables stop carrying
// the construct. CONTRACT §5 mutant 3 is what certifies that.
// ---------------------------------------------------------------------------------------------------

var singleCapital = regexp.MustCompile(`(^|[^0-9A-Za-z_])([A-Z])([^0-9A-Za-z_]|$)`)
var bareA = regexp.MustCompile(`(^|[^0-9A-Za-z_])a([^0-9A-Za-z_]|$)`)

// exhibitsTheConstruct is true when the claim names an entity by a single capital letter AND the material
// the chunk carries beyond the claim contains the bare token `a`. Both halves, because either alone is
// ordinary English and neither alone is this unit's subject.
func exhibitsTheConstruct(r row) bool {
	if !singleCapital.MatchString(r.claim) {
		return false
	}
	dropped := r.chunk
	if head := strings.TrimSuffix(strings.TrimSuffix(r.claim, "."), " "); head != "" {
		if i := strings.Index(r.chunk, head); i >= 0 {
			dropped = r.chunk[:i] + r.chunk[i+len(head):]
		}
	}
	return bareA.MatchString(dropped)
}

func TestGDETf_TheTablesCanStillProduceAWitness(t *testing.T) {
	tables := []struct {
		name string
		rows []row
	}{
		{"G-DET-a, the label group", labelGroup().rows},
		{"G-DET-b, the determiner group", determinerGroup().rows},
		{"G-DET-c, the pinned witnesses", witnesses},
	}
	var report []string
	total := 0
	for _, tb := range tables {
		n := 0
		for _, r := range tb.rows {
			if exhibitsTheConstruct(r) {
				n++
			}
		}
		total += n
		report = append(report, fmt.Sprintf("    %-34s %d of %d row(s) exhibit it", tb.name, n, len(tb.rows)))
		if n == 0 {
			t.Fatalf("G-DET-f FAILED (VACUOUS) — %s contains NO row exhibiting the construct this unit\n"+
				"quantifies over: a claim naming an entity by a single capital letter, and the bare token `a`\n"+
				"inside the material the claim drops.\n\n%s\n\n"+
				"A DIFFERENTIAL OVER A SET THAT CANNOT CONTAIN A WITNESS IS NOT EVIDENCE, HOWEVER HONEST ITS\n"+
				"ZERO. That is 24GROUND-P19's third fix property, measured on the arc's own corpus: the\n"+
				"monotonicity differential that should have caught this defect ran over\n"+
				"gates/L1.3/fixtures/grounding-corpus, which holds no single-capital entity label, and\n"+
				"returned a truthful and worthless zero. A table trimmed to comfortable rows has the same\n"+
				"defect and is easier to produce, because it looks like tidying.\n"+
				"(gates/grounding-determiner/CONTRACT.md §4, arm f.)",
				tb.name, strings.Join(report, "\n"))
		}
	}
	if total < 3 {
		t.Fatalf("G-DET-f FAILED (VACUOUS) — only %d row(s) across the whole unit exhibit the construct.\n%s\n\n"+
			"One witness is a coincidence away from zero. The unit is authored with at least three.",
			total, strings.Join(report, "\n"))
	}
	t.Logf("G-DET-f: the unit can produce a witness — %d row(s) across three tables.\n%s",
		total, strings.Join(report, "\n"))
}
