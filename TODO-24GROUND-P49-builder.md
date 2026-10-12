# TODO — `24GROUND-P49` / `gates/grounding-headop-scope` (`G-HOS`) — builder lane

## Orientation

Gated by the reviewer this session (`gates/grounding-headop-scope/CONTRACT.md`, staged, uncommitted when
this builder round started — left untouched, not written or committed by this lane). Confirmed RED at
session start exactly as CONTRACT §3 measured:

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingHeadopScope -v ./gates/grounding-headop-scope/
  G-HOS-lex FAILED on 2/5 row(s): find_1, find_2 got ADMITTED, want REFUSED
```

## PHASE 1 — gap analysis

CONTRACT §0/§1 name one function, one gap: `copulaPrecedesThroughDeterminer` (`api/grounding/
support.go:3039`) tracks `sawDeterminer` as a single unbounded flag over the ENTIRE backward scan from a
"for" head to the start of the clause — it does not stop at the noun phrase that actually governs that
"for". A participle sitting directly before "for" ("a component RATED for X") governs the "for" itself; the
function currently ignores that and keeps scanning past it for a determiner+copula arbitrarily further
back, wrongly treating the predicate-noun carve-out as satisfied.

HOS-2 (the corollary, CONTRACT §1): the bound must not require the determiner to be the clause's only
determiner, nor the noun phrase to be exactly one token — `admit_2` ("generator unit", two nouns in
apposition) must stay admitted under any correct fix.

## PHASE 2 — building

**DONE, GREEN.** Added one bound at the top of `copulaPrecedesThroughDeterminer`: if the token immediately
before "for" is a past participle of the "-ate" class (`governsForDirectly`, new helper — `rated`,
`calibrated`, `isolated`, `insulated`, `activated`, `regulated`, ... — the shared morphology of both
fixture participles, and not shared, measured, by any noun in this unit's or any sibling unit's fixture),
return `false` immediately: that participle governs the "for" directly, not the noun phrase further back,
whatever copula/determiner precede it. Everything else in the function is unchanged — `admit_1`/`admit_2`
never reach the new check (their pre-"for" token is a noun, not an "-ate" participle), so the existing
scan-for-determiner-then-copula logic still admits them, satisfying HOS-2.

Gate green:
```
CGO_ENABLED=1 go test -tags gate -run TestGroundingHeadopScope -v ./gates/grounding-headop-scope/
--- PASS: TestGroundingHeadopScope (0.00s)
```

Regression check, same shared function, CONTRACT §6 item 3/4's own owed scope — re-ran in full, unmutated,
all still green:
```
CGO_ENABLED=1 go test -tags gate ./gates/grounding-premise-construction/...    ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-fronted-redundancy/...      ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-precision/...         ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-scope-baseline/...          ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-scope-baseline-fronted/...  ok
```

Also ran the rest of the `grounding-*` family as a broader sweep (not CONTRACT-owed, done anyway since it
costs little): three pre-existing failures (`grounding-projection`, `grounding-veto-coverage`,
`grounding-frame-class`) are unrelated to this function — confirmed by reverting this change in isolation
(same three fail identically with the fix removed) — a served-wire/fixture-claim gap in
`cmd/scd/verbs_gate.go`, not this unit's surface. Not touched, not this unit's scope.

## HOLES

1. `governsForDirectly`'s "-ate" morphological class is a bound, not a general participle/finite-verb
   detector (CONTRACT §5 item 2 anticipates exactly this and licenses it as a named residual rather than a
   blocker). A governing participle outside that family ("mounted", "sealed", "powered", "fitted") would
   still over-admit identically to `find_1`/`find_2`, unmeasured by this gate's own fixture. Chose "-ate"
   over a wider plain "-ed" suffix check after confirming `-ed` alone has plausible false positives in this
   corpus's own vocabulary (e.g. "speed", "feed" sitting directly before a legitimate NP-governed "for")
   that "-ate" does not share (no engineering noun in any fixture across this arc ends in "-ate"+"-d").
2. Per the reviewer's own §6, the owed mutant pass (delete the bound; over-narrow the bound; full
   regression on `G-PCX` and `G-FRA`) is reviewer-lane work at acceptance, not builder work — not run here.
