"""The corpus writer — ingestion's ONE side of the read-only seam (docs/01 §7, services/knowledge/store.go).

The running system never writes the corpus; ingestion writes the file directly while the system is not
serving (store.go:237-241). This module produces that file. It replicates the corpus schema the serving store
reads BYTE-FOR-BYTE so the Go store's `migrate()` (CREATE ... IF NOT EXISTS) is a no-op over it — a drift here
is caught by the gate, which reads back through the store's own `Retrieve`, not by trust.

Write is ATOMIC and FAIL-CLOSED (invariant (e), docs/00 §2, docs/04 #13): the whole provisioned set is written
in a single transaction and committed only if every chunk made it. An interrupted or failed run commits
nothing, so a half-provenanced corpus is never left behind.
"""

from __future__ import annotations

import sqlite3
from dataclasses import dataclass

# The corpus schema, verbatim from services/knowledge/store.go:110-119. The serving store's migrate() will
# re-run this with IF NOT EXISTS and find nothing to do — the two must agree exactly or the gate reds.
_CORPUS_SCHEMA = """
CREATE TABLE IF NOT EXISTS corpus_chunk (
    id            TEXT PRIMARY KEY,
    doc_id        TEXT NOT NULL,
    text          TEXT NOT NULL,
    provenance    TEXT NOT NULL,
    injection_tag TEXT NOT NULL DEFAULT '',
    loc_start     INTEGER NOT NULL DEFAULT 0,
    loc_end       INTEGER NOT NULL DEFAULT 0,
    loc_page      INTEGER NOT NULL DEFAULT 0,
    ingest_id     TEXT    NOT NULL DEFAULT '',
    ingest_time   TEXT    NOT NULL DEFAULT ''
);
CREATE VIRTUAL TABLE IF NOT EXISTS corpus_fts USING fts5(text, content='corpus_chunk', content_rowid='rowid');

-- Ingestion-owned embedding sidecar. corpus_chunk carries no embedding column (store.go); the vector INDEX
-- (sqlite-vec, docs/01 §7) is L2.5's retrieval funnel and is unbuilt, so its shape is not invented here.
-- This table records that every chunk WAS embedded and its dimension — the honest, present-and-dimensioned
-- form of invariant (d) — pending L2.5 taking ownership of the vector index. (REPORT-L2.4 HOLE H2.)
CREATE TABLE IF NOT EXISTS corpus_embedding (
    chunk_id  TEXT PRIMARY KEY REFERENCES corpus_chunk(id),
    dim       INTEGER NOT NULL,
    embedding BLOB    NOT NULL
);
"""


@dataclass(frozen=True)
class ChunkRow:
    id: str
    doc_id: str
    text: str
    provenance: str
    injection_tag: str
    dim: int
    embedding: bytes
    # Mandatory provenance fields 2 & 3 (docs/02 L2.4, amended 2026-07-24; gates/L2.4 g24g). The
    # locator is a character-offset span [loc_start, loc_end) into the source (loc_page is the
    # paginated anchor, 0 for text). The ingest identity names the run (ingest_id) and admission
    # time (ingest_time, RFC3339 UTC) that admitted this chunk.
    loc_start: int
    loc_end: int
    loc_page: int
    ingest_id: str
    ingest_time: str


def write(store_path: str, rows: list[ChunkRow]) -> None:
    """Write the whole provisioned corpus into store_path atomically. Commits only on full success."""
    conn = sqlite3.connect(store_path)
    try:
        # WAL to match the serving store's open pragma; the serving process opens the same file. We fold the
        # WAL back into the main db file on close so the Go reader sees one self-contained artefact.
        conn.execute("PRAGMA journal_mode=WAL")
        conn.executescript(_CORPUS_SCHEMA)
        conn.execute("BEGIN")
        for r in rows:
            cur = conn.execute(
                "INSERT INTO corpus_chunk "
                "(id, doc_id, text, provenance, injection_tag, "
                " loc_start, loc_end, loc_page, ingest_id, ingest_time) "
                "VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
                (r.id, r.doc_id, r.text, r.provenance, r.injection_tag,
                 r.loc_start, r.loc_end, r.loc_page, r.ingest_id, r.ingest_time),
            )
            # corpus_fts is an EXTERNAL-content FTS5 table (content='corpus_chunk'): inserts into corpus_chunk
            # do NOT populate it automatically. Retrieve joins corpus_fts.rowid = corpus_chunk.rowid, so the
            # FTS row MUST carry the chunk's rowid or BM25 retrieval finds nothing.
            conn.execute(
                "INSERT INTO corpus_fts (rowid, text) VALUES (?, ?)",
                (cur.lastrowid, r.text),
            )
            conn.execute(
                "INSERT INTO corpus_embedding (chunk_id, dim, embedding) VALUES (?, ?, ?)",
                (r.id, r.dim, r.embedding),
            )
        conn.commit()
        conn.execute("PRAGMA wal_checkpoint(TRUNCATE)")
    except BaseException:
        conn.rollback()
        raise
    finally:
        conn.close()
