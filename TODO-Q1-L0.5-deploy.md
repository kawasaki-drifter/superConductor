# TODO — Q1: L0.5 slot-swap remediation wired into superd

Gate: `gates/superd-deploy/` (G-DEPLOY-a…e), real-process black-box against `cmd/superd`.
Contract: `gates/superd-deploy/CONTRACT.md`. Reviewer word: `REVIEW-Q1-L0.5-deploy.md`.

## Plan (prioritised)

1. **[boot] `SUPERD_ACTIVE_SLOT` + `served` file** — config reads env (default `a`); build
   `updater.NewSlotManager(SlotID(...))` ONCE at boot (memoised for the daemon's lifetime — G-DEPLOY-c);
   write `served` atomically (temp+rename) at boot. Unblocks every gate's boot precondition.
2. **[deploy] consume `deploy.json`, swap THROUGH THE BROKER** — add a `slot-swap` playbook to the daemon's
   broker + allow-list; on a staged deploy call `broker.Execute(slot-swap)` whose Run calls
   `slotMgr.Deploy(() bool { return injectedHealthy })`. Healthy ⇒ record `slot-swap` firing (recorder +
   flight.jsonl) + rewrite served (G-DEPLOY-a). Consume deploy.json so each injection fires once.
3. **[revert] unhealthy ⇒ legible auto-revert** — Deploy returns error, Active unchanged; append
   `slot-swap-reverted` to flight.jsonl (NOT to the recorder → no hysteresis count), served unchanged
   (G-DEPLOY-b, G-DEPLOY-c).
4. **[oscillation] escalate not flap** — share the FlightRecorder with the heal loop; after each swap check
   `recorder.Escalated()`; on trip write `{"escalated":true}` once and STOP processing (deploys + liveness)
   (G-DEPLOY-d).
5. **[liveness] deploy must not shadow restart** — deploy path only touches slotMgr/served, never `sup`;
   liveness Step still runs each (non-escalated) tick (G-DEPLOY-e).

## Design decisions
- `slot-swap` const lives in `cmd/superd` (not core/repair-broker) — H-deploy-playbook-id permits it; gate
  binds the token string. Avoids editing a frozen core.
- ONE broker, ONE recorder shared between liveness + deploy; recorder buckets by id, escalation is global
  ("escalate and stop" — H-deploy-escalation-blocks-deploys).
- Deploy processed in the same tick loop as liveness, before the liveness Step.

## HOLES
- (none yet — accept the reviewer's H-deploy-shape seam; effects are doc-frozen. Record any in REPORT.)
