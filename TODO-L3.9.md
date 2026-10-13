# TODO-L3.9 — builder plan, round 35 (`24CODE-P28` — `G-CODEag` built, mutants pending)

Stale since round 17; refreshed. Full current history lives in `REVIEW-CODE-r*.md`/`REPORT-CODE-b*.md`
in round order — this file is a pointer, not a duplicate ledger.

`REVIEW-CODE-r36.md` (`298a80e9e`) accepted `G-CODEaf`'s mutant pass (`24CODE-P27` DONE pending the
sweep citation) and gated `G-CODEag` (`24CODE-P28`, D-C2's own ruling) RED: a task's own `run_check`
is a jailed, mirror-writing subprocess exactly like an operator-direct check, but `G-CODEp` forbids
refusing it — ending a session must WAIT for it, not refuse or race it, and the same property extends
to zeroize (which must wait for either kind, never refuse). This round (b35, `81c5ac535`) built it:
`runTaskCheck` (new), `taskCheckRunning`/`taskCheckDone`/`checkDone`/`endingDone` on `codeEngine`,
`openWorkspace`/`closeSession` now wait on a task-check instead of ignoring it, `endSessionForZeroize`
(new) replaces the zeroize shred path's `closeSession()` call, and `code_gate.go` gains the two named
fixture markers. All five new subtests green, all pre-existing subtests green, no rot. Full writeup:
`REPORT-CODE-b35.md`.

## Not mine to do this round

- **`G-CODEag`'s three acceptance mutants** — reviewer-owned (`gates/code/CONTRACT.md` names them:
  skip the wait in `closeSession`; skip it on the zeroize path; let a `run_check` start after the
  session is marked ending). Blocked on nothing — the fix is green and committed.
- **The full-unit `gates/code` sweep citation for `24CODE-P27`** — parked to the operator's hand per
  `ops/conductor/ADDENDUM.md` §0 (this tree's reviewer no longer runs it).
- **`24CODE-P3` items (3) and (6)** — mirror root in the boot sweep/zeroize set (C2), real `refs[]`/
  `check_id` values (C8). Still fully ungated, reviewer-first, unchanged since r15/r16/r17/r18 — not
  touched by any `24CODE-P2x`/`24CODE-P28` work since.
- **`24CODE-P9`** — unguarded-mirror-read in `ChangeSet.Files`/`Apply` (prover-filed,
  `AUDIT-FINDINGS-2026-10-12-CODE-L39-apply-mirror-blast-radius.md`), unchanged.

## HOLES

- Carried unchanged from `REPORT-CODE-b16.md`/prior rounds, never touched since: `applianceAppRoot`'s
  run-dir collision check is a string comparison, not an identity check; `code_gate.go`'s
  `applianceStoreRoot()` failure path is non-fatal, not proven safe on a `$HOME`-less box; the
  `.app`-ancestor leg of the app-root rule has no lever inside a `just run` boot.
- **New this round (`REPORT-CODE-b35.md`):** a genuinely concurrent SECOND ending call (two closes
  racing) is not specially handled beyond `actMu`'s ordinary serialization, which now briefly releases
  `actMu` mid-wait where it never used to — not exercised by any subtest.

## Verification commands

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...
gofmt -l cmd/scd/code.go cmd/scd/code_gate.go cmd/scd/main.go
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
