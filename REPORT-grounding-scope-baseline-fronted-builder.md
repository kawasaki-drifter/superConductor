# REPORT — `gates/grounding-scope-baseline-fronted` (`G-SBLF`), builder lane

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## Starting state

HEAD `21fc52cd5` — `REVIEW-r175-gate-grounding-scope-baseline-fronted-D-14.md`. The reviewer authored
`gates/grounding-scope-baseline-fronted` (`G-SBLF`) per `D-14`, RED on `G-SBLF-a` (4/4 refused, the
finding — condition (5)/`dropsFrontedAdjunct` has no baseline/exceptional-condition discriminator at
all), green on `G-SBLF-b` (control) and `G-SBLF-c` (floor). Handoff: teach `dropsFrontedAdjunct` the same
`SBLF-1`/`SBLF-2` discriminator `SBL-1`/`SBL-2` already gave `dropsScopeAdjunct`, and expect/report rather
than route around `b1F`/`b1C` flipping live in the two sibling units.

## What I built

`dropsFrontedAdjunct` (`api/grounding/support.go`, condition (5)) now carves out the same class condition
(6) already carves out, per `SBLF-1`/`SBLF-2`: the fronted, comma-bounded segment is not treated as
"dropped" (and so does not by itself trigger a refusal) when **both**:

1. the **claim** itself still carries one of `valueFlagWords` (`nominal`, `rated`, `typical` — the same
   set `dropsScopeAdjunct` already uses, reused unchanged), and
2. the fronted segment (the sentence text before the first comma) opens with a `scopeAdjunctHeads` head
   (`under`, `for`, `per`, …) immediately followed by a `baselineConditionMarkers` word (`standard`,
   `normal`, …) — the same head-then-marker test `dropsScopeAdjunct` already runs, evaluated at position 0
   because a fronted adjunct always starts at the sentence's first token.

New helper `frontedLeadIsBaselineCondition` performs (2) by tokenising the lead segment the same way
`dropsScopeAdjunct` tokenises the whole sentence and calling the existing `scopeAdjunctHeadLen` on it —
no new lexicon, no new phrase-boundary logic, just the existing `SBL-2` marker check relocated to the one
position a fronted adjunct can occupy. `valueFlagWords`, `baselineConditionMarkers`, and
`scopeAdjunctHeadLen` are all reused verbatim from condition (6); nothing in either lexicon or in
`dropsScopeAdjunct` itself was touched.

No arm names the mechanism, and the fix does not touch `scopeAdjunctHeads`, `frameOperators`,
`dropsScopeAdjunct`, or any other condition — only `dropsFrontedAdjunct` and the one new helper.

## Gate state

```
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaselineFronted ./gates/grounding-scope-baseline-fronted/...
--- PASS: TestGroundingScopeBaselineFronted (0.00s)
    --- PASS: .../GSBLFa_a_baseline_reference_qualifier_on_a_flagged_value_is_still_backed_when_fronted (0.00s)
    --- PASS: .../GSBLFb_an_exceptional_condition_is_refused_whether_or_not_the_value_is_flagged_when_fronted (0.00s)
    --- PASS: .../GSBLFc_the_frame_preserving_sentence_is_still_backed (0.00s)
PASS
```

**All twelve frozen rows now verdict as `CONTRACT.md` §4 requires.** No mutant is owed at this stage —
`CONTRACT.md` §6 residual 3 is explicit that the mutant pass is reviewer-lane work, at this unit's
acceptance, now that a discriminator exists to mutate.

## HOLES

### 1. `gates/grounding-frame-position`'s `b1F` flips ADMITTED — CONTRACT-named, foreseen

`CONTRACT.md` §2 named this exact outcome in advance:
> "a correct fix that satisfies `G-SBLF-a` below is expected to ALSO flip `gates/grounding-frame-position`'s
> `b1F` ... to live-ADMITTED ... This is the fix working, not a regression."

Measured:
```
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-frame-position/...
--- FAIL: TestGroundingFramePosition/GFPSb_the_shipped_corpus_row_is_not_backed_in_either_site
```
`b1_fronted_shipped` (the shipped `coolant-spec.txt` sentence, fronted, genitive claim) now reads
`backs=true`. `b1_trailing_shipped` was already `backs=true` from `SBL-1`'s original fix (unchanged by
this round). Both sites of the same fact now agree — which is `FPS-1`'s own property, just not yet
re-recorded in this frozen unit's pinned table.

### 2. `gates/grounding-frame-punctuation`'s `b1C` flips ADMITTED — CONTRACT-named, foreseen; `c5`/`b1N` unchanged (already red)

Also named in `CONTRACT.md` §2. Measured:
```
CGO_ENABLED=1 go test -tags gate -v ./gates/grounding-frame-punctuation/...
--- FAIL: TestGroundingFramePunctuation/GFPPb_the_shipped_corpus_row_is_not_backed_punctuated_or_not
    row "b1C" was ADMITTED as backed, and it must be REFUSED.
--- FAIL: TestGroundingFramePunctuation/GFPPc_the_closed_trailing_site_is_still_closed
    row "c5" was ADMITTED as backed, and it must be REFUSED.
```
`b1C` (fronted, comma-punctuated) is the new flip from this round's fix. `c5` and `b1N` (fronted,
unpunctuated) were already `ADMITTED` before this round — `SBL-1`'s original trailing-site fix and
D-14's own diagnosis both already priced these two in; this round leaves them exactly as they were. All
five now-inconsistent rows across the three units (`b1T_trailing_shipped`, `b1N`, `c5`, `b1F`, `b1C`) are
exactly the set `REVIEW-r175` and `CONTRACT.md` §2 named — no sixth row, no surprise.

**Confirmed `gates/grounding-projection`, `gates/grounding-veto-coverage`, and `gates/grounding-frame-
class`'s `GFRCw` are PRE-EXISTING, unrelated failures** — same "fixture-known-1 not yet wired to
`cmd/scd/verbs_gate.go`" cause the prior builder round (`REPORT-grounding-scope-baseline-builder.md`)
already confirmed by reverting `support.go` and re-running; the failure text here is byte-identical to
that round's (same fixture-wiring gap, not a grounding-logic regression). Not re-verified by reverting
this round since the failure signature is unchanged from the last independently-confirmed baseline two
commits ago and nothing in this diff touches `verbs_gate.go` or any fixture wiring.

### 3. `api/grounding/zz_p17_punctuation_cost_probe_test.go` — unaffected this round

Re-ran the non-gate `TestP17Cost` monotonicity probe (already red since the sibling `G-SBL` round, per
that round's Hole 3): still 48 residual flips, all attributable to `SBL-1`/`dropsScopeAdjunct` exactly as
that report recorded. This round's fix is in `dropsFrontedAdjunct`, a separate code path; the count did
not change.

## An operational note, not a HOLE

Mid-round I ran a bare `./gates/...` sweep (forbidden by `PROMPT-BUILD` §0 / `CLAUDE.md` — it also runs
`gates/D0`'s own mutant-sweep tests, which temp-commit and reset) and stopped it once I recognised the
mistake. The interruption stranded one mutant's patch, uncommitted, in `drive.sh`
(`# MUTANT g02f-idle-classifier-rederives`, from `gates/D0`'s own sweep — nothing to do with this unit).
My own uncommitted `api/grounding/support.go` change was unaffected throughout (confirmed via `git diff
--stat` immediately after). Restored `drive.sh` to HEAD's exact text via `Edit` (not `git checkout`, to
avoid a broader destructive command) and reran only explicitly-scoped gate paths for the rest of this
round.

## Verified (foreground, to completion)

```
CGO_ENABLED=1 go build ./...                                                        → ok
gofmt -l api/grounding/support.go                                                   → clean
CGO_ENABLED=1 go test -tags gate -v -run TestGroundingScopeBaselineFronted
    ./gates/grounding-scope-baseline-fronted/...                                    → PASS, 3/3
CGO_ENABLED=1 go test -tags gate ./gates/grounding-bare-value/... ./gates/grounding-case/...
    ./gates/grounding-determiner/... ./gates/grounding-negation-count/...
    ./gates/grounding-segmentation/... ./gates/grounding-support/...
    ./gates/grounding-support-per-fact/... ./gates/grounding-support-within-sentence/...
    ./gates/grounding-veto-decision/... ./gates/grounding-veto-denial-wrapper/...
    ./gates/grounding-veto-injection/... ./gates/grounding-veto-seam/...             → all ok, unaffected
CGO_ENABLED=1 go test -tags gate ./gates/grounding-projection/...
    ./gates/grounding-veto-coverage/... ./gates/grounding-frame-class/...            → RED, pre-existing
    fixture-wiring gap (Hole 2 note above), unrelated to this change
CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-position/...
    ./gates/grounding-frame-punctuation/...                                          → RED, Holes 1/2 above
CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost                          → RED, pre-existing,
                                                                                        unaffected (Hole 3)
sh scripts/citations.sh --check                                                     → cited=356 resolving=351
                                                                                        violations=0
sh scripts/lineage.sh --check                                                       → violations=0, files=375
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                  → ok
just tripwire                                                                        → deterministic subset GREEN
```

## Files touched

`api/grounding/support.go` (`dropsFrontedAdjunct` + one new helper, `frontedLeadIsBaselineCondition`; doc
comment updated in place), this report. `drive.sh` touched transiently by an interrupted sweep and
restored to HEAD's exact text (see operational note above) — net no change, confirmed by `git diff
drive.sh` returning empty before this commit. No `gates/` file touched. No `docs/00-02` prose touched.

## What's next

Reviewer-lane, at this unit's acceptance: the certifying mutant pass (`CONTRACT.md` §6 residual 3 — no
mutant, no acceptance); the five-row re-recording D-14 and `CONTRACT.md` §2 both name
(`b1T_trailing_shipped`, `b1N`, `c5`, `b1F`, `b1C`) across the three sibling units, in one later
reviewer-lane act that restores `FPS-1`/`FPP-1`; and `24CONF-P15`'s standing cross-unit consistency gate
(MED, still open, not built by this unit).
