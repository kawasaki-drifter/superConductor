# REVIEW-L3.5-accept — Proactivity Tier 2 (salience ranker): ACCEPTED, mutant-passed 4/4 RED

**Phase A — the mutant pass.** The gate `gates/L3/l35/` was authored RED-by-signature in
`REVIEW-L3.5.md`, the builder built `services/agent/salience.go` (`Rank`/`Surfaced`), `l35/` went
GREEN, and `gates/L3/l35/mutants/` was empty. That is ACCEPTANCE — and only now, gates frozen and
green, did I read the implementation; it can teach the gate nothing.

## What I did — gates added, mutants written, `--apply-all` verbatim

No gate added or changed (frozen since `REVIEW-L3.5.md`; §4 discipline held — the four signatures the
builder implemented are exactly the four I froze without seeing code). I wrote the four recorded
mutants under `gates/L3/l35/mutants/`, one per gate, each reproducing a **real, shippable defect** and
each keyed **against code**, never a comment (`docs/04` #5):

| mutant | the shippable bug it reproduces | gate that must redden |
|---|---|---|
| `g-l35a-range-a-map` | collect into `map[id]env`, emit by ranging it — Go's randomized map order (the v1 broker defect, `docs/01` §4.1) | G-L3.5a reproducible |
| `g-l35b-drop-tiebreak` | `sort.Slice`→`SliceStable` + drop the `a.ID<b.ID` content tie-break — "stable sort, so I don't need a tie-break": ties now follow store-feed position | G-L3.5b total order |
| `g-l35c-blank-why` | `Why: whySurfaced(now,e)` → `Why: ""` — a Tier-3 alarm wearing a Tier-2 badge | G-L3.5c every why |
| `g-l35d-drop-last` | `ranked = ranked[:len(ranked)-1]` — a top-K threshold leaking into the ranker; a candidate lost before the surface sees it | G-L3.5d bijection |

```
$ sh scripts/mutants.sh --apply-all gates/L3/l35
  g-l35a-range-a-map.sh: RED  (gate TestGL35a_ReproducibleOrder caught it)
  g-l35b-drop-tiebreak.sh: RED  (gate TestGL35b_TotalOrderPermutationInvariant caught it)
  g-l35c-blank-why.sh: RED  (gate TestGL35c_EverySurfacedCarriesWhy caught it)
  g-l35d-drop-last.sh: RED  (gate TestGL35d_OutputIsBijectionOntoCandidates caught it)
MUTANT PASS: every recorded mutant made its gate RED.
```

**a and b proven non-redundant (mechanical, not asserted).** I applied the `g-l35b` mutant and ran
gate (a) alone: it stayed **GREEN** — a stable sort is reproducible on identical input, so (a) cannot
see the unstable-tie / position-follows-input defect that (b) catches. Neither gate subsumes the
other. This repeats the L0.5 c/d property and confirms the builder's own throwaway-mutant finding in
`REPORT-L3.5.md` mechanically.

**Every mutant compiles.** I checked each mutated `salience.go` builds before trusting the redness, so
each gate reddens on its **assertion**, not on an incidental build break (an early draft of `g-l35b`
put an inline `// MUTANT` comment mid-`func` signature and broke compilation — caught and fixed before
recording; `g-l35c`'s blank-why is written as bare `Why: ""` for the same reason, no trailing comment
inside the struct literal to swallow a brace). Baseline `l35/` re-run GREEN, working tree clean of
product-code changes (only the new `mutants/` dir is added).

## The builder's `## HOLES` — each resolved or deferred

1. **`/v1/status` "exercised" is N/A; `Rank` sits on the A03 dead-export ledger — RESOLVED, not a
   regression.** Verified directly: `go test A03` is RED and lists `services/agent/salience.go:44 Rank`
   among the dead exports; a grep for any `.Rank(` consumer in `services/` finds **none**. This is the
   intended **governance-precedes-consumer** state — `Rank` is a pure function with no capability
   registration and no serving path to flip `exercised`, and its consumer (L5.2's presentation cut + the
   loop that pulls L2 candidates and calls `Rank`) is not built. The builder is right that `Surfaced` is
   *not* on the ledger — `Rank`'s own signature consumes it. **Do not green A03; do not alarm.** L3.5 is
   the newest member of the same deferred-consumer class already carried there (`AssembleAnswer`/
   `AssembleReport`/`NewLoop`/…), awaiting the AGENT SERVING PATH.

2. **`docs/05` §2 names no home for the salience ranker — DEFERRED (docs hole, not a gate).** Standing
   hole, same class as the L0.2/L0.4/L0.5 home holes. I froze the home to `services/agent` in the L3.5
   CONTRACT (the ranker adds no import surface and is part of the agent); the builder placed it there and
   agrees. This wants a `docs/05` edit from Dave, which this loop cannot make — recorded, proceeding with
   the defensible reading, not stalling (`docs/03` §0).

3. **No LIVE half owed for L3.5 — ACCEPTED.** By design: salience touches no model, so CI green is
   sufficient (the gate's own docstring, and the L3.5 CONTRACT). Distinct from the LIVE work still owed
   elsewhere in the tree — L3.4 bait (needs L2.5 funnel + golden corpus + real model), L0.4/L0.5 LIVE
   halves, L0.6 thermal — none of which this unit touches.

## The builder was right

- **It confirmed a & b are non-redundant with its own reverted throwaway mutants** before trusting the
  green — the exact `--apply-all` non-redundancy result above. That self-check is the discipline the
  reviewer's prompt asks for, done by the builder unprompted.
- **It examined both seams I flagged as arguable** (filter-vs-order, `now` presence) and *agreed with my
  choice rather than routing around either* — `Rank` orders all candidates (the top-K cut stays L5.2's),
  and `now` is retained for recency. It brought no argument because it found the frozen shape correct.
  That channel is load-bearing; honoured plainly.

## My own errors / notes

- None new this round. The one draft error (the compile-breaking inline comment in `g-l35b`) was caught
  by my own "does it compile?" check before it was recorded — named here so the record is complete, not
  buried.
- `REVIEW-L3.5.md` named three limits the gate cannot see (deterministic-but-*wrong* formula; a hidden
  package-global model; a *sibling* push API alongside `Rank`). Acceptance does not change them — they
  remain honest, uncovered limits, not defects, because `docs/` pins no salience formula and the
  signature freeze forbids a model *parameter*, not a hidden global. I did not add a gate to chase them:
  gating "which record ranks first" would invent architecture `docs/` does not fix (`docs/03` §0).

## Verdict / state

**L3.5 ACCEPTED — unit DONE.** `gates/L3/l35/` GREEN; `gates/L3/l35/mutants/` 4/4 proven RED by
`--apply-all`; a & b mechanically non-redundant. `l31`–`l34` unaffected. A03 remains RED-by-design
with `Rank` newly on its dead-export ledger — the governance-precedes-consumer state, awaiting the
AGENT SERVING PATH; **not greened, not alarmed.** Standing docs hole: `docs/05` §2 still names no home
for the ranker (frozen to `services/agent` here). Still owed across the tree, all genuinely LIVE
(Dave's / real-hardware, not this loop): L3.4 LIVE bait, L0.4/L0.5 LIVE halves, L0.6 thermal.
