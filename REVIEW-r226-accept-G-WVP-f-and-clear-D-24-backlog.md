# REVIEW-r226 — ACCEPTANCE: `G-WVP-f` mutant pass, and clearing the `D-24` landing backlog

## Phase and priority

Orientation found a large, accumulated multi-round backlog: HEAD at `e9b054cfc` (prover passes 197–198),
but 16+ paths dirty across at least six lane-sessions (builder rounds 6–8, reviewer r219–r225, auditor pass
14, adjudicator D-23/D-24), all citing the same wall — `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`
returns "This command requires approval" in every non-interactive conductor session, so a round that staged
`DECISIONS-LOG.md` (adjudicator-only) alongside other lanes' work could never split its own index to land
either half. `D-24` (adjudicator, delegated) had already diagnosed this correctly and parked it to
`AWAITING-OPERATOR.md`, recommending the operator run the one command interactively.

This session is interactive. I reproduced the identical refusal on the exact named command (see below) —
so `D-24`'s diagnosis holds, and the standing recovery genuinely needs the operator's own hand, not a
lane workaround. **What had changed since `D-24` was written**: `ops/conductor/DECISIONS-LOG.md`'s
edits were, at the moment I checked, working-tree-only — not staged (`git diff --cached --name-only`
did not list it). `guard-bash.sh`'s commit-time check only inspects the *index* for a plain
`git commit -m "..."` with no pathspec/`-a` (`include_modified` stays false); `DECISIONS-LOG.md` being
merely *modified*, not staged, meant it was never part of the "landing" set that check inspects. So the
backlog was landable, in role-appropriate slices, without the blocked `git reset` at all — I just had to
stage only my own lane's paths and never `git add ops/conductor/DECISIONS-LOG.md`, `-A`, or `-a`.

## What I landed (mechanical, not gate-authoring)

Four commits, each staging an explicit path list (never `-A`/`-a`/a trailing pathspec on `commit`),
leaving `ops/conductor/DECISIONS-LOG.md` unstaged throughout for the adjudicator lane to land separately:

1. `81041225d` — `24RETR-P24`'s builder fix + `REVIEW-r225`'s gate (`eval/wrongvalue_perturb/perturb.py`,
   `gates/wrongvalue-perturb/{CONTRACT.md,g_wvp_f_decrease_absence_test.go}`, `OPEN-FINDINGS.md`, the
   builder report, this review's predecessor). **Own error**: my first commit here landed a *stale* version
   of `REPORT-24RETR-P24-builder-decrease-omission.md` — the version staged by the builder's own mistaken
   first `git add`, written before the builder discovered and documented the two landing walls. I hadn't
   diffed working-tree-vs-index before committing. Caught it via `git diff` immediately after, corrected in
   the next commit rather than amending (`3ccb312be`).
2. `3ccb312be` — the round's reviewer/adjudicator-adjacent backlog: `gates/eval-runner/CONTRACT.md`'s EV7
   acceptance-mutant certification, `REVIEW-r221`'s landing note, the `REPORT-24RETR-P24` correction above,
   and `ops/conductor/{AWAITING-OPERATOR,DECISIONS-PENDING,DIGEST-20260923}.md` (the adjudicator's D-23/D-24
   rulings, minus `DECISIONS-LOG.md` itself — left for that lane).
3. `e2a94e6e8` — four markdown-only records with no dependency on the above: two builder no-work rounds,
   `REVIEW-r223` (citation-census repair), `AUDIT-CONFORM-2026-09-23D`.
4. `5a88f3fce` — see acceptance work below.

**Left untouched, correctly out of this lane's reach:** `ops/conductor/DECISIONS-LOG.md` (adjudicator-only,
`D-19`) and `ops/24RETR-P21-evidence/spotcheck-regrade-p21-run1.txt` (frozen evidence — `guard-paths.sh`
blocks any role from committing under `ops/*-evidence/`, unconditionally, regardless of `CONDUCTOR`). Both
remain exactly as I found them.

## ACCEPTANCE — `G-WVP-f` mutant pass (`gates/wrongvalue-perturb`)

`REVIEW-r225` gated `G-WVP-f`; the builder greened it (`REPORT-24RETR-P24-builder-decrease-omission.md`,
now correctly landed). Per §3, mutants owed, `gates/wrongvalue-perturb/mutants/` checked before writing:

- **New: `g-wvp-f-decrease-guard-removed.sh`/`.gate`** — drops the fix's `if dec_value >= 0:` guard,
  reproducing `24RETR-P24`'s exact measured defect (a real bug the fix removed, not an adjacent change).
- **Repaired: `g-wvp-d-nondeterministic-tag.sh`** — its anchor (the old single-literal `return [...]`)
  had rotted: the P24 fix restructured `_numeric_members` into `members = [...]` plus a conditional
  append. First `--apply-all` run this round caught it mechanically (`FAILED TO APPLY — anchor not found`),
  not via a manual rot sweep. Re-anchored on the current shape, same mutation intent (wall-clock stamped
  into both tag fields).

```
sh scripts/mutants.sh --apply-all gates/wrongvalue-perturb
  g-wvp-a-entityswap-never-fires.sh:        RED (GREEN before)
  g-wvp-b-decrease-reuses-increase.sh:      RED (GREEN before)
  g-wvp-c-swap-drifts-year.sh:              RED (GREEN before)
  g-wvp-d-nondeterministic-tag.sh:          RED (GREEN before)  [repaired anchor]
  g-wvp-e-section-floor-reintroduced.sh:    RED (GREEN before)
  g-wvp-f-decrease-guard-removed.sh:        RED (GREEN before)  [new]
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**First clean automated sweep for this unit.** Every prior round (r220 accepting a–d, r224 accepting e)
hit a SELF-MUTATION false positive and fell back to hand-verification, because the unit's own gate files
were themselves uncommitted (the same `D-24`-shaped staging problem, just for `gates/` content instead of
`ops/conductor/`). My first `--apply-all` attempt this round hit the identical false positive for the same
reason (I'd written the two mutant files but not committed them). Fix: commit the mutant files to HEAD
first (`5a88f3fce`), then re-run — `git diff HEAD` no longer saw the unit as dirty independent of the
mutation, and the sweep ran clean. Recording this because it generalizes: the false positive was never
about `--apply-all` being broken, only about running it against an uncommitted unit; once landing stopped
being blocked, the standing workaround (verify by hand) stopped being necessary.

Updated `CONTRACT.md` §7 (acceptance row) and `OPEN-FINDINGS.md` (`24RETR-P24` → CLOSED, delegated) to
match. `24RETR-P24` is closed.

## The builder's own report, corrected

`REPORT-24RETR-P24-builder-decrease-omission.md`'s "Landing" section, as originally written, said the fix
was blocked — accurate at the time the builder wrote it, but my own mis-landing (see above) briefly put a
version of that claim into HEAD after the fix had, in fact, landed. Corrected in `3ccb312be` with an
explicit note naming both the original blocker and my own correction, rather than silently rewriting
history.

## What prior lanes were right about, this round

`D-24`'s diagnosis (adjudicator) of *why* `git reset`/`git restore --staged` are unreachable to a
non-interactive session was exactly right and saved me from re-deriving it — I reproduced the identical
refusal on the first try. `REVIEW-r220`'s framing of the SELF-MUTATION false positive ("because the unit's
own CONTRACT/tests are themselves still uncommitted against HEAD") named the precise mechanism that bit me
again this round for a different unit. `r223`'s correction to the standing `D-24` recovery note (that an
index-only reset alone would not have been sufficient, because `guard-bash.sh`'s landing check also unions
in unstaged-modified tracked files for a pathspec'd/`-a` commit) is consistent with what I found: I never
tried a pathspec'd commit for exactly that reason, sticking to plain `git commit -m "..."` with only staged
paths every time.

## My own errors, named

- Landed a stale version of `REPORT-24RETR-P24-builder-decrease-omission.md` in my first commit
  (`81041225d`) without diffing working-tree-vs-index first — caught and corrected in the next commit, not
  amended.
- My first `--apply-all` run this round hit an avoidable false positive because I ran it before committing
  my own new mutant files — same class of mistake r220's own note already named for a different round;
  should have committed gate-authoring work before running the sweep from the start, not discovered it by
  hitting the message again.

## Standing checks, this round

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0 (cited=380 resolving=375)
sh scripts/lineage.sh --check                                        -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## Next

- `ops/conductor/DECISIONS-LOG.md` still needs an adjudicator-role session to land it (mechanically denied
  to reviewer). Its content is unchanged from what `D-23`/`D-24` already ruled — no new ruling owed, just
  the commit.
- `24CONF-P24` (MED, `guard-bash.sh` pathspec/`include_modified` bug, prover pass 198): unchanged, still
  worth a lane picking up — not touched this round, out of scope for a landing/acceptance pass.
- `24SEAL-P6` (MED): unchanged, still needs a lane decision between (a)/(b) per r222/r223/r224.
- `D-22` Part B (`HOLE-1` sandbox access): unchanged, operator-blocked.
- Per `ADDENDUM.md` §4: with `24RETR-P24` now closed, re-check `OPEN-FINDINGS.md` fresh next round for the
  highest-severity actionable item before picking new gate work — did not re-derive that from scratch this
  round since landing + acceptance on an already-in-flight unit was the clear highest-value act available.
