# REVIEW-CODE-r43 — `gates/code-eval`: the acceptance mutant pass, 11 mutants, all RED

**Tree:** `surface/code`. **Phase:** reviewer, round 43. **Starting point:** `b1ff3e07c`
(`REPORT-CODE-b42`: `24CODE-P31` items 1–3 built — the `codeeval` lever withdrawn, `GET /v1/code`'s
own `model` field read instead — all four `gates/code-eval` gates GREEN).

## Phase

`gates/code-eval/mutants/` was empty with all four gates green — §2's Phase A, ACCEPTANCE (base
reviewer prompt §3). `REVIEW-CODE-r41` had explicitly deferred mutants for all four gates to this
point ("writing them now, against code that doesn't exist, would mutate nothing or mutate my own
gate/task-set code"); `24CODE-P30`'s prover pass intervened between `b40` and the mutant pass with a
real HIGH finding before any reviewer acceptance round ran, so this is the first time any mutant has
been written against this unit.

## What I did

Wrote 11 mutants across the four gates, committed at `a48312204` before any `mutants.sh` invocation
(ADDENDUM §0's stop-and-commit rule), then verified each individually in the foreground
(`sh scripts/mutants.sh --apply gates/code-eval/mutants/<name>.sh`), one Bash call per mutant, never
a sweep:

**G-CEVAL-a (4)** — `24CODE-P31`'s ruling names three mutants verbatim for this gate; I wrote exactly
those three, plus a fourth for the withdrawn-lever control:
- `g-ceval-a-skip-comparison.sh` — the §0 comparison never fires (`if bound_model != model:` →
  `if False:`).
- `g-ceval-a-compare-self.sh` — compares the `--model` argument with itself instead of with
  `bound_model` (the exact tautology `24CODE-P30` found in the withdrawn lever, reintroduced one
  call deeper).
- `g-ceval-a-bound-model-copied.sh` — the refusal still fires correctly, but the row's `bound_model`
  field is copied from the `--model` argument instead of the value `GET /v1/code` actually reported.
- `g-ceval-a-lever-reintroduced.sh` — the withdrawn `/v1/code/_codeeval_models` route is
  reintroduced in `wireVerbs`, under no build tag, answering 200.

**G-CEVAL-b (2)**:
- `g-ceval-b-violation-swallowed.sh` — `--selfcheck` still prints the right `SELFCHECK` line but the
  nonzero exit on a violation is dropped (always returns 0).
- `g-ceval-b-discrimination-inverted.sh` — the fixture/reference pass-fail readout is inverted,
  breaking the real committed task set's own selfcheck (not just the gate-local control).

**G-CEVAL-c (3)**:
- `g-ceval-c-loop-detection-disabled.sh` — `detect_loop` always returns `False`.
- `g-ceval-c-stepcap-mapped-to-error.sh` — a step-cap terminal is always recorded as `"error"`,
  losing the distinct enum value.
- `g-ceval-c-toolcalls-zeroed.sh` — `tool_calls` is always recorded as `0`.

**G-CEVAL-d (2)**:
- `g-ceval-d-prepworkspace-copies-task-root.sh` — `--prep-workspace` copies the whole task directory
  (check.py, reference/ included) instead of just `workspace/` — the dynamic half's own non-vacuity
  reason for existing (CONTRACT.md §4): the static half cannot see this class of bug at all.
- `g-ceval-d-reference-leaks-into-fixture.sh` — mutates the real, committed
  `eval/code-bakeoff/tasks/fix-failing-test/workspace/calc.py` to be byte-identical to its own
  `reference/calc.py`, simulating a task-authoring mistake in the DATA rather than the driver code —
  the static half's own reason for existing, checked directly against what it actually guards.

## Verified, one at a time, in the foreground

```
g-ceval-a-skip-comparison.sh:             RED (TestCeval_a_MismatchedModelRefuses$, GREEN before)
g-ceval-a-compare-self.sh:                RED (TestCeval_a_MismatchedModelRefuses$, GREEN before)
g-ceval-a-bound-model-copied.sh:           RED (TestCeval_a_MismatchedModelRefuses$, GREEN before)
g-ceval-a-lever-reintroduced.sh:          RED (TestCeval_a_control_CodeevalLeverAbsent$, GREEN before)
g-ceval-b-violation-swallowed.sh:          RED (TestCeval_b_control_BrokenCheckIsReported$, GREEN before)
g-ceval-b-discrimination-inverted.sh:      RED (TestCeval_b_RealTaskSetSelfchecksClean$, GREEN before)
g-ceval-c-loop-detection-disabled.sh:      RED (TestCeval_c_EvalstressHitsStepCapAndLoop$, GREEN before)
g-ceval-c-stepcap-mapped-to-error.sh:      RED (TestCeval_c_EvalstressHitsStepCapAndLoop$, GREEN before)
g-ceval-c-toolcalls-zeroed.sh:             RED (TestCeval_c_DefaultScriptedCompletion$, GREEN before)
g-ceval-d-prepworkspace-copies-task-root.sh: RED (TestCeval_d_dynamic_PrepWorkspaceCopiesOnlyWorkspace$, GREEN before)
g-ceval-d-reference-leaks-into-fixture.sh:   RED (TestCeval_d_static_RealTaskSetIsClean$, GREEN before)
```

Each call restored the tree (`git status` clean on `gates/`, `cmd/`, `eval/` after every one; only
the pre-existing stray `ops/conductor/DIGEST-*` / `tmp-*.log` files this round did not touch remain).
Per ADDENDUM §0, this tree's reviewer no longer runs `--apply-all`/`--verify-applies` solo over
`gates/code-eval` — these 11 are each new (no repaired mutant among them; `mutants/` was empty before
this round), verified individually as the ADDENDUM's acceptance protocol requires.

## Full suite, after the sweep

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code-eval/...   ok (9.4s, all four gates green again)
CGO_ENABLED=1 go build ./...                                       clean
sh scripts/citations.sh --check                                    violations=0 (cited=428, resolving=423)
sh scripts/lineage.sh --check                                      violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  ok
just tripwire                                                       deterministic subset GREEN
```

## What I did NOT do

- Did not touch `cmd/scd/`, `eval/code_bakeoff.py`, or any task-set file outside the mutant scripts'
  own temporary, restored mutation — all 11 are additive under `gates/code-eval/mutants/`.
- Did not update `OPEN-FINDINGS.md`'s `24CODE-P30`/`24CODE-P31` rows — both are still `OPEN` and
  Status is the operator's to set, not this lane's; this round's result (all four gates now have a
  certified mutant pass) is the evidence for whichever hand closes them.
- Did not run `scripts/eval-run.sh` or start any real-model run — `TODO-CODE-EVAL.md` reserves that
  to the operator's hand, and nothing in this round's acceptance pass needed it (all 11 mutants ran
  under `-tags gate` against the scripted fixture, never against a resident model).

## Where the builder was right, and where I checked rather than trusted

`b42`'s report named three HOLES as carried-forward-unresolved rather than silently working around
them (the untested-against-a-real-boot sequence, the unbounded wall-clock bound, the boot-failure row
shape). None of those are this unit's gates' job to catch — they are properties of `cmd_real_run`'s
no-argument path, which no CONTRACT gate exercises (CONTRACT.md §5 names this as left to the builder
and the operator's hand). Correctly out of scope for this round; not revisited here.

One thing I verified rather than assumed: `g-ceval-a-bound-model-copied`'s target line
(`"bound_model": bound_model, "run": run_idx, "seed": seed,`) had to be matched exactly, including
the surrounding keys, to avoid also catching `g-ceval-c`'s `cevalRow`'s *test*-side field (a
different file, same name) — read the real return statement in `eval/code_bakeoff.py:447` before
writing the `perl` substitution rather than guessing the surrounding text from the CONTRACT's own
schema example in §2, which omits `run_idx`/`seed_idx` as literal identifiers.
