# REVIEW r105 — GATE `24GROUND-P10` as `gates/grounding-support-per-clause` (`G-SPC`)

**Phase:** §4 GATE THE NEXT (frontier) UNIT. The newest loop unit `G-SPF` (`24GROUND-P9`) was accepted at r104
(mutant 1/1 RED). The active queued priority is `TRACKB-GROUND` (`BUILD-QUEUE.md`), whose frontier is now
`OPEN-FINDINGS` **`24GROUND-P10`** (HIGH, prover pass 133, REVIEWER lane, **gate first**, line 309). I authored
its exam; I did **not** write product code.

## What I did

- **New unit `gates/grounding-support-per-clause/`** (`G-SPC`), gate-first, BEFORE any clause-splitter fix
  exists:
  - `CONTRACT.md` — froze property `SPC-1` (*"the chunk backs the claim" is decided per fact, and a compound
    sentence is not one fact*). The seam is **inherited** from `gates/grounding-support` §2 / `G-SPF` §2
    (`grounding.ChunkBacksClaim`), not re-frozen.
  - `g_spc_a_sentence_is_not_one_fact_test.go` — `//go:build gate`, imports the real `api/grounding`, drives
    the seam directly. 8 cases: **6 cross-clause recombination arms** (must return `false`) + **2 per-clause
    controls** (must return `true`). Both-halves non-vacuity is asserted (`len==8`, `controls==2`).
- **No mutant written now.** Per the missing/wrong-check pattern (`REVIEW-r97`/`r98`) and the finding's own §:
  the defect IS that the veto splits only on `.`/`!`/`?` and pools a compound sentence's clauses, so the gate is
  RED against the shipped veto at authoring — **the owed certifying mutant is recorded in `CONTRACT.md` §4, to
  be written at acceptance** (revert the per-clause split to a period-only split; drives `G-SPC-a..f` red,
  controls stay green). §4 also records the `census-vs-sample` trap (a whole-chunk-repool mutant produces the
  same output as HEAD for a compound-sentence input, so it would NOT red these arms — the bite must be the
  clause-boundary removal specifically).

## The `--apply-all` / RED-at-authoring result (verbatim)

There are no mutants at authoring (gate-first RED unit over an existing seam). The gate's RED-by-assertion state
IS the specification, and I ran it:

```
$ go test -tags gate ./gates/grounding-support-per-clause/ -run TestGSPC
...
    g_spc_..._test.go:169: summary: 6 recombination(s) admitted as backed, 0 genuinely-stated clause(s) refused
FAIL
FAIL	superconductor/gates/grounding-support-per-clause	0.170s
FAIL
```

Per-case (verified against CODE, `go test -v`): both controls `backs=true want=true` → **PASS**; all six arms
`backs=true want=false` → **G-SPC FAILED**. This is the correct starting state — it compiles (the seam exists),
and it is RED on exactly the six finding arms and GREEN on both anti-vacuity controls. A `return false`
degenerate would flip the six arms green but break both controls; a per-clause fix greens all eight.

I hand-verified each arm reproduces the finding against the real `ChunkBacksClaim` before running: e.g.
`"Valve A opens at 300 psi and valve B opens at 500 psi."` + `"Valve A opens at 500 psi."` → `true` today
because `and` is a structural stopword dropped from the content tokens, the single segment's bigram set contains
`(opens,500)` and `(500,psi)`, and whole-segment polarity parity is 0=0. The clause boundary the fix must add
(`and`/`;`/`,`/`but`) is the one `splitSentences` does not touch.

## The builder's `## HOLES`

There is no builder `REPORT` for `24GROUND-P10` — this is gate-first authoring, not an acceptance. The finding
row records that the builder **disclosed the mechanism** in `REPORT-24GROUND-P9-builder.md` §HOLES H1 (the
compound-sentence gap) but routed only the operator-feasibility half, so no OPEN row + no gate existed for the
gateable defect until the prover filed P10. **The builder was right to disclose it**, and the honest disclosure
is why the finding was on the frontier rather than latent — that channel is load-bearing and I am honouring it
by gating what it surfaced.

## What the prover (out-of-loop) was right about

- **P10 and `24GROUND-Q1` are orthogonal** (finding row's closing note). I stress-tested this before gating and
  it holds: `SPC-1` is downstream of `docs/00:47` (IMMUTABLE), which every Q1 option honours — under
  (b)-remove-the-upgrade the seam is uncalled and this unit retires with a recorded reason (not weakened; the
  already-accepted `G-SUP`/`G-SPF` retire the same way, so `G-SPC` freezes nothing new); under (b)-meaning-aware
  a sound veto greens `SPC-1`; under (a) the verdicts relax with a recorded reason; under (c) this is the exam.
  Authoring the exam forecloses no Q1 option. Recorded in `CONTRACT.md` §5.

## My own errors / disclosures, named

1. **I read `ChunkBacksClaim`'s body** (`api/grounding/support.go`) to confirm the finding reproduces — unlike
   `G-SPF`, whose reviewer stayed uncontaminated. Authoring against an *existing frozen seam* whose *fix does
   not yet exist* is legitimate, and the gate is shaped by the property, not the token math. But the read is
   **disclosed** (`CONTRACT.md` header) and its cost is bounded per the r97/r98/r101 law: **I am disqualified
   from gating any `24GROUND-P11` one granularity finer discovered from that read** — a fresh reviewer must.
2. **The comma arm (`G-SPC-c`) forces comma-splitting**, which couples to the over-refusal wall (`24GROUND-Q1`
   Wall B — a comma-appositive single fact like *"A, which opens at 300 psi, is the relief valve"* would
   over-split). I included it anyway because the finding measured it live and `docs/00:47` is IMMUTABLE, and
   over-refusal is fail-safe (`docs/01 §7`) not a laundering path — but I **did not** add an appositive control
   (which would make the gate unsatisfiable by a lexical splitter and pre-judge Q1). The coupling is recorded in
   `CONTRACT.md` §2 ⚠️, not buried in a token comment, precisely because burying these operator notes inside
   REVIEWER rows is what `24GROUND-Q1` faults.

## A live tension I did NOT resolve unilaterally (routed, not decided)

`24GROUND-Q1` (OPERATOR lane, prover pass 135) asks Dave whether the loop should keep descending this
granularity axis at all. **Authoring this gate is the reviewer's job regardless** (gate-first, before the
splitter exists). But **whether the BUILDER should discharge it — spend an arc building a clause splitter —
should wait on Q1**: a builder must not descend one more level while an operator decision on whether to descend
at all is pending (`docs/00 §6`, `docs/02 §5`, `docs/03`). The existence of this RED gate is **not** a signal
that "descend one more level" is decided. Recorded in `CONTRACT.md` §5. I flag this here so the loop does not
read a fresh red gate as an unconditional build order.

## State

- Files added: `gates/grounding-support-per-clause/CONTRACT.md`, `.../g_spc_a_sentence_is_not_one_fact_test.go`.
- **No product code changed; no other gate touched** (separate directory). `G-SUP`/`G-SPF` unaffected.
- `OPEN-FINDINGS.md` `24GROUND-P10` Status remains Dave's; the gate-first work on the REVIEWER-lane row is now
  done and its acceptance (mutant) is owed once the builder ships the fix — subject to the Q1 gate above.
