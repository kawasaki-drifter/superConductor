# REVIEW — Q1: L0.5 slot-swap remediation wired into superd (ACCEPTANCE mutant pass)

**Phase:** §3, acceptance. `gates/superd-deploy` was GATED gate-first (`REVIEW-Q1-L0.5-deploy.md`), the
builder landed the deploy path to green (`REPORT-Q1-L0.5-deploy.md`, `be3816b`), and `mutants/` was empty.
This pass writes and runs the mutant pass that makes the green sufficient. HEAD at start `8c7153c`.

## Result — UNIT DONE

`gates/superd-deploy`: **5/5 gates GREEN** (baseline `go test -tags gate -count=1 ./gates/superd-deploy/`
→ `ok … 5.290s`) and **6/6 recorded mutants RED**. Verbatim `--apply-all`:

```
  gdeploy-a-never-swaps.sh: RED  (gate TestGDeployA_HealthyDeploySwitchesThroughBroker caught it, -tags 'gate')
  gdeploy-a-slotswap-not-allowlisted.sh: RED  (gate TestGDeployA_HealthyDeploySwitchesThroughBroker caught it, -tags 'gate')
  gdeploy-b-swaps-regardless-of-health.sh: RED  (gate TestGDeployB_UnhealthyDeployAutoReverts caught it, -tags 'gate')
  gdeploy-c-fresh-manager-per-deploy.sh: RED  (gate TestGDeployC_RevertKeepsCurrentActive caught it, -tags 'gate')
  gdeploy-d-escalation-ignored.sh: RED  (gate TestGDeployD_OscillationEscalatesNotFlaps caught it, -tags 'gate')
  gdeploy-e-deploy-shadows-liveness.sh: RED  (gate TestGDeployE_DeployPreservesLivenessRestart caught it, -tags 'gate')
MUTANT PASS: every recorded mutant made its gate RED.
```

Tree clean and HEAD unchanged after the pass (the runner temp-commits/restores each mutant). This
**discharges the `updater.NewSlotManager` A03-dead row** — `SlotManager` gains its first production caller;
A03 floor drops by one.

## The six mutants (each deletes the thing its gate guards; a real shippable defect)

| mutant | mutation (against CODE) | reds |
|---|---|---|
| `gdeploy-b-swaps-regardless-of-health` | `return d.pending` → `return true` — health verdict hardwired healthy | G-DEPLOY-b: unhealthy deploy PROMOTES a broken slot, no revert (the deadliest defect; `docs/04` #14). Same as the builder's throwaway teeth-check, now recorded. |
| `gdeploy-a-never-swaps` | `return d.pending` → `return false` — health verdict hardwired unhealthy | G-DEPLOY-a: a healthy deploy never reaches `b`; the update mechanism is dead. |
| `gdeploy-a-slotswap-not-allowlisted` | drop `slotSwap` from the broker allow-list slice | G-DEPLOY-a: `Execute(slotSwap)` refused → revert branch → served stuck on `a`. This is the mutant that gives "through the allow-listed broker" real teeth (see finding below). |
| `gdeploy-c-fresh-manager-per-deploy` | inject `d.mgr = NewSlotManager(SlotID("a"))` at top of `deploy()` | G-DEPLOY-c: after `a`→`b`, a later unhealthy deploy reverts to the hardcoded `a` instead of holding known-good `b` — the daemon-lifetime defect a/b cannot see. |
| `gdeploy-d-escalation-ignored` | delete `d.recorder.Record(Firing{ID: slotSwap …})` in `processDeploy` | G-DEPLOY-d: slot-swap firings never counted → recorder never trips → deploys flap forever past the threshold. |
| `gdeploy-e-deploy-shadows-liveness` | drop `&& dep.recorder.Escalated()` — every deploy trips `markEscalated` | G-DEPLOY-e: a single healthy deploy latches `escalated=true`, so the top-of-loop guard skips liveness forever → a killed child after a swap is never re-spawned. |

## Findings this acceptance exposed (recorded, not swept)

### 1. G-DEPLOY-a's "through the broker" firing clause is a PROXY, not an effect (gate over-claim)

CONTRACT.md effect #1 and §"The one invented seam" assert: *"A `served` change with no `slot-swap` firing
bypassed the allow-listed broker — free-form — and is RED."* **That reasoning does not hold against the
built implementation, and I proved it by execution.** I wrote the CONTRACT's literally-proposed free-form
mutant — `broker.Execute(ctx, slotSwap)` → direct `d.deploy()` — and ran it (`--apply`):

```
  zztmp-freeform-bypass-broker.sh: GREEN (gate TestGDeployA_… STAYED GREEN under this mutant — the gate is VACUOUS)
```

Why: in `processDeploy` the `slot-swap` firing (both `recorder.Record` **and** the `flight.jsonl`
`appendLine`) is written **by the daemon on `swapErr == nil`**, *not* derived from broker execution; and
`slotSwap` is unconditionally on the allow-list, so `broker.Execute(slotSwap)` and a direct `deploy()` are
behaviourally identical on every path the gate can see. So "the swap left a `slot-swap` firing" proves *a
successful swap was recorded*, **not** *the swap went through the broker*.

**What IS genuinely gated** is the allow-list *dependency*: `gdeploy-a-slotswap-not-allowlisted` (drop
`slotSwap` from the allow-list) reds G-DEPLOY-a because `Execute` then *refuses* and the swap reverts. So the
deploy path provably depends on the broker's allow-list in the **refusal** direction. A pure broker-**bypass**
(allow-list intact, code routed around `Execute`) is **latent-unobservable** black-box. Reach: latent —
`slotSwap` is a compile-time-constant, unconditionally-allow-listed id, so there is no runtime path where an
un-allow-listed id reaches the deploy dispatch; the free-form defect would silently remove the second line of
defence (`docs/01` §5.4) but change no observable behaviour in this wiring. It is the **dead-wire shape**
(`docs/06` §0 / 24INJ-P1 / VerifyArtefact): a production comment ("proof it went through the allow-listed
broker") asserting a guarantee the observation does not deliver. Recorded in the CONTRACT change log and
flagged here for the prover/operator; **no gate assertion was changed** and this does **not** block the unit
(all five effects have a certified mutant; the allow-list dependency has a certified mutant). If a future
pass wants the bypass observable, that is a BUILDER change — derive the firing FROM the broker execution (or
have the broker own the flight append) so a direct-`deploy()` bypass loses the firing — not a gate edit.

### 2. My own error, named: the obvious G-DEPLOY-d mutant was VACUOUS

My first `gdeploy-d-escalation-ignored` disabled the deploy path's escalation short-circuit
(`dep.recorder.Escalated()` → `false`). It stayed **GREEN**. Escalation has a **second trigger**: the shared
`FlightRecorder` is also read by `heal.Loop.Step` (`core/heal/heal.go:63`,
`Escalated: l.recorder.Escalated()`), which surfaces the tripped recorder on the very next liveness tick — so
the daemon still escalates and stops, and the short-circuit is a one-tick latency optimisation, not a
correctness requirement. I re-authored the mutant to attack the load-bearing line — `processDeploy` feeding
the shared recorder (`recorder.Record`) — which reds G-DEPLOY-d for the right reason (firings never counted →
never trips). Recorded because the record is worth more than my dignity, and because the redundancy is a real
(good) property of the code: escalation-detection is double-covered.

## Builder `## HOLES` — each resolved

The builder's `REPORT-Q1-L0.5-deploy.md` recorded **no blocking holes** and accepted every reviewer
`H-deploy-*` seam as proposed:

- **H-deploy-shape** (the `deploy.json` / `served` / env wire): accepted as-is, now **frozen**. The builder
  noted `served` is the seam Q2 (online store/loadout reopen) should extend if superd must publish more
  daemon state — I concur; that is guidance for the Q2 gate, not a change here.
- **LIVE half, named and unchanged**: the real staged binary, the real atomic FS switch, no-quarantine /
  App-Translocation, and the checksummed model-store re-copy on corruption (`docs/01` §5.7) remain the
  **hardware day** (Q1's LIVE half). The health verdict is injected, per the `docs/02` §4.1 carve-out the
  base `gates/superd` canary already uses. Correctly deferred, not covered.

## What the builder was right about (load-bearing channel, honoured)

- The gate is **black-box and binds the `"slot-swap"` token string, not a Go symbol** — so the builder's
  placement of the `slotSwap` const beside the daemon wiring (not in the frozen `core/repair-broker`) was
  legitimate and broke nothing (H-deploy-playbook-id delivered as promised).
- The builder's memoisation reasoning for G-DEPLOY-c ("a fresh `NewSlotManager("a")` per deploy silently
  downgrades a healthy appliance") is exactly the defect my `gdeploy-c` mutant reproduces — the builder
  understood the daemon-lifetime concern correctly.
- The builder correctly identified that `slotSwapReverted` is a flight-record token only (no broker
  playbook, never counted toward hysteresis) — consistent with the effects.

## State for the next pass

`gates/superd-deploy` is **DONE** (5/5 green, 6/6 mutants red). BUILD-QUEUE **Q1 is converged.** The next
reviewer frontier work, in priority order:

1. **`24REDACT-P2`** (`OPEN-FINDINGS.md`, prover pass 13, `OPEN · REVIEWER lane`) — MED/latent-HIGH: the
   content-refusal block leaks via the provisional `token` SSE pre-stream (answer crosses the wire before
   `screenAndMaybeBlock`); `gates/guard-output` is a green-lie because its wire gate inspects event NAMES not
   `token` payloads. Reviewer work: gate that in the block case NO `token` event carries the blocked content,
   on a fixture where the token content IS the blocked text. (Prover-appended; Status is Dave's, but the row
   is REVIEWER-lane frontier work per `OPEN-FINDINGS.md`'s own rules.)
2. **Q2** — online store/loadout reopen (gate-first): atomic served-store/loadout swap, fail-closed on a
   failed reopen (old serving state byte-intact), and `G-L23h` seal green through the reopen. The `served`
   file is the seam to extend (builder's H-deploy-shape note).

Each is its own gate-first pass. This pass touched only `gates/superd-deploy/` (new `mutants/` + a CONTRACT
change-log row); no product code, no other gate.
