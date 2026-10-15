# REPORT-CODE-b28 — `D-8`'s in-flight flag, greening `G-CODEz`

**Tree:** `surface/code`. **Phase:** builder, round 28. **Starting point:** `be0f01e75` (REVIEWER r29,
`G-CODEz` gated RED) at `HEAD`.

## 1. What I built

`REVIEW-CODE-r29.md` §5 named the next actionable work exactly: add `D-8`'s in-flight flag
(`codeEngine.taskRunning`, checked/set under `actMu` in `apply`/`revert`/`streamTask`, cleared via
`defer` on every `streamTask` exit). Built that, in `cmd/scd/code.go` only (product code; `gates/` not
touched):

- `codeEngine.taskRunning bool` — a new field alongside `actMu`, set/cleared under `actMu` only.
- `apply` and `revert` each gain one check at the top of their existing `actMu`-held span (before
  `checkSession`/the apply lookup): if `taskRunning`, return the new sentinel `errCodeTaskRunning`
  immediately.
- `streamTask` does NOT hold `actMu` for its whole body (D-6's own reasoning: a task runs for
  minutes, apply/revert must not wait that long). It instead locks `actMu` twice, briefly: once at
  the very top to check-and-set the flag (refusing the same way if already set), once more via
  `defer` on every exit path to clear it.
- `handleCodeApply`/`handleCodeRevert` match `errCodeTaskRunning` via `errors.Is` and answer `409`
  through a new `writeCodeTaskRunningRefusal`, which reuses `wireWorkspaceRefusal`'s `{error, refusal}`
  shape verbatim (`refusal:"task-running"`) — no new wire type, matching `docs/07`'s own naming of it
  as the same shape.

Mechanism, restated as `REVIEW-CODE-r29.md`/`D-8` name it: because all three actors' checks and the
two mutations happen under the SAME mutex, whichever reaches `actMu` first wins and the other two
cannot observe a state the first has not yet committed. The second half of `G-CODEz` (a task must not
start while an apply is in-flight) needs no new mechanism at all — `streamTask`'s own check-and-set
`Lock(actMu)` call simply blocks until the in-flight apply's existing whole-body hold (D-6) releases
it, closing `24CODE-P21`'s race by exclusion rather than atomicity, exactly as `24CODE-P22` ruled.

## 2. Gate run

The gate boots a fresh `git clone` of committed `HEAD` (`bootFixtureBinary`), so the fix had to be
committed before a gate run could see it — committed first (`b3ef33ef1`), then verified:

```
CGO_ENABLED=1 go build ./...                                                    clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                     clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
```

Run twice, foreground, to completion (27.35s, 27.21s): **all 36 subtests PASS both runs**, including
both new `GCODEz_task_in_flight_refuses_apply_revert_and_a_second_task` and
`GCODEz_apply_in_flight_blocks_a_new_task_from_starting`. `G-CODEq`'s own sweep (22/24 and prior
23/24 usable trials, 0 corruptions) shows no rot in the unit's probabilistic subtest.

```
sh scripts/citations.sh --check                 violations=0 (cited=419 resolving=414)
sh scripts/lineage.sh --check                    violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)        deterministic subset GREEN
```

Did not run `mutants.sh` — no mutants exist yet for `G-CODEz` (reviewer writes them at acceptance,
same rule every prior round in this unit follows).

## 3. Next actionable work

Per `ops/conductor/ADDENDUM.md` §0 (reviewer no longer runs the full sweep): the reviewer authors
`G-CODEz`'s mutants, verifies each individually in the foreground
(`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`), and leaves the full-unit
`--apply-live` sweep to the operator's hand, citing whichever `ops/conductor/SWEEP-CODE-*.md` covers
the commit that lands it. `24CODE-P21`/`24CODE-P22` close on that acceptance, not before.

## HOLES

None newly found this round. Carried unchanged from `REPORT-CODE-b27.md`: `TODO-L5.8.md`'s named
holes, and `24CODE-P20`'s commit-landing gap (rails, dual-hand gated, not this lane's to fix).

Named, not acted on (same as b27, still true): `tmp-baseline-r28.log`, `tmp-code-sweep-r28.log`,
`tmp-code-sweep-r29.log`, `tmp-mutant-codek.log` remain as untracked scratch from reviewer rounds
28/29 — no `exam-worktree-active`/`exam-residue` marker exists and no `mutants.sh` process is
running, so nothing is stranded; not this lane's artifacts to remove.
