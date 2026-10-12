# REPORT-CODE-b17 — `24CODE-P11`: `G-CODEp`'s fixture pause lever built; one gate bug found, not fixed

**Tree:** `surface/code`. **Phase:** builder, round 17. **Starting point:** `1d7851242` (r18) at
`HEAD`. `REVIEW-CODE-r18.md` gated `G-CODEp` (C9, C11, C13, `24CODE-P11`) RED against the real
(unfixed) fixture and named the exact lever: `cmd/scd/code_gate.go`'s `codeScriptedProvider`/
`codeScriptedModel` gain a pause, gate-build-only, so `cmd/scd/code.go` stays untouched.

## What was built

**`cmd/scd/code_gate.go`** only (`f9176828b`):

1. `codeScriptedModel` gained a `runDir string` field, and `codeScriptedProvider` a matching one,
   threaded from `wireCode()`'s existing `s.runDir`.
2. `Turn` now recognizes the paused task on its first turn. The match is NOT exact equality against
   `codePauseMarker` — `streamTask` (`cmd/scd/code.go:789`) hands `loop.Run` the prompt text
   concatenated ahead of the task (`e.prompt.Text+"\n\nTask: "+task`), so `transcript[0].Content` is
   matched on its trailing `"Task: "+codePauseMarker` instead. (First attempt used exact equality and
   measured RED for the wrong reason — the sentinel never appeared because the match never fired, not
   because the pause logic was wrong; fixed before committing, see "Measured" below for both runs.)
3. `pausedTurn` writes the first sentinel (`code-gate-paused`) under `runDir`, then polls every 50ms
   for the second (`code-gate-resume`) up to `codePauseBound` (10s, matching the test harness's own
   `codePauseBound`/`waitForPauseSentinel` bound). Resumed in time: returns `agent.Step{Final:
   "CODE_GATE_RESUMED"}` — an ordinary Final, so whatever happened to the session while it waited
   (closed, replaced) is `streamTask`'s own existing `e.session == session` re-check to catch, not
   this model's concern. Not resumed in time: returns an error, so `loop.Run` reports a bounded,
   honest incomplete turn (C11) through the SAME path an ordinary `maxSteps`-exhaustion would use —
   no new error-handling branch in `code.go`.

No other file touched. `cmd/scd/code.go`, `services/codeagent/*`, `docs/*` all unchanged.

## Measured

```
CGO_ENABLED=1 go build ./...                                                                clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
gofmt -l cmd/scd/code_gate.go                                                                clean

# First pass (exact-equality match, pre-commit) — still RED, all four GCODEp subtests, for the
# WRONG reason (sentinel never appears — the match never fires since transcript[0].Content carries
# the prompt ahead of the marker):
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  -> 23 pre-existing subtests PASS, no rot
  -> all 4 GCODEp_* subtests FAIL: "sentinel ... never appeared within 10s"

# Fixed the match to HasSuffix, committed (f9176828b), re-ran against the git-clone fixture binary
# bootFixtureBinary builds (gates/code/g_code_test.go:1105 clones HEAD, not the working tree — the
# first re-run above the commit measured the STALE pre-commit binary, not this fix):
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  -> 23 pre-existing subtests PASS, no rot
  -> GCODEp_new_workspace_while_paused_discards_the_result:       PASS (0.10s)
  -> GCODEp_resumed_cleanly_serves_and_records_the_result:        PASS (0.05s)
  -> GCODEp_unresumed_pause_fails_its_turn_honestly:               PASS (10.02s)
  -> GCODEp_close_while_paused_discards_the_result:                FAIL — see "Gate bug found" below

CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/... ./gates/L3.9/...                 ok, ok
sh scripts/citations.sh --check                                                             violations=0 (cited=408 resolving=403)
sh scripts/lineage.sh --check                                                               violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                          ok
just tripwire (foreground, to completion)                                                   deterministic subset GREEN
```

## Gate bug found, not fixed (this role never writes `gates/**`)

`GCODEp_close_while_paused_discards_the_result` (`gates/code/g_code_test.go:600-603`) asserts:

```go
closeOut := postJSON(t, base, "/v1/code/close", token, `{}`)
if closeOut.status != 200 {
	t.Fatalf("G-CODEp FAILED: POST /v1/code/close returned %d, want 200 (body: %s).", ...)
}
```

The real handler (`cmd/scd/code.go:386`, `handleCodeClose`) answers `w.WriteHeader(http.StatusNoContent)`
— **204**, not 200 — and `docs/07-APP-API.md:164` freezes exactly that: `` `POST /v1/code/close` | end
the session and remove its mirror (C13). Request `{session}` | `204`. `` This status code is not new or
disputed; it is the one every other close call in this file already produces (the only reason no other
subtest tripped on it is that no other subtest checks `/v1/code/close`'s status — the cleanup call at
line 711 discards both return values). The three sibling `GCODEp_*` subtests that don't check a close
status (new-workspace-supersede, the clean-resume control, the unresumed-timeout honest-incomplete case)
all PASS, which is the clean signal that the pause/supersede/discard mechanism itself (the thing `H-code-f`
and this gate exist to prove) is correct — this is a one-line assertion bug in the gate's own authoring,
not a product defect.

Per this role's own rule ("if a gate is wrong: say so with the argument, in your report, and stop; never
fix a reviewer bug yourself"), `gates/code/g_code_test.go` is untouched. The fix is a one-character literal
change, `200` → `204`, at line 602 (and its message string).

## `H-code-f` / `24CODE-P4` — status

Still OPEN. Per `REVIEW-CODE-r18.md`'s own stated order, authoring the gate did not discharge it, and
building this round's fixture lever does not either — discharge is on `G-CODEp`'s ACCEPTANCE (the
reviewer's mutant pass), which cannot run while one of the four subtests is red on a gate-authoring bug
unrelated to the product. Once the `200`→`204` correction lands, I expect (not asserted, since it is
not this round's measurement) all four `GCODEp_*` subtests to pass against this round's `code_gate.go` —
the mechanism each of the other three already exercises is identical.

## HOLES

- None new. The holes `REPORT-CODE-b16.md`/`TODO-L3.9.md` carried (the `applianceAppRoot` run-dir
  string-comparison vs. identity check; `applianceStoreRoot()`'s non-fatal omission path) are
  unaffected by this round — this round touched only the pause lever.

## Not mine to do this round

- Fixing `gates/code/g_code_test.go:602`'s `200`→`204` — reviewer-owned file, named above.
- The `G-CODEp` mutant pass — reviewer instrument, blocked on the correction above.
- `24CODE-P3` items (3) and (6), `24CODE-P9` — unchanged, carried from r18's "Next actionable work".

## Commits

- `f9176828b` — `cmd/scd/code_gate.go`: `codeScriptedModel`/`codeScriptedProvider` gain the
  `runDir`-threaded pause lever (`G-CODEp`'s fixture side).
