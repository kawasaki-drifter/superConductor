# Retrieval baseline — 2026-08-28

**The number every subsequent retrieval change is measured against.**

Run: P1 harness, 330 questions, real 71-document corpus, end-to-end through the served `/v1/ask`
path. Raw per-question detail in `2026-08-28-baseline-results.json`; run log in
`2026-08-28-baseline.log`.

## Headline

**False-refusal rate: 86.4%** — on a corpus that answers the questions.

| category | rate |
|---|---|
| table | 93.1% |
| operator-phrased | 90.7% |
| prose | 80.7% |

## Where the failures are

Of 285 false-refused questions:

| class | n | share | meaning |
|---|---|---|---|
| `ungrounded` | 248 | **87%** | evidence never reached the generator, or was retrieved and never cited |
| `measured`, gold fact missing | 37 | 13% | something was cited — not the right thing |

**The dominant failure is retrieval and attribution miss, not the veto suppressing a correct
answer.** That is `24RETR-P3`'s diagnosis confirmed with numbers rather than inferred from code:
production retrieval is single-arm BM25 cut at 5, with the dense arm embedded at ingest and never
read, and no reranker. `table` scoring worst is the expected consequence — a table row is the
weakest possible signal for a lexical retriever.

## The metric gap, measured

`LooksLikeRefusal` disagreed with `FalseRefused` on **285 of 330 questions**.

Every failure in this run was an `ungrounded` does-not-state answer or a wrong-fact `measured`. Not
one chatbot-decline phrase. **The old metric would have scored this run as essentially perfect.**

That is not an imprecise metric — it is one structurally incapable of detecting this system's only
failure mode, because it matches decline phrasing and explicitly excludes does-not-state outcomes.
Every refusal measurement previously taken through it was measuring something else.

## What this settles

The veto false-positive class — the entire subject of the 2026-08-25 and 2026-08-27 sessions
(`24GROUND-P30`, `P33`, `P34`, `P35`, the attribution-turn deletion, the AND-gate hardening) — is
**13% of the problem**. Those findings are real and the fixes were correct. They were also the
minority failure mode the whole time, worked on while 87% of the loss sat upstream in a retrieval
stage that was never fully wired.

Do not read this as the downstream work being wasted; read it as the reason the harness exists.
Judgement about where the problem lies was wrong for three sessions running, and nothing in the
system could contradict it until this run.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.
