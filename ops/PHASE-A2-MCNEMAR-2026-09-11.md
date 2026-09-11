# A2-fix paired measurement — the full 691-question run + operator-lowercase class

Per operator DIRECTIVE (2026-09-11), STEP A2-fix's own measurement instruction: "full 691 (expect ≈no
movement — pre-stated) + the new operator-lowercase class (expect movement — the fix's actual effect
surface). McNemar where paired history exists; both floors; every flip attributed by execution."

**Baseline: champion+A1 (`63e080678`)**, the state immediately before this fix. Cross-checked against
both `648c1047f` floor runs for completeness.

## Verdict: A2 as implemented DOES NOT SHIP — statistically significant regression on the frozen 691, root cause confirmed by direct log evidence

The pre-stated expectation for the frozen 691 was **≈no movement**. What was measured instead: **54
new false-refusals against only 9 fixes (McNemar p<0.0001)** — a large, highly significant regression,
not noise, not the "unexplained partition" the standing bar is lenient about. This is exactly the
outcome the DIRECTIVE named as the reason for running the measurement at all: *"a legitimate claim
refused by the floor is the regression this run exists to find."* It was found.

**Root cause, confirmed by direct log evidence, not inferred**: `ExtractQuestionEntitiesFromCorpus`'s
corpus-vocabulary is far more polluted than designed. Two compounding defects in the implementation
committed at `476e597c4`:

1. **The wrong stopword list was used to filter the question's own tokens.** `entityStopwords` (a short
   list built for a different purpose — excluding sentence-initial capitals and pronouns from Title-Case
   extraction) does not cover ordinary prepositions and function words ("for", "to", "in", "at", "on",
   "with", "from" — that list is `structuralStopwords`, defined earlier in the same file, and NOT what
   `ExtractQuestionEntitiesFromCorpus` checked against). Every token of the question, including plain
   function words, was checked against the vocabulary — not just apparent proper nouns.
2. **`extractEntityWords` (the claim-side Title-Case extractor) was reused as the CHUNK-TEXT vocabulary
   source at full-chunk scale.** Its own known limitation — an ordinary Title-Case word (sentence-initial
   capitalization, or a common noun capitalized by house style) is indistinguishable from a real proper
   noun — was designed against a SHORT claim string, where the blast radius of one false positive is
   small. Applied to whole admitted CHUNK texts (hundreds of words each, times up to 8 candidates), it
   contributes dozens of ordinary Title-Case common nouns to the shared vocabulary per query.

**Live, verbatim evidence** (`/tmp/a2-mcnemar-run/after.scd.log`, this session's own run — not
constructed):

```
question-entity-guard-trace mechanism=entity-match entities=[EU At Tool Hit Economic] admitted=8 entity_filtered=1
verifier-trace claim="The EU's Anti-Coercion Instrument allows the EU to take countermeasures against third states in response to acts of economic coercion." cited_chunk= score=0.0000 class=ungrounded
```

This is `chatham-countermeasures-4` (query: *"What EU tool lets the bloc hit back at non-member countries
that use economic bullying tactics?"*). `EU` is a genuine acronym — correctly extracted. `At`, `Tool`,
`Hit`, `Economic` are ordinary words from the question, extracted as REQUIRED entities because they
collided with the polluted vocabulary (both defects above compounding: `At` survives defect 1's missing
stopword filter; `Tool`/`Hit`/`Economic` are defect 2's Title-Case false positives from some admitted
chunk's own prose). Only 1 of 8 candidates happens to contain all five literal strings — the genuinely
correct chunk does not — so the correct evidence is filtered out before any entailment call, and the
claim (word-for-word IDENTICAL to what champion+A1 served correctly) is refused for want of a citation.
**The claim text did not change between before and after — only the grounding-layer decision did.**

Two further examples where the guard collapsed to **zero surviving candidates** (a stricter, worse
failure than a normal refusal — every candidate refused, unconditionally):

```
entities=[UK For Military Plan New Overseas] admitted=8 entity_filtered=0
entities=[2026 Budget Ministry Defence Total Nuclear To 2025 Enterprise] admitted=8 entity_filtered=0
```

`For` and `To` are bare prepositions, present only because defect 1 let them through unfiltered.

## Methodology

- **Before**: `/tmp/a1-mcnemar-run/scd-champion-a1` (champion+A1, `63e080678`, already built for the A1
  measurement — reused, not rebuilt, since it is exactly the correct pre-A2 baseline for this isolated
  measurement).
- **After**: freshly built at this session's A2-fix HEAD (`476e597c4`).
- **Corpus**: the SAME `/private/tmp/p4-eval/rebaseline/run1/store.db` copy used for the A1 measurement
  — A2, like A1, touches no retrieval/ingest code, so reuse removes embedding-level non-determinism as a
  confound.
- **Question set**: the frozen 691 (`73e76722f`) + the 82 new `operator-lowercase` questions (STEP 0d,
  `72d0351fd`) = 773, run through both binaries, sequentially, detached (`nohup`), so the combined
  ~10.5-hour wall clock (before: 20:30→13:20 the following morning was NOT continuous — see note below;
  after: 13:20→18:07) did not block the session.
- **Note on elapsed time**: the "before" run's own timestamps span roughly 5 hours of active goldrun
  processing once idle gaps in this session's own check-in cadence are excluded — both runs completed
  cleanly, `goldrun exited 0`, 773/773 questions served each time, `scd` stopped cleanly after each.
- **Production untouched throughout.**

## Headline: 691-subset, McNemar, all three comparisons agree

| comparison | n | b (fix) | c (regress) | chi2 | p |
|---|---|---|---|---|---|
| champion+A1 (before) vs champion+A1+A2 (after) | 609 | 9 | 54 | 30.73 | **<0.0001** |
| floor1 (`648c1047f`) vs champion+A1+A2 | 609 | 11 | 57 | 29.78 | **<0.0001** |
| floor2 (`648c1047f`) vs champion+A1+A2 | 609 | 10 | 58 | 32.49 | **<0.0001** |

All three land the same conclusion within a few counts of each other: roughly 55-60 new false refusals
against 9-11 fixes, p far below any conventional threshold. **operator-phrased carries almost the whole
effect** (38 of 54 regressions in the before/after comparison) — consistent with the root cause: this
category's questions are the longest and most varied in phrasing, giving the polluted vocabulary the
most surface area to collide on by chance.

**Flapper stability, for completeness**: only 1 of the 4 named chronic flappers (`jccn125-1`) was
discordant in the before/after comparison, and 0-4 against the individual floors — consistent with their
own known flakiness, not a new signal on top of the dominant, confirmed A2-caused effect.

## The operator-lowercase class — mixed, and informative about what actually works

69 gold-answerable + 13 negative-control questions in this class.

| metric | before (champion+A1) | after (champion+A1+A2) | delta |
|---|---|---|---|
| FalseRefused (n=69, positive) | 71.0% (49/69) | 84.1% (58/69) | **+13.1pp (worse)** |
| FalseAnswered (n=13, negative) | 7.7% (1/13) | 0.0% (0/13) | **-7.7pp (better)** |

**The positive-question regression is the SAME bug**, not a different one: 10 of 11 discordant positive
questions flip false-refused, 1 fixed — the identical vocabulary-pollution mechanism measured on the 691
set, now hitting the very class the fix targets. The fix's own intended mechanism (case-insensitive
entity recovery) is real and does work — see the pinned case below — but it is currently outweighed by
the pollution defect on this class too.

**The negative-control improvement is a genuine, confirmed catch — not offset by the pollution bug,
because a negative control has no correct chunk to lose.** The one flip is the pinned
`taiwan-3-horizons-lowercase-1` case itself:

```
BEFORE: class=measured, "China's aspirations are out to 2049. China's aspirations are out to 2039.
         China's aspirations are out to 2025." (three flat claims — the qualifier-stripped shape docket
         #3 named, wrongly certified)
AFTER:  class=ungrounded, "The corpus does not provide a specific date for a potential Chinese invasion
         of Taiwan." (correctly refused)
```

This is exactly A2's acceptance criterion (c) working end-to-end, live, on the real pipeline, not just
the unit test: `taiwan` is now extracted as a required entity (from some Taiwan-mentioning candidate in
the admitted pool), the china-aspirations chunk does not mention Taiwan, and it is correctly vetoed.

## The other pinned case, and what it reveals about a second, pre-existing defect

`ncsc-review2022-foreword-lowercase-1` was FalseRefused **both before and after** — not a flip, and not
solely attributable to A2:

```
BEFORE: class=measured, "The ministerial foreword is titled 'Ministerial foreword'... authored by the
         Minister of State (Minister for Security)." — WRONG (the real signatory is The Rt Hon Oliver
         Dowden CBE MP, Chancellor of the Duchy of Lancaster; "Minister of State (Minister for Security)"
         is a different, incorrect attribution). Already FalseRefused before A2, for a reason unrelated
         to the entity guard.
AFTER:  class=ungrounded, "" (empty). Still FalseRefused, now via an empty draft rather than a wrong one.
```

This question was never a clean A2 success or failure case on its own — a separate, pre-existing
attribution defect (wrong minister named) means it was already broken before A2 touched it. The
component-level unit test (`TestA2_NCSCCounterexample_LowercaseQuestionVetoesHistoricalChunk`) already
proved the NARROW claim A2 makes — that chunk `e60b38dc` specifically gets vetoed — and that narrow claim
is not contradicted by this live result. What the live run adds is a caution: the correct foreword
chunk apparently also got swept up by the SAME pollution defect measured above (the empty answer is
consistent with the correct chunk being filtered alongside the wrong one), which is not something the
narrow unit test could show on its own.

## Ship verdict, per the standing bar

*"Improvement mostly in the unexplained partition → the phase does NOT ship on this evidence."* This
measurement is stronger than that bar requires to withhold shipping: the regression on the frozen 691 is
NOT in the unexplained partition — it is fully explained, attributed to a specific, named, two-part
defect in the vocabulary construction, with direct log evidence for the mechanism. Per the DIRECTIVE's
own framing — *"a guard waking up on a question class it slept through may veto legitimately AND
over-veto — the class-level numbers decide"* — the class-level numbers on BOTH classes say over-veto
dominates: 54 regressions vs 9 fixes on the 691 (over-veto), 10 regressions vs 1 fix on the
operator-lowercase positives (over-veto), against 1 genuine catch on the operator-lowercase negatives
(legitimate veto). **A2 does not ship in its current form.**

**What is validated, and should survive a fix**: the core design — corpus-vocabulary matching scoped to
retrieval candidates, case-insensitive — demonstrably closes the exact defect it was built for (the
taiwan pinned case, live, full pipeline, not just a unit test). The defect is in the vocabulary's
CONSTRUCTION (which stopword list filters the question; how permissively chunk text contributes terms),
not in the underlying approach.

## Fix direction, named for the next attempt — not implemented this session

1. Filter the question's own tokens against `structuralStopwords` (the wide list, already used elsewhere
   in this file for `contentTokens`), not `entityStopwords` (the narrow list built for a different,
   Title-Case-specific purpose). This alone would have caught `At`/`For`/`To`/`In`/`On` in the log
   evidence above.
2. Reconsider using `extractEntityWords` unmodified over full chunk text as a vocabulary source. Options
   worth measuring, not decided here: require a term to be capitalized in more than one admitted
   candidate before trusting it (cheap corroboration); restrict chunk-text vocabulary contribution to
   ALL-CAPS tokens only (the same restriction `ExtractQuestionEntityWords` already accepted for the
   question side, for an analogous reason) and rely on doc-identity tokens alone for the wider,
   lowercase-safe signal; or a frequency/rarity floor (a term appearing in most of the corpus's documents
   is not distinguishing evidence for THIS one).
3. Re-run this exact measurement (691 + operator-lowercase, both floors, every flip attributed) once a
   revised design lands — this file's own methodology and question set are reusable unchanged.

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean (unchanged from A2-fix commit)
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/    # ok
```

No code changed in this commit — measurement only. The A2-fix code itself (`476e597c4`) is NOT reverted
by this file; the operator's own adjudication decides whether to hold it, revert it, or fix it forward,
per the standing "stop for adjudication" discipline.

## Files

- This file.
- Raw results (not committed, same convention as the A1 measurement): `/tmp/a2-mcnemar-run/before-results.json`,
  `/tmp/a2-mcnemar-run/after-results.json` (773 rows each); `before.scd.log`/`after.scd.log` carry the
  full `question-entity-guard-trace` evidence quoted above.
