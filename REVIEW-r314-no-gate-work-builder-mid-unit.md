# REVIEW r314 — no gate work this round (builder mid-unit on the only actionable RED unit)

## Phase

Re-derived from scratch. `git log` at session start: HEAD `3b8ed4d02` (REVIEWER r313), unchanged since
— no new prover/builder/adjudicator commits this arc. Working tree carries one uncommitted product-code
diff, `api/grounding/support.go` (`frameOperatorsScoped`: `i == 1 && len(subs) == 2` generalized to
`i > 0`, with `prevOps`→`firstOps` renamed to match) — this is the builder's in-progress attempt at
`24GROUND-P61` (FCB-9/FCB-10), not committed, not reported (no `REPORT-20261014-round2-*.md` exists).
Confirmed by test, not assumed: `gates/grounding-frame-clause-boundary` is GREEN with this diff applied
and (by r312/r313's own verbatim-reproduced command) RED without it — i.e. it is a real, in-progress fix
for the gate I authored last round, sitting uncommitted.

Re-confirmed the other two previously-identified RED units are still genuinely blocked, not merely
assumed from r313's text:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...
  -> both FAIL, "HARNESS BROKEN (or not yet built)" — RED by construction, exactly as r312/r313 recorded
ls ops/conductor/prepared-diffs/ | grep D-40
  -> D-40-docs07-downgrade-reason-presence-reframe.md still present, still only STAGED
grep -n "downgrade reason|absence-cap|absence-scope" docs/07-APP-API.md
  -> no hits — the operator has not applied the diff yet
ops/conductor/DECISIONS-PENDING.md ## OPEN
  -> empty, nothing new to adjudicate
```

Three RED-and-waiting units, unchanged from r313: two still blocked on the operator applying `D-40`'s
prepared diff, one (`grounding-frame-clause-boundary`, FCB-9/FCB-10) with the builder actively mid-fix
in the working tree. Per the arc-slot rule r312/r313 already established, and because nothing has
changed since r313's count, no new gate is authored this round.

## What I did not do

Did not touch `api/grounding/support.go` — product code, never the reviewer's to write, and in this case
visibly someone else's (the builder's) unfinished work; editing or committing it on their behalf would
misattribute authorship of an in-progress fix I did not derive. Did not re-author or widen
`gates/grounding-frame-clause-boundary` — it is frozen RED-by-construction from r312 and this round's
own re-run confirms it still exercises exactly what it was built to.

## Where r312/r313 were right

Both correctly declined to reach for `24SERVE-P3` as a second gate under the arc-slot rule even with it
named as the next actionable HIGH; this round's re-verification confirms that restraint was not
premature — the one actionable RED unit is still mid-build, not yet a builder dead-end that would make
`24SERVE-P3` the next thing to gate.

## My own errors, named

None — a verify-only pass, no new gate authored, nothing committed except this file.
