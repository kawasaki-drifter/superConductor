# REPORT-L2.5 — the retrieval funnel's deterministic spine (RRF fusion + keep 3–5)

**Gate green. I proved each of the four gates bites on a real violation. Awaiting the reviewer's mutant
pass — I cannot declare this done.**

Built to `gates/L2.5/CONTRACT.md` (frozen `2026-07-20`, `REVIEW-L2.5.md`). Home is `services/knowledge`
(package `knowledge`), as the reviewer froze it — the funnel's pure stages sit beside the L2.2 store,
add no import surface, and did not need a subpackage.

## What I built

`services/knowledge/funnel.go` — one new file, `store.go` untouched. The two **pure** stages of the
docs/01 §7 precision funnel (the model-bound stages — dense embed, cross-encoder rerank — are the LIVE
half, deferred with its revival condition in the contract):

- **`type Candidate struct { ChunkID string; Score float64 }`** — one hit from a single retriever, in
  that retriever's best-first order (position is rank). `Score` is carried but **never read** by fusion;
  it exists only so a score-summing impl is expressible and therefore catchable (G25b).
- **`const RRFk = 60`** — the standard RRF rank-damping constant, named not buried.
- **`const FinalMax = 5`** — the "5" of "keep 3–5". The floor of 3 is availability-bound (the funnel
  never invents chunks) and so is not a constant.
- **`func FuseRRF(lists ...[]Candidate) []string`** — Reciprocal Rank Fusion: a chunk's fused weight is
  `Σ 1/(RRFk + rank)` over the lists it appears in, `rank` 1-based per list. Score is never read. Ties
  in fused weight break by **ChunkID ascending** — the keys are collected into a slice and `sort.Slice`d,
  so Go's randomised map iteration can never leak into the result. Each id once, best first.
- **`func Trim(ordered []string) []string`** — returns at most `FinalMax`, order preserved, **no
  padding**. The guard against the v1 unbounded-read-path defect.

### Design decisions (nothing the gate reads was invented — the contract froze the effects)

- **Rank-based only.** Fusion sums `1/(RRFk+rank)`; the `Score` field is deliberately dead to it. This
  is the frozen "no score normalisation" decision, not a choice of mine.
- **Determinism by construction.** I collect map keys then sort by `(weight desc, ChunkID asc)`. I never
  range the map into the output. Ascending ChunkID is the frozen tie-break.
- **`Trim` is a cap, never a pad or a reorder.** `len > FinalMax ⇒ ordered[:FinalMax]`, else `ordered`
  unchanged.

## Gate state — `gates/L2.5/` GREEN, each gate proven to bite

```
go build ./...                                              # clean (exit 0)
go test -tags gate ./gates/L2.5/                            # ok — all four gates GREEN
go test -tags gate ./gates/L2.2/ ./gates/L3/l35/           # ok — existing gates unaffected
go test ./services/knowledge/                              # ok — L2.2 store tests still green
```

Per §6 ("prove any check bites before trusting its green") I applied throwaway mutants — each reverted,
none committed — to confirm the reviewer's gates catch real defects on *my* code:

| gate | throwaway mutant I applied | result |
|---|---|---|
| **G25a** consensus | fuse only the first list (`li > 0 { continue }`) | **RED** — single-list rank-1 x-chunk floated over consensus y-chunk |
| **G25b** ignores score | sum `Candidate.Score` instead of `1/(RRFk+rank)` | **RED** — x-chunk's raw 1000 floated it over better-ranked y-chunk |
| **G25c** deterministic tie | tie-break ChunkID **descending** | **RED** — got `[b,a]`, want `[a,b]` |
| **G25d** keep 3–5 bound | `Trim` returns `ordered` uncapped | **RED** — 8 out for an 8-in long list |

**a & b are non-redundant — proven:** the G25b score-sum mutant **passed G25a** (G25a's scores agree
with its RRF answer, so summing them still ranks y-chunk first) while failing G25b. Exactly the reviewer's
claim in `REVIEW-L2.5.md`: G25a isolates second-list-blindness, only G25b's weaponised Score catches
score-summing.

## `/v1/status exercised` — why this unit registers no capability (same as L3.5)

`FuseRRF`/`Trim` are pure library functions with no runtime call site yet — nothing serves them. Like the
L3.5 salience ranker (also a pure deterministic unit), they register **no** capability, so there is no
`exercised` state to report. The `exercised` ledger is a fact about a *fired runtime capability*; these
stages become exercisable only when the **LIVE serving path** wires them into the funnel's end-to-end
entry point — which is the deferred LIVE half (embedder + reranker + real corpus), itself downstream of
the H2 serving-path hole. No stub, no fake registration: absence is the honest representation of a
capability that has no call site (§6).

## HOLES

- **The LIVE half is the substance of the funnel and remains deferred** (contract's own decision, not a
  gap I opened): dense ANN over `sqlite-vec`, cross-encoder rerank (`mxbai-rerank`), and the end-to-end
  entry point that chains `dense+BM25 → FuseRRF → rerank → Trim`. Its revival condition is L1.3 landing
  the always-resident embedder + reranker and a retrieval golden set (S.6). **Nothing today calls
  `FuseRRF`/`Trim`** — they are correct and gated but unwired. That is by design, but it means L2.5-det
  advances the critical path only halfway: the L3.3/L3.4 LIVE halves need the *wired* funnel, not just
  these two pure functions.
- **No caller means no field-real exercise of `Candidate.Score` being ignored end-to-end.** The gate
  proves fusion ignores Score on hand-fed input; only the LIVE half proves the *real* retrievers' scores
  never leak in. Recorded, not fixable now (freezing the retriever surface is the forbidden invention).
- **`Trim`'s floor of 3 is unenforced by design and unobservable here.** The contract makes the floor
  availability-bound (the funnel returns fewer than 3 when fewer than 3 exist, never padding). There is
  no gate on "≥3 when ≥3 available" because that is a property of the *upstream corpus*, not of `Trim`.
  Correct, but worth naming: the "3" of "keep 3–5" has no deterministic guard, only the LIVE corpus.

## On `GATES.md`/`CONTRACT.md`

Nothing I think is wrong. The contract's signatures are clean and the four gates are two-sided and
non-redundant (a & b proven so above). One observation, not an objection: `RRFk`'s exact value is
explicitly **not** gated (the contract says so, and G25a/b/c hold for any k ≥ 1 because they compare
ranks within one k). That is the right call — it leaves the constant a stated default, not a frozen
number the builder must match — I note it only so the reviewer's mutant pass doesn't spend a mutant
trying to catch a k-change that no gate observes.

Then stopped. The reviewer's mutant pass is what makes this green sufficient.
