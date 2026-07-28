# `gates/superd-deploy` — L0.5 slot-swap remediation wired into the running supervisor: the frozen contract

*Written by the reviewer against `docs/01-ARCHITECTURE.md` §5 (items 4, 6, 7), `docs/02-DELIVERABLES.md`
§D-L0 (L0.5, L0.3, L0.4) + §4.1, `docs/04-ANTIPATTERNS.md` #9 / #14, and `BUILD-QUEUE.md` **Q1** — and
against the **already-built, mutant-accepted** cores `core/updater` (`SlotManager`, `gates/L0/l05`),
`core/repair-broker` (`Broker`/allow-list/`FlightRecorder`, `gates/L0`), `core/heal` (`gates/heal`), and the
**already-accepted daemon** `cmd/superd` (`gates/superd`) — **WITHOUT reading the deploy wiring, which does
not exist**: `updater.SlotManager` has **zero production callers** (A03-dead; the `NewSlotManager` A03 row),
`cmd/superd`'s broker carries only `[Restart, ThermalGovern]`, and there is no deploy/slot-swap path anywhere
in the tree (verified by grep, pass 2026-07-27). Reading the *existing* daemon and cores is permitted — they
are earlier, frozen units; the **new** thing this gate freezes (the deploy remediation wired into superd) is
unwritten, so the discipline holds by construction.*

This is the **real-process integration gate** `BUILD-QUEUE.md` Q1 names as reviewer-first: *"a deploy of an
unhealthy build is detected by the health check and AUTO-REVERTS to the previous slot; a healthy deploy
switches atomically; the swap is a broker playbook (schema enum, allow-listed) selected by classification —
never free-form."* It is **not** `gates/L0/l05` and it is **not** `gates/superd`. Read `docs/01` §5 and
`docs/02` §D-L0 + §4.1 first; this does not restate them.

---

## Why a new gate, and why the two existing ones are not enough

- **`gates/L0/l05`** proved `updater.SlotManager.Deploy` **in isolation**: a healthy check promotes to the
  validated slot, a failing check leaves the known-good serving, revert keeps the *current* active slot, and
  the switch is gated *before* validation. That is the decision logic of a pure component. It cannot see the
  **wiring**: whether a **running daemon** actually drives that component, whether the served slot the daemon
  reports really moves, or whether the swap goes **through the allow-listed broker** rather than a free-form
  direct call. `SlotManager` today has no caller at all.
- **`gates/superd`** proved the daemon's **restart / govern / escalate** loop against a real killed process.
  Its broker allow-lists only `[Restart, ThermalGovern]`; it has **no deploy path**. G-SUPERD-a/b/c never
  exercise a slot swap.

Q1 is the composition **between** them: the L0.5 blue-green decision, driven by the L0.1–L0.4 supervisor
machinery, inside the real daemon. The `docs/02` §4.1 rule applies — *"an appliance gate requires a real
injected fault"* — so this gate **boots the real `cmd/superd` binary** and drives a real deploy through it.

---

## The deterministic / LIVE split (from Q1) — what is loop work now vs. hardware day

Q1: *"LIVE half (real bad deploy on the box) lands on the hardware day; the deterministic half (broker
selects slot-swap, revert logic, oscillation escalates) is loop work now."* This gate is the **deterministic
half**, and it uses the **identical carve-out `gates/superd` made for the canary verdict**:

- **REAL:** a real running `cmd/superd` process, driving its loop on a cadence; a real SIGKILL of a real child
  (G-DEPLOY-e); the served-slot pointer the daemon actually reports.
- **INJECTED:** the **health verdict of the freshly-staged candidate slot** — a `bool` fed through the run
  dir, exactly as `gates/superd` injects `CanaryOK` through `probe.json`. In production this verdict is a real
  probe of a real newly-staged binary; **that binary, the real atomic filesystem switch, no-quarantine /
  App-Translocation behaviour, and the checksummed model store re-copying from pristine cache on corruption
  (`docs/01` §5.7) are LIVE — the hardware day, Q1's "real bad deploy on the box".** Recorded here so their
  absence reads *deferred*, never *covered*.

---

## The one invented seam — declared up front (reviewer's proposal; the EFFECTS are doc-frozen)

Like `gates/superd` (H-superd-shape), `gates/heal`, and `gates/operator`, this gate drives a path that does
not exist yet and must inject a fault a CI box cannot produce naturally (there is no real staged binary to be
unhealthy). So the contract freezes a **minimal injection seam grounded in the existing `.run/` +
`probe.json` + `flight.jsonl` conventions** (`docs/05` §4, `gates/superd/CONTRACT.md`). **The wire is the
reviewer's proposal and may be reshaped by agreement BEFORE green (H-deploy-shape), after which it freezes.
The EFFECTS below are non-negotiable and come from the docs.**

`cmd/superd` gains a deploy path, configured/observed through the run dir:

| surface | meaning |
|---|---|
| `SUPERD_ACTIVE_SLOT` (env, default `a`) | the slot superd serves at boot — `updater.NewSlotManager(SlotID(...))`. So the gate knows the baseline. |
| `SUPERD_RUN_DIR/deploy.json` (in) | `{"healthy": <bool>}`. Its **presence** = "a build is staged in the **inactive** slot; attempt the health-gated swap." `healthy` is the **injected** verdict of probing the freshly-staged candidate (LIVE in production). superd **consumes** it (removes it) after processing, so each injection fires **once**. |
| `SUPERD_RUN_DIR/served` (out) | the slot superd **currently serves**, written atomically (temp+rename) at boot and **after every deploy decision**. **This is the EFFECT the gate reads** — the daemon's own report of which slot is live, the analog of `gates/superd`'s incarnations file. |
| `flight.jsonl` (out, existing) | a **successful** swap appends `{"id":"slot-swap","at":"<rfc3339>"}` — proof it ran **through the allow-listed broker** (`repair.Broker.Execute` → `FlightRecorder.Record`), not a free-form direct `SlotManager.Deploy` call. An **auto-reverted** (unhealthy) deploy appends `{"id":"slot-swap-reverted","at":...}` — the legible, offline-auditable failure (`docs/01` §5.5) — and appends **no** `slot-swap`. |

**Through the broker, never free-form (Q1 property #3, `docs/01` §5.4 / `docs/02` L0.3).** The slot swap must be
dispatched as an **allow-listed playbook**: the reviewer proposes `repair.SlotSwap PlaybookID = "slot-swap"`
living beside `Restart` / `ThermalGovern` in `core/repair-broker` (the `playbook_id`-is-a-schema-enum
discipline), on superd's broker allow-list, with its `Run` calling `slotMgr.Deploy(func() bool { return
injectedHealthy })`. **The gate binds the *token string* `"slot-swap"` in the flight record, not the Go
symbol** — so the builder may place the const where it fits (H-deploy-playbook-id) without breaking the gate.
The invariant the gate observes: a swap that changes `served` **must** be accompanied by a `slot-swap` firing.
A `served` change with **no** firing is a swap that bypassed the broker — free-form — and is RED.

---

## The effects (what the gate asserts — all from `docs/01` §5 / `docs/02` D-L0 / `docs/04`)

1. **A HEALTHY deploy switches the served slot atomically, through the broker.** Boot serving `a`; inject
   `{"healthy": true}`. Within budget `served` becomes `b` (the validated candidate — the *other* slot, never
   the one already live) **and** `flight.jsonl` gains a `slot-swap` firing. A deploy that never switches leaves
   the appliance frozen on the old version (`docs/03` §4, first half). A switch with **no** `slot-swap` firing
   bypassed the allow-listed broker (free-form; `docs/01` §5.4). **Gated: G-DEPLOY-a.**
2. **An UNHEALTHY deploy AUTO-REVERTS — served UNCHANGED, and it is legible, not silent (THE load-bearing
   effect).** Boot serving `a`; inject `{"healthy": false}`. Within budget `flight.jsonl` gains a
   `slot-swap-reverted` firing (proof the deploy was **processed**, not merely ignored) **and** `served` is
   **still `a`** **and** there is **no** `slot-swap` firing. A `served` change on an unhealthy deploy is the
   deadliest defect this unit exists to catch — a broken slot went live with no revert (`docs/01` §5.7,
   `docs/04` #14 silent-effect lie). The **effect** (served unchanged), not merely a returned error, is the
   revert. **Gated: G-DEPLOY-b.**
3. **Revert preserves the CURRENT known-good, not a hardcoded slot.** After a healthy deploy moved `served`
   `a`→`b`, a later unhealthy deploy must keep `served` on `b` — the slot that is known-good *now* — not snap
   back to `a`. A daemon that rebuilds `NewSlotManager("a")` fresh per deploy (forgetting the active slot)
   passes 1 & 2 but silently downgrades a healthy appliance on any later failed update (`docs/01` §5.7). This
   is the failure mode 1 & 2 cannot see; it exists because the daemon, not the pure component, owns the
   manager's lifetime. **Gated: G-DEPLOY-c.**
4. **Deploy oscillation ESCALATES, it does not FLAP.** With `SUPERD_HYST_N=2`, two healthy deploys within the
   window (`a`→`b`→`a`, two `slot-swap` firings) must trip `{"escalated": true}`; **after** it a further
   healthy deploy must **not** swap — `served` freezes. A deploy loop that keeps swapping past escalation is
   self-thrashing, not self-healing (`docs/01` §5.6, `docs/02` L0.4). A deploy path that bypasses the
   `FlightRecorder` (records no firing) never escalates — which is **also** the free-form defect of #1 — and is
   RED. **Gated: G-DEPLOY-d.**
5. **The deploy path preserves liveness → restart (closing the Live→CanaryOK composition concern for the
   deploy wiring).** After a healthy deploy has swapped `served`, a real SIGKILL of the supervised child must
   still produce a new incarnation — the deploy wiring must not shadow, gate, or disable the liveness loop that
   `supervisor.Classify` drives off `CanaryOK = live && …`. **This is NOT a re-proof of the base fold** — that
   is already gated and mutant-certified at `gates/superd` (G-SUPERD-a + `gsa-liveness-not-folded`); re-gating
   it here would be theatre. It proves the *new composition does not reopen it*. **Gated: G-DEPLOY-e.**

---

## What "done" means for this slice — and what this is NOT

Green means a **real running `cmd/superd`** drives the L0.5 blue-green decision through its allow-listed broker
and exhibits the five effects: a healthy deploy takes atomically and is recorded as a broker firing, an
unhealthy deploy reverts with the served slot byte-unchanged and a legible record, revert keeps the current
known-good, deploy oscillation escalates rather than flaps, and liveness→restart survives a swap. It
**discharges the `updater.NewSlotManager` A03 row** (`SlotManager` gains its first production caller). It is
the **operational-done** bar for blue-green at the process level — not unit-green (`gates/L0/l05` already
accepted the component).

It does **NOT** cover, and these are owned elsewhere (LIVE / other gates), recorded so absence reads
*deferred*:

- **The real staged binary, the real atomic filesystem switch, no-quarantine / App-Translocation, and the
  checksummed model store re-copy on corruption (`docs/01` §5.7).** The health verdict is injected; the real
  bad deploy on the box is Q1's LIVE half — **hardware day**.
- **`updater.SlotManager.Deploy`'s intrinsic switch/revert/gate-before-validate logic.** Gated at
  `gates/L0/l05`. This gate proves the **daemon composition** drives it (served slot moves through the broker,
  the manager is memoized across deploys) — not the component's own correctness.
- **The base `Live → CanaryOK` fold's intrinsic correctness.** Gated at `gates/superd` (G-SUPERD-a +
  `gsa-liveness-not-folded`). G-DEPLOY-e proves the deploy path does not *reopen* it.
- **launchd `KeepAlive` / crash-loop survival of `superd` itself; real thermal telemetry.** LIVE, per
  `gates/superd/CONTRACT.md`.

---

## Mutants — deferred to acceptance, correctly empty now

`mutants/` is empty (`gates/README.md`): a mutant patches an implementation, so it cannot precede one. At
acceptance, after the deploy wiring is green, the reviewer writes and proves at minimum:

- **swap regardless of health** (`Deploy` promotes on a failing verdict) ⇒ **G-DEPLOY-b** red (served moves on
  unhealthy — the deadliest defect);
- **never swap** (`Deploy`'s promotion dropped) ⇒ **G-DEPLOY-a** red;
- **free-form swap** (superd calls `slotMgr.Deploy` directly, bypassing `broker.Execute`, so the swap happens
  but records no `slot-swap` firing) ⇒ **G-DEPLOY-a** red on the missing firing **and G-DEPLOY-d** red on
  never escalating (never free-form, `docs/01` §5.4);
- **fresh manager per deploy** (`NewSlotManager("a")` rebuilt each deploy) ⇒ **G-DEPLOY-c** red;
- **`Escalated` ignored on the deploy path** ⇒ **G-DEPLOY-d** red;
- **deploy path gates the liveness loop** (health loop skipped while a deploy is pending / after a swap) ⇒
  **G-DEPLOY-e** red.

Each mutant must delete the thing the gate guards, verified against CODE, and reden its `.gate` under
`--apply-all` before the unit is DONE.

## Holes (recorded)

- **H-deploy-shape — the injection wire is the reviewer's proposal.** `deploy.json {"healthy":bool}`, the
  `served` file, `SUPERD_ACTIVE_SLOT`, and the `slot-swap` / `slot-swap-reverted` flight tokens are the
  reviewer's minimal seam, grounded in `gates/superd`'s `probe.json` / `flight.jsonl` / env convention. The
  **five effects are doc-frozen and do not move.** If the builder needs a different wire, it flags it and the
  reviewer moves this contract and the gate **together before green** — the same clause as `gates/superd`
  H-superd-shape. After green, frozen.
- **H-deploy-playbook-id — `repair.SlotSwap = "slot-swap"` proposed to live with `Restart`/`ThermalGovern`.**
  `docs/01` §5.4 makes `playbook_id` a schema enum, arguing for one home for the enum values. The gate binds
  the **token string** in the flight record, not the symbol, so the builder may place the const where it fits
  and argue the token before green.
- **H-deploy-oscillation-semantics — oscillation is gated as repeated slot-swap FIRINGS (flapping deploys).**
  The shared `FlightRecorder` counts *firings* per id; a *revert-loop* (repeated unhealthy deploys) fires
  nothing and so does not escalate — the same firing-based semantics the restart path has. If the docs later
  require revert-loop escalation, that is a new unit, not a silent expectation of this one.
- **H-deploy-served-observability — superd must expose the served slot for the effect to be observable.** The
  `served` file is proposed; without *some* served-slot surface the property is unobservable — the exact gap
  `gates/superd` closed for re-spawn with its incarnations file. If the builder exposes it differently (e.g. a
  status endpoint), the reviewer re-points the gate before green.
- **H-deploy-escalation-blocks-deploys — after escalation, superd stops swapping too.** G-DEPLOY-d reads the
  §5.6 "escalate and stop" as applying to the deploy path (an escalated, self-thrashing supervisor stops all
  remediation, deploys included), mirroring G-SUPERD-c's restart stop. This is the reviewer's reading; if the
  builder argues deploys should be independent of heal-oscillation, that is an H-shape discussion before green.

## Change log

*Created 2026-07-27. `docs/06-AUDIT.md` §3 makes this table the only legitimate path to reopening a frozen
gate; empty where nothing has changed. An empty table is the honest state.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-27 | Created: `gates/superd-deploy`, gates G-DEPLOY-a…e, authored gate-first (reviewer, blind to the unwritten deploy wiring) for `BUILD-QUEUE.md` Q1. | The `NewSlotManager` A03-dead row: `updater.SlotManager` is built + unit-gated (`gates/L0/l05`) but has no production caller, so health-gated blue-green exists as a component and not as a remediation. |
| 2026-07-28 | Acceptance mutant pass (reviewer): `mutants/` written, `--apply-all` 6/6 RED, baseline GREEN — unit DONE. **No gate assertion changed.** Recorded finding (detail in `REVIEW-Q1-L0.5-deploy-accept.md`): §"The one invented seam" and effect #1 over-claim that *"a `served` change with no `slot-swap` firing bypassed the broker (free-form)"* — that reasoning is a **proxy, not an effect**. Empirically the literal free-form bypass (`broker.Execute(ctx, slotSwap)` → direct `d.deploy()`) leaves G-DEPLOY-a **GREEN**: the `slot-swap` firing is written by the daemon in `processDeploy` on swap success, *not* derived from broker execution, and `slotSwap` is unconditionally allow-listed, so bypassing `Execute` changes nothing black-box. What IS genuinely gated is the **allow-list dependency**: dropping `slotSwap` from the broker allow-list reds G-DEPLOY-a (the swap is refused → served never reaches `b`), certified by mutant `gdeploy-a-slotswap-not-allowlisted`. A pure broker-bypass (allow-list intact, call around it) is **latent-unobservable** here and is flagged for the prover/operator. | Acceptance exposed a gate over-claim; recorded per `docs/06` §3 rather than left silent. The five effects and their assertions stand; only the *explanation* of G-DEPLOY-a's firing clause was too strong. |
