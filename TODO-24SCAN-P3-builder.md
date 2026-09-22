# TODO — `24SCAN-P3` (HIGH, builder lane)

Source: `OPEN-FINDINGS.md`'s open row for this finding, filed by
`REVIEW-r191-gate-24SCAN-P2-cDrivenReads.md`.

`gates/scan-destination` `G-CELL-a` (static census) and `G-CELL-b` (live poisoned-cell drive) are RED
at HEAD over `services/knowledge/dense.go`'s `RetrieveDense`: `e.dim` scans into `var dim int` and
`e.embedding` scans into `var blob []byte`, neither on the CONTRACT's frozen safe side (`*string` or an
in-package `sql.Scanner`). `G-CELL-b` measures a live disclosure on `dim` (the planted canary comes back
verbatim in the `sql: Scan error … converting … to a int: invalid syntax` text).

## Plan

1. Route `dim` through `intCell` — same pattern `dense.go:85` already uses for the locator columns in
   this exact query, and the one `G-CELL-a`'s failure message names directly. — DONE
2. Decide `blob`'s treatment. `store.go`'s own class-rule matrix (the comment above `intCell`) currently
   measures `[]byte` CLEAN — but `G-CELL-a`'s own static predicate (`gates/scan-destination/g_cell_test.go`
   §2, explicitly UNCHANGED by Amendment 1) only recognises `*string` or a `sql.Scanner` by name; a `*[]byte`
   destination fails the census regardless of the driver measurement. Two options per the finding's own
   fork: (a) a `[]byte`-shaped in-package `sql.Scanner` wrapper, or (b) argue `G-CELL-a`'s safe-side list
   needs a BLOB-affinity rule. `gates/` is not builder's to edit and the CONTRACT text is explicit and
   frozen, so (a) — added `blobCell` in `store.go`, mirroring `intCell`. — DONE
3. Gate-verify against the UNMODIFIED `G-CELL-a`/`G-CELL-b`/`G-CELL-c`/`G-CELL-c2`. — DONE, all four PASS.
4. Mutant-verify. — BLOCKED this round: `gates/scan-destination/g_cellc_effect_test.go` carries an
   uncommitted reviewer-lane edit (`24SCAN-P2`'s `cDrivenReads` widening, `REVIEW-r191`); the mutant
   runner treats any uncommitted file under `gates/<unit>/` as SELF-MUTATION and refuses to run
   (`24EXAM-P1`/`P5` shape). Not builder's file to commit. See this round's REPORT.

## HOLES

- Mutant re-verification of `G-CELL-a`/`G-CELL-b` against this fix is owed once
  `g_cellc_effect_test.go` is committed by the reviewer lane.
- `24SCAN-P1` (HIGH, pre-existing) — the broader `services/knowledge` SQL-layer enumeration — still not
  started.
