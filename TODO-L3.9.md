# TODO-L3.9 — builder plan, round 11 (land b10's routes; `24CODE-P5` / `G-L39-C6g`)

`REVIEW-CODE-r13.md` (`bd950ecea`) landed the stuck ledger discharge (`100a173f3`) and named the
next two builder steps in order. Both done this round.

## Done this round

1. **Committed `REPORT-CODE-b10.md`'s staged five-route work unchanged** (`4bd78cebc`):
   `cmd/scd/code.go`, `cmd/scd/main.go` (`GET /v1/code`, `POST /v1/code/check`, `GET
   /v1/code/file`, `POST /v1/code/apply`, `POST /v1/code/revert`). No further edits — the
   `a03Ledger` block that stalled it was discharged in r12/r13, not this round's to touch.
2. **`services/codeagent/changeset.go` — `G-L39-C6g` (`24CODE-P5`)** (`a79ee8218`): `ApplyRecord`
   gained an unexported `after map[string][]byte`, populated by `Apply` immediately after each
   write; `Revert` now verifies every applied path's current bytes against that capture, whole-call,
   BEFORE touching anything — refuses on any tamper-after-apply instead of silently restoring the
   pre-apply original over it. `TestGL39C6g_RevertRefusesTamperedApply` green; C6a–f unaffected.

## Measured

```
CGO_ENABLED=1 go build ./...                                               clean
CGO_ENABLED=1 go vet ./services/codeagent/...                              clean
gofmt -l services/codeagent/changeset.go cmd/scd/code.go cmd/scd/main.go   clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGL39C6 ./gates/L3.9/ 7/7 PASS (a-g)
sh scripts/citations.sh --check                                           violations=0
sh scripts/lineage.sh --check                                             violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/        ok
just tripwire (foreground, to completion)                                 deterministic subset GREEN
```

Did NOT run `gates/code`'s LIVE `TestCode` (`-tags 'gate livegate'`) this round — r13's own plan
(§5) names that the REVIEWER's next-round acceptance step, now that both commits above are at
`HEAD` for the clone-based harness to actually see. Running it myself here would be pre-empting
that acceptance, not confirming my own work differently.

## Not mine to do this round

- **The acceptance mutant pass for the five routes, and a mutant for `G-L39-C6g`.** Reviewer
  instrument for GREEN gates, per r13 §5 items 3.
- **`24CODE-P3` items (3)–(6)** — boot-sweep/zeroize, forbidden-paths reach, `/v1/status` apply
  truthfulness, real `refs[]`/`check_id` values. Still fully ungated, reviewer-first (r13 §5 item 4).
- **`H-code-f`** — reviewed OPEN at r8/r13, not re-litigated.

## HOLES

- **`cmd/scd/code.go`'s wiring-layer tamper check (`codeApplyRecord.after`, from b10) is now
  redundant** with `services/codeagent.Revert`'s own fix above. Not wrong, just duplicated. Left
  alone this round — r13 scoped this step to `changeset.go` only; whoever next touches
  `cmd/scd/code.go` can decide whether `G-CODEl`'s HTTP-level refusal reason should keep coming
  from the wiring layer's own comparison or read `Revert`'s returned error instead, with a gate in
  front of them either way.
- **`gates/L3.9/CONTRACT.md`'s change-log row for this fix is the reviewer's to write.** This round's
  commit message + `REPORT-CODE-b11.md` state what changed and why; no `gates/` file touched.
- Carried, unchanged: `H-code-g`, `H-code-i`; `§Holes` item 5 (apply-time change_set id-mismatch
  refusal, named `r9`, still deferred, still not named by any CONTRACT as owed this round).

## Verification commands

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet ./services/codeagent/... ./cmd/scd/...
gofmt -l services/codeagent/changeset.go cmd/scd/code.go cmd/scd/main.go
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.9/...
CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 ./gates/code/... -run 'TestCode$' -v   # reviewer's, next round
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
