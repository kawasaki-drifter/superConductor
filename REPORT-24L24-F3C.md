# REPORT — 24L24-F3C: per-source locator built, `g24h` GREEN

**HEAD at start:** `f84f87c` (`REVIEW-24L24-F3C`: `g24h` authored gate-first, RED at HEAD by signature drift).
**Reviewer word followed:** arm (a) — every provenance source carries its own recovering locator (the
consistent extension of the accepted `24L24-F1` many-to-many decision). No `docs/` touched (arm (b) is Dave's).

## What I built

The locator followed provenance to N sources but stayed a single scalar span (the `24L24-F3C` defect). I paired
each contributing source with its OWN character-offset span, to the frozen surface in `CONTRACT.md §6b`:

- **`services/knowledge/store.go`** — added `type SourceRef struct { DocID string; Locator Locator }` and
  `Chunk.Sources []SourceRef`. New table `corpus_chunk_source(chunk_id, seq, doc_id, loc_start, loc_end,
  loc_page)` in `migrate()` (all defaulted so a cold store / older single-span writer still opens). `Retrieve`
  loads each returned chunk's per-source rows (`chunkSources`, ordered by `seq`) **after** the main scan
  exhausts — the connection is released, so the follow-up reads are safe. The scalar `Locator`/`IngestID`/
  `IngestTime` are untouched, so `g24g` is unaffected.
- **`ingestion/corpus.py`** — added the `SourceRef` dataclass and `ChunkRow.sources` (defaulted `()`), the
  matching `corpus_chunk_source` DDL in `_CORPUS_SCHEMA` (byte-identical to `store.go` so the serving store's
  `IF NOT EXISTS migrate()` is a no-op over it), and one `corpus_chunk_source` INSERT per source in `write()`.
- **`ingestion/ingest.py`** — first-seen chunk seeds `sources=(SourceRef(doc_id, span),)`; on dedup,
  `_merge_sources` accumulates the CURRENT document's own span (its offset in THAT doc), keyed by `doc_id` so a
  paragraph repeated within one document — or a re-ingest of the same file — is not appended twice. This is the
  locator half of the existing `_merge_provenance` accumulation.

## The gate's state — GREEN, certified by execution on the box

Ollama + `nomic-embed-text` resident; real `scripts/ingest.sh` over `gates/L2.4/fixtures/multisource/`.

```
$ go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/ -count=1 -v
--- PASS: TestG24h_EachProvenanceSourceRecoversItsOwnText (0.47s)   # HALF 1 dedup + HALF 2 per-source recovery
--- PASS: TestG24h_DistinctSourceNotCrossAttributed (0.18s)         # ANTI-VACUOUS
ok  	superconductor/gates/L2.4	1.121s
```

The load-bearing half proves it for real: the shared paragraph dedups to ONE chunk naming both `a-early.txt`
and `b-late.txt`; each source's `SourceRef` rune-slices to the chunk's own text — `a-early` at `[48,238)`,
`b-late` at its own later offset. The fixture's char/byte divergence guard on `b-late.txt` holds, so a
byte-offset span would red on the late document (the `24L24-F3B` unit discipline, per source).

Full regression (all by execution, `-count=1`):

```
go test -tags 'gate livegate' ./gates/L2.4/       ok      # g24b/g24f/g24g/g24h all green — no coupling drift
go test -tags gate            ./gates/L2.4/        ok      # deterministic path (livegate excluded) unaffected
go test                       ./services/...        ok      # knowledge unit tests + services build
go build ./...                                     OK
just tripwire                                      exit 0  # deterministic tripwire subset GREEN
```

## Commands run

```
go build ./...
go vet ./services/knowledge/
python3 -m py_compile ingestion/corpus.py ingestion/ingest.py
go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/ -count=1 -v
go test -tags 'gate livegate' ./gates/L2.4/ -count=1
go test -tags gate ./gates/L2.4/ -count=1
go test ./services/... -count=1
just tripwire
```

## HOLES

1. **Scalar `Locator` and `Sources[0]` are redundant for a single-source chunk.** I kept BOTH: the scalar
   `Locator` (first-seen / `DocID` span) is what `g24g` binds; `Sources` includes that first source plus every
   dedup contributor. For a chunk with one source the two carry the same span. This is deliberate (two gates
   read two fields, and the scalar is the accepted `24L24-F1`/`g24g` shape), but a later unit could make one
   derivable from the other. Not resolved here — the contract froze both surfaces separately.
2. **`corpus_chunk_source` has no foreign-key enforcement.** `REFERENCES corpus_chunk(id)` is documentary;
   SQLite enforces FKs only under `PRAGMA foreign_keys=ON`, which neither writer nor reader sets (matching the
   existing `corpus_embedding` sidecar). A source row orphaned from its chunk would not be caught at write time
   — but ingestion writes both in one atomic transaction, so it cannot arise from this pipeline.
3. **arm (b) remains open for Dave.** If `docs/02` L2.4 is amended to scope the locator to `DocID` alone
   (other provenance entries name-only, un-citable-into), the extra `Sources` entries become name-only and
   `g24h` is re-authored against the amended doc. Until then arm (a) (this build) governs. The loop writes no
   `docs/`, so this is recorded, not acted on.
4. **`SourceRef.Locator.Page` is always 0 on the text path** — same text/paginated split as the scalar
   locator; page anchors are the LIVE OCR/Docling concern, out of the deterministic scope.

## Nothing in `GATES.md`/`CONTRACT.md` I think is wrong

`g24h` and `CONTRACT.md §6b` are consistent with `docs/02` L2.4, `docs/00` §2, and the accepted `24L24-F1`
principle. The gate is RED-at-HEAD by construction (signature drift), observes the EFFECT per source over a
real ingest, and its char/byte divergence guard is genuine. No objection.

**Owed at acceptance (reviewer, not builder):** `g24h-*` mutants — e.g. collapse every `SourceRef.Locator` to
`DocID`'s span (b-late mis-cite returns → RED), or store byte offsets per source (b-late overshoots → RED).
```
