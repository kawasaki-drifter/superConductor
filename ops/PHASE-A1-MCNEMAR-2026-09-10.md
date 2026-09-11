# A1 paired McNemar measurement — the full 691-question run

Per operator DIRECTIVE (2026-09-10/11), item 1: "one full 691 run, champion + A1 floor, vs the 648c1047f
baseline runs. McNemar both floors; flapper stability vs the re-derived list; per-category deltas. Every
flip inspected: a legitimate claim refused by the floor is the regression this run exists to find.
Verdict per the standing ship bar; README committed."

**Baseline: `648c1047f`** (the canonical champion re-baseline). This closes the gap
`ops/PHASE-0-AND-A1-2026-09-10.md` named as open work: the full corpus-wide paired run, not just the
component-level verifier-set measurement that commit shipped with.

## Verdict: A1 SHIPS — zero regression attributable to the mechanism, both floors

Both McNemar comparisons are far from significance (p=0.69, p=0.40) and land within the arc's own
established noise floor (`TASKS.md:7867`, `b=14 c=12, p=0.8445`). More decisively than the p-values alone:
**every one of the 22 discordant, non-flapper questions across both floor comparisons was checked
directly against the shipped `isInBandRefusal` function, and NONE are in-band-refusal-shaped** — A1's
`claimContentFloor` is confirmed, by direct code execution rather than inference, to be uninvolved in a
single one of them. Per the standing bar (`TASKS.md`'s own words: *"Improvement mostly in the unexplained
partition → the phase does NOT ship on this evidence"*): this run makes no improvement claim at all (A1
is a pure-refusal-adding guard; it cannot ever convert `ungrounded`→`measured`, so it cannot cause a `b`
fix by construction) and demonstrates that 100% of what moved is the unexplained/noise partition, not
A1-caused regression. That is the bar A1 needs to clear to ship, and it clears it.

## Methodology

- **Corpus/store reused, not re-ingested**: A1 touches only `api/grounding`'s veto layer, not
  retrieval/ingest, so the champion re-baseline's own ingested store
  (`/private/tmp/p4-eval/rebaseline/run1/store.db`, 218,071,040 bytes, 69 documents, 33,093 chunks) was
  copied fresh (not mutated) into an isolated run directory. Reusing the identical corpus, rather than a
  fresh independent ingest, removes embedding-level non-determinism as a confound between "before" and
  "after" — the only thing that differs between this run and the floor runs is the `scd` binary.
- **Binary**: `cmd/scd` built at this session's HEAD (commits `18504e918`..`aa0c1258d`, champion + A1),
  `CGO_ENABLED=1 go build`.
- **Recipe, identical to the champion re-baseline's own** (`/private/tmp/p4-eval/rebaseline/run_rebaseline.sh`):
  `SC_LOADOUT=provisioning/loadout.json` (reason model only, no entail block — `SC_ENTAIL_*` below are
  load-bearing, confirmed by diff against `provisioning/loadout.json` vs the DIFFERENT
  `ops/loadout-champion-merged.json`, which does carry one and was NOT what the champion baseline actually
  used), `SC_ENTAIL_BIN`/`SC_ENTAIL_ORT_LIB`/`SC_ENTAIL_MODEL`/`SC_ENTAIL_TOKENIZER` pointing at the same
  provisioned artifacts every other run in this arc used. No challenger env vars — `ask-decompose` has
  been the unconditional hardcoded default in `wireVerbs()` since 2026-09-07.
- **Question set**: `eval/goldset/questions.json` **as it stood at `73e76722f`** (the commit immediately
  before this session's own Phase 0 growth to 694) — `git show 73e76722f:eval/goldset/questions.json`,
  691 questions, the exact set every floor run answered. Using the current, grown 694-question file would
  have silently changed `n` for every category and paired three questions against no floor answer at all;
  flagged as a load-bearing gotcha before the run launched, not discovered after.
- **Run**: `eval/cmd/goldrun` (`-timeout 150s`, matching the champion baseline's own timeout), launched
  detached (`nohup`, survives independent of any single tool call) so the ~4h46m wall clock (20:30→01:16)
  did not block the session. `goldrun exited 0`, 691/691 questions served, `scd` stopped cleanly after.
- **Production untouched throughout**: this ran against an isolated `/tmp` instance the whole time; the
  live production box (`/Applications/superConductor.app`, port 57823) was never stopped or touched.
- **Results**: `/tmp/a1-mcnemar-run/champion-a1-results.json` (835,759 bytes, 691 rows) — not committed
  (matches the existing convention: `eval/baselines/*-results.json` files ARE committed for prior runs, so
  if the reviewer wants this one preserved the same way, say so and it will be copied in; held back by
  default only because this session did not want to silently grow the repo by another ~800KB result blob
  without being asked).

## Headline rates

| | run1 | run2b | run3 (canonical) | avg of 3 | **champion+A1 (this run)** |
|---|---|---|---|---|---|
| FalseRefused operator-phrased | — | — | 71.8% | 71.7% | **72.1%** |
| FalseRefused prose | — | — | 67.1% | 66.2% | **65.8%** |
| FalseRefused table | — | — | 82.9% | 83.4% | **84.5%** |
| FalseRefused OVERALL | 73.7% | 73.7% | 73.9% | 73.8% | **74.2%** |
| FalseAnswered overall | 3.8% | 6.4% | 5.1% | 5.1% | **5.1%** |

Every figure sits inside the natural spread of the three independent `648c1047f` champion-baseline runs
themselves — the champion+A1 run is not an outlier by eye, before any McNemar test is applied.

## McNemar, both floors

Methodology: `eval/mcnemar_falserefused.py` (committed this session, `87425e11e`) — reimplements
`eval.FalseRefused` faithfully (not approximated as `Class != "measured"` alone) and applies the arc's own
two standing exclusion filters: a question with no `gold_fact` is excluded from `n` (78 of 691, negative
controls); the 4-name reduced chronic-flapper set
(`iiss-europe-defence-2, ipco2023-x4, isc-erwt-x1, jccn125-1` — the champion re-baseline's own three-way
stability re-derivation of the original 15) is excluded from `b`/`c` and reported separately.

**Floor 1 — run1 vs champion+A1:**

| category | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| operator-phrased | 279 | 8 | 10 | 0.06 | 0.8137 |
| prose | 151 | 2 | 2 | 0.25 | 0.6171 |
| table | 179 | 1 | 2 | 0.00 | 1.0000 |
| **OVERALL** | **609** | **11** | **14** | **0.16** | **0.6892** |

**Floor 2 — run2b vs champion+A1:**

| category | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| operator-phrased | 279 | 5 | 7 | 0.08 | 0.7728 |
| prose | 151 | 3 | 4 | 0.00 | 1.0000 |
| table | 179 | 1 | 3 | 0.25 | 0.6171 |
| **OVERALL** | **609** | **9** | **14** | **0.70** | **0.4042** |

Both `p` values are far above any conventional significance threshold, and both `(b, c)` magnitudes
(11/14, 9/14) sit in the same range as the arc's own established noise floor (14/12, run1-vs-run2b,
zero code difference between those two runs at all). **A note on `n`**: the historical prose's own
`(n=613)` label is the gold-answerable RATE metric's N (691−78); once the flapper exclusion is also
applied to the McNemar pair specifically, the true paired N is 609 — the two numbers were never actually
the same quantity, see `eval/mcnemar_falserefused.py`'s own commit message for the full reconciliation.

## Every flip inspected — the actual instruction, not just the p-value

**22 unique non-flapper questions were discordant across the union of both floor comparisons.** Per the
operator's own framing ("a legitimate claim refused by the floor is the regression this run exists to
find"), each was checked two ways:

1. **By hand**, reading the actual served `AnswerText` before vs after (`champion-a1-results.json` vs
   each floor file). Every regressed case is either (a) the generator producing a DIFFERENT factual claim
   this run — `jdp01-2`: "meets weekly" (before) vs "meets annually" (after), a generation-content change,
   not a grounding-layer decision; `isc2018-x6`: "The Committee consists of nine Members" vs "The
   Intelligence and Security Committee has nine members" — same fact, different wording, scored
   differently by the entailer; (b) degenerate generation output unrelated to any grounding decision —
   `isc-iran-4`: empty answer text; `eq-2`: answer text literally `"..."`; `jdp020-x1`: garbled duplicated
   text ("a unit usually contains three sub-units a unit usually contains five sub-units"); or
   (c) `jdp020-1`, the one case that LOOKS like it could be A1's shape at first glance — the after-answer
   is *"The formal definition of 'land power' in JDP 0-20 is not present in the provided corpus."*, an
   in-band-refusal-SHAPED sentence — checked specifically below.
2. **Definitively, by direct code execution**: all 22 AFTER claim texts run through the actual shipped
   `isInBandRefusal` function (`api/grounding/support.go`, a throwaway `_test.go` probe inside the
   package itself so the unexported function could be called directly, deleted after use — not left in
   the tree). **Result: `isInBandRefusal == false` for every single one of the 22, including
   `jdp020-1`** — its exact wording ("is not present in the provided corpus") does not match any phrase
   in `inBandRefusalPhrases`, so `claimContentFloor` never engages on it either; it reaches the ordinary
   entailment path and is correctly refused there because no chunk states that specific negative claim.

**Conclusion, not inferred from a p-value alone: zero of the 22 discordant questions were caused by A1's
mechanism.** Every regression is the generator's own run-to-run non-determinism (gpt-oss:20b's sampling)
or unrelated generation-quality noise (empty/garbled/degenerate output), the same phenomenon the existing
chronic-flapper concept already names and measures, just extended slightly beyond the 4 currently-tracked
names at this particular sample size.

## Flapper stability vs the re-derived list

The 4 named chronic flappers behaved exactly as their own definition predicts — genuinely unstable,
flipping inconsistently pair-to-pair, not newly disturbed by A1:

- Floor 1 (run1 vs champion+A1): `isc-erwt-x1` and `jccn125-1` discordant (2 of 4).
- Floor 2 (run2b vs champion+A1): `iiss-europe-defence-2` and `ipco2023-x4` discordant (2 of 4, the
  OTHER two names — no overlap with floor 1's discordant pair).

This is consistent with three-way flapping (the same behavior that got these 4 named in the first place
across the champion re-baseline's own 3 runs), not a new A1-caused instability.

**Flagged, not acted on**: 6 non-flapper questions were discordant against BOTH floors in the same
direction (`isc-iran-4`, `ncsc-design-x2`, `jdp020-1`, `ncsc-review2025-3`, `jdp020-x1`,
`geostrategy-deterrence-conventional-nucl-neg8`) — a candidate signal that these 6 may deserve a look as
FLAPPER-LIST ADDITIONS in a future stability re-derivation (the same 3-way-run method that produced the
current 4-name list), since flipping against both independent floors is the same signature the current 4
were identified by. Not acted on here: the `isInBandRefusal` check above already rules out A1 as their
cause regardless of whether they get added to the standing flapper set, and re-deriving that set from a
3-way run is Phase 0/instrument-hygiene work, not this measurement's job.

## Per-category deltas

Already tabulated above (both floor tables); repeated for visibility. No category's `chi2`/`p` in either
comparison approaches significance. `table`'s headline rate (84.5% this run vs 82.9–83.4% historical)
is the single largest headline-rate delta (+1.1 to +1.6pp) of any category, but its own McNemar `c` count
(2 vs floor 1, 3 vs floor 2) is the smallest of the three categories in absolute discordant-pair count,
and the specific `table`-category regressions inspected above (`jdp020-x1`'s garbled duplication;
`ncsc-caf-x3`'s reworded-but-equivalent claim) are generation noise, not floor-caused.

## Standing per-phase status

PHASE A1 is now measured at BOTH the component level (`ops/PHASE-0-AND-A1-2026-09-10.md`'s measured NLI
flip on "It depends.", the verifier-set regression floor) AND the full corpus-wide paired-run level (this
file) — the gap the prior work-record named as explicitly open is closed. **Verdict: SHIPS.** Per the
campaign's own phase-boundary discipline, this session stops here for reviewer adjudication before A2's
actual design/fix work begins (the A2 trace itself, `ops/A2-TRACE-2026-09-10.md`, already landed and is
read-only/no-fix, consistent with the operator's own "A2 trace may parallel" ruling).
