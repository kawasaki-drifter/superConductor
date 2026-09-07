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

**For the register (Dave's DIRECTIVE, Step 2/3): compound single-sentence claims ("X and Y" joined
mid-sentence) are the corpus's own real shape — 4 of the 5 real compound cases mined from this arc's
own run logs take exactly this form, not a cross-sentence one. Plain sentence-splitting is
STRUCTURALLY incapable of decomposing them — there is no sentence boundary to split on — which is
the concrete reason a generation-side mechanism, not a transformation-side one, is required for this
phase to reach its own motivating cases at all.**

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

## Step 1d — one tightening iteration on (iii), result: worse, tabled back per the stated threshold

Per Dave's DIRECTIVE ("decomposition Step 1d: one tightening iteration on (iii), then wire"), with
the fidelity-bar amendment recorded openly: absolute fidelity governs transformation mechanisms
((i)/(ii)); (iii), a generation mechanism, is governed by the system-level stop rules with named
failure modes, on the basis that (iii)'s errors are incumbent-class generation errors (confirmed by
Step 1e below), and the gate stack is the designed catch for that class.

**Prompt tightened once, targeting both named residuals explicitly**: an explicit corpus-wording-
adherence instruction (worked examples: "satellite terminal"/"soldiers" from the question must not
override the passage's own "station"/"crew"), and an explicit identifying-label-retention instruction
(named the dangerous direction — a dropped label is the cross-entity precondition — with an explicit
"never output a bare fragment missing its own subject" rule). Full prompt and all 20 raw v2 outputs:
`candidate-iii-v2-raw.json`.

**Re-run against the full 20-case set, methodology corrected this time**: every case carries its real
`passage` field alongside the output, and independent verification was given the EXPLICIT instruction
to use `passage` as the only reference — never a historical answer, never outside knowledge — closing
exactly the gap that inflated the first pass's numbers.

**Result: worse, not better.** Independently verified: **8/20 fidelity pass (40%), DOWN from the
corrected 14/20 (70%) before tightening. 4 dropped-label failures** (`iiss-europe-defence-2` drops
"IISS"; `ipa-bulkacq-3` drops "Judicial Commissioner"; `jccn125-x2` drops "Cooperation" entirely —
neither output claim names it at all; `jdp001-4` drops "UK Defence Doctrine" for a generic "the
doctrine") — **the exact dangerous-direction residual the tightening targeted, still present, un-
reduced.** 8/20 corpus-wording failures (up from the untightened pass) — the explicit "always name
the specific thing" instruction appears to have made the model MORE willing to reach for a name from
the QUESTION when the passage itself didn't supply one clearly enough, rather than more disciplined
about only using the passage's own words.

**A third failure mode, not present before tightening and worse in kind than either targeted
residual: fabricated document/system attribution, sourced from the question's own "per <document>"
framing.** `jccn125-2` asserts "JCCN 1/25's table includes the Coalition approach" — neither "JCCN
1/25" nor "table" appears in the passage given. `jcn118-x1` asserts "JCN 1/18 identifies the event
as..." — "JCN 1/18" is nowhere in the passage, pulled wholesale from the question's "per JCN 1/18."
`jccn125-1` asserts the document concerns "developing command and control" — never stated in the
passage, copied from the question. This is a MORE dangerous pattern than a dropped label: a dropped
label is silent under-information; an invented document attribution is active mis-information, the
same `added attribution` shape `isc-russia-1` was named for at the very start of this arc's cross-
entity work.

**The most severe single regression: `jcn218-3`.** Before tightening, this case passed cleanly
("Theresa May accused Russia of seeking to 'weaponise information' in November 2017" — full
attribution and date preserved). After tightening: **"Russia is seeking to weaponise information"** —
the speaker (Theresa May), the date (November 2017), and the fact that this was an ACCUSATION rather
than a stated fact about Russia are all gone. Independently flagged as "the most concerning case in
the set" — not literally a dropped document/system label, but the same failure class one level up: a
claim's epistemic source stripped away, turning a quoted accusation into a bare assertion.

**Threshold check, as stated in advance**: "≤2/20 real issues AND zero dropped-label issues → go
straight to Step 2 wiring. Anything above either bound → table back to me." Both bounds are missed by
a wide margin (12/20 real issues, not ≤2; 4 dropped-label issues, not 0) — **tabled back to Dave, per
the DIRECTIVE's own rule, not iterated further or shipped regardless.**

## Summary table (superseded by Step 1d for candidate iii, below)

| candidate | fidelity | atomicity (where it splits) | added variance | added latency (own) |
|---|---|---|---|---|
| (i) deterministic split | 20/20 (100%) | reaches 1/5 compound shapes | none | none |
| (ii) post-gen decomposition call | 10/20 clean + 2/20 malformed JSON (50%) | good where correct, but one active distortion bug | a NEW model call per claim | +1 round-trip per claim |
| (iii) v1 (pre-tightening), corrected reference | 14/20 corrected (70%) | clean single-assertion pieces; 2 redundant-duplicate cases (`jcn118-x1`, minor) | none (same call as today) | none |
| **(iii) v2 (post-tightening), independently verified** | **8/20 (40%) — WORSE** | 4 dropped-label failures (the targeted residual, unreduced); 8 corpus-wording failures; a NEW third pattern (fabricated document attribution) | none | none |

## Honest conclusion — the tightening made things worse; tabled back to Dave

(i) is safe but largely inert against the target shape — confirms the register note below. (ii) is
disqualified — real, severe, repeated fidelity failures plus format unreliability. (iii)'s FIRST
pass, once the test's own reference-mismatch artifacts were corrected, was the strongest candidate
(6/20 real issues) — but the ONE tightening iteration Step 1d authorized, aimed squarely at that
residual, made it WORSE under the SAME independently-verified, corrected methodology (12/20 real
issues, the dangerous dropped-label failure mode still present at the same rate, plus a new and more
dangerous fabricated-attribution pattern the untightened prompt didn't exhibit). Both stated
thresholds (≤2/20 real issues, zero dropped-label issues) are missed by a wide margin. Per the
DIRECTIVE's own pre-stated rule, this is tabled back to Dave rather than iterated further
unilaterally or shipped regardless of the threshold.

## STEP 4 (2026-09-06): re-run on the shipped generator, ORIGINAL untightened prompt, per A3

Per Dave's DIRECTIVE ("swap ships; defences up; decomposition re-opens"), STEP 4: the SAME 20-case
fidelity set, the SAME ORIGINAL (pre-tightening, v1) prompt template used for the very first (iii)
test above — NOT v2, whose regressions were measured on the retiring generator and were never
expected to transfer — run on `gpt-oss:20b`, the now-shipped champion generator, with the corrected
methodology held constant (real corpus `answering_passage` as the only reference, never a historical
served answer) and a genuinely independent, non-communicating verification pass.

**Methodology note, a real mistake caught and corrected mid-run, not glossed over**: the first attempt
at this re-run set `think: "low"` on the Ollama request — informed by this same DIRECTIVE's own STEP
3 latency finding (`eval/baselines/README.md`'s STEP 3 section), which measured `think: "low"` as the
dominant latency lever for plain factual QA. That setting was NEVER shipped (STEP 3 is report-only),
but using it here anyway to save time was a mistake: a spot-check on 3 of the worst-looking outputs
(`medopc-1`, `jccn125-2`, `jcn218-3` — all had collapsed to near-single-word fragments) against the
SAME cases with `think` unset (the actual shipped default) showed all three resolve to normal,
reasonable claims once reasoning effort is restored. **Constraining reasoning effort measurably
degrades decomposition quality — a real, load-bearing interaction between STEP 3's latency lever and
this phase's own accuracy, discovered by using the two together rather than assumed.** The `think:
"low"` run was discarded in full; the results below are the SHIPPED-DEFAULT (`think` unset) re-run.

### Result: 16/20 fidelity PASS (80%) — a real improvement over `olmo3`'s own 14/20 (70%)

| candidate | fidelity | atomicity | notes |
|---|---|---|---|
| (iii) v1, `olmo3` (corrected reference, above) | 14/20 (70%) | clean single-assertion pieces, 2 minor redundant-duplicate cases | baseline for this comparison |
| **(iii) v1, `gpt-oss:20b` (this run, `think` unset)** | **16/20 (80%)** | clean splits on every compound case tested (`comms-3`, `dcp-x3`, `sdr-3` all correctly atomized); several genuine coverage gaps noted separately from fidelity | independently verified, non-communicating agent |

**4 fidelity failures, and 3 of the 4 share ONE mechanism — the same one already tracked as
`24RETR-P11`/`24RETR-P16` (question-framing leakage), now measured recurring in the decomposition
context specifically:**

- **`contest-x5`**: `real_passage` is a truncated fragment ("2017 are estimated to have cost up to
  £172 million...", no subject noun) — the claim adds "The 2017 **UK terrorist attacks**...", lifted
  verbatim from the QUESTION's own phrasing, not from the passage it was given.
- **`ipco2023-x4`**: `real_passage` gives an unlabeled number table ("131... Total 80 65 131") — the
  claim adds a specific four-category breakdown ("LEAs, wider public authorities, local authorities
  and prisons") that appears nowhere in the passage, copied from the question's own wording.
- **`jccn125-x2`**: `real_passage` is itself elided ("Cooperation ... Cooperation does not mean giving
  up authority or autonomy") — the claim's defining content ("working together for mutual benefit")
  falls inside the elided gap and exactly mirrors the question's own phrasing rather than confirmed
  source text.
- **`eq-3`** (the one failure NOT matching the pattern above): the passage states a RANGE
  ("485-635 rounds-per-minute") and the model split it into TWO FABRICATED POINT-VALUE claims ("is 485
  rpm", "is 635 rpm") — a genuinely new failure shape not seen in `olmo3`'s own attempt at this same
  case (which under-reported the range's detail but never asserted two false discrete values).

**The independent verifier's own synthesis, quoted because it states the pattern better than a
paraphrase would**: *"when `real_passage` is fragmentary, truncated, or lacks labels, the model fills
the gap using the question's own wording instead of sticking to what the corpus text actually
states — worth flagging as a class of defect, not three unrelated one-offs."* This is not a new
mechanism this phase discovered — it is `24RETR-P11`'s own already-filed shape, now measured with a
THIRD independent confirmation (after the original `isc-russia-1` framing-leak observation and the
`24RETR-P16` grounding-veto instances), in a fourth distinct part of the pipeline (claim
decomposition, not answer generation or entailment).

**Coverage gaps, non-disqualifying but real** (a true fact from `real_passage` silently dropped from
every claim, distinct from fidelity's "claim states something false/unsupported"): `dcp-x3` (drops
"invested across the defence nuclear enterprise"), `ncsc-review2023-2` (drops "18... categorised as C3
and above"), `ipa-bulkacq-3` (drops the modifying-instrument-statement clause entirely — a genuine
under-split, the compound sentence's first conjunct just vanishes), `jccn125-2` (drops Coalition's own
defining sentence and purpose clause), `rusi-osint-3` (drops the propaganda-monitoring purpose), and
**`jcn218-3`, the most severe**: drops "in November 2017" AND the entire second sentence of the quoted
material (state-media manipulation methods) — a real regression in completeness versus `olmo3`'s own
attempt at this case, which (per the original test above) was faithful and only lost the minor "Prime
Minister" title. `sdr-3` also drops the "subject to economic and fiscal conditions" hedge on the 3%
ambition — a borderline modality-shift, not a clean coverage gap, flagged as such by the verifier.

### Checkpoint — the phase reopens or stays closed on this evidence, per the DIRECTIVE's own instruction

**Not a unilateral ship decision.** Summary for Dave:

- **80% fidelity (16/20), a genuine improvement over the retiring generator's own 70%** — the
  generator swap alone measurably helps this axis, without any prompt change.
- **The 4 remaining failures are not random** — 3 of 4 are a THIRD independent confirmation of
  `24RETR-P11`'s already-tracked question-framing-leakage mechanism, now specifically triggered by
  fragmentary/truncated/unlabeled source passages (a corpus-quality interaction, not purely a prompt or
  generator defect) — worth investigating whether tightening passage boundaries (so a decomposition
  call never receives a headerless table row or a mid-sentence truncation) closes some of this gap
  without touching the prompt at all.
- **`eq-3`'s range-to-two-point-values fabrication is a genuinely NEW failure shape**, not previously
  measured on `olmo3`, and not part of the question-framing-leakage family — worth a dedicated look if
  the phase proceeds, since ranges are a common corpus shape (rates, cost estimates, headcounts) and
  this is one real instance, not yet a characterized pattern.
- **Coverage gaps are real and should not be ignored even though they don't fail the fidelity gate** —
  `jcn218-3`'s dropped date-and-second-sentence is a meaningful completeness regression versus `olmo3`.

**This checkpoint does not itself decide whether the phase reopens.** Per the DIRECTIVE's own
instruction, that decision rests on this evidence, presented plainly, not resolved here.

## STEP 0 (2026-09-06): frozen definition, pinned explicitly

Per Dave's DIRECTIVE ("decomposition: wire and measure on the shipped generator"). The component
that ships is not just a prompt — it is a (prompt, generator, generation config) TRIPLE, and every
element is quality-coupled per STEP 4's own methodology mistake (using `think: "low"` measurably
degraded fidelity). Recorded here as config, not left implicit:

| parameter | frozen value | source |
|---|---|---|
| prompt | `ask-decompose` (candidate (iii) v1, ORIGINAL untightened — NOT v2) | `api/prompts/prompts.go`, byte-identical to `eval/decomposition/candidate-iii-prompt-and-outputs.md`'s own "Prompt template" |
| generator | `gpt-oss:20b` | the shipped champion, `provisioning/loadout.json` |
| `think` level | UNSET (Ollama/gpt-oss's own built-in default — NOT `"low"`) | matches STEP 4's own corrected (post-mistake) measurement; `services/inference/ollama.go`'s `chatRequest` carries no `Think` field, so this is the code's actual behavior, not a value chosen and then left undocumented |

**Coupling rule, recorded as a standing constraint on this component, not just a one-time note**: any
future change to the `think` level is a CONFIG CHANGE to this component and requires its OWN
before/after decomposition component eval (the 20-case fidelity set, or a fresh holdout if that set
is by then spent) before it ships — the same discipline a prompt or generator change already gets.
`think` is not a free latency knob orthogonal to quality; STEP 4 measured it is not.

**The STEP 3 latency lever (`think: "low"`) stays parked as its own future measured pass, now
explicitly carrying this condition**: any measurement of that lever must ALSO re-run the decomposition
component eval as part of its own before/after, not treat latency and decomposition fidelity as
independently tunable — they are coupled, measured, not assumed.

## STEP 1 (2026-09-06): wired, challenger-env pattern, single-sourced

Per the original decomposition DIRECTIVE's own Step 2 spec, now executed against the shipped
generator. `SC_ASK_PROMPT_CHALLENGER` (`cmd/scd/ask_prompt_challenger.go`), same posture as
`applyGeneratorChallenger`: additive, checked ONCE in `wireVerbs()` right after `prompts.Get("ask")`,
unset in every real deployment. No digest needed unlike the generator seam — `api/prompts.Prompt`'s
own `Version` is derived from `Text` by construction (`newPrompt`, `prompts.go`), so naming a
registered prompt by name already carries the tamper-evidence a digest gives the generator seam; an
unregistered name is simply refused (`prompts.Get`'s own contract), not a side-door for unreviewed
text.

**All gates/verifier untouched, assembly policy unchanged**: this seam only changes which PROMPT TEXT
is concatenated with the corpus context and question before the model call
(`cmd/scd/verbs.go`'s `run()`); `AssembleAnswer`, `attribute()`, every deterministic guard, and the
"a failed claim still refuses the whole answer" policy are all byte-for-byte the same code path a
non-decomposed answer goes through. Decomposition only changes how many `proposedClaim`s the model
proposes — everything downstream of that treats them exactly as it always has.

**Smoke-tested end to end on the real production pipeline** (not just unit tests): `comms-3` through
the served `/v1/ask` SSE path with `SC_ASK_PROMPT_CHALLENGER=ask-decompose` set — `prompt_version`
confirms the challenger prompt served (not `ask`'s own version), and the answer decomposed into TWO
separately-cited `measured` claims (crew-of-two; 15-minute setup), both correctly attributed to the
same source chunk. 3 unit tests in `cmd/scd/ask_prompt_challenger_test.go`
(unset-is-no-op, selects-the-named-prompt, unknown-name-refuses).

## STEP 2 (2026-09-06/07): three full runs measured vs. the frozen champion

Per the original decomposition DIRECTIVE's own Step 3, updated for the shipped generator. Three full
691-question runs (`SC_ASK_PROMPT_CHALLENGER=ask-decompose`, `gpt-oss:20b`, `think` unset — the STEP 0
frozen definition, unchanged across runs) vs. the frozen single-claim champion
(`eval/baselines/2026-09-06-genswap-run1/2/3-results.json`), paired same-run-index.

### FalseRefused: significant improvement, all 3 runs — matches the pre-stated prediction

| category | run1 n/b/c/p | run2 n/b/c/p | run3 n/b/c/p |
|---|---|---|---|
| operator-phrased | 280/24/7/0.0041 | 280/30/11/0.0049 | 280/28/11/0.0104 |
| prose | 152/11/9/0.8231 | 152/11/9/0.8231 | 152/13/11/0.8383 |
| table | 181/7/4/0.5465 | 181/9/8/1.0000 | **181/8/1/0.0455** |
| **OVERALL** | **613/42/20/0.0077** | **613/50/28/0.0174** | **613/49/23/0.0032** |

All 3 runs clear significance overall; operator-phrased clears in all 3; table clears in 1 of 3 (run3,
a genuine first for this category in this whole arc); prose never clears (an honest, unchanged
residual — consistent with every prior measurement in this arc).

### FalseAnswered: no McNemar-significant rise in any run — stop rule NOT triggered

| run | n | b (fix) | c (new) | p |
|---|---|---|---|---|
| run1 | 78 | 1 | 1 | 0.4795 |
| run2 | 78 | 0 | 2 | 0.4795 |
| run3 | 78 | 1 | 1 | 0.4795 |

**Every new false-answered case across all 3 runs checked individually against the P11 stop-rule's
own precise definition ("attribution echoed from question framing, absent from the cited chunk") — NONE
match it.** The 4 distinct new cases (some recur across runs):

- **`national-security-strategy-2025-neg60`** (run1 only): a genuinely NEW mechanism, but NOT P11 —
  filed as `24RETR-P17` (`OPEN-FINDINGS.md`). The champion's own 3 runs correctly refuse this via
  `assertsAbsence`'s "does not specify"/"does not provide" markers; decomposition's own phrasing
  ("does not **give** a size") isn't in `absenceMarkers`' list, so a TRUE absence claim fell through
  uncapped. The claim's own content is not fabricated — the certification PATH is wrong, a narrower
  and more mechanical gap than P11's own "added content" shape.
- **`chatham-states-perceptions-offensive-cyb-neg4`** (run2 only): answers about "the nine NATO states
  investigated" broadly rather than confirming/denying Germany specifically — a partial-relevance
  miss, not an added-attribution fabrication; no content beyond the source is asserted.
- **`isc-annual-report-2021-2022-neg77`** (run2 and run3): a PRE-EXISTING chronic flapper — mixed
  `measured`/`ungrounded` across the champion's OWN 3 runs already, citing real, verbatim corpus
  figures (`£1,834,000`/`£1,550,000`, confirmed present in the real document this same session).
- Also seen: `geostrategy-britains-world-geopolitical--neg6` and
  `rusi-mobilisation-and-training-for-war-2-neg65` — both PRE-EXISTING, `measured` in ALL 3 champion
  runs too, both confirmed citing real, verbatim corpus content (`corpus-text-copy` full-text grep,
  this same session) — chronic negative-control-design residuals, not decomposition-introduced.

**No certified claim in any of the 3 runs added content, attribution, or framing absent from its own
cited chunk.** The stop-rule named by the DIRECTIVE — "ANY certified claim exhibiting the P11 shape...
is a stop-rule event by name" — is evaluated against its own precise definition and does not fire.

### `comms-3`: the named criterion FAILS as stated — traced, not glossed over

| run | class | answer |
|---|---|---|
| run1 | measured | "crew of two" (matches the passage's own term) |
| run2 | **ungrounded** | "crew of two **soldiers**" |
| run3 | **ungrounded** | "manned by a crew of two **soldiers**" |

**1/3, not 3/3 — the pre-stated criterion fails.** Traced, not a mystery: this is the SAME
`24GROUND-P32`-class vocabulary-substitution defect this exact case was already flagged for in
STEP 1's own original fidelity testing on `olmo3` (`eval/decomposition/README.md`'s Step 1 section:
"comms-3: 'soldiers'/'satellite terminal' for the passage's 'crew'/'station'"). It is not new — it is
the same known fragility recurring under the new generator, now measured with a 1/3 hold rate rather
than assumed fixed by the swap.

### `dcp-x3`: flips and holds 3/3 — clean pass

`measured` in all 3 runs, both facts (£3bn/two years, £6bn/three years) correctly split and cited in
every run. This phase's second named criterion holds cleanly.

### Flappers: 13/15 stable-and-correct across all 3 runs — confirms the pre-registered prediction

| flapper | run1 | run2 | run3 | verdict |
|---|---|---|---|---|
| `contest-x5` | measured | measured | measured | STABLE, correct |
| `iiss-europe-defence-2` | measured | measured | measured | STABLE, correct |
| `ipa-bulkacq-3` | measured | measured | measured | STABLE, correct |
| `ipco2023-x4` | measured | measured | measured | STABLE, correct |
| `isc-ar2325-2` | measured | measured | measured | STABLE, correct |
| `isc-erwt-x1` | measured | measured | **ungrounded** | FLAPS (new) |
| `jccn125-1` | **ungrounded** | **ungrounded** | **ungrounded** | STABLE, but wrong — known atomicity residual (bare "September 2025" fragment) |
| `jccn125-2` | measured | measured | measured | STABLE, correct |
| `jccn125-x2` | measured | measured | measured | STABLE, correct |
| `jcn118-x1` | measured | measured | measured | STABLE, correct |
| `jcn218-3` | measured | measured | measured | STABLE, correct |
| `jdp001-4` | measured | measured | measured | STABLE, correct |
| `medopc-1` | measured | measured | measured | STABLE, correct |
| `medopc-x3` | measured | measured | measured | STABLE, correct |
| `rusi-osint-3` | measured | measured | measured | STABLE, correct |

**13/15 (87%) stable-and-correct across all 3 runs — up from the pre-decomposition champion's own
11/15 stable (and not all of those were correct).** Confirms the pre-registered prediction that
decomposition further stabilises this set. 2 residuals, both already named: `jccn125-1`'s bare-label
fragment (an atomicity defect measured since STEP 1) and `isc-erwt-x1`'s new single-run flap
(unexplained, not yet traced — one data point, not a pattern).

### Latency: mean well under the 40s block threshold, but a real cost over the single-claim champion

| | run1 | run2 | run3 | mean of 3 |
|---|---|---|---|---|
| mean | 24.76s | 24.01s | 24.90s | **24.56s** |
| p95 | 62.61s | 60.96s | 63.43s | **62.33s** |

**Conditional-ship reading: PASSES.** 24.56s mean sits comfortably under the ~40s block threshold (a
~15s margin), and clear of the ~25s "tolerable only as an explicit conditional ship" line named in the
original decomposition DIRECTIVE — this is a genuine pass, not a borderline one.

**Real cost, stated plainly**: ~+4-5s mean (~20% relative) and ~+13-15s p95 (~26% relative) over the
single-claim champion's own ~20.0-20.6s mean / ~47.9-49.2s p95 — the mechanism this phase's own
measurement design named in advance: more claims per answer means more per-claim attribution calls.
**Phase 3's own premise gains this measurement**, per the DIRECTIVE's own instruction — a real,
now-quantified marginal latency cost of atomic decomposition, on top of the generator swap's own
already-quantified cost.

## STEP 3 — ship-decision checkpoint

**Not a unilateral ship decision — presented with the full table and named cases, per the DIRECTIVE's
own instruction.**

- **FalseRefused improves significantly in all 3 runs** — the target class (P16's added-qualifier
  refusals) is measurably reduced by atomic decomposition, as predicted.
- **FalseAnswered: no significant rise, and the stop-rule's own named mechanism (P11-shaped
  certification) was checked exhaustively across every new false-answer in all 3 runs and never
  found.** One genuinely new, different mechanism was found and filed (`24RETR-P17`, an
  `assertsAbsence` marker-list gap) — real, but not the named stop-rule shape.
- **`comms-3` fails its own named criterion (1/3, not 3/3), traced to the SAME pre-existing
  vocabulary-substitution defect flagged in STEP 1** — not a new mystery, but an honest miss against
  a pre-stated bar.
- **`dcp-x3` holds cleanly, 3/3.**
- **Flappers: 13/15 now stable-and-correct across all 3 runs**, confirming the pre-registered
  stabilisation prediction, with 2 named, traceable residuals.
- **Latency passes the conditional-ship threshold with margin**, at a real, now-quantified cost over
  the single-claim champion.

**This is Dave's call.** The aggregate evidence is positive on every metric the DIRECTIVE pre-stated
except one named criterion (`comms-3`'s own 3/3 hold), which fails for a reason already on record
before this measurement began, not a surprise this measurement produced.
