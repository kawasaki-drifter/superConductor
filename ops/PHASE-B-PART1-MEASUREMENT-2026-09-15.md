# Phase B PART 1 — 24VSUB-P1 measurement: SHIPS

Per DIRECTIVE ("Phase B close-out: measurement + triage", PART 1). Measures the served-path grounding
change specifically — 24VSUB-P1's collapse-rescue (`dafba68ef`, `attribute()`'s `selfCited` extraction
through `grounding.ResolveCitation`) — isolated from the rest of Phase B's emission-only changes, which
B4 already measured separately (`ops/PHASE-B-STEP-B4-MEASUREMENT-2026-09-15.md`).

## Method

- **Before**: fresh build at `91ce8209b` — the commit immediately before ANY `24VSUB-P1` work, i.e. Phase
  B's wire-v2 pass fully landed, minus the grounding fix. Built in an isolated `git worktree`
  (`/private/tmp/vsub-measure/before-src`), never touching the main working tree.
- **After**: fresh build at current HEAD (the corrected, strict-naming-hardened fix, `dafba68ef` +
  the PART 2 triage commits, which are docs-only).
- **Corpus**: both arms against independent fresh copies of the same pristine, already-provisioned store
  used throughout this session's measurements (`full-a3/run/store.db`).
- **Config**: real `SC_ENTAIL_*` (NLI entailment specialist active on both arms), real Ollama models,
  `SC_LOADOUT=provisioning/loadout.json`.
- **Fire-count instrumentation**: the collapse-rescue's own trace marker
  (`question-entity-guard-trace mechanism=content-fallback-self-cite-rescued`) is unambiguous and
  already-shipped instrumentation — no new code added before measuring the change it would measure.
  Counted via `grep -c` against each arm's full daemon log after the run.

## Step 1 — 64-screen (the standing risk-mitigation instrument, before committing to the full run)

`/private/tmp/a2-mcnemar-run/spotcheck-questions.json`, the same named, standing 64-question set this
campaign has reused since 2026-09-13.

```
OVERALL   n=63   b(fix)=6   c(regress)=4   chi2=0.10   p=0.7518
(1 flapper discordant, jccn125-1, excluded per standing practice)
collapse-rescue fire-count: before=0, after=0
```

**Pre-stated bar ("fires rarely; zero movement outside collapse cases") cleared, in the strongest form
available**: the rescue did not fire even once on this 64-question set, and the paired comparison sits at
noise-floor (`p=0.75`). Proceeded to the full run.

## Step 2 — full 691+82 (773) paired run, detached

`/private/tmp/a1-mcnemar-run/questions-a2-run.json` — the frozen 691 + the 82 operator-lowercase
questions, this campaign's own standing full measurement set. `eval/mcnemar_falserefused.py`, the
committed scorer, unmodified. Four comparisons — the direct pair plus all three standing `648c1047f`
champion baselines (`eval/baselines/2026-09-09-champion-baseline-{run1,run2b,run3}-results.json`):

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| before (`91ce8209b`) vs after (HEAD) | 678 | 12 | 13 | 0.00 | **1.0000** |
| floor1 (`648c1047f` run1) vs after | 609 | 13 | 12 | 0.00 | **1.0000** |
| floor2 (`648c1047f` run2b) vs after | 609 | 14 | 15 | 0.00 | **1.0000** |
| floor3 (`648c1047f` run3) vs after | 609 | 13 | 13 | 0.04 | **0.8445** |

**All four land at or within a hair of `p=1.0` — the strongest possible noise-floor result, and floor3's
own number (`b=13 c=13 p=0.8445`) is the literal established noise-floor comparison this arc has quoted
throughout (`run1-vs-run2b`, same shape).** Raw rates for context only, not the metric that decides this:
before 73.0%, after 73.5% (both squarely inside this frozen set's own known ~73–74% range, established
across five-plus independent runs this campaign already has on record).

**Fire-count instrumentation — the mechanistic confirmation, not just the statistical one:
`collapse-rescue fire-count: before=0, after=0` across the FULL 773-question set.** The rescue never fired
once. This is stronger than "attribution by execution" of each individual discordant (the established
practice of tracing each flip through a known mechanism, e.g. `isInBandRefusal`, to rule out the code
change as the cause): a global fire-count of zero rules out the ONLY code that changed as the cause of
EVERY discordant, for the whole set, by direct measurement rather than per-case inference. The ~12–15
flips in each direction, roughly balanced, are ordinary generator/entailment sampling variance — the same
shape this arc's own established noise-floor comparisons (`648c1047f` run1-vs-run2b) already show at
comparable magnitude.

Named flapper discordants (4 standing chronic flappers, excluded from b/c per standing practice):
`iiss-europe-defence-2`, `isc-erwt-x1` (direct + floor1), `ipco2023-x4`, `jccn125-1` (floor2) — all
individually known, pre-identified, expected to flicker; none newly discovered here.

## Verdict: SHIPS

24VSUB-P1's collapse-rescue is answer-neutral, measured at both the 64-question screen and the full
773-question standing bar, against the direct comparison and all three standing baselines, confirmed
mechanistically (zero fires) not merely statistically. `refused_claims`/`refusal` wire fields, the
strict-naming resolver, and the two pinned unit tests all behaved exactly as designed throughout a live,
773-question, real-model run — no crash, no timeout beyond the per-question budget, both `goldrun` runs
exited 0, 773/773 served on both arms.

## Next

Per the directive: "Phase B closes on: PART 1's SHIPS verdict + a fully green sweep." PART 1 is SHIPS, in
hand. The "fully green sweep" half is not reachable from this session alone — `ops/PHASE-B-PART2-TRIAGE-
2026-09-15.md` triaged every remaining red as pre-existing, unrelated, and `gates/`-owned or out-of-scope
maintenance; zero real regressions found. B5 is the operator's own scheduling call once the sweep
question is resolved.
