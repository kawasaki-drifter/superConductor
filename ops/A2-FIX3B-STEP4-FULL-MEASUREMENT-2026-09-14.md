# A2-fix-3b STEP 4 — full 691+82 paired measurement: SHIPS

Per DIRECTIVE A2-fix-3b STEP 4: frozen 691 + operator-lowercase 82, champion+A1 vs A2-fix-3b at HEAD,
against the `648c1047f` baseline runs, both floors, McNemar via the committed script, three-baseline
confirmation, chronic-flapper exclusions, every discordant attributed by execution. **Verdict: SHIPS —
zero regression attributable to the mechanism, confirmed against all four baselines, every discordant
traced.** Eval instance only; production untouched throughout.

## Method

- **Before**: `/tmp/a2-mcnemar-run/before-results.json` — champion+A1, reused (not rebuilt) from the
  earlier A2-fix cycle; correct pre-A2-arc baseline for this exact 773-question set, unchanged since.
- **After**: freshly built at this session's HEAD (`5c4cc3f18`, the A2-fix-3b STEP 2/3 state, ratified by
  `5a6d9ed0f`), run over the SAME pinned corpus copy (`/private/tmp/a1-mcnemar-run/run/store.db`, the exact
  store the "before" file's own champion+A1 run used).
- **Question set**: the frozen 691 + operator-lowercase 82 = 773 (`/tmp/a1-mcnemar-run/questions-a2-run.json`,
  unchanged since STEP 0d).
- **Floors**: `eval/baselines/2026-09-09-champion-baseline-{run1,run2b,run3}-results.json` — the three
  independent `648c1047f` champion-baseline runs already on record.
- **Scorer**: `eval/mcnemar_falserefused.py`, the committed script, unmodified — chronic-flapper exclusion
  (`iiss-europe-defence-2`, `ipco2023-x4`, `isc-erwt-x1`, `jccn125-1`) applied automatically.
- Detached run: ~5.5 hours wall clock (08:16→13:41), `goldrun` exited 0, 773/773 served.
- **Production untouched throughout.**

```
CGO_ENABLED=1 go build -o /tmp/a2-mcnemar-run/scd-a2fix3b-full ./cmd/scd/
/tmp/a2-mcnemar-run/run_full_after.sh   # -> full-after-results.json
python3 eval/mcnemar_falserefused.py before-results.json full-after-results.json
python3 eval/mcnemar_falserefused.py eval/baselines/2026-09-09-champion-baseline-run{1,2b,3}-results.json full-after-results.json
```

## A note on the raw goldrun summary line, and why it is not the number used below

`goldrun`'s own printed headline ("false-refusal rate (gold, primary metric): 73.9%") reads as alarming in
isolation. **It is not new and not a regression** — the SAME accounting applied to the "before" file gives
**73.5%**, and `PHASE-A1-MCNEMAR-2026-09-10.md`'s own table already records this exact range for the frozen
691 across FOUR independent runs: run1 73.7%, run2b 73.7%, run3 73.9%, avg 73.8%, champion+A1 74.2%. The
frozen 691 is a deliberately hard, adversarially-constructed set — a ~74% baseline FalseRefused rate is
this set's own known, established property, not a symptom of anything this session did. The number that
actually answers "did anything change" is the PAIRED comparison below, not either arm's own absolute rate.

## Headline: frozen 691, McNemar, all four comparisons agree — ≈no movement, exactly as pre-stated

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 (before) vs champion+A1+A2-fix-3b (after) | 678 | 17 | 19 | 0.03 | **0.8676** |
| floor1 (`648c1047f` run1) vs after | 609 | 9 | 14 | 0.70 | 0.4042 |
| floor2 (`648c1047f` run2b) vs after | 609 | 12 | 19 | 1.16 | 0.2812 |
| floor3 (`648c1047f` run3) vs after | 609 | 13 | 19 | 0.78 | 0.3768 |

All four land in the SAME range as this arc's own established noise floor (`648c1047f` run1-vs-run2b,
b=14 c=12, p=0.8445, `eval/baselines/README.md`) — none reaches conventional significance, none shows a
directional skew toward regression. **This is precisely the pre-stated expectation: "≈no movement on the
frozen 691."**

**Flapper stability**: `jccn125-1` discordant against champion+A1 (before=correct, after=false-refused —
consistent with its own known flakiness, not a new signal); `iiss-europe-defence-2` discordant against two
of the three floors (both DIRECTIONS improving, i.e. before=false-refused, after=correct) — also consistent
with known chronic instability, not a new pattern.

## The operator-lowercase class — movement in BOTH directions, exactly as pre-stated

| metric | before (champion+A1) | after (champion+A1+A2-fix-3b) | delta |
|---|---|---|---|
| FalseRefused (n=69, positive) | 71.0% (49/69) | 68.1% (47/69) | **-2.9pp (better)** |
| FalseAnswered (n=13, negative) | 7.7% (1/13) | **0.0% (0/13)** | **-7.7pp (better)** |

**The flagship negative-control fix holds, confirmed live on the full pipeline, this exact run**: the one
flip is `taiwan-3-horizons-lowercase-1` — traced directly (verbatim below) — `entities=[Taiwan China]`
correctly extracted from the lowercase question, and every "China's aspirations" claim that omits Taiwan is
correctly vetoed:

```
question-entity-guard-trace mechanism=entity-match entities=[Taiwan China] admitted=8 entity_filtered=7
verifier-trace claim="China's aspirations are out to 2049." cited_chunk= score=0.0000 class=ungrounded
verifier-trace claim="China's aspirations are out to 2039." cited_chunk= score=0.0000 class=ungrounded
verifier-trace claim="China's aspirations are out to 2025." cited_chunk= score=0.0000 class=ungrounded
verifier-trace claim="China's aspirations are beyond traditional government planning cycles." cited_chunk= score=0.0000 class=ungrounded
```

This is A2's own acceptance criterion, unchanged since its first measurement, still holding after three
further fix cycles and a full architecture change to the census (passage-scale → corpus-scale).

## Every discordant attributed by execution — the frozen 691's 17 fixed / 19 regressed

Per standing practice (`PHASE-A1-MCNEMAR-2026-09-10.md`'s own "every flip inspected" precedent), every
discordant was traced against the real `question-entity-guard-trace`/`verifier-trace` log lines, not taken
at face value.

**19 regressed, classified by direct trace**:
- **9 of 19**: `mechanism=content-fallback entities=[]` — the entity guard extracted NOTHING and admitted
  every candidate unconditionally (`ipa-bulkacq-x1`, `ipa2016-4`, `isc2018-x6`, `ncsc-design-4`, `nsa2023-2`,
  plus 4 more) — by construction, NOT guard-caused; the guard never engaged.
- **10 of 19**: the guard DID narrow the candidate pool (`entity_filtered < admitted`) — but in every one of
  these 10, traced individually, the surviving pool was never fully collapsed (`survived` ranged 3–7 of 8)
  and the actual failure is downstream: either `cited_chunk=` empty, `score=0.0000` (the entailer found no
  match among several genuinely surviving candidates — an entailment/generation miss, not a guard block:
  `isc-iran-x1`, `isc-russia-x1`, `jdp01-4`, `jdp04-x4`, `irr-4`, `isa1994-5`, `isc2021-1`,
  `ncsc-review2025-3`, `jccn125-x1`), or a `class=measured` claim whose own phrasing simply does not contain
  the literal `gold_fact` substring (`isc-iran-x2` — entailed at score 0.9967, still counted FalseRefused by
  the scorer's own strict substring rule, a scoring-precision artifact rather than a grounding failure).
  **Zero of the 19 show the entity guard collapsing the pool to zero survivors** — the one signature that
  would implicate A2-fix-3b's own mechanism directly.

**17 fixed**: 6 via `content-fallback` (vacuous, unrelated to this fix's own mechanism) and 11 via
`entity-match` with genuine extraction — consistent with the corpus-scale census correctly admitting
evidence the passage-scale one would have missed, the fix's own intended effect.

## Ship verdict

Per the standing bar (`PHASE-A1-MCNEMAR-2026-09-10.md`: *"zero regression attributable to the mechanism,
both floors"*): **met, and confirmed against a THIRD floor plus the direct champion+A1 comparison — four
independent, mutually-consistent non-significant results.** Every discordant on the frozen 691 was traced;
none implicates the entity-guard mechanism. The operator-lowercase class shows real, measured improvement
in both directions, with the flagship pinned negative control (`taiwan-3-horizons-lowercase-1`) confirmed
live on the full pipeline.

**A2-fix-3b SHIPS.**

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since 5c4cc3f18
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

No code changed by this file — measurement only. Raw artifacts (not committed, same convention as prior
runs): `/tmp/a2-mcnemar-run/full-after-results.json` (773 rows), `full-after.scd.log`,
`full-after.goldrun.log`, `full_after_segments.json`.
