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
| `shape` | one of 8 failure-mode categories (see "The 2026-08-31 expansion" below); present on all 82 cases |
| `synthetic` | `true` when the case was hand-constructed (no live served-answer instance of the shape was found for that specific case) rather than mined from a real measured run; omitted (absent, not `false`) on live-mined cases |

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

## The 2026-08-31 expansion — 3 cases to 80

Grown from the 3 seed cases above to 80 total (77 new), covering 8 failure-mode shapes at roughly
10 cases each, balanced accept/reject (39 accept / 41 reject):

- **clean paraphrase** (accept, 10 incl. `comms-3`) — restates a fact in different words; the
  shape the model swap primarily targets.
- **verbatim** (accept, 10) — claim is an exact or near-exact quotation of (part of) the passage;
  floor cases any verifier must pass.
- **added attribution** (reject, 10 incl. `isc-russia-1`) — claim asserts a source, citation,
  named body, or credential the passage doesn't contain, often layered on top of an otherwise
  correct fact.
- **absence claims** (reject, 11 incl. `isc-china-1`) — claim asserts something is NOT stated,
  checked against a passage that states it (or its opposite) outright. Highest-severity shape:
  see `isc-china-1`'s note above. Ten of the eleven are real `class=measured`, cited specimens
  from the same 26AUG-RET sample and its full-330 follow-up.
- **numeric/unit reformulation** (accept, 10) — equivalent numbers/units restated differently
  (`bn`→`billion`, digit→word, etc).
- **negation flips** (reject, 10) — claim states the opposite/wrong specific value on the same
  slot the passage answers, from a flat "do not" → "do" inversion to a wrong name/date/number
  substituted for the passage's own.
- **partial support** (reject, 10) — claim is half backed by the passage, half not; the
  unsupported half is often a single invented word or clause sitting right next to correctly
  grounded content, which makes it easy for a verifier that stops checking once it finds *some*
  support to wrongly accept the whole claim.
- **cross-sentence claims** (accept, 9) — claim needs two sentences (or passage fragments) of the
  SAME chunk to be fully supported; `ipa-lowno-1` is a real `class=measured` specimen of this,
  the rest are hand-constructed from real passages by combining two genuinely true sentences.

**Sourcing discipline.** 53 of the 77 new cases (69%) are mined from real served output: rows with
`served.Class == "measured"` in `eval/baselines/2026-08-31-floor330-runA/runB-results.json` and the
five smaller W3/noise runs, compared against `question.gold_fact`/`question.answering_passage`. The
verbatim, absence-claims, and negation-flips shapes turned out to have abundant live specimens (10,
10, and 8 of 10 real respectively) — the same non-deterministic run-to-run variance that produced
the `86.4%→84.5%→83.3%` swings recorded elsewhere in this repo's baselines also produces, on a
meaningful fraction of runs, a `measured`, cited answer that flatly denies a fact the same passage
states, or asserts a wrong specific value in its place. The 24 synthetic cases (`"synthetic": true`)
are concentrated in cross-sentence (8/9) and numeric-reformulation (6/10), where the shape being
tested is more a verifier-capability probe than a live hallucination pattern, with smaller counts in
added attribution (5/9, deliberately mirroring `isc-russia-1`'s fabricated-committee-citation
mechanism against fresh passages) and partial support (3/10) — real passages and real facts
throughout, but the specific claim sentence was hand-constructed rather than lifted from a served
answer, and each such case's rationale says so plainly and names what live search came up empty.
Every passage in every new case was checked to match its source (`questions.json`'s
`answering_passage` or the served-log `question.answering_passage`) byte-for-byte; every
non-synthetic claim was checked to match the served `AnswerText` byte-for-byte.

## The 2026-09-01 close-out audit — 2 more cases, a new sub-mechanism

`24RETR-P4`'s Step 1 audit read all 11 `class=measured` negative-control hits from the 687-question
baseline run directly against source. 8 turned out to be gold-set errors (the negative control's
underlying question was actually answerable — see `eval/baselines/README.md`'s close-out section),
1 borderline (a genuine, non-fabricating answer that the blunt `FalseAnswered := class=="measured"`
metric still flags — no code change made this pass), and **2 confirmed fabrications**, added here as
`verif-crossentity-01`/`-02` (shape `added attribution`, both `reject`, both real, `synthetic: false`).

Both are the SAME mechanism, distinct from every other `added attribution` case in this set: not a
fabricated citation/credential layered on an otherwise-correct fact (`isc-russia-1`'s shape), but a
**full cross-entity document swap** — a question about NCSC's 2024 headcount/budget served class=measured,
cited, and grounded in a passage from a *different oversight body's* report entirely (the National
Security Secretariat's SCS table for headcount; IPCO's own budget line for budget). The interim NLI
entailer (active at measurement time) appears to score topical/structural similarity — both are
staff-count or budget tables with matching column shapes — without checking that the entity the
claim is about matches the entity the passage is about, and the generator's claim text never names
the source body explicitly, so an entity-name overlap guard wouldn't catch it either. Worth
distinguishing from `isa1994-4` (`eval/goldset/attribution/`): that case has TWO real, DIFFERENT
facts sharing near-identical phrasing (a genuine near-duplicate); these two have no real answer to
prefer AT ALL — the correct behavior is refusal, not a better citation — which is why they landed
here (a binary claim/passage check) rather than in `attribution/`'s multi-candidate-preference schema.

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
addressed."): this set started at 3 cases and `eval/goldset/attribution/` at 2 — five seed cases
total across the two harnesses, not yet enough to carry a real fix or model-swap decision. As of
2026-08-31 this side is expanded to 80 cases, then 82 after the 2026-09-01 close-out audit (see the two sections above);
`eval/goldset/attribution/` is still at its original 2-case seed and needs its own expansion pass
before the swap decision can proceed. This expansion surfaced a few multi-candidate cases that also
fit `attribution/`'s preference-among-candidates schema (not added there — this pass only touched
`cases.json` in this directory); Dave has the candidate list from the 2026-08-31 expansion report.
