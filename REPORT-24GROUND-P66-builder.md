# REPORT `24GROUND-P66` — builder: green `G-ABSCAP-n/o/p/q` + `G-ABSSCO-n/o` (impersonal-branch over-cap mirror)

## What I built

`REVIEW r346` (`c772397f2`) gated `gates/grounding-absence-cap` amendment #6 (`G-ABSCAP-n/o/p/q`) and
`gates/grounding-absence-scope` amendment #6 (`G-ABSSCO-n/o`), RED by construction. The finding
(`24GROUND-P66`): `assertsAbsence`'s impersonal branch (passive/bare-negation/existential absence verbs)
checks self-reference claim-wide (`claimHasSelfReference`, OR-ed over every clause) with no
referent-awareness at all — unlike the active-transitive branch, whose `activeTransitiveSubject` scopes
the check to the clause the matched verb actually governs. So a genuinely-backed, named-sub-artifact
absence phrased impersonally ("No warranty period is mentioned in the installation guide, which is one
of the documents provided.") was wrongly capped to `ungrounded` by an unrelated trailing self-reference
phrase, even though the absence is plainly predicated of the installation guide, not the corpus's own
silence.

Mechanism (builder latitude — `CONTRACT.md` §4/§6 froze no mechanism): I gave the impersonal branch the
same referent-scoping the active-transitive branch already has, mirrored rather than re-derived.

- `impersonalGovernedObject(clause)` (`cmd/scd/attribute.go`) returns the text following whichever
  impersonal absence construction matched in `clause` — the passive/existential mirror of
  `activeTransitiveSubject`'s subject-side cut. For `"No warranty period is mentioned in the
  installation guide"` this is `" in the installation guide"`.
- `impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference)` replaces the old
  `if claimHasSelfReference { return true }` arm: if the governed text, trimmed of trailing
  punctuation, is non-empty, the clause names its own referent, and the claim-wide self-reference
  question is irrelevant — the clause caps only if THAT referent itself is a self-reference
  (`clauseHasSelfReference(obj)`), exactly as (a)/(b)/(c) still require (their governed text is `" in
  the provided corpus."` etc., which IS a self-reference, so they stay capped). If the governed text is
  empty (nothing follows the verb in that clause — the clause's own self-reference, if any, was split
  into a *different* clause, e.g. "No successor to the appliance is mentioned, according to the
  documents provided."), there is no competing referent to rule out, so it falls back to the
  pre-existing claim-wide check — this is what keeps (g)/(h)/(i) (amendments #2/#3's own under-cap
  fixtures) capped.

Four callers were not touched — `assertsAbsence`'s own signature and call site (`attribute.go:175`) are
unchanged; this is additive inside the impersonal `case` arm only.

## Gates' state

```
go test -tags gate -run 'TestGABSCAP|TestGABSSCO' -v -p 1 -parallel 1 \
  ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...
```
All 16 `G-ABSCAP` rows (a)-(q) PASS, all 14 `G-ABSSCO` rows (a)-(o) PASS — including every pre-existing
row (a)-(m)/(a)-(m), unmodified, re-verified green (no regression on the five prior amendments' own
fixtures).

Sibling regression, all green:
```
go test -tags gate -p 1 -parallel 1 \
  ./gates/grounding-frame-clause-boundary/... ./gates/grounding-frame-precision/... \
  ./gates/grounding-frame-class/... ./gates/grounding-frame-position/... \
  ./gates/grounding-frame-punctuation/... ./gates/grounding-fronted-redundancy/... \
  ./gates/grounding-coordinated-disjunct/... ./gates/grounding-projection/... \
  ./gates/verb-injection/... ./gates/verbs-substance/...
```

Integrity checks, all clean:
- `CGO_ENABLED=1 go build ./...` — clean.
- `sh scripts/citations.sh --check` → `violations=0`.
- `sh scripts/lineage.sh --check` → `violations=0`.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`.
- `just tripwire` → deterministic subset GREEN.

Commit: `a6744b890`.

## Mutant debt

Owed at acceptance — both units were RED at HEAD before this round, so neither could carry a mutant yet
(`CONTRACT.md`'s own posture for a newly-greened unit, same as every prior amendment). This is the
reviewer's next step.

## HOLES

None new beyond what both CONTRACTs' own §6 amendment-#6 rows already named as residual: only the
trailing-self-reference layout is gated on the impersonal branch (the four/two new rows); a FRONTED or
SEMICOLON-SEPARATED self-reference clause on the impersonal branch (the direct mirror of (g)/(h)/(i), but
on an impersonal rather than active-transitive absence verb) is not exercised by any row in either unit.
I did not add a fixture for it since no gate asked for one — naming it here in case the reviewer wants a
seventh amendment. By construction of the fix, I'd expect it to behave correctly already (the governed-
object extraction doesn't care which delimiter, if any, separates the impersonal clause from a split-off
self-reference — it only looks at what follows the verb within the SAME clause), but that is a prediction
about an un-run case, not a measurement, and per this unit's own authoring standard I'm not asserting it
without a red mutant or a fixture run.

## Anything I think is wrong in the gate/contract

Nothing. Both CONTRACTs' own §6 sections were explicit that no mechanism was frozen, which gave room to
mirror the existing `activeTransitiveSubject` pattern rather than add a sixth punctuation/word-anchored
patch — consistent with the finding's own suggested fix-shape and with amendment #4's prior lesson
("re-derive from CONTRACT.md §0's own two-sentence property statement rather than add a fourth
punctuation-shaped patch").
