# TODO — `24THREAD-P1` (builder, `gates/L3.7` T9, `REVIEW-r278`)

## PHASE 1 — gap analysis

`REVIEW-r278` gated T9 (CONTRACT.md §1 T9, §2 item 6, §5 item 7): `threadChunks` (`cmd/scd/verbs.go`)
re-fetches a thread's prior cited chunks by building a map over `e.corpus` — a boot-time (production) or
fixture (gate) SNAPSHOT bounded by whatever caps ordinary retrieval's own admission (`knowledge.MaxLimit`
in production, via `provisionedCorpus`). A cited chunk whose id sorts past that cap is silently and
permanently absent — the operator hit this live on 2026-10-13 ~07:57 (turn 1 cited three real chunks; the
follow-up's own re-fetch found none of them).

Fix direction named, not prescribed: a targeted, uncapped by-id lookup, same shape
`knowledge.Store.DocIDsForChunks` already took for `24WALR-P3`.

## PHASE 2 — build

1. `services/knowledge/store.go`: add `(*Store).ChunksByID(ctx, chunkIDs []string) ([]Chunk, error)` — one
   `SELECT ... FROM corpus_chunk WHERE provenance <> '' AND id IN (...)`, same column set / parent join /
   `classCol` handling as `retrieveCorpus`'s own scan, same `corpusReadFailure`/`chunkSources` discipline
   `DocIDsForChunks` uses. DONE.
2. `cmd/scd/verbs.go`: add `chunksByID func(ids []string) []knowledge.Chunk` to `verbEngine`; rewrite
   `threadChunks` to collect the ordered, deduplicated citation ids across a thread's turns, call
   `e.chunksByID` once, and re-assemble in citation order (never a map built over `e.corpus`). DONE.
3. `cmd/scd/verbs_prod.go`: wire `chunksByID: s.threadChunksByID`, a closure over
   `s.store.Load().ChunksByID` (mission-only, same discipline `provisionedCorpus` uses). DONE.
4. `cmd/scd/verbs_gate.go`: CONTRACT §2 item 6's fixture — `threadScaleChunk`
   (`thread-scale-cited-1`/`SCALESENT-9042...`), two keyword branches (`scalecheck seed`/`scalecheck echo`)
   in `scriptedModel.Turn`, and `chunksByID` wired over a superset the live store's targeted query stands
   in for. DONE, but see the wiring correction below — the first draft was vacuous.

## PHASE 2b — the wiring correction (own finding, not CONTRACT's)

CONTRACT §2 item 6's own text says `e.retrieve` should be built over `fixtureCorpus` PLUS `threadScaleChunk`
as a STATIC superset, and separately argues (via `fixtureRetrieve`'s ranking) that the new, zero-overlap
chunk would be "the one dropped on every PRE-EXISTING fixture question." **Measured, not assumed: this is
wrong at the actual call site.** `retrieveKnown` calls `e.retrieve(query, knowledge.RerankedMax)` —
`RerankedMax` is 8, not `knowledge.FinalMax` (5), which several comments in `verbs_gate.go` (predating the
24RETR-P3 reranker retirement, commit `c521a3c54`) still assume. `fixtureRetrieve` returns
`min(len(corpus), k)` WITHOUT dropping zero-overlap rows at any k — so a static 6-chunk superset is NEVER
selective at k=8, and `threadScaleChunk` would reach every question's drafting context via ordinary
retrieval regardless of whether `threadChunks` were ever fixed.

**Confirmed by direct test** (the "prove it bites" discipline): with the static-superset wiring, T9 passed
even against the OLD, broken (map-over-`e.corpus`) `threadChunks` — a vacuous gate. Fixed by scoping the
superset to the ONE query it is reserved for (`scalecheck seed`); every other question (including
`scalecheck echo`) gets `fixtureRetrieve(fixtureCorpus)` alone, so `threadScaleChunk` is categorically
unreachable through ordinary retrieval except via `threadChunks`'s own by-id re-fetch. Re-confirmed: RED
against the old `threadChunks` under this wiring, GREEN under the fix. Full argument in
`REPORT-24THREAD-P1-builder.md`.

## PHASE 2c — the P48 seam-site census (not a gate, a prior builder's own standing instrument)

`services/knowledge/zz_p48_destroyed_message_probe_test.go` parses every call site of
`withheldEngineWords` and fails if one isn't in its own `p48SiteRoute` map. `ChunksByID` is a new call
site; routed it (driven call + map entry) the same way `DistinctDocIDs`/`RetrieveDoc`/`DocumentSummaries`
already are, so it does not become a second instance of the gap `DocIDsForChunks` (`24WALR-P3`) already
left in that census. `DocIDsForChunks` and `RepairRecordAnchor` are STILL unrouted — pre-existing, not
fixed here (HOLES, below).

## Gate state at session end

```
go test -tags gate -count=1 -v ./gates/L3.7/...   → ok (T1,T2,T3,T4,T5a,T5b,T6,T7,T8,T9 all PASS)
sh scripts/citations.sh --check                    → violations=0
sh scripts/lineage.sh --check                       → violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/ → ok
```

CONTRACT §2 item 5 / §5 item 7's regression sweep:

```
gates/compute                    → ok
gates/ask-dispatch                → FAIL, all 5 subtests — PRE-EXISTING (terminalResult.Body decode,
                                     8e8a5951d/L3.8), independently named in CONTRACT.md change log #2
gates/verbs-substance (G-VSUB-a) → FAIL — PRE-EXISTING (servedOnly/B7, 24CONF-P40/D-30), independently
                                     named in CONTRACT.md change log #2 and REVIEW-r278 §1
gates/grounding-frame-class       → FAIL (G-FRC-w only) — PRE-EXISTING, same D-30-bound reason,
                                     independently named in CONTRACT.md change log #2
```

All three match the CONTRACT's own amended §5 item 5 bar exactly ("no NEW regression caused by this
unit's own fixture/product change") — same subtests, same named root causes, confirmed by direct read of
each failure message against CONTRACT.md's own description, not assumed.

## Owed, not mine: the §5 item 7 mutant pass

Reviewer-owed per `docs/03-METHOD.md` §3: write `l37-scale-recap-to-corpus` (or equivalent) — a mutant
that re-derives `threadChunks`'s re-fetch from `e.corpus` (even refreshed/re-queried, as long as still
bounded by whatever caps ordinary retrieval's snapshot) — and confirm T9 goes RED. I did the equivalent
check by hand (reverting to the literal old `threadChunks` body) as a builder's own sanity check, not as
the recorded mutant pass; see REPORT.

## HOLES

1. **`DocIDsForChunks` (24WALR-P3) and `RepairRecordAnchor` are unrouted in the P48 seam-site census** —
   pre-existing, confirmed predating this session (`DocIDsForChunks` landed at `ed1dfb9dd1`, after the P48
   census's own last update at `7c2773fa8`). Not this unit's scope; flagging so it isn't mistaken for new.
2. **CONTRACT §2 item 6's own ranking argument assumed `knowledge.FinalMax`, not `knowledge.RerankedMax`**
   — measured wrong (PHASE 2b above). Several standing comments elsewhere in `verbs_gate.go` make the same
   assumption (predating `24RETR-P3`'s reranker retirement) — I did not sweep and correct all of them
   (out of this unit's scope; a future round touching retrieval-count assumptions in that file should
   re-read PHASE 2b before trusting any of them).
3. **The §5 item 7 mutant itself is reviewer-owed**, not built here — see above.
