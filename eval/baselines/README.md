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

## Run 2 — 2026-08-28, W2 (A3 + A4 + A7)

`ab44684d0`. One re-provision bundling: embed `retrieval_text` rather than `chunk_text` (A3);
`porter unicode61` tokenizer in both schema copies (A4); deleted the corpus-wide
`re.sub(r"\[\d+\]", "", text)` citation strip in `_read_pdf` (A7).

| metric | baseline | W2 | delta |
|---|---|---|---|
| overall | 86.4% | **84.5%** | −1.9pp |
| table | 93.1% | **86.2%** | −6.9pp |
| operator-phrased | 90.7% | **88.7%** | −2.0pp |
| prose | 80.7% | 80.0% | −0.7pp |
| ungrounded / measured-wrong | 248/37 (87/13) | 248/31 (89/11) | stable |
| LooksLikeRefusal disagreement | 285/330 | 279/330 | consistent |

Every category improved or held; none regressed.

**Attribution of the gain, stated as inference not measurement.** The components landed in one
rebuild and cannot be cleanly separated. `table` improving most (−6.9pp) points at A3: a bare
`| Go | **1.26.4** |` row now embeds with its heading and header context instead of as near-noise.
A4's stemming would be expected to help all categories roughly evenly rather than concentrate on
tables, and A7 touches only documents carrying bracketed citations. Directionally consistent with
A3 being the largest contributor — not established by this run.

**The caveat that governs how to read this.** Production still has no dense arm (A1/A2 is step 3,
unbuilt). This entire improvement comes from the BM25/FTS arm getting a stemmer and better-formed
`retrieval_text`, plus A7 no longer corrupting bracketed content. **A3's real purpose — making the
dense arm able to find a table row — is not yet exercised at all.** The embedded text is now
correct; nothing reads it. Expect a second, larger movement on `table` when the dense arm is wired,
from the same change.

Raw: `2026-08-28-w2-results.json`, log `2026-08-28-w2.log`.

## How to use this file

Every retrieval-affecting change reports before/after against these numbers in the ledger. A change
that cannot show its effect here has not demonstrated anything, however sound its reasoning.
