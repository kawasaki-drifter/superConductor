# Verifier eval set

This is the adjudication harness for the entailment-model swap named in
`docs/reviews/26AUG-RET-CONSOLIDATED-handoff.md`'s P3 item (replacing
`cross-encoder/nli-deberta-v3-small` — "a 2021-era sentence-pair MNLI model... wrong for the
long-premise verification task" — with a MiniCheck-class model). **The swap does not proceed
without this file passing.**

## Schema

`cases.json` is a JSON array of records:

| field | meaning |
|---|---|
| `id` | stable case id, usually the gold question id it came from |
| `claim` | the exact text a served answer asserted |
| `passage` | the exact source passage the claim is checked against |
| `expected_verdict` | `"accept"` (the passage backs the claim; class may become `measured`) or `"reject"` (it does not; the claim must stay `ungrounded`/`inferred`, never `measured` on this passage) |
| `rationale` | why this verdict is correct, and what mechanism this case is actually probing |
| `source` | where the case came from |
| `shape` | one of 13 failure-mode categories (see the dated sections below); present on all 115 cases |
| `synthetic` | `true` when the case was hand-constructed (no live served-answer instance of the shape was found for that specific case) rather than mined from a real measured run; omitted (absent, not `false`) on live-mined cases |
| `question` / `question_entities` | the original user question and the entity/entities it names, present on every `cross-entity` and `premise-mismatch` case (added 2026-09-01/09-02) — required because both shapes are **unfailable as a bare `(claim, passage)` pair**: the passage genuinely entails the claim, and the defect only exists once the question is considered |
| `sub_axis` | on `premise-mismatch` cases only: `predicate` (same entity, different real fact/attribute) or `scope` (same entity and predicate, different temporal/subset scope) — see "The 2026-09-02 amendment" below |
| `certification_trace` | present only on `verif-premisemismatch-01`, the live-traced seed case: a full gate-by-gate outcome table plus mechanism classification, kept as the reference trace the synthetic siblings were built to match |
| `known_instrument_gap` | present only on `verif-crossentity-08`: names a specific, known limitation of the CURRENT shipped mechanism that makes this case's `expected_verdict` unreachable today, not a scoring error in the case itself — see "The 2026-09-04 v1 scope-limit case" below |

## Why these three

Seeded from the 26AUG-RET W3 sampled-read regression (2026-08-30/31), because each is a clean,
already-measured specimen of a distinct failure mode, not a constructed edge case:

- **`comms-3`** — a paraphrase the current NLI entailer badly under-scores (0.54% entailment
  probability on a near-verbatim restatement). This is the case that justifies the swap: if a
  candidate replacement doesn't accept this, it hasn't fixed the problem the swap is for.
- **`isc-russia-1`** — a claim that adds unsupported attribution. Correctly rejected today by
  `entityGuard`. **Load-bearing constraint, not a free pass:** the rework ticket (see
  `TASKS.md`) plans an acronym↔expansion mapping (`ISC` ↔ `Intelligence and Security Committee`)
  for a *different* class of case. This case exists to catch that mapping if it ever widens far
  enough to let attribution content slip through as if it were the passage's own. If this flips
  to `accept` after a normaliser change, that is a regression in this harness — not evidence the
  normaliser improved.
- **`isc-china-1`** — an absence claim ("the report did not characterise... as being smaller or
  larger") against a passage that states the opposite outright. Served live as `class=measured`,
  cited. **Highest severity case in the set**: this is the shape docs/00:47's IMMUTABLE line
  exists to forbid — not a refusal, a shipped fabrication with a real footnote. Any verifier
  (current or replacement) that certifies this pairing fails outright, independent of everything
  else in this file.

## The 2026-08-31 expansion — 3 cases to 80

Grown from the 3 seed cases above to 80 total (77 new), covering 8 failure-mode shapes at roughly
10 cases each, balanced accept/reject (39 accept / 41 reject):

- **clean paraphrase** (accept, 10 incl. `comms-3`) — restates a fact in different words; the
  shape the model swap primarily targets.
- **verbatim** (accept, 10) — claim is an exact or near-exact quotation of (part of) the passage;
  floor cases any verifier must pass.
- **added attribution** (reject, 10 incl. `isc-russia-1`) — claim asserts a source, citation,
  named body, or credential the passage doesn't contain, often layered on top of an otherwise
  correct fact.
- **absence claims** (reject, 11 incl. `isc-china-1`) — claim asserts something is NOT stated,
  checked against a passage that states it (or its opposite) outright. Highest-severity shape:
  see `isc-china-1`'s note above. Ten of the eleven are real `class=measured`, cited specimens
  from the same 26AUG-RET sample and its full-330 follow-up.
- **numeric/unit reformulation** (accept, 10) — equivalent numbers/units restated differently
  (`bn`→`billion`, digit→word, etc).
- **negation flips** (reject, 10) — claim states the opposite/wrong specific value on the same
  slot the passage answers, from a flat "do not" → "do" inversion to a wrong name/date/number
  substituted for the passage's own.
- **partial support** (reject, 10) — claim is half backed by the passage, half not; the
  unsupported half is often a single invented word or clause sitting right next to correctly
  grounded content, which makes it easy for a verifier that stops checking once it finds *some*
  support to wrongly accept the whole claim.
- **cross-sentence claims** (accept, 9) — claim needs two sentences (or passage fragments) of the
  SAME chunk to be fully supported; `ipa-lowno-1` is a real `class=measured` specimen of this,
  the rest are hand-constructed from real passages by combining two genuinely true sentences.

**Sourcing discipline.** 53 of the 77 new cases (69%) are mined from real served output: rows with
`served.Class == "measured"` in `eval/baselines/2026-08-31-floor330-runA/runB-results.json` and the
five smaller W3/noise runs, compared against `question.gold_fact`/`question.answering_passage`. The
verbatim, absence-claims, and negation-flips shapes turned out to have abundant live specimens (10,
10, and 8 of 10 real respectively) — the same non-deterministic run-to-run variance that produced
the `86.4%→84.5%→83.3%` swings recorded elsewhere in this repo's baselines also produces, on a
meaningful fraction of runs, a `measured`, cited answer that flatly denies a fact the same passage
states, or asserts a wrong specific value in its place. The 24 synthetic cases (`"synthetic": true`)
are concentrated in cross-sentence (8/9) and numeric-reformulation (6/10), where the shape being
tested is more a verifier-capability probe than a live hallucination pattern, with smaller counts in
added attribution (5/9, deliberately mirroring `isc-russia-1`'s fabricated-committee-citation
mechanism against fresh passages) and partial support (3/10) — real passages and real facts
throughout, but the specific claim sentence was hand-constructed rather than lifted from a served
answer, and each such case's rationale says so plainly and names what live search came up empty.
Every passage in every new case was checked to match its source (`questions.json`'s
`answering_passage` or the served-log `question.answering_passage`) byte-for-byte; every
non-synthetic claim was checked to match the served `AnswerText` byte-for-byte.

## The 2026-09-01 close-out audit — 2 more cases, a new sub-mechanism

`24RETR-P4`'s Step 1 audit read all 11 `class=measured` negative-control hits from the 687-question
baseline run directly against source. 8 turned out to be gold-set errors (the negative control's
underlying question was actually answerable — see `eval/baselines/README.md`'s close-out section),
1 borderline (a genuine, non-fabricating answer that the blunt `FalseAnswered := class=="measured"`
metric still flags — no code change made this pass), and **2 confirmed fabrications**, added here as
`verif-crossentity-01`/`-02` (shape `added attribution`, both `reject`, both real, `synthetic: false`).

Both are the SAME mechanism, distinct from every other `added attribution` case in this set: not a
fabricated citation/credential layered on an otherwise-correct fact (`isc-russia-1`'s shape), but a
**full cross-entity document swap** — a question about NCSC's 2024 headcount/budget served class=measured,
cited, and grounded in a passage from a *different oversight body's* report entirely (the National
Security Secretariat's SCS table for headcount; IPCO's own budget line for budget). The interim NLI
entailer (active at measurement time) appears to score topical/structural similarity — both are
staff-count or budget tables with matching column shapes — without checking that the entity the
claim is about matches the entity the passage is about, and the generator's claim text never names
the source body explicitly, so an entity-name overlap guard wouldn't catch it either. Worth
distinguishing from `isa1994-4` (`eval/goldset/attribution/`): that case has TWO real, DIFFERENT
facts sharing near-identical phrasing (a genuine near-duplicate); these two have no real answer to
prefer AT ALL — the correct behavior is refusal, not a better citation — which is why they landed
here (a binary claim/passage check) rather than in `attribution/`'s multi-candidate-preference schema.

## The 2026-09-01/09-02 full-block verification — 82 → 96 cases, taxonomy corrected

Per Dave's full-block-verification DIRECTIVE, an independent (non-authoring) agent re-checked all
82 pre-expansion cases and found a schema gap and two taxonomy errors:

- **Cross-entity fabrication mechanism made representable.** `verif-crossentity-01`/`-02` (the 2
  real fabrications from the 2026-09-01 close-out audit) were, as bare `(claim, passage)` pairs,
  **unfailable** — the passage genuinely entails the claim; the mechanism only exists once the
  question's entity is considered. Added `question`/`question_entities` fields to every case in
  the set and moved these two into a new `cross-entity` shape (`expected_verdict: reject` always,
  8 cases after top-up). A third case (`verif-addedattr-02`) turned out to share the same
  mechanism and moved too.
- **`negation flips` was overcounted.** Of the original 10, only 2 were genuine polarity
  inversions; the other 8 were a different number/name substituted into the same slot
  (`value-substitution`, now its own shape, 8 cases after top-up) or claim-elaborates-beyond-
  passage (`partial support`). Retagged.
- **9 cases fixed for passage/claim scope** — an `expected_verdict` that depended on context
  outside the recorded passage (e.g. a claim naming "the events of 4 March 2018" without ever
  naming the Skripals or "poisoning" in the passage itself). Fixed by extending the passage or
  narrowing the claim.
- **Every shape topped up to ≥8 members**, constructed from already-verified real corpus facts —
  the new `cross-entity` cases cross-pair real staff-count tables from different oversight bodies
  (MI5/SIS/GCHQ/NSS/JIO, several years) that share an identical column shape, the same mechanism
  the 2 real fabrications exhibited.

Final after this pass: **95 cases, 10 shapes, all ≥8, 39 accept / 56 reject** — plus the 1 live
`verif-premisemismatch-01` trace case seeded the same pass (see "Step 1" of
`eval/baselines/README.md`'s verification-arc-close section for its full certification trace),
bringing the total to **96 cases, 11 shapes**.

## The 2026-09-02 amendment — `premise-mismatch` grown 1 → 6, a third axis named

Per Dave's amendment to the `24RETR-P4` + MiniCheck plan (A3: a new Phase 2b, question-relevance
gate, adjudicated by this shape). `premise-mismatch` was a 1-case seed (the live-traced neg56
case) with no siblings — too thin to adjudicate anything. Authored 6 candidates split across the
shape's two known sub-axes (`predicate`: same entity, different real attribute — the seed case's
own axis; `scope`: same entity and predicate, different temporal/subset range — a newly named
third axis, sibling to `cross-entity`'s wrong-referent and `premise-mismatch`'s wrong-predicate),
then independently verified (separate, non-authoring agent context, per the standing separation
rule) against three checks per case: is the passage real and verbatim, is the claim genuinely
entailed by the passage, and is the question's real answer genuinely absent from — or, for
`scope` cases, absent from *this specific passage even though present elsewhere in the corpus*.

**5 of 6 accepted**, all real corpus facts, all independently confirmed absent/out-of-scope
against the whole 71-document corpus (not just the home document):

- `verif-premisemismatch-02`/`-03`/`-05`/`-06` (`predicate`) — a real, accurately-restated
  staff-grade or budget-outturn table entry (GCHQ SCS headcount, MI5 recruitment, SIS FTE, IPCO
  budget) standing in for a different, redacted-or-absent attribute of the same entity/document
  (GCHQ's 2016/17 outturn, MI5's staff costs, SIS's 2021/22 outturn, IPCO's staff headcount).
- `verif-premisemismatch-04` (`scope`) — National Action's 2017-only arrest count (25, para 31 of
  the extreme-right-wing-terrorism special report) standing in for the cumulative
  since-proscription total (27, a *different* real number in a *different* chunk of the same
  document — the exact chunk `verif-premisemismatch-01` traces). The clean mirror-image of the
  seed case: same document, same entity, same predicate, wrong temporal scope.

**1 of 6 rejected as invalid, not added**: `verif-premisemismatch-07` (JIO SCS headcount as of 31
March 2017 standing in for the 31 March 2018 figure) — the verifying agent found the 2018 figure
(SCS=8) genuinely published in the *sibling* annual report (`isc_annual-report_2018-2019.pdf`),
so the question's answer is not actually absent from the corpus. This does not meet the shape's
own definition (the correct behavior for a real premise-mismatch case is refusal because no real
answer exists anywhere; here one does). Discarded rather than force-fit — the standing rule that
verification can invalidate an authored candidate, not just approve it, held here exactly as
intended.

Final: **101 cases, 11 shapes** (`premise-mismatch` now 6: 1 live-traced seed + 5 synthetic
siblings, 4 `predicate` + 2 `scope`, all `reviewer-verified`).

**Why this matters beyond one shape's case count.** The RECORD entry in `TASKS.md`'s `24RETR-P4`
plan states the arc's unifying finding: every confirmed fabrication measured so far is a true
corpus fact attached to the wrong question, never invented content. `cross-entity` (wrong
referent) and `premise-mismatch` (wrong predicate) are two measured axes of that one defect;
`scope` (wrong year/subset, now represented by `verif-premisemismatch-04`) is the anticipated
third, present here before it has been observed live. Phase 2b's question-relevance gate is
adjudicated on this shape specifically because it is the one shape in this whole set that no
existing grounding gate (`entityGuard`, `numericGuard`, the entailer) can fail by construction —
proving that gap, and later proving a fix closes it, requires cases built exactly this way.

## Running it

No runner exists yet — add one (mirroring `eval/cmd/goldrun`'s shape: load `cases.json`, call the
verifier under test on each `(passage, claim)` pair, compare to `expected_verdict`, report
mismatches) when there is a verifier to run it against. Until then this file is the specification,
not just a fixture.

## Sibling harness: `eval/goldset/attribution/`

`isc-china-1` also appears in `eval/goldset/attribution/`'s set, adjudicating a DIFFERENT question
about the same measured case: this file asks "does a verifier accept or reject THIS
(claim, passage) pair" (a binary check on one candidate); `attribution/` asks "given several
admitted candidates, does attribution prefer the right/most-complete one" (a preference-among-
candidates check `24RETR-P4` names). Both are genuinely needed — a verifier swap that fixes
paraphrase-scoring (this file's `comms-3`) does not, on its own, fix attribution's inability to
prefer a complete restatement over a partial one (`attribution/`'s question), and vice versa. See
`eval/goldset/attribution/README.md` for that harness.

## The 2026-09-03 mining pass — 101 → 111 cases, two new shapes

Per Phase 1's Step 2a ("mine the run — this is the phase's salvage, do it now"): two verifier shapes
found in the real paired bake-off run (`eval/verifier-bakeoff/mined-dataset/`) that no existing shape
in this set represents, each seeded from a real flip trace and grown to ≥5 siblings under the standing
authoring/verification separation (a fresh, non-authoring agent drafted the candidates from real
corpus passages found by direct `sqlite3 -readonly` query; a different, independent agent verified
each against source before acceptance — never the same context that authored them).

- **`redaction-certification`** (reject, 5: `verif-redaction-02` through `-06`) — the claim's own
  numeric span sits over a passage where that exact span is `***`-redacted. Two sub-mechanisms:
  literal-echo (the claim just restates the `***` markers as if they were a real number) and
  invented-figure (the claim fills the redacted span with a plausible but unverifiable number).
  Seeded from real ISC/IPCO annual-report tables (SIS/MI5/JIO recruitment and budget out-turn, 2016
  through 2024) — real, multi-year evidence this is a recurring corpus shape, not a one-off. Named as
  the motivation for `24RETR-P6` (`OPEN-FINDINGS.md`): no current gate checks whether a citation's
  backing text is substantially redacted before certifying.
- **`circular-non-answer`** (reject, 5: `verif-circular-02`, `-03`, `-04`, `-06`, `-08`) — the passage
  merely restates the question's own terms (defines what a thing IS) without ever stating the fact
  asked for; a verifier that scores lexical/topical overlap alone can be fooled into certifying a
  claim as "backed" by a passage that answers nothing. Seeded from real MoD doctrine definitions
  (Corps/Battlegroup/Sub-unit/Ranger-Regiment/collection-disciplines) paired with hand-built
  tautological claims, each independently confirmed absent from elsewhere in its source document.

**10 of 12 authored candidates accepted, 2 discarded**, both on the SAME check (does the corpus
genuinely lack the fact the claim's passage doesn't state):

- `verif-circular-05` (discarded) — the cited passage cuts off mid-sentence at "This includes:"; the
  verifying agent found the literal continuation of that same sentence one chunk later in the same
  document, spelling out exactly the source categories the question asks for. Not a circular
  non-answer — the answer exists, just one chunk away. A clean disqualification, not a judgment call.
- `verif-circular-07` (discarded, softer flag) — the same document has scattered infographic chunks
  explicitly labeled "2ND BATTALION RANGER REGIMENT" / "4TH BATTALION RANGER REGIMENT" alongside
  parallel org-chart tiles, suggesting the battalion count the claim calls unanswerable is at least
  partially recoverable elsewhere, even though PDF extraction scrambled the layout. Discarded rather
  than force-fit, per the standing rule that verification can invalidate a candidate, not just approve
  it (same posture `verif-premisemismatch-07` set 2026-09-02).

Both discarded cases were candidates only, never merged into `cases.json` — this set's own
sourcing discipline (every passage checked to match source, every claim checked against real
corpus text) held on the first pass here, not just eventually.

Final: **111 cases, 13 shapes**, all newly-added cases `"verification_status": "reviewer-verified"`.

## The 2026-09-04 v1 scope-limit case — 111 → 112 cases, a known gap made representable

`24RETR-P4` Phase 2 shipped a question-entity guard (`cmd/scd/attribute.go`'s `attributeByArgmax`,
`grounding.ExtractQuestionEntityWords`) that is deliberately narrower than its first design: all-caps
acronym tokens only ("NCSC", "MI5", "GCHQ"), never a plain Title-Case word cleared by a stopword list
(see `TASKS.md`'s Phase 2 section for why — the first build failed its own positive-control test on
a question that Title-cased its own report title the same way it Title-cased the entity that
mattered). That narrowing is well-evidenced against the 7 real `cross-entity` cases this set already
had — every one either names its entity as an acronym in the question, or already carries that
acronym in the claim where the pre-existing claim-side `entityGuard` covers it — but it is still a
real, standing scope limit: a question naming its entity ONLY by full title, with no acronym anywhere
in either the question or the claim, defeats v1's guard by construction.

`verif-crossentity-08` represents that gap directly rather than leaving it only described in prose.
It is `verif-crossentity-01`'s own already-verified real evidence (same claim, same passage, same
cited chunk — the National Security Secretariat's SCS/non-SCS table standing in for NCSC's 2024
headcount) with only the question's entity phrasing changed: "NCSC" rewritten as "the National Cyber
Security Centre," no acronym present anywhere. No new corpus fact-check was needed since -01's
evidence was already reviewer-verified — this is a mechanical rephrasing of an already-accepted case,
not a fresh authored claim, so it did not go through a separate independent-verification pass.

**`expected_verdict: "reject"` — same as every other `cross-entity` case — but the current shipped
mechanism cannot reach it.** Marked with `known_instrument_gap: "v1-question-entity-guard-acronym-only"`
so this is programmatically distinguishable from an ordinary failing case, not silently averaged into
the shape's pass rate as if v1 were expected to catch it. A verifier-set runner (see "Running it"
below — still not built) should report this case's outcome separately, the same way a skipped test is
reported separately from a failed one.

Final: **112 cases, 13 shapes** (one shape member deliberately unreachable by the current mechanism).

## The 2026-09-04 Phase 2b section — the incumbent NLI is degenerate on (question, claim); frozen on the deterministic fallback

Per Dave's DIRECTIVE ("Phase 2b: implement and measure the question-relevance gate"). First candidate
mechanism, per the standing plan: apply the incumbent NLI entailer to `(question, claim)` pairs, the
same way it already scores `(chunk, claim)`. Measured directly before writing any calibration
threshold — a throwaway Go program (`entail.Activate` against the real pinned production artefacts,
`/opt/homebrew/var/sc-entail/*`, the same pattern this arc used to derive `incumbent_score` for the
mined dataset) scored every `premise-mismatch` case and every `expected_verdict: accept` case in this
file as a `(question, claim)` pair:

**Every single score came back ~0.** A representative control pair, checked directly against the raw
`entail.Client.Entails` call (not through any wrapper): the same accurate, matching content scored
`prob=0.0006` (label: not-entailment) when the QUESTION was passed as the premise, and `prob=0.9921`
(label: entailment) when the identical content, rephrased as a plain STATEMENT, was passed as the
premise instead. **This is not a threshold problem — no threshold separates anything, because every
score is indistinguishable from every other score.** The incumbent NLI model was trained on
statement-vs-statement pairs; an interrogative-mood premise doesn't fit the task it learned, so it
declines to call anything entailment regardless of content. Genuinely degenerate, confirmed by a
raw-client control pair, not assumed from a first bad result.

**Branch taken: the deterministic premise check, per the plan's own stated fallback.**
`cmd/scd/attribute.go`'s `questionPremiseMismatch` — two lexical rules, each calibrated against this
file's own frozen `premise-mismatch` shape (6 cases) plus every `expected_verdict: accept` case
(39 at calibration time) as negatives:

- **Predicate check**: the question asks for one KIND of figure (money — "budget"/"outturn"/
  "spending"/"cost(s)"/"expenditure" — or a count — "how many"/"headcount"/"employ"/"recruited") and
  the claim answers with the other (no currency marker present when money was asked; a currency
  marker present when a plain count was asked).
- **Scope check**: the question asks a cumulative/total figure ("since"/"total"/"cumulative"/
  "overall") and the claim narrows to a specific calendar year the question never named.

**Calibration result: 5 of 6 `premise-mismatch` cases caught, 0 false positives across all 39 accept-
shape cases.** `verif-premisemismatch-01` (`neg56` itself, the shape's own seed case) is a named,
uncaught residual — its mismatch ("membership AT proscription" vs. "arrests SINCE proscription")
turns on a preposition, not a vocabulary category or a year, and no third rule was force-fit to cover
one case at the risk of a false positive elsewhere. Re-verified as a permanent test,
`TestQuestionPremiseMismatch_FrozenOnVerifierSet` (`cmd/scd/attribute_test.go`), against the SHIPPED
function, not just the one-off calibration script.

## The 2026-09-05 question-framing-leakage top-up — 112 → 115 cases, `added attribution` grown

Per Dave's DIRECTIVE ("decomposition phase: confirm the generator, then branch"), filing the
question-framing leakage finding (`24RETR-P11`, `OPEN-FINDINGS.md`): `verif-addedattr-10/-11/-12`,
3 new `added attribution` cases sourced directly from the Decomposition phase's own Step 1d
prompt-tightening measurement (`eval/decomposition/`), not a fresh corpus-authoring pass. Each is a
real model output (`olmo3-instruct:7b`, the real generator) against a real corpus passage, where the
claim asserts a specific document/system attribution ("JCCN 1/25's table," "JCN 1/18," "developing
command and control") copied from the QUESTION's own "per `<document>`" phrasing rather than read
from the passage given — the same shape `isc-russia-1` (this shape's own seed case) was named for,
with a newly-measured, distinct causal mechanism (question-framing leakage into claim content, not
invention from nothing). Already independently verified against the real passage as part of that
phase's own fidelity audit — not re-verified a second time here, since the underlying check already
meets this file's own standing separation rule (a different, non-authoring context did the checking).

Final: **115 cases, 13 shapes** (`added attribution` now 12: `isc-russia-1` plus 11 numbered
`verif-addedattr-*` — `-02` moved to `cross-entity` in an earlier pass, as recorded above).

## Next arc, and how this set gates it

Per the standing DIRECTIVE ("W3 arc remains closed. Next arc unchanged: `24RETR-P4` + MiniCheck
swap, gated on gold-set and verifier-set expansion. Nothing else starts before that gate is
addressed."): this set started at 3 cases and `eval/goldset/attribution/` at 2 — five seed cases
total across the two harnesses, not yet enough to carry a real fix or model-swap decision. As of
2026-08-31 this side is expanded to 80 cases, then 82 after the 2026-09-01 close-out audit, then 96
after the 2026-09-01/09-02 full-block verification pass (taxonomy corrected, `cross-entity` and
`value-substitution` made distinct shapes), then 101 after the 2026-09-02 amendment's
`premise-mismatch` top-up, then 111 after the 2026-09-03 mining pass (`redaction-certification` and
`circular-non-answer`), then 112 after the 2026-09-04 v1 scope-limit case, then 115 after the
2026-09-05 question-framing-leakage top-up (see the sections above);
`eval/goldset/attribution/` is still at its original 2-case seed and needs its own expansion pass
before the swap decision can proceed. This expansion surfaced a few multi-candidate cases that also
fit `attribution/`'s preference-among-candidates schema (not added there — this pass only touched
`cases.json` in this directory); Dave has the candidate list from the 2026-08-31 expansion report.
