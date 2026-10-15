# REPORT — `24WALR-P3` (HIGH), `gates/worthalook-resolve` §2b (`G-WALR-d`)

## What I built

`REVIEW-r276` gated `24WALR-P3`: `chunkDocIDs` resolved a worth-a-look row's `doc_id` by bulk-scanning
`st.Retrieve(ctx, RetrieveQuery{TopK: knowledge.MaxLimit})` — capped at 1,000 rows, ordered by chunk id.
Once the corpus exceeds the cap and a cited chunk sorts past it, the map never contains it, so a
genuinely resolvable citation came back `doc_id=""` — measured live on the deployed ~43.8k-chunk
appliance corpus. `CONTRACT.md` §2b named the property (resolution must not depend on corpus size or
where the cited chunk sorts) without naming a fix shape.

**`services/knowledge/store.go`:**

- `Store.DocIDsForChunks(ctx, chunkIDs []string) (map[string]string, error)` — a targeted
  `SELECT id, doc_id FROM corpus_chunk WHERE provenance <> '' AND id IN (...)`, sized to the DISTINCT ids
  asked for. Never orders or limits by id, so there is no cap to sort past — correct at any corpus size.
  Missing id ⇒ simply absent from the returned map (honest absence, same contract `Retrieve` already
  keeps). Same `withheldEngineWords`/`corpusReadFailure` wrapping idiom `Retrieve`/`chunkSources` use.

**`cmd/scd/worthalook.go`:**

- `handleWorthALook` now ranks and caps to the presentation rows FIRST, then collects only those rows'
  Measured-claim citation chunk ids (`measuredCitationChunkIDs`, factored out of
  `resolveWorthALookDocID`'s existing per-claim walk via a new shared `measuredClaims` helper, so the two
  stay in sync) and resolves via `DocIDsForChunks` instead of the old corpus-wide `chunkDocIDs`.
  `chunkDocIDs` removed entirely — dead once the targeted path replaced its only caller.
- `resolveWorthALookDocID`'s doc comment reworded to describe `docIDByChunk` as scoped to (at least) the
  envelope's own cited chunk ids, matching the new caller.

**`cmd/scd/verbs.go`:** one stale doc-comment fix on `toWireSpans` — it called the old `chunkDocIDs`
"separately-broken," which stopped being true once this unit replaced it; reworded to name the current
function (`resolveWorthALookDocID`) instead of leaving a false claim in a comment I was already touching
the neighbourhood of.

## Gates' state

```
go test -tags gate -run 'TestGWALR' -v ./gates/worthalook-resolve/
--- PASS: TestGWALRc_MixedClassAnswerStillResolvesDocID (6.91s)   # regression, untouched
--- PASS: TestGWALRd_DocIDResolvesPastTheCap             (6.32s)  # this unit
PASS
```

(`gcBoot`/`gcCloneHEAD` boots the gate daemon from a fresh `git clone` of HEAD — the first run, against
the uncommitted tree, correctly saw the old code and failed; committing first and re-running is what
turned it green, same shape `REPORT-24LIB-P1-builder.md` flagged for the next round not to re-diagnose.)

**Build + integrity:**

```
CGO_ENABLED=1 go build ./...                                        # clean
CGO_ENABLED=1 go vet ./...                                           # clean
sh scripts/citations.sh --check                                     # violations=0 (cited=434)
sh scripts/lineage.sh --check                                        # violations=0 (files=423)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

`gofmt -l` flags `services/knowledge/store.go`, but the diff is this `gofmt` binary rewriting a
pre-existing straight-quote convention (`provenance <> ''`, same as the untouched line 883) into a curly
quote inside a comment — reproduced on a two-line scratch file with no connection to this change, not
something introduced here. Not acted on.

## HOLES

None new. `CONTRACT.md` §3's two pre-existing holes (R3-1(b), the SwiftUI nav half; the latent-vs-measured
framing `24WALR-P1` itself used before this section superseded it) are untouched — out of this unit's
scope, as the CONTRACT's own text already says.

## Mutant pass owed, not written

Per `CONTRACT.md` §4 and `docs/03` §3: `scan-not-lookup` (revert to the capped bulk-scan join; must re-red
`G-WALR-d` while `G-WALR-a`/`G-WALR-c`, both far under the cap, stay green) is reviewer-lane work at
acceptance. Nothing here is self-certified.

## Nothing in CONTRACT disputed

§0–§2b matched the finding cleanly; no fix shape was prescribed and none was needed beyond the targeted
lookup the CONTRACT's own design-constraint language (§4's owed mutant) already implied.
