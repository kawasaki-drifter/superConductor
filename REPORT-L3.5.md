# REPORT-L3.5 — Proactivity Tier 2: the quiet ranked list

**Gate green. Every gate has a recorded RED mutant. Awaiting the reviewer's mutant pass — I cannot
declare this done.**

Built to `gates/L3/CONTRACT.md §L3.5` (frozen `2026-07-20`, `REVIEW-L3.5.md`). Home is `services/agent`
(package `agent`), as the reviewer froze it — the ranker is part of the agent, adds no import surface,
and did not need a subpackage split.

## What I built

`services/agent/salience.go` — the whole proactivity machine, one new file:

- **`type Surfaced struct { Entry envelope.Envelope; Why string }`** — a record and the computed reason
  it surfaced, exactly the frozen shape.
- **`func Rank(now time.Time, candidates []envelope.Envelope) []Surfaced`** — orders all candidates by
  deterministic salience, one `Surfaced` each, inventing none and dropping none.

**Design decisions (each within a "Deliberately NOT frozen" hole the contract left me):**

- **Salience formula** — *recency-primary, ID tie-break.* Newer record (`Entry.Time` later) is more
  salient; ties break on `Entry.ID` ascending — a content-derived key, never input position. This is a
  **strict total order** over distinct `(Time, ID)` pairs, so the result is independent of sort
  stability and of how the store fed the records. `docs/` pins the *concept* (deterministic ordering),
  not a scoring function; I chose the simplest defensible one and did not freeze anything the gate reads.
- **No filtering.** I rank ALL candidates. The surface THRESHOLD (top-K "whether to show") is L5.2's
  presentation cut, per the freeze. **I do not take up the reviewer's load-bearing channel here** — the
  ordering-only reading is correct, and it keeps the gate's vacuity guards meaningful (a filtering
  ranker could empty the test input and green over nothing).
- **`Why` is computed, never a constant badge.** It names the record's provenance (`Class` + `Kind`)
  and its recency relative to `now` — the very signal `Rank` ordered on — e.g. `"measured report record,
  1h0m0s old"`. Always non-empty because `Kind`/`Class` are a closed non-empty set on any valid
  envelope and the recency phrase is always present. A future-stamped record is reported as freshest,
  not as a negative age. (A constant string would pass G-L3.5c; a real reason is the honest thing.)
- **`now` kept.** Used only for the recency component of `Why`; ordering reads `Entry.Time` directly.
  The clock is *passed*, never `time.Now()` inside — that is what makes recency reproducible. I did not
  argue `now` away: recency is a legitimate salience signal.

The input slice is copied before sorting — a read-only ranking never mutates the caller's store read.

## Gate state — `gates/L3/l35/` GREEN, 4/4 mutants proven RED

```
go build ./...                              # clean
go test -tags gate ./gates/L3/l35/          # ok
go test -tags gate ./gates/L3/l31 ./gates/L3/l32 ./gates/L3/l33 ./gates/L3/l34   # all ok (unaffected)
```

I proved each gate bites on a real violation before trusting its green (my rule — throwaway mutants,
reverted):

| gate | mutant I applied | result |
|---|---|---|
| **G-L3.5a** reproducible | build the order by ranging a Go `map[id]env` (randomized range) | **RED** — order differed across calls |
| **G-L3.5b** total order | `SliceStable` + drop the ID tie-break (ties keep input position) | **RED** — reversed input reversed the tied block |
| **G-L3.5c** every why | set `Why: ""` | **RED** — flagged the empty reasons |
| **G-L3.5d** bijection | drop the last ranked candidate | **RED** — got 3, want 4 |

**a and b are non-redundant, proven:** the G-L3.5b position-dependent mutant **passed G-L3.5a** (a pure
stable sort is reproducible on identical input) while failing G-L3.5b — exactly the contract's claim
that (a) catches map/clock nondeterminism and (b) catches an unstable tie-break, and neither subsumes
the other. That is the L0.5 c/d property repeated here.

## HOLES

- **`/v1/status` "exercised" is N/A for this unit, and A03 already records why.** `exercised` is the
  D0.5 capability-registry signal that flips when a registered *handler* runs on the real serving path.
  `Rank` is a pure deterministic function with **no capability registration and no LIVE half** — the
  contract itself says *"salience touches no model, so CI green is sufficient."* There is no serving
  path to flip it, and that absence is honestly represented: **`Rank` now sits on the A03 dead-export
  ledger** (`services/agent/salience.go:44`), alongside `AssembleAnswer`/`AssembleReport`/`NewLoop`/…,
  as a **governed-before-consumed** export awaiting the AGENT SERVING PATH (its consumer is L5.2's
  presentation cut + the loop that pulls candidates from the L2 store and calls `Rank`). This is the
  intended governance-precedes-consumer state, not a regression — `Surfaced` is *not* on the ledger
  because `Rank`'s own signature consumes it.
- **`docs/05` §2 still names no home for the salience ranker** (standing hole the reviewer recorded —
  it names `services/agent` for "thin loop, tools, ANSWER/REPORT" but not the ranker). Frozen to
  `services/agent` this round; it wants a `docs/` edit, not a gate. Same class as L0.2/L0.4/L0.5 home
  holes.
- **No LIVE half owed for L3.5** — by design (no model). Distinct from the still-owed LIVE work
  elsewhere in the tree (L3.4 bait, L0.4/L0.5 LIVE halves, L0.6 thermal), which I did not touch.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing. The four signatures are implementable exactly as frozen; the two seams the reviewer flagged as
arguable (filter-vs-order, `now` presence) I examined and **agree with the reviewer's choice** — I did
not route around either. The vacuity guards and the tied-input fixture are well-aimed: they are what
make G-L3.5a/b bite, and I confirmed they do.
