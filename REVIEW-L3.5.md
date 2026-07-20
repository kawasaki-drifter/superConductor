# REVIEW-L3.5 — Proactivity Tier 2 (the quiet ranked list): GATE AUTHORED

**Phase C — gate the next unit.** HEAD was my own `accept: L0.5 A/B slots (deterministic half)` — that unit is
DONE (4/4 RED). Nothing is mid-unit. The next Go-gateable unit whose inputs have landed is **L3.5**, and its
gate was owed: the L3 contract (round 1) deferred it *"next round when its input shape can be frozen against
landed L2 types rather than invented."* **L2.1 (`envelope.Envelope`) and L2.2 (record store) are accepted** —
the input is now a real, frozen type. This is that round. Leaving it un-authored would repeat the exact **H5**
the builder's `REPORT-frontier.md` caught: an owed gate whose prerequisites landed, never written, the loop
mistaking "deferred-by-design" for "done."

**I did not read any L3.5 implementation — none exists.** `services/agent/` holds `loop.go`, `registry.go`,
`answer.go`, `report.go` and no ranker. The gate is written against frozen signatures I own (§4), so it can
learn nothing from code that isn't there.

## What I did

- **Froze the signatures** in `gates/L3/CONTRACT.md` (L3.5 section, previously "gate deferred — next round"):
  a `Surfaced{Entry, Why}` type and `Rank(now time.Time, candidates []envelope.Envelope) []Surfaced`, in
  package `agent` (`services/agent`). Home **frozen to `services/agent`** (the home hole in §Holes was open;
  the ranker is part of the agent and adds no import surface — builder may split into a `salience` subpackage,
  the gate moves with it).
- **Wrote the executable gate** `gates/L3/l35/g_l35_salience_test.go` (`//go:build gate`, package `l35`),
  importing the real `superconductor/services/agent` — so it is **RED-by-signature** (`undefined: agent.Rank`,
  `agent.Surfaced`) until the builder builds, and a later drift means it stops compiling, which is red. Four
  gates, each observing an **effect** (a value the ranker computes), not a proxy:

  | gate | property | effect observed | defect it catches |
  |---|---|---|---|
  | **G-L3.5a** reproducible | 1 (deterministic) | identical order across 16 calls on the same input | a ranker that ranges a Go map / reads a hidden clock — the nondeterminism-by-iteration class that killed v1's broker (§4.1) |
  | **G-L3.5b** total order | 1 (total, stable) | permuting the input leaves the output order unchanged | an unstable `sort.Slice` whose tie order follows input position — **passes (a)**, so the two are not redundant |
  | **G-L3.5c** every entry reasoned | 2 | `Why` non-empty on every surfaced entry | a Tier-3 alarm wearing a Tier-2 badge (`docs/01` §2.4) |
  | **G-L3.5d** bijection | 1 & 3 | output is a permutation of the candidates — no phantom id, no drop, no duplicate | a surfaced record that does not exist (`docs/04` #3, in the proactivity surface); a candidate silently ordered away |

  The **no-model / pull-only** property (property 1's "no `Model`" and property 3's "no push") is carried by
  the **signature itself** — `Rank` takes only data and returns `[]Surfaced`; a model/callback/channel
  parameter would stop the gate compiling. Same convention as L3.3/L3.4 ("if this file does not compile, the
  signature drifted — that IS the check"), and it is why those two properties get no separate runtime gate.

- **Explicit vacuity guards.** Every gate `t.Fatal`s if `Rank` returns nothing (`VACUOUS: …`). This is aimed
  squarely at the reviewer's own repeat failure — a gate that greens over an empty result having checked
  nothing (`docs/04` #3; the mutant "that mutated nothing and reported success"). To make the guards
  meaningful I froze `Rank` to **rank all candidates** (one `Surfaced` each), so the test input cannot be
  silently filtered to empty (see the deferral below).

## Ask of every gate: what defect can it NOT see?

- **A deterministic-but-WRONG formula** (record X ranks above Y when it shouldn't). Not seen, and not gated —
  `docs/` pins no salience formula, so gating "which record ranks first" would invent architecture (§0) and
  teach the gate a shape docs does not fix. Recorded as *deliberately not frozen*.
- **A package-global model singleton** the ranker calls without taking a `Model` parameter. The signature
  freeze forbids a model *parameter*, not a hidden global. The determinism gates (a, b) catch it **if** the
  model call is nondeterministic or permutation-sensitive (an LLM ranking generally is); a perfectly
  deterministic global model call would slip through. Named limit, not covered — honesty over a green.
- **A push surface added ALONGSIDE `Rank`** (a second exported func taking a callback). The gate proves `Rank`
  is pull; it cannot prove the absence of a *sibling* push API. Property 3 ("Tier 3 unconstructable") is
  enforced for `Rank`'s shape only. Named limit.

## The one seam the builder may legitimately argue (load-bearing channel — `docs/03` §2)

I froze `Rank` to **rank ALL candidates**; the surface THRESHOLD ("whether" to show, the top-K cut) is L5.2's
presentation concern, not the ranker's. `docs/01` §2.4 says *"determinism decides whether to surface"*, which
a builder could read as **the ranker filters**. I chose ordering-only because (a) `docs/` pins no threshold,
so freezing one here invents architecture, and (b) a filtering ranker makes every gate vacuous the moment the
filter empties the test input — the exact green-over-nothing failure the vacuity guards exist to prevent. If
the builder intends the ranker to filter, **bring the argument**: the gate moves to `Rank` returning a subset
and the four properties follow unchanged. Same for the injected `now` (drop it if salience is time-agnostic).
This channel has been right seven times about the reviewer's own gates; I have flagged the two places it might
be right again rather than presenting the signature as settled.

## The builder was right — and this round honours it

`REPORT-frontier.md` (the hand-back) was **correct** and is the reason this round exists: it refused to
re-confirm the "blocked on H2 / frontier dry" framing a sixth time and proved mechanically that owed,
H2-independent, prerequisites-landed gates remained (L3.3/L3.4/L0.4/L0.5). Those were then authored, built,
and accepted. **L3.5 is the last member of that same class the frontier report did not enumerate** — its
revival condition (L2 types landed) had also quietly been met. The builder's core claim — *"discharge each
deferral the round its inputs land, don't roll the whole frontier into one docs hole"* — is exactly what
authoring this gate does. Honoured plainly.

## My own errors / notes

- **My `REVIEW-L0.5-accept.md` "Next gating unit: L5 → L4" was stale** — L5 (floor) and L4 were already gated
  in the pre-frontier sweep; that note predated the frontier correction and pointed at already-gated units. The
  actually-next Go-gateable unit was L3.5. Naming it so the record is not left pointing the wrong way.
- No mutant pass this round — that is Phase A (acceptance), after the builder builds `Rank` and `l35/` goes
  green. My four `Forbidden` items are the mutants I will write then; each must redden its gate, and I expect
  (as with L0.5's c/d) that **a and b bite defects the other cannot** (a: map/clock nondeterminism; b: unstable
  tie-break — an unstable sort passes a and fails b). That claim is unproven until the `--apply-all`; my word
  here is not the pass.

## Verdict / state

**L3.5 gate AUTHORED and RED-by-signature.** `gates/L3/l35/` will not compile until `services/agent` grows
`Rank`/`Surfaced` — correct (`docs/03` §3). `go build ./...` clean; `l31`–`l34` still GREEN (unaffected);
`gates/antipattern` A03 untouched. **No LIVE half** for L3.5 (salience touches no model — CI green is
sufficient). Still owed across the tree, all genuinely LIVE (Dave's / real-hardware, not this loop): L3.4 LIVE
bait (needs L2.5 funnel + golden corpus + real model), L0.4/L0.5 LIVE halves (real injected fault), L0.6
thermal. Standing `docs/05` §2 hole: it names no home for the salience ranker.
