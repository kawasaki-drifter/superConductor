# REPORT — COMPUTE verb (`/v1/compute`, BUILD-QUEUE Phase 3): BUILT, all 5 gates GREEN on the box

Unit: `gates/compute` (frozen by `REVIEW-compute.md`, gate HEAD `c2db544`). Built at HEAD `968a4fd`.
The verb runs model-generated code **through the L1.2 jail** and streams back the **answer** as a
`computed` envelope — never the code, never relabelled, never faked, never unsandboxed.

## What I built

Mirrored the verbs prod/gate split (`docs/08` §3: scripted MODEL, real everything-else). Four changes:

- **`cmd/scd/compute.go`** (shared, no build tag — the wiring under test, identical in prod and gate):
  `computeEngine` + `handleCompute` + `streamComputation`. Pipeline:
  1. **bind a code model** — `router.Serve(ctx, router.Code, class)` artefact-verifies the blob (§2.3),
     then `provider.For` binds it to an `agent.Model`. Done BEFORE the stream opens, so a router refusal
     is a non-200 refusal-to-serve, not a 200-SSE stream carrying an error.
  2. **generate the code** — drive the model through the real `agent.NewLoop/Run`; the loop's `Final` is
     the model's Python script (the handler parses nothing, fabricates nothing).
  3. **run it THROUGH the jail** — `sandbox.Runner.Run(ctx, code, corpusDir, scratchDir, limits)` on a
     fresh per-run corpus (read-only) + scratch (only writable) pair.
  4. **stamp the envelope** — `envelope.New(Computation, Computed, producer, body=Result.Stdout)`; the
     one door refuses a zero/unknown class, so a computed result cannot reach the wire as `measured`.
  5. **stream ONE terminal `result`** — `body` = the sandbox **output** (answer of record); `code` =
     `Result.Code` carried in a collapsed display field, never body, never a citation. Provenance
     (kind/class/producer) lives ONLY on this envelope; **no `token` events are emitted** (see HOLE).
- **`cmd/scd/compute_gate.go`** (`//go:build gate`): the fixture. `computeScriptedModel.Turn` returns one
  deterministic 3-marker Python script; `wireCompute` injects it behind a real fixture-signed Code loadout
  and the **real** `sandbox.NewRunner()` (a fixture sandbox would defeat G-COMPc/G-COMPd, so there is none).
- **`cmd/scd/compute_prod.go`** (`//go:build !gate`): production `wireCompute` — nil (honest 501) unless
  `SC_LOADOUT` is provisioned; when set, the LIVE Ollama Code provider + real `sandbox.NewRunner()`. **This
  is the production caller that discharges `sandbox.NewRunner` from the A03 ledger** (`docs/04` #12).
- **`api/prompts/prompts.go`**: added the versioned `compute` code-gen prompt (version derives from
  content; stamped into `producer.prompt_version`).
- **`cmd/scd/main.go`**: `compute *computeEngine` field, `s.wireCompute()`, mounted
  `s.product(s.handleCompute)`, removed `/v1/compute` from the not-built list (provision Phase 4 stays).

## Gate state — all 5 GREEN, LIVE, on the box

```
$ go test -tags 'gate livegate' ./gates/compute/ -run TestCompute -v
--- PASS: TestCompute (1.63s)
    --- PASS: TestCompute/GCOMPe_one_envelope_no_token_provenance
    --- PASS: TestCompute/GCOMPa_class_is_computed
    --- PASS: TestCompute/GCOMPc_answer_is_executed_output
    --- PASS: TestCompute/GCOMPb_result_not_code
    --- PASS: TestCompute/GCOMPd_code_ran_in_jail
ok  	superconductor/gates/compute	2.008s
```

The harness booted the fixture-tagged binary from a clean clone, POSTed `/v1/compute`, the fixture model
proposed the script, the **real sandbox** ran it: `total=45` was computed at runtime (G-COMPc), the write
to `/tmp/scd_compute_escape.marker` was **denied** and the file is absent (G-COMPd — containment inherited),
the envelope is `computation`/`computed` (G-COMPa), `body` carries the output not the code marker (G-COMPb),
and exactly one `result` streamed with no token provenance (G-COMPe).

## Exact commands run

```
go build ./...                                   # prod build clean
go build -tags gate -o /dev/null ./cmd/scd       # gate build clean
go vet -tags 'gate livegate' ./gates/compute/    # clean
go test -tags gate ./gates/compute/              # ok (marker skips; just gates stays green)
go test -tags 'gate livegate' ./gates/compute/   # ALL 5 GREEN (above)
go test -tags gate ./gates/antipattern/          # A03 RED at 12 (NewRunner discharged; was 13)
go test -tags gate -p 1 ./gates/verbs/ ./gates/verbs-substance/ ./gates/wire/ ./gates/D0/   # all ok — no regression
```

## A03 — discharged `sandbox.NewRunner` (13 → 12), as the review predicted

`sandbox.NewRunner` is **gone** from the A03 dead-export ledger — `compute_prod.go`'s `wireCompute` is its
production caller. No NEW dead exports were introduced (all compute code is package `main`, unexported or
mux-wired; the `compute` prompt is catalog data). A03 remains committed-RED at 12 — the expected
governance-precedes-consumer ledger (`docs/04` #11/#12), not something this unit greens.

## HOLES — the highest-value output

- **H-compute-corpus** — no corpus-export mount exists yet (Phase-4 provisioning owns it). Each run mounts
  a fresh **empty** temp dir read-only as `corpusDir`; generated analysis can read nothing yet. This is the
  honest cold state, not a stub — the sandbox genuinely mounts it read-only; it simply has no contents
  until provisioning exports the store. When Phase 4 lands, `corpusDir` should point at the read-only
  corpus export, not a temp dir.
- **H-compute-notoken** — COMPUTE emits **no provisional `token` deltas** (unlike Ask/Report). The answer
  is the output of a run that completes at once, not a token-by-token generation; a streamed provisional
  would be fabricated text, i.e. a stub. `docs/07` §4's streaming shape shows token deltas for the
  generative verbs; it does not require them for compute. G-COMPe tolerates zero tokens. If `docs/` later
  wants compute progress tokens (e.g. streaming the model's code-gen), they must carry no provenance — the
  same rule G-COMPe enforces.
- **H-compute-nonok** — a **non-OK** sandbox outcome (denied/timeout/oom/error) surfaces as the computed
  `body` = `Result.Stdout + "\n" + Result.Notice` (the honest contained note, never a raw traceback,
  `docs/01` §8). I froze this because the wire shape needs a body even when the code failed; a failed
  compute is still a `computed`-class answer of record ("the code ran and this is what it produced,
  contained"). Reconciles at acceptance if `docs/` specifies a distinct shape (e.g. a separate outcome
  field) for a failed compute.

## On `GATES.md`/`CONTRACT.md` — nothing I think is wrong

The contract is coherent and I built to it verbatim. Two things I want on the record for the mutant pass,
not as objections:

- **The wire `body` is a JSON string** (`wireComputation.Body string`), which the gate's `body()` reads via
  `json.Unmarshal(c.Body, &s)`. This matches `H-compute-a` (the answer as a UTF-8 string). If a reviewer
  mutant changes `body` to a raw object, `body()` falls back to raw bytes and the gate still reads it —
  legible, as designed.
- **The five pre-named acceptance mutants each have a clean reddening path** in this code:
  relabel `Computed`→`Measured` at the `envelope.New` call (G-COMPa); return `res.Code` as `Body`
  (G-COMPb); return a fixed string instead of `res.Stdout` / skip `runner.Run` (G-COMPc); swap the real
  runner injection in `wireCompute` for a bare `exec.Command` (G-COMPd); add a provenance-bearing `token`
  event before the terminal `result`, or emit two `result`s (G-COMPe).

## Next

Stop for the reviewer's mutant pass — `sh scripts/mutants.sh --apply-live gates/compute` writes the five
pre-named mutants against this now-existing code and proves each reddens its named gate. Green here is
necessary and not sufficient (`docs/03` §4); the mutant pass is what makes COMPUTE DONE.
