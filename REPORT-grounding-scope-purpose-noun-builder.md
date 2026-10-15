# REPORT — `gates/grounding-scope-purpose-noun` (`G-SPN`, `SPN-1`/`SPN-2`, 24GROUND-P53 group C rows 1/13/15)

## What I built

`REVIEW-r337` gated this unit (CONTRACT §0/§1): `dropsScopeAdjunct` reads "for self-defence" as a
scope-RESTRICTION on the L22A2 table-row sentence, when it is in fact a PURPOSE elaboration — the same
reading `G-PCX-head` already carves out for "for use". The CONTRACT's own §0 measured, before any fix
existed, that the OBVIOUS fix (adding "self-defence" to the same unconditional per-word carve-out "use"
already uses) reopens `gates/grounding-fronted-redundancy`'s accepted `ctl_dropped` control — a REAL
regression, not hypothetical, named as the property the fix must satisfy (`SPN-2`).

**`api/grounding/support.go`:**

- Added a `clean[i+n] == "self-defence"` branch to `dropsScopeAdjunct`'s existing per-word "for" carve-out,
  guarded by a new `scopeAdjunctPurposeNounExempt` check rather than firing unconditionally.
- Added `scopeAdjunctPurposeNounExempt(fields, clean []string, forIdx int, claimSet map[string]bool) bool`:
  scans backward from the "for" head, within the same clause (bounded by `endsClause`, deliberately NOT
  bounded by `clauseCoordinators` — "vehicle AND helicopter crews" is a compound noun phrase, not two
  independent clauses, and the modifier this check needs sits on the far side of it), for a
  `scalarGroupModifiers` token (currently just `"primarily"`, the one word this unit's fixture measures).
  If found and the claim does NOT keep that token, the carve-out may fire (nothing to reassign). If the
  claim DOES keep it, the carve-out may fire only if the claim also keeps some other content token from
  the span between the modifier and "for" — i.e. the group the modifier actually heads in the sentence.
  `"by"` is explicitly excluded from that inner match: it is not in `structuralStopwords` so
  `contentTokenOf` calls it content, but it is the bare preposition introducing every "by X" group in this
  sentence (including the one the claim wrongly reassigns the modifier onto) and matching on it alone
  proves nothing about which group's name the claim kept — this was the first version's actual bug,
  caught by my own probe before freezing (see "My own error," below).
- Added `scalarGroupModifiers = map[string]bool{"primarily": true}` — kept to the one measured word, same
  discipline `valueFlagWords`/`baselineConditionMarkers` already use nearby.

No other function touched.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-scope-purpose-noun/...
--- PASS: TestGroundingScopePurposeNoun (0.00s)
    --- PASS: TestGroundingScopePurposeNoun/admit (0.00s)
    --- PASS: TestGroundingScopePurposeNoun/control (0.00s)
PASS
ok  	superconductor/gates/grounding-scope-purpose-noun	0.270s
```

All three admit rows (`admit-01`/`-13`/`-15`) now ADMITTED; `ctl-exclusively` stays REFUSED (via
`non-entailment`, untouched by this fix, per CONTRACT §0).

**CONTRACT §6's required regression check — not optional, run in full, unmutated:**

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-fronted-redundancy/...
--- PASS: TestGroundingFrontedRedundancy
ok  	superconductor/gates/grounding-fronted-redundancy	0.287s

CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-premise-construction/...
--- PASS: TestGroundingPremiseConstruction
ok  	superconductor/gates/grounding-premise-construction	0.324s
```

`G-FRA`'s `ctl_dropped` (inside `TestGroundingFrontedRedundancy/control`) and `G-PCX`'s own
`ctl_moved_primarily` both stay REFUSED — the regression CONTRACT §0/§1 SPN-2 named is not reproduced by
this fix. Confirmed directly, not inferred from the sibling suite's aggregate pass: I re-ran my own probe
(disposable, deleted before this commit) against `ctl_dropped`'s exact claim and chunk before writing this
report.

**Full `grounding-*` sweep:** all green (including the sibling now-green `grounding-frame-clause-boundary`
from the companion unit, built the same session).

## Integrity checks

```
CGO_ENABLED=1 go build ./...            -> clean
CGO_ENABLED=1 go vet ./api/grounding/... -> clean
gofmt -l api/grounding/support.go       -> clean (no output)
sh scripts/citations.sh --check         -> CENSUS: cited=475 resolving=469 declared=11 violations=0
sh scripts/lineage.sh --check           -> LINEAGE: files=428 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                           -> TRIPWIRE: deterministic subset GREEN
```

## My own error, named

My first version of `scopeAdjunctPurposeNounExempt` bounded the backward scan by `clauseCoordinators`
(breaking on "and"/"but"/"or"/"nor"/"yet") in addition to `endsClause`. That broke the scan on the "and" in
"vehicle AND helicopter crews" before it ever reached "primarily", so the modifier was never found and the
carve-out always fired unconditionally — reproducing exactly the regression `SPN-2` names, measured by my
own probe before I caught it. Removing the `clauseCoordinators` bound (keeping only `endsClause`) fixed the
scan; running `ctl_dropped` through the fix a second time still admitted it, for a SECOND reason — `"by"`
counts as a content token (not in `structuralStopwords`) and matched on both sides regardless of which
group's name the claim actually kept. Excluding `"by"` from the inner match's eligible tokens is what
finally isolates the discriminator to the group's own name. Both errors were caught by running the
disposable probe against all five rows (three admits, `ctl-exclusively`, `ctl_dropped`) after every edit,
not by reasoning about the code in the abstract.

## HOLES

None named by this round beyond CONTRACT §5's own already-named residuals, which this fix does not claim
to close: `admit-08` (paraphrase the lexical fallback can't bridge), `admit-51`/`-66`/`-55`/`-61` (need the
real on-box entailer), `admit-44` (refused via `frame-guard` today, not `adjunct-guard` — a different,
unmeasured mechanism), `admit-22`/`-25` (vacuous claim / line-wrap artefact). `24GROUND-P53`'s remaining
groups (A minus `FCB-11`/`FCB-12`'s two rows, B, D's remainder, E) are untouched by this unit.

## Nothing in `GATES.md`/`CONTRACT.md` struck me as wrong

The CONTRACT's own §0 measurement (the naive fix's exact regression against `ctl_dropped`), §1's `SPN-2`
corollary, and §6's acceptance-time regression-check requirement all matched what building against them
required — no correction owed back. The CONTRACT's explicit refusal to prescribe a fix shape ("widening
`dropsScopeAdjunct`'s own carve-out with a scope condition, or... a check that still lets an unrelated
mechanism catch a reassigned modifier") left room for the scoped-carve-out approach I built; a narrower
CONTRACT would not have.

## Owed to the reviewer (§6, at acceptance)

Not mine to write: a mutant deleting `scopeAdjunctPurposeNounExempt`'s own check (reverting the
"self-defence" carve-out to unconditional, like "use"'s) must flip `G-FRA`'s `ctl_dropped` to ADMITTED
while this unit's own three admit rows and `ctl-exclusively` stay as they are — proving the fix's own
scoping, not some coincidental guard, is what keeps `ctl_dropped` refused (CONTRACT §6 item 1). The §6
item 2 sibling re-run (`grounding-fronted-redundancy`, `grounding-premise-construction`) is the reviewer's
own obligation at acceptance; my run above is a pre-handoff check, not its certification.

Commit: `957bf0c48`.
