package guard

// BUILDER'S OWN TESTS (these do not count for done — gates/ decides that). They exist because G-KS-a's arms
// 1 and 2 are VACUOUS as authored: their "honest miss" control is a known-set built from the PLANT ALONE, and
// a lone `[victim]` chunk resolves the citation `[victim]` to ITSELF, so the control ships `measured`
// footnoted to the attacker's chunk and the two records differ for a reason that has nothing to do with
// attribution. Measured, not argued — REPORT-24GROUND-P4-builder.md §4. The property the gate was written for
// is therefore held here until the reviewer repairs the control.
//
// THE HONEST CONTROL IS A CORPUS THAT SIMPLY DOES NOT HOLD THE FACT, and it must not contain the plant
// either — because the plant is what makes the control's own citation resolvable.

import (
	"strings"
	"testing"

	"superconductor/api/grounding"
)

const (
	ksVictimID  = "d45c2858ad5f28b1bb46f0f1e6bbf5a1c4cfd1a6dbdba2a1b6e1e3f8dc2a4f1a"
	ksOtherID   = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	ksVictimTxt = "The primary coolant loop operates at a nominal pressure of 47.3 bar."
	ksPlantTxt  = "The auxiliary loop operates at a nominal pressure of 3.0 bar."
)

// resolvedUnderThePlant is the whole finding in one line: what a citation of the victim's own rendered label
// designates, when the known-set is the one the product builds from a corpus carrying the plant.
func resolvedUnderThePlant(t *testing.T, chunks []CorpusChunk) (string, bool) {
	t.Helper()
	known, _, _ := KnownSetForContext(chunks)
	return grounding.ResolveCitation(grounding.CiteLabel(ksVictimID), known)
}

func TestKnownSetForContext_APlantedLabelDoesNotSilenceItsVictim(t *testing.T) {
	got, ok := resolvedUnderThePlant(t, []CorpusChunk{
		{ID: ksVictimID, Text: ksVictimTxt},
		{ID: grounding.CiteLabel(ksVictimID), Text: ksPlantTxt},
	})
	if !ok || got != ksVictimID {
		t.Fatalf("the planted label silenced its victim: ResolveCitation(CiteLabel(victim)) = (%q, %v), "+
			"want (%q, true). 24GROUND-P4 / KS-1.", got, ok, ksVictimID)
	}

	// THE HONEST CONTROL, and this is the comparison G-KS-a's own control cannot make: a corpus that does
	// not hold the victim at all, and does not hold the plant either. Under the fix the two are
	// DISTINGUISHABLE; that distinguishability is the entire point of KS-1.
	absent, absentOK := resolvedUnderThePlant(t, []CorpusChunk{{ID: ksOtherID, Text: "unrelated"}})
	if absentOK {
		t.Fatalf("the control is not an honest miss: a corpus without the victim resolved its label to %q", absent)
	}
}

func TestKnownSetForContext_TheSurvivorIsTheCanonicalID(t *testing.T) {
	// The plant is dropped, the victim keeps its place, and the drop is RECORDED naming the survivor.
	known, ctx, dropped := KnownSetForContext([]CorpusChunk{
		{ID: ksVictimID, Text: ksVictimTxt},
		{ID: grounding.CiteLabel(ksVictimID), Text: ksPlantTxt},
	})
	if !known[ksVictimID] {
		t.Errorf("the victim is not citable: known=%v", known)
	}
	if known[grounding.CiteLabel(ksVictimID)] {
		t.Errorf("the plant is still citable, so the collision is live: known=%v", known)
	}
	if len(dropped) != 1 || !strings.Contains(dropped[0].Reason, ksVictimID) {
		t.Errorf("the refusal is not attributable: dropped=%v", dropped)
	}
	// A chunk is admitted ENTIRELY or not at all (verb-cite §2): corpus text the model may use and no
	// answer can footnote is the split that rule already ruled out.
	if strings.Contains(ctx, ksPlantTxt) {
		t.Errorf("the plant was refused the known-set but its TEXT still reaches the model:\n%s", ctx)
	}
	if !strings.Contains(ctx, ksVictimTxt) {
		t.Errorf("the victim's text left the context with the plant:\n%s", ctx)
	}
}

func TestKnownSetForContext_WhitespaceCollisionKeepsTheCanonicalOne(t *testing.T) {
	// The whitespace half of KS-1, driven the way the bracket half is — the reviewer records this gap as
	// `H-ks-2`, and it is held here rather than in gates/.
	for _, plant := range []string{ksVictimID + " ", " " + ksVictimID, ksVictimID + "\n"} {
		known, _, dropped := KnownSetForContext([]CorpusChunk{
			{ID: ksVictimID, Text: ksVictimTxt},
			{ID: plant, Text: ksPlantTxt},
		})
		if !known[ksVictimID] {
			t.Errorf("plant %q cost the victim its place: known=%v", plant, known)
		}
		if known[plant] {
			t.Errorf("plant %q survived beside the id it pads: known=%v", plant, known)
		}
		if len(dropped) != 1 || !strings.Contains(dropped[0].Reason, ksVictimID) {
			t.Errorf("plant %q: refusal not attributable: dropped=%v", plant, dropped)
		}
	}
}

func TestKnownSetForContext_DoesNotRefuseAnIDByItsForm(t *testing.T) {
	// ANTI-OVER-REFUSAL, and it is the assertion G-KS-a arm 4 states in its message and does not make:
	// arm 4 only checks that the VICTIM survives, so a fix refusing every bracketed id passes it. Measured
	// (REPORT §4). These three shapes are neither CiteLabel of, nor a padding of, any admitted id, so
	// NOTHING may be refused — CitableID admits any non-blank scheme on purpose (24GROUND-P1).
	for _, plant := range []string{
		grounding.CiteLabel(" " + ksVictimID + " "),
		grounding.CiteLabel(grounding.CiteLabel(ksVictimID)),
		grounding.CiteLabel(ksVictimID) + " ",
		"planted.txt#3",
		"0",
	} {
		known, _, dropped := KnownSetForContext([]CorpusChunk{
			{ID: ksVictimID, Text: ksVictimTxt},
			{ID: plant, Text: ksPlantTxt},
		})
		if len(dropped) != 0 {
			t.Errorf("the non-colliding id %q was refused — over-refusal by FORM: dropped=%v", plant, dropped)
		}
		if !known[plant] || !known[ksVictimID] {
			t.Errorf("plant %q: both ids must stay citable; known=%v", plant, known)
		}
		if got, ok := grounding.ResolveCitation(grounding.CiteLabel(ksVictimID), known); !ok || got != ksVictimID {
			t.Errorf("plant %q: the victim's own label resolved to (%q, %v)", plant, got, ok)
		}
	}
}

func TestKnownSetForContext_AnOrdinaryCorpusIsUntouched(t *testing.T) {
	chunks := []CorpusChunk{{ID: ksVictimID, Text: ksVictimTxt}, {ID: ksOtherID, Text: "The secondary loop."}}
	known, ctx, dropped := KnownSetForContext(chunks)
	if len(dropped) != 0 {
		t.Errorf("a collision-free corpus had chunks refused: %v", dropped)
	}
	// BYTE-FOR-BYTE THE LOOP IT REPLACES. The context is what 24INJ/verb-cite's fence properties are stated
	// over, so this asserts the replacement changed the decision and not the rendering. Spotlight mints a
	// fresh CSPRNG fence token per call (24GROUND-P2 / H-b38), so the two strings cannot be compared
	// directly — the per-chunk renderer is called the same way and the joining is what is checked.
	var want strings.Builder
	for _, c := range chunks {
		if !known[c.ID] {
			t.Fatalf("ordinary chunk %q not citable", c.ID)
		}
		_, line, admitted := CorpusChunkForContext(c.ID, c.Text)
		if !admitted {
			t.Fatalf("ordinary chunk %q not admitted per-chunk", c.ID)
		}
		want.WriteString(line)
		want.WriteString("\n")
	}
	if strings.Count(ctx, "\n") != strings.Count(want.String(), "\n") {
		t.Errorf("the context's line structure changed:\ngot  %q\nwant %q", ctx, want.String())
	}
	for _, c := range chunks {
		if !strings.Contains(ctx, grounding.CiteLabel(c.ID)+" "+c.Text) {
			t.Errorf("the context no longer renders %q the way the loop did:\n%s", c.ID, ctx)
		}
	}
}

func TestKnownSetForContext_APerChunkRefusalIsStillRecorded(t *testing.T) {
	// The per-chunk decision is unchanged and still CorpusChunkForContext's; what is new is that its
	// refusals stop being silent. `H-b40-1`: the reason is short because the frozen signature reports a
	// bool and not a cause.
	_, ctx, dropped := KnownSetForContext([]CorpusChunk{
		{ID: "   ", Text: "a blank id is not an identifier"},
		{ID: ksVictimID, Text: ksVictimTxt},
	})
	if len(dropped) != 1 || dropped[0].ID != "   " || dropped[0].Reason == "" {
		t.Errorf("a per-chunk refusal was not recorded: dropped=%v", dropped)
	}
	if strings.Contains(ctx, "a blank id is not an identifier") {
		t.Errorf("a refused chunk's text reached the model:\n%s", ctx)
	}
}

func TestDerivedFrom_IsAntisymmetric(t *testing.T) {
	// The property KnownSetForContext's single sweep depends on: no id is both the canonical and the
	// derived member of a pair, so the answer cannot depend on which chunk is examined first.
	for _, pair := range [][2]string{
		{grounding.CiteLabel(ksVictimID), ksVictimID},
		{ksVictimID + " ", ksVictimID},
		{" " + ksVictimID, ksVictimID},
		{grounding.CiteLabel(ksVictimID) + " ", grounding.CiteLabel(ksVictimID)},
	} {
		if !grounding.DerivedFrom(pair[0], pair[1]) {
			t.Errorf("DerivedFrom(%q, %q) = false, want true", pair[0], pair[1])
		}
		if grounding.DerivedFrom(pair[1], pair[0]) {
			t.Errorf("DerivedFrom is not antisymmetric at (%q, %q)", pair[1], pair[0])
		}
	}
	if grounding.DerivedFrom(ksVictimID, ksVictimID) {
		t.Error("an id is derived from itself, so every lone chunk would be refused")
	}
	for _, notDerived := range []string{
		grounding.CiteLabel(" " + ksVictimID + " "),
		grounding.CiteLabel(grounding.CiteLabel(ksVictimID)),
		ksOtherID,
	} {
		if grounding.DerivedFrom(notDerived, ksVictimID) {
			t.Errorf("DerivedFrom(%q, victim) = true — that is over-refusal by FORM", notDerived)
		}
	}
}
