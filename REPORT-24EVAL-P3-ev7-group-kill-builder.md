# REPORT — `24EVAL-P3` (HIGH): land EV7's process-group-kill mechanism, builder pass

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `664050863` — `REVIEW-r217`, which gated `24EVAL-P3` (prover pass 195): `gates/eval-runner`'s
`TestGEV7_SurvivesGroupKill` (CONTRACT.md §9(c)) measured RED against the real, shipped
`scripts/eval-run.sh` — the runner backgrounds the eval with a bare `sh -c '...' &`, which stays in the
SAME process group as the starting shell, so a whole-group `SIGKILL` (`services/sandbox.killGroup`'s
own mechanism) takes the eval down with it. `D-23` was open (`ops/conductor/DECISIONS-PENDING.md`),
asking whether to apply the `docs/00` prose correction now and how urgently the real fix should be
sequenced.

## What I checked before building

- `D-23`'s own text: all three options keep `CONTRACT.md` §9(c) as the definition of done; the live
  disagreement is the `docs/00` wording's timing and the fix's priority *relative to other spend*, not
  whether the fix should land. `CONTRACT.md` §9(c)'s own change-log row (added by the reviewer, line
  223) states this directly: **"Landing it is follow-on builder-lane work, not gated on this
  correction; see D-23."**
- Whether anything else competed for builder-lane priority this round: `TODO-24RETR-P21-builder.md`'s
  only open item is `HOLE-1`, parked to `AWAITING-OPERATOR.md` (`D-22` Part B) — this session's sandbox
  still refuses `/private/tmp/p19-measure/` and the real corpus path, unchanged. `24RETR-P22`'s
  `perturb()` widening is reviewer lane (`D-22` Part A), not mine. So there was no actual sequencing
  question to wait on: this was the only available builder-lane item.

**Conclusion:** the fix was buildable now, independent of how `D-23` resolves.

## What I built

`scripts/eval-run.sh` — one line (`set -m`) added immediately before the existing EV7 backgrounding
statement, scoped to just that one background (not turned on for the whole script). No `setsid`(1)
binary ships on this Mac (util-linux only) and `disown` needs an interactive job table a script shell
doesn't have — both of CONTRACT §9(c)'s two named-and-checked mechanisms are unavailable as-is. Bash job
control (`set -m`) gives a newly-backgrounded job its own, freshly-allocated process group (pgid = the
job's own leader pid) instead of inheriting the caller's — the mechanism `setsid` provides, built from a
POSIX shell primitive already on this box, and consistent with CONTRACT §9's own framing ("however the
builder implements that: `setsid`, `disown`, a double-fork" — a non-exhaustive list of examples).

## Verification (foreground, to completion)

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGEV7 ./gates/eval-runner/...
  TestGEV7_ReturnsPromptlyDespiteSlowEval    PASS
  TestGEV7_SurvivesKillingStartingProcess    PASS
  TestGEV7_SurvivesGroupKill                 PASS  <- was RED, now GREEN, the fix's own gate
  TestGEV7_UnkilledConvergesControl          PASS

CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/eval-runner/...   -> 29/29 PASS, whole unit
CGO_ENABLED=1 go build ./...                                          -> clean
sh scripts/citations.sh --check                                       -> violations=0
sh scripts/lineage.sh --check                                         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
just tripwire                                                         -> deterministic subset GREEN
```

## What I did not do, and why

- **No mutant pass on this fix.** `TestGEV7_SurvivesGroupKill` itself already measured the real gap
  directly (RED before, GREEN after) — that IS the falsification. The acceptance mutant pass (proving
  the gate catches a *regression* of the fix) is reviewer-lane work at acceptance, the same reasoning
  `REVIEW-r217` gave for not running it while the gate was still honestly red.
- **`docs/design/eval-runner.md`'s EV7 bullet is now stale** (lines 53-62: "as shipped, this is true
  only for a kill of the single starting PID... it stays red until the builder lands one of CONTRACT.md
  §9's own named mechanisms") and I did not correct it. That prose correction is the same reviewer-owned
  act as the original 2026-09-23 correction (`REVIEW-r217` point 4: "not a constitution doc — reviewer
  may edit it") — a builder editing the reviewer's own narrative of what's proven blurs who is asserting
  the claim. Flagged in `TODO-24EVAL-P1-builder.md` for the next reviewer round.
- **`gates/eval-runner/CONTRACT.md` §11's change-log row is not updated** — `gates/**`, never builder-
  written, full stop (`docs/03` §6). The reviewer records the closure row at acceptance.
- **`D-23` was not ruled or routed around.** It stays open; the `docs/00` prose question is unaffected
  by this round's work and remains the adjudicator's call.

## Files touched

`scripts/eval-run.sh` (the fix, one line + a comment explaining the mechanism and why the CONTRACT's
two obvious named options don't fit this box), `TODO-24EVAL-P1-builder.md` (round note), this report.
No `gates/`, no constitution doc, no `ops/conductor/decisions-log.md`.

## Handoff

Next actionable step is reviewer-lane: re-verify `TestGEV7_SurvivesGroupKill` green at this commit
(`38e4158d6`), run the acceptance mutant pass on the group-kill axis, update
`gates/eval-runner/CONTRACT.md` §11's change-log row, and correct `docs/design/eval-runner.md`'s EV7
bullet to state the property now holds. `D-23`'s `docs/00` half is unaffected and still needs an
adjudicator ruling. `24RETR-P21`'s `HOLE-1` remains the standing blocker on P21 Phase 1 leg (a),
unchanged by this round — still parked at `AWAITING-OPERATOR.md`.
