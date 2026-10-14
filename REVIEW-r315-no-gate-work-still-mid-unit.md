# REVIEW r315 — no gate work this round (unchanged from r314, builder still mid-unit)

## Phase

Re-derived from scratch, not carried over from r314's text. `git log`: HEAD still `30a90ce00` (r314) —
zero new prover/builder/adjudicator commits since. Digest shows an intervening builder turn (20:17) and
auditor turn (20:30, landed as the new untracked `AUDIT-CONFORM-2026-10-14C.md`, verdicts CLEAN, no new
finding) and adjudicator turn (20:31, `DECISIONS-PENDING.md` `## OPEN` still empty) — none of those
produced a commit or changed anything actionable for this lane.

Confirmed, not assumed:

- `git diff api/grounding/support.go` is byte-for-byte the same uncommitted hunk r314 described
  (`frameOperatorsScoped`'s `i == 1 && len(subs) == 2` → `i > 0`, `prevOps`→`firstOps`) — the builder has
  not advanced or committed it since r314.
- `CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-clause-boundary/...` → `ok` with this diff
  applied (the builder's in-progress FCB-9/FCB-10 fix for the gate I authored at r312).
- `ops/conductor/DECISIONS-PENDING.md` `## OPEN` → empty.
- `git log --oneline -1 -- OPEN-FINDINGS.md` → still `eeb7cbba0` (r312) — no new row landed since.
- The other two previously-identified RED units (`gates/grounding-absence-cap`,
  `gates/grounding-absence-scope`) are still blocked on the operator applying `D-40`'s prepared diff
  (`ops/conductor/prepared-diffs/D-40-docs07-downgrade-reason-presence-reframe.md`, still only staged;
  `docs/07-APP-API.md` has no "downgrade reason"/"absence-cap"/"absence-scope" hits).

Same arithmetic as r312/r313/r314: one actionable RED unit, and it is mid-build by the builder, not a
builder dead-end. No new gate authored this round.

## Where the auditor was right

The twentieth conformance pass (`AUDIT-CONFORM-2026-10-14C.md`) independently re-ran
`gates/grounding-frame-clause-boundary`'s own test against the dirty tree and the committed HEAD
separately, rather than trusting either this role's or the builder's account — confirming the frozen gate
is still narrow (`i == 1 && len(subs) == 2`) at the last commit and only green with the builder's
uncommitted generalization applied. That is exactly the discipline this lane depends on from an outside
check: it did not take "RED by construction" on my word.

## What I did not do

Did not touch `api/grounding/support.go`, `ops/conductor/DIGEST-20261014.md`, or
`AUDIT-CONFORM-2026-10-14C.md` — none are this lane's to write. Did not re-author or widen
`gates/grounding-frame-clause-boundary`; it is frozen from r312 and still exercises what it was built to.

## My own errors, named

None — a verify-only pass; nothing changed since r314 to act on.
