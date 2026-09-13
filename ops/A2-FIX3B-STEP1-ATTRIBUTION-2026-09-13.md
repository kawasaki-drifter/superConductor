# A2-fix-3b STEP 1 — attribution is NOT clean: two additional mechanisms found, plus a majority-share non-guard shape

Per DIRECTIVE A2-fix-3b: "attribute all 23 residual regressions to the two named mechanisms by execution
against the real admitted pools. Any residual outside both mechanisms is a third mechanism: name it, stop,
adjudicate. A clean two-mechanism attribution licenses STEP 2." **The attribution is not clean.** Per the
directive's own instruction, **the session stops here — STEP 2 is not implemented.** No code changed. Eval
instance only; production untouched.

## Method

Segmented `spotcheck3.scd.log` into exactly 64 per-question windows using the funnel-trace's own
`rrf_rank=1 rerank_rank=1` line as a reset marker (confirmed: exactly 64 occurrences, one per goldrun
question, in the same order `spotcheck3.goldrun.log` records — a clean 1:1 correlation, not assumed). For
each of the 23 residual IDs, pulled the real admitted chunks' `corpus_parent.text` (falling back to
`corpus_chunk.text` when a chunk has no parent — the SAME `ScoredTextOf`/`backingTextOf(c).Primary` rule
`cmd/scd/attribute.go:357,390` actually uses) from the pinned `store.db`, then re-ran the REAL
`ExtractQuestionEntitiesFromCorpus` / `extractPassageEntityWords` / `buildLowercaseCensus` /
`ChunkOrDocumentMentionsAllEntities` against that verbatim text in a throwaway harness (same technique as
`ops/A2-TRACE-2026-09-10.md` and the prior screen's own `jdp020-2` trace), additionally tagging each
remembered vocabulary entry's PROVENANCE (`certain` / `candidate` / `doc-identity`) so a failing entity
could be attributed to a specific mechanism rather than inferred.

**Methodology footnote, not a functional defect**: `entityFiltered` in `cmd/scd/attribute.go:377-399` is the
SURVIVOR list (only candidates that PASS get appended) — the log field `entity_filtered=N` therefore means
N candidates were KEPT, not N excluded. This session initially misread it the other way; every conclusion
below rests on direct re-execution of the real guard function against real text, not on reading that log
field, and the two are cross-checked to agree wherever both are available (e.g. `comms-1`: reproduction
finds 1 of 8 real candidates pass, live log says `entity_filtered=1` — consistent under the correct
reading). The naming is confusing enough that it is worth the operator's attention independent of this
attribution's own result, but it caused no error here.

## Result: 9 of 23 (39%) cleanly attributable to the two named mechanisms; 14 of 23 (61%) are not

| # | ID | Guard fully blocks correct doc? | Blocking entities (provenance) | Attribution |
|---|---|---|---|---|
| 1 | jdp020-2 | yes | Army (candidate) | **B** |
| 2 | iiss-europe-defence-4 | yes | German, Army, May (candidate) | **B** |
| 3 | ipa2016-4 | yes | Government (candidate) | **B** |
| 4 | ipa2016-x3 | yes | Director, Agency, Schedule, Appropriate, General (candidate) | **B** |
| 5 | isc2018-3 | yes | Parliament (candidate) | **B** |
| 6 | jccn125-x6 | yes | Mitigating, Table (candidate) | **B** |
| 7 | ncsc-review2023-3 | yes | report (doc-identity, from a DIFFERENT admitted doc's filename) | **A** |
| 8 | isc-ar2325-5 | yes | Parliament (candidate) + 2024 (doc-identity) | **A+B** |
| 9 | isc-russia-3 | yes | British, Media (candidate) + 2017 (doc-identity) | **A+B** |
| 10 | isc-ar2223-3 | yes | **ENDED** (certain / ALL-CAPS) | **THIRD (i)** |
| 11 | ipa-bulkacq-3 | n/a — never admitted | — | **THIRD (ii)** |
| 12 | tpbpd-2 | n/a — never admitted | — | **THIRD (ii)** |
| 13 | comms-1 | no (1/8 real candidates pass) | — | **THIRD (iii)** |
| 14 | ipa-ic-x1 | no (1/4 checked pass) | — | **THIRD (iii)** |
| 15 | isa1994-5 | no (passes cleanly) | — | **THIRD (iii)** |
| 16 | isc-iran-x1 | no (2/3 pass) | — | **THIRD (iii)** |
| 17 | isc2018-x6 | no (passes cleanly) | — | **THIRD (iii)** |
| 18 | jcn118-3 | no (passes cleanly, vacuous) | — | **THIRD (iii)** |
| 19 | jdp04-x4 | no (4/6 pass) | — | **THIRD (iii)** |
| 20 | ncsc-design-4 | no (passes cleanly) | — | **THIRD (iii)** |
| 21 | notices-4 | no (passes cleanly) | — | **THIRD (iii)** |
| 22 | notices-x2 | no (4/6 pass) | — | **THIRD (iii)** |
| 23 | nsa2023-2 | no (passes cleanly, vacuous) | — | **THIRD (iii)** |

## Three distinct shapes outside the two named mechanisms, each real and independently confirmed

**THIRD (i) — a stray ALL-CAPS ("certain"-path) artifact, pre-existing, outside A2-fix-3's own scope.**
`isc-ar2223-3`'s blocking entity `ENDED` traces to a markdown table header rendered in caps in an
UNRELATED admitted document (`iiss_progress-shortfalls-europes-defence_2025.pdf`):

```
| COUNTRY | CONSCRIPTION (DATE ENDED OR (RE)INTRODUCED) | NOTE |
```

`extractPassageEntityWords`'s `certain` path (`isAllCapsWord`/`hasUpperBeyondFirstRune`) trusts ALL-CAPS
tokens unconditionally, at any position, any count — unchanged since A2-fix-2, untouched by A2-fix-3's
candidate-path twin check. A markdown table header rendered in caps produces spurious "certain" entities
by formatting convention, not proper-noun status. This is a genuinely different leak mechanism from both A
(doc-identity bypass) and B (candidate-path passage-scale blindness) — it lives in the OTHER extraction
path this fix does not touch.

**THIRD (ii) — retrieval-level miss, upstream of the guard entirely.** `ipa-bulkacq-3` and `tpbpd-2`'s own
answering documents never appear in the admitted pool at all — the entity guard never runs against the
correct evidence because retrieval never surfaced it. No entity-vocabulary fix, of any shape, can resolve a
case where the guard is never given the correct candidate to evaluate.

**THIRD (iii) — the majority shape (11 of 23, 48% of the whole residual set): the guard does not fully
block the correct evidence, yet the question is still served FalseRefused.** For these 11 IDs, direct
re-execution of `ChunkOrDocumentMentionsAllEntities` against the real admitted chunks finds that at least
one — often most — of the correct document's own admitted chunks PASS the guard (four IDs pass with zero
missing entities at all: `isa1994-5`, `isc2018-x6`, `ncsc-design-4`, `notices-4`, plus `jcn118-3`/`nsa2023-2`
under the vacuous mechanism). The entity guard is not the explanation for these — something downstream of
it (which surviving candidate `attributeByArgmax` actually scores highest, the entailment score itself, or
generator non-determinism) is. This is not a new finding in kind — `ops/PHASE-A2-FIX2-STATUS-2026-09-13.md`
already named "some fraction... is plain generator/verification non-determinism... not attributable to this
mechanism at all" as a known confound — but STEP 1's execution-based method now sizes it precisely: it is
the SINGLE LARGEST shape in the residual set, nearly half, larger than mechanisms A and B combined.

## Verdict

**Not a clean two-mechanism attribution.** 9/23 (39%) are cleanly A, B, or A+B. The remaining 14/23 (61%)
split into three further shapes, none of which STEP 2's re-scoped census (however it re-scopes the twin
check) can address: THIRD (i) lives in an untouched extraction path, THIRD (ii) is upstream of the guard,
and THIRD (iii) — the largest single share — is downstream of it. Implementing STEP 2 now would be
measured, at best, against a residual set less than 40% of which it could possibly move, making the
screen's own pre-stated bar ("every original regression resolved, zero new") very unlikely to clear even if
STEP 2's mechanism worked perfectly on the 9 it CAN reach — not because STEP 2 would be wrong, but because
most of the 23 were never within its reach to begin with.

Per the directive's own instruction, the session stops here. **STEP 2 (census re-scoped to the served
store, doc-identity role split) is NOT implemented.** STEP 3 (screen) and STEP 4 (full measurement) do not
apply — their own preconditions (STEP 2 landing, then a clean screen) are not reached.

## Named for the operator's adjudication

1. Does the operator want STEP 2 built anyway, scoped explicitly as a partial fix for the 9 A/B cases only,
   with THIRD (i)/(ii)/(iii) named as separate, un-addressed residuals — i.e., relax the screen's own
   "zero new, all resolved" bar to "all A/B-attributable cases resolved," given this is a smaller, honest
   target rather than the one originally pre-stated?
2. THIRD (i) (ALL-CAPS table-heading artifacts feeding the `certain` path) is a distinct, nameable defect
   in its own right, independent of the A2 arc's candidate-path work — worth its own ticket regardless of
   what happens to A2-fix-3b.
3. THIRD (ii) (retrieval misses) is outside the entity-guard's own remit entirely — a retrieval-quality
   question, not a grounding-guard one.
4. THIRD (iii)'s size (11/23, the largest share) suggests the entity guard's OWN remaining contribution to
   the 64-question screen's regression count may be smaller than the original A2-fix-v1 measurement implied
   — worth deciding whether a NEW, narrower measurement of the guard's own isolated effect (holding
   everything downstream fixed) is warranted before investing further fix cycles in this specific
   mechanism.

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since 0f03a5aca
sh scripts/citations.sh --check                                       # violations=0
```

No code changed by this file — attribution-only, against already-committed A2-fix-3 (`cb959f1f3`) and the
already-recorded screen (`0f03a5aca`). Raw artifacts (not committed): `/tmp/a2-mcnemar-run/qid_segments.json`,
`residual23_raw.json`, `residual23_texts.json`, `attrib23_output.txt`.
