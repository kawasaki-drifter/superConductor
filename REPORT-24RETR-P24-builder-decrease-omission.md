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

## Landing

Staged and committed this round, explicit paths only (avoiding the standing `D-24` wall, which is scoped
to `ops/conductor/DECISIONS-LOG.md`, untouched by this commit): `eval/wrongvalue_perturb/perturb.py`,
`gates/wrongvalue-perturb/CONTRACT.md`, `gates/wrongvalue-perturb/g_wvp_f_decrease_absence_test.go`,
`OPEN-FINDINGS.md` (already-staged `24RETR-P24` row from `r225`), `REVIEW-r225-gate-24RETR-P24-decrease-
absence.md`, this report. No `ops/conductor/` write, no other `gates/` file touched.

## Next

- Reviewer lane: acceptance mutant pass for `G-WVP-f` (one real-bug mutant, e.g. drop the `if dec_value >=
  0` guard) once this fix is reviewed.
- `24CONF-P24` (MED, `guard-bash.sh` pathspec bug), `24SEAL-P6` (MED, lane decision), `D-24`/`D-22`
  (operator-blocked walls) — all unchanged, not this round's scope.
