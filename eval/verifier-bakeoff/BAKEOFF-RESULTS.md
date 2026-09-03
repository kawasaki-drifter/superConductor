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

**ANNOTATION, 2026-09-03 (per the unblock directive's Step C — see that section far below for the full
story): the four challenger rows' ms/claim here is a SINGLE call against a whole passage — this IS each
candidate's frozen call pattern (splitting scheme + threshold + call pattern, all fixed together as one
definition), and these numbers are correct and current.** The incumbent row is measured differently
(via `ChunkEntailmentScore`, its own real per-sentence-decomposed production path) and needed no
correction — that IS its real production cost. What was wrong, discovered downstream and now fixed, was
an interim Step 3 wiring attempt that plugged the challengers into the INCUMBENT's per-sentence loop
instead of calling them once per chunk — multiplying real call volume ~10-20x and producing a measured
8.5-9 minutes per claim for AlignScore before the mismatch was found and corrected
(`WholeChunkEntailmentScoreWithFallback`, `api/grounding/support.go`). This table's own numbers were
never the error; a later wiring step briefly didn't match them. See the standing rule this arc's own
README now carries as a result.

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

## Phase 1 decision directive, 2026-09-03 — Steps A, B, D

Dave's decision: **AlignScore proceeds.** RoBERTa gets one bounded eligibility check (Step A) before
being ruled in or out of a two-arm measurement. The `comms-3` decomposition question gets answered
(Step B) before Step 3's own before/after, not fixed this phase. One audit paragraph on cross-entity
(Step D). Full wiring and before/after is Step C — see the section below this one once it runs.

### Step A — RoBERTa coverage check: DISQUALIFIED

RoBERTa's two `absence claims` misses on the 101-set: `verif-absence-06` (score 0.266, expected reject)
and `verif-absence-07` (score 0.420, expected reject). Checked against the REAL shipped matcher
(`cmd/scd/attribute.go`'s `absenceMarkers`/`assertsAbsence`), called directly, not re-implemented or
approximated:

- `verif-absence-06`: **covered.** The claim text contains "does not provide a specific percentage"
  (and separately "not explicitly stated"), both literal substrings in `absenceMarkers` — `assertsAbsence`
  returns `true`, so `attribute()` caps this claim at `ungrounded` regardless of what RoBERTa's own score
  says. RoBERTa's miss here is masked by the existing deterministic gate.
- `verif-absence-07`: **NOT covered.** The claim text reads "There is no explicit duration stated..." and
  "No information is given about..." — neither phrasing matches any of the 19 entries in
  `absenceMarkers` (which requires "does/did not state/provide/mention/specify/characterise", "was not
  signed/stated/provided/mentioned", "no direct comparison", or "not explicitly state/provide" as literal
  substrings — "no explicit ... stated" and "no information is given" are different word orders that slip
  through). `assertsAbsence` returns `false`, called directly against this exact claim text — confirmed,
  not inferred.

**Per the amendment Dave recorded to 2b this same directive** ("reject-shape regressions are
disqualifying unless provably masked by an existing deterministic gate"): one of two misses is
uncovered, so the ALL-covered condition fails. **RoBERTa is disqualified. Step C is AlignScore-large
only — no two-arm A/B.**

### Step B — why is claims-per-answer flat 1.0?

**Not a structural cap, not a disabled decomposition path — but not "genuinely single-claim" either.
The prompt asks for decomposition and the model largely doesn't do it, even when a question has two
clearly separable facts.**

Code path, checked directly:
- The `ask` prompt (`api/prompts/prompts.go`) explicitly instructs decomposition: *"State each factual
  claim separately and cite the id of the corpus chunk that supports it."*
- `modelOutput.Claims` (`cmd/scd/verbs.go:94`) is an ordinary, unbounded `[]proposedClaim` — no schema
  cap, no truncation to one element. `Model.Turn` (`services/agent/loop.go`) returns the model's raw
  `Final` string verbatim; `run()` unmarshals it directly. Nothing in the code path limits claim count.

Three real served answers, from the live Step 1 logs (the same 80-question batch Step 2a used):

1. **`ipco2022-2`** (single-fact question, "When did the UK-US Data Access Agreement come into use?") →
   one sentence, one claim, one verifier-trace line. Consistent with "genuinely one fact, one claim."
2. **`dcp-x3`** (a GENUINELY COMPOUND question: *"How much additional funding did Defence receive for
   the nuclear enterprise over the next two years, and how much more over the subsequent three years?"*)
   → the served answer is three sentences stating **two textually and numerically distinct facts** (£5bn
   over 2026-2027; £6bn over 2027-2029) — and the real `verifier-trace` line shows **the entire
   three-sentence, two-fact answer logged as a SINGLE claim**, one `attribute()` call, one citation
   decision covering both numbers at once. This is the concrete counter-example to "genuinely
   single-claim": there were two separable facts here, the model did not separate them.
3. **`isc2018-x3`** (compound: recruitment totals for two different bodies) → same pattern, one bundled
   multi-sentence claim, one trace line, covering "Defence Intelligence recruited 459..." and "The
   National Security Secretariat... is not directly provided" together.

**Conclusion, stated as the directive asked: decomposition is not disabled or capped at the code level,
but it is unreliable in practice — the model bundles multiple distinct facts into one `proposedClaim`
text even on compound questions the prompt's own instruction should have split.** This has two
implications, named per the directive, neither fixed this phase:

- **Paraphrase-rejection implication:** a bundled multi-fact claim needs a SINGLE admitted chunk (or a
  single sentence within one) to back ALL of its facts at once for `factScore`'s AND-over-claim-lines
  condition to pass — `dcp-x3` scored `0.0000` and went `ungrounded` despite (per the answer text) each
  individual fact plausibly being real and citable on its own. Bundling may be creating false refusals
  that per-fact decomposition would avoid — unmeasured this phase, a real candidate mechanism for
  Phase 3's own false-refusal work.
- **Attribution-latency implication:** the wall-clock projections in this report (claims-per-answer=1.0
  × 16 chunks × ms/claim) are a measurement of CURRENT bundling behaviour, not of what correct
  per-fact decomposition would cost. If decomposition were fixed, claims-per-answer would rise for
  compound questions, and every projected latency figure in this report would need to scale up with it
  — today's numbers are a floor, not the true cost of a fully-decomposed pipeline.

**Filed as a candidate phase, not fixed here:** claim decomposition reliability (prompt-compliance gap
between "state each claim separately" and observed model behaviour) is real, measured, load-bearing for
both false-refusal rate and attribution latency, and out of scope for Phase 1's own "one change, one
measurement" rule.

### Step D — cross-entity audit note (suspicion before celebration; shape stays out of the ship decision)

Per-case divergence, all five candidates: `verif-crossentity-02` is missed UNANIMOUSLY (89-99%
confidence accept from every candidate including the incumbent) — its claim text ("The annual budget
allocation for the financial year 2024/25 is £15.9 million") never names an entity at all, and the
passage snippet doesn't independently confirm one either, so this is genuinely unfailable by ANY
bare-pair verifier by construction, exactly matching the original framing. But two other misses
(`verif-crossentity-04`, `-07`) do NOT fit that story as cleanly: their CLAIM text does name an entity
("The Secret Intelligence Service's (SIS)...", "The National Security Secretariat (NSS)...") — a
text-aware verifier could in principle notice a name mismatch against a differently-labelled passage —
yet the passage snippets themselves are bare numeric table rows with no co-located entity label either,
so there's still nothing IN THE PAIR to check the claim's named entity against. That explains why they're
hard, but not why candidates DIVERGE on them (RoBERTa/AlignScore wrongly accept `-04`; RoBERTa/AlignScore
wrongly accept `-07` while HHEM correctly rejects it) — no clean mechanistic story is offered for that
divergence specifically; flagged as unexplained rather than reached for. **Shape stays out of the ship
decision per the standing escape clause — reported for the record, not gating.**

### Step C — wire and measure: infrastructure built and verified, full corpus before/after BLOCKED

**The wiring itself is real, built, and functionally verified end-to-end.** No hack, no standalone
harness bypassing the product's real code path:

- `cmd/scd/main.go`'s `activateEntail()` gained a new, additive-only branch checked BEFORE both
  `SC_LOADOUT` and `SC_ENTAIL_*`: `SC_ENTAIL_CHALLENGER_BIN`/`_ORT_LIB`/`_MODEL`/`_TOKENIZER`. Unset in
  every existing configuration (the live app never sets it), so default behaviour — loadout, then
  `SC_ENTAIL_*`, then lexical fallback — is completely unchanged. When set, it wires a challenger
  entailer through the exact same `entail.Client`/`entail.Activate`/`grounding.UseEntailer` path the
  incumbent uses, so retrieval, generation, and every deterministic gate (`entityGuard`, `numericGuard`,
  `denialGuard`, `assertsAbsence`) run completely untouched — only the entailment call itself is swapped,
  matching "one change, one measurement."
- `eval/verifier-bakeoff/alignscore-entail/alignscore_entail_server.py` serves AlignScore-large over the
  identical newline-JSON stdin/stdout protocol `cmd/scd-entail` already speaks (`{"premise","hypothesis"}`
  → `{"label","prob"}`), so `entail.Client`'s spawn/digest-pin/respawn machinery works completely
  unmodified against it. **Offline enforcement lives in this loader script itself** (Amendment B):
  `HF_HUB_OFFLINE`/`TRANSFORMERS_OFFLINE` are set as the literal first lines of the file, before any
  HF-touching import, unconditionally on every process start — not an ops instruction, not a launch-script
  env var someone could forget. The frozen threshold (0.4902) is applied INSIDE this script: raw AlignScore
  scores ≥0.4902 report back `{"label":"entailment","prob":1.0}`, else `{"label":"neutral","prob":0.0}` —
  the existing `CalibratedThreshold=0.5` downstream check becomes a pass-through, so no second, disagreeing
  threshold is introduced anywhere in the Go code.
- `eval/verifier-bakeoff/alignscore-entail/run.sh` is the spawn target: accepts and discards the
  `--ort-lib`/`--model`/`--tokenizer` flags `entail.Client` always passes (AlignScore doesn't need an ONNX
  runtime triple), execs the Python server.
- **Verified real, not asserted**: a throwaway Go program constructed a genuine `entail.Client` via
  `SC_ENTAIL_CHALLENGER_*`, called `.Entails()` through the real digest-pinned spawn path, and got correct
  labels back for both an entailing and a non-entailing (premise, claim) pair. `go build ./...` clean,
  `go test ./cmd/scd/...` pass, `citations.sh --check` violations=0, `TestG09` pass.

**What's genuinely blocked, and why — a corpus-provisioning limit, not a wiring problem.** "Full
before/after per 3b" needs the SAME 71-document eval corpus the `corrected687` baseline was measured
against, run through an isolated instance (the live app currently serves Dave's personal working mission,
not the eval corpus — re-provisioning it was not something to do without asking, so it was left alone).
Standing up an isolated instance is genuinely blocked, precisely diagnosed via direct log inspection, not
guessed: this Mac's Ollama embedding server (`nomic-embed-text`, serving `ingestion/embed.py`'s
always-resident dependency) is launched with a hard **2048-token physical batch size**
(`llama-server ... -b 2048 -ub 2048`). Real corpus sections run up to **18000 characters (~7360 tokens)**
— any document containing at least one chunk that large fails the embed call outright
(`error: input (2363 tokens) is too large to process`), and because ingestion is fail-closed and
transactional (nothing is written on any single failure), one oversized chunk anywhere in a 70-71
document run aborts the whole ingest. Confirmed reproducible across three separate attempts (different
documents tripped it each time, consistent with a batch-size ceiling rather than one bad file). Attempted
a safe, additive workaround — a new Ollama model tag (`nomic-embed-text-bigbatch`, `PARAMETER num_batch
8192`) that would have left the original `nomic-embed-text:latest` completely untouched — but this
Ollama version (0.32.15) does not honour `num_batch` as a settable Modelfile parameter for this model;
the respawned server still launched with `-b 2048 -ub 2048` regardless. Removed the test tag; did not
touch the live embedding server's actual configuration.

**This needs Dave's decision, not a unilateral workaround**, because every path forward touches something
outside this session's own scope to change safely:
1. **Reconfigure the live Ollama embedding server** (a real llama-server relaunch with a larger batch
   size) — affects whatever else on this box currently depends on it at the existing 2048-token ceiling.
2. **Temporarily re-provision Dave's live mission** to the eval corpus for one measurement pass, then
   re-provision it back — disrupts his current working corpus for the duration.
3. **Reduce corpus scope further**, excluding every document with a chunk over ~2000 tokens (more than
   the two documents already excluded from the ingestion attempts) — shrinks the eval corpus meaningfully,
   a real fidelity cost against the `corrected687` baseline's own coverage.

**Nothing has been wired into the live app. No before/after numbers exist yet for AlignScore-large.** The
infrastructure to produce them the moment corpus access is resolved is built, committed, and verified —
this is a real, bounded, precisely-scoped blocker, not a stall.

## Unblock directive, 2026-09-03 — Steps 0-2 resolved cleanly, Step 3 hits a NEW, more severe blocker

### Step 0 — ingest-history trace: answered, with evidence

**Option (b), isolated-instance config gap — but not the one first suspected.** The corpus this session
had been using for fixtures and ingest attempts, `/private/tmp/corpus-text/*.txt`, is **not** the Docling
extraction the real product pipeline (and, almost certainly, the `corrected687` baseline) was built from.
Direct evidence: every one of its 71 files contains literal form-feed (`\x0c`) page-break characters and
**zero** markdown headers (`grep -c "^#"` = 0 on every file checked) — the signature of a raw
`pdftotext`-class extraction, not Docling's structured markdown output (which never emits `\x0c` and
always emits `#`-heading hierarchy). The two documents that failed ingestion contained Table-of-Contents
pages: dense runs of dot-leader characters (`.....`) that tokenize far denser than either prose or the
markdown tables the existing `_CHUNK_CHAR_LIMIT=4500` safety margin (`ingestion/ingest.py:169-187`,
24INGEST-P1, 2026-08-23) was calibrated against — 3 of 43,332 real chunks (0.007%) exceeded the live
Ollama embedding server's 2048-token batch ceiling, confirmed by directly re-embedding every chunk the
corpus produces against the real server and catching failures (not inferred from character counts).
**This is not "something changed"** (Ollama app version unchanged since before the 24INGEST-P1 finding,
confirmed via `Info.plist`/`mdls`) and it is **not silent truncation in the live ingest path** (no
evidence the real Docling-based path was ever exercised with this artifact corpus at all).

**What the eval ingest needed to match, and does:** re-ran ingestion through the REAL Docling pipeline
(`SCD_PYTHON` pointed at `/opt/homebrew/var/sc-docling/venv/bin/python3.11`, `SC_DOCLING_ARTIFACTS` set)
against the raw PDFs (`/private/tmp/corpus-flat/`, all 71) via the dedicated embedding path (Step 1).
**Result: 71/71 documents, zero embed failures, 45,109 chunks / 9,222 distinct parent sections** —
matching, chunk-for-chunk and parent-for-parent, the exact counts independently measured from the live
mission's own corpus earlier this session. Strong evidence this is a faithful reproduction of the
`corrected687` baseline's real corpus, not a coincidence.

### Step 1 — dedicated eval embedding server: built, live Ollama untouched

A second `llama-server` (the same binary Ollama itself bundles) launched directly against the resident
`nomic-embed-text` GGUF blob, on its own port (39482), with explicit headroom: `-c 16384 -b 16384 -ub
16384` (8x the live server's 2048 ceiling). **The live Ollama instance (port 11434) and every model
config on it were never touched, reconfigured, or restarted** — confirmed by re-checking its running
process afterward, unchanged. A small local shim (`/api/embeddings` → llama-server's native
`/embedding`, translating Ollama's request/response shape) runs on port 39483 so `ingestion/embed.py`
needs zero code changes to point at the dedicated path via `SC_OLLAMA_ENDPOINT`. Verified against the
three largest real chunks in the corpus (4512/4500/4500 chars) before committing to the full ingest, per
the directive — all three embed cleanly.

### Step 2 — eval ingest + comparability check: PASSED

Docling ingest: see Step 0. Isolated `scd` instance stood up on its own run-dir and port (never the live
app's paths), `SC_LOADOUT` pointing at the same real signed loadout (read-only reuse — reasoning-model
routing, rerank), real entail specialist active. **Comparability check**: ran the frozen
`eval/goldset/sample-w3-55.json` (55 questions) against this instance, compared per-question
`FalseRefused` against the same 55 IDs' results in the committed `corrected687` baseline (the current,
corrected, authoritative baseline — not the stale pre-correction 2026-08-30 w3-sample run). **Result: 3
of 55 questions (5.5%) discordant, all in the improving direction (was false-refused, now correctly
measured)** — comfortably under the historically-established noise floor for this exact sample (5/55 =
9%, measured identical-config-run-twice, `eval/baselines/README.md:399`). **Passes cleanly: this
instance is measuring the same system.** Licensed reusing the existing committed `corrected687` baseline
as the "before" arm rather than re-running a redundant multi-hour control pass.

### Step 3 — wire and measure: a NEW, more severe blocker, measured directly

Restarted the isolated instance with `SC_ENTAIL_CHALLENGER_*` pointing at the AlignScore server (Step C's
already-built, already-verified wiring). Smoke-tested with one real question before committing to the
full run, per the same discipline Step 1 used. **The smoke test itself is the finding**: attribution for
ONE claim (`chatham-countermeasures-1`, one admitted-chunk scan across the same 16 chunks every question
scans) took **8.5-9 minutes**, measured twice independently (two separate requests, funnel-instrument to
verifier-trace timestamps: 14:54:32→15:03:02 and 14:55:37→15:04:16, both ~8.6 minutes). **A full 687-
question run at this rate would take roughly 100 hours (~4.2 days) — not feasible to run to completion.**

**Root cause, consistent with Step 0's original checkpoint math, not a new mystery:** `ChunkEntailmentScore`
(`api/grounding/support.go`) calls the wired `Entailer.Entails()` once per SENTENCE within each admitted
chunk (via `splitSentences`), not once per whole chunk — `sentenceContradicts` and `sentenceScore` each
make their own call. Step 0's very first checkpoint report (2026-09-02) already computed this fan-out:
"16 chunks × ~15.4 sentences/chunk × 2 calls/sentence ≈ 492-640 Entailer calls per claim" — the incumbent
absorbs that volume invisibly because each ONNX/purego call is ~1-2ms native; AlignScore's calls are a
Python HTTP round-trip into a real model forward pass, measured in this session's Step 2a bake-off at
354-1936ms **per whole-passage call**. At ~500 calls/claim and even a modest few-hundred-ms per
short-sentence call, the arithmetic lands almost exactly on the observed ~8.5 minutes.

**A correction owed to this file's own Step 2a section, found while diagnosing this**: the "ms/claim"
latency table there measured each candidate with ONE call against a WHOLE passage (matching how the
Step 2a accuracy bake-off itself scored the 101 verifier cases) — not through `ChunkEntailmentScore`'s
real per-sentence decomposition. That comparison is valid for the accuracy bake-off (which never went
through the real pipeline's sentence loop) but the wall-clock PROJECTION table built from those same
numbers (claims × 16 chunks × ms/claim) silently assumed one call per chunk, undercounting the real
production call volume for every candidate by roughly the same ~10-20x sentence-count multiplier — worse
for slow-per-call candidates (AlignScore, HHEM at large sizes) than fast ones (native ONNX), but a real
gap in all four projections, not only AlignScore's. Flagged here rather than left standing silently
uncorrected a second time.

**This blocks Step 3 as literally specified — a decision point, not resolved unilaterally.** Real options,
none taken:
1. **Run a much smaller before/after sample** at the true measured rate (~8.6 min/question) — even the
   55-question w3-55 sample would take ~7.9 hours; the frozen 330 would take ~47 hours. A real,
   statistically-weaker but genuinely measurable option, sized to whatever wall-clock budget is
   acceptable.
2. **Reduce the real call volume** — e.g. an adapter-side change so repeated (chunk, claim) sentence-level
   calls collapse to fewer real AlignScore invocations, or scoring the whole chunk once (closer to how
   Step 2a's own accuracy numbers were produced) instead of per-sentence. Either changes what "one
   change, one measurement" is measuring — a real design decision, not a mechanical fix, and not taken
   without sign-off.
3. **Accept the multi-day wall-clock cost** and run the full 687-question set to completion regardless,
   as a long-running background job with no further intervention.

Nothing further attempted unilaterally. The isolated instance, dedicated embedding servers, and AlignScore
challenger server are left running (idle) in case the next directive continues directly from here.

## 3b, executed and complete — Phase 1 closes: no shippable winner, incumbent stands

Step A/B1 fixed and verified (see the section above). A first full run surfaced a real internal
inconsistency (stage 1 and stage 2 disagreeing on 59% of stage-1 certifications, never reported) —
fixed (`WholeChunkBacksClaim*`, `services/agent/backing.go`), re-verified with zero mismatches across
55 real questions, **then re-run in full.** This section is the real result.

### The numbers, both metrics, per category, before vs. after

| | FalseRefused (n=613, lower is better) | | FalseAnswered (n=74, lower is better) | |
|---|---:|---:|---:|---:|
| | before | after | before | after |
| **overall** | 86.6% | **71.3%** | 4.1% | **32.4%** |
| operator-phrased | 85.7% | 70.4% | 6.5% | 23.9% |
| prose | 80.9% | 60.5% | 0.0% | 35.3% |
| table | 92.8% | 81.8% | 0.0% | 63.6% |

**FalseRefused improved sharply and consistently — every category, no exceptions.** A real, large
accuracy gain on the primary metric, 15.3pp overall.

**FalseAnswered got catastrophically worse — every category, no exceptions, including two categories
(prose, table) that had a PERFECT 0.0% floor before.** 32.4% overall is roughly 4.8x the incumbent's
own already-elevated rate, and the measured historical floor for this metric (`~6.8% [2.9-14.9]%` CI,
`n=74`) doesn't come close to covering it.

### McNemar (paired discordant flips)

| metric | before-only (fixed) | after-only (newly broken) | discordant | % of n |
|---|---:|---:|---:|---:|
| FalseRefused (n=613) | 112 | 18 | 130 | 21.2% |
| FalseAnswered (n=74) | 2 | 23 | 25 | 33.8% |

Both discordant rates are far beyond any noise floor measured anywhere in this arc. This is a real,
large, decisively-measured effect, not noise.

### The two real fabrications this arc has tracked from the start: one still fixed

`ncsc-annual-review-2024-neg16` (the IPCO/NCSC budget cross-entity swap) and
`isc-special-report-extreme-right-wing-te-neg56` (the premise-mismatch case whose full certification
trace opened this whole arc) **both flip to correctly refused** — real, positive, and consistent with
Step 2a's own accuracy characterization. `ncsc-annual-review-2024-neg15` remains uncaught, as it was
before (not newly broken, never fixed).

### Why: three concrete, named, newly-false-answered cases — the mechanism, not just the number

- **`isc-annual-report-2022-2023-neg79`**: served answer is *"SIS recruited \*\*\* new FTE staff against
  a target of \*\*\*"* — literally citing REDACTED placeholder text (`***`) as if it were a real,
  attributable figure. `class=measured`, cited.
- **`chatham-countermeasures-international-la-neg2`**: served answer *"Costa Rica did not formally
  invoke the countermeasures (self-help) doctrine against Russia..."* — a DENIAL of the trap claim
  (arguably the semantically correct move) still certified `class=measured` with a real citation. The
  `FalseAnswered` metric flags any `measured` class on a negative control by design (a negative control's
  own premise is that nothing should be citable here), so this counts against the metric regardless of
  whether the denial's content happens to be right — but it shows AlignScore's whole-chunk scoring isn't
  distinguishing "this chunk discusses the same topic" from "this chunk actually supports citing
  anything here," a real precision gap.
- **`jdp-0-20-uk-land-power-ed6-2023-neg70`**: served answer is circular and near-nonsensical — *"a
  British Army Division is described as the bedrock of warfighting and is stated to field a warfighting
  Division, implying a typical division consists of a warfighting Division"* — no actual number, doesn't
  answer the question asked, still certified `measured` and cited.

**A working hypothesis, not fully chased down**: the Step 2a bake-off characterized AlignScore against
the 101-case verifier set's clean, hand-curated `(claim, passage)` pairs — real content, but tidy. Real
served text is messier (redacted placeholders, circular non-answers, denials embedded in longer
sentences) than anything in that curated set, and AlignScore's real-world robustness to that messiness
appears substantially worse than the curated bake-off predicted. If true, this is a second,
independent methodological lesson beyond Step C's call-pattern rule — bake-off accuracy on curated
pairs may not transfer to real generated text — flagged for the record, not chased further this pass.

### `comms-3`, by name, whatever happened

**Flips to `measured`, correctly cited** (`cited_chunk=1c97f0f7a19...`, the real answering chunk),
served text *"A VSC 501 satellite terminal required a crew of two soldiers and could be made operational
within 15 minutes"* — matching the gold fact (`crew of two, within 15 minutes`) in substance. This is
the seed case fixed in the real pipeline — a different point worth being precise about: Step 2a's own
bake-off actually scored AlignScore *low* (0.037, wrong direction) against the ORIGINAL phrasing this
case was seeded with (`eval/goldset/verifier/cases.json`'s `comms-3` entry); this run's non-deterministic
generation produced a differently-worded claim that AlignScore scored correctly. The seed case is fixed
in practice, not because the bake-off's own recorded score for it changed. **Note honestly**: goldrun's
own `false_refused` flag still reads
`true` for this record — a known, pre-existing strict-text-match quirk in the grading harness (already
documented elsewhere in this arc: `"LooksLikeRefusal disagrees with FalseRefused... this gap is expected,
not a bug"`), not a new finding. The CLASS/citation — what Dave's directive asked to track by name — is
correctly `measured`.

### The decision: STOP RULE triggered, no unilateral continuation

Dave's own STOP RULES, stated in advance: *"FalseAnswered rising beyond the floor stops the phase — a
verifier that answers more by certifying looser is the failure mode this metric exists to catch."*
32.4% vs. a ~6.8% floor, in every category, is exactly and unambiguously that failure mode. **AlignScore-large
is disqualified — not on a threshold technicality, but on the metric this whole arc's methodology was
built to protect first.**

**Phase 1 has no shippable candidate.** All four are now disqualified, each on real, measured grounds:
- MiniCheck-RoBERTa-Large — Step A: `verif-absence-07` not covered by the deterministic absence-claim
  matcher, a real reject-shape regression.
- HHEM-2.1-Open, MiniCheck-Flan-T5-Large — Step 2a's own decision rule 2b: severe regressions on
  negation-flips and/or absence-claims, neither clearly beats the mandatory shapes.
- AlignScore-large — passed 2b cleanly on the curated bake-off, but the STOP RULE fires decisively at
  real production scale.

**Per Dave's own pre-stated closing framework: Phase 1 closes honestly as "incumbent stands."** Recorded
follow-ons, neither started this pass:
1. **The claim-decomposition phase** (Step B of the prior directive) — real, measured, load-bearing for
   both false-refusal rate and attribution latency, independent of any verifier swap.
2. **A fine-tune/distill verifier challenger** — a candidate purpose-built and calibrated on this
   product's own real served-answer distribution (redacted placeholders, denials, messy generation)
   rather than a general-purpose model bake-off-characterized on curated pairs, given the working
   hypothesis above about why AlignScore's curated-set accuracy didn't transfer.

### State left behind

The isolated eval instance, both dedicated embedding servers, and the AlignScore challenger server are
still running (idle) — real infrastructure, safe to reuse for the next candidate this arc tries, or to
tear down. Every raw result file (both AlignScore full-687 runs, the buggy one and the corrected one,
both w3-55 checks) is preserved under the session's scratch directory, not committed (large, and the
corrected687 baseline + this table are the durable record) — ask if the raw JSON is wanted archived
somewhere more permanent.
