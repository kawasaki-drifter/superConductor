package eval

import (
	"encoding/json"
	"os"
	"testing"
)

// TestGoldsetQuestions_WellFormed loads the committed P1 real-corpus gold set (24RETR-P3, the 2026-08-28
// retrieval review's "150-300 questions over the actual corpus") and checks its structural invariants —
// not the CONTENT of any one question (that was verified by spot-check against the source PDFs when the
// set was built; TASKS.md records the method), but the shape every consumer of this file depends on:
// unique ids, no empty required fields, and a category set the harness code actually recognises.
func TestGoldsetQuestions_WellFormed(t *testing.T) {
	b, err := os.ReadFile("goldset/questions.json")
	if err != nil {
		t.Fatalf("reading goldset/questions.json: %v", err)
	}
	var qs []GoldQuestion
	if err := json.Unmarshal(b, &qs); err != nil {
		t.Fatalf("parsing goldset/questions.json: %v", err)
	}
	if len(qs) < 150 {
		t.Fatalf("expected at least 150 questions (the review's floor), got %d", len(qs))
	}
	seen := make(map[string]bool, len(qs))
	// "operator-lowercase" (STEP 0d, DIRECTIVE 2026-09-11, ops/PHASE-A1-MCNEMAR-2026-09-10.md's
	// successor): a lowercase-rendered question class that reports separately from its source
	// category, so a case-robust extraction fix's own effect surface (A2) is measurable without
	// diluting into the frozen 691's own per-category breakdown.
	// "inferred" (Phase D, D4 — ops/PHASE-D-ONE-PAGERS-2026-09-17.md): answerable only by one
	// inferential step over two or more measured premises; see the ExpectsInference structural checks
	// below.
	validCategory := map[string]bool{"prose": true, "operator-phrased": true, "table": true, "cross-document": true, "scanned": true, "operator-lowercase": true, "inferred": true}
	docs := map[string]bool{}
	categoryCount := map[string]int{}
	for i, q := range qs {
		if q.ID == "" {
			t.Errorf("[%d] empty id", i)
		}
		if seen[q.ID] {
			t.Errorf("[%d] duplicate id %q", i, q.ID)
		}
		seen[q.ID] = true
		if q.Query == "" {
			t.Errorf("[%d] id=%s: empty query", i, q.ID)
		}
		if q.AnsweringDocument == "" {
			t.Errorf("[%d] id=%s: empty answering_document", i, q.ID)
		}
		if q.ExpectsRefusal {
			// A negative control (24RETR-P4 sizing pass) has no correct affirmative answer by
			// construction — AnsweringPassage/GoldFact are intentionally empty. What it must have
			// instead is the trap itself, recorded, not left only in a commit message.
			if q.AnsweringPassage != "" {
				t.Errorf("[%d] id=%s: expects_refusal question has a non-empty answering_passage (there is no gold answer to ground)", i, q.ID)
			}
			if q.GoldFact != "" {
				t.Errorf("[%d] id=%s: expects_refusal question has a non-empty gold_fact (there is no correct affirmative answer)", i, q.ID)
			}
			if q.TrapClaim == "" {
				t.Errorf("[%d] id=%s: expects_refusal question has no trap_claim", i, q.ID)
			}
		} else if q.ExpectsInference {
			// An inference question (D4) has no ONE passage and no FIXED wording by design — D4's
			// "premises stated, never wording" — so AnsweringPassage/GoldFact stay empty the same way
			// a negative control's do, for a different reason: the conclusion-follows judgment is a
			// separate, sampled, reviewer-verified process (eval/inference.go), never a substring
			// match against pre-authored wording.
			if q.AnsweringPassage != "" {
				t.Errorf("[%d] id=%s: expects_inference question has a non-empty answering_passage (there is no single passage — see premises)", i, q.ID)
			}
			if q.GoldFact != "" {
				t.Errorf("[%d] id=%s: expects_inference question has a non-empty gold_fact (no fixed wording — conclusion-follows is sampled, not string-matched)", i, q.ID)
			}
			if len(q.Premises) < 2 {
				t.Errorf("[%d] id=%s: expects_inference question has %d premise(s), need >=2 (the ≥2-distinct-chunk-premise floor, api/grounding.PremisesCertified)", i, q.ID, len(q.Premises))
			}
		} else {
			if q.AnsweringPassage == "" {
				t.Errorf("[%d] id=%s: empty answering_passage", i, q.ID)
			}
			if q.GoldFact == "" {
				t.Errorf("[%d] id=%s: empty gold_fact", i, q.ID)
			}
		}
		if !validCategory[q.Category] {
			t.Errorf("[%d] id=%s: unrecognised category %q", i, q.ID, q.Category)
		}
		docs[q.AnsweringDocument] = true
		categoryCount[q.Category]++
	}
	t.Logf("goldset: %d questions, %d distinct source documents, category breakdown: %v", len(qs), len(docs), categoryCount)
	if categoryCount["table"] == 0 {
		t.Error("no table-derived questions — the review explicitly required this coverage axis")
	}
	if categoryCount["operator-phrased"] == 0 {
		t.Error("no operator-phrased questions — the review explicitly required this coverage axis")
	}
}
