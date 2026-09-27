# 24RETR-P21 Phase 2 -- student vs incumbent bake-off, executed

2026-09-26. Training was operator-run outside the conductor sandbox (D-26); grading ran through the
Phase-E harness (`gates/phase-e-harness`, ACCEPTED) -- the same production `grounding.Veto.ChunkBacksClaim`
call path for both artifact sets, one code path for both models, frozen 134-case eval set untouched.

## Verdict: INCUMBENT STANDS

The student's false-refused rate improved but its false-accepted rate regressed sharply -- a real
generalization failure, not a wash. It does not ship. The current incumbent (`cross-encoder/nli-deberta-v3-small`)
stays in the trust-path slot.

## Head-to-head (`eval/phase2/compare`, both graded against the identical frozen `eval/goldset/verifier/cases.json`)

| | incumbent | student | delta |
|---|---:|---:|---:|
| cases | 134/134 | 134/134 | |
| overall accuracy | 77.6% | 71.6% | -6.0pp |
| false-refused (want lower) | 21/48 (43.8%) | 16/48 (33.3%) | **-10.4pp (better)** |
| false-accepted (must not rise) | 9/86 (10.5%) | 22/86 (25.6%) | **+15.1pp (worse)** |

SHIPS requires BOTH false-refused strictly lower AND false-accepted not higher. Only the first held.

## Disjointness (D-27, proven before training, not re-argued here)

The training corpus (`eval/phase2/phase2-corpus-pairs-sample4000-excl-eval.txt`, 5,364 rows, 2,548
distinct chunks) excludes all 59 chunk_ids backing any of the 134 frozen eval cases
(`eval/goldset/phase2_eval_exclude_chunk_ids.json`). Proven disjoint three independent ways: zero
intersection against the exclusion set at generation time; an independent re-derivation via the original
`24RETR-P25` audit's own passage/premise containment method (0/134 overlap); and the reviewer's
`gates/retrieval-corpus-disjointness` `G-RCD-a` re-verified green against the real committed file
(commit `409b41f2c`).

## Training config (`eval/phase2/train_student.py`, recorded per D-26 binding 2)

```
base_model: microsoft/deberta-v3-small
corpus: eval/phase2/phase2-corpus-pairs-sample4000-excl-eval.txt (5364 rows, 4825 train / 539 val,
        chunk-level split, seed 20260925)
seed: 20260925, epochs: 3, lr: 2e-5, batch_size: 16, max_length: 512
label mapping: True->entailment, False->contradiction, no neutral examples (documented judgement call,
        preserves api/grounding/support.go:832's LabelContradiction-consuming call site)
final train_loss: 0.246, eval_loss (per epoch): 0.176 / 0.217 / 0.190 -- clean, monotonic-ish descent,
        no divergence at any point
```

**Environment note, recorded so it isn't rediscovered the hard way:** the freshly-released
`transformers==5.17.0` produces a genuine, deterministic NaN divergence fine-tuning
`microsoft/deberta-v3-small` (reproduces independent of seed, device, batch size, and learning rate;
`bert-base-uncased` trains fine under the identical code/versions, isolating the bug to transformers
5.17.0's DebertaV2 modeling code). `train_student.py`'s header now pins `transformers==4.57.6`, which
resolves it completely -- this run used that pin.

## Export contract check

`eval/phase2/export_student_onnx.py` produced a 568.1 MB `nli.onnx` + tokenizer matching
`cmd/scd-entail/main.go`'s exact contract (`ids`/`mask` int64 inputs, `logits` float32 [batch,3] output,
`[contradiction, entailment, neutral]` index order asserted against the exported model's own
`id2label`) -- confirmed shape (1,3) and a sane entailment probability (0.99) on a trivial pair before
grading.

## Artifacts (not committed -- local, large, and this repo's own convention keeps large model binaries
## out of git; see ingestion/export_nli_onnx.py's /tmp/veto-poc/ precedent)

- Checkpoint: `~/scd-train/student-run1-final/` (safetensors + training_config.json)
- ONNX export: `~/scd-train/student-onnx/` (nli.onnx + tokenizer.json)
- Grade results: `/tmp/incumbent-grade.json`, `/tmp/student-grade.json`
- Training log: `~/scd-train/train.log`

## Not done here (reserved / out of scope)

The trust-path swap into `services/entail`/`cmd/scd-entail` is a reserved operator act (D-26) and moot
here regardless -- the student did not beat the incumbent. No `services/entail` or `api/grounding` file
was touched. The incumbent's artifacts at `/opt/homebrew/var/sc-entail/` are unchanged.

---

# Round 2 (2026-09-26/27) -- widened negatives, run overnight unattended

**Hypothesis under test:** round 1's diagnosis (per-case detail, `gates/phase-e-harness`) found the
student's 22 false-accepts clustered on negative SHAPES `eval/wrongvalue_perturb/perturb.py` never
generated (8.3% false-accept on trained-like shapes vs 32.3% on everything else) -- read as narrow-
negative-data overfitting. If true, enriching the generator's negative classes to cover the untrained
shapes should close most of the gap.

**What changed, nothing else:** `perturb_classes()` widened with three new classes mirroring the
highest-count, highest-incumbent-contrast untrained shapes -- `negation-flip` (strips or inserts a
negation cue, grammar-checked against archaic/agreement bugs before use), `added-attribution` (appends
an unsupported source/authority clause), `partial-support` (appends an unsupported over-claim/
verification clause) -- both new appended-clause classes fire unconditionally (no precondition, unlike
the three original mechanical classes) and pick their decoy deterministically from a SHA-256 digest of
the claim text (never Python's per-process-randomized `hash()`), preserving the generator's determinism
requirement (`gates/wrongvalue-perturb` G-WVP-d). Same corpus scope (4,000-chunk sample, offset 0), same
59-chunk-id disjointness exclusion set, same training config (seed 20260925, 3 epochs, lr 2e-5,
`transformers==4.57.6`), retrained from scratch -- the ONLY variable changed between rounds is the
negative-class distribution of the training corpus.

**Run mechanics:** `~/scd-train/run_round2.sh`, unattended overnight (`caffeinate`/`nohup`), each step
gated on the previous (corpus regeneration -> disjointness proof, aborting on any overlap -> retrain ->
ONNX export -> re-grade both models -> report). Completed clean, zero aborts. Full log:
`~/scd-train/round2.log`; full report: `~/scd-train/round2-RESULT.md`.

## Round 2 head-to-head

| | incumbent | round-1 student | round-2 student | r2 vs incumbent | r2 vs r1 |
|---|---:|---:|---:|---:|---:|
| overall accuracy | 77.6% | 71.6% | 72.4% | -5.2pp | +0.7pp |
| false-refused (want lower) | 43.8% (21/48) | 33.3% (16/48) | 33.3% (16/48) | **-10.4pp** | **+0.0pp (identical)** |
| false-accepted (must not rise) | 10.5% (9/86) | 25.6% (22/86) | 24.4% (21/86) | **+14.0pp** | -1.2pp |

**Verdict: INCUMBENT STANDS**, same as round 1. The false-refused recovery is real and reproduces exactly
-- not noise, a genuine property of this distillation approach. The false-accept regression barely moved.

## The hypothesis is FALSIFIED, not confirmed

Round 2's own false-accept type histogram (21 cases, `~/scd-train/round2/student-grade-round2.percase.jsonl`):

| shape | count |
|---|---:|
| circular-non-answer | 5 |
| negation flips | 4 |
| partial support | 3 |
| qualifier-stripped-list-claim | 3 |
| added attribution | 2 |
| absence claims | 2 |
| cross-entity | 1 |
| redaction-certification | 1 |

- Shapes resembling the ORIGINAL 3 trained classes: **4.2% false-accept** (1/24) -- improved from round 1.
- Shapes the 3 NEW classes specifically targeted (negation flips/added attribution/partial support):
  **28.1% false-accept** (9/32) -- barely moved from round 1's 32.3% on the broader untrained bucket.
- Shapes NEITHER round ever trained (circular-non-answer, qualifier-stripped, absence, redaction):
  **36.7% false-accept** (11/30) -- WORSE than round 1's untrained-bucket average.

If narrow-negative-data overfitting were the whole story, training the three new shapes should have
driven their false-accept rate down toward the trained-like shapes' ~4-8%. It did not (28.1%, barely
below round 1's 32.3% average over a *broader* bucket that included easier shapes). Worse, the shapes
neither round ever trained got WORSE, not flat -- consistent with a fixed false-accept "budget" that
redistributes across whichever subtle-entailment shapes are least represented in training, rather than
shrinking as coverage widens.

## Conclusion: a capacity limit, not a data gap

Two controlled rounds, one variable changed between them (negative-class coverage), converge on the same
read: a DeBERTa-v3-small student distilled from this teacher ensemble can learn the mechanically-generated
negative shapes (entity/numeric swaps) essentially perfectly, and separately recovers a real false-refused
improvement over the incumbent -- but it cannot hold the false-accept axis against subtle-entailment
failure modes (circular non-answers, partial support, stripped qualifiers, invented attribution) no matter
which specific shapes its training data explicitly covers. This is consistent with, not contradicting, the
Phase-1 off-the-shelf bake-off (`eval/verifier-bakeoff/BAKEOFF-RESULTS.md`), which disqualified every
candidate on the same subtle-entailment axis at a much larger parameter count. **RULED (docs/00 §6,
2026-09-27): 24RETR-P21 is CLOSED. Distillation-into-small is not pursued further as the entailer-
replacement path.** The incumbent's own known failure direction -- conservative (high false-refused)
rather than permissive (high false-accepted) -- is the correct one for a NATSEC grounding appliance to
hold, and the flap this campaign exists to fix redirects to L3.8's presentation layer
(`docs/design/L3.8-explainer.md`), not to a replacement verifier.

## Round 2 artifacts (not committed, same convention as round 1)

- Corpus: `~/scd-train/round2/phase2-corpus-pairs-sample4000-round2.txt`
- Checkpoint: `~/scd-train/round2/student-round2-final/`; ONNX: `~/scd-train/round2/student-round2-onnx/`
- Grades: `~/scd-train/round2/{incumbent,student}-grade-round2.json` + `.percase.jsonl`
- Generator change (committed): `eval/wrongvalue_perturb/perturb.py` (negation-flip/added-attribution/
  partial-support), existing `gates/wrongvalue-perturb` suite re-verified green, no regression to the
  three original frozen classes.
