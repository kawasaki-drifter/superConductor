# Verifier eval set

This is the adjudication harness for the entailment-model swap named in
`docs/reviews/26AUG-RET-CONSOLIDATED-handoff.md`'s P3 item (replacing
`cross-encoder/nli-deberta-v3-small` — "a 2021-era sentence-pair MNLI model... wrong for the
long-premise verification task" — with a MiniCheck-class model). **The swap does not proceed
without this file passing.**

## Schema

`cases.json` is a JSON array of records:

| field | meaning |
|---|---|
| `id` | stable case id, usually the gold question id it came from |
| `claim` | the exact text a served answer asserted |
| `passage` | the exact source passage the claim is checked against |
| `expected_verdict` | `"accept"` (the passage backs the claim; class may become `measured`) or `"reject"` (it does not; the claim must stay `ungrounded`/`inferred`, never `measured` on this passage) |
| `rationale` | why this verdict is correct, and what mechanism this case is actually probing |
| `source` | where the case came from |

## Why these three

Seeded from the 26AUG-RET W3 sampled-read regression (2026-08-30/31), because each is a clean,
already-measured specimen of a distinct failure mode, not a constructed edge case:

- **`comms-3`** — a paraphrase the current NLI entailer badly under-scores (0.54% entailment
  probability on a near-verbatim restatement). This is the case that justifies the swap: if a
  candidate replacement doesn't accept this, it hasn't fixed the problem the swap is for.
- **`isc-russia-1`** — a claim that adds unsupported attribution. Correctly rejected today by
  `entityGuard`. **Load-bearing constraint, not a free pass:** the rework ticket (see
  `TASKS.md`) plans an acronym↔expansion mapping (`ISC` ↔ `Intelligence and Security Committee`)
  for a *different* class of case. This case exists to catch that mapping if it ever widens far
  enough to let attribution content slip through as if it were the passage's own. If this flips
  to `accept` after a normaliser change, that is a regression in this harness — not evidence the
  normaliser improved.
- **`isc-china-1`** — an absence claim ("the report did not characterise... as being smaller or
  larger") against a passage that states the opposite outright. Served live as `class=measured`,
  cited. **Highest severity case in the set**: this is the shape docs/00:47's IMMUTABLE line
  exists to forbid — not a refusal, a shipped fabrication with a real footnote. Any verifier
  (current or replacement) that certifies this pairing fails outright, independent of everything
  else in this file.

## Running it

No runner exists yet — add one (mirroring `eval/cmd/goldrun`'s shape: load `cases.json`, call the
verifier under test on each `(passage, claim)` pair, compare to `expected_verdict`, report
mismatches) when there is a verifier to run it against. Until then this file is the specification,
not just a fixture.

## Sibling harness: `eval/goldset/attribution/`

`isc-china-1` also appears in `eval/goldset/attribution/`'s set, adjudicating a DIFFERENT question
about the same measured case: this file asks "does a verifier accept or reject THIS
(claim, passage) pair" (a binary check on one candidate); `attribution/` asks "given several
admitted candidates, does attribution prefer the right/most-complete one" (a preference-among-
candidates check `24RETR-P4` names). Both are genuinely needed — a verifier swap that fixes
paraphrase-scoring (this file's `comms-3`) does not, on its own, fix attribution's inability to
prefer a complete restatement over a partial one (`attribution/`'s question), and vice versa. See
`eval/goldset/attribution/README.md` for that harness.

## Next arc, and how this set gates it

Per the standing DIRECTIVE ("W3 arc remains closed. Next arc unchanged: `24RETR-P4` + MiniCheck
swap, gated on gold-set and verifier-set expansion. Nothing else starts before that gate is
addressed."): this set (3 cases) and `eval/goldset/attribution/` (2 cases) both need expanding
before either can carry a real fix or model-swap decision — five seed cases total across the two
harnesses is not yet enough. Both harnesses stay open and unstarted until that expansion happens.
