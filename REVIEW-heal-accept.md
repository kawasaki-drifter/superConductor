# REVIEW-heal-accept — `core/heal` self-heal loop ACCEPTED (reviewer pass 38)

Phase **A (ACCEPTANCE)**: `gates/heal` was green and `gates/heal/mutants/` empty. I read the
implementation (`core/heal/heal.go`) — legitimate now, and only now, because the gate is frozen and
cannot learn from it — the composed cores (`core/supervisor`, `core/repair-broker`), and the runner,
then wrote the mutant set and proved it bites.

## What I did

**6 mutants written into `gates/heal/mutants/`, all targeting the loop under acceptance
(`core/heal/heal.go`), never the already-accepted L0 cores.** Each deletes the thing its gate guards
and is a bug someone could ship; each self-checks against CODE (not comments) and refuses to no-op.

`sh scripts/mutants.sh --apply-all gates/heal` — verbatim:

```
  gheal-a-healthy-fires.sh: RED  (gate TestGHealA_ClassifyAndSelect caught it)
  gheal-b-throttle-restart.sh: RED  (gate TestGHealB_ThrottleNeverRestarts caught it)
  gheal-c-remediated-unconditional.sh: RED  (gate TestGHealC_AllowListGates caught it)
  gheal-d-escalate-ignored.sh: RED  (gate TestGHealD_EscalateOnOscillation caught it)
  gheal-d-record-not-wired.sh: RED  (gate TestGHealD_EscalateOnOscillation caught it)
  gheal-e-record-on-refusal.sh: RED  (gate TestGHealE_RefusedIsNotAFiring caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

`--verify-coverage gates/heal`: all gates have a recorded mutant. Post-pass the working tree is clean
(`git diff core/` empty) and `go test -tags gate -run TestGHeal ./gates/heal/` is green.

What each mutant deletes (the real defect it reproduces):

- **gheal-a-healthy-fires** — neuters the `Healthy` short-circuit (`if false`). A healthy signal falls
  through to `Select(Healthy)`→Restart and the broker RUNS it: the loop restarts a model that is fine
  (docs/04 #8, at the composition level). G-HEAL-a healthy clause reddens.
- **gheal-b-throttle-restart** — `Select(class)` → `Select(supervisor.Down)`, a plausible wired-the-
  wrong-constant refactor bug. Under a throttle the loop now gets Restart — the docs/02 L0.2 verbatim
  prohibition breached in the COMPOSITION even though `Select` itself is untouched. This is why the
  invariant is gated at the loop, not only at the selector.
- **gheal-c-remediated-unconditional** — `Remediated: err == nil` → `Remediated: true`: a broker refusal
  reported as success, the silent-effect lie (docs/04 #14).
- **gheal-d-escalate-ignored** — the remediation-path `Escalated: l.recorder.Escalated()` → `false`:
  the loop reads hysteresis and drops it, flapping forever (§5.6). Targets the double-spaced/trailing-
  comma line, so the healthy-path read is untouched; the controls stay green, isolating the escalate
  direction.
- **gheal-d-record-not-wired** — deletes the `Record(Firing{...})` call (→ `_ = l.clock()`): the OTHER
  half of the escalate wiring — never records the firings that would trip the trip. Both d-mutants are
  real, independent composition omissions (§5.5 record → §5.6 escalate).
- **gheal-e-record-on-refusal** — see the HOLE resolution below; this one I added at acceptance.

## Builder's `## HOLES` — resolved

- **H-heal-record-on-refusal — RESOLVED in the builder's favour, and now gated.** The builder records a
  `Firing` only when `Execute` actually ran (`err == nil`); the CONTRACT's ASCII pipeline drew `record`
  unconditionally after `Execute`. The docs settle it for the builder: §5.6 counts the same playbook
  **"firing** N times in M minutes"; §5.4 refuses a non-allow-listed id **before** the
  dry-run→execute→verify lifecycle — it never fires; §5.5 / L0.4 call the recorder a record of
  **firings**. Every anchor ties "firing" to a playbook that RAN. Recording a refusal would (a)
  misrepresent the flight recorder and (b) trip escalation on a **config error** (an un-allow-listed
  remedy), misread as oscillation. The competing "repeated refusals should escalate" reading is a real
  safety concern but has **no anchor in docs/01** and belongs to a *different* signal — persistent
  unremediated `Err`, owned by the LIVE `cmd/superd` watchdog (see H-heal-c), not the firing-hysteresis.

  The builder was right that **no original gate disambiguated the two readings** — G-HEAL-c never checks
  `Escalated`, G-HEAL-d's firings are all allow-listed, so both readings were gate-green. That is the
  precise "prose carried a decision no gate observed" gap, and it is the *one* legitimate ground for
  adding a gate at acceptance (`docs/03` §4). **I added `gates/heal/g_heal_e_refusal_test.go`
  (G-HEAL-e):** n refusals of the same selected-but-not-allow-listed playbook, all within the window,
  must NOT escalate, and the action must not have run. It is green against the shipped loop and RED under
  `gheal-e-record-on-refusal` (which moves `Record` before the guard — the CONTRACT's literal ASCII
  reading). The adjudication is now mechanical, not this paragraph.

  **Recorded reason for the added gate (per `docs/03` §4):** acceptance exposed a protocol hole (the
  CONTRACT pipeline was ambiguous between record-on-run and record-unconditional; no gate observed the
  difference). I added a gate rather than reword frozen prose. I did **not** touch the frozen
  `g_heal_loop_test.go` — G-HEAL-e is a new, separate file in the same `healgate` package, reusing its
  helpers. The four original effects are unchanged.

  **The CONTRACT.md ASCII pipeline is left as-is (frozen), imprecise-but-harmless:** the four gated
  effects never depended on the unconditional `record` step, and G-HEAL-e now pins the guard the diagram
  omitted. Noted here rather than editing the artifact.

- **H-heal-b (`core/heal` home) — CONFIRMED.** The composition sits above `supervisor`+`repair` because
  `repair` already imports `supervisor`; a new package is the only cycle-free home. Builder confirmed by
  building to the gate's import path. Same class as the L2.6 home-hole; resolved, not unilateral.

- **H-heal-c (LIVE watchdog + thermal source) — DEFERRED, correctly.** `cmd/superd` under launchd, real
  thermal telemetry feeding `Signal.ThermalPressure`, and `/v1/status = exercised` are LIVE/hardware
  obligations (`docs/01` §5.1–§5.2), owned by a later pass, not this in-process composition. The
  refused-escalation safety concern from H-heal-record-on-refusal lands here too: a **persistent
  unremediated fault** (Remediated=false + non-nil Err every cycle) is the watchdog's escalation signal,
  distinct from the firing-hysteresis. Flagged for whoever gates the watchdog.

## Where the builder was right (said plainly — this channel is load-bearing)

- **Driving `Remediated` off the actual run, not off `Execute`'s presence, and the record-on-firing
  decision** are both the docs/04 #14 discipline applied correctly. The builder didn't route around the
  CONTRACT/impl discrepancy — it surfaced it as a HOLE with the reasoning. That is exactly the signal
  this loop exists to produce, and it was correct.
- The builder's note that G-HEAL-b "iterating 5× and also asserting `restartRan` stayed false, not just
  the returned Playbook" is the right rigor is accurate — that is why gheal-b reddens on both the
  selected id and the run flag.

## My own errors / risks, named

- **G-HEAL-e is the reviewer's own gate — treat it with the standing suspicion that warrants.** Two of
  three reviewer-authored gates in an earlier round went green and were wrong. Mitigations here: it is
  green on the clean tree AND red under a mutant that reproduces the exact rejected reading (so it is not
  vacuous), and it asserts the refusal path is genuinely exercised (`Remediated==false && Err!=nil`)
  before checking `Escalated`, so it cannot pass by never reaching the refusal. If a future reading finds
  docs support for escalating on refusal, G-HEAL-e is the gate to revisit — and the record call moves
  before the guard, as the builder already mapped.
- The two d-mutants both redden `TestGHealD`; that is intended (two distinct omissions, one gate), not
  redundancy — each isolates a different wiring failure.

## State

`core/heal` is **DONE** (operational-done for the self-heal composition): every gate red under a
mechanical mutant. NOT done here and owned elsewhere: the LIVE watchdog (`cmd/superd`), thermal source,
`/v1/status` exercised, and the recovery-shell/zeroize slice (the next Track-B gate) — that slice is
what discharges `core/auth.Verify` / `guard/opaccess.Active`, still honestly RED. `core/heal.NewLoop`'s
own A03 seam clears at Phase-7 `cmd/superd` wiring, not by deletion.
