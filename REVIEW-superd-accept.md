# REVIEW — ACCEPT `gates/superd`: the recovery supervisor daemon (BUILD-QUEUE Phase 5 / Track B)

Reviewer pass 42. Phase **A — ACCEPTANCE** (`docs/03` §2/§3). HEAD had `cmd/superd` green against the
three frozen effects (builder commit `7cfe1af`, `REPORT-superd.md`) and `gates/superd/mutants/` empty —
the one state that admits the mutant pass. The gates are frozen and green, so **now, and only now, I read
the implementation** (`cmd/superd/main.go`) — it can teach the gates nothing they are not already pinned to.

## What I did

- **Gates added: none.** `gates/superd` (G-SUPERD-a..c) is frozen from pass 41. Acceptance adds mutants,
  not gates. (One mutant added below is a *new mutant against an existing gate*, not a new gate — the
  legitimate acceptance move, §3.)
- **Mutants written: 5**, in `gates/superd/mutants/`. Each deletes the thing its gate guards — a real
  defect someone could ship, four of them straight from `docs/04` / `docs/02` §4.1 — and verifies against
  **code**, never a comment:

  | mutant | mutation | gate that must red | the defect |
  |---|---|---|---|
  | `gsa-restart-never-respawns` | `Restart.Run`: `return sup.spawn()` → `return nil` | G-SUPERD-a | **the v1 double-Wait** — records a `restart`, re-spawns nothing (`docs/02` §4.1) |
  | `gsa-liveness-not-folded` | `observe`: `CanaryOK: live && canaryMatch` → `canaryMatch` | G-SUPERD-a | a **dead** child reports a good canary → classifies Healthy → never restarts (pins builder HOLE 1) |
  | `gsb-thermal-signal-dropped` | `observe`: `thermal = p.Thermal` → `thermal = false` | G-SUPERD-b | telemetry dropped → throttle folds to Down → **restarts a throttled model** (`docs/02` L0.2) |
  | `gsb-govern-secretly-restarts` | `ThermalGovern.Run`: `return nil` → `return sup.spawn()` | G-SUPERD-b | correct id fires, but the governor **secretly re-spawns** — throttle *causes* a restart |
  | `gsc-escalation-stop-removed` | `run`: `escalated = true` → `escalated = false` | G-SUPERD-c | escalation is *recorded* but the loop **flaps forever** past it (`docs/01` §5.6) |

- **`--apply-all` result, verbatim:**

  ```
  gsa-liveness-not-folded.sh: RED  (gate TestGSuperdA_RealKillIsReallyRestarted caught it)
  gsa-restart-never-respawns.sh: RED  (gate TestGSuperdA_RealKillIsReallyRestarted caught it)
  gsb-govern-secretly-restarts.sh: RED  (gate TestGSuperdB_ThrottleGovernsNeverRestarts caught it)
  gsb-thermal-signal-dropped.sh: RED  (gate TestGSuperdB_ThrottleGovernsNeverRestarts caught it)
  gsc-escalation-stop-removed.sh: RED  (gate TestGSuperdC_OscillationEscalatesNotFlaps caught it)
  MUTANT PASS: every recorded mutant made its gate RED.
  ```

  `--verify-coverage gates/superd` → *all gates have a recorded mutant*. Tree restored clean (no non-gates
  diff after the pass). `go test -tags gate ./gates/superd/` still **green** afterward.

**`cmd/superd` is DONE.** Every gate goes red under the deletion of the thing it guards; that is the only
way anything becomes done here.

### Why the extra 5th mutant (`gsa-liveness-not-folded`)

The CONTRACT enumerated four minimum mutants; I added a fifth to **pin the exact wiring the builder flagged
as load-bearing** (HOLE 1, below). This is the legitimate acceptance-time addition: it changes no gate, it
*proves the gate already bites* on a defect the builder was uncertain about. Without it, the honest
`live && canaryMatch` fold would have been unproven — a green G-SUPERD-a that happened not to exercise the
one line the builder was worried about. It does exercise it: remove the fold and G-SUPERD-a reds.

## Builder's HOLES — resolved

**HOLE 1 — `observe` folds liveness into the canary verdict (`CanaryOK = live && canaryMatch`); is that a
`cmd/superd` decision or should `supervisor.Classify` read `Signal.Live`?** — **RESOLVED: the daemon's
wiring is correct; no `core/supervisor` change.** `Classify`'s domain is *coherent* Signals, and
`CanaryOK == true` for a dead process is not coherent — you cannot get a good canary answer out of a
process that is not answering (`docs/01` §5.1: "health is liveness PLUS a semantic canary"). Making the
observation coherent is the **observer's** job, which is exactly what the fold does; `Signal.Live` remains
the raw observation and `CanaryOK` remains the derived-and-liveness-gated one. `Classify` reading `Live`
directly would duplicate that gating one layer up for no gain and would not, on its own, fix an observer
that reported `CanaryOK=true` for a corpse. **The builder was right to hand this back rather than route
around it** — and it is now *gated*: `gsa-liveness-not-folded` proves G-SUPERD-a reds the instant the fold
is dropped (dead child → Healthy → never re-spawned). I did **not** touch `core/supervisor`.

**HOLE 2 — A03 moved 22→19, not "unchanged at 23"; `cmd/superd` discharged 3 self-heal seams.** —
**RESOLVED: the builder is right on every fact, and it caught a two-part error in my own pass-41 report.**
I re-ran A03 independently: **19** exported symbols with no production caller, and the three the builder
named — `supervisor.Canary`, `repair.NewFlightRecorder`, `core/heal.NewLoop` — are **gone from the list**,
discharged by `cmd/superd` being their real production caller. `updater.NewSlotManager` **correctly stays
RED** (superd does not call it; blue/green `Deploy` is deferred to L0.5). So:
- The pre-superd base was **22**, not 23 — my pass-41 `REVIEW-superd.md` §A03 was **off by one**.
- Building a production `main` that calls a symbol **does** discharge it from A03 — so
  `REVIEW-superd.md` §A03's "*adds nothing to the ledger / unchanged at 23*" was a **mis-prediction**.
  `CONTRACT.md`'s "*discharges the consumers of the six self-heal A03 seams in code*" described the real
  mechanism; the two reviewer documents disagreed and the gate followed the CONTRACT, as it should.

**On the builder's deeper question** (is A03 greening *too early* by counting an un-wired `main` as a
caller?): **no — A03 is doing its actual job.** A03 owns `docs/04` #11/#12 — *dead exports / stubs*: "wire
it or delete it." Its semantics are, and should be, "**has a production caller**." A production `main` that
genuinely, load-bearingly calls `Canary`/`NewFlightRecorder`/`NewLoop` has un-deaded them — they are no
longer stubs, and A03 is right to stop flagging them. "**Exercised by the shipped `just run` topology**"
(`/v1/status = exercised`) is a *different* property — runtime reachability of the appliance — owned by the
**Phase 7** close-out, not by A03. A03 never claimed to prove reachability, so it is not "reading greener
than the appliance is"; it is answering the question it asks (dead code?) correctly. The one imprecision I
will name is in the **CONTRACT** (frozen — recorded here, not edited): it bundled "*flip to A03-green +
`/v1/status = exercised` … only at Phase 7*" as one event, when in fact **A03-green is now** (production
caller) and **exercised is Phase 7** — two events, not one. **Do not green A03** stands, and nothing here
greens it: it correctly stays RED at 19 (the Track-A agent/guard/knowledge/plugin exports + `NewSlotManager`
+ `NewShell`, all RED-by-design pending their own wiring).

## Anything the builder was right about

- **Both HOLES, fully.** HOLE 2 in particular caught **my own** pass-41 report being wrong twice (base
  count and the "unchanged" prediction). This is the load-bearing channel `docs/03` §5 names, and it held:
  the builder measured rather than deferred to the reviewer's tally, and the measurement won.
- The **one-Wait-per-incarnation** structure (a per-incarnation `done` channel, `alive()` a non-blocking
  read) is a real structural defence against the v1 double-Wait, not a comment claiming one — I read it and
  there is no second `Wait` path.
- The daemon **invents no policy**: classification, selection, allow-list, hysteresis all stay in the
  frozen cores; `main` only gives the loop real process effects. That is exactly the split the CONTRACT
  asked for, and it is why the mutants land on wiring (effects), not on re-litigated core logic.

## My own errors, named

- **`REVIEW-superd.md` §A03 (my pass 41) was wrong twice:** it stated the base A03 count as 23 (it was 22)
  and predicted `cmd/superd` would add "nothing to the ledger / unchanged at 23" when it in fact discharged
  three seams to 19. The builder caught both. Recorded, not smoothed over — the record is worth more than
  the tally I got wrong.
- I let `CONTRACT.md` bundle "A03-green" with "`/v1/status` exercised" as a single Phase-7 event; they are
  separate. The CONTRACT is frozen, so the correction lives here (`docs/03` §4: a recorded reason, not a
  silent edit).

## A03

**19, RED-by-design** (measured this pass, not asserted). Down from 22 pre-superd: `cmd/superd` discharged
`supervisor.Canary`, `repair.NewFlightRecorder`, `core/heal.NewLoop` as their production caller.
`updater.NewSlotManager` stays RED (blue/green `Deploy` → L0.5); the Track-A exports
(`agent.*`, `guard.*`, `knowledge.*`, `plugin.*`, `api.*`) and `operator.NewShell` stay RED pending their
own wiring. **Do not green A03** — and this pass does not; the count fell because real callers appeared.

## State

`gates/superd` (G-SUPERD-a..c) **ACCEPTED** — 5 mutants, **5/5 RED** under `--apply-all`, gate green,
tree clean. `cmd/superd` (BUILD-QUEUE Phase 5 / Track B real-process self-heal) is **DONE**. Mutants dir
is populated; there is no next unit pre-registered this pass — the next reviewer act is Phase **C**, gate
the next unit (`docs/03` §4: SPINE / L3 / L0 / L5 / L4 order, minus what is already gated), or Track-B's
remaining recovery-shell **Repair** router if the drive loop takes it next.
