# REPORT — 24L24-F3: locator + ingest identity (L2.4 provenance fields 2 & 3)

**Built at:** `f9605fc` (parent `420b7c9`, the reviewer's gate-first `g24g`). **Gate:** `g24g` — GREEN.

## What I built

The reviewer authored `g24g` gate-first at `420b7c9`, RED at HEAD by signature drift: `knowledge.Chunk`
carried only `{ID,DocID,Text,Provenance,InjectionTag}`, and the pipeline stored neither a locator nor an
ingest identity. This pass adds the frozen §6a surface and populates it — the mechanical answer to a
RED-at-HEAD gate, nothing shaped to the gate (the gate observes the *effect*, not field presence).

- **`services/knowledge/store.go`** — added the `Locator{Start,End,Page int}` type and extended `Chunk`
  with `Locator Locator`, `IngestID string`, `IngestTime string` (CONTRACT §6a, verbatim). Added five
  columns to the `corpus_chunk` schema in `migrate()` — `loc_start`, `loc_end`, `loc_page` (INTEGER),
  `ingest_id`, `ingest_time` (TEXT), **all `NOT NULL DEFAULT`** so a not-yet-provisioned cold store and any
  older 5-column write still open. `Retrieve` now selects and scans them in both the FTS-ranked and the
  plain-scan branch.
- **`ingestion/ingest.py`** — `_chunk` now returns each chunk's **character-offset span** `[start,end)` such
  that `text[start:end] == chunk_text`, recovered by `text.index(stripped, cursor)` from a monotonically
  advancing cursor (the blank-line separators are consumed by the split, so the surviving chunk is a verbatim
  substring). One **per-run** `uuid4().hex` ingest id and one RFC3339 UTC admission timestamp are generated at
  the top of `ingest_dir` and stamped on every chunk of that run. `loc_page` is 0 for the text path.
- **`ingestion/corpus.py`** — mirrored the five columns in `_CORPUS_SCHEMA` (stays agreeing with `store.go`
  so the serving store's `migrate()` `IF NOT EXISTS` is a no-op over an ingested file), extended `ChunkRow`
  and the `INSERT`.

## Gate state & exact commands

```
$ go build ./...                                                         # exit 0
$ go test -count=1 ./services/knowledge/                                 # ok (existing store unit test)
$ go test -tags gate -run TestL24IsLiveOnly ./gates/L2.4/                # ok — det tree stays green
$ scripts/ingest.sh gates/L2.4/fixtures/provenance /tmp/corpus.db        # wrote 5 chunk(s)
  # stored spans, e.g. marker chunk: loc=[792,1011) page=0, ingest_id=68555efa…, ingest_time=2026-07-25T06:40:17Z
$ go test -tags 'gate livegate' -run TestG24g -count=1 ./gates/L2.4/     # PASS (both tests)
    TestG24g_LocatorPointsInsideSource   PASS
    TestG24g_IngestIdentityNamesRunAndTime PASS
$ go test -tags 'gate livegate' -count=1 ./gates/L2.4/                   # ok — g24b/g24f/g24g all green (coupling resolved)
$ go build -tags gate ./cmd/scd/                                         # exit 0 (verbs_gate Chunk literal still compiles)
```

The transient compile coupling the reviewer named (signature drift also redded `g24b`/`g24f` under
`-tags 'gate livegate'`) self-resolved the instant the fields landed — the full livegate package is green.

**This report is not evidence.** Done needs the reviewer's mutant pass: the CONTRACT §169 note owes
`g24g-*` mutants at acceptance (e.g. write `(0, len(doc))` for every span → the interior/bracket half reds;
hardcode a constant ingest-id → the two-runs half reds; freeze the timestamp literal → the in-window half
reds). Each should red **only** its own half.

## HOLES

The docs and contract did not answer these; recorded so a decision, not a default, resolves them.

1. **Character offset vs byte offset — undecided, and the fixture cannot distinguish them.** `docs/02` L2.4
   names a *"character-offset span for text"*, so I store Python `str` indices (character offsets). But
   `g24g` reads the source as **bytes** and slices `src[Start:End]` — for the **pure-ASCII** fixture char
   offset == byte offset, so the gate passes either way and cannot tell which I stored. For a real corpus with
   any non-ASCII (UTF-8 multibyte), a character offset stored here will **not** correctly slice bytes, and a
   byte offset will not be a "character-offset span." **Which is authoritative — the byte-slicing the gate
   does, or the character-offset the deliverable names?** They agree only on ASCII. I went with the
   deliverable's word (character); if the store/consumer will slice bytes, this needs to flip. A non-ASCII
   fixture would force the choice.

2. **Dedup collapses many sources onto one chunk, but a locator can point into only one.** `g24f`'s invariant
   accumulates *provenance* across byte-identical documents (chunk↔source is many-to-many). The **locator is
   not** many-to-many here: the surviving chunk keeps its **first-seen** source's span. So after a dedup, a
   chunk's `Provenance` may list N sources while its single `Locator` is valid only against source #1 — a
   consumer citing "inside the source" cannot tell which of the N the offsets index. `g24g`'s fixture is
   single-document, so it never exercises this. **Is a per-source locator required** (locator travels with
   each accumulated source, like provenance does), or is "the locator points into the canonical/first source"
   the intended semantic? I chose the latter as the minimal honest reading; flag if provenance-locator
   symmetry is wanted.

3. **`loc_page` for text is `0` as a "not paginated" sentinel.** `docs/02` names 1-based page/page-span for
   paginated formats, so 0 is unambiguous as "none" — but it is a convention I chose, not one the contract
   states. The LIVE OCR/Docling path that populates `Page` must agree that 0 means text/no-pagination.

4. **Whole-second timestamp; run-distinctness rests entirely on `ingest_id`.** `ingest_time` is truncated to
   whole seconds (clean `…Z` RFC3339). Two runs in the same wall-clock second get **identical** timestamps —
   which is fine because `g24g`'s distinctness half checks `ingest_id` (uuid4, always distinct), not the
   stamp. But if any consumer ever treats `(ingest_id, ingest_time)` or `ingest_time` alone as a run key,
   sub-second runs collide on the time component. Recorded because the "run-id + timestamp" phrasing could be
   read as either being sufficient alone.

## Nothing I think is wrong in GATES/CONTRACT

`g24g` and CONTRACT §6a are sound and I implemented straight to them. The one place the contract is
*silent* rather than wrong is the char/byte question (HOLE 1) — the frozen `Locator{Start,End int}` shape is
correct either way; only the *unit* of the integers is unstated, and the ASCII fixture leaves it open.
