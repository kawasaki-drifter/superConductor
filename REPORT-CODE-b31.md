# REPORT-CODE-b31 — D-10's check-running flag built: `G-CODEad` green

**Tree:** `surface/code`. **Phase:** builder, round 31. **Starting point:** `36abc0481` after this
round's commit, on top of `8cdeb0695` (REVIEWER r32, `G-CODEad` gated RED against `24CODE-P24`'s
ruling on `24CODE-P23`) at `HEAD`.

## 1. What I built

Per `REVIEW-CODE-r32.md` §7 (next actionable work) and `gates/code/CONTRACT.md` Amendment round 13's
D-10, `cmd/scd/code.go` only — the exclusion's fourth member, same mechanism D-8's `taskRunning`
already is, not a fourth one:

1. **`checkRunning bool`** field on `codeEngine`, set/cleared under `actMu` only, same family as
   `taskRunning` (D-8) — doc comment names it D-10/`24CODE-P24` and states explicitly why it is NOT
   held for the real sandboxed run's whole duration under `actMu` (that would make `apply`/`revert`/
   `streamTask` block for as long as the check runs; `24CODE-P24` ruled refuse, not wait).
2. **`errCodeCheckRunning`** sentinel, matched via `errors.Is` same as `errCodeTaskRunning`.
3. **`runCheck`** gains a check-and-set at its own top, before `checkSession` or the real sandboxed
   run: under a brief `actMu` hold, refuses `errCodeTaskRunning` if a task is running, else
   `errCodeCheckRunning` if a check already is, else sets `checkRunning = true` and releases `actMu`;
   a deferred block re-acquires `actMu` briefly to clear the flag when the function returns (any
   path — success or error).
4. **`apply`/`revert`**: each already holds `actMu` for its whole body (D-6) and already checks
   `e.taskRunning` first; both gain a sibling `if e.checkRunning { return errCodeCheckRunning }`
   immediately after.
5. **`streamTask`**: its existing check-and-set block (which checks `e.taskRunning`, briefly holding
   `actMu`) gains a sibling check — `if e.checkRunning { refuse }` — before setting `taskRunning =
   true`, so a check in flight refuses a new task the same fast way a running task refuses a new one.
6. **`handleCodeCheck`/`handleCodeApply`/`handleCodeRevert`** each gain the
   `errCodeCheckRunning`→`409 {error, refusal:"check-running"}` mapping, via a new
   `writeCodeCheckRunningRefusal` (mirrors `writeCodeTaskRunningRefusal`'s shape exactly).
   `handleCodeCheck` additionally gained the `errCodeTaskRunning`→`409 {refusal:"task-running"}`
   mapping it never had before (`runCheck` could not return that sentinel until this round).
   `handleCodeTask` needed no change — `streamTask` writes the 409 body directly, same as its
   existing `taskRunning` refusal.

No `gates/` edit. `services/codeagent` untouched — this is wiring-layer exclusion state, same as D-6/
D-8/D-9 before it.

## 2. Gate result

```
CGO_ENABLED=1 go build ./cmd/scd/...                                                         clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  all 40 subtests PASS (32.8s), including both new halves:
  GCODEad_check_in_flight_refuses_task_apply_revert_and_a_second_check   PASS
  GCODEad_task_in_flight_refuses_check                                   PASS
  no rot in the 38 pre-existing subtests
go vet -tags "gate livegate" ./gates/code/...                                                clean
sh scripts/citations.sh --check                                                              violations=0 (cited=421 resolving=416)
sh scripts/lineage.sh --check                                                                violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                           ok
just tripwire (foreground, to completion)                                                    deterministic subset GREEN
  (first attempt this round hit a transient TestG12j_ReadContainedByEnforcement orphan-RAM-scratch
  teardown failure — ADDENDUM §0's "one machine, two loops" contention with the main tree's own
  concurrent build; retry was clean, no code or gate change involved)
```

**A note on sequencing, named because it cost a round-trip:** the gate's own `bootFixtureBinary`
(`gates/code/g_code_test.go:2819`) builds its fixture `scd` from a fresh `git clone` of this repo —
committed state only, never the working tree's uncommitted edits. My first `TestCode$` run (against
the uncommitted diff) reproduced the exact RED `REVIEW-CODE-r32.md` recorded, because the clone still
built the OLD `runCheck`/`apply`/`revert`/`streamTask`. Committing first, then re-running, is what
actually exercises the fix — worth stating plainly rather than leaving an apparent regression
unexplained in this file.

## 3. What I got right / wrong, named

- **Right:** read `gates/code/CONTRACT.md`'s own D-10/`G-CODEad` text before writing any product
  code — the contract names the exact five call sites and the exact refusal shape, so there was no
  ambiguity to resolve mid-build.
- **A process note:** my first gate run looked like a build-didn't-land failure. It wasn't a bug in
  the fix — `bootFixtureBinary` clones from git, so uncommitted work is invisible to it. Committing
  before verifying a gate against a real fixture binary is the correct order in this tree, not an
  optional nicety.

## 4. Not mine to do this round

- **`G-CODEad`'s acceptance mutant pass** — reviewer instrument, per `REVIEW-CODE-r32.md` §7: drop
  the in-flight state from `runCheck`, drop the sibling check from `apply`/`revert`/`streamTask`'s
  refusal, each individually verified RED in the foreground. `24CODE-P23` closes with it, not before.
- **`24CODE-P3` item 7** (the full `gates/code` sweep and the LIVE full-bait mutant) and declaring
  L3.9 ready — reviewer-first, blocked on the above and on `ops/conductor/SWEEP-CODE-*.md`'s own
  next full sweep (operator's hand, per ADDENDUM §0).
- **`24CODE-P19`/`24CODE-P20`** — unchanged, carried from `REPORT-CODE-b30.md`.

## HOLES

None newly found this round. `gates/code/CONTRACT.md`'s own scope-limit notes (the Revert
byte-mismatch check `codeagent.Revert`'s frozen implementation does not perform, named in
`codeApplyRecord`'s doc comment) are unchanged and are the reviewer's own record, not something this
round's implementation could close.

## Verification commands

```
CGO_ENABLED=1 go build ./cmd/scd/...
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
go vet -tags "gate livegate" ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
