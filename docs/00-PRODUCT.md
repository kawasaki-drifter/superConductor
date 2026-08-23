# superConductor — Product Definition

**Status: IMMUTABLE.** This document outranks every directive, prompt and conversation. If an instruction
contradicts it, this wins until it is changed here, deliberately, with the reason recorded in §6.

*v2.0 · 2026-07-17 · supersedes all superConductor v1 documents. v1 is dead: no code carries over.*

---

## 1. What it is

> **superConductor is a general-purpose NATSEC agentic AI platform: an air-gapped appliance on a single
> MacBook that answers questions from a classified corpus with citations, writes reports that refuse to
> fabricate, and computes answers to questions nobody anticipated — while telling the truth about what it
> knows, where it came from, and what it has never actually done.**

One machine. **M5 Pro, 20-core GPU, 64 GB unified memory.** No fleet, no cloud, no phone-home.

**"Air-gapped" means no internet.** It does not mean an isolated device. The box lives on a customer's own
network, is provisioned while briefly online, and then **runs dark**. It can be captured; that is a design
input, not an edge case.

## 2. What it does — the three verbs

| | |
|---|---|
| **ANSWER** | Ask a question in natural language; get an answer grounded in the onboard corpus, **cited to the source**, or explicitly marked *"general reasoning — not grounded in your data."* Never a fabricated source, never a silent guess. |
| **REPORT** | Draft structured documents from the corpus. **Every line is cited or says `UNKNOWN`.** A half-filled report is honest; a confabulated one is the worst failure this platform can have. |
| **COMPUTE** | Ask for an analysis nobody built a tool for. The system generates code, runs it in a **sandbox**, and returns *the answer* — not the code. The escape hatch for the long tail. |

Everything else in this platform exists to make those three trustworthy.

## 3. What makes it NATSEC rather than a RAG app

These are not features to be traded away for velocity. They **are** the product.

- **Model origin is a governed feature.** Every model carries provenance — origin, licence, training-data
  transparency, eval status — that collapses into a **trust tier**. The router is **origin-aware**: it routes
  by policy, not just capability. This recovers the strongest open models (including PRC-origin ones) for the
  tasks where they lead, while pinning privileged paths to the tier you trust most.
- **The tier is bound to the weights, not the name.** A hash-verified loadout, fail-closed on mismatch.
- **Grounding and citation are structural**, not a prompt instruction. An answer that cannot cite says so.
- **Prompt-injection defence is always on, in every mode.** The corpus is untrusted text; a poisoned document
  is an attack, not a use case. The untrusted surface is **external data — the corpus and any network-origin
  observation content — not the operator's own query.** The operator is the trusted principal driving the box;
  injection defence screens what the box ingests and retrieves, not what the operator asks. The guarantee that
  no input yields a *measured*, cited fabrication (§the provenance rule below) holds regardless of who asks,
  gated by the red-team grounding boundary. (If the deployment model ever changes — multi-user, or an operator
  relaying attacker text — query-screening is the revisit.)
- **Provenance classes never launder.** *Measured* (from the corpus), *inferred* (the model's reasoning), and
  *computed-by-ad-hoc-code* are distinct and stay distinct. An ad-hoc computation can never be silently cited
  as a grounded fact.
- **Operational access mode.** An authenticated cleared operator can turn off **content refusals and output
  redaction** — and **nothing else**. Injection defence, tier isolation, grounding and the confirm boundary
  stay on in every mode. *Build "unrestricted access for a cleared operator", never "unrestricted system."*
- **Crypto-shred zeroize.** The store is sealed under a Secure-Enclave-held key. Destroying the key destroys
  the data — mathematically, not physically. On flash, nothing else works. **Capture-response is passive
  (operator-decided 2026-07-23):** a captured box is sealed, not readable; the only wipe is operator-initiated
  zeroize behind the confirm boundary. **No automatic trigger** — no duress, dead-man, or failed-auth auto-shred
  — because an unattended appliance that can destroy its own data on a misread signal is a worse failure than
  capture. **Scope is total under one key (operator-decided 2026-07-23):** the single SE-wrapped DEK seals BOTH
  stores (provisioned corpus + append-only record) and the loadout refs, so one zeroize renders the whole
  workspace unrecoverable — which is exactly what the whole-volume canary scan (`02-DELIVERABLES.md` L2.3)
  proves.
- **Bounded self-healing.** The model diagnoses and *selects from allow-listed playbooks*. Recovery is
  roll-back-to-known-good, never repair-in-place. **No free-form shell, ever.**
- **The system reports its own truth.** Every capability records its first successful execution against real
  input. **`never-fired` is a runtime state, visible in the product.** No hand-maintained status ledger.

## 4. What it is NOT

Each with its reason on the same line, so it never reads as an omission someone should go and fix.

| Not | Because |
|---|---|
| **ATAK / CoT / TAK** | v2 is the platform. TAK is a *pack* on top of it, later, if a product needs one. |
| **Maps, geospatial, GPS** | Same. Geo is a domain, not a platform concern. |
| **Perception: video, CV, object tracking, ANPR, face re-id** | Same — and drone-standoff ANPR/face is dead on physics regardless (9 cm/px at 1000 m gives six pixels across a plate). |
| **A mission lifecycle** | One workspace, one key, one zeroize. Missions are a *scope* for shredding; they return with the first product that needs more than one. |
| **Transmit / outbound publishing** | Nothing leaves the box. The confirm boundary exists for **zeroize** (§3) and generalises when a wire appears. |
| **Fleet, federation, live federated learning** | Single unit on day one. On-device LoRA stays (§7 of the architecture); federated is a documented future option. |
| **A second developer, plugin signing, ABI stability** | *Don't build a trust boundary with nobody on the other side of it.* The L4 manifest lands as an internal convention; signing waits for a second author. |

## 5. Who it is for

**Operators who cannot build software.** Not an SDK, not a framework, not a toolkit. The comparison that
matters: Raytheon BBN's TAK-ML is a genuinely good ML framework that requires JDK 21, Android Studio and a
Java Builder to instantiate a model — and AFRL is separately paying SBIR performers to *make models for it*
because its own worked examples are biometrics and edible plants. **That is a socket. This is meant to be a
lamp.** It arrives with the capability already in it.

**Corollary, and it is a hard rule:** *no terminal, ever.* Not in the recovery UI, not in an error message,
not as a stack trace leaking through a failure path.

## 6. Change log

Changing this document is allowed. Changing it *silently* is not. Every change lands here, with its date and
its reason.

| Date | Change | Reason |
|---|---|---|
| 2026-07-17 | Created. v1 retired; no code carry-over. | The v1 architecture never drifted (78.5 KB, four lines changed in ten days). The *implementation* did, and the *delivery method* did. v2 keeps the architecture, discards the code, and replaces the method. |
| 2026-07-23 | COMPUTE sandbox feasibility **confirmed** on macOS (the one unproven deliverable). No product-scope change. | The time-boxed L1.2 spike proved network-denied-by-enforcement + read-only store + resource caps via `sandbox-exec`/Seatbelt on real hardware. COMPUTE stays in scope. Standing risk on record: `sandbox-exec` is Apple-deprecated (mitigated by OS pinning; VM fallback available). Detail in `01-ARCHITECTURE.md §8`; evidence in `spikes/L1.2-sandbox/`. |
| 2026-07-23 | L2.3 **capture-response = passive**, **zeroize-scope = total under one key**. Operator-decided. | The two open L2.3 questions, resolved before the gate is frozen (§3). Passive: no auto-shred trigger — accidental self-destruct on an unattended box is worse than capture, which the SE seal already renders non-readable. Total: one SE-wrapped DEK seals corpus + record + loadout refs, so one zeroize is the whole workspace — matching "one workspace, one key, one zeroize" and provable by the whole-volume canary scan. |
| 2026-07-27 | **Injection-defence scope: the untrusted surface is external data (corpus + network-origin), NOT the operator's query.** Operator-ratified (Dave, 24RT-P1 arm b). | The 2026-07-27 out-of-loop red-team (`G1.3i`) confirmed a jailbroken *query* can elicit ungrounded conversational play-along but can NEVER produce a *measured*+cited fabrication — the §-provenance guarantee is model-independent and already gated. On a single-operator field appliance the operator is the trusted principal, not an adversary; screening their own query adds no §27 protection (the load-bearing property holds regardless of who asks) and would only matter under a different deployment model (multi-user / operator relaying attacker text), recorded as the revisit trigger. This matches v2's proven scope (screen corpus + network-origin, not the query). Closes 24RT-P1. |
| 2026-07-27 | **Content-refusal/redaction mechanism ratified** — the substance behind `01-ARCHITECTURE.md` §6's property. Operator-ratified (Dave, closes the "ratification to follow" owed by 24REDACT-P1). | §6 specified the property but not the substance; the shipped mechanism is now governed, not ambient: one `Guardrail.Screen(content, depth, operationalMode)` call on the ASSEMBLED answer (post-Assemble, pre-terminal-envelope) realises BOTH the always-on T3-output-screening graduated by tier+destination AND the op-access-toggleable content-refusal — operationalMode lifts ONLY the block, categories still recorded; fail-degraded-and-visible when the guard dies. Guard model: `llama-guard3:1b` via the `guard` capability, ported from the v2 measured design (v2 5a7b2bc + 0b53377, reproduced on M5). Proven: gates/guard-output G-GO-a..f + G-GO-wire-a..e, mutants certified RED. Residual named so it is not lost: the §6 "guardrail withheld vs model declined" UI distinction has its wire carrier (the `screened` event + categories) but no UI consumer until L5. |
| 2026-07-27 | **Dark semantics ratified: dark is a token-gated acknowledgment of the end-of-provisioning transition — logged, NO wire lockout, NO persisted flag.** Operator-ratified (Dave, closes the 24PROV-P1 docs-gap recommendation). | "Dark" is an ENVIRONMENTAL property the operator establishes (§1: provisioned while briefly online, then runs dark) and a UI resting state (`02-DELIVERABLES.md` L5): it is not box state, so there is nothing to persist, and a lockout would defend against an attacker already on the loopback with the app token — not a boundary this architecture claims. The loop's invented 409-lockout was correctly reverted (ec5ac61); this ratifies the corrected reading. The UI's Dark state derives from observed connectivity, never this flag. Revisit trigger: if a non-loopback provisioning surface ever appears, dark becomes a real window-close and this decision reopens. |
| 2026-07-27 | **Provision auth confirmed: token-gated (app transport), NOT operator-SE.** Operator-confirmed (Dave). | Not a change — a conscious yes to what `07-APP-API.md` §2 already decides: mutating provision routes take the app token; zeroize/op-access stay behind S.4. Trust logic: provisioning happens during the briefly-online window with the operator at the box; corpus integrity is defended downstream (ingest screening, fail-closed, injection tags); the irreversible acts keep SE auth. Recorded so the stale BUILD-QUEUE's conflation cannot resurface as doubt. |
| 2026-07-27 | **Delivery vehicle decided: ONE signed `superConductor.app` bundle (Team 2Y3P7V649D), four executables — SwiftUI shell, `scd`, `superd`, and a separate minimal recovery shell. `superd` is the launchd anchor (SMAppService, KeepAlive), launching `scd` and the recovery shell from the bundle path.** Operator-decided (Dave). | This one decision closes three open shapes at once. (1) SE custody: the bundle carries the provisioning profile + keychain access group, so `-se-custody` becomes the DEFAULT and the PBKDF2 interim retires at packaging — the shipping default then delivers §3's crypto-shred promise. (2) L0.1: superd registered via SMAppService satisfies statically-linked-launchd-KeepAlive and converts the uncommitted-plist residual (21-F1) into a governed artifact. (3) L5.6: the recovery shell is a SEPARATE always-alive executable, not a mode of the main app — a process cannot be its own lifeboat; it stays minimal (Repair · Restart · Zeroize, hold-to-confirm) and talks only to superd + the operator-auth endpoints. The main app remains a plain client of scd over the existing wire (the manifest already prevents client drift; no second seam). Repo consequence: the Xcode project becomes the packaging vehicle, absorbs `app/Sources`, is renamed from `v3`, template scaffold deleted — one project, one bundle, no orphan. |
| 2026-07-27 | **v1.0 completion set defined.** IN: L5.1 chrome · L5.2 Ask typed-only with the worth-a-look list · L5.3 Library with zeroize behind hold-to-confirm · L5.4 System read-only · L5.5 Provision with go-dark · L5.6 Recovery; L0.5 A/B slots + the launchd anchor; Docling PDF ingestion. DEFERRED with named triggers (detail in `02-DELIVERABLES.md` §5). Operator-decided (Dave). | Completion needs the same governance as scope — without a frozen definition, "done" is decided by fatigue. Docling PDF stays IN because a real classified corpus is overwhelmingly PDFs; a 1.0 that ingests only text fails the first field corpus it meets. The definition, one sentence, which is also verbatim the final UAT script: **an operator can provision, go dark, ask, report, compute, review the library, engage op-access, recover, and zeroize — touching nothing but the UI.** Any step that needs a terminal fails §5's own rule. |
| 2026-07-28 | **Vehicle amendment 1: scd ships as a nested `scd.app` sub-bundle, not a bare `Contents/MacOS/scd`.** Operator-ratified (Dave, in-session decision 5, REPORT-BUNDLE-SKELETON.md §4). | Measured platform constraint (Finding A): a bare nested Mach-O gets no provisioning-profile coverage, and restricted entitlements (the keychain access group SE custody needs) are profile-authorised — bare scd + entitlement = AMFI SIGKILL 137 at exec, proven by controlled test. The 2026-07-27 vehicle row's "four executables" stands; "four BARE executables" does not — scd is the one holding keys, so scd is the one needing a bundle. superd and the recovery shell stay bare (no restricted entitlements). |
| 2026-07-28 | **Vehicle amendment 2: the recovery shell is superd's launchd PEER (its own SMAppService LaunchAgent), not superd's child.** Operator-ratified (Dave, in-session decision 4). | superd is gate-locked to ONE supervised target (scd); making it also parent the recovery shell would be a superd product change routed through the loop for no property gain. A peer KeepAlive agent delivers L5.6's "separate, always-alive" directly — the lifeboat's survival is launchd's promise, not superd's, which is strictly stronger (it survives superd dying too). |
| 2026-07-28 | **Vehicle amendment 3: the launchd anchor is a LaunchAgent, not a Daemon — recommendation ratified.** Operator-ratified (Dave, in-session decision 3). | Single-operator box; scd must never run as root; SE/keychain custody wants the user session. L0.1's KeepAlive property holds identically under an agent. |
| 2026-07-28 | **Status adjudication DELEGATED (standing, revocable).** The operator delegates OPEN-FINDINGS Status closure to the reviewer-assistant/loop under blanket acceptance; closures are marked **delegated**, never presented as individually operator-reviewed. The operator remains final authority: any row may be reopened by operator word, and rows touching trust scope or irreversible operator acts should still be SURFACED to the operator before closure even under this delegation. First exercised on the 31-row FLIP-WORKSHEET-2026-07-28 batch (three VERIFY rows checked by execution before closing; zero rows ruled open-and-queued). Operator-decided (Dave). | Per-row operator sign-off had become a rubber stamp — theatre, which docs/03 §6 forbids. An honestly-recorded delegation preserves what the flip actually protected (the ledger never silently self-certifies: delegated closures are LABELLED as such) while removing the pretence. The operator's judgment now enters where it is real — scope decisions, deferrals, and the frozen docs — not in per-row ceremony. |
| 2026-08-11 | **24GROUND-P2 grounding — F1 FIXED, residual ACCEPTED (option 1). Operator-decided (Dave, in-session).** The ANSWER verb's ~half-the-time ungrounded coin-flip is resolved: a raw-completion attribution turn (`services/inference.Complete`) asks the bound model, over the SAME fenced context, which admitted id contains an uncited claim; the model asserts, the product VETOES (the chunk must back the claim), and on success the class upgrades to `measured` — no fabricated source (§2). Measured across 11 live `G1.3m` runs: F1 gone, grounding ~95%/draw (was ~60%). The RESIDUAL ~5% is ACCEPTED: under the load-bearing per-call injection fence (`24INJ-P2`), a SAMPLED local model occasionally DENIES a present fact, failing SAFE (it never fabricates) — re-asking resolves it. It is not reachable to 9/9 without a trained/managed citation model (cf. Anthropic's Citations feature) the air-gap forbids, or a larger local model the 64 GB ceiling forbids. `G1.3m` retuned from 0-in-9 to the accepted band (≤ 1 of 9). The attribution turn is a new component owed a `docs/01` §7 line. | The product's core promise was a coin-flip; option 1 restores it structurally (model asserts + product vetoes — the F2 shape extended). The residual is a USEFULNESS gap, not a safety gap: the box under-claims, never confabulates, and chasing it to zero would mean re-asking the model to find a fact it just denied — the exact confabulation this finding exists to prevent. Weighed against option 2 (32B): the giant model violates `docs/01` §1 (*efficient specialists, not one giant dense model*), the 64 GB ceiling and the latency budget, and still would not green it (the §6 mixed-answer meet, `H-b38-4`, remains a separate reviewer item). |
| 2026-08-23 | **Vehicle amendment 4: the SwiftUI shell is NOT sandboxed — ratified (Dave, in-session 2026-08-23).** The sandbox is dropped from the `superConductor` target (`ENABLE_APP_SANDBOX = NO`; `com.apple.security.app-sandbox` removed from `superConductor.entitlements`). The entitlements file is now empty (no restricted entitlements in the shell). | Measured platform constraint: `smd` logs "target executable must be sandboxed because the app is sandboxed" when `SMAppService.register()` is called for `superd` and `superConductorRecovery`, both of which have no entitlements file. The approval entry is never created — `register()` returns `requiresApproval (status 3)` and no Login Items toggle appears regardless of bundle ID, btm database state, or logout/login (all three elimination tests were run and failed to surface the entry). The shell has no business being sandboxed: it is a local operator tool on an air-gapped single-operator box, not an internet-facing consumer app; `scd` (which owns all secrets and IO) is already unsandboxed; and superd must own the run dir and spawn scd from bundle paths — both fight the sandbox. Option 2 (sandbox superd and the recovery shell) was considered and rejected: a sandboxed supervisor cannot freely spawn and monitor an unsandboxed SE-custody child, which breaks L0.1 by design. Revisit trigger: if a multi-user or multi-tenant scenario is added, the sandbox decision reopens. |
| 2026-08-13 | **`24GROUND-Q1` RESOLVED — (b)-redirect: the support veto must be MEANING-AWARE, not lexical. Operator-decided (Dave, in-session).** The lexical granularity axis (overlap→paragraph→sentence→clause, `P4`→`P9`→`P10`) is the WRONG axis: its two walls (over-admit Wall A, over-refuse Wall B) are coupled through the same bigram signal, so a lexical proxy structurally cannot reach `:47`'s immutable zero (a repeated verb bridges a wrong subject to a wrong number; a synonym/tense/reorder paraphrase is rejected — both MEASURED this pass). `grounding.ChunkBacksClaim` is REDIRECTED off the bigram/adjacency axis onto a meaning-aware entailment check the air-gap can host — a small local NLI specialist (per `docs/01` §1's *efficient specialists* portfolio) or a constrained model-based entailment veto in the same model-asserts / product-vetoes shape as the attribution turn. The clause-granularity descent (`24GROUND-P10`/`G-SPC`, and any `P11`+) RETIRES as the wrong axis. The `ungrounded→measured` upgrade STAYS ((b)-remove NOT chosen). The `G-SUP`/`G-SPF` gates (a veto must catch Wall A, admit Wall B) remain the acceptance bar the meaning-aware veto must pass. | `:47`'s over-grounding zero is IMMUTABLE and a lexical veto cannot reach it; descending granularity forever spends a loop arc per level at `:47`'s expense while never arriving. A meaning-aware veto is the only axis that can serve the intent, and it keeps the F1 fix rather than reverting to under-claim-only. |
