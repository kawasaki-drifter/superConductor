# REPORT — builder, `24GROUND-P63` (G-ABSCAP-f / G-ABSSCO-f, leading-clause combined control)

## What I built

Gated RED at r323 (`1f4f9caad`). Two gates waited:

- `gates/grounding-absence-cap`: `TestGABSCAPf_SelfReferenceInUnrelatedClauseStillMeasures`
- `gates/grounding-absence-scope`: `TestGABSSCOf_SelfReferenceInUnrelatedClauseStillMeasures`

Both RED for "the door did not serve the claim" — the fixture didn't exist — and, once wired, would
still have wrongly capped under the prior whole-claim containment check.

**Fixture wiring** (`cmd/scd/verbs_gate.go`): appended the ninth and tenth sentences to
`fixtureCorpus[1]` (`fixture-known-2`).Text, verbatim against both CONTRACTs' §2 amendment text and
the gates' own test constants (`artifactRefInUnrelatedClause`, `scopeArtifactInUnrelatedClause`); added
the matching two claims (self-cited `fixture-known-2`, `Class: "measured"`) to the existing
`absencecap`/`absencescope` scripted-model branches.

**The fix** (`cmd/scd/attribute.go`, `assertsAbsence`): per the finding row's own named fix shape and
both CONTRACTs' §3 (f) rows, axis 2 (`absenceSelfReferenceMarkers` / `absenceScopeNounRE`) is now
checked against the SAME CLAUSE as axis 1 (the matched absence verb phrase), not the claim's whole
text. New helpers `absenceClauses` (splits on `,`/`;`) and `clauseAssertsAbsence` (the prior two-axis
check, run per clause); `assertsAbsence` itself now just iterates clauses and returns true iff any one
clause satisfies both axes together. A claim with no comma/semicolon (every existing (a)-(d) fixture in
both units) yields exactly one clause — its own full text — so this is a no-op on all previously-gated
behaviour.

## Gates' state

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSCAP ./gates/grounding-absence-cap/...
--- PASS: TestGABSCAPa_PassiveNoXIsMentionedIsCapped
--- PASS: TestGABSCAPb_BareNegationIsNotMentionedIsCapped
--- PASS: TestGABSCAPc_ExistentialNoMentionOfIsCapped
--- PASS: TestGABSCAPd_ArtifactReferencedAbsenceStillMeasures
--- PASS: TestGABSCAPf_SelfReferenceInUnrelatedClauseStillMeasures
PASS

$ CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGABSSCO ./gates/grounding-absence-scope/...
--- PASS: TestGABSSCOa_DemonstrativeDeterminerIsCapped
--- PASS: TestGABSSCOb_SynonymNounIsCapped
--- PASS: TestGABSSCOc_QualifierVariantIsCapped
--- PASS: TestGABSSCOd_ArtifactReferencedAbsenceStillMeasures
--- PASS: TestGABSSCOf_SelfReferenceInUnrelatedClauseStillMeasures
PASS
```

Re-ran the four sibling units r323 named (they share `fixture-known-2`/`assertsAbsence` surface) to
confirm no regression — all green, unaffected:

```
go test -tags gate -count=1 ./gates/grounding-frame-class/...     ok
go test -tags gate -count=1 ./gates/grounding-projection/...       ok
go test -tags gate -count=1 ./gates/grounding-veto-coverage/...    ok
go test -tags gate -count=1 ./gates/provenance-class-closure/...   ok
```

## Commands run (commit discipline, both before and after the commit)

```
CGO_ENABLED=1 go build ./...                                          clean
gofmt -l cmd/scd/attribute.go cmd/scd/verbs_gate.go                    clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```

`OPEN-FINDINGS.md`'s `24GROUND-P63` row: backed up to a repo-root scratch file (`/tmp` refused by this
sandbox), appended a builder note (not closing the row — not my call to accept), line count unchanged
(486 before, 486 after), scratch file removed, `citations.sh --check` re-run clean.

Commit: `a3c2fde5a` — `BUILDER: green 24GROUND-P63 (G-ABSCAP-f/G-ABSSCO-f, clause-scoped assertsAbsence)`.
Did not stage `ops/conductor/DIGEST-20261014.md` — pre-existing dirt the finding row's own text already
names, not this round's work.

## HOLES

- **The other two clause arrangements `24GROUND-P63`'s own row names are still open.** Both CONTRACTs'
  §4 name them explicitly as residuals: (i) self-reference TRAILING ("…, unlike the rest of the
  documents provided."), (ii) self-reference in an independent preceding clause ("This corpus includes
  a service manual; the installation guide does not mention a warranty period."). My clause-splitting
  fix is NOT special-cased to "leading clause" — it splits on every comma/semicolon and checks each
  clause independently, so by construction it should already handle (i) and (ii) correctly (the
  self-reference clause and the absence-verb clause are still different clauses in both). I did not add
  gates or fixtures for these two shapes — that's reviewer-lane authoring, and the CONTRACTs' own §4
  text frames them as not-yet-gated, not as mine to add. Worth flagging: if the reviewer gates them next
  and they pass immediately with no further builder change, that's this round's fix generalizing beyond
  what it was asked to cover, not a coincidence — the mechanism is clause-identity, not clause-position.
- **Semicolon/comma is a syntactic proxy for "clause," not a real parse.** A self-reference phrase and
  an absence verb sharing one comma-bounded span that ISN'T actually the same clause (e.g. a
  comma-separated appositive) could still false-positive-join under this fix. No such case is in either
  CONTRACT's fixture set, and I didn't invent one to test against — flagging the limitation rather than
  building out a sentence parser nothing in the frozen CONTRACTs asks for.
- **§5 of both CONTRACTs' real-entailer gap stays open** — unchanged by this round, not touched.

## Where the CONTRACTs might be wrong

Nothing — I did not find a reason to question either CONTRACT's §3 (f) row or its fixture text this
round.
