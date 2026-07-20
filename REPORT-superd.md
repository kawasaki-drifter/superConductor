# REPORT — `cmd/superd`: the recovery supervisor daemon (BUILD-QUEUE Phase 5 / Track B, real-process)

Built against `gates/superd/CONTRACT.md` and the three effects in `gates/superd/g_superd_test.go`,
without editing either. The reviewer's proposed injection wire (env vars + `probe.json` + `flight.jsonl`,
H-superd-shape) was implemented **as frozen** — no reshaping was needed, so the "flag it before green"
clause was not exercised.

## What I built

`cmd/superd/main.go` — a real host process that hosts the frozen self-heal loop and gives its playbooks
real process effects. It invents no policy; classification, selection, the allow-list, and hysteresis all
stay in the already-accepted cores (`core/supervisor`, `core/repair-broker`, `core/heal`).

Each tick:
1. **observe** — build a `supervisor.Signal`. Liveness is REAL (the state of the real child superd
   spawned). The canary verdict + thermal are read from the injectable `probe.json`
   (`{"canary","latency_ms","thermal"}`); absent ⇒ golden canary, no thermal.
2. **`heal.Loop.Step(signal)`** — classify → select → allow-listed execute → record → read hysteresis.
3. **effect** — Restart's `Run` RE-SPAWNS the child (a new real process); ThermalGovern's `Run` engages a
   governor and does NOT restart. A firing that actually ran is appended to `flight.jsonl`; on `Escalated`
   the loop goes red and STOPS healing.

**One-Wait-per-incarnation.** Each spawned `*exec.Cmd` gets exactly one reaping goroutine that closes a
per-incarnation `done` channel; `alive()` is a non-blocking read of it. This is the structural defence
against the v1 double-`Wait` — there is no path that Waits twice or reports a restart it did not perform.

## Gate state — GREEN

```
go build ./cmd/superd                     # BUILD OK
go test -tags gate -count=1 ./gates/superd/
  ok  superconductor/gates/superd  ~4.5s
  --- PASS: TestGSuperdA_RealKillIsReallyRestarted   (0.67s)
  --- PASS: TestGSuperdB_ThrottleGovernsNeverRestarts (0.68s)
  --- PASS: TestGSuperdC_OscillationEscalatesNotFlaps (2.79s)
```

Ran 4× back-to-back, all green — no flake observed (the gate uses poll-until-effect with a 10 s react
budget on a 100 ms tick).

Whole tree still builds and vets: `go build ./...` OK, `go vet ./cmd/superd` OK.

## I proved the gate BITES (my own discipline — this is not the reviewer's mutant pass)

Two of the failure modes the contract names, injected into my own copy and reverted:

- **restart records but never re-spawns** (the v1 double-`Wait`): `Restart.Run` → `return nil`. →
  **G-SUPERD-a RED**: *"killed the real child but NO new incarnation appeared within 10s … the v1
  double-Wait."*
- **the loop ignores `ThermalPressure`** (throttle folds into Down and restarts): `observe` forces
  `thermal=false`. → **G-SUPERD-b RED**: *"a live-but-degenerate-under-thermal signal produced no
  `thermal-govern` firing … [firings: restart restart restart …]."* — which also confirms the Down→restart
  path fires correctly when thermal is masked.

The reviewer's mutant pass at acceptance is what makes green sufficient; the above is only my check that
the green is real, not accidental.

## HOLES

1. **`supervisor.Classify` ignores `Signal.Live`; the daemon must fold liveness into `CanaryOK`.**
   `Classify` branches on `CanaryOK`/`ThermalPressure` only — a dead child with `probe.json` absent
   (canary defaults golden) would classify **Healthy** and never restart, reding G-SUPERD-a. So `observe`
   computes `CanaryOK = live && canaryMatch`: **you cannot get a good canary answer out of a dead
   process.** This is a composition decision the daemon makes, not one the docs spell out — the
   contract's pipeline lists `Live` and `CanaryOK` as independent Signal fields and never says liveness
   gates the canary. I believe it is the only honest wiring (a dead process has no valid probe response),
   but it is load-bearing and I am flagging it: if the intended model is that `Classify` itself should
   consider `Live`, that is a `core/supervisor` change, not a `cmd/superd` one — handing back, not
   routing around.

2. **A03 moved 22→19, NOT "unchanged at 23" — `cmd/superd` DID discharge 3 self-heal seams.**
   REVIEW-superd.md §A03 says: *"Unchanged at 23 (RED, by design). cmd/superd is a main with no exported
   API, so it adds nothing to the ledger. The six self-heal seams flip to A03-green … only when a shipped
   just run topology has superd supervising the real services (Phase 7), never by deletion."* The measured
   reality:
   - Pre-superd A03 count is **22** (not 23 — the reviewer's figure was one off).
   - Building `cmd/superd` discharged **exactly 3** seams — `supervisor.Canary`,
     `repair.NewFlightRecorder`, `core/heal.NewLoop` — dropping A03 to **19**. (`Classify`/`Select` were
     already discharged by `core/heal` itself; `updater.NewSlotManager` correctly stays RED — superd does
     not call it, blue/green Deploy deferred to L0.5 per the contract.)
   - This is because A03 discharges any exported symbol with a **production caller**, and `cmd/superd` is
     production (a real `main`, no `gate`/test build tag). superd genuinely, load-bearingly calls all three
     — they are not decorative references.
   - **This matches `CONTRACT.md`** ("It discharges the consumers of the six self-heal A03 seams **in
     code**") but **contradicts REVIEW-superd.md §A03** ("adds nothing to the ledger" / "unchanged at
     23"). The two reviewer documents disagree; the gate's behaviour follows the CONTRACT.
   - **The deeper question for the reviewer** (why this is a finding, not just a tally correction): if the
     intended A03 semantics are that a seam flips green only when the shipped `just run` topology
     **exercises** it (`/v1/status = exercised`, Phase 7), then A03 is discharging **too early** — it now
     reads greener than the appliance actually is, because a `main` that `just run` does not yet invoke
     still counts as a "production caller." A03 currently equates "referenced by a production package" with
     "exercised by the shipped appliance," and those diverge exactly here. I did **not** touch the A03
     gate or try to keep the count at 23 — **do not green A03**, and this is the reviewer's to adjudicate:
     either the CONTRACT wording is right and the REVIEW's "unchanged at 23" was a mis-prediction, or A03
     should not count un-wired `main`s as callers.

## On `GATES.md`/`CONTRACT.md` — nothing I think is wrong

The three effects are the right bar and the injection seam is honest about what is real (liveness, the
kill, the re-spawn observed out-of-band via the incarnations file) vs. injected (canary verdict, thermal).
The only tension is the REVIEW-vs-CONTRACT A03 inconsistency above, which is a documentation/semantics
question, not a defect in the gate itself.

## Deferred (recorded so absence reads deferred, not forgotten)

Exactly as the contract enumerates: real golden-answer canary against a live model (L0.1, LIVE); real
thermal walk (L0.6, LIVE); blue/green auto-revert via the deploy playbook's `Run` (L0.5 — `NewSlotManager`
stays RED here, correctly); launchd `KeepAlive` survival of superd itself (LIVE); the full four-process
topology and the seams' flip to A03-green + `/v1/status = exercised` (Phase 7).
