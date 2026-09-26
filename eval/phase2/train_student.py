#!/usr/bin/env python3
# 24RETR-P21 Phase 2 -- fine-tune the distilled student verifier.
#
# D-26 (ops/conductor/DECISIONS-LOG.md, 2026-09-25, sub-question 4): student base architecture is
# DeBERTa-v3-small class (docs/00-PRODUCT.md §6, 2026-09-25 ruling), same family/weight-class as the
# incumbent `cross-encoder/nli-deberta-v3-small` (ingestion/export_nli_onnx.py), so the eventual
# bake-off (eval/phase2/README once written) is like-for-like and the export target is ONNX-shippable
# straight into the existing services/entail / cmd/scd-entail trust-path slot with no contract change.
#
# THIS STEP IS OPERATOR-RUN, OUTSIDE THE CONDUCTOR SANDBOX (docs/00 §6, 2026-09-25 ruling on D-26): it
# needs torch/transformers/datasets, which the sandbox lacks by design and cannot install. Run this in
# an isolated venv (see the commands the operator was given alongside this file); it is a plain,
# ordinary Python training script with no repo-specific magic beyond the corpus format and the label
# mapping documented below.
#
# PIN transformers==4.57.6 (or another 4.x release), NOT the freshly-released 5.x line -- MEASURED
# 2026-09-26: `transformers==5.17.0` (the latest at pip-install time) produces a genuine, deterministic
# NaN divergence fine-tuning `microsoft/deberta-v3-small` specifically -- loss explodes to ~1e4 and
# grad_norm goes inf/nan on literally the SECOND optimizer step, every time, independent of seed (tried
# 20260925 and 42), device (CPU and MPS both fail identically), batch size (reproduces even at
# batch_size=1, ruling out any batching/padding effect), and learning rate (still NaN at lr=1e-7, ruling
# out a normal too-high-LR instability). Isolated by elimination: the identical training loop fine-tunes
# `bert-base-uncased` perfectly stably (loss ~0.85-0.90 across 10+ batches, same code/data/versions) --
# so the bug is specific to transformers 5.17.0's DebertaV2 modeling code, not this script, this data, or
# this machine. Downgrading to `transformers==4.57.6` (the latest 4.x release; `pip install
# transformers==4.46.3` also works but needs an older `tokenizers` that has no prebuilt wheel for
# Python 3.14 and fails to build from source) resolves it completely -- clean, monotonically-decreasing
# loss the whole 3-epoch run. If a future `pip install torch transformers datasets ...` silently pulls a
# newer transformers and this comes back, this note is why; re-run the same isolation (does
# bert-base-uncased ALSO fail with the new version? if not, it's this bug's descendant, pin down again).
#
# LABEL MAPPING -- recorded because it is a real judgement call, not a mechanical translation. The
# training corpus (eval/phase2_corpus_pairs.py's ROW: JSONL) carries a BINARY label (True/False): True
# = a claim the generator/ensemble accepted as directly supported by the premise; False = one of
# eval.wrongvalue_perturb.perturb_classes()'s adversarial wrong-value perturbations of that same true
# claim (a swapped number, entity, negation flip, etc -- a claim that specifically CONTRADICTS a fact
# the premise states, not merely an unrelated/unsupported one). The incumbent's ONNX contract
# (cmd/scd-entail/main.go) is a 3-WAY head (contradiction/entailment/neutral, in that index order) and
# api/grounding/support.go:832 consumes LabelContradiction specifically (a poisoned-claim check), not
# just the entailment probability -- so collapsing to a true binary head would silently break that call
# site. This script therefore trains a 3-way head but maps True->entailment, False->contradiction; no
# neutral examples exist in this corpus (the generator produces only "directly supported" or
# "adversarially wrong", never "unrelated"), so the neutral class is defined but untrained -- expect its
# logit to sit near-unused. This is a recorded, deliberate choice (D-26 binding 2: record the choice and
# grounds before training spend), not an oversight; if neutral-shaped negatives are ever added to the
# corpus, retrain rather than patch a two-class checkpoint into a three-way slot after the fact.
#
# SPLIT -- by CHUNK_ID, not by row. A true/false pair generated from the same premise (chunk) shares
# near-identical text; a row-level random split would let a chunk's TRUE row land in train and its
# perturbed FALSE sibling land in eval (or vice versa), which is the same shape of leakage 24RETR-P25
# found between the training corpus and the eval set, one level down. Splitting by chunk_id first keeps
# every row from a given chunk on the same side.
import argparse
import json
import random
import sys

LABELS = ["contradiction", "entailment", "neutral"]  # index order MUST match cmd/scd-entail/main.go


def load_rows(path):
    rows = []
    with open(path, encoding="utf-8") as f:
        for line in f:
            if not line.startswith("ROW: "):
                continue
            rows.append(json.loads(line[len("ROW: "):].strip()))
    return rows


def chunk_split(rows, seed, val_frac=0.1):
    chunk_ids = sorted({r["chunk_id"] for r in rows})
    rng = random.Random(seed)
    rng.shuffle(chunk_ids)
    n_val = max(1, int(len(chunk_ids) * val_frac))
    val_chunks = set(chunk_ids[:n_val])
    train = [r for r in rows if r["chunk_id"] not in val_chunks]
    val = [r for r in rows if r["chunk_id"] in val_chunks]
    return train, val


def to_hf_label(row):
    return LABELS.index("entailment") if row["label"] else LABELS.index("contradiction")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--corpus", required=True, help="path to a phase2_corpus_pairs.py ROW: JSONL file")
    ap.add_argument("--base-model", default="microsoft/deberta-v3-small")
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--seed", type=int, default=20260925)
    ap.add_argument("--epochs", type=float, default=3.0)
    ap.add_argument("--lr", type=float, default=2e-5)
    ap.add_argument("--batch-size", type=int, default=16)
    ap.add_argument("--max-length", type=int, default=512)  # matches nli-deberta-v3-small's real cap
    ap.add_argument("--val-frac", type=float, default=0.1)
    ap.add_argument("--device", choices=["auto", "cpu"], default="auto",
                     help="'cpu' forces CPU-only training (bypasses MPS/CUDA auto-detection)")
    ap.add_argument("--logging-steps", type=int, default=20)
    args = ap.parse_args()

    config = vars(args) | {"label_order": LABELS, "label_mapping": "True->entailment, False->contradiction, no neutral examples"}
    print("TRAINING CONFIG:", json.dumps(config, indent=2))

    import torch
    from datasets import Dataset
    from transformers import (
        AutoModelForSequenceClassification,
        AutoTokenizer,
        DataCollatorWithPadding,
        Trainer,
        TrainingArguments,
        set_seed,
    )

    set_seed(args.seed)
    torch.manual_seed(args.seed)

    rows = load_rows(args.corpus)
    if not rows:
        sys.exit("no ROW: lines found in %s" % args.corpus)
    train_rows, val_rows = chunk_split(rows, args.seed, args.val_frac)
    print("rows: total=%d train=%d val=%d distinct_chunks=%d" %
          (len(rows), len(train_rows), len(val_rows), len({r["chunk_id"] for r in rows})))

    tok = AutoTokenizer.from_pretrained(args.base_model)

    def encode(batch):
        enc = tok(batch["premise"], batch["claim"], truncation=True, max_length=args.max_length)
        enc["labels"] = [to_hf_label({"label": lab}) for lab in batch["label"]]
        return enc

    def to_ds(rs):
        d = Dataset.from_list([{"premise": r["premise"], "claim": r["claim"], "label": r["label"]} for r in rs])
        return d.map(encode, batched=True, remove_columns=["premise", "claim", "label"])

    train_ds, val_ds = to_ds(train_rows), to_ds(val_rows)

    model = AutoModelForSequenceClassification.from_pretrained(
        args.base_model, num_labels=3,
        id2label={i: l for i, l in enumerate(LABELS)},
        label2id={l: i for i, l in enumerate(LABELS)},
    )

    targs = TrainingArguments(
        output_dir=args.out_dir,
        num_train_epochs=args.epochs,
        learning_rate=args.lr,
        per_device_train_batch_size=args.batch_size,
        per_device_eval_batch_size=args.batch_size,
        eval_strategy="epoch",
        save_strategy="epoch",
        load_best_model_at_end=True,
        metric_for_best_model="eval_loss",
        greater_is_better=False,
        seed=args.seed,
        data_seed=args.seed,
        logging_steps=args.logging_steps,
        report_to=[],
        use_cpu=(args.device == "cpu"),
        warmup_steps=max(1, int(0.1 * (len(train_ds) // args.batch_size + 1) * args.epochs)),
        max_grad_norm=1.0,
    )

    trainer = Trainer(
        model=model,
        args=targs,
        train_dataset=train_ds,
        eval_dataset=val_ds,
        data_collator=DataCollatorWithPadding(tok),
    )
    trainer.train()

    final_dir = args.out_dir.rstrip("/") + "-final"
    trainer.save_model(final_dir)
    tok.save_pretrained(final_dir)
    with open(final_dir + "/training_config.json", "w") as f:
        json.dump(config, f, indent=2)
    print("saved fine-tuned checkpoint to", final_dir)


if __name__ == "__main__":
    main()
