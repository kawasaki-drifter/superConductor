# `gates/superd` — the recovery supervisor daemon: real-process self-heal integration (BUILD-QUEUE Phase 5 / Track B): the frozen contract

*Written by the reviewer against `docs/01-ARCHITECTURE.md` §5, `docs/02-DELIVERABLES.md` §D-L0
(L0.1–L0.5) + §4.1, and `docs/05-REPO.md` §4 — and against the **already-built, mutant-accepted** cores
`core/supervisor`, `core/repair-broker`, `core/updater`, and the accepted composition `core/heal`
(pass 38, `517b37f`) — **without reading any daemon implementation** (none exists: `cmd/superd` is
absent). Correct step-1 state (`gates/README.md`): the gate boots the **real binary**, so until the
builder lands `cmd/superd` it is RED — as intended.*

This is the **real-process integration gate** `BUILD-QUEUE.md` Phase 5 names as the reviewer's gate:
*"inject a fault, assert the loop detects → classifies → remediates via the allow-list → escalates on
oscillation."* It is deliberately **not** `gates/heal`. `gates/heal` drove `core/heal.Loop.Step`
**in-process**, one call at a time — it proved the composition's *logic*. This gate proves the thing that
logic cannot prove about itself: that a **real, separately-running process drives that loop on a cadence
and survives a real injected fault.** Read `docs/01` §5 and `docs/02` §4.1 first; this does not restate
them.

---

## Why a real process, and why `gates/heal` is not enough

`docs/02` §4.1 is not decorative: *"The rule: an appliance gate requires a real injected fault. Kill a
real process."* The v1 failures it enumerates are **exactly** the ones an in-process `Step` test cannot
see, because they are properties of a running process, not of a pure function:

- the supervisor plist **crash-looped every 10 s forever** (the run-loop itself is broken);
- a **double-`Wait`** left the supervisor **believing it had restarted — silently, forever** (it recorded
  a restart that never re-spawned anything);
- the broker **died on concurrent map writes** (only a real scheduler surfaces it).

`gates/heal` cannot catch any of these: `Loop.Step` returning `Remediated:true` is precisely the
double-`Wait` lie made green. **This gate observes the EFFECT — a real killed process is really
re-spawned — never the loop's own report of what it did** (`docs/04` #2, #14).

---

## What is built vs. what this phase builds

The L0 cores and the loop composition are built and mutant-accepted, each with a production caller of
**none** — which is why A03 flags `supervisor.Canary`, `repair.Select` (via the loop), `Classify` (via the
loop), `NewFlightRecorder`, `updater.NewSlotManager`, and `core/heal.NewLoop`. What is **not** built, and
what this phase builds, is the **running recovery supervisor** (`docs/01` §5.1: the launchd-kept
watchdog; `docs/05` §4: the L0 process that *"health-checks the rest"*): a real host process that, on a
cadence, **observes** a supervised service, **builds a `supervisor.Signal`**, **drives** `core/heal.Loop`
against it, and **effects** the selected playbook — restart re-spawns the service; thermal-govern does
not.

The daemon invents no policy; it hosts the frozen loop and gives its playbooks real effects:

```
each tick:
  observe target  -> supervisor.Signal{Live (REAL: is the child process alive?),
                                        CanaryOK (supervisor.Canary over the target's probe),
                                        ThermalPressure (thermal telemetry)}
     -> core/heal.Loop.Step(signal)            [Classify -> Select -> allow-listed Execute -> Record -> Escalated]
        - the Restart playbook's Run RE-SPAWNS the child (a new, real process)
        - the ThermalGovern playbook's Run engages the governor and DOES NOT restart
     -> append the firing to the flight record; on Escalated, go RED and STOP healing
```

**Home.** A new host process, sibling to `cmd/scd`. `docs/05` §4 names the process `supervisor`
(*"launchd `KeepAlive`; health-checks the rest"*); it does not name a binary path. Proposed:
**`cmd/superd`** (Go, statically linkable, Python-free per `docs/01` §5.3). *The name is the reviewer's
proposal — `docs/` names the role, not the path. Flagged (H-superd-home), not unilateral.*

---

## The one invented seam — declared up front

Like `gates/heal`/`gates/operator`, this gate drives a process that **does not exist yet**, and it must
inject faults a CI box cannot produce naturally: there is **no inference model** to make a canary
degenerate and **no real thermal telemetry** to walk to Heavy (both are LIVE — `[[a03-red-is-expected-ledger]]`,
`docs/02` L0.6). So the contract freezes a **minimal injection seam**, grounded in the existing `.run/`
convention (`docs/05` §4). **The EFFECTS below are non-negotiable and come from the docs; the wire is the
reviewer's proposal** and may be reshaped by agreement **before green** (H-superd-shape), after which it
freezes.

`cmd/superd` is started with a run directory and a supervised-target command, via environment (the
reviewer's proposed wire):

| env var | meaning |
|---|---|
| `SUPERD_RUN_DIR` | dir superd reads/writes: `probe.json` (in), `flight.jsonl` (out) |
| `SUPERD_TARGET_CMD` | the command superd **spawns and keeps alive** (the supervised service). superd re-spawns it when the Restart playbook fires. |
| `SUPERD_TICK` | health-check cadence, a Go duration (e.g. `100ms`) — so the gate is not slow |
| `SUPERD_HYST_N`, `SUPERD_HYST_WINDOW` | the hysteresis threshold passed to `NewFlightRecorder(n, window)` |

**The split that keeps it honest — liveness is REAL, the canary verdict is INJECTED:**

- **`Live`** is the real state of the real child process superd spawned. The gate **kills a real process**
  (`docs/02` §4.1) and superd's own liveness check must notice. Nothing about liveness is faked.
- **`CanaryOK` and `ThermalPressure`** are read each tick from `SUPERD_RUN_DIR/probe.json` —
  `{"canary": "<response>", "latency_ms": <int>, "thermal": <bool>}` — the injectable stand-in for
  probing a real service. superd computes `CanaryOK = supervisor.Canary(probe.canary, latency)`. Absent
  `probe.json` ⇒ the target is treated **healthy** (golden canary answer, no thermal). *The real
  golden-answer canary against a live model, and the real `thermal_pressure` walk, are LIVE — this is the
  same key-independent carve-out `gates/operator` made for the SE key and the L2.3 zero-scan.*

**The flight record** (`SUPERD_RUN_DIR/flight.jsonl`, JSON-per-line — `docs/01` §5.5 "structured,
local-only, offline-auditable"): one `{"id": "restart"|"thermal-govern", "at": "<rfc3339>"}` per firing
that actually RAN, and a terminal `{"escalated": true}` when hysteresis trips. This is the offline audit
trail; the gate reads it to observe *which* playbook fired.

The gate observes **re-spawn** independently of superd's own record: it points `SUPERD_TARGET_CMD` at a
worker that **appends its own PID to an incarnations file on every (re)start** — so a new line is a new
real process, proof the child was genuinely re-spawned and not merely reported restarted (the double-`Wait`
lie). The incarnations file is the gate's, not part of superd's contract.

---

## The effects (what the gate asserts — all from `docs/01` §5 / `docs/02` D-L0 §4.1)

1. **A real killed process is really re-spawned: `Down` ⇒ restart, driven by a running loop.** superd
   spawns the target; the gate SIGKILLs the real child PID; within budget a **new incarnation appears**
   (the child was really re-spawned) **and** `flight.jsonl` gains a `restart` firing. A superd that
   records a restart but never re-spawns (the v1 double-`Wait` "believed it restarted") is RED for the
   missing incarnation; a superd whose loop never notices the death is RED for the missing everything.
   This is the wiring `gates/heal` could not prove. **Gated: G-SUPERD-a.**
2. **A throttle drives the governor and NEVER a restart (the safety-critical invariant, `docs/02` L0.2
   verbatim).** With the child **alive** (not killed), the gate injects `probe.json` with a **failing
   canary AND `thermal: true`**. Within budget `flight.jsonl` gains a `thermal-govern` firing, gains
   **no** `restart` firing for this fault, and the child's **incarnation count is UNCHANGED** — it was not
   restarted. A restart under throttle (a new incarnation, or a `restart` firing) is RED: *restarting a
   throttled model does not cool the chip; it burns the breaker budget against a problem restart
   structurally cannot solve* (`docs/01` §5.2). This is the one invariant this whole tier exists to hold.
   **Gated: G-SUPERD-b** (the load-bearing effect).
3. **An oscillating fault escalates, it does not flap (`docs/01` §5.6 / `docs/02` L0.4).** With
   `SUPERD_HYST_N=2` over a small window, the gate kills the child **twice** within the window. Within
   budget `flight.jsonl` gains `{"escalated": true}`, and **after** it superd **stops re-spawning** — the
   incarnation count freezes; a further kill produces **no** new incarnation. A supervisor whose
   incarnation count keeps climbing past escalation is *self-thrashing, not self-healing* (`docs/01` §5.6)
   and is RED; one that never escalates is RED. **Gated: G-SUPERD-c.**

---

## What "done" means for this slice — and what this is NOT

Green means a **real running supervisor process** drives the frozen loop against a real supervised target
and exhibits the three effects: a real killed process is really restarted, a throttle governs and never
restarts, and an oscillation escalates rather than flaps. It is the **operational-done** bar for self-heal
at the process level — not unit-green (the cores + `core/heal` were already accepted). It **discharges the
consumers** of the six self-heal A03 seams in code (`Canary`, `Classify`/`Select` via the loop,
`NewFlightRecorder`, `NewSlotManager`, `core/heal.NewLoop`); their flip to **A03-green** +
`/v1/status = exercised` clears only when a **shipped `just run` topology** has superd supervising the
real services (Phase 7 close-out). `cmd/superd` is a `main` with no exported API, so it adds nothing to the
A03 ledger itself. Recorded so its absence reads **deferred**, not forgotten (`[[a03-red-is-expected-ledger]]`).

It does **NOT** cover, and these are owned elsewhere (LIVE / other slices):

- **The semantic canary catching a loaded-but-degenerate model against a real golden answer (L0.1
  headline, "port responds must not pass").** In CI there is no model to be degenerate, so the canary
  **verdict** is injected (`probe.json`); `supervisor.Canary`'s *intrinsic* correctness (golden-answer
  match + latency bound) is gated at its **L0.1 unit**. This gate proves the daemon **acts on** the verdict
  (G-SUPERD-b injects a canary failure), never that `Canary` computes it. Real canary against a live model
  is **LIVE**.
- **Blue/green auto-revert at the process level (L0.5).** `updater.SlotManager.Deploy`'s auto-revert
  (Active unchanged on an unhealthy candidate) is gated at the **L0.5 unit**. The daemon *wires* it; the
  loop-drives-deploy assertion needs the deploy playbook's `Run` over a real staged artifact — **deferred
  here exactly as `gates/heal` deferred it** (H-heal "blue/green … deferred until the deploy playbook's
  `Run` exists"), pointing to L0.5. Recorded so its absence reads deferred, not forgotten.
- **launchd `KeepAlive` / crash-loop survival of `superd` ITSELF (`docs/01` §5.1).** The OS keeping the
  watchdog alive across its own crash is process supervision by launchd — **LIVE**, not a Go CI gate. This
  gates the loop superd **runs**, not the OS keeping superd running.
- **Real thermal telemetry (`docs/02` L0.6, LIVE).** `ThermalPressure` is injected; the recorded
  `thermal_pressure` Nominal→Moderate→Heavy walk on the target hardware is L0.6, Dave's LIVE validation.
- **The full four-process topology (`docs/05` §4).** Today only `cmd/scd` exists; `router`/`knowledge`/
  `agent` are not yet separate supervised processes (Track A). superd supervising the **real** services is
  **Phase 7**; this gate proves the supervisor's loop against a **controllable** supervised target, which
  is what discharges the self-heal seams in code (H-superd-topology).

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, so it cannot precede one. At
acceptance, after `cmd/superd` is green, the reviewer writes and proves at minimum: **restart records but
never re-spawns** (the double-`Wait` — G-SUPERD-a red); **throttle selects restart** / the loop ignores
`ThermalPressure` so a throttle re-spawns (G-SUPERD-b red); **`Escalated` is ignored so the loop keeps
re-spawning forever** (G-SUPERD-c red); **the run-loop ticks once and stops** / never observes liveness
(G-SUPERD-a red).

## Holes (recorded)

- **H-superd-home — `cmd/superd` is the reviewer's proposed path.** `docs/05` §4 names the *role*
  (`supervisor`, launchd-kept, health-checks the rest); it names no binary path. `cmd/superd` parallels
  `cmd/scd`. The role is doc-frozen; the path is adjustable.
- **H-superd-shape — the injection wire is the reviewer's proposal.** The env vars, `probe.json`,
  `flight.jsonl`, and the incarnations-file observation are the reviewer's minimal seam. The three
  **effects** (real re-spawn on Down; governor-never-restart on throttle; escalate-not-flap on
  oscillation) are doc-frozen and do not move. If the builder needs a different wire, it flags it and the
  reviewer moves this contract and the gate **together before green** — the same clause as `gates/heal`
  H-heal-a and `gates/operator` H-op-signature. After green, frozen.
- **H-superd-topology — superd supervises a controllable target here, not the real four processes.**
  `router`/`knowledge`/`agent` are Track A and not yet separate processes; superd supervising the shipped
  services (and the seams' flip to A03-green) is **Phase 7**. This gate proves the loop against an
  injectable target — the model-free, doc-decided part that stands up the daemon.
- **H-superd-canary-verdict — liveness is real; the canary verdict + thermal are injected.** No model / no
  real thermal in CI; recorded under "what this is NOT" above. The real golden-answer canary (L0.1) and
  real thermal (L0.6) are LIVE.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-23 | `TestGSuperdB` re-spawn check: the single-shot `incarnationCount()` read became a `waitIncarnations(before+1, react)` poll. | The reviewer's first-ever full `--apply-all` across all gate dirs caught `gsb-govern-secretly-restarts` passing **GREEN ~1/3 of runs**: `ThermalGovern`→`spawn()` appends the new worker's PID **asynchronously**, racing the one-shot read taken right after the `thermal-govern` flight line (TOCTOU). Polling returns instantly on a real re-spawn (reliable RED) and waits out the window returning `before` on correct code (which never re-spawns). Strengthens the gate. `docs/06` §3 reopen; `REVIEW-frontier-executed-mutant-audit.md`. |
