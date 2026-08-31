import os, torch
from transformers import AutoModelForSequenceClassification, AutoTokenizer

# tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce (24RETR-P3 review §3/P4): a ModernBERT-base
# cross-encoder fine-tuned on MS MARCO v1.1 via binary cross-entropy on labelled relevance pairs — no
# distillation teacher of any origin, Apache 2.0. Chosen over mxbai-rerank (the POC model,
# docs/design/reranker-serving.md) because mxbai-rerank-v2 is Qwen-backboned and BGE/Ettin's published
# rerankers used Qwen-teacher distillation — both excluded under the review's §0 lineage rule. ModernBERT
# itself is a from-scratch encoder (Answer.AI/LightOn/JHU/NVIDIA, open web+code data), and this fine-tune
# has no teacher at all, so there is no lineage question to verify here the way there was for the excluded
# candidates.
NAME = "tomaarsen/reranker-msmarco-v1.1-ModernBERT-base-bce"
OUT = "/private/tmp/rerank-export/onnx"
os.makedirs(OUT, exist_ok=True)
tok = AutoTokenizer.from_pretrained(NAME)
model = AutoModelForSequenceClassification.from_pretrained(NAME).eval()
print("architecture:", model.config.architectures, "num_labels:", model.config.num_labels)
assert model.config.num_labels == 1, "expected a single-logit relevance head, not a multi-class one"

# docs/design/reranker-serving.md's finding (verified against mxbai, RE-VERIFIED here against this model):
# ModernBertForSequenceClassification.forward takes (input_ids, attention_mask, ...) — no token_type_ids
# parameter exists at all, so the same ids+mask-only shape the entailer already uses applies unchanged.
class Wrap(torch.nn.Module):
    def __init__(self, m): super().__init__(); self.m = m
    def forward(self, ids, mask): return self.m(input_ids=ids, attention_mask=mask).logits

samp = tok("a", "b", return_tensors="pt", truncation=True, max_length=128)
torch.onnx.export(Wrap(model).eval(), (samp["input_ids"], samp["attention_mask"]),
    f"{OUT}/rerank.onnx", input_names=["ids", "mask"], output_names=["logits"],
    dynamo=False, opset_version=14,
    dynamic_axes={"ids": {0: "b", 1: "s"}, "mask": {0: "b", 1: "s"}})

# THE SAME STATEFUL-TOKENIZER GOTCHA export_nli_onnx.py DOCUMENTS AND FIXES: the tracing call above ran
# tok(..., max_length=128), which also configures the tokenizer's OWN truncation state, and
# tok.save_pretrained() would otherwise serialise THAT instead of the model's real capacity. Reset
# explicitly to the model's real model_max_length (8192 — ModernBERT's long-context window is the point
# of picking it) before saving, not the tracing sample's incidental 128.
tok.backend_tokenizer.enable_truncation(max_length=tok.model_max_length)
tok.save_pretrained(OUT)
print("artifact size:", round(os.path.getsize(f"{OUT}/rerank.onnx")/1e6, 1), "MB (weights embedded)")
print("tokenizer truncation set to:", tok.model_max_length)

# --- validate: run the ONNX artifact via onnxruntime and confirm it reranks sensibly ---
import numpy as np
import onnxruntime as ort
sess = ort.InferenceSession(f"{OUT}/rerank.onnx", providers=["CPUExecutionProvider"])
tk = AutoTokenizer.from_pretrained(OUT)
def score(query, passage):
    e = tk(query, passage, return_tensors="np", truncation=True, max_length=tk.model_max_length)
    logit = sess.run(None, {"ids": e["input_ids"].astype(np.int64), "mask": e["attention_mask"].astype(np.int64)})[0]
    return float(logit[0][0])

cases = [
    ("how is pressure maintained in the primary coolant loop?",
     "The primary coolant loop maintains 47.3 bar via the pressuriser's heater bank and spray valves.", True),
    ("how is pressure maintained in the primary coolant loop?",
     "Bolt B-449 is torqued to 12.7 Nm during quarterly maintenance inspections.", False),
    ("who led the 2025 Strategic Defence Review?",
     "Lord Robertson of Port Ellen, General Sir Richard Barrons and Dr Fiona Hill led the review.", True),
    ("who led the 2025 Strategic Defence Review?",
     "The NCSC coordinated the UK's response to 3,305 incidents since 2016.", False),
]
on_topic = [score(q, p) for q, p, rel in cases if rel]
off_topic = [score(q, p) for q, p, rel in cases if not rel]
print("on-topic scores:", on_topic)
print("off-topic scores:", off_topic)
print("MATCHES EXPECTATION (on-topic > off-topic)" if min(on_topic) > max(off_topic) else "MISMATCH — investigate")
