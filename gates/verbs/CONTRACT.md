# `gates/verbs` — the write surface fails auth closed (BUILD-QUEUE Phase 2): the frozen contract

*Written by the reviewer **against `docs/07-APP-API.md`, without reading any verb/provision
implementation** — none exists (`cmd/agentd` is absent; there is no `/v1/ask`, `/v1/report`,
`/v1/compute`, or `/v1/provision/*` handler; `scripts/run.sh` builds only `cmd/scd` and mints no
token). That is the correct step-1 state (`gates/README.md`): the gate is frozen from here; the
builder builds to it. It boots the **real binary** and is RED until Phase 1 mints `.run/token` and
the POST handlers exist and enforce it — as intended. Read `docs/07` §2–§3 first; this does not
restate it.*

This owns **one invariant of the POST product surface: it fails authentication closed.** It is the
**write-side complement to `gates/wire`** — `gates/wire` (G-WIRE-a) gates the *read* auth floor on
`GET /v1/roster`; this gates the *verb + provision* auth floor on the six POST routes `docs/07` §3
binds. `docs/07` §2: *"every other app read **AND VERB** requires the token."* That is the only
sentence this unit enforces.

---

## What this gate does NOT own — stated first, because it is most of the verb

The substance of the verbs — the **grounded SSE envelope and the streaming anti-laundering rule**
(`docs/07` §4, §5.4–§5.6: the stream terminates in exactly one `result` envelope; an
**uncited-measured fixture terminates `ungrounded`**; an ungroundable report line is the literal
`UNKNOWN`; `token` events carry **no** provenance; injection screening bites a poisoned input) — is
**NOT gated here.** It is a **separate deferred conformance gate**, blocked on the fixture-injection
hole below (§Holes **H-verbs-a**). A green `gates/verbs` means *only* that no POST route answers
without the current token; it is **not** "the verbs produce grounded answers." Do not read it as
Phase-2-done.

*Why the split.* `docs/07` §5.4 mandates a **real-binary** verb gate driven by a "fixture corpus"
that forces a specific grounding outcome. Forcing that outcome requires the gate to control both the
retrieval corpus **and the model's proposed claims** (`services/agent/loop.go`: the loop talks only
to an injected `Model` interface — *"a gate fakes it"* — and `services/agent/answer.go:68` turns an
uncited **measured** claim into `ungrounded`). A hermetic `go test` cannot inject a Go `Model` into a
**separate process**. So the conformance gate needs a **fixture-model / fixture-corpus injection
surface at the real binary** — and `docs/` specifies none. Freezing one here would be the reviewer
**inventing architecture** (`docs/README.md`: *"the reviewer wrote a second architecture"*), the
exact disease the method forbids. So this unit gates the part of Phase 2 that is **grounded in
`docs/` and forceable without inventing a surface**; the rest waits on the hole being closed.

---

## The invariant (observed against the real binary)

*Grounded in `docs/07` §2 (per-run `.run/token`, `Authorization: Bearer`, missing/wrong ⇒ legible
`401`, never `403`; the surface never fails open) and §3 (the POST routes).*

**Every POST route in `docs/07` §3 fails authentication closed.** For `/v1/ask`, `/v1/report`,
`/v1/compute`, `/v1/provision/{ingest,refresh,dark}`:

- a request with **no token** is **`401`** — **never `200`** (a `200` is the write surface **failing
  open**: the L1.1 `available == nil` disease on the *most* sensitive surface — the verbs that invoke
  the model and can mutate state), **never `403`** (the v1 drift class);
- a request with a **wrong token** is **`401`**;
- a request with the **correct `.run/token`** is **admitted** — not `401`, not `403`. **Gated:
  G-VERBS-a.**

**Both halves are load-bearing.** The reject half alone passes a handler that `401`s *everything*
(the *"rejects everything passes 'rejects a diff'"* trap, `docs/03` §4). The accept half — a
token-bearing request is admitted — is what makes the missing-token `401` mean "the token was
missing", not "this route is closed". The accept half asserts only that **auth admitted** the
request; the handler's response *body* (an SSE envelope, an error, a 4xx on the probe body) is the
deferred substance, so any status that is not an auth rejection satisfies it.

**Uniform across phases, by construction.** The auth floor is a transport invariant `docs/07` §2
states **once** for the whole surface; gating all six POST routes here couples **no** phase's
substance to another (contrast `/v1/library`'s `last_refreshed`, which `gates/wire` deferred
precisely to avoid Phase-1↔Phase-4 coupling). `/v1/compute` (Phase 3) and `/v1/provision/*` (Phase 4)
are included because *auth-fails-closed* is identical for all of them and needs no phase substance.

---

## The gate

| Gate | Observes | Named defect it reproduces |
|---|---|---|
| **G-VERBS-a** | every POST verb/provision route: no-token ⇒ `401` (**not** `200` fail-open, **not** `403`); wrong-token ⇒ `401`; correct-token ⇒ admitted (not `401`/`403`) | reads authenticated but the verbs wired to a mux without the token middleware (split-brain fail-open on the write surface); the v1 "surface that 403'd" |

It boots the **real binary from a clean clone** via `just run` (the `G0.1`/`G-L5`/`G-WIRE` idiom — an
uncommitted file that makes the surface work is the drift this catches). It reads `.run/address` and
`.run/token`; it never guesses a port and never hardcodes a token. It reads only the response
**status** (headers flush before the SSE body), so it needs no fixture model to run.

---

## What a defect here would look like that this gate CANNOT see

- a verb that authenticates correctly but **launders** an ungrounded claim as cited (§4) — the
  deferred conformance gate, **H-verbs-a**;
- a verb that streams provenance on provisional `token` events — same;
- a report that drops an ungroundable line instead of emitting `UNKNOWN` — same;
- injection screening (`guard.Screen`) that does not bite — same.

All of these are the grounding/anti-laundering substance behind the fixture hole. This gate is the
**floor**, deliberately narrow, and says so.

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so
it cannot precede one. At acceptance (step 3), after the verb handlers exist and G-VERBS-a is green,
the reviewer writes — against the now-frozen gate and the now-existing code — at minimum, and proves
each reddens G-VERBS-a:

- **verb fail-open** — mount a verb handler without the token middleware ⇒ no-token POST returns
  `200`/stream ⇒ G-VERBS-a must red.
- **verb answers `403`** — reject a missing token with `403` instead of `401` ⇒ G-VERBS-a must red
  (the v1 class).
- **blanket reject** — `401` every request including the correctly-tokened one ⇒ the accept half of
  G-VERBS-a must red (proving the accept half is not theatre).

Until then, `mutants/` stays empty; a populated-but-unproven mutant dir would itself be the lie the
method exists to prevent.

---

## Holes (recorded, carried into `REVIEW-verbs.md`)

- **H-verbs-a (BLOCKING the Phase-2 conformance gate) — `docs/07` §5.4–§5.6 mandate a real-binary,
  fixture-corpus verb gate, but `docs/` specifies no fixture-model / fixture-corpus injection surface
  a hermetic `go test` can use to drive the verbs deterministically.** The `ungrounded`/`UNKNOWN`/
  injection-bite outcomes each require the gate to control the model's proposed claims at a *separate
  process*; the loop's `Model` is a Go interface (`services/agent/loop.go`), un-injectable across the
  process boundary. **The reviewer will not invent this surface** — that is authoring architecture
  (`docs/README.md`). **Recommendation (not a unilateral mechanism, mirroring how `gates/L5` H2
  recommended the S.6 wire manifest that `docs/07` then adopted):** the operator decides a documented
  fixture-injection surface — e.g. a `.run/`-seeded fixture corpus plus a deterministic scripted-
  `Model` mode selected by a documented flag/env — so the reviewer can freeze the §5 conformance gate
  against a real symbol rather than an invented one. Until then the grounding/anti-laundering
  substance of Phases 2–3 is gate-blocked exactly as L5.2–L5.5 were H2-blocked before this unblock.
- **H-verbs-b (carried from `gates/wire`) — the client half is LIVE.** These gates are the server
  side of the wire; the SwiftUI client's conformance is accepted **LIVE** (`docs/07` §6–§7, H1), not
  by `just gates`. Not closable from `gates/`.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
