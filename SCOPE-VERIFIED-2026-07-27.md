# VERIFIED SCOPE — 2026-07-27 (ground-truth pass over the stale BUILD-QUEUE)

**Why this exists.** BUILD-QUEUE.md predates the app-API build and is STALE: it lists Phases 1–3 as pending
when they are BUILT. This pass establishes true state by reading code + running gates, not by trusting the
queue or commit messages. HEAD at pass: see git. A03 count: 20.

## Built + gated (contra the stale queue's "pending")

- **Phase 1 — agent daemon spine:** BUILT in cmd/scd. /v1/wire (+ X-Wire-Version), Bearer auth (200/401,
  /v1/status tokenless carve-out), read surfaces /v1/roster,/v1/library,/v1/transparency. GATED by
  gates/wire/ (G-WIRE-a/b/c + mutants) — auth-fails-closed, one-wire-version, loopback-only. Nothing to build.
- **Phase 2 — Ask/Report SSE:** BUILT (cmd/scd/verbs.go handleAsk/handleReport, real agent grounding via
  agent.AssembleAnswer/AssembleReport, agent.NewLoop/NewToolRegistry). Query-aware retrieval wired (24RET-P1).
  GATED by gates/verbs + gates/verbs-substance + L1.3 livegates.
- **Phase 3 — Compute:** BUILT (cmd/scd/compute.go handleCompute, agent loop + OS sandbox).
- **Phase 5 — self-heal supervisor (cmd/superd):** BUILT + PROVEN for Restart + ThermalGovern remediation.
  gates/superd proves real-kill→real-restart, throttle-governs-never-restarts, oscillation-escalates-not-flaps.
  Drives supervisor.Canary → observe → repair.New([Restart,ThermalGovern]) → heal.NewLoop.Step → FlightRecorder.

## GENUINELY REMAINING (the real next work, verified)

### 1. Zeroize has NO runtime trigger — SAFETY-CRITICAL HOLE
The operator crypto-shred (the ONE irreversible act) is built + gate-proven at BOTH ends but WIRED TO NOTHING
in a running process:
- `services/operator.NewShell`/`Zeroize` (operator-signature-gated shred) — A03-dead, no production caller.
- `provision.go`'s `shred` closure (deletes the SE key / crypto-shreds the DEK) — HELD but unwired
  (`_ = shred // zeroize wiring installs this ... (SIGUSR1 path)`).
- `cmd/scd` handles only SIGTERM/SIGINT (graceful shutdown), no zeroize signal or endpoint.
So a field operator has no way to trigger zeroize on the running box. This is the highest-priority gap: the
capture-response posture (docs/00 §3) depends on zeroize being reachable. FIX: wire the operator shell +
shred closure to a real trigger (SIGUSR1 handler and/or an operator-auth'd surface), gate the runtime path.

### 2. Phase 4 — Provision + ingest + operator-auth (NOT built)
- `/v1/provision/{ingest,refresh,dark}` are honest handleVerbNotBuilt 501 stubs.
- Operator auth `core/auth.Verify` + `guard/opaccess.Active` — A03-dead, wired NOWHERE. This is the S.4
  operator-auth-on-writes that ALSO fronts zeroize (so it couples with #1).
- Completes /v1/library's last_refreshed shape (stamped at ingest).

### 3. Phase 6 — Plugin loader (NOT built)
- `plugin.Load`/`plugin.NewManifest` — A03-dead, no consumer. The tool registry is not populated from
  manifests; capability-scoped permissions at tool-call time unproven.

### 4. Phase 5 residual — blue/green deploy remediation
- `updater.NewSlotManager` — A03-dead; superd's broker has [Restart, ThermalGovern] but NOT a slot-swap
  deploy playbook. Update-by-redeploy with health-gated auto-revert is unwired (Restart-remediation works).
- Recorded HOLE in superd: Live→CanaryOK wired by composition, not end-to-end verified.

## A03 residue that is NOT "wire it" work (reference/superseded — decide separately)

- `services/seal.{NewSEKey,NewSoftwareKey,SealDEK,UnsealDEK}` + `sealedstore.NewSealedStore` — the EPHEMERAL
  seal MECHANISM proof, exercised by gates/L2.3 G-L23a-d. Gate-reference, not production-dead. (My part-2
  work added the PERSISTENT API which IS production-wired.)
- `seal_crypto.{LoadMissionKey, NewMemKeyStore}` — GENUINELY DEAD, likely SUPERSEDED by provision.go's
  OpenSealed-with-derived/SE-DEK path. Candidates for deletion (docs/04 "wire it or delete it"), Dave decides.
- `guard.Unspotlight` — test-only reversibility proof for Spotlight (prod frames, never un-frames).
- `grounding.CanCiteAs`, `prompts.Names`, `salience.Rank`, `agent.NewTool`, `MakeOrphanScratchForTest` —
  built-ahead/gate-reference; Rank+NewTool are the interactive-tool-loop surface the single-shot Ask path
  doesn't consume.

## Recommended order (safety-first)

1. **Zeroize runtime trigger (#1)** — safety-critical, self-contained, and the operator shell + shred are
   already built; this is wiring + a runtime gate, not new substance.
2. **Phase 4 (#2)** — operator auth + provision; unblocks real corpus loading and fronts zeroize.
3. **Phase 6 (#3)** and **slot-manager remediation (#4)** — after the operator-facing gaps.
4. **A03 reference residue** — a separate "wire-or-delete" decision pass with Dave (not urgent).
