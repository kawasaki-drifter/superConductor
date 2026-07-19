# REPORT-L0 — recovery decision core (L0.1 · L0.2 · L0.3): built, all five gates green

The reviewer gated L0 blind (REVIEW-L0.md, `gates/L0/CONTRACT.md`): the detect → classify → repair
core, three compile-isolated gate packages (`l01/ l02/ l03/`) against unbuilt `core/supervisor` and
`core/repair-broker`. Correct RED-because-unbuilt starting state confirmed. This round builds both
packages to the frozen CONTRACT signatures exactly — nothing added to the exported surface.

## What I built

**`core/supervisor/supervisor.go`** — `package supervisor` (Python-free, one file, no new deps):
- **`Canary(response string, latency time.Duration) bool`** — true IFF `response == Golden AND latency
  <= LatencyBound`. Rejects a degenerate response (≠ Golden, incl. `"OK"`), rejects a correct-but-slow
  response, accepts the golden-within-bound. A real predicate that can and must say "no" (docs/04 #8).
- **`Golden` / `LatencyBound`** as package vars (the reviewer's shape). Concrete non-zero placeholders
  (`"The recovery canary is alive."`, `2s`) — see HOLE H1: these are LOGIC-ONLY, not the real served
  model's golden.
- **`Class`** (`Healthy, Down, DegenerateByThrottle`, iota in CONTRACT order) + `String()` for `%v`
  diagnostics the gate prints. **`Signal{ Live, CanaryOK, ThermalPressure bool }`**.
- **`Classify(s Signal) Class`** — `CanaryOK ⇒ Healthy`; `!CanaryOK && ThermalPressure ⇒
  DegenerateByThrottle`; else `Down`. The throttle-vs-Down distinction is made here.

**`core/repair-broker/broker.go`** — `package repair` (dir `core/repair-broker`, imported as
`repair "superconductor/core/repair-broker"`; Python-free, no new deps):
- **`PlaybookID string`** + consts `Restart = "restart"`, `ThermalGovern = "thermal-govern"`.
- **`Select(c supervisor.Class) PlaybookID`** — `DegenerateByThrottle ⇒ ThermalGovern` (never Restart),
  everything else ⇒ Restart (so `Down ⇒ Restart`). Reads the class; does not re-derive the failure.
- **`Playbook{ Run func(ctx) error }`**, **`Broker`** (unexported map + allow-set), **`New(playbooks,
  allow)`** (copies both in, so a later caller mutation cannot widen the allow-list), **`Execute(ctx,
  id)`** — allow-list check FIRST: a non-allow-listed id returns an error and its `Run` is never
  reached. An allow-listed, map-present id runs.

## The gates' state — GREEN (5 assertions, 8 subtests)

`go test -tags gate -v ./gates/L0/l01/ ./gates/L0/l02/ ./gates/L0/l03/` — all pass:

```
--- PASS: TestGL01a_DegenerateResponseIsCaught     (port-responds / "OK" both rejected)
--- PASS: TestGL01b_GoldenWithinBoundIsHealthy      (golden accepted — the other half)
--- PASS: TestGL01c_OverLatencyBoundIsNotHealthy    (correct-but-slow rejected)
--- PASS: TestGL02a_ThrottleClassifiedNotDown       (throttle ≠ Down)
--- PASS: TestGL02b_ThrottleNeverSelectsRestart     (throttle ⇒ ThermalGovern)
--- PASS: TestGL02c_DownSelectsRestart              (Down ⇒ Restart — the other half)
--- PASS: TestGL03a_PresentButNotAllowListedIsRefused (map-present id refused AND unfired)
--- PASS: TestGL03b_AllowListedIdRuns               (allow-listed id runs — the other half)
```

**Both halves of every gate pass**, so no assertion is satisfied by a vacuous "always reject" / "always
accept" implementation.

## Proof the green is not vacuous (my own discipline — "prove any check bites")

Before trusting green I mutated each impl and confirmed the matching gate reddens, then restored:

| mutation | gate | result |
|---|---|---|
| `Canary → return true` | L0.1a | **red** (degenerate accepted) |
| `Classify` drops the ThermalPressure branch (throttle → Down) | L0.2a | **red** |
| `Select` drops the throttle branch (throttle → Restart) | L0.2b | **red** |
| `Execute` drops the allow-list check | L0.3a | **red** (dangerous id ran) |

All four bit; restoring returned all three packages to green. (These were throwaway edits reverted from
a backup — no gate file was touched, and the committed tree is the unmutated implementation.)

## Exact commands I ran

```
git symbolic-ref --short HEAD                                        # main
go test -tags gate ./gates/L0/...                                    # RED (unbuilt pkgs) — correct start
gofmt -l core/supervisor/supervisor.go core/repair-broker/broker.go # no output
go vet ./core/supervisor/ ./core/repair-broker/ ; go vet ./...      # clean
go build ./...                                                       # clean
go test ./core/...                                                   # ok (no unit tests for the two new pkgs)
go test -tags gate -v ./gates/L0/l01/ ./gates/L0/l02/ ./gates/L0/l03/  # 8/8 PASS
```

`just gates` / `./gates/...` remains RED overall as expected — gates for un-started units (L4, L5, …)
import packages that don't exist. The scoped `./gates/L0/...` target is the signal, and it is green.

## HOLES

- **H1 — `Golden` / `LatencyBound` are LOGIC-ONLY placeholders, not the real served-model golden.** The
  CONTRACT (and docs/01 §5.1) define the canary as a fixed-prompt/fixed-seed/tiny-max-tokens probe
  asserted against the model's byte-exact completion within a measured latency budget. That completion
  and that budget are established only when the live probe is wired to the served model (L0.6-adjacent,
  explicitly not this pass). I set defensible non-zero placeholders so `Canary` is a genuine answer
  check the gate can exercise. **The real values are Dave's / a later live pass** — do not treat the
  strings in the file as spec. (The gate is right to reference `supervisor.Golden` rather than inject
  its own — docs/04 #1 — so it stays correct whatever the real value becomes.)

- **H2 — the L0.2 classifier home split stands; I did not argue it back.** CONTRACT put `Classify` with
  the supervisor (which produces the signal) and `Select` with the broker (which consumes the class),
  and invited a counter-argument. I kept the split: it reads cleanly — `Classify` is pure health→class
  over supervisor's own `Signal`, and `Select` is a policy map the broker owns next to its allow-list —
  and it introduces no cross-package cycle (`repair` imports `supervisor`, not the reverse). The
  alternative single `core/classifier` package would force one of the two to import "sideways" for no
  behavioural gain. No hand-back; recording that I considered it and agree with the reviewer's shape.

- **H3 — the third failure state (canary fails, NO thermal pressure) is folded into `Down`.** docs/01
  §5.2 freezes only `down ⇒ restart` and `throttle ⇒ governor`; the CONTRACT leaves the cold-degenerate
  case to the builder and its gate does not bite there. I route it to `Down` (restart is the defensible
  remedy for a degenerate model with no heat cause — a restart may clear it, and there is no thermal
  problem a restart would wrongly escalate). If Dave/the reviewer later wants a distinct class for it
  (e.g. a degenerate-but-cool state that should escalate to a human rather than loop restarts), that is
  a new class + a new gate, not a change to this one.

- **H4 — the dry-run → execute → verify → auto-rollback lifecycle is NOT built.** CONTRACT §L0.3 and
  its Holes are explicit that this pass gates only the allow-list — "the one property that was nine days
  live, guarding nothing." `Playbook` therefore has only `Run`, as frozen; `Execute` runs the allow-
  listed action directly. I deliberately did **not** invent the wrap (dry-run/verify/rollback stages)
  because that shape is unspecified and would be a stub-with-a-timestamp. It lands with L0.4 or a later
  L0.3-lifecycle gate against a real playbook — flagged so its absence reads as *deferred*, not covered.

- **H5 — `New` silently drops a duplicate allow-list entry / an allow-listed id absent from the map is
  only caught at `Execute` time.** `New` does no validation beyond copying (an id that is allow-listed
  but not in the playbook map returns an error from `Execute`, not from `New`). The CONTRACT specifies
  no `New`-time validation and no gate probes it, so I kept `New` total (it never fails) — consistent
  with the "no path ships an empty map" intent without inventing rejection rules the spec doesn't name.
  If the reviewer wants `New` to reject an allow-listed-but-absent id up front, say so and I'll add it.

## On GATES.md / CONTRACT

- **There is no `gates/L0/GATES.md`** (as with L1.1). The gate *tests* plus `CONTRACT.md`'s **Forbidden**
  blocks are the definition of done, and every signal agrees on the same five behaviours, so I treated
  them as the spec. Flagging only because §1's table names a `GATES.md`; for L0 it is absent.
- **No disagreement with the frozen CONTRACT or the gates.** Every signature implemented verbatim. The
  one place CONTRACT explicitly invited a hand-back (the L0.2 home split, H2) I considered and agree
  with — I have no correction to route back this round.

## Not done — by rule

Per prompt §3, green is necessary, not sufficient. Done also needs every gate to have a recorded RED
mutant, `/v1/status` = `exercised`, and the reviewer's mutant pass. `gates/L0/*/mutants/` is empty (a
mutant patches an implementation, so it follows one). These two packages are core decision primitives
with no serving path yet, so the `exercised` ledger entry is a wiring concern for a later serving unit,
not this build. I stop here for the reviewer's acceptance / mutant pass.
