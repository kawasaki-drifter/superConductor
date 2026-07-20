# TODO — L2.5 (retrieval funnel, deterministic half: RRF fusion + keep 3–5)

Gated by REVIEW-L2.5.md. Home: `services/knowledge/` (store.go already there — add funnel.go).
Gate: `gates/L2.5/g25_funnel_test.go` (package l25). No GATES.md — the gate file IS the definition.

## Gap analysis vs CONTRACT.md + g25_funnel_test.go

Frozen surface to add to package `knowledge`, all in a NEW file `funnel.go` (store.go untouched):

- [ ] `type Candidate struct { ChunkID string; Score float64 }`
- [ ] `const RRFk = 60`
- [ ] `const FinalMax = 5`
- [ ] `func FuseRRF(lists ...[]Candidate) []string`
      — rank-based: weight[id] += 1/(RRFk + rank), rank 1-based per list. **NEVER read Score.**
      — sort: weight DESC, tie → ChunkID ASC. Each id once. Best first.
- [ ] `func Trim(ordered []string) []string`
      — at most FinalMax, order preserved, NO padding.

## What each gate demands (so I build to the effect, not the example)

- G25a consensus: y in both lists beats x rank-1 in one → rank sum, both lists read.
- G25b ignores score: x has Score 1000 but worse blended rank → must NOT read Score.
- G25c deterministic tie: equal weight → ChunkID asc, stable across 50 calls (no bare map range).
- G25d bound: FinalMax==5; Trim cuts long→first 5; short passes unpadded; distinct lengths stay distinct.

## Plan
1. Write funnel.go with the five symbols. Pure, no store/model dependency.
2. `go build ./...` clean; `go test -tags gate ./gates/L2.5/` GREEN.
3. Confirm existing gates unaffected (separate packages). Commit.
4. `/v1/status` exercised check + REPORT-L2.5.md with HOLES. Reviewer's mutant pass = done.

## HOLES
- (none yet)
