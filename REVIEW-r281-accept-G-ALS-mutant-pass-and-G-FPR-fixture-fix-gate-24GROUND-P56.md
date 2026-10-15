# REVIEW r281 — accept `gates/grounding-acronym-lead-scope` (`G-ALS`) mutant pass, resolve the `G-FPR`
amendment's builder HOLE, gate `24GROUND-P56` (`gates/grounding-frame-clause-boundary` amendment)

## 0. Orientation

Fresh session. Read per the reviewer prompt: `git log -8`, `docs/README.md`, the newest
`REVIEW-r280-*.md`, `ops/conductor/ADDENDUM.md` in full. Since r280, the builder landed two things:
`G-ALS` greened (`29079dc6c`, 24GROUND-P55) and the `G-FPR` amendment's `FPR-3`/`FPR-4` built with one
named HOLE (`d3fa1bcfe`). The prover's pass 214 traced both against the `24GROUND-P41` hoist structure
and found no drift. The operator's own replay addendum (`9c2e5ff2a`) recorded the live effect: 8 of 46
supported claims now admitted (was 7), 8 of 8 unsupported still refused.

Per §2 of the reviewer protocol, this was Phase A (ACCEPTANCE) for both units.

## 1. Accepted `gates/grounding-acronym-lead-scope` (`G-ALS`) — `24GROUND-P55` CLOSED

Builder's fix (`29079dc6c`) is the exact one-line precondition CONTRACT §0 measured: `leadNamesOwnAcronym`'s
call site gains `leadDenotesEntity(sentence[:i]) &&`, verbatim, no new discriminator.

Wrote the one owed mutant (CONTRACT §6 item 1, `gates/grounding-acronym-lead-scope/mutants/
g-als-revert-bound.sh`) — reverts the added precondition. Items 2-3 (sibling regressions) are re-run
checks, not mutations, per this arc's own established convention (confirmed against `REVIEW-r271`'s own
treatment of the identical item shape for `G-CLD`).

```
sh scripts/mutants.sh --apply-all gates/grounding-acronym-lead-scope
  g-als-revert-bound.sh: RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED.

go test -tags gate -count=1 ./gates/grounding-fronted-redundancy/... \
  ./gates/grounding-coordinated-disjunct/... ./gates/grounding-premise-construction/...
  -> ok, ok, ok
```

`24GROUND-P55` CLOSED (delegated) in `OPEN-FINDINGS.md`.

## 2. Resolved the `G-FPR` amendment's builder HOLE — fixture correction, then accepted the mutant pass

The builder's `TODO-grounding-frame-precision-amendment-builder.md` reported `GFPRreal` 11/11 green but
`GFPRlex` stuck at 10/11: `provided_admit`'s claim ("...is funded by the Police Grant...") used a synonym
("funded") never present in the chunk ("...is provided for by..."), tripping `sentenceBacksClaim`'s own,
unrelated, documented (`support.go:47`) lexical-coverage condition — not the frame-sense property `FPR-4`
states. The builder named three options and left the diff uncommitted-but-verified, per discipline.

**Took option 1** (fix the fixture, not the gate's scope): re-worded the claim to restate the chunk's own
words ("provided for by the Police Grant"), dropping only the elaborative "each year" — the same
drop-an-adjunct pattern every other admit row in this unit already uses. Measured before freezing: both
`GFPRlex` and `GFPRreal` now PASS 11/11. Recorded as CONTRACT change-log #3, with the reasoning for
choosing option 1 over options 2 (narrow the lex census) and 3 (accept an asymmetric pass) — narrowing or
accepting a partial would have been "weaken the gate to make it pass" with extra steps; the row was
measuring the wrong thing, and fixing what it measures is not weakening it.

Wrote the two owed mutants (CONTRACT §6 items 3-4): `gfpr-revert-future-provided-cases.sh` (deletes both
new switch cases) and `gfpr-widen-future-provided-unconditional.sh` (forces both to `return false`
unconditionally). Both anchor on a marker-delimited slice of the live file (`case "future":` through the
trailing `default:`) rather than reproducing the source's em-dash comment prose verbatim, after a first
attempt mismatched on exactly that encoding issue.

```
sh scripts/mutants.sh --apply-all gates/grounding-frame-precision
  gfpr-revert-future-provided-cases.sh:          RED (GREEN before)
  gfpr-revert-the-discriminator.sh:               RED (GREEN before)  -- pre-existing, re-verified unrotted
  gfpr-widen-future-provided-unconditional.sh:    RED (GREEN before)
  gfpr-widen-to-swallow-controls.sh:               RED (GREEN before)  -- pre-existing, re-verified unrotted
MUTANT PASS: every recorded mutant made its gate RED.
```

`24GROUND-P46`/`24GROUND-P53` both stay OPEN (neither finding is closed by this amendment — `future`/
`provided` are 2 of ≥7/9 named words respectively); added acceptance notes to both rows recording what
this pass closed and citing the operator's own replay figures.

## 3. Gated `24GROUND-P56` — amendment `FCB-3`/`FCB-4` to `gates/grounding-frame-clause-boundary` (`G-FCB`)

Per "keep the builder fed": after the acceptance above, the builder has nothing queued in this family
unless this is gated — `24GROUND-P56` was named reviewer-owed, next in queue, by both r280's own "Next"
and the builder's own TODO.

**Mechanism, isolated before writing a line of CONTRACT** (disposable scratch test, deleted after,
`git status --short` clean before/after): `frameOperatorsScoped`'s trailing-clause exemption
(`frameClauseOverlapsClaim`) is correct for ATTRIBUTION/EVIDENTIALITY-class operators — `G-FCB`'s own
accepted `first_fact` finding — because such an operator hedges only the sub-fact it sits in. It is wrong
for CONDITION-class operators (`frameOperators`' own CONDITION section): a trailing condition clause
conditions the WHOLE preceding clause it attaches to, the same way a LEADING condition already does
unconditionally (`frameClauseSplit`'s own `lead` half). Measured: `"The device will restart
automatically, provided the fault clears within 30 seconds."` ⊢ `"The device will restart
automatically."` is wrongly ADMITTED today (`true`); the SAME condition fronted is already correctly
REFUSED (`false`) — confirming this is a position-dependent gap in the trailing-overlap rule specifically,
not a general failure to recognise `"provided"`.

Added `FCB-3`/`FCB-4` to CONTRACT.md §1, a new `§0b` contamination section, two new fixture rows
(`G-FCB-trailing-condition` the finding, `G-FCB-ctl-leading-condition` the regression control), two new
residuals (§5 items 6-7: only 1 of ≥16 named CONDITION-class operators covered; trailing-condition-with-
overlap untested), two new owed mutants (§6 items 4-5), and change-log #3.

```
go test -tags gate -count=1 -v -run TestGroundingFrameClauseBoundary ./gates/grounding-frame-clause-boundary/
  G-FCB-trailing-condition: FAILED (got ADMITTED, want REFUSED)
  every other row (including the new G-FCB-ctl-leading-condition): PASSED
```

Confirmed three pre-existing failures elsewhere in the grounding gate family (`grounding-frame-class`,
`grounding-projection`, `grounding-veto-coverage` — the `D-30` servedOnly collision `REVIEW-r255` already
named) are unaffected by this change: same failures, same reasons, before and after — no file outside
`gates/grounding-frame-clause-boundary` was touched.

`24GROUND-P56` marked GATED (not yet accepted) in `OPEN-FINDINGS.md`.

## The builder was right about

Not routing around the `provided_admit` HOLE (§2 of this file) — naming the fixture defect with a
measured argument and three concrete options, rather than either silently leaving the row red or quietly
rewording it without recording why. That is exactly why resolving it cost one fixture edit instead of a
re-diagnosis.

## My own errors, named

- First mutant-script attempt for the `G-FPR` amendment hand-typed the source's comment prose as a
  heredoc anchor and would have mismatched on the file's em-dash characters — caught only because I
  checked byte-for-byte (`od -c`) before trusting a text match, not because I suspected the encoding
  going in. Rewrote both new `G-FPR` mutants to slice the live file between two literal code markers
  instead of reproducing comment text.
- First `--apply-all` run on both units failed with SELF-MUTATION because my own fixture/CONTRACT edits
  were still uncommitted in the gate directory — the exact, previously-recorded gotcha
  (`[[conductor-session-tool-friction]]`). Committed before re-running, as that note already prescribes.

## Integrity checks (this round)

```
sh scripts/citations.sh --check        -> CENSUS: cited=440 resolving=435 violations=0
sh scripts/lineage.sh --check          -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go build ./...           -> clean
CGO_ENABLED=1 just tripwire            -> TRIPWIRE: deterministic subset GREEN (foreground, to completion)
```

`OPEN-FINDINGS.md` diff line count: 460 → 460 (net 0; every change is in-place text, confirmed via
`wc -l` before/after each edit per `docs/00`'s own after-edit check).

## Next

`24GROUND-P56` (`FCB-3`/`FCB-4`) is builder-ready: gated, RED, CONTRACT-frozen. Per the standing pin
(`ops/conductor/ADDENDUM.md` §4), this stays ahead of `24GUARD-P2`/`24ROSTER-P1`/`24CITE-P3` until the
`24GROUND-P53` family reaches its own measured bar (41/46 + 8/8) or a fresh over-admission finding
preempts it — neither is true yet (8/46, per the operator's own replay).
