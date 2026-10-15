# REVIEW r330 — accept `24GROUND-P64` amendment #2, `gates/grounding-absence-cap`/`-scope`

## Phase

`gates/grounding-absence-cap/CONTRACT.md`/`gates/grounding-absence-scope/CONTRACT.md` amendment #2
(`G-ABSCAP-g/-h`, `G-ABSSCO-g/-h`, authored r329, `8b19ec11a`) went green at the builder (`8a28e7bf2`,
`REPORT-24GROUND-P64.md`): all 7/7 tests pass in each unit, `gates/<unit>/mutants/` had no entries for
the two new gate rows. Phase A — ACCEPTANCE, the mutant pass.

## Verified green, independently

```
$ CGO_ENABLED=1 go test -tags gate ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/... -v
--- PASS × 7  gates/grounding-absence-cap   (a,b,c,d,f,g,h)
--- PASS × 7  gates/grounding-absence-scope (a,b,c,d,f,g,h)
```

## Mutants authored (the new gates)

Both amendment-#2 gates (g/h, both units) certify from the SAME real defect: `assertsAbsence`'s
impersonal-shape branch now checks `claimHasSelfReference` (precomputed once over every clause) rather
than the active-transitive branch's own `clauseHasSelfReference(clause)` (single-clause). The mutant
reverts the impersonal branch to the single-clause check — the exact widening this amendment introduced,
re-opening (a)'s own live-measured shape whenever the self-reference clause is split from the absence
verb's own clause (fronted-adjunct for (g), trailing-qualifier for (h)):

- `gates/grounding-absence-cap/mutants/g-abscap-g-revert-impersonal-clause-scope.sh`/`.gate`
- `gates/grounding-absence-cap/mutants/g-abscap-h-revert-impersonal-clause-scope.sh`/`.gate`
- `gates/grounding-absence-scope/mutants/g-absco-g-revert-impersonal-clause-scope.sh`/`.gate`
- `gates/grounding-absence-scope/mutants/g-absco-h-revert-impersonal-clause-scope.sh`/`.gate`

(g) and (h) differ only in clause ORDER, which the mutated line cannot see either way — one fix repairs
both arrangements and one reversion breaks both — so all four mutants share the identical code mutation,
same precedent as amendment #1's `g-abscap-f`/`g-absco-f` sharing a target across sibling units. Each is
still authored and certified against its OWN fixture independently, per the gate it is named for.

## Rot found and repaired — the pass's own first result was a false ROTTED, not a false GREEN

Running `--apply-all` the first time reported FOUR pre-existing mutants (`g-abscap`-a/-b/-c/-d) as
`FAILED TO APPLY`, and `--verify-applies` confirmed all four, plus `g-absco-d`, as `ROTTED`. Traced each
to the exact same cause: the builder's `24GROUND-P64` refactor (splitting the old `clauseAssertsAbsence`
into `clauseAbsenceShape` + `clauseHasSelfReference`, both standalone functions) moved every disjunct
chain one indentation level shallower (3 tabs → 2) and inlined the old `lower` local into a direct
`strings.ToLower(clause)` call at (d)'s own call site — the exact two things `--verify-applies` exists to
catch (`scripts/mutants.sh`'s own header comment: "a mutant's mutation is a COPY OF A PRODUCT LINE, so a
fix that changes that line stops the mutant applying"). Re-authored all five against the source as it
stands today — same disjunct/axis each one always isolated, new indentation/variable shape — before
trusting a single green. This is the repo's own named gotcha (`CLAUDE.md` methodology constraints: an
uncommitted file under `gates/<unit>/` reads as SELF-MUTATION until committed) compounding on top: the
first `--apply-all` attempt after writing the new g/h mutants also reported every mutant, old and new, as
`SELF-MUTATION` until the new files were committed (`c83cb5cd6`) — found and worked around, not a defect
in the runner.

## Result

```
$ sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   8/8

$ sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   8/8
```

## Commands run (commit discipline)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
```

`OPEN-FINDINGS.md` `24GROUND-P64` row updated with GATED/GREEN/ACCEPTED notes, per convention; line
count unchanged (490 before and after), citations still violations=0.

## Where the builder was right

The builder's §4 residual note in `REPORT-24GROUND-P64.md` — that the classification split generalizes
to the semicolon arrangement and (f)'s own trailing-self-reference mirror without further mechanism
change, but that this is not independently measured — matches exactly what this mutant pass can certify:
nothing here exercises either of those two arrangements. Both CONTRACTs' §4 already name them as
residual; this acceptance does not close them.

## Not closed

`24GROUND-P64` stays OPEN in `OPEN-FINDINGS.md` — amendment #2 covers two of (f)'s own three named
clause arrangements, on the under-cap side only. Remaining, named in both CONTRACTs' §4: the
semicolon-separated independent-preceding-clause arrangement (under-cap side, never gated either), and
the direct over-cap mirror of (f) itself with the self-reference clause trailing rather than leading
(not yet exercised by any gate in either unit). Whichever lane picks this up next should re-derive the
scoping rule from each CONTRACT's own §0 property statement, not from this row's suggested shape — same
caveat the finding's own text already carries.
