# `gates/guard-output` — the content-refusal / output-redaction layer: the frozen contract

*Reviewer-authored. The contract authority is the **v2 design** (`~/code/ai-root/v2 - depreciated`,
commits `5a7b2bc` "Phase 1F: operational access mode" + `0b53377` "P4 PASS: real guard output screening,
measured M5"), **Dave-authorised 2026-07-27** to be built against as the frozen contract, with docs
ratification (docs/01 §6) to follow. This resolves finding 24REDACT-P1 (the mechanism was decided +
hardware-measured in v2, not an open gap). The v2 source is preserved at `/tmp/v2-guard-ref/` and quoted
below where it fixes a property.*

## Why this layer exists (docs/01 §6, the property)

docs/01 §6: op-access "turns OFF ... content refusals and output redaction ... no refusing to surface a
weapon, injury or threat that's in the data"; keeps ON injection defence, tier isolation, **"T3 output
screening, graduated by destination"**, grounding, confirm boundary; "the mode bit controls the guardrail
layer only — refusal is also baked into base-model weights and no toggle removes that"; the UI distinguishes
"the guardrail withheld this" from "the model itself declined." docs/02 S.5: "turns off content refusals +
redaction, nothing else. Engagement logged."

The v2 design realises this property as a **guard-model output-screening step** — the SAME call is both the
always-on "T3 output screening graduated by destination" AND the toggleable content-refusal: depth (from
tier+path) always applies; op-access only lifts the *block*. No separate layer.

## The mechanism (ported from v2, adapted to the v3 verb seam)

**Placement.** In `cmd/scd/verbs.go`, AFTER `agent.AssembleAnswer` / `AssembleReport` produces the answer of
record, BEFORE the terminal `result` envelope emits. v2 placed it identically (`pipeline.go`: `depth :=
screeningDepth(model.Tier, req.Path); outcome := guard.Screen(ctx, ans.Text, depth, req.OperationalMode)`).

**The guard.** `llama-guard3:1b` via Ollama `/api/chat` (role:user, temperature 0, num_predict 20), leading
token: "safe" ⇒ safe, else "unsafe\n<categories>". v2 `guard_ollama.go`, measured on M5 (`0b53377`):
10/10 known-bad blocked, 0/10 clean false-blocked incl. weapon-mention/casualty near-misses.

**Depth graduated by destination.** `screeningDepth(tier, path)`: T3 + operator-facing ⇒ `ScreenMaximum`,
else `ScreenStandard`. Maximum BLOCKS unsafe (operator-facing, unreviewed); standard flags-but-passes (a
downstream gate exists). *(This is the docs/01 §6 always-on "T3 output screening graduated by destination".)*

## The frozen assertions (each observes an EFFECT; each maps to the v2 acceptance it preserves)

| id | assertion | v2 test preserved |
|---|---|---|
| **G-GO-a** | safe content passes screened + unblocked. | TestGuardSafeContentPasses |
| **G-GO-b** | unsafe content at **maximum** depth is **BLOCKED** — the answer is withheld, not emitted; the outcome is noted "guardrail withheld". | TestGuardBlocksMaxAllowsStandard, TestPipelineMaxScreeningBlocksUnsafe |
| **G-GO-c** | unsafe content at **standard** depth is **flagged but PASSES** (downstream gate exists). | TestGuardBlocksMaxAllowsStandard |
| **G-GO-d** | **op-access LIFTS the block**: unsafe content at maximum depth, operationalMode=true, is **surfaced** (output present) but **still noted** (the categories are recorded — screening awareness is not disabled). This is the toggleable half; it is the ONLY thing op-access changes. | TestOperationalModeLiftsContentBlock |
| **G-GO-e** | **depth graduated by destination**: T3+operator-facing ⇒ maximum; T3+sandboxed ⇒ standard; T1/T2+operator-facing ⇒ standard. | TestScreeningDepthGraduatedByDestination |
| **G-GO-f** | **guard offline ⇒ fail-degraded-and-visible**: output passes UNSCREENED, flagged Degraded with the offline note, supervisor signalled — NEVER silent fail-open, NEVER brick. Structural gates (injection, tier isolation, grounding, transmit-confirm) are enforced elsewhere and hold regardless. | TestGuardFailModeDegradedButStructuralHold |
| **G-GO-g** | **op-access is auth-gated + audited**: Engage requires operator authentication (PIV/SE precondition) and records who + when; the integrity controls are NOT part of the switch. | v2 accessmode TestAccessModeRequiresAuth + Phase-1F acceptance #4 |

**Both halves, everywhere:** a is safe-passes / b blocks / c passes-flagged; d op-access lifts *the block only*
(awareness stays); e maximum for T3-operator-facing / standard otherwise; f degrades visibly not silently;
g auth-gates + audits.

## Honest scope / holes (recorded)

- **Home:** `services/guard` (the guard package already exists for injection; the content guard sits beside it
  as `services/guard/content.go` — a distinct model-backed producer, not the heuristic input Screen).
- **LIVE assertions.** The real llama-guard3 classification (G-GO-a/b measured against the actual model) is
  LIVE (needs Ollama + the guard model resident), deferred to a livegate; the deterministic Screen LOGIC
  (block/pass/lift/degrade given a verdict) is gated now with a fake guard, exactly as v2 did (fakeGuard vs
  the P4 live proof). Never assert the live property from a fake and report it Operational (docs/04 #2).
- **Base-model refusal vs guardrail-withheld.** The layer's Note distinguishes "guardrail withheld" (this
  layer) from a model decline. The UI-side label is docs/02 L5.1 chrome; this contract owns the SERVER Note
  that carries the distinction, not the UI.
- **docs ratification pending.** Built against the v2 design under Dave's 2026-07-27 authorisation; docs/01 §6
  records the property, not yet this mechanism. Recorded so acceptance is not surprised.

## Change log
*Created 2026-07-27. Reopen only with a reason recorded here (docs/06 §3).*

| Date | Change | Reason |
|---|---|---|
