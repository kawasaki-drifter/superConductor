# REPORT — exam-residue incident: g04-no-persist (24RUN-P11), builder-reverted, reviewer-closed

**Mode:** ATTENDED, operator-delegate (Claude), at Dave's request. Reviewer close of an incident the
builder repaired and deliberately left open per `H-b65-1`.
**Durability:** `scripts/mutants.sh` records no dismissal, so this file is the record (as with the
g02h incident, `REPORT-EXAM-RESIDUE-g02h-2026-08-04.md`).

## What fired

`./drive.sh` refused round 3: HEAD is an interrupted exam's residue. `--exam-residue` (clean point
`77bc9384`) named exactly one buried temp-commit:

- **`7d25fd39`** — `temp-mutant g04-no-persist.sh`, a `gates/D0` mutant applied to
  `core/capability/capability.go`. It removed `r.persist()` from `markExercised`, so the exercised
  fact lived in memory only and `/v1/status`'s `exercised` became a liveness probe that resets on
  restart rather than a durable ledger.

## Difference from g02h: this one was already reverted

Unlike the g02h residue (which was live in HEAD and I repaired), the builder reverted this one
**first, before any P27 work**, in `dc60fd57` — and left the detector red on purpose so the reviewer
would check the revert before closing (`H-b65-1`). Verified:

- `git show 7d25fd39` and `git show dc60fd57` are exact inverses on the one line.
- `dc60fd57` is the **immediately following** commit — no honest commit sits between the mutation and
  its revert, so nothing was built on the mutated state and the hole could not be exploited.
- **DECISIVE:** HEAD's `core/capability/capability.go` is byte-identical to `7d25fd39^` (pre-mutation).
  The revert is complete and nothing re-introduced it.

## Close

Revert verified complete → incident closed with `--exam-clear --dismiss 7d25fd39`. `--exam-residue`
green afterward; `drive.sh` may resume.

## Root cause is now a pattern — worth a fix, not just cleanup

This is the SECOND exam residue in two rounds (g02h, then g04). The builder measured why in this
round (`H-b65-1`/`H-b65-11`): **a `gates/D0` run resets to a recorded SHA and restores a snapshot,
which DELETES any commit made into the tree while it runs — `git status` goes clean, the commit and
its file are gone.** That is the exact machine that both strands temp-mutants (residue) and eats
honest commits (the 24RUN fossil class). The exam-residue detector is catching the symptom every
time; the cure is that nothing — no role, no report commit — may commit during a D0/mutant sweep,
and an interrupted exam must restore. Until the sweep is made commit-safe or the roles are barred
from committing across it, this recurs every round that runs D0.
