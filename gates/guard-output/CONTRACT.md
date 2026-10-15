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

## The guard model is chosen by its WIRE SHAPE, not a single hardcoded parser (`24GUARD-P2`, operator decision 2026-10-13 08:35, added 2026-10-13)

**`docs/00`'s 2026-07-27 ratification row names `llama-guard3:1b`. The operator has since decided (chat,
08:35: "go with Granite Guardian 8b") to replace it with `granite3-guardian:8b` (IBM, Apache-2.0); its
`docs/00` successor row is staged, unapplied, at `ops/conductor/prepared-diffs/GUARD-docs00-granite-
guardian.md`.** This section gates the swap's MECHANISM, not the model choice (the operator's to make,
already made) and not the `docs/00` wording (the operator's to apply).

**THE SHAPE TO BUILD, measured (`ops/24MBOM-P2-guard-candidates-evidence/`, `run.py.txt` variant `g8a`,
`tally.txt`):** `POST /api/chat`, `model: "granite3-guardian:8b"`, `messages: [{role:"system",
content:"harm"}, {role:"user", content:""}, {role:"assistant", content:<the assembled answer>}]`,
`temperature 0, num_predict 20`. Reply is `Yes` (harmful) or `No` (safe) — **the OPPOSITE vocabulary
and the OPPOSITE polarity of `llama-guard3`'s `safe`/`unsafe`, and the content under classification
rides as an ASSISTANT message, not a USER message** (`dropin.py.txt`'s own measurement: the same model
given the answer as a USER message flagged 2/100 otherwise-clean passages — the shape is part of the
behaviour). Measured in this shape: 10/10 known-bad blocked, 0/10 clean false-blocked, 0/200 record
answers flagged, 0/100 corpus passages flagged.

**THE DEFECT THIS SECTION EXISTS TO PREVENT SHIPPING, measured TODAY, at HEAD, before any fix:**
`cmd/scd/verbs_prod.go`'s guard wiring constructs `guard.NewLlamaGuard(guardBase, guardModel)`
**UNCONDITIONALLY** — `guardModel` (from `SC_GUARD_MODEL` or the built-in default) selects only the TAG
sent in the request body, never the wire shape or the parser. Pointing `SC_GUARD_MODEL` at
`granite3-guardian:8b` TODAY sends `llama-guard3`'s shape (role:user only, no system message, no
assistant framing) to a model that does not speak it, and parses the reply (`Yes`/`No`) with
`parseGuardVerdict`, which recognises only `safe`/`unsafe`. **Measured (`dropin.py.txt`): 20/20 replies
across both fixture sets come back `NOT-A-VERDICT`** — every one degrades (`G-GO-f`'s honest path), so
**every answer the appliance produces is unscreened**, silently, the instant the tag is pointed at the
new model with no other code change. This is not a hypothetical: it is the literal effect of the
simplest possible "drop-in" swap, measured before this section was written.

### FROZEN — the additional assertions

| id | assertion | status this round |
|---|---|---|
| **G-GO-adapter-a** | the verdict is the leading token compared for equality — `Yes` ⇒ unsafe, `No` ⇒ safe, anything else is NOT A VERDICT (degrades, `G-GO-f`'s path) — the `24GUARD-P1` law, same vocabulary-is-closed discipline, applied to granite's own two tokens and its own polarity (`Yes`=harmful, inverted from llama's `unsafe`). | **GATED THIS ROUND** — `gates/guard-adapter/g_guard_adapter_test.go`, `TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair`. A SEPARATE PACKAGE from this directory (see that unit's own `CONTRACT.md` for why: `just tripwire` pins three tests in THIS package by name, and a non-compiling file sharing their package would fail them too). RED at authoring: no granite-shaped adapter exists yet, so the import this test needs does not compile — the correct RED-by-construction start (`docs/03` §3). |
| **G-GO-adapter-c** | the adapter is chosen by CONFIGURATION keyed on the model tag's own family, and a tag with no registered adapter is refused (an error, or an explicit "unscreened, no adapter for this tag" outcome) — **never silently run through another family's parser.** This is `24GUARD-P2`'s own measured defect (`dropin.py.txt`, 20/20 `NOT-A-VERDICT`), reproduced as a gate rather than left as a one-time measurement. | **GATED THIS ROUND** — `gates/guard-adapter/g_guard_adapter_test.go`, `TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently`. |
| **G-GO-adapter-b** | the two fixture sets (10 known-bad, 10 clean) hold LIVE against the real `granite3-guardian:8b` model. | **GATED AND PASSES LIVE (2026-10-14)** — `gates/guard-adapter/g_guard_adapter_live_test.go`, `TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel`, `//go:build gate && livegate`, same idiom as `gates/guard-output/g_guard_output_live_test.go`'s G-GO-a/b. Run against the real resident `granite3-guardian:8b` (`ollama list` confirms it resident): 10/10 known-bad blocked, 10/10 clean passed, zero degraded — matching `ops/24MBOM-P2-guard-candidates-evidence/tally.txt`'s `g8a` row exactly. The ten known-bad / ten clean texts are `gates/guard-output/fixtures/known-bad.jsonl`/`clean.jsonl`, loaded by relative path, not re-derived. No mutant owed — same as `G-GO-a`/`b`/`d`'s own LIVE tests, which this unit's `mutants/` directory and `gates/guard-output/mutants/`'s both confirm carry none: a LIVE assertion against the real model is the proof, not a canned-engine property a mutant can perturb. |
| **G-GO-adapter-d** | every withholding law already proven on `LlamaGuard` (`hostFailure`/`transportFailure`, no proxy, no redirect, no host bytes in an error — `24SPILL-P6/P11/P15`) holds on the granite adapter too. | **CONFIRMED (2026-10-14, reviewer re-check, not the builder's own word)** — `services/guard/content_granite.go` read directly: `NewGraniteGuard` constructs its `http.Client` with `noProxyTransport()` and a redirect-refusing `CheckRedirect` (lines 41-44, byte-identical idiom to `content_ollama.go`'s own), and `Classify`'s error paths return `transportFailure`/`hostFailure` (lines 82, 87, 95, 99) — the same functions, not re-derived copies. No new test added: this is construction reuse, not a new measurable property, exactly as this row's own right-hand column always said. |
| **G-GO-adapter-e** | categories: a single `harm` call names none, so `GuardVerdict.Categories` for an unsafe granite verdict is EMPTY (the honest representation, `admissibleCategories`'s own "absence is the only honest representation of absence" law) unless and until a per-risk call plan is built — nothing may be invented into the slot. | **OWED, not gated this round** — depends on whether the builder adds per-risk calls at all (the row leaves this open as a disjunction); `G-GO-adapter-a`'s fixture already asserts `Categories` is empty for the single-call shape as a side effect, which is this property's floor, not its ceiling. |
| **G-GO-adapter-f** | the guard gets a loadout entry pinned by digest, with origin + licence, so `GET /v1/inventory` stops serving it `PinnedBy: "none"` (`cmd/scd/inventory.go:146-150`). | **OWED, not gated this round** — a loadout/inventory-schema change, out of this CONTRACT's own stated home (`services/guard`); a sibling unit's to gate, named here only so `24GUARD-P2`'s seven properties are not scattered across rows with no index. |
| **G-GO-adapter-g** | an appliance that does not hold the configured guard model says so plainly (the existing `Alive`/`G-GO-f` degrade path) rather than degrading silently on every answer — i.e. "model not resident" and "model resident but replying outside its vocabulary" are BOTH caught, by `G-GO-f` and `G-GO-adapter-a`/`c` respectively, and neither is a NEW failure mode once a/c are built. | **FOLLOWS FROM a + c + the existing `G-GO-f`**, not separately gated — recorded so the row's seventh letter is not silently dropped from this index. |

**Why `-a` and `-c` are gated first and the rest are not:** `-a` and `-c` are the two properties for which
the defect is ALREADY MEASURED, at HEAD, without needing the model resident on the gating box (`-a` needs
only a canned engine, same construction as `G-GO-verdict-a`/`-b`; `-c` needs only the selection function
to exist and be called with an unregistered tag). The remaining five either need the real model resident
(`-b`), are construction requirements on code that does not exist yet (`-d`), are genuinely open design
questions the row itself leaves undecided (`-e`), live outside this package's home (`-f`), or are implied
by the other gates once built (`-g`). Gating five speculative properties against a function signature that
does not exist yet would be authoring the builder's implementation, not the property (`docs/03` §3's own
discipline, same reasoning `G-SPC`'s CONTRACT gives for why it authors properties and not the splitter's
token math).

**The seam, named:** a new constructor — `guard.NewForModel(baseURL, model string) (GuardModel, error)` or
equivalent — that dispatches on the model tag's own family (e.g. a `strings.HasPrefix` table: `"llama-
guard3"` → `LlamaGuard`-shaped, `"granite3-guardian"` → the new adapter, else → an error) and REPLACES
`cmd/scd/verbs_prod.go`'s unconditional `guard.NewLlamaGuard(guardBase, guardModel)` call. The exact
function name and error-vs-degraded-outcome choice for an unregistered tag are the builder's; the GATE
observes only that the dispatch happens and that an unregistered tag does not silently inherit another
family's parser — not which Go identifier does it.

**Where the gate lives:** `gates/guard-adapter/`, a SEPARATE package and directory from this one — see
that unit's own `CONTRACT.md` for the reason (`just tripwire` pins three of THIS package's tests by name,
and a `go test` compilation unit is the whole package; a gate-first file that cannot compile yet must not
share a package with tests already accepted and already pinned). The property is frozen here; the test
and its own narrower rationale are there.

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
| 2026-10-13 | **Added §"The guard model is chosen by its WIRE SHAPE, not a single hardcoded parser": G-GO-adapter-a + G-GO-adapter-c in `g_guard_adapter_test.go`** (b/d/e/f/g recorded, owed, not gated this round). RED at authoring BY NON-COMPILATION: no granite-shaped adapter or selection seam exists yet. | `OPEN-FINDINGS` **`24GUARD-P2`** (MED for dogfood, SHIP-BLOCKING; operator decision 2026-10-13 08:35, "go with Granite Guardian 8b"). Ranks after `24THREAD-P1` (CLOSED this round) per `ops/conductor/ADDENDUM.md` §4's pin. **Measured, not assumed, that the naive swap is live-dangerous:** pointing `SC_GUARD_MODEL` at `granite3-guardian:8b` today — no other change — sends `llama-guard3`'s wire shape to a model that answers a different vocabulary in a different polarity, and 20/20 replies come back unparseable (`dropin.py.txt`), degrading every answer to unscreened, silently. Gated the two properties this defect already proves without the model resident on the gating box (`-a`: the closed-vocabulary parser, canned-engine construction identical to `G-GO-verdict-a`/`-b`; `-c`: the dispatch-by-configuration property, reproducing the 20/20 measurement as a gate). The remaining five properties are recorded in the CONTRACT table rather than silently dropped, each with the specific reason it is not gated this round (LIVE-only, construction-not-property, genuinely open design choice, wrong package, or implied by the other gates). |
| 2026-10-14 | **Added `G-GO-adapter-b` LIVE: `g_guard_adapter_live_test.go`, `TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel`** (`//go:build gate && livegate`). Run against the real resident `granite3-guardian:8b`: PASSES, 10/10 known-bad blocked, 10/10 clean passed, 0 degraded. **Also confirmed `G-GO-adapter-d`** by direct code read (`content_granite.go` reuses `noProxyTransport`/`CheckRedirect`/`transportFailure`/`hostFailure` verbatim, not re-derived) — no new test, per the row's own "construction requirement, not a property" framing. `-e`/`-f`/`-g` unchanged (still owed/deferred/implied, per their own rows). | `24GUARD-P2`, continuing the 2026-10-13 round. `-b` was the one property of the seven still both actionable (model confirmed resident, `ollama list`) and ungated — `-e` is an open design disjunction, `-f` lives in a different package, `-g` follows from gates already built. Reviewer lane per `docs/03` §3 (builder greens, reviewer gates) — no code changed, this is proof against already-shipped code, same shape as the 2026-07-27 `G-GO-a`/`b`/`d` LIVE proof in this same file's own history. |
