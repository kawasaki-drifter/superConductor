# 08 — The model boundary and fixture injection (the H-verbs-a spec)

> **STATUS: decisions resolved — ready for the operator to commit.** This closes hole **H-verbs-a**
> (`gates/verbs/CONTRACT.md`): the Phase-2 verb *substance* gate is blocked because there is no way to drive
> Ask/Report against a **deterministic** model, and no binding from a resolved model to a callable one.
> Resolving it reopens the largest remaining block of work — the ~15 agent-path A03 seams (`AssembleAnswer`,
> `AssembleReport`, `FuseRRF`, `Trim`, `Rank`, `Screen`, the loop). The two open choices are decided
> (recorded in §3); this reflects them. Written for Dave to commit as the spec.

---

## 0. What exists, and the one gap

The boundary is already clean and frozen:

- **`agent.Model`** (`services/agent/loop.go:41`) — the *only* thing the loop talks to:
  `Turn(ctx, transcript []Message) (Step, error)`, where a `Step` is exactly one of a final answer or a
  tool call (`docs/02` L3.1). The agent `Loop` is constructed with an injected `Model` (`NewLoop(m Model,
  …)`), a nil model refused at the door.
- **`router.Serve(ctx, cap, class)`** returns a `Session{Model Entry}` — the verified, artefact-checked
  model **metadata** (name, tier, digest, origin).

**The gap is a single missing seam:** nothing maps a resolved `router.Session` to a concrete
`agent.Model`. `router` decides *which* model and proves *it is the attested blob*; `agent` knows how to
*drive* a model; no code turns the former into the latter. Fabricating an in-process `Model` to close the
gap is the stub the method forbids (`docs/04` #11/#12), which is why the builder correctly refuses and A03
stays red. This spec adds the seam — and the honest way to test across it.

---

## 1. The provider seam

One new frozen shape, in `services/agent` (where `Model` already lives), grounded in the existing
signatures:

```go
// ModelProvider binds a resolved, artefact-verified model to a callable one. It is the ONLY place an
// Entry becomes an agent.Model; the verb handlers depend on this interface, never on a concrete engine.
type ModelProvider interface {
    // For binds the router's verified Session to a driveable Model. It NEVER re-verifies the blob
    // (router.Serve already did, and refused otherwise); it constructs the client for that Entry.
    For(ctx context.Context, s router.Session) (Model, error)
}
```

The verb handlers (`/v1/ask`, `/v1/report`, `/v1/compute`, `docs/07` §3) are constructed with a
`ModelProvider` injected — dependency injection at the daemon's composition root (`cmd/agentd`), exactly
as `router.New` and the funnel are. A handler with a nil provider is refused at construction. This is the
seam that lets the *same wiring* run against a real engine in production and a deterministic fixture under
gate.

---

## 2. Production: the LIVE engine provider (deferred, LIVE)

The production `ModelProvider` is an **Ollama / `llama-server` client** speaking the OpenAI-compatible
internal endpoint (`docs/01` §3, L1.3): it takes the `Session`'s attested model name and drives real
weights. This is a **LIVE obligation** — it needs real GGUF/MLX weights on the real box, the engine chosen
per-model and measured (`docs/01` §3, L1.3) — and is gated by a **`//go:build livegate`** conformance pass
on hardware, like L2.3 and L0.6. It is **not** in scope for the deterministic build queue; Phase 2 wires
the *seam*, not the engine.

---

## 3. Testing: the fixture provider (the deterministic half that unblocks Phase 2)

To gate verb *substance* without weights, the substance gate needs a `ModelProvider` whose `Model` is a
**deterministic scripted model**: `Turn` returns a fixed `Step` sequence for a fixed transcript. Paired
with a **fixture corpus** of known ids, this makes the whole grounding pipeline observable and
reproducible — the gate can assert:

- a proposed **measured** claim citing a **known** id survives as grounded;
- a proposed measured claim whose citation is **not** in the fixture corpus is **downgraded to
  `ungrounded`**, never shown as sourced (the anti-laundering effect, `docs/00` §3, `docs/07` §4);
- a report line with no surviving citation becomes the literal **`UNKNOWN`**;
- the SSE stream terminates in one authoritative envelope and **`token` events carry no provenance**
  (`docs/07` §4);
- `producer.prompt_version` matches the served prompt.

None of this needs a real model — the fixture *is* the "model's proposed claims," so grounding, streaming,
and provenance are tested deterministically. The real engine's *quality* is a separate LIVE concern.

### The security invariant — non-negotiable

This is an air-gapped NATSEC tool: **a path that fabricates model output must not exist in a production
build.** The fixture provider is compiled **out** of the shippable binary. A confabulation route that
could be reached in the field is a worse defect than any this project guards against.

### The injection mechanism — DECIDED: build-tag isolation

The fixture `ModelProvider` lives under a **`//go:build gate`** build tag. The substance gate builds the
daemon *with* that tag and boots it; **production builds physically cannot contain the fixture path** — the
strongest form of the security invariant above, and the reason this was chosen over a runtime flag (which
would ship an inert-but-present fabrication route) or a provisioned model (not deterministic enough to gate
grounding crisply). The auth-floor gate `gates/verbs` continues to boot the **real production binary**
(no tag); only the *substance* gate uses the fixture-tagged build. The wiring under test — grounding,
streaming, provenance — is identical across both builds; only the model's proposed claims are scripted.

### The fixture corpus — DECIDED: small committed fixture

The corpus of known citation ids the gate grounds against is a **small committed fixture under the gate**,
so the golden ids are stable, reviewable, and version-controlled — when a grounding assertion changes, the
ids it grounds against are right there in the diff, not synthesised in test code.

---

## 4. What this unblocks

With the seam and the fixture mechanism decided, the reviewer can author the **Phase-2 substance gate**
(drive fixture-model Ask/Report over the fixture corpus; assert the grounded terminal envelope, the
streaming anti-laundering rule, `UNKNOWN` report lines, prompt-version provenance), and the builder can
wire the agent path — discharging `AssembleAnswer`, `AssembleReport`, `Rank`, `FuseRRF`, `Trim`,
`Validate`, `CanCiteAs`, `Get`, `Names`, `Screen`, `Spotlight`, `Unspotlight`, `NewLoop`, `NewTool`,
`NewToolRegistry`. That is the bulk of the remaining A03 ledger, cleared by wiring at Phase 2/7 — never by
a stub. The real engine remains the LIVE obligation of §2.

---

## 5. Change log

- *(rev 1 — decisions folded in)* H-verbs-a resolution: the `agent.ModelProvider` seam
  (`router.Session → agent.Model`), the LIVE Ollama/`llama-server` provider deferred to a `livegate` pass,
  and a **`//go:build gate`**-isolated deterministic fixture provider + a **small committed fixture corpus**
  that unblocks the Phase-2 verb-substance gate — with the invariant that no fabricated-answer path ships in
  production. Ready for operator commit.
