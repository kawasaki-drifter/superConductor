# REPORT — `core/heal`: the self-heal loop (BUILD-QUEUE Phase 5 / Track B)

*Builder pass. Built `core/heal` to `gates/heal/CONTRACT.md` + `gates/heal/g_heal_loop_test.go`, both
written without reading any loop implementation (none existed). The frontier move directed by
`REVIEW-heal-preregister.md`: "the builder's move is to build `core/heal`."*

## What I built

`core/heal/heal.go` (one file, ~80 lines) — the composition package that sequences the already-built,
mutant-accepted L0 cores into the running self-heal loop. It **invents no policy**; every decision is a
frozen core's:

```
Step(Signal):
  class := supervisor.Classify(s)          // L0.2 classify side
  if class == Healthy: record nothing, run nothing, read Escalated()
  playbook := repair.Select(class)         // L0.2 select side — the throttle→restart prohibition lives HERE
  err := broker.Execute(ctx, playbook)     // L0.3 allow-list = 2nd line of defence (§5.4)
  if err == nil: recorder.Record(Firing{playbook, clock()})   // L0.4
  Outcome{Class, Playbook, Remediated: err==nil, Escalated: recorder.Escalated(), Err: err}
```

- **Home**: `core/heal` (above `supervisor`/`repair` — `repair` already imports `supervisor`, so the loop
  cannot live in either without an import cycle; CONTRACT H-heal-b). The gate's import path
  `superconductor/core/heal` fixes the home, so building there **is** building to the frozen gate.
- **Signature**: exactly the CONTRACT's proposed seam (`NewLoop`, `Loop`, `Outcome`, `Step`) — no
  reshape needed; the four effects hold against it as written.

## Gate state — GREEN, and proven to bite

```
$ go test -tags gate -count=1 ./gates/heal/
ok  	superconductor/gates/heal	0.173s          # G-HEAL-a..d all pass
```

**Proved the gate is not vacuously green** (§6: prove any check bites on a real violation before
trusting its green) — two throwaway mutations of my own impl, run then reverted:

| mutation | result |
|---|---|
| `playbook := repair.Restart` (bypass Select) | **RED** — G-HEAL-d: "firings across DIFFERENT playbooks escalated" |
| `Escalated: false` (ignore hysteresis) | **RED** — G-HEAL-d: "3 same-playbook firings within the window did NOT escalate" |
| restored | **GREEN** |

## Commands run

```
go build ./core/heal/                         # OK
go test -tags gate ./gates/heal/              # ok (GREEN)
go build ./...                                # OK, no regression
go vet ./core/heal/                           # clean
go test -tags gate ./gates/antipattern/ -run A03   # RED — see below (by design)
```

## A03 ledger — now 23, incl. new `core/heal.NewLoop` (RED-by-design, do NOT green)

`core/heal/heal.go:42:1 NewLoop` **joined** the dead-export ledger. This is the intended
governance-precedes-consumer state (`[[a03-red-is-expected-ledger]]`): `NewLoop`'s production caller is
the **`cmd/superd` watchdog** (`docs/01` §5.1) that runs the loop under launchd — **not built**, Phase 7
wiring / LIVE (CONTRACT H-heal-c). The gate consuming `NewLoop` is test-only. It clears by **WIRING**,
never deletion. (Only `NewLoop` shows — `Loop`/`Outcome` are types and `Step` is a method; A03 scans only
package-level funcs, `[[a03-method-blindspot]]`.)

## `/v1/status` = `exercised` — a Phase-7/LIVE obligation, not dischargeable here

§3's `exercised` bar is flipped by a real production run registering a `core/capability` (`gates/D0`
G0.4b). `core/heal` has **no production caller** (it is the sole new dead export), so it cannot be
`exercised` until the `cmd/superd` watchdog wires and runs it. The CONTRACT explicitly scopes the LIVE
watchdog out ("does NOT cover the LIVE watchdog under launchd … owned separately"). So this in-process
**composition** gate is the operational-done bar for the loop's *logic*; the `exercised` flip is the
watchdog-wiring pass's to earn. Recorded so its absence reads **deferred**, not forgotten.

## HOLES

- **H-heal-record-on-refusal — I chose record-on-actual-run; the CONTRACT's pipeline reads
  record-unconditional.** The CONTRACT pipeline lists `record Firing{playbook, clock()}` as an
  unconditional step after `Execute`. But a **refused** (non-allow-listed) playbook **ran nothing**
  (G-HEAL-c). Recording it as a "firing" would misrepresent the flight recorder (`§5.5`: "a structured
  record of playbook **firings**") and could trip escalation on a **config error** (a playbook that keeps
  being selected but is never allow-listed) rather than genuine oscillation. **Decision: I record only
  when the remediation actually ran (`Execute` returned nil)** — the honest reading of "firing" and
  docs/04 #14 (observe the effect). **No gate disambiguates this** — G-HEAL-c does not check `Escalated`,
  G-HEAL-d's firings are all allow-listed — so both readings are gate-green. Flagged for the reviewer:
  if repeated *refusals* should escalate-to-red (a defensible safety reading), the effect belongs in a
  gate and the record call moves before the `err == nil` guard. I judged the honest-flight-recorder
  reading correct; it is not a closed question.
- **H-heal-b (carried from CONTRACT) — `core/heal` home.** Confirmed by building to the gate's import
  path; no cycle. Resolved in practice.
- **H-heal-c (carried) — LIVE watchdog + thermal source out of scope.** `cmd/superd` under launchd, real
  thermal telemetry feeding `Signal.ThermalPressure`. This pass is the in-process composition only; the
  `Signal` producer (the real observe step, item 1 of §5) is the watchdog's, not built here.

## On the CONTRACT / gate — where I think it is right, and one nit

- **Right and load-bearing:** driving `Remediated` off the *ran* flag (`brokerWith` flips `*ran[id]`),
  not off `Execute`'s return, is exactly the docs/04 #14 discipline — a refusal that still ran the action
  would be caught. G-HEAL-b iterating 5× and also asserting the `restartRan` flag stayed false (not just
  the returned `Playbook`) is the same rigor. No changes proposed to any of the four effects.
- **One nit (not a defect):** the CONTRACT's ASCII pipeline shows `record` unconditionally after
  `Execute`; the honest implementation records only on actual firing (HOLE above). The *effects* the gate
  asserts do not depend on this, so the gate is correct as written — but the prose pipeline and the
  honest impl differ by one guard. Recorded, not routed around.

## What is NOT done (so green is not mistaken for done)

Per §3, I **cannot** declare this unit done. Outstanding, all the reviewer's / a later pass's:
1. **Reviewer mutant pass** — `mutants/` is correctly empty (a mutant patches an impl). The CONTRACT
   names the minimum set: throttle→Restart (G-HEAL-b red), remediate-without-allow-list-check (G-HEAL-c
   red), Escalated-ignored/never-trips (G-HEAL-d red), Healthy-still-fires (G-HEAL-a/d red).
2. **`/v1/status` = exercised** — needs the `cmd/superd` watchdog wiring (Phase 7 / LIVE).
3. **The recovery-shell / zeroize slice** (the next Track-B gate per `REVIEW-heal-preregister.md` §4.1) —
   this loop covers the self-heal composition, **not** the Restart/Repair/**Zeroize** recovery-shell
   hooks, and does **not** discharge `core/auth.Verify` / `guard/opaccess.Active` (still honestly RED).

Then stop. The reviewer's mutant pass is what makes this green sufficient.
