# REPORT — `gates/grounding-frame-clause-boundary` `FCB-11`/`FCB-12` (24GROUND-P53 group A, closes CONTRACT §5 residual 8's "so" half)

## What I built

`REVIEW-r339` gated this amendment (CONTRACT §0f/§4 change-log #7): a sentence with NO comma at all but a
coordinating "so" (`"It can be months before incidents are detected so NCSC recommends storing your most
important logs for at least 6 months."`) has `frameClauseSplit` return `rest=""` and `lead` the whole
sentence, so `frameOperatorsIn(lead)` requires every operator on EITHER side of "so" of a claim about
EITHER side.

**`api/grounding/support.go`:**

- Added `frameSentenceHasCoordinatingSo(sentence string) bool` — reports whether `sentence` contains a
  standalone "so" token, excluding the case where the next two tokens are "long"/"as" (the pre-existing
  multi-word CONDITION operator `"so long as"`, which must not be mistaken for this coordinator).
- `frameOperatorsScoped`: when `rest == ""` (no comma) and `frameSentenceHasCoordinatingSo` is true,
  returns `nil` (no operator required of either side) instead of `frameOperatorsIn(lead)` — the same
  treatment `frameOperators`' own doc comment already gives "and"/"but"/"or" (coordinators joining two
  independently-asserted clauses), per the reviewer's own measured candidate (CONTRACT §0f: the overlap-
  discriminator candidate was measured insufficient first — a coincidental shared token, "months", on both
  sides of "so" defeats it).

No other function touched. `adjunctGuard` is untouched and unexercised by this change — it is what keeps
`FCB-12`'s control row refused (CONTRACT §0f: measured at HEAD, `reason="adjunct-guard"`, not this
mechanism).

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-frame-clause-boundary/...
--- PASS: TestGroundingFrameClauseBoundary (0.00s)
--- PASS: TestGroundingFrameClauseBoundaryRestSubclause (0.73s)
--- PASS: TestGroundingFrameClauseBoundaryCoordinateClause (0.07s)
PASS
ok  	superconductor/gates/grounding-frame-clause-boundary	1.104s
```

All pre-existing rows (`FCB-1`-`FCB-10`) still pass. The new rows:
`coordinate_clause_months`/`coordinate_clause_months_the_variant` now ADMITTED (correct);
`ctl_coordinate_clause_months` stays REFUSED (correct, via `adjunctGuard`, untouched by this fix).

**Full `grounding-*` sweep** (my own pre-handoff check, not a substitute for the reviewer's §6 sibling
re-run obligation):

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-...
```

All green except `grounding-scope-purpose-noun` — RED at the time of this commit (unbuilt; gated the same
round as this unit, built separately afterward, see the companion report). Confirmed unrelated: same
failure with or without this change.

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

## HOLES

None beyond CONTRACT §5's own already-named residuals, which this fix does not claim to close:

- **Item 18** — the "and" half of the original residual (the NCSC "may" sentence, admit-17/19/20/21) is
  NOT closed. Measured by the reviewer (§0f) to be refused today via `adjunctGuard`, a different,
  unmeasured mechanism this fix has no reason to touch.
- **Item 19** — the overlap-discriminator dead end (reusing `frameClauseOverlapsClaim` for the "so"
  split) is recorded so it is not re-derived; I did not re-attempt it.
- **Item 20** — the unconditional-exemption fix's safety is measured on this one premise only, not
  characterized in general (e.g. a "so"-joined sentence where BOTH sides share a real, non-coincidental
  fact dependency is unmeasured).

## Nothing in `GATES.md`/`CONTRACT.md` struck me as wrong

The CONTRACT's own §0f measurement, fixture, and the two candidate-fix findings (overlap discriminator
insufficient; unconditional exemption sufficient) matched exactly what building against them required —
no correction owed back.

## Owed to the reviewer (§6 items 15-17, at acceptance)

Not mine to write: a mutant deleting `frameSentenceHasCoordinatingSo`'s carve-out (reverting to requiring
every operator unconditionally) must red both `coordinate_clause_months` rows while every pre-existing arm
stays green (item 15, no real-backend activation needed per §0f/§3); a mutant widening the carve-out to
also exempt "and" is explicitly NOT predicted either way by this CONTRACT (item 16 — no row here exercises
a comma-less "and" split); item 17 re-asserts the sibling-regression obligation (`frameGuard`/
`frameOperatorsIn` callers) a fifth time, which I ran once above as a pre-handoff check, not its
certification.

Commit: `e2168f9c2`.
