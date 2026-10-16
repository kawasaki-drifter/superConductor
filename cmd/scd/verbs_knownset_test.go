package main

// BUILDER'S OWN TESTS — they do not count as a gate (PROMPT-BUILD.md §3) and they are not evidence of anything.
//
// They exist because obligation L3.3-5 (gates/L3/CONTRACT.md §L3.3 amendment, OPEN-FINDINGS 24GROUND-P1) is
// frozen on the CLASS DECISION, the contract calls a check at the KnownSet builder "welcome and not required",
// and I added one — so nothing observes it. `G-L3.3e` calls AssembleAnswer directly with a hand-built
// KnownSet, which is the right place for the obligation and is the wrong place to see whether THIS loop
// forwards a non-identifier.
//
// AND THE LINE THAT MATTERS HERE IS NOT `known[c.ID] = true`, IT IS THE ONE AFTER IT. retrieveKnown also frames
// each surviving chunk into the model's context as `[<id>] <text>`, which is the product TELLING THE MODEL what
// to cite. An empty id does not merely become citable — it is offered to the model as `[] <text>`, a citation
// the appliance suggested itself. That is why the chunk is dropped ENTIRELY rather than having its id withheld,
// and it is the same treatment for the same reason a Tainted chunk gets (24INJ-P1).
//
// The input comes from the RETRIEVAL SEAM — `e.retrieve`, which production wires to store.Retrieve — because
// that is where the prover measured the defect entering: sqlite permits the empty string in a TEXT PRIMARY KEY
// and the store's own reader hands the row back (`Retrieve(text) -> 1 chunks, chunk id="" `). A test that
// injected the empty id straight into the KnownSet would be testing the map.
//
// See REPORT-24STAGE-P7-24GROUND-P1-builder.md.

import (
	"strings"
	"testing"

	"superconductor/services/knowledge"
)

// knownSetEngine is the smallest verbEngine that can answer this question: retrieveKnown consults the
// retrieval seam and the package-level guard functions, and nothing else on the struct.
func knownSetEngine(chunks []knowledge.Chunk) *verbEngine {
	return &verbEngine{
		corpus:   chunks,
		retrieve: func(string, int) []knowledge.Chunk { return chunks },
	}
}

func TestRetrieveKnown_AChunkWhoseIDIsNotAnIdentifierIsNeitherCitableNorFramed(t *testing.T) {
	const missionText = "the convoy turned north at 0400"
	const realID = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

	for _, blank := range []string{"", " ", "\t", "\n", "  \t "} {
		e := knownSetEngine([]knowledge.Chunk{
			{ID: blank, Text: missionText},
			{ID: realID, Text: "an ordinary chunk with an ordinary id"},
		})
		known, _, ctx, _ := e.retrieveKnown("where did the convoy go", nil, nil)

		if known[blank] {
			t.Errorf("id %q is in the citable known-set. `known[%q]` being true is the whole of 24GROUND-P1: it "+
				"is what makes a surviving citation count, so the downgrade in AssembleAnswer never fires and a "+
				"claim ships corpus-grounded with a footnote pointing at nothing.", blank, blank)
		}
		if strings.Contains(ctx, missionText) {
			t.Errorf("id %q: the chunk's text is in the model context (%q) while being uncitable. A chunk the "+
				"model may use and no answer can footnote is corpus text with no provenance — the same reason a "+
				"Tainted chunk is kept out of the context entirely and not merely out of the known-set.",
				blank, ctx)
		}
		if strings.Contains(ctx, "["+blank+"]") {
			t.Errorf("id %q: the context frames the chunk as %q — the [id] label is the product's own "+
				"INVITATION to cite, so this offers the model a citation the appliance suggested.",
				blank, "["+blank+"] ...")
		}

		// ANTI-VACUITY, in the SAME run and over the same call: dropping the ill-formed chunk must not drop
		// the corpus. A retrieveKnown that returns an empty known-set makes every answer "general reasoning"
		// (docs/01 §7's over-refusal) and the appliance has no reason to hold a corpus at all.
		if !known[realID] {
			t.Errorf("id %q: the ORDINARY chunk was dropped too — the known-set is %v", blank, known)
		}
		if !strings.Contains(ctx, "["+realID+"]") {
			t.Errorf("id %q: the ordinary chunk was not framed into the context: %q", blank, ctx)
		}
	}
}

// TestRetrieveKnown_AnOrdinaryCorpusIsUnchanged is the regression half, held over the shapes a corpus the
// product did not write may legitimately use: this loop must not have become a format policy.
func TestRetrieveKnown_AnOrdinaryCorpusIsUnchanged(t *testing.T) {
	chunks := []knowledge.Chunk{
		{ID: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", Text: "sha256-id chunk"},
		{ID: "planted.txt#3", Text: "a locator-style id"},
		{ID: "0", Text: "a one-character id"},
	}
	e := knownSetEngine(chunks)
	known, _, ctx, _ := e.retrieveKnown("anything", nil, nil)
	for _, c := range chunks {
		if !known[c.ID] {
			t.Errorf("id %q was dropped from the known-set", c.ID)
		}
		if !strings.Contains(ctx, c.Text) {
			t.Errorf("id %q: its text was dropped from the context", c.ID)
		}
	}
	if len(known) != len(chunks) {
		t.Errorf("known-set has %d entries for %d chunks: %v", len(known), len(chunks), known)
	}
}
