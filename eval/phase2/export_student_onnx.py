#!/usr/bin/env python3
# 24RETR-P21 Phase 2 -- export the fine-tuned student (train_student.py) to ONNX, matching the
# incumbent's exact contract (ingestion/export_nli_onnx.py) so it is a DROP-IN for the existing
# services/entail / cmd/scd-entail trust-path slot: no Go-side change, same input/output tensor names,
# same 3-class logit order, same tokenizer-truncation discipline.
#
# Contract, read directly from cmd/scd-entail/main.go (do not change without changing that file too):
#   - ONNX inputs:  "ids" int64 [batch, seq], "mask" int64 [batch, seq] (no token_type_ids)
#   - ONNX output:  "logits" float32 [batch, 3], softmax order [contradiction, entailment, neutral]
#   - tokenizer.json must be loadable by sugarme/tokenizer (pretrained.FromFile) -- HF's fast/Rust
#     tokenizer save format, same as the incumbent already ships.
#   - truncation must be enabled at max_length=512 in the SAVED tokenizer state (ingestion/
#     export_nli_onnx.py's 2026-08-25 fix: the tracing call's own tokenizer() invocation leaves a
#     STALE, much shorter truncation length baked into the saved config unless reset explicitly after
#     tracing -- do not drop this line).
import argparse
import os

import torch
from transformers import AutoModelForSequenceClassification, AutoTokenizer


class Wrap(torch.nn.Module):
    def __init__(self, m):
        super().__init__()
        self.m = m

    def forward(self, ids, mask):
        return self.m(input_ids=ids, attention_mask=mask).logits


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--checkpoint", required=True, help="train_student.py's --out-dir-final path")
    ap.add_argument("--out", required=True, help="output directory for nli.onnx + tokenizer files")
    args = ap.parse_args()
    os.makedirs(args.out, exist_ok=True)

    tok = AutoTokenizer.from_pretrained(args.checkpoint)
    model = AutoModelForSequenceClassification.from_pretrained(args.checkpoint).eval()

    labels = [model.config.id2label[i] for i in range(3)]
    assert labels == ["contradiction", "entailment", "neutral"], (
        "label order drifted from the ONNX contract's expected [contradiction, entailment, neutral]: %r" % labels)

    samp = tok("a", "b", return_tensors="pt", truncation=True, max_length=128)
    torch.onnx.export(
        Wrap(model), (samp["input_ids"], samp["attention_mask"]),
        os.path.join(args.out, "nli.onnx"),
        input_names=["ids", "mask"], output_names=["logits"],
        dynamo=False, opset_version=14,
        dynamic_axes={"ids": {0: "b", 1: "s"}, "mask": {0: "b", 1: "s"}},
    )
    # See the header note: the tracing call above just re-configured tok's OWN truncation to
    # max_length=128; reset to the model's real capacity before saving, or every classify() call
    # downstream silently truncates at 128 tokens regardless of what this export intended.
    tok.backend_tokenizer.enable_truncation(max_length=512)
    tok.save_pretrained(args.out)

    size_mb = round(os.path.getsize(os.path.join(args.out, "nli.onnx")) / 1e6, 1)
    print("exported nli.onnx (%s MB) + tokenizer to %s" % (size_mb, args.out))

    # Sanity check: one dummy pair through onnxruntime, shape + label order only -- this is NOT the
    # acceptance measurement (that is Phase E's frozen 134-case eval via scripts/eval-run.sh); it only
    # confirms the exported graph runs and produces 3 logits in the expected order.
    import numpy as np
    import onnxruntime as ort

    sess = ort.InferenceSession(os.path.join(args.out, "nli.onnx"), providers=["CPUExecutionProvider"])
    e = tok("The sky is blue.", "The sky has a color.", return_tensors="np", truncation=True, max_length=512)
    logits = sess.run(None, {"ids": e["input_ids"].astype(np.int64), "mask": e["attention_mask"].astype(np.int64)})[0]
    assert logits.shape == (1, 3), "expected logits shape (1, 3), got %r" % (logits.shape,)
    print("shape check OK: logits", logits.shape, "-- entailment prob (index 1) on a trivial pair:",
          float(np.exp(logits[0][1]) / np.exp(logits[0]).sum()))


if __name__ == "__main__":
    main()
