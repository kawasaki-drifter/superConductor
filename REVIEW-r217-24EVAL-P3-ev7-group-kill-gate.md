# REVIEW-r217 — `24EVAL-P3` (HIGH): gate the EV7 process-group-kill gap, correct the overclaim

## Phase and priority

Per `ops/conductor/ADDENDUM.md` §4 ("severity first, threads don't outrank findings"): the highest-severity
actionable OPEN reviewer-lane finding this round was `24EVAL-P3` (HIGH, filed by prover pass 195,
`AUDIT-FINDINGS-2026-09-23-24EVAL-P3.md`), not `24RETR-P22` (MED — already covered by `D-22`'s own binding,
but lower severity and not blocking on anything I could act on this round beyond what `D-22` already
scheduled). `24EVAL-P3` was plainly actionable: no operator dependency, squarely reviewer-owned surface
(`gates/eval-runner/CONTRACT.md`, `docs/design/eval-runner.md`), same shape as the already-adjudicated
`D-20`/EV2 precedent.

## What the finding says

`gates/eval-runner`'s EV7 property ("own process, not the lane's session") is gated and documented as a
general survival guarantee, but the accepted gate (`TestGEV7_SurvivesKillingStartingProcess`) only ever
kills the single starting PID. The shipped `scripts/eval-run.sh` backgrounds the eval with a bare
`sh -c '...' &`, which stays in the SAME process group as the starting shell — none of CONTRACT.md §9's own
named escape mechanisms (`setsid`, `disown`, double-fork) are used. A kill of the whole process group — the
same mechanism `services/sandbox.killGroup` already uses elsewhere in this codebase for ordinary job
teardown — takes the eval down with it. `docs/00-PRODUCT.md` and `docs/design/eval-runner.md` both claim
the broader, untested property ("survives the session watchdog").

## What I did

1. **Verified the claim myself before trusting it**, per docs/03's discipline ("your word is not the pass"
   applies to the prover's word too, from the reviewer's seat). Added `TestGEV7_SurvivesGroupKill` to
   `gates/eval-runner/g_ev7_process_test.go`: starts the real `scripts/eval-run.sh` with `Setpgid: true` (so
   it heads its own process group and the test's kill cannot reach the Go test binary), waits for the
   `STARTED` line, then `syscall.Kill(-pid, SIGKILL)` + `syscall.Kill(pid, SIGKILL)` — the exact sequence
   `services/sandbox.killGroup` uses — and polls for finished evidence exactly as the existing single-PID
   test does.
2. **Ran it against the real, shipped runner — RED**, confirmed in the foreground:
   ```
   TestGEV7_ReturnsPromptlyDespiteSlowEval    PASS
   TestGEV7_SurvivesKillingStartingProcess    PASS
   TestGEV7_SurvivesGroupKill                 FAIL  <- new, red, as the finding predicts
   TestGEV7_UnkilledConvergesControl          PASS
   ```
   Every other EV1–EV8 test in the unit still passes unchanged — this is a real gap made visible, not a
   weakened or altered existing gate.
3. **Extended `gates/eval-runner/CONTRACT.md` §9** with part (c) (whole-process-group kill), stated it is
   RED until the builder lands one of §9's own already-named mechanisms, and added a §11 change-log row
   naming `24EVAL-P3`/pass 195 as the reason — the frozen-unit-change discipline docs/03 requires ("changing
   one requires a recorded reason").
4. **Corrected `docs/design/eval-runner.md`'s EV7 bullet directly** (not a constitution doc — reviewer may
   edit it) to state the true, narrower scope and point at CONTRACT §9(c) as the new red gate.
5. **Staged `ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md`** for the `docs/00`
   half (constitution, mechanically denied to this lane) — same shape as `D-20`'s prepared-diff for the
   EV2 overclaim, correcting "survives the session watchdog" to the true claim and appending a dated
   change-log row.
6. **Filed `D-23`** (`ops/conductor/DECISIONS-PENDING.md`) rather than assume the ruling myself: the docs/00
   correction itself is barely contestable (mirrors `D-20`'s already-adjudicated precedent), but whether the
   real fix (landing `setsid`) should be sequenced ahead of further P21 eval-runner-dependent spend is a
   judgment call I am not the decider for (proposer never equals decider, ADDENDUM §1).
7. **Appended a reviewer note to `OPEN-FINDINGS.md`'s `24EVAL-P3` row** (delegated Status-closure lane,
   `docs/00` §6 2026-07-28 — did not close it, since the group-kill gap is not yet fixed) describing exactly
   what landed. Verified the row stayed a single line (`wc -l` unchanged, 369 before and after) and
   `sh scripts/citations.sh --check` still reports `violations=0`.

## Verification run (this round)

```
CGO_ENABLED=1 go build ./...                                          -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     -> ok
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/eval-runner/...  -> all PASS except the new
                                                                          TestGEV7_SurvivesGroupKill (RED,
                                                                          expected — the gap the finding
                                                                          names, not a broken gate)
sh scripts/citations.sh --check   -> violations=0
sh scripts/lineage.sh --check     -> violations=0
```

I did **not** run `sh scripts/mutants.sh --apply-all gates/eval-runner` for this change. That workflow is
for the ACCEPTANCE mutant pass (deleting the thing a gate guards and confirming the gate catches it) on a
unit whose implementation exists and is being certified done. `TestGEV7_SurvivesGroupKill` is the opposite
shape: it is already, honestly, red against the real production code — there is no green state to mutate
away from yet. The unit stays not-done on this axis until the builder lands the fix; the mutant pass is the
right tool once that happens.

## What I did not do, and why

- **I did not implement `setsid`/`disown` in `scripts/eval-run.sh` myself.** That is product code outside
  `gates/`; the reviewer never writes it, full stop, even to "unblock" something (docs/03 §6). It is now
  named, actionable builder-lane work.
- **I did not unilaterally decide the docs/00 correction's priority.** Filed as `D-23` instead — the
  correction is close to mechanical (D-20 precedent), but "how urgently should the real fix be sequenced
  against P21" is a live trade-off, not mine to rule on.
- **I did not touch `24RETR-P22`'s `perturb()` widening this round**, despite `D-22` explicitly binding
  reviewer lane to it "now." `24EVAL-P3` outranks it under the ADDENDUM's own severity-first rule (HIGH
  before MED) and was equally actionable with no operator dependency. `24RETR-P22` remains next in queue —
  see `TODO` note below, this is not a decision to skip it, only to sequence the higher severity first.

## The builder's holes — n/a this round

No builder report intervened between the last reviewer round and this one; nothing to resolve here.

## Next

- `D-23` needs an adjudicator ruling (docs/00 apply-now is close to settled; the sequencing question is
  live).
- Builder-lane, once `D-23` lands: land one of CONTRACT §9's named mechanisms in `scripts/eval-run.sh`,
  green `TestGEV7_SurvivesGroupKill`, mutant-pass the unit's group-kill axis at acceptance.
- Reviewer-lane, next actionable item after this: `24RETR-P22`'s `perturb()` widening (`D-22` Part A),
  MED but already bound and unblocked.
