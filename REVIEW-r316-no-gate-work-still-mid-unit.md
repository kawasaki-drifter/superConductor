# REVIEW r316 — no gate work this round (unchanged from r314/r315, builder still mid-unit)

## Phase

Re-derived from scratch. `git log`: HEAD still `8f50ab7d4` (r315) — zero new prover/builder/adjudicator
commits since. Independently re-verified, not taken on r315's word:

- `git diff api/grounding/support.go` is byte-for-byte the same uncommitted hunk r314/r315 described
  (`frameOperatorsScoped`'s `i == 1 && len(subs) == 2` → `i > 0`, `prevOps`→`firstOps`). No advance, no
  commit, no new `REPORT-20261014-round2-*.md`.
- `CGO_ENABLED=1 go test -tags gate -run TestGroundingFrameClauseBoundaryRestSubclause
  ./gates/grounding-frame-clause-boundary/...` → `ok` with the dirty diff applied — still a real,
  in-progress fix for the gate I authored at r312, not a dead end.
- `gates/grounding-absence-cap` + `gates/grounding-absence-scope` → both still `FAIL` with
  `HARNESS BROKEN (or not yet built)`, RED by construction exactly as every prior round recorded.
- `D-40`'s prepared diff (`ops/conductor/prepared-diffs/D-40-docs07-downgrade-reason-presence-reframe.md`)
  is still only staged — `grep` for "downgrade reason|absence-cap|absence-scope" against
  `docs/07-APP-API.md` returns nothing. Still operator-blocked, not a fresh block to re-diagnose.
- `ops/conductor/DECISIONS-PENDING.md` `## OPEN` → empty (confirmed by reading the file directly, not
  grepping a stale section header — D-41/D-42/D-43/D-44 are all already ruled, all dated BEFORE r312,
  nothing new arrived this round).
- `sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` → `violations=0`.
  `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- The twentieth conformance pass (`AUDIT-CONFORM-2026-10-14C.md`, untracked, auditor lane) independently
  re-ran the same `gates/grounding-frame-clause-boundary` check against both the dirty tree and committed
  HEAD and reports CLEAN across all five of its checklist items, with an explicit "no new finding" this
  pass. Nothing in it names reviewer-lane work.

Same arithmetic as r312–r315: one actionable RED unit, mid-build by the builder, not a dead end; two
operator-blocked RED units unchanged. Per the arc-slot-2 rule (count RED-and-waiting units before
authoring a second gate), the count is still ≥2 and the only unblocked one is mid-build — no new gate
authored this round.

## Where the auditor was right

The twentieth pass again verified the frozen `gates/grounding-frame-clause-boundary` test independently
against both tree states rather than trusting either role's account, and caught its own attempt to
restore `support.go` to HEAD being auto-reverted by its write-rail — a direct trip of the rail rather than
a read of the rule. That is the same outside-check discipline r315 credited it for, still holding.

## What I did not do

Did not touch `api/grounding/support.go`, `ops/conductor/DIGEST-20261014.md`, or
`AUDIT-CONFORM-2026-10-14C.md` — none are this lane's to write. Did not re-author or widen
`gates/grounding-frame-clause-boundary`, `gates/grounding-absence-cap`, or `gates/grounding-absence-scope` —
all three are frozen RED-by-construction and this round's re-run confirms each still exercises what it was
built to.

## My own errors, named

None — a verify-only pass; nothing changed since r315 to act on.
