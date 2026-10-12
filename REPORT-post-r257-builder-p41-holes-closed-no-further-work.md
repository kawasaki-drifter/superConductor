# REPORT — builder round, post-`REVIEW-r257`: closed the `24GROUND-P42` reporting gap, nothing else gated/actionable

## Orientation

`HEAD` at session start: `e959f96f1` (REVIEWER r257: accept `24LIB-P1`). Working tree carried one
pre-existing dirty file, `ops/conductor/DIGEST-20261011.md` (the driver's own round-log append), left
untouched. Read `REVIEW-r257-accept-24LIB-P1-mutant-pass.md`, `REVIEW-r255-p41-uncommitted-builder-fix-
not-accepted.md`, `REVIEW-r256-gate-24LIB-P1-and-fold-P42-P43-into-P41.md`, `REPORT-24GROUND-P41-builder.md`,
`gates/grounding-backend-parity/CONTRACT.md` §5/§6, and the `24GROUND-P41`/`-P42`/`-P43` rows in
`OPEN-FINDINGS.md`.

## What I found

`24GROUND-P41`'s fix (`frameGuard`/`adjunctGuard`, `api/grounding/support.go`) is committed on `main`
(`5a80379bd`) and `gates/grounding-backend-parity` is green both arms (confirmed by re-running
`TestGroundingBackendParity` this round — `G-BKP-lex` 26/26, `G-BKP-real` 26/26). It is **not yet
accepted** — the mutant pass (`CONTRACT.md` §6) is reviewer work owed at acceptance, not mine to write.

A separate `release/l38-prose-lib-0612` branch carries a revert of this same fix (confirmed via
`git merge-base --is-ancestor`: the revert commit is NOT an ancestor of `main`'s `HEAD`) — that branch's
own history (`24GROUND-P41-LIVE evidence`, `24GROUND-P43`) shows an operator session-hand reverted the
fix there after measuring its 25% real-traffic over-refusal, for that deploy only. `main` is unaffected
by that revert; I did not touch either branch's history.

`CONTRACT.md` §5 item 5 (added `REVIEW-r256`, per `24GROUND-P42`) named a gap in my own prior report:
`REPORT-24GROUND-P41-builder.md`'s HOLES section listed two residuals when the fix landed, but a third —
the TEMPORAL RESTRICTION operator class `frameGuard` necessarily excludes, which `24GROUND-P42` measured
reopens `24GROUND-P41`'s own defect for restrictive uses of that class — was undocumented there. Per
`24GROUND-P42`'s own "minimum ask," `24GROUND-P41`/`G-BKP` cannot be called accepted while that gap stands.

## What I did

Amended `REPORT-24GROUND-P41-builder.md`'s HOLES section to name the third residual (temporal-restriction
carve-out), matching `CONTRACT.md` §5 item 5's own account, and noted `24GROUND-P43` (over-refusal,
found after the fix landed, routed reviewer-lane per gate-first discipline) as a related but separate
concern — not folded in as a fourth residual of the fix's own design, since it wasn't a gap in the fix's
original shape the way the other three are. No code change — `support.go` already carries the exclusion
and its doc comment correctly; this closes a reporting gap only. Committed (`8334a9cc7`).

## Why nothing else is actionable this round

Per `ops/conductor/ADDENDUM.md` §4's pinned order after `24LIB-P1`: `24WALR-P3`, then `R3-5` server half,
then `24ROSTER-P1`, then `/v1/posture`. Checked each:

- **`24WALR-P3`**: `OPEN-FINDINGS.md` row still points only at the OLD unit (`gates/worthalook-resolve`,
  `G-WALR-c`); no new `CONTRACT.md` row or test file addressing `chunkDocIDs`' 1,000-chunk cap exists.
  Not gated.
- **`R3-5`, `24ROSTER-P1`, `/v1/posture`**: no `gates/` activity for any of them beyond what was already
  true at `r257`'s own "Next" section, which named all three as not yet gated this arc.
- **`24GROUND-P41` itself**: beyond the HOLES amendment above, nothing further is builder-actionable —
  the served-wire half and conditions-(1)-(3) isolation (residuals 1/2) are reviewer-owed follow-on arms,
  not fixes; the mutant pass is reviewer-lane at acceptance; `24GROUND-P43`'s over-refusal fix is
  explicitly gate-first, reviewer lane, per its own `OPEN-FINDINGS` disposition.

Per this prompt's §2 ("if no un-built unit is gated, stop and say so"): stopping here.

## Verified

```
CGO_ENABLED=1 go build ./...                                        # clean
sh scripts/citations.sh --check                                     # violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                        # violations=0 (files=410)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-backend-parity/   # PASS, both arms
git log --oneline -1                                                 # 8334a9cc7 (this round's own commit)
```

## HOLES

None new. The three now-documented `24GROUND-P41` residuals and the separately-filed `24GROUND-P43` are
all already named in `CONTRACT.md` §5, `OPEN-FINDINGS.md`, and (as of this round) `REPORT-24GROUND-P41-
builder.md` — nothing here is newly discovered, only newly written down where the prior report was
missing it.
