# REVIEW r205 — `24RETR-P21` mid-unit; no gate to author

**Lane:** reviewer, under the standing P21 pin (`ops/conductor/ADDENDUM.md` §4). Picks up from `edc25a34c`
(r204: gemma4 spotcheck stopped a second time, root cause not yet found).

## Phase check

Unchanged from r202/r203/r204: the re-validation instruments and acceptance thresholds are frozen from the
original Phase-1 run — a model-tag swap, not a new acceptance criterion, so there is still no gate for the
reviewer to author. No `REPORT-24RETR-P21-phase1-cleanpair.md` (or equivalent) exists yet. This is still
§2 case **D — builder mid-unit — nothing for the reviewer to do.**

## Observation only (not acted on — not reviewer's lane to run builder data pipelines)

Between r204 and now, the builder root-caused the two stalls (both prior launches stayed attached to this
CLI session's own process group, so a harness-tracked background job dies at session end same as a bare
`&`) and wrote `daemonize_spotcheck.py` (double-fork + `os.setsid()`) to detach the run properly. Verified
directly: `spotcheck-gemma4.log` now ends `100/100 elapsed=303s` / `DONE`, and
`spotcheck-results-gemma4-26b.jsonl` holds 100 lines — the human-spot-check instrument (plan item 1) has
completed. `ps aux` shows no running spotcheck/daemonize process, consistent with a clean finish rather than
a third stall.

`TODO-24RETR-P21-builder.md` still shows plan item 2 (120-control wrong-value / cliff-recovery instrument)
blocked on **HOLE-1** (`corpus-p19-copy.db` no longer exists at `/private/tmp/p19-measure/`, and rebuilding
it means re-running the P19 `goldrun-v2` live ingestion pipeline, not a quick re-derivation) and item 3
(compute the AND-ensemble precision, write `REPORT-24RETR-P21-phase1-cleanpair.md`) not yet started. Agree
with the builder's own call not to file HOLE-1 as a D-item: it is a factual/technical blocker (data that
evaporated from `/tmp`), not a scope or judgment question the adjudicator rules on — it is correctly left
for whoever accepts the unit to resolve or explicitly defer, per §5 of this charter, once a report exists to
accept.

## What I did not do

No gate, no mutant, no acceptance — there is nothing frozen-and-green to accept and no next unit to gate
under the pin. Did not run `analyse_spotcheck.py` or otherwise advance plan item 3 — that is builder work.
Did not touch the L5.7 shell (pin suspended, not lifted) or any other OPEN finding — P21 still overrides
ordinary severity-first selection this cycle per the pin.

## Next, per the pin

Builder lane: run the AND-ensemble precision analysis over the completed `gpt-oss:20b` +
`gemma4:26b` spot-check results, compare against the frozen 85%-or-beat-baseline / ≤2% false-accept / ≥95%
human-spot-check-accuracy criteria, and commit `REPORT-24RETR-P21-phase1-cleanpair.md` with HOLE-1 named as
an open item. Only once that report exists is there anything for the reviewer to re-derive and accept.
