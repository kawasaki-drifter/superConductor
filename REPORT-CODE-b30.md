# REPORT-CODE-b30 — `24CODE-P17`'s record lever built: `G-CODEaa`/`G-CODEab`/`G-CODEac` green

**Tree:** `surface/code`. **Phase:** builder, round 30. **Starting point:** `8cdeb0695` (REVIEWER r31,
`G-CODEaa`/`G-CODEab`/`G-CODEac` gated RED against `24CODE-P17`'s record-lever ruling, D-9) at `HEAD`.

## 1. What I built

Per `REVIEW-CODE-r31.md` §5 (next actionable work), in order:

1. **D-9's record-lever wrapper.** `codeEngine` (`cmd/scd/code.go`) gains a `record recordFunc`
   field — the same seam `readWorkspaceFile` already is for D-4 — so `apply`/`revert`/`streamTask`
   and `recordCodeAct` read it via `e.record` instead of taking a `recordFunc` parameter per call.
   `handleCodeApply`/`handleCodeRevert`/`handleCodeTask` no longer pass `s.recordEnvelope` at the
   call site. `code_prod.go` (LIVE, `//go:build !gate`) sets `record: s.recordEnvelope` directly —
   unchanged behavior, just moved from a per-call argument to a constructed field. `code_gate.go`
   (`//go:build gate`) adds `codeGateRecordFunc(runDir, real recordFunc) recordFunc`, the third lever
   in D-4's own family: while `code-gate-record-arm-fail` is present it returns an error immediately,
   appending nothing; else while `code-gate-record-arm-pause` is present it writes
   `code-gate-record-paused` and waits (bounded 10s, failing on expiry) for `code-gate-record-resume`
   before calling `real`; with neither sentinel it calls `real` unwrapped — indistinguishable from the
   LIVE field's own value. Wired into `s.codeAgent.record` as `codeGateRecordFunc(s.runDir,
   s.recordEnvelope)`.
2. **`streamTask`'s re-check-to-record lock span (ruling 1, `H-code-k`).** The `superseded` re-check
   and the `e.record(ctx, env)` call now move under `e.actMu` — the same lock `openWorkspace` and
   `closeSession` already take (D-6) — acquired just before the re-check and released right after the
   record call answers (success or failure), so neither a workspace reopen nor a close can complete in
   the window between "not superseded" being observed and the append actually landing.
3. **`apply`'s undo-on-fail (ruling 2a, `H-code-l`).** If `recordCodeAct` fails after a real write,
   `apply` now deletes the just-inserted `e.applies[applyID]` entry and calls `codeagent.Revert(ws,
   rec)` — the exact inverse `codeagent.Apply` already hands back, so the "pre-call bytes, verified
   tamper-free" restore is the same machinery `/v1/code/revert` itself uses, not a hand-rolled
   duplicate. Returns the record error (wrapping an undo error too, if that also fails) before
   `e.reg.Invoke("apply", ...)` is ever reached, so a failed append never marks the capability
   exercised.
4. **`revert`'s undo-on-fail (ruling 2b, `H-code-l`).** If `recordCodeAct` fails after `revert` has
   already restored the pre-apply bytes and dropped `e.applies[applyID]`, it now writes the applied
   bytes (`capp.after`/`capp.afterExisted`, captured by the original apply) back to each path — or
   removes the path if the apply never wrote one there — and re-inserts `e.applies[applyID] = capp`,
   so the identical `apply_id` is still revertable once the fail lever clears. `ws.Resolve` is reused
   for the target path, `os.WriteFile`/`os.Remove` do the write — the same "this wiring layer owns its
   own before/after bookkeeping" discipline the surrounding code already uses for digest capture,
   since `codeagent.ApplyRecord`'s own `before`/`after` fields are unexported.
5. **Ruling 3, `H-code-b` (the task route's fault-injection lever).** No logic change needed —
   `streamTask`'s existing error-path-before-mark ordering (error event, never a `result`; capability
   not marked) was already correct, as `gates/code/CONTRACT.md`'s own H-code-b note anticipated; it
   only needed D-9's lever to actually be able to fail the call, which step 1 supplies.

## 2. Verified green

```
CGO_ENABLED=1 go build ./...                                                               clean
CGO_ENABLED=1 go build -tags "gate livegate" ./cmd/scd/...                                  clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                                 clean
```

Gate run, foreground, against the committed clone (`git clone` + `just run` with `SCD_BUILD_TAGS=gate`
— this is why the first in-place run before committing still showed RED: the harness clones from
`HEAD`, not the working tree; committed, then re-ran):

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
```

Run twice, foreground, to completion (32.62s, 32.46s): **all 39 subtests PASS**, both runs — the three
new ones included:

- `GCODEaa_task_record_blocks_a_concurrent_workspace_reopen` / `GCODEaa_task_record_blocks_close` —
  pass; the superseding call blocks until the paused task's record append resumes and lands (record
  grows by exactly 1), then completes.
- `GCODEab_apply_undoes_on_failed_record` / `GCODEab_revert_undoes_on_failed_record` — pass; the
  failed apply leaves the folder at its pre-call bytes with `/v1/status`'s `apply` unchanged, a
  retry with the lever cleared mints a usable `apply_id`; the failed revert leaves the folder at the
  applied bytes (not the pre-apply bytes), a retry of the SAME `apply_id` then succeeds and restores.
- `GCODEac_task_record_fail_ends_in_error_never_result` — pass; exactly one `error`, zero `result`,
  `/v1/status`'s `code` and the record both unchanged; a retry with the lever cleared serves one
  `result`.

No rot: all 34 pre-existing subtests still pass both runs.

Full integrity set, this round:

```
sh scripts/citations.sh --check                                     violations=0 (cited=419 resolving=414)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                             deterministic subset GREEN
```

`just tripwire`'s one non-green line is the pre-existing `seal-fails-closed EPHEMERAL twins`
hardware-screen-lock caveat (`L2.3`, unrelated unit, unrelated tree-scope) every recent round already
carries — not a regression from this round.

## 3. Commits

- `1db5a3f5a` — `cmd/scd/code.go`, `cmd/scd/code_gate.go`, `cmd/scd/code_prod.go` (the four items
  above). Staged by explicit path, not `git add -A`.

## 4. What I did not do, and why

Did not run `scripts/mutants.sh` — per the addendum (§0), this tree's reviewer no longer runs the
full-unit `--apply-live` sweep, and the per-mutant `--apply` verification is reviewer acceptance work
once mutants exist for `G-CODEaa`/`G-CODEab`/`G-CODEac` (none do yet; this round built the
implementation the gate drives, not the mutants against it — same order every prior unit in this file
follows).

Did not touch `OPEN-FINDINGS.md`'s `24CODE-P17` Status cell — the reviewer owns that row's status
transitions (ledger convention this file already follows); this report names what was built so the
reviewer's next round can cite it directly.

## 5. Next actionable work

Reviewer: the acceptance mutant pass for `G-CODEaa`/`G-CODEab`/`G-CODEac` — individually verified in
the foreground, same discipline the addendum names for this tree. Per `24CODE-P17`'s own text, once
accepted: run `24CODE-P3` item 7 (the `gates/code` mutant pass and the LIVE full-bait mutant), declare
L3.9 ready, and start `Q-L5.8`'s wire-half exam.

## HOLES

None newly found this round. `gates/code/CONTRACT.md`'s own "What `G-CODEaa`/`G-CODEab`/`G-CODEac`
cannot see" note (an earlier pause point inside the same function, before the record call) is the
reviewer's own scope-limit record, not something this round's implementation could close — the undo
logic built here only runs at the record call's own boundary, same as the gates that drive it.
Carried unchanged from `REPORT-CODE-b29.md`: `24CODE-P19`'s and `24CODE-P20`'s items (reviewer-first /
rails, not this lane's).
