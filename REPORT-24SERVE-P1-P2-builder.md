# REPORT — `24SERVE-P2` (model-server isolation) + `24SERVE-P1` verdict half — builder

## What I built

**`24SERVE-P2` (`gates/model-server-isolation`):** applied the previously-parked `endpoint.go` default
change (`http://127.0.0.1:11434/v1` → `http://127.0.0.1:41434/v1`) now that the D-42/D-43/D-44 tripwire
jam that had blocked landing it is cleared (adjudicator rulings `f618ae593`/`6dafb9a82`). The plist
(`packaging/launchagents/com.superconductor.ollama.plist`) was already committed by the prior session.
`G-MSI-endpoint` and `G-MSI-plist` both PASS.

**`24SERVE-P1` verdict half (`gates/L0/l02` L0.2a + `gates/posture`'s `model_server` amendment):**
- `core/supervisor.Signal.ModelServerDown` / `Class.ModelServerUnresponsive`, additive to `Classify`.
- `cmd/scd/model_server_probe.go` (new): `probeModelServer()` — budgeted `GET /api/ps` + budgeted
  `POST /api/generate` against `applianceEndpoint()`'s root, `SC_MODEL_SERVER_PROBE_BUDGET` (default 5s).
- `cmd/scd/posture.go`: `postureDoc.ModelServer`, probed fresh on every `GET /v1/posture` read.

## Gate state (verbatim, trimmed)

```
$ CGO_ENABLED=1 go test -tags gate -v ./gates/model-server-isolation/
--- PASS: TestGMSIEndpoint_DefaultResolutionIsTheApplianceOwnedPort
--- PASS: TestGMSIPlist_OllamaAgentCommittedKeptAliveOnTheFrozenPort
PASS

$ CGO_ENABLED=1 go test -tags gate -v ./gates/L0/l02/
--- PASS: TestGL02a_ThrottleClassifiedNotDown
--- PASS: TestGL02b_ThrottleNeverSelectsRestart
--- PASS: TestGL02c_DownSelectsRestart
--- PASS: TestGL02d_ModelServerDownClassifiedDistinctlyFromHealthy
--- PASS: TestGL02e_ModelServerDownZeroValueStaysHealthy
--- PASS: TestGL02f_ModelServerDownDoesNotOverrideCanaryFailure
PASS

$ CGO_ENABLED=1 go test -tags gate -run TestGPOSTModelServer -v ./gates/posture/
--- PASS: TestGPOSTModelServerOK
--- PASS: TestGPOSTModelServerUnresponsiveGenerate
--- PASS: TestGPOSTModelServerUnresponsiveDown
--- PASS: TestGPOSTModelServerLive
PASS

$ CGO_ENABLED=1 go test -tags gate ./gates/posture/... ./gates/L0/... ./gates/model-server-isolation/... ./gates/heal/... ./gates/superd/...
ok all packages, no regressions
```

## Standing integrity checks

```
CGO_ENABLED=1 go build ./...                                       → clean
sh scripts/citations.sh --check                                    → violations=0
sh scripts/lineage.sh --check                                      → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/ → ok
```

## HOLES (see TODO-24SERVE-P1-builder.md and TODO-24SERVE-P2-builder.md for full detail)

- Live `launchctl`/`SMAppService` registration of `com.superconductor.ollama` — explicitly out of scope
  for `24SERVE-P2` per its own CONTRACT; operator-run acceptance step on real hardware.
- `repair.Select(ModelServerUnresponsive)` and `probe.json` wiring — explicitly out of scope for L0.2a;
  the heal-loop consumption of this classification is follow-on work.
- Which model `/api/generate` names is unpinned (no fixed roster count exists in `docs/`).
- `docs/07-APP-API.md`'s `model_server` row is staged at
  `ops/conductor/prepared-diffs/SERVE-P1-docs07-posture-model-server.md`, operator's to apply.
- Probe budget interpretation (sequential, full budget per leg vs. a combined budget) is a judgment call,
  named in TODO-24SERVE-P1-builder.md — worst case `2×budget` wall-clock on a fully wedged server.
- Committing the `41434` default ahead of live agent registration means a dev `scd` run with no override
  points at a port nothing serves until the agent exists; override via `SC_OLLAMA_ENDPOINT` or `OLLAMA_HOST`
  remains available and unchanged.

## Nothing in `gates/` touched

Only `cmd/scd/endpoint.go`, `core/supervisor/supervisor.go`, `cmd/scd/model_server_probe.go` (new),
`cmd/scd/posture.go`, `TODO-24SERVE-P1-builder.md` (new), `TODO-24SERVE-P2-builder.md`, and this report.
