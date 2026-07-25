# TODO — 24L24-F3C: per-source locator (green `g24h`)

Newest reviewer word: `REVIEW-24L24-F3C.md` (HEAD `f84f87c`). Reviewer authored `g24h` gate-first, RED at
HEAD by signature drift (`knowledge.Chunk` has no `Sources`/`SourceRef`). Builder task = arm (a): add the
frozen surface (CONTRACT §6b) and populate each contributing source's OWN character-offset span so `g24h`
greens. No `docs/` edits (arm (b) is Dave's). This resolves recorded HOLE #2 in `TODO-24L24-F3.md`.

## Frozen surface (CONTRACT §6b — implement to this, do not reshape)
```go
type Chunk struct { …; Sources []SourceRef }             // NEW field, additive
type SourceRef struct { DocID string; Locator Locator }  // per-source char-offset span
```

## Plan (prioritised)
1. Go `store.go`: add `SourceRef` type + `Chunk.Sources`; add `corpus_chunk_source` table to migrate();
   load per-source rows in `Retrieve` (after the main scan, order-preserving by seq).
2. Python `corpus.py`: add `SourceRef` dataclass + `ChunkRow.sources`; replicate the new table in
   `_CORPUS_SCHEMA`; write one `corpus_chunk_source` row per source.
3. Python `ingest.py`: seed `sources=(SourceRef(doc_id, span),)` on first-seen; on dedup accumulate the
   CURRENT doc's own span (its offset in THAT doc), keyed by doc_id (no double-append on repeat/re-ingest).
   Top-level `Locator` stays first-seen (g24g unchanged).
4. Certify LIVE: `go test -tags 'gate livegate' -run TestG24h ./gates/L2.4/` GREEN; whole-unit
   `-tags 'gate livegate'` GREEN (g24b/g24f/g24g/g24h); `-tags gate` build exit 0; `just tripwire` GREEN.

## HOLES
- Mutant owed at acceptance (reviewer): collapse-sources-to-DocID-span, byte-offset-per-source. Not builder.
- Top-level `Locator` (first-seen/DocID span, g24g) kept ALONGSIDE `Sources` (all sources incl first). For a
  single-source chunk the two carry the same span — redundant by design; g24g and g24h read different fields.
- arm (b) not foreclosed: if Dave scopes locator to DocID-only in docs/02, extra sources become name-only and
  g24h is re-authored. Until then arm (a) (this build) governs.
