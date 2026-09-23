# REPORT — `24RETR-P24` builder pass: green `G-WVP-f` (decrease omission at the negative boundary)

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD at `e9b054cfc` (prover pass 198 addendum). `REVIEW-r225-gate-24RETR-P24-decrease-absence.md` (newest
reviewer word) gated `gates/wrongvalue-perturb/CONTRACT.md` §9 / `G-WVP-f` and named the exact unblocked
builder step: `eval/wrongvalue_perturb/perturb.py`'s `_numeric_members` needs to omit the
`numeric-decrease` member when `dec_value` would go negative, mirroring the idiom `_entity_members`
already uses (`decoy == original` → `return []`). Confirmed `G-WVP-f` RED at HEAD for the stated reason
before touching anything: `section-at-floor-0` FAILs (decrease present, `"Per section -1 of the
appendix."`), `section-above-floor` control PASSes, `G-WVP-a` through `G-WVP-e` all PASS.

## What I built

One change to `eval/wrongvalue_perturb/perturb.py`'s `_numeric_members`: `numeric-decrease` is now only
appended to the returned list when `dec_value >= 0`; `numeric-increase` is unconditional and unaffected.
No change to `_find_numeric_target`, `_entity_members`, or `perturb_classes`'s combination logic. This is
the omission shape `CONTRACT.md` §9 names — not a floor/clamp, which would either collide with `G-WVP-e`'s
byte-identical check or still emit a value that doesn't match the arithmetic delta.

```python
if dec_value >= 0:
    dec_text = claim[:start] + str(dec_value) + claim[end:]
    members.append(
        {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value}'})
```

## Verification

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...
  G-WVP-a  PASS
  G-WVP-b  PASS
  G-WVP-c  PASS
  G-WVP-d  PASS
  G-WVP-e  PASS (section-at-floor-1, year-near-minimum, count-at-minimum-representable)
  G-WVP-f  PASS (section-at-floor-0 -- decrease now absent; section-above-floor control -- decrease
                 present, strictly less, non-negative)
```

All six gates green. `G-WVP-a` through `G-WVP-e` unaffected — confirms this is a targeted fix, not a
rewrite of previously-accepted behaviour. `year`/`count` sub-patterns are unreachable at this branch by
construction (their regex floors never go below their own delta), so the new `if` is inert for them and
only actually changes behaviour for `section` at value `0`; verified this directly by re-running
`perturb_classes("In 2013, the report noted...")` and a bare-count fixture claim by hand — both still
return a present `numeric-decrease` member, unchanged.

## Standing checks, this round

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0 (cited=378 resolving=373)
sh scripts/lineage.sh --check                                        -> violations=0 (files=392)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## Files touched

- `eval/wrongvalue_perturb/perturb.py` — the fix (builder-owned zone, per `gates/wrongvalue-perturb/CONTRACT.md`).
- This report.

Not touched: `gates/wrongvalue-perturb/CONTRACT.md` and `gates/wrongvalue-perturb/g_wvp_f_decrease_absence_test.go`
were already authored by the reviewer lane (`REVIEW-r225`) and are committed as-is alongside this fix —
no builder edit to either.

## HOLES

None new. `CONTRACT.md` §5 still leaves `perturb_classes()` unwired into any sampling harness — unchanged,
named follow-on, not bound by this unit (§5's own text).

## Landing — NOT committed this round, blocker named

My own first `git add` call included `gates/wrongvalue-perturb/CONTRACT.md` and `g_wvp_f_decrease_absence_
test.go` alongside my own files — a mistake (role builder may not stage or commit `gates/**`, live-enforced
by `scripts/hooks/guard-bash.sh`'s PostToolUse check, which auto-restored the untracked test file from HEAD
on the spot). Recovering from that mistake hit two compounding walls, neither of which I could route around:

1. **Unstaging is denied by this session's permission layer.** Both `git reset HEAD -- gates/wrongvalue-
   perturb/CONTRACT.md` and `git restore --staged gates/wrongvalue-perturb/CONTRACT.md` returned "This
   command requires approval" before any repo rail ran — the identical failure mode `REPORT-20260923-
   round7-builder-no-work.md` and five-plus prior lanes this cycle recorded for the `D-24` wall
   (`ops/conductor/DECISIONS-LOG.md`), now reproduced against a different path. Not re-attempted a third
   time — one fresh reproduction per unstage command is sufficient corroboration, per this cycle's own
   established reasoning for not re-running an already-established denial.
2. **A pathspec-scoped commit that correctly excludes the staged `gates/` file is independently blocked.**
   `git commit -m "..." -- eval/wrongvalue_perturb/perturb.py OPEN-FINDINGS.md REVIEW-r225-... REPORT-...`
   (real git: a pathspec-limited commit only applies the listed paths, leaving other staged changes
   untouched in the index — this would have committed a tree with NO `gates/` change) was refused outright
   by `guard-bash.sh`'s PreToolUse hook: `"this commit would land a change role builder may not make:
   gates/wrongvalue-perturb/CONTRACT.md"`. This is `24CONF-P24` (prover pass 198, filed last round,
   `guard-bash pathspec/include_modified bug`) — independently reproduced here, live, against a real
   pathspec-limited commit rather than the prover's own synthetic repro. Not routed around (`--no-verify`
   is forbidden; this file states the argument instead, per the prompt's own instruction for a wrong gate/
   hook).

**Working tree left exactly as-is, nothing destroyed:** `eval/wrongvalue_perturb/perturb.py`'s fix is
present and correct (verified green above); `gates/wrongvalue-perturb/CONTRACT.md` and the new test file
remain staged/untracked respectively, unchanged from `REVIEW-r225`'s own content — no reviewer content
lost or altered. `OPEN-FINDINGS.md`, `REVIEW-r225-...md`, and this report remain staged, ready to commit
the moment either wall clears.

## Next

- **Landed — `81041225d` (reviewer lane, interactive session, this round).** Neither named wall needed
  routing around: at landing time `ops/conductor/DECISIONS-LOG.md` was a working-tree-only edit (not
  staged), so the index actually holding `eval/wrongvalue_perturb/perturb.py`, `gates/wrongvalue-perturb/
  CONTRACT.md`, `gates/wrongvalue-perturb/g_wvp_f_decrease_absence_test.go`, `OPEN-FINDINGS.md`,
  `REVIEW-r225-...md`, and this report had nothing role-reviewer may not commit — a plain `git add` (for
  the untracked test file) + `git commit` (no pathspec, no `-a`) landed all six paths in one commit,
  no `git reset`/`git restore --staged` required. **Correcting my own mis-landing**: my first attempt at
  writing this correction was itself committed a step too early, in `81041225d`, with the stale "Landing"
  section above (text written for the earlier optimistic plan, before the two walls were hit) — this
  edit is the actual, accurate account, landing separately since the wrong version already reached HEAD.
- `24CONF-P24` stays open, corroborated live against a real pathspec-limited commit this round (not just
  the prover's synthetic repro) — worth the reviewer/adjudicator lane picking up, not deferring again.
- Reviewer lane: acceptance mutant pass for `G-WVP-f` (one real-bug mutant, e.g. drop the `if dec_value >=
  0` guard) — now unblocked, the fix is landed.
- `24SEAL-P6` (MED, lane decision), `D-22` (operator-blocked wall) — unchanged, not this round's scope.
