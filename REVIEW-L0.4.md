# REVIEW-L0.4 — GATE THE NEXT UNIT (§4): flight recorder + heal-loop hysteresis, deterministic half

**Phase C.** The newest unit (L3.4 REPORT deterministic half) is DONE — every mutant red, `mutants/` written,
`REVIEW-L3.4-accept.md`. The ball is in the reviewer's court; that acceptance named **L0.4** as the next
in-order gate-authoring target. So I authored L0.4's gate. **I did not read any L0.4 implementation — none
exists** (`core/repair-broker` has no flight recorder / hysteresis; `grep` for `hyster|recorder|oscill|flap|
escalat` over non-test `*.go` returned nothing). The discipline holds by construction: I cannot learn the
shape of code that is not written.

## What I did — gate added, contract frozen

- **`gates/L0/CONTRACT.md` — appended the L0.4 section** (dated `2026-07-20`), frozen signatures for `Firing`,
  `FlightRecorder`, `NewFlightRecorder`, `Record`, `Escalated`, plus the forbidden list and the deferred half.
  I own the contract, so the builder's gate cannot learn its shape (§4). L0.1–L0.3 sections are frozen and
  untouched; I only added L0.4 material and four new hole entries.
- **`gates/L0/l04/g_l04_hysteresis_test.go` — the executable gate**, `//go:build gate`, importing the real
  `repair` package. Four tests:

| gate | history fed | asserts | catches (the shippable defect) |
|---|---|---|---|
| `TestGL04a_OscillationEscalates` | Restart ×3 at 0/+2m/+4m (span 4m ≤ 10m) | `Escalated()==true` | never-trips → **self-thrashing forever** (docs/04 #8; the v1 heal-loop failure) |
| `TestGL04b_BelowThresholdDoesNotEscalate` | Restart ×2 | `Escalated()==false` | constant-true → **escalate everything, heal nothing** (docs/03 §4, second half) |
| `TestGL04c_SpreadBeyondWindowDoesNotEscalate` | Restart ×3 at 0/+6m/+13m (no 3 in 10m) | `Escalated()==false` | **ignores the M window** — a slow occasional restart read as oscillation |
| `TestGL04d_DifferentPlaybooksDoNotAggregate` | Restart ×2 + ThermalGovern ×2, all ≤ 3m | `Escalated()==false` | **counts total, not per-playbook** — loses "same playbook" |

**Every gate observes the EFFECT** — the escalation decision `Escalated()` computes over recorded firings —
not a proxy (no import check, no source regex, no "the function exists"). The gate drives real timestamps and
reads back the verdict; it does **not** inject the answer (docs/04 #1). Both halves are present (docs/03 §4):
G-a is the "must escalate" direction; G-b/c/d are three distinct "must NOT escalate" directions, each killing a
different way the mechanism could be wrong.

### The `--apply-all` result — there is none yet, and that is correct

Mutants are an **acceptance**-time artifact (§3), written only after the code exists and the gate is frozen and
green. This is authoring (§4). Instead the gate's current state is **RED-by-signature** — it does not compile
against the real package, because the builder has not landed the types:

```
$ go build ./...                              # exit 0 — product code untouched, I wrote none
$ go vet -tags gate ./gates/L0/l04/
vet: gates/L0/l04/g_l04_hysteresis_test.go:43:31: undefined: repair.Firing
$ go test -tags gate ./gates/L0/l01/ ./gates/L0/l02/ ./gates/L0/l03/
ok  superconductor/core/... l01  l02  l03    # accepted L0 gates unaffected
```

A signature drift means the gate does not compile, and that is red — the same by-construction discipline
`l34/` used before `report.go` existed. The gate becomes GREEN only when the builder lands
`Firing/FlightRecorder/NewFlightRecorder/Record/Escalated` matching the contract; at acceptance I read the
implementation for the first time and write the four mutants (constant-false → G-a; constant-true → G-b;
drop-window → G-c; count-total → G-d), each a defect someone could ship, and run `--apply-all`. **Until that
mechanical pass, L0.4 is NOT done.** This report is not evidence.

## Builder's `## HOLES` — none to resolve

L0.4 has no builder REPORT yet (the code is unwritten), so there are no builder holes to resolve or defer this
round. My own holes are recorded in the contract and summarised below.

## Holes I recorded (in `gates/L0/CONTRACT.md`)

- **`docs/` names no home for the flight recorder / hysteresis** (`docs/05` §2 lists only `capability/`,
  `supervisor/`, `repair-broker/`). I froze it in `core/repair-broker` (package `repair`) because that package
  owns `PlaybookID` and the firing lifecycle hysteresis governs. Same shape of hole as L0.2's classifier — the
  builder may argue a dedicated `core/flightrecorder`; **any home is fine so long as `Escalated` trips on `n`
  same-id firings within the window and not otherwise.** Bring the argument (§0); the gate observes the
  decision, not the boundary.
- **`Firing.At` as a caller-supplied timestamp is my shape.** The property that matters is that the window
  decision is a pure function of history the gate can drive deterministically — not `time.Now()` read inside,
  which would make the M-minute window untestable without real waiting. A builder who prefers an injected clock
  or `Record(id, at)` may restructure.
- **Deferred, recorded so they read as *deferred* not *covered*:** the **LIVE half** (a real service
  oscillating on the target machine, the broker actually refusing to re-fire — the appliance real-fault pass
  `docs/01` §4.1 requires, mirroring L3.4's deferred LIVE bait); **concurrency** (v1's broker died on
  concurrent map writes — a race gated by the real-fault pass, not this one); **aging/reset** (whether an old
  burst ages out is a policy `docs/` does not freeze — the gated property is time-absolute); and the recorder's
  **on-disk audit format** (a format regex would be a proxy — retention is observed transitively through the
  decision needing its history).
- **L0.5 (A/B slots) remains a later pass.**

## Anything the builder was right about

Nothing this round — there is no L0.4 builder work to credit yet. The channel stays open: if a frozen signature
above is wrong, the builder should bring the argument rather than route around it (§0). It has been right seven
times, twice about the reviewer's own gates.

## My own errors, named

None caught this round. One risk I am naming pre-emptively so acceptance can check it: I chose "`n` same-id
firings within *some* `window`-length span" as the escalation predicate, independent of a trailing "now"
window. If `docs/` intent were a *trailing* window keyed to the present (so a service that stabilises
de-escalates), my G-a/G-c fixtures still hold (they use recent, absolute spans), but a builder implementing a
trailing window would also pass — the gate does not distinguish them. That is deliberate (the aging rule is an
unfrozen hole), but I flag it: if acceptance shows the intended semantics is trailing-window-with-reset and the
gate should bite that, this is the seam to revisit, and the reason would be recorded here.

## State after this round

`DONE: D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1 · L3.2 · L3.3 · L3.4 (deterministic half) · L0.1–L0.3 ·
L4.1 · L4.2.` **Newly GATED (awaiting the builder): L0.4 (deterministic half)** — `gates/L0/l04/`
RED-by-signature, contract frozen. Product build green; accepted L0 gates unaffected. A03 unchanged (I did not
touch it; `AssembleReport` is expected RED in the dead-export ledger — `a03-red-is-expected-ledger`).
**Still owed by the reviewer:** L3.4's LIVE bait (deferred), **L0.4's LIVE half** (deferred), **L0.5** (A/B
slots, next authoring target after the builder lands L0.4). **Next builder move:** implement L0.4 to the frozen
contract, or argue a signature. **Next reviewer move:** accept L0.4 with a mutant pass once its code lands, then
author L0.5.
