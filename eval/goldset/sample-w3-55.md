# Stratified sample — 55 questions (26AUG-RET sampled-read measurement)

Per Dave's 2026-08-30 DECISION ("26AUG-RET eval harness: sampled read before full run"): before
committing hours of wall clock to the full 330-question harness against the newly-wired two-arm
funnel (dense + BM25 → RRF → cross-encoder rerank), validate on a smaller, re-runnable sample.

`sample-w3-55.json` is that sample — the exact 55 `GoldQuestion` objects, verbatim from
`questions.json`, so `goldrun -questions eval/goldset/sample-w3-55.json` reproduces this pass
identically.

## Construction

- **Source:** `eval/goldset/questions.json`, 330 questions — `prose` 150, `operator-phrased` 151,
  `table` 29.
- **Target size:** 55 (middle of the directed 50-60 range).
- **Table oversampling rule (directed):** proportional allocation for `table` at 55/330 of 29 ≈
  4.8, below the directive's 8-question floor — bumped to **8**.
- **Second oversampled class — interpretation stated, not assumed:** the directive names "prior
  whack-a-mole failure classes" without a literal field in the gold set schema to key off. The
  closest evidence-backed proxy is **`operator-phrased`**: both the pre-funnel baseline (90.7%) and
  W2 (88.7%) scored it second-worst after `table`, and it is the category the 24RETR-P3 review's
  own diagnosis (single lexical-arm retrieval) predicts hardest — operator phrasing shares little
  vocabulary with corpus prose, the classic BM25-miss shape chased repeatedly this engagement.
  Its proportional share (55/330 of 151 ≈ 25) already clears the 8-question floor on its own, so
  the directive's "if proportional allocation gives them fewer than 8" clause does not trigger an
  oversample here — proportional allocation already satisfies it.
- **Remaining allocation:** the 47 questions left after the table floor split proportionally
  between `prose` (150) and `operator-phrased` (151): 23 and 24 respectively.
- **Selection within each category:** stride sampling over the category's questions sorted by ID
  (not random, and not a random seed dependent on wall-clock — deterministic and reproducible by
  inspection), spreading picks across the category rather than clustering on one source document.

## Composition

| category | in gold set | in sample | share of sample |
|---|---|---|---|
| table | 29 | 8 | 14.5% |
| operator-phrased | 151 | 24 | 43.6% |
| prose | 150 | 23 | 41.8% |
| **total** | 330 | 55 | — |

Document coverage within the sample: table 7 of 24 answering documents, prose 23 of 70,
operator-phrased 24 of 71.

## What this sample is for, and isn't

This is a validation read on the funnel's direction and wiring health, not a replacement for the
full 330-question harness — per the directive, a clean sample gates the full run rather than
standing in for it.
