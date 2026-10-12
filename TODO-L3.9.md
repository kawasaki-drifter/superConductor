# TODO-L3.9 — builder plan, round 17 (`24CODE-P11` — `G-CODEp`'s fixture pause lever)

`REVIEW-CODE-r18.md` (`1d7851242`) accepted `G-CODEm`/`G-CODEo`'s mutant pass (round 16's work,
discharging `H-code-j`) and gated `G-CODEp` (C9, C11, C13, `24CODE-P11`) RED against the real
(unfixed) fixture, naming the exact lever: `cmd/scd/code_gate.go`'s scripted model/provider gain a
pause, gate-build-only, so `cmd/scd/code.go` stays untouched. This round built that lever. Full
writeup: `REPORT-CODE-b17.md`.

## Done this round

1. **`cmd/scd/code_gate.go` — the `G-CODEp` pause lever** (`f9176828b`): `codeScriptedModel`/
   `codeScriptedProvider` carry `runDir`; `Turn` recognizes the paused task (matched on
   `transcript[0].Content`'s trailing `"Task: CODE_GATE_PAUSE"`, since `streamTask` prefixes the
   prompt text ahead of the raw task), writes a sentinel, polls up to 10s for a second, then answers
   `CODE_GATE_RESUMED` on resume or errors (honest incomplete turn, C11) on timeout.
2. **Measured 3/4 `GCODEp_*` subtests PASS** against this round's fixture (`GCODEp_new_workspace_
   while_paused_discards_the_result`, `GCODEp_resumed_cleanly_serves_and_records_the_result`,
   `GCODEp_unresumed_pause_fails_its_turn_honestly`) — confirms the pause/supersede/discard mechanism
   itself is correct.
3. **Found, did not fix, a gate-authoring bug**: `GCODEp_close_while_paused_discards_the_result`
   (`gates/code/g_code_test.go:602`) asserts `POST /v1/code/close` returns `200`; the real handler
   and `docs/07:164` both say `204`. One-line correction, reviewer-owned file — see
   `REPORT-CODE-b17.md`'s "Gate bug found" section for the full argument.

## Measured

```
CGO_ENABLED=1 go build ./...                                                                clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
gofmt -l cmd/scd/code_gate.go                                                                clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  23 pre-existing subtests PASS, no rot; 3/4 GCODEp_* PASS; 1/4 (close-superseded) FAILs on the
  gate's own 200-vs-204 assertion, named above, not a product defect
sh scripts/citations.sh --check                                                             violations=0 (cited=408 resolving=403)
sh scripts/lineage.sh --check                                                               violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                          ok
just tripwire (foreground, to completion)                                                   deterministic subset GREEN
```

## Not mine to do this round

- **The `200`→`204` correction at `gates/code/g_code_test.go:602`** — reviewer-owned, named and
  argued in `REPORT-CODE-b17.md`.
- **The `G-CODEp` mutant pass** — reviewer instrument, blocked on the correction above landing.
- **`24CODE-P3` items (3) and (6)** — mirror root in the boot sweep/zeroize set (C2), real `refs[]`/
  `check_id` values (C8). Still fully ungated, reviewer-first, unchanged since r15/r16/r17/r18.
- **`24CODE-P9`** — unguarded-mirror-read in `ChangeSet.Files`/`Apply` (prover-filed,
  `AUDIT-FINDINGS-2026-10-12-CODE-L39-apply-mirror-blast-radius.md`), unchanged.

## HOLES

- Carried unchanged from `REPORT-CODE-b16.md`/prior `TODO-L3.9.md`: `applianceAppRoot`'s run-dir
  collision check is a string comparison, not an identity check; `code_gate.go`'s
  `applianceStoreRoot()` failure path is non-fatal, not proven safe on a `$HOME`-less box; the
  `.app`-ancestor leg of the app-root rule has no lever inside a `just run` boot. None touched or
  newly discovered this round.

## Verification commands

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...
gofmt -l cmd/scd/code_gate.go
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
