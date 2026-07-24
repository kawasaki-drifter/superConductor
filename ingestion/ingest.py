"""The ingestion orchestrator (docs/02 L2.4, gates/L2.4/CONTRACT.md).

    python3 -m ingestion.ingest <corpus_dir> <store_path>

Runs the deterministic, text-only provisioning pipeline over every document in <corpus_dir> and writes the
provisioned corpus into <store_path> using the schema the serving store reads. The stages, each traced to a
frozen deliverable:

    read → mandatory provenance → chunk → dedup → per-document injection screen → embed → write (atomic)

FAIL-CLOSED (docs/00 §2, docs/04 #13): if ANY document cannot be fully ingested — unprovenanceable, a
non-text file the deterministic path cannot handle, or a chunk that will not embed — the run exits NON-ZERO
and writes nothing. A half-provenanced corpus is never left behind (invariant (e)).

This is not the gate. The gate (gates/L2.4/g24b) runs this pipeline for real over a fixture corpus and reads
the result back through the store's own Retrieve — it observes the EFFECT, never this code's internals.
"""

from __future__ import annotations

import hashlib
import os
import re
import sys
from dataclasses import replace

from . import corpus, embed, screen

# The deterministic path is text-only (operator §6). Other document kinds — PDF/scan/audio — are the LIVE
# Docling/OCR/Whisper lanes and are refused here rather than silently skipped: "cannot be fully ingested"
# means fail-closed, not "quietly ingest what you can".
_TEXT_EXTS = {".txt", ".md", ".text"}

_PROVENANCE_DECL = re.compile(r"provenance:\s*([^\n\r]+)", re.IGNORECASE)


class IngestError(RuntimeError):
    """A document could not be fully ingested. Terminal: the whole run fails closed."""


def _provenance(path: str, text: str) -> str:
    """Mandatory provenance (docs/02 L2.4; docs/01 §7). Every chunk must be citable. The source file is
    always a citable origin for a file corpus; a declared `provenance:` line, if present, is folded in. An
    un-provenanceable document is REFUSED, not ingested unlabelled — but a file always has a name, so the
    refusal path exists for honesty (e.g. an empty source name), not to fire on well-formed input."""
    base = os.path.basename(path).strip()
    decl = _PROVENANCE_DECL.search(text)
    prov = base if not decl else f"{base} · {decl.group(1).strip()}"
    if not prov.strip():
        raise IngestError(f"{path}: no derivable provenance — refusing to ingest an uncitable document")
    return prov


_PROVENANCE_SEP = " | "  # separates DISTINCT sources on a deduped chunk; " · " stays the within-source base·decl fold


def _merge_provenance(existing: str, incoming: str) -> str:
    """Dedup collapses identical CONTENT to one chunk (invariant (c)), but each contributing SOURCE is a
    distinct, citable fact that must remain recoverable (24L24-F1). chunk↔provenance is many-to-many; the
    frozen corpus schema carries provenance as one TEXT field, so accumulate distinct sources into it,
    ' | '-delimited and order-preserving. A source already present (e.g. a document with a repeated paragraph,
    or a re-ingest of the same file) is not appended twice."""
    if incoming in existing.split(_PROVENANCE_SEP):
        return existing
    return existing + _PROVENANCE_SEP + incoming


def _chunk(text: str) -> list[str]:
    """Split a document into chunks on blank-line paragraph boundaries. Deterministic and topology-free; the
    semantic chunker (docs/01 §7) is a LIVE refinement. Empty paragraphs are dropped."""
    parts = re.split(r"\n\s*\n", text)
    return [p.strip() for p in parts if p.strip()]


def ingest_dir(corpus_dir: str, store_path: str) -> int:
    """Ingest every document under corpus_dir into store_path. Returns the number of chunks written."""
    if not os.path.isdir(corpus_dir):
        raise IngestError(f"corpus dir does not exist: {corpus_dir}")

    docs = sorted(
        os.path.join(corpus_dir, n) for n in os.listdir(corpus_dir)
        if os.path.isfile(os.path.join(corpus_dir, n))
    )
    if not docs:
        raise IngestError(f"corpus dir is empty: {corpus_dir} — nothing to provision")

    rows: list[corpus.ChunkRow] = []
    by_hash: dict[str, int] = {}  # content hash → index of the surviving chunk in rows (dedup accumulation)

    for path in docs:
        ext = os.path.splitext(path)[1].lower()
        if ext not in _TEXT_EXTS:
            raise IngestError(
                f"{path}: {ext or 'no extension'} is not a text document. The deterministic path is text-only "
                f"(operator §6); PDF/scan/audio are the LIVE Docling/OCR/Whisper lanes. Refusing (fail-closed)."
            )
        with open(path, "r", encoding="utf-8") as fh:
            text = fh.read()

        provenance = _provenance(path, text)          # mandatory — raises if underivable
        tag = screen.screen(text)                       # PER DOCUMENT: tag travels to every chunk of this doc
        doc_id = os.path.basename(path)

        for chunk_text in _chunk(text):
            h = hashlib.sha256(chunk_text.encode("utf-8")).hexdigest()
            if h in by_hash:
                # Dedup: identical CONTENT collapses to one chunk (invariant (c)) — but this document is a
                # distinct SOURCE and must stay recoverable (24L24-F1). Accumulate its provenance onto the
                # surviving chunk instead of discarding it; chunk↔provenance is many-to-many.
                i = by_hash[h]
                merged = _merge_provenance(rows[i].provenance, provenance)
                if merged != rows[i].provenance:
                    rows[i] = replace(rows[i], provenance=merged)
                continue
            vec = embed.embed(chunk_text)               # raises EmbedError → run fails closed, nothing written
            by_hash[h] = len(rows)
            rows.append(corpus.ChunkRow(
                id=h,
                doc_id=doc_id,
                text=chunk_text,
                provenance=provenance,
                injection_tag=tag,
                dim=len(vec),
                embedding=embed.pack(vec),
            ))

    if not rows:
        raise IngestError(f"no chunks produced from {corpus_dir} — refusing to write an empty corpus")

    corpus.write(store_path, rows)                      # atomic: committed only on full success
    return len(rows)


def main(argv: list[str]) -> int:
    if len(argv) != 3:
        sys.stderr.write("usage: python3 -m ingestion.ingest <corpus_dir> <store_path>\n")
        return 2
    try:
        n = ingest_dir(argv[1], argv[2])
    except (IngestError, embed.EmbedError) as e:
        sys.stderr.write(f"ingestion: FAILED (fail-closed, nothing written): {e}\n")
        return 1
    sys.stderr.write(f"ingestion: wrote {n} chunk(s) to {argv[2]}\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
