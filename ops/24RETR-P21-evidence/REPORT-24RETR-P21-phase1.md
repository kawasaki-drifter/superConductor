# 24RETR-P21 Phase 1 — teacher validation — INTERIM REPORT (OFF-RAMP FIRED)

Builder, 2026-09-18. Evidence: `ops/24RETR-P20-evidence/judge-probe/` (baseline runs, both
addenda) + `ops/24RETR-P21-evidence/judge-probe*` scripts added this phase (same directory,
`judge-probe/` subpath kept for continuity with the P20 evidence the addenda already reference).

## 0. Provenance correction applied (REVIEWER ADDENDUM 2)

`REVIEWER-ADDENDUM-2-provenance.md` (mid-Phase-1) supersedes Addendum 1's framing: the project's
full-lineage model-provenance ruling excludes **qwen3:14b and qwen3.5:35b-a3b from every
teacher/voter/labelling role** — their probe results are diagnostic only (capability-existence
evidence that the cliff yields to LLM-class judgment), never selection-eligible. The compliant
roster for the fast liberal voter is `gpt-oss:20b` and `olmo3-instruct:7b`; the conservative voter
is `olmo3-think:32b` (already measured in Phase 1 baseline). This report evaluates that roster.
Everything under "qwen" below is carried for the diagnostic record only, per the addendum, and
played no role in the determination in §4.

## 1. Harness bug found and fixed: `olmo3-instruct:7b` needs `/api/chat`, not `/api/generate`

`judge_probe2.py` posts a raw completion prompt to `/api/generate`. Against `olmo3-instruct:7b`
this produced `eval_count=1`, empty `response`, `done_reason=stop` — the model emits EOS
immediately on the un-templated raw prompt on ~75% of the 472 tasks (355/472 UNPARSEABLE with
empty verdict strings, confirmed by direct `curl` reproduction). The identical prompt over
`/api/chat` (`messages: [{"role":"user",...}]`) returns a clean `"YES"`/`"NO"`. Re-ran the full
472-task probe through a chat-transport variant (`judge_probe2_chat.py`, prompt text byte-identical
to `judge_probe2.py`, only the endpoint differs) — `judge-results-olmo3-instruct-7b-chat.jsonl` is
the valid measurement; the original `judge-results-olmo3-instruct-7b.jsonl` (0 UNPARSEABLE-free
buckets) is void and superseded.

## 2. Comparison table — solo models, same 472 tasks, temperature=0, zero-shot

| model | role | cliff recovery (wall-non-entailment, n=192) | wrong-value false-accept (n=120 controls) |
|---|---|---|---|
| qwen3:14b | DIAGNOSTIC ONLY (excluded) | 70.8% | 20.0% |
| gpt-oss:20b | compliant candidate | 42.2% | 1.7% |
| olmo3-instruct:7b (chat, corrected) | compliant candidate | 49.5% | 20.8% |
| olmo3-think:32b | compliant, conservative voter | 37.5% | 0.8% |

## 3. Ensemble (AND-gate: accept only where both agree YES) and prompt-engineering attempts

| configuration | cliff recovery | wrong-value false-accept |
|---|---|---|
| gpt-oss:20b AND olmo3-think:32b | 33.3% (64/192) | 0.0% (0/120) |
| olmo3-instruct:7b AND olmo3-think:32b | 28.6% (55/192) | 0.0% (0/120) |
| qwen3:14b + synthetic fewshot + k=3 vote (DIAGNOSTIC) | 41.1% (from 70.8% baseline) | 0.0% (from 20.0%) |
| olmo3-instruct:7b + synthetic fewshot + k=3 vote (compliant) | 39.1% (from 49.5% baseline) | 2.5% (from 20.8%) |

The docket's Phase 1 step 2 ("improve the best sovereign candidate with prompt engineering only —
few-shot with wrong-value negatives, self-consistency k=3 voting — and re-measure") was run on
**two independent models** (qwen, diagnostic; olmo3-instruct:7b, compliant). Both show the same
shape: few-shot negatives + voting cuts false-accept sharply but **cuts cliff recovery further**,
not net-improves it. This is a real recall/safety trade-off along one frontier, not a free lunch —
prompting the model to be more careful about wrong values makes it more conservative about
everything, including genuine paraphrase entailment. AND-ensembling two zero-shot models shows the
identical shape at a different point on the same curve (0% false-accept, but recovery falls to
28–33%). No configuration tested — solo, ensembled, or prompt-hardened — approaches an
85%-recovery / 5%-false-accept corner; the frontier this roster sits on appears to top out near
40–50% recovery once false-accept is pushed toward single digits, and near 70% recovery only when
false-accept is left at ~20% (which is where the excluded qwen baseline sits).

## 4. Off-ramp determination

Two different Phase 1 off-ramp criteria are on record and they diverge in wording, though not in
outcome here — flagging this for reconciliation rather than picking one silently:

- **Kick-off docket (handed to this builder):** proceed only if a sovereign teacher reaches
  **≥85% cliff recovery AND ≤5% wrong-value false-accept** under voting.
- **`OPEN-FINDINGS.md` row 24RETR-P21 (the adjudicated text, 2026-09-18):** "off-ramp if **no
  material beat over the zero-shot 14B's 71%/20%**" — i.e. beat qwen's baseline on both axes at
  once, not hit an absolute 85/5 bar.

**Under either wording, the off-ramp fires. No compliant configuration measured — solo,
AND-ensembled, or prompt-hardened — beats the qwen reference on both axes simultaneously, and none
comes close to 85%/5%:** every configuration that improves false-accept past qwen's 20% does so by
giving up recovery well below qwen's 70.8% (best compliant recovery at low false-accept: 33.3% at
0%); the one compliant configuration with recovery closest to qwen's (olmo3-instruct:7b baseline,
49.5%) has false-accept *worse* than qwen's own excluded baseline (20.8% vs 20.0%).

**STOP per the docket's own instruction — this is a hard off-ramp, not a tuning point.**

## 5. Recommendation (operator decision required; not decided here)

Per the docket's own listed options:

1. **Stronger prompt regime** — already tried on two models (few-shot negatives + k=3
   self-consistency voting); it moves the operating point along the recall/safety trade-off, not
   past it. This specific lever looks spent. A fundamentally different prompting strategy (e.g.
   structured per-field verification — separately check each number/date/section reference rather
   than a single holistic YES/NO) is untried and could behave differently, but is a new
   experiment, not a variant of what's been run.
2. **External teacher with operator sign-off on data egress** — would need (a) explicit sign-off
   on sending corpus premises to a non-resident model, and (b) provenance vetting against the same
   full-lineage ruling that excluded qwen (many strong external teachers are Chinese-lineage or
   have undisclosed lineage).
3. **Abandon distillation** — fall back to `numericGuard` narrowing alone (P20's Phase 5, run
   independent of a new verifier), accepting the ~9-pair yield ceiling P20 already measured for
   that path standalone (REPORT-24RETR-P20-builder.md's serial-mechanism finding).
4. **Live alternative, requires operator ratification (not adopted here):**
   `REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2 proposes reframing the Phase 1/2 criterion
   away from zero-shot recall on the 345-pair wall (evaluated as a serving-time judge) toward
   *labelling* precision (≤2% false-accept on constructed negatives, ≥95% accuracy on a
   human-spot-checked 100-pair sample, throughput inside a week) — explicitly flagged in that
   addendum as requiring "operator's word" because it amends the adjudicated criteria. If ratified,
   the `gpt-oss:20b AND olmo3-think:32b` ensemble (0% false-accept on the 120 controls, §3) becomes
   a live labeller candidate for Phase 2 pending the not-yet-run 100-pair human spot check and a
   throughput measurement — neither has been measured; this is a path forward to evaluate, not a
   result to act on yet.

No Phase 2 work has started. No git commit has been made — this report and the new probe
scripts/results sit in the working tree pending operator word, consistent with "STOP and hand
back, do not tune past it."
