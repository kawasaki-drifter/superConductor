# `gates/heal` — the self-heal loop (BUILD-QUEUE Phase 5 / Track B): the frozen contract

*Written by the reviewer against `docs/01-ARCHITECTURE.md` §5 and the ALREADY-BUILT L0 decision cores,
**without reading any loop implementation** — none exists (`core/heal` is absent). Correct step-1 state
(`gates/README.md`): the gate imports the real packages and the proposed loop seam, so until the builder
lands `core/heal` it does not compile — and a gate that does not compile is RED, as intended.*

This is **Track B** of `BUILD-QUEUE.md`: it needs only `core/` (already built), is independent of the app
API, and is **not blocked on H1** (no inference model, no fixture surface). It is the highest-value move
that does not wait on the operator.

---

## What is built vs. what Phase 5 builds

The L0 decision cores are built and mutant-accepted, each with a production caller of **none** — which is
why A03 flags `Canary`, `Classify`, `Select`, `NewFlightRecorder`, `NewSlotManager`. Phase 5 builds the
**run-loop that composes them into the running recovery supervisor** (`docs/01` §5.1: the launchd-kept
watchdog). The pipeline is fully specified (`docs/01` §5, items 1–7); the loop invents no policy, it
sequences frozen cores:

```
observe (liveness + Canary)  ->  supervisor.Classify(Signal)  ->  repair.Select(Class)
   ->  repair.Broker.Execute(playbook)   [allow-list is the 2nd line of defence, §5.4]
   ->  record repair.Firing{playbook, clock()}   ->  FlightRecorder.Escalated()?  [hysteresis, §5.6]
   ->  (updates) updater.SlotManager.Deploy(health)   [blue/green auto-revert, §5.7]
```

**Home.** The loop composes `supervisor` + `repair` + `updater`; `repair` already imports `supervisor`, so
the loop **cannot** live in either without a cycle. It belongs in a new composition package — proposed
**`core/heal`** (Python-free L0 platform, `docs/05` §2), hosted by the `cmd/superd` watchdog binary
(`docs/01` §5.1). *The home is the reviewer's to confirm — same class as the L2.6 home-hole; flagged, not
unilateral.*

---

## The one invented signature — declared up front

Unlike `gates/wire` (a real-binary gate that invents no Go shape), this gate must drive the composition
through a seam that **does not exist yet**, so the contract freezes a **minimal** one, grounded in §5. The
**effects below are non-negotiable and come from the docs**; the **signature is the reviewer's proposal**
and its *naming* may be adjusted — but whatever the builder builds must exhibit these effects:

```go
package heal

// Outcome is what one heal Step DID — exposed so a gate observes the ACT, not the call (docs/04 #2,#10).
type Outcome struct {
    Class      supervisor.Class  // the classification the loop computed
    Playbook   repair.PlaybookID // the playbook Select returned for a non-Healthy class ("" if Healthy)
    Remediated bool              // the allow-listed playbook actually RAN (Broker.Execute returned nil)
    Escalated  bool              // hysteresis tripped: same playbook n-in-window -> go red, stop flapping
    Err        error             // Broker.Execute's refusal/error, surfaced (never swallowed)
}

type Loop struct { /* built from the frozen cores */ }

// NewLoop composes the built cores. clock supplies firing timestamps (repair.Firing.At is caller-
// supplied so hysteresis stays a pure function of recorded history, core/repair-broker/flightrecorder.go).
func NewLoop(broker *repair.Broker, recorder *repair.FlightRecorder, clock func() time.Time) *Loop

// Step runs one heal cycle over one observed Signal and returns what it did.
func (l *Loop) Step(ctx context.Context, s supervisor.Signal) Outcome
```

---

## The effects (what the gate asserts, all from `docs/01` §5 / `docs/02` L0)

1. **Classify + select flow through the loop, correctly.** A canary failure **with** thermal pressure
   (`Signal{Live:true, CanaryOK:false, ThermalPressure:true}`) → `Class == DegenerateByThrottle` and
   `Playbook == repair.ThermalGovern`. A canary failure **without** thermal pressure → `Class == Down`
   and `Playbook == repair.Restart`. A passing canary → `Class == Healthy`, no playbook, no firing.
   **Gated: G-HEAL-a.**
2. **A throttle NEVER selects restart.** The safety-critical invariant, `docs/02` L0.2 verbatim
   ("a throttle-classified failure must not be able to select restart" — a restart does not cool the
   chip and burns the breaker budget). Even under repeated throttle, the loop's playbook is
   `ThermalGovern`, never `Restart`. **Gated: G-HEAL-b.**
3. **Remediation is allow-list-gated — the second line of defence (§5.4).** With the selected playbook on
   the broker's allow-list, `Remediated == true` (it ran). With the selected playbook **present in the
   map but NOT allow-listed**, `Remediated == false`, `Err != nil`, and the playbook's action **did not
   run** (observe the effect, not the return — a refusal that still ran the action is the silent-effect
   lie, `docs/04` #14). **Gated: G-HEAL-c.**
4. **An oscillating loop escalates, not flaps (§5.6).** Stepping the same fault `n` times within `window`
   (via the injected clock) → `Escalated` becomes true (go red, stop healing). Controls that must **not**
   escalate: the same count spread **beyond** the window, or split across **different** playbooks, or a
   healthy service (no firings). **Gated: G-HEAL-d.**

**Blue/green auto-revert (§5.7, pipeline item 7)** is already gated at the unit level by **L0.5**
(`updater.SlotManager.Deploy` keeps `Active()` unchanged on an unhealthy candidate). The loop *wires* it;
the loop-drives-deploy integration assertion is deferred until the deploy playbook's `Run` exists (builder
territory) — recorded here so its absence reads as **deferred**, not forgotten.

---

## What "done" means for Phase 5 — and what this is NOT

Green means the **composition** holds against the real cores: a fault flows detect → classify → select →
allow-listed remediate → record → escalate, exactly as §5 specifies, driven by a real running loop. It is
the **operational-done** bar for self-heal — not unit-green (the units were already accepted). It does
**not** cover the LIVE watchdog under launchd (`cmd/superd` process supervision, thermal telemetry source)
— those are LIVE/hardware obligations (`docs/01` §5.1, thermal §5.2), owned separately.

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, so it cannot precede one. At
acceptance, after `core/heal` is green, the reviewer writes and proves at minimum: throttle→Restart
(G-HEAL-b red), remediate-without-allow-list-check (G-HEAL-c red), Escalated-ignored/never-trips
(G-HEAL-d red), Healthy-still-fires (G-HEAL-a/d red).

## Holes (recorded)

- **H-heal-a — the loop's Go signature is the reviewer's proposal, not a doc-frozen shape.** The *effects*
  are doc-grounded and firm; the `Loop`/`Outcome`/`Step` naming is adjustable. If the reviewer reshapes
  it, this contract and the gate update together — but the four effects do not move.
- **H-heal-b — `core/heal` home unconfirmed** (composition package above supervisor/repair/updater to
  avoid the import cycle). Same class as the L2.6 home-hole; the reviewer names or confirms it.
- **H-heal-c — LIVE watchdog + thermal source out of scope here** (`cmd/superd` under launchd; real
  thermal telemetry). Gated by process-supervision/thermal LIVE passes, not this in-process integration.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
