# REVIEWER MECHANICAL CHECK — spot-check sample, 24RETR-P21 Phase 1 addendum

**What this file is:** a per-item mechanical review of `HUMAN-VERIFICATION-SAMPLE-spotcheck.md` by the
REVIEWER MODEL (chat lane), performed at operator word 2026-09-19. **What it is not: the human
verification step.** The human file's tick-boxes are deliberately left empty. A fourth decorrelated
model (distinct from the builder and both ensemble voters) has value as a check — it is recorded here as
exactly that. If the operator countersigns this review as sufficient, that is an operator waiver of the
human step and must be recorded as such (one line, dated) — the training-data manifest and MBOM must
never say "human-verified" on the strength of this file alone.

## Per-item verdicts

| item | pos preserves all facts | neg changes exactly the named value | notes |
|---|---|---|---|
| 1 (Skynet 2013) | YES (D1 artifact) | YES (2013→2016) | |
| 2 (Dreadnought £2bn 2022) | YES (D1) | YES (2022→2025); £2bn correctly untouched | |
| 3 (SDR NATO-first 2025) | YES (D1) | YES (2025→2028) | |
| 4 (CAGE 2015) | YES (D1) | YES (2015→2018) | |
| 5 (S3NS 2021) | YES (D1, D2) | YES (2021→2024) | |
| 6 (lockdown 23 Mar 2020) | YES (D1) | YES (year-in-date 2020→2023) | |
| 7 (GCHQ warrants 2021) | YES (D1) | YES (2021→2024) | |
| 8 (s.77 warrants 2022) | YES (D1) | YES (section 77→78; 31 and 30 correctly untouched) | best-shaped item: incidental vs load-bearing done right |
| 9 (IPCO two-year 2024/2025) | YES (D1) | YES (second year 2025→2028, leading 2024 retained) | pos is the ensemble-split case (gpt-oss YES / olmo NO) — DROPPED not mislabelled, exactly the designed behaviour |
| 10 (Rt Hon. Mactaggart 2016) | YES (D1) | YES (2016→2019) | post-fix item; "Rt Hon." survives intact |

**Verdict: construction sound, 20/20 claims — no content loss, no corruption, every perturbation
matches its label — SUBJECT to fixing D1 before any scale-up.**

## Systematic defects (fix before Phase 2 labelling at scale)

- **D1 — splice punctuation artifact, 20/20 claims:** the reorder retains the source sentence's terminal
  full stop mid-claim ("…infrastructure**., in 2013.**"). Cosmetic per-item, systematic in aggregate:
  real drafted claims never carry this shape, so 15–30k such positives skew the student's input
  distribution. Fix: strip terminal punctuation from the fronted clause before appending. Ensemble
  labels are unaffected (both voters evidently judged content) — no re-labelling of this sample needed,
  but the Phase 2 builder regenerates with the fix.
- **D2 — source-extraction glue propagates:** item 5 carries "Frenchgovernment" (missing space) from the
  chunk text into both claims. Not a construction bug — the splice is premise-faithful, and
  premise-consistent typos are harmless for NLI pairs — but worth a cheap whitespace/dictionary screen
  in Phase 2 so extraction junk doesn't accumulate in the manifest. LOW priority.
- **D3 — abbreviation guard is a fixed list (builder already flagged):** "Rt Hon." is patched; "No.",
  "para.", "e.g.", "Dr", "Lt Col.", "Op." are the same shape waiting to fire on this corpus. Endorse
  the builder's own caution: fuzz the splitter over the full corpus and flag sentences ending in short
  tokens before Phase 2, rather than growing the list defect by defect.

## Secondary observation (not this check's brief)

All 20 ensemble verdicts shown are correct for the constructed ground truth (pos YES·YES ×9, one
designed drop; neg NO·NO ×10) — independently consistent with the addendum's 100%-precision claim on
this stride sample.

— reviewer (chat lane), 2026-09-19. Left uncommitted with the rest of the Phase 1 addendum set, per the
builder's gate: commits follow the operator's disposition of the human step.
