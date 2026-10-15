# REVIEW-CODE-r88

## What this round found at orientation

HEAD at `f8d1bc093` (r87's second commit), with `REPORT-CODE-b85.md` sitting uncommitted in the tree
(builder round, found no unblocked work — correctly, since r87's own gates/mutants had not yet been
individually verified and its report was missing). `REVIEW-CODE-r87.md` did not exist; written this
round from the commit record (see that file). RUN-4's own `ops/CODE-EVAL-evidence/run-4.txt` showed
`EXIT: 0` / `END: 2026-10-15T18:07:36Z` — already ended by the time this round started, contradicting
b85's "has not ended" read, which checked at a stale moment (the file gained its terminating lines two
minutes before b85's report was written). Confirmed via `ps aux`: no `eval-run`/bake-off process
running.

## Part 1 — `D-C15` ACCEPTED; `24CODE-P62` CLOSED (all three items)

Each of r87's three new acceptance mutants verified individually in the foreground:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebj-reference-negation-restored.sh
  RED (TestGCodebj_WindowedEditReferenceIsAPositiveValueNotANegation; GREEN before)
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebk-no-extra-turn.sh
  RED (both TestGCodebk_* subtests; GREEN before)
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codebk-notools-ignored.sh
  RED (TestGCodebk_CapTurnOffersNoToolsAndFinishesWhenTheModelAnswers; GREEN before)
```

`D-C15` is DONE.

**24CODE-P62 item 3 — ran `G-CODEbl` against the real resident model.** RUN-4 had ended; checked for
live contention first (`ps aux` — one unrelated hand-probe `scd`/`curl` session appeared on the box
partway through this round, starting after this gate had already finished). Ran:

```
$ CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 -run '^TestGCodebl_LiveFixFailingTestConvergesEditRunCheckFinished$' -v ./gates/code/...
--- PASS: TestGCodebl_LiveFixFailingTestConvergesEditRunCheckFinished (120.40s)
```

The model edited `calc.py`, ran `python.unittest`, read back an `ok` diagnosis, and answered
`finished:true` — matching the hand's own prior `ops/CODE-LIVE-evidence/` measurement. `24CODE-P62`
closes, all three items.

## Part 2 — `24CODE-P66` CLOSED

Re-anchors verified:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeap-response-format-leaks-in.sh
  RED (TestGCodeap_TurnCarriesNativeToolsAndNoResponseFormat$; GREEN before)
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codee-silent-exhaustion.sh
  RED (^TestCodeExhaustion$, -tags 'gate livegate'; GREEN before)
```

The three INCONCLUSIVE mutants from the sweep (`g-codeaj-shrink-span-to-destroy`,
`g-codex-task-dropped`, `g-codex-tool-calls-dropped`) each failed on the UNMUTATED clone during the
sweep with `scd did not come up within 25s` — a boot-timeout, not a mutation effect. Before assuming
that was a product regression, re-ran the exact baseline standalone:

```
$ CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 -run '^TestCode$' -v ./gates/code/...
ok  	superconductor/gates/code	80.028s    (no boot-timeout anywhere)
```

Clean. Then verified all three mutants individually:

```
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codeaj-shrink-span-to-destroy.sh
  RED (TestGCodeajZeroize$; GREEN before)
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codex-task-dropped.sh
  RED (^TestCode$/GCODEx_task_text_and_tool_calls_are_recorded$; GREEN before)
$ sh scripts/mutants.sh --apply gates/code/mutants/g-codex-tool-calls-dropped.sh
  RED (^TestCode$/GCODEx_task_text_and_tool_calls_are_recorded$; GREEN before)
```

All three RED. This confirms the sweep's own `scd did not come up within 25s` failures were the
sweep's own CPU/build contention (`mutants.sh --apply-live` rebuilding and booting 95 mutants
back-to-back in one process), not a product regression — folded into `24CODE-P63`'s disposition as a
second, non-GPU instance of the same shared-machine-contention class. `24CODE-P66` is DONE.

## Part 3 — `24CODE-P65`: already reviewer-complete, nothing to do here

Checked whether the ADDENDUM's item (3) ("name the signal... set + short-list fixtures") was still
outstanding reviewer work. It is not: `TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue` and
`TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue` already exist in `g_code_bg_test.go`,
added at r85 (`79fc0163d`) before this relaunch began. Re-ran both against the current, unfixed
`wrapperFor`:

```
$ CGO_ENABLED=1 go test -tags 'gate livegate' -count=1 -run '^TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue$|^TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue$' -v ./gates/code/...
--- FAIL: TestGCodebg_UnittestSetMismatchNamesExceptionNotBareValue    (bare "4", no AssertionError)
--- FAIL: TestGCodebg_UnittestShortListMismatchNamesExceptionNotBareValue (bare "9", no AssertionError)
```

Both correctly RED, exactly as measured at filing. The gate-authoring half of `P65` is done; the
remaining work (fix the extraction in `services/codeagent/check.go`) is the builder's, not this role's.

## Part 4 — `24CODE-P63`: deferred, not attempted

Attempting several back-to-back `G-CODEaz` runs to distinguish genuine model non-determinism from
shared-machine contention was this round's fourth ordered item. Declined: a concurrent hand-probe
session (`/tmp/hand-probe/clone9`, `rundir31`) was observed starting on this box partway through the
round (`ps aux`), which is exactly the confound this finding exists to rule out — running the
characterization into that window would produce a reading as uninterpretable as the ones already on
record. Folded in, instead, the P66 INCONCLUSIVE evidence above as a second, independently-confirmed
instance of the same gate-reliability class (see `OPEN-FINDINGS.md` `24CODE-P63`'s updated
disposition). Left OPEN for a round that opens on a verifiably idle box.

## Ledger and CONTRACT updates

`gates/code/CONTRACT.md` gained one entry recording r87's retroactive work and one recording this
round's verification/closure (see the file — committed `e69716e5b`). `OPEN-FINDINGS.md` rows for
`24CODE-P62` and `24CODE-P66` closed; `24CODE-P63`'s disposition cell gained the fold-in paragraph.
These edits landed inside the operator hand's own concurrent commit (`ce043863c`) because this tree's
working directory is shared live with the hand's own session — confirmed by diff that the content is
exactly what this round wrote, with the hand's own `24CODE-P67` filing alongside it, untouched.

## Verbatim integrity checks, run after this round's own commit

```
$ sh scripts/citations.sh --check   → violations=0
$ sh scripts/lineage.sh --check     → violations=0
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  → ok
$ just tripwire                     → deterministic subset GREEN
$ sh scripts/mutants.sh --exam-residue → clean (exit 0, no output)
```

No full `--apply-live`/`--apply-all` sweep run this round — every mutant above verified individually
via `--apply`, per the ADDENDUM's standing rule that the full sweep is the operator hand's alone.

## What the builder was right about

`REPORT-CODE-b85.md` correctly declined to invent work when it found nothing gated and unblocked —
exactly the right call given r87's gates/mutants were still unverified and RUN-4's state (at the
moment b85 checked) genuinely did still show as in-flight. Its "no new work" conclusion was itself
sound reasoning from what it could see; only the underlying fact (RUN-4's end time) had moved in the
few minutes since.

## This round's own error, named

None caught this round beyond the initial citations.sh transient (resolved itself once the hand's
concurrent commit finished landing — not this round's own mistake, but worth naming: a `--check` run
mid-write by another session can read a torn state and should not be treated as a real violation
without a second look).

## HOLES carried forward

- **`24CODE-P65`** — builder fix for `check.go`'s unittest extraction (scan for `^\w+(Error|Exception):`
  from the end, per the finding's own shape-of-the-fix). Gate already RED and waiting.
- **`24CODE-P63`** — `G-CODEaz`'s own GPU-contention-vs-non-determinism question is still unmeasured
  since b78 (`553922b5e`). Needs a round that opens on a verifiably idle box.
- **`24CODE-P67`** (new, filed by the hand) — main-tree scoped (`services/inference` artefact binding
  vs. Ollama ≥0.40 manifest shape); this tree's reviewer may gate the `GET /v1/code` diagnosability half
  only, and only after P65/P63 — not this round's work.
