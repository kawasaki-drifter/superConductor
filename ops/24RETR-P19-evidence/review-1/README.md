<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
# 24RETR-P19 review pass 1 — the rescued cohort's live fate

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
Reviewer's own artifacts (run against `../goldrun-v2/after-run/scd.log` and
`../goldrun-v2/after-arm-results.json` / `before-arm-results.json` — the corrected, authoritative
after-arm from `../goldrun-v2/`), verifying and correcting the builder report's §5 efficacy story.
See the builder report's own §7 at repo root for the full corrected account; this directory
is the evidence it cites.

**The finding, in one sentence**: the builder report's "draft-stage noise swallowed the fix's
effect" explanation was correct for the general 18/18 discordant churn, but WRONG for why the
fix's own 45-question rescued cohort specifically failed to convert to fixed answers — that cohort
drafted claims and cleared the widened `entityGuard` live, then hit a SEPARATE wall: the whole-chunk
<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
challenger entailer scored every candidate `0.0000`, zero exceptions in the sampled 23. The rescued
questions transferred from the guard bucket into the entailer bucket (that reserved id's own
territory), not into noise.

## Files

- `p19_review.py` — traces the live after-run fate of all 45 guard-rescued IDs (from
  `../mechanism-probe/`'s own `replay-out.txt`, reproduced here) against the real funnel log:
  43 show every candidate scoring `0.0000` live; 1 (`ncsc-review2023-6`) initially looked like a
  downstream veto but its 0.997 score belongs to an UNRELATED claim on the same question (a
  percentage-increase claim, not the number-bearing one the guard rescued) — the number-bearing
  claim zeroed exactly like the other 43; 1 (`jdp200-2`) is genuine draft-content variance
  (`measured` but the wrong fact). Also independently reproduces the report's own FR/FA headline
  numbers from the raw results files (564/686→564/686 b=18/c=18; FA 7→4, `ipco-annual-report-2024-neg51`
  the one new negative) — confirms the report's arithmetic before building on it.
- `build_live_probe.py` — rebuilds a probe input, in the SAME shape `mechanism-probe/` uses, but
  from the LIVE after-run's own drafted claims (not the frozen pre-fix triage claims) plus the
  live admitted chunks' real text and `doc_id` — `live-claims-probe.json` (43 questions, the 43
  from `p19_review.py`'s "all zero" bucket minus the two non-zero-fate cases). This is the
  apples-to-apples test of whether the widened guard rescues the ACTUAL drafts this run produced,
  not just the historical triage claims.
- `live-claims-probe.json` — that rebuilt probe input.
- `live-probe-replay-output.txt` — `mechanism-probe/replay_entity_guard.go` (the SAME Go program,
  unmodified, real exported functions) run against `live-claims-probe.json`: of the 43 live-drafted
  claims, **23 pass the widened guard** (0 monotonicity violations, consistent with every other
  run of this replay). This is the builder's own tool, independently re-run by the reviewer and
  reproduced again by the builder while amending the report — same 23 ids, byte for byte.
- `p19_fallback_check.py` — the IN-RUN proof: of the 23 guard-passing live IDs, 2
  (`eq-2`, `eq-x4`) show `used_fallback=true` in the real `attribution-candidate-trace` log.
  `usedFallback` can only be `true` after `ChunkEntailmentScoreTruncatedDocScoped`'s primary-premise
  `Entails` call returns `ErrWouldTruncate` — which happens strictly AFTER `entityGuard` has
  already passed (entityGuard is `ChunkEntailmentScore`'s FIRST precondition, checked before the
  Entailer is ever called). So these two are not an inference from a second, independent
  reimplementation — they are the real production code, in the real run, proving the guard passed.
  Also: of the 23, **zero** have any candidate scoring in `(0, 0.5)` — every one is either `0.0` or
  (for the 2 fallback cases) resolved by a retried call; there is no "near miss" shape here, the
  challenger entailer flatly does not entail these (premise, claim) pairs.
- `review-1-output.txt` — combined stdout of all three Python scripts, one file, for a single-glance
  read.

## What this does NOT show

<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard to chunk-or-document scope, not yet a filed row -->
<!-- PROSPECTIVE: 24RETR-P20 — the entailer-stage bucket, reserved, not yet a filed row -->
This is 43 (then 23) of the 45 guard-rescued cohort, sampled from ONE after-run. It is not a claim
that 100% of this docket's guard rescues always hit the entailer wall — only that, in this run, at
this rate, they did. The reserved successor's own investigation should establish the rate more
precisely (ideally with a `zero_reason` field distinguishing guard-zero from non-entailment from
error from truncation on the `attribution-candidate-trace` line itself, rather than requiring this
kind of offline replay to disambiguate).
