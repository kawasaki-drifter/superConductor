# TODO — builder, `24GROUND-P63` (G-ABSCAP-f / G-ABSSCO-f, leading-clause combined control)

Gated RED at r323 (`1f4f9caad`). Two new fixture claims wait:

- `gates/grounding-absence-cap`: `TestGABSCAPf_SelfReferenceInUnrelatedClauseStillMeasures`
- `gates/grounding-absence-scope`: `TestGABSSCOf_SelfReferenceInUnrelatedClauseStillMeasures`

Both RED today for the same reason: "HARNESS BROKEN (or not yet built) — the door did not serve the
claim" — the fixture sentence doesn't exist in `cmd/scd/verbs_gate.go` yet, and even once served,
`assertsAbsence` (`cmd/scd/attribute.go`) would still wrongly cap both under the current whole-claim
containment check.

## Plan

1. **Fixture wiring** (`cmd/scd/verbs_gate.go`), no mechanism change:
   - Append the ninth sentence to `fixtureCorpus[1]` (`fixture-known-2`).Text: *"Among the documents
     provided, the appliance's installation guide does not mention a warranty period."*
   - Append the tenth (and last) sentence right after it: *"Among these documents, the appliance's
     warranty card does not mention a service hotline."*
   - Add the two claims (self-cited `fixture-known-2`, `Class: "measured"`) to the existing
     `absencecap`/`absencescope` branches, matching the test consts
     (`artifactRefInUnrelatedClause`, `scopeArtifactInUnrelatedClause`) verbatim.

2. **The actual fix** (`cmd/scd/attribute.go`, `assertsAbsence`): axis 2 (`absenceSelfReferenceMarkers` /
   `absenceScopeNounRE`) is currently checked over the WHOLE claim string. Per the finding row's own
   named fix shape and both CONTRACTs' §3 (f) rows: scope the axis-2 check to the SAME CLAUSE the
   matched absence verb (axis 1) governs, comma/semicolon-bounded, not the claim's full text.
   - Split the claim on `,`/`;` into clauses.
   - For each clause independently: check axis 1 (absence verb shape) AND axis 2 (self-reference) on
     THAT clause's text only.
   - `assertsAbsence` returns true iff some clause satisfies both axes together.
   - Must not change behaviour on any existing single-clause fixture (a)-(d) in either unit — those have
     no comma, so clause-splitting is a no-op for them.

3. Run both units' tests, confirm green, confirm (a)-(d) unaffected (same pass/fail shape as before).

4. Full commit-discipline checks (build, citations, lineage, TestG09, tripwire) before committing.

5. Stop and write `REPORT-24GROUND-P63.md` — green gates wait for the reviewer's mutant pass, no
   self-declaration of done per docs/03.

## HOLES

None yet identified — the CONTRACT and finding row fully specify the fix shape; no operator question.
