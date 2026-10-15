# AUDIT-FINDINGS-2026-10-13-CODE-closer-vs-closer-identity — PROVER PASS 12 (surface/code)

**Starting point:** `72cc4edf2` (`REVIEW-CODE-r47`) at HEAD. Last recorded prover pass on this tree:
pass 11 (`43d62ac5f`), which falsified `24CODE-P27`/`P28`'s closure via the two-mutex gap in
`runTaskCheck`, ruled and fixed as `24CODE-P32`/`P33` (`G-CODEah`, commit `c8b619d9b`, gated r45,
mutants individually verified r46). Per the ADDENDUM's own instruction, this pass's first job was to
falsify-by-execution that newly-accepted fix rather than take its green on trust.

## 1. What was falsified, and what was not

`G-CODEah`'s own claim — `runTaskCheck`'s supersede-check and its `taskCheckRunning` announcement are
now one atomic `actMu` span — was tested by direct inspection of the committed code
(`cmd/scd/code.go:1024-1052`) against the three mutants the ruling itself names (split the span;
announce after the pause; read the flag outside `actMu`). The code matches the ruling's own described
shape exactly: `e.actMu.Lock()`, nested `e.mu.Lock()`/`Unlock()` for the session read, then
`checkAnnouncePause()`, then the flag-set, then `e.actMu.Unlock()`, all before `invoke()` runs. **Not
falsified** — the narrow instant pass 11 measured is closed.

## 2. What this pass measured instead: a seam neither `G-CODEag` nor `G-CODEah` was ever asked about

Both gates' own fixtures drive exactly ONE "ending" actor at a time against the task-check mechanism
(close waits; OR workspace-switch waits; OR zeroize waits) — never two ending actors against EACH
OTHER. `closeSession()` and `openWorkspace()` are each individually correct in isolation. Probed
together (the prover charter's own instruction — "where two functions are each correct, probe them
together"): **neither carries any check that the session it is about to tear down or supersede is the
one its own caller's request pertains to**, and the wire route backing `closeSession()`
(`handleCodeClose`, `cmd/scd/code.go:573-584`) takes no body at all — there is no session identity on
the wire for this call to check even if the engine wanted to.

### 2a. Minimal reproduction — no task-check, no `endingDone`, no `checkRunning` involved at all

Disposable `cmd/scd/zz_prover12_probe2_test.go` (deleted before filing; `git status --porcelain --
cmd/scd services/codeagent gates` confirmed clean before and after): open a session on workspace A via
the real `openWorkspace`; then fire `closeSession()` and `openWorkspace(B)` concurrently, both as
literal, unmodified calls into the production engine, no fixture, no mocked locks. **300/300 trials**:
`openWorkspace(B)` returns `200`-equivalent success (root=B, a real session created, a real mirror on
disk) — and then `closeSession()`'s own later-landing, unconditional `if e.session != nil { close it }`
(`cmd/scd/code.go:706-711`) tears B's brand-new session down, with `closeErr == nil` the entire time.
`e.ws` is left pointing at B's root while `e.session` is nil (`closeSession` resets `session`/
`sessionID`/`applies` but never touches `e.ws`) — a divergent pair that happens to be harmless only
because every OTHER consumer (`status`, `apply`, `streamTask`) gates on `session != nil` before ever
reading `ws`; confirmed by reading `status()` (`cmd/scd/code.go:807-819`), `apply()`
(`cmd/scd/code.go:1276-1285`) and `streamTask` (`cmd/scd/code.go:1459-1467`) — all three check session
first. The 300/300 rate in this harness reflects this harness's own relative goroutine-launch timing,
named as an artefact of the test, not claimed as the real-world probability — see §3.

### 2b. Through the exact mechanism `G-CODEah` just hardened

A second disposable probe (`cmd/scd/zz_prover12_probe_test.go`, same deletion/clean-status discipline)
drove the SAME stomp through `runTaskCheck`'s own `taskCheckRunning`/`endingDone` path: open session A,
start a task-check via a fake blocking `sandbox.Runner` (so the real subprocess is "in flight" on
command), then fire `closeSession()` and `openWorkspace(B)` concurrently while `taskCheckRunning` is
true, release the fake subprocess, and observe final state. **37/200** natural-scheduling trials and
**114/200** under `-race` (two separate runs, both nonzero, no race-detector warning — confirming this
is a logical ordering defect, not a Go memory race) showed the same signature: `openWorkspace` reports
success with workspace B, and the LATER-landing `closeSession` teardown (parked on the same
`e.endingDone`/`taskCheckDone` wait `G-CODEah` just made atomic to set up) silently nils session B
instead of the original session A it was actually waiting to end.

## 3. Mechanism — why this is structural, not a scheduling fluke

`closeSession()`'s mu-locked body (`cmd/scd/code.go:706-711`) is:
```
if e.session != nil {
    _ = e.sessions.Close(e.session)
    e.session = nil; e.sessionID = ""; e.applies = nil
}
```
There is no comparison against a session the CALLER named — there is nothing on the wire TO compare
against (`handleCodeClose` decodes no body). `openWorkspace` has the identical shape for its own "close
whatever's there first" step (`cmd/scd/code.go:636-642`). Both are correctly self-consistent — each
tears down "whatever `e.session` currently is" under `e.mu`, which is race-free AS A MEMORY OPERATION.
The defect is one level up: **which of two concurrently-arrived callers' intents wins is entirely an
accident of which one's `actMu.Lock()` call is granted second**, and `closeSession`'s own docstring
("D-6: wait for any in-flight apply/revert before ending its session") and every comment in this family
(D-10, G-CODEag, G-CODEah) frames `actMu` purely as an exclusion against APPLY/REVERT/CHECK — never once
against a second, concurrent CLOSER. `24CODE-P12`'s own ruling (closed 2026-10-12) fixed exactly this
shape for `apply`/`revert` — "`apply`'s record step must recheck session identity under the SAME lock
before inserting, discarding the result on mismatch" — and gave `revert`'s wire request a session field
(D-3) for exactly this reason. `closeSession`/`openWorkspace` were never given the equivalent: they are
the two routes in the whole five-route family (`task`/`apply`/`revert`/`file`/`workspace`+`close`) that
still have no D-3 identity check at all, because they are the ones that are SUPPOSED to be able to act
without naming a prior session (that is the whole shape of "close whatever's open" / "registering a new
folder supersedes whatever's there"). That design choice is reasonable for a SINGLE caller; it has no
answer for two.

## 4. Why the gate and its mutants both miss it (docs/06 §0 shape)

`gates/code/CONTRACT.md`'s `G-CODEaf`/`G-CODEag`/`G-CODEah` family's own fixture (`ad_pause_check.py`,
the heartbeat/sentinel lever) is built to pause exactly ONE jailed subprocess and then fire exactly ONE
ending actor (`close` OR `workspace` OR `zeroize`) against it, asserting that ONE actor correctly
waits/refuses. No subtest in the family ever fires TWO ending actors at the same instant against each
other — the CONTRACT's own exclusion language (D-6, D-10, D-12) is written entirely in terms of
"a closer vs. an in-flight run," never "a closer vs. a second closer." A mutant written against this
family's existing levers cannot express the missing property either: there is no existing assertion of
"only one closer's intent should land" for a mutant to defeat, because the gate never establishes that
invariant in the first place. This is the same "`.gate` specifies one arm, records nothing" shape this
project's own history already names (reviewer-r132) — here the missing arm is "second closer," not a
second input value.

## 5. Reachability and blast radius, stated honestly

No attacker model — this is the family's own standing framing ("the ordinary... action"). It needs TWO
independent, genuinely concurrent HTTP requests to `/v1/code/close` and `/v1/code/workspace` (or two
`openWorkspace` calls to different paths, which has the identical shape minus the `close` verb).
**Partially masked at the one shipped Swift client**: `CodeView.swift:206-207`'s own discard-flow calls
`CodeAPI.close` then (sequentially `await`ed, not concurrently) `CodeAPI.openWorkspace` to the SAME
root, and `WorkspaceBar`'s "choose a workspace folder" button is `.disabled(workspaceBusy ||
anyActionRunning)` while any action is in flight — so the ONE shipped client does not fire this pair of
calls concurrently against itself, the same "masked client-side, not server-side" shape `24CODE-P27`'s
own text already uses for this family. **Not masked at the server**: `docs/07-APP-API.md` documents
these as general HTTP routes; nothing stops a second caller (a retried request, a second tab, a future
automation surface, a CLI script) from issuing either call while the first is still in flight. Blast
radius: silent loss of the SECOND caller's just-opened session — "I just registered a workspace and got
a 200 back; the very next call says no workspace is open" — no error surfaced to either caller, and (in
the task-check path, §2b) the FIRST caller's close also silently closes the WRONG session rather than
the one its own request was actually waiting to end.

## 6. Cleared this pass

- `G-CODEah`'s own narrow claim (atomicity of `runTaskCheck`'s check-and-set) — not falsified; holds.
- The dangling `e.ws`/`e.session` divergence in the stomped case is not independently exploitable — every
  reader of `e.ws` (`status`, `apply`, `streamTask`) gates on `session != nil` first; checked by reading
  all three, not assumed.
- `endSessionForZeroize` was not probed against a second concurrent closer this pass (it already shares
  the identical `e.endingDone`/no-identity-check shape, so it almost certainly generalizes, but that is
  named as this pass's own coverage gap, not measured).

## 7. Shape of the fix (property, not code)

`closeSession`/`openWorkspace` need the same D-3 identity discipline `24CODE-P12` already gave
`apply`/`revert`: either (a) the wire routes for `close`/`workspace` start naming the session they
believe they are acting against (a `{session}` body on `/v1/code/close`, matching the pattern
`/v1/code/apply`/`revert` already use) and the engine refuses/no-ops on a mismatch rather than acting
unconditionally on "whatever is open now"; or (b) if the product's intent is genuinely "last caller
wins, no identity needed," that must be a stated CONTRACT position (as this finding's own framing in
§3 notes it currently is NOT), and the two routes' documentation (`docs/07`) should say so explicitly
rather than leaving the silent-session-loss behavior as an accident of mutex-grant ordering. Either way,
`openWorkspace`'s own "close whatever's there first" step and `closeSession`'s own teardown should reset
`e.ws` alongside `e.session` so the two fields cannot diverge even in the currently-harmless case.

## 8. Tripwires and probe classes this pass

Tripwires: `citations.sh --check` violations=0 (cited=430, resolving=425); `lineage.sh --check`
violations=0 (files=452, json-bindings=9); `CGO_ENABLED=1 go build ./...` clean;
`CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` ok; `just tripwire` run in the
foreground to completion — deterministic subset GREEN, all LIVE/unbuilt tripwires named
unreachable-by-prover as every prior pass on this tree (same standing set: sandbox-denies-network,
provenance-never-launders(tier), zeroize-RUNTIME-trigger, the three provision-* tripwires, both
opaccess tripwires).

Probe classes run this pass: (1) orientation — re-read `AUDIT-LOG.md`/git log to confirm the one unit
accepted since pass 11 (`G-CODEah`) and the ADDENDUM's own still-pending items. (2) direct re-inspection
of the committed fix against its own three named mutants (read, not re-run — the mutants are the
reviewer's to re-verify; this pass's job was the seam the gate cannot see, not re-litigating what it
can). (3) direct execution of the real, unmodified `closeSession`/`openWorkspace` production methods
via a disposable in-package test, no HTTP, no fixture — two independent harnesses (minimal, and through
the task-check mechanism), numbers above. (4) `-race` re-run of the task-check harness as a same-pass
negative control that this is a logical race, not a Go memory-safety bug. (5) read-through of every
consumer of `e.ws` to confirm the divergent-fields case is not independently exploitable, rather than
assuming it from the two cleared cases alone. (6) re-run of all five standing integrity checks.

**Not run, gap named, standing:** did not probe `endSessionForZeroize` against a second concurrent
closer (§6); did not probe `apply`/`revert`/`task` against a concurrent `close`/`workspace` beyond what
`24CODE-P12` already measured for `apply`/`revert` specifically (that finding is CLOSED and not
re-opened here — this pass's new ground is `close` vs. `workspace`, which `24CODE-P12` never named).
