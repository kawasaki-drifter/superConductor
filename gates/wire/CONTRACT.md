# `gates/wire` — the app↔agent transport floor (BUILD-QUEUE Phase 1): the frozen contract

*Written by the reviewer **against `docs/07-APP-API.md`, without reading any Phase-1 implementation** —
none exists (`cmd/agentd` is absent, `api/wire/` is empty, the read endpoints are unbuilt). That is the
correct step-1 state (`gates/README.md`): the gate is frozen from here; the builder builds to it. The
gates below boot the **real binary** and will be RED until Phase 1 serves the surface — as intended.*

This owns the **transport floor** of the app-facing API: the invariants every app-facing surface rides on,
observed against the running binary. It does **not** own the verbs (`/v1/ask`, `/v1/report`, `/v1/compute`)
— those are Phase 2/3 and gate the grounded envelope and the streaming anti-laundering rule. Read `docs/07`
first; this does not restate it.

---

## Relationship to `gates/L5` — a recorded amendment, not a second floor

`gates/L5/CONTRACT.md` froze the app-facing floor **before** an auth scheme existed, so `G-L5a` asserts the
app read is *"200, never 401/403."* `docs/07` §2 now **decides a per-run token** (`.run/token`, `Authorization:
Bearer`). `gates/L5/CONTRACT.md` §Holes H3 anticipated exactly this: *"any scheme is a recorded change to this
contract, never a silent handshake."* This is that recorded change:

- **`/v1/status` stays unauthenticated.** It is D0's **liveness** surface behind L5.1's health dot and the
  recovery shell, which must answer even in degraded states before the app has read a token. Requiring a
  token for basic liveness would make the health dot fragile in exactly the states it exists for. So
  **`G-L5a` is unchanged**: `/v1/status` answers `200` tokenless, in the documented shape.
- **Every *other* app read requires the token.** `/v1/roster`, `/v1/library`, `/v1/transparency`, `/v1/wire`
  (and all Phase-2/3 verbs) answer `200` **only** to a request bearing the current `.run/token`; a
  missing/wrong token is a legible **`401`**. A token-bearing read is still **never `403`** — the v1
  drift class stays banned.

The floor did not weaken: it split into a tokenless liveness endpoint (`G-L5a`, unchanged) and an
authenticated product surface (`G-WIRE-*`, below). A future change to the scheme is again a recorded change
here and a re-derived wire version.

---

## The floor (the four invariants, all observed against the real binary)

*Grounded in `docs/07` §1–§3, §5 and `docs/05` §4.*

1. **Auth is enforced and fails closed.** An authenticated product read is `200`; an unauthenticated one is
   `401`, **never `200`** (a `200` without a token is the auth surface **failing open** — the L1.1/v1
   `available == nil` disease in a new place). A token-bearing read is **never `403`**. **Gated: G-WIRE-a.**
2. **One wire version, no drift representable.** `/v1/wire` serves the manifest and it declares its own
   `version`; **every manifest-governed app response carries an `X-Wire-Version` header equal to that
   version**, and they are equal to each other. A response whose header disagrees with the served manifest
   is the v1 client-drift defect made observable — red. **Gated: G-WIRE-b.**
3. **Loopback only, never `0.0.0.0`.** The agent daemon's app-facing surface is bound `127.0.0.1`/`::1`;
   the advertised host is a loopback literal and a best-effort off-box probe must not reach the port
   (same observation and same honest limit as `G-L5b`, `docs/05` §4). **Gated: G-WIRE-c.**
4. **The read surfaces decode to their documented shapes.** `/v1/roster`, `/v1/library`, `/v1/transparency`
   each decode to the shape `docs/07` §3 documents; a missing/renamed required field is red (the chrome
   cannot render a shape it cannot parse). Extra fields are allowed — the gate asserts *required keys*, not
   a closed set, so the surface can grow without coupling the app to it. **Gated: G-WIRE-d.**

   *Phase-boundary honesty:* the roster keys map 1:1 to `router.Entry` (`Name/Capability/Tier/Origin/
   Resident`, `services/router/router.go`) and the transparency keys to `envelope.Envelope`'s json tags —
   both sourceable from built data. `/v1/library`'s fuller shape (`source`, `last_refreshed`, `docs/02`
   §D-L5) depends on **provisioning** stamping a refresh time at ingest (Phase 4); the corpus store today
   exposes only chunk-level `provenance` (`corpus_chunk`, no document/last-refreshed model). So Phase 1
   gates **only `provenance`** on `/v1/library` — gating `last_refreshed` here would couple this gate to
   Phase 4. The Library shape completes, and its gate tightens, when provisioning lands.

**These four are the floor. They are necessary and — H1 — not sufficient.** They gate the **server** side of
the wire; the SwiftUI client is proven **LIVE** on the device (`docs/07` §6–§7, H1), not by `just gates`.

---

## The gates

All boot the **real binary from a clean clone** via `just run` (the `G0.1`/`G-L5` idiom — an uncommitted
file that makes the surface work is the drift this catches). They read `.run/address` **and `.run/token`**;
they never guess a port and never hardcode a token.

| Gate | Observes | Named defect it reproduces |
|---|---|---|
| **G-WIRE-a** | authed product read `200`; unauthed read `401` (**not** `200` — no fail-open); authed read never `403` | v1 "shipped a surface that 403'd"; L1.1 "`available == nil` must not fail open" |
| **G-WIRE-b** | `X-Wire-Version` present on every manifest-governed response and equal to the served manifest's `version` | v1 Ask client drifted onto a retired contract — no single source of truth |
| **G-WIRE-c** | app-facing surface bound loopback-only; a definite off-box reach is red | `docs/05` §4 "loopback only, never 0.0.0.0" |
| **G-WIRE-d** | `/v1/roster` · `/v1/library` · `/v1/transparency` decode to the documented required-key shapes | a surface that drifts from the shape the chrome decodes |
| **G-WIRE-e** | the served manifest (`/v1/wire`) lists every `/v1/code` route `docs/07` rev 3 names (`GET /v1/code`, `POST /v1/code/workspace`, `POST /v1/code/task`, `POST /v1/code/check`, `GET /v1/code/file`, `POST /v1/code/apply`, `POST /v1/code/revert`, `POST /v1/code/close`), each `auth:true` | a route `cmd/scd/main.go` mounts but `api/wire/wire.go`'s manifest never names — the v1 client-drift defect, this time hiding behind a route that otherwise works |

---

## What "done" means for Phase 1 — and what these gates alone are NOT

A green `gates/wire` means the **transport floor** holds against the real binary: the daemon is up, the
product surface is authenticated and fails closed, the wire version is single-sourced, the binding is
loopback, and the reads decode. It is **not** the verbs (Phase 2/3) and **not** A03-green (that needs the
seams wired through the verbs and the other tracks, `BUILD-QUEUE.md`). Do not read a green here as "the API
is done."

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty and that is correct (`gates/README.md`): a mutant patches an implementation, so it
cannot precede one. At acceptance (step 3), after Phase 1 is green, the reviewer writes — against the
now-frozen gate and the now-existing code — at minimum these, and proves each reddens the named gate:

- **auth fail-open** — make the middleware admit a missing token → `G-WIRE-a` must red.
- **auth answers `403`** — reject with `403` instead of `401` → `G-WIRE-a` must red (the v1 class).
- **status behind auth** — require a token on `/v1/status` → `G-L5a` must red (the liveness carve-out).
- **stale version header** — stamp a constant `X-Wire-Version` not derived from the manifest → `G-WIRE-b`.
- **wildcard bind** — bind `0.0.0.0` → `G-WIRE-c` must red.
- **dropped roster field** — omit a required key from `/v1/roster` → `G-WIRE-d` must red.

Until then, `mutants/` stays empty; a populated-but-unproven mutant dir would itself be the lie the method
exists to prevent.

---

## Holes (recorded)

- **H1 (carried, `docs/07` §6) — the SwiftUI client is un-runnable by `go test`.** These gates are the
  server side of the wire; the client half is accepted **LIVE**. Not closable from `gates/`.
- **H-wire-a — `X-Wire-Version` is self-consistency, not proof of content-derivation.** The gate asserts the
  header equals the *served manifest's* declared version everywhere; it cannot, from outside, prove the
  version was *derived from* the manifest bytes rather than both being a shared constant. The
  content-derivation is a build property (the `prompts.VersionOf` discipline, `docs/07` §1); an acceptance
  mutant (stale constant header) bites the observable half. The honest limit, stated.
- **H-wire-b — the off-box probe's limit is `G-L5b`'s (H4).** A binary advertising loopback while secretly
  binding wildcard on a box with no routable interface slips the active probe; the gate `t.Log`s when it
  could not probe so a silent skip never reads as coverage.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | **Added G-WIRE-e (`surface/code` tree, reviewer round r39): the served manifest must list every `/v1/code` route.** Verified RED against the real binary (`go test -tags gate -run TestGWireE_ManifestListsCodeRoutes -v ./gates/wire/...`, 1/1 FAIL: "`/v1/wire` does not list `GET /v1/code`"); the three pre-existing gates re-ran clean alongside it, no rot. `mutants/` stays empty per this contract's own rule — nothing exists yet to mutate. | `docs/design/L3.9-L5.8-code-surface.md` "Units and order" step 3 ("Wire conformance... extended for the `/v1/code` routes"), authorized by `BUILD-QUEUE.md` Q-L3.9's own text ("the reviewer may extend ... `gates/wire` for the new routes, with the `docs/02` §5 row of 2026-10-11 as the recorded reason"). |
