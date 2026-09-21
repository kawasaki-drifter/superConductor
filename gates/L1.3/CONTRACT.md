# `gates/L1.3` — LIVE serving: the Ollama engine provider

*Reviewer-authored, frozen. `docs/01-ARCHITECTURE.md` §3 (runtime) and `docs/08-MODEL-BOUNDARY.md` §2 own the
concept. This is the **production** `ModelProvider` — the counterpart to the `//go:build gate` fixture provider
— and it is a **LIVE obligation**: its gate needs real Ollama + real weights and runs under `//go:build
livegate`. Its CI green is necessary and not sufficient (`docs/03-METHOD.md` §4).*

---

## `services/inference` (or wherever `agent.ModelProvider` is satisfied for production)

```go
// The production ModelProvider drives real weights through Ollama's OpenAI-compatible
// endpoint (docs/01 §3). It implements agent.ModelProvider.For(session) -> agent.Model.
//
// It NEVER re-verifies the blob — router.Serve already did (§2.3) and refused otherwise.
// For constructs an Ollama-backed Model for the resolved, already-attested Entry.
func NewOllamaProvider(endpoint string) (agent.ModelProvider, error)
```

## The digest binding for an Ollama-served model — DECIDED (reviewer, this contract)

§2.3 ("tier bound to the weights, not the name") is the platform's most important correction. Making it real
for Ollama, rather than cosmetic:

**The router's `open(name)` resolves an Ollama tag to its WEIGHTS-LAYER BLOB on disk and returns a reader over
it.** Ollama content-addresses every layer as `~/.ollama/models/blobs/sha256-<hex>`; a model's manifest
(`~/.ollama/models/manifests/registry.ollama.ai/library/<name>/<tag>`) lists its layers, and the weights are
the layer whose mediaType is `application/vnd.ollama.image.model`. `Serve` hashes that blob; the loadout
manifest's `Entry.Digest` attests it.

**Why this holds the guarantee rather than faking it:** `ollama cp qwen3.5 olmo3-instruct` — the exact attack
G1.1a exists to catch — writes a *new* Ollama manifest pointing at *different* layer blobs. So `open` resolves
different bytes, the hash breaks, and `Serve` refuses. The tag can lie; the blob cannot.

**Engine is a per-model, measured, recorded property — not a global switch** (`docs/01 §3`):
- `gpt-oss:20b` (T1 reason anchor since 2026-09-20, `docs/00 §6` / `24LINEAGE-P5` — replaces the excluded
  `olmo3-instruct:7b`) → **GGUF**, per the resident `provisioning/loadout.json`'s `engine` field. The prior
  anchor's engine was independently measured (`[MEASURED]`: MLX does not support `Olmo3ForCausalLM`); that
  specific architecture claim is NOT re-asserted for `gpt-oss` here — only the provisioning record's `gguf`
  label is relied on. Weights layer is the GGUF blob.
- an NVFP4 model (e.g. the `qwen3.5-a3b` coder) → **MLX engine**. Weights layer is a different format, still a
  content-addressed blob. The binding is identical; only which layer is "the model layer" differs.

Engine is a provisioning-time property (`gguf` | `mlx`) recorded **in the loadout / read by the provider —
NOT added to `router.Entry`**. Adding a field to `router.Entry` would reopen the frozen L1.1 unit for no
reason: the router verifies the digest and knows nothing about engines; only the provider (`services/inference`)
needs the engine, and it reads it from the loadout. Engine is **descriptive, not a control** — it records what
Ollama will use, chosen by measurement; it does not loosen any gate.

## The gates (all `//go:build livegate`)

| Gate | Observes | Notes |
|---|---|---|
| **G1.3a** | a real grounded answer | Provision `gpt-oss:20b` as `reason-model`; `POST /v1/ask` over a fixture corpus; the terminal envelope is `class: measured|inferred`, every citation resolves, `producer.model` is the served model. **A real model, not the fixture.** |
| **G1.3b** | **the §2.3 swap, on a REAL Ollama model** | `ollama cp` a *different* model onto the reason tag (or point the manifest digest at the wrong blob); `Serve` must **REFUSE**. This is G1.1a proven against real Ollama storage, not a fixture blob. Restore after. |
| **G1.3c** | the honest match | the genuine, unswapped model **serves** (G1.3b's both-half — a provider that refuses everything passes G1.3b vacuously). |
| **G1.3d** | engine recorded, not switched | the manifest's `Engine` for `gpt-oss` is `gguf`; assert the provider does not override it and that `Engine` gates nothing (grep: no `if Engine ==` in a security path). |
| **G1.3m** | **grounding is not a coin flip, observed more than once** | G1.3a's question, corpus and per-observation assertion — **R=3 independent cycles (fresh ingest + fresh boot) × K=3 asks each, all 9 grounded**, with the matrix printed on failure. RED at HEAD by design. |

## Grounding is a property of the DISTRIBUTION, not of one draw — `24GROUND-P2`

*Frozen 2026-08-01 for `OPEN-FINDINGS.md` row `24GROUND-P2` (HIGH, OPEN · REVIEWER, prover pass 68).
`docs/00-PRODUCT.md` §2 (ANSWER) is the invariant; this contract owns only how it is observed.*

`TestG13a` asks one question whose answer is in the ingested corpus and requires
`class ∈ {measured, inferred}` — the 23-F2 tightening, already frozen. **MEASURED by the prover: 5
FAIL in 9, 3 of 6 in complete isolation, `class="ungrounded"` on every failure, with the two
assertions ahead of it — terminal `kind="answer"`, `producer.model` the real olmo3 — never firing.**
The stack was up, the model was serving, the corpus was ingested; what varied is whether the ANSWER
verb did its job. A single green execution of that gate was recorded as *"gates/L1.3 13/13 PASS
live"*.

- **The per-observation assertion is UNCHANGED and is not to be relaxed.** `ungrounded` against a
  non-empty store whose text answers the question means grounding failed. What `24GROUND-P2` adds is
  the number of OBSERVATIONS, never a softer verdict per observation. **A rate below 1 here would
  weaken a frozen assertion under cover of strengthening the sampling** — the widened-control-eats-
  the-narrow-one shape. (G1.3h asserts a rate legitimately: its subject is an admission threshold
  over a fixture SET of different queries. This is one question, asked repeatedly.)
- **Two axes, because the cause is deliberately not assumed.** A *cycle* is a fresh ingest and a
  fresh boot; an *ask* is a fresh question into an already-serving stack. The prover declined to
  diagnose (retrieval threshold? embedding nondeterminism? an ingest→index window `waitStatus` does
  not cover? sampling?) and a gate shaped around one of those would be shaped around a guess. **The
  gate prints the matrix**: rows uniform and differing between rows ⇒ per-cycle; mixed within a row
  ⇒ per-ask. That is a discriminator handed to the builder, not a diagnosis.
- **A broken box is a different finding.** `kind != "answer"` and a producer that is not the real
  model are FIXTURE failures with their own messages. Without that, the first thing this gate would
  do is misreport a stack that never came up as a grounding defect — which is the manual distinction
  the prover had to make nine times.
- **The gate may not be passed by making grounding worse.** A `measured` claim with no citation is a
  hard failure, so a producer that classifies everything `measured` reds it rather than greening it.
- **RED AT HEAD IS THE CORRECT STATE** (`docs/03` §3). At R=3 with the measured ≈50% per-cycle
  failure it reds with probability ≈ 7/8.
- **NOT GATED HERE, and it is the half that let this sit: the INSTRUMENT property.** *A live gate
  whose subject is a sampled model may not be certified from a single execution* is general — every
  "N/N PASS live" in the audit record is a one-sample claim about a distribution — and its home is
  the audit regime (`docs/06` / `PROMPT-PROVE` §3's tripwire index, which already counts EXECUTED
  observations via `--want`), not this unit. G1.3m makes it mechanical for the one property that has
  already cost a HIGH finding; the general rule is recorded as owed and is stated in
  `REVIEW-24RUN-P13-accept.md` §4. **`just gates` is `-tags gate` and cannot run G1.3m at all**, so
  no round observes it — that is the same standing condition as the rest of this unit
  (`justfile`: `unreachable-per-round`) and is not a reason to weaken the gate.

### Mutant owed at acceptance (24GROUND-P2)

| mutant | must red |
|---|---|
| one on **the builder's fix**, whatever makes grounding deterministic — perturbed so that a MINORITY of observations regress | `TestG13m_GroundingIsNotASingleDraw`. **The point of the gate is the repetition, so a mutant that breaks grounding OUTRIGHT does not discharge this**: it reds `G1.3a` too and certifies nothing that `G1.3a` did not already certify. It must be aimed at whatever the fix relies on to hold ACROSS draws |

**And at acceptance the reviewer must read the `-v` output, not the exit code:** a green `G1.3m`
must show three cycles that each completed, because "it did not finish" reading as "it held" is the
class of failure this whole row is about. Livegate mutants are DEFERRED by `--apply-all`, so this
one is certified by hand with `--apply`.

## Provisioning (the operator step the gate needs)

The gate reads the real weights digest from `provisioning/loadout.json` — a **gitignored, per-box** artefact
(a real manifest digest, not exam, so it lives OUTSIDE `gates/`) produced by `scripts/provision-loadout.sh`,
which hashes the resident `~/.ollama/models` manifest bytes for `olmo3-instruct:7b`.

When the loadout is absent, preflight **DERIVES it** by running that same script itself, having first
confirmed `ollama` and `olmo3-instruct:7b` are present. This derives a *real* digest from a *present*
manifest — byte-identical to a hand-provisioned loadout — and still **never synthesises** one: if the
manifest is genuinely absent the script exits non-zero and the gate fails honestly. Deriving-when-present,
rather than printing-the-command-and-failing (the earlier behaviour), is what keeps this livegate REACHABLE
from the prover's throwaway `/tmp` clone — which, cloning only committed files, never carries the gitignored
loadout and so failed every arm at `os.Stat` in ~0.01s, walking the tripwire toward dark (24GROUND-P2 risk,
prover pass 98). The clone shares the box's `~/.ollama`, so the derived digest is the same real one.

## Forbidden

- **No `Serve`-bypass for the LIVE path** — the digest check is not skippable because the model is "real."
- **No `Engine`-keyed security branch.** Engine chooses a runtime; it never chooses whether to verify, screen,
  or which tier something is.
- **The fixture provider (`//go:build gate`) must remain compiled out of the production binary** — that is
  `gates/verbs-substance`'s effect gate, and it stays green independently.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-08-08 | **`preflight` DERIVES the loadout when absent** (`g13_live_serving_test.go`): if `provisioning/loadout.json` is missing, run `scripts/provision-loadout.sh` (after the `ollama`/model checks) and write the result, instead of `t.Fatalf`-ing with the command to run by hand. No assertion, control, boot path, or oracle changed; only the missing-input branch. `go vet -tags 'gate livegate'` clean; verified in a clone that the loadout is derived (digest identical to the box's `15efdc4a…`) and the arm then proceeds to a real serve verdict rather than the fixture failure. | **The livegate was going dark.** The loadout is gitignored per-box provisioning data, so the prover's `/tmp` clone never carried it and all ~10 arms failed at `os.Stat` in 0.01–0.02s (prover pass 98) — a tripwire that only ever fails at its own fixture measures nothing. Deriving from the RESIDENT manifest (shared by any clone on the box) is the operator's exact step and produces the real digest, so it is not the synthesis the fail-with-instructions version rightly forbade — the invariant is preserved (manifest genuinely absent ⇒ honest failure). This does NOT touch grounding: L1.3 stays RED for the real reason (`24GROUND-P2`), now measured instead of masked. |
| 2026-07-28 | **Migrated G1.3e + G1.3b off `bootRealStack` to `bootDirect`** (boot line only; each swap test's `assertDigestRefusal` §2.3 oracle UNCHANGED). **Added G1.3k** (`g13k_serve_probe_failclosed_test.go`, livegate) + its mutant `g13k-drop-serve-probe`: the standing witness that run.sh's step-7b serve probe fails CLOSED for a non-serveable caller loadout. No other gate changed; G1.3c/f (genuine → serve → probe 200 → banner) stay on `bootRealStack`. | **OPEN-FINDINGS 24LOADOUT-P3** (prover round 7, `bd2acdc`, RUN on box). The 24LOADOUT-P2 fix (b) (`2b6293a`) made run.sh's step-7b **kill scd + `rm -rf .run` + exit 1** when a HONOURED caller loadout 503s — exactly the state G1.3e/G1.3b's swaps reach (genuine digest, tag→other weights, §2.3 refusal is their oracle). So `bootRealStack` `t.Fatalf`s on the non-zero `just run` **before** either gate reaches its refusal oracle: a DEAD observer, RED in BOTH product states (sound→503→die→red-wrong-reason; broken→200→banner→postAsk 200→red-right-reason), which a naive "green it" fix would mask permanently (the P1 hazard). `bootDirect` (the pattern G1.3j's control already uses) hands the swap to scd itself, so each gate observes the serve-time 503 directly; `router.Serve` is unchanged, so `assertDigestRefusal` is unchanged — only the boot path moves. Product re-proven HOLDS by the prover (direct-boot `/v1/ask` → 503 §2.3). But migrating G1.3e/b off `just run` leaves run.sh's step-7b probe (the P2 fix) with NO livegate witness — a re-drop (the 867a6ea rewrite class that also dropped SC_LOADOUT/SCD_BUILD_TAGS) would red nothing. **G1.3k** is that witness: it boots `just run` RAW (not `bootRealStack`, which fatals on the non-zero exit that is this gate's PASS) with a non-serveable swap and reds if the launcher reports up (exit 0 / green banner / surviving `.run/address`); its control boots a genuine loadout and asserts it DOES report up (localises the main observer's PASS to the probe, not to a broken run.sh). G1.3k also pins the **503-status coupling** (builder HOLE 4) as an EFFECT — the only way it fails closed is step-7b seeing HTTP 503, so a future 200-then-SSE-error refusal reds it — so no separate source-text gate is authored (that would be the docs/04 regex antipattern; and the fixture scd path cannot produce a §2.3 refusal without a product-code knob the reviewer may not add). Mutant `g13k-drop-serve-probe` defangs step-7b's 503 case so the banner prints over a 503-box (the P2 lie), redding only the main observer; the control (200 case untouched) stays green. Adding a gate + migrating two frozen ones is legitimate here: the hole was exposed by an out-of-loop pass and recorded per `docs/06` §3. Certified live (`--apply`) — see REVIEW-24LOADOUT-P3. |
| 2026-07-28 | **Added G1.3j** (`g13j_boot_seam_loadout_test.go`, livegate): a BOOT-SEAM observer — `just run` must serve the CALLER-supplied `SC_LOADOUT`, not a self-provisioned default — plus its direct-boot non-vacuity control. No existing gate changed. | **OPEN-FINDINGS 24LOADOUT-P1** (prover round 5, `f86de7b`). `scripts/run.sh` unconditionally re-provisions its own olmo3 loadout and launches scd with `SC_LOADOUT` set to THAT, discarding the caller's — so every L1.3 swap/label livegate (G1.3b/e/f) boots through `just run` (`bootRealStack`) and NEVER receives the loadout it hands in: G1.3e reds for the wrong reason (200 vs 503 on the default, not the swap), G1.3f greens vacuously. The boot seam itself — "does `just run` serve the loadout the caller handed it?" — had NO observer; the swap gates observe §2.3 verification and are fooled by the delivery break upstream of them. G1.3j observes the delivery EFFECT (served `producer.model`, decoupled from the §2.3 decision so it cannot red for the wrong reason) and reds against current run.sh; its `_control` boots the same sentinel loadout DIRECTLY into scd and serves under the sentinel identity, localising the defect to run.sh, not the product. **RED-against-run.sh / GREEN-direct verified by execution on box** (REVIEW-24LOADOUT-P1). Fix (a) — run.sh self-provision only when `SC_LOADOUT` unset — is the builder's; G1.3j is the standing observer so a future re-drop (the 867a6ea rewrite class that also dropped SCD_BUILD_TAGS, restored 88413f0) reds a gate. Adding a gate to a frozen unit is legitimate here: the boot-seam hole was exposed by an out-of-loop pass and recorded per `docs/06` §3. |
| 2026-07-23 | **Corrected stale prose in `preflight`'s missing-loadout message** (`g13_live_serving_test.go`): "the digest must be the REAL weights blob … it finds the model-layer blob for the tag and records its sha256" → "the REAL manifest identity … it hashes the tag's MANIFEST FILE bytes — the artefact identity, a Merkle root over every blob digest (§2.3)". **No assertion changed** (verified `go vet -tags 'gate livegate'`). | **STORE F2 (2cd0817), builder HOLE 2.** The §2.3 DECISION moved the loadout pin from the single model-layer blob's sha256 to the MANIFEST FILE digest; the builder re-pinned `provision-loadout.sh` accordingly, but this frozen operator-facing instruction still described the old model-blob pin. An operator following it verbatim would reason about the wrong artefact — and worse, the message is printed at the exact moment they must generate the loadout. Prose-only alignment with the shipped semantics; the gate LOGIC (G1.3b swap→refuse, G1.3c genuine→serve) already holds under manifest-digest pinning because a swap rewrites the manifest and a genuine load leaves it unchanged. Correcting a lie in a frozen gate is the reviewer's channel; recorded here per `docs/06` §3. |
| 2026-07-23 | **Added G1.3e/G1.3f** (`g13e_engine_effect_test.go`, livegate) and **demoted G1.3d to a supplementary static tripwire** (kept, not deleted). | **OPEN-FINDINGS 23-F1.** G1.3d guarded "engine is not a control" with a source-text regex (`\bengine\b\s*(==\|!=)`) — blind to `switch engine`/`map[engine]`/renamed-var, so the T3 verify-skip defence rested on spelling. G1.3e observes the EFFECT: it varies the engine LABEL in the loadout (mlx vs the shipped gguf) and asserts §2.3 verification is invariant — a swap is refused and the honest artefact serves whatever the loadout calls the engine. Mutant `g13e-engine-keys-verify` re-plumbs engine into `router.Entry` (a move THIS contract forbids) and skips verify for mlx via a `switch` (no `==`): G1.3d and G1.3b stay GREEN (verified), only G1.3e reds. The load-bearing "engine is not a control" assurance now rests on an effect; G1.3d remains a cheap per-commit tripwire for the crude literal form. |
| 2026-07-23 | **Strengthened G1.3b's refusal oracle** from "any non-200" to "503 + §2.3 mismatch signature" (shared `assertDigestRefusal`). | **OPEN-FINDINGS 23-F4.** A bare non-200 passes VACUOUSLY on a 501 (unprovisioned — the swap was never tested), 500, or 400. A §2.3 artefact mismatch is a 503 (`handleAsk` → `StatusServiceUnavailable`) whose body carries `hashes to X but … attests Y … refusing to serve (§2.3)`. Observed the exact shape live before tightening. |
| 2026-07-23 | **G1.3a NOT tightened** (23-F2 accept-`ungrounded` deferred). | **OPEN-FINDINGS 23-F2 is coupled to unbuilt Phase-4 ingestion.** `wireVerbs`→`provisionedCorpus` reads an EMPTY knowledge store today, so `/v1/ask` returns `ungrounded` *honestly* — measured live: `class=ungrounded, model=olmo3-instruct:7b`. Rejecting `ungrounded` now would red G1.3a for the corpus-empty reason, conflating "grounding broken" with "nothing to ground against". The grounding effect can only be exercised once ingestion lands; the tightening waits for it. |
| 2026-07-23 | **Contract claim flagged as unbuilt:** "an NVFP4 model → MLX engine … the binding is identical; only which layer is 'the model layer' differs." | Routed back to the builder (`REVIEW-L1.3-audit.md`). `inference.OllamaStore.resolveModelBlob` and `scripts/provision-loadout.sh` hardcode the gguf `application/vnd.ollama.image.model` mediaType; an nvfp4 model (weights sharded across `image.tensor` layers) resolves to no blob → `Available==false` → cannot be served or verified. The mlx SERVING path does not exist yet, which is why G1.3e parametrises over the engine LABEL, not two real engines. No gate change; the claim is aspirational until the store resolves an mlx weights layer. |
| 2026-08-01 | **Added G1.3m** (`g13m_grounding_is_not_a_single_draw_test.go`, livegate): G1.3a's question, corpus and per-observation assertion, observed over **3 independent cycles × 3 asks**, all 9 required grounded, matrix printed on failure. **No existing gate changed — G1.3a is untouched and stays the single-draw observer.** | **OPEN-FINDINGS `24GROUND-P2`** (HIGH, prover pass 68, `58763342`). `TestG13a` returns `class="ungrounded"` against a corpus containing the answer, **5 runs in 9 — 3 of 6 in complete isolation, so neither load nor ordering** — while its two preceding assertions (terminal `kind="answer"`, real `olmo3` producer) never fire: the stack is up, the model is serving, the corpus is ingested, and what varies is whether the ANSWER verb grounds. **The gate was not blind; it fired. What failed was the READING** — one green execution recorded as *"13/13 PASS live"*, which for a gate whose subject is a sampled model is the difference between evidence and a lucky draw, and nothing in the regime required a second execution. Adding a gate to a frozen unit is legitimate here for the reason the two 24LOADOUT rows above give: the hole was exposed by an out-of-loop pass and is recorded per `docs/06` §3. The per-observation assertion is deliberately IDENTICAL to G1.3a's frozen one — only the number of observations changes — and the cause is deliberately NOT assumed, which is why the gate varies both the cycle and the ask and prints the matrix instead of picking a hypothesis. **RED at HEAD is the correct state** (`docs/03` §3, gate precedes fix). Owed mutant and the acceptance rule for it are in the section above. |
| 2026-08-01 | **`G1.3m`'s failure MESSAGE amended — the discriminator gains a THIRD branch, and the first two are marked measured-and-refuted.** No assertion, fixture, control or boot path changed; the gate observes exactly what it observed. **The owed mutant is NOT discharged this round and CANNOT BE**: the rule above requires a mutant that takes `TestG13m` RED for a MINORITY of observations, and `G1.3m` is RED at HEAD (3/9) — a mutant must take a GREEN gate to RED or it certifies nothing, and livegate mutants are DEFERRED by `--apply-all` besides. It stays owed until the fix lands and the gate is green **read from `-v` output, not from an exit code**. | Builder correction offered in `REPORT-24GROUND-P2-builder.md` §8 and **landed because measurement refuted my text, not because the builder argued well**. The contract said mixed-within-a-row ⇒ *"sampling, or a retrieval threshold on a knife edge"*. **Both refuted: `store.Retrieve` 12/12 identical; the engine deterministic at `temperature: 0`, 24/24 uniform with the prompt bytes held.** The actual cause is a third thing neither phrase covers — `guard.Spotlight` mints a fresh 128-bit CSPRNG fence token PER CALL, so every `/v1/ask` is a different prompt (dose-response: 5 tokens ≈50% mixed · 1 token 12/12 · 0 tokens 12/12). A shortlist that has been measured is worth more than one that was reasoned, and leaving two refuted branches in the message would send the next round down them. See `REVIEW-24GROUND-P2-24GROUND-P3.md` §4. |
| 2026-09-20 | **L1.3 LIVE reason-model anchor swapped `olmo3-instruct:7b` → `gpt-oss:20b`** across every gate that provisions or asserts it (G1.3a/b/d/e/k/m, `preflight`'s derive-on-absent branch, `helpers_test.go` comment). No oracle, boot path, or control changed — only the fixture model name and the `producer.model` substring each gate matches against. Engine unchanged (`gguf` both before and after, per the resident `provisioning/loadout.json`); `G1.3j`'s `runSelfProvisionedDefault` constant and its mutant `g13j-force-self-provision.sh` are DELIBERATELY NOT changed — they observe `scripts/run.sh`'s own self-provisioned default (still `olmo3-instruct:7b` at this commit), a fact about run.sh's current behaviour, not about which model this unit's gates require as the served artefact; re-pointing run.sh's default is separate builder work, tracked in `OPEN-FINDINGS.md` `24LINEAGE-P5`. | `docs/00-PRODUCT.md` §6 (2026-09-20, operator-ruled, D-5): the full-lineage rule reaches post-training teachers; Olmo 3's SFT/DPO teachers are Chinese-origin (QwQ-32B, DeepSeek-R1, Qwen3), so the Olmo family is EXCLUDED lineage. `OPEN-FINDINGS.md` `24LINEAGE-P5` item (2) names this unit's fixture explicitly as cascade work. `gpt-oss:20b` is already the shipped T1 reason model in `provisioning/loadout.json`/`ops/loadout-champion-merged.json` and is resident on this box (`ollama list`; `ollama show gpt-oss:20b` confirms `gguf`-compatible weights, matching the loadout's `engine: "gguf"`), so this closes a real drift, not just a policy one: `preflight` already reads the (already-migrated) `provisioning/loadout.json` when present, so at HEAD, before this fix, G1.3a/m's `producer.model` assertion (`Contains(..., "olmo3")`) was checking for a substring the actually-served model (`gpt-oss:20b`) would never contain — this correction is required for the gate to observe the real artefact again, independent of the lineage motive. **Re-run live this round** (`go test -tags 'gate livegate' -run TestG13a\|TestG13m`): `producer.model` now correctly reads `gpt-oss:20b` (my fix is mechanically sound) — but doing so unmasked a severe LIVE finding, recorded as its own row immediately below. |
| 2026-09-20 | **No gate/fixture/oracle change this row — a MEASUREMENT, recorded because it was produced by re-running G1.3a/G1.3m live immediately after the row above, and belongs in this unit's own history per `docs/06` §3.** `TestG13a` alone: 2/2 runs `class="ungrounded"`. `TestG13m` (3 cycles × 3 asks): **9/9 UNGROUNDED, uniform across every cycle and every ask** — `kind="answer"` and `producer.model` contains `"gpt-oss"` fired clean in all 9 (the stack was up, the real `gpt-oss:20b` served, the corpus was ingested), so this is not the masked-oracle failure the row above fixed; it is the grounding property itself failing, on the model this repo's own `provisioning/loadout.json` already ships as the T1 reason anchor. G1.3m's accepted tolerance is ≤1 of 9 (`OPERATOR OVERRIDE 2026-08-11`, ~1/20-draw band measured against `olmo3-instruct:7b`); 9/9 is far outside it and uniform-not-mixed (row-uniform in the gate's own discriminator), which per the gate's own reading rule points PER-CYCLE (an ingest/index window, or provisioning), not PER-ASK (sampling/fence-token) — the opposite shape from the 2026-08-01 finding. **Not diagnosed here — measuring the cause is prover/builder work, and a reviewer gate must not be shaped around a guess.** Flagged in `REVIEW-r170` and `ops/conductor/DECISIONS-PENDING.md` as urgent: this is the platform's central invariant (`docs/00` §2) apparently failing 100% of the time on the model already serving in the shipped default configuration, discovered only because the gate's own producer-identity check had been silently checking the wrong model name since the champion-loadout migration. |
| 2026-09-20 | **`G1.3j`'s `runSelfProvisionedDefault` constant re-pointed `"olmo3-instruct:7b"` → `"gpt-oss:20b"`** (`g13j_boot_seam_loadout_test.go`), with its adjacent comment's stale line numbers (`run.sh:33`/`:96-98`) corrected to current (`run.sh:31`/`:170`). No oracle, assertion, boot path, or control changed. This is exactly the edit the row above (2026-09-20, first row) named as DELIBERATELY deferred, and its own stated trigger has now occurred: builder commit `9f81f80b1` re-pointed `scripts/run.sh:31`'s hardcoded self-provisioned default off Olmo onto `gpt-oss:20b`, so the constant — which exists to observe THAT fact, not to state a policy — went stale the moment that commit landed. | `TODO-24LINEAGE-P5-builder.md` round 2 HOLE (builder, `gates/` out of scope for that lane): traced that neither `TestG13j_JustRunHonorsCallerLoadout`'s pass/fail (an equality comparison, not a literal-value check) nor `mutants/g13j-force-self-provision.sh` (anchors on the step-3 `if`/assignment text, never the model name — reviewer re-verified this reading directly against the mutant script before editing) depended on the stale string; only the FAILED-case message's specificity and `sentinelLoadout`'s `ollama cp` source model were affected — `ollama cp gpt-oss:20b sc-live-loadout:sentinel` now copies the actually-resident, lineage-clean reason weights, where before it named a derostered model that may not even be present on a box that has completed `24LINEAGE-P5`'s weight-pull step. `24LINEAGE-P5` item (2) closed by this row (the `gates/L1.3` half at `REVIEW-r170`; the `run.sh` + `generator_challenger_test.go` half at `9f81f80b1`; this constant is the last piece of item (2)'s cascade). |
| 2026-09-21 | **No gate/fixture/oracle change this row — a MEASUREMENT, re-running `TestG13a`/`TestG13m` live at HEAD `0ebfd646f`, the first re-run since the 9/9-ungrounded row above.** Between that row and this one, the reviewer landed two gate-first fixes on `D-13`/`D-14`'s own directive: `gates/grounding-scope-baseline` (`SBL-1`, `REVIEW-r174`) and `gates/grounding-scope-baseline-fronted` (`SBLF-1`, `REVIEW-r178`), each carving a baseline/reference-condition-qualifier exemption into condition (6)'s (`dropsScopeAdjunct`/`dropsFrontedAdjunct`) exceptional-condition refusal. Re-run **`TestG13a`: 2/2 `class ∈ {measured, inferred}`** (first attempt failed at boot — `.run/address` raced a leftover mission-scratch-device mount from a prior session per `docs/00`'s BOOT SWEEP note, not a grounding failure; `just run-stop` + a clean retry served in 21s). **`TestG13m`: 9/9 grounded, 3/3 cycles, matrix clean** — the identical R=3×K=3 regime the 9/9-ungrounded row used, not a single lucky draw (`24GROUND-P2`'s own lesson, applied here on purpose). **Causally isolated, not merely correlated**: a disposable in-package probe (`api/grounding`, run and deleted, `git status --short` confirms no trace) called the real exported `ChunkBacksClaim` directly on `D-11`/`D-12`/`D-13`'s own traced pair — chunk `"The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load."`, claim `"The nominal pressure of the primary coolant loop is 47.3 bar."` — and got `true`, where the 2026-09-20 row's hand-trace got `false` from condition (6)'s pre-`SBL`/`SBLF` refusal. **`24GROUND-P36`/`24GROUND-P37`'s live symptom is resolved by the fix the D-13/D-14 arc already built and accepted** — no new code this row, only the measurement confirming what those two units' own acceptance rounds predicted but never re-checked end-to-end against the L1.3 livegate that originally surfaced it. Full integrity sweep clean: `citations.sh --check` violations=0 (cited=361 resolving=356); `lineage.sh --check` violations=0 (files=388); `TestG09` ok; `just tripwire` deterministic subset GREEN. | `OPEN-FINDINGS.md` `24GROUND-P36`/`24GROUND-P37` (HIGH, `D-11`/`D-13` — "still the single highest-priority item in the tree"). Recorded here because `docs/06` §3 makes this table the history for this unit's own livegate results, same as the two 2026-09-20 rows above; the `OPEN-FINDINGS.md` Status-cell closure (delegated, `24CONF-P18`/`D-16`'s authority) is a separate edit, made alongside this one, not instead of it. |
