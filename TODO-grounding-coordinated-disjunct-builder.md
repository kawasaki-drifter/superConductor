# TODO — builder, `gates/grounding-coordinated-disjunct` (`G-CLD`)

## Round 2026-10-12/13, post r270 (`CLD-3`, `24GROUND-P52` companion fix) — DONE, builder side

`REVIEW-r270` amended `CONTRACT.md` with `CLD-3` (the `leadDenotesEntity`-style companion precondition
`secondDisjunctByFullName` lacked) and a new RED arm, `G-CLD-ctl-fronted-adjunct-then-coord` (2 rows).

Built the fix: `dropsFrontedAdjunct`'s `secondDisjunctByFullName` call site now also requires
`leadDenotesEntity(sentence[:i])`, reusing the same function `mainClauseRenamesLead`'s own call site
(`FRA-3`) already calls one block below — no new discriminator, per CONTRACT §1. Full detail in
`REPORT-G-CLD-builder.md`.

Gate green, all 8 rows, real on-box entailer: `go test -tags gate -count=1 -v
./gates/grounding-coordinated-disjunct/...`. Sibling gates re-run clean (`G-FCB`, `G-PCX`, `G-FRA`).
Integrity checks (`citations.sh`, `lineage.sh`, `TestG09`) all violations=0 / ok.

**`G-CLD`'s `CLD-3` mutant pass (CONTRACT §6 items 4–5) is owed to the reviewer next**, not run by me.

## HOLES

Same three named in `REPORT-G-CLD-builder.md`: mutants unrun, residual §5 item 7's scope unwidened,
no served-wire/L3.8-harness remeasurement. Nothing new found this round.

**No further builder-lane work was unblocked after this at session end** — `L3.7`'s CONTRACT is still
reviewer-lane (`gates/L3.7/` does not exist yet). Checked directly before stopping.
