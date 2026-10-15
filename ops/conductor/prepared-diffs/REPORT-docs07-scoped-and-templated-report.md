> **APPLIED 2026-10-15 12:2x BST — operator word in chat 12:17 ("Sort … for me please"); landed by the operator's session hand** (docs/00 §6 row; docs/07 rev 5).

# Prepared docs/07 §3 amendment — scoped and templated reports (24REPORT-P1/P2/P3)

Operator's to apply, same channel as rev 3/rev 4. Written by the operator's session hand from his chat words of
2026-10-15 11:51. Design: `ops/24REPORT-design/DESIGN.md`. All fields ADDITIVE and optional; absent = today's
behaviour, byte-identical.

Under **`POST /v1/ask`** and **`POST /v1/report`** requests, add:
```
- `documents` — optional, `[]string` of library `doc_id`s (as `GET /v1/library` serves them). When present, the
  retrieval funnel's candidate set is restricted to passages of those documents BEFORE fusion (24REPORT-P1). An
  unknown id is a 4xx naming it; the scope is never silently widened. Absent or empty = the whole corpus.
```
Under **`POST /v1/report`** request, add:
```
- `template` — optional, `{ "name": string, "text": string }`: an attached document's extracted text, supplied by
  the app (the daemon opens no files). docs/00 §6 2026-10-15: a template SHAPES and never SOURCES — it yields an
  ordered outline (headings + what belongs under each) and nothing else from it reaches a section's generation;
  its text is never a retrieval candidate, never citable, never in the known set; instruction-shaped content in
  it has no effect (24REPORT-P2).
```
Under the **`Report` envelope**, add:
```
- `sections[]` — when a template or default outline was used (24REPORT-P3): `{ "heading": string, "lines": [...] }`
  with the same per-line rule as `lines[]` (cited or the literal `UNKNOWN`); a section whose retrieval admitted
  nothing carries exactly one `UNKNOWN` line. Each citation additionally carries `doc_id`.
- `template` — `{ "name": string, "sha256": string }` when one was applied; absent otherwise. The text is never
  re-served.
```
Change-log row: *(rev 5 — <date>, operator word in chat)* as above.
