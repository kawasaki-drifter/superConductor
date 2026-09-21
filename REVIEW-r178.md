# REVIEW-r178 — ACCEPTANCE (`gates/grounding-scope-baseline-fronted`) + re-recording `G-FPS-b`/`G-FPP-b`/`G-FPP-c`

Two related acts, one round: `dedb89a78` (ACCEPTANCE) and `3bf6f59db` (re-recording). Orientation found
`gates/L5.7` accepted and quiescent (`REVIEW-r177`, `a6814f502`) and `gates/grounding-scope-baseline-fronted`
(`G-SBLF`) built green (`f5701d9c2`, builder) with no `mutants/` directory — phase A, ACCEPTANCE, per
`03-METHOD.md` §2. `G-SBLF`'s own `CONTRACT.md` §2/§6 also named a second, owed act: re-recording five rows
across two OTHER already-accepted units (`gates/grounding-frame-position`, `gates/grounding-frame-punctuation`)
that D-13/D-14's fixes left inconsistent with their own frozen tables. Both are reviewer-lane, both are
actionable now (no HIGH finding blocks either), so both are done in this round.

## 1. ACCEPTANCE — `gates/grounding-scope-baseline-fronted` (`dedb89a78`)

Three mutants written against `SBLF-1`/`SBLF-2` (`api/grounding/support.go`'s `dropsFrontedAdjunct` +
`frontedLeadIsBaselineCondition`): `gsblf-a-delete-the-carve-out` and `gsblf-a-helper-always-false` kill
`G-SBLF-a`; `gsblf-b-widen-the-marker-lexicon` kills `G-SBLF-b`.

**My first `-b` mutant was wrong, and the mutant pass is what caught it, not a re-read.** I first wrote
`gsblf-b-license-the-flag-alone` (drop the `frontedLeadIsBaselineCondition` call from the guard, licensing any
fronted adjunct on a flagged value). `sh scripts/mutants.sh --apply-all` reported it **GREEN — VACUOUS**.
Measuring why: condition 6 (`dropsScopeAdjunct`) independently re-scans **every** position in the sentence,
including position 0, regardless of what condition 5 (`dropsFrontedAdjunct`) decided — so a defect confined to
condition 5's own guard is invisible to `G-SBLF-b`; condition 6 backstops it unconditionally. This is a real
structural fact about the two gatekeepers, not a mistake in my mutant's mechanics, and it means `G-SBLF-b`, as
originally conceived, could never be defeated by any mutation confined to `dropsFrontedAdjunct` alone. The
mutant that DOES work corrupts the shared data (`baselineConditionMarkers`) both gatekeepers read — the same
mutation `gates/grounding-scope-baseline`'s own `gsbl-b-widen-the-marker-lexicon` performs on the identical
source line, now also exercised through `G-SBLF`'s own fixture rows. Recorded in the mutant's own comment
rather than quietly swapped in.

```
sh scripts/mutants.sh --apply-all gates/grounding-scope-baseline-fronted
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`gates/grounding-scope-baseline-fronted` is DONE per `docs/03-METHOD.md` §3.

## 2. Re-recording `G-FPS-b` / `G-FPP-b` / `G-FPP-c` (`3bf6f59db`)

`G-SBLF`'s `CONTRACT.md` §2 named a foreseen consequence: a correct fix would flip `gates/grounding-frame-
position`'s `b1F_fronted_shipped` and `gates/grounding-frame-punctuation`'s `b1C` to live-ADMITTED (`b1T_
trailing_shipped`, `b1N`, `c5` were already red from `SBL-1`'s trailing-site fix, confirmed in the builder's
own report). Measured: both did. This is D-13/D-14's ruling working as designed — *"under standard load"*
names the SAME reference condition the claim's own `nominal` flag already denotes, not a competing regime the
corpus ever gives a different figure for — and it is `FPS-1`/`FPP-1` (*the same fact reaches the same verdict
in either site/punctuation*) being **restored**, not narrowed: the property was violated at the original
2026-08-14 closure (trailing admitted, fronted refused) and would stay violated if only one side of this
round's fix were re-recorded.

**What moved, precisely:**
- `gates/grounding-frame-position`: `b1F_fronted_shipped` and `b1T_trailing_shipped` RE-RECORDED REFUSED →
  ADMITTED (both). `assertPairsAgree` — which independently re-derives `FPS-1` from live verdicts, not from
  the frozen `backs` values — is untouched and still holds. Subtest renamed
  (`GFPSb_the_shipped_corpus_row_reaches_the_same_verdict_in_either_site`).
- `gates/grounding-frame-punctuation`: `b1C`/`b1N` RE-RECORDED REFUSED → ADMITTED (both), same reason. `c5` —
  the identical fact, trailing, comma-less — MOVED OUT of `G-FPP-c`'s site-control table (which requires
  REFUSED; now 5 rows, `c1`–`c4`/`c6`, all genuinely exceptional-condition adjuncts) into `G-FPP-e`'s content
  floor as `e9` (ADMITTED). It stopped being evidence that the trailing site stays closed for exceptional
  conditions the moment `SBL-1` carved this specific baseline-qualifier class out of that closure.

**The mutant consequence I had to measure, not assume.** `gates/grounding-frame-position`'s existing
`gfps-b-restore-the-leading-site-only-rule` (deletes condition 6's WHOLE guard) previously certified `G-FPS-b`.
Re-run against the re-recorded arm, it is **vacuous**: deleting the whole guard removes condition 6's base
refusal AND its SBL-1 carve-out together, and `b1T_trailing_shipped` — refused by neither before nor after —
never moves. Retargeted its `.gate` to `G-FPS-a` (which it still genuinely reds, unaffected) and added
`gfps-b-delete-the-baseline-carve-out` — deletes ONLY the inner SBL-1 exemption inside `dropsScopeAdjunct`,
leaving the base refusal intact — as `G-FPS-b`'s own certifying mutant. This is the same lesson as this
round's `G-SBLF-b` mutant, one unit over: a shared backstop can make a locally-scoped mutation vacuous, and
the fix is to mutate the DATA both mechanisms read, or (here) to isolate the SURVIVING half of a two-part
guard rather than deleting the whole thing.

`gates/grounding-frame-punctuation`'s five existing mutants needed no changes — re-run in full below, all
still land on their original targets, including `gfpp-e-widen-the-head-set-onto-the-served-floor` against the
now-nine-row `G-FPP-e` (the new `e9` row is not reachable by that mutant's `at`/`from` widening, confirmed by
the run rather than assumed given the table changed shape).

```
sh scripts/mutants.sh --apply-all gates/grounding-frame-position
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  [gfps-a-decide-on-the-first-head-only, gfps-b-delete-the-baseline-carve-out,
   gfps-b-restore-the-leading-site-only-rule, gfps-c-restrict-the-frame-parity-to-the-fronted-site,
   gfps-d-delete-the-shortened-not-dropped-escape, gfps-e-refuse-every-trailing-drop,
   gfps-r-widen-the-head-set-onto-a-pinned-row]

sh scripts/mutants.sh --apply-all gates/grounding-frame-punctuation
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  [gfpp-a-restore-the-comma-dependence, gfpp-c-spend-the-site-closure,
   gfpp-d-refuse-the-frame-preserving-sentence, gfpp-e-widen-the-head-set-onto-the-served-floor,
   gfpp-r-agree-by-admitting-both, gfpp-r-delete-the-fronted-comma-rule]
```

## 3. Full verification (foreground, this round)

```
CGO_ENABLED=1 go build ./...                                                          -> ok
CGO_ENABLED=1 go test -tags gate ./gates/grounding-frame-position/... \
    ./gates/grounding-frame-punctuation/... ./gates/grounding-scope-baseline-fronted/...  -> ok, all
sh scripts/citations.sh --check                                                       -> violations=0
sh scripts/lineage.sh --check                                                         -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                    -> ok
just tripwire                                                                         -> deterministic subset GREEN
```

## 4. The builder was right about, and what carries forward

`REPORT-grounding-scope-baseline-fronted-builder.md` measured and reported (not merely asserted) that `b1F`/
`b1C` would flip live-ADMITTED as its own fix's foreseen consequence, matched the exact five-row set the
CONTRACT named in advance, and confirmed `gates/grounding-projection`/`-veto-coverage`/`-frame-class`'s
pre-existing, unrelated failures by reverting and re-diffing rather than assuming continuity. All of that held
up under this round's independent re-verification.

## 5. My own errors, named

1. First `G-SBLF-b` mutant (`gsblf-b-license-the-flag-alone`) was vacuous — see §1. Not shipped; corrected
   before commit, with the wrong attempt's reasoning kept in the working mutant's own comment rather than
   erased.
2. Did not anticipate, before running the sweep, that re-recording `G-FPS-b` would rot an already-certified
   mutant in a DIFFERENT, already-accepted unit two rounds prior (`gfps-b-restore-the-leading-site-only-rule`).
   Caught by re-running that unit's full `--apply-all` after the edit rather than assuming the edit was
   isolated to the rows it touched — which is exactly the discipline `docs/03` §5 asks for and exactly why the
   sweep is run again here rather than trusted from memory.

## 6. Residual, named and not performed here

`24CONF-P15` (OPEN-FINDINGS, MED) — no standing gate observes agreement across the whole grounding
condition-6/-5 family; this round closes one instance of the underlying inconsistency (the shipped-sentence
fact, all five surface forms), it does not build the standing cross-unit seam. Unchanged from
`gates/grounding-scope-baseline-fronted/CONTRACT.md` §6 residual 6.
