# REPORT-CODE-b35 — `24CODE-P28`: `openWorkspace`/`closeSession`/zeroize WAIT for a jailed check

**Tree:** `surface/code`. **Starting point:** `298a80e9e` (REVIEWER r36 — `G-CODEaf` mutant-accepted,
`G-CODEag` gated RED). **Commit:** `81c5ac535`.

## What I built

`REVIEW-CODE-r36.md` §2/§6 named the exact gap and the exact next step for `24CODE-P28`'s own ruling
on `D-C2`: a task's own `run_check` tool call is a jailed, mirror-writing subprocess exactly like an
operator-direct check, but refusing it would reopen `G-CODEp` (close/a new workspace must SUCCEED
while a task sits paused). The ruling's answer is WAIT, not refuse or proceed.

1. **`codeEngine` gains four new fields** (`cmd/scd/code.go`): `checkDone` (operator-direct check's own
   done-channel sibling to `checkRunning`), `taskCheckRunning`/`taskCheckDone` (true, with a fresh
   channel, only around the REAL sandboxed subprocess a task's own `run_check` tool call drives — not
   the whole task turn, which `taskRunning` already covers), and `endingDone` (non-nil for exactly as
   long as a closer is between marking the session ending and finishing its own teardown).

2. **`runTaskCheck`** (new method) wraps the task's own `run_check` dispatch (`wrapCodeToolsForCheckID`
   now routes through it instead of calling `inner.Invoke` directly): refuses immediately, before ever
   calling the real handler, if the session it captured has already been superseded; otherwise marks
   `taskCheckRunning`, runs the real check, clears the flag, and — if a closer is mid-ending — blocks
   until that closer's own teardown has fully landed (bounded by the jail's wall limit) before
   returning control to the agent loop. That hand-off is what makes the "no new jailed run once ending
   has begun" property hold for a SECOND call from the same task: by the time it is attempted, the
   first call's own wait has already resolved, so the session has already been torn down and the
   supersession check at the top refuses it before it ever reaches the sandbox.

3. **`openWorkspace`/`closeSession`** keep refusing outright on `checkRunning` (operator-direct,
   `G-CODEaf`, frozen — not touched). New: if `taskCheckRunning`, they mark ending, release `actMu`
   while waiting (the named hazard — the finishing jail's own `runTaskCheck` needs `actMu` to clear its
   flag, so holding it here would deadlock), wait bounded by the jail's wall limit, then re-acquire
   `actMu` and proceed exactly as before.

4. **`endSessionForZeroize`** (new method, `cmd/scd/code.go`) replaces the zeroize shred path's call to
   `closeSession()` (`cmd/scd/main.go`'s `shredEffect`): the same wait property, but extended to an
   OPERATOR-DIRECT check too (`checkRunning`) — zeroize cannot answer the ordinary route's refusal, it
   must complete regardless, so it waits for whichever of the two is in flight, then tears the session
   down the same way. No error returned: nothing is left to report once the root is shredded wholesale
   either way.

5. **`code_gate.go`** gains `codeADTaskCheckMarker`/`codeADTaskDoubleCheckMarker` (matching
   `gates/code/g_code_test.go`'s own copy by string value, two separate packages) and the two new
   branches in `codeScriptedModel.Turn`: the single marker issues one `run_check` against
   `ad_pause_check.py` then finalizes on resume; the double marker resumes into a SECOND, ordinary
   `run_check` against `a.py` before finalizing.

## Measured

```
CGO_ENABLED=1 go build ./...                                                                  clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...  clean
gofmt -l cmd/scd/code.go cmd/scd/code_gate.go cmd/scd/main.go                                 clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...     PASS, 44/44 subtests, 47.79s
  -- all three new GCODEag subtests PASS:
     GCODEag_task_check_in_flight_close_waits_for_the_jail (5.70s)
     GCODEag_task_check_in_flight_workspace_switch_waits_for_the_jail (5.07s)
     GCODEag_ending_refuses_a_new_jailed_run_started_after_the_first_exits (1.07s)
  -- no rot: all 41 pre-existing subtests PASS, incl. GCODEaf's own frozen refusal and GCODEp's frozen
     discard-while-paused pair
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...  PASS, 18.29s
  -- TestCodeZeroize (G-CODEae) still PASSES, no rot
  -- TestGCodeagZeroize/GCODEag_zeroize_waits_for_an_operator_check_in_flight PASS (5.23s)
  -- TestGCodeagZeroize/GCODEag_zeroize_waits_for_a_task_check_in_flight PASS (5.10s)
sh scripts/citations.sh --check                                                               violations=0 (cited=425, resolving=420)
sh scripts/lineage.sh --check                                                                 violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                             ok
just tripwire (foreground, to completion)                                                     deterministic subset GREEN
```

Committed BEFORE running any of the above, per `REPORT-CODE-b34.md`'s own methodology note
(`TestCode`'s `bootFixtureBinary` clones committed `HEAD`, so an uncommitted fix is invisible to it).

## Design note: why the ending/superseded hand-off, not just a flag check

The three close/workspace-switch subtests and the two zeroize subtests all hinge on a single
synchronization property that is easy to get subtly wrong: once the task's own in-flight `run_check`
exits and a closer is waiting on it, BOTH the closer's own teardown and the task's own continuation
(the agent loop's next `model.Turn`, or `streamTask`'s terminal superseded re-check) become unblocked
by the exact same event. Without an explicit hand-off, which one runs first is a genuine goroutine
race, and the double-check subtest specifically depends on the session already being torn down by the
time the SECOND `run_check` is attempted. `runTaskCheck` resolves this by blocking on `endingDone`
itself (not just checking a flag) after its own `invoke` returns and before returning control upward —
so by construction, the closer's teardown has always already landed by the time the task does anything
next. This is why the ending flag/channel is never consulted a second time at the top of `runTaskCheck`
for a "still ending" case: by the time a second call could even reach that check, ending has already
finished, and the ordinary session-identity (superseded) comparison is what actually refuses it.

## HOLES

- **The reviewer's own three named mutants are not written here** — `gates/code/CONTRACT.md`'s
  `G-CODEag` entry names them ("skip the wait in `closeSession`", "skip it on the zeroize path", "let a
  `run_check` start after the session is marked ending") but mutant authorship is reviewer-owned per
  `gates/` discipline. All three subtests and both zeroize subtests are green against the real,
  now-fixed handler; the mutant pass is the reviewer's next step, per `REVIEW-CODE-r36.md` §6.
- **A genuinely concurrent SECOND ending call** (e.g. two `/v1/code/close` requests arriving while the
  first is still in its wait window) is not exercised by any subtest and not specially handled beyond
  what `actMu`'s ordinary serialization already gives once each call reaches its own `actMu.Lock()` —
  not a new gap this round introduced (the pre-existing code had no finer-grained handling either), but
  worth naming since the wait window now briefly releases `actMu`, which it never used to do.
- **`endSessionForZeroize`'s two sequential waits** (operator-check, then task-check) are structured as
  two independent bounded `select`s rather than one combined wait, since `checkRunning` and
  `taskCheckRunning` are mutually exclusive by construction (the same reasoning the existing
  `checkRunning`/`taskRunning` exclusion documents) — at most one of the two `if` bodies actually blocks
  in practice, the other is a no-op immediately. Named so a future round does not mistake the two
  `select`s for an attempt at true concurrency.

## Next actionable work

Reviewer: author `G-CODEag`'s three acceptance mutants against this round's fix (per `gates/code/CONTRACT.md`'s
own named list) and verify each RED individually in the foreground, per `ops/conductor/ADDENDUM.md` §0.
Once accepted, `24CODE-P28` closes and, per the operator's own ruling text, "the exclusion table is then
complete."
