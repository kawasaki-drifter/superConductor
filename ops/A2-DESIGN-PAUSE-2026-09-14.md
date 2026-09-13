# A2 design pause — five candidates compared on paper

Per operator DIRECTIVE 2026-09-14: no implementation, no measurement, no gates. This compares five
candidate designs for the question-entity guard's vocabulary problem against three fixed scenarios:
**P1** (both pinned lowercase cases: taiwan/china negative control, ncsc doc-scoping positive), **P2**
(the 64-question screen's known failures — "Scheme"/"Land"/"Edition" recurring within one
topically-narrow document), and **P3** (the single-document rare entity: a person named in exactly one
report). Corpus facts cited below (document counts) are static properties read from the already-ingested
store — not a pipeline run, not a McNemar measurement.

## (a) Cross-document corroboration

**Mechanism**: raise the existing corroboration bar from "seen twice anywhere in the admitted pool" to
"seen in two DIFFERENT documents." A term repeating only within one document's own chunks no longer
qualifies.

**P1 — Taiwan**: passes. "Taiwan" appears in 7 distinct corpus documents (measured directly against the
store: `cabinet-office_integrated-review-refresh_2023.pdf`, `..._national-security-strategy_2025.pdf`,
`chatham-house_uk-china-strategy_2025.pdf`, `council-on-geostrategy_britains-world-geopolitical-maps_2026.pdf`,
`isc_special-report-china_2023.pdf`, `mod_defence-command-paper_2023.pdf`,
`mod_strategic-defence-review_2025.pdf`) — a Taiwan-focused retrieval plausibly surfaces more than one.
NCSC case is unaffected either way (driven by `docIdentityTokens` doc-scoping, not chunk-text
corroboration).

**P2 — Scheme/Land/Edition**: probably helps, not certainly. The specific admitted pool traced for
`isc-russia-2` had "Scheme" repeating across 6 chunks of the SAME document
(`isc_special-report-russia_2020.pdf`) plus 2 chunks of two OTHER documents — cross-document
corroboration resolves it here only if neither of those other two documents also happens to contain
"Scheme." Corpus-wide, "Scheme" appears in 35 distinct documents and "Edition" in 29 — both are common
enough register words that a genuinely unrelated SECOND document in some OTHER admitted pool could
still supply the second occurrence by coincidence, satisfying the bar without the word being any less
generic. Cross-document-ness is a proxy for "real entity," and a sufficiently common register word can
pass it by chance the same way a sufficiently common register word can pass same-document repetition —
the bar is higher, not categorical.

**P3 — single-document rare entity, IN BOLD**: **FAILS BY CONSTRUCTION.** A person named in exactly one
report — however many times within that report — can never be corroborated across documents, because
by definition there is no second document. Raising the corroboration requirement to cross-document
makes this WORSE than the current (cross-chunk) design, not better: the current design at least admits
a name repeated twice within one long document; this one categorically cannot. If P3 is "the guard's
most important client," this design fails its most important client every time, not as an edge case.

**Verdict**: strengthens P2's defense somewhat, at the direct, structural cost of P3. Not recommended as
the sole mechanism given P3's stated priority.

## (b) ALL-CAPS + doc-identity vocabulary only

**Mechanism**: drop ordinary Title-Case chunk-text extraction entirely. Only ALL-CAPS/`hasUpperBeyondFirstRune`
tokens (acronyms, `ModelProvider`-shaped identifiers) and `docIdentityTokens` (doc-scoping) ever populate
the vocabulary — the SAME restriction the original, pre-A2 `ExtractQuestionEntityWords` already accepted
for the question side, applied symmetrically to the chunk side.

**P1 — Taiwan**: **FAILS, a real regression from what A2-fix-2 already achieved.** Neither "Taiwan" nor
"China" is ALL-CAPS or internally-capitalized, and neither is a corpus filename token — under this
design, chunk text contributes nothing for either, extraction returns empty, and the guard reverts to
vacuous pass for this exact pinned case. NCSC case still passes (doc-identity matching is untouched by
this restriction).

**P2 — Scheme/Land/Edition**: fully resolved. None of these are ALL-CAPS; none would ever enter the
vocabulary. This is design (b)'s genuine strength — it eliminates the entire class of "ordinary
capitalized word from prose" pollution by construction, with no heuristic to tune.

**P3 — single-document rare entity, IN BOLD**: **FAILS UNIVERSALLY, WORSE than (a).** An ordinary
person's name is essentially never ALL-CAPS and never internally-capitalized — "Ambassador John Bolton,"
the corpus's own example of a real, heavily-cited single-document witness, would never be extracted
under this design, from ANY document, single or multiply cited. Where (a) fails only the single-document
case, (b) fails the case ENTIRELY, regardless of how many documents mention the person — it discounts
ordinary proper names as a category, not just rare ones.

**Verdict**: cleanly solves P2, at the cost of un-shipping P1's own already-verified fix and structurally
failing P3 worse than any other candidate here. Not recommended.

## (c) Document-frequency-weighted filtering

**Mechanism**: a capitalized term that recurs densely WITHIN one document (its own defined term of art,
used throughout) is treated as register noise; a term that appears sparsely is treated as a name
signal. Inverts this session's own corroboration assumption (more repeats = more trustworthy) for the
specific failure this corpus produces (formal-register documents repeat their own terms of art
constantly).

**P1 — Taiwan**: likely passes. In a real Taiwan-focused admitted pool, "Taiwan" is a topic word but not
typically THE single term-of-art repeated at register-density the way "Scheme" is within a whole report
about one scheme — sparse-to-moderate frequency, on the trusted side of a reasonable threshold. Not
measured; a real calibration question.

**P2 — Scheme/Land/Edition**: directly targets the diagnosed mechanism. "Scheme" repeating 6 times
within one document IS the saturation signature this design is built to catch, by direction of the
signal rather than presence/absence. This is the candidate most directly aimed at the actual root cause
found in the 64-question screen.

**P3 — single-document rare entity, IN BOLD**: **PARTIALLY PROTECTED, WITH A NAMED EDGE CASE.** A
person mentioned once or twice in their one report reads as sparse — exactly the low-frequency signal
this design trusts, and the clean common case P3 describes. But the corpus's own real example
undermines the general case: "Ambassador John Bolton" was quoted so heavily in the ISC Iran report
(25 "Bolton" mentions, 14 "John Bolton," across one single document) that HIS frequency pattern looks
identical to "Scheme"'s — dense, single-document, repeated throughout. A frequency-only rule cannot tell
a heavily-quoted single-document witness from a heavily-used single-document term of art; both saturate
one document and nothing else. This design protects the RARE single-doc entity well and is silent-to-
wrong on the FREQUENTLY-CITED single-doc entity — a real, not hypothetical, corpus-verified gap.

**Verdict**: best fit for the common case of P3 and the strongest direct answer to P2; the frequent-single-
document-witness edge case must be named as a known residual, not assumed solved.

## (d) Plain content-word coverage, curated stopword list, no entity vocabulary

**Mechanism**: abandon entity extraction entirely. Score coverage over the question's own content words
(after a manually curated stopword list — explicitly including known register nouns like "scheme,"
"committee," "programme," "edition" — removes generic vocabulary) against the candidate's text/doc
identity, case-insensitively, at the WORD level rather than the entity level. This generalizes A2's own
`QuestionContentFallbackCovers` from a fallback into the universal mechanism.

**OVER-VETO RISK, STATED HONESTLY, BOTH DIRECTIONS**: the calibration is unresolved and matters more
than the mechanism. **OR-semantics** (any one shared content word passes) is what `QuestionContentFallbackCovers`
already does, and it is TOO PERMISSIVE for P1's own acceptance bar — the Taiwan chunk shares "china"
with the question, which alone would pass it under pure-OR, defeating the specific veto the pinned case
requires (china alone is not enough; taiwan must also be required). **AND-semantics** (every content
word must be covered) is the opposite failure — it demands the cited passage echo essentially every
word of the question, which ordinary paraphrase never does, and would be expected to over-refuse
broadly across the whole 691, not just the cases A2 targets. A real design needs a THRESHOLD between
these (e.g., "most" content words, or a weighted score) that is not specified by "word-level coverage"
alone and would need genuine calibration against the goldset to land anywhere useful — this is not a
free design, it inherits the SAME kind of tuning problem entity-vocabulary approaches have, one level
down.

**P1 — Taiwan**: fails under pure-OR (see above); plausibly passes under a correctly-tuned AND/threshold
variant, unverified.

**P2 — Scheme/Land/Edition**: resolved by construction if the curated stopword list is maintained
correctly — but "curated" means a human enumerates every register word this corpus's formal writing
capitalizes, ongoing, by hand, as new documents are ingested. Unlike (a)/(b)/(c), this design has no
general RULE for the pollution class, only a list, and the list is exactly the kind of open-ended
enumeration this file's OWN existing guards (`frameOperators`, `scopeAdjunctHeads`) already document as
a known, accepted, bounded-cost trade-off elsewhere — consistent with this codebase's style, but a
maintenance surface, not a closed fix.

**P3 — single-document rare entity, IN BOLD**: **NOT STRUCTURALLY DISCOUNTED — the design's real
strength.** There is no corroboration or frequency concept here at all; a name is just another content
word, exactly as protected (or not) regardless of how many documents or chunks mention it. This is the
only candidate besides (e) that does not need a special case for P3 at all.

**Verdict**: cleanly avoids discounting P3, cleanly resolves P2 via a maintained list rather than a
rule, but the calibration question for P1 (where between OR and AND does the real threshold sit) is
open and would need real measurement before this could be trusted — the honest position is "promising,
unverified," not "solved."

## (e) Model-based extraction as a rostered capability (sketch only)

**Mechanism**: provision a dedicated NER (named-entity-recognition) model as another rostered capability
alongside the existing entail/rerank singletons (`scd-entail`, `scd-rerank` — same `Pinned`-hash,
boot-time-activation pattern already documented in `TASKS.md`), replacing the capitalization heuristic
with the model's own entity classification for both the question and each candidate.

**P1/P2/P3, briefly**: a competent NER model should handle all three cleanly in principle — case-robust
entity detection (P1), correct rejection of ordinary common nouns regardless of corpus register (P2),
and no document-frequency dependency at all (P3, the strongest of any candidate here, since NER
classifies from local linguistic context, not repetition).

**Costs named, not resolved, per the DIRECTIVE's own instruction:**

- **Provisioning cost**: a fifth artifact-hash-pinned binary (joining `scd`, `scd-entail`, `scd-rerank`,
  and the tokenizer/model files each already carries) — real operational weight (another model to
  provision, verify, keep resident, keep in sync across upgrades) and real latency cost (another model
  call in the serve path, on top of the entailment call this guard already precedes).
- **Trust-path question, the more serious one**: this file's OTHER deterministic guards
  (`numericGuard`, `denialGuard`, `redactionGuard`) exist SPECIFICALLY on the principle that "the model
  is never asked to be right about X" — safety-critical preconditions are checked deterministically
  precisely so the entailment model's own judgment is never the thing being trusted for THAT decision.
  An NER model deciding what counts as an entity reintroduces exactly the kind of model-dependency those
  guards were built to avoid, one layer up: the question-entity guard would now be gated by a SECOND
  model's probabilistic judgment, not a deterministic rule, with its own failure modes (a NER model can
  mis-tag a name, especially — the same risk raised for P1 elsewhere — on lowercase, casually-typed
  input it may not have been trained to expect) that this design does not name a way to audit or
  fail-closed against. This is a real, not cosmetic, departure from the file's own stated design
  philosophy and deserves the reviewer's own judgment before anything is built.

**Verdict**: the strongest per-scenario fit on paper, and the one most in tension with this codebase's
existing trust model. Sketch only, per instruction — not scoped further here.

## Recommendation (reviewer rules)

Given P3 is named as the guard's most important client: (a) and (b) are ruled out — both fail it by
construction, not as an edge case. Between (c) and (d): (c) most directly targets the ROOT CAUSE this
session's own measurement traced (single-document register saturation), and (d) most cleanly avoids any
structural P3 discount at all — the two are not mutually exclusive, and the CURRENT architecture already
runs an entity-match primary path with a content-fallback secondary path, so a `(c)`-shaped refinement of
the primary path alongside the EXISTING `(d)`-shaped fallback is a plausible next design, not a rebuild.
(e) is worth keeping on record as the principled long-term answer if the cheaper designs prove to have
no clean threshold, but its trust-path cost argues for trying (c)/(d) first. This is offered as this
session's own read, not a decision.
