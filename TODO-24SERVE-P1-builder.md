# TODO — `24SERVE-P1` verdict half (`gates/L0/l02` L0.2a + `gates/posture` model_server amendment) — builder

Gated this session (`gates/L0/CONTRACT.md` L0.2a amendment; `gates/posture/CONTRACT.md`'s 2026-10-14
`model_server` amendment), RED by construction at authoring. Standing pin (`ops/conductor/ADDENDUM.md`,
"MODEL SERVER: OWNED AND RESTARTABLE"): P1 ranks after P2 (now green, same session) — "the lever is only
safe against a process the appliance owns."

## Done

1. **`core/supervisor/supervisor.go`** — added `Signal.ModelServerDown bool` and
   `Class.ModelServerUnresponsive`, additive to the frozen L0.2 `Classify` signature. `Classify`'s amended
   rule: `CanaryOK` held AND `ModelServerDown` ⇒ `ModelServerUnresponsive`, never `Healthy`; `CanaryOK`
   held AND `!ModelServerDown` ⇒ `Healthy`, unchanged for every existing caller that never sets the new
   field; `!CanaryOK` branches unchanged — `ModelServerDown` is not consulted once the canary has already
   failed (L0.2a's own precedence rule, G-L02f).
2. **`cmd/scd/model_server_probe.go`** (new) — `probeModelServer()`: a budgeted `GET {root}/api/ps` AND a
   budgeted `POST {root}/api/generate`, both within `SC_MODEL_SERVER_PROBE_BUDGET` (default 5s, reusing
   `gates/ask-liveness`'s `maxSilenceSeconds` bound per the CONTRACT's own instruction not to invent a
   second number). `root` is `applianceEndpoint()` — the one resolution `24SPILL-P14` established — with
   its trailing `/v1` stripped. Returns `"ok"` iff both legs succeed; `"unresponsive"` otherwise. `/api/ps`
   alone is insufficient by design (the measured incident had the server up while generation hung) — both
   legs are called in sequence, each under its own budget via `http.Client{Timeout: budget}`.
3. **`cmd/scd/posture.go`** — `postureDoc` gains `ModelServer string \`json:"model_server"\``.
   `handlePosture` calls `probeModelServer()` fresh on every request (never cached), so the field reflects
   the model server's CURRENT state (`G-POST-model-server-live`), not a boot-time snapshot.

## Gate state

```
CGO_ENABLED=1 go test -tags gate -v ./gates/L0/l02/                                 → PASS (6/6, incl. d/e/f)
CGO_ENABLED=1 go test -tags gate -run TestGPOSTModelServer -v ./gates/posture/      → PASS (4/4)
CGO_ENABLED=1 go test -tags gate ./gates/posture/... ./gates/L0/...
  ./gates/model-server-isolation/... ./gates/heal/... ./gates/superd/...            → all ok, no regressions
CGO_ENABLED=1 go build ./...                                                        → clean
sh scripts/citations.sh --check                                                     → violations=0
sh scripts/lineage.sh --check                                                       → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                  → ok
```

## No mutants yet

No `gates/L0/mutants/` entries for L0.2a and no `gates/posture/mutants/` entries for the model_server
amendment — reviewer writes mutants at acceptance.

## HOLES

- **`repair.Select(ModelServerUnresponsive)` is deliberately NOT built here** — `gates/L0/CONTRACT.md`
  names this as an explicit hole; today's `repair` package has no case for the new class and this unit
  does not add one. A future unit decides the remediation (the Recovery lifeboat lever, SwiftUI/Track B,
  depends on `24SERVE-P2` — already green).
- **`probe.json` wiring is not built** — `gates/L0/CONTRACT.md`'s own hole: no production writer of
  `probe.json` exists yet for ANY field, so wiring `ModelServerDown` into it is follow-on work.
- **Which model the `/api/generate` probe names is unpinned** — no fixed roster model exists in `docs/`
  to pin against; the probe sends an empty JSON body (`{}`) and only checks for a 200 response, exercising
  "does scd attempt and bound a real generate call," not "does it pick the right model." Matches the
  CONTRACT's own stated hole.
- **`docs/07-APP-API.md`'s wire row is staged, not applied** —
  `ops/conductor/prepared-diffs/SERVE-P1-docs07-posture-model-server.md`, operator's to apply (docs/07 is
  not one of the four mechanically-denied constitution docs, but its own header rule routes shape changes
  through this channel per `D-15`/`R3-4`/`L3.7`/`R3-5` precedent).
- **Probe implementation detail not prescribed by the CONTRACT, so a reviewer may want to check it**: the
  two legs (`/api/ps` then `/api/generate`) run sequentially, each under the FULL `modelServerProbeBudget()`
  — not a combined budget split between them. The CONTRACT's text ("both within
  `SC_MODEL_SERVER_PROBE_BUDGET`") reads either way; sequential-full-budget-each was chosen because it is
  the simpler reading and the gate's own fixture (300ms budget, `readTimeout` 5s on the test's own client)
  comfortably tolerates either interpretation. Worst case under this choice: the probe can take up to
  `2 * budget` wall-clock before returning, which at the production default (5s) means a `/v1/posture` read
  could take up to 10s against a fully wedged server. Not gated either way; naming it as a judgment call.
