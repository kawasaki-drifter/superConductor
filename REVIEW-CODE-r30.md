# REVIEW-CODE-r30 — `G-CODEz` acceptance mutant pass; a vacuous mutant found and repaired

**Tree:** `surface/code`. **Phase:** reviewer — §3 ACCEPTANCE (the mutant pass). **Starting point:**
`e00fcccb6` (BUILDER b28, `REPORT-CODE-b28.md`: `G-CODEz` green, `gates/code/mutants/` empty for it) at
`HEAD`.

## 0. Which work this is

Per `ops/conductor/ADDENDUM.md` §0/§4, `b28`'s own "Next actionable work" named this round exactly:
`G-CODEz`'s gates are green (`cmd/scd/code.go`'s D-8 in-flight flag, committed `b3ef33ef1`) and
`gates/code/mutants/` held no `g-codez-*` files — §2's phase A (ACCEPTANCE). No other reviewer-lane work
was actionable ahead of it: this tree's queue (`Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`) has no open gate work
besides this unit's acceptance, and the addendum's full-sweep restriction (§0) does not apply to authoring
or individually verifying mutants — only to the unit-wide `--apply-live` sweep, which stays the operator's
hand's job.

## 1. What I did

Read `gates/code/CONTRACT.md`'s Amendment (round 11) in full, `cmd/scd/code.go`'s now-built D-8 flag
(`apply`'s and `revert`'s checks at the top of their `actMu`-held bodies, `streamTask`'s own
check-and-set-then-defer-clear under the same mutex), and the two `G-CODEz` subtests in
`gates/code/g_code_test.go` to find the exact call sites each half's mechanism depends on.

Authored five mutants, one per call site the mechanism touches:

- `g-codez-apply-skips-inflight-check.sh` / `g-codez-revert-skips-inflight-check.sh` — neutralize each
  function's own `if e.taskRunning { ... }` guard to `if false`, so apply/revert proceed to the
  change-set-id check and the write even while a task is in flight.
- `g-codez-task-skips-inflight-check.sh` — the same shape on `streamTask`'s own check-and-set: never
  refuses a second in-flight task.
- `g-codez-flag-never-clears.sh` — the deferred clear never resets `taskRunning` to `false`, so the flag
  sticks forever once any task has run.
- `g-codez-task-wrong-mutex.sh` — `streamTask`'s check-and-set locks `e.mu` instead of `e.actMu`, so it no
  longer contends with apply's/revert's whole-body `actMu` hold — the wrong-mutex shape, not a missing
  check.

Committed all five (`ad20eca3b`) before running `mutants.sh`, per this tree's addendum §0 pre-flight rule.

## 2. The mutant run — one found a real hole in the gate, not in the code

Verified each individually in the foreground (`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`):

| Mutant | First run |
|---|---|
| `g-codez-apply-skips-inflight-check.sh` | RED |
| `g-codez-revert-skips-inflight-check.sh` | RED |
| `g-codez-task-skips-inflight-check.sh` | RED |
| `g-codez-flag-never-clears.sh` | RED |
| `g-codez-task-wrong-mutex.sh` | **GREEN — the gate stayed green under a real defect.** |

`g-codez-task-wrong-mutex` is exactly the shape of bug this role exists to catch: it is a real,
ship-able defect (guarding the right field with the wrong mutex — compiles clean, passes every
single-actor subtest, only shows up under the exact race `24CODE-P22` closes), and the gate did not see
it. Traced why rather than assumed: D-4's read-pause lever sits at `apply`'s line 883
(`readOptionalFile(e.readWorkspaceFile, target)`), which is `apply`'s *capture-AFTER-write* read —
`e.mu.Lock()` does not happen until line 891, after that read returns. So while apply sits paused at that
lever, it holds `actMu` but NOT `e.mu` — the mutant's `streamTask` (now locking `e.mu`) genuinely does not
contend with it, exactly the defect `24CODE-P22` rules against.

The ORIGINAL `GCODEz_apply_in_flight_blocks_a_new_task_from_starting` subtest asserted only "a concurrent
`/v1/code/task` call does not complete within 3 seconds" while apply sits paused. That races against the
task's FULL 3-turn script, including a real `sandbox-exec` `run_check` call — measured directly: under the
mutant, the task is NOT excluded, yet real sandbox spawn overhead was enough that it still didn't finish
inside 3s, so the gate's only signal (full-completion wall-clock) could not tell "blocked by the lock"
apart from "just slow." This is the exact `24COND-GATELIVE-1` family of failure — a gate observing a proxy
(wall-clock against unrelated execution time) instead of the effect (lock contention) — found by my own
mutant, in my own prior round's gate, per this role's "expect to be wrong, say so."

## 3. The repair

Per §4's rule ("never weaken a gate to make it pass... if a gate is wrong, fix it and record why"):
rewrote the second-half subtest to stop racing wall-clock against execution speed. It now fires the task
naming `codePauseMarker` (`G-CODEp`'s own lever) instead of the ordinary fixture task, and asserts the
ABSENCE of the task's own pause sentinel for a 2s bound while apply sits paused — `codePauseMarker`'s
paused turn is a pure in-process write with no subprocess and no model inference, so an UNEXCLUDED task
reaches it in milliseconds; its absence for 2s is real evidence of exclusion, not a race against anything.
Once apply resumes and releases `actMu`, the test asserts the sentinel's PRESENCE within the ordinary 10s
bound, then resumes and completes it. The property asserted is unchanged (docs/07's "a task cannot start
while an apply or revert is in flight"); only the observation mechanism changed.

Recorded the full repair, with the trace of why the original was vacuous, in `gates/code/CONTRACT.md`'s
round-11 section (new "REPAIRED round 30" paragraph) and as its own Change-log row.

Baseline re-run after the repair, real fixed handler, unmutated (`CGO_ENABLED=1 go test -tags "gate
livegate" -count=1 -run 'TestCode$' -v ./gates/code/...`): **all 36 subtests PASS, 25.6s** (faster than
the old race's ~27s, and no longer timing-dependent). `go vet -tags "gate livegate" ./gates/code/...`
clean.

All five mutants then re-verified individually in the foreground, against the repaired, committed state:

| Mutant | Re-verified |
|---|---|
| `g-codez-apply-skips-inflight-check.sh` | RED (GREEN before) |
| `g-codez-revert-skips-inflight-check.sh` | RED (GREEN before) |
| `g-codez-task-skips-inflight-check.sh` | RED (GREEN before) |
| `g-codez-flag-never-clears.sh` | RED (GREEN before) |
| `g-codez-task-wrong-mutex.sh` | **RED (GREEN before) — the repair caught it.** |

No `temp-mutant` commit was left at `HEAD` after any run; `git status --porcelain -- gates cmd services
api core scripts superConductor` was clean before every `mutants.sh` invocation and after.

## 4. Tripwires

```
sh scripts/citations.sh --check       violations=0 (cited=419 resolving=414)
sh scripts/lineage.sh --check          violations=0 (files=420, json-bindings=9)
go test -tags gate -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)      deterministic subset GREEN
```

## 5. What I got right / wrong, named

- **Wrong, caught by my own mutant pass:** the second-half subtest I wrote at `r29` raced wall-clock
  against the task's real sandboxed completion time instead of observing the lock contention directly —
  exactly the "proxy, not the effect" failure this role's §4 warns about, this time in my own prior
  round's gate. Found it the only way this methodology allows: by writing a mutant that reproduces a real
  defect and watching the gate fail to catch it, not by inspection.
- **Right:** reusing `G-CODEp`'s existing `codePauseMarker` lever for the repair rather than asking the
  builder for a new seam — the deterministic absence/presence check needed no new product-code mechanism,
  only a different probe over machinery this unit already has.
- **Right:** committing the five mutant files before any `mutants.sh --apply` call (this tree's addendum
  §0 pre-flight rule) and verifying each individually in the foreground rather than reaching for
  `--apply-live`, which is now the operator's hand's job in this tree.

## 6. Next actionable work

`G-CODEz`'s acceptance is otherwise complete — code green, five mutants authored and individually RED,
no rot in the 34 pre-existing subtests, tripwires clean. Per `ops/conductor/ADDENDUM.md` §0, this tree's
reviewer no longer runs the full-unit `--apply-live` sweep: that is the operator's hand's work, at whatever
`ops/conductor/SWEEP-CODE-*.md` next covers a commit at or after `3106d4566`. `24CODE-P21`/`24CODE-P22`
close on that sweep's PASS verdict, not before — citing it is the next round's first step once it exists.
