# TODO — `24GROUND-P56` (`gates/grounding-frame-clause-boundary` amendment, `FCB-3`/`FCB-4`)

## Gap analysis (against CONTRACT.md as gated at r281, `075aa11a3`)

Gate RED at pickup: `G-FCB-trailing-condition` wrongly ADMITTED (want REFUSED); every other row
including the new `G-FCB-ctl-leading-condition` PASS.

CONTRACT §0b names the exact mechanism: `frameOperatorsScoped`'s trailing no-overlap exemption
(added for ATTRIBUTION/EVIDENTIALITY hedges, `FCB-1`) is wrongly extended to CONDITION-class
operators, which must scope the whole preceding clause regardless of overlap — the same way `lead`'s
operators already do unconditionally.

## Done

1. Added `conditionClassOperators` (`api/grounding/support.go`), mirroring `frameOperators`' own
   CONDITION-class section verbatim (single- and multi-word entries) — same pattern as the existing
   `temporalRestrictionOperators` carve-out, but carved IN rather than OUT: a trailing CONDITION
   operator is required of the claim even with no token overlap.
2. `frameOperatorsScoped`: when `rest`'s operators don't overlap the claim, no longer exempt them all —
   only exempt the ones that are NOT in `conditionClassOperators`. CONDITION-class trailing operators
   are now folded into `required` unconditionally, same treatment as `lead`.
3. Gate green: `go test -tags gate -count=1 -v -run TestGroundingFrameClauseBoundary
   ./gates/grounding-frame-clause-boundary/` — PASS, all 7 rows.
4. §6 item 3 sibling re-run (full, unmutated): `grounding-frame-precision`, `grounding-frame-position`
   (+ceiling), `grounding-frame-punctuation` (+ceiling), `grounding-fronted-redundancy`,
   `grounding-coordinated-disjunct`, `grounding-premise-construction`, `grounding-acronym-lead-scope`
   — all green, no regression.
   `grounding-frame-class`, `grounding-projection`, `grounding-veto-coverage` reproduce the SAME
   pre-existing failures named in this CONTRACT's own §0 (the `D-30` `servedOnly` collision,
   `24CONF-P37`/`24GROUND-P47-READING`) — confirmed same test names, same reasons, before and after;
   not a regression from this fix.
5. Integrity: `citations.sh --check` violations=0, `lineage.sh --check` violations=0, `TestG09` ok,
   `go build ./...` clean.

## Owed to the reviewer (§6, at acceptance — not mine to write)

Items 4-5: a mutant deleting the `conditionClassOperators` carve-out (red `G-FCB-trailing-condition`,
green elsewhere) and a mutant widening it to require every trailing operator unconditionally (red
`G-FCB-first-fact`, green `G-FCB-trailing-condition`/`G-FCB-ctl-leading-condition`) — these certify
the fix discriminates by operator class, not "require every trailing operator" in disguise.

## HOLES

None named by this round. CONTRACT §5 items 6-7 (residual CONDITION operators beyond "provided";
trailing-condition-with-overlap) are the CONTRACT's own named residuals, not resolved by this fix and
not claimed to be.

## `just tripwire` — running at hand-off, foreground, to completion; result appended to the commit/report.
