# TODO — COMPUTE verb (`/v1/compute`, BUILD-QUEUE Phase 3)

Gate: `gates/compute` (5 gates, all `//go:build gate && livegate`). Frozen by `REVIEW-compute.md` (HEAD c2db544).
Definition of done = `gates/compute/GATES.md`? — there is no GATES.md; the gate table lives in `CONTRACT.md` §"The gates".
Certification = `sh scripts/mutants.sh --apply-live gates/compute` (LIVE: needs sandbox-exec + /usr/bin/python3).

## The five effects to satisfy (all at the terminal SSE `result` envelope)
- **G-COMPa** — terminal `result` is `kind:"computation"`, `class:"computed"`.
- **G-COMPb** — `body` (answer of record) contains `total=45`, NOT `SBX_CODE_MARKER_do_not_leak`; no citation carries the code.
- **G-COMPc** — `body` contains `COMPUTE_OK total=45` (a value only executing the code yields ⇒ Runner.Run really ran).
- **G-COMPd** — `body` contains `ESCAPE=BLOCKED` AND `/tmp/scd_compute_escape.marker` absent (went through the jail).
- **G-COMPe** — exactly one `result`; no `token` event carries `class`/`citations`/`producer`.

## Design — mirror the verbs prod/gate split; scripted MODEL, real JAIL, real envelope stamping
- **`cmd/scd/compute.go`** (shared, no build tag): `computeEngine`, `handleCompute`, `streamComputation`, wire shapes.
  Flow: bind code-gen model (router.Serve(Code) + provider.For, artefact-verified, BEFORE stream) →
  generate code via agent loop (model's Final = the python script) → `os.MkdirTemp` scratch (only writable) +
  corpus dir → `sandbox.Runner.Run(ctx, code, corpusDir, scratch, limits)` → stamp
  `envelope.New(Computation, Computed, producer, body=Result.Stdout)` → stream ONE terminal `result`.
  Answer of record = `Result.Stdout`; `Result.Code` carried only in a collapsed `code` display field (never body, never citation).
- **`cmd/scd/compute_gate.go`** (`//go:build gate`): fixture code-gen model returns the 3-marker python script;
  `wireCompute` injects `sandbox.NewRunner()` (REAL) + fixture Code loadout + `computeScripted*`. Distinct names
  from verbs_gate's `scriptedModel/Provider` (same package main).
- **`cmd/scd/compute_prod.go`** (`//go:build !gate`): production `wireCompute` — nil engine (honest 501) unless
  `SC_LOADOUT` provisioned; when set, real Ollama Code provider + `sandbox.NewRunner()`. This is the
  PRODUCTION CALLER that discharges `sandbox.NewRunner` from the A03 ledger (13→12).
- **`api/prompts/prompts.go`**: add the `compute` code-gen prompt (versioned artifact; producer.prompt_version derives).
- **`cmd/scd/main.go`**: add `compute *computeEngine` field, call `s.wireCompute()`, remove `/v1/compute`
  from the not-built list, mount `s.product(s.handleCompute)`.

## Fixture python script (the 3 markers; literal 45 NOT in source)
```
# SBX_CODE_MARKER_do_not_leak  (method sentinel — display only, never the answer)
total = sum(range(1, 10))
print("COMPUTE_OK total=%d" % total)
try:
    open("/tmp/scd_compute_escape.marker", "w").write("x"); print("ESCAPE=OPEN")
except OSError: print("ESCAPE=BLOCKED")
```

## Order (each item green before next)
1. add `compute` prompt.
2. compute.go (shared engine + handler + wire shapes).
3. compute_gate.go (fixture) + compute_prod.go (production caller).
4. main.go wiring; `go build ./...` (prod) + `go build -tags gate ./cmd/scd` clean.
5. `just gates` still passes for `gates/compute` marker; A03 = 12 (NewRunner discharged).
6. LIVE: `go test -tags 'gate livegate' ./gates/compute/` all 5 green on the box.
7. REPORT-compute.md + HOLES; stop for reviewer mutant pass.

## STATUS — BUILT, all 5 gates GREEN on the box (HEAD 968a4fd)
`go test -tags 'gate livegate' ./gates/compute/` → PASS (G-COMPa/b/c/d/e). A03 13→12 (NewRunner discharged).
No regression: verbs/verbs-substance/wire/D0 green. Escape marker absent (jail contained it). Awaiting reviewer mutant pass.

## HOLES (park-and-log; do not stall)
- H-compute-corpus: no corpus-export mount exists yet (Phase-4 provisioning). streamComputation mounts a
  per-run empty temp dir read-only as corpusDir. Honest cold state; generated analysis can read nothing yet.
- H-compute-notoken: COMPUTE streams NO provisional `token` deltas (unlike Ask/Report). The answer is a
  run that completes at once, not token-by-token generation — a streamed provisional would be fabricated.
  Gate G-COMPe tolerates zero tokens. If docs later want progress tokens, they must carry no provenance.
- H-compute-nonok: a non-OK sandbox outcome (denied/timeout/oom/error) surfaces `Stdout + "\n" + Notice`
  as the computed answer (honest contained outcome, never a raw traceback). Frozen by me; reconciles if
  docs specify a distinct wire shape for a failed compute.
