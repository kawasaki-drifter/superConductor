# REVIEWER ADDENDUM (mid-Phase-1) — agreement-ensemble analysis of the two baseline teachers

Joined the two completed baseline runs (`judge-results.jsonl` × `judge-results-olmo3-think-32b.jsonl`,
472/472 pairs). Builder's baseline table re-derived byte-identical. The join adds:

| cohort | n | both-YES | both-NO | disagree |
|---|---|---|---|---|
| wall-non-entailment | 192 | 70 (36.5%) | 54 | 68 (35.4%) |
| wall-numeric-guard | 153 | 10 (6.5%) | 96 | 47 (30.7%) |
| sanity-positive | 7 | 6 (85.7%) | 0 | 1 |
| **control-wrong-value** | **120** | **0 (0.0%)** | 95 | 25 (20.8%) |

**Finding 1 — the agreement filter is already a clean labeller.** Label only where both teachers agree,
drop disagreements: false-accept on constructed wrong-value negatives is 0/120 (every one of qwen's 24
false-accepts is vetoed by olmo), known-true loss is a dropped disagreement, not a wrong label. The
~30–35% disagreement drop is a COVERAGE cost, which is nearly free at labelling time — unlabelled pairs
are unlimited; label more.

**Finding 2 — the off-ramp criterion measures the wrong thing for Phase 2.** "≥85% cliff recovery" was
framed for a single zero-shot teacher's verdicts. For distillation, the wall cohort is the EVAL, not the
training supply — positives come from the whole corpus, and what binds is LABEL PRECISION on both
classes plus labelling throughput. Proposed reframe (operator's word required — it amends the
adjudicated criteria): proceed if the chosen teacher CONFIGURATION (single model or ensemble) shows
≤2% false-accept on constructed negatives, ≥95% accuracy on a human-spot-checked 100-pair sample, and
can label the Phase 2 set inside a week of wall-clock.

**Finding 3 — throughput is the real constraint on the ensemble.** olmo3-think:32b runs ~45s/call;
second-voting 30–80k pairs is 15–40 days — not viable as-is. Options, in order of cheapness to test:
(a) the in-flight few-shot qwen k=3 run may pass alone; (b) cascade — qwen labels everything, olmo
confirms only qwen-YES pairs (halves olmo volume, keeps the 0% false-accept property for positives;
qwen-NO becomes the negative label, accepting some lost positives); (c) probe gpt-oss:20b or
olmo3-instruct:7b as a FAST second voter on the same 472 tasks (~30–60 min each with the existing
judge_probe2.py) before committing to any of it.

— reviewer (chat lane), 2026-09-18; derivation one-liner in the session record, inputs are the two
JSONLs above, join key (question_id, chunk_id, kind, claim).
