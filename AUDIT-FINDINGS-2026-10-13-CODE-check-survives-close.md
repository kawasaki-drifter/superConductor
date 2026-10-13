# AUDIT-FINDINGS-2026-10-13-CODE-check-survives-close.md

**PROVER PASS 9 (surface/code).** Falsified: `24CODE-P24`'s own closing premise, the same way pass eight
falsified `24CODE-P22`'s. Unit: `cmd/scd/code.go` (`openWorkspace`, `closeSession`, D-10's `checkRunning`),
`services/codeagent/mirror.go` (`Mirror.Close`), `services/codeagent/check.go` (`RunCheck`).

## Where

- `cmd/scd/code.go:550-603` — `openWorkspace` and `closeSession`. Both hold `actMu` for their whole body
  (D-6) and both unconditionally call `e.sessions.Close(e.session)`. **Neither function reads
  `e.checkRunning` or `e.taskRunning` anywhere in its body** (confirmed by direct inspection and by grep: zero
  matches for either identifier inside either function).
- `cmd/scd/code.go:653-676` — `runCheck`'s own D-10 fast-refusal: it takes `actMu` just long enough to
  check-and-set `checkRunning`, then **releases `actMu` before driving the real sandboxed run**, re-acquiring
  `actMu` only briefly at the end (via `defer`) to clear the flag. `actMu` is free for the ENTIRE duration of
  the real check.
- `services/codeagent/check.go:44-56` — `RunCheck` calls `runner.Run(ctx, wrapper, mirror.Root(), mirror.Root(), lim)`.
  The real Seatbelt jail (`services/sandbox`) executes a genuine child OS process rooted at
  `mirror.Root()` on disk — this process writes files with ordinary `open()`/`write()` syscalls, **never
  through `Mirror.WriteFile`, never taking `Mirror.mu`, never consulting `Mirror.closed`**. It does not know
  the `Mirror` Go value exists.
- `services/codeagent/mirror.go:126-143` — `Mirror.Close`: takes `m.mu`, sets `m.closed = true`, takes ONE
  `os.ReadDir(m.root)` snapshot, then `os.RemoveAll`s each named entry. It has no way to see, wait for, or
  kill a live external process still writing into that same directory — the snapshot is a single point in
  time, not an exclusion.

## The property claimed

- `gates/code/CONTRACT.md`'s `24CODE-P24` ruling (Amendment round 13, `OPEN-FINDINGS.md`): **"the session
  does one thing at a time — task, check, apply or revert."** `G-CODEad`'s mutant pass (7/7 RED, accepted
  `REVIEW-CODE-r33.md`) verifies exactly that four-way exclusion.
- `gates/L3.9/CONTRACT.md` C13: *"an ended session has no mirror and cannot be resumed."*
- `24CODE-P4`'s own closure note (`OPEN-FINDINGS.md:399`, CLOSED 2026-10-12) already flagged the limit of
  what it closed: *"this closure is... not a claim that every lower-level interleaving this row's detail
  file probed is newly gated."*

## The effect measured

Two measurements, both through the real, unmodified production code, both deleted before filing
(`git status --porcelain services/codeagent cmd/scd gates` confirmed clean afterward, diffed against
HEAD byte-identical).

**1. Package-level (`services/codeagent`), isolating the exact mechanism.** A fresh `Mirror` over a real
`sandbox.NewRunner()`. A PythonRun-shaped script (the same convention `RunCheck`'s own `wrapperFor` uses) is
started that writes one new file per second for 8 iterations, `Wall: 10*time.Second` (code.go's own
production `codeLimits.Wall`). After the first file appears (the window a real `runCheck` call would already
be inside with `checkRunning=true`), `mirror.Close()` is called from a second goroutine — reproducing
exactly what `openWorkspace`/`closeSession` do.

```
entries immediately after Close() returned: 0
sandboxed run outcome=ok err=<nil>
mirror root entries AFTER the sandboxed run ended, post-Close:
  [resurrected-1.txt resurrected-2.txt resurrected-3.txt resurrected-4.txt
   resurrected-5.txt resurrected-6.txt resurrected-7.txt]
```

`Close()` returns a clean success with the directory empty at that instant, and the live process — wholly
unaffected, unaware, unkilled — goes on to write 7 more files into what the registry already believes is a
closed, emptied mirror. This is not a narrow timing window: every write issued by the script AFTER `Close`'s
one `ReadDir` snapshot survives, unconditionally, because nothing in `Close` or anywhere else terminates or
even signals the process. The outcome is `ok` — the check itself never observes anything wrong either.

**2. Through the real wiring (`cmd/scd`, package `main`), end to end.** A `codeEngine` built from the exact
struct literal `code_prod.go` uses (minus the LLM-provider fields, not exercised by this path). Workspace A
opened for real via `e.openWorkspace`. A check script with the same write-loop shape placed in session A's
real mirror and dispatched via `e.runCheck(ctx, sessionIDBeforeRace, PythonRun, "check.py")` — the EXACT
method `handleCodeCheck` calls. Once `e.checkRunning` is observed `true`, `e.openWorkspace(wsDirB)` is called
— the EXACT method `handleCodeWorkspace`/`POST /v1/code/workspace` calls for an ordinary "pick a different
folder" action.

```
checkRunning observed true before firing openWorkspace(B): true
openWorkspace(B) SUCCEEDED while checkRunning was true — no refusal, no wait
the SUPERSEDED check's own runCheck call returned: <nil>
session A's mirror root entries AFTER openWorkspace(B) superseded it:
  [resurrected-1.txt resurrected-2.txt resurrected-3.txt resurrected-4.txt
   resurrected-5.txt resurrected-6.txt resurrected-7.txt]
```

`openWorkspace(B)` — the real handler a `POST /v1/code/workspace` call reaches — answers `200` immediately,
with no `409 check-running`, no wait, while `checkRunning` is observed true. The superseded check's own
`runCheck` call reports success (`nil` error) to whatever called it, with no signal anything went wrong.
Session A's mirror — now unreachable through the session registry, exactly C13's "ended session has no
mirror" case — holds seven files that landed after it was supposedly destroyed.

## Why the gate and its mutants missed it

Three adjacent, each-individually-sound gates compose into a gap none of them, alone or together, could see:

- **`G-CODEad` (`24CODE-P24`, D-10)** mutant-verifies the four-way exclusion (`task, check, apply, revert`)
  — but its own CONTRACT text enumerates exactly those four names. `openWorkspace`/`closeSession` were never
  in the enumeration, so no mutant drives a workspace-switch or close against a running check; there is
  nothing to red.
- **`G-L39-C13d`** (the `Mirror.mu`/`m.closed` fix that closed `24CODE-P4`'s `WriteFile`-vs-`Close` race)
  guards exactly one thing: calls that go through `Mirror`'s own exported methods. `RunCheck`'s real
  sandboxed subprocess is, by design (`G-L39-C7d`, accepted, frozen: "a jailed check may read and write
  inside the mirror"), a process with direct OS-level write access to `mirror.Root()` — it was never going to
  be caught by a Go-level mutex on a struct it never touches. The fix that closed the LAST writer-vs-Close
  race (task edits via `Mirror.WriteFile`) cannot by construction reach THIS writer, because this writer
  does not use the API the fix lives on.
- **`G-CODEaa`/`ab`/`ac`** (D-9's record-append lock) make `openWorkspace`/`closeSession` wait for a task's
  own record-append step specifically — a narrow window at the END of a task, not for the bulk of a task's
  or a check's actual execution, and not for a check at all (D-9 predates D-10).

No single gate's fixture or mutant set ever drove "a check is actively running its real sandboxed process"
and "a workspace switch or close fires" in the same trial — each gate's fixture only ever contests ONE of
the actors this finding needs two of.

## Reachability / blast radius

Zero attacker effort. `POST /v1/code/check` dispatching `python.run` against any script that runs for more
than an instant — the entire point of `python.run` as distinct from `python.syntax` — followed by an
ordinary `POST /v1/code/workspace` (pick a different folder) or `POST /v1/code/close`, is the whole of the
reach. No malformed input, no timing finesse: every trial in both measurements above resurrected files; this
is a structural guarantee given any check that writes past the moment `Close` fires, not a probabilistic
race.

**Partially mitigated at the shipped Swift client today, not at the server:** `superConductor/CodeView.swift`
disables the "Change…" workspace-picker button (line 361) via `m.anyActionRunning` (which includes
`checkBusy`), and `TODO-L5.8.md`'s round 2 checklist states Discard is likewise disabled while a check runs.
`CodeView.swift:232` sets `checkBusy` synchronously before the check's async request fires, so there is no
client-side TOCTOU gap in the one shipped app as built. **This mitigation is client-side only and is not what
any sibling gate in this unit treats as the boundary** — `G-CODEz`/`G-CODEad`'s own designs, and this
CONTRACT's repeated "the surface follows" ordering, both establish that the SERVER refusing is the property;
the client disabling a button is UX, never load-bearing (restated explicitly nowhere, but implied by every
`409 {error, refusal}` shape existing at all — if the client were trusted, the server would not need to
refuse). This gap is reachable by any other caller of the wire API (`curl`, a future client build, a client
bug in `anyActionRunning`'s own composition), and by a path that has NOTHING to do with the Code surface's
buttons at all — see next.

**A second call site makes this live independent of any client UI:** the operator's session hand has (as of
this pass, uncommitted, in-progress — `cmd/scd/main.go`, `git diff` against HEAD) drafted `24CODE-P19`'s own
fix for a *different* finding (zeroize racing a live mirror writer) by having `handleOperatorZeroize` call
`s.codeAgent.closeSession()` before shredding the Code root. `closeSession()` is the SAME function measured
above — it does not check `checkRunning` either, regardless of who calls it. **If a `POST
/v1/operator/zeroize` grant lands while an operator-started check's real subprocess is still running, the
same resurrection measured above reproduces under zeroize**, for the identical reason: `closeSession`'s call
into `Mirror.Close` has no power over the live process, independent of which caller triggered it. This is
not a claim that `D-11`/`G-CODEae`'s own fix (which this pass did not re-run) is wrong for the race it names
(a task's own `edit` tool call via `Mirror.WriteFile`, which the `m.closed` check does catch) — it is a claim
that the broader call site it reuses (`closeSession`) inherits a DIFFERENT, unaddressed writer the moment a
check is involved instead of a task's own tool call.

## Shape of the fix (property, not code)

The one-thing-at-a-time exclusion `24CODE-P22`/`24CODE-P24` built (`actMu` + `taskRunning`/`checkRunning`,
checked by task/check/apply/revert against each other) needs to ALSO be consulted by every actor that can
end or supersede the session — `openWorkspace`, `closeSession`, and any future caller of `closeSession`
(zeroize's in-flight draft included) — the same way `apply`/`revert` already refuse on `taskRunning`/
`checkRunning` rather than proceeding. Checking the flag is necessary but not sufficient by itself: because
`RunCheck`'s real subprocess writes outside any lock the Go process holds, the actual guarantee needs either
(a) `openWorkspace`/`closeSession` to refuse (`409`) or wait while `checkRunning` is true — exactly
mirroring `apply`'s/`revert`'s own existing pattern, which is sufficient because `checkRunning` only clears
AFTER `runner.Run` has actually returned (`runCheck`'s own `defer`) — or (b) `Mirror.Close`/`Sessions.Close`
to actually terminate the live subprocess (kill its process group) before or during the removal, which
`sandbox.Runner` does not currently expose a handle for. (a) composes directly with the existing D-10 flag
and requires no new product lever; (b) would need a new one. Either closes the gap; this pass does not
choose between them (reviewer's call, same as `D-C1`).

## Cleared this pass

- The Mirror-API-mediated race (`Mirror.WriteFile`/`Remove` vs. `Close`) is NOT re-measured this pass — not
  re-run as a negative control, relying instead on `24CODE-P4`'s own prior measurement and `G-L39-C13d`'s
  accepted fix (read, not re-run, this pass). Flagged honestly as read-not-run rather than claimed as
  cleared: this finding's own point is that `Mirror.mu` provides no protection against a writer that bypasses
  `WriteFile` entirely, which is a different claim from "the `WriteFile`-vs-`Close` race itself still holds"
  and does not require re-running the latter to establish.
- `apply`/`revert`/`streamTask`/a second `runCheck` DO correctly refuse `409` against `checkRunning` — only
  `openWorkspace`/`closeSession` were found to not check it, confirmed by reading both bodies in full and by
  the direct `e.checkRunning` field read at the moment `openWorkspace(B)` was called in measurement 2 (shown
  `true` in the log).
- The shipped Swift client's own two affordances that reach `closeSession`/`openWorkspace` (workspace
  "Change…", Discard) ARE correctly disabled client-side while a check runs, with no observed client-side
  TOCTOU in `CodeView.swift`'s own ordering (`checkBusy` set synchronously before the request fires).

## Tripwires

`sh scripts/citations.sh --check` → `violations=0` (`cited=423 resolving=418`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=420 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1 -run
TestG09 ./gates/D0/` → `ok`. `just tripwire` → ran to completion in the foreground, 91-line complete
transcript, `TRIPWIRE: deterministic subset GREEN`. Same standing LIVE/unbuilt set unreachable-by-prover as
every prior surface/code pass.

## Probe classes run this pass

(1) orientation — compared the last `surface/code` prover commit (`8a235356f`, PROVER PASS 8) against HEAD
to find what had been built/gated/accepted since. (2) read `24CODE-P24`'s own ruling text for its EXACT
enumeration of excluded actors, then asked which wire-reachable actors are absent from that enumeration
(`openWorkspace`, `closeSession`) — the same "read the ruling's own named scope, not its headline" class
pass eight used against `24CODE-P22`. (3) traced a protected value's WRITERS past the ones a lock already
names — `RunCheck`'s real subprocess write path, never previously measured against `Close` specifically
(prior passes measured it against `apply`'s id-check-to-write window, a different seam). (4) composed two
already-accepted, individually-sound gates (`G-CODEad`, `G-L39-C13d`) and asked whether their guarantees
actually overlap on this seam, or only appear to — they do not. (5) checked the CURRENT client (not assumed,
read `CodeView.swift` directly) before grading reachability, rather than asserting the server gap is
exploitable through the shipped app without checking. (6) read the live, uncommitted builder diff in the
tree at pass time for a second, independent call site into the same unguarded function.

## NOT run / gap visible, standing

Did not attempt to reproduce this via a REAL HTTP round-trip against a booted `scd` (both measurements call
the Go methods directly, same precedent passes 1-8 all used — "scratch `_test.go`... gates/ never touched").
Did not probe whether `taskRunning` (as opposed to `checkRunning`) against `openWorkspace`/`closeSession`
shows the identical gap for a task's TOOL-DRIVEN check call (`run_check` invoked by the agent mid-task,
`tools.go:241`) — by the same code reading this is equally unguarded, but not separately measured this pass;
noted as the same class, not a second row. Did not re-verify `D-11`/`G-CODEae`'s own in-flight fix beyond
reading its diff (it is uncommitted builder work, not this pass's unit to accept or gate).
