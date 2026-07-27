# Mutant: g-prov-a-hollow-200
**Target:** G-PROV-a (Phase-4 provision/ingest wiring).
**Defect:** skip the subprocess spawn, return 200 without running ingest.sh (`out, err := []byte(""), nil`).
**Why RED:** the 200 is hollow — the staging corpus gains no chunks. G-PROV-a asserts that after a 200
ingest the staging corpus has >0 chunks (the separate program actually ran + wrote). Certified RED 2026-07-27.
