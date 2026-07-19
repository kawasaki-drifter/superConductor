# REVIEW-L0.4-accept — flight recorder + heal-loop hysteresis (deterministic half)

**Phase A (§3, ACCEPTANCE).** `gates/L0/l04/` was green and `gates/L0/l04/mutants/` was empty. The gate and
`gates/L0/CONTRACT.md` §L0.4 were frozen at `2841593`/authoring, so — and only now — I read the implementation
(`core/repair-broker/flightrecorder.go`). It matches the five frozen signatures with no drift; the gate
compiles against the real `repair` package, which is why it is green rather than RED-by-signature.

## Gates added

None. L0.4's gate was frozen before the build and remains untouched — no signature was wrong, so there was
nothing to re-freeze with a recorded reason (§4/§6). Acceptance added only mutants.

## Mutants written — `gates/L0/l04/mutants/`

One per gate, each reproducing one of the four **forbidden bodies** the contract names verbatim, mutating the
thing the gate guards (not something adjacent):

| mutant | mutation (against CODE) | gate that must redden |
|---|---|---|
| `g-l04a-never-escalates` | the sole `return true` → `return false` — Escalated is constant false | `TestGL04a_OscillationEscalates` |
| `g-l04b-escalates-everything` | the tail `return false` → `return true` — the non-oscillating default escalates everything | `TestGL04b_BelowThresholdDoesNotEscalate` |
| `g-l04c-ignore-window` | span check `<= r.window` → `>= 0` — n same-id firings escalate regardless of when | `TestGL04c_SpreadBeyondWindowDoesNotEscalate` |
| `g-l04d-count-total` | per-id bucketing `byID[f.ID]` → `byID[""]` — total firings counted, "same playbook" lost | `TestGL04d_DifferentPlaybooksDoNotAggregate` |

These are the four defects from the contract's Forbidden list (never-trip / always-trip / ignore-M / ignore
per-playbook) — each a real, shippable one-liner (an inverted return, a dropped comparison, a collapsed map
key), not theatre. Both halves are covered: a-vs-b pins the escalate/don't-escalate directions; c and d pin the
two load-bearing constraints ("within the window", "same playbook") that a constant-true would pass vacuously.

## `--apply-all` result (verbatim)

```
  g-l04a-never-escalates.sh: RED  (gate TestGL04a_OscillationEscalates caught it)
  g-l04b-escalates-everything.sh: RED  (gate TestGL04b_BelowThresholdDoesNotEscalate caught it)
  g-l04c-ignore-window.sh: RED  (gate TestGL04c_SpreadBeyondWindowDoesNotEscalate caught it)
  g-l04d-count-total.sh: RED  (gate TestGL04d_DifferentPlaybooksDoNotAggregate caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

Post-pass: `git diff core/repair-broker/flightrecorder.go` empty (restored byte-identical), gate still green,
`--verify-coverage gates/L0/l04` → "all gates … have a recorded mutant".

**⇒ L0.4 (deterministic half) is DONE.** Green was necessary; the four-for-four RED mutant pass is what makes
it sufficient (§3, §6).

## The builder's HOLES — each resolved or deferred

1. **`/v1/status` `exercised` has no L0.4 entry.** DEFERRED, builder is right. The flight recorder is a
   deterministic core library with no serving path in this half; the D0 capability ledger trips only when a
   registered handler fires. A status name here would require fabricating a handler — a stub. The name belongs
   with the LIVE half / agent serving path, tracked in the A03 dead-export ledger
   (`a03-red-is-expected-ledger`), which explicitly awaits exactly that path. Recorded as *deferred*, not
   *covered*.
2. **Span-absolute window, no trailing-"now" reset.** DEFERRED by design — this is the reviewer's own recorded
   risk from `REVIEW-L0.4.md`, and the builder implemented the frozen span-absolute semantics rather than
   inventing a reset. The contract's "Deliberately NOT frozen / deferred" list names aging/reset as Dave's/the
   builder's to settle; the gate does not bite it (G-a and G-c pass under either semantics). The seam is
   correctly left open, not silently closed.
3. **Boundary `span == window` escalates (`<=`).** NOT A HOLE — the contract's `Escalated` doc says "span of
   length **<= window**"; the builder read `<=` literally and correctly. The gate's fixtures (4m, 13m vs a 10m
   window) deliberately avoid the boundary, so neither choice is gated and none needs to be. Confirmed the
   builder read the contract right.
4. **`Escalated` is O(firings), re-buckets/re-sorts per call.** DEFERRED — a performance note, not a
   correctness concern, and explicitly out of scope for the deterministic decision gate. If a hot per-tick path
   over large retained history ever appears, an incremental per-id structure is the move; nothing here observes
   or requires it.

## Anything the builder was right about

- **It refused to invent a trailing-window reset** and implemented the frozen span-absolute semantics exactly.
  That is the discipline working: the unfrozen policy stays unfrozen until Dave settles it, rather than the
  builder guessing and the gate silently blessing the guess.
- **Its HOLE #1 correctly declines to fabricate a status handler** ("a stub is a lie with a timestamp"). A
  builder that manufactured an `exercised` entry to satisfy a done-definition checkbox would have shipped the
  exact `docs/04` #2 defect this whole apparatus exists to prevent.
- **Its self-run "mutations proven to bite" table matched my independent mutant pass one-for-one.** Those were
  its checks, not evidence (it said so); my `--apply-all` is the evidence — and they agree.

## My own errors, named

- **My `g-l04d` mutant's self-check was wrong on the first pass** — I verified the mutation applied with
  `grep -c 'byID[""]'` and required `>= 2`, but both collapsed keys land on ONE line and `grep -c` counts
  matching *lines*, not occurrences, so it returned 1 and reported "mutation did not apply". The mutation was
  fine; my verifier lied. This is precisely the §0 failure mode (a reviewer self-check fooled by counting the
  wrong thing) — and it was caught by the mechanical `--apply-all`, NOT by my reading. Fixed by checking the
  text directly (original key gone, marker present) instead of a line count, then re-ran to 4/4 RED. Recorded
  because the record is worth more than the dignity.

## State after this round

`DONE (deterministic): D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1–L3.4(det) · L0.1–L0.4(det) · L4.1 · L4.2.`
A03 untouched — still expected-RED per `a03-red-is-expected-ledger`; the L0.4 serving path is one of the units
that ledger awaits, so this acceptance does not green it.

**Still owed (deferred/next):** L0.4's LIVE half (real oscillation on the target machine, real firings over
wall-clock, the broker actually refusing to re-fire — appliance real-fault track, `docs/01` §4.1); L3.4's LIVE
bait; L0.5 (A/B slots), the next unit to GATE (§4, not yet authored). Concurrency-safety of
`Record`/`Escalated` and the on-disk audit format remain deferred to the LIVE pass per the contract.
