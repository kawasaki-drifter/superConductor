# REVIEW r201 — file `R3-4` (document reader), correct stale `R3-1-LIVE` status, stage prepared diff

**Lane:** reviewer, under the standing L5.7-shell pin (`ops/conductor/ADDENDUM.md` §4). Picks up
`REPORT-20260922-round-builder-no-work.md`: the builder read every pinned-set row and `TODO-L5.7-shell.md`
end to end and found the entire pin either built-and-awaiting-operator-verification, operator-blocked
(`H-L57-1`), or naming work with no gate authored yet (`R3-4`) — and flagged two reviewer-lane items:
a stale `Status` cell on `R3-1-LIVE`, and `R3-4` needing to be filed and picked up.

## What I did

1. **Corrected the stale `R3-1-LIVE` `Status` cell** (`OPEN-FINDINGS.md`). The row's trailing text still
   read "Status: OPEN" with no mention that `REVIEW-r200` had already greened and mutant-proven `G-WALR-c`
   (the wire fix this row named). Appended one note — not marked `CLOSED`: this row's own bar for closure
   is an operator LIVE glass-read (it was filed as one), and no operator re-observation of the tap-through
   has happened since the fix landed, so `docs/00` §6's delegation ("independently re-verified against the
   row's own evidence") is not yet met by a mutant pass alone. Left `Status: OPEN`, pending the operator's
   next dogfood pass, with the wire-side work named as done. One line changed, nothing else in the row
   touched (`git diff --stat`: 1 insertion, 1 deletion).

2. **Read `TODO-L5.7-shell.md`'s R3-4 section in full** (ROUND 3 cont., the operator's 2026-09-22 LIVE
   finding: citations resolve to the right Library row but there is no reader — "a citation you cannot
   open is a claim you cannot verify"). Then read the actual code, since R3-4 has no gate/implementation
   yet and none of it teaches anything about an unwritten unit:
   - `cmd/scd/main.go:1235-1272` (`libraryRow`, `handleLibrary`) — confirms the TODO's own claim that the
     content is already on the wire, chunk-granular.
   - `services/knowledge/store.go:790-905, 1204-1234` (`Retrieve`, `Chunk`, `Locator`) — found that the
     TODO's "ordering gap" is narrower than it reads: `Chunk.Locator.Start` is a character-offset span into
     the source document, populated on **every** `Retrieve` call from `corpus_chunk.loc_start`
     (`ingestion/corpus.py:126-128` stamps it once per chunk at admission). Ascending `Locator.Start` **is**
     true document order — already computed, not a new derivation. `libraryRow` simply never marshals it.
   - `superConductor/LibraryView.swift`, `ApplianceClient.swift:40-69` — confirmed no `ReaderView`/
     `DocumentView` exists; `LibraryView` renders a table, aggregating chunk rows into `LibraryDocument`
     client-side already (so a reader can reuse that existing grouping, just needs the ordering key).
   - `store.go:873` (library arm's `ORDER BY c.id`) — confirmed chunk `id` cannot substitute as an ordering
     key; ids are content-derived, not sequential per document.

3. **Did not author a gate.** Adding `loc_start` to `/v1/library`'s wire shape is a NEW field on the
   product API — the same category `H-L57-1` already put through `D-15`'s ruling: `docs/07-APP-API.md`'s
   own header forbids the reviewer or builder inventing the product API, and its own header forbids gating
   a shape nobody has committed. Authoring a gate against an as-yet-undecided field would repeat the exact
   mistake `D-15` exists to prevent, not extend `24COND-GATELIVE-1`'s lesson — so I did not.

4. **Staged a prepared diff instead**, same channel and shape as `D-15`'s:
   `ops/conductor/prepared-diffs/R3-4-docs07-library-chunk-order.md` — one additive, read-only field,
   `loc_start` (int), on `/v1/library`'s row, named as exposing an already-computed internal value (same
   "Row 1" shape D-15 used for `/v1/roster` `digest`/`lineage` — expose, don't compute). Names the exact
   next reviewer step once it lands: a `24COND-GATELIVE-1`-style reassembly gate (real multi-section
   fixture doc, real ingest, real `/v1/library` hit, sort by `loc_start`, reassembly checked against the
   source, target chunk located) — not written yet, deliberately.

5. **Filed `R3-4` as an `OPEN-FINDINGS.md` row**, HIGH per the TODO's own framing ("the one that turns 'the
   answer cites a source' into 'and I can read the source' — highest-value of the open shell items"),
   citing the measured code locations above, naming the prepared diff, and marking it OPEN · REVIEWER lane
   (routing) — the same disposition `H-L57-1` carries, not coincidentally: it is blocked on the identical
   channel.

## Verified

```
git diff --stat OPEN-FINDINGS.md                                     → 1 file, 2 insertions(+), 1 deletion(-)
sh scripts/citations.sh --check                                       → cited=368 resolving=363 declared=0 violations=0
sh scripts/lineage.sh --check                                         → un-attested=0, files=388, violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
just tripwire                                                         → GREEN (deterministic subset)
```

## The builder was right about

Correctly declining to touch `R3-4` itself ("no `gates/` directory exists... not builder-startable under
'no stubs / gates decide done'") and correctly separating it from `R3-2`(a), which it noted was pure
SwiftUI state-lifting the reviewer had already exempted from gating — `R3-4` has a real algorithmic
correctness property (store-order reassembly) plus a real wire question, so the distinction was right.
Also correct that the `R3-1-LIVE` `Status` cell was reviewer-lane, not its own, and that citing the
correction rather than making it was the disciplined move under `OPEN-FINDINGS.md`'s own delegation rule.

## Holes carried forward, unchanged

- `24WALR-P1`, `24COND-GATELIVE-1` — untouched this round, as `REVIEW-r200` left them.
- `H-L57-1` — still fully operator-blocked (`D-15`'s own prepared diff), unchanged.
- `R3-4`'s reader-assembly gate and the SwiftUI `ReaderView` itself — both explicitly deferred until the
  `loc_start` field lands; not a hole this round created, the honest next step it named.

## Next, per the pin's ordering

`R3-2` (session persistence, LIVE-observed but marked built) is the only remaining pinned item with any
unblocked reviewer/builder step; everything else in the pinned set is now either done-awaiting-operator-
LIVE-read, or blocked on one of the two staged prepared diffs (`D-15`, `R3-4`'s own). Next actionable
reviewer/builder work: the operator applying/amending either prepared diff, or the operator's next dogfood
LIVE pass over `R3-1-LIVE`/`R3-2`/`L5.7-R2`/`R3-4`.
