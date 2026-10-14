# REPORT-CODE-b70 (surface/code) — build `G-CEVAL-g` to green

**Tree:** `surface/code`. **Phase:** builder, round 70. **Starting point:** `1b7c996ab` (REVIEWER r71,
gated `G-CEVAL-g` RED for the correct reason, `G-CEVAL-h` measured GREEN as a control, `D-C11` items
(2)/(3) both done).

## 1. What I built

`G-CEVAL-g` (`24CODE-P50`/`D-C11` item 2) in `eval/code_bakeoff.py` only — `gates/code-eval/` untouched,
per the rule that a builder never writes gates.

- **Unconditional close.** Tracked a new `workspace_opened` flag, set `True` the moment the
  `/v1/code/workspace` POST itself succeeds (200/201) — independent of what happens to the task
  afterward. At the end of `run_one_task`, the close call now fires whenever `workspace_opened` is
  true (previously it fired only `if session_id`, which stayed unset on any task whose own terminal
  `result` never arrived — the exact run-2 shape). The close prefers the session id the terminal
  `result` named when one arrived; otherwise it re-reads the currently open session from
  `GET /v1/code`'s own `session` field (CONTRACT.md §1's own wording) before posting `/v1/code/close`.
- **`status`/`detail` on every row.** Added `call_status`/`call_detail` tracked alongside `terminal`
  at each decision point: the §0 model-mismatch refusal (status 0, synthesized detail), the workspace
  POST refusal (its own HTTP status + body), the task POST refusal (same), and inside the SSE loop —
  timeout (200 + the synthesized "exceeded Ns task timeout"), the SSE `error` event's own message,
  "stream ended with no result event" (a case that previously left `detail` with nothing to say),
  and the clean `answered` path (`200`, `""`). Added `refusal_detail()`, a small helper that takes
  whatever `http_json` already decoded (a parsed dict for a non-stream call, or now decoded text for
  a streamed call's `HTTPError` branch, see below) and returns its first 300 bytes per CONTRACT.md §2.
- **`http_json`'s stream+`HTTPError` branch.** Before this round it discarded the refused task POST's
  response body entirely (`return e.code, None`) — nothing called it when `task_status != 200`, so
  this was dead weight until `detail` needed to read it. Changed to read and decode the body as text,
  same as the non-stream branch already did, so a refused task POST's `detail` is not empty.
- **The belt-and-suspenders retry CONTRACT.md §1 names** (named a HOLE there, not gated): if the
  workspace POST comes back 422 with no named `refusal` code — the one shape unique to
  `errCodeSessionMismatch` (`cmd/scd/code.go`; every other workspace refusal carries a named code or a
  different status) — the driver re-reads the currently open session via `GET /v1/code` and retries
  once with `supersedes` naming it, rather than failing the row outright. Built because CONTRACT.md §1
  states it in the present tense as what the driver now does; it is unreachable through this driver's
  own normal flow once the close above is unconditional, exactly as the CONTRACT's own HOLE says, so
  no gate exercises it and none was expected to.

## 2. Verification

```
python3 -c "import ast; ast.parse(open('eval/code_bakeoff.py').read())"        # syntax OK
CGO_ENABLED=1 go build ./...                                                   # clean
sh scripts/citations.sh --check                                               # violations=0
sh scripts/lineage.sh --check                                                 # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/            # ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/code/... ./gates/code-eval/... # both ok
just tripwire                                                                  # GREEN, deterministic subset
```

`just tripwire`'s first run this round FAILED on the commit hook's own invocation, on
`TestG_L23j_SECustodyNeverSilentlyDowngrades`'s control leg: `scd` without `-se-custody` could not
provision (`BOOT SWEEP left a RAM-backed mission scratch device attached... another appliance process
may be alive and serving off it`, `hdiutil` `Resource busy`). Same already-named, already-understood
transient shared-machine scratch-device contention as `REVIEW-CODE-r55.md` §6, `REVIEW-CODE-r36.md`,
`REVIEW-CODE-r6.md`, `REVIEW-CODE-r21.md`, and `REPORT-CODE-b69.md`'s own round — not a regression in
this unit, and per `ops/conductor/ADDENDUM.md` §0 I did not touch, inspect, or stop any other process.
Re-ran with no other change: GREEN.

`G-CEVAL-g` (`TestGCevalG_ErroredTaskIsClosedBeforeTheNextWorkspacePOST`) is green: the follow-up task
after the watchdog-timed-out one now shows `terminal=="answered"` instead of `"refused"`, and both rows
carry non-nil `status`/`detail` matching the gate's own schema checks. `G-CEVAL-h` (already-green
control from r71) and every pre-existing `gates/code-eval` test stayed green. `gates/code/...` is
untouched and stayed green (no `cmd/`, `services/`, `api/`, `core/` file was touched this round, so no
`mutants.sh --verify-applies gates/code` sweep applies here per `ops/conductor/ADDENDUM.md` §0).

## 3. My own errors, named

None caught. One judgment call worth stating: the CONTRACT's §1 belt-and-suspenders retry is described
in the present tense as already-built behavior, even though §5 explicitly calls it an ungated HOLE. I
built it (it is a few lines, and the CONTRACT states it as fact rather than as a future TODO), but it
has no test coverage of its own by the CONTRACT's own design — if that reading is wrong, it's a cheap
revert.

## 4. Next actionable work

- `24CODE-P51`/`D-C10`: `G-CODEax`'s `data: null` subtest + mutant — still reviewer-first (unwritten),
  per the ADDENDUM's own stated order ("D-C11 (2)+(3), then P51"), now that D-C11 (2)/(3) are both done
  and this round built (2)'s gate.
- The hand's re-sweep + run-3, after `24CODE-P51` lands, per the ADDENDUM's own order.
