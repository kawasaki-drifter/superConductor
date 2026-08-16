# L2.5 reranker serving — resolved (POC, 2026-08-16)

**Question (the L2.5 revival precondition, gates/L2.5/CONTRACT.md):** how is the always-resident reranker
(`mxbai-rerank`, docs/01 §7) served? The rerank stage itself is discipline-blocked — the CONTRACT forbids
inventing its call surface before L1.3 serving lands the reranker and a retrieval golden set exists. This
note resolves only the *serving path*, so that when the revival condition is met the stage reuses known
infrastructure rather than inventing it.

## Finding: the reranker serves on the EXACT path the meaning-aware veto's entailer already uses.

- **`mxbai-rerank` is a DeBERTa cross-encoder** — `DebertaV2ForSequenceClassification` for both `-base-v1`
  (768h) and `-xsmall-v1` (384h). Same architecture family as the entail model (`nli-deberta-v3-small`).
- **Ollama does not serve rerankers.** Ollama 0.32.9 has no rerank endpoint (`/api/rerank` → 404). The
  always-resident-via-Ollama assumption does not hold for a cross-encoder reranker — as with the entailer,
  it needs the onnxruntime path.
- **Serving path = the entail path**, already built and proven: fp32 ONNX (DeBERTa resists quantization) +
  `sugarme` tokenizer (pure Go) + `onnxruntime-purego`, out-of-process in a helper mirroring `scd-entail`.
- **`token_type_ids` is ignored** (`type_vocab_size == 0`, no segment embeddings — real vs zero tti give
  identical scores), so the model takes `ids` + `mask` only, exactly like the entailer.

## Verified on-box (mxbai-rerank-xsmall-v1)

- **Reranks sensibly**: for "how is pressure maintained in the primary coolant loop?", the two on-topic
  passages score +1.6 / +1.2 and the two off-topic ones −4.7 / −5.6 — a clean margin.
- **fp32 ONNX is faithful**: max score diff vs PyTorch **0.001–0.004** across lengths and when padded; the
  ranking order is preserved. (An early 1.62 reading was a transient POC artifact, not a fidelity issue.)
- **Budget**: xsmall ONNX is **142 MB** (vs the entailer's 568 MB) — comfortable for the always-resident
  tier. `-base-v1` is the accuracy/size alternative if the golden set shows xsmall underperforms.

## Implication for the L2.5 revival

The serving is de-risked. When L1.3 serving and a retrieval golden set exist (the CONTRACT's revival
condition), the rerank stage's LIVE half can be built against a `scd-rerank` helper that is `scd-entail`
with a different model and a single-logit output. Still gated on: L1.3 serving, the golden set, and then the
rerank stage + its LIVE gate (rerank measurably reorders the fused shortlist; the kept 3–5 come from the
reranked order, not the fused order). This note does not build any of that — it removes the serving unknown.
