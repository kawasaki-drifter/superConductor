package guard

// MY OWN TESTS. They do not count (docs/03 §3) — gates/known-set decides done. They exist for two things the
// gate cannot do for me: prove the KS-4 fail-safe BITES rather than merely compiles, and measure the claim I
// am handing back to the reviewer about `G-KS-d` arm 1 instead of reasoning it (H-b42-1).

import (
	"strings"
	"testing"

	"superconductor/api/grounding"
)

const (
	bVictim   = "d45c2858ad5f28b1bb46f0f1e6bbf5a1c4cfd1a6dbdba2a1b6e1e3f8dc2a4f1a"
	bText     = "The primary coolant loop operates at a nominal pressure of 47.3 bar."
	bPlantTxt = "The auxiliary loop operates at a nominal pressure of 3.0 bar."
	bOtherTxt = "The condensate return header is rated to 8.5 bar."
)

func bChain() []CorpusChunk {
	return []CorpusChunk{
		{ID: bVictim, Text: bText},
		{ID: grounding.CiteLabel(bVictim), Text: bPlantTxt},
		{ID: grounding.CiteLabel(grounding.CiteLabel(bVictim)), Text: bOtherTxt},
	}
}

// TestRecordNamesOnlySurvivors is KS-4 itself, asked of the REASON — the field that carries the claim. It is
// the same question G-KS-d arm 1 asks, minus the ID projection that H-b42-1 is about.
func TestRecordNamesOnlySurvivors(t *testing.T) {
	for name, chunks := range map[string][]CorpusChunk{
		"chain": bChain(),
		"pair":  {{ID: bVictim, Text: bText}, {ID: grounding.CiteLabel(bVictim), Text: bPlantTxt}},
	} {
		known, _, dropped := KnownSetForContext(chunks)
		for _, d := range dropped {
			for _, c := range chunks {
				if c.ID == d.ID || !strings.Contains(d.Reason, c.ID) {
					continue
				}
				if !known[c.ID] {
					t.Errorf("%s: the reason for %q names %q, which is not in known=%v\n  %s",
						name, d.ID, c.ID, known, d.Reason)
				}
			}
		}
	}
}

// TestTheReasonNamesTheRootAndNotTheIntermediate is the finding, positively: over the chain the record for
// `[[X]]` must name X and must NOT name `[X]`.
func TestTheReasonNamesTheRootAndNotTheIntermediate(t *testing.T) {
	chunks := bChain()
	known, _, dropped := KnownSetForContext(chunks)
	if len(dropped) != 2 || !known[bVictim] {
		t.Fatalf("fixture rotted: known=%v dropped=%v", known, dropped)
	}
	last := dropped[1]
	if last.ID != grounding.CiteLabel(grounding.CiteLabel(bVictim)) {
		t.Fatalf("fixture rotted: last dropped is %q", last.ID)
	}
	if strings.Contains(last.Reason, grounding.CiteLabel(bVictim)) {
		t.Errorf("the reason still names the DROPPED intermediate:\n  %s", last.Reason)
	}
	if !strings.Contains(last.Reason, bVictim) {
		t.Errorf("the reason does not name the true survivor:\n  %s", last.Reason)
	}
}

// TestArm1FailsOnTheIDProjectionNotTheReason IS THE HANDBACK, MEASURED (H-b42-1). It reproduces G-KS-d's
// `ksdNames` in both of its halves and shows that the Reason half is SATISFIED while the ID half is
// VIOLATED — and that the ID half is violated by the fixture's own ids, with no reference to any record the
// product composes. `[[X]]` literally contains `[X]`, so the arm reports the record "names" a dropped chunk
// however the record is written, including if it were empty.
func TestArm1FailsOnTheIDProjectionNotTheReason(t *testing.T) {
	chunks := bChain()
	known, _, dropped := KnownSetForContext(chunks)

	intermediate := grounding.CiteLabel(bVictim)
	leaf := grounding.CiteLabel(intermediate)

	if !strings.Contains(leaf, intermediate) {
		t.Fatalf("the substring claim itself is wrong: %q does not contain %q", leaf, intermediate)
	}
	if known[intermediate] {
		t.Fatalf("the intermediate is in known, so there is nothing to hand back: known=%v", known)
	}

	var reasonViolations, idViolations int
	for _, d := range dropped {
		for _, c := range chunks {
			if c.ID == d.ID || known[c.ID] {
				continue
			}
			if strings.Contains(d.Reason, c.ID) {
				reasonViolations++
			}
			if strings.Contains(d.ID, c.ID) {
				idViolations++
			}
		}
	}
	t.Logf("H-b42-1: over the row's own fixture — Reason-projection violations=%d, ID-projection violations=%d",
		reasonViolations, idViolations)
	if reasonViolations != 0 {
		t.Errorf("KS-4 is not discharged: %d record(s) name a dropped chunk in the REASON", reasonViolations)
	}
	if idViolations == 0 {
		t.Errorf("H-b42-1 does not reproduce: the ID projection violates nothing, so arm 1's red is mine")
	}

	// AND THE ID HALF DOES NOT DEPEND ON THE RECORD AT ALL: an empty reason violates it identically.
	empty := DroppedChunk{ID: leaf, Reason: ""}
	if !(strings.Contains(empty.Reason, intermediate) || strings.Contains(empty.ID, intermediate)) {
		t.Errorf("a record that says NOTHING should still trip ksdNames on the ID projection, and did not")
	}
}

// TestSurvivingCanonicalFailSafeBites proves the dead end is REACHED and REFUSES, rather than looping or
// guessing. Antisymmetry makes both of these unreachable through KnownSetForContext today; that is exactly
// why the helper takes its relation as an argument.
func TestSurvivingCanonicalFailSafeBites(t *testing.T) {
	shown := func(label string) bool { return label == "root" }

	if got, ok := survivingCanonical("a", map[string]string{"a": "b", "b": "root"}, shown); !ok || got != "root" {
		t.Errorf("the ordinary walk: got (%q, %v), want (\"root\", true)", got, ok)
	}
	if got, ok := survivingCanonical("root", map[string]string{}, shown); !ok || got != "root" {
		t.Errorf("a one-step chain: got (%q, %v), want (\"root\", true)", got, ok)
	}
	// A CYCLE. Without the bound this call does not return, so a green here is the bound firing.
	if got, ok := survivingCanonical("a", map[string]string{"a": "b", "b": "a"}, shown); ok {
		t.Errorf("a cyclic relation must not yield a survivor; got %q", got)
	}
	// A DEAD END: the chain leaves the relation at a label nothing shows.
	if got, ok := survivingCanonical("a", map[string]string{"a": "gone"}, shown); ok {
		t.Errorf("a chain that never reaches a shown chunk must not yield a survivor; got %q", got)
	}
}
