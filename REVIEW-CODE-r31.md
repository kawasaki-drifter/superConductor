# REVIEW-CODE-r31 — `24CODE-P17`'s record lever (D-9) gated RED: `G-CODEaa`/`G-CODEab`/`G-CODEac`; stale ledger status on `24CODE-P16`/`24CODE-P3` corrected

**Tree:** `surface/code`. **Phase:** reviewer — §4 GATE THE NEXT UNIT (an amendment to the already-shipped
`gates/code`, the same category every prior amendment in this file is). **Starting point:** `5a33b6df0`
(BUILDER b29, "no new builder-lane work, confirm green") at `HEAD`.

## 0. Which work this is

Per `ops/conductor/ADDENDUM.md` §0/§4, this tree's queue is `Q-L3.9` → `Q-L5.8` → `Q-CODE-EVAL`. Among
this tree's reviewer-lane OPEN findings, `24CODE-P17` is the only remaining HIGH that is actionable and
reviewer-lane-first: `24CODE-P19`'s row is the zeroize/session-close ruling (a separate seam), `24CODE-P20`
is rails (dual-hand gated, not this lane's), and `24CODE-P9`'s race half is already recorded as not
newly gateable within this tree's `Q-L3.9` authorization. `24CODE-P17`'s own text names the standing
order explicitly: "reviewer gates RED, builder builds the lever and the lock, mutant pass. This is the
last hardening row on L3.9." `REPORT-CODE-b29.md` (the newest builder report) independently named the
same thing under "Not mine to do this round": `24CODE-P17`, `24CODE-P19` both "reviewer-first, fully
ungated."

Before starting, I re-checked `REPORT-CODE-b29.md`'s own claim that `24CODE-P21`/`24CODE-P22`'s closure
"needs the operator's hand's full sweep over a commit at or after `3106d4566`" and that the newest sweep
(`ops/conductor/SWEEP-CODE-20261013-0113.md`, commit `e8f42b464`) "does not close them" — correct, that
sweep predates `G-CODEz`'s mutants entirely. But reading that same sweep file's own verbatim output
against `gates/code/CONTRACT.md`'s change-log surfaced something nobody had corrected: `24CODE-P16`'s
and `24CODE-P3` item 2's own `OPEN-FINDINGS.md` rows still read "gates authored... builder work next"
from round r26 (2026-10-12), even though `REPORT-CODE-b24.md` (D-6/D-7 green), `REVIEW-CODE-r27.md`
(mutants authored and individually verified), and `REVIEW-CODE-r28.md`/the sweep file itself (the full
`--apply-live` run, PASS, `g-codet`/`g-codev`/`g-codew`/`g-codex`/`g-codey` all RED) had already closed
that distance — three rounds ago. This is the identical "status cell never updated" shape this file's
own `24CODE-P13` already named (`24CODE-P10`'s row). Corrected both rows' Status cells this round,
citing the sweep file directly, before starting `24CODE-P17`'s own gate work — a HIGH row that reads as
still-open understates how close L3.9 actually is, which is the kind of overstatement-in-the-other-
direction this role's §0 exists to catch too.

## 1. What I did

Read `24CODE-P17`'s own ruling text in full, `gates/code/CONTRACT.md`'s rounds 9–11 (D-4, D-6, D-8,
`G-CODEt`/`v`/`w`/`x`/`y`/`z`, and `H-code-b`/`H-code-k`/`H-code-l`'s own exact wording), and
`cmd/scd/code.go`'s current `apply`/`revert`/`streamTask` — confirming directly against the source
(not assumed from the finding's own prose) that:
- `streamTask`'s `superseded := e.session != session` re-check (`e.mu`, briefly held) and its
  `record(ctx, env)` call are two separate steps with no lock spanning them — `actMu` is only held
  briefly at the top (the in-flight flag check-and-set, D-8) and again at the very end (the deferred
  clear), never across this middle window. `H-code-k`'s own gap is live, unchanged.
- `apply` writes the real diffed bytes (`codeagent.Apply`) and inserts into `e.applies` BEFORE
  attempting `recordCodeAct` — if that call fails, the function returns the error with NEITHER
  reversed: the folder keeps the diffed bytes, `e.applies` keeps the (now-orphaned) entry. `revert`
  restores the pre-apply bytes and deletes the `e.applies` entry BEFORE attempting its own
  `recordCodeAct` — if that fails, the file is already reverted and the entry already gone, so a
  retry with the same `apply_id` cannot even find it. Neither undoes anything on a failed append.
  `H-code-l`'s gap is live, unchanged.
- `streamTask`'s own record call (line ~1234) has no fault-injection lever at all today — `H-code-b`'s
  gap is live, unchanged.

Read `cmd/scd/code_gate.go` in full (D-4's existing `codeGateReadWorkspaceFile` wrapper and `G-CODEp`'s
`codeScriptedModel`/sentinel machinery) to confirm the exact shape a THIRD lever in the same family
would take — no new idiom, the same two/three-sentinel pattern — and `gates/code/g_code_test.go`'s
existing helper functions (`armReadPause`/`waitForReadPauseSentinel`/`writeReadResumeSentinel`,
`postJSONAsync`/`postSSEAsync`, `applyOneEditAndGetApplyID`/`setupCodeChangeSet`) to reuse rather than
re-derive the harness's own conventions.

Added to `gates/code/CONTRACT.md`: `## Amendment (round 12)`, `D-9` (the record lever: PAUSE xor FAIL,
restating `24CODE-P17`'s own ruling verbatim as the frozen seam — the same "restate the operator's own
mechanism, don't invent one" discipline every prior D-item in this file follows), three gate tables
(`G-CODEaa`/`G-CODEab`/`G-CODEac`), a verified-RED paragraph per gate, a naming note (continuing the
letter sequence past `z` as `aa`/`ab`/`ac`), a scope-limit note, and a Change-log row. Updated
`H-code-b`/`H-code-k`/`H-code-l`'s own entries in the Holes section: each now says "GATE AUTHORED round
12... not yet DISCHARGED" rather than leaving the stale round-9/10 text as the last word.

Added to `gates/code/g_code_test.go`: the D-9 sentinel constants/path helpers/arm/wait functions (same
section style as D-4's), and five new `TestCode` subtests:
- **`GCODEaa_task_record_blocks_a_concurrent_workspace_reopen`** / **`GCODEaa_task_record_blocks_close`**
  — a task's own record append paused via D-9; a concurrent `POST /v1/code/workspace` (first subtest)
  / `POST /v1/code/close` (second) must not answer inside a 3s bound; resuming lets the record append
  and serve exactly one `result` (the row count grows by exactly one), and only then does the
  superseding call complete.
- **`GCODEab_apply_undoes_on_failed_record`** / **`GCODEab_revert_undoes_on_failed_record`** — the
  record append FAILED via D-9; apply must answer an error with the folder undone to its pre-call
  bytes and `/v1/status`'s `apply` capability unchanged; revert must answer an error with the folder
  still holding the applied bytes (not the restored ones); in both, clearing the lever and retrying the
  identical call must then succeed ordinarily.
- **`GCODEac_task_record_fail_ends_in_error_never_result`** — the record append FAILED via D-9; the
  stream must end in exactly one `error`, never a `result`, with `/v1/status` and the record
  untouched; retrying with the lever cleared must then serve exactly one `result`.

## 2. Verified RED

```
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
```

Run twice, foreground, to completion (48.56s, 46.93s):

- `GCODEaa_task_record_blocks_a_concurrent_workspace_reopen` and `GCODEaa_task_record_blocks_close`
  **FAIL identically**, each at `waitForRecordPauseSentinel`'s own 10s bound — `code-gate-record-paused`
  never appears, because D-9's wrapper does not exist yet, so arming `code-gate-record-arm-pause` has
  no effect and the race assertion itself is never reached. The correct starting RED (`gates/README.md`),
  the same shape `G-CODEp`'s and `G-CODEt`'s own first authoring rounds recorded for their own,
  then-nonexistent levers.
- `GCODEab_apply_undoes_on_failed_record` and `GCODEab_revert_undoes_on_failed_record` **FAIL** at
  their own first assertion — with `code-gate-record-arm-fail` armed, both calls still answer `200`
  with a real write (apply: `{"apply_id":"d5448a59f36f21067f9c3265fc93693f","applied":["a.py"],
  "refused":[]}`), because the FAIL arm has no effect on an append that does not exist yet. An explicit
  behavioral mismatch, not a timeout — correct starting RED.
- `GCODEac_task_record_fail_ends_in_error_never_result` **FAILS** the same way — the stream still
  serves exactly one `result` with `code-gate-record-arm-fail` armed.
- All **34 pre-existing subtests PASS**, both runs — no rot. `go vet -tags "gate livegate"
  ./gates/code/...` clean.

I did not run `scripts/mutants.sh` — no mutants exist yet (nothing is built to mutate against D-9 or
these three gates; the same "mutants deferred to acceptance" rule every authoring round in this file
follows). The addendum's pre-flight check (`git status --porcelain -- gates cmd services api core
scripts superConductor`) is a precondition for `mutants.sh`, not for a plain `go test`, so it did not
gate this round's work; I ran it before every commit below regardless.

Also run, this round's full integrity set:

```
sh scripts/citations.sh --check                                     violations=0 (cited=419 resolving=414)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                             deterministic subset GREEN
```

`just tripwire`'s one non-green line (`seal-fails-closed EPHEMERAL twins`, UNREACHABLE-THIS-ROUND, "the
screen is LOCKED") is the pre-existing hardware-screen-lock caveat prior rounds already recorded —
unrelated unit (`L2.3`), unrelated tree-scope, not a regression from this round's work.

## 3. The builder's `## HOLES`

`REPORT-CODE-b29.md` recorded none newly this round ("Carried unchanged: the `TODO-L5.8.md` holes named
in prior rounds, and `24CODE-P20`'s commit-landing gap (rails, not this lane's to fix)") — both outside
this round's scope (L5.8 acceptance; a rails fix, dual-hand gated).

## 4. What I got right / wrong, named

- **Right, I think:** correcting `24CODE-P16`/`24CODE-P3` item 2's stale Status cells before starting
  new work, rather than leaving a three-round-old "builder work next" sitting underneath a sweep that
  already closed it. The addendum's own §3 calls a mechanical ledger check a separate D-item, not
  something this edit need wait for — but the row ITSELF being wrong is this lane's to fix on sight,
  the same precedent `24CODE-P13`'s own closure already set.
- **Right:** reusing D-4's exact sentinel-pair idiom for D-9 rather than inventing a fourth shape — the
  record lever needed no new mechanism, only the same PAUSE/FAIL split `G-CODEp`'s model-turn pause and
  D-4's read-pause already establish as this unit's own lever family.
- **Expect to be wrong, say so (nothing caught yet):** I have not yet seen this round's gates survive a
  mutant pass — that is next round's work, once the builder's lever/lock/undo land. The scope-limit note
  in `CONTRACT.md` ("What G-CODEaa/ab/ac cannot see") names the one thing I can already see this harness
  will not reach: an earlier pause point inside the SAME function than the record call itself.

## 5. Next actionable work

Builder, in order: (1) `cmd/scd/code_gate.go` gains D-9's record-lever wrapper (gate-build only, same
shape as `codeGateReadWorkspaceFile`); `codeEngine` gains a `record recordFunc` field set by this
wrapper under `//go:build gate` and by the real `recordEnvelope` under the LIVE composition, and
`handleCodeApply`/`handleCodeRevert`/`handleCodeTask` read it from `s.codeAgent.record` instead of
passing `s.recordEnvelope` directly, so the lever is reachable without a per-call parameter change.
(2) The shared lock extending `streamTask`'s re-check-to-record span (ruling 1, `H-code-k`) the same
way D-6 already extends `apply`/`revert`'s session-check-to-last-effect span. (3) The undo-on-fail
logic for `apply` (restore pre-call bytes, drop the orphaned `e.applies` entry) and `revert` (restore
the applied bytes, keep the `e.applies` entry) when their own `recordCodeAct` call fails (ruling 2,
`H-code-l`), and the parallel confirmation that `streamTask`'s existing error-path-before-mark ordering
(ruling 3, `H-code-b`) still holds once the lever is real.

Reviewer, once that lands: the acceptance mutant pass for `G-CODEaa`/`G-CODEab`/`G-CODEac`, individually
verified in the foreground per `ops/conductor/ADDENDUM.md` §0 (this tree's reviewer no longer runs the
full-unit `--apply-live` sweep). Per `24CODE-P17`'s own text, once this is accepted: "the reviewer runs
`24CODE-P3` item 7 (the `gates/code` mutant pass and the LIVE full-bait mutant), declares L3.9 ready,
and starts `Q-L5.8`'s wire-half exam."
