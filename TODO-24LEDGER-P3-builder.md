# TODO — `24LEDGER-P3` (builder half: `scripts/citations.sh`, gate `G-CIT-j`)

Gate: `REVIEW-r140-gate-24LEDGER-P3-and-24GROUND-P23-segmentation.md` Part 1. `gates/D0`'s own half
(`ledgerFileNames`/`ledgerRows`/`isLedgerFile`) was already fixed by the reviewer directly (exam-owned
infra, `docs/03` §2). This TODO covers only the builder-owned half: `scripts/citations.sh` still hard-coded
`ledger="${root}/OPEN-FINDINGS.md"` alone.

## PLAN (single item, no ordering needed)

1. `scripts/citations.sh`: resolve ledger rows against the CLOSED two-file set
   `{OPEN-FINDINGS.md, OPEN-FINDINGS-ARCHIVE.md}`, mirroring `gates/D0`'s `ledgerFileNames` — fatal only
   when NEITHER file opens, not when one is absent (mirrors `ledgerRows`'s `found == 0` fatal condition).
2. Exclude `OPEN-FINDINGS-ARCHIVE.md`'s own row bodies from the citation scan, same reason
   `OPEN-FINDINGS.md` is already excluded (self-referencing rows).

## DONE

Both items landed in one pass (mechanical, no candidate-selection needed — the contract names no
mechanism and `gates/D0`'s already-fixed half is the obvious mirror). `go test -tags gate -count=1
./gates/citation-routing/ -run TestGCIT -v`: all of `a`–`j` PASS, including all three `G-CIT-j` subtests.
`go build -tags gate ./...` clean. `sh -n scripts/citations.sh` clean.

## HOLES

- **`gates/D0`'s `G0.9` (`TestG09_CitedFindingIdsHaveLedgerRows`) still FAILs**, unrelated to this fix and
  pre-existing at HEAD before I touched anything (verified via `git stash`): `REVIEW-r140-...md:22` cites
  `24CIT-P60`, a synthetic test-fixture id (`ghostID(60)` from `gates/citation-routing`'s own test file)
  quoted in the reviewer's prose describing a test's output. It is not a real finding and will never get a
  ledger row. This is a reviewer-owned file (`REVIEW-*.md`) and an exam-owned gate (`G0.9`) — not mine to
  edit either side of. Flagging so it is not mistaken for a regression from this unit's change: the
  violation count the census reports (`scripts/citations.sh`) dropped from `violations=5807` to
  `violations=1`, and that one remaining violation is this same pre-existing citation, confirmed identical
  before and after my change.
