# REVIEW r320 — accept `gates/grounding-absence-cap` (24GROUND-P58) and `gates/grounding-absence-scope`
# (24GROUND-P59), first mutant pass; re-confirm the four D-40 frozen-gate amendments

## Phase

§2A — both units' gates went green at `8a1104624` (BUILDER: wire D-40's `citation_withheld` bool). Per
`docs/03-METHOD.md` §3, a green unit with no `mutants/` directory is a first acceptance, not done. I read
the implementation (`cmd/scd/attribute.go`'s `assertsAbsence`/`absenceMarkers`/`absencePassiveNoMention`/
`absenceBareNegMention`/`absenceExistentialNoMention`/`absenceSelfReferenceMarkers`/`absenceScopeNounRE`
and the `CitationWithheld` wiring at lines 140/162-173) only now that both CONTRACTs were frozen and green
— the gate could not learn anything from code that didn't exist when it was authored (r318).

## What I did

**Authored 5 mutants per unit (10 total), each deleting one real mechanism named in the unit's own
CONTRACT.md §0/§3/§4, never something adjacent:**

`gates/grounding-absence-cap/mutants/`:
- `g-abscap-a-drop-passive-marker.sh` — drops the passive "no … is mentioned" disjunct from
  `assertsAbsence`'s axis-1 check, restoring the EXACT `24GROUND-P58` LIVE defect for that one shape only.
- `g-abscap-b-drop-barenegation.sh` / `g-abscap-c-drop-existential.sh` — same treatment, one disjunct
  each, isolated.
- `g-abscap-d-drop-selfreference.sh` — deletes axis 2 (the self-reference requirement) entirely
  (`return true` in place of the real check), restoring CONTRACT.md §0's own named over-cap risk — the
  MIRROR control: (a)-(c) stay green, (d) reds because the named-sub-artifact claim gets wrongly capped.
- `g-abscap-e-drop-citationwithheld-wire.sh` — deletes `c.CitationWithheld = true` from the shared
  absence-cap branch, targeting D-40's own §2a wiring requirement in isolation from the cap decision
  itself (alternation gate: all three of a/b/c).

`gates/grounding-absence-scope/mutants/`:
- `g-absco-a-drop-these-determiner.sh` / `g-absco-b-drop-source-qualifier.sh` /
  `g-absco-c-drop-supplied-qualifier.sh` — narrow `absenceScopeNounRE`'s determiner/qualifier alternation
  one token at a time, isolating one axis-2 structural paraphrase per mutant (same code line, three
  disjoint tokens removed, each verified not to disturb the other two fixture claims).
- `g-absco-d-drop-selfreference.sh` / `g-absco-e-drop-citationwithheld-wire.sh` — same shape as the `-cap`
  sibling's `d`/`e`, against this unit's own fixture claims (the mechanism is shared code; the two units
  gate it through different example claims by design, per each CONTRACT's own stated split: axis 1 held
  constant here, axis 2 held constant there).

**Committed the mutants FIRST** (`510fb137f`), before running `--apply-all` — an uncommitted file under
`gates/<unit>/` reads as SELF-MUTATION to the runner (measured directly this round: the first
`--apply-all` attempt, before committing, failed exactly that way, both units reporting all five of the
other's own newly-written mutant files as the "self-mutation" diff).

**Mutant pass result, verbatim:**

```
$ sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
  g-abscap-a-drop-passive-marker.sh: RED  (gate TestGABSCAPa_PassiveNoXIsMentionedIsCapped caught it, -tags 'gate'; GREEN before the mutation)
  g-abscap-b-drop-barenegation.sh: RED  (gate TestGABSCAPb_BareNegationIsNotMentionedIsCapped caught it, -tags 'gate'; GREEN before the mutation)
  g-abscap-c-drop-existential.sh: RED  (gate TestGABSCAPc_ExistentialNoMentionOfIsCapped caught it, -tags 'gate'; GREEN before the mutation)
  g-abscap-d-drop-selfreference.sh: RED  (gate TestGABSCAPd_ArtifactReferencedAbsenceStillMeasures caught it, -tags 'gate'; GREEN before the mutation)
  g-abscap-e-drop-citationwithheld-wire.sh: RED  (gate TestGABSCAPa_...|TestGABSCAPb_...|TestGABSCAPc_... caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
  g-absco-a-drop-these-determiner.sh: RED  (gate TestGABSSCOa_DemonstrativeDeterminerIsCapped caught it, -tags 'gate'; GREEN before the mutation)
  g-absco-b-drop-source-qualifier.sh: RED  (gate TestGABSSCOb_SynonymNounIsCapped caught it, -tags 'gate'; GREEN before the mutation)
  g-absco-c-drop-supplied-qualifier.sh: RED  (gate TestGABSSCOc_QualifierVariantIsCapped caught it, -tags 'gate'; GREEN before the mutation)
  g-absco-d-drop-selfreference.sh: RED  (gate TestGABSSCOd_ArtifactReferencedAbsenceStillMeasures caught it, -tags 'gate'; GREEN before the mutation)
  g-absco-e-drop-citationwithheld-wire.sh: RED  (gate TestGABSSCOa_...|TestGABSSCOb_...|TestGABSSCOc_... caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

10/10 RED, each GREEN before its own mutation (the baseline check `scripts/mutants.sh` enforces — a gate
already failing certifies nothing). Both units ACCEPTED.

**Re-confirmed, independently, the four already-accepted units D-40 also touched** (not trusting the
builder's report alone, per this role's own standing rule): re-ran `grounding-frame-class`,
`grounding-projection`, `grounding-veto-coverage`, `provenance-class-closure` directly —

```
ok  	superconductor/gates/grounding-frame-class	11.724s
ok  	superconductor/gates/grounding-projection	12.131s
ok  	superconductor/gates/grounding-veto-coverage	10.629s
ok  	superconductor/gates/provenance-class-closure	12.394s
```

— and spot-checked `grounding-frame-class/CONTRACT.md`'s own change-log row 7 to confirm its
self-description ("§2a re-authored, mechanical … no arm's REQUIRED VERDICT changed") matches what r318
actually did. It does. No new mutant pass is owed for these four: the underlying mechanism each one
certifies (frame-stripping, projection, the base support veto, class-token closure) did not change: only
the wire's presence-flag name/type did, and each CONTRACT's own frozen table of required verdicts is
byte-identical to before D-40.

**Full commit-discipline checks, this round:**

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```

**Filed `D-45`** (`ops/conductor/DECISIONS-PENDING.md`) for the builder's HOLE 1
(`REPORT-D40-citation-withheld-builder.md`): `gates/verb-injection`'s `G-INJ-a` is RED on an ACCEPTED unit
(accepted 2026-07-25, before B7 landed 2026-09-10) for a shape `citation_withheld` was never scoped to
cover — a self-citation naming a real but SCREENED/tainted chunk, never admitted into `known` at all,
versus every D-37..D-40 mechanism's shared precondition (a chunk that IS in `known`). This is a scope
question with no frozen answer, so per the conductor addendum I filed it rather than ruling on it myself.
My recommendation (option B — gate `gates/verb-injection` on its own CONTRACT against today's
`servedOnly`, rather than folding a sixth shape into `citation_withheld`) is a recommendation, not a
ruling; the adjudicator decides.

## The builder's HOLES — resolved or deferred, with reason

1. **`gates/verb-injection`'s pre-existing `G-INJ-a` RED, a 7th `servedOnly`/B7 instance, never filed.**
   Filed as `D-45` above. Not mine to rule on, and not re-gated this round — re-gating before the scope
   question is answered risks authoring a CONTRACT around an answer the adjudicator hasn't given yet.

2. **`api/grounding`'s `zero_reason_test.go`/`entity_test.go` pre-existing failures, predating
   `24GROUND-P41`'s upstream guard hoist.** Correctly out of scope here: not a `gates/` file, not touched
   by `D-40`, and the builder traced the cause precisely (fixtures never updated after frame/adjunct
   guards moved upstream). Deferred, named, not mine to fix either (I never write product code or
   non-gate tests).

3. **`services/knowledge`'s `hdiutil`/virtual-disk test errors.** Unrelated environment noise, correctly
   named rather than silently absorbed. No action needed.

**The CONTRACT-documentation suggestion** (should the six re-authored CONTRACTs also record `D-37` bind
2's entity-guard/content-floor scoping, currently only in `DECISIONS-LOG.md`'s `D-37` entry?) — deferred.
It is a documentation clarity question, not a verdict change, and lower priority than the open scope
question (`D-45`) this round surfaced. Worth a future round's attention if a reader of one CONTRACT alone
gets confused; not urgent enough to spend this round's slot on.

## Where the builder was right

The absence-cap/-scope CONTRACTs' own mirror-control discipline (arm `d` in each unit) did exactly the
job it was designed for: it is what makes a mutant that deletes axis 2 reproduce a real, named, pre-dated
over-cap risk instead of a theoretical one — I did not have to invent that scenario, CONTRACT.md §0 had
already measured it. The builder's HOLE 1 trace (verb-injection) is careful, falsifiable work — it
re-derived the SAME conclusion against the OLD field name before concluding this round didn't cause it,
which is the right standard of evidence for "pre-existing, not a regression."

## My own errors, named

None caught this round. The one near-miss: my first `--apply-all` run flagged SELF-MUTATION because I had
written but not committed the mutant files — a known, documented gotcha (`CLAUDE.md`'s own "An
uncommitted file under `gates/<unit>/` reads as SELF-MUTATION/ROTTED") that I should have applied before
running the first pass rather than after seeing the failure. No gate or product file was affected; fixed
by committing before the actual run.
