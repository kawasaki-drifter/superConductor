# REVIEW-CODE-r29 — gate `G-CODEz` RED for `24CODE-P22`'s "one writer at a time" ruling on `24CODE-P21`

**Tree:** `surface/code`. **Phase:** reviewer — §4 GATE THE NEXT UNIT (an amendment to the already-shipped
`gates/code`, not a new unit — the same category round 9's `G-CODEt`-tightening/`G-CODEv`/`G-CODEw`/
`G-CODEx`/`G-CODEy` amendment was). **Starting point:** `8ef26d922` at `HEAD` (the operator's hand's filing
of `24CODE-P22`).

## 0. Which work this is

Per `ops/conductor/ADDENDUM.md` §0/§4, this tree's queue is `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`, and among
reviewer-lane OPEN findings the highest-severity actionable one goes first. `OPEN-FINDINGS.md:416-417`
carries two HIGH, actionable, reviewer-lane-first rows: `24CODE-P21` (prover pass 7 — `apply`'s change-set
id check binds a mirror snapshot, not the bytes `codeagent.Apply` actually writes; a concurrently in-flight
task's `edit` call can land in the gap) and `24CODE-P22` (the operator's own ruling on how to close it: "one
writer at a time" — a session runs at most one task; `/v1/code/task`, `/v1/code/apply`, `/v1/code/revert`
each refuse `409 {error, refusal:"task-running"}` while one is in flight; a task cannot start while an apply
or revert is in flight either). `docs/07-APP-API.md` lines 183-187 already carry this amended, in the SAME
commit that filed `24CODE-P22` (`8ef26d922`). The row's own order: "reviewer gates RED (the gate), then
builder; `24CODE-P21` closes with it." That gate is this round's work.

No other reviewer-lane work was actionable ahead of it: `ops/conductor/SWEEP-CODE-20261013-0113.md` already
confirms the prior unit's full sweep (29/29 RED at `e8f42b464`) is the operator's hand's own closed business,
and the addendum's full-sweep restriction (§0) does not apply here — this round authors and verifies a gate,
it does not run `mutants.sh` at all.

## 1. What I did

Read `gates/code/CONTRACT.md` in full (all ten prior amendment rounds), `docs/07-APP-API.md`'s "one writer
at a time" paragraph, `OPEN-FINDINGS.md:416-417`'s full text, and `cmd/scd/code.go`'s current `apply`/
`revert`/`streamTask`/`codeEngine` (confirming the starting RED and the exact seams D-6/D-4/`G-CODEp`'s pause
lever already give this harness — no NEW code exists yet for this round to have learned anything from).
Also read `cmd/scd/code_gate.go` (the gate-build fixture composition) to confirm `codePauseMarker`'s pause
lever and D-4's read-pause lever are the two existing mechanisms this amendment reuses, and
`gates/code/g_code_test.go` in full (2058 lines, all 34 subtests + every helper) to match its conventions
exactly and to find a self-contained insertion point (the end of `TestCode`, after `GCODEu`, before its
final `t.Cleanup`).

Added to `gates/code/CONTRACT.md`: `## Amendment (round 11)`, `D-8` (the in-flight flag held under
`actMu`, restating `24CODE-P22` ruling (iii) verbatim as the frozen seam, the same "restate the operator's
own mechanism, don't invent one" discipline every prior D-item in this file follows), the `G-CODEz` gate
table (two halves), a verified-RED paragraph, a new hole (`H-code-n`), and a Change-log row.

Added to `gates/code/g_code_test.go`: two new `TestCode` subtests.

- **`GCODEz_task_in_flight_refuses_apply_revert_and_a_second_task`** — drives the ordinary task, applies
  its change-set for real (so there is a genuine earlier `apply_id` to revert), then starts a SECOND task
  paused mid-run via `G-CODEp`'s own `codePauseMarker` lever. While it sits paused: `POST /v1/code/apply`
  (naming the session's own change-set id), `POST /v1/code/revert` (naming the earlier apply), and a THIRD
  `POST /v1/code/task` must each answer `409 {error, refusal:"task-running"}` — reusing `wireWorkspaceRefusal`
  (the same `{error, refusal}` shape `G-CODEm`'s 422 already uses) rather than inventing a new decode type.
  Across all three refusals, the folder's bytes and `/v1/transparency`'s row count must be unchanged.
  Resuming the paused task must let it end normally (exactly one `result`); AFTER it ends, reverting the
  EARLIER apply must succeed ordinarily — proof the in-flight flag clears rather than sticking.
- **`GCODEz_apply_in_flight_blocks_a_new_task_from_starting`** — reuses D-4's EXISTING read-pause lever
  (the same call site `G-CODEv` already pauses `apply` at — no new lever) to pause an apply mid-flight,
  then fires a concurrent `POST /v1/code/task` and asserts it does NOT complete within a 3s bound (the
  same wait-branch shape `G-CODEt`/`G-CODEv` already use for a workspace reopen racing a paused act).
  Resuming the apply must let it complete ordinarily; only then may the task itself complete.

**A self-caught authoring bug, corrected before this commit** (recorded in full in `CONTRACT.md`'s own
amendment text, not just here): the first draft of the first subtest's post-race control re-applied the
SAME change-set id a second time to prove the in-flight flag had cleared. Running it showed this returns
`200 {"refused":[{"path":"a.py","reason":"stale"}]}` even with **no task in flight at all** — not a race,
but ordinary `services/codeagent` behavior: once an apply succeeds, the workspace matches the mirror, and
`changes.ID(mirror)`'s live recomputation (`G-CODEy`'s own CONTRACT text already names this) shifts the
moment that happens, so re-applying the same id without an intervening revert always goes `stale` — the
exact reason `G-CODEw`'s own fresh-apply subtest always reverts first before re-applying. Measured directly
(ran the draft control in isolation, confirmed the `stale` refusal has nothing to do with the race) before
concluding it was my own mistake rather than a second defect, per this role's "expect to be wrong, say so."
Corrected to a post-race REVERT of the earlier apply instead, which exercises the identical "flag must
clear" property on the sibling route without the landmine.

## 2. Verified RED

```
CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v ./gates/code/...
```

Run twice, foreground, to completion (24.15s and 24.44s):

- `GCODEz_task_in_flight_refuses_apply_revert_and_a_second_task` **FAILS** at its first assertion: `POST
  /v1/code/apply` while the second task sits paused mid-flight returns `200`
  (`{"apply_id":"","applied":[],"refused":[{"path":"a.py","reason":"stale"}]}`), not `409` — nothing in
  today's handler checks for an in-flight task at all.
- `GCODEz_apply_in_flight_blocks_a_new_task_from_starting` **FAILS**: a `POST /v1/code/task` call completes
  well inside the 3s bound while session A's apply still sits paused mid-flight at D-4's lever —
  `streamTask` holds no lock `apply` waits on today, reproducing `24CODE-P21`'s exact window directly.
- Both subtests traced by hand against `24CODE-P22`'s own three sub-points before this run, to confirm the
  FAIL is the finding's own property and not an unrelated harness bug (see the self-caught-bug note above
  for the one place this check actually caught something).
- All **34 pre-existing subtests PASS**, both runs (`G-CODEq`'s own sweep: 21/24 and 23/24 trials usable, 0
  corruptions either run — no rot). `go vet -tags "gate livegate" ./gates/code/...` clean.

I did not run `scripts/mutants.sh` — no mutants exist yet (nothing is built to mutate against; the same
"mutants deferred to acceptance" rule every authoring round in this file follows), and the addendum's
pre-flight check (`git status --porcelain -- gates cmd services api core scripts superConductor`) is a
precondition for `mutants.sh`, not for a plain `go test`, so it does not gate this round's work.

## 3. The builder's `## HOLES`

Not applicable — `REPORT-CODE-b27.md` (the newest builder report) recorded no new builder-lane work and no
`## HOLES` this cycle.

## 4. What I got right / wrong, named

- **Wrong, caught before commit:** the first draft's post-race control (see §1) would have made the gate
  fail even against a CORRECT fix, for a reason that has nothing to do with the property under test — the
  exact "a gate that learned the wrong thing" failure mode this role exists to avoid in others' work, this
  time in my own. Fixed by reasoning about `services/codeagent`'s actual diff-base semantics instead of
  assuming re-apply is idempotent, then confirming empirically.
- **Right:** reusing both existing pause levers (`codePauseMarker` for the task-side race, D-4's read-pause
  for the apply-side race) rather than asking the builder for a new seam — `24CODE-P22`'s own ruling needs
  no new product-code lever to observe, only a new assertion over two mechanisms this unit already has.
- **Right:** reusing `wireWorkspaceRefusal` for the 409 body rather than inventing a parallel type — the
  wire shape is identical (`{error, refusal}`), and `docs/07` itself names it as the same shape.

## 5. Next actionable work

`24CODE-P21`/`24CODE-P22` close on `G-CODEz`'s acceptance (operator's own stated order), not before:
builder adds `D-8`'s in-flight flag (`codeEngine.taskRunning`, checked/set under `actMu` in `apply`/
`revert`/`streamTask`, cleared via `defer` on every `streamTask` exit), then the reviewer runs the mutant
pass. Per this tree's addendum (§0, reviewer no longer runs the full sweep): once `G-CODEz`'s mutants are
authored, verify each individually in the foreground
(`sh scripts/mutants.sh --apply gates/code/mutants/<name>.sh`) and leave the full-unit `--apply-live` sweep
to the operator's hand, citing whichever `ops/conductor/SWEEP-CODE-*.md` covers the commit that lands it.
