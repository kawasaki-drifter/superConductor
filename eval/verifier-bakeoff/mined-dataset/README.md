# Mined dataset — the corrected 3b run, both arms, per-claim

`24RETR-P4` Phase 1's real production run, 2026-09-03, preserved as a labelled dataset — the
training/calibration corpus the "fine-tune/distill verifier challenger" follow-on (see
`BAKEOFF-RESULTS.md`'s closing section) names as its intended input. Not a synthetic bake-off
fixture: every row is a real served claim, a real cited chunk, and two real entailment scores against
that exact pair.

## File

`paired-run-2026-09-03.json` — a JSON array, one row per claim the real pipeline certified or attempted
to certify during the corrected full 687-question run (`eval/verifier-bakeoff/BAKEOFF-RESULTS.md`'s "3b,
executed and complete" section). **417 rows** — the subset of the 687 questions whose served answer
proposed a citable claim AND whose cited chunk's text was resolvable from the live store after the run
(some claims arrived at a genuine refusal with no citation at all, and are not rows here — this dataset
is about certification decisions, not every served answer).

## Schema, per row

| field | meaning |
|---|---|
| `question_id` | the gold question this claim was served for |
| `category` | `prose` / `operator-phrased` / `table` |
| `expects_refusal` | `true` for a negative control (no chunk should genuinely back any specific claim here) — the unambiguous ground-truth label for these rows is `reject`, always |
| `gold_fact` | the gold set's own expected answer text, where one exists (empty/absent for negative controls) |
| `claim` | the exact served claim text (verbatim, real generation) |
| `cited_chunk_id` | the chunk id AlignScore's stage-1 scoring (`attributeByArgmax`) selected as the argmax winner |
| `cited_chunk_text` | the exact chunk text (verbatim, from `corpus_chunk.text` — note this may be the CHILD chunk rather than the enclosing PARENT/section text `backingTextOf` actually scored against in a minority of cases; not separately verified per row) |
| `alignscore_score` | AlignScore-large's own raw score for this (chunk, claim) pair, as logged live by `attribute.go`'s `logVerifierTrace` during the real run — **arm 1** |
| `alignscore_class` | the resulting class label AlignScore's score produced (`measured` / `ungrounded` / `ungrounded-absence-capped`) |
| `incumbent_score` | the SAME (chunk, claim) pair, re-scored through the real incumbent entailer (`cross-encoder/nli-deberta-v3-small` via `cmd/scd-entail`, the exact production ONNX path) after the run, for a genuine both-arms comparison — **arm 2** |

## How `incumbent_score` was produced

Not measured live during the 3b run (the incumbent wasn't wired for this run — AlignScore was, per the
`SC_ENTAIL_CHALLENGER_BIN` override). Re-derived afterward: a throwaway Go program spawned the real
`entail.Client` against the real, pinned production artifacts (`/opt/homebrew/var/sc-entail/*`) and
called `Veto.ChunkEntailmentScore(ctx, cited_chunk_text, claim)` — the exact function
`attributeByArgmax` calls for the incumbent's own real production scoring — once per row, on the exact
same `(chunk_text, claim)` pair AlignScore was scored against. This is the real incumbent verdict for
the same real content, not an estimate.

## What this is for

A genuinely useful next-step artefact for a fine-tune/distill verifier challenger: real (chunk, claim,
label) triples from this product's actual served-answer distribution — including the messy cases
(redacted placeholders, denials, tautological non-answers) that Step 3's own working hypothesis names as
the reason a curated-bake-off-only accuracy characterization didn't predict real production behaviour.
Neither arm's score should be treated as ground truth on its own — `expects_refusal` rows have an
unambiguous `reject` label; `expects_refusal=false` rows need the consumer to check `claim` against
`gold_fact` (the same check `eval/goldrun.go`'s own `FalseRefusalRateGold` performs) to derive a
correctness label, not included pre-computed here to avoid duplicating that logic in a second place.
