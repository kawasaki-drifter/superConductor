# BUILD-QUEUE — the ordered path from "built cores" to A03-green

**Purpose.** The L0–L5 + SPINE deterministic cores are built and mutant-accepted, but three subsystems
are **built-but-unwired**, which is why `TestA03_NoTestOnlyExports` is RED at 25 and `just gates` exits
non-zero. This queue sequences the wiring — and the remaining substance units — into **large,
self-contained phases**. Each phase is scoped so one builder session can deliver it as a block and one
reviewer pass can gate it, without needing to reconstruct context from chat.

**North star.** `just gates` fully green, **including A03** — i.e. every one of the 25 exported symbols
has a production caller reached from a real running process (`docs/04` #11/#12: *wire it or delete it; a
stub is a lie with a timestamp*). A03 goes green by **wiring**, never by deletion or a stub.

**Method order is unchanged (`docs/03` §3).** For every phase: the **reviewer authors the gate first**
(pre-registered, frozen against the contract), **then** the builder builds to green, **then** the mutant
pass accepts it. A phase is not done until its gate is green and its mutants are RED.

---

## The A03 ledger — the 25 seams, grouped by the process that must drive them

Wiring the app API alone does **not** clear A03. The 25 unwired exports belong to **three** independent
subsystems plus two substance gaps:

| Group | Seams (exported symbol → home) | Driven by | Phase |
|---|---|---|---|
| **Agent request path** | `AssembleAnswer`, `AssembleReport` (agent), `Rank` (salience), `FuseRRF`,`Trim` (funnel), `Validate`,`CanCiteAs` (grounding), `Get`,`Names` (prompts), `Screen`,`Spotlight`,`Unspotlight` (guard), `NewLoop`, `NewTool`,`NewToolRegistry` (agent), `Open` (store) | the agent daemon serving `/v1/ask`,`/v1/report` | **1–2** |
| **Self-heal loop (L0)** | `Canary`,`Classify` (supervisor), `Select` (repair-broker), `NewFlightRecorder`, `NewSlotManager` (updater) | a **supervisor daemon** — *does not exist yet* | **5** |
| **Operator auth** | `Verify` (core/auth), `Active` (guard/opaccess) | privileged-op gating on writes | **4** |
| **Plugin/pack loader (L4)** | `Load`, `NewManifest` (plugin) | tool registry populated from manifests | **6** |

**The blunt fact:** today only `cmd/scd` exists, and it serves `/v1/status` and nothing else. There is
**no agent daemon** hosting the product API and **no supervisor daemon** running the self-heal loop. Two
of the three subsystems have no process to run in. Standing those up is the spine of this queue.

---

## Two parallel tracks — DECIDED

The work runs as **two independent tracks that touch disjoint packages**, so they can be built
concurrently (e.g. in separate git worktrees, or interleaved by the drive loop) without merge collision:

- **Track A — the product surface.** Phases 1 → 2 → {3, 4, 6} → 7. Lives in `services/agent`, `api/wire`,
  `services/knowledge`, `services/plugin`, `ingestion/`, `cmd/agentd`.
- **Track B — the self-heal loop (Phase 5).** Starts **immediately, in parallel with Phase 1** — it needs
  only `core/`, which is already built, and shares no package with Track A. For a *"self-healing field AI
  that must be 100%,"* an unwired self-heal loop is a worse state to sit in than a missing Ask surface, so
  it is not queued behind the app work.

The only coordination point is **operator auth**: Track A Phase 4 wires `core/auth.Verify` +
`opaccess.Active`, which Track B's **zeroize** hook (recovery shell) also sits behind. The self-heal
*loop itself* needs none of it, so Track B proceeds independently and the zeroize hook lands whenever
Phase 4 has provided operator auth. Phase 7 (close-out) waits on **both** tracks.

---

## Phase 1 — The agent daemon: HTTP spine + wire manifest + auth + read surfaces

*Foundation. Everything app-facing rides on this.*

**Build**
- A new host process (`cmd/agentd` or an extension of `cmd/scd`): binds **loopback only**, writes/reads
  `.run/address`, and **mints a per-run token to `.run/token` (`0600`)** with `Authorization: Bearer`
  middleware returning a legible `401` on a missing/wrong token (`docs/07` §2).
- `api/wire/` manifest — **content-derived version** (the `prompts.VersionOf` discipline), served at
  `GET /v1/wire`, with `X-Wire-Version` stamped on every response (`docs/07` §1).
- Read surfaces (`docs/07` §3): `GET /v1/roster` (from `router.Manifest` — `Entry` already carries
  name/capability/tier/origin/resident), `GET /v1/transparency` (the envelope log), and `GET /v1/library`
  (onboard docs + `provenance` — the store exposes only chunk-level provenance today, so `source`/
  `last_refreshed` complete in Phase 4). Carry over `GET /v1/status`.

**Reviewer gate (first)** — the `docs/07` §5 transport floor: authenticated read is `200`, missing token
is `401`, wire-version matches the manifest, loopback-only holds (extends G-L5a/b against the real
binary).

**Discharges** `store.Open` (via Library). **Depends on** nothing new. **Done when** the real binary
serves every read authenticated and the transport-floor gate is green.

---

## Phase 2 — The agent request loop + Ask/Report verbs (SSE)

*The keystone — the largest single A03 discharge.*

**Build**
- Wire the agent loop and tool registry: `agent.NewLoop`, `agent.NewToolRegistry`, `agent.NewTool`.
- Input screening on the question: `guard.Screen`, `guard.Spotlight`/`Unspotlight` (SPINE injection seam).
- Retrieval → serve → ground → assemble, all frozen signatures:
  `funnel.FuseRRF(...) → funnel.Trim → router.Serve(ctx,"reason",class) → model →
  agent.AssembleAnswer(id,t,model,tier,promptText,claims,known)`; `agent.AssembleReport(...)` for reports;
  `salience.Rank` for Ask's Tier-2 "worth a look" list; `grounding.Validate`/`CanCiteAs`,
  `prompts.Get`/`Names` on the path.
- **SSE streaming** (`text/event-stream`): provisional `token` events + one authoritative terminal
  `result` envelope, honoring the streaming anti-laundering rule (`docs/07` §4).

**Reviewer gate (first)** — `docs/07` §5.4/§5.5 against the real binary: stream terminates in a valid
`Answer`/`Report` envelope; an **uncited-measured fixture terminates `ungrounded`**; an ungroundable
report line is the literal `UNKNOWN`; **`token` events carry no provenance**; injection screening bites a
poisoned input.

**Discharges** `AssembleAnswer`, `AssembleReport`, `Rank`, `FuseRRF`, `Trim`, `Validate`, `CanCiteAs`,
`Get`, `Names`, `Screen`, `Spotlight`, `Unspotlight`, `NewLoop`, `NewTool`, `NewToolRegistry` (~15 seams).
**Depends on** Phase 1. **Done when** `/v1/ask` and `/v1/report` stream grounded answers over a fixture
corpus and the gate is green.

---

## Phase 3 — COMPUTE + the sandbox executor (new unit)

**Build**
- The sandbox executor: model generates code → runs it in an **isolated sandbox** (no network, resource
  bounds, no fs escape — Python-in-sandbox, the one sanctioned place, `docs/05` §2) → returns **the
  answer, not the code**.
- `POST /v1/compute` → streamed terminal **computation envelope** (`kind: "computation"`,
  `class: "computed"`).

**Reviewer gate (first)** — a new unit gate: sandbox isolation (no network, no fs escape, resource cap),
result-not-code, `class == computed` (and a computed result can never be cited as measured).

**Depends on** Phase 1 (transport) + Phase 2 (agent infra). **Done when** compute answers ad-hoc
questions from sandboxed code and the isolation gate is green.

---

## Phase 4 — Provision + ingest pipeline + operator-auth on writes

**Build**
- `ingestion/` pipeline (Python `uv`, provisioning-time, outside the self-heal path, `docs/05` §2):
  **ingest** (provenance stamped at ingest; **also stamps the `last_refreshed` / document read-model that
  completes `/v1/library`**, `docs/02` §D-L5), **refresh** (loadout refresh atomicity), **dark** (the
  unambiguous seal-the-network transition).
- `POST /v1/provision/{ingest,refresh,dark}` — token-required, and **operator-auth gated** for the
  mutations: wire `core/auth.Verify` + `guard/opaccess.Active` on privileged writes (distinct from the
  app token; this is S.4 operator auth, and it also fronts zeroize).

**Reviewer gate (first)** — provenance-present-at-ingest; refresh is atomic (no half-swapped loadout);
`dark` actually seals the network; a mutating provision call without operator auth is refused.

**Discharges** `core/auth.Verify`, `guard/opaccess.Active`; completes `store.Open`'s write side.
**Depends on** Phase 1. **Done when** online provisioning stamps provenance, writes are operator-gated,
and the gate is green.

---

## Phase 5 (TRACK B) — The autonomous self-heal loop (L0) — safety-critical, runs in parallel

*Track B. Starts immediately, alongside Phase 1 — needs only `core/`, shares no package with Track A.*

**Build**
- A **supervisor daemon** run-loop that actually drives the built L0 cores:
  `supervisor.Canary → supervisor.Classify → repair-broker.Select` (allow-listed remediation) → execute →
  `flightrecorder.Record`/`Escalated` (hysteresis: an oscillating loop **escalates, not flaps**) →
  `updater.NewSlotManager` blue/green deploy with health-gated auto-revert.
- Recovery-shell (L5.6) hooks: **Restart** (supervisor's dependency-free primitive), **Repair** (needs a
  working router), **Zeroize** (hold-to-confirm, behind operator auth) — the *separate, always-alive*
  shell, not the agent HTTP layer.

**Reviewer gate (first)** — a **real-process integration** gate: inject a fault, assert the loop
detects → classifies → remediates via the allow-list → escalates on oscillation; assert a blue/green
deploy of an unhealthy build auto-reverts. This is the "operational-done" bar, not unit-green.

**Discharges** `supervisor.Canary`, `supervisor.Classify`, `repair-broker.Select`, `NewFlightRecorder`,
`NewSlotManager` (5 seams). **Depends on** `core/` only. **Done when** fault-injection drives real
recovery and the integration gate is green.

---

## Phase 6 — Plugin/pack loader wiring (L4)

**Build**
- Populate the tool registry **from manifests**: `plugin.Load`, `plugin.NewManifest` → the agent registry
  (L4.1 convention). Enforce **capability-scoped permissions** (L4.2) at tool-call time.

**Reviewer gate (first)** — the registry loads tools **only** from manifests; an off-scope tool call is
denied by capability scope; an empty/malformed pack does not silently load.

**Discharges** `plugin.Load`, `plugin.NewManifest` (2 seams). **Depends on** Phase 2 (agent registry).
**Done when** a pack's tools load, are capability-gated, and the gate is green.

---

## Phase 7 — Full-surface conformance, A03 green, LIVE sign-offs

**Build / verify**
- The complete `docs/07` §5 real-binary conformance across every endpoint.
- **Verify A03 is green** — every one of the 25 symbols now reached from a running process. This is the
  queue's exit condition.
- Record the **LIVE** obligations that `just gates` does not cover: L5 SwiftUI client conformance (H1,
  decided LIVE), L2.3 sealed+shred, L0.6 thermal governor — enumerated, owned, proven on hardware.

**Done when** `just gates` is fully green including A03, and the LIVE ledger is explicit.

---

## Dependency graph — two parallel tracks

```
TRACK A (product surface)
  Phase 1 ──┬── Phase 2 ──┬── Phase 3
            │             └── Phase 6
            ├── Phase 4 ······(provides operator auth) ····┐
            │                                              │
TRACK B (self-heal)                                        │
  Phase 5 ─────────────────────── zeroize hook ◄───────────┘
                                                           │
  Phase 7 (close-out) ◄── waits on BOTH tracks ◄───────────┘
```

Track A and Track B run concurrently from t=0 (disjoint packages). Within Track A, Phases 3 and 6 need
Phase 2's agent infra; Phase 4 is independent after Phase 1. The only A→B link is operator auth (Phase 4)
feeding Track B's zeroize hook. **Phase 7 gates everything and waits on both tracks.** Each box is a large
block with its own reviewer-authored gate — deliver whole, gate whole.
