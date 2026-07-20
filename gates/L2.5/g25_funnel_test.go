//go:build gate

// Gate L2.5 — the retrieval funnel's DETERMINISTIC spine: rank-based RRF fusion + the "keep 3–5"
// bound. docs/02-DELIVERABLES.md L2.5 · docs/01-ARCHITECTURE.md §7 · ./CONTRACT.md
//
// Written against ./CONTRACT.md's frozen signatures WITHOUT reading any funnel implementation —
// none exists (services/knowledge holds only store.go: Store/Retrieve/Chunk, the L2.2 primitives).
// FuseRRF, Trim, Candidate, RRFk and FinalMax are not defined yet, so this file DOES NOT COMPILE,
// and `go test -tags gate ./gates/L2.5/` is RED. That is the correct pre-build state: a gate
// committed before its implementation, red until built — the same shape as A03. When the builder
// lands the deterministic funnel spine it goes green; the reviewer's mutant pass then makes it done.
//
// DETERMINISTIC, not LIVE. Every property is observed by handing FuseRRF/Trim their inputs directly
// — no store, no embedder, no reranker, no model. The values checked are the production code's own
// outputs, so the fusion stage may be reported Operational. The LIVE property — dense+BM25 over a
// real corpus, cross-encoder rerank wired (not bypassed), 3–5 from the reranked order — is deferred
// with its revival condition in ./CONTRACT.md ("The LIVE half").
//
// The load-bearing invariant: fusion is a RANK effect, never a SCORE effect (docs/01 §7,
// "no score normalisation"), and it is deterministic. Candidate.Score exists ONLY so a
// score-summing implementation is expressible — and therefore catchable (G25b).
package l25

import (
	"fmt"
	"testing"

	"superconductor/services/knowledge"
)

// eq reports whether two id slices are identical in order.
func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// G25a — RRF rewards CONSENSUS: a chunk present in BOTH retrievers outranks a chunk that is rank-1
// in only ONE. This is the defining property of Reciprocal Rank Fusion and the reason the funnel
// runs dense AND BM25 (docs/01 §7). The scores here agree with the RRF answer, so this gate isolates
// "did you fuse both lists" — a fusion blind to the second list (or returning the first list) puts
// x-chunk first and fails. weight(y)=1/62+1/61 ≈ 0.03252 > weight(x)=1/61 ≈ 0.01639.
func TestG25a_FusionRewardsConsensus(t *testing.T) {
	dense := []knowledge.Candidate{{ChunkID: "x-chunk", Score: 0.9}, {ChunkID: "y-chunk", Score: 0.8}}
	bm25 := []knowledge.Candidate{{ChunkID: "y-chunk", Score: 0.95}}

	got := knowledge.FuseRRF(dense, bm25)
	want := []string{"y-chunk", "x-chunk"}
	if !eq(got, want) {
		t.Fatalf("consensus not rewarded: y-chunk is in both lists and must outrank single-list "+
			"rank-1 x-chunk.\n got=%v\nwant=%v", got, want)
	}
}

// G25b — fusion is RANK-BASED, NOT SCORE-BASED (docs/01 §7, "no score normalisation"). x-chunk
// carries a crushing raw score (1000) but a worse blended RANK than y-chunk. Rank-based RRF ranks
// y-chunk first; an implementation that sums or normalises Candidate.Score ranks x-chunk first and
// fails. This is the exact v1-class defect the "no score normalisation" decision exists to forbid.
//   weights: y=1/62+1/61≈0.03252 · x=1/61+1/63≈0.03227 · z=1/63+1/62≈0.03200  ⇒ [y, x, z]
//   score-sum would give: x=1007, y=10, z=8.5                                 ⇒ [x, y, z]  (wrong)
func TestG25b_FusionIgnoresScore(t *testing.T) {
	dense := []knowledge.Candidate{
		{ChunkID: "x-chunk", Score: 1000},
		{ChunkID: "y-chunk", Score: 1},
		{ChunkID: "z-chunk", Score: 0.5},
	}
	bm25 := []knowledge.Candidate{
		{ChunkID: "y-chunk", Score: 9},
		{ChunkID: "z-chunk", Score: 8},
		{ChunkID: "x-chunk", Score: 7},
	}

	got := knowledge.FuseRRF(dense, bm25)
	want := []string{"y-chunk", "x-chunk", "z-chunk"}
	if !eq(got, want) {
		t.Fatalf("fusion read Score instead of rank: x-chunk's raw score must NOT float it to the "+
			"top over the better-ranked y-chunk.\n got=%v\nwant=%v", got, want)
	}
}

// G25c — fusion is DETERMINISTIC and ties break by ChunkID ASCENDING. The two chunks have equal
// fused weight (each is rank-1 in one list, rank-2 in the other); the frozen tie-break is ChunkID
// ascending, so the result is ["a-chunk","b-chunk"] on EVERY call. list A is deliberately ordered
// [b-chunk, a-chunk] so that a "preserve first-list order on ties" implementation would emit
// ["b-chunk","a-chunk"] and fail — only an ID-ascending tie-break passes. Ranging a map without
// sorting varies across the 50 calls (Go randomises map iteration) and fails.
func TestG25c_DeterministicTieBreakByID(t *testing.T) {
	dense := []knowledge.Candidate{{ChunkID: "b-chunk", Score: 0.5}, {ChunkID: "a-chunk", Score: 0.4}}
	bm25 := []knowledge.Candidate{{ChunkID: "a-chunk", Score: 0.5}, {ChunkID: "b-chunk", Score: 0.4}}
	want := []string{"a-chunk", "b-chunk"}

	for i := 0; i < 50; i++ {
		got := knowledge.FuseRRF(dense, bm25)
		if !eq(got, want) {
			t.Fatalf("tie not broken deterministically by ChunkID ascending on call %d.\n got=%v\nwant=%v",
				i, got, want)
		}
	}
}

// G25d — the funnel keeps 3–5: the FinalMax cap is 5, Trim enforces it, and Trim never pads. The
// upper bound is the guard against the v1 defect of an unbounded result set leaving the read path.
// Both directions are checked: a longer list is cut to exactly the first FinalMax in order (catches
// a missing cap / a reorder), and a shorter list passes through untouched (catches padding to the
// floor of 3, which the funnel must never do — it cannot invent chunks).
func TestG25d_KeepThreeToFiveBound(t *testing.T) {
	if knowledge.FinalMax != 5 {
		t.Fatalf("FinalMax must be 5 — the cap of \"keep 3–5\" (docs/01 §7); got %d", knowledge.FinalMax)
	}

	long := []string{"c1", "c2", "c3", "c4", "c5", "c6", "c7", "c8"}
	got := knowledge.Trim(long)
	want := []string{"c1", "c2", "c3", "c4", "c5"}
	if !eq(got, want) {
		t.Fatalf("Trim must cut to the first %d in order.\n got=%v\nwant=%v", knowledge.FinalMax, got, want)
	}

	short := []string{"c1", "c2", "c3"}
	got = knowledge.Trim(short)
	if !eq(got, short) {
		t.Fatalf("Trim must not pad a short list — the funnel does not invent chunks.\n got=%v\nwant=%v",
			got, short)
	}

	// A guard so the two cases above can never both pass a degenerate Trim (e.g. one that returns a
	// fixed 5-element constant): the outputs must differ in length exactly as their inputs do.
	if len(knowledge.Trim(long)) == len(knowledge.Trim(short)) {
		t.Fatalf("Trim collapsed distinct-length inputs to one length: %s",
			fmt.Sprintf("long→%d short→%d", len(knowledge.Trim(long)), len(knowledge.Trim(short))))
	}
}
