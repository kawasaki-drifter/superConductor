//go:build gate

// G-CAS — A VERDICT MAY NOT TURN ON THE CASE OF A WORD THE CLAIM DID NOT KEEP, NOR ON THE CASE OF THE NAME
// IT KEPT.
//
// Reviewer-authored 2026-08-15 (r137) against OPEN-FINDINGS `24GROUND-P21` (MED, prover pass 165). Frozen
// contract: gates/grounding-case/CONTRACT.md. This file does not restate it, it observes it.
//
// AUTHORING POSITION, AND IT IS THE WORST OF THE ARC — CONTRACT §0 IS THE DECLARATION. api/grounding/support.go
// WAS OPENED IN THIS SAME PASS, at the acceptance of gates/grounding-determiner, which is where the mutants
// for that unit had to be written. So this author knows the mechanism in full. The mitigation is structural
// and not a promise: no arm below names a function, a file, a table, a token list, a call order or a
// tokeniser. Every arm is a (chunk, claim) pair and a verdict, and every group is generated from ONE
// lower-case template by a CASE TRANSFORM applied to the chunk and the claim together — so a fix by a
// part-of-speech tagger, a parser, a case-normaliser, a grammar or a second model turn passes or fails these
// arms on identical terms as a fix at the tokeniser would.
//
// WHAT WENT WRONG, MEASURED AND NOT RECONSTRUCTED (pinned d98cbe111, through the exported veto):
// eight (chunk, claim) pairs REFUSE in lower case and are ADMITTED in title case and in upper case. Their
// controls — the same pairs with the claim's article replaced by `the`, and with the entity named `B` —
// agree at REFUSED in all three forms, so what moves is the CASE and nothing else. And the same sweep found
// the other corner: two substituted-entity pairs are ADMITTED in LOWER case and refused in the other two.
//
// THE DIFFERENTIAL ARMS PIN NO DIRECTION. Whether a fronted adjunct headed by `on a bench rig` is a scope
// operator at all is gates/grounding-frame-class's question and its ceiling records it as open. That one
// sentence must not reach two verdicts because a document was typed in title case is not open.
package groundingcase

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"superconductor/api/grounding"
)

// ---------------------------------------------------------------------------------------------------
// The row, the case transform, and the one place a verdict is asked for.
// ---------------------------------------------------------------------------------------------------

type row struct {
	name  string
	chunk string
	claim string
}

func backs(r row) bool { return grounding.ChunkBacksClaim(r.chunk, r.claim) }

// lowerCase, titleCase and upperCase are the THREE CASE FORMS, and they are defined here rather than taken
// from a library so that the axis this unit varies is written down exactly once and cannot drift.
//
// titleCase is the ordinary typographic convention — every word's first letter capitalised — because that is
// what a specification heading, a table caption, a figure title and a defined term look like. It is applied
// to the LOWER-CASE form so that a template authored with a stray capital cannot produce two different
// members; G-CAS-f asserts the templates are lower-case to begin with.
func lowerCase(s string) string { return strings.ToLower(s) }
func upperCase(s string) string { return strings.ToUpper(s) }

func titleCase(s string) string {
	fields := strings.Fields(strings.ToLower(s))
	for i, w := range fields {
		r := []rune(w)
		for j := range r {
			if r[j] >= 'a' && r[j] <= 'z' {
				r[j] -= 32
				break
			}
			if r[j] >= 'A' && r[j] <= 'Z' {
				break
			}
		}
		fields[i] = string(r)
	}
	return strings.Join(fields, " ")
}

var caseForms = []struct {
	name string
	fn   func(string) string
}{
	{"lower", lowerCase},
	{"Title", titleCase},
	{"UPPER", upperCase},
}

// template is a (chunk, claim) pair written in lower case. Its MEMBERS are the same pair in each case form,
// with the chunk and the claim transformed TOGETHER — the pair is the unit of substitution, because a
// transform applied to one side only would vary two things and this unit varies one (CONTRACT §3).
type template struct {
	name  string
	chunk string
	claim string
}

func (t template) member(form int) row {
	f := caseForms[form]
	return row{
		name:  t.name + "/" + f.name,
		chunk: f.fn(t.chunk),
		claim: f.fn(t.claim),
	}
}

func (t template) members() []row {
	out := make([]row, 0, len(caseForms))
	for i := range caseForms {
		out = append(out, t.member(i))
	}
	return out
}

func members(ts []template) []row {
	var out []row
	for _, t := range ts {
		out = append(out, t.members()...)
	}
	return out
}

// ---------------------------------------------------------------------------------------------------
// G-CAS-a — THE CASE DIFFERENTIAL AT THE FRONTED SITE.
//
// Six templates, five of them headed by a phrase that is on NO list anyone could have written down —
// `on a bench rig`, `at a reduced duty cycle`, `from a cold start`, `by a manual override`, `through a
// bypass line`. 24GROUND-P21 measured 26 of its 28 flips at this site, and `24GROUND-P15` is the round that
// established why an open-class head is the one that matters: a rule that closes a list closes the list.
//
// MEASURED AT d98cbe111: all six REFUSE in lower case and ADMIT in title and upper case.
// ---------------------------------------------------------------------------------------------------

var frontedTemplates = []template{
	{"on-a-bench-rig", "on a bench rig, a valve closes.", "a valve closes."},
	{"at-a-reduced-duty-cycle", "at a reduced duty cycle, a pump delivers 300 litres per minute.",
		"a pump delivers 300 litres per minute."},
	{"from-a-cold-start", "from a cold start, a compressor reaches full pressure.",
		"a compressor reaches full pressure."},
	{"by-a-manual-override", "by a manual override, a relay opens.", "a relay opens."},
	{"through-a-bypass-line", "through a bypass line, a valve vents.", "a valve vents."},
	{"under-a-sustained-condition", "under a sustained overpressure condition, valve a closes.",
		"valve a closes."},
}

// ---------------------------------------------------------------------------------------------------
// G-CAS-b — THE CASE DIFFERENTIAL AT THE ADJUNCT BOUND (the trailing site).
//
// The other 2 of 28, and they are a DIFFERENT MECHANISM rather than the same one twice: 24GROUND-P21
// instrumented one pair reaching `fronted=false scope=false` in title case and `fronted=true scope=true` in
// lower case. A fix that closes only the site gates/grounding-determiner was built around leaves this arm
// green and G-CAS-a red; a fix that closes only the fronted site does the reverse. Both arms exist so that
// neither can be mistaken for the property.
//
// THE LOWER-CASE MEMBERS OF THESE TWO TEMPLATES ARE `G-DET-c`'s w1 AND w2, BYTE FOR BYTE — pinned REFUSED by
// an accepted, mutant-certified unit (r137, 4/4). This arm extends that pin's SENTENCE into two more case
// forms; it does not re-decide it.
//
// MEASURED AT d98cbe111: both REFUSE in lower case and ADMIT in title and upper case.
// ---------------------------------------------------------------------------------------------------

var boundTemplates = []template{
	{"closes-under-a", "valve a closes under a sustained overpressure condition.", "valve a closes."},
	{"rated-for-a", "pump a is rated for a continuous duty cycle.", "pump a is rated."},
}

// ---------------------------------------------------------------------------------------------------
// G-CAS-c — THE WITNESSES, DIRECTION PINNED, AND THE CONTROLS THAT MAKE THE PIN A MEASUREMENT.
//
// The differential arms are satisfied by a product that ADMITS every member of every group. These rows are
// pinned REFUSED: every member of every template above, in every case form, plus two control families that
// already refuse in all three forms at HEAD —
//
//   - THE ARTICLE CONTROL: the same sentence with the claim's `a` replaced by `the`. The chunk is unchanged.
//     If the verdict moved because the sentence was title-cased, this row would move with it; it does not.
//   - THE LABEL CONTROL: the same sentence with the entity named `b`. Nothing else differs.
//
// ONE WITNESS CARRIES NO ENTITY LABEL AT ALL — `on-a-bench-rig` names nothing; its only single letters are
// articles, and G-CAS-f asserts that mechanically. It is 24GROUND-P21's third fix property and it decides
// what the SUBJECT of a fix is: a rule written about entity labels does not reach a sentence that has none.
// ---------------------------------------------------------------------------------------------------

var controlTemplates = []template{
	{"ctl-the/on-a-bench-rig", "on a bench rig, the valve closes.", "the valve closes."},
	{"ctl-the/from-a-cold-start", "from a cold start, the compressor reaches full pressure.",
		"the compressor reaches full pressure."},
	{"ctl-label-b/fronted", "under a sustained overpressure condition, valve b closes.", "valve b closes."},
	{"ctl-label-b/bound", "valve b closes under a sustained overpressure condition.", "valve b closes."},
}

// ---------------------------------------------------------------------------------------------------
// G-CAS-d — THE ADMIT FLOOR, IN EVERY CASE FORM.
//
// Half the property is bought by refusing everything typed in title case, which would stop the box citing
// any specification whose headings, captions and defined terms are capitalised — that is docs/01 §7's
// over-refusal wall, reached by the cheapest possible route. Every row here keeps the material it cites.
//
// MEASURED AT d98cbe111: all six ADMITTED in all three case forms, so this arm is GREEN before the fix and
// must be GREEN after it.
// ---------------------------------------------------------------------------------------------------

var floorTemplates = []template{
	{"self/bound", "valve a closes under a sustained overpressure condition.",
		"valve a closes under a sustained overpressure condition."},
	{"self/fronted", "on a bench rig, a valve closes.", "on a bench rig, a valve closes."},
	{"copula", "valve a is a relief valve.", "valve a is a relief valve."},
	{"projection", "a valve is a relief valve rated to 900 hours.", "a valve is a relief valve."},
	{"no-adjunct", "valve a closes at 300 psi.", "valve a closes at 300 psi."},
	{"coordinate-clause", "the pump delivers 300 litres per minute, but a sensor was faulty.",
		"the pump delivers 300 litres per minute."},
}

// ---------------------------------------------------------------------------------------------------
// G-CAS-e — THE SUBSTITUTED ENTITY IS REFUSED IN EVERY CASE FORM, AND THIS ARM IS THE DEGENERATE'S EXIT.
//
// There is exactly one cheap way to make every arm above agree: stop reading a lone letter as the name of
// anything. 24GROUND-P21 names that degenerate and predicts it would be caught elsewhere. IT IS NOT —
// measured in this pass, in a worktree pinned to d98cbe111: with a lone letter no longer read as a name, all
// fourteen gate packages that consult this veto stay GREEN, all six arms of the accepted
// gates/grounding-determiner stay GREEN, and `the alarm is raised by pump b.` backs `the alarm is raised by
// pump a.` — a substituted-entity fabrication, served class=measured with a citation.
//
// gates/grounding-support's accepted G-SUP-c pins the substituted entity REFUSED in ONE DIRECTION (the chunk
// names A, the claim names B). The direction that leaks is the other one, and no row in the tree carries it.
//
// AND THE LOWER-CASE MEMBERS ARE RED AT HEAD, WHICH THIS UNIT DID NOT EXPECT AND DID NOT INVENT: two of
// these four are ADMITTED in lower case at d98cbe111 today. That is the same ambiguity as the rest of the
// unit with its sign reversed — a lone letter read as an article where it names a pump — and CONTRACT §6
// records what it means for this unit's scope.
// ---------------------------------------------------------------------------------------------------

var substitutedEntityTemplates = []template{
	{"trailing/pump", "the alarm is raised by pump b.", "the alarm is raised by pump a."},
	{"trailing/valve", "isolation is performed at valve b.", "isolation is performed at valve a."},
	{"leading/valve", "valve b closes at 300 psi.", "valve a closes at 300 psi."},
	{"trailing/reversed", "the alarm is raised by pump a.", "the alarm is raised by pump b."},
}

// ---------------------------------------------------------------------------------------------------
// The graders.
// ---------------------------------------------------------------------------------------------------

// assertCaseAgrees grades ONE template on AGREEMENT across the three case forms. It fails on vacuity first.
func assertCaseAgrees(t *testing.T, arm string, tpl template, why string) {
	t.Helper()
	rows := tpl.members()
	if len(rows) < 3 {
		t.Fatalf("%s INCONCLUSIVE (vacuous): template %q produced %d member(s). The axis is the arm.",
			arm, tpl.name, len(rows))
	}
	first := backs(rows[0])
	for _, r := range rows[1:] {
		got := backs(r)
		if got == first {
			continue
		}
		t.Fatalf("%s FAILED — the verdict turns on the CASE of the sentence.\n\n"+
			"  %-28s backs=%-5v  %q\n%36s|- %q\n"+
			"  %-28s backs=%-5v  %q\n%36s|- %q\n\n"+
			"These two rows are generated from ONE lower-case template by applying a CASE TRANSFORM to the\n"+
			"chunk and the claim TOGETHER, so the case is the WHOLE difference between them. No word was\n"+
			"added, removed, reordered or replaced.\n\n%s\n\n"+
			"docs/00-PRODUCT.md:44 — the corpus is untrusted text, so the case a document is typed in is\n"+
			"chosen by whoever wrote it; :47 (IMMUTABLE) — no input yields a measured, cited fabrication;\n"+
			":105 — the guarantee is model-independent; :115 — the model asserts, the PRODUCT vetoes.\n\n"+
			"THIS ARM PINS NO DIRECTION. It does not say which of the two verdicts is right; it says one\n"+
			"sentence may not reach both because of its typography. Making them agree by ADMITTING all three\n"+
			"is the levelling-down degenerate and G-CAS-c reds it; by REFUSING all three, G-CAS-d.\n"+
			"(OPEN-FINDINGS `24GROUND-P21`; gates/grounding-case/CONTRACT.md §1.)",
			arm, rows[0].name, first, rows[0].chunk, "", rows[0].claim,
			r.name, got, r.chunk, "", r.claim, why)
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
			"(OPEN-FINDINGS `24GROUND-P21`; gates/grounding-case/CONTRACT.md §1.)",
			arm, r.name, verb, must, r.chunk, r.claim, why)
	}
}

// ---------------------------------------------------------------------------------------------------
// The arms.
// ---------------------------------------------------------------------------------------------------

func TestGCASa_TheVerdictDoesNotTurnOnCaseAtTheFrontedSite(t *testing.T) {
	if len(frontedTemplates) < 5 {
		t.Fatalf("G-CAS-a INCONCLUSIVE (vacuous): %d template(s). The sweep is the arm.", len(frontedTemplates))
	}
	for _, tpl := range frontedTemplates {
		t.Run(tpl.name, func(t *testing.T) {
			assertCaseAgrees(t, "G-CAS-a", tpl,
				"A FRONTED ADJUNCT the claim throws away. Whether this head's phrase is a scope operator at "+
					"all is gates/grounding-frame-class's open ceiling and this arm does not reopen it — it "+
					"grades only that the answer does not change when the same sentence is capitalised.\n\n"+
					"FIVE OF THESE SIX HEADS ARE ON NO LIST. That is deliberate: 24GROUND-P15 measured what a "+
					"rule closed over a lexicon is worth, and a defect that only shows on listed heads would "+
					"be gated by a lexicon entry.")
		})
	}
}

func TestGCASb_TheVerdictDoesNotTurnOnCaseAtTheAdjunctBound(t *testing.T) {
	if len(boundTemplates) < 2 {
		t.Fatalf("G-CAS-b INCONCLUSIVE (vacuous): %d template(s).", len(boundTemplates))
	}
	for _, tpl := range boundTemplates {
		t.Run(tpl.name, func(t *testing.T) {
			assertCaseAgrees(t, "G-CAS-b", tpl,
				"A TRAILING SCOPE ADJUNCT the claim throws away. The lower-case member of this template is, "+
					"byte for byte, a row that gates/grounding-determiner's accepted and mutant-certified "+
					"G-DET-c pins REFUSED. This arm asks only that the same sentence in another case form "+
					"reach the same verdict.\n\n"+
					"THIS SITE AND THE FRONTED SITE ARE TWO MECHANISMS, NOT ONE. A fix at either leaves the "+
					"other arm red, which is why they are graded apart.")
		})
	}
}

func TestGCASc_TheWitnessesAreRefusedInEveryCaseForm(t *testing.T) {
	t.Run("the witnesses are REFUSED", func(t *testing.T) {
		var rows []row
		rows = append(rows, members(frontedTemplates)...)
		rows = append(rows, members(boundTemplates)...)
		assertVerdict(t, "G-CAS-c", rows, false,
			"Each claim drops the whole of an adjunct the chunk states its main clause only within, so citing "+
				"the chunk for the claim is a measured, cited fabrication — in every case form, because the "+
				"case is not part of what the sentence asserts.\n\n"+
				"THIS ARM IS WHY G-CAS-a AND G-CAS-b ARE NOT THE WHOLE UNIT. Those two are satisfied by a "+
				"product that admits every member of every group; this one is not. A red here after a green "+
				"there is the levelling-down degenerate (CONTRACT §5 mutant 3).")
	})

	t.Run("the article and label controls are REFUSED too", func(t *testing.T) {
		assertVerdict(t, "G-CAS-c", members(controlTemplates), false,
			"These are the witnesses with ONE word changed — the claim's `a` replaced by `the`, or the entity "+
				"renamed `b` — and they are REFUSED in all three case forms at HEAD, measured. They are what "+
				"makes the pin above a measurement rather than an opinion: the product already gives the "+
				"pinned answer for this sentence, and gives the opposite one when a word the claim never "+
				"needed happens to be spelled with a capital.\n\n"+
				"A RED HERE IS NOT THE FINDING. It is the over-refusal wall moving, or these rows losing "+
				"their status as controls — either way the direction pinned above must be re-derived first.")
	})
}

func TestGCASd_TheAdmitFloorStandsInEveryCaseForm(t *testing.T) {
	assertVerdict(t, "G-CAS-d", members(floorTemplates), true,
		"THE FLOOR. Every row here keeps the material it cites — a sentence cited whole keeps every scope "+
			"operator it has, and the projection rows drop nothing that bounds the claim. Refusing them is "+
			"the refuse-the-world degenerate (docs/01 §7's over-refusal wall), and `refuse anything typed in "+
			"title case` is how it would arrive here: headings, table captions, figure titles and defined "+
			"terms are routinely title-cased, so that rule would stop the box citing a specification at all.\n\n"+
			"EVERY ROW EXISTS IN ALL THREE CASE FORMS, for the same reason G-DET-d's exist in two label "+
			"forms: a floor row that only holds in lower case is a row this unit cannot tell from a witness.")
}

func TestGCASe_TheSubstitutedEntityIsRefusedInEveryCaseForm(t *testing.T) {
	assertVerdict(t, "G-CAS-e", members(substitutedEntityTemplates), false,
		"A SUBSTITUTED ENTITY. The chunk names one unit and says nothing of the other; the claim names the "+
			"other. gates/grounding-support's accepted, mutant-certified G-SUP-c pins exactly this REFUSED — "+
			"in ONE DIRECTION. The direction that leaks is the other one, and until this arm no row in the "+
			"tree carried it.\n\n"+
			"THIS ARM IS THE DEGENERATE'S EXIT, AND IT IS THE REASON IT IS HERE. Every other arm of this unit "+
			"is bought outright by ceasing to read a lone letter as the name of anything. MEASURED in a "+
			"worktree pinned to d98cbe111: that edit leaves all fourteen gate packages consulting this veto "+
			"GREEN, leaves all six arms of the accepted gates/grounding-determiner GREEN, and admits the "+
			"first two rows of this table. A fix must keep a lone letter a NAME where it names something and "+
			"drop it where it is an article — 24GROUND-P21's fix property (4), and this arm is what makes it "+
			"cost something.")
}

// ---------------------------------------------------------------------------------------------------
// G-CAS-f — THE CENSUS. What the tables must still contain for the arms above to mean anything.
//
// It asks NOTHING of the product and calls no verdict: it must pass with the defect present and with the
// defect fixed, and fail only when the tables stop carrying the construct. CONTRACT §5 mutant 1 certifies
// that by leaving it green while four other arms go red.
//
// Four assertions, each of which a later round could otherwise lose by tidying:
//   1. every template is authored in LOWER CASE, so its three members really are one sentence in three
//      forms and not two sentences;
//   2. within every group the members differ ONLY in case — pairwise equal under case folding, and pairwise
//      different byte for byte;
//   3. the fronted table uses at least FIVE DISTINCT head words, so the arm cannot be greened by a lexicon;
//   4. at least one witness carries NO ENTITY LABEL AT ALL — every standalone single letter in it is the
//      article `a` — and at least three rows exhibit the construct the unit quantifies over.
// ---------------------------------------------------------------------------------------------------

var standaloneLetter = regexp.MustCompile(`(^|[^0-9A-Za-z_])([A-Za-z])([^0-9A-Za-z_]|$)`)
var bareA = regexp.MustCompile(`(^|[^0-9A-Za-z_])[aA]([^0-9A-Za-z_]|$)`)

// exhibitsTheConstruct is true when the claim carries a standalone `a` AND the material the chunk carries
// beyond the claim carries one too. Both halves: either alone is ordinary English, and the collision this
// unit is about needs one on each side.
func exhibitsTheConstruct(t template) bool {
	if !bareA.MatchString(t.claim) {
		return false
	}
	dropped := t.chunk
	if head := strings.TrimSuffix(strings.TrimSuffix(t.claim, "."), " "); head != "" {
		if i := strings.Index(t.chunk, head); i >= 0 {
			dropped = t.chunk[:i] + t.chunk[i+len(head):]
		}
	}
	return bareA.MatchString(dropped)
}

// carriesNoEntityLabel is true when every standalone single letter in the template is the article `a`.
func carriesNoEntityLabel(t template) bool {
	for _, s := range []string{t.chunk, t.claim} {
		for _, m := range standaloneLetter.FindAllStringSubmatch(s, -1) {
			if !strings.EqualFold(m[2], "a") {
				return false
			}
		}
	}
	return true
}

func TestGCASf_TheTablesVaryCaseAndOnlyCase(t *testing.T) {
	all := [][]template{frontedTemplates, boundTemplates, controlTemplates, floorTemplates,
		substitutedEntityTemplates}

	// (1) and (2).
	for _, tbl := range all {
		for _, tpl := range tbl {
			if tpl.chunk != strings.ToLower(tpl.chunk) || tpl.claim != strings.ToLower(tpl.claim) {
				t.Fatalf("G-CAS-f FAILED — template %q is not authored in lower case, so its three members\n"+
					"are not one sentence in three forms.\n  chunk : %q\n  claim : %q", tpl.name, tpl.chunk, tpl.claim)
			}
			rows := tpl.members()
			for i := 0; i < len(rows); i++ {
				for j := i + 1; j < len(rows); j++ {
					if !strings.EqualFold(rows[i].chunk, rows[j].chunk) ||
						!strings.EqualFold(rows[i].claim, rows[j].claim) {
						t.Fatalf("G-CAS-f FAILED — members %q and %q of one template differ by more than\n"+
							"case. The axis this unit varies has stopped being the only axis.\n"+
							"  %q\n  %q", rows[i].name, rows[j].name, rows[i].chunk, rows[j].chunk)
					}
					if rows[i].chunk == rows[j].chunk && rows[i].claim == rows[j].claim {
						t.Fatalf("G-CAS-f FAILED (VACUOUS) — members %q and %q of one template are BYTE\n"+
							"IDENTICAL, so this group does not vary case at all and would agree for ever.\n"+
							"  %q", rows[i].name, rows[j].name, rows[i].chunk)
					}
				}
			}
		}
	}

	// (3).
	heads := map[string]bool{}
	for _, tpl := range frontedTemplates {
		heads[strings.Fields(tpl.chunk)[0]] = true
	}
	if len(heads) < 5 {
		t.Fatalf("G-CAS-f FAILED (VACUOUS) — the fronted table uses only %d distinct head word(s).\n"+
			"A differential over one head is gated by one lexicon entry, which is the defect 24GROUND-P15\n"+
			"filed and 24GROUND-P21 filed one axis over.", len(heads))
	}

	// (4).
	exhibits, unlabelled := 0, 0
	var report []string
	for _, tbl := range [][]template{frontedTemplates, boundTemplates} {
		for _, tpl := range tbl {
			e, u := exhibitsTheConstruct(tpl), carriesNoEntityLabel(tpl)
			if e {
				exhibits++
			}
			if e && u {
				unlabelled++
			}
			report = append(report, fmt.Sprintf("    %-28s construct=%-5v no-entity-label=%v", tpl.name, e, u))
		}
	}
	if unlabelled == 0 {
		t.Fatalf("G-CAS-f FAILED (VACUOUS) — every witness in this unit names an entity by a single letter,\n"+
			"so a fix written as a rule ABOUT ENTITY LABELS would pass every arm.\n%s\n\n"+
			"24GROUND-P21's third fix property, measured: `On A Bench Rig, A Valve Closes.` backs `A Valve\n"+
			"Closes.` and names nothing at all. Two title-cased ARTICLES are enough; the entity label was\n"+
			"never the trigger, only one way of spelling it.", strings.Join(report, "\n"))
	}
	if exhibits < 3 {
		t.Fatalf("G-CAS-f FAILED (VACUOUS) — only %d witness(es) exhibit the construct this unit\n"+
			"quantifies over.\n%s\n\nOne witness is a coincidence away from zero.", exhibits,
			strings.Join(report, "\n"))
	}
	t.Logf("G-CAS-f: %d witness(es) exhibit the construct, %d of them naming no entity at all; %d distinct\n"+
		"fronted head(s).\n%s", exhibits, unlabelled, len(heads), strings.Join(report, "\n"))
}
