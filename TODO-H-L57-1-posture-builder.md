# TODO — `gates/posture` (`H-L57-1`'s `/v1/posture`), builder lane

Gated at r295 (`REVIEW-r295-gate-H-L57-1-posture.md`), CONTRACT + 4 gates (`G-POST-auth/-cold/-sealed/-dark-readback`), all RED by construction (no handler, route 404s).

## Plan

1. Add three fields to `server` (`cmd/scd/main.go`): `custody string`, `missionID string` (set once at
   boot by the SAME branch that already decides `recordRepairStore` — never re-derived), and
   `darkAcknowledged atomic.Bool` (persisted dark acknowledgment, flipped by `handleProvisionDark`).
2. Set `custody`/`bootMissionID` in both boot branches: sealed branch → `"se"`/`"pbkdf2"` from
   `effectiveSECustody` + `*missionID`; cold branch → `"unsealed"`, mission id stays `""`.
3. New `cmd/scd/posture.go`: `postureDoc` wire shape + `handlePosture` — `network` is `"dark"` if
   `darkAcknowledged.Load()` else `"unknown"`; never `"online"` (no code path can measure it).
4. Wire `mux.HandleFunc("/v1/posture", requireMethod(http.MethodGet, s.product(s.handlePosture)))`
   next to `/v1/library` — same token-gated, GET-only pattern, no `/v1/status`-style carve-out.
5. `handleProvisionDark` (`cmd/scd/provision_refresh_dark.go`): `s.darkAcknowledged.Store(true)`.

## Status: DONE — all 4 gates green

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPOST ./gates/posture/...
  TestGPOSTAuth PASS / TestGPOSTCold PASS / TestGPOSTSealed PASS / TestGPOSTDarkReadback PASS
CGO_ENABLED=1 go build ./...        — clean
sh scripts/citations.sh --check     — violations=0
sh scripts/lineage.sh --check       — violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   — ok
```

`mutants/` is empty — correctly, the reviewer writes it at acceptance.

## HOLES

See `REPORT-H-L57-1-posture.md` — nothing new beyond what CONTRACT.md's own Holes section already
named (`custody=="se"` not gated end-to-end; `"online"` never producible; refresh/zeroize transitions
not gated here).
