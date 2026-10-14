# REPORT — `gates/posture` (`H-L57-1`'s `/v1/posture`), builder lane

Gated at r295 (`REVIEW-r295-gate-H-L57-1-posture.md`): CONTRACT + `G-POST-auth/-cold/-sealed/-dark-readback`,
RED by construction at authoring (no handler existed; route 404'd). All four now green.

## What I built

- **`server` struct (`cmd/scd/main.go`):** three new fields — `custody string`, `missionID string`,
  `darkAcknowledged atomic.Bool`. `custody`/`missionID` are set ONCE, inside the SAME boot branch that
  already decides `recordRepairStore` (main.go's sealed/cold `if`/`else`), never re-derived from a
  second read of `effectiveSECustody` or `*missionID` later — one vocabulary, same seam the CONTRACT's
  own "Holes" reasoning asked for.
  - Sealed branch (`*missionKeyFile != "" || effectiveSECustody`): `custody = "se"` if
    `effectiveSECustody` else `"pbkdf2"`; `missionID = *missionID` (the exact flag value).
  - Cold branch: `custody = "unsealed"`; `missionID` stays `""` — `knowledge.Open` never consults
    `-mission-id`, so no mission is open in any sense the flag's `"default"` sentinel could stand in
    for (CONTRACT.md's own argument, carried into the implementation verbatim).
- **`cmd/scd/posture.go` (new file):** `postureDoc{custody, network, mission_id}` + `handlePosture`.
  `network` is `"dark"` if `s.darkAcknowledged.Load()`, else `"unknown"` — `"online"` is never emitted
  by any code path, matching CONTRACT.md's "no mechanism exists to measure it" argument.
- **Route wiring (`main.go`, next to `/v1/library`):**
  `mux.HandleFunc("/v1/posture", requireMethod(http.MethodGet, s.product(s.handlePosture)))` — same
  token-gated, GET-only pattern every other read but `/v1/status` uses; no liveness carve-out, per
  CONTRACT's explicit "custody posture and a mission id do not belong on an unauthenticated route."
- **`cmd/scd/provision_refresh_dark.go`:** `handleProvisionDark` now does
  `s.darkAcknowledged.Store(true)` before responding — a persisted fact on the server, not a value
  echoed only to the triggering request, which is what makes `G-POST-dark-readback`'s three-read
  shape (unknown → dark → dark-again, on separate later requests) non-vacuous.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPOST ./gates/posture/...
=== RUN   TestGPOSTAuth
--- PASS: TestGPOSTAuth (1.91s)
=== RUN   TestGPOSTCold
--- PASS: TestGPOSTCold (1.70s)
=== RUN   TestGPOSTSealed
--- PASS: TestGPOSTSealed (3.85s)
=== RUN   TestGPOSTDarkReadback
--- PASS: TestGPOSTDarkReadback (1.85s)
PASS
```

Integrity checks run after the change, all clean:

```
CGO_ENABLED=1 go build ./...                                       # clean
CGO_ENABLED=1 go vet ./cmd/scd/...                                  # clean
sh scripts/citations.sh --check                                    # violations=0
sh scripts/lineage.sh --check                                      # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
```

`gates/posture/mutants/` is empty — correctly: a mutant patches an implementation, and the reviewer
writes it at acceptance, not the builder.

## HOLES

Nothing new beyond what the reviewer's own CONTRACT.md already recorded and that I re-confirmed while
implementing — repeating here only because §7 of the builder prompt calls this the highest-value output:

- **`custody=="se"` stays ungated end-to-end**, same limit `gates/se-custody-default` already accepts:
  this environment cannot force a live, signed+entitled Secure-Enclave boot. The vocabulary is wired
  (`custody = "se"` fires whenever `effectiveSECustody` is true, same boolean `provisionSealedStore`
  itself gates on) but no gate here ever sets that boolean true — a LIVE confirmation on real signed
  hardware is the operator-run acceptance step CONTRACT.md already named, not new work I found.
- **`"online"` is structurally unreachable** — I did not add a code path that could ever set it, by
  design (CONTRACT.md's own argument, and `handleProvisionDark`'s doc comment). Flagging only so a
  future reader doesn't mistake this for an oversight rather than the intended closed vocabulary.
- **Not built: posture immediately after `/v1/provision/refresh` or a zeroize.** `custody`/`missionID`
  are set ONCE at boot and never re-derived on a refresh (refresh swaps the loadout/roster, not the
  seal) or on a zeroize (which exits the process). I did not add any new state transition here — D-15
  ("re-presents, decides nothing") reads to me as exactly "this route doesn't need to react to those,"
  but I'm recording the judgment call rather than silently assuming it, per CONTRACT.md's own Hole.
- **One naming note, not a disagreement:** CONTRACT.md's prose default-cases `missionID` to `""` on the
  cold branch "not the string `'default'`." I implemented this by simply never writing `bootMissionID`
  on that branch (it is declared `:= ""` and the cold branch has no assignment to it) rather than an
  explicit `missionID = ""` — behaviourally identical, flagging only because a future reader diffing
  the two branches side-by-side might wonder why one assigns and the other doesn't.

No disagreement with `GATES.md`/`CONTRACT.md` — the vocabulary, the three-read dark-readback shape, and
the SE/online Holes all implemented exactly as specified.

## Commands run, in order

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPOST ./gates/posture/...   # confirmed RED first
# ... implementation ...
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPOST ./gates/posture/...   # now green
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
CGO_ENABLED=1 go vet ./cmd/scd/...
```
