<!-- PROSPECTIVE: 24RETR-P19 — this evidence bundle documents a docket not yet filed as a ledger row -->
# 24RETR-P19 evidence bundle — 2026-09-17 FalseRefused-floor triage

Archived from `/private/tmp/p4-measure` (per docket instruction — evidence must not live only in
`/tmp`). The full raw run directories (`before-arm/`, `before-run-v2/`, `after-run-v2/`,
`corpus-after-copy.db`, the `scd`/`scd-before`/`scd-after`/`goldrun` binaries, and the 21MB
`scd.log` per arm) are NOT included here — they are large, reproducible from a rebuild, and not
committed per this repo's binary/build-artifact convention (`.gitignore`). What's kept is what the
triage's own conclusions were computed from:

- `before-arm-results-v2.json` / `after-arm-results-v2.json` — full `goldrun` results, v2 pipeline
  <!-- PROSPECTIVE: 24RETR-P19 — this evidence bundle documents a docket not yet filed as a ledger row -->
  (before = HEAD `589d8c862`, after = HEAD `667bc7e16` — pre-24RETR-P19, the P4-fixed ingestion
  baseline this docket's own before/after measurement is taken against).
- `before-run-v2-goldrun.log` / `after-run-v2-goldrun.log` — the goldrun harness's own summary log
  per arm (copied from `<arm>-run-v2/goldrun.log`; the much larger per-request `scd.log` is not
  archived).
- `fr_triage.py` .. `fr_triage5.py` — the successive triage passes (FalseRefused decomposition;
  `fr_triage5.py` is the final version: buckets the 401 no-citation refusals by whether the
  answering passage was in the admitted top-8, and further by whether the claim's entity words are
  literally present in the answer chunk — the measurement `154/298` in the docket's Context section
  comes from this script, run against `after-run-v2/scd.log` and `corpus-after-copy.db`, neither
  archived here).
- `build_guard_probe.py` — builds `guard-probe-input.json` from the 298 stable no-citation cases.
- `guard-probe-input.json` — the frozen input to `api/grounding/triage_guard_probe_test.go`
  (`SC_TRIAGE_GUARD_PROBE=<this file>`), the deterministic offline replay of Tier 3's hard-zero
  guards that the docket's `154/298` and `144/298` split is measured from.
- `run-pipeline.sh` / `run-pipeline-v2.sh` — the two-arm ingest+goldrun harness (v2 is the one
  actually used for this triage's before/after numbers; v1 predates a bug fix and is kept only for
  provenance). `loadout*.json` are the `SC_LOADOUT` configs each arm was launched with.
- `pipeline.log` / `pipeline-v2.log` — top-level driver logs for each pipeline run.

Reproducing the raw run: re-run `run-pipeline-v2.sh` (edit `MAIN`/`CORPUS`/`OUT` at the top) against
freshly built `scd` binaries at the two commits named above; expect ~78 minutes of `/v1/provision/
ingest` per arm plus goldrun time (779 questions, ~2 excluded from the aggregate as documented in
the script's own log lines).

## Three more subdirectories, added building and then reviewing the actual fix (Fix A/Fix B)

- `goldrun-v2/` — the builder's own before/after goldrun measurement of the shipped fix (real
  `/v1/provision/ingest` pipeline, same corpus/question set) — see its own README for the two-after-arm
  story (a scope-leak into the question-side guard, caught and corrected before drawing conclusions).
- `mechanism-probe/` — a deterministic, LLM-noise-free replay of the ACTUAL fixed guard functions
  against these same 298 frozen triage cases (augmented with each chunk's DocID) — the source of the
  "45 of 149 rescued, 0 monotonicity violations" figure in the builder report.
- `review-1/` — a reviewer pass that corrected the builder report's original efficacy story: the
  45-question guard-rescued cohort didn't drown in draft-noise, it cleared the widened guard live
  and hit the whole-chunk challenger entailer's own wall (0.0000 on every candidate, sampled 23) —
  see its own README, and the builder report's §7 for the corrected account.

See the builder report at repo root for how these fit together and what they show.
