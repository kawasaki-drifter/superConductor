# REPORT — `24THREAD-P1` (builder, `gates/L3.7` T9)

## What I built

`REVIEW-r278` gated T9: `threadChunks` (`cmd/scd/verbs.go`) re-fetched a thread's prior cited chunks by
building a map over `e.corpus` — a boot-time (production, `provisionedCorpus`) or fixture (gate) SNAPSHOT
bounded by whatever caps ordinary retrieval's own admission (`knowledge.MaxLimit` = 1,000 in production). A
citation whose chunk id sorts past that cap is not stale, it is permanently invisible — exactly what the
operator hit live on 2026-10-13.

1. **`services/knowledge/store.go`**: `(*Store).ChunksByID(ctx, chunkIDs []string) ([]Chunk, error)` — a
   TARGETED `WHERE id IN (...)` lookup, one query sized to the caller's own id list, same column set / join
   / `classCol` handling `retrieveCorpus`'s own scan uses, same `corpusReadFailure`/`chunkSources`
   discipline `DocIDsForChunks` already established for `24WALR-P3`. A requested id with no matching row is
   silently absent — honest absence, not an error.
2. **`cmd/scd/verbs.go`**: `verbEngine` gains `chunksByID func(ids []string) []knowledge.Chunk`.
   `threadChunks` now collects the ordered, deduplicated citation ids across a thread's turns and resolves
   them through this seam in ONE call, re-assembling in citation order — never a map built over `e.corpus`.
3. **`cmd/scd/verbs_prod.go`**: `chunksByID: s.threadChunksByID`, a closure over `s.store.Load().ChunksByID`
   — mission-only (thread memory is mission-scoped, CONTRACT T5), same discipline `provisionedCorpus` uses.
4. **`cmd/scd/verbs_gate.go`**: CONTRACT §2 item 6's own fixture — `threadScaleChunk`
   (`thread-scale-cited-1` / `"SCALESENT-9042: ..."`, literal strings matching the gate's own frozen
   constants) and two scripted-model keyword branches (`scalecheck seed` self-cites the chunk measured;
   `scalecheck echo` dumps the full transcript, ungrounded, same idiom the leakprobe echo already uses).

All nine `gates/L3.7` properties are green (T1–T9), `sh scripts/citations.sh --check` /
`sh scripts/lineage.sh --check` / `TestG09` all clean.

## The wiring correction — CONTRACT §2 item 6's own ranking argument was measured wrong

This is the one finding worth reading closely, because it is a case of "prove it bites" catching a gate
that would otherwise have shipped vacuous.

CONTRACT §2 item 6 directs: wire `e.retrieve` over `fixtureCorpus` PLUS `threadScaleChunk` as a static
superset, and argues — citing `fixtureRetrieve`'s own `sort.SliceStable` tie-break — that a zero-overlap
query leaves the new, last-appended chunk "the one dropped on every PRE-EXISTING fixture question." I
implemented exactly that first, built, and ran T9: green. Before trusting it, I checked whether it would
ALSO be green with the OLD, broken `threadChunks` (map-over-`e.corpus`) still in place — the "prove any
check you write bites on a real violation before you trust its green" standing rule. It was.

The reason: `retrieveKnown` calls `e.retrieve(query, knowledge.RerankedMax)`, and `RerankedMax` is 8, not
`knowledge.FinalMax` (5) — several standing comments in `verbs_gate.go` still assume `FinalMax`, predating
the `24RETR-P3` reranker-retirement commit (`c521a3c54`) that changed the real call site. `fixtureRetrieve`
returns `min(len(corpus), k)` WITHOUT ever dropping a zero-overlap row (documented in this file's own "FIFTH
CHUNK" comment, and load-bearing for four other ACCEPTED gates). At k=8 and a 6-chunk corpus, NOTHING is
ever dropped by score — so a static superset handed `threadScaleChunk` to EVERY question's ordinary
retrieval, `scalecheck echo` included, regardless of whether the citation re-fetch worked. T9 was measuring
nothing.

Fixed by scoping the superset to the one question it is reserved for: `e.retrieve` stays
`fixtureRetrieve(fixtureCorpus)` (byte-for-byte unchanged, zero regression risk) for every query except
`scalecheck seed`, which alone gets the superset. `chunksByID` is unconditional — it always resolves from
the full superset, modelling the live store's own uncapped targeted query. Re-ran the same sanity check:
RED against the old `threadChunks` under this wiring (confirmed by reading the echo's own full drafting
context — `thread-scale-cited-1`'s text is genuinely absent), GREEN under the fix. Full commit-by-commit
trail is in the git log (`40b509465` → `7891b699c`, with two TEMP commits in between for the A/B that were
reverted back to a byte-identical diff, confirmed with `git diff`).

I did not edit `gates/L3.7/CONTRACT.md` itself — this is a correction to my OWN fixture wiring in
`cmd/scd/verbs_gate.go`, which is mine to build; the CONTRACT's prose argument is simply wrong about which
constant governs the real call site, named here for the reviewer rather than silently worked around.

## The P48 seam-site census

`services/knowledge/zz_p48_destroyed_message_probe_test.go` (a prior builder's own standing instrument for
`24SPILL-P48`, not a gate) parses every call site of `withheldEngineWords` and fails if one isn't in its own
route map. `ChunksByID` is a new call site; I drove it in the test body and added its route entry, the same
way `DistinctDocIDs`/`RetrieveDoc`/`DocumentSummaries` already are — so it doesn't become a second, fresh
instance of the gap `DocIDsForChunks` already left there. `DocIDsForChunks` and `RepairRecordAnchor` are
STILL unrouted after my fix — confirmed pre-existing (`DocIDsForChunks` landed at `ed1dfb9dd1`, 24WALR-P3,
after this census file's own last update at `7c2773fa8`) — not fixed here, out of this unit's scope.

Also ran the broader `services/knowledge` suite once: several `TestP43*`/`TestProbeAMissionSEALED*` tests
failed on hdiutil/disk-image resource errors ("the free space on the mission's working volume could not be
read", "hdiutil: couldn't eject") — re-ran `TestP43_TheSealedSurfaceIsNotCensusedByTheGate` in isolation and
it failed for a THIRD, unrelated reason (a stale baseline: "`[ReopenCorpus]` no longer leak(s) ... update
this baseline and close `H-b82-4`"), confirming these are pre-existing environment/bookkeeping issues, not
anything `ChunksByID` or `threadChunks` touches.

## Own tests (don't count, built for my own confidence)

`services/knowledge/store_test.go`: `TestChunksByID` — proves the targeted lookup resolves exactly the ids
asked for, honestly omits an absent id and an uncitable (empty-provenance) one, and a nil/empty input is a
no-op rather than an error.

## Owed, not mine

The §5 item 7 mutant pass (a "fix" that re-derives the re-fetch from `e.corpus`, even refreshed, must still
RED T9) is reviewer-owed per `docs/03-METHOD.md` §3. I did the equivalent check by hand as a builder's own
sanity pass (see above) — it is not a substitute for the recorded mutant.

## HOLES

1. **`DocIDsForChunks`/`RepairRecordAnchor` unrouted in the P48 census** — pre-existing, confirmed predating
   this session, not this unit's scope.
2. **CONTRACT §2 item 6's own ranking argument assumed `knowledge.FinalMax`, not the actual
   `knowledge.RerankedMax`** — measured wrong, argued in full above. Other standing comments in
   `verbs_gate.go` make the same stale assumption; I did not sweep and correct them all.
3. **The §5 item 7 mutant is reviewer-owed**, not built here.
4. **Not independently verified against a real corpus or model** — this unit's CONTRACT §1 scopes T9 to the
   deterministic `-tags gate` harness, same as T2–T4/T7/T8; a real-scale re-measurement (the operator's own
   ~44,954-chunk corpus) is explicitly post-acceptance, same posture `REPORT-L3.7-builder.md` already named
   for the original eight properties.
