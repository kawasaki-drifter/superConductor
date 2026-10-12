# CONTRACT — `gates/library-scoped-reads` (`G-LSR`)

**Finding:** `OPEN-FINDINGS.md` `24LIB-P1` (HIGH). **Pin:** `ops/conductor/ADDENDUM.md` §4,
"the library reads come BEFORE `R3-5`" — `24LIB-P1` + `R3-4` server half, gate-first, "including a gate
at MORE than `MaxLimit` chunks." **Decided wire shape:** `docs/07-APP-API.md` §3 row for `GET /v1/library`,
§8 rev 2 (operator word, 2026-10-11) — quoted here, not restated as this contract's own invention.

## §0 Authoring-time orientation (read, not yet built)

`cmd/scd/main.go:1249` `handleLibrary` today serves exactly one shape: the BARE route, every chunk from
`s.store.Load().Retrieve(RetrieveQuery{TopK: knowledge.MaxLimit})` (mission) plus, if present,
`s.selfStore.Retrieve(...)` (appliance) — **no query-parameter handling of any kind** (confirmed by
reading `handleLibrary`'s body: it never calls `r.URL.Query()`). `knowledge.MaxLimit = 1000`
(`services/knowledge/store.go:50`) caps `Retrieve` unconditionally; `Chunk.Locator.Start`
(`services/knowledge/store.go:1261`) is already populated on every row returned, by ingest-time
`corpus_chunk.loc_start`, and is NOT currently serialised onto the wire (`libraryRow`,
`main.go:1235`, has no `loc_start` field). The two scoped reads this unit gates **do not exist**. This
unit does not read or predict their implementation; it freezes the wire contract `docs/07` already
decided and gates it at a scale the bare route cannot survive.

## §1 The properties (`LSR-1`, `LSR-2`)

**`LSR-1` — `GET /v1/library?doc_id=<doc_id>`** returns ONLY that document's rows, each carrying
`loc_start`, ascending by `(loc_start, id)`, at most `knowledge.MaxLimit` rows per call.
`&after=<loc_start>,<id>` (the last row of the previous page, exclusive on the ordered pair) fetches the
next page; a page shorter than `MaxLimit` is the last page; an unknown `doc_id` returns `[]`. **This must
hold even when the named document's own chunk count exceeds `MaxLimit`, and even when every one of that
document's chunk ids sorts lexically AFTER the first `MaxLimit` ids in the corpus** — i.e. the scoped read
must not be implemented as a filter applied after the bare route's own capped, `ORDER BY c.id LIMIT
MaxLimit` scan, because that scan would never see the document at all in exactly that shape
(`24LIB-P1`'s own root cause, reproduced in `24WALR-P3`'s `chunkDocIDs`).

**`LSR-2` — `GET /v1/library?view=documents`** returns one row per onboard document,
`{doc_id, store, chunks}` (`chunks` = that document's TRUE total chunk count), ascending by
`(store, doc_id)`, paged the same way with `&after=<store>,<doc_id>`. **`chunks` must report the
document's real count even when that count exceeds `MaxLimit`** — the whole reason this view exists
instead of asking the client to count bare-route rows itself (`24LIB-P1`: counting the sampled bare route
undercounts every document in the corpus, including ones with fewer than `MaxLimit` chunks, because the
sample itself is wrong, not just short).

**Unchanged:** the bare route (`GET /v1/library`, no query params) keeps its current shape and its
current `MaxLimit`-sampled behavior — `docs/07` §8 rev 2 states this explicitly ("the bare route is
unchanged") and neither arm below touches it.

## §2 Scale is the property, not a performance nicety

Per `ops/conductor/ADDENDUM.md` §4 (`24COND-GATELIVE-1`, widened 2026-10-11 to cover scale as well as
shape): a gate for a corpus-scale read that only ever exercises a fixture corpus smaller than the cap it
exists to get past is a false green by construction — it cannot distinguish "scoped read implemented
correctly" from "scoped read implemented as a filter over the bare route's own sample," which is exactly
the defect this unit exists to catch (one document's chunks sorting entirely past the cap is precisely
`24WALR-P3`'s `chunkDocIDs` shape, reproduced here for `/v1/library` itself rather than its worth-a-look
consumer). Both arms below seed a corpus **larger than `knowledge.MaxLimit`**, by direct SQL into a real
`corpus_chunk` table a real booted `scd` serves — never a hand-built response.

## §3 Harness — direct-SQL seed into a real booted daemon, `D-28`'s own shape

`D-28` (ruled 2026-10-11, `ops/conductor/DECISIONS-LOG.md`) already settled this exact question for
`gates/L3.8`'s X4: `knowledge.Store` has no exported corpus-insert path under any build tag, by design
(`docs/01-ARCHITECTURE.md` §8), so a gate that needs specific rows in the real table seeds them with raw
SQL into the sqlite FILE, before/alongside `just run` boots the `-tags gate` daemon — mirroring
`ingestion/corpus.py`'s own `INSERT`, never adding a new `Store` method. `gates/L3.8/harness_l38_test.go`'s
`l38SeedCorpus` and `gates/worthalook-resolve/g_walr_c_mixed_class_test.go`'s `gcSeedCorpusChunk` are the
two prior instances of this exact idiom; this unit's harness batches the same `INSERT` in one transaction
(hundreds to low thousands of rows, not five) and is otherwise the same clone→seed→`just run`→HTTP idiom
both files already use. No `SC_LOADOUT`, no `--corpus`: the only `corpus_chunk` rows the booted daemon
ever serves are the ones this harness inserts directly.

## §4 Fixture shapes (no row content is semantically meaningful — this unit tests counting and ordering,
not grounding)

**`G-LSR-a` (`LSR-1`, scale + sort-order independence from the bare route's cap):**
- `filler-doc`: 1000 chunks, ids `"a-0000"`..`"a-0999"` (every one sorts lexically BEFORE every id below),
  `loc_start` 0..999 — occupies the bare route's ENTIRE `MaxLimit` budget by itself.
- `doc-big`: 1200 chunks, ids `"z-0000"`..`"z-1199"` (every one sorts lexically AFTER every `filler-doc`
  id — the bare route's own `ORDER BY c.id LIMIT 1000` scan would return zero `doc-big` rows), `loc_start`
  0..1199.
- Assert: `GET /v1/library?doc_id=doc-big` (paged via `after` as needed) returns exactly 1200 rows, every
  one `doc_id=doc-big`, strictly ascending `loc_start`, no `filler-doc` row ever present; a page with no
  `after` returns at most `MaxLimit` rows and, if exactly `MaxLimit`, a second page via the last row's
  `(loc_start, id)` returns the rest; `GET /v1/library?doc_id=does-not-exist` returns `[]`.

**`G-LSR-b` (`LSR-2`, true counts past the cap):**
- Same corpus as `G-LSR-a` (`filler-doc`: 1000 chunks; `doc-big`: 1200 chunks) plus `doc-small`: 7 chunks.
- Assert: `GET /v1/library?view=documents` returns a row for every one of the three documents (not just
  the ones a `MaxLimit`-capped bare scan would reach), each `chunks` count exactly matching the seeded
  count (`doc-big` → 1200, **not 1000**; `filler-doc` → 1000; `doc-small` → 7), ascending by
  `(store, doc_id)`.

**`G-LSR-c` (`after` pagination mechanics, `view=documents`):** a small, cheap fixture (3-4 documents, a
handful of chunks each) — NOT the >`MaxLimit` corpus above, because exercising >`MaxLimit` DOCUMENTS
(as opposed to >`MaxLimit` chunks in one document) would need over a thousand distinct documents and is
named as a residual in §5 rather than built here. Asserts the `&after=<store>,<doc_id>` cursor is honoured
literally: requesting with `after` set to the second-to-last document's `(store, doc_id)` returns only the
documents strictly after it in `(store, doc_id)` order, not from the start.

## §5 NAMED RESIDUALS

1. **`view=documents` pagination across more than `MaxLimit` DOCUMENTS is not exercised.** `G-LSR-c` tests
   the cursor mechanism on a small fixture; no real corpus observed on this box has approached 1000
   distinct documents (70 documents / 43.8k chunks measured 2026-10-11), so this is a cheap-to-build,
   unlikely-to-matter gap rather than a buried one.
2. **The appliance (self-knowledge) store is not exercised by either arm.** Both scoped reads are
   seeded and asserted against the mission `corpus_chunk` table only (`D-28`'s own seeding channel writes
   that table); the appliance store is a separate, small, fixed corpus and `docs/07`'s `store` field on
   both scoped shapes is carried through untested here. Not believed to hide the `24LIB-P1` defect (the
   appliance corpus is far under `MaxLimit`), but not measured.
3. **The reader-assembly / footnote-open consumer of `?doc_id=` (`R3-4`) and the Library table's switch
   to `?view=documents` (`LibraryView.swift`/`LibraryIndex.swift`) are NOT this unit.** This unit gates the
   wire contract only; wiring the SwiftUI shell onto it is the operator's session-hand work per
   `ops/conductor/ADDENDUM.md` §4's own routing for L5.7 shell surfaces, and a server-side reader-assembly
   gate (reassembling a real multi-section document from paged `?doc_id=` rows and checking it against the
   source) is owed once this unit's fix lands, not substituted for by `G-LSR-a`/`b`/`c`.
4. **Conditions on which the TOP-level bare route (no query params) behaves correctly are reused, not
   re-measured.** The bare route's own shape and its own `MaxLimit` sampling behavior are pre-existing,
   accepted product behavior (`gates/wire` `G-WIRE-d`); this unit does not re-gate it.

## §6 THE OWED CERTIFYING MUTANT (at acceptance, not now)

No mutant is owed at authoring — the scoped reads do not exist yet, so every arm above is RED by
construction (the server has no `doc_id`/`view` query-param handling at all; `?doc_id=doc-big` today
returns the UNFILTERED bare route, which both includes `filler-doc` rows and omits `loc_start`, so
`G-LSR-a`'s "no `filler-doc` row ever present" and strict-ascending-`loc_start` assertions fail
immediately; `?view=documents` today returns the bare per-chunk array, not a per-document aggregate, so
`G-LSR-b`'s shape assertions fail immediately). At acceptance, once the builder wires both scoped reads,
the predicted mutants are:

1. **`glsr-a-filter-after-cap`** — implement `?doc_id=` as a filter applied AFTER the existing
   `MaxLimit`-capped `Retrieve` call (i.e. `Retrieve(TopK: MaxLimit)` then filter by `doc_id` in Go),
   instead of a bounded SQL query scoped by `doc_id` directly. `G-LSR-a` must go RED (green-before) — this
   mutant reproduces `24LIB-P1`'s own root cause one layer up rather than fixing it.
2. **`glsr-b-count-the-sample`** — implement `?view=documents`'s `chunks` field by counting rows in the
   same `MaxLimit`-capped `Retrieve` result instead of a true `COUNT(*) ... GROUP BY doc_id` (or
   equivalent unbounded aggregate). `G-LSR-b` must go RED (green-before) for `doc-big`'s count specifically.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-10-12 | Unit created. `LSR-1`/`LSR-2` frozen per `docs/07-APP-API.md` §8 rev 2; three arms (`G-LSR-a` doc-scoped past-cap, `G-LSR-b` true counts past-cap, `G-LSR-c` cursor mechanics) seeded by direct SQL into a real booted daemon, `D-28`'s idiom; two mutants predicted for acceptance; four residuals named. | `OPEN-FINDINGS` **`24LIB-P1`** (HIGH), pinned ahead of `R3-5` by `ops/conductor/ADDENDUM.md` §4 (2026-10-11). |
