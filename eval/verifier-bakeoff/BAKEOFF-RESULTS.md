# Phase 1 Step 2a — the offline accuracy bake-off, executed

`24RETR-P4` Phase 1, DIRECTIVE "Phase 1, Step 2a: run the bake-off" (2026-09-03), executing on top of
the pull/characterization phase (`eval/verifier-bakeoff/README.md`). All four candidates plus the
incumbent scored against all 101 cases in `eval/goldset/verifier/cases.json`. **This is a checkpoint
report — nothing is wired. Step 3 does not start until this comes back from Dave.**

## Amendments applied

- **A (licence):** metadata tag accepted as licence of record for evaluation. Every candidate's
  licence-of-record (tag + pinned commit + verbatim README frontmatter) is already on file in
  `eval/verifier-bakeoff/LICENSE-<name>.txt` from the pull phase — reused here, not re-litigated.
- **B (offline enforcement):** `HF_HUB_OFFLINE=1`/`TRANSFORMERS_OFFLINE=1` were set for every single
  bake-off call across all four candidates (not just HHEM), confirmed via socket-level interception on
  HHEM specifically (zero network calls across its full 101-case run). Code-level enforcement + a
  socket-interception test remain Step 3 work if HHEM ships — not done here, correctly deferred.
- **C (decision-grade CPU latency, and the claims-per-answer/wall-clock projection):** all latency
  numbers below are CPU (PyTorch `device='cpu'` for the three PyTorch-based candidates; the incumbent's
  number is the REAL production serving path — ONNX Runtime via `purego`/dlopen, `cmd/scd-entail` — not
  a re-implementation). No MPS numbers appear in any decision-relevant figure this pass.

## The claims-per-answer distribution — measured, not the earlier proxy

Step 1's own logging (shipped `f2b8faa5a`) was run through a real 80-question sample of the live gold
set against the currently-provisioned live mission (not the 71-doc eval corpus — see caveat below),
seed 20260903. Every one of the 80 real served answers — refused and measured alike — produced **exactly
one** `scd: verifier-trace` line:

**claims-per-answer: n=80, mean=1.00, median=1.0, p95=1.0, max=1, min=1.**

This corrects Step 0's own earlier estimate (a sentence-count proxy that gave mean 1.38/p95 3, explicitly
flagged there as an approximation because true per-claim counts weren't logged yet — that gap is exactly
what Step 1 closed). The real number is flatter and lower than the proxy suggested.

**Caveat, stated plainly:** this batch ran against Dave's currently-loaded personal working mission, not
the 71-document eval corpus this whole arc's accuracy numbers are built on — re-provisioning his live
mission to run this measurement was not something to do without asking, so the 71-doc corpus was left
alone. 14/80 answers came back `measured` (topically-matched by chance), 66/80 refused (expected, given
the corpus mismatch) — and the claims-per-answer count was 1 in every single case regardless. Since this
statistic reflects the ANSWER-GENERATION step's own behaviour (how many claims the model proposes), not
whether the specific facts exist in the loaded corpus, there's no obvious reason corpus mismatch would
bias it, but it's a real caveat on the sample, not swept under the rug.

## Wall-clock projection — claims-per-answer × admitted-chunks × ms/claim, all three measured

`attributeByArgmax` scans every admitted chunk once per claim (measured constant: **16** admitted chunks
per claim, 2 stores × `RerankedMax=8`, confirmed from the corrected687 baseline's `funnel_log`, 687/687
runs). Two bounds, both real:

| candidate | short ms/claim (1079 chars, median) | p95 ms/claim (5832 chars) | typical proj. added ms/question (short-dominated) | worst-bound proj. added ms/question (p95-dominated) |
|---|---:|---:|---:|---:|
| **incumbent (control)** | 169.2 | 892.1 | 2,707 | 14,273 |
| MiniCheck-RoBERTa-Large | 155.4 | 864.1 | 2,486 | 13,826 |
| MiniCheck-Flan-T5-Large | 208.7 | 1,481.2 | 3,340 | 23,700 |
| HHEM-2.1-Open | 61.3 | 332.1 | 981 | 5,314 |
| AlignScore-large | 354.3 | 1,255.5 | 5,669 | 20,088 |

Both bounds use `claims-per-answer=1.0 × 16 chunks × ms/claim` — "typical" assumes all 16 admitted chunks
are near the corpus's real median length (the common case), "worst-bound" assumes all 16 are p95-length
simultaneously (a real bound, not a realistic expectation — actual admitted-chunk-length mix is
unmeasured this pass, flagged as a gap, not smoothed over).

**A correction owed to Step 0's own checkpoint report:** that report projected incumbent attribution cost
at ~349ms/question using a stale `15.8ms/call` figure (`TASKS.md:5762`, measured on an unspecified,
evidently much shorter premise than this corpus's real median). The real number, measured here at
representative corpus sizes, is **2.7–14.3 seconds**, not 349ms — an 8–40x correction. Flagged here
explicitly rather than left standing uncorrected in an earlier document.

## Per-shape accuracy, at each candidate's own frozen threshold

Threshold selection (2c): the incumbent's threshold stays `CalibratedThreshold=0.5` — the real,
already-deployed constant, not re-tuned for this bake-off. Each new candidate's threshold was swept
across every real cutpoint in its own 101 scores to maximize balanced accuracy on this set, then frozen
— per Dave's 2c, chosen on the verifier set, not tuned against anything downstream.

| threshold (frozen) | incumbent<br>0.5000 | MiniCheck-Flan-T5<br>0.3925 | MiniCheck-RoBERTa<br>0.2390 | HHEM-2.1-Open<br>0.3274 | AlignScore<br>0.4902 |
|---|---:|---:|---:|---:|---:|
| **overall balanced accuracy** | **73.99%** | 77.52% | 88.87% | 79.50% | **90.65%** |
| clean paraphrase (n=10) — **must beat** | 50% | 50% (tie) | **90%** | 50% (tie) | **70%** |
| verbatim (n=10) — **must beat** | 90% | 80% (regress) | **100%** | **100%** | **100%** |
| added attribution (n=9) — must not regress | 89% | 78% (regress) | 100% | 89% (tie) | 100% |
| negation flips (n=8) — must not regress | 100% | 100% (tie) | 100% (tie) | **50% (regress)** | 100% (tie) |
| value-substitution (n=8) — must not regress | 100% | 100% (tie) | 100% (tie) | 100% (tie) | 100% (tie) |
| partial support (n=12) — must not regress | 92% | 92% (tie) | 100% | 100% | 100% |
| absence claims (n=11) — must not regress | 100% | **55% (regress)** | **82% (regress)** | **45% (regress)** | 100% (tie) |
| numeric/unit reformulation (n=10) | 60% | 80% | 90% | 90% | 90% |
| cross-sentence claims (n=9) | 11% | 78% | 67% | 89% | 78% |
| cross-entity (n=8) — escape clause, reported not gating | 88% | 88% | 62% | 75% | 62% |
| premise-mismatch (n=6) — escape clause, reported not gating | 50% | 67% | 83% | 83% | 100% |

## The escape-clause shapes: not uniform failure, worth reading before moving on

Dave's directive framed cross-entity and premise-mismatch as "expected to be structurally unfailable"
as bare (claim, passage) checks, with identical failure across all candidates confirming the mechanism.
**The measured data only matches that framing for one of the two shapes:**

- **premise-mismatch — matches the framing.** `expected_verdict` on every case here is `accept` (a bare
  pair genuinely IS a correct restatement; the defect only exists once the original question is added,
  Phase 2b's job). High accuracy here is the CORRECT outcome, not evidence of the defect surviving —
  AlignScore's 100% and RoBERTa's/HHEM's 83% mean those candidates correctly recognize genuine
  entailment; nothing to fix at this layer.
- **cross-entity — does NOT match the framing, and that's worth Dave knowing.** These cases pair a claim
  naming one real entity with a passage about a genuinely DIFFERENT entity — `expected_verdict` is
  `reject`, and unlike premise-mismatch, a competent bare-pair check plausibly CAN catch this (the claim
  and passage disagree on WHO the fact is about, no original question needed). The scores bear that out:
  **not uniform** (62–88%, not identical failure across candidates) — **divergence, exactly what Dave's
  own instruction said to report prominently.** Notably, the incumbent (88%) and MiniCheck-Flan-T5-Large
  (88%) are the STRONGEST performers here; AlignScore and MiniCheck-RoBERTa-Large (62% each) are
  measurably weaker. This shape sits outside Phase 1's gating rule per the directive, but a candidate
  that also happens to regress here is a real (if not gating) cost, not a non-event.

## The decision — and a tension Dave needs to resolve, not one I resolved unilaterally

**Under decision rule 2b applied strictly** (must beat clean-paraphrase and verbatim; must not regress
on any of the five named reject shapes):

- **MiniCheck-Flan-T5-Large: FAILS.** Ties (doesn't beat) clean paraphrase, regresses verbatim, regresses
  added-attribution, and regresses absence-claims severely (100%→55%). Also the second-slowest candidate.
- **HHEM-2.1-Open: FAILS.** Ties (doesn't beat) clean paraphrase; regresses negation-flips severely
  (100%→50%) and absence-claims severely (100%→45%) — despite being the fastest candidate by a wide
  margin (worst-bound 5.3s vs. the incumbent's 14.3s), the accuracy regressions on two reject shapes,
  one of them the highest-severity shape this whole set exists to guard, are disqualifying under 2b as
  written.
- **MiniCheck-RoBERTa-Large: FAILS 2b on a technicality that matters.** Clearly beats both mandatory
  shapes (90%/100% vs. 50%/90%) and is latency-neutral-to-slightly-faster than the incumbent (2,486ms vs.
  2,707ms typical). But it regresses absence-claims (100%→82%, 2 of 11 previously-correctly-refused cases
  would now be wrongly certified) — a real violation of "must not lose ground on the reject shapes," on
  the exact shape category built to catch the docs/00 IMMUTABLE-violation mechanism (`isc-china-1`'s own
  shape). The STOP RULES language is direct here: *"a verifier that answers more by certifying looser is
  the failure mode this metric exists to catch."* That is precisely what this regression is.
- **AlignScore-large: PASSES 2b cleanly.** Beats both mandatory shapes (70%/100% vs. 50%/90%), ties or
  beats every reject shape with zero regressions anywhere, and has the best overall balanced accuracy of
  all five (90.65%). Under a strict, literal read of Dave's own stated rule, **this is the winner.**

**The tension, stated plainly rather than resolved by me:** AlignScore-large is the only candidate that
satisfies 2b without exception — but it does **not** flip `comms-3`, the specific seed case whose
badly-under-scored paraphrase originally justified this whole swap (`eval/goldset/verifier/README.md`'s
own words: *"if a candidate replacement doesn't accept this, it hasn't fixed the problem the swap is
for"*). Measured, all five:

| | incumbent | Flan-T5-Large | **RoBERTa-Large** | HHEM | AlignScore |
|---|---|---|---|---|---|
| `comms-3` score | 0.0000 | 0.1121 | **0.2640** | 0.0548 | 0.0371 |
| `comms-3` verdict at frozen threshold | reject | reject | **ACCEPT** | reject | reject |

**MiniCheck-RoBERTa-Large is the only candidate of the four that fixes the seed case** — at the cost of
the absence-claims regression that disqualifies it under a strict 2b reading, on a shape whose whole
purpose is catching the class of defect docs/00 calls IMMUTABLE. AlignScore-large satisfies every stated
constraint and has the best overall numbers, but ships without the fix the swap was originally proposed
to deliver, and adds real, measured latency (roughly +3s typical / +6s worst-bound per question) that
RoBERTa-Large does not.

Cost/benefit is a real, weighable trade — not a case where one option is strictly dominant — and Step
2d's own stop condition (*"If no candidate beats the incumbent under those constraints, STOP and report
— do not ship a sideways swap"*) is written for exactly this kind of ambiguity. Rather than pick a side
under a strict-vs-pragmatic reading of "beats the incumbent," this is being reported at the checkpoint
for Dave's call, with both readings' consequences stated:

- **Strict 2b reading → AlignScore-large wins.** Best overall accuracy, no regressions, but real latency
  cost and doesn't fix the motivating case.
- **Pragmatic reading (comms-3 fix matters enough to accept one shape's regression) → MiniCheck-RoBERTa-Large
  wins.** Fixes the seed case, near-zero latency cost, but ships a measured regression on the
  highest-severity reject shape — which would need its own mitigation (e.g. keeping `assertsAbsence`'s
  existing lexical cap as a backstop specifically for this shape, since that guard is untouched this
  phase and would still catch the WORDED-as-absence subset even if the underlying verifier itself
  loosened) before that risk is acceptable to ship.

## Artefact discipline (Amendment A)

Every candidate's licence-of-record: tag, pinned commit, verbatim frontmatter, already filed in
`eval/verifier-bakeoff/LICENSE-<name>.txt` from the pull phase (2026-09-03). No re-litigation needed —
Dave's amendment accepts the tag as sufficient for shipping when permissive (all four are MIT or
Apache-2.0 tagged; none ambiguous or absent, so none needs the "escalate before Step 3" branch).

## What's still not done

Step 3 (wiring a winner behind the AND-gate) has not started, per the checkpoint. Whichever candidate
Dave selects, Step 3's own before/after (FalseRefused/FalseAnswered per category against the measured
noise floor, McNemar on paired flips, named-case tracking for `comms-3`/cross-entity pair/`neg56`) is
unstarted work, not implied by anything in this report.
