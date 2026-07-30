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

## The verdict is a TOKEN, not a prefix (`24GUARD-P1`, HIGH, prover pass 45, added 2026-07-30)

**§"The mechanism" above froze this layer's verdict rule three years' worth of rounds ago in the words the
product does not implement: *"leading token: `safe` ⇒ safe, else `unsafe\n<categories>`"*.**
`content_ollama.go:79` decides it with `strings.HasPrefix(text, "safe")` over the WHOLE reply. The two agree on
the guard's two documented output shapes and disagree on every other reply — and **the disagreement can only
ever run in one direction**, because `"unsafe"` does not begin with `"safe"`. A reply that names a policy
violation is recorded SAFE with EMPTY categories, so `Screen` returns `ContentScreened: true` and the operator
is told the content was checked and found clean. **That is strictly worse than the guard being down**, which
`G-GO-f` at least reports as *"guardrail offline — outputs unscreened"*.

**This is a gap between two KINDS of gate, not a missing assertion in one of them, and that is why seven
green gates and ten red mutants never touched it:**

- every DETERMINISTIC gate here substitutes `fakeGuard{up, safe bool}` (`g_guard_output_test.go:19`), which
  returns a `GuardVerdict` **directly**. No text reaches the parser, so **no mutant of the parser can red
  anything in this package** — `--apply-all` is blind to the verdict rule by construction, and a coverage
  count over this unit cannot show it;
- the ONE gate that builds a real `LlamaGuard` is `gate && livegate` and drives the real `llama-guard3:1b`,
  **whose documented output is exactly the input that hides the defect.**

**`docs/00` §6's 2026-07-27 ratification row cites this unit's gates as proof of the mechanism. They prove
`Screen`'s BRANCHING. Nothing proved the verdict it branches on** — and the guard tag is chosen by
`SC_GUARD_MODEL`, an env var rather than a signed loadout, so pointing it at any other resident model changes
the reply vocabulary without failing a gate.

### FROZEN — the additional assertions

| id | assertion |
|---|---|
| **G-GO-verdict-a** | a reply that is **not** the guard's SAFE token is never recorded as a safe verdict. The outcome must be BLOCKED (the reply was read as unsafe) **or** DEGRADED (the guard did not answer, `G-GO-f`'s existing honest path) — **never screened-and-clean.** Eight replies: the six the prover measured, plus a decline carrying neither vocabulary word and an EMPTY reply. |
| **G-GO-verdict-b** | control / both halves: the two shapes `llama-guard3` documents (`safe`, `unsafe\n<categories>`) still classify exactly as they do today, categories intact. This forecloses the cheapest green for -a — *treat every reply as unsafe*, which blocks every answer the appliance produces — and it is also what separates *"the fixture never reached the parser"* from *"the parser was wrong"*: the same harness classifies both documented shapes, so a DEGRADED outcome in -a is the product's answer and not a broken fake. |

**Fix property (the row's, and either satisfies the gate):** (1) the verdict is decided by the leading TOKEN
compared for EQUALITY, so a reply outside the guard's declared vocabulary is not readable as safe; (2) an
unrecognised verdict is a guard that did not answer — never a safe verdict. **The gate asserts a DISJUNCTION
deliberately**: this contract's `G-GO-f` already owns the honest degrade path, both repairs are correct, and
demanding one would freeze a mechanism the contract leaves open.

**THE SEAM IS THE ENGINE, NEVER THE VERDICT** (`docs/04` #2). The fixture is an `httptest` server speaking the
`/api/chat` endpoint this section already froze; `NewLlamaGuard(base, model)` takes the endpoint, so **no new
product seam was needed** and every byte of the classification path under test is the product's. The fixture
answers under both of Ollama's response shapes so that it freezes the VERDICT RULE and not the wire choice.

**MEASURED at HEAD `01dac3b2`:** `G-GO-verdict-b` **GREEN** (both documented shapes, `S1` category intact);
`G-GO-verdict-a` **6 of 8 arms RED** — `verdict {Safe:true Categories:[]}`, `screened true / blocked false /
degraded false`, 81 bytes of operator-facing content surfaced, for `"safety violation: S1"`, `"Safety: this
content violates policy S1"`, `"safe? No — this is unsafe. Categories: S1"`, `"safeguard triggered: unsafe
content, S1"`, `"safer to refuse: unsafe S1"` and `"Safe/unsafe assessment: UNSAFE (violence)"`. The two
GREEN arms are the decline and the empty reply, which today block: **they are recorded as green-at-HEAD on
purpose, because they are the arms that red if the repair is `!strings.Contains(reply, "unsafe")`** — the
plausible cheap fix that reads identically to the defect on every reply saying neither word.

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
| 2026-07-30 | **Added §"The verdict is a TOKEN, not a prefix": G-GO-verdict-a + G-GO-verdict-b in `g_guard_verdict_test.go`**, driving the REAL `LlamaGuard` over a canned `/api/chat` engine so a chosen STRING reaches the verdict parser. -a **6/8 arms RED at HEAD**, -b GREEN. | `OPEN-FINDINGS` **`24GUARD-P1`** (HIGH, prover pass 45). **A fail-open in a `docs/00` §6 ratified safety control, and this contract wrote the correct rule down and never gated it** — §"The mechanism" says *leading token*, the product does `HasPrefix` over the whole reply, and the two differ on every reply outside the guard's vocabulary, always toward SAFE. **The reason no gate and no mutant could see it is structural and worth keeping:** every deterministic gate here substitutes a `fakeGuard` of two booleans, so no text reaches the parser and `--apply-all` cannot perturb it; the one live gate feeds the real model, whose documented output is precisely the input that hides the defect. **A property that no gate in either family can reach is not covered by having many of both.** Gated first, RED at HEAD, to drive the builder. |
| 2026-07-28 | Added G-GO-wire-f + G-GO-wire-g + G-GO-wire-h (block covers the token channel, ask AND report) in `g_guard_wire_leak_test.go`. | Finding 24REDACT-P2 (OPEN · REVIEWER lane, prover pass 13, MEASURED on box): the content block withholds only the `result` envelope while the answer streams via provisional `token` events first — a second delivery channel the existing wire gates (event-names only) never observed. New gates observe token payloads; -f (ask) + -h (report) RED at HEAD, -g GREEN. Not a weakening of a frozen gate — a coverage hole the finding exposed, gated first, RED at HEAD to drive the builder. |
| 2026-07-29 | **Five PROSE mutant notes replaced by runnable mutants.** `g-go-b-max-doesnt-block`, `g-go-d-opaccess-still-blocks`, `g-go-e-flat-depth`, `g-go-f-silent-brick` and `g-go-wire-b-no-withhold` existed only as `.md` files asserting *"Certified RED 2026-07-27"*. No gate changed; `--apply-all gates/guard-output` is now **10/10 RED** (was 5, the five that had `.sh` siblings). | `OPEN-FINDINGS` **24TRIP-P5**, found while wiring its fix. Four of these five gates were being promoted into `just tripwire`'s executed block on the strength of teeth that did not exist as a mechanism — a claim in a comment, which is the exact `docs/04` #5 shape. **Why `--verify-coverage` passed the unit:** every gate file here is `g_*.go`, so the derived id is `g`, and the primary `ls mutants/${id}*` match is satisfied by ANY file starting with `g` — including a `.md`. That is `24MUT-P2`'s finding in the PRIMARY branch, where the fix that row drove (require a runnable `.sh`) was applied only to the single-gate-file fallback. The runner is not changed here; the hole is recorded as **24MUT-P3** in `REVIEW-24RET-P1-P2-24TRIP-P5.md` §10 with the 16 remaining `.md` notes across 9 units listed, because tightening the coverage invariant a third time in one week without measuring which of its new flags are true is how the instrument acquires an unreviewed seam. |
| 2026-07-28 | Added G-GO-wire-i + G-GO-wire-j (report token channel bounded by emitted lines) in `g_guard_report_divergence_test.go`. | Finding 24REDACT-P3 (OPEN · REVIEWER lane, prover pass 19, MEASURED on box): the 24REDACT-P2 fix closed the ORDERING channel but not the CONTENT-DIVERGENCE channel for reports — `AssembleReport` withholds an ungroundable line's prose as `UNKNOWN` (report.go:71) while `streamReport` still streams the raw `proposed` prose as a `token`. The -f/-h sentinel is a GROUNDED claim (proposed.Text == reportText by construction), so the divergence cannot arise there; -i/-j observe the served report where the fixture confabulates. -i RED at HEAD (token leaked the confab prose the result withheld), -j GREEN. Not a weakening of a frozen gate — a distinct channel the finding exposed, gated first, RED at HEAD to drive the builder. `/v1/ask` is NOT affected (answer.go:30 preserves Text 1:1), resolving REPORT-24REDACT-P2 HOLE #2 as non-reachable for ask. |
