# REVIEW r191 — gate `24SCAN-P2`, `gates/scan-destination` `G-CELL-c2`

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19).*

## Work selection

`ops/conductor/DECISIONS-PENDING.md` OPEN section empty. Per `ops/conductor/ADDENDUM.md` §4 (severity
first, threads don't outrank findings), scanned `OPEN-FINDINGS.md` for the highest-severity actionable
REVIEWER-lane row:

- `24LINEAGE-P5` (HIGH) — items (2)/(4)/(5) already DONE per the builder's own `REPORT-24SCAN-P2-builder.md`
  cross-check; item (1) structurally blocked (D-4 parked Phase 2, no live roster code to edit). Not
  actionable this round.
- `L5.7-R2` (HIGH) — builder lane, awaiting operator LIVE redeploy+read. Not reviewer's.
- `H-L57-2` (MED, ledger says OPEN) — already accepted at `REVIEW-r188`/`0ebfd646f`; stale ledger text, not
  live work (same shape as `24CONF-P12`/`P13`/`P15`/`P16`).
- `24SCAN-P2` (MED) — **explicitly filed `OPEN · REVIEWER lane, gate-first`** by the builder this pass
  (`0789e187d`): `G-CELL-c2` RED at HEAD, three exported `*knowledge.Store` methods
  (`AllPrimaryTexts`/`DistinctDocIDs`/`RetrieveDense`) neither driven nor declared not-a-read. This is the
  only actionable, correctly-routed reviewer-lane row this round — HIGHs are blocked/done/not-reviewer's,
  so working it is the queue, not drift.

## What I did

Added the three methods to `cDrivenReads` and wrote real drive functions for each in
`gates/scan-destination/g_cellc_effect_test.go` (`TestGCELLc`'s drive table), calling the actual exported
methods against the poisoned store — not a read, a drive, per the CONTRACT's own §8.2 law. Noted inline why
`RetrieveDense`'s drive can never observe `corpus_embedding`'s own columns in this harness (that table is
Ingestion-owned, `cBootStore` only runs `knowledge.Open`'s Go migration, and `cDiscoverSchema` never finds
it) — a pre-existing harness gap, not one this addition opens.

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/scan-destination/... -run 'TestGCELLc$|TestGCELLc2'
--- PASS: TestGCELLc_NoStoredCellReachesTheErrorTextOfAnyExportedRead
--- PASS: TestGCELLc2_EveryExportedStoreMethodIsDrivenOrDeclaredNotARead
```

`G-CELL-c` itself found no disclosure through any of the three new drives — their `corpus_chunk`/
`corpus_parent` scan destinations are the same `string`/`intCell` shapes `Retrieve` already exercises.

## Mutant verification

`gates/scan-destination/mutants/gcell-c2-a-new-exported-read-nobody-drives.sh` already exists and tests
exactly this mechanism (adds `LatestSeq`, a fresh undriven read, and asserts `TestGCELLc2` goes RED). No new
mutant needed — this fix is the designed response to that mutant's class, not a new unit.

Ran `sh scripts/mutants.sh --apply-all gates/scan-destination`, foreground, against the COMMITTED tree (the
gate edit had to be committed first — an uncommitted file under `gates/<unit>/` reads as SELF-MUTATION to
the runner, same shape as `24EXAM-P1`/`P5`'s residue-guard note):

```
gcell-a-a-column-that-reads-as-a-flag.sh: INCONCLUSIVE — already RED at HEAD, unmutated (pre-existing, see 24SCAN-P3)
gcell-b-the-third-reader-goes-back-to-int64.sh: INCONCLUSIVE — already RED at HEAD, unmutated (pre-existing, see 24SCAN-P3)
gcell-c-a-scanner-that-delegates-to-database-sql.sh: RED as required
gcell-c2-a-new-exported-read-nobody-drives.sh: RED as required
```

`G-CELL-a`/`G-CELL-b`'s INCONCLUSIVE verdicts are NOT caused by this fix — confirmed via `git log -1` that
neither `g_cell_test.go` (last touched `56fb5549`) nor `g_cellb_stored_cell_census_test.go` (last touched
`4bdd21a19`) has moved in this session, and neither file reads `cDrivenReads`/`cNotAReadPath` at all. They
were already red before I opened this unit. `G-CELL-c` and `G-CELL-c2` — the two gates this fix actually
touches — both certified correctly (RED under mutation, GREEN on the unmutated committed tree).

## What I found beyond the filed row, and did not fix

Running the full package (not just the two gates named in `24SCAN-P2`) surfaced that `G-CELL-a` and
`G-CELL-b` — frozen, untouched by this fix — are **also** red at HEAD, over `dense.go`'s `dim`/`blob` scan
destinations, and `G-CELL-b`'s live drive **measures an actual disclosure**: the poisoned-cell canary comes
back verbatim in `dim`'s `sql: Scan error … invalid syntax` text. `24SCAN-P2`'s own filed text asserted "on
inspection none is off the safe side" for these two columns — that was wrong; the mechanical census (which
existed before this pass and needed no new work to run) says otherwise, and now has a live measurement to
back it. Filed as `24SCAN-P3` (HIGH, same reasoning `24SCAN-P1` used to grade itself HIGH) with the exact
fix shape named — `dense.go:85`'s own query already routes the neighbouring locator columns through the
safe `intCell` scanner; `dim` at line 86 is the one destination in the same `Scan()` call that isn't. Not
mine to fix: product code, builder lane, unrelated to the `cDrivenReads` mechanism this round's filed row
was about.

## The builder was right about

Diagnosing `24SCAN-P2` to the exact three method names and the exact mechanism (`cDrivenReads`/
`cNotAReadPath`, `gates/`-owned) rather than guessing at a fix, and correctly declining to touch `gates/`.
The independent background cross-check of the other ~200 `OPEN-FINDINGS.md` rows (confirming `24LINEAGE-P5`
items done/blocked, `H-L57-2` stale, `24GROUND-P36` closed) saved this round from re-treading settled ground.

## The builder was wrong about

"On inspection none is off the safe side" for `RetrieveDense`'s `dim`/`blob` destinations — a manual read
missed what the unit's own frozen static census (`G-CELL-a`) already asserts about `int`/`[]byte`. Recorded,
not just corrected, per `03-METHOD.md` — the record is worth more than getting it right the first time.

## HOLES

- `24SCAN-P3` (HIGH, this round) — builder work: route `dense.go`'s `dim` through `intCell`; determine
  `blob`'s correct safe-side treatment; then a REPORT for re-verification against `G-CELL-a`/`G-CELL-b`
  unmodified.
- `24SCAN-P1` (HIGH, pre-existing, unchanged) — the broader `services/knowledge` SQL-layer enumeration this
  unit's other rows keep instantiating one site at a time. Still not started as a full pass.

## Integrity sweep

```
sh scripts/citations.sh --check       → violations=0 (cited=362 resolving=357)
sh scripts/lineage.sh --check         → (unchanged this round, no model-touching code)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
```

Delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.
