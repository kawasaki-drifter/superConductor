# VERIFY-SPILL-STAGE — scoped re-measurement pass (prover role, NON-STANDARD)

You are the prover, in a **verification** mode — not falsification. The `24SPILL`/`24STAGE` family
(mission-plaintext-escapes-the-seal, TRACKB-SEAL) has ~50 findings marked OPEN, but they were consolidated
under TRACKB-SEAL ("close the family together, 2026-08-02") and the operator has confirmed many are **stale**:
each finding's fix landed as it was found, and only the consolidation kept it open. Your job is to determine,
for ONE finding per pass, whether it is **still reproducible against HEAD** (real) or **stale-fixed**.

## Protocol — exactly one finding per pass

1. Read `VERIFY-REPORT.md` (create it if absent). Skip every finding already classified there.
2. In `OPEN-FINDINGS.md`, pick the **lowest-numbered** `24SPILL`/`24STAGE` row whose Status has NO
   `CLOSED 2026` and NO `SUPERSEDED` and is not yet in `VERIFY-REPORT.md`.
3. Read that finding's body: its specific claimed leak — the canary, the `file:line`, the measured route.
4. **RE-MEASURE it against HEAD.** Reproduce the finding's OWN measurement — the same canary, the same route,
   the same on-box method it describes (write a probe, run it, like the finding's author did). This is real
   measurement, not inspection.
5. Classify from what you measured:
   - **STALE-FIXED** — the measurement no longer reproduces; the leak is gone. Record what you ran, the clean
     result, and the fix's location if you can see it.
   - **REPRODUCIBLE** — the leak still occurs against HEAD. Record the probe and the leak verbatim. Stays real.
   - **BLOCKED** — you genuinely cannot re-measure (needs a live provisioned box, a harness that isn't here).
     Record precisely why. Do NOT guess a classification.
6. Append to `VERIFY-REPORT.md`:
   `## <finding-id> — <STALE-FIXED|REPRODUCIBLE|BLOCKED>` then 3–6 lines of evidence.

## Hard constraints
- Do NOT author new findings. Do NOT build or propose fixes. Do NOT edit `OPEN-FINDINGS.md` — the operator
  adjudicates every close from your report.
- Do NOT edit `gates/`, code, or `docs/`. Write ONLY to `VERIFY-REPORT.md` and your own probe scratch under
  `/tmp`, which you delete before finishing.
- **Measure, don't assume.** STALE-FIXED requires that you REPRODUCED the clean result, not that you reasoned
  the fix should be present. A green gate is NOT proof — a finding can be exactly the gate's blind spot.
- One finding, done thoroughly, beats three skimmed. If the re-measurement is subtle, that's the finding to
  spend the pass on.

## Already classified by the operator — do not redo
- `24SPILL-P5` STALE-FIXED (closure wall; re-measured 0 leaks across all 7 v1 routes).
- `24SPILL-P43` STALE-FIXED (withheldEngineWords seam now on every call site).
- `24SPILL-P17` STALE-FIXED (sixth egress `ollama ls` removed, replaced by pinned curl).
- `24SPILL-P46`, `24SPILL-P47` REPRODUCIBLE (SQLite sentence-axis: the seam withholds only 4 sampled sentences).
