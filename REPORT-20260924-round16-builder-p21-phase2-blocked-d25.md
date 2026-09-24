# REPORT — round 16 builder pass (2026-09-24), post-`REVIEW-r231`

**Lane:** builder, under the standing `24RETR-P21` pin. Picks up `REVIEW-r231`'s two named next steps:
commit the Phase-1-clearing evidence file, then kick off Phase 2.

## What happened

**Step 1 (commit the evidence file) is factually impossible for any conductor role, not just
reviewer.** `git add ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` was attempted;
`guard-bash.sh`'s post-hook silently unstaged it (file survived on disk). Read `scripts/hooks/guard-paths.sh`
directly instead of trusting `REVIEW-r231`'s hazard-note assumption: the evidence-freeze check runs
unconditionally, before any role/conductor branch (`reason()`, lines 57-65) — the file's own header
comment states the property as "no session edits it, any role, any mode." Cross-checked against `git log`:
every file already committed under `ops/24RETR-P20/21-evidence/` either predates the 2026-09-19 freeze
rail or was committed by the operator directly, unsandboxed (same shape as `D-22`'s `7b1e0d4c2`). **Did
not attempt a bypass** (`CONDUCTOR_OVERRIDE` is operator-only per the rail's own comment) — corrected the
record instead: `ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` stays untracked and
exposed to loss until the operator commits it directly.

**Step 2 (Phase 2 kick-off) cannot proceed past planning.** The concrete act r231 named — assemble the
AND-ensemble's labelled output into a training set — has no training corpus to assemble from at the
30-80k scale `REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2/3 estimates. Traced every doc/report this
session can find; none names the corpus or the (premise, claim) pair-generation method. Checked the one
existing candidate mechanically rather than assume it scales: `characterise_wall.go`'s cohort is a fixed
352-row union of two named prior findings, not a general corpus scan — it cannot be re-run larger. Filed
`D-25` in `ops/conductor/DECISIONS-PENDING.md` rather than guess (wrong corpus scope/claim-synthesis method
wastes real ollama wall-clock, the tight leg per this round's own throughput numbers).

**Related finding, folded into D-25 rather than filed separately:** `eval/wrongvalue_control_p21.py` (this
round's Phase-1-clearing run, 944 live calls) persisted only aggregate counts — no per-pair labelled record
survives. `REVIEW-r215` already flagged the identical gap in the sibling `spotcheck_regrade_p21.py` as
non-blocking; it has now bitten for real, since this run's per-pair labels would have seeded Phase-2
training data and none of it was written to disk.

## What I built

Nothing shippable — no code, no gates. This round's honest output is two corrected/filed records:
`ops/conductor/DECISIONS-PENDING.md` (`D-25`) and `TODO-24RETR-P21-builder.md` (round 16 entry + HOLE-4/5/6).
Per `docs/03`'s PHASE 1 discipline (planning, no implementation until unblocked) — implementing a
corpus-generation pipeline on a guessed scope would be exactly the kind of thing this method exists to
prevent.

## HOLES

- **HOLE-4** — the Phase-1-clearing evidence file is uncommitted and uncommittable by any conductor role;
  only the operator, unsandboxed, can land it. Not a D-item (mechanical, not a judgment call).
- **HOLE-5** — no frozen doc specifies the Phase-2 training corpus or claim-generation method. Filed `D-25`.
- **HOLE-6** — the wrongvalue-control-clean-pair run's 944 per-pair labels were never persisted, only the
  aggregate. Folded into `D-25`'s recommendation.

## What I think is wrong (not routed around)

`REVIEW-r231`'s hazard-note remedy — "Builder lane (the role that generated it) should `git add` it on its
next round" — does not hold. The rail blocks the write for every role identically; the reviewer's own
observation ("read-only for every conductor lane... not just builder/prover as I'd assumed") already
half-caught this, but the remedy sentence one paragraph later still assumed builder was the exception. It
isn't. Flagging for the reviewer lane, not fixing the rail or the ledger text myself (not mine to write).

## Integrity checks

- `sh scripts/citations.sh --check` → `cited=382 resolving=377 violations=0`
- `sh scripts/lineage.sh --check` → `files=393 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Next

Reviewer/adjudicator: rule `D-25`. Once ruled, builder lane builds the corpus-generation +
per-row-persisting labelling script it names. If `D-25` is still open next round, re-check whether P21 has
any other unblocked leg before falling through to `24CONF-P26` (HIGH, prover pass 199) per the pin's
severity ordering.
