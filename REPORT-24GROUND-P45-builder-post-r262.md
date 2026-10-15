# REPORT — `24GROUND-P45` / `gates/grounding-premise-construction` (G-PCX) — builder lane, post-r262

## What I built

Three additions to `api/grounding/support.go`, each inside a function `D-32`'s CONTRACT correction (`r262`,
`a23d9587d`) already authorizes the builder to widen:

1. **`dropsFrontedAdjunct`** gained `leadNamesOwnAcronym`: a fronted segment ending in a comma is not a
   dropped adjunct if the text right after the comma continues the SAME entity's own designation into a
   parenthesised acronym the claim cites (the comma inside `"Sight Unit Small Arms, Trilux (SUSAT)"` is
   part of the entity's own name, not a frame/adjunct boundary). Greens `G-PCX-head`'s own named mechanism.

2. **`dropsScopeAdjunct`** gained two independent additions:
   - a second, narrow "for X is purpose, not restriction" carve-out (`"for" + "use"`), sibling to the
     existing gerund check rather than folded into it, so `gates/grounding-frame-precision`'s accepted
     mutant (which anchors on the gerund check's exact text) stays untouched.
   - `copulaPrecedesThroughDeterminer`: a `"for"` reached from a copula through nothing but a determiner
     and the noun(s) it introduces heads that noun's own complement ("is THE replacement project FOR the
     SA80"), not a droppable condition. Greens `G-PCX-headop`.

3. **`admitsBlockRelocation`** gained a second, independent `if`: a length-2 block is still "the chunk's
   own material, moved once" if it is the chunk's own two tokens with their internal order reversed (an
   appositive flip, not a relation inversion) — kept as a separate condition from the existing rest-floor
   line so `gates/grounding-support`'s accepted mutant (which anchors on that line's exact text) stays
   untouched. Greens `G-PCX-foot`.

Each addition is scoped narrowly (closed trigger shapes, not open classes) and placed to avoid disturbing
any text an already-ACCEPTED sibling gate's mutant script pattern-matches verbatim — checked by `grep -c`
against every mutant script under `gates/*/mutants/` that mentions
`dropsFrontedAdjunct`/`dropsScopeAdjunct`/`admitsBlockRelocation`/`frontedLeadIsBaselineCondition`, not
merely assumed safe.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -run TestGroundingPremiseConstruction -v ./gates/grounding-premise-construction/
```
`G-PCX-foot`, `G-PCX-headop` ADMITTED (want ADMITTED) ✓. `G-PCX-ctl` REFUSED (want REFUSED) ✓.
`G-PCX-head` still REFUSED (want ADMITTED) — blocked on a mechanism outside this unit's named scope;
filed `D-34`, see below. **1 of 4 rows still red.**

Regression (D-32 bind 4(b), the shared-function risk):
```
CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-precision/...        # PASS (G-FPR)
CGO_ENABLED=1 go test -tags gate ./gates/grounding-scope-baseline-fronted/... # PASS (G-SBLF)
CGO_ENABLED=1 go test -tags gate \
  ./gates/grounding-support/... ./gates/grounding-backend-parity/... \
  ./gates/grounding-determiner/... ./gates/grounding-case/... \
  ./gates/grounding-frame-position/... ./gates/grounding-frame-punctuation/... \
  ./gates/grounding-frame-class/... ./gates/grounding-scope-baseline/... \
  ./gates/grounding-bare-value/... ./gates/grounding-negation-count/... \
  ./gates/grounding-support-per-fact/... ./gates/grounding-segmentation/...
```
All PASS except `grounding-frame-class`'s `GFRCw` (wire-level, pre-existing — confirmed unrelated: it
doesn't call `ChunkBacksClaim` with any text my change touches, and the SAME subtest is independent of the
grounding-support.go edits; every other `GFRC*` subtest, including the ones that DO call `ChunkBacksClaim`
directly, PASSED). `gates/grounding-contradiction-wire`'s `G-CWP-neg` also fails, but on the REAL backend
specifically (CONTRACT's own wording: "under whichever Entailer backend is installed — including the real
on-box specialist") — this is `D-31`/`D-33`'s already-documented, already-blocked real-backend install gap;
my change only touches lexical-backend-only functions the real backend never calls.

## Integrity checks

```
CGO_ENABLED=1 go build ./...                                       # clean
sh scripts/citations.sh --check                                    # violations=0
sh scripts/lineage.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
just tripwire                                                       # deterministic subset GREEN
```

## `## HOLES`

1. **`D-34` filed.** `G-PCX-head` has a fourth blocker, outside this unit's three named mechanisms:
   `sentenceBacksClaim`'s condition (1), exact-token content coverage with no stemming — the premise's
   `"for use with the SA80"` (noun) vs. the claim's `"is used with SA80"` (verb) are different literal
   tokens. This surfaced ONLY after `dropsFrontedAdjunct` and `dropsScopeAdjunct` were both fixed (the
   frame/adjunct guards short-circuit `sentenceBacks` before the Entailer, hence before condition (1), is
   ever reached — so this mechanism was unreachable to measure before this round's other two fixes landed).
   Condition (1) is a foundational, shared check essentially every other accepted grounding gate's own
   rows depend on staying exact; widening it is squarely a reviewer-scoped shared-function decision, not a
   builder's unilateral call, so I did not touch it. Full measurement and options in `D-34`.
2. **`dropsScopeAdjunct` needed a SECOND, independent addition for the SAME `headop`/`head` premise pair** —
   `CONTRACT.md` §0 names exactly one mechanism per row, but `head`'s own fixture independently triggers
   mechanism C's gap too (a second "for X" phrase, `"for use with the SA80"`, inside the SAME bullet that
   also has the acronym-apposition gap). Both additions are inside the one function `D-32` already
   authorizes, so I built both — flagging only that the CONTRACT's per-row mechanism attribution measured
   narrower than what this round's full measurement found, the same shape `D-32` itself corrected once.
3. Carried over, unchanged: `foot`'s real-on-box-entailer behaviour stays UNMEASURED (`CONTRACT.md` §5
   item 2).

## Anything I think `CONTRACT.md`/`GATES.md` has wrong

Nothing beyond what `D-34` already states as its own question — the CONTRACT's own §0 contamination
declaration names `sentenceBacksClaim`'s condition (3) as read, not condition (1), which is consistent
with my finding that condition (1) was never examined for `head` specifically.

## Next

1. **Adjudicator**: rule `D-34` before `head` is re-attempted on any theory.
2. **Reviewer, next round**: the mutant pass owed at acceptance (`CONTRACT.md` §6) for the two landed
   fixes (`foot`, `headop`) plus `D-32` bind 4's `G-FPR`/`G-SBLF` full re-run (done this round, reviewer
   should re-confirm independently per the same discipline this file's own §0 invokes) — can proceed now
   for those two rows regardless of `D-34`'s outcome on `head`.
3. **`24GROUND-P46`** (the homograph-class residual, HIGH, still ungated) per `ops/conductor/ADDENDUM.md`
   §4's "keep the builder fed," if `D-34` leaves the builder with nothing else actionable on this unit.
