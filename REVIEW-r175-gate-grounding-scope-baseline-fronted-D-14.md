# REVIEW-r175 — gate `gates/grounding-scope-baseline-fronted` (`G-SBLF`), per D-14

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `375b09ebd` — `D-14` ruled (adjudicator): extend `SBL-1`'s baseline/exceptional-condition
discriminator (`gates/grounding-scope-baseline`, D-13, accepted `2d5937724`) from `dropsScopeAdjunct`
(condition (6)) to `dropsFrontedAdjunct` (condition (5)) — a second, independent gatekeeper that runs
FIRST in `api/grounding/support.go`'s decision chain and refuses any fronted, comma-bounded adjunct
unconditionally, with no baseline/exceptional discriminator of its own. D-14's grounds: `SBL-1`'s shipped
fix already generalized correctly to the trailing site and the fronted-**no-comma** site (both routed
through `dropsScopeAdjunct`), which is *why* `gates/grounding-frame-position`'s `b1T_trailing_shipped` and
`gates/grounding-frame-punctuation`'s `b1N`/`c5` are now live-ADMITTED against their own frozen `backs:
false` pins — but the fronted-**with-comma** site runs through `dropsFrontedAdjunct` alone, untouched by
`SBL-1`, so it stays REFUSED. Left as-is, "re-record the red rows" would just move the inconsistency
`FPS-1`/`FPP-1` forbid to the opposite site (trailing/fronted-no-comma ADMITTED, fronted-with-comma still
REFUSED, same underlying fact). D-14 ruled the fix, not the workaround: extend the discriminator, gate-
first, mutant-proven, per the ordinary discipline — this round is that gate.

## What I did

**Read `dropsFrontedAdjunct` and `dropsScopeAdjunct` side by side** (`api/grounding/support.go`) before
writing anything, on the same footing `gates/grounding-scope-baseline`'s own §0 recorded for D-13: D-14
already named the mechanism, so this is an amendment to shipped code, not a wholly new property against
unbuilt code. Confirmed directly: condition (5) runs before condition (6) and returns unconditionally on a
fronted, comma-bounded adjunct with no baseline/exceptional check at all — condition (6) never gets a
chance to apply `SBL-1`/`SBL-2` to a sentence condition (5) has already refused.

**Measured before freezing** (`gates/grounding-scope-baseline-fronted/ceiling/measure_test.go`, kept, real
`grounding.ChunkBacksClaim`, no mock):

```
CGO_ENABLED=1 go test -v -run TestMeasureCandidates ./gates/grounding-scope-baseline-fronted/ceiling/
```
→ all 4 candidate baseline rows (fronted+comma, same four entities `G-SBL-a` uses trailing) REFUSED at
HEAD; all 4 control rows (fronted+comma, exceptional condition) REFUSED at HEAD (already correct); all 8
self-citations ADMITTED (the floor already holds).

```
CGO_ENABLED=1 go test -v -run TestMeasureIsolateConditionFive ./gates/grounding-scope-baseline-fronted/ceiling/
```
→ stripping `a1`'s fronted adjunct entirely flips it to ADMITTED, confirming the refusal is condition (5)
alone (not a condition-(3) regression, not condition (6) — condition (5) never lets condition (6) see this
sentence).

**Wrote `CONTRACT.md`** (`SBLF-1`/`SBLF-2`, three census arms `G-SBLF-a/b/c`, mirroring `G-SBL`'s own
shape one gatekeeper over) and **`g_sblf_a_same_discriminator_the_other_gatekeeper_test.go`** (`//go:build
gate`, imports the real `grounding` package). Ran it:

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaselineFronted ./gates/grounding-scope-baseline-fronted/...
```
→ `G-SBLF-a` **RED** (row `a1_fronted_comma_genitive` REFUSED, must be ADMITTED — the finding, exactly as
measured); `G-SBLF-b` and `G-SBLF-c` **PASS** (control and floor already hold). `gofmt -l` and `go vet
-tags gate` both clean.

**No mutants owed yet** — same binding `G-SBL` §6 residual 3 states: no discriminator exists in
`dropsFrontedAdjunct` yet, so there is nothing to mutate. The mutant pass is owed at this unit's
acceptance, once the builder ships a fix.

## Why a new unit, not an edit to `G-SBL`, `G-FPS`, or `G-FPP`

`G-SBL` §2 already gives the reason, inherited here unchanged: *"a new arm in a new unit is strictly more
evidence than an edit to an accepted one."* `gates/grounding-scope-baseline` is frozen, accepted, and
mutant-certified for the mechanism it actually gates (`dropsScopeAdjunct`); `dropsFrontedAdjunct` is a
different function D-13 never named and `G-SBL`'s mutants never touched, so amending `G-SBL` would either
widen a frozen contract past what its own mutant pass certified or require re-mutating it for a change
outside its stated scope. `gates/grounding-frame-position`/`-punctuation` are explicitly D-14's "neither
frozen unit edited" floor — their red rows (`b1T_trailing_shipped`, `b1N`, `c5`) and green rows (`b1F`,
`b1C`) all stay exactly as they read today; this contract's arms are fresh (chunk, claim) pairs that touch
no frozen value in any of the three sibling units (§4's note on `a1`).

## Named, foreseen consequence — not deferred quietly

`CONTRACT.md` §2 states directly: a fix that greens `G-SBLF-a` is expected to ALSO flip `gates/grounding-
frame-position`'s `b1F` and `gates/grounding-frame-punctuation`'s `b1C` — both currently REFUSED and
currently matching their own frozen pin (so both currently read GREEN) — to live-ADMITTED, exactly as
`SBL-1`'s shipped fix already reddened `b1T_trailing_shipped`/`b1N`/`c5`. That is the fix working, not a
regression: `SBLF-1` requires it, and it is the last piece needed before all five rows can be re-recorded
together in one later reviewer-lane act that finally restores `FPS-1`/`FPP-1` (one verdict per fact,
regardless of surface form) rather than trading which forms currently violate it. If the builder measures
this and reports it, that confirms the mechanism is being fixed correctly, not a new hole.

## The builder's `## HOLES`

None to resolve this round — `REPORT-round8-builder-no-work.md` correctly found nothing actionable pending
this gate, since `D-14` named reviewer/adjudicator lane, not builder's.

## What I got right and what remains uncertain

D-14 itself flagged (its "Considered against ruling (1)" §1) that whether `dropsFrontedAdjunct`'s own
canonical exceptional-condition control shapes would tolerate the same carve-out `dropsScopeAdjunct`
tolerated was NOT yet measured. This round's `ceiling/` measurement answers half of that: the control rows
(`G-SBLF-b`) are currently refused correctly and independently of any new mechanism — they don't yet prove
a SHIPPED fix would keep refusing them, only that the unmodified product does. That is exactly what
`G-SBLF-b`'s frozen requirement is for: the builder's fix has to keep it green, not merely find it green
today. Not a gap in this gate — it is the gate's job, named so the next reader doesn't mistake "measured
today" for "proven under a future fix."

## Verified (foreground, to completion)

```
just tripwire                                                        → deterministic subset GREEN (unaffected — G-SBLF not yet in its enumerated set, 24CONF-P15's named gap)
sh scripts/citations.sh --check                                      → cited=356 resolving=351 violations=0
sh scripts/lineage.sh --check                                        → violations=0, un-attested=0, files=375
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    → ok
```

## Files touched

`gates/grounding-scope-baseline-fronted/CONTRACT.md` (new),
`gates/grounding-scope-baseline-fronted/ceiling/measure_test.go` (new, kept per `docs/03` §5),
`gates/grounding-scope-baseline-fronted/g_sblf_a_same_discriminator_the_other_gatekeeper_test.go` (new),
this report. No product code, no `TODO-*.md`, no edit to any other `gates/` unit.

## Handoff

Builder: green `G-SBLF-a` (teach `dropsFrontedAdjunct` the `SBLF-1`/`SBLF-2` discriminator) while keeping
`G-SBLF-b`/`-c` green. Expect, and report rather than route around, `b1F`/`b1C` flipping to live-ADMITTED
in the two sibling units — that re-recording (five rows total, across three units, one reviewer-lane act)
is owed after this unit's mutant pass, not before.
