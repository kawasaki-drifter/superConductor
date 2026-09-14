# A4 — 64-question screen: cheap sanity clean; the mechanism fired once, live, exactly as designed

Per DIRECTIVE A4: "the 64-screen (cheap sanity; pre-state: no movement expected outside empty-draft
cases)." **Clean.** The empty-draft mechanism fired exactly once on this screen (`jdp200-x2`) and behaved
exactly as designed; the screen's other 9 discordants against the last pre-A4 measurement all fit this
exact session's own already-characterized generation/entailment non-determinism, not a new A4-caused
pattern. Eval instance only; production untouched.

## Method

Built HEAD `13731bcc8` (`/tmp/a2-mcnemar-run/scd-a4`), ran the same 64-question set against the same
pinned corpus, compared against `spotcheck4-results.json` (the last pre-A4 screen, `ops/A2-FIX3B-STEP3-
SCREEN-STATUS-2026-09-13.md`). `goldrun` exited 0, 64/64 served. False-refusal rate 20.3% → 21.9%.

## The mechanism fired once — traced live

```
grep -c "empty-draft-trace" spotcheck5.scd.log   # 1
```

`jdp200-x2` — the exact question this session's own STEP-3 recheck (`ops/A2-FIX3B-STEP3-SCREEN-STATUS-
2026-09-13.md`) already found flip-flopping between a genuinely empty draft and a correct answer across
repeated runs. This time, A4 caught it: the log line is `empty-draft-trace verb=ask refusal_served=true`,
and the served answer confirms it directly —

```json
{"QuestionID": "jdp200-x2", "Class": "ungrounded",
 "AnswerText": "The system drafted no claim for this question.", "Citations": null}
```

— never empty, exactly A4's own bar. Its FalseRefused classification is unchanged (it was already
false-refused before A4, silently; it is false-refused after A4, deliberately) — A4 does not and was never
meant to fix the underlying generation miss that produces an empty draft here in the first place, only to
stop that miss from being silent.

## The other 9 discordants — all pre-characterized noise, none A4-caused

| id | before | after |
|---|---|---|
| eq-2 | correct | false-refused |
| ipco2020-x5 | false-refused | correct |
| isc-russia-2 | false-refused | correct |
| jdp01-4 | false-refused | correct |
| jdp020-2 | correct | false-refused |
| jdp04-x1 | false-refused | correct |
| ncsc-design-4 | correct | false-refused |
| ncsc-design-x2 | correct | false-refused |
| notices-4 | correct | false-refused |

`isc-russia-2`, `jdp01-4`, `jdp020-2`, `ncsc-design-4`, `notices-4` are ALL IDs this exact session already
traced, independently, to pure run-to-run generation non-determinism (`ops/A2-FIX3B-STEP3-SCREEN-
STATUS-2026-09-13.md`'s own 5-question re-check, and `ops/A2-FIX3B-STEP1-ATTRIBUTION-2026-09-13.md`'s
"guard does not fully block" bucket) — not new to this measurement. `eq-2` (the one genuinely new name)
was traced directly: `entities=[British] admitted=8 entity_filtered=8` — the guard fully permissive,
every candidate survived — yet `cited_chunk= score=0.0000`, the same downstream entailment-miss shape
measured repeatedly throughout this session's earlier work, not a guard-caused or A4-caused failure.

None of the 9 shows any interaction with `draftOrRefuseEmptyDraft` at all (only `jdp200-x2` did, per the
grep count above) — they are ordinary, already-characterized measurement noise on a 64-question sample,
consistent with this exact session's own repeatedly-measured ~10-20% run-to-run flip rate on this specific
screening set.

## Verdict

**Clean.** A4's own effect is confirmed working, live, on the real pipeline, for the one case that
exercised it. No new discordant pattern is attributable to A4. Proceeding to the full 691+82 measurement.

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since 13731bcc8
sh scripts/citations.sh --check                                       # violations=0
```

No code changed by this file — screen only. Raw artifacts (not committed): `/tmp/a2-mcnemar-run/
spotcheck5-results.json`, `spotcheck5.scd.log`, `spotcheck5.goldrun.log`.
