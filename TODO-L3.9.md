# TODO-L3.9 — builder plan, round 48 (D-C4 bind 4 — `openWorkspace` flipped to the total form)

Stale since round 17; refreshed at r47/b47ish, refreshed again this round. Full current history lives
in `REVIEW-CODE-r*.md`/`REPORT-CODE-b*.md` in round order — this file is a pointer, not a duplicate
ledger.

`REVIEW-CODE-r49.md` (`72f4238c4`) landed `D-C4`'s binds (1)-(3): the exhaustive census of every
bare-`{path}`-while-open `/v1/code/workspace` call in `gates/code/g_code_test.go` (33/58 subtests
touch this, not six — `D-C3`'s own site count was an order of magnitude short, per `b47`'s
measurement), amended each to name `supersedes`, fixed `GCODEai_e`'s own `folderB`-never-gets-`a.py`
fixture bug, and re-verified 57/58 green against the still-tolerant handler (the one intentional red
being `GCODEai_workspace_switch_refuses_missing_supersedes_while_open`, unfixed on purpose). This round
(b48, `4c5ce6726`) did bind 4: flipped `openWorkspace`'s identity check to the total form — an
absent/empty `supersedes` while a session is open now refuses `errCodeSessionMismatch` exactly like a
wrong name, same as `46901372d` (reverted at `2144cc070` when it measured 33/58 red) but now safe
because every one of those sites is amended first. Re-ran `TestCode$` against the real committed
handler (the livegate harness clones `HEAD`, so this had to be committed before it could be measured):
**58/58 green**, including the previously-intentional-red subtest. Zeroize set unaffected (ok, 25.86s).
Full tripwire GREEN (deterministic subset; LIVE/unbuilt lines unchanged from every prior round on this
tree).

## Not mine to do this round

- **`24CODE-P3` — CLOSED (r39, `OPEN-FINDINGS.md`'s own row text).** All seven items closed: items
  3/4/5/6 by `24CODE-P10`/`24CODE-P15` ruling 2, item 2 gated+mutant-accepted r26/r31, item 1 closed
  r33 (`24CODE-P24`'s fix), item 7 closed r39 citing `SWEEP-CODE-20261013-1401.md` (51/51 RED). This
  line had gone stale since r26ish and was carried forward through at least b35/b40ish — `REVIEW-
  CODE-r47.md` caught it. Do not re-list it as open again without re-reading the row itself.
- **`24CODE-P32`/`P33` (`G-CODEah`)** — fix built (b44, `c8b619d9b`), three named mutants
  individually verified RED (r45/r46). Owed: the full `gates/code --verify-applies` sweep over a
  commit containing `75d53b713` — operator's hand per `ops/conductor/ADDENDUM.md` §0. The newest
  sweep on file (`SWEEP-CODE-20261013-1401.md`) covers commit `70fff5ffe9` (b37), predating this fix.
- **`D-C4`'s own fixture census (r49) + bind-4 flip (b48, `4c5ce6726`)** — same owed sweep, same
  reason: the newest sweep on file predates both. 58/58 `TestCode` subtests measured green against
  the real committed handler this round (not the sweep's own `--verify-applies`, which this tree's
  reviewer no longer runs per the addendum) — citing that as the sweep would overstate what was
  actually run.
- **`24CODE-P9`** — unguarded-mirror-read in `ChangeSet.Files`/`Apply` (prover-filed,
  `AUDIT-FINDINGS-2026-10-12-CODE-L39-apply-mirror-blast-radius.md`). `gates/L3.9/CONTRACT.md`
  §Holes item 6 rules it not newly gateable this cycle without an operator-ratified scope extension
  or a fix that routes the reads through `Mirror`'s lock. Parked, unchanged.

## HOLES

- Carried unchanged from `REPORT-CODE-b16.md`/prior rounds, never touched since: `applianceAppRoot`'s
  run-dir collision check is a string comparison, not an identity check; `code_gate.go`'s
  `applianceStoreRoot()` failure path is non-fatal, not proven safe on a `$HOME`-less box; the
  `.app`-ancestor leg of the app-root rule has no lever inside a `just run` boot.
- **New this round (`REPORT-CODE-b35.md`):** a genuinely concurrent SECOND ending call (two closes
  racing) is not specially handled beyond `actMu`'s ordinary serialization, which now briefly releases
  `actMu` mid-wait where it never used to — not exercised by any subtest.

## Verification commands

```
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...
gofmt -l cmd/scd/code.go cmd/scd/code_gate.go cmd/scd/main.go
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
