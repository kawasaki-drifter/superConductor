# A3 — 64-question screen: appliance non-participation confirmed; raw class-flux is noise-floor-scale, not concentrated

Per DIRECTIVE A3's measurement plan: "64-screen (pre-state: no movement — the screen never touches the
appliance store)". Ran it against the A3 binary (HEAD `140cfcf1d`, no Go files changed since `736571624`,
confirmed by `git diff --stat` before this run). Raw result did NOT show zero discordance against the A4
screen baseline, so — standing practice — this was traced by execution rather than reported at face value.
Eval instance only; production untouched.

## The literal claim: confirmed, 0/64

`grep -c "store=appliance" spotcheck6.scd.log` → **0**. Boot log for the screen run (identical in both A3
and A4 configs): `no self-knowledge store found (SC_SELF_KNOWLEDGE_PATH unset...) — appliance questions
will not ground`. `s.selfStore` is nil in both configs, so `queryAwareRetrieve`'s new `&&` condition
short-circuits before `QuestionMatchesAnyDocIdentity` is even called — for every one of these 64
mission-only questions, the code path executed by the A3 binary is byte-for-byte the same code path the A4
binary executes. The directive's literal pre-stated claim — the screen never touches the appliance store —
holds without qualification.

## The raw class/refusal flux: 15/64 discordant vs the A4 screen baseline — traced, not assumed

`spotcheck6-results.json` (A3) vs `spotcheck5-results.json` (A4): 15 of 64 questions changed `Class` and/or
`false_refused` between the two runs. Two were traced individually before going further:

- `isc-russia-2`: both runs answer "1994" for the same fact. A4's draft: "The UK introduced its investor
  visa scheme in 1994." — matched a retrieved chunk, `measured`. A3's draft: "The UK launched the
  fast-track residency scheme for wealthy foreign investors in 1994." — same fact, different paraphrase,
  no entailment match against the same retrieved chunk, `ungrounded`.
- `eq-2`: A4's draft names no weapon ("the British Army's main long-range precision rifle..."), A3's draft
  names it explicitly ("The L115A3 entered service..."). Same fact, different specificity, different
  entailment outcome.

Both are downstream of free-text draft generation (Ollama-served), not of anything A3 changed. Since the
code path is provably identical for these questions (previous section), this is exactly the run-to-run
sampling noise this arc has already documented at the full-corpus scale (the `run1`-vs-`run2b` noise-floor
pair earlier in this session: FalseRefused overall p=0.8445, non-significant, at N=691).

## Establishing the noise floor at N=64, not assuming it transfers from N=691

The full-corpus noise floor doesn't tell us the expected discordance count at N=64 — smaller N means more
visible raw flux from the same underlying per-question volatility. Rather than assume, ran a same-binary
control: the A4 binary (`scd-a4`) against the identical 64-question set a second time (`spotcheck5b`), same
store.db, fresh mission-id.

**A4-vs-A4 (zero code change): 7/64 discordant.** `A4-vs-A3: 15/64 discordant.`

Overlap: **6 of the 7** noise-floor questions (`geostrategy-britains-world-4`, `isc-russia-2`, `isc2021-1`,
`jdp04-x4`, `ncsc-design-x2`, `notices-4`) also appear in the A3-vs-A4 discordant list — these are simply
the volatile/borderline-entailment questions in this set, flipping regardless of which binary is asked.
9 questions are discordant in the A3-vs-A4 pair only (`eq-2`, `jccn125-1`, `jcn118-3`, `jdp020-2`,
`jdp200-x2`, `ncsc-design-4`, `ncsc-design-5`, `ncsc-review2023-3`, `ncsc-review2025-3`).

Direction of these 9 (plus the shared 6) is **not one-directional**: of the 15 total, 6 flipped
ungrounded→measured (improved) and 8 flipped measured→ungrounded (worsened, incl. one same-class
refusal-only flip), 1 changed class but not refusal status. A code defect introduced by A3 would be
expected to show a concentrated, one-directional failure mode (e.g., a specific mechanism always losing a
citation); a roughly-balanced bidirectional spread across unrelated document families (isc, jcn, jdp, ncsc,
eq) spanning both directions is the signature of sampling noise, not of a regression.

## What this screen run does and does not establish

**Does establish:** the appliance store's non-participation claim, exactly as pre-stated, with a direct log
count (0) — not inferred from unit tests alone. **Does not establish:** statistical significance of the
raw refusal-rate movement at N=64 — a single A4-vs-A4 draw (n=7) and a single A3-vs-A4 draw (n=15) is not
enough trials to separate "A3 adds a little extra noise" from "this is one draw from a wide noise
distribution," and the bidirectional, non-concentrated pattern argues against a real regression without
settling it definitively. The directive already anticipated this: the screen is "cheap sanity," and **the
full 691+82 paired McNemar measurement against all 4 established baselines is the standing bar** — properly
powered, with an actual significance test, which is what determines A3's verdict, not this screen.

## Verification

```
grep -c "store=appliance" spotcheck6.scd.log        # 0
CGO_ENABLED=1 go build ./...                         # clean (no code changed this file)
sh scripts/citations.sh --check                      # violations=0
```

No product code changed by this file. Raw artifacts (not committed):
`/tmp/a2-mcnemar-run/spotcheck5-results.json`, `spotcheck5b-results.json`, `spotcheck6-results.json`,
`spotcheck{5,5b,6}.scd.log`, `spotcheck{5,5b,6}.goldrun.log`.

## Next

Proceed to the full 691+82 paired McNemar measurement against all 4 baselines, per the directive's own
stated sequence — the properly-powered test that actually adjudicates A3, not this screen.
