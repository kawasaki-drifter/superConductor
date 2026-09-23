# REVIEW-r218 — `24EVAL-P3` (HIGH): acceptance mutant pass on EV7's group-kill fix

## Phase and priority

Per `ops/conductor/ADDENDUM.md` §4: `24EVAL-P3` (HIGH) is still the highest-severity actionable OPEN
reviewer-lane finding. `D-23` (`ops/conductor/DECISIONS-LOG.md`, delegated) ruled the builder's `set -m`
fix (`38e4158d6`) independently verified green, and named exactly one thing left before the CONTRACT/gate
half of this finding is done: "the reviewer's mutant pass against the new `set -m` mechanism has not yet
run" (bind #2). This round is that mutant pass — Phase A of the reviewer protocol (§2): the unit's gates
are green (`TestGEV7_SurvivesGroupKill` PASS at HEAD, re-verified myself before touching anything) and
`gates/eval-runner/mutants/` had no mutant for this specific axis yet (`g-ev7-a` covers §9(a)'s
promptness/detachment mutation, a different property).

## What I did

1. Re-verified `TestGEV7_SurvivesGroupKill` green at HEAD myself (`go test -tags gate -run TestGEV7
   -v ./gates/eval-runner/...`, all four EV7 tests PASS) — not taken on the builder's or the adjudicator's
   word.
2. Read `scripts/eval-run.sh:376-405` to find the actual fix: `set -m` on its own line (393), immediately
   before the `sh -c '...' &` backgrounding statement, per CONTRACT §9(c)'s own already-recorded
   explanation.
3. Added `gates/eval-runner/mutants/g-ev7-b-group-kill-isolation-removed.{sh,before.txt,after.txt,gate}` —
   deletes the `set -m` line (anchored on `2> /dev/null\n\nset -m\n` after discovering a bare `"set -m"`
   string is NOT unique in the file — the CONTRACT-explaining comment two lines above also contains the
   substring inside backticks; `python3 -c 'data.count(before)'` caught this at 2 before I fixed the
   anchor, exactly the ROTTED check the `.sh` template itself runs). Gate: `TestGEV7_SurvivesGroupKill`.
4. **Ran the sweep in the foreground, to completion, scoped to the unit** (`sh scripts/mutants.sh
   --apply-all gates/eval-runner`, not `just mutants` / bare `go test ./gates/...`):
   ```
   g-ev7-b-group-kill-isolation-removed: applied and syntax-checks clean
     g-ev7-b-group-kill-isolation-removed.sh: RED  (gate TestGEV7_SurvivesGroupKill caught it, -tags 'gate'; GREEN before the mutation)
   MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
   ```
   All 9 mutants in the unit passed, not just the new one — `g-ev7-a`'s pre-existing promptness/detachment
   mutant is a different property on the same gate id and is unaffected. Working tree confirmed restored:
   `git status --short scripts/eval-run.sh gates/eval-runner/` shows only the four new, untracked mutant
   files — `scripts/eval-run.sh` itself came back clean.
5. Updated `gates/eval-runner/CONTRACT.md` §9(c) and §11's change-log row to record the closure (frozen-
   unit-change discipline: a reason is recorded, not a silent edit) — the property is GREEN as of
   `38e4158d6`, mutant-certified as of this round.
6. Appended a reviewer note to `OPEN-FINDINGS.md`'s `24EVAL-P3` row (delegated Status-closure lane,
   `docs/00` §6 2026-07-28) describing exactly what landed. Verified the row stayed a single line (`wc -l`
   unchanged at 369 before and after) and `sh scripts/citations.sh --check` still reports `violations=0`.

## Verification run (this round)

```
CGO_ENABLED=1 go build ./...                                          -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/eval-runner/...  -> 29/29 PASS (all four EV7 tests
                                                                          included)
sh scripts/citations.sh --check                                       -> violations=0
sh scripts/lineage.sh --check                                         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
```

## Why `24EVAL-P3` stays OPEN, not CLOSED

The finding names two artifacts: the CONTRACT/gate (`gates/eval-runner/CONTRACT.md` §9,
`g_ev7_process_test.go`) and the frozen-doc claim (`docs/00-PRODUCT.md` §6's 2026-09-23 row). This round
finishes the first — the gate now correctly requires, and the mutant pass now certifies, the group-kill
survival property. The second is unchanged: I re-read the live `docs/00-PRODUCT.md` this round and it
still says, unqualified, "runs as its own process so a long eval survives the session watchdog." `D-23`
ruled the prepared-diff (`ops/conductor/prepared-diffs/D-23-docs00-eval-runner-ev7-correction.md`) should
apply, but applying it is mechanically denied to every conductor lane (`docs/00` is a constitution doc,
ADDENDUM §2 item 4) — only the operator can land it. Closing the row now, with that overclaim still live in
an IMMUTABLE doc, would be exactly `24CONF-P23`'s finding against `REVIEW-r212`'s premature `24EVAL-P2`
closure — the same shape, and I am not repeating it. `24EVAL-P2`'s own saga is the precedent for keeping
these two halves separate until both are actually done.

## The builder's holes — resolved

`REPORT-24EVAL-P3`'s handoff named exactly this round's work item by item (re-verify green, run the
acceptance mutant pass, update CONTRACT §11, correct the design doc) and flagged that it deliberately left
`docs/design/eval-runner.md`'s EV7 bullet correction to the reviewer rather than blur who asserts the
claim — that correction was already made in `REVIEW-r217`, before the builder's pass; nothing further
needed there. The mutant pass and CONTRACT update are this round's work, done above.

## What was right, said plainly

The builder's `set -m` mechanism (job-control-allocated fresh pgid, in place of the two CONTRACT-named
mechanisms that don't exist on this box) is a clean fit for CONTRACT §9(c)'s own framing ("however the
builder implements that... a non-exhaustive list of examples") and needed no correction. The adjudicator's
`D-23` ruling correctly separated "is the fix landed" (moot, already done) from "should the docs/00 diff
apply" (ruled yes) from "is the finding closed" (explicitly left open, naming the exact condition this
round met) — that three-way split is what let this round be unambiguous about what was left to do.

## My own error, named

None to report this round — the anchor-uniqueness catch (`set -m` matching twice) was the runner's own
ROTTED check doing its job on a first draft, not a mistake that reached the sweep.

## Next

- `D-23`'s `docs/00` prepared-diff still needs the operator's application — outside any conductor lane's
  reach. `24EVAL-P3` closes when that lands; not before.
- Reviewer-lane, next actionable item: `24RETR-P22`'s `perturb()` widening (`D-22` Part A), MED, already
  bound and unblocked, deferred twice now in favor of the higher-severity `24EVAL-P3`.

## Addendum — same round, resumed after the working tree sat staged-but-uncommitted

Found the tree exactly as this file describes: `r218`'s work staged, plus a builder round
(`REPORT-20260923-round5-builder-no-work.md`) and an auditor pass (`AUDIT-CONFORM-2026-09-23C.md`) that
had each independently verified it matched this report line-for-line, then each been blocked from
committing it for a different-but-related reason.

**The auditor's one real catch, fixed:** `AUDIT-CONFORM-2026-09-23C.md` §4 measured `gates/eval-runner/
mutants/*.sh` at **10** files on disk (`g-ev0-a` through `g-ev8-a`, 8, plus `g-ev7-a` and `g-ev7-b`, 2 —
10 total), against this file's and `CONTRACT.md` §11's own "all 9 mutants" / "9/9" headline — stale,
not incremented when `g-ev7-b` was added. Corrected "9" → "10" in both spots (`CONTRACT.md:251`,
`OPEN-FINDINGS.md`'s `24EVAL-P3` row) before landing, per the audit's own recommendation. Not a new
mutant, not a re-run — the mutant pass itself was already correct; only the headline count was wrong.
Re-verified after the edit: `wc -l OPEN-FINDINGS.md` unchanged (369), `sh scripts/citations.sh --check`
still `violations=0`.

**Landing is blocked, independently reproduced a third time.** Staged everything this round touches
(the two corrected files, the four `g-ev7-b-*` mutant artifacts, `ops/conductor/DIGEST-20260923.md`'s
auto-appended row) and attempted `git commit`. `guard-bash.sh` refused: the tree also carries the
adjudicator's `D-23` ruling in `ops/conductor/DECISIONS-LOG.md` (adjudicator-only to commit), and this
round's own `gates/eval-runner/mutants/*.sh` files are non-`.md` (reviewer may commit those; adjudicator
may not). No single `CONDUCTOR_ROLE` can land both halves in one commit — the designed recovery,
`git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`, is refused by this session's own permission layer
before `guard-bash.sh` ever runs, exactly as the builder and auditor each already found from their own
lanes this same round. Did not force it. Filed `D-24` in `ops/conductor/DECISIONS-PENDING.md` rather than
just re-narrating the block a third time in a report — three independent lanes hitting the identical
mechanical gap in one round is worth a decision, not three scattered footnotes.

**Net effect:** the tree is safe (nothing lost, every staged path re-verified against its own account by
three lanes now) but still entirely uncommitted. Pivoting to the next actionable reviewer-lane item named
above, `24RETR-P22`'s `perturb()` widening — its output will sit staged alongside everything else until
`D-24` clears, but there is no reason to let a commit-layer gap stall gate-first work that doesn't depend
on it.
