# REVIEW r353 — `24GROUND-P66` amendment #7: close the fronted/semicolon residual (arc slot 2)

## Phase

§2 case **C**: the newest two units (`gates/report-scoped-wire`, `gates/artefact-manifest-wrap`) were
both already built AND accepted (r352, r349) — no acceptance debt, zero units RED-and-waiting-for-builder.
Per the arc-slot-2 addendum ("keep the builder fed"), authored the next gate.

## Which finding, and why

`OPEN-FINDINGS` severity rule: HIGH before MED before LOW, among ACTIONABLE work. The standing HIGH row
driving this whole campaign, `24GROUND-P53`, has no mechanically-specified next step this round — its own
row and the operator's addenda (`ops/24GROUND-P41-LIVE-evidence/P48-record-after-GFCB.md`) record that the
remaining 27 record-set refusals ("may"/"can"/"could" frames, adjunct-scope rows) have **no syntactic
discriminator found yet** for several of them ("not attempted this round" repeated across multiple prior
rounds) — not a gate waiting to be written, a research question waiting to be answered. By contrast,
`24GROUND-P66` (MED) has a precisely named, bounded residual — prover pass 226's own finding, confirmed by
`REVIEW-r351`'s acceptance note: *"the builder's own named residual (a fronted or semicolon-separated
self-reference clause on the impersonal branch, the direct mirror of (g)/(h)/(i)) is predicted but not
measured, and is not gated this round."* This is the highest-severity work that is actually actionable
this round without first resolving an open research question, so it is what I gated.

## Read first, not guessed at

`cmd/scd/attribute.go:353-400` (`assertsAbsence`, `impersonalClauseAssertsSelfSilence`,
`impersonalGovernedObject`, `absenceClauses`) and both CONTRACT.md §3 tables (`G-ABSCAP-g/-h/-i` and
`-n/-o/-p/-q`), in full, before writing anything.

**Traced by hand first, then measured, never the other way round.** `impersonalClauseAssertsSelfSilence`
calls `impersonalGovernedObject(clause)` on the ONE clause `absenceClauses` (splits on `,`/`;` only)
handed it; when that call returns a non-empty object, the function returns
`clauseHasSelfReference(obj)` and NEVER consults the claim-wide `claimHasSelfReference` flag — the
early-return branch for that flag exists only for the EMPTY-object case. Since `impersonalGovernedObject`
only ever reads text within the SAME clause the absence verb matched, moving an unrelated self-reference
clause before it (fronted) or joining it with a semicolon instead of a comma cannot change what that one
clause's own governed object says — the governed-object text is identical in all three layouts (trailing,
fronted, semicolon). This predicts amendment #6's mechanism already covers the residual by construction,
the same shape amendment #3's (i)/(j) and amendment #5's (l)/(m) measured for the active-transitive branch.

## Measured, not assumed, before writing any fixture row

Disposable in-package probe (`cmd/scd` package `main`, a `_test.go` file calling `assertsAbsence`
directly, deleted before any commit; `git status --short` clean before and after each probe):

```
abscap-r-fronted:          assertsAbsence("Looking at the documents provided, no warranty period is
                           mentioned in the installation guide.") = false (want false)
abscap-s-semicolon:        assertsAbsence("This includes the documents provided; a service hotline is
                           not mentioned in the warranty card.") = false (want false)
absscope-p-fronted:        assertsAbsence("Looking at these documents, no service hotline is mentioned
                           in the warranty card.") = false (want false)
absscope-q-semicolon:      assertsAbsence("This includes these documents; a service hotline is not
                           mentioned in the warranty card.") = false (want false)
control-fronted-corpus:    assertsAbsence("Looking at the documents provided, no successor to the
                           appliance is mentioned.") = true (want true)
control-semicolon-corpus:  assertsAbsence("This includes the documents provided; no successor to the
                           appliance is mentioned.") = true (want true)
control-fronted-scope:     assertsAbsence("Looking at these documents, no successor to the appliance is
                           mentioned.") = true (want true)
control-semicolon-scope:   assertsAbsence("This includes these documents; no successor to the appliance
                           is mentioned.") = true (want true)
```

All eight predictions confirmed. The four over-cap-mirror rows measure correctly (not wrongly capped); the
four controls (no named sub-artifact) confirm this amendment does not weaken (g)/(h)/(i)'s own under-cap
protection.

## What was added

- `cmd/scd/verbs_gate.go`: four new sentences appended to the shared `fixture-known-2` chunk (G-ABSCAP-r,
  G-ABSCAP-s, G-ABSSCO-p, G-ABSSCO-q); four new `proposedClaim` entries in the `absencecap`/`absencescope`
  doors.
- `gates/grounding-absence-cap/g_abscap_test.go`: `TestGABSCAPr`/`TestGABSCAPs`, reusing the existing
  `assertImpersonalArtifactMeasures` helper.
- `gates/grounding-absence-scope/g_absscope_test.go`: `TestGABSSCOp`/`TestGABSSCOq`, same helper.
- Both `CONTRACT.md`s: §3 rows, §4 updated from "open" to "closed", §6 change-log entry #7.
- **No product code touched.** The mechanism amendment #6 already built covers this residual; that is
  the finding of this round, not a gap to close with a fix.

## Mutant — re-pointed, not re-authored

Same discipline amendment #5 used for (k)'s own file (widened to `k|l|m`): `g-abscap-n-drop-impersonal-
referent.sh` and `g-absco-n-drop-impersonal-referent.sh` revert
`impersonalClauseAssertsSelfSilence`'s governed-object return to the claim-wide, referent-blind one — the
SAME line both the trailing (n)-(q) and the new fronted/semicolon (r)/(s) rows exercise, since none of
them changes which branch of the function runs. Widened each `.gate` file to include the new test names
rather than authoring a fresh mutant.

## Mutant pass — verbatim

```
sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
```
```
  g-abscap-a-drop-passive-marker.sh: RED  (...)
  g-abscap-b-drop-barenegation.sh: RED  (...)
  g-abscap-c-drop-existential.sh: RED  (...)
  g-abscap-d-drop-selfreference.sh: RED  (...)
  g-abscap-e-drop-citationwithheld-wire.sh: RED  (...)
  g-abscap-f-collapse-clause-split.sh: RED  (...)
  g-abscap-g-revert-impersonal-clause-scope.sh: RED  (...)
  g-abscap-h-revert-impersonal-clause-scope.sh: RED  (...)
  g-abscap-i-revert-impersonal-clause-scope.sh: RED  (...)
  g-abscap-j-collapse-both-guards.sh: RED  (...)
  g-abscap-k-collapse-subject-scope.sh: RED  (...)
  g-abscap-n-drop-impersonal-referent.sh: RED  (gate TestGABSCAPn_...|...|TestGABSCAPr_...|TestGABSCAPs_... caught it; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```
```
sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
```
```
  g-absco-a .. g-absco-m: RED (unchanged siblings)
  g-absco-n-drop-impersonal-referent.sh: RED  (gate TestGABSSCOn_...|...|TestGABSSCOp_...|TestGABSSCOq_... caught it; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

11/11 RED in each unit. `git status --porcelain` clean after both sweeps (committed first, per the
"commit gate edits before `mutants.sh`" discipline — see "my own error" below).

## Sibling regression

```
go test -tags gate -count=1 -v ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...
```
Every test in both units green, including all pre-existing (a)-(q)/(a)-(o) rows — no regression from the
new fixture sentences appended to the shared chunk.

```
go test -tags gate -p 1 -parallel 1 \
  ./gates/ask-dispatch/... ./gates/verb-injection/... ./gates/L3.7/... \
  ./gates/verbs-substance/... ./gates/report-scoped-retrieval/... ./gates/report-scoped-wire/...
```
All `ok`.

Integrity: `CGO_ENABLED=1 go build ./...` clean; `sh scripts/citations.sh --check` → `violations=0`;
`sh scripts/lineage.sh --check` → `violations=0`; `TestG09` → `ok`; `just tripwire` → deterministic subset
GREEN (run in the foreground via Monitor, to completion).

Commits: `1be4fee26` (gates/fixture/mutants), `fdde2b82a` (CONTRACT documentation).

## My own error, named

Ran `sh scripts/mutants.sh --apply-all gates/grounding-absence-cap` once with the new gate/fixture/mutant
edits still UNCOMMITTED. The runner correctly detected this as SELF-MUTATION on every one of the eleven
pre-existing mutants (each mutant's own `git status` showed my dirty `g_abscap_test.go` and the two
re-pointed mutant files as "modified by the mutation," which they weren't — they were already dirty before
the sweep started) and failed the whole pass without touching product code (confirmed: `go build ./...`
clean, `attribute.go`'s governed-object line count unchanged, immediately after). No damage, but it cost a
run and is exactly the hazard `ops/conductor/ADDENDUM.md` names for a different tree under a different
name ("commit your own `gates/` edits BEFORE running any `mutants.sh --apply*`") — it generalizes to this
tree too and I should have committed first on the first attempt, not the second.

## The builder's HOLES

None this round — no builder round preceded this one in this arc slot (the two most recent units were
both already accepted). Nothing to resolve or defer.

## Anything the builder was right about

Not applicable this round (no builder report to assess) — but worth recording: the mechanism amendment #6
itself built (`impersonalClauseAssertsSelfSilence`, reading only the matched clause's own governed object)
turned out to generalize across all three delimiter/order arrangements without any further code change,
exactly as the builder's commit message predicted when it named the residual rather than claiming the fix
was complete. Naming a residual honestly, even when (as measured here) it turns out to already be covered,
is the discipline that let this round close it in one pass instead of guessing.

## Disposition

`24GROUND-P66` amendment #7 ACCEPTED in the same round it was authored (measured GREEN at authoring, no
builder round needed — same posture as amendments #3 and #5). `OPEN-FINDINGS` row `24GROUND-P66` CLOSED:
every arrangement amendment #6's own §4 note named (trailing, fronted, semicolon) is now gated across both
`gates/grounding-absence-cap` and `gates/grounding-absence-scope`. `24GROUND-P53` (HIGH, the umbrella
over-refusal finding) stays OPEN — this closes one sub-mechanism's own residual, not the record-set bar.
