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

**Amendment (2026-10-14, `24SERVE-P1`):** the shipped `docs/07` row above does not yet carry the
`model_server` field this gate adds — staged as an additive prepared diff,
`ops/conductor/prepared-diffs/SERVE-P1-docs07-posture-model-server.md`, same channel `R3-5`'s `liveness`
event and `L3.7`'s `thread` field used ("a gate may exist before its own wire-spec row is formally
applied, provided the CONTRACT states the field shape itself"). See the amendment section below for the
full shape; this quote is left as `docs/07` shipped it, not edited in place, so the gap between the two
is visible rather than silently closed.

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
| **G-POST-model-server-ok** | With the appliance's configured model server answering BOTH a budgeted `GET {root}/api/ps` and a budgeted `POST {root}/api/generate` (`root` = `applianceEndpoint()` with its trailing `/v1` stripped — the SAME single resolution `24SPILL-P14` already established, never a second knob), `GET /v1/posture` serves `model_server=="ok"`. |
| **G-POST-model-server-unresponsive-generate** | With `/api/ps` answering but `/api/generate` exceeding the probe budget (the MEASURED incident shape, `24SERVE-P1`: the server itself is up, generation is wedged), `GET /v1/posture` serves `model_server=="unresponsive"` — never `"ok"` on the strength of `/api/ps` alone. A probe that checks only `/api/ps` passes this exact incident and is the regression this gate exists to catch. |
| **G-POST-model-server-unresponsive-down** | With the configured model-server address refusing the connection outright (both endpoints), `GET /v1/posture` serves `model_server=="unresponsive"`. |
| **G-POST-model-server-live** | `model_server` reflects the MOST RECENT probe, not a boot-time-only value: a read taken while the fixture answers both endpoints reports `"ok"`; after the fixture is flipped to hang on `/api/generate` (no restart of `scd`), a LATER read reports `"unresponsive"` within the probe budget plus a small bounded margin — polled, not a single fixed-delay read (the exact flake `gates/superd`'s own change log already names and fixed for the identical shape: a one-shot read racing an async effect). |

## Why `G-POST-dark-readback` needs three reads, not one

A fix that returns `"dark"` directly in `handleProvisionDark`'s own response body (which already happens —
`{"acknowledged":true}`) but stores nothing would pass a single post-dark `/v1/posture` read if that read
raced the same request's own side effects in a test double, or if a careless fix made `/v1/posture` itself
stateful per-request rather than per-process. Reading POSTURE as a SEPARATE, LATER request — twice — is
what makes "persisted" mean something more than "echoed."

## Amendment (2026-10-14): the `model_server` field (`24SERVE-P1`, the verdict half)

*Reopens this frozen gate (`docs/06-AUDIT.md` §3; reason recorded in the Change log below). `24SERVE-P1`
(`OPEN-FINDINGS.md`, HIGH for dogfood, operator word 2026-10-14 09:16 "Can I have options 2 and 3?"):
measured 2026-10-14 07:11–09:07, a foreign job on the host's shared Ollama left generation wedged for
~2h with no word why on the glass. The row's own words name the mechanism: "scd probes the model server
on a budget (`/api/ps` + 1-token generate under a timeout) and reports `model_server: ok|unresponsive`
on `/v1/posture` and in `probe.json`." This amendment gates the `/v1/posture` half only — `probe.json`'s
half is `gates/L0/CONTRACT.md`'s L0.2a amendment (classification) and is named there as a wiring hole,
because no production writer of `probe.json` exists yet for ANY field, not just this one.*

**The frozen number this amendment pins:** the probe is overridable via `SC_MODEL_SERVER_PROBE_BUDGET`
(a Go duration string, e.g. `"300ms"`) — gates set it short so the two unresponsive arms are not slow;
production's default, absent the override, is **5 seconds**, reusing the bound `gates/ask-liveness`
already froze for the SSE `liveness` marker (`R3-5(a)`'s `maxSilenceSeconds`) rather than inventing a
second number for the same "how long is too long to wait" question. The probe root is derived from
`applianceEndpoint()` — THE ONE RESOLUTION `24SPILL-P14` fixed — by stripping a trailing `/v1` (Ollama's
native `/api/*` routes sit at the root the OpenAI-compatible `/v1` base is layered over); this is NOT a
second endpoint knob, it is the same one with the known, fixed suffix removed.

**What "the probe" means, precisely, because both checks matter (the row's own text, and the incident):**
a budgeted `GET {root}/api/ps` (is the server itself up and tracking models) AND a budgeted
`POST {root}/api/generate` with any valid small body (does generation actually complete) — BOTH within
`SC_MODEL_SERVER_PROBE_BUDGET`. `model_server=="ok"` iff both succeed within budget; `"unresponsive"`
otherwise. **`/api/ps` alone is not sufficient** — `G-POST-model-server-unresponsive-generate` exists
specifically because the measured incident had the server answering at all (it was not fully down) while
generation itself hung; a probe that only checks `/api/ps` passes that exact incident and is the
regression this gate exists to catch.

**No caching policy, model name, or HTTP client shape is prescribed beyond the budget and the two paths
above** — that is the builder's call (`docs/03-METHOD.md` §3, "a CONTRACT states signatures, not
mechanism"), bounded only by `G-POST-model-server-live`: whatever the builder does, a state change must
reach a `/v1/posture` reader within the probe budget plus a small bounded margin, not only at boot.

## Amendment (2026-10-15, `24SERVE-P3`): the `/api/generate` leg's body must be REALISTIC

*Reopens this already-ACCEPTED amendment (`docs/06-AUDIT.md` §3; reason recorded here, same escape hatch
the model_server amendment itself used against the original `G-POST-auth/-cold/-sealed/-dark-readback`
freeze) — not because the mutant pass missed something, but because an operator-run LIVE measurement
found a hole this amendment's own "Holes" section had under-weighted as a naming question rather than a
correctness one.*

**MEASURED LIVE, not assumed** (`ops/24SERVE-P3-probe-body-evidence/README.md`, operator's session hand,
2026-10-14 20:12, against the real host `ollama serve` on `127.0.0.1:11434`): `POST /api/generate` with
the shipped body — literal `{}`, no `model` field — returns **HTTP 404** (`{"error":"model '' not found"}`)
on a server that is fully healthy. `probeModelServer` (`cmd/scd/model_server_probe.go:58`) treats any
non-200 as `"unresponsive"`, so `model_server` would read `"unresponsive"` on **every** appliance, every
time, regardless of actual health — exactly the "a verdict field that is always red is worse than none"
failure the row itself names, and the identical "signal whose reds are all noise trains its reader to
stop reading it" shape this project's own history already has (round r131 passes 158-159).

**Why `G-POST-model-server-ok`/`-live` passed anyway at acceptance.** This CONTRACT's own prior "Holes"
section said only *"which model the probe names is not pinned... the gate's fixture accepts any request
body... so it exercises does scd attempt a real generate call, not does it pick the right model."* That
framing was wrong in a way that mattered: the fixture's total permissiveness didn't just leave "which
model" unpinned, it hid that the shipped body is not a request **any** real Ollama would accept at all —
a proxy-not-effect gap, `docs/06` §0's own named shape.

> **`G-POST-model-server-body-realistic` (new).** `newModelServerFixture`'s `/api/generate` handler
> rejects (HTTP 404, mirroring the live-measured response verbatim) a request body whose `model` field is
> absent or empty; it only proceeds to the existing ok/hang behaviour once `model` is non-empty. This is
> not a new test function — it is the SAME fixture `G-POST-model-server-ok`, `-unresponsive-generate`,
> and `-live` already use, so the existing assertions ("must read `ok`" / "must transition to
> `unresponsive`") now ALSO require the probe to send a body a real server accepts. A probe sending the
> shipped literal `{}` fails `-ok` and the pre-flip half of `-live` — RED by construction, reproducing
> the live defect exactly. `-unresponsive-generate`/`-unresponsive-down` are unaffected in their own
> required verdict (both still correctly read `"unresponsive"`, now for a body reason rather than a hang
> reason on the generate leg — the hang arm itself still exercises a would-be-valid body timing out,
> since `mode==1` is checked only after the model-field check passes).

**What this amendment does NOT prescribe, same discipline as the rest of this unit.** Which specific
model name the fix uses is still the builder's call — the fixture accepts ANY non-empty `model` string,
not one pinned name. `num_predict`/`stream`/other generate options the live evidence's own third line
used to keep the call fast are named in OPEN-FINDINGS `24SERVE-P3`'s own "Fix" paragraph as the shape
that matters most for staying inside budget on a large model, but are NOT gated here — a fix that sends
a non-empty `model` with no other options satisfies every row above, and whether an un-bounded generate
call later blows the probe budget on a real roster model is `G-POST-model-server-live`'s own margin to
catch, or a fresh, separately-measured finding; neither is pre-judged here.

## Holes (recorded)

- **`probe.json` / the heal loop's own consumption of this probe is not gated here.** See
  `gates/L0/CONTRACT.md`'s L0.2a amendment and its own recorded hole: no production writer of
  `probe.json` exists yet, for any field, so wiring this probe's result into it is follow-on work, not
  this amendment's.
- **Which model the `/api/generate` probe names is STILL not pinned (narrowed, not closed, by the
  2026-10-15 amendment above).** The fixture now requires SOME non-empty `model` string, mechanically
  closing the "any body at all" gap, but it does not require that string to name a specific roster model
  — no fixed roster model exists anywhere in `docs/` to pin against (the same absence
  `gates/model-server-isolation`'s `OLLAMA_MAX_LOADED_MODELS` hole already names for a different knob);
  the gate's fixture now exercises "does scd send a body a real server would accept at all," which is
  the live defect this amendment closes, but still not "does it pick a model guaranteed resident on the
  appliance" — a fix could satisfy every row here by naming a model absent from the loadout and still be
  wrong in production, untested by this unit.
- **The Recovery lifeboat lever ("Restart model server") is not this amendment's.** It is SwiftUI
  (Track B, not loop work) and depends on `24SERVE-P2` existing first — named in `24SERVE-P1`'s own row
  and in `gates/L0/CONTRACT.md`'s L0.2a holes.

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
| 2026-10-14 | Added the `model_server` field amendment: `G-POST-model-server-ok/-unresponsive-generate/-unresponsive-down/-live`, RED at authoring (no field, no probe exists; `model_server` decodes as `""`, matching neither `"ok"` nor `"unresponsive"`). `SC_MODEL_SERVER_PROBE_BUDGET` pinned, default 5s (reusing `gates/ask-liveness`'s `maxSilenceSeconds` bound). Staged `docs/07` row at `ops/conductor/prepared-diffs/SERVE-P1-docs07-posture-model-server.md` (additive field; same channel `R3-5`/`L3.7`/`H-L57-1` used). | `24SERVE-P1` verdict half (OPEN-FINDINGS.md, HIGH for dogfood, operator word 2026-10-14 09:16 "Can I have options 2 and 3?"), ranked after `24SERVE-P2` per the MODEL SERVER pin — arc slot 2, "keep the builder fed" (same session as the `gates/L0` L0.2a amendment; together they are this round's second gated unit, since only `gates/model-server-isolation` was RED-and-waiting at session start). |
| 2026-10-15 | Reopened the (already-accepted) `model_server` amendment: `G-POST-model-server-body-realistic` — `newModelServerFixture`'s `/api/generate` handler now rejects a body with no non-empty `model` field (HTTP 404, mirroring the live-confirmed real-Ollama response verbatim), where it previously accepted any body at all. No new test function; widens the shared fixture `-ok`/`-unresponsive-generate`/`-live` already use. Verified RED at authoring against the real shipped probe (`cmd/scd/model_server_probe.go:58` sends literal `{}`): `TestGPOSTModelServerOK` and the pre-flip half of `TestGPOSTModelServerLive` both FAIL (`model_server="unresponsive"`, want `"ok"`); `-unresponsive-generate`/`-unresponsive-down` still correctly read `"unresponsive"`, now additionally exercising a would-be-valid body on the hang arm. Holes narrowed: "which model" is no longer "any body accepted," only "which specific resident model," recorded in place rather than silently dropped. | `24SERVE-P3` (OPEN-FINDINGS.md, HIGH for dogfood), confirmed LIVE by the operator's session hand 2026-10-14 20:12 against the real host Ollama (`ops/24SERVE-P3-probe-body-evidence/README.md`) after the prover's own pass 221 could not reach the network to confirm it — arc slot 2, "keep the builder fed" (zero RED/builder-actionable units existed at session start: the six units `D-40` touched were all re-verified green/accepted at r320, see `REVIEW-r320-...md`). |
