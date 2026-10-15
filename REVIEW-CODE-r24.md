# REVIEW-CODE-r24 — gate `24CODE-P14` (`G-CODEt`) and `24CODE-P3` item 6 (`G-CODEu`), per `24CODE-P15`

**Tree:** `surface/code`. **Phase:** reviewer, round 24. **Starting point:** `8d17aa673` (the operator's
own hand filing `24CODE-P15`) at `HEAD`, dirty only with the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`b21` found no gated reviewer-lane work (`REPORT-CODE-b21.md`): `24CODE-P14` and `24CODE-P3` item 6 both
sat ungated, each needing a decision `r23` had explicitly declined to make unilaterally. Between `b21` and
this round, the operator's own session hand filed `24CODE-P15` (`8d17aa673`), ruling BOTH of `r23`'s
named options directly — this is not a D-item requiring a fresh adjudicator pass; it is already the
operator's word, and `24CODE-P15`'s own text states the standing order verbatim: "reviewer gates `G-CODEt`
and the item-6 gate RED, builder builds both, mutant pass. Then `24CODE-P14` and `24CODE-P3` item 6
close." Phase C/§4 of the role prompt: GATE THE NEXT UNIT (here, the next ruled sub-item of an already-open
HIGH row) — authored against the real, unmodified `cmd/scd/code.go`/`code_gate.go`, without reading past
what prior rounds already read, per `gates/README.md`.

## 2. `D-4` + `G-CODEt` — the revert-supersession lever (`24CODE-P14`, ruling 1)

Froze a new `codeEngine` composition field, `readWorkspaceFile func(string) ([]byte, error)` — the
function `apply`'s capture-after-write read (`cmd/scd/code.go:636`) and `revert`'s staleness read
(`cmd/scd/code.go:703`) must call instead of `os.ReadFile` directly, defaulting to `os.ReadFile` in the
LIVE composition and wrapped in the `//go:build gate` composition by a pause lever armed by a sentinel
file under the run dir (`code-gate-read-arm`/`-paused`/`-resume`, bounded 10s) — same discipline
`G-CODEp`'s own model-turn pause already established as acceptable for this role, applied to a different
seam (one specific file read, not the agent loop).

`G-CODEt`'s one new `TestCode` subtest runs three scenarios: a control (paused revert, resumed with no
competing actor, must behave ordinarily); branch (a) (a different folder B's registration answers before
the revert resumes — the revert must then refuse, and folder A's file must still hold the bytes `apply`
wrote); branch (b) (the registration does not answer within 3s — the fix makes it wait for the in-flight
revert instead — the revert must then complete and the registration must follow). Either fix shape passes;
neither is assumed.

## 3. `D-5` + `G-CODEu` — `refs[]`/`check_id` carry real values (`24CODE-P3` item 6, ruling 2)

Froze the shape: for each `read` tool call that returns content, one `refs[]` entry
`{path, line_start:1, line_end:<the file's own line count>, digest:<sha-256 hex of the exact bytes read>}`;
`checks[].check_id` carries the allow-listed id the dispatched `run_check` call actually ran, never `""`.
Named a FOURTH fixture script variant (`CODE_GATE_REFS`: read `a.py`, `run_check` `python.syntax`, Final
`CODE_GATE_REFS_DONE`), the same orthogonal-marker convention `G-CODEp`'s `codePauseMarker` already
established — the frozen D-2 three-turn script is unchanged.

`G-CODEu`'s one new subtest drives `CODE_GATE_REFS` against a freshly seeded file, asserts the result's
single `refs` entry names that file with a digest this harness computes independently (not copied from
any product internals) and `checks[0].check_id == "python.syntax"`, and — reusing the ALREADY-CAPTURED
main task's result from the top of `TestCode`, no extra call — asserts that task's `refs` is empty (it
made no `read` call) and its `check_id` is the DIFFERENT value `"python.run"` it actually requested. The
two-task, two-different-check_id design is deliberate: a single hardcoded non-empty constant would pass a
gate that only checked "is `check_id` non-empty."

## 4. Verified RED against the real, unfixed handler

```
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                clean
CGO_ENABLED=1 go build ./...                                                clean
CGO_ENABLED=1 go test -tags "gate livegate" -run 'TestCode$' -v ./gates/code/...
  GCODEt_revert_never_writes_after_its_session_is_superseded   FAIL (10.03s)
    "sentinel .../code-gate-read-paused never appeared within 10s — readWorkspaceFile's gate-build
     wrapper does not exist yet" — correct starting RED: this gate cannot even reach its own race
     branches until D-4's lever is wired.
  GCODEu_refs_and_check_id_carry_real_values                   FAIL (0.05s)
    "a task that read exactly one file must produce exactly one ref, got 0: []" — the fixture does not
     recognize CODE_GATE_REFS yet AND result.Refs is never populated by any path regardless; both are
     the builder's to fix, same "builds both" shape 24CODE-P15 ruling 1 itself names for G-CODEt.
  all 29 pre-existing subtests PASS, no rot (including GCODEq's own sweep this run: 20/24 trials
  usable, 0 corruptions — unaffected by this amendment)
sh scripts/citations.sh --check                                            violations=0 (cited=412 resolving=407)
sh scripts/lineage.sh --check                                               violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/         ok
just tripwire (foreground, to completion)                                  deterministic subset GREEN
```

## 5. Commits

- `gates/code/CONTRACT.md` — Amendment round 8: `D-4` (the `readWorkspaceFile` field + gate-build pause
  lever), `G-CODEt`'s table row, `D-5` (the `refs`/`check_id` shape + `CODE_GATE_REFS` fixture variant),
  `G-CODEu`'s table row, a "What G-CODEt/G-CODEu CANNOT see" note (the 3s bound is measured not derived;
  dedup/64-cap is unexercised), and the Change-log entry above.
- `gates/code/g_code_test.go` — `wireCodeResult` gains `Refs`/`Checks` (new `wireRef`/`wireCheckSummary`
  types, decoded independently of `codeagent`'s own internal types, matching this file's existing
  `wireChangeSet` precedent); the read-pause sentinel helpers (`resetReadPauseSentinels`,
  `armReadPause`, `waitForReadPauseSentinel`, `writeReadResumeSentinel`); `applyOneEditAndGetApplyID`
  (shared setup); the two new subtests.
- This report. No `cmd/scd` file touched — both gates are authored against the CURRENT, unmodified
  handler, per `gates/README.md`.

## Next actionable work (named, not started this round)

- **Builder**: wire `readWorkspaceFile` into `codeEngine` (`code_prod.go`/`code_gate.go` compositions),
  reroute `apply`'s and `revert`'s two named `os.ReadFile` call sites through it, add `revert`'s own
  post-resume session recheck (or the supersession-waits-for-revert alternative — either passes
  `G-CODEt`), add `code_gate.go`'s fourth fixture script variant, and plumb `refs`/real `check_id` through
  `streamTask`'s `emit`/result assembly.
- **Reviewer, next round**: once green, the acceptance mutant pass — at minimum, revert the session
  recheck (`G-CODEt` reds), and stamp a wrong digest / emit an empty `check_id` (`G-CODEu` reds), per
  `24CODE-P15`'s own named mutant shapes.
