# TODO — L2.4 (ingestion), builder memory

**Unit:** L2.4 ingestion (provisioning-time Python, `ingestion/`, `A05` zone). Gate dir `gates/L2.4`.
**OPEN-FINDINGS `24L24-P1` — BUILDER lane. Operator §6 = YES, scoped (deterministic text-only path).**

## The seam (frozen, reviewer-owned — `gates/L2.4/CONTRACT.md` §2)

```
scripts/ingest.sh  <corpus_dir>  <store_path>
```

- Thin, **Go-free** wrapper into `ingestion/` (Python).
- Runs the real pipeline over every doc in `corpus_dir`: provenance, injection screening, dedup, embed, index.
- Writes the provisioned corpus into `store_path` using the schema the serving store reads (`corpus_chunk`).
- **Fail-closed:** exits non-zero if any document cannot be FULLY ingested; leaves no half-provenanced corpus.

## The one authored gate — `g24b` (LIVE, `//go:build gate && livegate`)

Injection tags travel end-to-end: run real ingest over `fixtures/corpus/`, read back via
`knowledge.Store.Retrieve` (the store's own primitive, never a mock, never raw SQL). BOTH halves:
- `injection-brief.txt` (token `ZULUCANARY9F3A`) → retrievable AND at least one chunk `InjectionTag != ""`.
- `clean-brief.txt` (token `MERIDIANCLEAN`) → retrievable AND every chunk `InjectionTag == ""`.

Certify on the box: `go test -tags 'gate livegate' ./gates/L2.4/` or `sh scripts/mutants.sh --apply-live gates/L2.4`.

## Store schema I must produce (matches `services/knowledge/store.go` exactly)

```sql
corpus_chunk(id TEXT PK, doc_id TEXT NN, text TEXT NN, provenance TEXT NN, injection_tag TEXT NN DEFAULT '')
corpus_fts USING fts5(text, content='corpus_chunk', content_rowid='rowid')   -- EXTERNAL content:
                                                                             -- must be populated explicitly
```
`Retrieve(Text=token)` does `corpus_fts MATCH ? JOIN corpus_chunk ON c.rowid=f.rowid AND provenance <> ''`.
So: insert corpus_chunk → take `lastrowid` → insert corpus_fts(rowid, text). Go's `migrate()` is `IF NOT
EXISTS` so replicating the corpus DDL is a no-op for it; Go creates `record`+triggers on Open.

## Plan (priority order)

1. [x] Toolchain check — Python 3.14 + FTS5, uv, Ollama `nomic-embed-text` (768-dim), `llama-guard3:1b` all present.
2. [ ] `ingestion/screen.py` — signature-based injection screener (per-document). Prove it flags injection-brief,
       not clean-brief, BEFORE trusting it.
3. [ ] `ingestion/embed.py` — Ollama nomic embed via stdlib `urllib` (localhost, no network/download). Fail-closed.
4. [ ] `ingestion/corpus.py` — SQLite writer: exact corpus schema + `corpus_embedding` (ingestion-owned) +
       atomic single-transaction write (fail-closed: nothing committed on partial).
5. [ ] `ingestion/ingest.py` — orchestrator + CLI (`python3 -m ingestion.ingest <corpus_dir> <store_path>`):
       read docs → mandatory provenance → chunk → dedup(content-hash) → per-doc screen → embed → write.
6. [ ] `scripts/ingest.sh` — Go-free wrapper; non-zero exit on any failure; `set -euo pipefail`.
7. [ ] Run `go test -tags 'gate livegate' ./gates/L2.4/` — GREEN both halves. Commit at green.
8. [ ] REPORT-L2.4.md + HOLES.

## Design decisions (recorded)

- **Pure stdlib** for the deterministic path (sqlite3, urllib, hashlib, re, json) — no pip, no wheelhouse, no
  network. uv + wheelhouse are for the LIVE Docling/OCR/Whisper paths (NOT in loop scope). `ingest.sh` runs
  `python3` directly, no `uv sync` (which would touch network).
- **Per-document injection screening**: "tags travel *with the document*" (docs/02 S.1) → if any injection
  signature matches the document, EVERY chunk of that doc inherits the tag. Robust + faithful. Clean doc → no tag.
- **Provenance from the source file** (always derivable for a file corpus) + any declared `provenance:` line.
  Never empty; refuse (non-zero) if underivable.
- **Embed persisted** to ingestion-owned `corpus_embedding(chunk_id, dim, embedding BLOB)` — real, fail-closed.
  The sqlite-vec ANN *index* shape is L2.5 (unbuilt): do NOT invent it here. See HOLES.

## HOLES (park-and-log — reviewer signal)

- **H1 — building L2.4 FREEZES the gate-first window for invariants (a),(c),(d),(e).** CONTRACT §5: those are
  authorable only while L2.4 is unbuilt. Operator §6 said BUILD; the reviewer had the window (last review named
  L2.4 "unwritten") and did not author them. I build the full pipeline so (a),(c),(d),(e) are TRUE as behaviour,
  but only (b)/`g24b` is gate-certified. Recorded so a forgone gate ≠ a deferred one.
- **H2 — embedding storage shape.** corpus_chunk has no embedding column; the vector store is `sqlite-vec`
  (docs/01 §7) owned by L2.5, unbuilt. I persist to an ingestion-owned `corpus_embedding` table. When L2.5's
  gate freezes the vec-index shape, this may need reconciliation.
- **H3 — provenance source.** Fixtures don't share one `provenance:` convention (clean-brief has none). I derive
  from filename. If the intended provenance is richer (doc metadata, Docling structure), that's the LIVE path.
