# superConductor — Architecture

**Status: IMMUTABLE.** Subordinate to `00-PRODUCT.md`. Changes land in §9 with a reason.

*Derived from the v1 master spec (78,551 bytes, written 2026-07-02→07 before any code, **four lines changed in
ten days** — it was right), corrected against what a year's-worth-of-fortnight actually proved deliverable.
The corrections are marked **[MEASURED]** and are the only reason this is not a copy.*

---

## 0. Framing — four constraints

1. **64 GB is the ceiling of the M5 Pro tier** (307 GB/s; only the M5 Max reaches 128 GB / 614 GB/s). On a
   bandwidth-limited unified-memory machine, generation speed ≈ `bandwidth ÷ bytes-read-per-token`. So the
   strategy is **a portfolio of efficient specialists, not one giant dense model.**
2. **Model origin is a governed feature** — provenance collapses to a trust tier; the router is origin-aware.
   Air-gapping neutralises "phones home"; the residual risks (embedded behaviour, poisoning) are handled by
   local eval plus routing policy.
3. **"AI that fixes itself" is bounded.** RAG ingests untrusted documents; a poisoned document must not reach
   a privileged agent. The model **diagnoses and selects** from allow-listed deterministic playbooks. Recovery
   is **roll-back-to-known-good**, never repair-in-place.
4. **Single unit on day one.** Provision while briefly online, then run dark.

## 1. The hardware budget — three engines, three loads

**The line that governs every placement decision:** *decode on the Media Engine, LLM on the GPU/MLX,
perception and ASR on the ANE.*

| Allocation | Budget |
|---|---|
| macOS + app + working set | ~12–14 GB — don't starve the OS; swap kills appliance reliability |
| Always-resident tier | ~5–7 GB — router, guardrail model, embedder, reranker, ASR, injection screener |
| Primary reasoning model | ~8–16 GB (14–27B @ 4-bit) |
| Hot-swap specialist slot | ~10–15 GB — coding, loaded on demand |
| KV cache / long-context headroom | remainder — quantize the KV cache |

**This is a router-enforced budget, not a guess.** The loadout assembler checks the resident set against the
ceiling **at provisioning time** — online, where a too-heavy loadout is cheap to fix — and refuses rather than
discovering the overflow in the field. *"Always resident" accretes*; it is gated as a budget precisely so it
cannot silently drift.

> **[MEASURED] The GPU is the scarce resource and the LLM owns it.** Everything that can be moved off the GPU
> must be. This is why ASR belongs on the ANE and why v1's CV path — which could not convert to ANE and
> therefore contended with the reason model — is absent from v2 on resource grounds as well as scope.

## 2. Model portfolio, tiers, routing

### 2.1 Trust tiers *(a starting scheme — procurement defines the final rules)*
- **T1 — open-verified.** Open weights, open data lineage, permissive licence, locally evaluated.
- **T2 — domestic/allied.** Trusted vendor, reviewed.
- **T3 — foreign-reviewed.** Strongest available for a task; **structurally constrained** (§6).

### 2.2 Capabilities — the canonical vocabulary
`reason` · `code` · `embed` · `rerank` · `guard` · `asr`

> **[MEASURED]** v1's vocabulary also carried `vision`, `track`, `geo`, `ocr`. **Removed** — those are pack
> concerns (`00-PRODUCT.md` §4). `asr` stays as an **input modality** (push-to-talk on Ask), not perception.

### 2.2a The portfolio — the actual roster

*Named, because "a T1 reasoning model" is not something a builder can provision. Exact variants are a
**provisioning-time pick confirmed against what is current and MLX/GGUF-available** — the architectural
requirement is the shape, not the string.*

| Capability | Choice | Tier | Notes |
|---|---|---|---|
| **`reason`** (primary) | **gpt-oss-20B** (Apache, MoE **~3.6B active**, MXFP4-native, ~13 GB) benchmarked against **Gemma 4 27/31B** | T2 | §0's thesis applies to the primary slot: **small-active-parameter MoE first** on a bandwidth-limited box. |
| **`reason`** (T1 anchor) | **Olmo 3 / Olmo 3-Instruct** | **T1** | The auditability anchor — open weights *and* open data lineage. **[MEASURED] Serve as GGUF: the MLX engine does not support `Olmo3ForCausalLM`. Bind to Instruct, never Think.** The 7B measured **100% faithful, 0 fabrications over 6 reports, ~60 tok/s**; the 32B's GGUF conversion is a **deterministic converter defect**, so the 7B is the operative model and the 32B is a quality upgrade, never a correctness prerequisite. |
| **`code`** | **Qwen3-Coder-30B-A3B** (Apache, 30.5B total / **3.3B active**, ~18–20 GB @ 4-bit, 256K ctx, GGUF **and** MLX) | **T3** | Where origin-as-a-feature pays off: the strongest open coders are T3, and most (DeepSeek V4, GLM-5.x, Kimi K2.x) are **400B–1T-class and will never fit this box** — listing them muddies a spec whose premise is the memory budget. **Sandboxed per policy; never a privileged path.** Fallbacks: Devstral 24B, Granite Code (both T2). |
| **`embed`** | **Nomic Embed Text v2** (MoE, multilingual; the primary) / Arctic Embed / Granite Embedding | T2 | Always resident. **[MEASURED 2026-07 model review]** v2 is a same-family drop-in over v1: MoE embeddings, ~5× CPU throughput, ~100-language. (Qwen3-Embedding-8B is stronger open-SOTA but 8B-resident and T3 — only if retrieval quality becomes the bottleneck.) |
| **`rerank`** | mxbai-rerank | T2 | Always resident. Cross-encoder on the ~50-candidate shortlist only. |
| **`guard`** | Granite Guardian / ShieldGemma / Llama Guard | T2 | Always resident. |
| **`asr`** | **Parakeet-TDT-0.6B v3** (~25 European languages) | T3 | **Always resident, ANE. [MEASURED] Run via Core ML/ANE ONLY — never raw MLX/Python bindings**, which are the wrong runtime for this model on Apple Silicon and measurably worse than Whisper in that configuration. A named exception to the MLX-everywhere default. |
| **`asr`** (fallback) | **Whisper large-v3-turbo** (MIT) | T2 | Hot-loadable, for languages outside Parakeet's coverage. Deployment geography isn't fixed, so **language breadth is a capability, not a contingency.** |

**Ingestion uses Whisper, not Parakeet** — deliberately. That is provisioning-time batch transcription of
corpus audio where **language breadth beats latency**; it is not the ANE-bound live-ASR decision above (§7).

**No vision model.** v1 carried FastVLM/Gemma-multimodal for a live-frame "describe this feed" query that no
longer exists.

### 2.3 The tier is bound to the weights, not the name
**Hash-verify the model blob at load** against a loadout-manifest entry carrying tier/origin/licence.
Mismatch ⇒ **fail closed**.

> **[MEASURED] This is the single most important correction v1 produced.** Its tier was bound to an Ollama
> *tag*: `ollama cp qwen3.5:35b olmo3-instruct:32b` made the router serve a T3 foreign model while stamping
> **T1 / AI2 (US) / Apache-2.0** on the provenance footer — confidently, and falsely. *Verify the artefact,
> never the name that points at it.* This principle recurs everywhere below; where you see it, it is this.

> **[DECISION 2026-07-23 — the artefact is the manifest, and every blob it names.]** §2.3 above says
> hash-verify the model **blob** — singular, which is true only of the GGUF layout, where one
> `application/vnd.ollama.image.model` layer holds the weights. An MLX/NVFP4 artefact has no such layer: it
> shards across hundreds of `application/vnd.ollama.image.tensor` layers. `services/inference`'s resolver
> matched the singular case only, so **every MLX artefact resolved to `Available()==false` and was silently
> unselectable** — measured on the live store (`AUDIT-FINDINGS-2026-07-23-STORE.md` F1). Since Ollama 0.30
> (13 May 2026) MLX is the **default** Apple Silicon engine, so a GGUF-only resolver pinned the box to the
> llama.cpp path and quietly negated §1's *"LLM on the GPU/MLX."*
>
> **The rule, generalised.** The loadout pins the **manifest's own digest**, which transitively commits to the
> complete layer-digest list — a manifest digest is a Merkle root over its layers. At load: **(1)** the
> manifest must hash to the pinned digest; **(2)** every layer the manifest names must be present and must
> hash to the digest the manifest states. Any mismatch, missing blob, or unparseable manifest ⇒ **fail
> closed**. The single-blob GGUF case is the degenerate one-layer instance of the same rule, so there is
> **one** verification path with **no branch on engine or format** — which is what keeps G1.3e's engine-label
> invariance true by construction rather than by discipline.
>
> **Implementation constraint — a trap, not a suggestion.** `Available()` is the router's *performance*
> oracle and is consulted per routing decision; it must stay **cheap** (manifest parses, named blobs present).
> **Verification is a load-time act, never an availability act.** Hashing tens of GB inside `Available()`
> would put a full-artefact hash on every routing decision.
>
> **Left to measurement, deliberately not pre-decided.** Full verification hashes the whole artefact (~21 GB
> for the NVFP4 coder) on each swap. Whether that fits the §1 hot-swap budget is a **[MEASURED]** question for
> the builder, not a number to fix here. If it does not fit, the honest options are provisioning-time
> verification with a load-time manifest check, or a documented weaker posture — **neither is pre-authorised**.
> Taking either without the measurement and a recorded decision would be the cheapest-green path through the
> one defence this section exists to provide.

> **[MEASURED 2026-07-23 — the per-blob cost, and the decision it settles.]** `VerifyArtefact` timed on the
> box against the live Ollama store (cold blobs; SHA-256 over every layer the manifest names):
>
> | Artefact | On disk | `VerifyArtefact` | Throughput | Ollama `load_duration` |
> |---|---|---|---|---|
> | `olmo3-instruct:7b` | 4.16 GB | 1.48 s | 2.81 GB/s | 0.09 s *(warm — already resident)* |
> | `qwen3:14b` | 8.64 GB | 3.42 s | 2.53 GB/s | — |
> | `qwen3.5:35b-a3b-coding-nvfp4` | 20.40 GB | **8.95 s** | 2.28 GB/s | **4.63 s** *(genuine cold load)* |
>
> So on the worst case — the hot-swap coder — serial verification costs **~9 s against a ~4.6 s load**, i.e. it
> roughly **triples** swap latency (4.6 s → 13.6 s). Throughput of ~2.3 GB/s against an SSD that reads far
> faster indicates the cost is **CPU-bound on SHA-256, single-threaded**, and an MLX artefact is hundreds of
> *independent* blobs — embarrassingly parallel. Parallel hashing should bring this to a fraction of load time.
>
> **[DECISION 2026-07-23 — verify at load, not at provisioning.]** The provisioning-time option is rejected on
> the merits, not on cost: step (2) exists to detect a blob **altered in place after provisioning**, and a
> check that runs only at provisioning cannot see that by construction. It is not a cheaper approximation of
> the property — it is a different and much weaker one. `VerifyArtefact` is therefore to be **wired into the
> load path**, parallelised across blobs, and **re-measured**; if the parallel figure still cannot fit
> alongside a swap, that reopens this decision *with the new number attached*. Serial 9 s is the ceiling, not
> the expected cost.
>
> **Blocking defect, found by taking this measurement (`23STORE-F4`).** `VerifyArtefact` compares
> `"sha256:" + hash` while `scripts/provision-loadout.sh` emits **bare hex** and `router.Serve` compares bare
> hex. The function would fail closed on **every** real loadout the moment it is wired. Its gates pass because
> they mint their own pinned value in the prefixed form — the gate agrees with the implementation and both
> disagree with the rest of the system. Fix the format before wiring, or the wiring reads as a regression.

> **[DECISION 2026-07-23 (H1) — verification is TWO-TIER, because there is no load event to hook.]** The
> preceding decision said "wire `VerifyArtefact` into the load path." **There is no load path.** `scd`'s chain
> is `bind()` → `Serve()` → `For()`, all **per-request**, and Ollama's residency is opaque to us — it loads and
> evicts on its own `keep_alive` schedule and tells `scd` nothing. "Verify at load" had no *load* to attach to;
> the builder found this by tracing the actual call chain, and it is a real hole in the decision above, not a
> refusal to implement it.
>
> Re-derived from the threat rather than the cost, the property splits cleanly in two:
> - **Manifest binding — CONTINUOUS, already shipped.** `router.Serve` hashes the manifest stream and compares
>   it to the loadout pin on **every request**. Tier-laundering — the `ollama cp` attack §2.3 exists for — is
>   therefore *already* defended continuously. Nothing about H1 weakens this.
> - **Blob-content verification — ONCE PER PROCESS.** `VerifyArtefact` runs on first use of a
>   `(tag, manifest-digest)` pair and the result is cached for the process lifetime; a `superd` restart
>   re-verifies. Cost across the provisioned set is ~14 s serial and parallelises across independent blobs.
>
> **The residual, stated rather than buried:** a blob altered **in place during a single process lifetime** is
> not detected. This is accepted because it presupposes filesystem write access to the Ollama store — an
> attacker who has that can equally patch the `scd` binary, so the marginal defence is near zero. The value
> blob verification actually delivers is **corruption** detection: bit rot, a partial write, a failed pull.
> Naming that honestly is the point; a continuous per-request blob hash would cost ~9 s per request to buy a
> threat model that the binary itself does not survive.
>
> **Revival condition:** if `scd` ever takes ownership of residency — preloading and evicting through Ollama's
> `keep_alive` rather than delegating — that creates a genuine load event, and blob verification should move
> onto it. That change would also make the §1 "hot-swap specialist slot" a **runtime-managed** slot rather than
> the provisioning-time budget concept it is today, which is the more architecturally honest end state and a
> considerably larger change than this one. Recorded so it is a choice later, not a discovery.
>
> **Trap for whoever wires this (`23STORE-F5`).** `Resolve()` returns `Artefact.ManifestDigest` as
> `"sha256:"+hash` (`:132`) while `VerifyArtefact` compares **bare hex** (`:151`). Passing
> `store.Resolve(tag).ManifestDigest` straight into `VerifyArtefact` fails closed on every model — `23STORE-F4`
> reintroduced through a different door, one call away, in the same file.

> **[DECISION 2026-08-10 (H1-SCOPE) — the writer of a mission's LIVE decrypted scratch is OUT of scope for
> confidentiality and integrity; non-adversarial availability stays IN.]** H1 above declined to defend a blob
> altered in place, because *"an attacker who has [filesystem write access] can equally patch the `scd` binary,
> so the marginal defence is near zero."* That reasoning is **ratified and generalised here** to settle a drift
> the falsifier found and reported against itself (`AUDIT-FINDINGS-2026-08-10-PROVER104.md` §2, the §4b
> self-check): the `gates/corpus-*` and `gates/seal-*` family had accreted five gated units defending an
> adversary with **write access to the LIVE mission's decrypted RAM scratch — no key, no DEK, no decryption** —
> the same adversary H1 declined, one store over. A writer of the decrypted scratch of a serving mission can
> equally patch `scd`; a per-read or per-request integrity check bought against him is the ~9 s-per-request
> trade H1 already refused, for a boundary this architecture does not claim.
>
> **The boundary, stated so a gate can be tested against it:**
> - **OUT of scope — do NOT gate:** confidentiality or integrity harm (forgery, selection, tier-laundering,
>   in-place tamper) reachable ONLY by a writer of the live decrypted scratch. `docs/00` §3's capture response
>   is passive by design; the running box's decrypted RAM is not a boundary it defends.
> - **IN scope — gate:** **(a)** the **poisoned artefact** — a hostile provisioning corpus/store promoted
>   through the front door (`ReopenCorpus`), no live box, no key — `docs/00` §3, *"a poisoned document is an
>   attack, not a use case"*; **(b)** **availability failures reachable WITHOUT an adversary** — a full disk,
>   bit rot, a partial write, an idle handle held across shutdown — `docs/00` §3, *"an unattended appliance
>   that can destroy its own data on a misread signal is a worse failure than capture."* H1's marginal-defence
>   logic does NOT reach these: a full disk is not an attacker who can patch `scd`.
>
> **The test a new gate must pass (`docs/06` §0 partner, and the anchor the §4b drift-check compares against):**
> every arm names the `docs/00` sentence it serves AND its reach. An arm whose only reach is a writer of the
> live decrypted scratch doing confidentiality/integrity harm is out of scope and is not gated. Sibling ruling
> to `24INTENT-Q6`. Consequences for the open `24SPILL` corpus/seal family are partitioned in
> `RULING-H1-SCOPE-2026-08-10.md` by each finding's OWN reach label.

> **[MEASURED — prior-version hardware evidence ported 2026-07-25.]** The L2.3 SE seal is **not green-field**.
> superConductor v2 (`~/code/ai-root/v2 - depreciated`, commit `fdd72c1`) proved on M5-class hardware, with
> committed raw run output (`docs/loadout-artifacts/se-hardware-runs/se-persistent-d3.txt`,
> `se-ephemeral-batched.txt`), the full crypto-shred lifecycle of a `kSecAttrTokenIDSecureEnclave` key:
> create non-extractable + in-Enclave (no `errSecMissingEntitlement`) → find & sign **from a fresh process**
> (persistent custody across process boundaries) → delete → **confirm gone from another fresh process**. That
> lifecycle IS `docs/00` §3's crypto-shred property, proven on this hardware class.
> **Two honest caveats, both recorded by the v2 authors and binding here:**
> **(1) Scope.** The runs prove the *shared* SE property — non-extractability + in-Enclave operation, the
> identical `kSecAttrTokenIDSecureEnclave` call — **not** each L2.3 gate's engage/mint/unwrap handler logic.
> The v2 authors walked back an over-claim of "each gate proven on hardware"; L2.3's per-unit livegates are
> still owed. Porting this and declaring "L2.3 seal proven" would re-commit that exact over-claim.
> **(2) Provisioning profile.** The persistent key needs a provisioning profile carrying signing identity
> `AJSNGY33QQ` — `docs/00`'s "briefly online, provisioned" step made concrete, a Dave-at-provisioning action
> no gate can synthesise. v2 commits were `PARKED` on precisely this.
> **[MEASURED 2026-07-26 — re-proven on THIS M5.]** The ephemeral non-extractability self-test (v2
> `fdd72c1` path, extracted) ran green on the current M5 Pro / macOS 26.5.1 under identity `DUQ6HW6GK5`:
> private-key export refused + in-Enclave ECDSA round-trip OK
> (`docs/loadout-artifacts/se-hardware-runs/se-ephemeral-M5-2026-07-26.txt`). The SE primitive is confirmed
> enforcing on this box — not inherited from the v2 machine. Persistent custody, per-gate logic, and
> seal-fails-closed-at-rest remain the L2.3 build.
>
> **Net:** L2.3's livegate is written against a *known-good* SE primitive, not from scratch; the remaining work
> is the per-gate handler logic and the provisioning profile, and the seal's *effect* is hardware UAT.

### 2.4 Proactivity — three tiers, and where the line sits

**The governing rule: determinism decides *whether* to surface; the model only decides *what to say* once
surfacing is justified. The model never decides that something is important.**

- **Tier 1 — deterministic interrupt.** A rule the operator or loadout defined fires. Zero model judgment about
  importance, so near-zero false-alarm risk — *the alert is legitimate by construction because a human set the
  rule.* The **only** tier allowed to actively interrupt.
- **Tier 2 — the quiet ranked list.** A **pulled**, never-pushed "worth a look" list; deterministic salience
  ordering, each entry carrying *why* it surfaced. A wrong entry in a list you chose to open is noise you
  scroll past, not an alarm that broke your concentration. **This is the sweet spot for model judgement.**
- **Tier 3 — model-initiated interrupt. Do not build.** Every false alarm is a withdrawal from a trust account
  that doesn't refill.

> **[MEASURED]** v1 declared Tier 1 *"(built)"* and shipped **1 of 4** triggers. In v2, Tier 1's triggers are
> corpus/store conditions, and `never-fired` (§7) makes an unfired trigger visible **in the product** rather
> than in a document that can lie.

## 3. Inference runtime

- **Serving → Ollama (dual-engine), raw `llama-server` as the ultimate fallback.** A compiled Go server (so
  the core stays Python-free — the self-heal reasoning depends on this) running its own **MLX engine** on
  Apple Silicon *and* a GGUF path via llama.cpp under one OpenAI-compatible API. **Choose the engine per
  model, measured, never globally.**
- **Quantization:** 4-bit is the sweet spot. Benchmark NVFP4 against Q4_K_M per model.
- **Prefix caching:** agent loops reprocess the same transcript, so keep system prompts + tool definitions
  **byte-stable per capability** or the cache never hits.
- **Fine-tuning → MLX / `mlx-lm`** (LoRA/DoRA/QLoRA + DPO/ORPO). *"Full"* means full-parameter **instruction**
  tuning on curated data at small scale — **not** continued pre-training, which is out of scope (wrong
  hardware class, wrong data scale).

> **[MEASURED] Four findings that cost real time:**
> 1. **The MLX engine does not support `Olmo3ForCausalLM`.** T1 and MLX are **mutually exclusive on the reason
>    path** on this stack. Serve T1 reasoning as **GGUF**, and record the engine honestly in the manifest.
> 2. **The 32B GGUF conversion is a deterministic converter defect** (`unexpected EOF`, reproduced on a clean
>    re-download). **The 7B Instruct serves**, and measured **100% faithful, 0 fabrications across 6 reports**.
>    The 32B is a quality upgrade, never a correctness prerequisite.
> 3. **Thinking traces cost ~120 s per answer; the Instruct binding cost 1.2 s.** *The CoT removal was the win
>    — not the engine.* Bind reasoning to an **Instruct** model. For any reserved thinking path, the trace is
>    **never persisted or shown**; provenance records *that* it reasoned, not the text.
> 4. **Foundry Local is Metal-only on macOS** — no MLX path — so it cannot beat this stack here. Rejected on
>    paper; don't spend a benchmark cycle on a foregone conclusion.

## 4. Layers

```
┌──────────────────────────────────────────────────────────────┐
│  L5  PRESENTATION   Ask · Library · System · Provision        │
│  L4  PLUGIN         the pack contract (manifest convention)   │
│  L3  AGENT          thin loop, tool registry, policy          │
│  L2  KNOWLEDGE      Envelope, store, corpus, RAG, loadout     │
│  L1  MODEL          origin-aware router, portfolio, runtimes   │
│  L0  PLATFORM       supervisor, self-heal, A/B, thermal, keys  │
├──────────────────────────────────────────────────────────────┤
│  ⟂  SECURITY & GOVERNANCE SPINE                               │
│     authN/Z · audit · classification · origin policy ·        │
│     guardrails · evals · zeroize                              │
└──────────────────────────────────────────────────────────────┘
```

**L0–L3 + the spine is the reusable NATSEC core. L4 is the seam. L5 is 4/5 generic** — Ask, Library, System
and Provision are domain-neutral; only a *map* would not be, and there is no map.

**Swapping a model touches nothing above L1.** That is the point of the capability API.

> **[MEASURED] The seam is real and it was proven.** In v1 no L0–L3 package imported the domain pack — the
> layering held. **But the check that proved it measured *imports*, while the coupling was stringly-typed**,
> so the core knew TAK through JSON tags and a green check certified a regression. **The rule that came out of
> it is now law: if a core package needs a domain fact, the fact is generic and was misclassified. Promote it,
> and let the pack map onto it.** "Does the core need it?" *is* the generic/domain classifier.

## 5. Self-healing

**Principle: recover by rolling back to known-good; bound the AI's autonomy to allow-listed playbooks.**

1. **Recovery supervisor** — a minimal, near-unbreakable statically-linked watchdog under launchd `KeepAlive`,
   dependency-light so it survives when the main environment is broken. Health-checks each service with
   **liveness plus a semantic canary**: fixed-prompt, fixed-seed, tiny-max-tokens, asserted against a golden
   answer within a latency bound — catching **loaded-but-degenerate** states that "port responds" misses.
   **Never depends on Python.**
2. **The failure signal is classified before it reaches the playbook selector.** **down** ⇒ restart.
   **degenerate-by-throttle** (canary fails *while thermal telemetry shows pressure*) ⇒ the thermal governor,
   **never a restart**. Restarting a throttled model doesn't cool the chip; it burns the circuit-breaker's
   budget against a problem restart structurally cannot solve, and then escalates a heat problem as a broken
   service.

   > **[MEASURED — prior-version hardware finding ported 2026-07-25, `~/code/ai-root/v2 - depreciated` `e9f5ae4`.]**
   > Thermal was built and tested on M5-Pro hardware before, and the obvious design was **falsified**. Carry
   > the finding and the trap, not code:
   > - **`ProcessInfo.thermalState` UNDER-REPORTS.** In a 30-min run the GPU was frequency-capped ~22% while
   >   `thermalState` never read past **fair** — a governor keyed on `thermalState` fires late and little.
   > - **[DO NOT BUILD] the freq-cap trigger.** Triggering shed off a GPU-frequency-vs-baseline signal was
   >   built then disproven on live hardware: a frequency read **cannot distinguish a bandwidth-bound efficient
   >   low clock from a compute-bound throttle**, so it *false-fired maximal shed on a normal LLM decode*.
   >   Reverted to telemetry-only. Anyone rebuilding thermal reaches for this idea — this note exists to stop it.
   > - **The real signal needs root.** `powermetrics thermal_pressure` / power-headroom is the only richer
   >   signal, and it is privileged — a supervisor-side sampler feeding the governor is the delivery path; no
   >   non-privileged GPU-thermal signal exists on this hardware (measured, cool box, no sudo).
   > - **[RESOLVED — v2 measured, 2026-07-13, 30-min sudo soak on this M5-class box.]** ANSWERED: `powermetrics`
   >   thermal-pressure DID escalate Nominal→Moderate→Heavy under load while `thermalState` stayed `fair`
   >   (confirming the under-report), AND the honest full load reached `THERMALLY_WITHIN_ENVELOPE` — climbs to
   >   fair/heavy and HOLDS, never critical. The box is thermally SAFE under real load. The freq-cap trigger
   >   was built, live-falsified (idle false-positive + shed runaway) and REVERTED; the governor ships on
   >   `thermalState` alone with the `powermetrics` read telemetry-only. The one follow-on (force-critical to
   >   fire the actuator's shed steps, v2 'P1b') is optional hardening, not a core gap — real load never
   >   reaches critical, so the shed steps are a safety net that hasn't needed to fire. NOT an open UAT item.
3. **No network pip, ever.** Compiled binaries; vendored wheelhouse where Python is unavoidable.
4. **Bounded "AI fixes itself."** The model emits a **structured object whose `playbook_id` is a schema enum**
   — so an off-list action *cannot be generated*; the broker's allow-list is the **second** line of defence,
   not the first. Every action: **dry-run → execute → verify → auto-rollback-on-failure.** Pinned to T1/T2.
5. **Flight recorder** — structured, local-only, offline-auditable.
6. **Heal-loop hysteresis** — the same playbook firing N times in M minutes stops healing and goes red.
   *An oscillating heal loop must escalate, not flap green-amber-green forever. That is the difference between
   self-healing and self-thrashing.*
7. **A/B (blue-green) application slots.** Updates land in the inactive slot; a health check gates the atomic
   switch; failure auto-reverts. Installed by our own updater (no quarantine attribute ⇒ no App Translocation
   surprises). A content-addressed, checksummed model store re-copies from pristine cache on corruption.

> **[MEASURED] APFS state-volume snapshots are DROPPED, not deferred.** A/B covers the application; the state
> side is one box's sealed store, and a corrupt store means **re-provision the loadout**, not roll back to a
> stale snapshot of encrypted data — **and crypto-shred makes an old snapshot a liability, not an asset.**
> Privileged unmount/remount on an unattended appliance is exactly what "no terminal, ever" resists. In v1 it
> was specced, never built, and silently absent from the ledger — a *ghost*. It is killed here.

> **[MEASURED] The thermal trigger — the exact shape, from live runs on the target hardware:**
> `thermalState` **sticks at `fair`** while `thermal_pressure` walks Nominal → Moderate → **Heavy**. GPU boosts
> to **~1620 MHz cool** and throttles to ~1128 MHz at residency 1.0; shed level 5 ≈ 800 MHz.
> **Frequency is an indirect proxy and a bad trigger — thermal_pressure is primary.** Gate on a rolling
> self-baseline, AND-gate on thermal pressure, exclude shed feedback, and use **LLM tok/s as the primary
> quality signal.** *Live validation is Dave's — see `02-DELIVERABLES.md` §D-L0.*

## 6. Guardrails, and operational access

**"Guardrails" is not one switch — it is four separable mechanisms, and the distinction is the whole point.**

**Operational access mode turns OFF** for an authenticated cleared operator: **content refusals and output
redaction.** *The data is the operator's, they're authorised, and the tool's job is to inform, not editorialise
— no refusing to surface a weapon, injury or threat that's in the data.*

**It keeps ON, always, in every mode** — because these protect the operator rather than police them:

- **Prompt-injection defence.** *A poisoned document is an attack, not a use case. Disabling this in a tight
  spot is precisely when an adversary hijacks the system.*
- **Trust-tier isolation.** T3 stays out of the self-heal broker and privileged tools. **Tool reach is
  absolute: a T3 model never touches a non-sandboxed tool — no per-case exceptions.** Tool calls are where a
  model stops producing words and starts producing effects; a side-effecting call does its damage at call
  time. If a task needs a non-sandboxed tool, it routes to T2. **"Sandboxed" has a hard definition or the rule
  erodes: if a "sandboxed" tool can write something a non-sandboxed path later reads, it is a laundering step
  and counts as non-sandboxed.**
- **T3 output screening, graduated by destination.** → operator-facing prose: **maximum**. → a sandboxed
  artifact a human reviews anyway: **standard**. Paying the full false-positive tax where a second gate already
  exists is how you teach the operator to fight the system.
- **Grounding / citation.** *Provenance is more valuable under pressure, not less. Citation is not censorship.*
- **The confirm boundary.** In v2 this guards **zeroize** — the only irreversible act. It generalises when a
  wire appears.

**Gated behind SE identity; engagement logged — who, when.** *Build "unrestricted access for a cleared
operator", never "unrestricted system."*

**One honesty note:** the mode bit controls the *guardrail layer* only. Refusal is also baked into base-model
weights and no toggle removes that. Two consequences: **low false-refusal rate on operational content is an
admission metric for the portfolio**, and the UI distinguishes **"the guardrail withheld this"** (toggleable)
from **"the model itself declined"** (a model-selection problem). The operator always knows which layer got in
the way.

## 7. Knowledge, memory, and the truth about itself

### 7.0 The two stores, and what an Envelope is — **DECIDED**

> A cold-start audit found this was the deepest hole in the spec: **v1's store held *observations* — things a
> sensor saw. v2 has no sensors.** "The store" was a sentence where a decision belongs, and a builder would
> have had to invent the foundation. This closes it.

**superConductor keeps two stores, and the distinction is load-bearing:**

| | | |
|---|---|---|
| **The corpus** | *what we already know* | Provisioned documents → chunks + embeddings + provenance + injection tags. **Read-mostly.** Replaced at provisioning, never written by the running system. |
| **The record** | *what the system has done* | Every question, answer, citation set, computation and report — timestamped, provenanced, carrying the model + tier + **prompt version** that produced it. **Append-only.** |

**The record is the memory and the audit trail at once**, and it is what makes *"have I asked this before,"*
*"what did we conclude last week,"* and op-access accountability possible. **The sandbox may read both and
write neither** (§8) — that is why "read-only on the store is non-negotiable" has teeth.

**The Envelope is the record's entry type.** Generic, and only generic:

```
id · time · kind · provenance-class · producer (model+tier+prompt-version) · body · links · domain{}
```

`kind` ∈ `question` · `answer` · `report` · `computation`.

**A pack adds kinds** (`detection`, `utterance`, …) and owns its `domain{}` block, which **the core never
reads** — apply §4's rule: *if a core package needs a domain fact, the fact is generic and was misclassified;
promote it and let the pack map onto it.* That rule is the generic/domain classifier, and it is the reason a
sensor observation from a future pack lands on **the same timeline** as an answer given today.

> **[MEASURED] Why the Envelope comes first, before any service:** it was v1's one decision made right first
> time, and it is the only reason the layering held for a month under sustained drift everywhere else.
> **The core's identity is its data contract; the services are implementation.**

---

**Ingestion (provisioning-time Python, `ingestion/` — online, unhurried, outside the self-heal path, which is
exactly where Python's document ecosystem earns its keep):** Docling for PDFs/scans/tables — **the RAG quality
ceiling is set here** — OCR, **Whisper** for corpus audio (deliberately Whisper, not Parakeet: this is batch
transcription where language breadth beats latency), semantic chunking, **mandatory provenance metadata**,
**ingestion-time injection screening** (tags travel with the document and are **re-checked at retrieval
assembly**), dedup, embed, index. **The steady-state query path stays compiled Go.**

**Retrieval — a precision funnel:** dense (meaning) **+** BM25 via FTS5 (exact tokens — part numbers,
callsigns, IDs) **→ fuse with Reciprocal Rank Fusion** (rank-based, no score normalisation) **→ rerank** the
~50 candidates with a cross-encoder **→ keep 3–5.** Embedder and reranker are always-resident.

**Vector store: `sqlite-vec`. Decided, not a bake-off.** The loadout is provisioned and bounded (thousands to
low tens of thousands of chunks), and **LLM inference dominates latency by two to three orders of magnitude**
regardless of which store serves vectors. What matters is the appliance principle: **one file.** With R-Tree
and FTS5, vectors + indexes + BM25 all live in one file — one thing to watch, one thing to re-provision, one
thing that can corrupt. **`sqlite-vec` has no ANN index, so it degrades linearly; Qdrant is the named fallback
if a corpus ever outgrows brute-force scan.**

**`reason` when there's nothing to cite.** The rule is grounding *when the question maps to retrievable data*.
General questions often have nothing to cite. The policy is **neither refuse nor fabricate**: answer, and mark
it **"general reasoning — not grounded in your data."** *An ungrounded answer can no more be silently cited
into a report than an ad-hoc computation can.* **This is the most-used capability's most-common edge case, and
specifying it prevents a builder defaulting to over-refusal (useless) or unmarked ungrounded answers (the
laundering failure).**

> **[MEASURED] The system reports its own truth — this is new and it is not optional.** Every capability records
> its **first successful execution against real input**, and status reports **`exercised` · `never-fired`**
> (absent ⇒ never registered). **The ledger is keyed by `(sha256 of the running executable, capability name)`**
> — keyed by name alone, a rebuilt handler under a reused name inherits a stale `exercised`, which is §2.3's
> defect wearing a status badge. A rebuild resets everything to `never-fired`, and that is the product:
> *"this build has never actually run its report path"* is exactly the fact worth knowing.
>
> **Why this exists:** v1 carried **96 KB** of hand-maintained status ledger, **36 KB** of open questions and
> **81 KB** of architecture — a quarter-megabyte of prose describing a system that could not describe itself.
> **It drifted anyway.**

## 8. The sandbox — what the `code` capability is *for*

The operator is non-technical and never sees a terminal, so `code` is **not** "write a script the operator runs
elsewhere." It is **generate → execute in a sandbox → return the result**: the operator asks in natural
language, the system generates analysis code, runs it locked-down, and shows **the answer** — a chart, a table,
a filtered set — **not the code**.

It is also **the single largest attack-and-error surface on the platform** (generated code is exactly what an
injected document would try to steer), so it is **late** — built only after the store, router and guardrail
layer are solid — and bounded hard:

- **Whitelist, not blacklist.** Read-only corpus/store, a scratch area, **nothing else**. **No network —
  enforced, not merely absent.** No filesystem outside scratch, no process spawning, no model-runtime access.
- **Read-only on the store is non-negotiable** — analysis code must never write, or generated code becomes a
  path to inject fabricated data into the evidentiary record.
- **`computed-by-ad-hoc-code` is its own provenance class.** The code is **shown alongside the result**
  (collapsed) so a careful operator can check the method. **Never laundered into a citation trail.**
- **Resource bounds:** timeout, memory cap, output cap, priority below the resident LLM. A runaway script is
  killed with an honest notice. **The timeout and output cap are enforced at the wrapper; the memory cap is
  SAMPLED, and is therefore a budget, not a barrier** — see the `[MEASURED]` note below, which states exactly
  what it does and does not guarantee.
- **Failure honesty:** *"couldn't compute that reliably"* — never a fabricated plausible answer, and **never a
  raw traceback** (a stack trace is a terminal leaking through "no terminal, ever").
- **Graduation path:** anything asked repeatedly should become a deterministic tool. The sandbox is a
  **discovery mechanism for which tools the product actually needs.**

> **[RESOLVED 2026-07-23 by the time-boxed spike — MEASURED on macOS 26.5.1, Apple silicon.]** **[RE-CONFIRMED 2026-08-16 on the identical build (25F80): network EPERM vs a live loopback + inherited by a child process, writes EPERM outside scratch — verified by effect via `spikes/L1.2-sandbox/policy.sb`.]** The
> mechanism is **`sandbox-exec` (Seatbelt)** with a `(deny default)` whitelist profile. Proven against a
> **live** loopback endpoint so denial is enforcement, not absence: the load-bearing clause **"no network,
> enforced"** holds (`EPERM`, not `ECONNREFUSED`) and is **inherited by child processes** (a child `curl`
> exfil attempt gets "couldn't connect"); the store is read-only and writes are contained to scratch (an
> off-limits write is `EPERM`, inherited by a child shell too). Resource caps: wall-clock **timeout** and
> **output** truncation via the wrapper, **CPU** via `ulimit -t`. **Two caveats, both recorded:** (1) Darwin
> does **not** honor `ulimit -v`/`-d` (RLIMIT_AS/DATA), so the **memory cap must be an external RSS-polling
> watchdog** — the same watchdog the timeout needs — and is soft/approximate between polls; (2) `sandbox-exec`
> is Apple-**deprecated** (no runtime warning on macOS 26; the underlying Seatbelt kernel path is what the OS
> itself uses). The appliance **pins its OS version**, and that pin **is** the mitigation — not a hedge
> standing next to one. An air-gapped box that never updates cannot lose Seatbelt: deprecation bites only when
> something *forces* a newer OS, and here the realistic forcing function is a **hardware refresh** (a new
> machine will not boot an old build), not Apple's release calendar. The trigger is therefore mechanical and
> not near: **re-spike the mechanism when the hardware changes.** No fallback is held in reserve — a guest-VM
> migration would cost permanent resident RAM against the §1 budget this design exists to protect, so it is a
> forced migration if that day comes, not a standing option. If a pinned OS ever ships without Seatbelt, that
> day's honest status moves to `00-PRODUCT.md §6`. Full evidence and the harness: `spikes/L1.2-sandbox/`.

> **[MEASURED 2026-07-23 — the memory cap is a sampled budget, not an enforced barrier.]** The out-of-loop
> audit (`AUDIT-FINDINGS-2026-07-23-L12.md` F1) drove the real `Runner` on the box. Against a **100 MB** cap,
> single-shot allocations of **300 MB and 800 MB both completed with `Outcome==ok` and their stdout intact** —
> each allocated and exited inside one 100 ms poll, so the watchdog never sampled it. At 2000 MB the kill
> fired, but the script's stdout had already been written and reached the wire. Sustained allocation *is*
> reliably killed (2000 MB and 6000 MB both `oom`), and a bomb in a **shelled-out child** is caught too — RSS
> is summed across the process group. The true property is therefore: **a sustained allocator past the cap is
> killed; a transient spike may complete, bounded by whatever fits inside one sampling interval.** Caveat (1)
> above called this "soft/approximate between polls"; that understated it — the overshoot is *multiples*, not
> a margin, and the run is reported as a clean `ok`, not as a breach.
>
> **[Operator decision 2026-07-23 — the honest bound.]** A true ceiling on Darwin means a guest memory limit
> (Containerization or a microVM), which would put **a second OS on an air-gapped appliance to provision and
> patch** in order to close an **availability** gap — network denial and write confinement, the two properties
> that protect the evidentiary record, are separately enforced and audit-verified by effect. That trade is
> **refused** for now: it exchanges a bounded problem for an unbounded one. The bound stays sampled at its
> current interval, and the documentation says what is true rather than what would be reassuring.
> **The operative mitigation is sizing, not window-shaving:** `MaxRSSKB` is sized against the §1 resident
> budget so that a transient overshoot cannot evict a resident model — the number is a function of that
> budget, not a free choice. Tightening the sampling interval is **explicitly not required**: it narrows the
> escape window but can never close it (a fast enough allocation always fits inside one interval), so it buys
> a smaller transient at real cost — `rssKB` forks `ps` per poll, and a 10 ms interval would fork ~100
> subprocesses a second on a box whose whole premise is the memory and bandwidth budget. If a cheaper RSS
> source (`proc_pidinfo`/`rusage`) ever lands for other reasons, a shorter interval comes free with it; until
> then the 100 ms interval is the shipped design, not a deficiency awaiting work. **[CORRECTED 2026-07-23:**
> the first draft of this decision said "the sampling interval tightens." Nothing gated it, the builder
> correctly declined to build ungated work in a DONE unit, and it would have sat in the spec reading as done —
> `docs/04` #15. It was over-specification: sizing is the mitigation, and the window was never closable.**]** **Revival condition for the hard ceiling:** this decision rests on one
> premise — that the worst case is **transient** availability degradation, bounded by the wall clock. It
> reopens when that premise breaks, which is not the same as when the code's nominal source changes: a long or
> unbounded `Wall` budget for COMPUTE, memory **held across runs**, sandbox processes that persist between
> calls, or code supplied by a plugin rather than generated per-run. (An earlier draft keyed this on "code
> from a source other than the provisioned model." That was wrong: `guard/injection` exists precisely because
> corpus content is already attacker-influenced, so a screened model can emit hostile code today — provenance
> was never the same as trust.) That day this decision is reopened, not re-argued.

## 9. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-17 | Created from the v1 master spec + measured corrections. | The v1 architecture didn't drift; the code and the method did. Everything **[MEASURED]** is a finding that cost real time and is recorded so it is never rediscovered. |
| 2026-07-20 | `embed` primary → **Nomic Embed Text v2** (§2.2a). | 2026-07 model review: v2 is a same-family drop-in over v1 (MoE, ~5× CPU throughput, multilingual). The rest of the roster held — gpt-oss-20B/Gemma 4 still budget-appropriate; **Olmo 3 remains the T1 anchor** (still the only fully-open-*data* model, which is what pins it, not benchmark rank); Qwen3-Coder-Next is stronger but exceeds the hot-swap budget. The design's small-active-MoE philosophy aged well. Operator-decided. |
| 2026-07-23 | §8 sandbox **UNRESOLVED → RESOLVED** via the time-boxed spike. | The one genuine unknown is settled on real hardware (macOS 26.5.1): `sandbox-exec`/Seatbelt enforces no-network (proven against a live endpoint, inherited by children), read-only store, and scratch-only write; caps work with one substitution — memory is an RSS watchdog because Darwin ignores `ulimit -v`/`-d`. Deprecation of `sandbox-exec` is the standing risk, mitigated by OS pinning. Evidence: `spikes/L1.2-sandbox/`. |
| 2026-07-23 | §8 memory cap **restated as a sampled budget, not an enforced bound**; sizing rule, poll-cost constraint and hard-ceiling revival condition added. | Audit F1 measured a ~8× overshoot completing as a clean `ok` (300/800 MB against a 100 MB cap). Both G1.2e and its recorded mutant probe a *sustained* allocator — the one shape a poll always catches — so gate and mutant shared the author's blind spot (`docs/06` §0). The mechanism is unchanged and adequate against accidental runaways; the **claim** was not true as written, and an advisory bound described as enforced is `Built: false` in another costume. Operator-decided: the hard ceiling is refused because it adds a second OS to patch on an air-gapped box to close an availability gap. |
| 2026-07-23 | §8 `sandbox-exec` deprecation: mitigation restated as **OS pinning alone**, with hardware refresh as the trigger to re-spike. F1's hard-ceiling **revival condition re-drawn** onto the premise it actually rests on. | The old wording kept a VM fallback "on the table," which read as a plan but was not one: a guest costs permanent resident RAM against the §1 budget, so it is a forced migration, not a reserve — and a risk with a hope recorded as a risk with a plan is the failure `docs/00` §2 forbids. Pinning is sufficient while the hardware is fixed. Separately, the revival condition keyed on code *provenance*, which `guard/injection` already assumes is untrustworthy; it now keys on **transience bounded by the wall clock**, which is what the decision actually assumes. Operator-decided. |
| 2026-07-23 | §8 honest bound: **"the sampling interval tightens" withdrawn**; sizing named as the operative mitigation and the 100 ms interval as the shipped design. | The clause was over-specification. No gate compelled it — G1.2i is deliberately agnostic to `pollInterval` (`AUDIT-F1-REOPEN-PROPOSAL.md` §7) — so the builder correctly refused to build ungated work in a DONE unit (`REPORT-frontier-dry-post-g12i.md`), leaving a directive with no gate and no owner: `docs/04` #15, in the spec rather than the code. Substantively it was also wrong: tightening narrows the escape window but never closes it, since a fast enough allocation always fits inside one interval, so it trades a real `ps`-fork cost for a smaller transient. Sizing `MaxRSSKB` against the §1 budget is what actually bounds the harm. Operator-decided. |
| 2026-07-23 | §2.3 **generalised from "the weights blob" to "the manifest and every blob it names"**; `Available()` cheap / verification at load stated as a constraint; the hashing-cost question left open to measurement. | Audit `STORE` F1: the resolver matched only the single-blob GGUF layout, so every MLX/NVFP4 artefact resolved `Available()==false` and was silently unselectable — measured across the live Ollama store. Ollama 0.30 made MLX the default Apple Silicon engine, so this pinned the box to the llama.cpp path against §1's own placement rule and made §3's "MLX/GGUF-available" provisioning criterion unimplementable. Operator-decided: verify the manifest, then every blob it names — the stronger of the two options, and the one that does not trust the store's blob layer, which is the trust `ollama cp` laundering already disproved. |
| 2026-07-23 | §2.3 **per-blob verification MEASURED and decided: wire `VerifyArtefact` at load, parallelised** — provisioning-time verification rejected on the merits. | The measurement §2.3 called for: 8.95 s serial over 20.40 GB against a 4.63 s cold load, CPU-bound single-threaded on an artefact of hundreds of independent blobs, so parallelism is available and untried. Provisioning-time checking is not a cheaper approximation of step (2) — step (2) exists to catch a blob altered **after** provisioning, which a provisioning-time check cannot see at all. Also records `23STORE-F4`: `VerifyArtefact`'s `"sha256:"`-prefixed comparison disagrees with the bare hex the provisioning script emits and the router compares, so it would fail closed on every real loadout; its own gates mint prefixed pins and therefore pass. |
| 2026-07-23 | §2.3 **(H1)** verification restated as **two-tier**: manifest binding per request (already shipped), blob content once per process with a `superd`-restart re-verify. Residual and revival condition recorded; `23STORE-F5` trap named. | The previous decision presupposed a load event that does not exist — `scd`'s chain is per-request and Ollama residency is opaque (found by the builder tracing `bind()`→`Serve()`→`For()`). Re-derived from the threat: laundering is already continuously defended by `router.Serve`; what blob verification adds is corruption detection, and in-place tampering presupposes filesystem write access that defeats the binary anyway. A per-request blob hash would cost ~9 s per request for a threat the box does not survive regardless. |
| 2026-08-01 | **F5 (the record's memory half) ruled OPEN — the operator's QUESTION is recorded, as a `Question`-kind row.** This is an INTERPRETATION of the existing spec, not a new field: `docs/01` already promises the record is *"every question, answer…"* and *"the memory… what makes 'have I asked this before' possible"*, and `envelope.Kind` already reserves `Question` as one of the core's four acts (*"what it was asked"*) — with zero production constructors, which is 24REC-P4's own dead-definition shape one level down. No envelope or wire FIELD is invented; the seat the architecture already typed gets its first production writer. Operator-ruled (Dave, on the reviewer's H-r44-1 / builder's H-b45-2). Bound consequence, recorded so the row cannot close on a false reading: `G-REC-a1`'s `rows==drivenOperations` assertion currently REDS an ask that records both question and answer — the gate must recount (rows whose `kind` is in the produced set) in the SAME unit, or it forbids the fix. | The audit half of the record (24REC-P4) shipped; the memory half was still dead — *"have I asked this before"* could never work, leaving the record's defining dual purpose half-fictional against `docs/01`. Ruling it open restores the promise using only what the core already defines; it stays inside the delegation and the loop's competence because it is wiring, not scope. |
| 2026-08-10 | §2.3 **(H1-SCOPE)** — H1's declined adversary RATIFIED and generalised: the writer of a mission's LIVE decrypted RAM scratch is OUT of scope for confidentiality/integrity (he can equally patch `scd` — H1's own logic); the poisoned provisioning artefact and availability failures reachable with NO adversary stay IN. A new gate must name a `docs/00` sentence AND an in-scope reach. | Operator-ruled (Dave), on the falsifier's §4b self-check (`AUDIT-FINDINGS-2026-08-10-PROVER104.md` §2): the `corpus-*`/`seal-*` family had accreted five gated units defending the exact scratch-write adversary H1 declined — a finding per round and two fix-induced permanent-denial surfaces — against a boundary `docs/01` says the box does not survive; the two documents were contradicting silently and this reconciles them. The availability spine (P36/P37/P39, reachable with no attacker) is UNTOUCHED by the ruling and remains the work. |
