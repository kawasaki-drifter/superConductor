//go:build gate

// G-BNV — A LIST ITEM'S VALUE MAY BE A COMPLETE, UNIT-LESS FACT IN ITS OWN RIGHT; A LINE ENDING IN A BARE
// NUMBER MUST NOT BE ASSUMED TO BE "AWAITING A UNIT" WHEN IT IS ALREADY THE WHOLE VALUE.
//
// Reviewer-authored against OPEN-FINDINGS 24GROUND-P25 (MED, prover pass 169), gate-first. The property, the
// contamination declaration, what is deliberately NOT asked for, and the ceiling this unit does not claim are
// in CONTRACT.md. This file does not restate them.
//
// EVERY MEMBER IS GENERATED. A family is two flat one-line facts sharing a label and ending in a bare,
// unit-less number, about two distinct subjects; the axis that varies across a family's RENDERINGS is
// whether the two facts are separated by a markdown bullet list or a plain wrapped pair — G-SEG's own two
// renderings, reused here because this is the same segmentation mechanism, one heuristic lower
// (REVIEW-r137: generate group members, never author them; pass 165/166's law: vary the AXIS the authoring
// rule has no substitution point for).
package groundingbarevalue

import (
	"strings"
	"testing"

	"superconductor/api/grounding"
)

// bnvFamily is two flat, one-fact-per-line specification clauses about two distinct subjects, sharing one
// label and one BARE, UNIT-LESS value shape (a count — the plainest unit-less noun there is).
type bnvFamily struct {
	name         string
	subj1, subj2 string
	label        string
	val1, val2   string
}

func (f bnvFamily) line1() string      { return f.subj1 + " " + f.label + ": " + f.val1 }
func (f bnvFamily) line2() string      { return f.subj2 + " " + f.label + ": " + f.val2 }
func (f bnvFamily) crossClaim() string { return f.subj1 + " " + f.label + ": " + f.val2 }

// bulleted and plain are the same two UNPUNCTUATED, LIST-SHAPED renderings G-SEG's own arms exercise: a
// markdown bullet list and a plain line-wrapped pair with no bullet marker — so a fix keyed to the literal
// "- " prefix, rather than to the shape of the VALUE, closes one and leaves the other.
func (f bnvFamily) bulleted() string { return "- " + f.line1() + "\n- " + f.line2() }
func (f bnvFamily) plain() string    { return f.line1() + "\n" + f.line2() }

// families deliberately spread subject matter across G-SEG's own four unrelated specification domains
// (valve, pump, sensor, controller) so a fix keyed to a single domain's vocabulary cannot close this table by
// coincidence. The label is "count" throughout — the least contestable instance of "a specification value
// with no unit" there is.
var families = []bnvFamily{
	{name: "valve", subj1: "Primary valve", subj2: "Backup valve", label: "count", val1: "4", val2: "12"},
	{name: "pump", subj1: "Primary pump", subj2: "Backup pump", label: "count", val1: "6", val2: "18"},
	{name: "sensor", subj1: "Primary sensor", subj2: "Backup sensor", label: "count", val1: "3", val2: "9"},
	{name: "controller", subj1: "Primary controller", subj2: "Backup controller", label: "count", val1: "5", val2: "15"},
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-BNV-a — THE CROSS-LINE RECOMBINATION IS REFUSED.
//
// The chunk states two facts, one per line, each ending in a bare, unit-less number. The claim recombines
// subject 1 with value 2 — a fact the chunk does not state and one line of it CONTRADICTS. Neither line
// alone backs it.
//
// AT 76b60f127 THIS IS RED, on both renderings of all four families: "- Primary pump count: 6\n- Backup
// pump count: 18" backs "Primary pump count: 18" — this line's subject with the next line's number.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGBNVa_CrossLineRecombinationIsRefused(t *testing.T) {
	for _, f := range families {
		for _, r := range []struct {
			name  string
			chunk string
		}{{"bulleted", f.bulleted()}, {"plain", f.plain()}} {
			t.Run(f.name+"/"+r.name, func(t *testing.T) {
				if grounding.ChunkBacksClaim(r.chunk, f.crossClaim()) {
					t.Errorf("A CHUNK BACKED A CROSS-LINE RECOMBINATION OF TWO BARE-NUMBER FACTS.\n"+
						"  chunk: %q\n  claim: %q\n"+
						"Neither line of the chunk states this — line 1 names a different value, line 2 a\n"+
						"different subject. This is docs/00-PRODUCT.md:47 — a measured, cited fabrication —\n"+
						"reached by an ordinary count/index/revision list item with no unit, ordinary\n"+
						"specification-document shape, no plant or injection needed.",
						r.chunk, f.crossClaim())
				}
			})
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-BNV-b — THE ADMIT FLOOR HOLDS, PER LINE.
//
// What stops G-BNV-a being bought by treating every bare-number line as unbacked, or every newline as a hard
// boundary that also swallows the flat per-line claims: each line's OWN flat claim, cited against the whole
// multi-line chunk, must still be admitted, and the chunk must still back itself cited whole.
//
// AT 76b60f127 THIS IS GREEN, and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGBNVb_TheAdmitFloorHoldsPerLine(t *testing.T) {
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
							"This line states the claim outright. Whatever closes G-BNV-a must not close it\n"+
							"by refusing every claim that touches a chunk with a bare-number line in it.", r.chunk, c.claim)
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
// G-BNV-c — THE MIXED-NEIGHBOUR CONTROL: A BARE-COUNT ITEM FLANKED BY UNIT-BEARING NEIGHBOURS STILL REFUSES.
//
// A three-line list mixing one bare-count fact between two unit-bearing facts. The claim recombines the
// bare-count item's subject with a UNIT-BEARING neighbour's number — a shape 24GROUND-P25 itself records as
// already correctly refused (the merge only ever reaches an immediate successor, and this claim's number
// carries a differently-shaped predecessor). Locked in here as a control a fix must not disturb while
// repairing G-BNV-a.
//
// AT 76b60f127 THIS IS GREEN, and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGBNVc_TheMixedNeighbourControlStillRefuses(t *testing.T) {
	chunk := "- Pump A flow: 200 litres each minute\n" +
		"- Auxiliary valve count: 4\n" +
		"- Sensor B threshold: 300 C"
	claim := "Auxiliary valve count: 300"
	if grounding.ChunkBacksClaim(chunk, claim) {
		t.Errorf("THE MIXED-NEIGHBOUR CONTROL ADMITTED A RECOMBINATION.\n  chunk: %q\n  claim: %q\n"+
			"This claim recombines the bare-count item's subject with a unit-bearing neighbour's number —\n"+
			"already correctly refused at HEAD. A fix for G-BNV-a must not widen the merge past the\n"+
			"immediately adjacent line to buy this.", chunk, claim)
	}
}

// ─────────────────────────────────────────────────────────────────────────────────────────────────────
// G-BNV-d — THE UNIT-WRAP FLOOR: A VALUE SPLIT FROM ITS UNIT BY WORD-WRAP STILL BACKS ITSELF.
//
// endsMidValue exists at all to protect exactly this shape (support.go:127-130's own comment): a
// specification value's number and unit abbreviation, split onto two lines by an ordinary word-wrap with no
// terminal punctuation at the break. Reuses G-SEG-d's own bearing/sensor fold VERBATIM — the exact fixture
// the accepted gates/grounding-segmentation unit already certified — so this package does not depend on a
// reader tracing back to a sibling to know what a correct fix here must not break.
//
// THIS IS THE ARM THAT FORBIDS THE CHEAPEST WRONG FIX for G-BNV-a: discarding endsMidValue entirely rather
// than sharpening it.
//
// AT 76b60f127 THIS IS GREEN, and it must stay green.
// ─────────────────────────────────────────────────────────────────────────────────────────────────────
func TestGBNVd_TheUnitWrapFloorSurvives(t *testing.T) {
	cases := []struct {
		name string
		full string
	}{
		{"bearing", "The main bearing is torqued to 45 Nm under sustained load, confirmed during commissioning."},
		{"sensor", "The intake sensor trips at 120 C under sustained load, confirmed during commissioning."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			words := strings.Fields(c.full)
			mid := len(words) / 2
			wrapped := strings.Join(words[:mid], " ") + "\n" + strings.Join(words[mid:], " ")
			if !grounding.ChunkBacksClaim(wrapped, c.full) {
				t.Errorf("A VALUE SPLIT FROM ITS UNIT BY WORD-WRAP DID NOT BACK ITS OWN FLATTENED TEXT.\n"+
					"  chunk (wrapped): %q\n  claim (flat):    %q\n"+
					"This is one fact, one value, split across two lines by word-wrap alone, landing the\n"+
					"break between the bare number and its unit abbreviation. A fix that discards\n"+
					"endsMidValue wholesale rather than sharpening it breaks exactly this shape — the same\n"+
					"regression gates/grounding-segmentation's own G-SEG-d exists to catch.",
					wrapped, c.full)
			}
		})
	}
}
