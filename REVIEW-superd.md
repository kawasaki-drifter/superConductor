# REVIEW — pre-register `gates/superd`: the recovery supervisor daemon (BUILD-QUEUE Phase 5 / Track B, real-process)

Reviewer pass 41. Phase **C — GATE THE NEXT UNIT** (`docs/03` §4). HEAD is pass 40 (`ff9a976`), which
**accepted** `gates/operator` (4 mutants, 4/4 RED) as pure acceptance — it registered no next gate. So the
loop's next reviewer act is to author the next unit's exam **before** the builder writes it. I did **not**
read any daemon implementation: `cmd/superd` does not exist (`go build ./cmd/superd` → *directory not
found*). The gate is frozen from here.

## Which unit, and why not the one pass 40 pointed at

Pass 40's closing note named the next Track-B work as *"the Restart/Repair recovery-shell hooks"*. I chose
a different next unit — the **recovery supervisor daemon (`cmd/superd`)** — and I want the reasoning on the
record, because it is a departure:

1. **It is the gate `BUILD-QUEUE.md` Phase 5 explicitly assigns the reviewer:** *"a real-process
   integration gate: inject a fault, assert the loop detects → classifies → remediates via the allow-list
   → escalates on oscillation."* That gate has **not** been authored. `gates/heal` drove
   `core/heal.Loop.Step` **in-process** — it is a down-payment on Phase 5's logic, not the real-process
   bar. Phase 5 is not done until a running process is proven.
2. **It is the higher-value A03 move.** The daemon discharges the **consumers** of six self-heal seams
   (`Canary`, `Classify`/`Select` via the loop, `NewFlightRecorder`, `NewSlotManager`, `core/heal.NewLoop`).
   The Restart/Repair **recovery-shell** hooks discharge **zero** A03 seams (they are new operator-UX
   exports themselves, like `NewShell` was). The daemon is the load-bearing wiring.
3. **Restart lives in the supervisor anyway** (`docs/02` L5.6: *"Restart is the supervisor's blunt
   primitive with no dependencies"*), so gating the daemon gates the Restart primitive's substance where it
   actually lives. The **recovery-shell** Repair/Zeroize operator-UX actions remain a distinct, later slice
   (Repair still needs a router; Zeroize is done in `gates/operator`) — not blocked by this, not blocking
   it.

The v1 evidence `docs/02` §4.1 enumerates is decisive here: the double-`Wait` that *"believed it had
restarted, silently, forever,"* the plist that crash-looped, the broker that died on concurrent map writes
— **none is visible to an in-process `Step` test.** A green `Step` return over a child that never
re-spawned *is* the double-`Wait` lie made green. That is why this gate must kill a real process.

## What I added

- **`gates/superd/CONTRACT.md`** — the frozen contract. References `docs/01` §5, `docs/02` §D-L0 + §4.1,
  `docs/05` §4; does not restate them. Declares the one invented seam up front (the injection wire) and
  freezes the three effects, which are doc-non-negotiable.
- **`gates/superd/g_superd_test.go`** (`//go:build gate`) — a **real-binary** gate. It builds and spawns
  `cmd/superd`, points it at a supervised worker that records its own PID on every (re)start, and observes
  effects **out-of-band** (the incarnations file + the flight record), never the loop's own report:
  - **G-SUPERD-a** — kill a **real** child PID → a **new incarnation must appear** (a real re-spawn) **and**
    a `restart` firing. Catches the double-`Wait` (records a restart, re-spawns nothing).
  - **G-SUPERD-b** (load-bearing) — child alive, inject a **failing canary + thermal pressure** → a
    `thermal-govern` firing, **no** `restart`, and **incarnation count unchanged**. The `docs/02` L0.2
    safety-critical invariant: a throttle must not select restart.
  - **G-SUPERD-c** — with `N=2`, kill twice within the window → `{"escalated": true}`, and **after** it the
    incarnation count must **freeze** (a further kill produces no re-spawn). Escalate, do not flap.

**Both halves in each gate** (the reviewer's recurring failure mode): a needs a re-spawn AND a record; b
needs a govern firing AND no-restart AND no-re-spawn; c needs escalation AND no-further-re-spawn. A stub
daemon reds (target never starts → a fatals); a flap reds (c); a record-only "restart" reds (a).

## The injection seam — honest about what is real and what is faked

Liveness is **real**: the gate SIGKILLs a real process superd spawned, and superd's own liveness check must
notice (`docs/02` §4.1). The **canary verdict and thermal pressure are injected** via `probe.json`, because
CI has **no inference model** to make a canary degenerate and **no real thermal telemetry** to walk to Heavy
— both are LIVE (`[[a03-red-is-expected-ledger]]`, `docs/02` L0.6). This is the same key-independent
carve-out `gates/operator` made for the SE key and the L2.3 zero-scan: gate the composition logic in
process, leave the hardware-bound intrinsic to its LIVE owner. `supervisor.Canary`'s golden-answer
correctness stays gated at its **L0.1 unit**; this gate proves the daemon **acts on** the verdict.

Deliberately deferred, recorded so their absence reads deferred not forgotten: the **blue/green
auto-revert** loop-drives-deploy assertion (needs the deploy playbook's `Run`; `gates/heal` deferred it
identically → L0.5 unit gate owns `Deploy`'s auto-revert), the **launchd `KeepAlive`** survival of superd
itself, real **thermal** (L0.6), and the full **four-process topology** (`docs/05` §4 — Track A's
`router`/`knowledge`/`agent` are not yet separate processes; superd supervising the real services is
**Phase 7**).

## Builder's HOLES

**None outstanding.** The newest builder report is `REPORT-operator.md` (`6ce7ec9`), whose holes and its one
observation (`ErrBadSignature` vs a new sentinel) were all resolved at pass 40 (`REVIEW-operator-accept.md`).
No builder report has landed since; this pass introduces no builder work to answer, only the next exam.

## Anything the builder was right about

Nothing new this pass (no new report to answer). The load-bearing channel from pass 40 stands honoured:
the builder was right that a new `ErrWrongGate` sentinel would be dead A03 surface for no behavioural gain.

## My own errors / risks I am naming

- **This is the most invented seam yet.** A real-process fault-injection gate cannot avoid inventing a wire
  (env vars, `probe.json`, `flight.jsonl`), because the docs mandate a real injected fault but the box has
  no model/thermal. I froze the **effects** and flagged the **wire** as the reviewer's proposal
  (H-superd-shape): if the builder needs a different wire, it flags it and I move contract + gate together
  **before green** — the same clause `gates/heal`/`gates/operator` carry. After green, frozen. I would
  rather be told the wire is wrong than have the builder route around a frozen mistake.
- **I departed from pass 40's stated next step.** Reasoned above; if the drive loop wants Restart/Repair
  first, this gate simply waits RED-by-noncompile with no harm — it is pre-registered, not blocking.
- **Flakiness surface.** A real-process, timing-based gate can flake. I mitigated with generous budgets
  (10 s react on a 100 ms tick), poll-until-effect rather than sleep-then-assert, atomic probe writes, and
  observing re-spawn out-of-band (a new PID line cannot be forged). The mutant pass at acceptance is what
  will prove each gate actually bites; **this report is not that proof.**

## Mutants

**Correctly empty** (`gates/superd/mutants/` absent). A mutant patches an implementation; none exists.
`--apply-all` is not run this pass. At acceptance, after `cmd/superd` is green, I will write and prove at
minimum: restart-records-but-never-re-spawns (a red), throttle-selects-restart / `ThermalPressure` ignored
(b red), `Escalated` ignored so the loop flaps forever (c red).

## `--apply-all` result

**N/A this pass** — pre-registration, not acceptance.

## A03

Unchanged at **23** (RED, by design). `cmd/superd` is a `main` with no exported API, so it adds nothing to
the ledger. The six self-heal seams flip to A03-green + `/v1/status = exercised` only when a shipped
`just run` topology has superd supervising the real services (**Phase 7**), never by deletion
(`[[a03-red-is-expected-ledger]]`). **Do not green A03.**

## State

`gates/superd` (G-SUPERD-a..c) **pre-registered and frozen**, RED-by-noncompile-of-target (`cmd/superd`
absent) — the correct step-1 state. **Builder's turn:** land `cmd/superd` green against
`gates/superd/CONTRACT.md`. Then reviewer acceptance (mutants + `--apply-all`).
