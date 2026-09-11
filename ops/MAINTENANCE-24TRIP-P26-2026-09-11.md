# MAINTENANCE — 24TRIP-P26 fix-forward: tripwire build restored

Per operator DIRECTIVE (2026-09-11): "24TRIP-P26 fix-forward — restore the tripwire build and re-arm
gates/worthalook + gates/guard-output; state in the work-record what those gates would have caught while
dark." Done in parallel with STEP 0d/A2-fix, per the directive's own "parallel-safe" marking.

## The fix

One line removed: `//go:build !gate` from the top of `cmd/scd/attribution_section_scope.go`.

`24TRIP-P26`'s own bisect (filed previous session) found `b9cb9fb0d` introduced both this tag AND
`cmd/scd/attribute.go`'s unconditional calls to `questionSectionMarker`/`sectionScopeFilter` in the same
commit, with no gate-tagged counterpart supplying them under `-tags gate` — the one gap in an otherwise
consistent `!gate`/`gate` pairing convention in this directory (`verbs_prod.go`↔`verbs_gate.go`,
`compute_prod.go`↔`compute_gate.go`).

**Audited before fixing, not assumed**: read the file's imports (`regexp`, `slices`, `strings`,
`superconductor/services/knowledge`) — all ordinary production dependencies, none fixture- or
gate-specific. Unlike `verbs_prod.go`/`verbs_gate.go` (a genuine fixture-injection SPLIT — two different
implementations for two build configurations, docs/08 §3's stated reason for the tag existing at all),
`attribution_section_scope.go` is pure, deterministic, non-provider-selection logic with no reason to
differ between configurations. The tag was scope creep, not a deliberate split with a missing half —
confirmed by there being nothing TO write as the missing half; the fix is removing the tag, not authoring
a `gate`-tagged twin.

**Not touched**: the two `!gate`-tagged test files for this same unit
(`cmd/scd/attribution_section_scope_test.go`, `cmd/scd/attribution_tier_trace_test.go`) remain
gate-excluded. The ruling asked to "restore the tripwire build" — the production-code fix does that; the
test files' own tag is a narrower, optional coverage question left for a future pass, not a blocker (their
package still builds and runs under `-tags gate` either way; only THEIR OWN specific test functions don't
execute in that configuration).

## Verification

```
CGO_ENABLED=1 go build -tags gate ./cmd/scd/...      # exit 0 (was: exit 1, undefined symbols)
just tripwire                                         # still exit 1 -- see "what surfaced" below
```

`gates/worthalook` and `gates/guard-output`, both previously reported `RED (go test exit 1)` in `just
tripwire`'s own output (the actual failure was a build error, surfaced as an ordinary `go test` failure
inside the recipe — easy to read past as a unit failure rather than a coverage loss), now report:

```
worthalook-pull-only                 -> ./gates/worthalook/ TestGWALd_PullOnly  green (1/1 EXECUTED this round)
worthalook-empty-not-null            -> ./gates/worthalook/ TestGWALb_EmptyRecordIsEmptyList  green (1/1 EXECUTED this round)
guard-output-blocks-max              -> ./gates/guard-output/ TestGGOb_MaxScreeningBlocksUnsafe  green (1/1 EXECUTED this round)
guard-output-opaccess-lifts          -> ./gates/guard-output/ TestGGOd_OperationalModeLiftsBlock  green (1/1 EXECUTED this round)
guard-output-degrades-visible        -> ./gates/guard-output/ TestGGOf_GuardOfflineDegradesVisibly  green (1/1 EXECUTED this round)
guard-wire-withholds-block           -> ./gates/guard-output/ TestGGOWireB_UnsafeOperatorFacingWithheld  green (1/1 EXECUTED this round)
```

## What those gates would have caught while dark — stated per the ruling's own instruction

**Nothing is known to have regressed in either property during the outage.** Both gates are GREEN now,
not merely un-broken by this fix — meaning the underlying properties they check (worthalook's
pulled-never-pushed, deterministic-salience contract; guard-output's op-access gating, T3 screening,
injection defence) held throughout the window this build was dark, as far as can be told NOW, from the
present state of the code. What was actually lost was **coverage, not a caught defect retroactively
found**: from `b9cb9fb0d` to this commit, any regression in either property would have shipped unverified
by this specific mechanism — these two packages' wired, end-to-end integration tests could not even
compile, so whatever unit-level coverage exists elsewhere for these properties (not audited in this
session) was the only thing standing. This is the honest answer to "what would it have caught": nothing
it actually caught (none of the failures found were about worthalook/guard-output's own real behavior),
but a real window during which it could not have caught anything, had something broken.

## A finding this fix surfaced, not caused

Restoring the gate build let a THIRD tripwire — `gates/antipattern`'s `TestA03Ledger_TheStandingSetIsFrozen`
(the frozen-ledger delta detector, `24SPILL-P21`'s own meta-tripwire) — run to completion for the first
time in this window, and it went RED: 9 exported symbols the frozen ledger does not recognize. **Checked,
not assumed, that this is not something this session caused**: none of the 9 names match anything
introduced by A1 or A2's own new exports. One (`services/knowledge.RerankAndTrim`) is confirmed by reading
`cmd/scd/verbs_prod.go:284`'s own comment to be a deliberate, operator-documented retirement (Dave's
2026-08-31 DIRECTIVE), not a regression — the ledger itself just hasn't been updated to say so. The other
8 are not individually traced this session (out of this step's stated scope). Filed as `24TRIP-P27` in
`OPEN-FINDINGS.md`, no action taken — `gates/` is not this session's to write to, and the file's own rule
is that only a reviewer decides whether an addition here is intended or a regression.

**`just tripwire` is therefore STILL non-zero-exit after this fix** — for a real, substantive,
newly-visible reason (`24TRIP-P27`), not the build failure this step targeted. That build failure itself
is confirmed fixed.

## Files changed

- `cmd/scd/attribution_section_scope.go` — one line removed (`//go:build !gate`).
- `OPEN-FINDINGS.md` — `24TRIP-P26` updated to FIXED with verification; `24TRIP-P27` filed, OPEN, no action.
