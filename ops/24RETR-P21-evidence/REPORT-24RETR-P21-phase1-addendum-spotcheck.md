# 24RETR-P21 Phase 1 — spot-check addendum (post operator direction: ratify reframe, test it)

Builder, 2026-09-19. Follows `REPORT-24RETR-P21-phase1.md` (off-ramp fired against the wall). The
operator directed testing Addendum 1's reframed criterion (labelling-precision, not zero-shot
wall-recall) before deciding between abandon/external-teacher/reframe. This addendum reports that
test plus a throughput estimate.

## 1. Data-provenance constraint and how the sample was built

No existing dataset in this repo is both (a) representative of typical Phase-2 labelling difficulty
and (b) clean of the reserved 686-gold/93-negative eval set (`eval/goldset/questions.json` — every
one of the corpus's 71 documents is touched by at least one eval question, so document-level
exclusion isn't available; chunk-level exclusion is). Built a fresh 50-pair (100-task) sample
instead, hygiene-clean by construction, not by my judgment call:

- **Chunk selection** (`build_spotcheck_sample.py`): excludes every `chunk_id` already used in the
  P20 wall/control set (282 ids) and any chunk whose text overlaps verbatim with an eval
  `answering_passage` (686 strings checked). 42,806 of 43,772 corpus chunks remained eligible.
- **Positives**: a small set of mechanical clause-reorder templates (e.g. `"In <YEAR>, X."` →
  `"X, in <YEAR>."`) applied to real sentences from those chunks — pure word-for-word reordering,
  so truth is guaranteed by the transform, not by a subjective paraphrase-quality judgment call.
  This is real signal (not verbatim-identical to the source, unlike the wall's own text) but is a
  conservative floor on real paraphrase difficulty — a real drafted claim can reword more than a
  clause reorder.
- **Negatives**: the existing trusted `perturb()` (same wrong-value mutation as the 120 wall
  controls — "NO by construction") applied to the reordered positive claim.
- **Defect found and fixed before trusting the sample**: the sentence splitter initially broke
  sentences on title abbreviations ("Rt Hon.") mid-name, producing 2/50 (4%) truncated-fragment
  claims (`isc_annual-report_2017-2018.pdf`, `isc_annual-report_2018-2019.pdf` — both happened to
  still get correct ensemble verdicts, but the construction was unsound). Fixed by merging split
  pieces back across a fixed abbreviation list; rebuilt the sample; 0 remaining artifacts of that
  specific shape. Flagging this rather than treating "it happened to still be right" as clearance —
  it's exactly the caught-late-but-caught pattern the project's own `HUMAN-VERIFICATION-SAMPLE`
  precedent (2026-09-01, 2/15 invalid negative controls found on independent review) warns about.
- **This is NOT yet the human-verification step.** Everything above is deterministic/mechanical
  construction — I built and graded it in the same pass, which is exactly the self-verification
  the project's gold-set-hygiene ruling exists to prevent. `HUMAN-VERIFICATION-SAMPLE-spotcheck.md`
  (10-item deterministic-stride sample, same checklist format as the 2026-09-01 precedent) is
  prepared for actual human review — confirming the mechanical construction is sound, not
  re-judging whether the ensemble's YES/NO calls are correct (that part is measured below and
  isn't a judgment call once construction is confirmed sound).

## 2. Results — fresh, non-adversarial claims (contrast with the wall)

| model | positive recall (n=50) | wrong-value false-accept (n=50) |
|---|---|---|
| gpt-oss:20b | 98.0% (49/50) | 0.0% (0/50) |
| olmo3-think:32b | 90.0% (45/50) | 0.0% (0/50) |

**AND-ensemble (agreement-filtered — accept only where both models say YES, reject only where both
say NO, drop disagreements as unlabelled rather than mislabelled, per Addendum 1 Finding 1):**

| class | both-correct | dropped (disagreement) |
|---|---|---|
| positive | 44/50 (88.0%) | 6/50 (12.0%) |
| negative | 50/50 (100.0%) | 0/50 (0.0%) |

- Raw combined accuracy, counting every disagreement as a miss: **94/100 = 94.0%**.
- **Precision-where-labeled** (the metric that matches how Finding 1's agreement filter is actually
  meant to be used — a dropped pair costs coverage, not a wrong label): **94/94 = 100.0%.**

This is a sharply different result from Phase 1's wall measurement (gpt-oss 42.2%/olmo-think 37.5%
recovery on the wall, vs. 98.0%/90.0% here). That's not a contradiction — the wall is specifically
the residual of pairs the incumbent NLI *already failed on at scale*, i.e. the hardest cases by
construction; it was never meant to estimate accuracy on typical claims. **The off-ramp in
`REPORT-24RETR-P21-phase1.md` still stands as measured** (no compliant zero-shot judge is a good
*wall*-recovery judge). What this addendum answers is the separate, Addendum-1-reframed question:
is the ensemble a good *labeller* for realistic Phase 2 training supply? On this evidence: yes, with
high confidence on the negative axis (0% false-accept across 170 combined constructed negatives —
120 wall controls + 50 fresh) and a real but bounded coverage cost on the positive axis (12% of
otherwise-true claims get dropped as unlabelled, not mislabelled).

**Caveat on generalisation**: n=50 fresh pairs, one mechanical reorder shape, 17 documents. This is
evidence the ensemble clears a materially higher bar than the wall showed — it is not yet powered
for a tight confidence interval, and it under-tests real paraphrase difficulty (a drafted claim can
restate more aggressively than a clause reorder). Treat as directional, not a substitute for
Phase 2's own held-out validation.

## 3. Throughput — the reframe's third leg, and it's the hard one

Real per-call timings measured today: gpt-oss:20b 9.9s/call, olmo3-think:32b 47.0s/call.

| strategy | 30k pairs | 80k pairs |
|---|---|---|
| Full AND-gate, concurrent | 16.3 days | 43.5 days |
| Cascade (gpt-oss always; olmo3-think confirms only gpt-oss-YES) | ~16.3 days* | ~21.7 days* |

\* Cascade math uses gpt-oss's YES-rate on positives (98%, this sample) and on negatives (1.7%, the
larger 120-pair wall-control measurement, the more conservative of the two). The cascade barely
helps at 30k because positives dominate the pool and gpt-oss says YES on almost all of them
(good for accuracy, bad for cascade savings — the expensive confirmation still runs on nearly every
positive). It roughly halves the 80k case because negatives become almost free (only ~1.7% need the
slow confirmation). **Neither strategy gets Phase 2 labelling under Addendum 1's "inside a week"
ballpark on this single machine's compute.** Options if that bar is meant literally: reduce the
target volume, add concurrent compute (a second machine, or cloud instances, for either model),
accept a multi-week labelling calendar, or find a faster conservative voter than olmo3-think:32b
(untested — it's currently the only olmo-family model on this box in the "conservative" tier).

## 4. Recommendation

The safety axis of the reframed criterion looks strong (0% false-accept, 100% precision-where-
labeled) and the coverage cost is bounded and known (12% of true positives dropped, not
mislabeled) — consistent with Addendum 1 Finding 1's original "coverage is nearly free, label more"
argument. **The open items before Phase 2 can responsibly start:**

1. Human review of `HUMAN-VERIFICATION-SAMPLE-spotcheck.md` (10 items) — confirm the mechanical
   construction is sound (this is the actual "human-spot-checked" step; everything in §1–2 above is
   independent-model/mechanical verification, not human verification, per this project's own
   naming discipline).
2. A throughput decision per §3 — the numbers here are real constraints, not a formality; ratifying
   the reframe doesn't by itself solve the timeline.
3. If both clear: Phase 2 data-supply engineering (drafting the actual 30–80k training pairs) is
   new work, not yet started, and should get its own scoped kick-off rather than continuing to
   grow inside this Phase 1 report.

No git commit made. No Phase 2 work started.
