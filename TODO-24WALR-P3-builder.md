# TODO — `24WALR-P3` (builder, `gates/worthalook-resolve` §2b, `G-WALR-d`)

## PHASE 1 — gap analysis

`G-WALR-d` (REVIEW-r276) is RED: `cmd/scd/worthalook.go`'s `chunkDocIDs` builds its chunk-id→doc-id map
with one `st.Retrieve(ctx, RetrieveQuery{TopK: knowledge.MaxLimit})` bulk scan — capped at 1,000 rows,
ordered by chunk id. Once the corpus exceeds the cap and the cited chunk sorts past it, the map never
contains it, so `resolveWorthALookDocID` returns `""` for a record that genuinely has a resolvable
citation (`24WALR-P3`, measured live on the deployed appliance's ~43.8k-chunk corpus).

CONTRACT §0 names no fix shape. §4 already names the owed mutant (`scan-not-lookup`): the fix must be a
TARGETED per-citation lookup, not something that happens to also pass at small scale — a mutant that
reverts to the capped bulk scan must re-red `G-WALR-d` while `G-WALR-a`/`G-WALR-c` (both far under the
cap) stay green. That is the design constraint, not a style preference.

## PHASE 2 — build

1. Add `(*knowledge.Store).DocIDsForChunks(ctx, chunkIDs []string) (map[string]string, error)` —
   `services/knowledge/store.go`. One `SELECT id, doc_id FROM corpus_chunk WHERE provenance <> '' AND id
   IN (...)` sized to the DISTINCT ids asked for, never to the corpus. Correct at any corpus size because
   it never orders/limits by id at all — there is no cap to sort past. Honest absence (missing id simply
   not a map key) on no match, same as the bulk scan's existing contract. `withheldEngineWords`/
   `corpusReadFailure` wrapping, matching `Retrieve`/`chunkSources`'s existing idiom.
2. `cmd/scd/worthalook.go`: `handleWorthALook` now ranks+caps FIRST, collects the Measured-claim citation
   chunk ids of only the rows actually being served (`measuredCitationChunkIDs`, factored out of
   `resolveWorthALookDocID`'s existing per-claim-class walk so the two stay in sync), then resolves via
   the new targeted method instead of the old bulk `chunkDocIDs`. Removed `chunkDocIDs` entirely (dead
   once the targeted path replaces its only caller).
3. Stale comment fix: `cmd/scd/verbs.go`'s `toWireSpans` doc comment called the old bulk function
   "separately-broken" — no longer true, reworded to name the current function instead of leaving a false
   claim in a comment I was touching the neighbourhood of anyway.

## STATUS

- `CGO_ENABLED=1 go build ./...` — clean.
- `sh scripts/citations.sh --check` — violations=0.
- `sh scripts/lineage.sh --check` — violations=0.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — ok.
- `go test -tags gate -run 'TestGWALR' ./gates/worthalook-resolve/` — GREEN after committing
  (`ed1dfb9dd`): `TestGWALRd_DocIDResolvesPastTheCap` PASS (6.32s), `TestGWALRc_MixedClassAnswerStillResolvesDocID`
  (regression) PASS (6.91s). Unit done; mutant pass (`scan-not-lookup`, CONTRACT.md §4) is reviewer-lane.

## HOLES

- None new. CONTRACT §3's two pre-existing holes (R3-1(b) UI nav, latent-vs-measured framing of
  `24WALR-P1` itself) are untouched by this fix — out of this unit's scope.
