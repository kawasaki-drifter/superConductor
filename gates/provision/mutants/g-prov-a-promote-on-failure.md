# Mutant: g-prov-a-promote-on-failure
**Target:** G-PROV-a (Phase-4 provision/ingest fail-closed).
**Defect:** remove the fail-closed return; on ingest.sh error, fall through and promote the temp corpus anyway.
**Why RED:** a refused corpus (empty dir → ingest.sh exits 1, writes nothing) must surface a LEGIBLE 4xx.
With promote-on-failure the handler tries to os.Rename a temp file that was never written → 500. G-PROV-a
asserts a refused ingest returns 4xx (not 2xx hollow-success, not 5xx leaked-server-error). Certified RED 2026-07-27.
NOTE: the FIRST fail-closed assertion (before/after chunk count) was too weak — the empty-dir ingest fails
before any temp write, so there was nothing to promote and the count was unchanged. The mutant SURVIVED;
fixed to assert the refusal STATUS is a clean 4xx.
