package guard

// MY OWN TEST — it does not count. It is the evidence that KS-4 holds beyond the row's single fixture, over
// the same shape of space prover pass 72 censused when it found the defect (nested labels and padding, every
// triple driven through the real assembly). One fixture greening is how `H-b40-7` and `H-b41-1` both got
// missed; a fix at one site is a hypothesis about a CLASS, so the class gets measured.

import (
	"strings"
	"testing"

	"superconductor/api/grounding"
)

// censusIDs builds the id space by closing {X, Y} under the three operations the resolver's own forms
// invert — wrap in the product's label, pad left, pad right — to depth 3, which is one deeper than the
// longest chain any single record has to walk. Built from CiteLabel rather than from literal brackets, so a
// delimiter change carries the space with it rather than rotting it.
func censusIDs() []string {
	const y = "9f3c1b77e2a04d5688cf10b3ad72e9c41f6b0d8e5a3c2719b4e6f8d0a1c3e5f7"
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	level := []string{bVictim, y}
	for _, s := range level {
		add(s)
	}
	for depth := 0; depth < 3; depth++ {
		var next []string
		for _, s := range level {
			for _, f := range []string{grounding.CiteLabel(s), " " + s, s + " "} {
				if !seen[f] {
					next = append(next, f)
				}
				add(f)
			}
		}
		level = next
	}
	return out
}

// TestKS4CensusOverTriples asks KS-4 of every triple: no refusal record's REASON may name a corpus id that
// is not in the known-set the same call returned. The ID field is excluded deliberately — it is the refused
// chunk's own id and carries no claim about a survivor (H-b42-1).
func TestKS4CensusOverTriples(t *testing.T) {
	ids := censusIDs()
	t.Logf("census space: %d ids", len(ids))

	var triples, dropping, records, misattributions, named int
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			for k := j + 1; k < len(ids); k++ {
				chunks := []CorpusChunk{
					{ID: ids[i], Text: bText},
					{ID: ids[j], Text: bPlantTxt},
					{ID: ids[k], Text: bOtherTxt},
				}
				known, _, dropped := KnownSetForContext(chunks)
				triples++
				if len(dropped) == 0 {
					continue
				}
				dropping++
				records += len(dropped)
				for _, d := range dropped {
					namesASurvivor := false
					for _, c := range chunks {
						if c.ID == d.ID || !strings.Contains(d.Reason, c.ID) {
							continue
						}
						if known[c.ID] {
							namesASurvivor = true
							continue
						}
						misattributions++
						t.Errorf("KS-4 violated: the reason for %q names %q, not in known=%v\n  corpus: %q\n  %s",
							d.ID, c.ID, known, []string{ids[i], ids[j], ids[k]}, d.Reason)
					}
					if namesASurvivor {
						named++
					}
				}
			}
		}
	}
	t.Logf("triples=%d dropping=%d records=%d misattributions=%d records-naming-a-survivor=%d",
		triples, dropping, records, misattributions, named)
	if dropping == 0 {
		t.Fatal("the census dropped nothing anywhere — it is measuring nothing")
	}
	if named == 0 {
		t.Fatal("no record anywhere named a survivor: KS-4 held vacuously, which is the anti-vacuity failure")
	}
}
