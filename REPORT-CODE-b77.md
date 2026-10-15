# REPORT-CODE-b77

## Unit

D-25 (`G-CODEbg`, `24CODE-P58` item 3), ruled `D-C14` (`ops/conductor/DECISIONS-LOG.md`, operator's
session hand, 2026-10-15 08:40, delegated). `REVIEW-CODE-r80.md` gated this as the only actionable
HIGH work left in the arc; this round builds it.

## What I built

`services/codeagent/check.go` — every `wrapperFor`-generated script now runs its body inside its own
`try`/`except`, so the wrapper owns the last exception handler and the interpreter's own uncaught-
exception path never fires:

- **`scPreamble`** — shared Python prelude, prepended to all three wrappers: `_sc_one_line` (first
  non-blank line only), `_sc_cap` (512-byte cap, `[truncated]` marker, never a silent cut), and
  `_sc_diag(exc)` (exception → one sanitized line). `_sc_diag` special-cases `py_compile.PyCompileError`
  (uses its structured `exc_type_name`/`exc_value` fields) and `SyntaxError` (uses `.msg`/`.lineno`)
  rather than `str(exc)`, because both of those exceptions' default string form embeds the real mirror
  absolute path — the two cases the gate doesn't test directly but the same D-C14 property ("no file
  paths") covers.
- **`python.syntax`** — `py_compile.compile` wrapped in `try`/`except`, diagnosis on stdout, exit 1.
- **`python.run`** — `exec(compile(...))` wrapped the same way. Changed the `compile()` filename
  argument from the real mirror path to the literal placeholder `"<check>"` — it was only ever used
  for traceback formatting, and since no traceback is surfaced it has no purpose except leaking the
  absolute path should a `SyntaxError` occur inside the executed source.
- **`python.unittest`** — replaced `unittest.TextTestRunner` (which writes a full, frame-bearing
  traceback stream, default to `stderr`) with a bare `unittest.TestResult`: on failure, reports
  `"ran N, failures F, errors E"` plus the first failure/error's test case (`str(TestCase)`, which
  carries the method name) and the LAST line only of its recorded traceback text (the exception's own
  one-line repr, e.g. `AssertionError: 1 != 2 : <msg>` — never any of the preceding `File "...", line
  N` frame lines). The module-load step (`exec_module`) stays inside the same outer `try`, so an
  import-time exception (e.g. a syntax error in the test file itself) is caught and reported through
  `_sc_diag` exactly like `python.run`'s.

`cappedWriter`'s stderr capture (`services/sandbox/sandbox.go`) is untouched — still "NEVER surfaced"
verbatim. `sandbox.go`'s generic `Notice` sentence for the `Errored` outcome is also untouched; the
diagnosis is additive, on the `stdout` wire field, which is the channel D-25/CONTRACT.md's own text
says the gate may use (`notice`+`stdout` concatenated, builder's plumbing choice).

## Gates

```
$ CGO_ENABLED=1 go build ./...                                           → clean
$ CGO_ENABLED=1 go vet -tags "gate livegate" ./services/codeagent/... ./gates/code/...   → clean
$ gofmt -l services/codeagent/check.go                                   → (nothing — already formatted)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run \
  'TestGCodebg_SanitizedTypeAndMessageNoFrames|TestGCodebg_UnittestCountsAndFirstFailure|TestGCodebg_LongMessageTruncated' \
  -v ./gates/code/...
--- PASS: TestGCodebg_SanitizedTypeAndMessageNoFrames (0.07s)
--- PASS: TestGCodebg_UnittestCountsAndFirstFailure (0.10s)
--- PASS: TestGCodebg_LongMessageTruncated (0.07s)
PASS

$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/...             → ok (5.25s)

$ CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -v ./gates/code/...
  → every subtest green EXCEPT TestGCodeaz_OneRealTaskConvergesOnTheResidentModel (see below)
```

## The `G-CODEaz` failure — not this round's change

`r80`'s report flagged `G-CODEaz` (`TestGCodeaz_OneRealTaskConvergesOnTheResidentModel`) as having
gone from PASS at 21.63s (r78's measurement) to FAIL at 241.62s (r80's own sweep), with no error
detail captured and no cause attributed. This round it failed again, now with a concrete reason:

```
G-CODEaz FAILED (D-21/24CODE-P54): the task ended with "finished":false, reason "agent: reached
maxSteps=8 without a final answer" ... (24.47s)
```

This is exactly the `24CODE-P54` shape (`ops/conductor/ADDENDUM.md`'s run-3 summary: "both served
entrants hit `codeMaxSteps=8` on every task with repeated tool calls"), on the live model, not caused
by this round's change — confirmed, not assumed: `G-CODEaz`'s own task is a single `modify`-op edit
and never calls `run_check` (`CONTRACT.md`'s own words, repeated from r80), and this round touched
only `wrapperFor`/`RunCheck` inside `services/codeagent/check.go`, which that task path never reaches.
I did not retry it, per the same `ADDENDUM.md` §0 rule r80 cited (a live-model gate runs once, never
in a sweep or a retry loop, on a box running two lanes' Ollama traffic concurrently). Flagging again,
with the concrete reason this time, for the next round/prover — not filing a fresh `OPEN-FINDINGS.md`
row since `24CODE-P54` already names this exact symptom and the addendum records it as already built
at b72 and awaiting acceptance; whether that fix actually covers this specific live task is now a
question with a measurement attached, which is what r80 asked for.

## Post-commit checks

```
$ sh scripts/citations.sh --check        → CENSUS: cited=457 resolving=452 declared=0 violations=0
$ sh scripts/lineage.sh --check          → LINEAGE: files=453 json-bindings=9 violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   → ok
$ CGO_ENABLED=1 go build ./...           → clean
$ just tripwire                          → deterministic subset GREEN
```

## HOLES

- None new. `REVIEW-CODE-r80.md`'s own HOLES (`mirrorFiles`'s unsorted/uncapped error listing) is
  unchanged by this round — this round never touches that function.
- `G-CODEaz`'s anomaly (above) is carried forward, now with a concrete reason instead of a bare
  timing delta — reviewer/prover's to judge whether `24CODE-P54`'s existing fix needs another look.

## Next

Reviewer: `G-CODEbg` is green against the real fix — acceptance round, including the mutant pass
(`CONTRACT.md`'s own words: "Acceptance-round work, including mutants, once the builder's
`wrapperFor`/`RunCheck` fix lands and `G-CODEbg` is re-verified GREEN"). Per the standing `24CODE-P29`
rule, this commit touches `services/codeagent/` — `sh scripts/mutants.sh --verify-applies gates/code`
is owed in the same round. The `G-CODEaz` live-model failure above is worth a fresh measurement before
trusting the next `--apply-live gates/code` sweep's own `G-CODEaz` row.
