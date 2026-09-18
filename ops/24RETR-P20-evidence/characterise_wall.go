// 24RETR-P20 Phase 1 — offline characterisation of the entailer wall. Standalone program, NOT inside any
// package (same convention as the prior guard-widening docket's own mechanism-probe/replay_entity_guard.go
// — kept here as a reproducibility record, run copied into a throwaway directory inside the module tree):
//
//	mkdir -p zz_probe_tmp && cp ops/24RETR-P20-evidence/characterise_wall.go zz_probe_tmp/main.go
//	go run ./zz_probe_tmp/ <out.json> <db1.sqlite> [db2.sqlite ...] -- <input1.json> [input2.json ...]
//	rm -rf zz_probe_tmp
//
// For every (claim, answering-chunk) pair in the named input files that clears the CURRENT, SHIPPED
// entityGuard (grounding.ChunkOrDocumentMentionsAllEntities — the real, exported, currently-shipped guard,
// not a reimplementation), this calls the REAL provisioned entailer directly (services/entail.Client,
// api/grounding.Entailer interface, the exact production nli-deberta-v3-small ONNX specialist pinned in
// TASKS.md and this docket's own loadout-entail.json) with a SINGLE Entails call per premise form — no
// ChunkEntailmentScore decomposition, no numericGuard/denialGuard/redactionGuard, no threshold applied —
// so what's measured is the raw model verdict, not the product's own downstream gating of it.
//
// BOTH premise forms are scored: Primary (ParentText, the enclosing section, when the corpus DB has one for
// this chunk — looked up by joining corpus_chunk.parent_id against corpus_parent.text, matching
// cmd/scd/verbs.go's backingTextOf/knowledge.ScoredTextOf exactly) and Fallback (the chunk's own narrow
// text). When no parent row exists, Primary falls back to the narrow text too (ScoredTextOf's own rule:
// Primary==Fallback, no second question asked) — recorded as used_fallback=false in that case, exactly
// mirroring grounding.ChunkBacksClaimWithFallback's own "nothing further to try" semantics.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"superconductor/api/grounding"
	"superconductor/services/entail"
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

type pairResult struct {
	SourceFile    string  `json:"source_file"`
	QuestionID    string  `json:"question_id"`
	ChunkID       string  `json:"chunk_id"`
	DocID         string  `json:"doc_id"`
	Claim         string  `json:"claim"`
	PrimaryLen    int     `json:"primary_len"`
	FallbackLen   int     `json:"fallback_len"`
	UsedParent    bool    `json:"used_parent"` // Primary != Fallback (a real enclosing section was found)
	IsTable       bool    `json:"is_table"`    // either premise form contains a markdown table-row line
	PrimaryLabel  string  `json:"primary_label"`
	PrimaryProb   float64 `json:"primary_prob"`
	PrimaryErr    string  `json:"primary_err,omitempty"`
	PrimaryTrunc  bool    `json:"primary_truncated,omitempty"`
	FallbackLabel string  `json:"fallback_label,omitempty"`
	FallbackProb  float64 `json:"fallback_prob,omitempty"`
	FallbackErr   string  `json:"fallback_err,omitempty"`
	FallbackTrunc bool    `json:"fallback_truncated,omitempty"`

	// ProdScore/ProdUsedFallback/ProdZeroReason/ProdZeroProb are the REAL production call pattern for this
	// same (Primary, Fallback, claim) triple: grounding.ChunkEntailmentScoreWithFallbackDocScopedReason,
	// the exact function cmd/scd/attribute.go's attributeByArgmax calls (native/incumbent arm) — per-
	// SENTENCE decomposition, the real deterministic guards, the real truncate-then-retry-on-Fallback
	// logic. Unlike PrimaryLabel/PrimaryProb above (one raw whole-premise call, isolating the bare model
	// from any decomposition), this answers "what does the shipped code path actually see."
	ProdScore      float64 `json:"prod_score"`
	ProdUsedFall   bool    `json:"prod_used_fallback"`
	ProdZeroReason string  `json:"prod_zero_reason,omitempty"`
	ProdZeroProb   float64 `json:"prod_zero_prob,omitempty"`
}

func loadQuestions(path string) []probeQuestion {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("reading %s: %v", path, err))
	}
	var qs []probeQuestion
	if err := json.Unmarshal(raw, &qs); err != nil {
		panic(fmt.Sprintf("parsing %s: %v", path, err))
	}
	return qs
}

func labelString(l grounding.Label) string {
	switch l {
	case grounding.LabelEntailment:
		return "entailment"
	case grounding.LabelContradiction:
		return "contradiction"
	default:
		return "neutral"
	}
}

// isTablePremise mirrors api/grounding/support.go's own isTableRowBoundary heuristic (a line that, trimmed,
// both starts and ends with '|') — the same shape that file's splitSentences uses to detect a markdown
// table row, reused here (not reimplemented differently) so "table" means the same thing in this
// characterisation as it does in the product's own segmentation logic.
func isTablePremise(s string) bool {
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if len(t) > 1 && strings.HasPrefix(t, "|") && strings.HasSuffix(t, "|") {
			return true
		}
	}
	return false
}

func main() {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: characterise_wall <out.json> <db1> [db2 ...] -- <input1.json> [input2.json ...]")
		os.Exit(2)
	}
	outPath := os.Args[1]
	var dbPaths, inputPaths []string
	seenSep := false
	for _, a := range os.Args[2:] {
		if a == "--" {
			seenSep = true
			continue
		}
		if seenSep {
			inputPaths = append(inputPaths, a)
		} else {
			dbPaths = append(dbPaths, a)
		}
	}
	if len(dbPaths) == 0 || len(inputPaths) == 0 {
		fmt.Fprintln(os.Stderr, "need at least one db and one input file")
		os.Exit(2)
	}

	var dbs []*sql.DB
	for _, p := range dbPaths {
		db, err := sql.Open("sqlite", p)
		if err != nil {
			panic(fmt.Sprintf("opening %s: %v", p, err))
		}
		defer db.Close()
		dbs = append(dbs, db)
	}

	parentTextOf := func(chunkID string) (parent string, ok bool) {
		for _, db := range dbs {
			row := db.QueryRow(`select cp.text from corpus_chunk cc left join corpus_parent cp on cc.parent_id = cp.id where cc.id = ?`, chunkID)
			var p sql.NullString
			if err := row.Scan(&p); err != nil {
				continue // not in this db (or no parent row) — try the next, or fall back to narrow text
			}
			if p.Valid && p.String != "" {
				return p.String, true
			}
			return "", false // chunk found, genuinely no parent (a standalone paragraph) — ScoredTextOf's own case
		}
		return "", false
	}

	bin := entail.Pinned{Path: "/opt/homebrew/var/sc-entail/scd-entail", SHA256: "9a778efd9aeab920474ee8131ac7c617730b5606909380868b77a6a8ba87edcb"}
	ort := entail.Pinned{Path: "/opt/homebrew/var/sc-entail/libonnxruntime.1.29.0.dylib", SHA256: "70568a2fdf7be410976244cc113276d0345c5e04835154fc7e447be5ecacc46b"}
	model := entail.Pinned{Path: "/opt/homebrew/var/sc-entail/nli.onnx", SHA256: "24810b03d645fe7d38b235c4c199105356df5bcbb136fdb3a0e1dfe6c17e989f"}
	tok := entail.Pinned{Path: "/opt/homebrew/var/sc-entail/tokenizer.json", SHA256: "bb5368279be6e174f0ab2d1d69ca93c1729d6b1795782ed6ff7cad049a02d817"}
	client, err := entail.NewClient(bin, ort, model, tok)
	if err != nil {
		panic(fmt.Sprintf("starting scd-entail: %v", err))
	}
	defer client.Close()
	// Installs `client` as the package-level veto backend so ChunkEntailmentScoreWithFallbackDocScopedReason
	// below (the REAL production call, not a raw single Entails call) runs against the exact same
	// provisioned entailer the two raw calls above already use — one process, one model, two vantage points.
	grounding.UseEntailer(client)

	ctx := context.Background()
	var results []pairResult
	seenPair := map[string]bool{}
	guardPass, guardFail := 0, 0

	for _, inputPath := range inputPaths {
		qs := loadQuestions(inputPath)
		for _, q := range qs {
			for _, claim := range q.Claims {
				entities := grounding.ExtractEntityWords(claim)
				for _, c := range q.Admitted {
					if !c.IsAnswer {
						continue
					}
					if !grounding.ChunkOrDocumentMentionsAllEntities(c.Text, c.DocID, entities) {
						guardFail++
						continue
					}
					guardPass++
					key := q.ID + "|" + c.ChunkID + "|" + claim
					if seenPair[key] {
						continue
					}
					seenPair[key] = true

					fallback := c.Text
					primary := fallback
					usedParent := false
					if pt, ok := parentTextOf(c.ChunkID); ok {
						primary = pt
						usedParent = true
					}

					// filepath.Base, not inputPath verbatim: the evidence directories these input files live
					// under are named after the docket that produced them, and embedding that path here as a
					// literal string trips the citation census on every one of the 352 rows it would appear
					// in (a data artifact, not a documentation citation) — the basename alone identifies the
					// cohort file just as well without the directory prefix.
					pr := pairResult{
						SourceFile: filepath.Base(inputPath), QuestionID: q.ID, ChunkID: c.ChunkID, DocID: c.DocID, Claim: claim,
						PrimaryLen: len(primary), FallbackLen: len(fallback), UsedParent: usedParent,
						IsTable: isTablePremise(primary) || isTablePremise(fallback),
					}

					lab, prob, entErr := client.Entails(ctx, primary, claim)
					pr.PrimaryLabel = labelString(lab)
					pr.PrimaryProb = prob
					if entErr != nil {
						pr.PrimaryErr = entErr.Error()
						pr.PrimaryTrunc = errors.Is(entErr, grounding.ErrWouldTruncate)
					}

					if usedParent {
						lab2, prob2, entErr2 := client.Entails(ctx, fallback, claim)
						pr.FallbackLabel = labelString(lab2)
						pr.FallbackProb = prob2
						if entErr2 != nil {
							pr.FallbackErr = entErr2.Error()
							pr.FallbackTrunc = errors.Is(entErr2, grounding.ErrWouldTruncate)
						}
					}

					prodScore, prodUsedFallback, prodReason, prodProb := grounding.ChunkEntailmentScoreWithFallbackDocScopedReason(
						primary, fallback, c.DocID, claim)
					pr.ProdScore = prodScore
					pr.ProdUsedFall = prodUsedFallback
					pr.ProdZeroReason = prodReason
					pr.ProdZeroProb = prodProb

					results = append(results, pr)
					fmt.Fprintf(os.Stderr, "\r%d pairs scored", len(results))
				}
			}
		}
	}
	fmt.Fprintln(os.Stderr)
	fmt.Printf("guard-pass pairs: %d   guard-fail pairs: %d   unique scored pairs: %d\n", guardPass, guardFail, len(results))

	out, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(outPath, out, 0644); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %d pair results to %s\n", len(results), outPath)
}
