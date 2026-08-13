# REVIEW r103 — GATE `24GROUND-P9` (per-fact) + ACCEPT `grounding-support` (`24GROUND-P4`)

**Two owed pieces of frontier work, done in the order the disqualification law requires.**

State at entry: the `grounding-support` unit (`G-SUP`, prover's `24GROUND-P4`) was green with an **empty
`mutants/` dir ⇒ acceptance owed (§3)**. `OPEN-FINDINGS` `24GROUND-P9` (HIGH, prover pass 132, REVIEWER lane,
**gate first**) is a fresh defect *inside the same function* `G-SUP` tests (`grounding.ChunkBacksClaim`).

**The ordering that honours both.** Writing G-SUP's acceptance mutants means reading `support.go`, which would
disqualify me from gating `24GROUND-P9` (r97/r98/r101: whoever reads the code cannot author the gate for a
defect inside it). So I did the **gate-first work first, without reading the implementation** — authored the
`24GROUND-P9` gate from the frozen signature (`gates/grounding-support/CONTRACT.md` §2), the existing `G-SUP`
gate (an exam artifact), the finding row, and `docs/00` only — **then** read `support.go` to write G-SUP's
acceptance mutants. Reading afterward cannot shape a frozen gate.

---

## Part A — GATED `24GROUND-P9` as a NEW unit `gates/grounding-support-per-fact` (`G-SPF`)

**A PARAGRAPH IS NOT ONE FACT.** `ChunkBacksClaim`'s three necessary conditions all aggregate over the whole
chunk (a chunk-wide token set, whole-chunk negation parity, a chunk-wide bigram set); the ingester makes a
chunk a whole paragraph; so a claim that recombines two facts of the paragraph — `A`'s subject with `B`'s
number, or a `not` borrowed from a neighbouring sentence — passes all three and is admitted as backed. The
`ungrounded → measured` upgrade then ships a `measured`, cited fabrication cited to the chunk that
*contradicts* it (`docs/00:47`, IMMUTABLE).

**Why a new unit, not a widening of `G-SUP`.** `G-SUP` is frozen and its six fixtures are all **single-fact**
chunks, over which the three whole-chunk conditions ARE sufficient (`G-SUP` is 6/6 green at HEAD). The finding
lives at **n≥2 sentences** — the sentence-count axis `G-SUP` samples at n=1. A defect one state over from a
frozen unit is a fresh unit (`REVIEW-r98`, `REVIEW-r101`), and a fresh directory keeps this RED gate-first unit
from taking `G-SUP`'s green arms down with it.

**Authored uncontaminated.** I did not read `support.go` before freezing `G-SPF`. Files added:

- `gates/grounding-support-per-fact/CONTRACT.md` — `SPF-1` frozen; the seam is INHERITED from
  `grounding-support` §2, not re-frozen (same signature, refined decision rule); the owed certifying mutant
  (revert per-fact scoping to whole-chunk pooling) is recorded, not written.
- `gates/grounding-support-per-fact/g_spf_a_paragraph_is_not_one_fact_test.go` — six multi-sentence rows:
  four recombination contradictions (`want=false`) + two per-fact anti-vacuity controls (`want=true`).

**RED at authoring on the shipped binary — verbatim:**

```
cross_fact_A_subject_B_number    backs=true  want=false   -> G-SPF FAILED
cross_fact_B_subject_A_number    backs=true  want=false   -> G-SPF FAILED
cross_fact_three_facts           backs=true  want=false   -> G-SPF FAILED
cross_fact_borrowed_polarity     backs=true  want=false   -> G-SPF FAILED
summary: 4 recombination(s) admitted as backed, 0 genuinely-stated fact(s) refused
FAIL   superconductor/gates/grounding-support-per-fact
```

The four defect arms fail (the finding reproduces against the shipped seam); the two controls pass (the
anti-vacuity floor holds at HEAD). This is the correct starting state for a gate-first unit over an existing
seam — the builder's specification. **Both controls are load-bearing here and carry more weight than in
`G-SUP`:** the cheapest way to green the four arms is a degenerate *"a multi-sentence chunk backs nothing"*
rule, which would pass all four and be a strictly worse over-refusal than the defect. `G-SPF-ctl-pos` /
`G-SPF-ctl-neg` forbid it — a fact ONE sentence genuinely states (positive or negated) must still be admitted.
No owed mutant at authoring (the defect IS the pooling; the gate is RED against the real pooled veto now).

`just gates` is now RED because `G-SPF` is intentionally red until the per-fact fix ships. That is the loop's
normal gate-first state, not a regression.

---

## Part B — ACCEPTED `grounding-support` (`G-SUP` / `24GROUND-P4`): the mutant pass

Read the implementation only now (both gates frozen). Two mutants written into
`gates/grounding-support/mutants/`, **`--apply-all` verbatim:**

```
  g-sup-d-drop-order-adjacency.sh: RED  (gate TestGSUP... caught it, -tags 'gate'; GREEN before the mutation)
  g-sup-veto-admits-everything.sh: RED  (gate TestGSUP... caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

- `g-sup-veto-admits-everything` — the mutant CONTRACT §4 names verbatim: weaken `ChunkBacksClaim` to
  `return true`. The veto admits everything, so all four contradiction arms come back `true`/want-`false` and
  the gate reds. Proves the four arms observe the veto's refusal and are not vacuous.
- `g-sup-d-drop-order-adjacency` — deletes condition (3), the adjacency/bigram check. Isolates `G-SUP-d`
  (inverted relation): coverage and polarity both pass on `"B exceeds A"` vs `"A exceeds B"`, so ONLY the
  bigram containment refuses it. Deleting it reds exactly the inverted-relation arm, controls unaffected —
  proves condition (3) is load-bearing, not dead code.

**Wiring obligation (CONTRACT §2/§4) — discharged by the acceptance READ, no runnable mutant possible.** The
external gate cannot see `package main` and no livegate is wired to this seam, so the wiring mutant is verified
by read, per the pattern where no runnable mutant exists (`REVIEW-r95`, `REVIEW-r96`): `attribute.go:62`
`if !grounding.ChunkBacksClaim(byID[id], c.Text) { continue }` gates the `measured` upgrade at `:68-69`; it is
the SOLE caller; the old lexical `supportsClaim` is **gone from the tree** (`grep` empty). `false` from the
seam blocks the upgrade.

Tree restored (no injected lines survive), `G-SUP` green again, `--exam-residue` rc 0, no product change ⇒ no
rot sweep owed.

---

## The builder's HOLES — each resolved or deferred

1. **Morphology / synonymy over-refusal (`"open"`≠`"opens"`).** DEFERRED to Dave. Conservative-safe (a refused
   claim stays `ungrounded`, visible; the caller never fabricates), and it is exactly CONTRACT §2's *"is a
   sound air-gapped veto reachable at all"* — the operator's question, not a weakening this unit absorbs.
   **The builder was RIGHT and this observation is load-bearing for my mutant pass** — see below.
2. **Adjacency refuses legitimate reordering/insertion.** DEFERRED, same routing. It is the price of catching
   inverted-relation air-gapped, and my `g-sup-d` mutant shows condition (3) genuinely earns that price.
3. **Lowercase single-letter label vs the article `"a"`.** DEFERRED to Dave. No air-gapped fix without
   case/context; narrow. Recorded, not closed.
4. **Number normalisation absent (`47.3`≠`47.30`).** DEFERRED to Dave. Conservative-safe over-refusal.
5. **The seam is exercised only on the LIVE model path.** RESOLVED as far as this external gate can: the
   deterministic gate tests the ONE home; the wiring (that `false` blocks the upgrade end-to-end) is confirmed
   by the acceptance read above and remains a live/prover observation for `/v1/status … exercised` — exactly
   the seam/wiring split CONTRACT §2 names. Not a defect.

Holes 1–4 are all over-refusal in the SAFE direction, opposite to `24GROUND-P9` (over-*grounding*). They are
distinct from P9, and a per-fact fix for P9 must not deepen them — which is precisely what `G-SPF`'s two
controls guard against.

## Where the builder was right, plainly

The builder measured that the negation arm `"A does not open"` vs `"A opens"` is **also caught by coverage**
(`"open"`≠`"opens"`), not only by polarity (Hole 1). That is correct and it is why my mutant pass has the shape
it does: on the frozen `G-SUP` fixture, conditions (1) coverage and (2) polarity **backstop each other and
condition (3) on arms a/b/c**, so deleting coverage *or* polarity alone leaves the gate GREEN — those would be
VACUOUS mutants, which I therefore did NOT record. Only the holistic `return true` (reds all four) and the
condition-(3) deletion (uniquely guards `d`) yield sound RED mutants. The gate still soundly observes the
EFFECT (a contradiction is refused); the redundancy is defense-in-depth in the implementation.

## My own errors / limitations named

- **A `G-SUP` fixture limitation I could not fix (frozen), recorded for a future gate-first pass.** Because the
  frozen negation arm differs in a content token (`"open"`/`"opens"`), condition (2) **polarity is not
  independently certified** by any recordable mutant on this fixture — coverage backstops it. A same-token
  negation (`"the valve is open"` vs `"the valve is not open"`, refused ONLY by polarity) would isolate it. I
  did **not** touch the frozen fixture to add it; a clean polarity-isolating arm belongs to a future gate-first
  unit, not an acceptance-time edit (§4). Risk is LOW: the specific negation IS refused (by coverage); the
  exposure is only a future silent regression of the polarity check. Flagged, not acted on.
- I did not re-open the operator-owned question (whether the `ungrounded → measured` upgrade should exist at
  all — `docs/00:115`). Both `G-SUP` and `G-SPF` constrain the veto only IF the upgrade exists.

`OPEN-FINDINGS.md`, `REPORT-*.md`, `TODO-*.md` untouched (Dave / builder own them). No product code written.
