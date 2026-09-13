# A2-fix-3 64-question screen — FAILED the pre-stated bar, two new leak mechanisms root-caused

Per DIRECTIVE A2-fix-3's own stated bar: "every original-regression question in the screen resolved,
ZERO new regressions" before any full run. That bar is **NOT MET**. The full 691+82 measurement was
**not launched** — the screen did exactly the risk-mitigation job it exists for, per standing practice
(ratified after A2-fix-2's own no-launch). Eval instance only; production untouched throughout.

## Method

64-question screen (`/tmp/a2-mcnemar-run/spotcheck-questions.json`, the same previously-flipped set used
for A2-fix-2's own screen), run against a freshly built A2-fix-3 binary (HEAD `cb959f1f3`) over the same
pinned corpus copy (`store.db`, propagated from the prior spot-check's own copy — same corpus, no
re-ingest). `goldrun` exited 0, 64/64 served.

```
CGO_ENABLED=1 go build -o /tmp/a2-mcnemar-run/scd-champion-a2fix3 ./cmd/scd/
/tmp/a2-mcnemar-run/run_spotcheck3.sh   # -> spotcheck3-results.json
```

Compared against `before-691.json` (champion+A1, the correct baseline) and `after-691.json` (A2-fix v1,
the run that produced this exact 64-question set) using the SAME `FalseRefused` definition as
`eval/mcnemar_falserefused.py` (`/tmp/a2-mcnemar-run/screen_compare.py`, sanity-checked against the prior
A2-fix-2 spot-check results before use — reproduces that session's own ~40% resolved figure).

## Result

| | count |
|---|---|
| original A2-fix-v1 regressions in the 64-set | 55 |
| resolved under A2-fix-3 | **32 (58%)** |
| still regressed | **23** |
| new regressions vs champion+A1 (bar: zero) | **0** (the 23 above are ALL pre-existing, none new) |

**Real, measured improvement over A2-fix-2's own screen** (22/55, 40%, `ops/PHASE-A2-FIX2-STATUS-2026-09-13.md`)
— the lowercase-twin discriminator resolves a genuinely larger share, and the SPECIFIC pinned pollution
case that motivated this design (`isc-russia-2`, "Scheme") is now resolved, confirmed live. **Still short
of the pre-stated bar**, which requires all 55 resolved, zero remaining.

## Root cause, traced against real corpus text, not inferred

Traced `jdp020-2` (query: *"Whose signature is under the release date on the UK Army's sixth edition of
its top land-warfare book, and when did it come out?"*) directly: pulled the real 8 admitted chunks' parent
text from the pinned `store.db` for this exact run, and re-ran `extractPassageEntityWords` /
`buildLowercaseCensus` / `ExtractQuestionEntitiesFromCorpus` against that verbatim text in a throwaway
harness (same technique as `ops/A2-TRACE-2026-09-10.md`). Live trace:

```
entities=[UK Army S Land Edition] admitted=8 entity_filtered=0
```

Every one of the 8 admitted candidates was filtered, including the CORRECT one (docID
`mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf`, verbatim text confirmed present in the admitted pool).
Two DISTINCT, previously unmeasured mechanisms, both real:

**(A) Doc-identity tokens bypass BOTH corroboration and the lowercase-twin discriminator entirely —
structural, not a bug in this fix's own new code.** `"land"` in the extracted set traces to
`docIdentityTokens("mod-dcdc_jdp-0-20-uk-land-power_ed6-2023.pdf")`, NOT to the candidate/twin-gated path
(confirmed: the probe's final entity list carries lowercase `"land"`, the doc-identity token's own casing,
not capitalized `"Land"`, which is what the candidate path would have produced had it won the race).
`ExtractQuestionEntitiesFromCorpus`'s doc-identity loop (`for _, d := range docIDs { for tok := range
docIdentityTokens(d) { remember(tok) } }`) is unconditional — no register check of any kind applies to a
filename-derived token, before or after this fix. Harmless here (the document genuinely is about UK land
power), but it is a live, general gap: any ordinary word that happens to appear inside an admitted
document's own filename is granted entity status for free, by a completely different injection path than
the one this fix closed. This did not cause `jdp020-2`'s own failure (the correct candidate's identity
DOES contain "land"), but it is a structural hole worth the operator's attention independent of this
screen's own failing cases.

**(B) Passage-scale sampling gap in the lowercase-twin census itself — the SAME scale caveat named in
`ops/A2-FIX3-IMPLEMENTATION-2026-09-13.md`'s own engineering-choices section, now measured to bite live.**
`"Edition"` and `"Army"` are both genuinely corpus-wide register words (Edition: 24 lowercase occurrences
corpus-wide, per the design ruling's own validation) — but the twin census is built ONLY from the current
admitted pool (by design, to avoid a stale whole-corpus index), and in THIS specific 8-chunk pool, every
occurrence of both words happens to be capitalized:

```
"Joint Doctrine Publication 0-20 (JDP 0-20) (6th Edition)..."
"Joint Doctrine Publication 0-01 (JDP 0-01) (6th Edition)..."
"...Joint Doctrine Publication 0-01, UK Defence Doctrine, 6th Edition is due to publish..." (x2)
"Concise Oxford English Dictionary, 12th Edition, 2011." / "...5th Edition." (jdp04 chunk)
"Home Command is the Army's supporting command... the Army... Field Army... Army Officer Selection
 Board... Army Adventurous Training Group... Army personnel." (12+ capitalized occurrences, zero lowercase)
```

Zero lowercase occurrences of either word anywhere in these 8 passages — the counter-evidence that would
correctly veto them as register vocabulary genuinely exists corpus-wide, but lives in OTHER documents this
specific query's retrieval did not surface. The twin gate, exactly as designed, cannot distinguish this
from a true single-document rare name (Bolton's own acceptance test) using only local passage evidence,
because both present identically at passage scale: "always capitalized, never lowercase, within what
retrieval returned." **This is not a threshold-tuning problem** — no count or ratio computed from this
admitted pool alone can separate the two cases, because the discriminating evidence is, by construction,
absent from the sample.

**Confirmed NOT a one-off**: the identical "Army" mechanism reproduces in a second, independent
still-regressed case, `comms-1` (*"In what month and year were Talon satellite terminals brought into
service with the British Army?"*, docID `Communications_and_information_systems_of_the_British_Armed_
Forces.pdf`) — `entities=[British Army TALON] admitted=8 entity_filtered=1`, the same "Army" register/name
ambiguity, a different document, a different corpus register (equipment reference text, not doctrine
front-matter). Two independent live occurrences of the same shape is a real pattern, not sampling noise.

## What this does and does not mean for the design

The mechanism ships real, measured value — `isc-russia-2`'s pinned pollution case is resolved, 10 more
questions resolved than A2-fix-2's own screen achieved, and the pinned taiwan/ncsc/bolton unit acceptance
all still hold (unaffected — none of this screen's failures touch those three tests' own scenarios). What
it does NOT do is fully close the register-vs-name ambiguity the design set out to solve, because the
census's own passage-scale scope (required by the "reuse is a change" rule, and by the fix's own avoidance
of a stale whole-corpus lexicon) is, by construction, sometimes blind to the exact evidence needed. This
is a genuine limit of THIS discriminator shape at THIS scope, not an implementation defect — measured, not
assumed, exactly as the "validate against the real corpus before trusting it" instruction required.

## Verdict

**A2-fix-3 does not clear the pre-stated screen bar. Per standing practice (ratified after A2-fix-2), the
session stops here for adjudication rather than attempting a fifth heuristic unreviewed.** No full
691+82 measurement was run.

## Options named for the operator, none chosen or implemented here

1. **Extend register filtering to doc-identity tokens.** Not a copy of the candidate-path twin check —
   doc-identity tokens are often CORRECTLY unconditional evidence (the NCSC pinned case depends on exactly
   this path), so blanket-filtering them risks re-breaking doc-scoping. Would need its own, separately
   designed and validated discriminator.
2. **Accept the passage-scale gap as a named residual**, the same way `jdp200-4` and prior noise were
   named rather than chased — ship the 58%-resolved improvement as a partial fix with the remaining shape
   documented, if the operator judges 32/55 an acceptable partial gain. Explicitly NOT what the directive's
   own pre-stated bar allows without a ruling to relax it.
3. **Widen the census's own input beyond the admitted pool** (e.g., a slightly larger sample specifically
   for the lowercase count, decoupled from which chunks are trusted as candidates) — a real design change,
   not a threshold tweak, and reopens exactly the staleness/scope question this fix's own doc comments were
   written to avoid.
4. **A small, explicit exemption for organisational common-nouns-used-as-names** (e.g. "Army", "Committee")
   — reopens design pause's rejected-by-cost-concern direction (d)'s curated-list maintenance burden, in
   the opposite direction (an allow-list of words to keep DESPITE capitalization density, not a stopword
   list of words to drop).

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since cb959f1f3
sh scripts/citations.sh --check                                       # violations=0
```

No code changed by this file — screen-only. Raw artifacts (not committed, same convention as prior spot-
checks): `/tmp/a2-mcnemar-run/spotcheck3-results.json`, `spotcheck3.scd.log`, `spotcheck3.goldrun.log`,
`screen_compare.py`.
