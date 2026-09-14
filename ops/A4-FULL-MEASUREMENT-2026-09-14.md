# A4 — full 691+82 paired measurement: SHIPS

Per DIRECTIVE A4: "the full 691+82 paired measurement, standing bar." **Verdict: SHIPS — zero regression
attributable to the mechanism, confirmed against four baselines, the empty-draft mechanism verified working
on 47 live cases including the exact historically-measured silent instance.** Eval instance only;
production untouched throughout.

## Method

- **Before**: `/tmp/a2-mcnemar-run/before-results.json` — champion+A1, reused unchanged (A4 does not touch
  A1/A2/A2-fix-3b's own code paths).
- **After**: freshly built at HEAD `5069afe74` (A4 implementation `13731bcc8` — no Go code changed since;
  confirmed via `git diff --stat 13731bcc8 HEAD -- '*.go'`, empty), same pinned corpus as "before".
- **Question set**: the frozen 691 + operator-lowercase 82 = 773, unchanged.
- Detached run: ~5h55m wall clock, `goldrun` exited 0, 773/773 served.

## Headline: frozen 691, McNemar, all four comparisons agree — ≈no movement

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 (before) vs champion+A1+A2-fix-3b+A4 (after) | 678 | 16 | 18 | 0.03 | **0.8638** |
| floor1 (`648c1047f` run1) vs after | 609 | 12 | 16 | 0.32 | 0.5708 |
| floor2 (`648c1047f` run2b) vs after | 609 | 13 | 19 | 0.78 | 0.3768 |
| floor3 (`648c1047f` run3) vs after | 609 | 8 | 13 | 0.76 | 0.3827 |

All four inside this arc's own noise floor — statistically indistinguishable from the A2-fix-3b-only
measurement's own p=0.8676 (`ops/A2-FIX3B-STEP4-FULL-MEASUREMENT-2026-09-14.md`), exactly as expected for a
small, surgical change. Absolute rate: 74.2% (after) vs 73.5% (before) — both squarely inside the
already-established 73.5–74.2% range for this deliberately hard set (`eval/baselines/README.md`), not a new
signal.

## The empty-draft mechanism fired 47 times, live — every one traced

```
grep -c "empty-draft-trace" full-a4.scd.log   # 47
```

Of the 47 questions that hit `draftOrRefuseEmptyDraft`'s fallback (both attempts drafted nothing):

- **The exact historically-measured silent case resolves.** `ncsc-review2022-foreword-lowercase-1` —
  cited live in `ops/PHASE-A2-MCNEMAR-2026-09-11.md` as `class=ungrounded, "" (empty)` — now serves
  `AnswerText: "The system drafted no claim for this question."` Confirmed directly from this run's own
  results file, not assumed.
- **33 gold-answerable, all unchanged (FalseRefused before AND after)** — these were already failing to
  answer correctly, for reasons upstream of drafting; A4 makes the refusal deliberate, it does not and was
  never meant to make them answer correctly.
- **13 negative controls, all unchanged (correctly refused before AND after)** — zero degradation.
- **1 (`jdp200-x2`) flips before=correct → after=false-refused** — the SAME question this exact session
  already traced, independently, THREE separate times (`ops/A2-FIX3B-STEP3-SCREEN-STATUS-2026-09-13.md`'s
  5-question re-check: FALSE-REFUSED → OK → OK; `ops/A4-SCREEN-STATUS-2026-09-14.md`'s 64-screen: fired the
  empty-draft mechanism there too) as a chronically flaky, non-deterministic case — not new information.

**Net effect of the mechanism on classification: zero.** 46 of 47 show no change in FalseRefused/
FalseAnswered status; the one that does is a pre-characterized flapper, not an A4 artifact.

## operator-lowercase — no A4-caused effect, the A2-fix-3b effect unchanged

| metric | before | after | delta |
|---|---|---|---|
| FalseRefused (n=69) | 71.0% | 69.6% | -1.4pp |
| FalseAnswered (n=13) | 7.7% (1/13) | 7.7% (1/13) | flat, net |

The flagship `taiwan-3-horizons-lowercase-1` negative control still resolves correctly (fixed) — A2-fix-3b's
own effect, unaffected by A4. One NEW flip in the opposite direction, `jsp383-amdt7-neg-r3-lc`
(false-answered), nets the aggregate back to flat. Traced directly: NOT an empty-draft case (absent from
the 47), guard narrowed normally (`entities=[383 JSP 7] entity_filtered=4`), and the claim entailed
genuinely (`score=0.9958`) against a real chunk of the actual cited document — ordinary generation-content
variance (the model drafted different, this-time-well-grounded content), the same shape measured
repeatedly elsewhere in this arc, not a guard or A4 defect.

## Ship verdict

Per the standing bar: zero regression attributable to the mechanism, confirmed against four independent
baselines; the mechanism's own live behavior verified directly and thoroughly (47 firings, one the exact
pinned historical case, zero net classification change). **A4 SHIPS.**

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since 5069afe74
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

No code changed by this file — measurement only. Raw artifacts (not committed): `/tmp/a2-mcnemar-run/
full-a4-results.json`, `full-a4.scd.log`, `full-a4.goldrun.log`, `empty_draft_qids.json`.
