# REPORT — `24LIB-P1` (HIGH), `gates/library-scoped-reads` (`G-LSR`)

## What I built

`REVIEW-r256` gated `24LIB-P1`: the bare `GET /v1/library` is a `knowledge.MaxLimit`-capped sample
(1,000 rows per store), not the corpus, so document listing/counting and document reassembly built on
it are wrong at corpus scale. `CONTRACT.md` §1 decided two additive scoped reads (`docs/07-APP-API.md`
§8 rev 2): `?doc_id=<doc_id>` (one document's rows, ascending `(loc_start, id)`, cursor-paged) and
`?view=documents` (one `{doc_id, store, chunks}` row per document, true counts, cursor-paged).

**`services/knowledge/library_scoped_reads.go` (new file, mirrors `doc_identity_source.go`'s shape):**

- `Store.RetrieveDoc(ctx, DocQuery)` — a bounded `WHERE doc_id = ?` query, ascending `(loc_start, id)`,
  with a `HasAfter`/`AfterLocStart`/`AfterID` cursor. **Scoped by SQL, not by filtering the existing
  `MaxLimit`-capped `Retrieve` result** — CONTRACT §1's own named failure mode (a document whose chunk
  ids all sort after the cap would be invisible to a post-hoc filter). Same `intCell`-scanned locator
  columns, same `corpus_parent` LEFT JOIN, same `takeCorpusInventoryCustodyAtRead` seam as
  `retrieveCorpus` — I did not invent a second convention. Deliberately skips the per-row
  `chunkSources` enrichment `retrieveCorpus` does: `libraryRowOf` never reads `Chunk.Sources`, and it
  would turn a 1,000-row page into 1,000 extra round trips for a field nobody reads.
- `Store.DocumentSummaries(ctx)` — `SELECT doc_id, COUNT(*) ... GROUP BY doc_id`, a true aggregate, not
  a count over a capped `Retrieve` result (which would report `MaxLimit` for any document whose true
  count exceeds it — the exact defect `24LIB-P1` names). Bounded at `MaxLimit` DOCUMENTS (not chunks);
  CONTRACT §5 residual 1 already names paging past that many distinct documents as untested and
  unlikely (70 documents measured 2026-10-11).

**`cmd/scd/main.go`:**

- `handleLibrary` now dispatches on `?view=documents` / `?doc_id=` before falling through to the
  unchanged bare-route body.
- `handleLibraryDocScoped` / `handleLibraryDocuments` — both follow the bare route's existing BOTH
  pattern (mission then, if present, the appliance `selfStore`), parse their own cursor shape
  (`parseLibraryChunkCursor` for `<loc_start>,<id>`, `parseLibraryDocCursor` for `<store>,<doc_id>`),
  and return `[]`, never `null`, on an empty/unknown result.
- `libraryRow` gains `loc_start` (R3-4's own field, `docs/07` §3: "already computed on every `Retrieve`
  call"). I populate it on every row, not only the scoped ones — `docs/07`'s wording scopes the field
  to the general row shape, and `G-WIRE-d` asserts required keys, not a closed set, so this is additive
  on the bare route too.

## A mistake I made and caught before landing

I first ran the gate against my **uncommitted** working tree and got all three arms red with symptoms
that looked like the cursor was never applying (every page returning exactly `MaxLimit` rows, looping to
the test's hard page cap). The gate harness clones `HEAD`, not the working tree, by design (the file's
own comment: "an uncommitted file that happens to make the surface work is exactly the drift the exam
exists to catch") — my uncommitted change was invisible to the clone, so it was running the *old*
`handleLibrary`, which ignores `doc_id`/`view` entirely and always serves the bare `MaxLimit` sample.
I confirmed the store-layer logic was correct first with a disposable in-package probe test (written and
deleted, not committed) before concluding this, then committed and re-ran — green. Recorded here so the
next round doesn't re-diagnose the same shape.

## A second gap the gate didn't catch, that `services/knowledge`'s own tests did

After committing, a broader `go test ./services/knowledge/...` (not required by `CLAUDE.md`'s checklist,
run as extra diligence) failed two of the package's own standing regression probes —
`zz_p43_sealed_class_probe_test.go` (every exported `*Store`/`*SealedStore` method must be driven through
a damage-class census or explicitly excluded with a reason) and `zz_p48_destroyed_message_probe_test.go`
(every `withheldEngineWords` call site must be driven by a named route). Both correctly flagged
`RetrieveDoc`/`DocumentSummaries` as new corpus-reading entry points I had added without extending either
census. These are product test files, not `gates/`, so I extended them — mirroring `DistinctDocIDs`'s
entries exactly (same table, same seam, same reason). Re-run: `TestP43Class_...` now shows
`RetrieveDoc`/`DocumentSummaries` refusing on 5 of 30 damaged pages with cause reachable on all 5 —
identical to `DistinctDocIDs`'s own row, i.e. consistent withholding, not a new leak.

Three other failures in that same package run are **pre-existing and unrelated** (confirmed against
`REPORT-dry-b95-24REC-P15-feasibility.md`, which shows the identical stale-baseline message predating
this unit): `TestP43_TheSealedSurfaceIsNotCensusedByTheGate`'s "`[ReopenCorpus]` no longer leak(s) —
update this baseline" note, `TestP48Controls_TheInstrumentBitesAndDiscriminates`'s "CONTROL 2 FIXTURE"
message, and `TestP48Domain_...`'s `RepairRecordAnchor` route. Left untouched — out of this unit's scope
and not caused by this diff.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGLSR -v ./gates/library-scoped-reads/
--- PASS: TestGLSRa_DocScopedReadSurvivesTheCap    (6-7s)
--- PASS: TestGLSRb_ViewDocumentsReportsTrueCountsPastTheCap (6-7s)
--- PASS: TestGLSRc_AfterCursorMechanics            (6-7s)
PASS
```

**Build + integrity:**

```
CGO_ENABLED=1 go build ./...                          # clean
CGO_ENABLED=1 go vet ./...                             # clean
gofmt -l services/knowledge/library_scoped_reads.go cmd/scd/main.go   # clean
sh scripts/citations.sh --check                        # violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                           # violations=0 (files=410)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
```

Also re-ran `wc -l OPEN-FINDINGS.md` before/after my one-row builder-note append: 408 → 408, unchanged,
per `CLAUDE.md`'s own check.

## HOLES

All already named in `CONTRACT.md` §5 — re-stating, not closing, any of them:

1. **`?view=documents` paging past `MaxLimit` DOCUMENTS is untested** (`G-LSR-c` tests the cursor
   mechanism on 4 documents, never at >1000-document scale). No real corpus observed on this box
   approaches that.
2. **The appliance (`selfStore`) is not exercised by either gated arm** — both `RetrieveDoc` and
   `DocumentSummaries` are wired symmetrically for `selfStore` in the handler (same BOTH pattern as the
   bare route), but no gate seeds appliance-store rows to prove it. Not believed to hide the defect (the
   appliance corpus is small), but not measured.
3. **The reader-assembly consumer (`R3-4`) and the SwiftUI switch to these two reads
   (`LibraryView.swift`/`LibraryIndex.swift`) are not this unit.** Per `ops/conductor/ADDENDUM.md` §4
   the shell wiring is the operator's session-hand work; a server-side reader-assembly gate
   (reassembling a real multi-section document from paged `?doc_id=` rows against its source) is owed
   next and not substituted for by `G-LSR-a`/`b`/`c`.
4. **The bare route's own `MaxLimit` sampling is reused, not re-measured** (`gates/wire` `G-WIRE-d`).

## Mutant pass owed, not written

Per `CONTRACT.md` §6 and `docs/03` §3: `glsr-a-filter-after-cap` (scope `?doc_id=` by filtering the
capped `Retrieve` result instead of a bounded SQL query) and `glsr-b-count-the-sample` (compute
`?view=documents`' `chunks` by counting the capped `Retrieve` result instead of a true aggregate) are
reviewer-lane work at acceptance. Nothing here is self-certified.

## Nothing in CONTRACT/GATES disputed

§0-§6 matched the finding cleanly; the two predicted mutants map exactly onto the two implementation
choices I had to make (scope by SQL vs. filter; aggregate vs. count-the-sample), and both named residuals
were already honest about what this unit does not cover.
