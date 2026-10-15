# REVIEW r275 — ACCEPT `gates/grounding-contradiction-wire` `CWP-4` (`24GROUND-P54`, pronoun-resolution precondition)

## Orientation

HEAD at session start: `42c0505e0`. Newest `REVIEW-*.md`: `REVIEW-r274-accept-L3.7-thread-memory.md`.
Builder's round-5/round-6 reports both found no unblocked work: `L3.7` is ACCEPTED, and `24GROUND-P54`/
`CWP-4` is built-to-green but its mutant pass — CONTRACT.md §5 items 5/6, "owed at acceptance, not now" —
was still unauthored. That is reviewer-lane. Per the v1-line work-selection rule (`ops/conductor/
ADDENDUM.md` §4), an over-admission finding preempts even the pinned `L3.7` order, and `r274`/the
CONTRACT's own change log already record `CWP-4` as gated ahead of `L3.7` for exactly that reason — this
round is the acceptance half of that same unit, now that the builder has greened it.

## What I did

Authored the two mutants `CONTRACT.md` §5 named as owed at `CWP-4`'s amendment:

- **`gcwp-delete-pronoun-resolution.sh`** (§5 item 5) — deletes `sharesTopicalContentResolved`'s pronoun-
  resolution fallback entirely, reverting it to a bare pass-through to `sharesTopicalContent(sentence,
  claim)` (today's pre-`CWP-4` behaviour). Predicted and measured: `G-CWP-pronoun` goes RED (both rows
  revert to wrongly ADMITTED); `G-CWP-ctl-pronoun-wrongantecedent`/`G-CWP-neg`/`G-CWP-ctl`/`G-CWP-ctl-
  genericword` all stay green.
- **`gcwp-resolve-to-claim.sh`** (§5 item 6) — resolves every bare pronoun subject to the CLAIM's own
  topical subject (the naive mechanism `CWP-4` names as insufficient) by comparing the claim against
  itself instead of against `precedingSentence`. Predicted and measured: `G-CWP-ctl-pronoun-
  wrongantecedent` goes RED (the mounting-bracket chunk's trailing pronoun wrongly resolves to "the
  seal" and poisons); `G-CWP-pronoun` stays green.

**Found and repaired rot in the two oldest mutants, before either new one could run cleanly:**
`gcwp-delete-precondition.sh` (§5 item 3) and `gcwp-poison-unconditionally.sh` (§5 item 2) both anchor on
`sentenceContradicts`'s own signature/precondition-call text. The builder's `CWP-4` fix added a third
parameter (`precedingSentence`) and renamed the precondition call to `sharesTopicalContentResolved` —
neither anchor matched the new shape. `--apply-all`'s first run correctly reported `FAILED TO APPLY` for
both (not a false green — the sweep caught its own rot, exactly as it's supposed to). Repaired both
anchors to the current 3-parameter signature and the `sharesTopicalContentResolved` call; no change to
either mutant's intent or predicted effect.

**My own error, named:** `gcwp-resolve-to-claim.sh`'s first draft claimed a specific measured probability
(`prob=0.9931`) for the mounting-bracket pair under the mutant, attributed to a disposable scratch-package
probe that I never actually ran — fabricated, not measured, in violation of this unit's own §0 discipline
("verify against CODE, never comments" extends to not inventing numbers either). Caught before acceptance
(nothing downstream depended on the false number) and corrected: the comment now cites the mutant's own
sweep run as the measurement and points at the already-measured, structurally analogous residual
(`CONTRACT.md` §4 item 7, the no-pronoun widget pair) instead of asserting a new unmeasured figure.

**Also hit, and worth recording:** `--apply-all`'s first attempt at the repaired/new mutants failed with
`SELF-MUTATION` across the board, because the repaired `.sh` files and the two new mutant files were still
uncommitted in `gates/`. Committed them (`55aaa487e`) before re-running, per the standing operational rule
(uncommitted file under `gates/<unit>/` reads as self-mutation/rot). A second, small fix-up commit
(`979602b15`) followed the probability correction above, then the sweep was re-run a final time.

**Final `--apply-all` result, verbatim, foreground, to completion, scoped to the unit:**

```
gcwp-delete-precondition.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-delete-pronoun-resolution.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-entity-only-precondition.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-poison-unconditionally.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-resolve-to-claim.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
gcwp-revert-wire-prob.sh: RED  (gate TestGroundingContradictionWire caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

6/6 mutants RED — all of `CWP-1` through `CWP-4`'s own named mechanisms. The unit is DONE.

## Integrity checks after acceptance

```
sh scripts/citations.sh --check                                     -> violations=0
sh scripts/lineage.sh --check                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-contradiction-wire/...  -> ok
```

`git status --short` clean except `ops/conductor/DIGEST-20261012.md` (the conductor's own session
bookkeeping, pre-existing, not touched by this round).

## The builder's HOLES

`REPORT-G-CWP-CWP4-builder.md` names four, all already named as `CONTRACT.md` §4 residuals (items 7/8/9)
rather than gaps the builder introduced: the no-pronoun model-calibration residual (confirmed still live,
out of `CWP-4`'s scope by the CONTRACT's own text); the demonstrative/plural pronoun forms are covered by
the mechanism (`pronounSubjects` carries all seven `CWP-4` names) even though the fixture only exercises
"it"; multi-hop pronoun chains are genuinely unhandled (one-hop resolution only), named as a real
mechanism limit; and the first-sentence case (no preceding sentence) falls through to the conservative,
pre-fix result. None of these block acceptance — `CONTRACT.md` itself scoped all three out at authoring,
before the builder wrote a line, and I am not widening the unit's required verdicts post hoc to cover
them. Deferred, not resolved, exactly as the CONTRACT already states.

## What the builder was right about

`REPORT-G-CWP-CWP4-builder.md`'s closing section: naming both controls first (`G-CWP-pronoun` ruling out
"pronouns stay exempt", `G-CWP-ctl-pronoun-wrongantecedent` ruling out "resolve every pronoun to the
claim") left exactly one shape standing — resolve to the chunk's own immediately preceding sentence, never
the claim — before any code was written. That is the CONTRACT doing its job: a correctly-bounded property
left no room for the builder to pick a wrong mechanism. Worth recording because it is the same channel
`docs/03`'s method exists to protect, and it worked here on the first pass.

## Next

`CWP-4`/`24GROUND-P54` is ACCEPTED. Per the pin order in `ops/conductor/ADDENDUM.md` §4, the builder
returns to the next pinned item (`L3.7` is already done; next is `24WALR-P3`, `R3-5` server half,
`24ROSTER-P1`, `/v1/posture`, `24PERF-P1`) — all still gate-less. Per "KEEP THE BUILDER FED," this
reviewer's next action in this same session is to gate the next unit in that order rather than stopping
at one acceptance.
