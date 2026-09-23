# AUDIT-FINDINGS-2026-09-23-24EVAL-P3 — PROVER PASS 195

## Where

`scripts/eval-run.sh` lines 376-395 (the "EV7: its own process, not the lane's session" block);
`gates/eval-runner/CONTRACT.md` §9 ("EV7 — its own process, not the lane's session"); `docs/00-PRODUCT.md`
§6, 2026-09-23 row ("EV7 ... runs as its OWN process so a multi-hour eval is not killed by a session
watchdog (the likely HOLE-1 cause)"); gate `gates/eval-runner/g_ev7_process_test.go:37-69`
(`TestGEV7_SurvivesKillingStartingProcess`).

## Property claimed

CONTRACT §9: "The runner returns (`STARTED` line, exit 0) before the registered script has necessarily
finished — it detaches the actual eval execution (however the builder implements that: `setsid`, `disown`,
a double-fork) so that **killing the process `scripts/eval-run.sh` itself spawned does not kill the eval**."
`docs/00` states the general form: the eval "is not killed by a session watchdog." Both the CONTRACT
heading and the docs/00 row assert the general property — survives the *session* being torn down, not one
narrow kill shape.

## Effect measured

Read `scripts/eval-run.sh:376-395` first: the actual implementation is a bare `sh -c '...' & ` — **none**
of the three mechanisms the CONTRACT names as acceptable (`setsid`, `disown`, double-fork) are used. No
`setsid`, no `Setpgid`, nothing that gives the background eval its own process group.

Built a structural mimic of that exact block (same `sh -c '...' &` shape, background process writing to an
out file after a sleep) as a disposable script under `scripts/` (deleted before this pass ended;
`git status --short` confirmed clean — no residue). Measured, live, on this box:

- **Control (matches the accepted gate's own scenario):** launched the mimic, then killed only the single
  PID of the launching process (`kill -TERM <pid>`, no `-` prefix) — the background child, in a different
  PID but SAME process group, survived and finished normally. This reproduces `TestGEV7_SurvivesKillingStartingProcess`'s own passing result and confirms my mimic is faithful, not a strawman.
- **The gap:** captured the background child's actual process group with `ps -o pgid=` — it is **identical**
  to the launching script's own PGID (measured twice, e.g. parent pid=97920 pgid=97916 / child pid=97925
  pgid=97916). Then sent `SIGTERM` to the **process group** (`kill -TERM -<pgid>`, negative PID = whole
  group — POSIX standard signal-to-group semantics, not an unusual invocation) immediately after launch,
  while the child was still mid-`sleep`. Result: the child **never produced its output file** — it died with
  the rest of the group, confirmed after waiting past its full sleep window (control run without the
  group-kill reliably produced the file; the group-killed run never did, across a repeat).

So: EV7 survives a kill of the single starting PID (exactly what the accepted gate tests) but does **not**
survive a kill of the process group the starting PID belongs to — and the background eval is, by
construction, a member of that same group, because nothing ever moved it out.

**This is not a hypothetical kill shape for this project specifically — it is the one already documented
elsewhere in this repo as the standard way a supervised job here gets torn down.**
`services/sandbox/sandbox.go:529,541` (and the containment gate it backs, `gates/hostile-job`) describes
`killGroup` as the enforcement mechanism for terminating a job this codebase supervises, and separately
documents `setsid()` as the way a *hostile* job **escapes** `killGroup` ("a job that forks, setsid()s out
of the process group `killGroup` kills... its pgid is its own, so `killGroup` cannot name it"). EV7 is the
mirror image of that same fact pattern, unintentionally: it needed to escape a process-group-wide
termination to deliver its stated property, has the exact escape mechanism (`setsid`) named in its own
CONTRACT as an acceptable implementation choice, and does not use it.

## Why the gate and its mutant both missed it

`gates/eval-runner/g_ev7_process_test.go:59`: `cmd.Process.Kill()` — Go's `os.Process.Kill()` sends
`SIGKILL` to exactly the one PID `exec.Cmd` tracks, never the process group (that would require
`SysProcAttr.Setpgid` plus a negated-PID `syscall.Kill`, which the test does not do). The CONTRACT is
explicit and self-aware about this narrowing (§9(b): "sends SIGKILL to the PID... not a process group,
exactly the scenario 'killing the starting shell'") — the gate is honestly scoped to what it tests, but
the CONTRACT heading and docs/00's prose both state the *general* property ("its own process, not the
lane's session" / "not killed by a session watchdog"), not the narrower "survives a single-PID kill of the
starting shell only" claim the gate actually proves. No mutant targets "kill the group instead of the PID"
because the CONTRACT never named group-kill as a variation axis to begin with — structurally the same gap
D-20 just corrected for EV2 (a proxy — "committed at HEAD" / "killed by PID" — standing in for a broader
prose claim — "actor-independent" / "survives the session" — that was never fully translated into what the
gate checks), on a different EV this time.

## Reachability / blast radius

Directly relevant to the P21 pin: EV7 exists specifically because "a lane hit the sandbox wall running the
120-control instrument inline (HOLE-1)... the likely HOLE-1 cause" (`docs/00`, EV7's own justification) —
i.e., EV7 is meant to make exactly the long-running, multi-hour eval survive whatever tore down the
inline attempt. If "the lane's session" is ever torn down by a process-group-wide signal or a
foreground-process-group SIGHUP (the standard shell/terminal/job-control teardown shape, and — per
`services/sandbox/sandbox.go`'s own `killGroup` — this project's own documented supervision mechanism for
jobs it runs), the detached eval dies with it, silently reproducing the exact failure EV7 was built to
prevent, while looking like it should have survived (the CONTRACT's own language says it does). Reach is
HIGH conditional on how the actual session watchdog terminates a lane's process tree; I could not verify
that mechanism directly from inside this sandboxed session (out of scope for a prover probe — it is host
harness behavior, not a file in this repo), so I am not asserting the watchdog definitely uses a
group-kill, only that (a) the codebase's own adjacent unit documents group-kill as the way this project
supervises jobs, (b) EV7's own CONTRACT gate deliberately narrows to the one kill shape that is *not* that,
and (c) the general prose claim in a frozen `docs/00` row is broader than what either fact supports.

## Cleared

The gate's own claimed scenario (single-PID kill of the starting shell) reproduces correctly — not a
misreading of the CONTRACT, a real, narrower-than-advertised property that holds exactly as gated.

## Shape of the fix (property for the reviewer to gate, not code)

Either (a) implement one of the three mechanisms the CONTRACT already names as acceptable (`setsid`,
`disown` in a shell sense, or a double-fork) so the background eval genuinely leaves the launching
process's group, and extend the EV7(b) gate with a second, group-kill variant of
`TestGEV7_SurvivesKillingStartingProcess` (send the signal to `-pgid`, not just the PID) as the real
regression backstop; or (b) if group-kill survival is not actually needed (e.g., if the real harness never
tears down by process group), narrow CONTRACT §9's and docs/00's prose to the true, gated claim — "survives
a kill of the exact PID `scripts/eval-run.sh` itself was launched as; does not claim survival against a
process-group-wide signal" — the same shape of correction D-20 already made for EV2, so the frozen doc does
not carry a broader guarantee than what was built.
