# 24THREAD-P1 — dev read of the builder's fix, 2026-10-13 09:50–09:57

Session hand, DEVELOPMENT instance only (`/private/tmp/sc-dev/repo`), never the installed appliance. Read
before the reviewer's mutant pass, on main `11dba72cc` (the fix is `40b509465`, `threadChunks` re-fetches by
id). This is a live read, not a gate: `gates/L3.7` T9 is the gate.

## Corpus and why it qualifies

Dev store: 1,243 chunks. The unfiltered snapshot is the first 1,000 by `ORDER BY c.id`; the 1,000th id
begins `cd74a8`. Both test passages sort after it: `db03ed85…` and `d05a7664…`. So each first-turn citation
is one the old code could not carry forward.

## Pair 1 — before and after

Q1 "How many Challenger 2 main battle tanks does the British Army have?" · Q2 "Which regiments does it equip?"

| build | turn 1 | turn 2 |
|---|---|---|
| `f36a4f745` (what is installed) | measured, cites `db03ed85` | REFUSED — "The system drafted no claim for this question." |
| `11dba72cc` (fix) | measured, cites `db03ed85` | measured — three Regular and one reserve Armoured Regiment (Royal Wessex Yeomanry) |

Trace on the fix, turn 2: `admitted=9` — eight retrieved for the bare follow-up plus `db03ed85`.

## Pair 2 — the passage is carried, grounding then refuses

Q1 "According to the NCSC guidance, why is collecting logs essential?" · Q2 "What does that let you do after a
security incident?"

On the fix, turn 2: `admitted=9`; the eight passages retrieved for the bare follow-up are all unrelated
(every one zeroed by the entity guard) and the ninth is `d05a7664`, the first turn's citation. The model
drafted two claims that can only have come from that passage ("…retrospectively look at what has
happened…", "…understand the impact of the incident…"), and BOTH were refused: `zero_reason=non-entailment`,
probabilities 0.0002 and 0.0040, against a passage that reads "good logging practices will allow you to
retrospectively look at what has happened and understand the impact of the incident". Thread memory did its
job; the refusal is the grounding over-refusal already filed (`24GROUND-P53` family), seen here on a
follow-up. Turn 1 of the same pair: 2 claims measured, 7 refused.

## A second thing this read showed (filed as `24CITE-P3`)

Pair 1, turn 2, on the fix: both measured claims cite `91a56a1a`, whose own text is
`| | | | | Regiment use an |` (27 characters). The passage that states the fact is `db03ed85`. They are
children of one parent (`449aec17`, the Combat vehicles table), attribution scores the parent, so they tie
exactly (0.9953 / 0.9953 and 0.6846 / 0.6846), and `scoreCandidates` keeps the first to strictly exceed —
the retrieved sibling, because thread passages are appended last. The claim is true and backed; the citation
points at a fragment that does not state it.

## Files

`thread-old-f36a4f745.txt`, `thread-new-pair1.txt`, `thread-new-pair2.txt` (transcripts, `devthread2.py.txt`);
`trace-pair1-new.txt`, `trace-pair2-new.txt` (attribution traces from the dev `scd.log`, ids shortened).

## Limits

One run per pair per build; the generator is not deterministic. The "before" for pair 2 was not run. The dev
corpus is 1,243 chunks, not the operator's 44,954 — it satisfies the condition (cited ids beyond the first
1,000) but is not his scale.
