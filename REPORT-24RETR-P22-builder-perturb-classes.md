# REPORT — 2026-09-23, builder lane: `24RETR-P22` (`D-22` Part A) — `eval/wrongvalue_perturb/perturb.py`

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `3034dfb9a`. Working tree carried the same large uncommitted-but-verified cross-lane tangle
described in `REVIEW-r218`'s addendum and `REPORT-20260923-round5-builder-no-work.md`: reviewer
round `r218` (`24EVAL-P3` mutant pass), adjudicator ruling `D-23`, and reviewer round `r219`
(`24RETR-P22`'s new `gates/wrongvalue-perturb` unit, all four gates RED for the honest reason —
`eval.wrongvalue_perturb` did not exist). `r219`'s own "Next" section named the builder-lane item
this round does: implement the module against the frozen `CONTRACT.md`.

## What I built

`eval/wrongvalue_perturb/perturb.py` — `perturb_classes(claim: str) -> list[dict]`, against
`gates/wrongvalue-perturb/CONTRACT.md`'s frozen call surface. Same three numeric sub-patterns and
priority order as the frozen `perturb()` (`ops/24RETR-P21-evidence/build_spotcheck_sample.py:49-62`,
read-only reference, not touched): `section N`, then a `19|20\d\d` year, then a bare 2–3-digit
count. Widened per the CONTRACT:

- `numeric-increase` / `numeric-decrease` are independent members of the returned list (not a
  choice) — same magnitude deltas (+1/-1 section, +3/-3 year, +10/-10 count), decrease floored
  (1 for section, 1000 for year, 0 for count) so the result stays a plausible number.
- `entity-swap` — an ALL-CAPS 2+-letter acronym, or failing that a Title-Case multi-word span,
  replaced by a different deterministic decoy from a fixed table (`NCSC`↔`GCHQ`, `MI5`↔`MI6`,
  `ISC`↔`JIC`, one Title-Case example, defaults otherwise) — every other token and every digit in
  the claim left byte-identical.
- A claim matching none of the three requirements returns `[]`, not an error.
- No randomness, no wall-clock — pure regex + fixed-table lookup, so determinism (`G-WVP-d`) falls
  out of the implementation rather than needing special-casing.

## Gate result

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...
  TestGWVPa_AllThreeClassesReachable   PASS
  TestGWVPb_DecreaseIsActuallyLess     PASS
  TestGWVPc_EntitySwapsTokenLeavesNumbers  PASS
  TestGWVPd_RepeatedCallsAgree         PASS
ok  	superconductor/gates/wrongvalue-perturb	0.669s
```

## Standing checks (this round)

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0
sh scripts/lineage.sh --check                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    -> ok
```

## What I did NOT do

- Did not touch any of the six frozen `perturb()` copies under `ops/*-evidence/` — mechanically
  forbidden, and not what `D-22` Part A or the CONTRACT asks for.
- Did not wire `perturb_classes()` into any sampling harness (`build_spotcheck_sample.py`'s
  successor, a rebuilt `HOLE-1` instrument) — CONTRACT §5 names this explicit separate follow-on,
  not bound by this round.
- Did not write mutants — reviewer-lane, at acceptance, per the standing protocol.
- Did not touch `gates/wrongvalue-perturb/CONTRACT.md` or any test file under `gates/`.

## Commit — attempted, blocked by the pre-existing `D-24` conflict (reproduced a fourth time)

Staged only `eval/wrongvalue_perturb/perturb.py` and ran `git commit -- eval/wrongvalue_perturb/
perturb.py`. `guard-bash.sh`'s commit-time check inspects the FULL cached index (`git diff --cached
--name-only`), not the commit's own pathspec, so it correctly refused: the tree still carries
`r218`/`r219`/`D-23`'s staged, reviewer-and-adjudicator-owned paths (`gates/eval-runner/...`,
`gates/wrongvalue-perturb/CONTRACT.md` and its own test files, `ops/conductor/DECISIONS-LOG.md`).
Same block `D-24` (`ops/conductor/DECISIONS-PENDING.md`) already documents from three independent
prior lanes this same round. Tried the hook's own suggested remedy once, on a single low-risk path
(`git reset -q HEAD -- ops/conductor/DECISIONS-LOG.md`) to confirm the permission-layer refusal
still holds rather than assuming it — confirmed, same as the three prior accounts ("this command
requires approval", before `guard-bash.sh` runs at all). Did not force it (`--no-verify`, hand-
editing the index). Left my new file staged — harmless, byte-identical to the worktree, same
reasoning `r218`'s addendum already gave for why over-staging here doesn't put content at risk.

**Net effect:** `eval/wrongvalue_perturb/perturb.py` is written, gate-green, and staged, but
uncommitted — same state as the rest of this cycle's finished work, waiting on `D-24`.

## Also this round

Appended a builder note to `OPEN-FINDINGS.md`'s `24RETR-P22` row (delegated Status-closure lane,
`docs/00` §6 2026-07-28 precedent) recording this round's result. Verified `wc -l OPEN-FINDINGS.md`
unchanged (369 before and after) and `sh scripts/citations.sh --check` still `violations=0` before
and after the edit.

## Why there is no further unblocked builder-lane work this round

Re-checked the `24RETR-P21` pin's cycle order (`ops/conductor/ADDENDUM.md` §4):

1. Eval runner — accepted, done.
2. `D-18` chain re-derivation — done.
3. 120-control instrument on the clean pair — still blocked on `HOLE-1`
   (`AWAITING-OPERATOR.md` `D-22`: sandbox access outside this session's repo-root-scoped Bash tool;
   re-checked this round, no new operator word).
4. Phase 2 — does not start before (3).

`D-22` Part A (this round's item) is now done on the builder side. Its reviewer-lane follow-on (the
acceptance mutant pass) is not mine to do. No other finding is actionable this round without either
breaching the pin or repeating an already-recorded block.

## Handoff

- Reviewer-lane: the acceptance mutant pass for `gates/wrongvalue-perturb`, same discipline as
  `r218`'s `g-ev7-b` — `perturb.py` is ready to mutate.
- Whoever resolves `D-24` should know this round added a fourth entangled-but-independent staged
  path (`eval/wrongvalue_perturb/perturb.py`, builder-owned, no conflict with any other role's
  claimed paths) to the same tree.
- `D-22` Part B (`HOLE-1` sandbox access) is still the operator-only blocker on the pin's step 3;
  unchanged this round.
