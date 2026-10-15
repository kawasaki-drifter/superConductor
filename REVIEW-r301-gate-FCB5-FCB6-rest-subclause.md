# REVIEW r301 — gate `24GROUND-P53` group A (`gates/grounding-frame-clause-boundary` amendment, `FCB-5`/`FCB-6`)

## 0. Orientation

Picked up mid-flight: `git status` at session start showed `gates/grounding-frame-clause-boundary/CONTRACT.md`
and its test file already modified, uncommitted, with the §0c amendment text and the new
`TestGroundingFrameClauseBoundaryRestSubclause` test function already written — the prior reviewer context
ended before committing. Re-verified everything in that diff before trusting it (§3's own rule: your word is
not the pass, and that holds even for a draft you inherit, not just one you write fresh).

## 1. What was already authored (verified, not re-derived)

`CONTRACT.md` §0c frames the finding: `24GROUND-P53-ROWS` group A ("frame guard: operator governs a
different clause or phrase") is 13 of the 38 still-refused supported claims. `frameClauseOverlapsClaim`
tests a trailing operator's clause (`rest`) against a claim as ONE undivided span, even when `rest` itself
carries a LATER comma bounding a further, unrelated sub-clause — so a claim stating only `rest`'s later
sub-clause wrongly inherits an operator that hedges only `rest`'s earlier sub-clause. This is `FCB-1`'s own
property, one level deeper inside `rest` — CONTRACT §5 residual 2 had already named the shape as
unmeasured; this amendment measures it live.

Two new arms, in a **separate test function** (`TestGroundingFrameClauseBoundaryRestSubclause`) because
unlike `FCB-1`–`FCB-4`, this amendment needs the real on-box entailer — the default lexical stub's own
coverage condition independently refuses the admit claim's wording for a reason unrelated to this unit's
mechanism:

- `G-FCB-rest-subclause-variants` (the finding) — claim states only `rest`'s later sub-clause, correctly
  omitting the earlier sub-clause's hedge. Must ADMIT.
- `G-FCB-ctl-rest-subclause-layout` (regression control) — the SAME hedge's own sub-clause stated flatly.
  Must stay REFUSED.

A second candidate fixture (the IISS procurement passage, `24GROUND-P53` admit-64) was measured and
correctly **dropped**: isolating the mechanism (`frameGuard` disabled, scratch probe) showed it is also
refused by `adjunctGuard`, a sibling unit's territory — a fix scoped to this unit's own mechanism could
never flip it to ADMIT, which would have made it an unrealizable row (the same mistake this CONTRACT's own
change-log #2 already caught once in `ctl_overclaim`). Correctly excluded rather than shipped and hoped for.

## 2. Independently re-verified before committing

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGroundingFrameClauseBoundary ./gates/grounding-frame-clause-boundary/
  TestGroundingFrameClauseBoundary:                    PASS (FCB-1-4, lexical default, unaffected)
  TestGroundingFrameClauseBoundaryRestSubclause:       FAIL — rest_subclause_variants: got REFUSED, want ADMITTED
                                                        (ctl_rest_subclause_layout correctly REFUSED)
```

Matches CONTRACT §3's own authoring measurement exactly: the finding is RED, the control is green, the
pre-existing lexical-only test function is untouched. `go build ./...`-equivalent compile already confirmed
by the test run itself (the new test imports `superconductor/services/entail` and the real backend
activation idiom copied byte-for-byte from `gates/grounding-coordinated-disjunct`, the same pattern already
accepted there).

No mutant is owed yet — `FCB-5`/`FCB-6` is RED by construction against existing code (an amendment to an
accepted unit, not a brand-new one), same posture as `FCB-3`/`FCB-4`'s own gate round (`REVIEW-r281`). The
mutants (CONTRACT §6 items 6-8) are owed at acceptance, after the builder fixes this.

## 3. Integrity checks

```
sh scripts/citations.sh --check   -> CENSUS: cited=454 resolving=449 declared=0 violations=0
sh scripts/lineage.sh --check     -> LINEAGE: files=426 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## 4. Housekeeping found alongside, committed separately (not this unit's content)

- `.wip-parked/record-fault-named-acts/` (3 files, uncommitted deletion already staged in the working
  tree at session start) — traced before accepting the deletion: this was an abandoned draft gate name for
  `24REC-P14`, superseded long ago by the actual shipped gate `gates/record-fault-destructive-route`
  (`REVIEW-r92`/`r94`, confirmed present and accepted). Not live work; removing stale debris outside
  `gates/`.
- `AUDIT-CONFORM-2026-10-14.md` — found sitting uncommitted and complete (eighteenth conformance pass, no
  new finding). Landed verbatim under its own auditor attribution, same precedent as `18979901b`'s own
  "found sitting uncommitted at the start of this session, preserved rather than left to rot" — not
  authored or altered by this round.
- `ops/conductor/DIGEST-20261013.md` — accumulated append-only rows from prior rounds' own automatic
  logging, carried along with whichever commit lands next; not hand-edited here.

## 5. What the prior (interrupted) reviewer context was right about

The dropped second fixture (admit-64) is the right call, caught before freezing rather than after: shipping
it would have produced an unrealizable owed mutant at acceptance, discovered only then. The real-backend
isolation work (§0c's own direct measurement with `frameGuard` disabled) is exactly the discipline this
arc's CONTRACT.md files have converged on — measured, not assumed, before writing a line of fixture.

## 6. My own errors, named

None to report this round — this was verification of inherited, already-correct work, not fresh authoring.
The one thing worth flagging against myself: I did not re-derive the §0c measurement from scratch (e.g. did
not independently re-run the `frameGuard`-disabled scratch probe myself) — I verified the OUTCOME (RED/PASS
as claimed) but trusted the prior session's account of the isolation process itself. That is a smaller claim
than "I measured this," and I am naming the gap rather than overstating it.

## Next

Hands to the builder: fix `frameClauseOverlapsClaim` to recurse on `rest`'s own later comma(s), scoping an
operator's overlap test to its own sub-clause rather than all of `rest`. CONTRACT §5 item 10 does not
prescribe the shape. Per "keep the builder fed," if the builder has nothing else queued, this is ready now.
