# REPORT — `24CONF-P17` builder-lane fix (delegated, 2026-09-21)

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `6317b3839` — `AUDIT-CONFORM-2026-09-21C`. `REVIEW-r187` (this arc, reviewer lane) found the working
tree already carried an uncommitted, unreported fix to
`api/grounding/zz_p17_punctuation_cost_probe_test.go` — dirty since ~arc 3, carried through four digest
rounds — and, per the `REVIEW-r185`/`24GROUND-P39` precedent (a working candidate is left for the builder
to verify/commit/report, not committed by the reviewer), ran it (`PASS`, `NEWLY ADMITTED, UNEXPLAINED: 0`)
and left it untouched. This report is that verification, commit, and report.

## What the diff does

`24CONF-P17` (MED, `OPEN-FINDINGS.md`): `admittedBySBLCarveOut` classified by co-occurrence — does `span`
contain a `valueFlagWords` word ANYWHERE, does `sentence` contain a scope-adjunct-head-plus-baseline-marker
pattern ANYWHERE — never checking that the SPECIFIC flagged phrase is actually absent from `span`, the one
question the real `dropsScopeAdjunct`/`dropsFrontedAdjunct` always ask. A span identical to `sentence`
(drops nothing) still returned `true`.

**Fix, already in the tree, verified not authored by me:**

- `admittedBySBLCarveOut` now calls a new `phraseDroppedFromSpan`, which mirrors `dropsScopeAdjunct`'s own
  end-extension and drop check (`support.go:2718-2771`) per occurrence, for both the trailing/medial
  (SBL-1/SBL-2) and fronted (SBLF-1/SBLF-2) arms — "explained by SBL" now requires the flagged phrase to be
  genuinely missing from `span`, not merely co-occurring with it.
- A second, separate carve-out, `admittedByBlockRelocationCarveOut`, was added and wired into `measure()`
  alongside the SBL one. This addresses the gap `REVIEW-r186`/`24GROUND-P39` named (three unexplained spans
  in the SUP-5 acceptance round, all explained by `admitsBlockRelocation` once checked directly) — it calls
  `admitsBlockRelocation` per sentence directly (no proxy to re-derive; the function already answers the
  whole question), mirroring `ChunkBacksClaim`'s OR-over-sentences.
- Header/proof comments and the `t.Fatalf` message updated to name both carve-outs.

## What I verified — RUN, not assumed

```
CGO_ENABLED=1 go build ./...                                          # ok, no output
go test ./api/grounding/... -run TestP17Cost -v                       # PASS
  NEWLY ADMITTED, UNEXPLAINED (must be ZERO ...): 0
sh scripts/citations.sh --check                                       # violations=0 (cited=360 resolving=355)
sh scripts/lineage.sh --check                                         # violations=0 (files=386)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
just tripwire                                                         # deterministic subset GREEN
```

Matches `REVIEW-r187`'s own re-measurement exactly (`UNEXPLAINED: 0`), independently reproduced in a fresh
run rather than trusted from the report.

## Disposition

Committed: `api/grounding/zz_p17_punctuation_cost_probe_test.go` only. Not touched: `OPEN-FINDINGS.md`,
`ops/conductor/DECISIONS-PENDING.md`, `ops/conductor/DIGEST-20260921.md`, `REVIEW-r187-*.md` — those are
this arc's reviewer-lane work in progress, not mine to commit or edit.

**Ledger note, not acted on by me:** `24CONF-P17`'s `OPEN-FINDINGS.md` row still reads `REVIEWER lane`
from its original prover-pass-187 filing. `REVIEW-r185` already re-routed it to direct builder work, and
this commit is that work, landed. The row itself is `OPEN-FINDINGS.md` Status-column territory —
reviewer/adjudicator-owned per `docs/00` §6's delegation (see `D-16`, filed this arc) — so I am naming the
mismatch here for the next reviewer pass to close, not editing the row myself.

No `gates/` file touched (this is a non-gate probe test, per `REVIEW-r187`'s own read: "a non-gate `_test.go`
probe file, unreachable from `gates/`"). No `docs/00`-`02` file touched. No new `TODO-*.md` — this was a
single, already-scoped, already-verified fix with no further sub-steps to track.

## HOLES

None new. `24GROUND-P36` (HIGH, fresh gate-authoring work per `D-13`) remains the next actionable
reviewer-lane item, unstarted, correctly out of scope for this builder pass.
