# TODO — 24RETR-P21 builder pass (clean-pair re-validation)

Picks up from `REVIEW-r202-P21-preflight-roster-correction.md`'s "Next, per the pin": re-run the
frozen Phase-1 instruments against the clean roster (`gpt-oss:20b` + `gemma4:26b`, Olmo excluded
per `docs/00` §6 / commit `e35ac3ad0`).

## Plan (priority order)

1. **[DONE-ish, running] Human-spot-check instrument (`run_spotcheck.py`)** — self-contained: reads
   `spotcheck-raw.json` (50 items, premise text embedded, no external DB dependency). `gpt-oss:20b`
   results already on record (`spotcheck-results-gpt-oss-20b.jsonl`, from the original Phase-1 run —
   same model, no re-run needed). Kicked off `gemma4:26b` in background
   (`spotcheck-results-gemma4-26b.jsonl`); olmo's prior run took ~84min/100 tasks, so budget ~60-90min.
2. **[BLOCKED — HOLE, see below] 120-control wrong-value / 192-wall cliff-recovery instrument**
   (`judge_probe2_chat.py`/`judge_probe3_chat.py` in `ops/24RETR-P20-evidence/judge-probe/`) — needs
   `/private/tmp/p19-measure/corpus-p19-copy.db` for premise lookups by `chunk_id`. That directory no
   longer exists on this box (confirmed `test -d` → MISSING). `wall-characterisation-raw.json` (352
   rows, committed in-repo) does NOT carry premise text, only scoring metadata — the DB was the only
   premise source and it's gone.
3. Once (1) completes: compute AND-ensemble (gpt-oss:20b AND gemma4:26b) precision on the spotcheck
   sample, compare against the 85%-or-beat-baseline / ≤2% false-accept / ≥95% human-spot-check-accuracy
   criteria (`REVIEWER-ADDENDUM-agreement-analysis.md` Finding 2, D-4 ratified), write
   `REPORT-24RETR-P21-phase1-cleanpair.md`.

## HOLES

- **HOLE-1: the cliff-recovery/control-wrong-value corpus DB (`corpus-p19-copy.db`) no longer exists.**
  It was scratch data at `/private/tmp/p19-measure/`, explicitly documented as ephemeral
  (`ops/24RETR-P20-evidence/README.md`: "still present on the box this was run on but outside the
  repo's own convention of not committing large reproducible artifacts"). Rebuilding it is NOT a
  model-tag swap — per that same README it requires re-running the P19 `goldrun-v2` pipeline
  (`ops/24RETR-P19-evidence/goldrun-v2/run-after-only.sh` / `run-pipeline.sh`), a live corpus
  ingestion+retrieval run, not a quick re-derivation. `r202`'s framing ("a model-tag swap, not a new
  acceptance criterion") holds for the human-spot-check instrument but NOT for this second instrument
  — that framing assumed both frozen harnesses were mechanically re-runnable, and one of their data
  dependencies had silently evaporated from `/tmp` in the interim. Filed for reviewer/operator
  attention rather than silently re-running the pipeline (a heavy, non-obviously-in-scope live
  operation) or fabricating substitute premise text (forbidden — "no fake controls").
  **Not filed as a D-item** (it's not a judgment call the adjudicator rules on — it's a factual/
  technical blocker), but flagged here and in the report per "park-and-log, never stall, never
  silently narrow the pin's own scope."
