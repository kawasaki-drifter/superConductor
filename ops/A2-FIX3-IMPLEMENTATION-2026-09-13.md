# A2-fix-3 — lowercase-twin discriminator implemented, unit acceptance passed

Per operator DIRECTIVE (A2-fix-3), implementing the design ruled in `ops/DEPLOY-WINDOW-RECORD-2026-09-10.md`'s
"A2 design pause" adjudication (commit `2e20633c4`): (c)-primary refined with the LOWERCASE-TWIN
discriminator, (d)-shaped fallback retained unchanged, (e) parked. Eval instance only; production untouched
throughout this step (no code shipped to `/Applications`, no daemon restarted).

## Mechanism implemented

`api/grounding/support.go`:

- `lowercaseTwinThreshold = 2` and `buildLowercaseCensus(texts []string) map[string]int` — scans the SAME
  admitted-pool `chunkTexts` `ExtractQuestionEntitiesFromCorpus` already receives (passage scale, not a
  precomputed whole-corpus index) and counts, for every word written with a lowercase first letter, how
  many times its lowercase form occurs.
- `ExtractQuestionEntitiesFromCorpus`'s candidate loop now requires BOTH the existing cross-passage
  corroboration (`candidateSeen[key] >= 2`, unchanged from A2-fix-2) AND
  `lowercaseTwins[key] < lowercaseTwinThreshold` before an ordinary Title-Case candidate is trusted. Neither
  gate alone is new; the conjunction is. `extractPassageEntityWords`'s own sentence-position awareness
  (sentence-initial exclusion) is unchanged — the twin check is layered onto the existing candidate
  pipeline, not a replacement of it.

## Engineering choices (freedom named in the directive), stated with reasons

1. **Threshold form: absolute count (>=2), not a ratio.** At PASSAGE scale (one query's admitted pool, a
   handful of chunks) sample sizes are too small for a ratio (lowercase-count / total-count) to be stable —
   a document that happens to quote a name once and use an unrelated common word four times produces noisy
   ratios on tiny denominators. A small absolute count already separates every corpus-wide-validated case
   with wide margin (scheme/land/edition: 204/608/24; bolton/taiwan: 0/1) and matches the >=2 convention
   already used one line above for `candidateSeen`, so the two thresholds read as one discriminator family,
   not two independently-tuned magic numbers.
2. **No bigram/multi-word name handling added.** `extractPassageEntityWords` already extracts per single
   token, unchanged since A2-fix-2; the lowercase-twin check runs at the SAME granularity it already
   receives candidates at. None of the three named scenarios (P1 taiwan/china, P2 scheme/land/edition, P3
   bolton) needs multi-word extraction to resolve — each is a single-token discrimination problem. Adding a
   bigram layer here would be a scope expansion the design ruling did not ask for; named as an untouched
   residual, not solved, not regressed (multi-word org names were already out of scope before this fix —
   see `ExtractQuestionEntityWords`'s own doc comment).
3. **Sentence-initial mechanics: unchanged.** The position-awareness fix (A2-fix-2) and the lowercase-twin
   discriminator (A2-fix-3) target different, independently-measured pollution sources (sentence-initial
   capitalization vs. formal-register defined-term capitalization) and are additive, not substitutive — a
   sentence-initial ordinary word still never becomes a candidate at all, so the twin check never even sees
   it. No regression risk introduced by touching this mechanic, so it was left alone.
4. **Census built from `chunkTexts` only, not `docIDs`.** `docIdentityTokens` output (filename tokens) is
   already lowercase by construction (`docIdentityTokens` itself lowercases), so a lowercase-twin concept
   does not apply to that signal — the twin check only gates the ordinary-Title-Case `candidate` path, never
   the `certain` (all-caps / internal-caps) or doc-identity paths, exactly as the ruling scopes it (a
   refinement of the (c) mechanism, not a new veto over every entity source).

## Unit acceptance (all three pre-stated in the directive)

```
CGO_ENABLED=1 go test ./api/grounding/... -run "TestA2|TestEntityGuard|TestExtractEntityWords|TestExtractQuestionEntityWords|TestChunkOrDocumentMentionsAllEntities" -v
```

All PASS, including all pre-existing A2/A2-fix-2 tests (no regression):

1. `TestA2_TaiwanCounterexample_LowercaseQuestionVetoesHistoricalChunk`,
   `TestA2_NCSCCounterexample_LowercaseQuestionVetoesHistoricalChunk` — PASS (pre-existing tests, unchanged
   by this fix; both pinned lowercase cases still veto their historical chunks).
2. `TestA2Fix3_RegisterTermsWithLowercaseTwinsAreNotMintedAsEntities` (NEW) — PASS. Real-flavored
   Scheme/Land/Edition prose reproducing the exact shape pinned in
   `ops/PHASE-A2-FIX2-STATUS-2026-09-13.md`: each term corroborated (capitalized non-initial, twice or more
   — satisfies the OLD >=2 bar on its own) AND recurring lowercase in the same admitted pool. **Confirmed
   this test genuinely exercises the new mechanism, not just old corroboration**: re-run against the
   pre-fix `support.go` (this fix's diff reverted, test file kept), the test FAILS with
   `entities=[Scheme]` — the old corroboration-only gate does admit it; the new conjunction does not.
3. `TestA2Fix3_BoltonVocabularyRetention_SingleDocumentDenseNameSurvives` (NEW) — PASS. "Bolton" recurring
   densely (mirroring the corpus's own 25-mention single-document shape) but never in lowercase form
   survives as entity vocabulary. Also passes against the PRE-fix code (expected — retention is a
   no-regression guard, not a new-behavior test).

Full package + integration suites, clean:

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go test ./api/grounding/... ./cmd/scd/...                # ok
sh scripts/citations.sh --check                                       # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
```

## Next step

Per the directive's own sequencing: the 64-question screening set now, pre-stated bar (every
original-regression question resolved, zero new regressions) before any full run. Not run in this file —
see the follow-on screen work-record.
