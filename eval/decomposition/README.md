# Decomposition phase — Step 1 mechanism selection, component level

Per Dave's DIRECTIVE ("Decomposition phase: make claims atomic, measured as one change"), Step 1:
mechanism candidates tested at component level, no production wiring. This is a CHECKPOINT — the
table below goes back to Dave before any wiring happens.

## The fidelity set

`fidelity-set-2026-09-05.json`: 20 real served-answer claim texts mined from this arc's own run logs
across the whole session (baseline, v1, v1.1, floor runs, phase2b runs, plus one older W2 run for
`comms-3`) — 5 genuinely compound (`comms-3`, `dcp-x3`, `medopc-1`, `ncsc-review2023-2`, `eq-3`) and
15 atomic, including 14 of the 15 standing chronic flappers named in `eval/CHRONIC-FLAPPERS-
2026-09-04.md` (`sdr-3` substitutes for the one flapper — `rusi-osint-3` is already the 15th — this
set actually covers 14 flappers plus `sdr-3` as a clean atomic control, 20 total with `comms-3`/
`dcp-x3` explicitly named by the DIRECTIVE).

## Candidate (i) — deterministic sentence-split

Adapted from `api/grounding/support.go`'s existing `splitSentences` (already shipped, used today for
chunk-premise decomposition) — split on `.`/`!`/`?` followed by whitespace/EOL, no model call.

**Result: 20/20 fidelity (by construction — a lossless split cannot add or drop content). Atomicity:
correctly splits the ONE cross-sentence compound case (`eq-3`, 2 sentences → 2 correct facts) but
completely fails on all 4 single-sentence, "and"-joined compounds — including BOTH of this phase's
own named motivating cases (`comms-3`, `dcp-x3`).** Zero added variance, zero added latency (a string
operation). **Verdict: safe, but does not reach the target shape.**

## Candidate (ii) — post-generation decomposition call

A second call to the same generation model, given ONE already-generated claim, asked to split it into
atomic sub-claims as JSON. Prompt and raw outputs: `candidate-ii-prompt-and-outputs.md`.

**Result: 10/20 clean fidelity (50%), plus 2/20 outright malformed JSON** (`medopc-1`, `rusi-osint-3`
— two string arrays concatenated with no comma, invalid per `json.Unmarshal`, despite an explicit
"respond with ONLY a JSON array" instruction). Real, confirmed content-fidelity failures, independent
of any test-methodology issue (this candidate was tested with EXACTLY the reference it was asked to
decompose, so its failures are not a reference-mismatch artifact — unlike candidate iii, below):
severe qualifier drops (`ipa-bulkacq-3` loses the entire object of the claim; `medopc-x3` drops
"upskilled", "a high level of", and "within the first ten minutes" — all three qualifiers vanish;
`isc-erwt-x1` drops the load-bearing "As of 2019"), and one active quantitative distortion bug on
`ipco2023-x4`: a single combined total (131 errors across 4 categories) gets duplicated into FOUR
separate false per-category counts ("131 errors relating to surveillance" / "...property
interference" / etc., each individually wrong). **Verdict: DISQUALIFIED on fidelity — real, severe,
repeated, measured failures, not a close call.**

## Candidate (iii) — prompt-only fix to the existing generation call

A first-pass generation call (question + real corpus passage, no separate decomposition step) using
an improved `ask` prompt with an explicit atomicity instruction and worked example. Prompt and raw
outputs: `candidate-iii-prompt-and-outputs.md`.

**A real methodology flaw in this test, caught and corrected before reporting, not glossed over:**
candidate (iii) is a FRESH generation from the real corpus passage — it never sees the historical
`original_claim_text` the fidelity set recorded. An independent verification pass (a separate,
non-authoring agent) checked candidate (iii)'s output against `original_claim_text` as instructed,
and found 13/20 apparent failures. **Several of those are not real defects — they are the independent
check comparing candidate (iii)'s fresh, passage-grounded answer against a DIFFERENT, sometimes-wrong
historical answer**, not against what candidate (iii) was actually given:

- `sdr-3`: flagged as "corrupted 2.6% → 2.5%, fabricated claims." The REAL corpus passage says
  **2.5%**, not 2.6% — the historical served answer's "2.6%" was itself a pre-existing hallucination
  from an earlier, unrelated run. Candidate (iii)'s output is CORRECT and its "fabricated" claims (a
  3% ambition, "subject to economic and fiscal conditions") are real, verbatim content from the same
  passage. This was the independent review's single most severe flagged failure, and it is not a
  failure at all — corrected to PASS.
- `ipa-bulkacq-3`: flagged as "total content substitution, unrelated to the original claim." The
  historical claim was itself a wrong refusal (the corpus DOES answer this question — "three working
  days" — the original system just failed to find it). Candidate (iii) was given the real, correct
  passage and answered it correctly. Corrected to PASS.
- `isc-ar2325-2`, `jccn125-x2`: similar reference mismatches (an added "in the UK" that IS in the real
  passage; an apparent "polarity flip" that is really candidate (iii) correctly using better retrieved
  context than the original run had). Corrected to PASS.
- `isc-erwt-x1`: flagged as inventing an unrelated 2012 fact. The real passage given to candidate
  (iii) explicitly included BOTH the 2012 and 2019 facts for contrast — not fabricated, a scoping
  choice (arguably a good one), not a fidelity violation.
- `contest-x5`: the passage in `questions.json` itself is already truncated ("2017 are estimated to
  have cost..." — missing "The five terrorist attacks in the UK in" from the front, a pre-existing
  corpus-ingestion artifact). Candidate (iii) cannot be faulted for not stating "five," which it was
  never given. Its one real, minor issue here is dropping "up to" (a ceiling → point-figure softening,
  present in what it was given).

**Corrected count, checked against what candidate (iii) actually received: 6 of 20 real, confirmed
fidelity issues (30%)**, not 13/20:
1. `comms-3` — vocabulary substitution: "soldiers"/"satellite terminal" for the passage's own "crew"/
   "station," borrowed from the QUESTION's phrasing rather than the corpus's own words — the exact
   `24GROUND-P32` pattern this system has already measured once before.
2. `ncsc-review2023-2` — drops "28" and misattributes "18" (of 28 incidents, not of 297 reports).
   Notably, this SAME conflation is already present in the original historical claim — the pre-
   existing system already gets this exact nested-partitive sentence wrong; candidate (iii) inherits
   the error rather than introducing a new one.
3. `contest-x5` — drops "up to" (minor).
4. `iiss-europe-defence-2` — drops "eight," "SIGINT and ELINT," and the IISS/US-allocation
   attribution; a real, more substantial detail loss.
5. `jccn125-1` — severe: output is the bare fragment `"September 2025"`, dropping the entire subject
   ("Joint Capability Concept Note 1/25 was published").
6. `jccn125-2` — drops the approach's own NAME ("Coalition") entirely, leaving an unnamed definition,
   and drops the purpose clause ("to integrate decision-making and actions towards the end state").

**Verdict: still fails the strict "passes fidelity absolutely" bar (6/20, not 0/20) — but the
corrected 30% failure rate is a fundamentally different, more encouraging picture than the
uncorrected 65%, and the failure modes are narrower and more addressable** (vocabulary grounding,
name/label dropping) **than candidate (ii)'s** (severe qualifier loss, an active quantitative-
distortion bug, and JSON malformation). Zero added variance beyond what today's system already has
(same call pattern, same model, no second round-trip) — the flapper-relevant property the design
section named as the most important one for (i), true here too by a different route.

## Summary table

| candidate | fidelity | atomicity (where it splits) | added variance | added latency (own) |
|---|---|---|---|---|
| (i) deterministic split | 20/20 (100%) | reaches 1/5 compound shapes | none | none |
| (ii) post-gen decomposition call | 10/20 clean + 2/20 malformed JSON (50%) | good where correct, but one active distortion bug | a NEW model call per claim | +1 round-trip per claim |
| (iii) improved first-pass prompt | 14/20 corrected (70%) | clean single-assertion pieces; 2 redundant-duplicate cases (`jcn118-x1`, minor) | none (same call as today) | none |

## Honest conclusion — no clean winner at this pass

None of the three candidates achieves the stated bar ("passes fidelity absolutely") as literally
tested. (i) is safe but largely inert against the target shape. (ii) is disqualified — real, severe,
repeated fidelity failures plus format unreliability. (iii) is the strongest candidate by a wide
margin once the test's own reference-mismatch artifacts are corrected, but still shows 6 real,
confirmed issues in 20 cases, concentrated in two identifiable, narrower failure modes (vocabulary
grounding to the corpus's own words; dropping a claim's own identifying name/label) that a further-
tightened prompt could plausibly address — untested this pass. This is a checkpoint finding, not a
selection: reported back to Dave rather than a mechanism chosen unilaterally.
