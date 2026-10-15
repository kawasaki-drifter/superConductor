# TODO — 24GROUND-P59 / gates/grounding-absence-scope (G-ABSSCO) — builder

## Done this round

- Wired the `absencescope` door (`cmd/scd/verbs_gate.go`), mirroring `absencecap`'s own shape exactly:
  four claims self-cited to `fixture-known-2`, Class `"measured"` proposed, QUESTION-SCOPED on
  `"absencescope"` (not a substring of / containing any other door's topic).
- Appended CONTRACT.md §2's four sentences to `fixture-known-2`'s `Text`, after `G-ABSCAP`'s own four
  (never a sixth chunk — `fixtureRetrieve` would go selective).
- Widened axis 2 STRUCTURALLY (CONTRACT.md §4 names this as one acceptable mechanism, not required):
  `absenceScopeNounRE` in `cmd/scd/attribute.go` — determiner (the/these/those/this) + optional qualifier
  (provided/supplied/given/source) + scope noun (corpus/context/documents\[**plural only**\]/material(s)/
  sources/information). `assertsAbsence` now checks `containsAny(absenceSelfReferenceMarkers) ||
  absenceScopeNounRE.MatchString(claim)`.
- **"documents" is plural-only in the regex, on purpose.** Singular "document" is the exact
  named-sub-artifact shape `G-ABSCAP-d`/`G-ABSSCO-d` protect ("the document"/"the report"/"the strategy"
  must stay uncapped) — checked against the existing `TestAssertsAbsence_NamedArtifactNotSelfReferential_NotCaught`
  before landing, and pinned with a dedicated new regression test
  (`TestAssertsAbsence_SingularDocumentStillNotScopeNoun`) so a future "just make it `documents?`" edit
  can't silently reintroduce the over-cap.
- Added unit tests (non-gate, `cmd/scd/attribute_absence_test.go`) for the three new paraphrase shapes and
  the new mirror control — these do not count as the gate, they're my own confidence check.

## RESOLVED — all four arms GREEN (see REPORT-D40-citation-withheld-builder.md)

`D-40` landed (`docs/07` §4 rev 4, `citation_withheld` bool) and `r318` re-authored this unit's CONTRACT
§2a against it; a later round wired `cmd/scd/attribute.go`'s absence-cap branch (shared with G-ABSCAP) to
set `c.CitationWithheld = true` directly, and fixed `servedOnly`/`keptCitations`/`AssembleAnswer` to key
off the bool instead of the retired string. `CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSSCO
./gates/grounding-absence-scope/...` → a/b/c/d all PASS. Mutant pass still owed (first acceptance) —
reviewer, next.

Superseded below (history, kept for the record — the original measured state, before `D-40` landed):

`go test -tags gate -run TestGABSSCO ./gates/grounding-absence-scope/` — **(a)/(b)/(c) still RED, (d)
green.** Confirmed this is the SAME wire-level cause blocking `G-ABSCAP-a/-b/-c` (re-ran that sibling gate
unchanged: identical RED shape, identical "served claims" list missing the capped ones). `servedOnly`
(`cmd/scd/verbs.go`) strips any `ungrounded` claim with an empty citation set before the terminal envelope
— exactly what a correctly-capped claim becomes — so the gate cannot see internal correctness until `D-40`
lands. This was flagged ahead of time by the unit's own CONTRACT.md §5 ("This unit's gates therefore stay
RED for that SAME wire reason even after axis 2 is widened") — not something to chase with a wire-side
hack. Internal correctness is proven instead by the new unit tests (all green) plus a direct re-measurement
against the real lexical veto (not re-derived here — same backend-independence argument CONTRACT.md §0
already made).

**Do not try to make `go test -tags gate -run TestGABSSCO` fully green by touching `servedOnly` or any
other wire-serving logic.** That is `D-40`'s bind 3 scope (re-authoring `gates/grounding-absence-cap`'s
own CONTRACT against `citation_withheld` once the operator lands the diff), reviewer-owned, gate-first.

## Checks run, all clean

```
CGO_ENABLED=1 go build ./...                                                  -> clean
go test ./cmd/scd/... -skip TestDrive_Compute_TheGeneratedCodeNoLongerLandsInTMPDIR  -> ok
  (the skip is a pre-existing, unrelated named defect probe — confirmed unconnected to attribute.go/
  verbs_gate.go before skipping it; not touched this round)
sh scripts/citations.sh --check                                              -> violations=0
sh scripts/lineage.sh --check                                                -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/            -> ok
just tripwire                                                                -> deterministic subset GREEN
```

## HOLES

- The remaining named siblings in `24GROUND-P59`'s own row ("this corpus", "the provided material", "the
  sources provided" as a post-posed qualifier form, etc.) are not individually re-verified against the new
  regex beyond informal spot-checks while designing it — CONTRACT.md §4 says this unit doesn't claim to
  cover them and a future pass may extend. Worth a prover re-measurement once `D-40` lands and the wire
  reach exists to observe the effect end-to-end.
- Left `ops/conductor/DECISIONS-LOG.md`, `DECISIONS-PENDING.md`, `DIGEST-20261013.md`, and the `D-40`
  prepared-diff untouched and uncommitted, exactly as `r292` found them — not mine to write per the `D-19`
  adjudicator-only rule, and the commit-blocking hook on `DECISIONS-LOG.md` being staged confirms it isn't
  meant to ride on this commit either.

## Next

Reviewer: mutant pass on `gates/grounding-absence-scope` whenever convenient — note going in that (a)-(c)
are RED for the wire reason above, not a missing fix, so a mutant run there needs the same framing
`G-ABSCAP`'s own mutant-pass question will need once `D-40` lands. Everything else waits on the operator
landing `D-40`'s diff to `docs/07-APP-API.md` §4.
