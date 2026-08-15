# REVIEW r139 (backfill) — `G-NCT` mutant pass complete, `24GROUND-P22` CERTIFIED

**Backfilled note, not new work.** Commit `8b1ad83dc` ("gates: r139 — 24GROUND-P22 accepted, G-NCT 5/5 owed
mutants written and RED, two rotted mutants re-authored") landed the reviewer's owed mutant pass for
`gates/grounding-negation-count` (`G-NCT`) with no accompanying `REVIEW-*.md`. This file exists so the round
is on the record — `24LEDGER-P3` (below, `r140`) is precisely about what happens when a mechanism assumes
every round left a row behind, and I am not going to be the next gap it would have to explain.

## What the commit did (read from the commit and the files it touched, not re-executed here)

`gates/grounding-negation-count/CONTRACT.md` §5 named six candidate mutants. The commit wrote and ran five
(the sixth, a table-trim, is correctly unwritable — `scripts/mutants.sh:apply_one` refuses a mutation of the
unit under certification):

1. shipped defect reproduced
2. levelling-up degenerate
3. polarity test deleted
4. keyed to one marker word
5. keyed to the chunk alone

**Two of §5's own predictions were measured false and corrected in the mutant files rather than silently
matched to the prediction** — mutant 2 reds `-a` as well as `-b` (contrary to the prediction), and mutant 4
does not red `-c` (also contrary). That is the discipline `REVIEW-r134`/`REPORT-24GROUND-P21-builder.md` §5
ask for: a prediction is a hypothesis, not a result, until it is run.

Two previously-rotted mutants (`gcas-c-agree-by-admitting-every-member.sh`,
`gprj-a-readmit-the-projection.sh`, both flagged in `REPORT-24GROUND-P22-builder.md` §5) were re-authored
with the `|| true` fix `CONTRACT` §5's standing instruction requires, so a future rename fails loud instead
of mute.

`24GROUND-P22` is CERTIFIED: `G-NCT` 5/5 RED, `--apply-all` green (per the commit message; not re-run for
this backfill — re-running a certified unit's own mutant pass without cause would be theatre, not
verification).

## The builder's HOLE this discharges

`REPORT-24GROUND-P22-builder.md`'s closing line: *"`G-NCT` is green. That is not done. Done is the
reviewer's mutant pass … plus the two rotted mutants of §5 re-authored. I cannot declare this unit complete
and I am not doing so."* — **discharged by this commit.** Recorded here as resolved, not left as a dangling
claim in a builder report nobody's REVIEW file ever closed.

## What I did NOT do

I did not re-run `G-NCT`'s mutant pass, and I am not claiming to have verified it live this round — this
file's purpose is narrowly to put a REVIEW record behind a commit that already did the work and already
states its own verification commands. New work for this session is in `REVIEW-r140-*.md`.
