# REPORT — `wire` (BUILD-QUEUE Phase 1: the app↔agent transport floor)

First builder action since the operator's `87d5ef9` unblock. The reviewer authored `gates/wire/`
(Phase 1, operator-pre-registered) and `gates/verbs/` (Phase 2 auth floor); no builder REPORT
existed. This builds Phase 1 to green.

## What I built

**`api/wire/wire.go` — the wire-contract manifest (new package).** The single source of truth for
the app-facing surface (docs/07 §1). A `routes` list is the one list; `Version()` is sha256 over the
canonical `(Auth, Routes)` content (the `prompts.VersionOf` discipline, docs/04 #15) — a route or auth
change that isn't reflected in a re-derived version is not constructable. `Current()` is the only
constructor that fills `Version`, so a served manifest cannot carry a version that disagrees with its
content. The auth scheme is declared **in** the manifest (docs/07 §2: so the client cannot drift onto
a retired handshake). Phase 1 enumerates only the routes the server actually serves; verb/provision
routes join when their handlers land (the version moves then, by design), because declaring a route
that 404s is the v1 drift this manifest exists to prevent.

**`cmd/scd/main.go` — extended to the app-facing agent daemon** (docs/05 §4: the agent is the one
process that binds a TCP port; BUILD-QUEUE allows extending `cmd/scd`):
- **Per-run token** (`mintToken`: 32 bytes crypto/rand, hex) written to `.run/token` mode `0600`,
  **before** `.run/address`, so `run.sh`'s wait-for-address guarantees a reader that sees the address
  sees the token (docs/07 §2).
- **`product` middleware** stamps `X-Wire-Version` on every manifest-governed response and requires
  the Bearer token, compared **constant-time**; a missing/wrong token is a legible **`401`** — never a
  `200` (fail-open, the L1.1 `available == nil` disease) and never a `403` (the v1 drift class).
- **Read surfaces:** `GET /v1/wire` (the manifest), `/v1/roster` (from `router.Manifest` entries),
  `/v1/library` (from `knowledge.Store.Retrieve`, provenance rows), `/v1/transparency` (from
  `knowledge.Store.Query`, envelopes). All serve non-nil slices (`[]`, never `null`).
- **`/v1/status`** kept as the **tokenless liveness carve-out** (docs/07 §2; the G-L5a floor is
  unchanged) — carries the wire version but is not behind auth.
- Opening `knowledge.Open` from the running daemon **discharges `store.Open`** from the A03 ledger.

No `run.sh`/`run-stop.sh` change was needed — the daemon mints the token and `run-stop` already
removes `.run/`.

## The gates' state (exact commands)

- `go test -tags gate ./gates/wire/` → **GREEN** (5.8s). G-WIRE-a (auth fails closed, `/v1/status`
  carve-out), G-WIRE-b (one wire version, header==manifest everywhere), G-WIRE-c (loopback-only),
  G-WIRE-d (roster/library/transparency decode to required-key shapes — empty arrays logged, honestly).
- `go build ./...` → exit 0; `go vet -tags gate ./gates/wire/` → exit 0.
- `go test -tags gate ./gates/L5/` → **GREEN** (status carve-out + shape intact).
- `go test -tags gate ./gates/D0/` → **GREEN** (registry/status unit gates intact).
- `go test -tags gate ./gates/antipattern/` (A03) → RED, count **25 → 24**: `store.Open` now has a
  running caller. A03 stays RED by design until every seam is wired (Phase 7; the intended discharge
  is by wiring, docs/00-via-BUILD-QUEUE north star), not something this unit greens.
- `go test -tags gate ./gates/verbs/` → RED, but the failure **moved forward one phase**: from
  ".run/token missing" to "POST /v1/ask returned 404" — Phase 1 now mints the token and boots the
  verbs harness; the 404 is the Phase-2 verb handlers, not yet built. Correct staged state.

**I cannot declare this done.** The mutants for `gates/wire` are correctly empty (a mutant patches an
implementation, so it cannot precede one); the reviewer writes them at acceptance — the six named in
`gates/wire/CONTRACT.md` §Mutants (auth fail-open, auth-403, status-behind-auth, stale-version-header,
wildcard-bind, dropped-roster-field). The reviewer's mutant pass is what makes green sufficient.

## HOLES

- **H-wire-1 — the roster is empty in Phase 1, so G-WIRE-d's roster shape is asserted on zero rows
  (logged, not checked).** No loadout is provisioned until Phase 4; serving `router.Manifest{}`'s
  (empty) entries is the honest cold state (mirrors the empty `api/prompts` catalog and empty corpus),
  **not a stub** — the handler really reads the manifest and the manifest really has no entries. The
  consequence for the reviewer: the pre-declared **`dropped roster field` mutant cannot bite until a
  non-empty roster exists** (a seeded loadout, Phase 4). Two options for the reviewer, neither mine to
  choose: (a) accept the mutant as deferred-with-Phase-4, or (b) seed a fixture loadout the daemon
  serves under a documented test flag — which would be a `docs/`/gate decision (a fixture-injection
  surface), the same class of hole as `gates/verbs` H-verbs-a. Flagged, not routed around.
- **H-wire-2 — `.run/token` is minted by the daemon, not literally by `run.sh`.** docs/07 §2 says
  "just run mints … writes to `.run/token`"; the daemon spawned by `just run` writing it (owner-only
  `0600`, atomic-before-address) satisfies that functionally and keeps a single writer. If the reviewer
  reads §2 as requiring the mint to live in `run.sh`, it is a one-line move — recorded, not assumed.
- **H-wire-3 — the read surfaces are plain HTTP handlers, not registry capabilities.** Only `status`
  is a registered capability, so only it participates in never-fired→exercised. Phase 1's reads wire
  package functions directly. If the reviewer wants the reads exercised-tracked, that is an acceptance
  decision (docs/07/BUILD-QUEUE do not require it). The "/v1/status says exercised" done-condition is
  met by the status capability, which the gate exercises on every boot.
- **H-wire-4 (carried, docs/07 §6) — the SwiftUI client is LIVE.** These gates are the server side of
  the wire; the client half is accepted LIVE (H1). Not closable from `gates/`.

## Nothing in GATES/CONTRACT I think is wrong

`gates/wire/CONTRACT.md` and `g_wire_transport_test.go` are frozen correctly and observe the right
things (required keys not a closed set; empty-array logged not failed; the off-box probe's honest
limit). The only friction is H-wire-1 (empty roster ⇒ the roster-field mutant is deferred), which is a
*sequencing* consequence of Phase 1 preceding provisioning, not a gate defect. The gate is right to
assert only `provenance` on `/v1/library` (it says so, and avoids Phase-1↔Phase-4 coupling).

Next unblocked unit: **Phase 2** (`gates/verbs` — the auth floor is now buildable once the verb
handlers exist; the full grounded-SSE conformance is blocked on `docs/07` H-verbs-a, the
fixture-injection surface, which is an operator decision), and **Phase 5 / Track B** (the supervisor
self-heal loop, which needs only `core/` and shares no package with the app work).
