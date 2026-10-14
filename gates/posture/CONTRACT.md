# `gates/posture` — `GET /v1/posture`: custody, network, and mission id, honestly attested (the frozen contract)

*Reviewer-authored FIRST, frozen against `docs/07-APP-API.md`'s `GET /v1/posture` row (§3, §8 rev 2) and
`OPEN-FINDINGS.md` `H-L57-1` (L5.7 P2 the rail/strip custody-network-mission indicators; P9 the
post-dark readback), before any implementation exists. No handler, route registration, or server-struct
field for this exists anywhere today — confirmed by direct grep
(`grep -rn "v1/posture\|handlePosture\|Posture" cmd/scd/*.go services/**/*.go` returns nothing) — so every
gate below is RED by construction: the route 404s, full stop.*

## The contract (docs/07-APP-API.md, quoted)

> `GET /v1/posture` | L5.7 rail + status strip (P2); Provision's post-dark readback (P9) | the seal's
> custody state (`cmd/scd/provision.go`, `services/seal`), the persisted go-dark state, the open mission
> id | JSON object `{custody, network, mission_id}` — three strings. `network` is `"dark"` \| `"online"`
> \| `"unknown"`; `custody`'s closed vocabulary is fixed by the reviewer's CONTRACT against what the
> server can actually attest; a value the appliance cannot establish is the literal `"unknown"` — never
> omitted, never guessed. **Requires the §2 token.** Deliberately a NEW route, not new keys on
> `/v1/status`... Read-only; re-presents, decides nothing (D-15).

## What the server can actually attest today (read from the running code, not assumed)

**Custody.** `cmd/scd/main.go:780` computes `effectiveSECustody, custodyReason :=
seal.ChooseSECustody(...)` — a pure decision between exactly two mechanisms, named by the function's own
return strings (`services/seal/custody.go:14-25`): *"Secure-Enclave custody"* or *"PBKDF2"*. Two outcomes
follow at `main.go:783-818`:
- `*missionKeyFile != "" || effectiveSECustody` → the sealed branch: a mission is provisioned, sealed at
  rest, under WHICHEVER of the two mechanisms `effectiveSECustody` picked (`provisionSealedStore`,
  `main.go:799`).
- otherwise → `main.go:814-818`: `knowledge.Open(storePath)`, logged verbatim as *"no mission key — honest
  COLD state (unsealed store...)"*.

This CONTRACT's `custody` vocabulary is fixed from exactly these three reachable states, named in the
code's own words rather than invented: **`"se"`**, **`"pbkdf2"`**, **`"unsealed"`** — plus **`"unknown"`**
for a state this gate cannot yet characterize (never a fourth guessed label). Neither `effectiveSECustody`
nor `sealed`/`store`'s mechanism is retained anywhere on the `server` struct today (`main.go:55-95`
surveyed in full: `store`, `selfStore`, `applianceDocIDs`, `loadout`, `engine`, `guardModel` — no custody
field) — serving this route requires the builder to retain it, which is implementation, not specified
further here.

**Network.** There is no network probe anywhere in this codebase, by design: `handleProvisionDark`
(`provision_refresh_dark.go:126-133`, its own doc comment) states *"DARK IS AN ENVIRONMENTAL
PROPERTY... NOT an action superConductor takes. The box does NOT touch, sever, block, or probe the
network."* So `"online"` can never be MEASURED by this appliance — only `"unknown"` (nothing attested yet)
or `"dark"` (the operator's own `POST /v1/provision/dark` acknowledgment, persisted and read back) are
honestly reachable. `"online"` stays in the closed vocabulary per docs/07's own three-member list, but no
code path in this codebase may ever produce it without a future, separately-decided network-attesting
mechanism — serving `"online"` today would be exactly the `docs/04` #2/#6 fabrication shape. Today,
`handleProvisionDark` sets no field and nothing records the acknowledgment (confirmed: the entire handler
body is a log line and a 200) — the "persisted go-dark state" docs/07 names does not exist yet; building it
is this unit's own work.

**Mission id.** `missionID := flag.String("mission-id", "default", ...)` (`main.go:548`) is read at boot
and threaded through key derivation and logging only (`provision.go:31,164,168,287`, `main.go:799` onward)
— never retained on `server` for a handler to read back, and never consulted at all on the COLD (unsealed)
branch (`main.go:814-818`'s `knowledge.Open` call does not take it). So the honest `mission_id` is the
real `-mission-id` value **only when a mission is actually sealed/open**; on the cold branch no mission is
open in any sense this flag's default could honestly stand in for, so `mission_id` is `""` — not the
string `"default"`, which would silently claim a mission exists. This mirrors the already-accepted
precedent for "nothing recorded" elsewhere on this wire (`docs/07`'s `/v1/inventory` row: `digest_source`
is `""` when nothing is recorded, never a guess).

## The frozen assertions

| id | assertion |
|---|---|
| **G-POST-auth** | `GET /v1/posture` with NO `Authorization` header is `401` (never `200` fail-open, never `403`); with a WRONG bearer token is ALSO `401` (the constant-time-compare arm — catches a special-case-only-empty-token implementation); with the real per-run token is `200`. Matches the three-arm pattern `gates/wire`'s `G-WIRE-a` already established for every other product read; `/v1/posture` carries NO liveness carve-out — unlike `/v1/status`, docs/07 is explicit that custody/mission id "do not belong on an unauthenticated route." |
| **G-POST-cold** (control) | `scd` booted with NO `-mission-key-file` (the cold/unsealed branch) serves `custody=="unsealed"`, `network=="unknown"`, `mission_id==""` on the FIRST request — no provisioning, no dark call. Without this control, a fix that hardcodes any non-"unknown"/non-"unsealed"/non-empty triple would pass a sealed-only positive test vacuously. |
| **G-POST-sealed** | `scd` booted with `-mission-key-file` set, `-se-custody=false` (forced PBKDF2 — the only mechanism this test environment can exercise without real Secure-Enclave/Keychain access), and `-mission-id` set to a value distinguishable from the `"default"` flag default, serves `custody=="pbkdf2"` (never `"se"`, never `"unsealed"`) AND `mission_id` equal to the EXACT value passed — not `"default"`, not `""`. Paired with `G-POST-cold`: a fix that serves a constant triple regardless of boot state fails one arm or the other. |
| **G-POST-dark-readback** | Before any `POST /v1/provision/dark` call, `GET /v1/posture` reports `network=="unknown"` (never `"online"` — nothing has ever measured that). After one `POST /v1/provision/dark` (200), a SUBSEQUENT, SEPARATE `GET /v1/posture` call reports `network=="dark"` — and a THIRD call, later still, reports `network=="dark"` again. This is P9's "post-dark readback": the acknowledgment must be a persisted fact the server holds, not a value returned only to the request that triggered it. |

## Why `G-POST-dark-readback` needs three reads, not one

A fix that returns `"dark"` directly in `handleProvisionDark`'s own response body (which already happens —
`{"acknowledged":true}`) but stores nothing would pass a single post-dark `/v1/posture` read if that read
raced the same request's own side effects in a test double, or if a careless fix made `/v1/posture` itself
stateful per-request rather than per-process. Reading POSTURE as a SEPARATE, LATER request — twice — is
what makes "persisted" mean something more than "echoed."

## Holes (recorded)

- **`custody=="se"` is NOT gated end-to-end here.** Forcing real Secure-Enclave custody requires an
  actual signed bundle claiming the keychain entitlement and live Keychain access — unavailable to a
  sandboxed gate run (the existing SE-custody precedent, `gates/se-custody-default`, also stops at
  unit-testing the pure `seal.ChooseSECustody` decision function directly, never a live-SE boot). The
  vocabulary names `"se"` for completeness and non-fabrication (the server must not need a fourth value to
  describe a state `ChooseSECustody` already returns); a LIVE confirmation that a signed+entitled boot
  actually serves `"se"` is an operator-run acceptance step on real hardware, the same shape every other
  SE-dependent property in this codebase already takes.
- **Not gated: what `custody`/`network`/`mission_id` read immediately after a `/v1/provision/refresh` or
  a zeroize.** Those are state transitions this route re-presents, not decides (D-15) — `G-POST-sealed`
  and `G-POST-dark-readback` establish the two states that exist at boot and after one dark call; a
  refresh/zeroize interaction is a fresh, narrower question for whichever unit builds those transitions'
  own wire visibility, if any is specified.
- **`online` is never produced by any gate here, on purpose.** No code path in this repo may honestly
  emit it yet (see "What the server can actually attest" above); a future network-attesting mechanism, if
  one is ever decided, gates that value itself rather than this unit asserting a transition it has no way
  to observe.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-10-14 | Created. `G-POST-auth/-cold/-sealed/-dark-readback`, RED at authoring (route 404s — no handler exists). | `OPEN-FINDINGS` `H-L57-1` (MED, P2+P9), next unblocked item in `ops/conductor/ADDENDUM.md`'s pinned order (`24WALR-P3`, `R3-5` server half, `24ROSTER-P1` all accepted; `/v1/posture` next) — arc slot 2, "keep the builder fed" (fewer than two RED/builder-actionable units existed: `gates/grounding-absence-scope`/`gates/grounding-absence-cap` are RED but D-40-application-blocked, not builder-actionable). |
