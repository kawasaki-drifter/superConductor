# TODO — `gates/report-scoped-retrieval` (`G-RSR`, `24REPORT-P1` retrieval layer)

Source: `REVIEW-r343` (gate authored), `REVIEW-r344` (confirms this is the one RED-and-waiting unit).
`CONTRACT.md` + `g_rsr_scoped_retrieval_test.go` are frozen — implementing to them, not touching them.

## Plan

1. `services/knowledge/store.go`: add `DocIDs []string` to `RetrieveQuery` (§2). Nil/empty = unscoped,
   byte-identical (RSR-3). Non-empty = SQL `WHERE ... AND c.doc_id IN (...)` on BOTH the FTS-match branch
   and the no-text branch, evaluated before `ORDER BY ... LIMIT` — never a Go-side post-filter (RSR-1,
   RSR-4: unknown id -> zero rows via the SQL IN clause matching nothing, never a fallback).
2. `services/knowledge/dense.go`: add new sibling function `RetrieveDenseScoped(ctx, queryVec, topK,
   docIDs) ([]Chunk, error)`. Leave `RetrieveDense` untouched (3 call sites + 1 frozen gate use its
   3-arg form). Scope via the same SQL `doc_id IN (...)` restriction on the candidate-gathering query,
   before scoring/sorting/cutting to `topK` (RSR-2).
3. Shared helper for the `IN (...)` clause + args construction (both call sites need it).
4. Build + run the gate: `CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/report-scoped-retrieval/...`
   — all four (`RSR-1..4`) must go GREEN.
5. Run the full non-gate build + regression on `services/knowledge` and the frozen `gates/engine-words-seam`
   (uses `RetrieveDense`'s 3-arg form — must stay untouched/green).
6. Integrity checks per CLAUDE.md: citations, lineage, TestG09, tripwire.
7. Write `REPORT-report-scoped-retrieval.md` with HOLES (same residuals CONTRACT §5 already names — do
   not re-litigate, just confirm unaffected).

## HOLES

(none yet — filled in after building, if any surface)
