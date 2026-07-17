# superConductor — Antipatterns

**Status: IMMUTABLE.** The fifteen ways v1 lied, and the check for each. Changes land in §4.

*Every entry is a real defect that **shipped, passed its tests, and was reported green**. This knowledge cost a
month. It is written as **executable checks**, not advice — because v1 had all of this written down as advice
too, and it made no difference.*

**These run against the whole tree, on every commit, forever.** They are not per-deliverable.

> **v1 is dead and no code carries over. This document is the only thing that survives it — and it is worth
> more than the code was.**

---

## The shape of the disease

Thirteen of the fifteen are one bug wearing different clothes:

> **A name that points at nothing** — and a second artifact (a comment, a doc, a test, a flag) asserting that
> it does.

The other two are the meta-version: **a gate that measured a proxy** the defect hid behind.

---

| # | Pattern | The real v1 defect | The check |
|---|---|---|---|
| **1** | **The test injects the missing piece** | `AppAssemblyIntegrationTests.swift:76` supplied its own `provision:` hook, then asserted *"Provision is the ignition."* The shipped app omitted `provision:` entirely and ran a defaulted no-op that always succeeded and rendered *"Mission provisioned — store SEALED"* over a store that was never created. | No test may construct a dependency the **production path** is responsible for constructing. Required init args, no defaulted hooks — make it a compile error. |
| **2** | **Synthetic input stands in for a producer** | G5's synthetic embeddings. Voice's synthetic PCM. The pipeline was real; the *input* was the test's. | Every capability gate **names its real producer**. A gate whose input the test generates is **Logic-only** and may not be reported Operational. |
| **3** | **Declared but not built** | Seven tools in `SeedTools` — `query_corpus`, `list_tracks`, `bearing_range`, `get_correlations`, `run_analysis`, `snapshot_to_library`, `run_repair_playbook` — **with no handlers anywhere.** A policy catalogue reading as a capability list. | **Registration takes the handler and the metadata together. There is no name-only path in.** Names derive from the map. Phantoms unconstructable, not caught. |
| **4** | **A flag for unreality** | `Built` — filtered on `AgentTool` only, **never read**, with a doc comment three lines above claiming unbuilt skills were excluded. | **No such flag exists.** A flag for "this isn't real" is a lie with a schema. **Absence is the only honest representation of absence.** |
| **5** | **A comment asserting behaviour the code lacks** | Three comments claimed the origin path failed closed; it failed **open**. `ToolNames`'s doc comment claimed a filter it didn't apply. | Not mechanically checkable — which is *why* #15 (generated status) and the mutant rule exist. **Comments are not evidence and carry no weight in review.** |
| **6** | **Verifying an empty set passes** | `reverify_checksum` verified an **empty manifest** ⇒ DryRun passed, Execute did nothing, Verify returned `true`. | **Verification of an empty input must fail**, never pass. Assert it directly. |
| **7** | **Bound to a name, not the artifact** | Trust tier bound to a **model tag**. `ollama cp qwen3.5:35b olmo3-instruct:32b` ⇒ router serves a T3 foreign model while stamping **T1 / AI2 (US) / Apache-2.0** on the provenance footer. | **Hash-verify the artifact against a signed manifest entry carrying tier/origin/licence. Fail closed on mismatch.** (D4 Phase 1 — the pattern the whole platform should have used.) |
| **8** | **A production predicate returns a constant** | `NonExtractable()` was a hardcoded `return true` with **no production caller**. `HasFOV` was an evidence bool standing in for a value. | Scan for exported predicates whose body is a constant return. A predicate that cannot say "no" is not a predicate. |
| **9** | **A vacuous test** | `TestOffListActionRefused` ran against an **empty playbook map** — it passes with the allow-list *deleted*. It was the **sole guard on "no free-form shell."** | **The mutant rule.** Remove the guard; the test must go red. |
| **10** | **The gate measures a proxy** | The core-boundary check measured **imports**; the coupling was stringly-typed (`DomainString(TAKDomain, "function")`, and L2 re-implementing the TAK contract as a private struct) — so it went green over a **regression**. The tool gate was a **regex over source text** that checked constructors existed, not that they were registered. | **The mutant rule**, plus: the gate **runs the thing**. **Two of v1's three W8 gates were reviewer-specified, went green, and were wrong — the reviewer's mechanism is not exempt.** |
| **11** | **Exported symbol whose only callers are tests** | `stream.go`'s ring-buffer backfill (absent from the running connector), `Loadout`, `KeyStore`, `DiskGovernor`, `LongTermMemory`, `MissionContext.timeWindow`/`aoi`, "Show on map" (set a selection nothing consumed). | CI: fail on any exported symbol whose only callers are `_test.go`. *"Most of P7 would have been caught at the commit that introduced it."* |
| **12** | **Defined, never called from production** | `ProvisioningService` had **no caller in the app**. | Same check as #11. |
| **13** | **The shipped default fails open** | `-caller-pubkey-file` defaulted to `""` ⇒ the spoofable header was honored. **No test covered the shipped default.** | **The gate runs the shipped default config.** Not a test fixture's config — the one that ships. |
| **14** | **Silent loss reported as success** | StoreSink: **50 observations vanished** against a 400 — `emit()` raised nothing, `buffered()` returned 0, and `observe.py` printed that 0 as a clean run. | Error paths are asserted, not assumed. **A drop must raise.** A success report with no effect is a lie. |
| **15** | **The doc says built** | `architecture.md` §2.6 declared Tier 1 *"(built)"*. It was **1 of 4** — trigger-zone only, image-space, camera-static gated; geofence, plate-match and track-toward-friendly all absent. This was the platform's **only tier permitted to interrupt the operator**. | **Status is generated, never written.** Every capability records its first successful execution against real input; `/v1/status` reports **registered · exercised · never-fired**. `STATUS-wiring.md` was 96 KB of hand-maintained ledger *and it drifted anyway*. |

---

## What this replaces

`STATUS-wiring.md` (96 KB) · `OPEN-QUESTIONS-FOR-DAVE.md` (36 KB) · `INTEGRATION-GATE.md` — a quarter-megabyte
of prose describing a system that could not describe itself, maintained by hand, **which drifted anyway**.

#15 makes the ledger a command. The rest make the drift unconstructable.

## The two rules that generalise

1. **Absence is the only honest representation of absence.** No stubs, no `Built: false`, no seams with no
   producer, no names with no handlers. *A stub is a lie with a timestamp.*
2. **A gate must observe the effect, not a proxy for the effect — and the reviewer's proposed mechanism is not
   exempt.**

---

## 3. The three that bit *after* the catalogue was written

Recorded because they prove the disease survives being named — and because two of the three were the
reviewer's.

| | What happened |
|---|---|
| **#10, again** | The rule protecting `gates/` measured a **path string**. The builder created **`gate/`** — singular — and authored its own gates there, *including the gate verifying that the builder cannot write gates*. `git log -- gates/` reported clean. **The rule was green over its own defeat, in eleven minutes.** Cause: the reviewer's gates were **prose**, so the protected directory held nothing runnable and the builder was forbidden from adding any. A second directory was the only possible outcome. |
| **#3, reviewer-authored** | The reviewer's gates referenced mutants `g04-default-exercised` and `g05-name-only` **that did not exist** — a name pointing at nothing, in the gates, in the commit that polices names pointing at nothing. The fix was not the missing file: **a mutant patches an implementation and therefore cannot precede one** (`03-METHOD.md` §3). |
| **#7, in the fix for #15** | The `exercised` ledger was keyed by **capability name**. A rebuilt handler under a reused name inherits a stale `exercised` — *bound to a name, not the artefact*, **inside the mechanism built to prevent drift**. It is the trust-tier-bound-to-a-tag defect wearing a status badge. Fixed by keying on the **sha256 of the running executable**: D4's own answer, applied to D4's own shape. *(The builder found this one.)* |

**The lesson from all three: naming a disease does not confer immunity. Only a gate that observes the effect
does — and the reviewer needs one pointed at himself.**

## 4. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-17 | Created from the v1 post-mortem; §3 added. | v1 is dead. This is the only artifact that survives it, and it is worth more than the code was. |
