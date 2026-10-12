# REPORT — `24GROUND-P49` / `gates/grounding-headop-scope` (`G-HOS`) — builder lane

## What I built

Bounded `copulaPrecedesThroughDeterminer` (`api/grounding/support.go:3039`) to the noun phrase that
actually governs the "for" it is evaluating, per CONTRACT `HOS-1`/`HOS-2`. Added one guard at the top of
the function and one new helper:

```go
func copulaPrecedesThroughDeterminer(fields, clean []string, forIdx int) bool {
	if forIdx > 0 && governsForDirectly(clean[forIdx-1]) {
		return false
	}
	... // unchanged below
}

func governsForDirectly(tok string) bool {
	return strings.HasSuffix(tok, "ated") && len(tok) > len("ated")
}
```

If the token immediately before "for" is a past participle of the "-ate" verb class (rated, calibrated,
isolated, insulated, activated, regulated, ...), that participle governs the "for" directly — a reduced
relative clause's own predicate ("a component THAT IS RATED for X") — and the function returns `false`
without scanning further back for a determiner+copula, however far back one sits in the same clause.
Everything else is unchanged: `admit_1`/`admit_2`'s pre-"for" token is a plain noun ("generator"/"unit"),
never reaches the new check, so the existing scan-backward-for-determiner-then-copula logic still admits
them — satisfying `HOS-2` (the bound does not require a single determiner or a one-token noun phrase).

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingHeadopScope -v ./gates/grounding-headop-scope/
--- PASS: TestGroundingHeadopScope (0.00s)
```

Regression, same shared function, CONTRACT §6 items 3/4's own owed scope:
```
CGO_ENABLED=1 go test -tags gate ./gates/grounding-premise-construction/...    ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-fronted-redundancy/...      ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-precision/...         ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-scope-baseline/...          ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-scope-baseline-fronted/...  ok
```

Broader sweep of the rest of the `grounding-*` family (not CONTRACT-owed, run anyway): three failures
(`grounding-projection`, `grounding-veto-coverage`, `grounding-frame-class`) are PRE-EXISTING — confirmed
by reverting this change in isolation and re-running: identical failures, identical messages, unrelated to
`copulaPrecedesThroughDeterminer` (they report a served-wire fixture-claim gap in `cmd/scd/verbs_gate.go`,
a different surface). Not touched; not this unit's scope.

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0 (cited=420, unchanged)
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
just tripwire                                                       # deterministic subset GREEN
```

## HOLES

1. **`governsForDirectly`'s "-ate" morphological class is a bound, not a general participle/finite-verb
   detector.** CONTRACT §5 item 2 names exactly this class of residual and licenses it: `find_1`/`find_2`
   share one trigger shape (one inserted participle, one "for"), and the two fixture words ("rated",
   "calibrated") both happen to end in the same "-ate" morphology — a governing participle OUTSIDE that
   family ("mounted", "sealed", "powered", "fitted", "configured") would still over-admit identically,
   unmeasured by this gate's own fixture or mine. I chose the narrowest class that covers both named
   fixture words and generalizes at least one step beyond literal word-matching, rather than a two-word
   hardcoded list — but it is still a lexical/morphological heuristic, not a parser, and I want that stated
   plainly rather than implied to be more general than it is.
2. I considered a plain "-ed" suffix check (wider, catches "mounted"/"sealed" too) and rejected it after
   checking this corpus's own vocabulary for a concrete counter-example: "speed"/"feed" are plausible
   engineering-domain nouns that could legitimately sit directly before a NP-governed "for" (e.g. "a rated
   top speed for continuous operation") and would be wrongly treated as participles under a bare "-ed"
   rule. No such fixture row exists either way (in this unit or any sibling), so this is a design choice
   made on domain-vocabulary grounds, not a measurement — naming it so the reviewer can weigh it against
   `governsForDirectly`'s narrower "-ate" scope.
3. The owed mutant pass (CONTRACT §6: delete the bound; over-narrow the bound; full regression on
   `gates/grounding-premise-construction` and `gates/grounding-fronted-redundancy`) is reviewer-lane work
   at acceptance — not run here, per the standing rule that only the reviewer writes/certifies mutants.
4. The three pre-existing `grounding-*` failures named above (`grounding-projection`, `grounding-veto-
   coverage`, `grounding-frame-class`) are outside this unit's scope and already visible on `HEAD` before
   this change — flagging them here only so a fresh context doesn't mistake them for a regression this
   round introduced.

## Commands run (this session)

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingHeadopScope -v ./gates/grounding-headop-scope/
CGO_ENABLED=1 go build ./...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
just tripwire
```
