# AUDIT-FINDINGS-2026-10-12-CODE-apply-revert-session-identity — PROVER PASS 4

**Tree:** `surface/code`. **Role:** prover. **Starting point:** `HEAD` at `ffbe7bfa1` (b17). Last
prover pass in this tree was PASS 3 (`d178bfc77`, `24CODE-P9`). Units accepted since: `G-L39-C6h`
(`24CODE-P9` deterministic half, r15/b13), `G-CODEn` (`24CODE-P3` item 5, apply-capability
truthfulness, r16/b15), `G-CODEm`/`G-CODEo` (`24CODE-P10`, closed workspace-422 refusal codes + task
result session stamping, r17/r18/b16). `G-CODEp` (`24CODE-P11`) is gated RED but NOT yet accepted —
excluded from this pass's falsification target per §1 ("units accepted since your last pass").

## 1. What was read, and the question it raised

`G-CODEm`/`G-CODEo`'s diff (`d8f29df50`) and `G-CODEn`'s diff (`39806089a`) both touch
`cmd/scd/code.go`'s session-identity machinery (`e.sessionID`, D-3) that this cycle's whole
`24CODE-P10`/`24CODE-P11` thread is about. That thread's own framing — `H-code-f`, `24CODE-P4`,
`24CODE-P7`, `24CODE-P11` — is entirely scoped to ONE function, `streamTask`: does the mid-task
`e.session == session` re-check actually fire. Reading `codeEngine.apply`/`revert` (`code.go:610-704`)
alongside that thread raised the obvious question the thread's own scope never asks: do `apply` and
`revert` have an equivalent session-identity guard at all, given they have the SAME
snapshot-then-work-then-record shape `streamTask` does?

They do not, for two independent reasons:

1. `apply`'s own record step (`code.go:637-643`) is unlocked disk work (`codeagent.Apply`, then a
   per-applied-file `os.ReadFile` capture loop) followed by a SECOND `e.mu.Lock()` that inserts into
   `e.applies` — with no recheck that `e.sessionID`/`e.session` are still the ones `checkSession`
   returned when `apply` started. `codeApplyRecord` (`code.go:88-91`) carries no session tag at all.
2. `revert`'s wire request (`handleCodeRevert`, `code.go:295-314`) is `{apply_id}` — there is no
   `session` field on the wire, and `codeEngine.revert` (`code.go:660-704`) never checks one; its only
   session-related check is `if session == nil`.

Put together: `e.applies` is a flat, engine-wide map, reset wholesale by `openWorkspace`/`closeSession`
(`code.go:401,419,440`, all under `e.mu`) with no regard for an `apply()` call that may be mid-flight
at the moment they run, and `revert` will act against WHATEVER is in that map using whatever `e.ws`/
`e.session` happen to be current — not whatever they were when the entry was created.

## 2. Hypothesis

If a workspace close+reopen lands in `apply`'s unlocked window, the apply record gets inserted into
the map that is live AFTER the reopen — i.e. attributed to the NEW session. A subsequent `revert`
call, naming only the `apply_id` (no session needed), would then run `codeagent.Revert` against the
NEW session's `e.ws`. For the general case (two different folders) the engine's own existing
byte-comparison backstop (`revert`'s pre-check against `capp.after[path]`, added for `24CODE-P5`/
`D-18`) should catch this: the new workspace's file content won't match what the old apply wrote, so
it refuses `stale`. But for the single most ordinary re-open pattern — re-registering the SAME
workspace path (not a contrived setup; it is what "start a fresh session on the project I was just
working in" looks like) — the new session's workspace IS the old session's apply target, on the SAME
real directory, so the backstop's premise (the two sessions' content differs) does not hold once the
apply's own write has already landed on disk.

## 3. Method

In-process, direct calls to the production `codeEngine` methods (`apply`, `revert`, `openWorkspace`,
`closeSession`) — no HTTP, no `just run`, no modification of any shipped file. A scratch
`_test.go` file was added to `cmd/scd/` (NOT `gates/` — the guard-paths hook mechanically refuses any
write under `gates/**` by this role, confirmed when first attempted against `gates/code/`), run, and
then deleted; `git status --porcelain` confirmed a clean tree before filing (only the pre-existing,
unrelated `ops/conductor/DIGEST-20261012.md` modification remained, carried from before this pass).

Per trial:
1. Fresh `codeEngine` (minimal: `sessions: codeagent.NewSessions()`, a counter-based `newID`,
   `maxMirrorBytes`/`maxTurns` set generously, `forbidden: nil`, `reg: nil` — none of these fields are
   touched by `apply`/`revert`/`openWorkspace`/`closeSession`, so the omission of `provider`/`rtr`/
   `prompt`/`runner` is not a simplification of the code under test, only of what this probe needed to
   drive).
2. `e.openWorkspace(workspaceRoot)` — session 1, with `workspaceRoot/a.py` containing a fixed
   placeholder.
3. `session.Mirror().WriteFile("a.py", editedContent)` + `session.ChangeSet().Note(mirror, OpModify,
   "a.py")` — the SAME two calls a real `/v1/code/task` turn's `write_file` tool makes; this is not a
   stand-in for the agent loop, it is the exact mutation the loop performs on the mirror+changeset.
4. `e.apply(session1ID, ["a.py"])` fired in a goroutine.
5. After a swept delay (0, 10µs, 50µs, 150µs, 300µs, 600µs, 1ms, 2ms, 4ms, 8ms — 50 reps per
   setting, 500 total), `e.openWorkspace(workspaceRoot)` fired again from the main goroutine, on the
   SAME path — closing session 1, opening session 2.
6. Wait for `apply`'s goroutine. Record whether it returned a non-empty `ApplyID` with `Applied`
   non-empty (i.e. apply itself succeeded, not refused).
7. Read `e.sessionID` — if it differs from session 1's id, the reopen landed in time to mint a new
   session before this check; call that "landed". If it's unchanged, discard the trial (the race
   simply didn't interleave that rep — not a counterexample either way).
8. For landed trials, call `e.revert(applyID)` and check: no error, `Applied` non-empty. If so, read
   `workspaceRoot/a.py` back from disk to confirm the actual byte content.

## 4. Measured

```
500 reps (10 delay settings x 50 reps)
landed (reopen minted a new session id before apply's own check observed it): 415/500
of those, revert executed with no error and Applied=["a.py"]:                 114/415
```

First hit (delay=10µs, rep 5): old session=`probe-111`, new session=`probe-113`, apply_id=
`probe-112`. `revert` returned `Applied=["a.py"]`, no error. `workspaceRoot/a.py` read back
`"print('placeholder')\n"` — the ORIGINAL pre-apply content, i.e. session 2 (which never applied or
reverted anything of its own) had its own just-registered file silently rewritten by session 1's
stale apply record.

The 415/500 "landed" rate, including at delay=0, is the important number: this is not a hard-to-win,
microsecond-precision race. `apply`'s window (a full `codeagent.Apply` write — temp file + rename —
plus one `os.ReadFile` per applied path, all before the second `e.mu.Lock()`) is wide relative to
`openWorkspace`'s own work (a `Sessions.Close` + `NewWorkspace`/`NewMirror`'s directory copy) for a
workspace this small. The 114/415 execute-rate (not 415/415) shows the engine's own backstop is doing
real work for the general case — it refused the other 301 as `stale` — which is exactly why this
finding is scoped to the SAME-PATH reopen, not a claim that the backstop is absent.

```
go test invocation (ad hoc, scratch file deleted after):
CGO_ENABLED=1 go test ./cmd/scd/... -run TestZZProverPass4_CrossSessionRevert -v -count=1
  --- PASS: TestZZProverPass4_CrossSessionRevert (1.39s)
  cross-session revert: 114/415 hits where the reopen landed inside apply()'s unlocked window
  (500 total reps across 10 delay settings)
```

## 5. Why the gate/mutant family missed it

`G-CODEp`/`24CODE-P11` is this tree's one gate for the whole session-race family this finding is a
member of. Its own CONTRACT text and its four `GCODEp_*` subtests are scoped, explicitly, to
`streamTask`'s `e.session == session` re-check — the pause lever (`cmd/scd/code_gate.go`) only
instruments the TASK route. `apply`/`revert` have no equivalent re-check for the gate to exercise even
in principle, and nothing in `24CODE-P4`/`P7`/`P10`/`P11`'s text extends the family to them.
`GCODEk`/`GCODEl` (apply/revert's own accepted gates, `gates/code/g_code_test.go:353-530`) are each a
single HTTP call with no concurrent second request — the identical "no contended second actor" gap
`24CODE-P4`'s own prover finding (PASS 1, `11033066b`) named against this whole unit's C9-C12 gates
before `G-CODEp` existed; the fix that gap produced (the fixture pause lever) was built for
`streamTask` only and never generalized to `apply`/`revert`'s own two-step record pattern. `G-CODEo`'s
fix this cycle (session-stamping the TASK result's `session` field) is adjacent — same `e.sessionID`
field, same D-3 identity — but a different code path with no bearing on `e.applies`' missing tag.

## 6. Reachability and blast radius

No attacker model is needed. Re-registering the same workspace path is the ordinary "I'm done with
this apply, let me start a fresh session on the same project" flow, or simply two near-simultaneous
requests (a client retry after a slow apply response, or the surface issuing an apply and an
independent workspace-refresh click close together). Blast radius: a silent, erroneous revert — the
operator's own just-registered file is rewritten back to a PRIOR session's pre-apply bytes, with a
200-equivalent response (`Applied` non-empty, no error, no refusal) indistinguishable from a correct
revert of something the operator actually asked to undo. This does not escape workspace confinement
(`ws.Resolve` still confines the write to the current session's own root) — it is a cross-session
correctness/data-loss defect, not a containment breach, hence HIGH rather than CRITICAL.

## 7. Cleared this pass

- The existing staleness backstop (`codeEngine.revert`'s `capp.after[path]` byte comparison) is not
  vacuous — it refused the majority (301/415) of landed-race reps, specifically the two-different-
  folders case, correctly.
- `G-CODEm`/`G-CODEo`/`G-CODEn` (this cycle's three accepted units) are each sound for the
  single-actor property their own gates assert; this finding does not reopen any of them — it names a
  seam none of the three, nor any gate in this unit, currently covers.
- Tripwires: `sh scripts/citations.sh --check` (violations=0, cited=408 resolving=403),
  `sh scripts/lineage.sh --check` (violations=0, files=420, json-bindings=9),
  `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` (ok), `just tripwire`
  (foreground, to completion) — deterministic subset GREEN, same standing LIVE/unbuilt set
  unreachable-by-prover as every prior pass in this tree.

## 8. Shape of the fix (property, not code — reviewer's to gate, builder's to build)

`codeApplyRecord` must carry the session identity it was created under. `apply`'s record step must
recheck that identity under the SAME lock immediately before inserting, and discard the result on
mismatch — exactly the same discipline `H-code-f`'s fix discards a superseded task's result, rather
than inserting into whatever `e.applies` map happens to be live at that moment. `revert`'s wire
request must name a session (`{session, apply_id}`), checked through the same `checkSession`/D-3
mechanism `apply`/`task`/`file` already use, so a revert can never execute against an `apply_id` that
does not belong to the CURRENTLY open session — regardless of what `e.applies` contains or how it got
there.

## 9. Probe classes run this pass

- Direct in-process interleaving of the production session-lifecycle methods (`openWorkspace`,
  `closeSession`, `apply`, `revert`) under real goroutine concurrency, swept across a delay range —
  not a code read, not a single anecdotal reproduction.
- Re-read of this cycle's three accepted units' diffs (`113f73cad`, `39806089a`, `d8f29df50`,
  `7d9ad848a`) against their own CONTRACT text, looking for the seam between what each claims and what
  it observes (§1's instruction) — `G-L39-C6h`/`G-CODEn` read sound for what they claim; `G-CODEm`/
  `G-CODEo` read sound for what they claim AND raised the question this finding answers.
- Did not this pass: re-attempt `24CODE-P9`'s own still-open race (the Mirror-content read bypassing
  `m.mu`/`m.closed`) — unchanged since PASS 3's own honest "not reproduced, not cleared" record;
  nothing in this cycle's diffs touches that mechanism, so there was no new information to add.

## 10. Tripwires

Confirmed per §3 of the role prompt, this pass:

- Seal fails closed, sandbox denies network, provenance never launders, record append-only,
  no-unauthenticated-file-read — all green/unreachable-per-round exactly as `just tripwire`'s own
  output states; nothing in this pass's scope (apply/revert session identity) is one of these five,
  and nothing measured here changes any of their status.
