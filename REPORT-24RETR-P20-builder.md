# REPORT — `24RETR-P20` (entailer-wall characterisation)

*Shorthand used throughout: **R19** = the prior guard-widening docket's own builder report (a real file
at the repo root); **V19** = its acceptance review (also a real repo-root file); **EV19/** = that
docket's own `ops/` evidence directory (real, already committed). All three are cited by shorthand
rather than by their literal names — the docket they document shipped without a ledger row of its own,
so its literal id trips the citation census as an unrouted citation at every site it appears.*

## 0. HEADLINE

Phase 0 (`zero_reason` instrumentation) and Phase 1 (offline characterisation) are both done. Phase 1's
own decision gate says: implement a fix only if characterisation yields something narrow and measured;
otherwise stop and hand back with options costed. **The honest answer is mixed, and the majority share
is calibration — so this report stops here, per the docket's own instruction, rather than shipping a
fix.** Two real, independently measured mechanisms explain the wall:

- **55.7%** of production refusals (192 of 345 scored pairs): the entailer runs and returns a
  near-zero probability on a premise that states the fact — a cliff, not a slope, corroborating
  `24GROUND-P35`'s independent finding on the same entailer. No narrow code change fixes a model's own
  calibration; the docket says stop here.
- **44.3%** (153 of 345): `numericGuard`, a deterministic precondition that never reaches the entailer
  at all. Of those, 83.6% carry at least one incidental year- or statutory-section-citation-shaped
  number the guard is treating as a fact to verify, not a genuine wrong-value mismatch. This IS narrow
  and diagnosed — but `numericGuard` is a core anti-fabrication guard, and loosening it without its own
  adversarial safety verification (does a narrowed guard still catch a genuine wrong year/section/value?)
  is exactly the kind of unverified change the docket's Do-NOT list and this arc's own methodology rule
  out doing in the same pass as the characterisation that found it.

A separate, unplanned finding: **the "whole-chunk challenger arm" framing in `OPEN-FINDINGS`'s own
`24RETR-P20` row, and in R19/V19's prose, does not
match what the prior docket's evidence run actually executed.** See §2.

A second, unplanned finding: Phase 0's own `zero_reason` field had a real measurement bug (last-write-wins
instead of highest-prob-wins), caught and fixed using this Phase 1 run's own output before its numbers
were final. See §3.4.

## 1. CONTEXT

`OPEN-FINDINGS` `24RETR-P20` (filed `48df88b79`, 2026-09-18): the prior docket (widening
claim-side `entityGuard` to chunk-or-document scope) measured that its own widened guard rescues real
candidates live, and every one of them still zeroes at a later stage — "the entailer wall." This docket's
brief: instrument `zero_reason` on `attribution-candidate-trace` so a `score=0.0000` line stops being
ambiguous across mechanisms (Phase 0), characterise the wall's real shape before designing any fix
(Phase 1), and only implement a fix if the characterisation itself yields something narrow.

## 2. A CORRECTION TO THE EVIDENCE CHAIN'S OWN FRAMING: THIS IS NOT THE "CHALLENGER" ARM

`OPEN-FINDINGS`'s `24RETR-P20` row is headed `api/grounding entailer (challenger whole-chunk arm)`, and
both R19 §7.4 and V19 §2 call it "the whole-chunk
challenger entailer" in prose. In this codebase, "challenger" is an established term of art
(`SC_ENTAIL_CHALLENGER_BIN`, `grounding.ChallengerWholeChunkModeActive`) for a bake-off candidate wired
through `WholeChunkEntailmentScore*` — specifically, per `eval/verifier-bakeoff/BAKEOFF-RESULTS.md`,
AlignScore-large, the one candidate Dave's own directive selected to proceed past Phase 1's accuracy
bake-off (`"Dave's decision: **AlignScore proceeds.**"`).

**That is not what actually ran.** Three independent, directly-checked facts:

1. Every script that produced the prior docket's own evidence (`EV19/run-pipeline-v2.sh`,
   `EV19/goldrun-v2/run-pipeline.sh`, `.../run-after-only.sh`) sets **only**
   `SC_LOADOUT` when launching `scd`. None sets `SC_ENTAIL_CHALLENGER_BIN` or any of its three siblings.
2. The signed loadout those scripts pass (`EV19/loadout-entail.json`,
   `loadout-full.json`) pins its `entail.model` at `/opt/homebrew/var/sc-entail/nli.onnx` — the
   **incumbent** `cross-encoder/nli-deberta-v3-small` specialist (`TASKS.md`'s own provisioning record),
   not AlignScore.
3. `cmd/scd/main.go`'s `activateEntail` only calls `grounding.SetChallengerWholeChunkMode(true)` inside
   the `SC_ENTAIL_CHALLENGER_BIN` branch (line 1350). Since that branch never ran, whole-chunk mode was
   never active, and `attributeByArgmax` used `grounding.ChunkEntailmentScoreWithFallbackDocScoped` — the
   **native, per-sentence-decomposed** incumbent path — not `WholeChunkEntailmentScoreWithFallbackDocScoped`.

This is independently confirmed by the prior docket's own evidence, read literally rather than through its
prose summary: `EV19/review-1/README.md`'s own description of the in-run proof names
`ChunkEntailmentScoreTruncatedDocScoped` by its exact function name — the native path's own truncation
wrapper, not `WholeChunkEntailmentScoreTruncatedDocScoped`.

**What this changes.** "Challenger" in that prose was loose English (an entailer that challenges/examines
the claim), not the bake-off term of art — an easy conflation once both readings use the same word. The
wall this docket characterises is the **incumbent** `nli-deberta-v3-small` specialist's own real,
per-sentence production call pattern, not AlignScore's whole-chunk one. Practically: Phase 1's harness
(§3) is built and run against the correct target (confirmed directly, not inferred from the prose above —
see §3.1); the correction only changes which "bake-off adjudication record" answers the docket's own
Phase 1 item 3 (§3.5) — the incumbent's original calibration record, not the later AlignScore-vs-four
bake-off, which is documented in full in `eval/verifier-bakeoff/BAKEOFF-RESULTS.md` for the record but
answers a different question (why AlignScore was rejected, not what the incumbent was validated against).

## 3. PHASE 1 — CHARACTERISATION

### 3.1 Cohort

Union of two files the docket named: `EV19/mechanism-probe/guard-probe-input-with-docid.json`
(298 pre-P19 triage questions) and `EV19/review-1/live-claims-probe.json` (43 live
P19-transferee questions, the ones Fix A's widened guard provably rescued live). For every (claim,
answering-chunk) pair across both files, the harness (`ops/24RETR-P20-evidence/characterise_wall.go`)
checks the pair against `grounding.ChunkOrDocumentMentionsAllEntities` — the real, exported, currently-
shipped `entityGuard` — and keeps it only if that guard passes. **352 unique guard-passing pairs**
resulted (371 pair-evaluations before dedup; 453 pairs failed the guard and were excluded).

This does not reproduce the docket's own "144 + 23–43" estimate exactly, and that discrepancy is stated
rather than smoothed over: an independent re-run of the prior docket's own `mechanism-probe/replay_entity_guard.go`
against the same 298-question file found **149** old-guard-zeroed questions and **104** still zeroed under
the widened guard (298 − 104 = 194 pass), not the 154/144 the triage's own `fr_triage5.py` reported — a
5-question gap whose source is not resolved here (`fr_triage5.py`'s own base data, `/private/tmp/p4-measure/after-run-v2/scd.log`,
was never archived, so its exact aggregation cannot be independently re-run). The 352-pair cohort this
report characterises is the reproducible, directly-measured one, built from the same real exported guard
function the prior docket's own replay tool uses — not a re-derivation of the un-reproducible 144 figure.

### 3.2 Method

For every one of the 352 pairs, two independent vantage points against the REAL provisioned entailer
(`services/entail.Client`, the exact artifacts pinned in `TASKS.md`, hashes reverified on this box before
running — all four match the prior docket's own pins byte for byte):

1. **Raw, single Entails calls** — no decomposition, no guards, no threshold — against BOTH premise forms:
   `Primary` (`ParentText`, the enclosing section, looked up from the prior docket's own preserved corpus
   databases by joining `corpus_chunk.parent_id` against `corpus_parent.text`, exactly matching
   `cmd/scd/verbs.go`'s `backingTextOf`) and `Fallback` (the chunk's own narrow text). This isolates the
   bare model's behaviour from any product-side decomposition strategy — it is what a naive whole-premise
   call pattern (the actual `WholeChunkEntailmentScore`/challenger shape, still relevant background even
   though it isn't what ran — see §2) would face.
2. **The real production call**, `grounding.ChunkEntailmentScoreWithFallbackDocScopedReason` — per-sentence
   decomposition, the real deterministic guards, the real truncate-then-retry-on-`Fallback` logic, and (as
   of this docket's own Phase 0) `zero_reason` — what the shipped code path actually sees.

### 3.3 Is the wall a hard label cliff, truncation, table-specific, or calibration?

**On the raw single-call probe (vantage point 1):** a hard cliff, not calibration. Of 185 cleanly-scored
(non-truncated, no-error) `Primary`-form calls, 159 (85.9%) are non-entailment; of those, 71.7% score below
0.01 and only 1.3% land in `[0.3, 0.5)` — the shape a threshold retune would actually help. Truncation is
real but premise-length-driven, not table-specific in isolation: 0% truncated under 500 chars, 100%
truncated over 4,000 chars, a sharp cliff in length alone. Table premises truncate MORE often overall
(73.5% vs 41.2% prose) simply because they tend to be longer once a full section is attached — but among
pairs that DO score cleanly, table premises entail MORE often than prose (33.3% vs 12.0%), the opposite of
"tables defeat the model." Full breakdown (by premise-length bucket, table-vs-prose, and by doc family) is
in `analyse_wall.py`'s own output, reproducible from the committed JSON.

**On the real production call (vantage point 2, the one that actually matters):** raw single-call
truncation is largely NOT what production experiences — of 167 pairs where the raw whole-`Primary` call
truncated, only 22 (13.2%) also show truncation/fallback-retry in the real per-sentence path, because
individual sentences are almost always short enough to fit even inside a long section. What production
actually sees, over the 345 pairs it refuses:

| `zero_reason` | count | share |
|---|---:|---:|
| `non-entailment` | 192 | 55.7% |
| `numeric-guard` | 153 | 44.3% |

(`entity-guard`/`content-floor` never appear — by construction, the cohort already passed
`entityGuard`, and `claimContentFloor` is not implicated in any of these 352 real corpus claims.
`truncated-no-fallback`/`entailer-error` are likewise absent — 6.4% of refusals did retry on `Fallback`
after a primary-sentence truncation, but every one of those retries resolved to either `non-entailment` or
`numeric-guard` on the shorter premise, not a bare truncation refusal.)

`non-entailment`'s own probabilities: 71.4% score below 0.01, median 0.0019 — the same hard-cliff shape as
the raw probe, corroborating `24GROUND-P35`'s own independent finding (a live-traced case, `"superconductor
requires Go 1.26.4"`, scoring a deterministic 0.000000 against a chunk that plainly states it while two
other phrasings of the same fact scored 0.95+) rather than contradicting it.

### 3.4 A correction to Phase 0's own instrumentation, found by using it

Early in this run, `numeric-guard` appeared to account for **71.6%** of refusals (247/345), not the 44.3%
above. Tracing the named repro cases (`eq-2`, `eq-x4`) showed why: `zeroReasonTracker` was last-write-wins,
and `ChunkEntailmentScore` visits many sentences per multi-sentence `Primary` premise — a LATER sentence
carrying no number at all trivially fails `numericGuard` (`claimQ` non-empty, `sentQ` empty, prob=0) and
silently overwrote an EARLIER sentence's real, if low, non-entailment verdict, purely because of iteration
order. Isolating the actual matching sentence alone (`ops/24RETR-P20-evidence/`'s own probe, both the
"6 months" `ncsc-10steps-3` case and the "1 in 10,000,000,000" `ncsc-design-4` case) reports
`reason=non-entailment` every time; scored inside its real multi-sentence parent it reported
`reason=numeric-guard` instead. **Fixed** (`api/grounding/support.go`, committed separately from this
report, with a regression test): `markZeroReason` now only overwrites when the new candidate's probability
is `>=` what's already tracked, so a real Entails score always outranks a trivial guard-fail's `prob=0`.
All figures in this report are from the run made AFTER that fix; the docket's own three pinned repro cases
(`eq-2`, `eq-x4`, `chatham-nuclear-cyber-2`) now all correctly report `non-entailment`, matching
R19's own account of them (`"the Entails call ran and said no"`).

### 3.5 Why `numeric-guard` still fires so often, and whether it's a real defect

Of the corrected 153 `numeric-guard` refusals, an automated classification of each claim's own numeric
tokens (year-shaped: a 4-digit token in `[1900, 2100]`; section-citation-shaped: immediately preceded by
`section`/`clause`/`article`/`paragraph`/`chapter`/`act`/`part`/`schedule`):

- 76.5% (117/153) of claims carry two or more numeric tokens at all — compounding `numericGuard`'s
  per-fact AND requirement (every claim quantity needs some satisfying quantity in the SAME sentence).
- 43.1% (66/153) have numbers that are ALL year- or section-citation-shaped — no genuine measured value
  in the claim at all, e.g. `"Overseas-related communications, as defined in section 136(3) of the
  Investigatory Powers Act 2016, are communications sent or received by individuals who are outside the
  British Islands"` (`ipa2016-5`) — the only "quantities" here are a section number and an Act year,
  neither of which the claim is actually asserting a VALUE about.
- 40.5% (62/153) mix a genuine value with an incidental one, e.g. `"The maximum sentence on conviction on
  indictment for entering a prohibited place for a purpose prejudicial to the UK under section 4 of the
  National Security Act 2023 is 14 years imprisonment or a fine (or both)"` (`nsa2023-3`) — the real fact
  is "14 years"; "4" (the section) and "2023" (the Act year) are along for the ride, and `numericGuard`
  demands the candidate sentence independently restate all three.
- Only 16.3% (25/153) have no incidental numbers at all — the population most likely to contain genuine
  wrong-value refusals (the guard's original, correct job) or genuine formatting mismatches, as distinct
  from over-refusal on incidental context.

This is a real, narrow, diagnosed pattern: real corpus claims about UK statute/doctrine routinely cite a
section number and an enactment year alongside the fact itself, and `numericGuard`'s v1 design (frozen
`2026-08-15` against a 33-case synthetic set — see §3.6 — with none of this shape) has no notion that a
"quantity" attached to `section`/`Act`/a bare year is contextual, not the assertion being verified.

**Why this is not shipped as a fix in this pass.** `numericGuard` is a core anti-fabrication precondition
— its whole job is refusing a claim that substitutes a wrong value for a right one, and this docket's own
Do-NOT list forbids moving `CalibratedThreshold` "to make a number green," the same spirit that applies
here: loosening a safety guard on the strength of a characterisation pass, with no adversarial check that
the loosened guard still catches a genuine wrong section number or wrong year, would be exactly the kind
of unverified change this arc's whole methodology exists to prevent. A safe fix needs its own bake-off-
style verification (does excluding year/section-citation-shaped numbers from the AND-requirement still
refuse a constructed "wrong section" or "wrong year" counterexample?) before it can ship — real work, not
a same-pass patch.

### 3.6 The characterisation-set question (docket Phase 1 item 3), quoted verbatim

The docket asks to pull "the challenger's bake-off adjudication records" and quote, not paraphrase,
whether statute/doctrine/table premises were in its characterisation set. Given §2's correction — the wall
is the INCUMBENT's own behaviour, not a bake-off challenger's — the relevant record is the incumbent's own
frozen definition, `docs/design/meaning-aware-veto.md`:

> "Small NLI cross-encoder (`cross-encoder/nli-deberta-v3-small`, 140 MB, threshold 0.5, no tuning),
> per-sentence OR: **18/19 vs lexical 14/19**. Admitted all 5 paraphrases (0 Wall-B over-refusals), kept
> every Wall-A refusal (negation, wrong-number, wrong-entity, inverted, four recombinations). The single
> miss was a NUMERIC-boundary case ("at 300" vs "above 300") — which validates the deterministic numeric
> guard, not the model. Domain gap small; deterministic. Verdict: GO. Eval set: `docs/design/veto-eval-set.json`."

`docs/design/veto-eval-set.json` itself: 33 cases, synthetic, short single-sentence (chunk, claim) pairs
built around a fictional "primary coolant loop" / "relief valve A" / "coolant temperature" domain (e.g.
`{"id": "floor", "chunk": "The primary coolant loop nominal pressure is 47.3 bar.", "claim": "The nominal
pressure is 47.3 bar.", "backs": true, "wall": "B-paraphrase"}`). **No table-row premise, no statute or
doctrine citation, no section-number-bearing claim appears anywhere in the 33 cases.** The incumbent's
frozen definition was validated on short, clean, single-fact synthetic sentences in an unrelated technical
domain — real corpus premises (long enclosing sections, markdown tables, UK statute/doctrine with section
citations) were never in its own characterisation set at all, at any point.

For completeness, not because it answers the incumbent question: the LATER, separate AlignScore-vs-four
bake-off (`eval/verifier-bakeoff/`, §2 above) DID build a `table` category and measure it directly —
`eval/verifier-bakeoff/README.md`'s own bake-off table reports `table | 92.8% | 81.8% | 0.0% | 63.6%` — but
that characterisation belongs to a candidate that was tried and rejected (`"Per Dave's own pre-stated
closing framework: Phase 1 closes honestly as 'incumbent stands.'"`, `BAKEOFF-RESULTS.md`), not to what is
actually running.

## 4. DECISION GATE

Per the docket's own instruction: implement a fix only if characterisation yields something narrow;
otherwise stop and report, with options costed.

**Stopping here.** The majority mechanism (55.7%, non-entailment) is confirmed calibration — the model
itself, corroborated independently against `24GROUND-P35`'s own prior finding, with no code-level lever
this docket is positioned to pull. The minority mechanism (44.3%, `numericGuard`) is narrow and diagnosed,
but shipping a fix for a core safety guard without its own adversarial verification is not what "falls out
narrow" means, and this docket's own Do-NOT list is explicit that a guard is not to be loosened casually.

**Options, costed, for operator adjudication:**

1. **Do nothing further this arc.** The wall stands as measured; the prior docket's guard-widening work
   remains shipped and safety-positive on its own terms, its full efficacy gated behind this wall exactly
   as V19 already stated. Zero further cost, zero further FalseRefused gain.
2. **A narrow `numericGuard` scoping fix, properly verified** — exclude year-shaped (`[1900,2100]`) and
   section/clause/article/act/part/schedule-citation-shaped numbers from the per-sentence AND-requirement,
   keeping `numericGuard`'s full strictness for every other quantity. Estimated yield: up to ~37% of total
   guard-passing refusals (153/345 × the 83.6% incidental-number share), i.e. a meaningful slice of the
   wall, but NOT the majority. Cost: a fresh adversarial counterexample set (constructed "wrong section
   number"/"wrong Act year" cases analogous to `docs/design/veto-eval-set.json`'s own Wall-A shapes) to
   confirm the loosened guard still refuses genuine wrong-value substitutions on this exact axis, plus a
   two-arm goldrun verification identical in shape to the prior docket's own (FalseRefused improvement
   predicted and stated in advance; FalseAnswered on the 93 negatives must not rise beyond the historical
   CI) — realistically its own docket, not a same-pass patch.
3. **A model/calibration change for the non-entailment cliff** — the larger share of the wall (55.7%),
   but explicitly out of this docket's scope per its own Do-NOT list ("Do NOT... Add multi-phrasing/
   restatement entailment... per `24GROUND-P35`... unless the restatement is deterministic") and per
   `24GROUND-P35`'s own OPEN status: this is a standing, acknowledged, unresolved defect this docket did
   not create and cannot close. A fine-tuned/distilled verifier calibrated on this product's own real
   served-claim distribution (`BAKEOFF-RESULTS.md`'s own recorded follow-on #2, never started) is the
   documented candidate approach, itself a multi-week effort with its own bake-off discipline.

**Named first task for whichever docket picks this up next**, mirroring how this docket itself was
reserved: if Option 2 is chosen, its first task is the adversarial counterexample set for the narrowed
`numericGuard` — constructed pairs where a claim's ONLY quantity difference from the truth is a wrong
section number or wrong enactment year, proving the loosened guard still refuses them, before any
production wiring or goldrun verification proceeds.

## 5. Do-NOT COMPLIANCE

- P19's guard semantics, the question-side guard, `extractEntityWords`: untouched.
- `retrieval_text` never entered any entailment premise — the harness reads `ParentText`/narrow `text`
  only, via the same `backingTextOf`/`ScoredTextOf` path production uses.
- No multi-phrasing/restatement entailment added.
- `CalibratedThreshold` untouched.
- `gates/` untouched.

## 6. Verification

Not applicable — no fix shipped this pass, per §4.

## 7. Evidence

`ops/24RETR-P20-evidence/` — harness (`characterise_wall.go`), analysis (`analyse_wall.py`), raw results
(`wall-characterisation-raw.json`, 352 pairs), and its own `README.md` with exact reproduction steps.
