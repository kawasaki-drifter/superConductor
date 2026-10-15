# TODO — `gates/grounding-fronted-redundancy` (G-FRA), `FRA-3` entity-denoting check — builder

## PHASE 1 — gap analysis against `CONTRACT.md` (change-log #3, `24GROUND-P50`)

`REVIEW-r266` named this the next builder step: `mainClauseRenamesLead`'s carve-out fires on a
scope-limiting fronted frame ("In early trials,") exactly as readily as a genuine entity appositive,
because it never checks that `lead` denotes a referent at all. `CONTRACT.md` §1 `FRA-3` requires the
carve-out not fire unless `lead` is itself an entity-denoting NP; §6 item 4 owes a mutant that deletes
the entity-check (must flip `G-FRA-p50-frame-lead`/`-second` back to wrongly-admitted); §6 item 5 owes a
`G-CLD`/`G-PCX` regression re-run (both landed in the same function the same day).

Found the fix already implemented in the working tree (uncommitted, no TODO/REPORT yet written for it —
picked up mid-round): `leadDenotesEntity(sentence[:i])` gates the `mainClauseRenamesLead` call, checking
the RAW text before the comma (before `assertedTokens` strips the leading preposition) against a
`frontedFramePrepositions` map bounded to exactly `{"in", "following"}` — the two prepositions
`CONTRACT.md` §4's p50 rows measure, named as a residual rather than generalised to the wider
`temporalRestrictionOperators`/`scopeAdjunctHeads` sets per CONTRACT §5 item 2's own "measure, don't
assume" discipline.

## Verification run this round

- `CGO_ENABLED=1 go test -tags gate -run TestGroundingFrontedRedundancy -v ./gates/grounding-fronted-redundancy/` → PASS
- `CGO_ENABLED=1 go test -tags gate -run TestGroundingCoordinatedDisjunct -v ./gates/grounding-coordinated-disjunct/` → PASS (CONTRACT §6 item 5 regression)
- `CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-premise-construction/` → PASS (CONTRACT §6 item 5 regression)
- `CGO_ENABLED=1 go build ./...` → ok
- `go build ./cmd/scd-entail/` → ok
- `sh scripts/citations.sh --check` → violations=0
- `sh scripts/lineage.sh --check` → violations=0
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → ok

## HOLES

1. **`ops/conductor/DECISIONS-LOG.md` has a markdown corruption at line 85**, pre-existing in the
   currently-staged (uncommitted) `D-35` ruling text: the `### D-34` header itself is missing — line 85
   reads a bare `" — \`gates/grounding-premise-construction\`'s \`G-PCX-head\` row stays refused..."`
   with no heading prefix, so the file now has two ruling bodies concatenated under one `### D-35`
   heading and `D-34`'s own heading is gone. Not this lane's file to fix (`DECISIONS-LOG.md` is
   adjudicator-owned, `REVIEW-r210`) and not touched here — named so the adjudicator/reviewer lane that
   next commits that file sees it before it lands on `main`.
2. §6 items 1/2/4 (the owed mutants) and the acceptance mutant pass are reviewer-lane, not attempted here.

## Next

Reviewer: `FRA-3`'s mutant (§6 item 4) + the `G-CLD`/`G-PCX` regression re-run (§6 item 5, already green
above, reviewer's own to re-confirm at acceptance) + `24CONF-P38`'s own `--apply-all` re-certification
(named INCONCLUSIVE in `REVIEW-r266` pending this fix landing).
