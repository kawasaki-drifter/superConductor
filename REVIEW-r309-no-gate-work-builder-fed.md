# REVIEW-r309 — no gate work this round (arc slot 2: builder already fed)

Four RED units already wait, unbuilt, for the builder — above the slot's "two or more, stop" line
(`ops/conductor/ADDENDUM.md` arc-slot-2 rule): `gates/model-server-isolation` (G-MSI-endpoint RED,
endpoint.go patch parked at `ops/conductor/parked/24SERVE-P2-endpoint-41434.patch`; G-MSI-plist alone is
green), `gates/L0/l02` (TestGL02d/e/f, build-fails — RED by construction, `24SERVE-P1`), `gates/posture`
(TestGPOSTModelServer*, RED, `24SERVE-P1`), and `gates/grounding-frame-clause-boundary`
(TestGroundingFrameClauseBoundaryRestSubclause, RED, FCB-7/FCB-8, `24GROUND-P60`), plus
`gates/guard-adapter` (TestGGOPinF, RED, `24GUARD-P2`). Verified each by running its test directly
(verbatim RED output below), not by reading a prior report.

No acceptance debt either: `find gates -maxdepth 2 -type d -name mutants -empty` returns only
`gates/model-server-isolation/mutants`, and that unit is not fully green (above), so no unit qualifies
for phase A.

Authoring a sixth gate now would run gates further ahead of code than this slot allows. Stopping here.

## Verified RED (verbatim, trimmed)

```
$ CGO_ENABLED=1 go test -tags gate -run TestGMSI -v ./gates/model-server-isolation/
--- FAIL: TestGMSIEndpoint_DefaultResolutionIsTheApplianceOwnedPort (2.39s)
--- PASS: TestGMSIPlist_OllamaAgentCommittedKeptAliveOnTheFrozenPort (0.00s)

$ CGO_ENABLED=1 go test -tags gate -run 'TestG13|TestL0_2a|Posture' ./gates/L0/... ./gates/posture/...
gates/L0/l02/g_l02_model_server_test.go:31:58: unknown field ModelServerDown in struct literal of type supervisor.Signal
gates/L0/l02/g_l02_model_server_test.go:39:23: undefined: supervisor.ModelServerUnresponsive
FAIL	superconductor/gates/L0/l02 [build failed]

$ CGO_ENABLED=1 go test -tags gate -run TestGPOSTModelServer -v ./gates/posture/
--- FAIL: TestGPOSTModelServerOK
--- FAIL: TestGPOSTModelServerUnresponsiveGenerate
--- FAIL: TestGPOSTModelServerUnresponsiveDown
--- FAIL: TestGPOSTModelServerLive

$ CGO_ENABLED=1 go test -tags gate -run TestGroundingFrameClauseBoundaryRestSubclause -v ./gates/grounding-frame-clause-boundary/
--- FAIL: rest_subclause_shared_hedge: got ADMITTED, want REFUSED

$ CGO_ENABLED=1 go test -tags gate -run TestGGOPinF -v ./gates/guard-adapter/
--- FAIL: TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory
```
