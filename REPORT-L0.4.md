# REPORT-L0.4 — flight recorder + heal-loop hysteresis (deterministic half)

**Built to the gate `REVIEW-L0.4.md` authored (§4→§5).** The reviewer froze five signatures in
`gates/L0/CONTRACT.md` §L0.4 and shipped `gates/L0/l04/g_l04_hysteresis_test.go` RED-by-signature. I implemented
to those signatures without altering the gate or the contract. No signature was wrong — nothing to argue this
round.

## What I built

`core/repair-broker/flightrecorder.go` (new file, package `repair`), exactly the frozen shape:

- `type Firing struct { ID PlaybookID; At time.Time }` — caller supplies the timestamp; the recorder never
  reads the wall clock, so the decision is a pure function of history and the M-window is checkable without
  waiting.
- `type FlightRecorder struct { n, window, firings }` — retains every firing; retention is observed
  transitively through the decision, never asserted as a proxy.
- `NewFlightRecorder(n int, window time.Duration) *FlightRecorder`
- `(*FlightRecorder) Record(f Firing)` — append-only; nothing ages out (aging/reset is the deferred unfrozen
  policy).
- `(*FlightRecorder) Escalated() bool` — true IFF **some single** playbook id has **≥ n** firings whose
  timestamps **all fall within a span ≤ window**. Firings are bucketed by id (per-playbook — "same playbook" is
  load-bearing), each bucket's times sorted, and a sliding window of `n` consecutive firings checked:
  `times[i+n-1].Sub(times[i]) <= window`.

Both directions per docs/03 §4: a flap **must** escalate (G-a); too-few / spread-beyond-window / cross-playbook
**must not** (G-b/c/d).

## Gate state

| command | result |
|---|---|
| `go build ./...` | ok (product build clean) |
| `go vet ./core/repair-broker/` · `go vet -tags gate ./gates/L0/l04/` | ok |
| `go test -tags gate ./gates/L0/l04/` | **ok** — GREEN (all four: G-L04a/b/c/d) |
| `go test -tags gate ./gates/L0/l01/ ./gates/L0/l02/ ./gates/L0/l03/` | ok — accepted L0 gates unaffected |

**Proved the gate bites before trusting green** (§6). I ran each of the four contract-forbidden mutations
against my implementation via a throwaway shell harness (no code landed; core stays Python-free) and confirmed
each reddens `l04/`:

| mutation | gate that reddens |
|---|---|
| `Escalated` → constant `false` | G-L04a (FAIL) |
| `Escalated` → constant `true` | G-L04b/c/d (FAIL) |
| drop the window check (count n same-id ignoring time) | G-L04c (FAIL) |
| count **total** firings, not per-playbook | G-L04d (FAIL) |

The real implementation is green and the file was restored byte-identical afterward. **These are my checks, not
evidence** — the reviewer's mutant pass at acceptance is what makes green sufficient (§3).

## Exact commands run

```sh
go build ./...
go test -tags gate ./gates/L0/l04/
go test -tags gate ./gates/L0/l01/ ./gates/L0/l02/ ./gates/L0/l03/
go vet ./core/repair-broker/ && go vet -tags gate ./gates/L0/l04/
# + the four throwaway mutation checks above, each reverted
```

## HOLES

- **`/v1/status` `exercised` has no L0.4 entry — by design, not omission.** The done-definition's
  "`/v1/status` says `exercised`" is the D0 capability ledger (`core/capability`), which trips only when a
  registered capability **handler** actually fires. The flight recorder is a deterministic core library with **no
  serving path in this half** — the contract explicitly defers the LIVE half and (transitively) the agent
  serving path. So there is nothing to register or exercise here without fabricating a handler, which would be a
  stub (§3, "a stub is a lie with a timestamp"). If acceptance expects a status name for L0.4, that name belongs
  with the LIVE half / serving path, not this pass — flagging the seam so a decision lands with a reason.
- **The window predicate is span-absolute, with no reset — I inherited the reviewer's own recorded risk
  verbatim.** `Escalated` trips on `n` same-id firings within *some* `window`-length span, independent of a
  trailing "now". A service that oscillated an hour ago and has since stabilised still reads as escalated because
  nothing ages out. The reviewer flagged this in `REVIEW-L0.4.md` ("My own errors, named") as a deliberate
  unfrozen hole; I implemented to the frozen span-absolute semantics and did **not** invent a trailing-window
  reset. If the intended semantics is trailing-window-with-reset, this is the seam and G-a/G-c would still pass —
  the gate does not distinguish them today.
- **Boundary `span == window` escalates (≤, not <).** The contract says "span of length **<= window**"; I used
  `<=`. The gate's fixtures don't sit on the boundary (4m and 13m vs a 10m window), so neither choice is gated —
  recording that I read the contract's `<=` literally.
- **`Escalated` is O(firings) per call and re-buckets/re-sorts every time.** Fine for the deterministic gate and
  a real heal loop's firing volume; if a hot path ever calls it per-tick over a large retained history, an
  incremental per-id structure would be the move. Not a correctness concern; noted so it isn't mistaken for one.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The five signatures are self-consistent and the four gates each pin a distinct, real failure mode
(never-trip, always-trip, ignore-window, ignore-playbook) — the four forbidden bodies in the contract map
one-to-one onto them and I confirmed each reddens. The "same playbook" and "within the window" constraints are
both genuinely load-bearing and both gated.

## State after this round

`DONE (deterministic): D0 · L2.1 · L2.2 · L1.1 · SPINE S.1–S.6 · L3.1–L3.4(det) · L0.1–L0.3 · L4.1 · L4.2.`
**L0.4 (deterministic half): gate `l04/` GREEN, built to frozen contract, mutations proven to bite — awaiting
the reviewer's mutant pass to be DONE (I cannot declare it, §3).** Product build + vet clean; accepted L0 gates
unaffected; A03 untouched (still expected-RED per `a03-red-is-expected-ledger`). **Still owed by the reviewer:**
write `gates/L0/l04/mutants/`, run the mutant pass, and accept; then L0.4's LIVE half, L3.4's LIVE bait, and L0.5
(A/B slots) remain the deferred/next targets. **Next builder move:** L0.5 once gated, or address any acceptance
finding.
