# REPORT — `24GROUND-P56` (HIGH for dogfood), `gates/grounding-frame-clause-boundary` amendment (`FCB-3`/`FCB-4`)

## What I built

`REVIEW-r281` gated this amendment: `frameOperatorsScoped`'s trailing no-overlap exemption — added to
exempt an ATTRIBUTION/EVIDENTIALITY-class hedge that sits only in the sub-clause after a sentence's
first comma from scoping a claim about the OTHER sub-clause (`FCB-1`) — was wrongly extended to
CONDITION-class operators (`if`/`unless`/`provided`/.../`depending on`). A trailing CONDITION clause
conditions the WHOLE preceding clause regardless of token overlap, the same way `frameClauseSplit`'s
`lead` half already requires unconditionally; the exemption let a claim drop a trailing "provided"
whenever the claim shared no token with the condition's own words.

**`api/grounding/support.go`:**

- Added `conditionClassOperators`, a verbatim carve-out of `frameOperators`' own CONDITION-class
  section (single- and multi-word entries), mirroring the existing `temporalRestrictionOperators`
  carve-out pattern — but carved IN rather than OUT: membership in this set means the operator is
  required of the claim even with no token overlap.
- `frameOperatorsScoped`: restructured the no-overlap branch. On overlap, behaviour is unchanged (every
  `rest` operator required). On no overlap, only operators NOT in `conditionClassOperators` are now
  exempted; CONDITION-class operators are still folded into `required`, same treatment as `lead`.

No other function touched. `frameClauseSplit`, `frameClauseOverlapsClaim`, and `frameGuard` itself are
unchanged — the fix is entirely inside `frameOperatorsScoped`'s own branch, per CONTRACT §5 residual 5
("the fix shape is not prescribed... only `grounding.ChunkBacksClaim`'s boolean result is asserted") and
`FCB-4`'s own requirement that `frameClauseSplit` stay untouched.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingFrameClauseBoundary ./gates/grounding-frame-clause-boundary/
--- PASS: TestGroundingFrameClauseBoundary (0.00s)
PASS
```

All 7 rows pass, including `G-FCB-trailing-condition` (the amendment's own finding, RED at pickup) and
`G-FCB-ctl-leading-condition` (the amendment's own regression control).

**§6 item 3 sibling re-run** (every unit whose CONTRACT names `frameGuard`/`frameOperatorsIn`/condition
(4), re-run in full, unmutated):

```
CGO_ENABLED=1 go test -tags gate -count=1 \
  ./gates/grounding-frame-precision/... ./gates/grounding-frame-class/... \
  ./gates/grounding-frame-position/... ./gates/grounding-frame-punctuation/... \
  ./gates/grounding-fronted-redundancy/... ./gates/grounding-coordinated-disjunct/... \
  ./gates/grounding-premise-construction/... ./gates/grounding-acronym-lead-scope/...
```

Green: `grounding-frame-precision`, `grounding-frame-position` (+ceiling), `grounding-frame-punctuation`
(+ceiling), `grounding-fronted-redundancy`, `grounding-coordinated-disjunct`,
`grounding-premise-construction`, `grounding-acronym-lead-scope`.

`grounding-frame-class` (`G-FRC-w`) and, checked further per CONTRACT §0's own naming,
`grounding-projection` (`G-PRJ-a`, `G-PRJ-d`) and `grounding-veto-coverage` (`G-VCV-w`) fail — but on the
SAME test names, for the SAME reason CONTRACT §0 already names before this change (the `D-30`
`servedOnly` collision, `24CONF-P37`/`24GROUND-P47-READING`, confirmed independently in
`REVIEW-r269`/`REVIEW-r279`): a witness claim never reaches the served envelope, unrelated to
`frameGuard`/`frameOperatorsScoped`. Not a regression from this fix.

## Integrity checks

```
sh scripts/citations.sh --check        -> CENSUS: cited=440 resolving=435 violations=0
sh scripts/lineage.sh --check          -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go build ./...           -> clean
CGO_ENABLED=1 just tripwire            -> TRIPWIRE: deterministic subset GREEN (foreground, to completion)
```

All run again after the commit (`61f7c340e`), same results.

## HOLES

None named by this round. CONTRACT §5's own residuals stand unresolved, as scoped:

- **Item 6** — this fix covers the CONDITION class in general (all ~24 single/multi-word entries now
  carve in, not just "provided"), which is wider than the CONTRACT's own minimum ("a fix narrow enough
  to special-case `provided` alone would not be caught by this unit's own rows" — I did not take that
  narrower option, since the class list already exists verbatim in `frameOperators` and copying it cost
  nothing extra). Still unmeasured by any gate row beyond "provided" itself — the residual is honestly
  named, not newly closed by my choice to generalize.
- **Item 7** — a trailing CONDITION clause that DOES overlap the claim is still untested; my change does
  not touch the overlap branch at all, so its behaviour (unchanged: all `rest` operators required on
  overlap, which was already correct for this case independent of class) is unaffected either way.

## Nothing in `GATES.md`/`CONTRACT.md` struck me as wrong

The CONTRACT's own §0b measurement, fixture, and §6 mutant predictions all matched what I found
building against them — no correction owed back.

## Owed to the reviewer (§6, at acceptance)

Items 4-5 are not mine to write: a mutant deleting `conditionClassOperators`' use (or the map itself)
must red `G-FCB-trailing-condition` while every other row stays green; a mutant widening the carve-in to
require every trailing operator unconditionally (not just CONDITION-class) must red `G-FCB-first-fact`
while `G-FCB-trailing-condition`/`G-FCB-ctl-leading-condition` stay green.

Commits: `61f7c340e`.
