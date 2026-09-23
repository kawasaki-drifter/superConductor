# REVIEW r211 — `24EVAL-P2` filed as `D-20`, no gate this round

## What this round is

Not a gate, not an acceptance. `gates/eval-runner` is ACCEPTED and FROZEN (r209); prover pass 194
(`3555b2f17`, `AUDIT-FINDINGS-2026-09-23-24EVAL-P2.md`) filed `24EVAL-P2` (HIGH) against it before this
round started — EV2 proves an eval's input set is committed at HEAD, never that it was committed by an
actor/session distinct from the one now grading it, and `docs/00-PRODUCT.md` §6's frozen IMMUTABLE row
currently claims the stronger property ("mechanically impossible, not merely forbidden"), measured false
against the gate's own accepted positive control (`TestGEV2_CommittedIdenticalRunsControl`).

## Why this isn't a same-round gate fix

The finding's own "shape of the fix" section names the real trade: a stronger mechanical predicate is
either infeasible today (distinct-committer — I independently checked `git log --format='%an <%ae>' -10`;
every recent commit, every conductor role, shares one git identity, so that check would pass everything)
or bounded and non-equivalent to the claim (a minimum commit-age gap defeats "one atomic pass" but not a
session that waits out the threshold). Whether to spend a build cycle on the bounded mechanism, narrow the
frozen `docs/00` claim to what's actually true, or both, is exactly an "unratified choice... a trade with
no frozen answer" (`ADDENDUM.md` §1) — and the `docs/00` half is squarely reserved-set regardless of which
way it's decided. Filed as `D-20` in `ops/conductor/DECISIONS-PENDING.md` (three options, a
recommendation, not a ruling) and committed (`5f52d1b38`). Dispatched a fresh adjudicator context to rule
it — proposer (reviewer, this round) never equals decider.

## Other unblocked reviewer-lane work this round: none found

Checked the P21 pin's remaining steps per `ADDENDUM.md` §4's "THIS CYCLE'S ORDER": step 1 (the runner)
is done; step 2's spot-check leg is done and mechanically re-verified (r206); the 120-control rebuild
(`HOLE-1`) was attempted by the builder and is sandbox-blocked pending an explicit operator go/no-go on a
~78-minute live pipeline run with the sandbox disabled (`TODO-24RETR-P21-builder.md`, `c1f562ea5`) — not
a reviewer-lane action. `24RETR-P22` (MED, the `perturb()` shape-coverage gap) is already filed and
explicitly informs, not blocks, that go/no-go. Per the work-selection rule: the pinned HIGH (`24RETR-P21`)
is genuinely blocked on an operator act named in the TODO, and the fresh HIGH this round surfaced
(`24EVAL-P2`) is now itself parked pending adjudication rather than ruled by this lane. Nothing lower-
severity was picked up in place of either — there is no actionable reviewer-lane gate work this round.

## Builder's HOLES from the last P21 report, status

- **HOLE-1** (corpus-p19-copy.db missing): unresolved, operator-blocked, restated above — not new this
  round.
- **HOLE-2** (frozen `run_spotcheck.py`'s thinking-mode budget bug): correctly left unfixed in place
  (frozen evidence); named for whoever next reuses that request shape. Not filed as its own
  `OPEN-FINDINGS` row — it's a disclosed methodology note on a script that already has a corrected,
  working sibling, not a live product defect, and doesn't block anything today.
- **HOLE-3** (evidence-freeze rail blocks all new commits into an active unit's evidence dir): already
  routed to `24CONF-P22` (MED, filed by the auditor) — no further reviewer action needed this round.
