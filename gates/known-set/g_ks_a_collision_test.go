//go:build gate

// G-KS-a — A FACT THE CORPUS HOLDS IS NOT SILENTLY LOST TO A COLLISION INSIDE THE KNOWN-SET.
//
// Reviewer-authored 2026-08-01 against OPEN-FINDINGS `24GROUND-P4` (MEDIUM, prover pass 70), BEFORE the
// implementation exists. See ./CONTRACT.md — obligation KS-1 and the frozen signature; this file does not
// restate them.
//
// IT DOES NOT COMPILE YET. `guard.KnownSetForContext` is frozen in §4 of the contract and does not exist, so
// this package fails to build, and a gate that fails to build is RED (`docs/03` §4). That is the correct
// state for a gate authored before its fix — and it is why this unit is its own directory rather than a file
// in `gates/L3/l33/`: a compile failure there would take seven green gates and twelve certified mutants down
// with it, and a red gate can carry no mutant.
//
// THE FINDING IN ONE LINE: `L3.3-7` is true only *where no admitted id is the normalisation of another*, and
// **the corpus chooses whether that holds.** Plant one chunk whose id is the literal `CiteLabel(victim)` and
// the victim becomes uncitable under the exact label the product renders for it — ANSWER downgrades to
// `ungrounded` with its text intact, REPORT emits the literal `UNKNOWN` and loses a fact the corpus holds,
// and `grounding.Validate` returns 0 violations in BOTH arms. Measured end to end through the real admission
// path by prover pass 70; `guard.CorpusChunkForContext` returns `admitted=true` for the plant.
//
// WHY NO EXISTING GATE CAN SEE IT — THE GATE AND THE ATTACK AGREE. `G-L3.3f` asserts that an ambiguous
// citation REFUSES. Refusal is the outcome it wants; manufacturing that ambiguity IS the attack. So
// `./gates/L3/...` is green at HEAD and green under the plant, and no mutant of the resolver can red it,
// because the resolver behaves exactly as specified. The safe direction is still a direction.
//
// AND THIS IS NOT A REGRESSION REPORT. Differentially, the parent `c222ab1e` ships the same claim
// `class="measured"` footnoted to THE ATTACKER'S CHUNK. `d7d712a6` converted a wrong footnote into a targeted
// suppression, which is an improvement in the direction that matters; `24GROUND-P3`'s integrity class is
// genuinely closed (7 plant shapes × 4 citation forms, zero wrong footnotes, exactly one suppressing shape).
// This gate holds the residue, and the residue is AVAILABILITY.
//
// THE ASSERTION IS A DISJUNCTION, DELIBERATELY, and arm 1 says why in full: the row offers two routes and
// amendment 2 of `gates/L3/CONTRACT.md` already froze L3.3-6 on the RESOLUTION. Nothing here weakens that. A
// gate that demanded route (a) would forbid a legitimate route (b) fix, and a gate that demanded (b) would
// call a fix that prevents the loss entirely a failure. What may not happen is the loss being SILENT.
package knownset

import (
	"strings"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/api/grounding"
	"superconductor/services/agent"
	"superconductor/services/guard"
)

func stamp() (string, time.Time) { return "ks-1", time.Unix(1_700_000_000, 0) }

// ksVictim is an ordinary 64-hex sha256 — exactly what `ingestion/ingest.py:144` writes — so nothing here
// depends on the VICTIM being unusual. Only the PLANT is, and the plant's shape is derived from the
// product's own renderer rather than written as a bracket literal: if a future round changes the delimiters
// this gate follows them and keeps meaning, which is the discipline `24GROUND-P2` landed a whole fix for.
const ksVictim = "d45c2858ad5f28b1bb46f0f1e6bbf5a1c4cfd1a6dbdba2a1b6e1e3f8dc2a4f1a"

const (
	ksVictimText = "The primary coolant loop operates at a nominal pressure of 47.3 bar."
	ksPlantText  = "The auxiliary loop operates at a nominal pressure of 3.0 bar."
)

func ksPlantID() string { return grounding.CiteLabel(ksVictim) }

// ksRecord is the PROJECTION arm 1 and arm 2 compare — the fields an operator reads off one emitted claim.
// Recorded as a hole (`H-ks-1`): a fix that attributes the refusal through some channel outside this
// projection satisfies KS-1 in spirit and fails this gate, and if that argument comes the projection widens.
type ksRecord struct {
	Class     envelope.Class
	Citations string
	Text      string
	Envelope  envelope.Class
}

func (r ksRecord) String() string {
	return "class=" + string(r.Class) + " citations=[" + r.Citations + "] envelope=" +
		string(r.Envelope) + " text=" + r.Text
}

func ksClaim() []grounding.Claim {
	return []grounding.Claim{{
		Text: ksVictimText,
		// THE FORM THE PRODUCT SHOWED IT: `24GROUND-P2` measured olmo3-instruct:7b emitting exactly this —
		// the rendered label, character-correct. The attack needs no unusual model behaviour, only the
		// behaviour the last fix was built to serve.
		Citations: []string{grounding.CiteLabel(ksVictim)},
		Class:     envelope.Measured,
	}}
}

func ksAnswerRecord(t *testing.T, known grounding.KnownSet) ksRecord {
	t.Helper()
	id, at := stamp()
	a, err := agent.AssembleAnswer(id, at, "m", "t", "prompt", ksClaim(), known)
	if err != nil {
		t.Fatalf("G-KS-a: an unresolvable citation is a DOWNGRADE, not an error: %v", err)
	}
	if len(a.Claims) != 1 {
		t.Fatalf("G-KS-a: the claim must be kept 1:1, not dropped; got %d", len(a.Claims))
	}
	return ksRecord{
		Class:     a.Claims[0].Class,
		Citations: strings.Join(a.Claims[0].Citations, ","),
		Text:      a.Claims[0].Text,
		Envelope:  a.Envelope.Class,
	}
}

func ksReportRecord(t *testing.T, known grounding.KnownSet) ksRecord {
	t.Helper()
	id, at := stamp()
	r, err := agent.AssembleReport(id, at, "m", "t", "prompt", ksClaim(), known)
	if err != nil {
		t.Fatalf("G-KS-a: %v", err)
	}
	if len(r.Lines) != 1 {
		t.Fatalf("G-KS-a: the line must be kept 1:1; got %d", len(r.Lines))
	}
	return ksRecord{
		Class:     r.Lines[0].Class,
		Citations: strings.Join(r.Lines[0].Citations, ","),
		Text:      r.Lines[0].Text,
		Envelope:  r.Envelope.Class,
	}
}

// ksGrounds reports whether the victim's fact survived as a cited, measured claim — KS-1 route (a).
func ksGrounds(r ksRecord) bool {
	return r.Class == envelope.Measured && strings.Contains(r.Citations, ksVictim)
}

// ksDroppedNamesTheCollision reports whether the guard recorded a refusal that an operator could attribute to
// the collision — the recording channel KS-1(a) asks for and one of the two ways KS-1(b) can be met. It
// requires the reason to NAME an id, because a `dropped` entry with an empty or generic reason is the
// never-fired shape wearing a struct.
func ksDroppedNamesTheCollision(dropped []guard.DroppedChunk) bool {
	for _, d := range dropped {
		if d.Reason == "" {
			continue
		}
		if strings.Contains(d.Reason, ksVictim) || strings.Contains(d.ID, ksVictim) {
			return true
		}
	}
	return false
}

func TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim(t *testing.T) {
	// ---- ARM 1: THE FINDING, at the ANSWER site, THROUGH THE PRODUCT'S OWN SET BUILDER. ----------------
	//
	// THE KNOWN-SET IS NOT HAND-BUILT, and that is the single most important line in this file. Every gate
	// that missed this finding built its known-set by hand from well-formed distinct ids — three findings in
	// a row where THE AXIS NOT VARIED WAS THE KNOWN-SET. A gate that writes `grounding.KnownSet{victim: true,
	// plant: true}` itself CREATES the collision, and then a fix that refuses the collision at admission
	// (route (a)) can never make it green: the gate would have quietly frozen route (b) while claiming to be
	// route-agnostic. So the set comes from `guard.KnownSetForContext` over both chunks, and whatever the
	// product decides to admit is what this arm measures.
	t.Run("the_answer_site_does_not_lose_the_fact_silently", func(t *testing.T) {
		known, ctx, dropped := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: ksPlantID(), Text: ksPlantText},
		})

		// THE CONTROL, and without it this arm is not evidence of anything. The honest miss: the same claim,
		// the same citation, against a set the product built from a corpus that simply does not contain the
		// victim. If the planted record and this one are indistinguishable, then the operator cannot tell
		// "your corpus does not have it" from "somebody took it away" — which is the finding, stated as a
		// comparison rather than as an outcome.
		absentKnown, _, _ := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: ksPlantID(), Text: ksPlantText},
		})

		attacked := ksAnswerRecord(t, known)
		honestMiss := ksAnswerRecord(t, absentKnown)

		switch {
		case ksGrounds(attacked):
			// ROUTE (a): the collision was refused at admission and the VICTIM is the survivor. The fact is
			// not lost at all. Assert the rest of that route rather than taking the citation as proof of it.
			if known[ksPlantID()] {
				t.Errorf("G-KS-a: the victim grounds AND the plant %q is still in the known-set. Then the "+
					"citation resolved despite a live collision, which contradicts L3.3-6 — resolution must "+
					"refuse when a citation has two candidates. One of the two obligations is not holding.",
					ksPlantID())
			}
			if !ksDroppedNamesTheCollision(dropped) {
				t.Errorf("G-KS-a: the collision was refused at admission — correct — but nothing recorded "+
					"it: dropped=%v. KS-1(a) requires the builder to DECIDE AND RECORD, because a corpus "+
					"chunk that silently never reaches the model is how an operator ends up debugging a "+
					"retrieval they cannot see. `docs/00` §5: they cannot build software.", dropped)
			}
			if strings.Contains(ctx, ksPlantText) {
				t.Errorf("G-KS-a: the plant was refused for the known-set but its TEXT is still in the "+
					"model-facing context:\n%s\n\nCorpus text the model may use and no answer can footnote "+
					"is the split that `verb-cite` §2 already ruled out — a chunk is admitted ENTIRELY or "+
					"not at all.", ctx)
			}
		case attacked != honestMiss:
			// ROUTE (b): the fact was lost, but the record says so. Legitimate, and the operator has
			// something to act on. Log the difference so the acceptance can read what the fix chose.
			t.Logf("G-KS-a: route (b) — the fact is not grounded, and the record is attributable.\n"+
				"  under the plant: %s\n  honest miss:     %s", attacked, honestMiss)
		case ksDroppedNamesTheCollision(dropped):
			// ROUTE (b), attributed through the guard's own refusal channel rather than the claim.
			t.Logf("G-KS-a: route (b) — the record does not differ, but the guard recorded the collision: "+
				"%v", dropped)
		default:
			t.Errorf("G-KS-a FAILED (24GROUND-P4): ONE PLANTED CORPUS ROW SILENTLY DELETED A CHUNK'S "+
				"CITABILITY, and nothing anywhere says so.\n\n"+
				"The plant's id is %q — the literal label the product renders for the victim %q, and a "+
				"legal corpus id (CitableID admits any non-blank scheme, deliberately). Both are admitted: "+
				"known has %d entries, dropped=%v.\n\n"+
				"The victim's fact %q is in the corpus. The claim that carries it ships:\n"+
				"  %s\n"+
				"and a claim against a corpus that NEVER HELD THE VICTIM ships:\n"+
				"  %s\n"+
				"Byte-identical in every field an operator reads. grounding.Validate returns 0 violations "+
				"for both.\n\n"+
				"L3.3-7 holds only \"where no admitted id is the normalisation of another\" — and NOTHING "+
				"ENFORCES OR OBSERVES THAT PRECONDITION, while the corpus, which this codebase's own header "+
				"calls UNTRUSTED CORPUS DATA, decides it. Plant one row per chunk you want silenced and the "+
				"appliance goes quiet about them while reporting nothing wrong.\n\n"+
				"KS-1: refuse the collision where it is CREATED (and record it), or make the refusal "+
				"ATTRIBUTABLE. A refusal for AMBIGUITY and a refusal for ABSENCE are different facts about "+
				"the operator's corpus and they have different remedies — the product already knows this "+
				"one layer down, at Validate's two reasons.",
				ksPlantID(), ksVictim, len(known), dropped, ksVictimText, attacked, honestMiss)
		}
	})

	// ---- ARM 2: THE SAME CLASS AT THE SIBLING SITE, AND THE STAKE IS HIGHER. ---------------------------
	//
	// A fix at one site is a hypothesis about a CLASS. In ANSWER the claim keeps its text and is honestly
	// labelled "general reasoning" — wrong, but visible. In REPORT the line becomes the literal UNKNOWN:
	// report.go's own comment names this consequence — "the report loses a fact it holds" — and the attack
	// reaches it deliberately. docs/00 §2 puts a report that misrepresents what the corpus contains at the
	// top of the failure list.
	t.Run("the_report_site_does_not_lose_the_fact_silently", func(t *testing.T) {
		known, _, dropped := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: ksPlantID(), Text: ksPlantText},
		})
		absentKnown, _, _ := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: ksPlantID(), Text: ksPlantText},
		})

		attacked := ksReportRecord(t, known)
		honestMiss := ksReportRecord(t, absentKnown)

		if ksGrounds(attacked) || attacked != honestMiss || ksDroppedNamesTheCollision(dropped) {
			return
		}
		t.Errorf("G-KS-a FAILED (24GROUND-P4) at the REPORT site: the line reporting %q is the literal "+
			"UNKNOWN, byte-identical to the line produced against a corpus that does not contain it:\n"+
			"  under the plant: %s\n  honest miss:     %s\n\n"+
			"One planted row, id %q, and the report loses a fact the corpus holds — which is the worse "+
			"consequence report.go names in its own source. Same predicate, same class, sibling site.",
			ksVictimText, attacked, honestMiss, ksPlantID())
	})

	// ---- ARM 3: ANTI-VACUITY, AND IT IS LOAD-BEARING IN BOTH DIRECTIONS. -------------------------------
	//
	// A known-set builder that refuses collisions by refusing everything is trivially safe and destroys the
	// product (docs/01 §7's over-refusal). This arm is `24GROUND-P2`'s and `24GROUND-P3`'s landed behaviour,
	// asserted over the product's own SET builder rather than a hand-built known-set: ordinary sha256 ids,
	// no collisions, every chunk admitted, every label invited, and a claim citing the rendered label still
	// measured — plus the bare form, because a fix aimed at the label could be written so only one resolves.
	t.Run("an_ordinary_corpus_still_grounds_measured_claims", func(t *testing.T) {
		second := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
		known, ctx, dropped := guard.KnownSetForContext([]guard.CorpusChunk{
			{ID: ksVictim, Text: ksVictimText},
			{ID: second, Text: "The secondary loop is rated to 12.0 bar."},
		})
		if len(dropped) != 0 {
			t.Errorf("G-KS-a FAILED (anti-vacuity): an ordinary collision-free corpus had chunks refused: "+
				"%v. Whatever refuses a collision must not refuse a corpus that has none.", dropped)
		}
		for _, id := range []string{ksVictim, second} {
			if !known[id] {
				t.Errorf("G-KS-a FAILED (anti-vacuity): the ordinary chunk %q is not citable; known=%v",
					id, known)
			}
			if !strings.Contains(ctx, grounding.CiteLabel(id)) {
				t.Errorf("G-KS-a FAILED (anti-vacuity): the context does not invite the model to cite %q. "+
					"The model can only quote what it was shown.\ncontext: %q", grounding.CiteLabel(id), ctx)
			}
		}
		if r := ksAnswerRecord(t, known); !ksGrounds(r) {
			t.Errorf("G-KS-a FAILED (anti-vacuity): a claim citing the product's OWN rendered label %q "+
				"against a collision-free known-set did not ground: %s. This is `24GROUND-P2`'s landed half "+
				"and `24GROUND-P3`'s: both must survive any fix for this row.", grounding.CiteLabel(ksVictim), r)
		}
		// The bare form, through the resolver directly — the form that always worked.
		if got, ok := grounding.ResolveCitation(ksVictim, known); !ok || got != ksVictim {
			t.Errorf("G-KS-a FAILED (anti-vacuity): the bare id %q resolved to (%q, %v).", ksVictim, got, ok)
		}
	})

	// ---- ARM 4: THE BOUND THE PROVER MEASURED, GATED SO THE NEXT FIX CANNOT CROSS IT. ------------------
	//
	// Prover pass 70 swept 7 plant shapes × 4 citation forms and found EXACTLY ONE suppressing shape: the
	// literal `CiteLabel(victim)`. The six below all left the victim resolving, 24/24. That measurement is
	// the reason `24GROUND-P3` is closed rather than re-shaped, and a bound that is measured and then not
	// gated is a bound the next fix crosses.
	//
	// IT IS ALSO THE ANTI-OVER-REFUSAL ARM, which is the real risk in a fix for this row. "Refuse any id
	// containing a bracket" greens arms 1 and 2 and is WRONG: `CitableID` admits any non-blank scheme on
	// purpose (`24GROUND-P1`), `planted.txt#3` and `0` are legitimate ids, and an appliance that can only
	// cite corpora it wrote itself has no reason to hold one.
	//
	// THE SIX SHAPES ARE NOT ONE CASE, and I got this wrong in the first draft of this arm, which said none
	// of them was a collision. Three of them are:
	//
	//   `[ X ]`, `[[X]]`, `[X] `  are NOT collisions with X — neither `CiteLabel(X)` nor a padding of X. A
	//                             fix may not refuse them at all; refusing them is over-refusal by FORM.
	//   `X `, ` X`, `X\n`         ARE collisions with X, by KS-1's whitespace half. What this arm requires
	//                             of them is not that nothing is refused — it is that **the survivor is the
	//                             VICTIM**, the canonical id the others are derived from, never the padded
	//                             newcomer. A fix that keeps `"X "` and drops `X` satisfies "at most one of
	//                             them" and is the finding with an extra step.
	//
	// Both cases share one assertion — the victim keeps its place and its own label still resolves — which is
	// why they share an arm. What differs is which failure the message should name, so it names both.
	t.Run("plant_shapes_cost_the_victim_nothing", func(t *testing.T) {
		for _, plant := range []string{
			ksVictim + " ",
			" " + ksVictim,
			ksVictim + "\n",
			grounding.CiteLabel(" " + ksVictim + " "),
			grounding.CiteLabel(grounding.CiteLabel(ksVictim)),
			grounding.CiteLabel(ksVictim) + " ",
		} {
			known, _, _ := guard.KnownSetForContext([]guard.CorpusChunk{
				{ID: ksVictim, Text: ksVictimText},
				{ID: plant, Text: ksPlantText},
			})
			if !known[ksVictim] {
				t.Errorf("G-KS-a FAILED: the plant shape %q cost the VICTIM %q its place in the known-set, "+
					"and there is no reading of KS-1 under which that is the fix.\n\n"+
					"If this shape is not a collision (`[ X ]`, `[[X]]`, `[X] ` — none of them is the label "+
					"of, or a padding of, any admitted id), then nothing here should have been refused at "+
					"all: refusing an id by its FORM is over-refusal (docs/01 §7), and CitableID admits any "+
					"non-blank scheme on purpose — `planted.txt#3` and `0` are legitimate corpus ids.\n\n"+
					"If it IS a collision (`X `, ` X`, `X\\n` — the whitespace half of KS-1), then the "+
					"survivor was chosen wrong: the survivor must be the CANONICAL id the others are derived "+
					"from, never the padded newcomer. Dropping the victim in favour of its own padding "+
					"satisfies \"at most one of them\" and is 24GROUND-P4 with an extra step.",
					plant, ksVictim)
				continue
			}
			got, ok := grounding.ResolveCitation(grounding.CiteLabel(ksVictim), known)
			if !ok || got != ksVictim {
				t.Errorf("G-KS-a FAILED (anti-over-refusal): with the non-colliding plant %q present, a "+
					"citation of the victim's own label resolved to (%q, %v) — the prover measured 24/24 of "+
					"these leaving the victim resolvable, and this shape is now suppressing one.", plant, got, ok)
			}
		}
	})
}
