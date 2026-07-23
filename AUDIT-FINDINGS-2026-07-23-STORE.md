# AUDIT FINDINGS — 2026-07-23 (STORE) — the Ollama manifest resolver is GGUF-only

Out-of-loop audit, fourth pass. HEAD `88c9d65`. **Scope: `services/inference/ollama_store.go`**, reached from
a claim made in passing by `gates/L1.3/g13e_*.go` and repeated twice by this audit before it was checked.

**Provenance of this finding, stated because it matters.** The reviewer's G1.3e comment says the production
store "resolves ONLY the gguf `image.model` layer… there is no second SERVING engine to parametrise over."
The first clause is a **measured code fact and is correct**. The second is an **inference from it, and is
false.** This audit read the comment and repeated the inference twice — advising, on the strength of it, that
the MLX gap be recorded as an external limitation rather than treated as work. The operator corrected it
("ollama supports mlx"). Verified against current sources: **Ollama 0.30 (13 May 2026) promoted MLX from
preview to the DEFAULT Apple Silicon inference path**, and the MLX engine supports NVIDIA's NVFP4 format. The
box runs Ollama **0.31.1**. Nothing is missing at the Ollama layer; the limitation is entirely ours.

---

## F1 — HIGH — every MLX/NVFP4 artefact resolves to `Available()==false`, silently pinning the box to the GGUF path

**Where.** `services/inference/ollama_store.go:99` `resolveModelBlob` → `:122` `Available`.
`modelMediaType = "application/vnd.ollama.image.model"` (`:22`). The resolver scans manifest layers for
**exactly one** layer of that mediaType and returns its single blob path; anything else is
`"lists no … layer — cannot resolve weights"`.

**Measured on the box, not argued.** An MLX/NVFP4 model does not carry an `image.model` layer at all — it
shards weights across **hundreds of `application/vnd.ollama.image.tensor` layers**. Enumerated across the
operator's live Ollama store:

| Manifest | Resolver verdict |
|---|---|
| `llama-guard3/1b`, `nomic-embed-text/latest`, `olmo-3/32b-think`, `olmo3-instruct/7b`, `olmo3-think/32b`, `qwen3/14b` | gguf — resolvable |
| `qwen3.5/35b-a3b-coding-nvfp4` | **`image.model` layers: 0** → `resolveModelBlob` errors → **`Available()==false`** |

`Available` fails closed by design (`docs/04` #13 — correct), so the failure is **silent**: the router simply
never selects the model. There is no error surfaced to the operator, no notice, no `never-fired` signal. A
provisioned MLX artefact is indistinguishable from one that was never provisioned.

**Why this is HIGH and not cosmetic.**
1. **It forfeits the performance premise of the box.** `docs/01` §1's governing line is *"LLM on the GPU/MLX."*
   On Ollama 0.30+, GGUF-only means the llama.cpp path — so the M5 Pro's GPU Neural Accelerators, which
   Ollama's MLX engine drives for both prefill and decode, are unused. The architecture's central placement
   decision is being negated by a mediaType constant.
2. **It makes a stated provisioning criterion unimplementable.** `docs/01` §3 line 62 requires each slot be a
   *"provisioning-time pick confirmed against what is current and **MLX**/GGUF-available."* Nothing
   MLX-available can be resolved, so the MLX half of that test can never pass.
3. **It silently narrows the portfolio.** `docs/01` §3 lists the `code` slot (Qwen3-Coder-30B-A3B) as
   *"GGUF **and** MLX"* — an availability the box cannot honour. The operator has already pulled an
   MLX-format coder that the router cannot see.
4. **§2.3 digest verification has no defined anchor for multi-layer artefacts.** The tier-laundering defence
   verifies *the* weights blob. An MLX artefact has no single blob. Until that is decided, MLX models cannot
   be verified even if they were resolvable — so this is not merely a resolver bug.

**This is a lane, not a limitation — which is the correction.** The builder converged with "frontier dry…
needs a docs decision or hardware." This is precisely such a lane, and it was mis-scoped as external. It is
buildable once one operator decision lands (below).

**Recommended (operator decision first, then build).** The design question is **what "the artefact" means for
`docs/01` §2.3 when weights are hundreds of blobs**. Two coherent answers:
- **(a) Verify the manifest, then the blobs it names.** The manifest itself carries every layer digest, so a
  verified manifest plus per-blob digest checks is complete. Cost: N hashes at load; interacts with load
  latency and the L2.6 budget.
- **(b) Verify the manifest digest alone**, treating Ollama's own content-addressing as the integrity
  mechanism below it. Cheaper, weaker: it trusts the store's blob layer, which is the trust this project has
  explicitly refused elsewhere (`ollama cp` laundering, `docs/01` §2.3).
Whichever is chosen, `resolveModelBlob` becomes a resolver that returns a **set** of blobs plus a manifest
identity, and `Available()` follows it. Record the decision in `docs/01` §2.3 with a §9 row; the gate is then
reviewer-authored against the frozen wording, per `docs/03` §3.

**Also needs correcting once decided:** `docs/01` §3's `code`-slot claim of "GGUF **and** MLX" availability,
which currently overstates what the box can serve.

## What this pass did not do

It did not benchmark the GGUF-vs-MLX difference on this hardware, so "forfeits the performance premise" is
argued from Ollama's published engine change and the architecture's own stated placement rule, not from a
measurement on this box. If the decision is contested, that measurement is the thing to take.
