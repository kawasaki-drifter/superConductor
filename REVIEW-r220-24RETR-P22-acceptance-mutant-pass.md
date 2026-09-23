# REVIEW-r220 — `24RETR-P22` (MED): acceptance mutant pass on `gates/wrongvalue-perturb`

## Phase and priority

Per `ops/conductor/ADDENDUM.md` §4: re-checked severity order at the top of this round. `24EVAL-P3`
(HIGH) has nothing further reviewer-actionable (its own `D-23` prepared-diff is operator-only, per
`REVIEW-r218`). No other HIGH is actionable. `24RETR-P22` (MED) is next, and it was sitting in exactly
Phase A of my own protocol (§2): `gates/wrongvalue-perturb`'s four gates were GREEN
(`REPORT-24RETR-P22-builder-perturb-classes.md` — builder landed `eval/wrongvalue_perturb/perturb.py`
against `REVIEW-r219`'s frozen CONTRACT) and `gates/wrongvalue-perturb/mutants/` was empty. This round
is that acceptance mutant pass.

## What I did

Re-verified the four gates GREEN at HEAD myself first (not taken on the builder's word):
`CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...` → 4/4 PASS.

Read the real implementation (`eval/wrongvalue_perturb/perturb.py`) for the first time this round —
correct per §3 ("now, and only now, you may read the implementation" — the gates were frozen and green
before I looked). Wrote one mutant per gate, each reproducing a plausible real bug named or implied by
the gate's own comment, not an adjacent or self-referential change:

- **`g-wvp-a-entityswap-never-fires`** — `perturb_classes` returns only `_numeric_members(claim)`,
  dropping the entity-swap union member entirely. This is `24RETR-P22`'s own defect shape (a class named
  in the CONTRACT but never fires) reproduced as a shippable bug, per CONTRACT §1's own framing.
- **`g-wvp-b-decrease-reuses-increase`** — `dec_value = value + delta` instead of
  `max(floor, value - delta)`: the decrease branch is relabelled, not implemented — `docs/04` antipattern
  #2 (a class NAME asserted, not its effect measured), named explicitly in the gate's own comment.
- **`g-wvp-c-swap-drifts-year`** — after swapping the entity token, also nudges any 4-digit year found in
  the result by +1 — CONTRACT §3's own named failure mode ("swaps the entity but also drifts the year").
- **`g-wvp-d-nondeterministic-tag`** — stamps `time.time()` into the `tag` field of both numeric members —
  the exact antipattern the gate's own file comment names ("a generator seeded from wall-clock ... fails
  here"), reproduced as code rather than only described.

Each is a real edit to `eval/wrongvalue_perturb/perturb.py` (not a comment, not a doc), each deletes or
inverts the one property its target gate exists to guard, and none touches an adjacent class's mechanism
(confirmed per-mutant: `g-wvp-a`'s mutation also incidentally reds `G-WVP-c`, an expected consequence of
removing the whole entity path, not a design flaw in either mutant or gate).

## Verification — and a departure from `scripts/mutants.sh --apply-all`, recorded

Tried the prescribed path first: `CGO_ENABLED=1 sh scripts/mutants.sh --apply-all
gates/wrongvalue-perturb`, in the foreground, to completion, scoped to the unit — exactly per §3. It
failed on the FIRST mutant with **SELF-MUTATION** (reporting `gates/wrongvalue-perturb/CONTRACT.md` and
all four `*_test.go` files as "changed" by a mutant that only touched `eval/wrongvalue_perturb/
perturb.py`), then its own `restore_tree` check reported **"THE TREE IS NOT WHAT IT WAS."**

Root cause, established before doing anything else: `apply_one`'s self-mutation and restore checks are
built on `git diff HEAD --name-only` — every difference from HEAD, not just what the mutation touched.
This unit's own CONTRACT and test files are themselves still staged-but-uncommitted (the standing `D-24`
backlog this cycle's every round has hit), so they already "differ from HEAD" before any mutant runs, and
the runner's self-mutation guard cannot distinguish that from an actual self-edit. This is a genuine
mechanical incompatibility between the runner's clean-tree assumption and this cycle's uncommitted
backlog — not a defect in the mutants or the gates, and not something a differently-worded mutant would
fix.

**I did not force it, paper over it, or declare the unit accepted on the runner's failed word.** After the
failed sweep, `git status`/`git diff HEAD --stat` confirmed no content was actually lost (the failed
run's own `restore_tree` had merely shuffled several files between the staged index and the working tree
— `OPEN-FINDINGS.md`, `gates/eval-runner/CONTRACT.md`, `ops/conductor/AWAITING-OPERATOR.md`,
`ops/conductor/DECISIONS-PENDING.md` — all byte-identical content, confirmed against the pre-sweep
`git diff HEAD --stat` total of 23 files / 1420(+) / 38(−), unchanged). I re-staged those five files back
to the tree's original split before doing anything further.

**Verified each mutant by hand instead — the same measurement `apply_one` makes, without its git-commit
isolation mechanism**, since that mechanism cannot presently distinguish this unit's own uncommitted
existence from a mutation:

1. Confirmed the target gate GREEN on the clean tree (`go test -tags gate -run <pattern> -v`).
2. Applied the mutation with the exact `python3` edit each `.sh` file contains, verified with
   `git diff -- eval/wrongvalue_perturb/perturb.py` that only the intended lines changed.
3. Ran the full unit (`go test -tags gate -v ./gates/wrongvalue-perturb/...`) and confirmed the target
   gate FAILED, capturing the actual failure message (not just a nonzero exit).
4. Reverted with a marker-anchored `python3` edit (the inverse of step 2 — refuses to touch the file if
   the marker is absent, so it cannot silently no-op or double-apply), then re-confirmed
   `git diff -- eval/wrongvalue_perturb/perturb.py` was empty and all four gates PASS again before moving
   to the next mutant.

Results, in order — every one GREEN before, RED after, clean restore before the next:

```
g-wvp-a-entityswap-never-fires:      TestGWVPa FAIL (class "entity-swap" never appeared)
                                      TestGWVPc FAIL too (expected: removes the whole entity path)
g-wvp-b-decrease-reuses-increase:    TestGWVPb FAIL (year 2016 not < 2013; dec text == inc text)
g-wvp-c-swap-drifts-year:            TestGWVPc FAIL (year drifted 2013 -> 2014 in swap text)
g-wvp-d-nondeterministic-tag:        TestGWVPd FAIL (two fresh-process tag fields disagree, @<ts1> vs @<ts2>)
```

Final state re-verified: `git status --short eval/ gates/wrongvalue-perturb/` shows only the new
`gates/wrongvalue-perturb/mutants/` directory (four `.sh` + four `.gate` files) as untracked; nothing else
differs from before this round started. Full suite green:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...  -> 4/4 PASS
CGO_ENABLED=1 go build ./...                                                 -> clean
sh scripts/citations.sh --check                                              -> violations=0
sh scripts/lineage.sh --check                                                -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/          -> ok
```

**This departure is recorded, not silent**, in `gates/wrongvalue-perturb/CONTRACT.md` §7's new change-log
row and in `OPEN-FINDINGS.md`'s `24RETR-P22` row. `wc -l OPEN-FINDINGS.md` unchanged (369) before/after;
`citations.sh --check` re-confirmed `violations=0` after the edit.

## A new observation, surfaced rather than routed around

The `D-24` backlog is no longer just a landing-time nuisance (four lanes blocked from `git commit`) — it
now breaks a *different* mechanical guarantee: `scripts/mutants.sh`'s own self-mutation and tree-restore
detectors assume the tree is clean against HEAD before a mutation lands, and a fresh gated unit authored
and greened entirely within one uncommitted cycle can never satisfy that assumption until it is committed.
Any future unit gated and accepted inside this same backlog will hit the identical false SELF-MUTATION.
Not filing a fresh D-item for this — it dissolves the moment `D-24` itself clears (this unit's CONTRACT/
tests land in a real commit, and `git diff HEAD` for the unit goes back to being "only what a later mutant
touches") — but naming it here so whoever resolves `D-24` knows it is not only a `git commit` convenience.

## Whether `24RETR-P22` is now closeable

No — recorded above and in the `OPEN-FINDINGS.md` note. The CONTRACT/gate half is now DONE (green,
mutant-certified). The finding's own complaint was that the false-accept measurement draws from a narrow,
single-branch generator; this unit makes a *broader* generator reachable and effect-checked, but CONTRACT
§5 explicitly does not require — and this round did not do — wiring `perturb_classes()` into any sampling
harness (a rebuilt `HOLE-1` instrument). Closing the finding now would repeat exactly the shape
`24CONF-P23` caught in `REVIEW-r212`'s premature `24EVAL-P2` closure: a green gate is not the same claim
as the finding being resolved end to end.

## The builder's holes — resolved

None named beyond `REPORT-24RETR-P22-builder-perturb-classes.md`'s own handoff ("reviewer-lane: the
acceptance mutant pass ... `perturb.py` is ready to mutate") — done above.

## What was right, said plainly

The builder's implementation needed no correction to pass any of the four gates on the first read — the
numeric delta/floor logic, the fixed decoy table, and the pure-regex/no-randomness design were all exactly
what the CONTRACT asked for, and every mutant here had to introduce a genuine defect rather than exploit
an existing gap. `REVIEW-r219`'s CONTRACT was specific enough (frozen key names, frozen call surface, a
named defect shape per class) that writing real mutants against it required no re-reading of `docs/04` —
the CONTRACT's own §1–§3 already named the shape each mutant needed to take.

## My own errors, named

`scripts/mutants.sh --apply-all` was tried first, per the standing instruction ("your word is not the
pass"), and only abandoned after it concretely failed and I had verified by hand that its failure was a
tooling/tree-state mismatch, not a real defect in my mutants — I did not assume this going in. The
hand-verification above is the same measurement, just without the runner's git-commit isolation step,
and I would rather have not needed it.

## Next

- `D-24` still needs the operator's `git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md` (or a
  standing allow-list fix) before this cycle's growing backlog of reviewer/builder/auditor work can land
  as real commits — now also blocking `scripts/mutants.sh`'s normal operation on any unit gated within
  this same uncommitted window, per the observation above.
- `24RETR-P22`'s CONTRACT §5 follow-on (wiring `perturb_classes()` into a rebuilt `HOLE-1` sampling
  harness) is separate, unbound, builder-lane work — named but not scheduled by this round.
- No further HIGH or MED reviewer-lane finding is actionable this round without repeating an
  already-recorded block (`D-22` Part B / `HOLE-1` sandbox access is operator-only, `D-23`'s docs/00
  diff is operator-only). Ending this round cleanly per the CONDUCTOR ADDENDUM §3.
