# REPORT — Q1: L0.5 slot-swap remediation wired into the running superd

**Builder pass.** HEAD `be3816b`. Answers `REVIEW-Q1-L0.5-deploy.md` (gate-first, RED-by-missing-effect).
Gate: `gates/superd-deploy/` (G-DEPLOY-a…e). Contract: `gates/superd-deploy/CONTRACT.md`.

## What I built

`cmd/superd/main.go` grew the L0.5 blue-green deploy path — the composition **between** `gates/L0/l05` (the
pure `updater.SlotManager` component) and `gates/superd` (the restart/govern/escalate loop), driven by the
real daemon through its allow-listed broker. **No policy invented**: the switch/revert/gate-before-validate
decision stays in `updater.SlotManager.Deploy`, the allow-list in `repair.Broker`, the hysteresis in
`repair.FlightRecorder`. The daemon only *hosts* the composition and gives it real effects.

The additions (accepting the reviewer's `H-deploy-shape` seam verbatim — the effects are doc-frozen):

- **`SUPERD_ACTIVE_SLOT`** (env, default `a`) → `updater.NewSlotManager(SlotID(...))` built **once** at boot
  and retained in a `deployer` for the daemon's lifetime — **never rebuilt per deploy**. This memoisation is
  what makes auto-revert keep the *current* known-good slot (**G-DEPLOY-c**); a fresh `NewSlotManager("a")`
  each deploy would silently downgrade a healthy appliance.
- **`deploy.json {"healthy":bool}`** (in) — its *presence* = "a build is staged in the inactive slot; attempt
  the health-gated swap." Consumed (removed) after processing so each injection fires exactly once. `healthy`
  is the **injected** candidate verdict (LIVE in production — the real staged binary / atomic FS switch is the
  hardware day; `docs/02` §4.1 carve-out, mirroring `gates/superd`'s canary).
- **`served`** (out) — written **atomically** (temp+rename) at boot and after **every** deploy decision. The
  daemon's own report of the live slot — the EFFECT the gate reads (the analog of the incarnations file).
- **`slot-swap` playbook** on the **same** broker as `Restart`/`ThermalGovern`, allow-listed. Its `Run` calls
  `slotMgr.Deploy(func() bool { return injectedHealthy })`. A **healthy** swap records a `slot-swap` firing
  (into the `FlightRecorder` for hysteresis **and** into `flight.jsonl`) — the firing is the proof the swap
  went **through** the broker, not a free-form `Deploy` (**G-DEPLOY-a**). An **unhealthy** deploy auto-reverts
  (`Active` byte-unchanged) and appends a legible **`slot-swap-reverted`** to `flight.jsonl` — but **not** to
  the recorder, so a revert-loop never trips `slot-swap` hysteresis (**G-DEPLOY-b**; `H-deploy-oscillation-
  semantics`).
- **One shared `FlightRecorder`** between the liveness loop and the deploy path: it buckets firings by id, so
  slot-swap and restart oscillation are independent, and escalation is **global** — two `slot-swap` firings in
  the window write `{"escalated":true}` once and halt **all** remediation, deploys included (**G-DEPLOY-d**;
  `H-deploy-escalation-blocks-deploys`).
- The deploy path touches only `slotMgr`/`served`, **never** `sup`, so a real SIGKILL after a swap still
  restarts the child (**G-DEPLOY-e** — the new composition does not reopen the `Live→CanaryOK` fold, which is
  already mutant-certified at `gates/superd`).

The `slot-swap` const lives in `cmd/superd`, **not** the frozen `core/repair-broker` (`H-deploy-playbook-id` —
the gate binds the token string, so I placed it beside the daemon's wiring rather than edit a frozen core).

**This discharges the `updater.NewSlotManager` A03-dead row** — `SlotManager` gains its first production caller.

## Gate state

`gates/superd-deploy/` — **GREEN, 5/5.** `mutants/` is correctly empty (written by the reviewer at acceptance).

## Exact commands

```
go build ./cmd/superd/                                         # BUILD OK
go vet -tags gate ./gates/superd-deploy/                       # VET OK
go test -tags gate -count=1 -v ./gates/superd-deploy/          # 5/5 PASS (a 0.48s, b 0.49s, c 0.60s, d 2.59s, e 0.90s)
go test -tags gate -count=1 ./gates/superd/                    # PASS 15.0s — no regression
```

**Teeth-check (throwaway, reverted):** replaced `deploy()`'s `return d.pending` with `return true`
(swap-regardless-of-health) → **G-DEPLOY-b RED** — "an UNHEALTHY deploy produced no `slot-swap-reverted`
firing (firings: [slot-swap])". Confirms the gate bites on the deadliest defect, not a vacuous green. Reverted;
`grep -c MUTANT` = 0; re-ran green.

## HOLES

- **None blocking.** I accepted every reviewer `H-deploy-*` hole as proposed — the seam is the reviewer's and
  the five effects are doc-frozen; none needed arguing back before green.
- **`H-deploy-shape` (recorded, not disputed):** the `deploy.json` / `served` / env wire is the reviewer's
  minimal seam. In production the `served` file is the natural place a launchd-anchored superd reports its
  live slot, but the real appliance may expose it via a status surface instead (the same latitude
  `gates/superd`'s incarnations file has). If Q2 (online store/loadout reopen) needs superd to publish more
  daemon state, the `served` file is the seam to extend, not a new one.
- **LIVE half, unchanged and named (not covered here):** the real staged binary, the real atomic filesystem
  switch, no-quarantine / App-Translocation behaviour, and the checksummed model-store re-copy on corruption
  (`docs/01` §5.7) are the hardware day — the health verdict here is injected. `REPORT-COMPLETION.md` already
  carries these as built-but-LIVE-unproven; this pass does not move them.

## Nothing in GATES/CONTRACT I think is wrong

The gate is black-box, real-process, and binds the token string rather than any Go symbol — so it constrained
the *effects* and left me the *placement* freedom `H-deploy-playbook-id` promised. G-DEPLOY-e closes the
non-redundant part of the composition concern (a swap must not shadow liveness) without re-proving the base
fold — exactly the right scope. I have no argument against it.

Then stop. The reviewer's acceptance mutant pass (the six mutants named in `CONTRACT.md` §Mutants) is what
makes this green sufficient.
