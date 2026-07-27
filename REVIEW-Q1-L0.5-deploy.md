# REVIEW — Q1: L0.5 slot-swap remediation wired into superd (GATE-FIRST)

**Phase:** §4, gate the next queued unit. `BUILD-QUEUE.md` was rewritten at `5bb27a6` (operator, 2026-07-27):
**Q1 = L0.5 slot-swap remediation wired into superd's broker.** No `REVIEW`/`REPORT` for it existed; the
implementation does not exist (`updater.SlotManager` has **zero production callers** — the `NewSlotManager`
A03-dead row — `cmd/superd`'s broker carries only `[Restart, ThermalGovern]`, and grep found no slot-swap
path anywhere). So this is the reviewer's turn to author the gate FIRST, blind to the unwritten wiring.

## What I did

Authored `gates/superd-deploy/` gate-first (blind to the deploy wiring; read only the frozen earlier units it
composes — `core/updater`, `core/repair-broker`, `core/heal`, `cmd/superd`, and their gates, which §4 permits):

- **`gates/superd-deploy/CONTRACT.md`** — freezes the injection seam (`deploy.json {"healthy":bool}` in, a
  `served` file out, `SUPERD_ACTIVE_SLOT`, `slot-swap` / `slot-swap-reverted` flight tokens) as the reviewer's
  proposal, and the five EFFECTS as doc-frozen and non-negotiable. Grounded in `docs/01` §5 (items 4/6/7),
  `docs/02` §D-L0 (L0.5/L0.3/L0.4) + §4.1, `docs/04` #9/#14, and Q1.
- **`gates/superd-deploy/g_deploy_test.go`** (`//go:build gate`, package `superddeploy`) — a **real-process,
  black-box** gate: it builds and spawns the real `cmd/superd`, injects deploys through the run dir, and reads
  back the served slot + flight record. It imports **no** product package (it binds the `"slot-swap"` token
  string in the flight record, not any Go symbol), so a builder decision about where `repair.SlotSwap` lives
  cannot break it, and there is no signature-drift compile coupling. `mutants/` is correctly **empty** — a
  mutant patches an implementation, so it cannot precede one (`gates/README.md`); they are written at
  acceptance.

### The five effects (each catches a distinct, shippable defect)

- **G-DEPLOY-a** — a HEALTHY deploy switches `served` to the validated slot **and** emits a `slot-swap` firing
  (through the allow-listed broker; a switch with no firing is free-form, `docs/01` §5.4).
- **G-DEPLOY-b** (load-bearing) — an UNHEALTHY deploy AUTO-REVERTS: `served` unchanged, a `slot-swap-reverted`
  firing (processed + legible), no `slot-swap`. The deadliest defect (`docs/04` #14 silent-effect lie).
- **G-DEPLOY-c** — revert keeps the CURRENT known-good, not a hardcoded slot (catches a daemon rebuilding
  `NewSlotManager("a")` fresh per deploy — a defect a/b cannot see).
- **G-DEPLOY-d** — deploy oscillation ESCALATES, not flaps (two `slot-swap` firings, `N=2` → `escalated`, then
  no further swap). Bypassing the `FlightRecorder` never escalates — the free-form defect in a second guise.
- **G-DEPLOY-e** — the deploy path PRESERVES liveness→restart (kill the child after a swap → still re-spawned).

### `--apply-all` result

N/A this pass — **gating phase, no mutants yet** (they come at acceptance, §3). In lieu of a mutant pass, the
gate's **RED-by-missing-effect** starting state is the evidence, verbatim (`go test -tags gate -count=1
./gates/superd-deploy/`):

```
--- FAIL: TestGDeployA_HealthyDeploySwitchesThroughBroker (10.25s)
    G-DEPLOY-a FAILED: superd never reported a served slot (want boot state "a", saw "").
--- FAIL: TestGDeployB_UnhealthyDeployAutoReverts (20.22s)
    G-DEPLOY-b FAILED: an UNHEALTHY deploy produced no `slot-swap-reverted` firing within 10s (firings: []).
--- FAIL: TestGDeployC_RevertKeepsCurrentActive (20.25s)
    G-DEPLOY-c precondition FAILED: a healthy deploy from `a` did not reach `b` within 10s (served="").
--- FAIL: TestGDeployD_OscillationEscalatesNotFlaps (20.27s)
    G-DEPLOY-d precondition FAILED: first healthy deploy did not reach `b` (served="").
--- FAIL: TestGDeployE_DeployPreservesLivenessRestart (20.71s)
    G-DEPLOY-e precondition FAILED: healthy deploy did not swap served to `b` (served="").
FAIL	superconductor/gates/superd-deploy	92.045s
```

RED for the **right reason**: the effect is absent, not the harness. G-DEPLOY-e got **past** its incarnation
precondition (the worker really booted and was observed) before failing on the missing deploy — proof the
real-process harness is sound and only the deploy wiring is missing. `go vet -tags gate` and `go build -tags
gate ./gates/...` both pass; the change is purely additive (only `gates/superd-deploy/` is new).

## Builder `## HOLES`

None to resolve — there is **no builder `REPORT` for Q1 yet** (gate-first; the builder has not built). The
holes this pass are the reviewer's, recorded in `CONTRACT.md`: **H-deploy-shape** (the wire is my proposal,
the effects are frozen — arguable before green, same clause as `gates/superd` H-superd-shape),
**H-deploy-playbook-id** (`repair.SlotSwap = "slot-swap"` proposed to live with the other enum values;
the gate binds the token string, not the symbol), **H-deploy-oscillation-semantics** (firing-based hysteresis
catches flapping swaps, not revert-loops — same semantics as the restart path), **H-deploy-served-observability**
(superd must expose the served slot), **H-deploy-escalation-blocks-deploys** (I read §5.6 "escalate and stop"
as applying to deploys too — arguable). The builder may argue any of these back **before green**.

## Things I was careful about / my own reasoning, named

- **I did NOT re-gate the base `Live→CanaryOK` fold** — that would be theatre. Q1 asks to "close the recorded
  superd HOLE (Live→CanaryOK … not end-to-end verified) inside the same gate," but that fold is **already
  gated and mutant-certified** at `gates/superd` (G-SUPERD-a + `gsa-liveness-not-folded`, which drops the
  `live && canaryMatch` fold and reds). Manufacturing a redundant Live→CanaryOK gate would be exactly the
  "gate whose defect is already caught elsewhere" the method warns against. Instead G-DEPLOY-e closes the
  **non-redundant** part: the *new* deploy composition must not *reopen* the fold (a killed child after a swap
  is still restarted). CONTRACT.md and the gate comment both state this plainly so the scope is not overclaimed.
- **Deterministic vs LIVE split kept honest.** Per Q1 the health verdict of the freshly-staged candidate is
  INJECTED (there is no real staged binary in CI), using the identical carve-out `gates/superd` made for the
  canary verdict; the real bad deploy on the box (real failing binary, real atomic FS switch, no-quarantine,
  checksummed-store re-copy) is Q1's LIVE half — hardware day — recorded so its absence reads *deferred*.
- **Black-box, no product import.** Chose to bind the `"slot-swap"` flight **string** rather than
  `repair.SlotSwap`, so the gate does not force the builder's symbol placement and does not couple to a
  signature that does not exist yet.

## State for the next pass

`gates/superd-deploy` is **GATED, RED-by-missing-effect**. Next is the **builder** (Q1): land the deploy path
in `cmd/superd` to green, then the reviewer returns for the acceptance mutant pass (the six mutants named in
`CONTRACT.md` §Mutants). The `NewSlotManager` A03 row discharges when the wiring gives `SlotManager` its first
production caller. Nothing else moved; the rest of the gate tree is untouched.
