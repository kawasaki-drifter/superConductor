# Attribution adjudication set — `24RETR-P4`

**Location confirmed (Dave's DIRECTIVE, 2026-08-31).** `eval/goldset/verifier/` is a sibling
harness, not this one's container: its schema (one `claim` + one `passage` + a binary
`expected_verdict`) is for the MiniCheck-class verifier-model swap. This directory adjudicates a
different question — **given a query and SEVERAL admitted candidates, does attribution prefer the
right/most-complete one, not merely a sufficient one.** See `eval/goldset/verifier/README.md` for
that harness and how the two relate; both feed the same next-arc gate (below).

## What this adjudicates

`OPEN-FINDINGS.md`'s `24RETR-P4`: `attributeByArgmax` (`cmd/scd/attribute.go`) scores every admitted
chunk independently and picks whichever clears the calibrated threshold — it has no notion of "is
this the BEST admitted candidate" when more than one is sufficient, or "is this candidate actually
about the right subject" when more than one shares the same surface shape. Two distinct mechanisms,
both measured this arc:

- **`isa1994-4` — cross-document near-duplicate.** Two REAL, DIFFERENT facts (different acts,
  different commissioner roles) share near-identical phrasing. The failure is picking the WRONG
  REFERENT, not an incomplete one — both candidates are individually complete and short.
- **`isc-china-1` — within-document restatement.** ONE fact, stated with different completeness in
  different passages of the SAME document. The failure is picking a PARTIAL restatement when a
  COMPLETE one is also admitted.

## Schema

`cases.json` is a JSON array. Each record: `id`, `mechanism` (`cross-document-near-duplicate` |
`within-document-restatement`), `query`, `gold_fact`, `candidates` (array of `{label, document,
text, responsive_to_query, note}` — `responsive_to_query` is `true`/`false`/`"partial"`),
`expected_behavior` (prose statement of what a correct attribution mechanism must and must not do),
`measured_outcome` (what the shipped system actually did, and what — if anything — has already
mitigated it), `source`.

Candidate `text` fields are extracted directly from the real source PDFs (`pdftotext`) or confirmed
live via chunk-identity lookup (`isc-china-1`'s cited chunk) — not guaranteed byte-identical to the
ingested `retrieval_text`, which this arc's instrumentation doesn't capture per-candidate.

## Why only two cases

Both are the ONLY two mechanism-confirmed instances of "corpus states a fact-shape more than once"
measured so far (the 26AUG-RET W3 sample regression and its full-330 follow-up). This is
intentionally a small, high-confidence seed, not a representative sample. No runner exists yet; add
one when there's an attribution mechanism change to adjudicate against.

## Next arc, and how this set gates it

Per the standing DIRECTIVE ("W3 arc remains closed. Next arc unchanged: `24RETR-P4` + MiniCheck
swap, gated on gold-set and verifier-set expansion. Nothing else starts before that gate is
addressed."): this set (2 cases) and `eval/goldset/verifier/` (3 cases) both need expanding before
either can carry a real fix or model-swap decision — five seed cases total across the two harnesses
is not yet enough. Both harnesses stay open and unstarted until that expansion happens; see
`eval/goldset/verifier/README.md`'s own "Next arc" section for the same gate stated from the
verifier side.
