# TODO — `24GROUND-P55` / `gates/grounding-acronym-lead-scope` (`G-ALS`) — builder

Source: `REVIEW-r280-ledger-hygiene-gate-24GROUND-P55-and-P46-P53-amendment.md` §2. CONTRACT frozen,
RED at authoring (`G-ALS-find-1`/`G-ALS-find-2` wrongly admitted; `G-ALS-ctl` passes).

## Fix (CONTRACT §0's own measured mechanism)

`api/grounding/support.go` — `dropsFrontedAdjunct`'s first carve-out call site (`leadNamesOwnAcronym`,
was line 2749) was missing the `leadDenotesEntity(sentence[:i]) &&` precondition its two younger
siblings (`secondDisjunctByFullName`/`CLD-3`, `mainClauseRenamesLead`/`FRA-3`) already carry two lines
below it. Added verbatim, same guard, no new discriminator (CONTRACT §1 `ALS-2`, REVIEW r280 §5 note on
why this was isolable on the first attempt).

## Status: DONE

- [x] Gate green: `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingAcronymLeadScope ./gates/grounding-acronym-lead-scope/` — PASS, all 3 rows.
- [x] Sibling regression (CONTRACT §6 items 2-3): `grounding-fronted-redundancy`, `grounding-coordinated-disjunct`, `grounding-premise-construction`, `grounding-headop-scope` all green unmutated.
- [x] Certifying mutant (CONTRACT §6 item 1, measured by this builder, not just predicted): reverting the
      added bound flips `find_1`/`find_2` back to RED (wrongly admitted) while `G-ALS-ctl` stays green.
      Confirmed, then reverted cleanly (`git diff` matches the 5-line fix only).
- [x] `CGO_ENABLED=1 go build ./...` clean.
- [x] `sh scripts/citations.sh --check` violations=0.
- [x] `sh scripts/lineage.sh --check` violations=0.
- [x] `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` ok.
- [x] `CGO_ENABLED=1 just tripwire` — deterministic subset GREEN, foreground to completion.

## HOLES

None new — CONTRACT §5's own residuals (frame-list narrowness, no corpus-scale replay, real-backend
arm not owed) are the reviewer's, not reopened by this build. The fix is a one-line precondition on an
already-measured, already-isolated call site; no implementation choice was left open to the builder.

Gates are the reviewer's exam — this file records only that the gate went green and how, per
`PROMPT-BUILDER.md` §7. No `REPORT-24GROUND-P55.md` is separately owed beyond this TODO since the gate
was already fully specified and no HOLES surfaced; noting here per the "never stall, park-and-log"
discipline in case the reviewer wants more.
