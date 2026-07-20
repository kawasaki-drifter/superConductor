# `gates/L2.5` — the retrieval funnel: the frozen contract

*`docs/01-ARCHITECTURE.md` §7 owns the funnel; `docs/02-DELIVERABLES.md` L2.5 owns the scope. This owns the
signatures. It does not restate them — read §7 first.*

The funnel, verbatim from `docs/01 §7`:

> **Retrieval — a precision funnel:** dense (meaning) **+** BM25 via FTS5 (exact tokens) **→ fuse with
> Reciprocal Rank Fusion** (rank-based, no score normalisation) **→ rerank** the ~50 candidates with a
> cross-encoder **→ keep 3–5.**

Home: `services/knowledge/` (`docs/05-REPO.md` §2 — "corpus + record + **retrieval**"). No home hole.

---

## The two halves — and why this gate is the deterministic one

The funnel has a deterministic spine and a model-bound skin, and they fail in different ways, so they are gated
apart — the same split already used for L0.4, L0.5, L3.3 and L3.4.

| stage | needs | gated |
|---|---|---|
| dense retrieval (embed the query, ANN over `sqlite-vec`) | the always-resident **embedder** | **LIVE — deferred** |
| BM25 via FTS5 | the store (`Retrieve`, L2.2 — done) | done at L2.2 |
| **RRF fusion — rank-based, no score normalisation** | nothing; pure | **THIS GATE** |
| cross-encoder rerank of the ~50 shortlist | the always-resident **reranker** (`mxbai-rerank`) | **LIVE — deferred** |
| **keep 3–5 — the final bound** | nothing; pure | **THIS GATE** |

**This gate freezes and observes only the two pure stages: the fusion and the final bound.** Both are frozen
*decisions* in `docs/01 §7` ("rank-based, no score normalisation"; "keep 3–5"), and both have a v1-class defect
they exist to catch — fusion done by summing raw scores, and an unbounded result set leaving the read path.

Every property below is observed by handing the pure functions their inputs **directly** — no store, no
embedder, no reranker, no model. The values checked are the production code's own outputs, so the fusion stage
may be reported **Operational**, not merely compiled.

## `services/knowledge` — the frozen deterministic surface

```go
package knowledge

// Candidate is one hit from a SINGLE retriever (dense OR BM25), in that retriever's own
// best-first order — position is rank. Score is that retriever's raw score and is NOT
// comparable across retrievers, which is the whole reason fusion is rank-based
// (docs/01 §7: "no score normalisation"). FuseRRF MUST NOT read Score; the field exists so
// that a score-summing implementation is expressible — and therefore catchable.
type Candidate struct {
	ChunkID string
	Score   float64
}

// FuseRRF fuses per-retriever candidate lists by Reciprocal Rank Fusion. Each input slice is
// one retriever's hits in best-first order; a candidate's RANK is its 1-based position in that
// slice. A chunk's fused weight is the sum over the lists it appears in of 1/(RRFk + rank);
// SCORE IS NOT READ. Higher fused weight ranks earlier. Ties in fused weight break
// deterministically by ChunkID ascending, so Go map-iteration order can never leak into the
// result. Each chunk id appears once. Returns fused ids, best first.
func FuseRRF(lists ...[]Candidate) []string

// RRFk is the RRF rank-damping constant (the standard 60). Exported so the fusion's constant is
// stated, not a magic number in a loop. Its exact value is not gated; the rank-based *shape* is.
const RRFk = 60

// FinalMax is the funnel's kept-set upper bound — the "5" of "keep 3–5" (docs/01 §7, docs/02
// L2.5). The floor of 3 is availability-bound — the funnel never invents chunks to reach it —
// and so is not a constant; the cap is absolute.
const FinalMax = 5

// Trim is the funnel's final stage: it returns at most FinalMax ids from an already-ordered
// result, order preserved. It is the one guard against the v1 defect of an unbounded result set
// leaving the read path (a /picture endpoint shipped with no limit cap). Fewer than FinalMax in
// ⇒ all of them out — the funnel does not pad.
func Trim(ordered []string) []string
```

## Forbidden

- **No score normalisation in fusion.** Fusion reads rank, never `Candidate.Score`. A doc that is rank-1 in
  one retriever must not beat a doc that is present (even at worse rank) in *both* — consensus is the point of
  RRF, and it is a rank effect, not a score effect.
- **No nondeterministic fusion.** Equal fused weight ⇒ ChunkID-ascending order, every call. Ranging a map
  without sorting is the defect.
- **No unbounded kept set.** `Trim` never returns more than `FinalMax`. There is no variant that does.
- **`Trim` never pads.** Fewer than `FinalMax` ids in ⇒ exactly those out, in order. It does not invent ids to
  reach the floor of 3.

## The LIVE half — DEFERRED, with its revival condition

**Not gated here, and not stubbed here.** The end-to-end funnel — embed the query, dense ANN + BM25 over a real
corpus, fuse, cross-encoder rerank the ~50, keep 3–5 — needs the two always-resident models (`embed`,
`rerank`) and a golden corpus. Its gate is `//go:build livegate`, CI-green-necessary-not-sufficient
(`docs/03 §4`).

**Revival condition:** when L1.3 serving lands the always-resident **embedder** and **reranker** and a retrieval
golden set exists (S.6). Only then can the funnel's end-to-end entry point (dense+BM25→fuse→rerank→3–5) be
frozen against real model APIs — freezing it now would mean inventing the embedder/reranker call surface, which
is exactly the invention this discipline forbids. The LIVE property to gate then: **rerank measurably reorders
the fused shortlist, and the kept 3–5 come from the reranked order — not the fused order** (i.e. the reranker is
wired, not bypassed), against real models on a real corpus.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Created — deterministic half (FuseRRF, Trim, bounds). | Gate the next critical-path unit; its absence blocks the L3.3/L3.4 LIVE halves. LIVE rerank/dense half deferred with a named revival condition. |
