# REVIEW — L1.3 audit-channel pass: OPEN-FINDINGS 23-F1 / 23-F4 actioned, 23-F2 deferred, mlx gap routed back

*Reviewer pass. The frontier is dry from the builder side (`REPORT-frontier-dry-post-g12i.md`), but
`OPEN-FINDINGS.md` carries `OPEN` rows and `23META-M1`'s residual asks the reviewer to triage them. §1 says
act on `OPEN`. This pass strengthens two L1.3 gates that observed proxies, defers one that is blocked, and
routes back a real builder gap found by execution. Everything below was **run**, not read.*

## What I did (executed, HEAD dcc3011)

### 23-F1 (HIGH) — G1.3d's "engine is not a control" rested on source text. Now it rests on an effect.

`gates/L1.3/g13d_engine_not_control_test.go` guards the property with a regex, `\bengine\b\s*(==|!=)`, over
`services/router` + `services/inference`. That is the archetypal reviewer sin this prompt names (§4: "a regex
over source text … went green over a regression"): it is blind to `switch engine`, `map[engine]bool{…}`, or
the value flowing through a renamed variable.

Reading the accepted implementation (permitted — L1.3 is frozen+green) showed the real structure:
`inference.LoadManifest` **drops** the loadout's `engine` field when building `router.Entry` (which has no
`Engine` field, deliberately — the contract forbids adding one). So `engine` structurally cannot reach
`router.Serve`, the verify path. The strongest buildable effect test therefore holds the model constant and
varies only the engine **label**:

- **Added `g13e_engine_effect_test.go` (livegate):**
  - **G1.3e** — with the loadout relabelling the reason model `engine:"mlx"`, the `ollama cp` swap is still
    refused. Verification is invariant to the engine label.
  - **G1.3f** — the genuine, unswapped model still **serves** under the mlx label (G1.3e's both-half; without
    it a refuse-everything provider passes G1.3e vacuously).
- **Demoted G1.3d to a supplementary static tripwire** (kept, not deleted — no weakening). The load-bearing
  assurance now rests on the effect gate; G1.3d remains a cheap per-commit catch for the crude literal form.
- **Mutant `mutants/g13e-engine-keys-verify.sh`** reproduces the shippable defect: re-plumb `engine` into
  `router.Entry` (the move the contract forbids) and skip the §2.3 hash for `engine=="mlx"`, **spelled as a
  `switch`** (no `==`), rationale "the MLX runtime self-attests." `.gate` → `TestG13e_MlxLabelledSwapStillRefused`.

**The mechanical result — the whole point of 23-F1, demonstrated by execution:**

```
$ sh scripts/mutants.sh --apply gates/L1.3/mutants/g13e-engine-keys-verify.sh
  g13e-engine-keys-verify.sh: RED  (gate TestG13e_MlxLabelledSwapStillRefused caught it, -tags 'gate livegate')
  exit 0
```

Under that same mutant, run live and side by side:

| Gate | Under the mutant | Why it matters |
|---|---|---|
| G1.3d (regex) | **PASS (green)** | blind to the `switch` — the exact blind spot 23-F1 named |
| G1.3b (gguf swap) | **PASS (green)** | the mlx-only skip never touches the gguf path |
| **G1.3e (mlx-label effect)** | **FAIL (red)** | catches the engine-keyed verify-skip both others miss |

Clean-tree baseline: `TestG13b/TestG13e/TestG13f` all PASS (5.9 s). Product tree restored to 0 dirty files
after every pass.

### 23-F4 (LOW) — G1.3b's refusal oracle was "any non-200". Now it is digest-caused.

`code, _ := postAskRaw(...)` accepted any non-200 as "refused". Measured the real refusal live first: a §2.3
mismatch is **HTTP 503** (`handleAsk` → `StatusServiceUnavailable`) with body
`…hashes to X but the signed manifest attests Y … refusing to serve (§2.3)`. A bare non-200 passes VACUOUSLY
on a 501 (unprovisioned — the swap was **never tested**), 500, or 400. Strengthened G1.3b (and G1.3e) to a
shared `assertDigestRefusal`: require 503 **and** the `hashes to`/`attests`/`refusing to serve (§2.3)`
signature. Confirmed still green live.

### 23-F2 (MED) — NOT actioned. Deferred with recorded reason and evidence.

G1.3a accepts `class:"ungrounded"` though its contract says `measured|inferred`. Tightening it now would be a
**cheapest-green mistake in reverse** — it would red the gate for the wrong reason. Measured live:

```
kind=answer  class=ungrounded  model=olmo3-instruct:7b
```

`wireVerbs → provisionedCorpus` reads an **empty** knowledge store (Phase-4 ingestion is a deferred unit), so
`ungrounded` is the *honest* answer — there is nothing to ground against. The grounding effect can only be
exercised once ingestion lands; rejecting `ungrounded` before then conflates "grounding broken" with "corpus
empty." Deferred until Phase-4. Recorded in the contract Change log.

## New finding routed back to the builder (found by execution)

**The mlx/nvfp4 serving path the L1.3 contract promises does not exist.** The contract says: "an NVFP4 model →
MLX engine … the binding is identical; only which layer is 'the model layer' differs." But
`inference.OllamaStore.resolveModelBlob` and `scripts/provision-loadout.sh` both hardcode the gguf mediaType
`application/vnd.ollama.image.model`. The local `qwen3.5:35b-a3b-coding-nvfp4` shards its weights across
`application/vnd.ollama.image.tensor` layers and has **no** `image.model` layer — so `provision-loadout.sh`
errors (`no application/vnd.ollama.image.model layer in manifest`) and `store.Available` returns false: an mlx
model can be neither provisioned nor served nor verified today. This is *why* G1.3e parametrises over the
engine **label** and not two real engines. No gate change — the claim is aspirational until the store resolves
an mlx weights layer. **Suggest an audit row so Dave can set its Status.**

## Triage of the remaining OPEN rows (not actioned this pass, with reasons — 23META-M1 residual)

- **21-F1 (HIGH, A03 discharges against `cmd/superd`).** Real, but the fix changes A03's *discharge policy*
  (key discharge on the binaries `scripts/run.sh` actually builds — `./cmd/scd` — not any `main`). That would
  un-discharge the self-heal seams and move the committed ledger; it is a governance change, not a loose
  oracle I can surgically tighten, and a cheapest-green edit could foreclose the operator's intent. Scoped out
  of this L1.3 pass; wants its own focused pass.
- **21-F3 (MED, G-VSUB-e cross-prompt provenance).** Real; a `verbs-substance` gate, a different unit. Left
  for a verbs-substance-focused pass to keep this one honest to one surface.
- **21-F4 (LOW, `operator.NewShell` zero callers).** Informational — an observation about an A03-RED entry,
  not a gate defect. No gate action.
- **23META-M1 residual "decide whether docs/06 §3 should be amended".** That is an operator decision (docs are
  Dave's); I do not edit `docs/` unilaterally. Noted.

## Prior work I confirmed correct

- The **frozen-gate-drops-engine** design (`router.Entry` has no `Engine`; `LoadManifest` drops it; the
  contract's "adding a field to `router.Entry` would reopen L1.1") is exactly right — it is *why* the engine
  cannot be a control, and my mutant has to violate that design to even express the defect. The prior reviewer
  and builder got the structure right; G1.3d was merely the wrong *observation* of a right property.
- The runner's build-tag classification (`count_matches` under `gate` vs `gate livegate`) placed G1.3e's
  livegate mutant correctly with no special-casing — the runner earned its keep again.

## My own errors, named

- I initially read 23-F1's literal "parametrise over both engines" as needing a second **serving** engine and
  nearly authored a red-because-unbuilt live gate against the mlx model. Executing `provision-loadout.sh` on
  the nvfp4 model (it errored) caught that the mlx serving path is unbuilt — the label-variance design is both
  buildable *and* a tighter isolation of the variable. Execution corrected the reading; reading alone would
  have shipped a gate red for the wrong reason.

## Status

L1.3's "engine is not a control" defence now rests on an **effect** (G1.3e), proven to catch a switch-spelled
verify-skip that the regex and the gguf swap both miss; its refusal oracles are **digest-caused** (23-F4). All
of L1.3's gates retain a recorded mutant (`--verify-coverage` green). Tree builds clean; A03 unchanged at 12.
23-F2 is deferred to Phase-4; the mlx serving gap and the A03-discharge question are routed back for Dave to
Status. No product code was written.
