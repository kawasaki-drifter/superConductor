<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard, not yet a filed row -->
# 24RETR-P19 goldrun measurement — full builder pipeline

Two-arm before/after goldrun against the real corpus (`/Users/dave/code/ai-root/corpus-deploy-flat`),
779-question set (`eval/goldset/questions.json`), via the real `/v1/provision/ingest` production path.
`run-pipeline.sh` is the driver script (mirrors `../run-pipeline-v2.sh` from the P4 triage exactly).

**before-arm**: `scd` built from committed HEAD `667bc7e16` (main, pre-this-docket).
**after-arm**: `scd` built from this docket's fix branch working tree.

## Two after-arm runs — the second one is authoritative

The FIRST after-arm run (`after-arm-results-preFix.json` / `after-run-preFix-goldrun.log`) was built
from an EARLIER version of Fix B that added month names/prepositions directly to the SHARED
`entityStopwords` list — which also feeds `extractPassageEntityWords`, the question-side entity-
vocabulary harvest (`ExtractQuestionEntitiesFromCorpus`, `cmd/scd/attribute.go` Tier 1). The docket's own
DIRECTIVE says explicitly "do NOT... alter the question-side guard" — this was an unintended scope leak,
<!-- PROSPECTIVE: 24RETR-P19 — widen claim-side entityGuard, not yet a filed row -->
caught by tracing the first run's discordants before drawing any conclusion from it. **It is superseded
and not used in the report's headline numbers** — kept here only for the audit trail (see the builder
report at repo root for the full account).

Fix B was corrected to use a separate `claimSideOnlyStopwords` list consulted ONLY by `extractEntityWords`
(the claim-side extractor) — `entityStopwords` itself is now byte-for-byte what it was before this
docket. `scd-after` was rebuilt and ONLY the after-arm was re-run (`run-after-only.sh`) — the before-arm
is unaffected by this fix either way (built from clean committed HEAD) and was reused as-is, saving a
redundant ~80-minute ingest.

## Files

- `before-arm-results.json` / `after-arm-results.json` — the AUTHORITATIVE pair the report's numbers
  come from.
- `after-arm-results-preFix.json` — superseded (see above); do not cite for conclusions.
- `*-goldrun.log` — the goldrun harness's own summary per arm (per-request `scd.log`, ~20MB each, not
  archived — see `../README.md`).
- `pipeline.log` (both arms, original run) / `pipeline-after2.log` (after-arm re-run only).
- `run-pipeline.sh` / `run-after-only.sh` — the driver scripts actually used.
