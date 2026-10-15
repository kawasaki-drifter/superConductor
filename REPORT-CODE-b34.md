# REPORT-CODE-b34 — `24CODE-P27`: `openWorkspace`/`closeSession` refuse `409 check-running`

**Tree:** `surface/code`. **Starting point:** `9232a115b` (REVIEWER r35 — `G-CODEae` accepted,
`24CODE-P27`/`G-CODEaf` gated RED). **Commit:** `4c34cee43`.

## What I built

`REVIEW-CODE-r35.md` §2/§5 named the exact gap and the exact next step: `cmd/scd/code.go`'s
`openWorkspace` and `closeSession` never consulted `e.checkRunning`, so a workspace switch or a close
could proceed while an operator-started check's real sandboxed subprocess was still writing directly
into the mirror the call was about to orphan or remove (`24CODE-P27`, `G-CODEaf`).

1. **`openWorkspace`** (`cmd/scd/code.go:561`): checks `e.checkRunning` immediately after acquiring
   `actMu`, before `e.mu` or any session mutation. Refuses `errCodeCheckRunning` if set.
2. **`closeSession`** (`cmd/scd/code.go:613`): same check, same place. Signature changes from
   `func (e *codeEngine) closeSession()` to `func (e *codeEngine) closeSession() error` so the HTTP
   route can see the refusal.
3. **`handleCodeWorkspace`/`handleCodeClose`**: both now check `errors.Is(err, errCodeCheckRunning)`
   and answer via the existing `writeCodeCheckRunningRefusal` (`409 {error, refusal:"check-running"}`),
   the same shape `handleCodeCheck`/`handleCodeApply`/`handleCodeRevert` already use.
4. **Scoped to `checkRunning` only, not `taskRunning`** — exactly as `G-CODEaf`'s own CONTRACT text and
   `D-C2` frame it: `G-CODEp`'s two frozen, already-accepted subtests require `close`/a new workspace to
   SUCCEED (discarding the superseded task's result safely) while a task sits paused, so widening the
   refusal to `taskRunning` would reopen an accepted gate — not this round's call to make.
5. **`main.go`'s zeroize `shredEffect`, deliberately untouched**: the call site
   `s.codeAgent.closeSession()` inside the zeroize shred closure stays a bare statement, discarding
   the new `error` return exactly as it discarded nothing before (Go permits this either way) — so
   zeroize keeps ending the session unconditionally. `checkRunning`/`taskRunning` are mutually
   exclusive by construction (`runCheck`/`streamTask` each refuse if the other is already set), so a
   check running at zeroize time means no task is paused, and the zeroize boot sweep shreds
   `codeRoot()` wholesale regardless of whether `closeSession` itself succeeded or refused.

## Measured

```
CGO_ENABLED=1 go build ./...                                                                 clean
CGO_ENABLED=1 go vet -tags "gate livegate" ./cmd/scd/... ./services/codeagent/... ./gates/code/...   clean
gofmt -l cmd/scd/code.go                                                                      clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...    PASS, 44/44 subtests, 35.57s
  -- GCODEaf_check_in_flight_refuses_workspace_switch_and_close: PASS (was the lone RED at r35's gate)
  -- no rot: every pre-existing subtest still PASS, incl. the two G-CODEp subtests this round's
     scoping decision depends on (close/new-workspace SUCCEED while a task is paused)
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$' -v ./gates/code/...  PASS, 4.30s
  -- confirms the closeSession() signature change (void -> error) did not disturb G-CODEae
sh scripts/citations.sh --check                                                              violations=0 (cited=425, resolving=420)
sh scripts/lineage.sh --check                                                                violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                            ok
just tripwire (foreground, to completion)                                                    deterministic subset GREEN
```

## A methodology note, named so it isn't rediscovered the hard way

`gates/code/g_code_test.go`'s `TestCode` boots its fixture via `bootFixtureBinary`, which does
`git clone --quiet --no-hardlinks <root> <clone>` then `just run` **inside the clone** — i.e. it tests
committed `HEAD`, never the dirty working tree. My first pass at this fix (checkRunning check added,
build/vet clean) still showed `GCODEaf` RED when run against the uncommitted edit — not because the fix
was wrong, but because the gate was exercising the last commit, not my working tree. Confirmed by adding
a temporary debug `fmt.Printf` inside `openWorkspace` that never printed, then finding the `git clone`
call. **Commit before trusting a `TestCode$`/`TestCodeZeroize$` result** — this is a sibling fact to
`REVIEW-CODE-r35.md`'s own "gates are committed before the implementation, by a process that could not
see it": the inverse also holds, a builder's own uncommitted fix is equally invisible to it.

## A concurrent-session observation, recorded, not acted on

Mid-round, `git status` showed `OPEN-FINDINGS.md`, `ops/conductor/CODE-TREE.md`,
`ops/conductor/DECISIONS-PENDING.md`, `ops/conductor/DECISIONS-LOG.md` and
`ops/conductor/DIGEST-20261012.md` modified on disk, uncommitted, with content I had not written —
a ruling on `D-C2` (NO, `taskRunning` stays out of scope — exactly this round's own reading) and a new
finding `24CODE-P28` (the broader "wait for the jailed process to exit" design for ending a session,
covering the task/zeroize legs `D-C2` left open). The `guard-bash.sh` post-hook independently restored
`DECISIONS-LOG.md` from `HEAD` once, flagging it as a file this role may not write — consistent with
some other, concurrently-running session (the operator's hand, per the content and style) editing the
same working tree live. I did not touch, stage, or build on any of those five files — only
`cmd/scd/code.go` is staged and committed this round, per the ADDENDUM's "stage only your own lane's
paths" rule. Their content is useful context (D-C2 is ruled, matching the scoping this round already
assumed; `24CODE-P28` is reviewer-first, ungated, not mine to build), but I'm reporting the race itself
rather than quietly relying on files that could still be mid-edit when read.

## Next actionable work

`24CODE-P28` (if the concurrent-session content holds once committed) asks for a materially different,
larger mechanism — ending a session (close, workspace switch, or zeroize) WAITS for any jailed process
of that session to exit before the mirror is removed or shredded, rather than refusing — covering the
task's own `run_check` tool call and the zeroize path, neither of which this round's `G-CODEaf` fix
touches. That is reviewer-first work (new gates, a heartbeat lever on `G-CODEad`'s fixture script) per
its own stated order; not mine to start until gated RED. If that finding is not yet committed/visible to
a future round, re-read `OPEN-FINDINGS.md` fresh rather than trusting this report's paraphrase of it.
