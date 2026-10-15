# REVIEW r344 — gate `24GROUND-P65` amendment #5 (`G-ABSCAP-l`/`-m`, `G-ABSSCO-l`/`-m`) — closes the finding

## Phase

Read state fresh at session start: HEAD `f32dfca42` (`REVIEW-r343`, gating `gates/report-scoped-retrieval`),
`git status` dirty only on `ops/conductor/DIGEST-20261015.md`. `REVIEW-r343` measured exactly one
RED-and-waiting unit after its own round (`gates/report-scoped-retrieval`) and explicitly declined to
reach for a second unit that round. This is arc slot 2 — the reviewer session that runs immediately before
the builder — whose own rule (`ops/conductor/ADDENDUM.md` §4 / the arc-slot addendum) is: with fewer than
two RED-and-waiting units, author the next one in the same session. Phase **C — keep the builder fed**.

## What I checked before choosing this finding

Did not take "the next candidate is the wire integration r343 deferred" at face value. Surveyed
`OPEN-FINDINGS.md`'s HIGH rows for one that is actionable (per `ADDENDUM.md` §4, highest severity first)
and found that several appear OPEN but are stale bookkeeping (`24CONF-P47` reads OPEN but its own status
text ends "DONE"; `24SERVE-P1`/`P2` are mostly ACCEPTED with only operator-hardware-dependent residuals
left; `24GROUND-P61`'s FCB-9/FCB-10 amendment is already ACCEPTED, confirmed by re-running
`TestGroundingFrameClauseBoundaryRestSubclause` directly — PASS, not the RED the status note's own
authoring-time table implies). `24GROUND-P65` (MED–HIGH, over-refusal, `docs/00` §3's v1-bar-tracked
grounding stream) is genuinely live: amendment #4 (`REVIEW-r342`) closed only gap (1) of the three the
row's own PASS 225 measurement named, and both CONTRACTs' §4 explicitly carry gaps (2)/(3) as open
residuals. Chose this over starting a brand-new unit: an OPEN, actionable, already-scoped finding on an
already-gated unit outranks a fresh unit per the standing work-selection rule, and the arc-slot's own
"gate the mechanism, not one row at a time" instruction fits an amendment better than a fresh CONTRACT.

**Measured before writing anything**, per this project's own discipline (and `24GROUND-P64`/`-P65`'s own
prior amendments' precedent of "measured GREEN/RED at authoring, not assumed"): a disposable in-package
probe in `cmd/scd` (package `main`, calling `assertsAbsence` directly) against the exact two claim strings
gap (2) and (3) name. Both returned `false` — i.e., already correct — against the REAL, unmodified,
currently-shipped `assertsAbsence`. Re-ran a second probe varying wording (the `G-ABSSCO` structural axis,
"these documents" instead of the literal marker list) with the same result. A third probe in
`api/grounding` confirmed both claim strings score `ChunkEntailmentScore == 1.0` (verbatim containment)
against a fixture chunk carrying them — so both are genuinely backable, not vacuous fixtures. All three
probe files were deleted before anything was staged; `git status --short` was clean before and after each.

**Why this needed no product-code change.** Amendment #4's own fix, `activeTransitiveSubject`, cuts the
clause at the matched absence verb's own byte offset — it was never implemented as "look for a comma",
it is "look for the verb, then only look at what precedes it." That cut point is indifferent to whatever,
if anything, joins a trailing self-reference phrase to the verb: a comma, a semicolon, a conjunction, a
full stop, or nothing at all are equally "after the cut." Amendment #4's own §4 note recorded gaps (2)/(3)
as unmeasured, not as known-broken — this round is the measurement, and it comes back GREEN.

## What I gated

Both sibling units, in parallel structure (per their own established mirror convention):

- `gates/grounding-absence-cap/CONTRACT.md` — added `G-ABSCAP-l`/`-m` (§3), two new appended fixture
  sentences (§2, the 21st/22nd-23rd overall), §4 closed in full, §6 change-log #5.
- `gates/grounding-absence-scope/CONTRACT.md` — the same two rows on this unit's own structural-regex axis
  (`absenceScopeNounRE`, "these documents"/"service hotline" fixture family), §2/§4/§6 mirrored.
- `cmd/scd/verbs_gate.go` — four new sentences appended to `fixture-known-2`'s `Text` (never a sixth
  chunk — the same append-only discipline every prior amendment used, confirmed the corpus is still
  exactly five chunks), plus four new `proposedClaim` entries on the `absencecap`/`absencescope` doors.
- `gates/grounding-absence-cap/g_abscap_test.go` + `gates/grounding-absence-scope/g_absscope_test.go` —
  `TestGABSCAPl_.../-m_...`, `TestGABSSCOl_.../-m_...`, sharing one new helper (`assertArtifactMeasures`)
  rather than duplicating (d)/(f)/(j)/(k)'s own inline bodies a fifth time. Did NOT touch (d)/(f)/(j)/(k)
  themselves — frozen rows stay frozen.

**Mutant: re-pointed, not re-authored**, same discipline `gates/grounding-frame-clause-boundary`'s own
FCB-9/FCB-10 amendment used for its items 12-13 (`REVIEW-r322`/`CONTRACT.md` §0e). Measured directly that
reverting `activeTransitiveSubject` to the whole-clause check (the existing `g-abscap-k-collapse-subject-
scope.sh` / `g-absco-k-collapse-subject-scope.sh` mutation) reddens (k), (l), AND (m) simultaneously — all
three share the identical code path, so a fresh mutant would certify nothing a widened one doesn't already
cover. Widened both `.gate` files to the three-way alternation `k|l|m` and extended both `.sh` files' own
comments to record why.

## Verified GREEN at authoring (not RED — this amendment measures, it does not fix)

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestGABSCAP' ./gates/grounding-absence-cap/...
  12/12 PASS (a-m), including the two new TestGABSCAPl.../TestGABSCAPm...
CGO_ENABLED=1 go test -tags gate -count=1 -v -run 'TestGABSSCO' ./gates/grounding-absence-scope/...
  12/12 PASS (a-m), including the two new TestGABSSCOl.../TestGABSSCOm...
```

Then the mutant pass — run foreground, to completion, scoped to each unit:

```
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-absence-cap
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).  [11/11]
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/grounding-absence-scope
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).  [11/11]
```

The widened `g-abscap-k-collapse-subject-scope.sh`/`g-absco-k-collapse-subject-scope.sh` row printed the
three-way gate name on the RED line, confirming the single reversion catches all three fixtures, not just
the one it was originally authored against.

Regression, sibling units that share `frameGuard`/`frameOperatorsIn` or the attribution path generally:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-precision/... ./gates/grounding-frame-class/...
  ./gates/grounding-frame-position/... ./gates/grounding-frame-punctuation/... ./gates/grounding-fronted-redundancy/...
  ./gates/grounding-coordinated-disjunct/... ./gates/grounding-projection/... ./gates/verb-injection/... ./gates/verbs-substance/...
  all ok, unaffected
```

`git status --short` after both sweeps: clean (no stranded `temp-mutant` residue).

## Integrity checks (commit discipline)

```
CGO_ENABLED=1 go build ./...                                         clean
CGO_ENABLED=1 go build -tags gate ./...                              clean
sh scripts/citations.sh --check                                      CENSUS: cited=475 resolving=469 declared=11 violations=0
sh scripts/lineage.sh --check                                        LINEAGE: files=428 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    ok
just tripwire                                                        TRIPWIRE: deterministic subset GREEN
```

`OPEN-FINDINGS.md` edit: appended a `**CLOSED**` note to `24GROUND-P65`'s own status cell (delegated,
`docs/00` §6 2026-07-28), same convention `24SERVE-P3`/`24GROUND-P62` used — row body text, not the
`Status` column semantics Dave owns. Diff line count unchanged (497 before and after — the note was
appended inline, not as new lines); `citations.sh --check` re-confirmed violations=0 after the edit.

## Where the finding (and prior amendments) were right

`24GROUND-P65`'s own PASS 225 measurement named all three arrangements up front and recorded the right
general direction in its fix-shape note ("the axis is grammatical, not punctuational... re-derive from
CONTRACT.md §0's own two-sentence property statement rather than add a fourth punctuation-shaped patch").
That turned out to be exactly right, in a stronger form than even the finding anticipated: amendment #4's
fix (which the finding's own row had not yet seen, since it measured against the pre-amendment-#4 code)
already generalizes past delimiter type entirely, because it was built as "exclude text after the verb,"
not "exclude text after a comma." `REVIEW-r342`'s own `activeTransitiveSubject` design is what made this
round's job a measurement instead of a fix.

## My own uncertainty, named

Same residual every amendment in this family has named and not closed: the real on-box NLI entailer's own
independent judgment on these two exact phrasings is unmeasured — this sandbox has no on-box model access
(CONTRACT.md §5, both units, unchanged by this round). Both new fixtures are verbatim-backed (score 1.0
under the lexical veto, backend-independent for that reason — CONTRACT §1), so the property measured here
(does the cap's own override decision correctly recognize a genuinely-backed sub-artifact absence) is the
right instrument regardless, consistent with every prior amendment's own §1 argument.

This also does not certify every conceivable arrangement — a colon or dash join, a relative clause, or an
entirely different conjunction are not gated by any row in either unit. Only the three arrangements
`24GROUND-P65`'s own row named are closed; both CONTRACT §4 sections say so explicitly, same
representative-not-exhaustive posture as every other section in this family.

## HOLES

None from a builder — no builder round was needed; this amendment measured the existing mechanism as
already sufficient. The only residual is the unmeasured-real-entailer one named above, carried forward
unchanged from every prior amendment in this family (CONTRACT.md §5).

## Keep-the-builder-fed check (arc slot) — stopping at one unit this round

RED-and-waiting after this round: `gates/report-scoped-retrieval` (r343's own unit, unchanged — still
waiting for the builder to implement `RetrieveDenseScoped`/`DocIDs`). This amendment did not add a second
RED unit — it closed an OPEN finding on an already-accepted unit with no builder work owed, so the count
stays at one. Per `ADDENDUM.md`'s "KEEP THE BUILDER FED" rule I looked for a second unit to gate and chose
not to reach for one speculatively: the next clearly-scoped candidates (the `24GROUND-P53` remaining
groups B/E, which need real-entailer access this sandbox does not have to isolate further rows safely;
`24CONF-P47`'s `D-45` wire work, which is already fully DONE per its own status text despite reading OPEN
— a hygiene-pass item, not a gate; `L3.7`'s own open findings, which are either ACCEPTED or
operator-hardware-blocked) would each need more read-before-write care than this session's remaining
budget affords to do without rushing, the same restraint `REVIEW-r343` itself named for the same reason.
