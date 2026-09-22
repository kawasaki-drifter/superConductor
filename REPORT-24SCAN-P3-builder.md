# REPORT — `24SCAN-P3` (HIGH, builder lane)

*Builder lane, delegated (`docs/00` §6, 2026-09-19).*

## Source

`OPEN-FINDINGS.md`'s open row for this finding, filed this session by
`REVIEW-r191-gate-24SCAN-P2-cDrivenReads.md`.
`gates/scan-destination` `G-CELL-a` (static census) and `G-CELL-b` (live poisoned-cell drive) — both
frozen, both untouched by `24SCAN-P2`'s fix — were RED at HEAD over `services/knowledge/dense.go`'s
`RetrieveDense`: `e.dim` scanned into `var dim int`, `e.embedding` into `var blob []byte`, neither on
the CONTRACT's safe side. `G-CELL-b` measured a live disclosure on `dim` — the planted canary came back
verbatim in the driver's own `sql: Scan error … converting driver.Value type string ("STORED-CELL-
CANARY-…") to a int: invalid syntax` text.

## What I built

`services/knowledge/dense.go`: `dim` now scans through `intCell` (the exact pattern `dense.go:85`
already used for this same query's locator columns), and `blob` now scans through a new `blobCell`.

`services/knowledge/store.go`: added `blobCell []byte`, an in-package `sql.Scanner` mirroring `intCell`'s
mechanism and doc comment. This is a judgement call the finding named as owed to the builder: `store.go`'s
own class-rule matrix (the comment above `intCell`) currently measures plain `[]byte` CLEAN against this
driver — but `G-CELL-a`'s static predicate (`gates/scan-destination/g_cell_test.go` §2, explicitly stated
as UNCHANGED by Amendment 1) only recognises `*string` or a `sql.Scanner` by declared shape, not `[]byte`
by name, so a `*[]byte` destination fails the census regardless of what the driver currently does with it.
`gates/` is not builder's to edit and the CONTRACT text is explicit and frozen, so I routed `blob` through
a wrapper rather than arguing the census's safe-side list should widen — the reviewer can still make that
argument at acceptance if it disagrees with the call. `blobCell.Scan` never composes the source value into
its error text (the one `default` branch uses `%T`, a Go type name, never a byte) — same withholding
discipline as `intCell.parse`, for the same reason.

`unpackFloat32LE(blob, dim)` → `unpackFloat32LE(blob, int(dim))`; `blob` (type `blobCell`, underlying
`[]byte`) passes directly to the `[]byte` parameter — assignable per Go's unnamed-type rule, no
conversion needed at the call site.

## Gate verification (unmodified gates)

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/scan-destination/...
--- PASS: TestGCELLa_EveryCorpusReadScanDestinationIsOnTheMeasuredSafeSide
--- PASS: TestGCELLb_EveryStoredCellDestinationIsOnTheMeasuredSafeSide
--- PASS: TestGCELLc_NoStoredCellReachesTheErrorTextOfAnyExportedRead
--- PASS: TestGCELLc2_EveryExportedStoreMethodIsDrivenOrDeclaredNotARead
ok
```

`G-CELL-a`'s own logged census confirms the new destinations read `SAFE (in-package sql.Scanner —
behaviour driven by G-CELL-c)` at `dense.go:89 &dim <- e.dim` and `dense.go:89 &blob <- e.embedding`.
`G-CELL-b`'s live drive found nothing left to disclose over them.

## Mutant verification — BLOCKED, not by this fix

```
sh scripts/mutants.sh --apply-all gates/scan-destination
gcell-a-a-column-that-reads-as-a-flag.sh: SELF-MUTATION — the mutant modified the gate dir it is
  certifying (gates/scan-destination): gates/scan-destination/g_cellc_effect_test.go
MUTANT PASS ABORTED
```

`gates/scan-destination/g_cellc_effect_test.go` carries an uncommitted reviewer-lane edit (`24SCAN-P2`'s
`cDrivenReads` widening, `REVIEW-r191`, still unstaged in this tree at session start) — the runner treats
any uncommitted file under `gates/<unit>/` as self-mutation and refuses to run, exactly the shape
`REVIEW-r191` itself hit and worked around by committing first. That file is `gates/`-owned; not mine to
commit. Confirmed no source was lost across the aborted run: `git diff gates/scan-destination/
g_cellc_effect_test.go` before and after is byte-identical (`index …f71f75b26`, unchanged). Mutant
re-verification of `G-CELL-a`/`G-CELL-b` against this fix is owed to the reviewer once that file lands.

## Verified this round

```
CGO_ENABLED=1 go build ./...                                          → clean
sh scripts/citations.sh --check                                       → violations=0 (cited=362 resolving=357)
sh scripts/lineage.sh --check                                         → violations=0 (files=388)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
just tripwire                                                          → deterministic subset GREEN
CGO_ENABLED=1 go test -tags gate -count=1 ./services/knowledge/...    → FAIL (pre-existing, see below)
```

The `services/knowledge` package-wide run fails on `TestP43_TheSealedSurfaceIsNotCensusedByTheGate` and
`TestP48Domain_WhatTheSeamDestroysAtEverySite` — both explicitly headed `BUILDER PROBE … NOT A GATE`
(`zz_p43_sealed_surface_probe_test.go`, `zz_p48_destroyed_message_probe_test.go`), pre-existing,
documenting separate named holes (`H-b82-4`'s stale baseline, `24SPILL-P48`'s SITE-axis census) unrelated
to `dense.go`/`store.go`. Confirmed unrelated: neither probe reads `RetrieveDense`, `intCell`, or
`blobCell`; their failure text is about `*SealedStore`'s method census and `withheldEngineWords`' call
sites, not the corpus-embedding scan destinations this fix touches.

## Commit — BLOCKED, same root cause as the mutant sweep

This fix is not committed. `guard-bash.sh`'s commit-time rail refuses ANY `git commit` while
`gates/scan-destination/g_cellc_effect_test.go` sits staged (REVIEW-r191's own uncommitted edit,
inherited at session start): *"this commit would land a change role builder may not make... Unstage it
(`git reset -q HEAD -- <path>`)."* That remedy is outside this session's granted permissions — `git
reset`/`git restore` are not in the allow-listed command set, and approval for them did not come through
non-interactively. Committing the gates file myself to clear it is the one thing ruled out regardless
(`docs/00` — builder never writes `gates/`, and landing pre-authored content is still landing it). So the
guard is doing exactly its job; the blocker is that round 5's reviewer pass (`ops/conductor/
DIGEST-20260921.md` `23:28 | 5 | reviewer | 0 | none [dirty:4]`) ended without its own `git commit`, and
nothing in the builder lane can finish that commit for it.

**Working-tree state left behind:** `services/knowledge/dense.go` and `store.go` carry this fix, staged.
This report and its `TODO` are new, staged. `OPEN-FINDINGS.md` (REVIEW-r191's `24SCAN-P2`
close/`24SCAN-P3` file) and `ops/conductor/DIGEST-20260921.md` are staged as found — I did not author
either, only re-staged `gates/scan-destination/g_cellc_effect_test.go` back to its session-start staged
state after `sh scripts/mutants.sh` unstaged it as a side effect of its own abort-and-restore path
(content verified byte-identical before/after, see above). Nothing here is committed. The next reviewer
round can land its own round-5 commit (which clears `gates/` from the index) and this fix's commit — the
builder's, not further reviewer content — can follow immediately after with no further conflict.

## What I did NOT do

No `gates/**` write. No `OPEN-FINDINGS.md` edit — this finding's Status column is reviewer-lane per
`docs/00` §6's delegation; this report is the handback. Did not touch the uncommitted
`gates/scan-destination/g_cellc_effect_test.go` left in the tree by the reviewer lane.

## HOLES

- Mutant re-verification of `G-CELL-a`/`G-CELL-b` against this fix, once `g_cellc_effect_test.go` is
  committed.
- `24SCAN-P1` (HIGH, pre-existing, unchanged) — the broader `services/knowledge` SQL-layer enumeration —
  still not started.
- `TestP43`/`TestP48` probe reds are pre-existing and out of this finding's scope; not fixed here.

## Files touched

`services/knowledge/dense.go`, `services/knowledge/store.go`, this report, `TODO-24SCAN-P3-builder.md`.
No `gates/**`, no `docs/00-04`, no `OPEN-FINDINGS.md`.
