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
import json
import os
import re
import sys
import time
import uuid
from dataclasses import replace
from datetime import datetime, timezone

from . import corpus, embed, screen
from .withhold import withheld

# The deterministic path is text-only (operator §6). Other document kinds — PDF/scan/audio — are the LIVE
# Docling/OCR/Whisper lanes and are refused here rather than silently skipped: "cannot be fully ingested"
# means fail-closed, not "quietly ingest what you can".
_TEXT_EXTS = {".txt", ".md", ".text"}
_PDF_EXTS  = {".pdf"}

_DOCLING_ARTIFACTS_ENV = "SC_DOCLING_ARTIFACTS"


def _read_pdf(path: str) -> str:
    """Extract a PDF to markdown via Docling (24INGEST-P6). This is the ONE PDF lane — there is no pypdf
    fallback (docs/00 §6, 2026-08-25): the same document extracted two ways yields two different chunk
    shapes, a correctness surface rather than a performance option, so a box that cannot run Docling
    refuses PDFs rather than silently ingesting them through a different, unreviewed extraction path.

    `artifacts_path` is REQUIRED and points at the digest-verified Docling payload (SC_DOCLING_ARTIFACTS,
    set by cmd/scd/provision_ingest.go ONLY after verifyPDFExtractionPayload has proved the payload matches
    the signed loadout's pin). Passing artifacts_path makes Docling read ONLY from that directory — it never
    calls huggingface_hub's resolver, online or offline — which is what makes a corpus PDF's presence not an
    outbound-network question (measured, 24INGEST-P6: converts under `sandbox-exec` with `(deny network*)`).
    RapidOCR is forced onto the onnxruntime backend explicitly, not left to auto-detection: the payload only
    pre-fetches the onnxruntime English weights, and auto-detection falling through to the torch backend is
    the exact air-gap failure this arc measured (a `.pth` fetch from modelscope.cn with no cached weights).

    Raises IngestError if SC_DOCLING_ARTIFACTS is unset (this ingestor was invoked directly, bypassing the
    Go preflight) or extraction yields nothing usable (an image-only PDF that OCR could not read either)."""
    artifacts_path = os.environ.get(_DOCLING_ARTIFACTS_ENV, "")
    if not artifacts_path:
        raise IngestError(
            f"{path}: PDF ingestion requires Docling's digest-verified payload, and {_DOCLING_ARTIFACTS_ENV} "
            f"is not set in this process's environment. This ingestor is meant to be spawned by "
            f"cmd/scd/provision_ingest.go, which sets it only after verifying the payload against the "
            f"signed loadout (scripts/provision-docling.sh) — running ingestion/ingest.py directly bypasses "
            f"that check, which is why it is refused here rather than silently degraded to a weaker extractor."
        )
    from docling.datamodel.base_models import InputFormat
    from docling.datamodel.pipeline_options import PdfPipelineOptions, RapidOcrOptions
    from docling.document_converter import DocumentConverter, PdfFormatOption

    pipeline_options = PdfPipelineOptions(
        artifacts_path=artifacts_path,
        ocr_options=RapidOcrOptions(backend="onnxruntime", lang=["en"]),
    )
    converter = DocumentConverter(
        format_options={InputFormat.PDF: PdfFormatOption(pipeline_options=pipeline_options)}
    )
    result = converter.convert(path)
    text = result.document.export_to_markdown()

    # Docling artifact, not a PDF-extraction artifact: an image placeholder Docling emits for every
    # embedded figure/photo it does not transcribe. Not prose the veto or the embedder should see; left
    # in, each bare "<!-- image -->" between blank lines becomes its OWN contentless chunk under
    # _chunk()'s blank-line paragraph split (measured: 95 of them in the operator's equipment PDF).
    text = re.sub(r"<!--\s*image\s*-->", "", text)
    #
    # A7 (24RETR-P3 review): the `re.sub(r"\[\d+\]", "", text)` bracketed-number strip that stood here is
    # DELETED, not narrowed. It was written for Wikipedia's `[1]`/`[2]` footnote markers, and it strips
    # corpus-wide, unconditionally, over content this appliance does not control the shape of — which
    # means it also corrupts anything else that happens to be digits in brackets: a UK neutral citation
    # ([2026] EWHC 123 loses its year token, becoming a case reference that no longer names its own year),
    # a bracketed table value, a statutory cross-reference. This corpus (docs/reviews/26AUG-RET-
    # CONSOLIDATED-handoff.md) is exactly the shape this bites hardest: legislation and Home Office Codes
    # of Practice, not Wikipedia articles. If footnote noise measurably hurts on the P1 harness, the fix is
    # a SCOPED, span-aware strip (Wikipedia-shaped superscript markers specifically), never a corpus-wide
    # regex over bracketed digits.
    text = re.sub(r"[ \t]{2,}", " ", text)
    text = re.sub(r"\n{3,}", "\n\n", text).strip()
    if not text.strip():
        raise IngestError(f"{path}: Docling extraction yielded nothing — the file may be a scan OCR could not read.")
    return text

# PROGRESS_MARKER prefixes a line of NDJSON on stdout, one per document start/finish (24INGEST-P6: the
# Provision UI needs per-document progress rather than one indeterminate spinner for a corpus that can take
# tens of minutes with Docling in the loop). The marker is distinctive enough that no error message would
# ever start with it by accident, and cmd/scd/provision_ingest.go's stdout line-tee forwards a line matching
# it as an SSE `progress` event while still capturing the RAW bytes unchanged for the existing opaque-wrap-
# on-failure path — this is additive, not a replacement for that handling. Flushed explicitly: stdout is
# fully buffered (not line-buffered) once it is a pipe rather than a tty, and an unflushed progress line
# would sit in this process's buffer until exit, arriving as a curiosity after the ingest was already over
# instead of the live signal it exists to be.
PROGRESS_MARKER = "@@PROGRESS@@ "


def _report_progress(**fields) -> None:
    sys.stdout.write(PROGRESS_MARKER + json.dumps(fields) + "\n")
    sys.stdout.flush()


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


def _merge_sources(
    existing: tuple[corpus.SourceRef, ...], doc_id: str, loc_start: int, loc_end: int, loc_page: int
) -> tuple[corpus.SourceRef, ...]:
    """The per-source locator's other half of _merge_provenance (invariant (h); 24L24-F3C). When dedup folds
    an identical paragraph from another SOURCE onto the surviving chunk, that source sits at its OWN offset in
    its OWN document — so accumulate its span here, not just its name. Keyed by doc_id (like _merge_provenance
    keys by source string): a source already present — a paragraph repeated within one document, or a re-ingest
    of the same file — keeps its first-seen span rather than being appended twice."""
    if any(s.doc_id == doc_id for s in existing):
        return existing
    return existing + (corpus.SourceRef(doc_id, loc_start, loc_end, loc_page),)


# Safe ceiling for one chunk, in characters, measured against nomic-embed-text (2048-token context) on
# 2026-08-23 for OPEN-FINDINGS 24INGEST-P1. Table rows at 7040 chars embed; 8800 fail with HTTP 500
# "the input length exceeds the context length", and the ingest is fail-closed, so ONE oversized chunk
# aborts the whole corpus. 4500 leaves margin for both content types, because a character count does not
# predict the ceiling: markdown tables tokenise far denser than prose, and the two chunks that motivated
# this finding (14317 and 8442 chars) were both tables.
#
# RE-VERIFIED 2026-08-28 (24RETR-P3 review, A3+recompute): this bounds chunk_text, but A3 changed what
# gets EMBEDDED to retrieval_text = heading_path + "\n" + chunk_text, which can exceed this by whatever
# heading_path adds — and heading_path itself has no cap (it is every current heading level joined by
# newline). MEASURED against the pinned embedder, not assumed: a real 4500-char table sample (List of
# equipment of the British Army) embeds successfully alone, WITH a realistic 114-char heading path
# (retrieval_text 4602 chars), and WITH a deliberately verbose 6-level, 595-char heading stack
# (retrieval_text 5083 chars) — all well inside the 7040-char boundary this constant already carries
# 2540 chars of margin against. 4500 stays correct for chunk_text; no numeric change needed. Residual,
# disclosed and not fixed here: heading_path's own length is still unbounded, so a document with an
# unusually deep AND unusually verbose heading stack could in principle still exceed the embedder's real
# ceiling — not reached by anything measured on the real 2026-08-28 corpus, and not guarded against.
_CHUNK_CHAR_LIMIT = 4_500


def _trim_span(text: str, a: int, b: int) -> tuple[int, int]:
    """Narrow [a, b) past surrounding whitespace. Offsets are MOVED, never a stripped copy taken: the
    locator contract is text[start:end] == chunk_text, and rstrip() on a copy silently breaks it."""
    while a < b and text[a].isspace():
        a += 1
    while b > a and text[b - 1].isspace():
        b -= 1
    return a, b


def _cut_on(text: str, spans: list[tuple[int, int]], seps: list[tuple[int, int]],
            limit: int) -> list[tuple[int, int]]:
    """Re-cut any span longer than limit at the given separator positions, greedily.

    spans and seps are [start, end) index pairs into text. A separator is DROPPED at the join, so the
    next span begins after it — every returned span is still a verbatim slice of text."""
    out: list[tuple[int, int]] = []
    for lo, hi in spans:
        if hi - lo <= limit:
            out.append((lo, hi))
            continue
        inner = [(ss, se) for ss, se in seps if lo < ss and se <= hi]
        cur = lo
        last_ok = -1
        for ss, se in inner:
            if ss - cur > limit and last_ok >= 0:
                out.append((cur, last_ok))
                cur = se
                last_ok = -1
                continue
            last_ok = ss
        if cur < hi:
            out.append((cur, hi))
    return [(a, b) for a, b in ((_trim_span(text, lo, hi)) for lo, hi in out) if b > a]


def _split_oversized(text: str, abs_start: int, retrieval_prefix: str,
                      parent_span: tuple[int, int]) -> list[tuple[str, str, int, int, int, int]]:
    """Split a paragraph over _CHUNK_CHAR_LIMIT: sentence boundaries, then line boundaries, then a hard cut.

    Returns (chunk_text, retrieval_text, start, end, parent_start, parent_end) 6-tuples in the same shape
    as _chunk, with offsets ABSOLUTE in the source document (abs_start is this paragraph's offset there).
    retrieval_prefix (24INGEST-P3, the heading path and, for a table row, its header row) is prepended to
    EVERY sub-chunk's retrieval_text — each piece is still "inside" the same section/row after the cut.
    parent_span (parent-child chunking arc, Step 1) is the SAME enclosing-section span for every sub-chunk
    this call produces — splitting one oversized paragraph does not change which section it lives in.

    EVERY CHUNK IS A VERBATIM SLICE OF THE SOURCE AND THE SPAN IS COMPUTED FROM INDICES, NEVER BY
    REBUILDING THE TEXT. That is the whole of docs/02 L2.4 field 2 — the locator must "cite INSIDE a
    source, not merely name it" — and it is the one thing this function can quietly get wrong. The
    obvious implementation, re.split() on the separators and rejoining the parts with " ", MEASURED
    2026-08-23 as breaking text[start:end] == chunk_text on 80 of 718 sub-chunks across docs/*.md: the
    split CONSUMES a separator that may be a newline or several spaces and the join puts back exactly
    one, so every later offset in the paragraph drifts. It happens to hold for a markdown TABLE, which
    is why the two chunks that motivated 24INGEST-P1 would not have caught it.

    The hard cut is not optional: a single line with no sentence break — one long table row, a minified
    blob — is unreachable by both boundary passes, and a chunk still over the limit is the very thing
    that aborts the corpus.
    """
    end = len(text)
    spans = [(0, end)]
    # Sentence boundaries, then line boundaries. finditer gives the separator's own span, so the join
    # drops exactly the bytes that separated the two sides.
    spans = _cut_on(text, spans, [m.span() for m in re.finditer(r"(?<=[.!?])\s+", text)], _CHUNK_CHAR_LIMIT)
    spans = _cut_on(text, spans, [m.span() for m in re.finditer(r"\n", text)], _CHUNK_CHAR_LIMIT)
    # Hard cut, for a span no boundary reaches.
    hard: list[tuple[int, int]] = []
    for lo, hi in spans:
        while hi - lo > _CHUNK_CHAR_LIMIT:
            cut = lo + _CHUNK_CHAR_LIMIT
            a, b = _trim_span(text, lo, cut)
            if b > a:
                hard.append((a, b))
            lo = cut
        a, b = _trim_span(text, lo, hi)
        if b > a:
            hard.append((a, b))
    p_start, p_end = parent_span
    return [
        (text[a:b], (retrieval_prefix + "\n" + text[a:b]) if retrieval_prefix else text[a:b],
         abs_start + a, abs_start + b, p_start, p_end)
        for a, b in hard
    ]


# A markdown heading alone is not a chunk. It repeats its section's terms and holds no content, so it
# outranks the chunk that answers the question and hands the model a title with no body (24INGEST-P2,
# measured 2026-08-24: "What are the six layers?" retrieved `## 4. Layers`, 12 chars). Attach it to the
# paragraph it introduces. The locator spans BOTH so text[start:end] == chunk_text still holds — this is
# why the merge is done on indices, not by concatenating strings.
_HEADING_RE = re.compile(r"^#{1,6}\s")
_HEADING_MAX_CHARS = 120

# 24INGEST-P4 (docket #9, Bolton's eight footnotes, ops/PHASE-D-ONE-PAGERS-2026-09-17.md D2's relevance
# item): a footnote record ("111 Oral evidence - Ambassador John Bolton, 21 March 2023.") is the single
# best lexical AND semantic match for a "<name> ... <date>" question precisely BECAUSE that citation
# record IS its whole content — it out-ranks the body paragraph that actually states what Bolton
# testified, and eight near-identical footnotes (one per index the body cites) look like eight
# independent measured claims instead of one degenerate apparatus hit. Apparatus text names ITS SOURCE,
# never the document's own content, and must never become a citable chunk. TWO DISTINCT DETECTORS below,
# not one fuzzy combined heuristic — MEASURED against two real corpus documents that use two different
# conventions for the same apparatus:
#
# (1) HEADING-SCOPED (_in_apparatus_section) — for a document that collects its citations under one
# section. A numbered-list regex on its own (`^\d+\.\s`) is indistinguishable from a genuine enumerated
# genuine enumerated body list elsewhere in the corpus (equipment counts, numbered requirements,
# procedural steps) — MEASURED against the real corpus (List_of_equipment_of_the_British_Army.pdf): the
# body's own "## Vision systems" list and a references list both contain numbered/bulleted lines, and
# only the ENCLOSING HEADING tells them apart. references?/footnotes?/endnotes?/bibliography are
# unambiguous apparatus words; bare "notes" is deliberately excluded — "## Field notes" or "## Design
# notes" are body content, not a citation list, and a word this common is the over-refusal side of the
# same coin 24INGEST-P4 is not licensed to touch (docs/01 §7). "external links" joins the list MEASURED,
# not guessed: the real corpus (List_of_equipment_of_the_British_Army.pdf) carries a Wikipedia-style
# "## External links" section of the identical shape (numbered citation-record entries) immediately
# after "## References" — the same apparatus, a different heading word, caught only because this fix was
# checked against real extracted text rather than assumed correct from the mechanism alone.
_APPARATUS_HEADING_RE = re.compile(
    r"\b(references?|footnotes?|endnotes?|bibliography|external\s+links?)\b", re.IGNORECASE
)


def _in_apparatus_section(heading_stack: dict[int, str]) -> bool:
    """True iff ANY heading currently enclosing this position (checked at every depth, not just the
    deepest) names a references/footnotes/endnotes/bibliography section — "## Sources" -> "### 2023"
    still means every paragraph under it is apparatus, a subsection heading does not un-scope it."""
    return any(_APPARATUS_HEADING_RE.search(h) for h in heading_stack.values())


# (2) SHAPE-SCOPED (_is_apparatus_paragraph) — for a document with NO apparatus heading at all: docket
# #9's own document (isc_special-report-iran_2025.pdf) threads each page footnote inline as its own
# paragraph, wherever the source page break fell, never collected under one section — heading-scoping
# alone would catch NONE of Bolton's eight. MEASURED against that real corpus: 443 footnotes in this one
# document are the pure "<N> Oral evidence - <witness>, <date>." / "<N> Written evidence - <source>,
# <date>." shape and carry NOTHING beyond the citation record. Anchored to the WHOLE paragraph (`match`
# against a string with no internal blank line, `.` not matching newlines, ending `\s*$`), not just its
# opening — a SUBSTANTIVE footnote in the SAME document ("14 As previously noted, the Committee began
# this Inquiry...", "21 Academic Michael Axworthy explains... (Revolutionary Iran, ...)") carries real
# content beyond a bare citation and does NOT match, so it is correctly left alone: this shape must not
# become a second over-refusal surface (docs/01 §7) by discarding a footnote that states a fact.
_FOOTNOTE_CITATION_RE = re.compile(r"^\d{1,4}\s+(?:Oral|Written)\s+evidence\s*[-–—]\s*.+\.\s*$")


def _is_apparatus_paragraph(stripped: str) -> bool:
    """True iff `stripped` (one whole _chunk_full paragraph) is ENTIRELY a bare footnote citation
    record — nothing beyond naming its source. Independent of _in_apparatus_section: a document may have
    one, the other, both, or neither, and each was found by checking a REAL corpus document that needed
    it, not assumed from the mechanism alone."""
    return bool(_FOOTNOTE_CITATION_RE.match(stripped))


def _heading_depth(heading: str) -> int:
    """The nesting depth of a markdown heading — its leading run of `#` characters."""
    return len(heading) - len(heading.lstrip("#"))


# A markdown table chunked whole dilutes every row's terms across the rows around it: `L5.6` occurring
# once in a 1640-char table is buried by BM25's length normalisation under any shorter chunk that merely
# names it (24INGEST-P3, measured: `docs/02-DELIVERABLES.md`'s D-L5 table lost the retrieval race for
# "What does L5.6 do?" to an unrelated chunk that just happened to say "L5.6" in passing). One chunk per
# DATA row fixes the dilution directly; the header row supplies the column names a bare row like
# `| Go | **1.26.4** |` cannot on its own, in retrieval_text rather than in the citation.
_TABLE_ROW_RE = re.compile(r"^\s*\|")
_TABLE_SEP_RE = re.compile(r"^\|?[\s:|-]+\|?$")

# Parent-child chunking arc, Step 1. A parent is the enclosing SECTION — a LARGER VERBATIM SPAN, not a
# synthesis, so source[parent_start:parent_end] == the parent text by construction, the same locator
# contract every child span already satisfies. Bounded at 4x the child ceiling so one enormous section
# (or a document with no headings at all) cannot become a parent the embedder or the NLI model cannot
# process — the NLI model's own 512-token window is measured separately (Step 2), this is a coarse
# character backstop, not that measurement.
_PARENT_CHAR_LIMIT = _CHUNK_CHAR_LIMIT * 4


def _section_ends(text: str) -> dict[int, int]:
    """Pre-pass over text: map each heading's start offset to its SECTION'S END — the start of the next
    heading at the same or shallower depth, or len(text) if none. Reuses _chunk's own heading detection
    (_HEADING_RE, _HEADING_MAX_CHARS, _heading_depth) so a position is a heading here iff _chunk treats it
    as one; the two must agree or a chunk's parent could be computed against a boundary _chunk itself does
    not observe."""
    headings: list[tuple[int, int]] = []  # (start, depth), document order
    cursor = 0
    for part in re.split(r"\n\s*\n", text):
        stripped = part.strip()
        if not stripped:
            continue
        start = text.index(stripped, cursor)
        cursor = start + len(stripped)
        if _HEADING_RE.match(stripped) and len(stripped) <= _HEADING_MAX_CHARS:
            headings.append((start, _heading_depth(stripped)))
    ends: dict[int, int] = {}
    for i, (hs, hd) in enumerate(headings):
        end = len(text)
        for hs2, hd2 in headings[i + 1:]:
            if hd2 <= hd:
                end = hs2
                break
        ends[hs] = end
    return ends


def _bound_parent(child_start: int, child_end: int, parent_start: int, parent_end: int) -> tuple[int, int]:
    """Clip an over-long parent span to _PARENT_CHAR_LIMIT while keeping the child's own span INSIDE it —
    a parent that excluded the child it is the parent of would be a contradiction in terms. Slides the
    window forward from parent_start only as far as the child requires (child length is always well under
    the limit — it is bounded at _CHUNK_CHAR_LIMIT elsewhere — so this always has room)."""
    if parent_end - parent_start <= _PARENT_CHAR_LIMIT:
        return parent_start, parent_end
    window_end = min(parent_end, parent_start + _PARENT_CHAR_LIMIT)
    if child_end > window_end:
        window_end = min(parent_end, child_end)
    window_start = max(parent_start, window_end - _PARENT_CHAR_LIMIT)
    return window_start, window_end


def _table_data_rows(text: str, abs_start: int, table_text: str, heading_path: str,
                      parent_span: tuple[int, int]) -> list[tuple[str, str, int, int, int, int]]:
    """table_text is one markdown table paragraph (text[abs_start:abs_start+len(table_text)]), one row per
    physical line — the convention every table in this corpus uses. Row 0 is the header; row 1 is the
    `|---|---|` separator, if present. Neither is emitted as a chunk of its own — both carry no fact, they
    are context FOR the rows. Each data row becomes its own chunk: its `text` is that row's own trimmed,
    verbatim span (still text[start:end], so 24INGEST-P1 holds — row splitting happens BEFORE the size
    bound, same as heading attachment), and its retrieval_text is heading_path + the header row + the row
    itself. A table with no data rows (header/separator only, or malformed) emits nothing rather than
    guessing at one. parent_span (parent-child chunking arc, Step 1) is the section enclosing this WHOLE
    table — every row of one table shares one parent, entailed and cited once (Step 2's dedup), not once
    per row."""
    lines = table_text.split("\n")
    header_row = lines[0].strip()
    data_start_idx = 1
    if len(lines) > 1 and _TABLE_SEP_RE.match(lines[1].strip()):
        data_start_idx = 2
    retrieval_prefix = (heading_path + "\n" + header_row) if heading_path else header_row

    out: list[tuple[str, str, int, int, int, int]] = []
    cursor = abs_start
    for i, line in enumerate(lines):
        raw_start = cursor
        raw_end = raw_start + len(line)
        cursor = raw_end + 1  # +1 for the '\n' this split() consumed
        if i < data_start_idx:
            continue
        start, end = _trim_span(text, raw_start, raw_end)
        if end <= start:
            continue  # a blank internal line — no fact to chunk
        row_text = text[start:end]
        p_start, p_end = _bound_parent(start, end, *parent_span)
        if len(row_text) <= _CHUNK_CHAR_LIMIT:
            out.append((row_text, retrieval_prefix + "\n" + row_text, start, end, p_start, p_end))
        else:
            out.extend(_split_oversized(row_text, start, retrieval_prefix, (p_start, p_end)))
    return out


def _chunk(text: str) -> list[tuple[str, str, int, int]]:
    """Backward-compatible 4-tuple view of _chunk_full, WITHOUT the parent span (parent-child chunking
    arc, Step 1). Kept as its own name, not a shim inline at every call site, because gates/L2.4's own
    frozen probe calls `_chunk` directly and unpacks exactly four values (`for chunk_text, retrieval_text,
    start, end in _chunk(text)`) — gates/ is the reviewer's, so _chunk's contract does not change; the new
    capability lives under a new name and ingest_dir (the only production caller) uses that one."""
    return [(a, b, c, d) for a, b, c, d, _, _ in _chunk_full(text)]


def _chunk_full(text: str) -> list[tuple[str, str, int, int, int, int]]:
    """Split a document into chunks on blank-line paragraph boundaries, returning each chunk's text, its
    RETRIEVAL text, its LOCATOR (a character-offset span [start, end) such that text[start:end] ==
    chunk_text, docs/02 L2.4 field 2), and its PARENT span (parent-child chunking arc, Step 1) — a second,
    LARGER character-offset span [parent_start, parent_end) such that text[parent_start:parent_end] is the
    enclosing SECTION this chunk lives in. Deterministic and topology-free; the semantic chunker (docs/01
    §7) is a LIVE refinement. Empty paragraphs are dropped.

    The span is computed by locating each stripped chunk in the ORIGINAL text from a monotonically advancing
    cursor — re.split consumes the blank-line separators, so the surviving chunk is a verbatim substring of
    the source and text.index from the cursor recovers exactly its offset. char offset == byte offset for
    ASCII (the text-path invariant docs/02 L2.4 names); the span points INSIDE the source, it does not merely
    name the document.

    A bare markdown heading (24INGEST-P2) is never emitted on its own: its start index is held in
    `heading_start` and folded into the NEXT paragraph's span, so the eventual chunk is text[start:end]
    spanning both — still a verbatim slice, never a rebuilt string. Consecutive headings chain: each one
    just extends how far back `heading_start` reaches. A heading with no following paragraph (end of
    document) is emitted as-is, since there is nothing to attach it to.

    RETRIEVAL TEXT (24INGEST-P3) is what BM25 indexes, kept separate from the cited `chunk_text`: every
    heading paragraph walked — held back for a merge or not — updates `heading_stack`, keyed by nesting
    depth, outermost first; a heading at depth d replaces any prior entry at d and drops every deeper
    entry, so the stack is always the CURRENT path of enclosing sections. Each emitted chunk's
    retrieval_text is that path (joined by newlines) prepended to its own text — findable by its
    section's terms without those terms ever entering the citation, the model's context, or the
    entailment premise.

    THE PARENT SPAN tracks heading_stack's DEEPEST entry alongside its OWN start offset (`heading_starts`,
    parallel to `heading_stack`) and looks up that heading's section end in `section_ends` (the pre-pass
    above) — so the parent is "from the enclosing heading through to the next heading of the same or
    shallower depth", exactly the arc's Step 1 spec, and it is the SAME heading_stack the retrieval path
    already trusts to describe "the current path of enclosing sections". A chunk under no heading at all is
    its own parent: there is no enclosing section to widen into, and text[start:end] already satisfies the
    parent locator contract trivially.

    A MARKDOWN TABLE paragraph (Step 2, 24INGEST-P3) is never emitted whole: _table_data_rows splits it
    into one chunk per data row, so a fact like `L5.6` sharing 1640 chars with five sibling rows is no
    longer diluted below BM25's notice. A held-back heading is dropped rather than merged into a table's
    first row — heading_stack already covers the table's findability, and a row's cited text must stay
    exactly that row. Every row of one table gets the SAME parent span (computed once, before the rows).

    APPARATUS TEXT (24INGEST-P4) is never emitted as a chunk at all: a paragraph under a references/
    footnotes/endnotes/bibliography/external-links heading at ANY depth in heading_stack (_in_apparatus_
    section), OR a paragraph that IS in its entirety a bare footnote citation record with no such
    heading (_is_apparatus_paragraph — docket #9's own document threads its footnotes inline, one per
    page break, never collected under a section) — either way, skipped exactly like a blank paragraph.
    It names its source, not the document's own content, and citing it hands the operator a footnote
    index instead of the fact the footnote supports. Checked before both the table branch and the
    ordinary-paragraph branch, so an apparatus SECTION containing a markdown table of citations (rare,
    but not impossible) is covered the same way prose apparatus is. A SUBSTANTIVE footnote (one that
    states a fact, not just a source) matches neither detector and is kept — 24INGEST-P4 closes an
    over-grounding surface without opening an over-refusal one (docs/01 §7)."""
    out: list[tuple[str, str, int, int, int, int]] = []
    cursor = 0
    heading_start: int | None = None  # start of the earliest held-back heading in the current chain
    heading_stack: dict[int, str] = {}  # depth -> that depth's current heading text
    heading_starts: dict[int, int] = {}  # depth -> that heading's own start offset, parallel to heading_stack
    section_ends = _section_ends(text)  # heading start offset -> its section's end offset (pre-pass)

    def parent_for(child_start: int, child_end: int) -> tuple[int, int]:
        if not heading_stack:
            return child_start, child_end
        depth = max(heading_stack)
        hs = heading_starts[depth]
        he = section_ends.get(hs, len(text))
        return _bound_parent(child_start, child_end, hs, he)

    for part in re.split(r"\n\s*\n", text):
        stripped = part.strip()
        if not stripped:
            continue
        start = text.index(stripped, cursor)  # verbatim substring at/after cursor — its real position
        end = start + len(stripped)
        cursor = end
        if _HEADING_RE.match(stripped) and len(stripped) <= _HEADING_MAX_CHARS:
            depth = _heading_depth(stripped)
            for deeper in [d for d in heading_stack if d > depth]:
                del heading_stack[deeper]
                del heading_starts[deeper]
            heading_stack[depth] = stripped
            heading_starts[depth] = start
            if heading_start is None:
                heading_start = start
            continue
        heading_path = "\n".join(heading_stack[d] for d in sorted(heading_stack))
        if _in_apparatus_section(heading_stack) or _is_apparatus_paragraph(stripped):
            # 24INGEST-P4: apparatus text — either this paragraph sits under a references/footnotes/
            # endnotes/bibliography heading, or it IS (in its entirety) a bare footnote citation record
            # with no enclosing heading at all (docket #9's own document). Never a citable chunk either
            # way. A held-back heading cannot attach to apparatus content; dropped the same way the
            # table branch below already drops it before calling into apparatus-free code.
            heading_start = None
            continue
        if _TABLE_ROW_RE.match(stripped):
            # A table's rows get findability through retrieval_text's heading_path (Step 2), not by
            # merging a held-back heading into a row's own cited text — that text must stay exactly the
            # row, nothing else (24INGEST-P1). heading_stack already has it; drop the merge span.
            heading_start = None
            table_parent = parent_for(start, start + len(stripped))
            out.extend(_table_data_rows(text, start, stripped, heading_path, table_parent))
            continue
        if heading_start is not None:
            start = heading_start
            heading_start = None
        chunk_text = text[start:end]
        parent_start, parent_end = parent_for(start, end)
        # A paragraph over the embed model's context aborts the ENTIRE corpus, fail-closed (24INGEST-P1),
        # so an oversized one is re-cut rather than emitted. Both branches keep the locator contract.
        if len(chunk_text) <= _CHUNK_CHAR_LIMIT:
            retrieval_text = (heading_path + "\n" + chunk_text) if heading_path else chunk_text
            out.append((chunk_text, retrieval_text, start, end, parent_start, parent_end))
        else:
            out.extend(_split_oversized(chunk_text, start, heading_path, (parent_start, parent_end)))
    if heading_start is not None:
        trailing = text[heading_start:cursor]
        p_start, p_end = parent_for(heading_start, cursor)
        out.append((trailing, trailing, heading_start, cursor, p_start, p_end))
    return out


def ingest_dir(corpus_dir: str, store_path: str) -> tuple[int, list[str], int]:
    """Ingest every document under corpus_dir into store_path. Returns (chunks written, skipped basenames,
    distinct parent sections written — parent-child chunking arc, Step 2).

    Dotfiles (basename starting with '.') are skipped before the extension check — macOS writes
    `.DS_Store` into any folder opened in Finder, and copying a corpus in creates one; AppleDouble `._*`
    forks, `.localized` and editor droppings are the same shape (24INGEST-P4). This is NOT an extension
    allowlist: a real document with an unrecognised extension (`.docx`) still refuses below. Skipping is
    never silent (docs/03) — the caller names the skipped files on its summary line. If skipping leaves
    no documents at all, the empty-corpus refusal just below still fires — an operator who pointed at a
    folder holding only a `.DS_Store` is told the corpus is empty, not told it succeeded."""
    if not os.path.isdir(corpus_dir):
        raise IngestError(f"corpus dir does not exist: {corpus_dir}")

    skipped: list[str] = []
    docs: list[str] = []
    for n in sorted(os.listdir(corpus_dir)):
        full = os.path.join(corpus_dir, n)
        if os.path.isdir(full):
            # 24INGEST-P7: a tree walk is a separate, larger unit (its own doc_id/locator scheme) — this
            # function enumerates one level only (docs/02 L2.4's flat-corpus contract). A subdirectory
            # holding real content would otherwise vanish with no record (docs/04 #14, measured
            # 2026-09-10: a 69-document corpus organised in subfolders silently ingested as 2 top-level
            # PDFs). Refuse, naming the offending subdirectory, unless it holds nothing but noise — the
            # same dotfile shape 24INGEST-P4 already treats as inert one level up.
            nested = [e for e in sorted(os.listdir(full)) if not e.startswith(".")]
            if nested:
                raise IngestError(
                    f"corpus dir '{corpus_dir}' contains subdirectory '{n}' with {len(nested)} "
                    f"entr{'y' if len(nested) == 1 else 'ies'} (e.g. '{nested[0]}') — ingest_dir does not "
                    f"walk subdirectories and refuses rather than silently dropping them. Flatten the "
                    f"corpus (move its contents to the top level) and re-provision."
                )
            continue
        if not os.path.isfile(full):
            continue
        if n.startswith("."):
            skipped.append(n)
            continue
        docs.append(full)
    if not docs:
        raise IngestError(f"corpus dir is empty: {corpus_dir} — nothing to provision")

    # Ingest identity (docs/02 L2.4 field 3): ONE provisioning run admits this whole corpus under one
    # identity. The id is per-RUN, not per-content — a fresh run gets a fresh id (uuid4), so two runs over
    # the same corpus carry DIFFERENT ids (gate g24g's anti-vacuous half); the timestamp is this run's UTC
    # admission wall-clock, RFC3339. Both are stamped on every chunk this run writes.
    ingest_id = uuid.uuid4().hex
    ingest_time = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")

    rows: list[corpus.ChunkRow] = []
    by_hash: dict[str, int] = {}  # content hash → index of the surviving chunk in rows (dedup accumulation)
    parents: dict[str, corpus.ParentRow] = {}  # parent-text hash → the ParentRow (Step 2: dedup in Python
    # too, not only via corpus.write()'s INSERT OR IGNORE — this is what lets ingest_dir report the dedup
    # ratio (parent-child chunking arc, Step 2 measurement) without a second pass over the written store.

    for doc_index, path in enumerate(docs, start=1):
        doc_basename = os.path.basename(path)
        _report_progress(phase="start", index=doc_index, total=len(docs), file=doc_basename)
        doc_t0 = time.monotonic()
        ext = os.path.splitext(path)[1].lower()
        if ext in _PDF_EXTS:
            text = _read_pdf(path)        # Docling extraction — see _read_pdf above
        elif ext in _TEXT_EXTS:
            with open(path, "r", encoding="utf-8") as fh:
                text = fh.read()
        else:
            raise IngestError(
                f"{path}: {ext or 'no extension'} is not supported. Accepted: "
                f"{', '.join(sorted(_TEXT_EXTS | _PDF_EXTS))}. "
                f"Scan/audio are the LIVE Docling/OCR/Whisper lanes. Refusing (fail-closed)."
            )

        provenance = _provenance(path, text)          # mandatory — raises if underivable
        tag = screen.screen(text)                       # PER DOCUMENT: tag travels to every chunk of this doc
        doc_id = os.path.basename(path)

        for chunk_text, retrieval_text, loc_start, loc_end, parent_start, parent_end in _chunk_full(text):
            h = hashlib.sha256(chunk_text.encode("utf-8")).hexdigest()
            if h in by_hash:
                # Dedup: identical CONTENT collapses to one chunk (invariant (c)) — but this document is a
                # distinct SOURCE and must stay recoverable (24L24-F1). Accumulate its provenance onto the
                # surviving chunk instead of discarding it; chunk↔provenance is many-to-many. The surviving
                # chunk keeps its own (first-seen) locator — the span points into the canonical source it
                # was chunked from; a later identical source contributes provenance, not a competing span.
                # Its PARENT stays first-seen too, for the same reason (Step 2): registering this source's
                # own parent here would write a corpus_parent row no corpus_chunk.parent_id ever points at.
                i = by_hash[h]
                merged = _merge_provenance(rows[i].provenance, provenance)
                # The locator must FOLLOW provenance to the new source (24L24-F3C): this source carries the
                # same content at loc_start:loc_end in ITS OWN document, a distinct citable span.
                merged_sources = _merge_sources(rows[i].sources, doc_id, loc_start, loc_end, 0)
                if merged != rows[i].provenance or merged_sources != rows[i].sources:
                    rows[i] = replace(rows[i], provenance=merged, sources=merged_sources)
                continue
            # The enclosing section's own text (parent-child chunking arc, Step 2) — sliced from THIS
            # document's full text, the same `text` _chunk_full computed parent_start/parent_end against,
            # so this slice and the one _chunk_full's own locator-contract tests check are the same
            # operation. parent_id is the sha256 of that text: identical sections (every row of one table,
            # or a genuine cross-document duplicate) collapse to one corpus_parent row (write()'s OR
            # IGNORE), so `parents` here is keyed the same way to report the dedup ratio without a second
            # pass over the store.
            parent_text = text[parent_start:parent_end]
            if text[parent_start:parent_end] != parent_text:
                # Unreachable by construction (the line above IS this slice) — pinned anyway as the
                # write-time contract 24SPILL-P36's shape demands: corpus_parent.text must equal
                # source[start:end] exactly, checked, not merely arranged to be true today.
                raise IngestError(f"{path}: parent span [{parent_start}:{parent_end}) does not recover "
                                   f"its own text — internal invariant violated, refusing to ingest")
            parent_id = hashlib.sha256(parent_text.encode("utf-8")).hexdigest()
            if parent_id not in parents:
                parents[parent_id] = corpus.ParentRow(
                    id=parent_id, text=parent_text, loc_start=parent_start, loc_end=parent_end)
            # A3 (24RETR-P3 review): embed retrieval_text, not chunk_text. retrieval_text carries the
            # heading-path/table-header enrichment (24INGEST-P3) that chunk_text deliberately does NOT —
            # right for the CITED span, wrong for the EMBEDDED one: a bare `| Go | **1.26.4** |` row embeds
            # as near-noise on its own, while retrieval_text's heading prefix gives the dense arm the same
            # findability the BM25/FTS arm already had. The cited text is unchanged; only what the vector
            # is computed FROM moves.
            vec = embed.embed(retrieval_text)           # raises EmbedError → run fails closed, nothing written
            by_hash[h] = len(rows)
            rows.append(corpus.ChunkRow(
                id=h,
                doc_id=doc_id,
                text=chunk_text,
                retrieval_text=retrieval_text,
                provenance=provenance,
                injection_tag=tag,
                dim=len(vec),
                embedding=embed.pack(vec),
                loc_start=loc_start,          # character-offset span into THIS source (docs/02 L2.4 field 2)
                loc_end=loc_end,
                loc_page=0,                    # text path: no pagination (LIVE OCR/Docling owns page anchors)
                parent_id=parent_id,          # the enclosing section (parent-child chunking arc, Step 2)
                ingest_id=ingest_id,           # this provisioning run's identity (field 3)
                ingest_time=ingest_time,
                # This chunk's first-seen source, with its own span (invariant (h); 24L24-F3C). Later
                # identical content from another document accumulates its own SourceRef here at dedup.
                sources=(corpus.SourceRef(doc_id, loc_start, loc_end, 0),),
            ))
        _report_progress(phase="done", index=doc_index, total=len(docs), file=doc_basename,
                          elapsed_s=round(time.monotonic() - doc_t0, 1))

    if not rows:
        raise IngestError(f"no chunks produced from {corpus_dir} — refusing to write an empty corpus")

    corpus.write(store_path, rows, list(parents.values()))  # atomic: committed only on full success
    return len(rows), skipped, len(parents)


def main(argv: list[str]) -> int:
    if len(argv) != 3:
        sys.stderr.write("usage: python3 -m ingestion.ingest <corpus_dir> <store_path>\n")
        return 2
    try:
        n, skipped, n_parents = ingest_dir(argv[1], argv[2])
    except (IngestError, embed.EmbedError) as e:
        # The pipeline's OWN refusals. Both are composed here, from this appliance's state, and both are
        # safe to render: IngestError names the operator's own document, and EmbedError has already
        # withheld whatever the embed host sent (ingestion/embed.py).
        sys.stderr.write(f"ingestion: FAILED (fail-closed, nothing written): {e}\n")
        return 1
    except Exception as e:
        # THE SAME CLAUSE, ONE LEVEL UP, AND IT IS THE ONE THAT ACTUALLY REACHED THE OPERATOR
        # (OPEN-FINDINGS 24SPILL-P13, arm B).
        #
        # The clause above is an ENUMERATED GRAMMAR, and everything outside it left this process as an
        # UNHANDLED exception: 38 lines of traceback carrying absolute interpreter paths, of which
        # cmd/scd/provision_ingest.go's lastLine() puts the LAST — `http.client.BadStatusLine: <the
        # mission chunk verbatim>` — into the operator's 422 body. docs/00 §5 is a hard rule with no
        # channel exemption: no terminal, ever, "not as a stack trace leaking through a failure path".
        #
        # embed.py's own except clause is now the safe side, so BadStatusLine specifically is caught there.
        # This clause exists because that fix is about one stage and this is about the property: any stage
        # of this pipeline — the reader, the screener, the sqlite writer — can raise something nobody
        # enumerated, and the channel that carries it is the same one. A REFUSAL PRESENT IS NOT A REFUSAL
        # REACHED, so the refusal must be reachable from every failure and not from a list.
        #
        # WHAT IS SAID. That the run failed closed and wrote nothing (true — corpus.write commits only on
        # full success), plus a keyed handle over the withheld detail so a developer can correlate this
        # line with the same failure elsewhere in the run. NOT the exception's text and NOT its type name:
        # both are chosen by whatever failed, and a class name off a traceback is what the row objected to.
        sys.stderr.write(
            f"ingestion: FAILED (fail-closed, nothing written): the provisioning pipeline stopped on a "
            f"failure it does not classify {withheld(e)}\n"
        )
        return 1
    ratio = f"{n / n_parents:.1f}:1" if n_parents else "n/a"
    summary = f"ingestion: wrote {n} chunk(s) to {argv[2]}, {n_parents} distinct parent section(s) (ratio {ratio})"
    if skipped:
        summary += f" (skipped {len(skipped)} non-document: {', '.join(skipped)})"
    sys.stderr.write(summary + "\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
