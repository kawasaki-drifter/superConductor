# Prepared: `docs/00-PRODUCT.md` §6, 2026-09-23 row — correct the EV7 overclaim named by `24EVAL-P3`

`docs/00-PRODUCT.md` is mechanically denied to every conductor role (`docs/00` §6 / ADDENDUM §2) — this
stages the diff for the operator to apply; it does not touch the live file. Grounds: `24EVAL-P3` (HIGH,
prover pass 195, `AUDIT-FINDINGS-2026-09-23-24EVAL-P3.md`), reviewer-verified this round: a new gate,
`gates/eval-runner/CONTRACT.md` §9(c) (`TestGEV7_SurvivesGroupKill`), measured RED against the real, shipped
`scripts/eval-run.sh` — the runner backgrounds the eval with a bare `sh -c '...' &`, which stays in the SAME
process group as the starting shell (no `setsid`/`disown`/double-fork), so a kill of that WHOLE process
group — not just the single starting PID — takes the eval down with it. This is the exact shape
`services/sandbox.killGroup` already uses for ordinary job teardown elsewhere in this codebase, so it is not
a hypothetical kill shape to worry about.

## Diff

In the 2026-09-23 "SANCTIONED EVAL RUNNER authorised" row (the row directly above the existing 2026-09-23
"EV2 OVERCLAIM CORRECTED" row), replace:

> ...reaches no network, writes new evidence with an auditable header, and runs as its own process so a
> long eval survives the session watchdog.

with:

> ...reaches no network, writes new evidence with an auditable header, and runs as its own process so a
> long eval survives the starting shell being killed (this bars the single-PID kill shape; it does NOT by
> itself survive a whole-process-group kill — see the 2026-09-23 `24EVAL-P3` correction row below).

Then append a new row immediately after the existing "EV2 OVERCLAIM CORRECTED" row (same table, same
column structure):

```
| 2026-09-23 | **EV7 OVERCLAIM CORRECTED (`24EVAL-P3`, prover pass 195).** The row above, as originally
written, claimed the runner "runs as its own process so a long eval survives the session watchdog."
Measured false as a general claim: `scripts/eval-run.sh` backgrounds the eval with a bare `sh -c '...' &`,
which stays in the SAME process group as the starting shell — none of `gates/eval-runner/CONTRACT.md` §9's
own named mechanisms (`setsid`, `disown`, a double-fork) are actually used. A kill of the single starting
PID is survived (gated, `CONTRACT.md` §9(b), unchanged); a kill of that PID's WHOLE PROCESS GROUP — the
same mechanism this codebase's own `services/sandbox.killGroup` uses for ordinary job teardown, and a
plausible shape for a real session/sandbox watchdog — is NOT survived, newly gated RED at `CONTRACT.md`
§9(c) (`TestGEV7_SurvivesGroupKill`), reviewer-added and reviewer-verified against the real runner, not a
fixture. The row above is amended in place (this row records why, per the change-log's own discipline of
not silently rewriting a dated ruling). Landing one of §9's own named mechanisms to green §9(c) is
follow-on builder-lane work, filed as `D-23` (`ops/conductor/DECISIONS-PENDING.md`), not required for this
documentation correction to land. Adjudicator-decided (`delegated`, `D-23`, 2026-09-23, ADDENDUM §2
delegation), applied by the operator. | The same failure shape as `D-20`/EV2, this time on EV7: a frozen
IMMUTABLE doc asserted a general mechanical guarantee that the gate proving it only ever tested a narrower
case of. The CONTRACT itself was already honest about the narrower scope (§9(b) names "not a process
group, exactly the scenario killing the starting shell" explicitly) — the overclaim lived one layer up, in
this document's prose and in `docs/design/eval-runner.md`'s "session watchdog" language, both now
corrected. Since EV7 is the P21 pin's own named fix for the HOLE-1 stall, leaving the broader claim
uncorrected would have let a future context trust eval-runner to solve a kill shape it does not yet
solve. |
```

## Applied by

Operator applies this diff to the live `docs/00-PRODUCT.md` (mechanically denied to every conductor role).
The reviewer-lane half (`gates/eval-runner/CONTRACT.md` §9(c), `docs/design/eval-runner.md`'s EV7 bullet)
is NOT gated on this landing — already corrected directly this round; this prepared-diff only carries the
constitution-doc half.
