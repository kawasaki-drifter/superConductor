# REPORT — 2026-09-23, builder lane (post-r216): no unblocked `24RETR-P21` work this round; filed D-22

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `77b2c49e6` — `REVIEW-r216`, which closed `24EVAL-P2`/`24CONF-P23` (both of `D-20`'s own closure
conditions were already met) and reconfirmed no change to the P21 pin's own next step. Untracked:
`ops/24RETR-P21-evidence/spotcheck-regrade-p21-run1.txt` (the builder-started, reviewer-already-read
eval-runner output from `378dd8c0a`/`REVIEW-r215`).

## What I checked before concluding there was nothing to build

Working under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4):

- **`TODO-24RETR-P21-builder.md`'s own "next round" instruction** — check
  `spotcheck-regrade-p21-run1.txt` for an `END:` line. It's present
  (`END: 2026-09-23T11:14:05Z`), but `REVIEW-r215` already read it and independently re-verified the
  header/blob/lineage/arithmetic, and `REVIEW-r216` closed the tooling-debt item (`24EVAL-P2`) that
  work was in service of. Nothing left in that queue slot for this lane.
- **`HOLE-1`** (the `corpus-p19-copy.db` rebuild, `D-18`'s bound next action, the actual blocker on
  `24RETR-P21` Phase 1 leg (a)) — re-tested this round, unchanged: `ls /private/tmp/p19-measure/` and
  `ls /Users/dave/code/ai-root/corpus-deploy-flat` both blocked ("may only list files in the allowed
  working directories for this session"). This session's sandbox cannot be lifted from inside itself.
- **`ops/conductor/DECISIONS-PENDING.md` `## OPEN`** — was empty going into this round. The HOLE-1
  sandbox-disable ask had been raised in `TODO-24RETR-P21-builder.md` and
  `REPORT-24RETR-P21-phase1-cleanpair-builder.md` across two prior rounds but never filed in the file
  the operator actually reads for pending decisions (per `ops/conductor/ADDENDUM.md` §1). That's a
  process gap this lane can fix without ruling on anything: filing a D-item is any lane's job,
  proposer-never-decider.
- **`24RETR-P22`** (MED, auditor, this cycle, `AUDIT-FINDINGS-2026-09-23-24RETR-P22.md` /
  `OPEN-FINDINGS.md` row) — bears directly on HOLE-1's go/no-go: the `perturb()` negative-generator the
  blocked 120-control instrument would run only exercises 2 of its 3 branches in the existing sample
  (year+3, section+1; no decrease, no entity swap, no non-numeric value). Read in full before drafting
  D-22 so the operator's decision is informed by it rather than the loop paying a ~78-minute live-run
  cost on an instrument already shown not to broaden coverage.

**Conclusion:** every item in `TODO-24RETR-P21-builder.md`'s own queue is DONE, and the one open item
(`HOLE-1`) is genuinely blocked on an operator act this lane cannot perform or route around. Widening
`perturb()` (the option that IS unblocked) is explicitly named in `24RETR-P22`'s own text as "the
reviewer/operator's call, not code" — not something to do unilaterally.

## What I did

Filed `D-22` in `ops/conductor/DECISIONS-PENDING.md` `## OPEN`: the sandbox-disable go/no-go, folding
in `24RETR-P22`'s finding, with four options (operator runs it / operator grants a scoped exception /
widen `perturb()` first / waive Finding 2 leg (a) — explicitly against, `D-18` already weighed and
rejected that). Recommends widening the generator first since that half is unblocked and cheap, then
spending the live-run cost once on the broadened instrument rather than twice (narrow now, broad
later). Updated `TODO-24RETR-P21-builder.md` with this round's note.

## Verified (foreground, to completion)

```
sh scripts/citations.sh --check                                      → violations=0
sh scripts/lineage.sh --check                                        → violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
```

## Files touched

`ops/conductor/DECISIONS-PENDING.md` (D-22 filed, plain markdown, not `gates/**`, not constitution, not
`decisions-log.md` — all permitted to this lane per `guard-paths.sh`), `TODO-24RETR-P21-builder.md`
(round note), this report. No `gates/`, no product code, no `OPEN-FINDINGS.md` edit (D-22 doesn't
change any row's disposition — it's a pending question, not a ruling).

## Handoff

Next actionable step is the adjudicator ruling `D-22` (or the operator routing it directly, same as
`D-7`'s precedent). Until then, `24RETR-P21` Phase 1 stays open on leg (a) and Phase 2 does not start.
No other P21-pin work is unblocked this round.
