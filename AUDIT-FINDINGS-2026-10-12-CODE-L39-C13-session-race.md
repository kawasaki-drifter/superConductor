# AUDIT-FINDINGS-2026-10-12-CODE-L39-C13-session-race — prover pass, `surface/code` tree

**Role:** prover (out-of-loop falsifier). **Scope:** `Q-L3.9`/`gates/code`, the only units this tree's
queue admits (`ops/conductor/ADDENDUM.md` §0). **Pass:** first prover pass on this tree — no prior
`PROVER-CODE` report exists (`git log --oneline | grep -i prover` finds none on `surface/code`); every unit
accepted since the branch point (`ce5a91aab`) is in scope. HEAD at the time of this pass: `d3f09411e`.

## What was falsified this pass

Read, without trusting: `gates/L3.9/CONTRACT.md` (C1–C13, accepted `REVIEW-CODE-r2.md`/`-r3.md`/`-r5.md`),
`gates/code/CONTRACT.md` (C9–C12, accepted `REVIEW-CODE-r6.md`), and the production code they gate:
`cmd/scd/code.go`, `services/codeagent/{workspace,mirror,session,tools,changeset,envelope,codeagent,check}.go`.

Extensive manual probing of the `confine`/`withinByIdentity` path-confinement chokepoint (symlink leaf,
dangling symlink, lexical `..` traversal, edit-tool write path, run_check script path, Apply's staleness
check) found nothing — that code is sound; see "Cleared" below. The finding below came from a different
heuristic this role is chartered to apply: **"where two functions are each correct, probe them together"**
— `codeagent.Sessions.Close`/`Mirror.Close` (C13, accepted, correct in isolation) and
`codeEngine.streamTask` (C9–C11, accepted, correct for a single in-flight request) are each fine alone and
unsynchronized together.

## Where

- `cmd/scd/code.go:159-166` (`openWorkspace`): closes any open session, unconditionally, the instant a new
  workspace is registered — `if e.session != nil { _ = e.sessions.Close(e.session); e.session = nil }` —
  under `e.mu`, with **no check for whether a `streamTask` call is currently using that session**.
- `cmd/scd/code.go:195-199` (`closeSession`, backing `POST /v1/code/close`): same unconditional close, same
  absence of an in-use check.
- `cmd/scd/code.go:237-243` (`streamTask`, backing `POST /v1/code/task`): takes `e.mu`, captures
  `session := e.session` and `ws := e.ws` into **local variables**, releases `e.mu` at line 243, and then
  runs the entire rest of the function — binding the model, `RegisterTools`, `loop.Run` (every `edit`/
  `run_check` tool call), `changes.Files`, `NewEnvelope`, the record append, and the SSE `result` — against
  those captured locals, with **no re-check that `e.session` is still the same session**, and no refcount or
  "in use" flag on `*codeagent.Session`/`*codeagent.Mirror` at all.
- `services/codeagent/mirror.go:65-77` (`Mirror.WriteFile`) and `:97-111` (`Mirror.Close`): both operate
  directly on `m.root` via plain `os.*` calls with no lock, no generation counter, nothing to make one
  caller's write and another caller's close mutually exclusive.
- `services/codeagent/session.go:97-110` (`Sessions.Close`): calls `s.mirror.Close()` then deletes the
  registry entry — nothing it does prevents a `*Session`/`*Mirror` pointer already handed out (captured by
  `streamTask` before this call started) from being used again afterward.

## The property claimed

`docs/design/L3.9-L5.8-code-surface.md` C13: *"One open session per workspace. It ends on operator close,
on app quit, or on idle timeout; **an ended session has no mirror and cannot be resumed.**"* Gated in
isolation by `gates/L3.9/g_l39_c13_session_test.go`'s `G-L39-C13b`: *"after Close, `os.ReadDir` on the
session's former mirror root succeeds with 0 entries."* `docs/07-APP-API.md`: *"Registering a new folder
closes any open session."* C9 (`gates/code` G-CODEc, accepted `REVIEW-CODE-r6.md`): the terminal envelope is
recorded, and the record is the appliance's honest history of what happened to a session.

## The effect measured

**Not reasoned about — reproduced, 109/2000 trials (5.45%), deterministically repeatable.** Disposable Go
test package at `.scratch-prover-code/probe2/probe2_test.go` (deleted before filing, per this role's §1/§5 —
not committed, never touched `gates/`), driving the real, unmodified `services/codeagent` package directly
(no HTTP, no process boot, so the only variable is goroutine scheduling, not network jitter):

```go
sess, _ := sessions.Open(ws, base, 1<<30, 50)
mirror := sess.Mirror()
var wg sync.WaitGroup
wg.Add(2)
go func() { defer wg.Done(); _ = mirror.WriteFile("a.py", []byte("print('from a concurrent edit tool call')\n")) }()
go func() { defer wg.Done(); _ = sessions.Close(sess) }()
wg.Wait()
// then: os.ReadDir(mirror.Root())
```

Result over 2000 trials: **109 trials (5.45%) left the closed session's mirror directory non-empty** — the
concurrent `WriteFile` landed after `Close`'s `os.ReadDir`/`os.RemoveAll` pass had already run (or
interleaved with it), recreating `a.py` inside a directory that `Sessions.Close` had already evicted from
`ss.open` and that `Mirror.Close`'s own doc comment calls "the honest state an ended session leaves." First
violation recorded: `/private/tmp/TestMirrorCloseRacesWriteFile.../008` — 1 entry, `a.py`, present after
`Close` returned successfully (no error on either goroutine).

**This reproduces the exact mechanism `code.go` exposes over HTTP**, read directly from the handler (not
inferred): `streamTask`'s tool calls run against the Mirror object it captured before `e.mu.Unlock()`, with
nothing re-checking that object is still `e.session`'s mirror. Two HTTP-level reproduction attempts this
pass — (a) 25 trials firing `POST /v1/code/workspace` with zero delay against a concurrent `POST
/v1/code/task`, (b) 25 trials using a signal channel to fire the workspace-swap the instant the task's first
SSE byte (`stage: planning`, emitted before any tool runs) was read — found **0/25 and 0/25** respectively.
Honestly recorded as a non-result, not suppressed: at the small sample sizes this pass's budget allowed, the
extra latency of two real TCP round-trips plus the daemon's own early-request work was enough to usually
serialize what the in-process reproduction shows are two genuinely racing writers to the same `os` state.
The package-level reproduction isolates the actual unsynchronized operation from that incidental HTTP
latency and shows the window is real and five-in-a-hundred wide at the primitive level that `streamTask`
inherits unmodified — a conclusion the HTTP attempts' null result does not override, for the same reason a
unit test of a race is normally far more reliable than trying to win the race over a live socket.

## Why the gate and its mutant both missed it

- **`G-L39-C13b`** (the only gate that observes `Close`) constructs one `Session`, closes it, and checks the
  mirror is empty — a single-threaded, single-actor test. It was never pointed at a second actor holding the
  same `*Mirror` concurrently, because C13's own CONTRACT prose ("one open session per workspace") reads as
  a cardinality property about the registry map, not a concurrency property about a pointer already handed
  to a caller — so no mutant in `gates/L3.9/mutants/` varies anything about *when* a write can still land.
- **`gates/code`'s G-CODEc/G-CODEe/G-CODEf** (accepted `REVIEW-CODE-r6.md`, 5/5 mutants RED) all drive
  exactly **one** `/v1/code/task` call against a freshly-opened, never-contended session — the CONTRACT's
  own fixture composition (`cmd/scd/code_gate.go`) gives no lever for a second concurrent request, so no
  mutant in that unit's set could ever land on this seam even in principle. This is the identical shape
  `gates/code/CONTRACT.md` itself names for `H-code-d`/`H-code-e`: a real property with no executable
  subtest, found only at the point someone drives the handler from outside the gate's own one-call harness.
- **The seam is owned by neither gate.** `gates/L3.9`'s CONTRACT explicitly scopes itself to "the
  package-level properties" and defers HTTP wiring to `gates/code`; `gates/code`'s CONTRACT explicitly
  inherits C13 "whole" from one `Sessions.Open`/`Close` call pair, the same inheritance argument the file
  uses for C4/C5/C8. Both inheritance arguments are true for a SINGLE caller. Neither CONTRACT states or
  gates what happens when `openWorkspace`/`closeSession` and `streamTask` are both in flight — the exact
  "two correct functions, wrong together" shape this role's charter names as its richest ground.

## Reachability / blast radius

No hostile input needed — this is reachable by ordinary, accidental client behaviour, the same framing
`24CODE-P1`'s row above uses: an operator who starts a task, then (impatient, or by mistake) picks a
different folder or hits Close before the first task's stream has finished. Nothing in the accepted wire
contract (`docs/07`) or the still-unbuilt `L5.8` S-properties (`docs/design` S1–S8; `Q-L5.8` has not started,
`24CODE-P3`) disables the workspace-picker or the Close control while a task streams — `S3` only promises
"the work is visible as it happens," it does not say other controls are blocked meanwhile. So this is live
today in the accepted verb (`gates/code`, `REVIEW-CODE-r6.md`), not contingent on any unbuilt unit.

Consequences, all following directly from the measured mechanism (a `WriteFile`/`Note` that succeeds against
a mirror the registry has already forgotten):

1. **C13's own stated guarantee is false under this race**: "an ended session has no mirror and cannot be
   resumed" — it can be, transiently, by a request that was already in flight when the end happened.
2. **The served result lies about what it describes.** `streamTask`'s terminal `result` event (Finished:true,
   with a populated `change_set`) is indistinguishable from an honest completion — the client that issued
   the now-superseded task sees ordinary success, with no signal that the session backing it was closed
   mid-flight.
3. **C9's record** then holds an envelope + a `ChangeSet.Note` describing an edit against a mirror directory
   that, per the API the operator was just shown (the 200 on the new `/v1/code/workspace` or the 204 on
   `/v1/code/close`), no longer exists — an append-only history entry that does not honestly correspond to
   any session the operator could point to afterward.
4. **The orphaned mirror directory itself is never cleaned up again**: it is not `ss.open`-registered (so a
   later `Close` call cannot reach it) and its one-time cleanup already ran before the race repopulated it —
   it sits under `<run-dir>/code/mirror-*` until the next full boot sweep (if C13's mirror root is in the
   boot sweep's set at all — `24CODE-P3` item (3) names that as still OPEN, ungated, on this same tree).

No escape of the jail, no write outside the confined mirror root, and no corpus/mission-plaintext exposure —
`confine`/`withinByIdentity` (C1/C2) are not implicated; this is purely a session-lifecycle/ordering race, not
a containment breach. Graded HIGH, not CRITICAL, on that basis — but HIGH because it breaches a CONTRACT
property stated in exactly the same unconditional language C13 uses, is reachable with zero attacker effort,
and corrupts the one channel (the append-only record, C9) this appliance stakes its honesty claims on.

## Cleared this pass (recorded per this role's §2 — what was probed and did NOT break)

- `confine`/`withinByIdentity` (`services/codeagent/codeagent.go`) against: a symlink leaf that already
  exists at call time, a dangling symlink, lexical `..`/doubled-separator traversal, a not-yet-existing leaf
  whose ancestor is a symlink. All refused correctly, matching `24CODE-P1`'s own fix.
- `editHandler`'s path confinement (via `Mirror.WriteFile`/`Remove`, both call `confine`) — the model cannot
  plant a symlink inside the mirror (`WriteFile` always writes a regular file via `os.WriteFile`), so the
  "model creates a symlink then references it" escalation this project has seen elsewhere does not apply
  here.
- `ChangeSet.Apply`'s staleness check (`services/codeagent/changeset.go:185-251`) — keys off `BaseDigest`
  (a measured value), not off the caller-supplied `Op` label, so a model mislabeling an op (e.g. calling
  `edit` with `op:"create"` on a path that already existed in the base snapshot) does not bypass the
  stale-write refusal; traced through by hand, not yet exercised with its own disposable probe this pass.
- `RunCheck`'s wrapper construction (`services/codeagent/check.go`) — `scriptPath` is always
  `strconv.Quote`-embedded as a string literal, never concatenated into executable source; the allow-list
  check runs before the wrapper is built. Read, not independently fuzzed, this pass.
- The HTTP-level reproduction attempts (above) — recorded as "tried, did not observe," not as "cleared,"
  since the in-process reproduction shows the underlying mechanism is real; a wider HTTP-level sweep (more
  trials, more concurrent task calls, a slower LIVE `run_check` to widen the window) is future prover work,
  not done this pass, and should not be read as having found the HTTP surface safe.

## Probe classes run this pass

(1) Manual confinement-boundary probing (symlink/traversal shapes) against `confine` and its callers — found
nothing, recorded as cleared. (2) Direct code reading of `cmd/scd/code.go`'s mutex discipline against
`services/codeagent/session.go`'s lifecycle API, looking specifically for the "two correct functions, wrong
together" seam this role's charter names. (3) In-process concurrent-execution reproduction of the resulting
hypothesis, against the real unmodified package, 2000 trials, in a disposable test package outside
`gates/`. (4) Two small-sample HTTP-level reproduction attempts, one zero-delay and one signal-synchronized
on the first SSE byte, both honestly recorded as non-results rather than discarded. (5) A broader
HTTP-level concurrent-hammer attempt (6 task goroutines + swap/close hammerers over a 4s wall budget) was
started but abandoned: it drove the daemon's connection pool into tens of thousands of goroutines and timed
out this pass's own test budget before producing a clean signal — recorded as an abandoned probe class, not
as a finding, because the resource blow-up could not be attributed with confidence to a server-side defect
versus this pass's own unbounded-loop test design within the time available. **Not run this pass**: §4b (the
intent pass) — no whole-tier landing since branch creation to justify it yet, and this pass's budget went to
the one live, measured concurrency defect instead.

## Tripwires (§3) — checked this pass

`just tripwire`: deterministic subset GREEN (every line printed its own observed count). One line
(`seal-fails-closed EPHEMERAL twins`) UNREACHABLE-THIS-ROUND — "the screen is LOCKED — the SEP will not
issue a key; unlock and re-run. NOT a pass" — an environmental condition of this box at run time, not a new
finding; the same line's own text says what to do, and it is outside this pass's reach (prover does not
unlock the operator's screen). LIVE/unbuilt tripwires (`sandbox-denies-network`, `provenance-never-launders`,
`zeroize-RUNTIME-trigger`, the three `provision-*` lines, both `opaccess-*` lines) are the same
unreachable-by-prover set every pass has named; not re-proven here, not assumed clear.

## Shape of the fix (property, for the reviewer — not code)

A session must carry a generation/version or an explicit "in use" state that `streamTask` checks before
every tool-affecting write and, at minimum, immediately after re-acquiring `e.mu` to serve the terminal
result — so that a session superseded mid-task either (a) has its in-flight task's effects refused/discarded
rather than landing in an already-forgotten mirror, or (b) the close/open-new-workspace act itself waits for
any in-flight task on the session it is about to end. Either direction preserves C13's literal claim ("an
ended session has no mirror and cannot be resumed"); today's code satisfies it only when no task is
in-flight at the moment of close. The gate this calls for is the one `G-L39-C13b` does not attempt: open a
session, start a task against it (the LIVE harness already used by `gates/code`), synchronize on the task's
first observable tool effect, close/reopen concurrently, and assert BOTH that the superseded mirror is
empty/absent afterward AND that no record entry is created from the superseded task's continued execution.
