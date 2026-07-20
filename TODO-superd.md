# TODO — `cmd/superd` (BUILD-QUEUE Phase 5 / Track B, real-process self-heal daemon)

Gate: `gates/superd/` (G-SUPERD-a..c). Contract: `gates/superd/CONTRACT.md`.
Run: `go test -tags gate ./gates/superd/`

## Plan (prioritised)

1. [ ] `cmd/superd/main.go` — the running recovery supervisor. Composes the already-built,
   mutant-accepted cores; invents no policy:
   - env wire (reviewer's proposed seam): `SUPERD_RUN_DIR`, `SUPERD_TARGET_CMD`, `SUPERD_TICK`,
     `SUPERD_HYST_N`, `SUPERD_HYST_WINDOW`.
   - spawn the target; keep it alive; on each tick observe → build `supervisor.Signal` →
     `heal.Loop.Step` → append firing to `flight.jsonl`; on `Escalated`, go RED and STOP healing.
   - Restart playbook `Run` RE-SPAWNS a real child; ThermalGovern `Run` engages a governor and does
     NOT restart.
2. [ ] Green G-SUPERD-a (real kill → real re-spawn + `restart` firing).
3. [ ] Green G-SUPERD-b (throttle → `thermal-govern`, NO restart, incarnation unchanged).
4. [ ] Green G-SUPERD-c (oscillation with N=2 → `escalated`, then STOP re-spawning).
5. [ ] REPORT-superd.md + HOLES.

## Key composition decisions
- **Liveness gates CanaryOK.** `supervisor.Classify` reads only `CanaryOK`/`ThermalPressure`, NOT
  `Signal.Live`. So a dead child must yield `CanaryOK=false` or it classifies Healthy and never
  restarts (G-SUPERD-a fails). The daemon computes `CanaryOK = live && canaryMatch` — you cannot get
  a good canary answer out of a dead process. `Signal.Live` is set truthfully for the record.
- **Absent probe.json ⇒ canary golden (healthy), no thermal** (contract). Present ⇒
  `supervisor.Canary(probe.canary, latency)`; thermal from probe.
- **Exactly-one-Wait per incarnation.** Each spawned `*exec.Cmd` gets exactly one `Wait` goroutine
  that closes a `done` channel; `alive()` is a non-blocking select on it. No double-Wait (the v1 bug).
- **Children inherit superd's process group** (no Setpgid on children) so the gate's group-kill
  cleanup reaps them; the gate kills the child by its recorded PID directly.
- **Firing written from `Outcome`**: `Remediated` ⇒ append `{"id":Playbook,"at":rfc3339}`;
  `Escalated` ⇒ append `{"escalated":true}` and stop healing.

## HOLES (see REPORT-superd.md for full detail)
- **Classify ignores Signal.Live** — daemon folds liveness into CanaryOK (`CanaryOK = live && canaryMatch`)
  or a dead child classifies Healthy and never restarts. Composition decision, not doc-spelled. Flagged.
- **A03 moved 22→19, NOT "unchanged at 23"** — cmd/superd discharged Canary, NewFlightRecorder, NewLoop
  (real production callers). Matches CONTRACT ("discharges consumers in code") but contradicts
  REVIEW-superd.md §A03 ("adds nothing to the ledger"). Reviewer to adjudicate; did NOT green/touch A03.

## STATUS: GREEN — G-SUPERD-a/b/c pass. REPORT-superd.md written. Awaiting reviewer mutant pass.
