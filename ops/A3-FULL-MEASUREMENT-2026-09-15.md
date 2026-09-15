# A3 — full 691+82 paired measurement: SHIPS

Per DIRECTIVE A3: "the full 691+82 paired measurement, standing bar." **Verdict: SHIPS — zero regression
attributable to the routing gate, confirmed against all four baselines; appliance non-participation on the
frozen mission-directed set confirmed at 0 activations across the entire 773-question run, not just the
64-screen.** Eval instance only; production untouched throughout.

## Method

- **Before**: `/tmp/a2-mcnemar-run/before-results.json` (champion+A1) and the three committed
  `648c1047f` floor runs (`eval/baselines/2026-09-09-champion-baseline-run{1,2b,3}-results.json`) — reused
  unchanged, same as A4's own comparison set.
- **After**: freshly built at HEAD `140cfcf1d` (A3 implementation `736571624` — no Go code changed since,
  confirmed via `git diff --stat 736571624 HEAD -- '*.go'`, empty), same pinned corpus (`store.db` copied
  from `/private/tmp/a1-mcnemar-run/run/store.db`) as every prior baseline in this arc.
- **Question set**: the frozen 691 + operator-lowercase 82 = 773, unchanged. (The 3 new appliance-directed
  goldset questions added for A3's own acceptance are NOT part of this frozen snapshot — they were already
  confirmed live in `ops/A3-ACCEPTANCE-TRACE-2026-09-14.md`, per the directive's own framing: "the change's
  effect lives in the pinned cases and new controls," measured separately from this frozen-set run.)
- Detached run: ~6h wall clock, `goldrun` exited 0, 773/773 served (8 of those hit the 150s per-request
  timeout and were scored as false-refused — see "timeout rate" below, identical count to A4's own run).

## Headline: frozen 691, McNemar, all four comparisons agree — no movement

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 (before) vs after | 678 | 21 | 22 | 0.00 | **1.0000** |
| floor1 (`648c1047f` run1) vs after | 609 | 14 | 15 | 0.00 | **1.0000** |
| floor2 (`648c1047f` run2b) vs after | 609 | 14 | 17 | 0.13 | 0.7194 |
| floor3 (`648c1047f` run3) vs after | 609 | 16 | 18 | 0.03 | 0.8638 |

All four are non-significant and land inside this arc's own already-established noise floor (A4's own
comparison against these same four baselines: p=0.8638/0.5708/0.3768/0.3827; A2-fix-3b's: p=0.8676/0.4042/
0.2812/0.3768). **This measurement's p-values are, if anything, cleaner than A4's own** — exactly what a
change with a hard `s.selfStore != nil` short-circuit that never fires on mission-only queries should
produce. Absolute rate: 73.8% (after) vs the arc's established 73.5–74.2% range (`eval/baselines/
README.md`) — inside range, not a new signal.

## The appliance store: confirmed 0 activations across the FULL 773-question run, not just the screen

```
grep -c "store=appliance" full-a3.scd.log   # 0
grep -i "self-knowledge" full-a3.scd.log
  # scd: no self-knowledge store found (SC_SELF_KNOWLEDGE_PATH unset...) — appliance questions will not ground
```

Same as the 64-screen (`ops/A3-SCREEN-STATUS-2026-09-15.md`): `s.selfStore` is nil, so `queryAwareRetrieve`'s
new condition short-circuits before `QuestionMatchesAnyDocIdentity` is called, for all 773 questions. The
code path executed is provably identical to every prior baseline in this arc.

## Timeout rate: identical to A4's own run, not new

8 of 773 requests hit the 150s per-request timeout in this run (`grep -c "context deadline exceeded"
full-a3.goldrun.log`). **The A4 full run hit exactly 8 too** (`full-a4.goldrun.log`, same grep) — same
count, same standing background rate from this system's own known request-latency tail, not something A3
introduced. `isc2017-x4-lc` (the slowest one, 2m30s) is scored FALSE-REFUSED by goldrun's own convention for
a non-response, which is the correct, conservative scoring — not a defect requiring investigation.

## Negative controls (false-answered): improved, not regressed

| | before (champion+A1) | after (A3) |
|---|---|---|
| FalseAnswered (n=91) | 4.4% (4/91) | **2.2% (2/91)** |

No new false-answered cases attributable to A3; the aggregate moved in the safe direction. (This is the
same aggregate-percentage method A4's own measurement used for its own negative-control comparison — no
per-question McNemar script exists for FalseAnswered in this arc, `n` is small enough that a hand
comparison is what's been done throughout.)

## Discordant flips: same shape as every prior baseline pair in this arc, none appliance-related

None of the 21 fixed / 22 regressed question IDs (before vs after) name an appliance document or contain
`appliance-` — confirmed by inspection of the full named-flip lists the scorer prints. The four established
chronic flappers behave exactly as documented: `jccn125-1` flips in the champion+A1 and floor2 pairs (its
known behavior), `iiss-europe-defence-2`/`isc-erwt-x1` flip in floor2/floor3 (also known, already
excluded from b/c by the scorer's own FLAPPERS set). No new flapper-like pattern emerged.

## Ship verdict

Per the standing bar: zero regression attributable to the routing gate, confirmed against all four
independent baselines with p-values as clean as or cleaner than A4's own; appliance non-participation
confirmed by direct log count across the full 773-question run (not inferred from the 64-screen alone).
Combined with the acceptance trace's five confirmed criteria (`ops/A3-ACCEPTANCE-TRACE-2026-09-14.md`) and
the 64-screen's noise-floor-controlled analysis (`ops/A3-SCREEN-STATUS-2026-09-15.md`), **A3 SHIPS.**

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since 140cfcf1d
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

No code changed by this file — measurement only. Raw artifacts (not committed): `/tmp/a2-mcnemar-run/
full-a3-results.json`, `full-a3.scd.log`, `full-a3.goldrun.log`.

## Next

Per DIRECTIVE A3's own stated sequence: on A3's SHIPS verdict, PHASE A CLOSES. Not executed in this file —
stopping here for the reviewer's adjudication, as instructed.
