# REPORT — `24LEDGER-P3` (builder half, `scripts/citations.sh`, gate `G-CIT-j`)

## What I built

`scripts/citations.sh` resolved ledger rows against exactly one hard-coded file
(`${root}/OPEN-FINDINGS.md`), so any of the 155 rows `4b2308487` moved to `OPEN-FINDINGS-ARCHIVE.md`
became permanently unroutable to the census — every historical and future citation of an archived id
reported `UNROUTED` forever. `gates/D0`'s own half of this defect (`ledgerFileNames`, `ledgerRows`,
`isLedgerFile`) was already fixed directly by the reviewer (exam-owned infra, `docs/03` §2, commit
`f1edafe5c`); this was the remaining builder-owned half, per `CONTRACT §3`'s stated reason the script lives
outside `gates/` at all — "the party that writes the citations must be able to reach the mechanism that
judges them."

Changed, `scripts/citations.sh` only:

- Added a `parseLedgerFile` awk function (factored out of the old inline single-file read) that opens one
  file, folds its `|`-delimited rows into the shared `rows` set, and returns whether it opened at all.
- The `BEGIN` block now calls it once for `OPEN-FINDINGS.md` and once for `OPEN-FINDINGS-ARCHIVE.md`,
  summing the "opened" count. `bad` (CANNOT ANSWER) is only set when **neither** opens — an absent archive
  is not fatal, mirroring `ledgerRows`'s `found == 0` condition in `gates/D0` exactly, because
  `OPEN-FINDINGS-ARCHIVE.md` did not exist before `4b2308487` and a fixture root need not carry it.
- The `find` walk now also excludes `OPEN-FINDINGS-ARCHIVE.md` from the citation scan, for the same
  self-reference reason `OPEN-FINDINGS.md` was already excluded — an archived row's own body cites other
  ids (this very finding's row is an example, citing five).

## Gates' state

```
$ go test -tags gate -count=1 ./gates/citation-routing/ -run TestGCIT -v
... TestGCITa through TestGCITi: PASS (unaffected)
=== RUN   TestGCITj_TheLedgerFileSetIsClosed
--- PASS: TestGCITj_TheLedgerFileSetIsClosed
    --- PASS: .../a_row_that_lives_only_in_the_archived_ledger_file_still_resolves
    --- PASS: .../a_row-shaped_line_in_an_undeclared_file_does_not_resolve
    --- PASS: .../the_archived_ledger's_own_row_bodies_are_excluded_from_the_citation_scan
PASS
ok  	superconductor/gates/citation-routing	0.606s

$ go build -tags gate ./...
(clean)

$ sh -n scripts/citations.sh
(clean)

$ sh scripts/citations.sh --check
CENSUS: cited=281 resolving=275 declared=0 violations=1   # was violations=5807 at HEAD before this fix
```

No mutants were written — none are owed by this pass; `G-CIT-j` was added at the same acceptance round
that gated it (`r140`), and `24GATE-P5`'s prior six certifying mutants for `a`–`i` are untouched and
unaffected (verified: `TestGCITa`–`i` all still PASS, no source outside `scripts/citations.sh` touched).
The reviewer's mutant pass against `G-CIT-j` specifically is still owed, same as any other freshly-green
arm.

## HOLES

- **`gates/D0`'s `G0.9` (`TestG09_CitedFindingIdsHaveLedgerRows`) still FAILs at HEAD, unrelated to this
  fix.** `REVIEW-r140-gate-24LEDGER-P3-and-24GROUND-P23-segmentation.md:22` cites `ghostID(60)`'s id, a synthetic
  test-fixture id (`ghostID(60)`, from `gates/citation-routing`'s own test file) quoted in the reviewer's
  prose describing a test's expected output. It reads as a real citation to both `G0.9` and the census
  because it is id-shaped, but it names no actual finding and will never get a ledger row. Confirmed via
  `git stash` that this exact failure (and this exact citation) predates my change — the census's own
  violation count fell from `5807` to `1`, and the one remaining hit is this same, unchanged citation.
  Neither file is mine to edit: `REVIEW-*.md` is reviewer-owned, `G0.9` is exam-owned infra. Recorded here
  so the next pass does not mistake it for something `24LEDGER-P3` left behind.
- The census's `violations=1` above is that same pre-existing hit, not a new one.

## Nothing in `GATES.md`/`CONTRACT.md` looked wrong here

`G-CIT-j`'s CONTRACT text names no mechanism (either a second hard-coded filename or a shared manifest
satisfies it, per `REVIEW-r140`), and the fix taken — mirroring `gates/D0`'s already-reviewer-fixed
approach exactly — is the smaller of the two, no shared-manifest indirection introduced for one caller and
one already-independent reader.
