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
CREATE TABLE IF NOT EXISTS corpus_parent (
    id        TEXT PRIMARY KEY,
    text      TEXT NOT NULL,
    loc_start INTEGER NOT NULL DEFAULT 0,
    loc_end   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS corpus_chunk (
    id             TEXT PRIMARY KEY,
    doc_id         TEXT NOT NULL,
    text           TEXT NOT NULL,
    -- What BM25 indexes. NOT the cited span: the text column above is the verbatim locator
    -- target (24INGEST-P1) and the veto's input, and both forbid synthesised prefixes. This
    -- column carries the section-heading path (and, for a table row, the table's header row)
    -- so a chunk is findable by the terms of the section/table it lives in without those terms
    -- entering the citation, the model's context, or the entailment premise (24INGEST-P3).
    retrieval_text TEXT NOT NULL,
    provenance     TEXT NOT NULL,
    injection_tag  TEXT NOT NULL DEFAULT '',
    loc_start      INTEGER NOT NULL DEFAULT 0,
    loc_end        INTEGER NOT NULL DEFAULT 0,
    loc_page       INTEGER NOT NULL DEFAULT 0,
    parent_id      TEXT    NOT NULL DEFAULT '' REFERENCES corpus_parent(id),
    ingest_id      TEXT    NOT NULL DEFAULT '',
    ingest_time    TEXT    NOT NULL DEFAULT '',
    -- L2.7 (gates/L2.7/CONTRACT.md §2/§3): the Scheme.Resolve-derived mark. Verbatim from
    -- services/knowledge/store.go's own corpus_chunk declaration (24CORPUS-P1/24EXP-P1).
    classification TEXT    NOT NULL DEFAULT ''
);
-- Indexes retrieval_text, NOT text (24INGEST-P3). `text` stays the verbatim locator target and
-- the veto's input; BM25 needs surrounding context (a heading, a table header) that would break
-- both of those roles if it were spliced into `text` itself.
--
-- tokenize='porter unicode61' (A4, 24RETR-P3 review): default unicode61 has no stemmer, so "layers" does
-- not match "layer" — porter wraps it with English stemming. MUST STAY BYTE-IDENTICAL, in canonical form,
-- with services/knowledge/corpus_schema.go's corpusIndexDDL — 24CORPUS-P1 is exactly this trap: SQLite
-- stores this statement verbatim, and any spelling difference (this one included) makes the two
-- declarations different objects to the appliance's inventory custody, which then reports a foreign
-- "re-declared table" on every ingest.
CREATE VIRTUAL TABLE IF NOT EXISTS corpus_fts USING fts5(retrieval_text, content='corpus_chunk', content_rowid='rowid', tokenize='porter unicode61');

-- Per-source locators, verbatim from services/knowledge/store.go (invariant (h); 24L24-F3C). chunk↔provenance
-- is many-to-many (24L24-F1); the locator follows — each contributing source carries its OWN character-offset
-- span into THAT source, so a deduped chunk naming N sources is citable inside every one of them, not just the
-- first. One row per (chunk, contributing source); seq preserves accumulation order. The serving store's
-- migrate() re-runs this with IF NOT EXISTS and finds nothing to do — the two schemas must agree exactly.
CREATE TABLE IF NOT EXISTS corpus_chunk_source (
    chunk_id  TEXT    NOT NULL REFERENCES corpus_chunk(id),
    seq       INTEGER NOT NULL DEFAULT 0,
    doc_id    TEXT    NOT NULL DEFAULT '',
    loc_start INTEGER NOT NULL DEFAULT 0,
    loc_end   INTEGER NOT NULL DEFAULT 0,
    loc_page  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (chunk_id, seq)
);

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
class ParentRow:
    """One enclosing SECTION (parent-child chunking arc, Step 2). `text` is source[loc_start:loc_end)
    VERBATIM — a larger span, never a synthesis, verified at construction (ingest.py). `id` is the
    sha256 of `text`, so identical sections (the common case: every child of one table shares one
    parent) collapse to ONE row regardless of how many chunks reference it — write() inserts with
    OR IGNORE on this primary key, so the dedup is enforced by sqlite itself, not by caller bookkeeping."""
    id: str
    text: str
    loc_start: int
    loc_end: int


@dataclass(frozen=True)
class SourceRef:
    """One contributing source's OWN locator for a deduped chunk (invariant (h); 24L24-F3C). doc_id is the
    source that appears in the chunk's provenance; the span is a character-offset locator INTO THAT source
    (str indices == Go runes, docs/02 L2.4 field 2 units)."""
    doc_id: str
    loc_start: int
    loc_end: int
    loc_page: int


@dataclass(frozen=True)
class ChunkRow:
    id: str
    doc_id: str
    text: str
    # What BM25 indexes, distinct from `text` (24INGEST-P3). See _CORPUS_SCHEMA's retrieval_text
    # column comment for why the two must not be the same value.
    retrieval_text: str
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
    # The enclosing SECTION this chunk lives in (parent-child chunking arc, Step 2) — a reference to a
    # ParentRow, not the text or offsets inline: many children share one parent (every row of one table),
    # and corpus_chunk is the table the citing path reads on every request, so storing the same section's
    # text once per child here would be exactly 24SPILL-P36's shape (duplicate copies that can drift).
    # '' means no parent was computed (should not happen for a real ingest; defaults for older callers).
    parent_id: str
    ingest_id: str
    ingest_time: str
    # PER-SOURCE locators (invariant (h); 24L24-F3C). One SourceRef per contributing source named in
    # provenance (the first-seen source included), accumulation-ordered. The scalar loc_* above stay the
    # first-seen (doc_id) source's span — g24g binds them; these carry each source's OWN span so a deduped
    # chunk naming N sources is citable inside every one of them (a single shared span mis-cites all but the
    # first). Defaults to empty so this dataclass stays constructible from older call sites.
    sources: tuple[SourceRef, ...] = ()


def write(store_path: str, rows: list[ChunkRow], parents: list[ParentRow] = ()) -> None:
    """Write the whole provisioned corpus into store_path atomically. Commits only on full success."""
    conn = sqlite3.connect(store_path)
    try:
        # WAL to match the serving store's open pragma; the serving process opens the same file. We fold the
        # WAL back into the main db file on close so the Go reader sees one self-contained artefact.
        conn.execute("PRAGMA journal_mode=WAL")
        conn.executescript(_CORPUS_SCHEMA)
        conn.execute("BEGIN")
        # corpus_parent FIRST: corpus_chunk.parent_id references it, and — more load-bearing than the FK
        # declaration itself, which sqlite does not enforce here — a chunk row must never be selectable
        # before the section its citation would resolve to exists. OR IGNORE is the dedup: `id` is the
        # sha256 of `text` (ParentRow's own doc), so every child of one table's five rows inserts the
        # SAME row five times and only the first commits — sqlite enforces the dedup, not this loop.
        for p in parents:
            conn.execute(
                "INSERT OR IGNORE INTO corpus_parent (id, text, loc_start, loc_end) VALUES (?, ?, ?, ?)",
                (p.id, p.text, p.loc_start, p.loc_end),
            )
        for r in rows:
            cur = conn.execute(
                "INSERT INTO corpus_chunk "
                "(id, doc_id, text, retrieval_text, provenance, injection_tag, "
                " loc_start, loc_end, loc_page, parent_id, ingest_id, ingest_time) "
                "VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
                (r.id, r.doc_id, r.text, r.retrieval_text, r.provenance, r.injection_tag,
                 r.loc_start, r.loc_end, r.loc_page, r.parent_id,
                 r.ingest_id, r.ingest_time),
            )
            # corpus_fts is an EXTERNAL-content FTS5 table (content='corpus_chunk'): inserts into corpus_chunk
            # do NOT populate it automatically. Retrieve joins corpus_fts.rowid = corpus_chunk.rowid, so the
            # FTS row MUST carry the chunk's rowid or BM25 retrieval finds nothing. Indexes retrieval_text,
            # NOT text (24INGEST-P3) — see the schema's own column comment.
            conn.execute(
                "INSERT INTO corpus_fts (rowid, retrieval_text) VALUES (?, ?)",
                (cur.lastrowid, r.retrieval_text),
            )
            conn.execute(
                "INSERT INTO corpus_embedding (chunk_id, dim, embedding) VALUES (?, ?, ?)",
                (r.id, r.dim, r.embedding),
            )
            # Per-source locators (invariant (h); 24L24-F3C): one row per contributing source, seq-ordered so
            # Retrieve returns them in accumulation order. Every chunk has at least its own first-seen source.
            for seq, s in enumerate(r.sources):
                conn.execute(
                    "INSERT INTO corpus_chunk_source "
                    "(chunk_id, seq, doc_id, loc_start, loc_end, loc_page) VALUES (?, ?, ?, ?, ?, ?)",
                    (r.id, seq, s.doc_id, s.loc_start, s.loc_end, s.loc_page),
                )
        conn.commit()
        conn.execute("PRAGMA wal_checkpoint(TRUNCATE)")
    except BaseException:
        conn.rollback()
        raise
    finally:
        conn.close()
