# Attribution adjudication set — `24RETR-P4`

**Location choice flagged, not assumed.** Dave's 2026-08-31 DIRECTIVE asked to seed these two cases
"as the first records of the 24RETR-P4 adjudication set, alongside the" — the instruction was cut
off there. `eval/goldset/verifier/` already exists as an adjudication set, but its schema (one
`claim` + one `passage` + a binary `expected_verdict`) is for the MiniCheck-class verifier-model
swap, and doesn't fit what `24RETR-P4` needs to adjudicate: **given a query and SEVERAL admitted
candidates, does attribution prefer the right/most-complete one, not merely a sufficient one.**
This directory is a judgment call to give that a home of its own rather than force it into the
verifier's schema. If "alongside the" meant something else — the verifier set, the gold question
set itself, a different structure entirely — redirect and this moves.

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
intentionally a small, high-confidence seed, not a representative sample — per the prior DIRECTIVE,
this set "needs expanding beyond its [now five, across both this file and `verifier/`] seed cases
before it can carry" a real fix decision. No runner exists yet; add one when there's an attribution
mechanism change to adjudicate against.
