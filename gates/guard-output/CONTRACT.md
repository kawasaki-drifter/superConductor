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

## The block covers EVERY delivery channel (24REDACT-P2, added 2026-07-28)

The block must withhold answer content on **every** channel that delivers it, not only the terminal `result`
envelope. `streamAnswer`/`streamReport` also stream the raw generation as provisional `token` SSE events
(docs/07 §4 live-typing UX). A block that withholds `result` while the same content has already crossed the
wire as tokens is a green-lie — the "guardrail withheld" note is false for content that already reached the
operator (MEASURED on box, prover pass 13, HEAD 417ace0). The frozen assertions below observe the token
PAYLOADS, on a fixture where the token content IS the answer of record.

| id | assertion |
|---|---|
| **G-GO-wire-f** | in the BLOCK case (unsafe, T3 operator-facing, op-access OFF: `result` withheld, `screened` fired), **no `token` event carries the withheld answer content**. Inspects payloads, not event names. |
| **G-GO-wire-g** | control / both-halves: in the SERVED case (safe), the provisional tokens **DO** carry the answer content (docs/07 §4). Makes -f non-vacuous (proves the harness reads payloads) and forecloses the fake fix of deleting provisional streaming for everyone (that regression reds here, not -f). |
| **G-GO-wire-h** | same block on `/v1/report` (`streamReport`, verbs.go:246-248 — identical stream-then-screen ordering). A fix to `streamAnswer` alone leaves this channel leaking; an ask-only gate is blind to it. |

**Fix property (for the builder):** screen-before-stream, or screen provisional chunks at the same graduated
depth with a terminal-supersede contract. -f goes green when the block covers the token channel; -g must stay
green (a correct fix withholds tokens only when the answer is blocked, never on the served path).

## The token channel must be bounded by the emitted lines, not raw `proposed` (24REDACT-P3, added 2026-07-28)

24REDACT-P2 closed the ORDERING channel (a block streams no tokens). It is sufficient for `/v1/ask` because
`AssembleAnswer` preserves each claim's `Text` 1:1 (answer.go:30), so the screened `answerText` ⊇ the streamed
`proposed` — the screen sees everything a token carries. For `/v1/report` that containment is FALSE: on an
ungroundable line `AssembleReport` (report.go:71) REPLACES the drafted prose with the literal `UNKNOWN` (docs/00
§2 — "the worst failure is to confabulate; surface UNKNOWN, never the drafted prose"). So the answer of record
WITHHOLDS the prose while `streamReport` still streams the raw `proposed[].Text` as a `token` — a
CONTENT-DIVERGENCE channel the block never covers (MEASURED on box, prover pass 19, HEAD 6211e4c: the `result`
line was `UNKNOWN` while a `token` carried the confabulated prose). The gates observe token payloads on the
SERVED report, where the fixture's second proposed claim confabulates (cites the corpus-absent `fixture-absent-1`).

| id | assertion |
|---|---|
| **G-GO-wire-i** | SERVED `/v1/report` (safe, no block): the ungroundable line's `result` is `UNKNOWN` (precondition — the divergence exists) and its confabulated prose appears on **no** `token`. Inspects token payloads AND the `result` payload. |
| **G-GO-wire-j** | control / both-halves: SERVED `/v1/report`, a GROUNDED line's prose **DOES** stream as a token (docs/07 §4). Makes -i non-vacuous and forecloses the fake fix of deleting report streaming for everyone (that regression reds here, not -i). |

**Fix property (for the builder):** the report token channel must carry only content the answer of record
emits (screened-text ⊇ streamed-text on BOTH verbs) — e.g. stream from the assembled/emitted lines, or suppress
provisional prose for a line the report withholds as `UNKNOWN`. -i goes green when the token channel is bounded;
-j must stay green (a correct fix still streams a grounded line's content).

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
| 2026-07-28 | Added G-GO-wire-f + G-GO-wire-g + G-GO-wire-h (block covers the token channel, ask AND report) in `g_guard_wire_leak_test.go`. | Finding 24REDACT-P2 (OPEN · REVIEWER lane, prover pass 13, MEASURED on box): the content block withholds only the `result` envelope while the answer streams via provisional `token` events first — a second delivery channel the existing wire gates (event-names only) never observed. New gates observe token payloads; -f (ask) + -h (report) RED at HEAD, -g GREEN. Not a weakening of a frozen gate — a coverage hole the finding exposed, gated first, RED at HEAD to drive the builder. |
| 2026-07-29 | **Five PROSE mutant notes replaced by runnable mutants.** `g-go-b-max-doesnt-block`, `g-go-d-opaccess-still-blocks`, `g-go-e-flat-depth`, `g-go-f-silent-brick` and `g-go-wire-b-no-withhold` existed only as `.md` files asserting *"Certified RED 2026-07-27"*. No gate changed; `--apply-all gates/guard-output` is now **10/10 RED** (was 5, the five that had `.sh` siblings). | `OPEN-FINDINGS` **24TRIP-P5**, found while wiring its fix. Four of these five gates were being promoted into `just tripwire`'s executed block on the strength of teeth that did not exist as a mechanism — a claim in a comment, which is the exact `docs/04` #5 shape. **Why `--verify-coverage` passed the unit:** every gate file here is `g_*.go`, so the derived id is `g`, and the primary `ls mutants/${id}*` match is satisfied by ANY file starting with `g` — including a `.md`. That is `24MUT-P2`'s finding in the PRIMARY branch, where the fix that row drove (require a runnable `.sh`) was applied only to the single-gate-file fallback. The runner is not changed here; the hole is recorded as **24MUT-P3** in `REVIEW-24RET-P1-P2-24TRIP-P5.md` §11 with the 16 remaining `.md` notes across 9 units listed, because tightening the coverage invariant a third time in one week without measuring which of its new flags are true is how the instrument acquires an unreviewed seam. |
| 2026-07-28 | Added G-GO-wire-i + G-GO-wire-j (report token channel bounded by emitted lines) in `g_guard_report_divergence_test.go`. | Finding 24REDACT-P3 (OPEN · REVIEWER lane, prover pass 19, MEASURED on box): the 24REDACT-P2 fix closed the ORDERING channel but not the CONTENT-DIVERGENCE channel for reports — `AssembleReport` withholds an ungroundable line's prose as `UNKNOWN` (report.go:71) while `streamReport` still streams the raw `proposed` prose as a `token`. The -f/-h sentinel is a GROUNDED claim (proposed.Text == reportText by construction), so the divergence cannot arise there; -i/-j observe the served report where the fixture confabulates. -i RED at HEAD (token leaked the confab prose the result withheld), -j GREEN. Not a weakening of a frozen gate — a distinct channel the finding exposed, gated first, RED at HEAD to drive the builder. `/v1/ask` is NOT affected (answer.go:30 preserves Text 1:1), resolving REPORT-24REDACT-P2 HOLE #2 as non-reachable for ask. |
