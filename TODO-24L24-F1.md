# TODO — 24L24-F1 (BUILDER lane): provenance survives dedup

Reviewer authored `gates/L2.4/g24f` (LIVE) RED at HEAD, discharging the REVIEWER lane (REVIEW-24L24-F1*.md,
HEAD a89081f). BUILDER now owns the fix.

## The defect (measured HIGH, reproduced RED at HEAD)

`ingestion/ingest.py:91-92` — on a dedup content-hash hit the chunk is `continue`d (dropped whole), so the
contributing document's **provenance is discarded**. Byte-identical `twin-a.txt`/`twin-b.txt` collapse to one
chunk that carries only `twin-a.txt`; `twin-b.txt` vanishes from the store. An operator asking which documents
assert a fact gets one when two did — omission presented as complete (docs/00 citations-trace-to-source).

## The fix (named remediation, in the frozen seam)

chunk↔provenance is many-to-many; **dedup accumulates provenance**. The frozen corpus schema (owned by
`services/knowledge/store.go`, replicated in `corpus.py`) carries `provenance TEXT NOT NULL` — one field — and
the gate is explicitly blind to delimited-string vs join-table (g24f header). So: on a dedup hit, MERGE the
contributing document's provenance onto the surviving chunk (` | `-delimited, order-preserving, no duplicate
source). No schema change — a join table would drag in L2.5's Go store + the frozen `Chunk` struct.

- [x] Reproduce RED at HEAD — done (twin-b discarded, provenance `[twin-a.txt]`).
- [x] `ingest.py`: track surviving chunk by content hash (index), accumulate provenance on dup, `replace()` the frozen ChunkRow.
- [x] Run g24f LIVE → GREEN (both TestG24f_* pass). Embedder `nomic-embed-text` resident on box.
- [x] Run g24b LIVE → no regression (injection-tag seam unchanged).
- [ ] REPORT-24L24-F1.md; reviewer owes the `g24f-*` mutant at acceptance.

## HOLES

- `doc_id` stays the FIRST contributor's (single-value field, one primary owner); provenance is the
  many-to-many field per the finding. Acceptable — g24f binds provenance, not doc_id. If a later finding wants
  every contributing doc_id recoverable too, that is a schema change (L2.5) and a fresh reviewer-lane row.
