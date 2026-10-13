# REPORT-CODE-b42 — 24CODE-P31 items 1–3: withdraw the `codeeval` lever, read the real bind

**Tree:** `surface/code`. **Phase:** builder, round 42. **Starting point:** `b0e5323c3`
(`REVIEW-CODE-r42`, `G-CEVAL-a` re-specified and RED for the honest reason: `eval/code_bakeoff.py`
never called `GET /v1/code` and never compared anything against `--model`).

## What the ruling requires of this round

`24CODE-P31`'s own order: *"reviewer amends the CONTRACT and G-CEVAL-a RED; **builder removes the
lever and builds the real check**; reviewer verifies the mutants one by one; the hand sweeps; only
then does the hand start the run."* This round is that middle step — items 1–3 of the ruling, named
in `TODO-CODE-EVAL.md`'s Builder section.

## What I built

- **Deleted** `cmd/scd/codeeval_models.go` and `cmd/scd/codeeval_models_stub.go` outright (`git rm`),
  and removed the `registerCodeEvalRoutes(mux, s)` hook (plus its comment) from
  `cmd/scd/main.go:wireVerbs`. No build tag, no env var name, no route survives under any tag
  combination — `24CODE-P31` item 1, verbatim.
- **`eval/code_bakeoff.py`** (items 2/3):
  - New `fetch_bound_model(base, token)` — one `GET /v1/code`, returns its `model` field (`""` on any
    non-200), never cached, never derived from anything the driver was told to boot.
  - `run_one_task` now calls it as the FIRST thing, before any `/v1/code/workspace` or
    `/v1/code/task` call, on every row (not once per entrant). A mismatch sets
    `terminal="refused"` and skips straight to writing the row — no workspace scratch dir is even
    created, so `steps`/`tool_calls` stay `0` for the right reason (empty `tool_events`, not a
    special case). A match proceeds exactly as before. `bound_model` is now a field on every
    returned row, equal to what `GET /v1/code` reported, never copied from the `model`/`--model`
    value.
  - `run_entrant` (the no-argument real-run path): dropped `env["SC_CODEEVAL_MODEL"] = tag` and the
    `GET /v1/code/_codeeval_models` probe entirely; the existing `GET /v1/code` boot-confirmation
    check now also asserts `model == tag`, so one call does what two used to attempt (and the second
    one tautologically).
  - `cmd_real_run`: builds `cmd/scd` with **no build tags** (`go build -o <scratch>/scd ./cmd/scd`,
    `CGO_ENABLED=1`) instead of `-tags codeeval` — the ordinary production composition, matching
    `scripts/run.sh`'s own default path and the binary `G-CEVAL-a`'s control (c) asserts the lever is
    absent from.
  - `boot_failure_row` gained `"bound_model": ""` — `CONTRACT.md` §2 now names `bound_model` as
    present on every row including boot failures; an entrant that never got far enough to be probed
    has nothing to report there, so it's the honest empty string, not a copy of `tag`.

## RED → GREEN

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/code-eval/...
PASS  TestCeval_a_MatchedModelProceeds           (was RED: bound_model="" )
PASS  TestCeval_a_MismatchedModelRefuses         (was RED: terminal="answered", no comparison existed)
PASS  TestCeval_a_control_CodeevalLeverAbsent    (unchanged — already true before this round too)
PASS  TestCeval_b_RealTaskSetSelfchecksClean
PASS  TestCeval_b_control_BrokenCheckIsReported
PASS  TestCeval_c_DefaultScriptedCompletion
PASS  TestCeval_c_EvalstressHitsStepCapAndLoop
PASS  TestCeval_d_static_RealTaskSetIsClean
PASS  TestCeval_d_dynamic_PrepWorkspaceCopiesOnlyWorkspace
ok  	superconductor/gates/code-eval	10.171s
```

## Verified this round

```
CGO_ENABLED=1 go build ./...                                        clean
CGO_ENABLED=1 go vet ./cmd/... ./eval/...                            clean
python3 -c "import ast; ast.parse(open('eval/code_bakeoff.py').read())"   clean
grep -rn "codeeval\|SC_CODEEVAL_MODEL" --include='*.go' .            only gates/code-eval/*_test.go left
                                                                       (the frozen gate asserting the
                                                                       withdrawal — reviewer-owned, untouched)
sh scripts/citations.sh --check                                      violations=0 (cited=428, resolving=423)
sh scripts/lineage.sh --check                                        violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire                                                        deterministic subset GREEN
```

Committed at `9a618e70c`, staged by name (`cmd/scd/codeeval_models.go`, `cmd/scd/codeeval_models_stub.go`,
`cmd/scd/main.go`, `eval/code_bakeoff.py` only — the stray `ops/conductor/DIGEST-*` and `tmp-*-r28/r29/codek*.log`
files already sitting in the tree were left alone, as `REVIEW-CODE-r42` itself also declined to touch them).

## What I did NOT do

- **Did not run `sh scripts/mutants.sh --verify-applies gates/code-eval`** or any `--apply*` sweep.
  Per the ruling's own order, that step is the reviewer's ("verifies the mutants one by one"), and per
  the ADDENDUM §0 this tree's reviewer no longer sweeps `gates/code-eval` solo either — it verifies
  each mutant individually in the foreground and defers the full sweep to the operator's hand.
- **Did not start a real-model run.** `cmd_real_run`/`run_entrant`'s clone→build→provision→boot→probe
  sequence is still only exercised by the `-tags gate` fixture (`G-CEVAL-a`/`c`) and `--selfcheck` —
  the first real invocation is still the operator's hand's, per `TODO-CODE-EVAL.md` "The run".
- **Did not touch `gates/code-eval/`** — CONTRACT, gates, and mutants are the reviewer's lane
  entirely; this round only built to the already-amended, already-RED exam.

## HOLES carried forward, unresolved by this round

Everything `REPORT-CODE-b41.md` listed under its own HOLES section stands unchanged: the
clone→build→provision→boot sequence is still untested against a real boot (this round only changed
WHAT it checks at boot, not that it remains unexercised); the unbounded multi-hour wall-clock bound
for a full three-entrant run; the boot-failure row shape being a builder judgment call rather than
CONTRACT-frozen; `schema_valid_tool_calls`'s bound-only coverage. Nothing in `24CODE-P31` touches any
of these — it only withdrew the model-override lever and replaced its confirmation mechanism.
