// PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row
// Standalone offline replay, PER-QUESTION bucketing matching triage_guard_probe_test.go's own logic
// exactly: a question is "entity-guard-zeroed" iff EVERY (claim, answer-chunk) pair among its
// claimContentFloor-passing claims fails entityGuard. Computed under OLD (chunk-only) vs NEW
// (chunk-or-document, this docket's Fix A) entityGuard semantics, using the real exported grounding
// functions (ExtractEntityWords, ChunkMentionsAllEntities, ChunkOrDocumentMentionsAllEntities) -- not a
// reimplementation. Deterministic, no LLM calls, no goldrun noise: this is the mechanism-level
// measurement the docket's own "154/298" count was framed against, re-measured against the real
// widened guard. NOT a Go file inside any package (would need a go.mod / GOPATH placement to build --
// kept here as a reproducibility record of the exact code that produced the 45/149 figure in the
// builder report; run it copied into a throwaway directory inside the module tree, e.g.:
//   mkdir -p zz_probe_tmp && cp <this file's own directory>/replay_entity_guard.go zz_probe_tmp/main.go
//   go run ./zz_probe_tmp/ <this file's own directory>/guard-probe-input-with-docid.json
//   rm -rf zz_probe_tmp
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"superconductor/api/grounding"
)

type probeChunk struct {
	ChunkID  string `json:"chunk_id"`
	Text     string `json:"text"`
	IsAnswer bool   `json:"is_answer"`
	DocID    string `json:"doc_id"`
}

type probeQuestion struct {
	ID       string       `json:"id"`
	GoldFact string       `json:"gold_fact"`
	Claims   []string     `json:"claims"`
	Admitted []probeChunk `json:"admitted"`
}

func main() {
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var qs []probeQuestion
	if err := json.Unmarshal(raw, &qs); err != nil {
		panic(err)
	}

	oldZeroed, newZeroed := 0, 0
	rescuedQuestions := []string{}
	stillZeroedQuestions := []string{}
	newlyZeroedQuestions := []string{} // sanity: should be empty (monotonic widening)

	for _, q := range qs {
		oldAnyPass, newAnyPass := false, false
		for _, cl := range q.Claims {
			entities := grounding.ExtractEntityWords(cl)
			for _, c := range q.Admitted {
				if !c.IsAnswer {
					continue
				}
				if grounding.ChunkMentionsAllEntities(c.Text, entities) {
					oldAnyPass = true
				}
				if grounding.ChunkOrDocumentMentionsAllEntities(c.Text, c.DocID, entities) {
					newAnyPass = true
				}
			}
		}
		oldZ := !oldAnyPass
		newZ := !newAnyPass
		if oldZ {
			oldZeroed++
		}
		if newZ {
			newZeroed++
		}
		switch {
		case oldZ && !newZ:
			rescuedQuestions = append(rescuedQuestions, q.ID)
		case oldZ && newZ:
			stillZeroedQuestions = append(stillZeroedQuestions, q.ID)
		case !oldZ && newZ:
			newlyZeroedQuestions = append(newlyZeroedQuestions, q.ID)
		}
	}

	fmt.Printf("questions (of %d total in probe): old entity-guard-zeroed=%d  new entity-guard-zeroed=%d\n",
		len(qs), oldZeroed, newZeroed)
	fmt.Printf("RESCUED at the guard level (old zeroed, new not): %d\n", len(rescuedQuestions))
	fmt.Printf("STILL zeroed under new (guard alone doesn't explain, or the OTHER 144-bucket entailer-stage cases): %d\n", len(stillZeroedQuestions))
	fmt.Printf("MONOTONICITY VIOLATIONS (old NOT zeroed, new zeroed -- should be 0): %d\n", len(newlyZeroedQuestions))
	fmt.Println()
	fmt.Println("rescued question ids:", rescuedQuestions)
}
