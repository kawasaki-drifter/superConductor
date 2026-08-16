# Meaning-aware grounding veto — design

Settled 2026-08-15 (operator + Claude, interactive). The buildable form of the `24GROUND-Q1` (b)-redirect
(`docs/00:116`). Source for the build units below; each unit's gate is authored from its property here.

## Problem (the (b)-redirect)

The support veto must be MEANING-AWARE, not lexical. The lexical axis's two walls — over-admit (recombination)
and over-refuse (paraphrase) — are coupled through the bigram signal, so no lexical setting reaches `:47`'s
immutable zero. Measured (POC 2026-08-15, 19 cases): the patched lexical `ChunkBacksClaim` catches every
recombination (0 Wall-A leaks) but over-refuses every paraphrase (5/5 Wall-B). The redirect replaces the
per-sentence lexical decision with an entailment check the air-gap can host.

## POC result — the go/no-go (2026-08-15)

Small NLI cross-encoder (`cross-encoder/nli-deberta-v3-small`, 140 MB, threshold 0.5, no tuning), per-sentence
OR: **18/19 vs lexical 14/19**. Admitted all 5 paraphrases (0 Wall-B over-refusals), kept every Wall-A refusal
(negation, wrong-number, wrong-entity, inverted, four recombinations). The single miss was a NUMERIC-boundary
case ("at 300" vs "above 300") — which validates the deterministic numeric guard, not the model. Domain gap
small; deterministic. Verdict: GO. Eval set: `docs/design/veto-eval-set.json`.

## Decisions (settled)

1. **Seam:** a `Veto` struct/method holding an injected `Entailer` + threshold — injectability, ctx, fail-closed.
2. **Combination:** a sentence backs a claim iff `numericGuard` AND `Entailer` label == Entailment ≥ threshold;
   the chunk backs the claim iff SOME sentence backs it AND NO sentence contradicts it (stricter contradiction
   guard — safety).
3. **Numeric guard v1:** value+unit exact-match; comparison relations (at/above/below/exceeds/at-least) the
   immediate follow-on.
4. **No fast-path in v1:** uniform — always call the model. Per-answer call count is small; simpler to gate.

## The seam

```go
type Label int // Neutral, Entailment, Contradiction

// Entailer is the meaning-aware seam: a DETERMINISTIC classifier (no sampling). The product owns the veto
// decision; the Entailer only scores. err lets the veto FAIL CLOSED when the model cannot run.
type Entailer interface {
    Entails(ctx context.Context, premise, hypothesis string) (Label, float64, error)
}

type Veto struct {
    Entailer  Entailer
    Threshold float64 // pinned, calibrated, refuse-biased
}
func (v Veto) ChunkBacksClaim(ctx context.Context, chunkText, claim string) bool
```

Constructed once at provisioning against the loadout's NLI specialist. Call sites `cmd/scd/attribute.go:62`
and `services/agent/backing.go:96` take the `Veto`. Entailer error → the sentence does NOT back the claim
(under-claim, never over-claim — `docs/00:115`).

## Numeric guard (deterministic, product-side — never in the Entailer)

Extract `(value, unit, relation)` tuples from claim and sentence; the claim's numeric assertions must be
entailed by the sentence's. v1 = value+unit exact (300 vs 3000 refuses). v2 = comparison relations (`at`=EQ,
`above`/`over`/`exceeds`=GT, `below`/`under`=LT, `at least`=GE, `at most`=LE); EQ does not entail GT, so the
POC's `a-above` miss refuses. The model is never asked to be right about numbers.

## Threshold

A pinned deterministic constant, biased toward refuse on ambiguity. Governance-sensitive — a mutant that moves it reds a gate.

**Calibrated 2026-08-15.** `nli-deberta-v3-small` + the full veto (numeric guard + contradiction) scores 32/33 on the 33-case set with **0 Wall-A leaks across thresholds 0.3–0.8** — the deterministic guards carry the hard cases, so the threshold is robust, not a knife-edge. **Pinned at 0.5.** The one miss (`b-syn-replace`, "is replaced" ↔ "requires replacement") is a conservative Wall-B over-refusal (under-claim, safe). Small suffices; base not needed.

## Gating (two layers, deliberately split)

- **Orchestration gates** inject a STUB `Entailer` with deterministic fixtures and test the veto's logic —
  per-sentence OR, numeric guard, threshold, contradiction guard, fail-closed — with NO model, fully
  deterministic and mutant-certifiable. G-VCV verifies reach (every measured+cited claim runs the veto).
- **One on-box accuracy eval** gates the REAL specialist against the acceptance + coupling set at the pinned
  threshold. The model-accuracy question is quarantined to that single labelled eval.

## Loadout

`Entailer` impl = the NLI cross-encoder — always-resident, OFF-GPU, `entail`/`guard`-class, gated by the loadout assembler at provisioning.

**Serving mechanism decided 2026-08-15 (empirical).** Direct CoreML conversion of `nli-deberta-v3-small` FAILS (a `sqrt` in DeBERTa's disentangled-attention scaling gets int32). **ONNX exports cleanly** (numerically identical to PyTorch, max diff 7e-7) and `onnxruntime` exposes a `CoreMLExecutionProvider` — so ONNX runs on the **ANE (off-GPU)** with CPU fallback, honouring the design intent. `onnxruntime` has Go bindings, so the `Entailer` runs in-process — **no Python server on the box**. Path: **ONNX + onnxruntime (CoreML EP), Go-native.** The reproducible export is `ingestion/export_nli_onnx.py` (relocated from `docs/design/` — `docs/05-REPO.md`
§2 zones Python to `ingestion/` and the sandbox only; a one-shot provisioning-artifact export belongs in the
provisioning-time zone, not a docs directory — `24TRIP-P25`, `REVIEW-r144`).

**Artifact + quantization (empirical, 2026-08-15).** The fp32 ONNX (568 MB, weights embedded) runs via onnxruntime and reproduces the calibration end-to-end (32/33, 0 Wall-A leaks). Quantization is SAFETY-GATED, not free: **int8 (172 MB) introduced a Wall-A leak** — a fabrication admitted — even though overall accuracy held; naive fp16 needs Cast-node surgery. So the loadout artifact must be validated against the ZERO-LEAK property, not just accuracy; fp32 is the safe default until a quantization is proven leak-free (fp16 with the Cast fix, or int8 with the attention ops excluded). **Update 2026-08-15:** naive fp16 AND numerically-validated mixed precision BOTH fail to convert (Cast/shape errors in DeBERTa's disentangled attention), and int8 leaks. Three paths tried, none safe-and-clean — this model RESISTS quantization. Conclusion: fp32 (568 MB) is the shipped artifact; the budget lever is a SMALLER NLI cross-encoder, not quantizing this one. ~568 MB fp32 is within the always-resident tier but on the heavy side — a smaller NLI cross-encoder is the lever if the budget tightens. 

**Go dependencies decided 2026-08-15 (scoped, operator-approved).** DeBERTa-v3 tokenizes with SentencePiece UNIGRAM (not BPE), so the tokenizer is `masacento/go-sentencepiece` — pure Go, unigram-capable (Bendersky's original is BPE-only). Inference: `yalue/onnxruntime_go` (mature, cgo, loads the ANE-capable native onnxruntime `.dylib`); fallback `shota3506/onnxruntime-purego` (no cgo via purego, but unstable). First build step is a feasibility check on `yinziyang/cybertron` (pure-Go transformer inference, no native lib) — if it runs DeBERTa-v3 NLI it removes the native-lib question, at a speed cost off the ANE. Adding any of these to the air-gapped tree is a deliberate provisioning/vendoring step. **Cybertron ruled out (checked 2026-08-15):** it implements only `bart`/`bert` — no DeBERTa/disentangled attention — so it cannot run the validated model. Confirmed path: DeBERTa-v3 ONNX via `onnxruntime-purego` (no cgo) + `masacento` tokenizer + the native `.dylib`. Fallback if the native lib is ever unacceptable: swap to a BERT/RoBERTa NLI model for cybertron (pure Go), which requires re-calibrating and re-proving the zero-leak property on a weaker model — not worth it unless forced. **Tokenizer correction (checked 2026-08-15):** the model ships `tokenizer.json` (HF fast format, `DebertaV2Tokenizer`, no lowercasing), NOT a raw `spm.model` — so `masacento` (raw SentencePiece) is the WRONG fit; it would miss DebertaV2's normalization and silently corrupt scores. Use a pure-Go `tokenizer.json` reader (`sugarme/tokenizer` candidate), VERIFIED to reproduce HF's subword IDs exactly (e.g. "The nominal pressure is 47.3 bar." -> [279,17725,1517,269,5621,260,508,1588,260]) before it is trusted — a tokenizer mismatch is a safety bug, not a cosmetic one. **VERIFIED 2026-08-15:** `sugarme/tokenizer` (pure Go, no cgo) loads the model's `tokenizer.json` and reproduces the HF subword IDs EXACTLY on the reference strings. Final dependency picture: `sugarme` (tokenizer, pure Go, verified) + `onnxruntime-purego` (inference, no cgo) + the native onnxruntime `.dylib` — the Entailer can be **cgo-free**, one bundled native binary. Every U4 integration unknown is now closed and empirically verified; remaining is tree-touching wiring against known-good components. **END-TO-END VERIFIED 2026-08-15 (scratch module):** the full Go Entailer — `sugarme` tokenize (pure Go) → `onnxruntime-purego` run of the ONNX (no cgo, 41MB native `.dylib`) → softmax — reproduces the reference EXACTLY: pair IDs identical to HF, logits `[-3.501 4.75 -1.582]`, `entailment @ 0.998`. The "unstable" purego binding ran clean. Working reference: `docs/design/entailer-prototype.go.txt`. The remaining build is PURE PORTING of proven code: add `sugarme` + `onnxruntime-purego` to `go.mod`, place the Entailer impl, provision the `.dylib` + `.onnx`, add the on-box eval gate, prove a leak-free quantization. **ANE determinism RESOLVED 2026-08-15 (the sharpest security/soundness question).** The CoreML EP is run-to-run deterministic, produces logits IDENTICAL to CPU (max diff 0.0000), and flips ZERO veto decisions across the 33 cases — so the veto's deterministic-threshold soundness holds on the off-GPU path; determinism and the ANE intent are compatible. Nuance: only 444/1048 nodes run on CoreML (DeBERTa's disentangled attention isn't fully CoreML-supported → CPU fallback for the rest), so the off-GPU benefit is PARTIAL — a budget note, not a soundness one. Remaining are deliberate PROVISIONING/SECURITY-POLICY calls, not empirical checks: provenance (build-from-source vs hash-pinned+signed release), in-process vs out-of-process isolation (matching the Ollama pattern), a minimal onnxruntime build, and the `.dylib` in the signed bundle + loadout manifest by hash. Those are the operator's to make deliberately.

## Build units (gate-first)

- **U1 — the seam** ✅ landed by hand (`c6dc46f24`). `Entailer` interface + `Veto` struct + lexical-stub; the free `ChunkBacksClaim` is a shim so call sites are unchanged. Call-site injection (threading `ctx` into `backing.backs`) is folded into U3/U4. GATE `G-SEAM`: the seam is load-bearing (a Neutral Entailer refuses) and the lexical default preserves behaviour; certified by `g-seam-bypass-the-entailer`.

- **U2 — numeric guard.** Deterministic value+unit (then relations). GATE: numeric cases (300/3000, at/above)
  refuse regardless of the `Entailer`'s label.
- **U3 — the decision.** Per-sentence entailment + threshold + fail-closed + stricter contradiction guard.
  GATE (stub Entailer): the 19-case set decided correctly by the orchestration; Entailer-error → refuse.
- **U4 — the specialist.** Model, threshold, AND serving mechanism DECIDED (2026-08-15): `nli-deberta-v3-small`, threshold 0.5 (32/33 / 0 leaks), served as **ONNX via onnxruntime (CoreML/ANE EP), Go-native**. Remaining build: export the ONNX loadout artifact with weights (the dynamo export externalises them); the Go `Entailer` (onnxruntime Go bindings + a DeBERTa tokenizer); the on-box accuracy eval gate; loadout-assembler budget admission.
- **U5 — retire the axis.** Delete lexical `sentenceBacksClaim` + the P16–P25 patches; revive G-SWS. GATE:
  the retired code is gone and G-SWS greens under the new veto (the skip's revival condition).

## Acceptance bar / eval set

`docs/design/veto-eval-set.json` — 19 cases (12 G-SUP/G-SPF acceptance + 7 coupling). To be grown with more
adversarial Wall-A cases and domain variety before U4. This is the calibration set and the U4 accuracy gate.

---

## BUILD STATUS — 2026-08-15 (the redirect, built and verified in the tree)

The docs/00:116 mandate — replace the lexical veto with a meaning-aware one the air-gap can host — is
BUILT and VERIFIED end to end. What exists, all cgo-free, all committed:

- **Deterministic core (U1–U3), certified.** `api/grounding/support.go`: the `Entailer` seam, the `Veto`
  struct, the numeric guard (value+unit+relation interval containment), and the contradiction guard. Gates
  G-SEAM / G-NUM / G-DEC, each mutant-certified.
- **Out-of-process specialist.** `cmd/scd-entail` — the ONLY binary that links native onnxruntime (via
  purego, no cgo). Reads newline-JSON, writes {label,prob}. The main app and scd never link the native lib.
- **Production-grade client.** `services/entail.Client` implements `grounding.Entailer`: ctx-timeout (a hung
  helper is killed and fails closed), self-healing (a crashed helper respawns on the next call), fail-closed
  on every transport error. Verified on-box.
- **Injection seam, certified.** `grounding.UseEntailer` swaps the veto's backend at the one home the
  assemblers call; only the model is injected, the pinned threshold and guards stay fixed. Gate G-INJ.
- **Acceptance, on-box.** The real Veto (client + guards + threshold) over the 33-case set: **32/33, 0
  Wall-A leaks** — the calibration reproduced end to end in the product.
- **Artifact.** fp32 ONNX ships; the model resists quantization (int8 leaks, fp16/mixed fail to convert);
  the budget lever is a smaller NLI model. ANE (CoreML EP) is deterministic and flips no veto decision.
- **Attested activation (Phase-4 core), certified.** `services/entail.Activate` verifies each artifact's
  content against its pinned sha256 — streamed, no symlink-follow — and only if ALL match constructs the
  client and installs it via `UseEntailer`. A tampered/substituted model refuses BEFORE the helper spawns;
  never a partial activation. Gate G-ACT (certified). This is the manifest-by-hash requirement's heart.

### What remains — Phase-4 provisioning (deferred by the product's own phasing)

The veto is LEXICAL until `grounding.UseEntailer` is called at provisioning. That activation belongs with
Phase 4 (provisioning is deliberately absent today; the verbs that invoke the veto are Phase 2/3), and must
resolve the entail artifacts from the loadout BY HASH — the signed-bundle + manifest-by-hash requirement —
not via env vars. Also Phase-4: scd-entail as a nested signed sub-bundle, a minimal onnxruntime build, and
retiring the lexical `sentenceBacksClaim` + the P16–P25 patches (U5, blocked until the meaning-aware veto is
the live default). The machinery AND the attested-activation core are ready and certified. What genuinely remains is PACKAGING,
which is build-system work, not Go: (1) a thin `wireVeto` that reads the loadout manifest, resolves the
bundle paths, and calls `entail.Activate` — deferred because it couples to the manifest format and bundle
layout; (2) the loadout manifest carrying the entail entries by hash; (3) building + signing
`superConductor.app` with `scd-entail` as a nested sub-bundle; (4) a minimal onnxruntime build; and the
U5 lexical retirement, still blocked until the meaning-aware veto is the live default. The hard,
security-critical part is done; the rest is packaging that wants the bundle-structure decisions made first.
