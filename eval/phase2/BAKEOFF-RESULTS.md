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
