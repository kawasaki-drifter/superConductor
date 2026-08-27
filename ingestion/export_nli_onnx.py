import json, re, os, numpy as np, torch
from transformers import AutoModelForSequenceClassification, AutoTokenizer

NAME = "cross-encoder/nli-deberta-v3-small"
OUT = "/tmp/veto-poc/nli-onnx"
os.makedirs(OUT, exist_ok=True)
tok = AutoTokenizer.from_pretrained(NAME)
model = AutoModelForSequenceClassification.from_pretrained(NAME).eval()

class Wrap(torch.nn.Module):
    def __init__(self, m): super().__init__(); self.m = m
    def forward(self, ids, mask): return self.m(input_ids=ids, attention_mask=mask).logits

samp = tok("a", "b", return_tensors="pt", truncation=True, max_length=128)
torch.onnx.export(Wrap(model).eval(), (samp["input_ids"], samp["attention_mask"]),
    f"{OUT}/nli.onnx", input_names=["ids", "mask"], output_names=["logits"],
    dynamo=False, opset_version=14,
    dynamic_axes={"ids": {0: "b", 1: "s"}, "mask": {0: "b", 1: "s"}})
# LIVE DEFECT, FOUND 2026-08-25 (parent-child chunking arc, independent of that arc): the line above calls
# tok(..., truncation=True, max_length=128) to get a small sample for ONNX tracing (dynamic_axes makes the
# traced graph accept any sequence length — 128 is just a cheap shape to trace with, never a limit on the
# model). But HF's tokenizer wrapper is STATEFUL: that call also configures the tokenizer's OWN truncation
# to max_length=128, and tok.save_pretrained(OUT) below serialises WHATEVER the tokenizer's current state
# is, not the model's real capacity. Every save from this script silently shipped a tokenizer.json truncating
# every premise at 128 tokens even though nli-deberta-v3-small's real model_max_length is 512 — measured:
# a 5581-token real corpus section got EncodePair-truncated to its first ~110 tokens (128 minus the
# hypothesis and special tokens) with the entailing sentence cut away, and the specialist still returned an
# answer over what was left, an ADMISSION with no visibility into whether the discarded text agreed.
# Reset it explicitly, decoupled from whatever the tracing call above happened to leave behind — 512 is
# nli-deberta-v3-small's true architectural limit (AutoTokenizer's own default model_max_length), not a
# number invented here.
tok.backend_tokenizer.enable_truncation(max_length=512)
tok.save_pretrained(OUT)
print("artifact size:", round(os.path.getsize(f"{OUT}/nli.onnx")/1e6, 1), "MB (weights embedded)")

# --- validate: run the FULL veto via onnxruntime against the 33-case eval set ---
import onnxruntime as ort
sess = ort.InferenceSession(f"{OUT}/nli.onnx", providers=["CPUExecutionProvider"])
tk = AutoTokenizer.from_pretrained(OUT)
LABELS = ['contradiction', 'entailment', 'neutral']
def sm(x): e = np.exp(x - np.max(x)); return e / e.sum()
def lp(p, h):
    e = tk(p, h, return_tensors="np", truncation=True, max_length=512)
    lo = sess.run(None, {"ids": e["input_ids"].astype(np.int64), "mask": e["attention_mask"].astype(np.int64)})[0]
    pr = sm(lo[0]); return LABELS[int(np.argmax(pr))], float(pr[1])
NUM = re.compile(r'^\d+(?:\.\d+)?$')
def cl(x): return x.strip('.,;:()').lower()
def quants(t):
    F = t.split(); qs = []
    for i, f in enumerate(F):
        tok2 = f.strip('.,;:()')
        if not NUM.match(tok2): continue
        v = float(tok2); u = cl(F[i+1]) if i+1 < len(F) else ""
        p1 = cl(F[i-1]) if i-1 >= 0 else ""; p2 = cl(F[i-2]) if i-2 >= 0 else ""
        r = 'EQ'
        if p1=='than' and p2 in ('greater','more'): r='GT'
        elif p1=='than' and p2 in ('less','fewer'): r='LT'
        elif p1=='least' and p2=='at': r='GE'
        elif p1=='most' and p2=='at': r='LE'
        elif p1 in ('above','over','exceeds','exceed','beyond'): r='GT'
        elif p1 in ('below','under'): r='LT'
        qs.append((r, v, u))
    return qs
def bnd(r, v):
    inf = float('inf')
    return {'EQ':(v,v,1,1),'GT':(v,inf,0,0),'GE':(v,inf,1,0),'LT':(-inf,v,0,0),'LE':(-inf,v,0,1)}[r]
def entq(s, c):
    a=bnd(*s[:2]); b=bnd(*c[:2])
    lo = b[0]<a[0] or (b[0]==a[0] and (b[2] or not a[2]))
    hi = b[1]>a[1] or (b[1]==a[1] and (b[3] or not a[3]))
    return lo and hi
def ng(s, c):
    cq = quants(c)
    if not cq: return True
    sq = quants(s)
    return all(any(x[2]==y[2] and entq(x,y) for x in sq) for y in cq)
def sents(t): return [s.strip() for s in re.split(r'(?<=[.!?])\s+', t) if s.strip()]
def backs(chunk, claim, thr=0.5):
    b = False
    for s in sents(chunk):
        if ng(s, claim):
            lab, ep = lp(s, claim)
            if lab == 'entailment' and ep >= thr: b = True
        lab, _ = lp(s, claim)
        if lab == 'contradiction': return False
    return b
cases = json.load(open("/Users/dave/code/ai-root/superConductor/docs/design/veto-eval-set.json"))
ok = a = bb = 0
for c in cases:
    g = backs(c['chunk'], c['claim']); ok += g==c['backs']; a += (not c['backs'] and g); bb += (c['backs'] and not g)
print(f"ONNX artifact via onnxruntime, full veto: {ok}/{len(cases)}  Wall-A leaks={a}  Wall-B over-refusals={bb}")
print("MATCHES CALIBRATION" if (ok==32 and a==0) else "MISMATCH — investigate")
