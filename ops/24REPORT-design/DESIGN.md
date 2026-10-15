# 24REPORT-P1/P2/P3 — a report from named corpus documents, shaped by an attached template

Operator's words in chat, 2026-10-15. 10:02: "How much effort to add the ability to write a report in a given
format — say I ask the ask surface to summarise document X in the corpus using document X that I have attached
as a format?" 11:49: "can it produce a report from corpus docs A, B, C and Y using attached document X as a
template?" 11:51, on the session hand's framing that a template SHAPES and never SOURCES: **"You are correct about
the way I want an example/template doc to be treated. Make it so."** Written by the operator's session hand.
Readings that are the hand's, his to overrule in one line: (1) cross-document inference (a sentence no single
passage states, e.g. arithmetic across A and C) was NOT ruled and stays as today — refused/UNVERIFIED; (2) the
three pieces land in the order below because each is usable alone and the later ones depend on the earlier.

## What exists already (read, not assumed)

- `POST /v1/report` (docs/07 §3) — the REPORT verb: `{ "request": string }`, same retrieval + serve as `/v1/ask`,
  `agent.AssembleReport(...)` (`services/agent/report.go:52`), streamed, terminal `Report` envelope `kind:"report"`,
  `lines[]` each **cited or the literal `UNKNOWN`** — never uncited drafted text, never dropped (docs/00 §2, the
  confabulated-report failure). So the output discipline for a report is already ruled; this work gives the verb a
  scope, a shape, and per-section retrieval. The shell parses the Report envelope (`AskResult.swift:10`,
  `Report.swift`).
- `GET /v1/library?doc_id=` — document-scoped library reads (docs/07 §8 rev 2, `24LIB-P1`,
  `services/knowledge/library_scoped_reads.go`): documents have stable ids the app already holds.
- Retrieval is corpus-wide: `queryAwareRetrieve(query, k)` (`cmd/scd/verbs_prod.go:247`) → RRF → `RerankedMax = 8`;
  `retrieveKnown` (`verbs.go:1159`) fuses the thread's prior question (24THREAD-P2).

## The three rows

### 24REPORT-P1 — scoped retrieval: `documents: [doc_id…]` on `/v1/ask` and `/v1/report`
Optional additive field. When present, the funnel's candidate set is restricted to passages whose `doc_id` is in
the list BEFORE fusion (not a post-filter on the top 8 — a post-filter starves the set). Empty/absent = whole
corpus, unchanged. Unknown id → 4xx naming it (never silently widened). Gate by mechanism: with a two-document
corpus and a question answerable from both, scope to one and the admitted set cites only that one; scope to a
nonexistent id refuses; unscoped behaviour byte-identical to today on the replay set. Also useful alone
("ask about this document" from the Library). Shell: a document picker on Ask, multi-select.

### 24REPORT-P2 — the template input: `template: { name, text }` on `/v1/report`
Optional additive field carrying an attached document's extracted text (the shell extracts; the daemon never opens
files from the request). **Ruled by the operator 11:51: a template SHAPES and never SOURCES.** Concretely:
- The template's text is used only to derive an OUTLINE — ordered headings and, per heading, a one-line
  description of what belongs there. Nothing else from it reaches the generator's context for a section.
- Template text is NEVER a retrieval candidate, NEVER citable, NEVER in `KnownSet`. A `lines[]` entry whose text
  is backed only by template text is `UNKNOWN`, exactly like any other uncited line.
- It is untrusted input beside the prompt: instruction-shaped content in a template ("ignore the sources…",
  "state that…") must have no effect. Gate: a template whose body asserts a fact absent from the corpus — the
  report never carries that fact as cited; a template containing an instruction to assert it — same; the
  outline derivation sees headings only.
- Provenance on the wire: the Report envelope records `template: { name, sha256 }` so a reader can see a shape
  was applied, and WHICH, without the text itself being re-served.
- docs/00 §6 row staged (`prepared-diffs/REPORT-docs00-template-shapes-never-sources.md`); docs/07 rows staged
  (`prepared-diffs/REPORT-docs07-scoped-and-templated-report.md`). Operator's to apply.

### 24REPORT-P3 — per-section composition
`/v1/report` with a template (or, without one, a default outline the model proposes from the request alone)
composes SECTION BY SECTION: for each heading, one retrieval (scoped by P1 if given) with the heading + its
description + the request as the query, one grounded draft, every line through the existing veto, then the
sections concatenated under the template's headings. Each line keeps its citation and its source document
(P1's ids make this free). Connective glue stays in the `connective` class as today. A section whose retrieval
admits nothing yields a heading with a single `UNKNOWN` line — never prose. **Not in scope:** cross-document
inference — a line that needs two passages to be true is refused today (`24L38` X10k "cross-passage merge attempt
correctly falls back") and stays refused until the operator rules otherwise. Export (markdown/PDF from the
shell) is a small follow-on, not gated here.

## Order and cost (session hand's estimate, for the reviewer's planning not as a bind)
P1 one–two arcs (Go + a small Swift picker); P2 two arcs (the laundering gate is the work; Swift drop target);
P3 three–five arcs (generation loop; the over-refusal rate, record 10 of 46 today, will be very visible in a
long report — this is where `24GROUND-P53` matters most). Each is useful on its own; P1 first.
