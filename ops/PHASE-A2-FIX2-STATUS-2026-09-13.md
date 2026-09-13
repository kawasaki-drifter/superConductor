# A2-fix-2 status — spot-check FAILED, full measurement NOT launched

Per operator DIRECTIVE 2026-09-13, STEP A2-fix-2's own stated bar: "this time the expectation has
teeth." The spot-check this session ran BEFORE committing to another ~10-hour full measurement — exactly
the risk-mitigation step that bar calls for — found the fix, though genuinely improved twice over, is
**still not ready**. The full 773-question, two-build measurement was **not launched**. This file
records why, so the next attempt starts from what is now known rather than re-discovering it.

## What shipped in this session, both real, both insufficient alone

1. **Sentence-position awareness** (`extractPassageEntityWords`, first cut): fixed the ORIGINAL
   DOES-NOT-SHIP root cause (ordinary sentence-initial capitalization). Verified against the real
   admitted pool for `chatham-countermeasures-4` — still failed, live, with `entities=[EU Economic Tool
   Hit]`.
2. **Cross-passage corroboration** (require an ordinary Title-Case candidate to appear twice across the
   admitted pool before trusting it): found and fixed a SECOND real pollution source — dense,
   footnote-heavy citation titles in Title Case, sitting mid-sentence (so position-awareness alone
   cannot see them). Verified live: `chatham-countermeasures-4` now serves `class=measured` correctly,
   `entities=[EU Economic]`, "Tool"/"Hit" gone.

Both fixes are real, measured improvements, each closing a genuine, distinct, previously-undiagnosed
leak — not wasted work. Both are committed (`a57d91656`, `28abc0c5e`).

## The spot-check that stopped a third premature measurement

64 questions — the exact previously-flipped set from A2-fix v1's DOES-NOT-SHIP measurement — re-run
against the corroboration-fixed binary and compared to `champion+A1` (`before-691.json`, already on
disk from the prior cycle, no rebuild needed):

| | count |
|---|---|
| now matches `champion+A1`'s verdict (resolved) | 25 / 64 (39%) |
| still regressed (before=correct, now=false-refused) | 33 / 64 (52%) |
| newly different (before=false-refused, now=correct) | 6 / 64 (9%) |

**39% resolved is real progress, not zero — and nowhere near sufficient to justify the full run.** A
regression of this remaining magnitude would almost certainly still fail the standing bar on the full
691, the same way the original 54:9 split did. Launching the full measurement now would very likely
just re-earn the DOES-NOT-SHIP verdict a second time, at the same ~10-hour cost.

## The mechanism-level evidence, not just the outcome count

Across the 64-question spot-check, the `question-entity-guard-trace` log carries 72 guard decisions:

- **67 of 72 (93%) had the guard narrow the candidate pool at all.**
- **14 of 72 (19%) collapsed to ZERO surviving candidates** — a stricter, more total failure than an
  ordinary refusal.

This rate is far higher than a guard that is only catching genuine cross-entity/wrong-document errors
should produce — it says the guard is still engaging aggressively on most ordinary questions, not
selectively on the rare wrong-source case it exists to catch.

**A third pollution source, distinct from the first two, traced directly from a still-regressed case**
(`isc-russia-2`, `jdp020-2`): `entities=[UK Scheme Russian Foreign]` and `entities=[UK Army Land S
Edition]`. "Scheme", "Land", "Edition", "Foreign" are not citation-title fragments and are not
sentence-initial — they are **ordinary topic words that this corpus's own formal register capitalizes
consistently as significant/defined terms** (a "the Scheme", "the Committee", "the Programme" style
common in UK government/legal writing), and because the admitted pool is often drawn from ONE
topically-narrow document, these words genuinely recur (satisfying corroboration) without being proper
nouns at all. **Neither position-awareness nor corroboration distinguishes "capitalized because it is a
defined term of art in a formal document" from "capitalized because it is a real, citable entity."**

Also confirmed, separately: at least one still-regressed case (`isc2018-x6`) has
`entity_filtered=8=admitted` — the guard filtered NOTHING, yet the answer still flipped. Some fraction
of the remaining 33 is plain generator/verification non-determinism, the same phenomenon A1's own
measurement already characterized — not attributable to this mechanism at all. The 33 "still regressed"
count is therefore an upper bound on the guard's own remaining fault, not a clean measurement of it; not
decomposed further this session.

## What this suggests, stated as a question for the operator, not decided here

Two fix cycles have each closed one genuine, distinct leak and immediately surfaced a further one of a
different SHAPE (sentence-initial capitalization → citation-title mid-sentence capitalization → a
formal-register document's own consistent capitalization of ordinary defined terms). This reads less
like "one more stopword tweak" and more like a **structural property of this corpus's writing register**:
capitalization is not a reliable proper-noun signal in dense UK government/legal/policy prose at all, in
a way that keeps producing a new counterexample shape every time the current one is patched. Options,
named, none implemented or chosen here:

- Continue patching (a fourth heuristic — e.g. a hand-built list of ordinary words this corpus is known
  to capitalize as terms of art, excluded regardless of position/corroboration). Cheap per-iteration,
  but the pattern so far is one new counterexample class per fix, not convergence.
- Raise the corroboration bar further (require 3+, or require corroboration across DIFFERENT documents
  rather than allowing two mentions in the same topically-narrow one) — directly targets the
  `isc-russia-2`/`jdp020-2` shape (a single narrow document repeating its own defined terms), worth
  measuring before the next full run.
- Reconsider the vocabulary source itself: restrict corpus-vocabulary contribution to ALL-CAPS acronyms
  only (the same restriction the ORIGINAL `ExtractQuestionEntityWords` already accepted for the question
  side, for the analogous reason), relying on `docIdentityTokens` alone for the lowercase-safe,
  doc-scoping signal — narrower, but the two live pinned cases (taiwan/china; ncsc doc-scoping) may not
  need ordinary-Title-Case chunk vocabulary at all to still pass.

## Verdict

**A2-fix-2 does not ship. The full measurement was not launched — the spot-check did exactly the job it
was added for.** Per the standing per-step discipline, this session stops here for adjudication rather
than attempting a fourth heuristic unreviewed.

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean
CGO_ENABLED=1 go test ./api/grounding/... ./cmd/scd/...               # clean (unit acceptance still passes)
sh scripts/citations.sh --check                                       # violations=0
```

No full-measurement result files are produced by this status (none were run). Spot-check artifacts:
`/tmp/a2-mcnemar-run/spotcheck2-results.json`, `spotcheck2.scd.log` (not committed, same convention as
prior raw-result files).
