# TODO — `gates/wire` (BUILD-QUEUE Phase 1: the app↔agent transport floor)

State entering: reviewer authored `gates/wire/` (Phase 1, operator pre-registered) + `gates/verbs/`
(Phase 2 auth floor). No builder REPORT since the `87d5ef9` unblock — I am the first builder to act
on the new frontier. Unit = **wire**. Build to `gates/wire/CONTRACT.md` + `docs/07-APP-API.md` §1–§3,§5.

## The four invariants the gate observes (against the REAL binary via `just run`)
- **G-WIRE-a** auth fails closed: authed product read `200`; no-token `401` (never `200` fail-open,
  never `403`); wrong-token `401`; `/v1/status` stays tokenless (liveness carve-out, unchanged G-L5a).
- **G-WIRE-b** one wire version: `/v1/wire` serves manifest w/ `version`; every product response carries
  `X-Wire-Version` == that version. Content-derived (prompts.VersionOf discipline).
- **G-WIRE-c** loopback-only bind (already held by cmd/scd `127.0.0.1:0`).
- **G-WIRE-d** read shapes decode: `/v1/roster` {name,capability,tier,origin,resident}, `/v1/library`
  {provenance}, `/v1/transparency` {id,time,kind,class,producer}. Required keys, empty array OK (logged).

## Build items (prioritised)
1. [x] `api/wire/wire.go` — manifest pkg: routes list = single source of truth; version = sha256 of
   canonical(auth+routes) via `wire.Version()`; `Current()` returns manifest w/ version. AuthScheme
   declared in manifest (docs/07 §2: scheme declared so client can't drift).
2. [x] Extend `cmd/scd/main.go` (the app-facing agent daemon; topology docs/05 §4 names it "agent",
   BUILD-QUEUE allows extending cmd/scd):
   - mint per-run token (32 rand bytes hex) → `.run/token` mode `0600`, written BEFORE `.run/address`
     so run.sh's wait-for-address guarantees token present.
   - open knowledge store at `<run-dir>/store.db` (discharges `store.Open`).
   - product middleware: stamp `X-Wire-Version`, enforce Bearer token (const-time), `401` on miss/wrong.
   - handlers: `/v1/wire` (manifest), `/v1/roster` (router.Manifest entries → rows; EMPTY until Phase-4
     provisioning — honest cold state, like empty prompts/corpus), `/v1/library` (store.Retrieve →
     provenance rows), `/v1/transparency` (store.Query → envelopes). Non-nil slices → `[]` not `null`.
   - keep `/v1/status` UNAUTHENTICATED (G-L5a / G-WIRE-a carve-out).
3. [x] Run `go test -tags gate ./gates/wire/` green; confirm `./gates/L5/` + `./gates/D0/` still green.

## HOLES
- **Roster is empty in Phase 1.** No loadout is provisioned (Phase 4). Serving `router.Manifest{}`'s
  (empty) entries is the honest cold state (mirrors empty `api/prompts` catalog, empty corpus). The
  reviewer's future `dropped roster field` mutant can only bite once provisioning seeds a non-empty
  roster — noted for acceptance. Not a stub: the handler really reads the manifest; the manifest is
  really empty.
- **`.run/token` minted by the daemon, not literally by `run.sh`.** docs/07 §2 says "just run mints";
  the daemon spawned by `just run` writing it (owner-only, atomic w/ address) satisfies that. If the
  reviewer wants run.sh to mint it, that is a one-line move — flag, don't block.
- **Manifest enumerates only Phase-1 routes.** docs/07 §1 says "enumerates every app-facing route";
  declaring unbuilt verb routes would advertise surfaces that 404 (the v1 drift). Phase 2 adds verb
  routes to the manifest when it builds them; the content-derived version moves then, by design.
- **gates/verbs stays RED after this** — once `.run/token` exists its harness boots, then G-VERBS-a
  reddens on POST 404 (routes unbuilt). That is Phase 2, not this unit. CONFIRMED: verbs now RED on
  "POST /v1/ask returned 404, want 401" (was "token missing") — the failure moved forward one phase.
- **Read surfaces are plain HTTP handlers, NOT registry capabilities.** Only `status` is a registered
  capability (so only it flips never-fired→exercised). Phase 1's roster/library/transparency wire
  package funcs directly. If the reviewer wants the reads to be exercised-tracked capabilities, that
  is an acceptance decision — flag, don't pre-decide.

## RESULT (all against the committed tree, clean-clone real binary)
- `go test -tags gate ./gates/wire/` → **GREEN** (5.8s). G-WIRE a/b/c/d all pass.
- `./gates/L5/` GREEN, `./gates/D0/` GREEN — status carve-out + registry intact.
- `./gates/antipattern/` (A03) RED but count **25→24**: `store.Open` discharged (now has a running
  caller via /v1/library). A03 stays RED by design until Phase 7 (memory: a03-red-is-expected-ledger).
- `./gates/verbs/` RED on Phase-2 404 (correct staged state).
</content>
