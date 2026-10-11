# superConductor — Deliverables

**Status: IMMUTABLE.** Subordinate to `00-PRODUCT.md` and `01-ARCHITECTURE.md`. Changes land in §5.

*One deliverable per tier. Each is **frozen at the scope written here** — a unit that grows during its build is
the drift this document exists to prevent. If a unit turns out to need more, that is a change to this file with
a reason, not a decision taken quietly inside a loop.*

---

## 0. How to read this

Each tier lists **units**. A unit is the smallest thing with **its own gate**, and it is done when — and only
when — all four hold (`03-METHOD.md`):

1. its gate in `gates/` is **green**,
2. every gate has a **recorded red mutant**,
3. `/v1/status` reports the capability **`exercised`**,
4. the **reviewer's mutant pass** has run. *The builder cannot declare a unit done.*

**Absence is the default.** No stubs, no seams with no producer, no `Built: false`. *A stub is a lie with a
timestamp.*

**LIVE** marks a unit whose gate needs real hardware. **Its CI green is necessary and not sufficient** — and
this is declared now, at design time, rather than discovered in week six as *"logic proven, field gate not
run."*

---

## D0 — The skeleton *(in flight)*

**No product capability.** Its entire job is to make everything below **impossible to fake**.

| | Unit |
|---|---|
| D0.1 | `just run` from a clean clone, day one — v1 had **no way to run it for six weeks** |
| D0.2 | Only `gates/` decides done; the build loop cannot write it |
| D0.3 | The mutant runner, calibrated on v1's real vacuous test and its real fix |
| D0.4 | The status ledger — `exercised`/`never-fired`, keyed by executable hash |
| D0.5 | The registration primitive — **a capability cannot exist as a name** |

**Gates:** `gates/D0/` · **Contract:** `gates/D0/CONTRACT.md`

---

## D-L2 — Knowledge *(the data contract first)*

> **The Envelope was v1's one decision made right first time, and it is the only reason the layering held.**
> Design the contract before any service.

| | Unit | |
|---|---|---|
| **L2.1** | **The Envelope** — `01-ARCHITECTURE.md` §7.0. The record's entry type and the core's public API: `id · time · kind · provenance-class · producer · body · links · domain{}`, `kind ∈ question·answer·report·computation`. **Generic only.** **Gate: no core package may read `domain{}`** — if it needs a fact from there, the fact is generic and was misclassified. *(v1's equivalent check measured **imports** while the coupling was stringly-typed, and went green over a regression. This one observes the read.)* | |
| **L2.2** | **The two stores** — §7.0. **The corpus** (*what we already know*: chunks + embeddings + provenance + injection tags; **read-mostly**, replaced at provisioning, never written by the running system) and **the record** (*what the system has done*; **append-only**). One file: `sqlite-vec` + FTS5 + R-Tree. Time-indexed, **windowed and bounded — never a full-table scan**. **Gate: the running system cannot write the corpus.** | |
| **L2.3** | **Sealed at rest + crypto-shred zeroize.** SE-wrapped DEK. **Gate: a software P-256 key with the right tag must be REFUSED** (v1 accepted one and logged *"Secure Enclave (non-extractable wrapping key)"* over it). **Gate: write a canary, zeroize, scan the whole volume — DB, journal, WAL, temp, scratch — zero hits.** *Don't reason about where plaintext might be; search for it.* | **LIVE** |
| **L2.4** | **Ingestion** (provisioning-time Python): Docling, OCR, Whisper, chunking, **mandatory provenance — every retained chunk carries (1) source (many-to-many after dedup: all contributing documents, never just the last), (2) locator (character-offset span for text, page/page-span for paginated formats — enough to cite *inside* a source, not merely name it), (3) ingest identity (provisioning-run id + timestamp). A document that cannot supply all three is refused, not stored unlabelled.**, ingestion-time injection screening, dedup, embed, index. | |
| **L2.5** | **Retrieval funnel:** dense + BM25 → RRF → cross-encoder rerank → 3–5. | |
| **L2.6** | **Loadout + disk governor.** Resident-set budget enforced **at provisioning time**, refusing rather than discovering overflow in the field. | |
| **L2.7** | **Classification at ingest.** Every document entering the sealed store carries a classification banner + handling caveats — from its own machine-readable marks, else operator-supplied at provision — from a CLOSED, facility-configured vocabulary; a document with neither is REFUSED (fail-closed), never stored unclassified; the explicit literal `UNMARKED` is the only alternative to a mark. Stored with the document, exposed read-only on `/v1/library`. Derivation, deterministic and monotone: an envelope's classification = max over cited sources; a line's portion mark = its source's; an `UNKNOWN` line inherits the banner and can never lower a mark. This is what turns the product's cite-every-line discipline into mechanical portion-marking — the thing SCIF analysts otherwise do by hand and get wrong. Spec + gate properties C1–C5: `docs/design/L2.7-L3.6-classification-export.md`. **Gate: C1–C5; mutant swap max→min RED.** *Prerequisite for L3.6.* |

**Depends on:** D0. **Blocks:** L3, L1.2.

---

## D-L1 — Model

| | Unit | |
|---|---|---|
| **L1.1** | **The origin-aware router.** One OpenAI-compatible internal endpoint; capabilities `reason`·`code`·`embed`·`rerank`·`guard`·`asr`. **Tier eligibility precedes availability.** **Gate: `available == nil` must not fail open** — v1's did. **Gate: hash-verify the model blob against the manifest; a tag pointing at different weights must refuse to serve** (`ollama cp` made v1 stamp T1/AI2(US)/Apache-2.0 on a T3 model). **Gate: verifying an empty manifest must FAIL** — v1's returned `true`. | |
| **L1.2** | **The sandbox — `01-ARCHITECTURE.md` §8.** ⚠ **SPIKE FIRST. Time-boxed, before this unit is scheduled.** The policy is settled; **the macOS mechanism is not.** Deliverable of the spike: a demonstration that **network is denied by enforcement, not by absence**, plus timeout/memory/output caps, on this hardware. **If no mechanism clears that bar, the spike's honest output is "not deliverable on macOS as specified" — and that lands in `00-PRODUCT.md` §6.** Do not start the unit by assuming an answer. **[SPIKE DONE + CLEARED 2026-07-23, re-confirmed 2026-08-16 — see `01-ARCHITECTURE.md` §8.]** Mechanism: `sandbox-exec`/Seatbelt, deny-default whitelist (`spikes/L1.2-sandbox/policy.sb`). Network denial is ENFORCED (EPERM vs a LIVE loopback, inherited by children) and writes are confined to scratch (EPERM outside), both verified BY EFFECT on macOS 26.5.1/25F80. The two record-protecting properties hold; residuals are the SAMPLED memory cap (a budget, not a barrier — §8) and `sandbox-exec` deprecation (mitigated by the OS-version pin; re-spike on hardware change). Remaining unit work is HARDENING (24SBOX-P3/P4: pin the jail binary + `ps` to absolute paths), NOT the mechanism. | **LIVE** |
| **L1.3** | **Serving + engine policy.** GGUF via Ollama for T1 reasoning (**the MLX engine does not support `Olmo3ForCausalLM`**); engine chosen **per model, measured**; engine recorded honestly in the manifest. **Bind reasoning to an Instruct model** — thinking traces cost 120 s, the Instruct binding 1.2 s, and **the CoT removal was the win, not the engine**. Any reserved thinking path: the trace is **never persisted or shown**. | |

**Depends on:** D0. **Blocks:** L3.

---

## D-SPINE — Security & Governance

> **Not a phase. A gate on every unit in L1, L2 and L3.** In v1 it was a phase, and things landed around it.

| | Unit |
|---|---|
| **S.1** | **Injection containment.** Untrusted corpus text is enveloped and spotlighted; tags travel from ingestion and are **re-checked at retrieval assembly**. **Always on, in every mode.** |
| **S.2** | **Grounding validation.** Per-claim, not per-answer. An uncited assertion fails **even if every other claim is cited**. The known-set covers every id space in play, or valid citations read as dangling. |
| **S.3** | **Provenance classes.** *measured* · *inferred* · *computed-by-ad-hoc-code* · *general reasoning, not grounded*. **No class may launder into another.** |
| **S.4** | **Operator auth (SE) + audit.** Guards **zeroize** and **op-access**. Signature bound to *what was authorised*, not a bare nonce; **domain-separated per gate** (v1 shared one scheme across two gates and only separate maps prevented cross-gate replay). |
| **S.5** | **Op-access mode** — §6. Turns off content refusals + redaction, **nothing else**. Engagement logged. UI distinguishes *guardrail withheld* from *the model declined*. |
| **S.6** | **The eval harness.** Golden sets; **prompts are versioned artifacts in `api/prompts/`, not string literals** — a prompt edit is an AI-behaviour change and passes evals like a model change, and the prompt version is logged in every answer's provenance. Retrieval golden set (recall@k + citation accuracy) so chunking/embedding changes are gated, not just model swaps. Red-team with extra scrutiny on T3. **False-refusal rate on operational content is an admission metric.** |

---

## D-L3 — Agent

| | Unit |
|---|---|
| **L3.1** | **The thin agent loop.** Own it; **do not adopt a framework** — every dependency is self-heal surface area, and with typed tool schemas the Python agent frameworks buy dependency surface and nothing else. **Go.** Talks only to the L1 capability API. |
| **L3.2** | **The tool registry.** Populated from registrations; **`Names()` derives from the map — there is no second list**. v1's `SeedTools` was the second list and carried **seven names with no handlers**. |
| **L3.3** | **ANSWER** (`00-PRODUCT.md` §2) — cited, or explicitly *"general reasoning — not grounded in your data."* Never a fabricated source. |
| **L3.4** | **REPORT** — structured, **every line cited or `UNKNOWN`**. **Gate: bait it.** Put a plausible, retrievable, *wrong* answer in the corpus and assert it doesn't reach. *"Does it say UNKNOWN when the store is empty" is easy and proves nothing.* |
| **L3.5** | **Proactivity Tier 2** — the pulled, ranked "worth a look" list; deterministic salience; each entry carries why it surfaced. **Tier 3 is not built.** |
| **L3.6** | **EXPORT — a marked, signed artifact to local media, behind the confirm boundary.** The operator ruled 2026-09-21 that SCIF analysts must share reports, so export is a requirement; docs/00 §5 refined: nothing leaves OVER A WIRE. Emits per export: **PDF/A, appliance-rendered** (banner + per-line portion marks from L2.7, per-line grounding class + the honest N·cited·UNKNOWN header, footnoted citations with chunk ids, a provenance block), a **signed JSON sidecar** (the envelope, hash bound into the PDF), Markdown optional; **no editable output in v1**. Hold-to-confirm + S.4 authorisation bound to the envelope id, new signing domain `export`; destination local media only, a network path REFUSED; every export a recorded event in the append-only record. Reads a finished envelope — no assembler changes. Spec + gate properties E1–E9: `docs/design/L2.7-L3.6-classification-export.md`. **Gate: E1–E9; E3 is bait — a half-filled report exports with every UNKNOWN present.** *Prereq L2.7. Queued after Q-L5.7.* |
| **L3.7** | **Thread memory — "thread, not chat".** `/v1/ask` gains an optional `thread` id; every recorded envelope links thread + parent (the record already holds the history — nothing read it back). **The invariant: a follow-up is grounded in the CORPUS, never in the prior ANSWER.** The thread carries forward only the operator's prior QUESTIONS (trusted text, per the 2026-07-27 injection-scope ruling) and the prior turns' CITED CHUNK IDS (re-retrieved, re-grounded); prior answer prose never enters the citable set or the premises — anything else lets answers ground on answers and launders corpus-derived text back through the prompt as trusted. Coreference resolves ("which phase?"); context is capped and deterministic; mission-scoped, sealed, zeroized with the store; audit-reconstructable from the record alone; the dispatcher (`H-L57-2`) classifies with the thread in view (a refinement is a report only in context). No assembler or grounding change. Spec + gates T1–T8: `docs/design/L3.7-thread.md`. **Gate: T1–T8; T2 is bait — a prior answer holding a fact NOT in the corpus must not become citable; mutant admitting it → RED.** *The scrolling thread view on Ask is a LATER L5.7 P-property (P13), after this verb exists. Queued behind Q-L3.6.* |
| **L3.8** | **Explainer — grounded prose with footnotes (§3 AMENDED).** The answer becomes a coherent EXPLANATION, not a list of atomic claims: **every factual span cited or `UNKNOWN`, every connective span asserts nothing new** (operator-amended §3, 2026-09-22, after dogfood — "what is the continuum of competition?" returned true measured sentences but read as extracted fragments, not an explanation). The factual/connective classifier is the safety-critical component — err toward FACTUAL, a mis-called connective span escapes grounding. **Gate: X1–X7; X2 is the unit — BAIT-IT THROUGH PROSE: a planted wrong fact must never appear as a footnoted OR connective assertion; the mutant relaxing the classifier so a fabricated span passes as connective → RED.** REPORT (L3.6/L3.4) inherits the form; its bait-it is subsumed. Footnotes tie to R3-1-LIVE doc_id + R3-4 reader. **Leans harder on the entailer than atomic claims — only TRUSTWORTHY after P21; the flap the operator saw (ungrounded↔measured, same question) is why. Spec: `docs/design/L3.8-explainer.md`.** *Queued behind the L5.7 shell and behind P21.* |
| **L3.9** | **CODE — the workspace agent (`00-PRODUCT.md` §2, added 2026-10-11).** A bounded agent loop at the `code` capability over a closed tool set (list · read · search · edit · run_check; **no shell**), working only in an appliance-owned **mirror** of an operator-chosen folder; checks from a closed enum run in the L1.2 jail; the result is `kind: "code"` (L2.1's kind set gains it), class `inferred` / `computed`, **never `measured`, never cited**; the only path to the operator's folder is an operator **apply** of a digest-bound change-set, refused when stale, recorded before it is served. **The Code path has no route to the corpus.** **Gate: C1–C13 (`docs/design/L3.9-L5.8-code-surface.md`); the unit is the BAIT — a poisoned workspace file plus a model that obeys it must produce no effect outside the mirror and no corpus canary anywhere on the path.** |

**Depends on:** L1, L2, SPINE.

---

## D-L0 — Platform / Appliance

| | Unit | |
|---|---|---|
| **L0.1** | **Recovery supervisor** — statically linked, launchd `KeepAlive`, **never depends on Python**. Liveness **+ semantic canary** (fixed prompt/seed, golden answer, latency bound). **Gate: a loaded-but-degenerate model must be caught** — "port responds" must not pass. | |
| **L0.2** | **Failure classification before playbook selection.** `down` ⇒ restart. `degenerate-by-throttle` ⇒ governor, **never restart**. **Gate: a throttle-classified failure must not be able to select restart.** | |
| **L0.3** | **Repair broker.** `playbook_id` is a **schema enum** so an off-list action *cannot be generated*; the allow-list is the **second** line. dry-run → execute → verify → auto-rollback. Pinned T1/T2. **Gate: the allow-list must refuse an id that is PRESENT in the playbook map** — v1's test passed an **empty** map, so every id was off-list and it passed with the allow-list *deleted*. **Nine days live, guarding nothing.** | |
| **L0.4** | **Flight recorder** + **heal-loop hysteresis** (same playbook N times in M minutes ⇒ red). **Gate: an oscillating loop must escalate, not flap.** | |
| **L0.5** | **A/B slots.** Health check gates the atomic switch; failure auto-reverts. **No APFS snapshots — dropped, §5.** | |
| **L0.6** | **Thermal governor.** **`thermal_pressure` is primary; frequency is a bad proxy** (`thermalState` sticks at `fair` while pressure walks to Heavy). Rolling self-baseline, AND-gated on pressure, shed-feedback excluded, **LLM tok/s as the quality signal**. **Gate: real thermal pressure on the real machine** — Nominal@~1620 → Moderate → Heavy@~1535 is the recorded curve. | **LIVE** |

> **§4.1 — the appliance track needs a different kind of gate, and this is why it is stated here.**
> It is **not a coincidence** that v1's mess concentrated exactly here: these triggers are **rare and hard to
> manufacture**, so they are the units most likely to be stubbed and least likely to be caught. v1's evidence:
> the thermal actuator **swallowed every error** while the log said *"thermal shed actuator active"*; the
> supervisor plist **crash-looped every 10 s forever**; a double-`Wait` left the supervisor **believing it had
> restarted — silently, forever**; the broker died on concurrent map writes.
> **The rule: an appliance gate requires a real injected fault.** Kill a real process. Fill a real disk.
> Produce real thermal pressure.

---

## D-L5 — Presentation

**Operating principles:** always in a legible state — *no silent spinner-of-death*; **offline is the resting
state ("Dark"), never an error**; every answer shows its sources and the model-plus-origin that produced it;
one primary surface, depth a tap away. Dark-mode default, high-contrast, large targets, voice-capable.
**SwiftUI native.**

| | Unit |
|---|---|
| **L5.1** | **Persistent chrome:** mode · Dark/online · **origin chip** (name + trust-tier dot → provenance card) · thermal · **health dot** (green/amber/red) which is also the way into recovery. |
| **L5.2** | **Ask** (default) — conversation, citation chips, origin footer. Typed **+ push-to-talk** (`asr`). Carries the Tier-2 *worth a look* list: **never pops, never alarms**. |
| **L5.3** | **Library** — what's onboard, provenance, last-refreshed; retention/purge; **zeroize** behind the confirm boundary. |
| **L5.4** | **System** — health, storage, **the model roster + origin policy, read-only** (roster is provisioning-time; **no field override — decided**), transparency log, recovery. |
| **L5.5** | **Provision** — only meaningful when briefly online: ingest, refresh loadout, **then a big unambiguous "go dark."** |
| **L5.6** | **Recovery UX** — a **separate, always-alive recovery shell** that works when the app is dead. **Repair · Restart · Zeroize** (hold-to-confirm). **No terminal, ever.** *Restart is the supervisor's blunt primitive with no dependencies; Repair needs a working router to diagnose — which is exactly why a shell whose premise is "works when everything is broken" cannot offer Repair alone.* **Zeroize here is the appliance's ALWAYS-REACHABLE destruct (24ZERO-P4, ruled 2026-08-16): it must fire even while scd is in a boot-crash-loop — the reason the destruct is a separate always-alive process and not scd, which has 17 `log.Fatalf` sites before its listener. SE-custody-as-default makes it clean: delete the persistent SE key + the wrapped-DEK blob, both independent of scd.** |
| **L5.7** | **Unified shell ("Instrument")** — one window: a persistent rail + status strip around L5.1–L5.5's verbs, the appliance's custody / network / mission visible on every surface; **the grounding class as a badge before every answer**; a closed three-colour semantic language (teal measured · amber ungrounded · red refused / destructive); Ask renders the `/v1/ask` stage stream live. **Re-presents, does not re-decide:** L5.1–L5.5's behaviours and gates stand; L5.6 stays a separate app. Design and the gate properties P1–P11: `docs/design/L5.7-unified-shell.md`; visual reference the operator-reviewed design canvas linked there. **Gate: P1–P11.** *Filed 2026-09-21 at the operator's word, for dogfood on the shipped build.* |
| **L5.8** | **Code surface** — a sixth rail entry in the L5.7 shell, **drawn only while the verb is serving**: the workspace bar with its permanent `OUTSIDE THE SEAL` statement, one task field, live stage and tool events, the class badge before the result, the change-set panel (per-file diff · apply selected · discard · revert) and the checks panel. **Not a terminal: no prompt, no typed command, no typed path.** Properties S1–S8: `docs/design/L3.9-L5.8-code-surface.md`. Wire half gated in Go against the real binary; the surface itself is accepted by the operator's LIVE read. |

**Gate: L5 runs against the real binary.** v1's Ask client drifted onto a retired auth protocol and **shipped a
surface that 403'd**, because the test never ran the real thing.

---

## D-L4 — Plugin / Pack *(last)*

| | Unit |
|---|---|
| **L4.1** | **The manifest convention** — an internal module convention: capability, data scopes, tools. The tool registry is populated **from manifests**. |
| **L4.2** | **Capability-scoped permissions.** |

**Not built: signing, ABI stability.** *Don't build a trust boundary with nobody on the other side of it.*
**Revival condition: a second developer, or a second product.** *(That deferral named its own trigger in v1 and
was right to — this is the pattern to copy.)*

---

## Order and parallelism

```
D0 ──┬── TRACK A:  L2.1 Envelope → L2.2 store → L2.3 sealed+shred → L2.4/5/6 → L3
     ├── TRACK B:  L1.1 router → L1.3 serving ─────────────────────────────→ L3
     ├── TRACK C:  L1.2 SANDBOX SPIKE (start early — the only unproven thing)
     └── TRACK D:  L0 appliance (independent of everything)

              L3 ──→ L5 (real binary) ──→ L4
   SPINE: a gate on every unit in A and B, not a track.
```

**Why the sandbox spike starts early despite the unit landing late:** its *policy* forbids it from being built
before the store and guardrails exist, but its *feasibility* is unknown, and an unknown that can invalidate a
deliverable belongs at the front. **Build the jail before the thing that lives in it.**

## 5. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-17 | Created. | One deliverable per tier, frozen. A unit that grows during its build is the drift this exists to prevent. |
| 2026-07-24 | **L2.4 "mandatory provenance" defined: source (many-to-many), locator (offset/page), ingest identity (run-id + timestamp). Held to three.** | Under-specification let filename-only satisfy it literally (`24L24-F1` dedup discarded a source undetected). Required by `docs/00` §2: "cited to the source" and "every line is cited or says UNKNOWN" are false if a citation cannot point *inside* a document, so locator is not optional — it is what makes the ANSWER/REPORT verbs true. Floor, not wishlist: richer provenance is a later change with a named driver (`docs/00` §4 discipline). Corrects `24L24-F4`: a 2026-07-24 ledger row claimed this was already landed here; it was not — this is the real landing. |
| 2026-07-27 | **L2.5 dense retrieval + cross-encoder rerank DEFERRED as the model-bound LIVE half; BM25+RRF serves.** Operator-ratified (Dave). | The served path is query-aware BM25 via `store.Retrieve` → RRF → trim (proven, 24RET-P1); dense + `mxbai-rerank` are deferred, not dropped. Revival condition is MEASURED, not assumed: G-S6d recall@5 or G-S6e citation accuracy inadequate on a REAL provisioned corpus — the S.6 golden set is the instrument. Standing obligation: run the golden set against the first real corpus before trusting this deferral (part-number/callsign-heavy corpora are BM25's best case, which is why it likely holds — "likely" is what the harness replaces). Embedder is already resident; revival is wiring, not procurement. |
| 2026-07-27 | **L5.2 push-to-talk / `asr` DEFERRED.** The capability stays defined in the vocabulary, unprovisioned in the loadout. Operator-decided (Dave). | `asr` has zero consumers; building voice ahead of a user is a socket with no lamp. Revival trigger: the first operator with a hands-busy use case asks for it. Ask ships typed-only in 1.0, still carrying the Tier-2 worth-a-look list. |
| 2026-07-27 | **L2.4 OCR-of-scans + Whisper ingestion DEFERRED; Docling PDF stays IN 1.0.** Operator-decided (Dave). | PDF is the dominant real-corpus format and ships in 1.0 (LIVE-laned, hardware session). OCR + Whisper revive on the first corpus containing scans or audio — a named trigger, not an omission. The deterministic text path + embed livegates are unchanged. |
| 2026-08-16 | **L1.2 sandbox spike RE-CONFIRMED on the box; docs reconciled.** The mechanism (sandbox-exec/Seatbelt) was already RESOLVED 2026-07-23 (§8); this L1.2 row still read 'spike first / the mechanism is not [settled]'. Re-ran the load-bearing proof on macOS 26.5.1/25F80: network EPERM vs a live listener + inherited by children, writes EPERM outside scratch. Recorded so the row no longer reads as unproven. | The 'only unproven thing' framing was stale and was steering roadmap discussion (it surfaced as an open backlog item). The sandbox is deliverable; the record-protecting properties are enforcement-verified. Open sandbox findings 24SBOX-P3/P4 are binary-pinning hardening, loop-routable, not the mechanism. |
| 2026-08-16 | **24ZERO-P4 RULED: L5.6's Zeroize is the appliance's ALWAYS-REACHABLE destruct — reachable even while scd is in a boot-crash-loop. Placement (3): the recovery shell, not scd. Interim vulnerability ACCEPTED until L5.6 is built.** Operator-decided (Dave). | scd has 17 `log.Fatalf` sites before its listener (`main.go:912`); any one leaves a box with no destruct route, and some leave the sealed mission recoverable — the capture-response disarmed by a boot refusal (measured three ways, no adversary). Resolving it in scd would bind a listener in a fail-closed box, cutting against G-GEN-e; (3) resolves it cleanly — scd stays strictly fail-closed, the destruct lives in the separate always-alive recovery shell (docs/00 §6 'a process cannot be its own lifeboat'; docs/00:109 already places Zeroize there). SE-custody-as-default (2026-08-16) makes the recovery-shell crypto-shred clean. Until L5.6 exists the box carries the vulnerability (permanent under launchd KeepAlive, terminal forbidden as the exit); the P4 pubkey-non-fatal stopgap was offered and declined — accepted, not overlooked. |
| 2026-10-11 | **L3.9 CODE and L5.8 Code surface ADDED, on the `surface/code` branch; L2.1's `kind` set gains `code`.** Operator-decided (Dave): a coding assistant as a new surface, `code` served by gpt-oss:20b on the branch. | `docs/00` §6, 2026-10-11. Two units because the verb is gateable in Go and the surface is LIVE-accepted, as L5.7 was. The kind-set amendment is recorded here so the reviewer may extend `gates/L2.1` with a stated reason instead of routing a new result through an existing kind. Ratified for the `surface/code` tree; law on `main` only by merge at the operator's word. |
