# REPORT — 2026-09-24, builder lane, round 15: HOLE-1 run finished; results read, NOT adjudicated

*Builder lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed. Measurement only — the
Phase-1 leg (a) accept/reject call belongs to the reviewer lane, per the pin's own "Next, per the pin"
instruction (`REVIEW-r230`) and the general rule that acceptance is a reviewer act.*

## Starting state

HEAD `570a04e25` (`REVIEWER r230`: re-confirmed the round-14 run still mid-unit, PID `38869`/`38866`
live, gemma4:26b at 60/472). Picked up per `TODO-24RETR-P21-builder.md` round 14's own "Next round:
check for `END:`" instruction.

## What I did

Re-checked `ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` for an `END:` line. Not
present on first check (gemma4:26b at 300/472); confirmed the process still live
(`pgrep -fl wrongvalue_control_p21` → PID `38869`/`38866`, matching round 14's record). Waited 20s and
re-checked — `END: 2026-09-24T08:52:25Z`, `EXIT: 0`. Total wall-clock `08:04:10Z`→`08:52:25Z` = 48m15s
(2895s) for 944 live ollama calls (472 tasks × 2 models), run sequentially per model as the script
designs it.

## The measured numbers

```
--- per-model ---
  gpt-oss:20b: wall-recovery 93/345 (27.0%)  sanity-positive 5/7 (71.4%)  control false-accept 3/120 (2.5%)
    unparseable/error verdicts: 6
  gemma4:26b: wall-recovery 103/345 (29.9%)  sanity-positive 5/7 (71.4%)  control false-accept 0/120 (0.0%)

--- AND-ensemble ---
  true-claim recall (wall-recovery + sanity-positive): 85/352 (24.1%)  dropped 37/352
  control false-accept: 0/120 (0.00%)  dropped 4/120
  control false-accept by class:
    entity-swap: 0/49 (0.00%)
    numeric-decrease: 0/34 (0.00%)
    numeric-increase: 0/37 (0.00%)
```

## Comparison against criteria — two different criteria are in play, and they disagree

**Against the figure `TODO-24RETR-P21-builder.md` round 14 literally named ("D-4's criteria (≥85%
recall / ≤5% false-accept)"):** AND-ensemble recall 24.1% **FAILS** the 85% bar by a wide margin;
false-accept 0.00% clears the 5% bar. Taken at face value this reads as a clear miss.

**But that ≥85%/≤5% figure is the ORIGINAL wall-recovery off-ramp criterion — the one `D-4`'s own
resolution records as already known to fail** ("the wall off-ramp stands... 33.3% recovery / 0% FA,
against ≥85%/≤5%") and which the labelling-precision reframe exists specifically to replace, because
(`REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2, quoted verbatim) "the wall cohort is the EVAL,
not the training supply" for Phase 2 — recall on previously-zero-scored claims was never going to clear
85% and was never what the reframe binds on. `D-4`'s resolution note in `AWAITING-OPERATOR.md` says the
reframe was RATIFIED 2026-09-22. The reframe's actual three-part criterion (same Finding 2): **≤2%
false-accept on constructed negatives, ≥95% accuracy on a human-spot-checked 100-pair sample, and
labelling throughput inside a week.**

**Against the RATIFIED reframe criterion, this run's own numbers plus the already-on-record spot-check
result:**
- False-accept on constructed negatives (this run, AND-ensemble, all three widened classes): **0.00%
  overall, 0.00% in every class** — clears ≤2%.
- Human-spot-check accuracy (already measured, not re-run this round — `TODO-24RETR-P21-builder.md`
  item 1/3, `REPORT-24RETR-P21-phase1-cleanpair-builder.md`): 97.0% raw / 100.0% precision-where-labeled
  on the 100-pair sample — clears ≥95%.
- Throughput, re-derived from this run's own real timing (472 tasks per model, not the smaller
  spot-check sample): gpt-oss:20b ≈ 2400s/472 ≈ 5.08s/call; gemma4:26b ≈ 495s/472 ≈ 1.05s/call (fast
  member, as round-14's report anticipated but did not quantify). Combined sequential cost per pair
  ≈ 6.13s. At that rate: 30,000 pairs ≈ 183,900s ≈ **2.1 days**; 80,000 pairs ≈ 490,400s ≈ **5.7 days**.
  Both clear "inside a week" (80k leaves roughly 1.3 days of margin, not generous but a genuine clear).

**Under the criterion the operator actually ratified, all three legs clear.** Under the stale
off-ramp figure the TODO's own prose carried forward from round 14, the recall leg fails — but that
figure was superseded by the same `D-4` ruling that authorized this instrument's own reframe, and
applying it here would be re-litigating a question the operator already answered on 2026-09-22.

**I am not ruling which criterion governs acceptance — that reconciliation (and the formal "Phase-1 leg
(a) clears" call) is a reviewer act, not a builder one.** Flagging the discrepancy precisely, with both
numbers on the record, is the honest thing to hand off; picking one silently would be the same shape of
error `D-4`'s own history warns about (a criterion getting quietly reinterpreted under schedule
pressure). The round-14 report's "Next round" note named the stale figure — that inherited language,
not a new drift, is why this round checked and corrects it.

## Not done

No acceptance, no gate, no `OPEN-FINDINGS.md` edit, no ledger row. No re-run. Did not touch `HOLE-1`'s
status label in the TODO beyond recording this round's read — closing it is the reviewer's call given
the criterion question above.

## Integrity checks

- `sh scripts/citations.sh --check` → `cited=381 resolving=376 violations=0`
- `sh scripts/lineage.sh --check` → `files=393 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## What's next

Reviewer lane: read this report, reconcile which criterion governs (`≥85%/≤5%` recall/FA on
wall-recovery vs the ratified `≤2%` FA / `≥95%` spot-check / `<1wk` throughput reframe), and rule
whether `24RETR-P21` Phase-1 leg (a) is cleared. If cleared, `HOLE-1` closes and Phase 2 (train the
distilled student verifier) is unblocked per the pin's own ordering. If the reviewer judges the recall
number IS still load-bearing despite the reframe (e.g. as a Phase-2 design input rather than a gate),
that's their call to make and state.

## Files touched

`ops/24RETR-P21-evidence/wrongvalue-control-clean-pair-run1.txt` (written by the already-running
detached subprocess, not by this session — finished mid-round), this report. `TODO-24RETR-P21-builder.md`
not yet updated with this round's entry — doing that next as part of this same round's write-up.
