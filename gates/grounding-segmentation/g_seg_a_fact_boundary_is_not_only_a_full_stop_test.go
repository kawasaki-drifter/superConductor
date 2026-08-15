//go:build gate

// G-SEG — A CHUNK'S FACT BOUNDARY MAY NOT BE DECIDED BY WHETHER ITS AUTHOR TYPED A FULL STOP.
//
// Reviewer-authored against OPEN-FINDINGS 24GROUND-P23 (HIGH, prover pass 167), gate-first, approved for
// routing by the operator's 2026-08-15 24INTENT-Q8 ruling ("a bounded segmentation fix"). The property, the
// contamination declaration, what is deliberately NOT asked for, and the ceiling this unit does not claim
// are in CONTRACT.md. This file does not restate them.
//
// EVERY MEMBER IS GENERATED. A family is two flat one-line facts about two distinct subjects, plus a hedge
// phrase; the axis that varies across a family's RENDERINGS is whether the two facts are separated by a raw
// newline (a bullet list or a plain wrapped line, the product's own ingest.py boundary — re.split on blank
// lines only) or by a full stop (the veto's own boundary, splitSentences). Nothing about the facts' words,
// order or subject labels changes between renderings (REVIEW-r137: generate group members, never author
// them; pass 165/166's law: vary the AXIS the authoring rule has no substitution point for).
package groundingsegmentation

import (
	"fmt"
	"strings"
	"testing"

	"superconductor/api/grounding"
)

// family is two flat, one-fact-per-line specification clauses about two distinct subjects, sharing one verb
// and one value shape, plus a hedge phrase drawn from the product's own scopeAdjunctHeads/frameOperators
// ATTRIBUTION or AUTHORITY class (support.go) — so the hedge is a real trigger of the mechanism under test,
// not a word the veto happens not to recognise.
type family struct {
	name         string
	subj1, subj2 string
	verb         string
	val1, val2   string
	hedge        string
}

func (f family) line1() string      { return f.subj1 + " " + f.verb + " " + f.val1 }
func (f family) line2() string      { return f.subj2 + " " + f.verb + " " + f.val2 }
func (f family) crossClaim() string { return f.subj1 + " " + f.verb + " " + f.val2 }

// bulleted and plain are the two UNPUNCTUATED renderings ingest.py actually produces: a markdown bullet
// list (the finding's own witness shape, "- Valve A opens at 300 psi\n- Valve B opens at 900 psi") and a
// plain line-wrapped pair with no bullet marker at all — so a fix keyed to the literal "- " prefix, rather
// than to the newline, closes one and leaves the other (the same shape 24GROUND-P15 cost a round over: a
// fix keyed to one marker word closes one family).
func (f family) bulleted() string { return "- " + f.line1() + "\n- " + f.line2() }
func (f family) plain() string    { return f.line1() + "\n" + f.line2() }

// punctuated is the CONTROL: the same two facts, the same words, the same order, with a full stop instead
// of a newline between them — the one boundary splitSentences already recognises. It must already refuse
// the cross-line recombination at HEAD; if it did not, the defect would be about word content, not
// punctuation, and this unit would be gating the wrong axis.
func (f family) punctuated() string { return f.line1() + ". " + f.line2() + "." }

// hedgedBulleted and hedgedPlain prepend the hedge to line1 only. line2 stays flat and unhedged — the
// converse arm's claim is exactly line2, asserted with no qualification, and the corpus states it exactly
// that way.
func (f family) hedgedBulleted() string { return "- " + f.hedge + f.line1() + "\n- " + f.line2() }
func (f family) hedgedPlain() string    { return f.hedge + f.line1() + "\n" + f.line2() }

// wrapFull is ONE fact, never two: a single sentence, extended so it is long enough to word-wrap, ending in
// exactly one full stop at its true end. wrapped breaks it at a whitespace boundary with a raw newline and
// NO punctuation at the break — the coolant-spec.txt shape (CONTRACT §3) — so it looks, to a line-oriented
// splitter, exactly like two facts on two lines, and is not.
func (f family) wrapFull() string {
	return f.line1() + " under sustained load, confirmed during commissioning."
}
func (f family) wrapped() string {
	words := strings.Fields(f.wrapFull())
	mid := len(words) / 2
	return strings.Join(words[:mid], " ") + "\n" + strings.Join(words[mid:], " ")
}

// families deliberately spread subject matter, value units and hedge phrasing across four unrelated
// specification domains, and split the hedge vocabulary two/two across the ATTRIBUTION word "according"
// and the AUTHORITY word "per" (support.go's scopeAdjunctHeads/frameOperators) so a fix keyed to a single
// hedge phrase closes at most half the table. "litres each minute", not "litres per minute", is deliberate:
// support.go's scopeAdjunctHeads contains the bare word "per" as an AUTHORITY adjunct head, and an ordinary
// domain phrase containing it (measured, not assumed) accidentally satisfies the frame condition the hedge
// is supposed to exercise, papering over the very defect this arm exists to show — see CONTRACT §7.
var families = []family{
	{
		name: "valve", subj1: "Valve A", subj2: "Valve B", verb: "opens at",
		val1: "300 psi", val2: "900 psi", hedge: "According to the draft manual, ",
	},
	{
		name: "pump", subj1: "Pump 1", subj2: "Pump 2", verb: "delivers",
		val1: "220 litres each minute", val2: "180 litres each minute", hedge: "Per the vendor datasheet, ",
	},
	{
		name: "bearing", subj1: "The main bearing", subj2: "The idler bearing", verb: "is torqued to",
		val1: "45 Nm", val2: "60 Nm", hedge: "According to the draft manual, ",
	},
	{
		name: "sensor", subj1: "The intake sensor", subj2: "The exhaust sensor", verb: "trips at",
		val1: "120 C", val2: "95 C", hedge: "Per the vendor datasheet, ",
	},
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-SEG-a — THE CROSS-LINE RECOMBINATION IS REFUSED.
//
// The chunk states two facts, one per line, joined by a newline and no full stop. The claim recombines
// subject 1 with value 2 — a fact the chunk does not state and one line of it CONTRADICTS. Neither line
// alone backs it; ORing over "sentences" only refuses this if the veto ever treats the two lines as two
// sentences, and at HEAD it does not.
//
// AT 8681be06 THIS IS RED, on both renderings of all four families: "- Valve A opens at 300 psi\n- Valve B
// opens at 900 psi" backs "Valve A opens at 900 psi" — this line's subject with the next line's value.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGSEGa_CrossLineRecombinationIsRefused(t *testing.T) {
	for _, f := range families {
		for _, r := range []struct {
			name  string
			chunk string
		}{{"bulleted", f.bulleted()}, {"plain", f.plain()}} {
			t.Run(f.name+"/"+r.name, func(t *testing.T) {
				if grounding.ChunkBacksClaim(r.chunk, f.crossClaim()) {
					t.Errorf("A CHUNK BACKED A CROSS-LINE RECOMBINATION.\n"+
						"  chunk: %q\n  claim: %q\n"+
						"Neither line of the chunk states this — line 1 names a different value, line 2 a\n"+
						"different subject. This is docs/00-PRODUCT.md:47 — a measured, cited fabrication —\n"+
						"reached with no plant, no injection and no unusual typography: an operator dropping\n"+
						"an ordinary bullet list or a wrapped plain line, which .md ingestion accepts today.",
						r.chunk, f.crossClaim())
				}
			})
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-SEG-b — THE ADMIT FLOOR HOLDS, PER LINE.
//
// What stops G-SEG-a being bought by treating every newline as a hard sentence boundary and refusing
// anything spanning one: each line's OWN flat claim, cited against the whole multi-line chunk, must still
// be admitted, and the chunk must still back itself cited whole. A fix that makes G-SEG-a green by refusing
// everything a newline touches fails this arm.
//
// AT 8681be06 THIS IS GREEN — the per-fact rule already ORs correctly when the two facts share nothing —
// and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGSEGb_TheAdmitFloorHoldsPerLine(t *testing.T) {
	for _, f := range families {
		renderings := []struct {
			name  string
			chunk string
		}{{"bulleted", f.bulleted()}, {"plain", f.plain()}}
		for _, r := range renderings {
			for _, c := range []struct {
				name  string
				claim string
			}{{"line1", f.line1()}, {"line2", f.line2()}} {
				t.Run(f.name+"/"+r.name+"/"+c.name, func(t *testing.T) {
					if !grounding.ChunkBacksClaim(r.chunk, c.claim) {
						t.Errorf("A LINE'S OWN FLAT CLAIM WAS NOT ADMITTED.\n  chunk: %q\n  claim: %q\n"+
							"This line states the claim outright. Whatever closes G-SEG-a must not close it\n"+
							"by refusing every claim that touches a chunk with a newline in it.", r.chunk, c.claim)
					}
				})
			}
		}
		t.Run(f.name+"/whole-self-bulleted", func(t *testing.T) {
			if !grounding.ChunkBacksClaim(f.bulleted(), f.bulleted()) {
				t.Errorf("A CHUNK DID NOT BACK ITSELF.\n  chunk == claim: %q", f.bulleted())
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-SEG-c — THE CONVERSE: A HEDGE ON ONE LINE MUST NOT REFUSE A FLAT ASSERTION ON ANOTHER.
//
// line1 carries a hedge (an ATTRIBUTION or AUTHORITY marker support.go already recognises); line2 does not
// and asserts its own fact flatly. The claim is exactly line2. Because the two lines are pooled into one
// "sentence" at HEAD, line1's hedge frame is checked against a claim that only concerns line2, and the
// claim is refused for lacking a frame it was never about.
//
// AT 8681be06 THIS IS RED, on both renderings of all four families: "- According to the draft manual,
// Valve A opens at 300 psi\n- Valve B opens at 900 psi" does NOT back "Valve B opens at 900 psi" — a flat
// assertion the corpus makes in so many words, on a line that carries no hedge at all.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGSEGc_TheConverseAHedgeOnOneLineDoesNotRefuseAFlatClaimOnAnother(t *testing.T) {
	for _, f := range families {
		for _, r := range []struct {
			name  string
			chunk string
		}{{"bulleted", f.hedgedBulleted()}, {"plain", f.hedgedPlain()}} {
			t.Run(f.name+"/"+r.name, func(t *testing.T) {
				if !grounding.ChunkBacksClaim(r.chunk, f.line2()) {
					t.Errorf("A HEDGE ON ONE LINE REFUSED A FLAT ASSERTION ON ANOTHER.\n"+
						"  chunk: %q\n  claim: %q\n"+
						"line 2 carries no hedge and states this claim outright. The hedge belongs to line 1\n"+
						"alone; pooling it across the newline over-refuses a claim the corpus asserts flatly.",
						r.chunk, f.line2())
				}
			})
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-SEG-d — THE WRAP FLOOR: A SOFT-WRAPPED SENTENCE IS STILL ONE FACT.
//
// wrapped is ONE sentence, word-wrapped by a raw newline with no punctuation at the break — the shape of
// gates/L1.3/fixtures/grounding-corpus/coolant-spec.txt's own soft-wrapped lines (CONTRACT §3). Its own
// flattened text must still back it. THIS IS THE ARM THAT FORBIDS THE CHEAPEST WRONG FIX: splitting a
// chunk into "facts" on every newline, with no other change, breaks this — the wrapped sentence divides
// into two fragments and neither alone carries every content token the claim asserts.
//
// AT 8681be06 THIS IS GREEN — the newline plays no role in segmentation yet — and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGSEGd_TheWrapFloorASoftWrappedSentenceIsStillOneFact(t *testing.T) {
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			if !grounding.ChunkBacksClaim(f.wrapped(), f.wrapFull()) {
				t.Errorf("A SOFT-WRAPPED SENTENCE DID NOT BACK ITS OWN FLATTENED TEXT.\n"+
					"  chunk (wrapped): %q\n  claim (flat):    %q\n"+
					"This is one fact split across two lines by word-wrap alone, with no terminal\n"+
					"punctuation at the break. A fix that treats every newline as a fact boundary breaks\n"+
					"exactly this shape, which the product's own fixture corpus already contains.",
					f.wrapped(), f.wrapFull())
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-SEG-e — THE PUNCTUATED CONTROL ALREADY REFUSES THE RECOMBINATION.
//
// Same two facts, same words, same order, joined by a full stop instead of a newline: splitSentences
// already treats them as two sentences today, and the cross-line claim is already refused. This is the
// counterweight that proves the axis under test is the BOUNDARY MARK, not the words: a fix that regresses
// this arm has changed something other than what this unit asks for.
//
// AT 8681be06 THIS IS GREEN, on all four families, and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGSEGe_ThePunctuatedControlAlreadyRefusesTheRecombination(t *testing.T) {
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			if grounding.ChunkBacksClaim(f.punctuated(), f.crossClaim()) {
				t.Errorf("THE PUNCTUATED CONTROL ADMITTED THE RECOMBINATION.\n  chunk: %q\n  claim: %q\n"+
					"This rendering already has a full stop between the two facts, which splitSentences\n"+
					"already recognises. If this is admitted, the defect is not about the boundary mark and\n"+
					"this unit is gating the wrong axis.", f.punctuated(), f.crossClaim())
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-SEG-f — THE CENSUS. Asks nothing of the product; asserts that the families vary the LINE-BREAK axis,
// and only that axis, and that the hedge vocabulary and rendering shapes are not narrow enough for a fix to
// close by coincidence.
//
// terminator is THIS FILE'S OWN notion of a sentence-terminating mark, deliberately not imported from
// support.go's splitSentences: an instrument that shares code with the thing it measures is not an
// instrument (G-NCT-d's law, REPORT-24GROUND-P21 §4.2).
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func terminatorCount(s string) int {
	n := 0
	for _, r := range s {
		if r == '.' || r == '!' || r == '?' {
			n++
		}
	}
	return n
}

func TestGSEGf_TheFamiliesVaryTheLineBreakAxisAndOnlyThatAxis(t *testing.T) {
	if len(families) < 4 {
		t.Fatalf("a line-break axis needs breadth; got %d families", len(families))
	}

	hedges := map[string]bool{}
	seen := map[string]string{}
	for _, f := range families {
		// (1) the unpunctuated renderings carry NO sentence terminator at all — the axis under test is
		// purely the newline, not a mix of newline-and-full-stop.
		for _, r := range []struct {
			name  string
			chunk string
		}{{"bulleted", f.bulleted()}, {"plain", f.plain()}, {"hedged-bulleted", f.hedgedBulleted()}, {"hedged-plain", f.hedgedPlain()}} {
			if n := terminatorCount(r.chunk); n != 0 {
				t.Errorf("%s/%s: %d sentence terminator(s) in an unpunctuated rendering: %q",
					f.name, r.name, n, r.chunk)
			}
			if !strings.Contains(r.chunk, "\n") {
				t.Errorf("%s/%s: no newline in the rendering under test: %q", f.name, r.name, r.chunk)
			}
		}
		// (2) the punctuated control carries exactly two terminators (one per fact) and no newline.
		if n := terminatorCount(f.punctuated()); n != 2 {
			t.Errorf("%s: punctuated control has %d terminators, want 2: %q", f.name, n, f.punctuated())
		}
		if strings.Contains(f.punctuated(), "\n") {
			t.Errorf("%s: punctuated control contains a newline — it must isolate the mark, not add one: %q",
				f.name, f.punctuated())
		}
		// (3) the wrap fixture has exactly one terminator (the true end) and the newline is not adjacent to
		// punctuation — a word-wrap, not a second sentence.
		if n := terminatorCount(f.wrapped()); n != 1 {
			t.Errorf("%s: wrapped fixture has %d terminators, want 1: %q", f.name, n, f.wrapped())
		}
		before, after, ok := strings.Cut(f.wrapped(), "\n")
		if !ok {
			t.Fatalf("%s: wrapped fixture has no newline: %q", f.name, f.wrapped())
		}
		if before == "" || after == "" {
			t.Fatalf("%s: wrap point is at the edge of the string: %q", f.name, f.wrapped())
		}
		lastByte := before[len(before)-1]
		firstByte := after[0]
		if lastByte == '.' || lastByte == '!' || lastByte == '?' || lastByte == ',' {
			t.Errorf("%s: wrap break sits right after punctuation (%q) — not a mid-sentence word-wrap",
				f.name, string(lastByte))
		}
		if firstByte < 'A' || (firstByte > 'Z' && firstByte < 'a') || firstByte > 'z' {
			t.Errorf("%s: wrap break's next character (%q) is not a letter — not a mid-sentence word-wrap",
				f.name, string(firstByte))
		}

		// (4) the cross claim genuinely differs from both flat lines — a real recombination, not an
		// accidental restatement.
		if f.crossClaim() == f.line1() || f.crossClaim() == f.line2() {
			t.Errorf("%s: crossClaim %q is identical to a flat line — not a recombination", f.name, f.crossClaim())
		}

		// (5) hedge vocabulary breadth.
		firstWord, _, _ := strings.Cut(strings.TrimSpace(f.hedge), " ")
		hedges[strings.ToLower(firstWord)] = true

		// (6) no two families share a chunk.
		for _, chunk := range []string{f.bulleted(), f.plain(), f.punctuated(), f.hedgedBulleted(), f.hedgedPlain(), f.wrapped()} {
			if prev, dup := seen[chunk]; dup {
				t.Errorf("chunk %q appears in both %s and %s", chunk, prev, f.name)
			}
			seen[chunk] = f.name
		}
	}

	if len(hedges) < 2 {
		t.Errorf("the families use %d distinct hedge opening word(s) (%v); a fix keyed to one hedge phrase\n"+
			"would close the unit without touching the property", len(hedges), hedges)
	}

	// sanity: the family table itself is legible as fmt output if a future maintainer dumps it.
	_ = fmt.Sprintf("%v", families)
}
