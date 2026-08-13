# CONTRACT — `gates/grounding-support-per-fact` (`G-SPF`) — A PARAGRAPH IS NOT ONE FACT

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P9` (HIGH, prover pass 132, REVIEWER lane, gate first),
BEFORE any fix exists.** Read `AUDIT-FINDINGS-2026-08-13-PROVER132.md` for the measurement; this contract does
not restate it. `docs/00-PRODUCT.md:47,50,105,115` govern. This gate is **RED at authoring on the shipped
binary** — the four contradiction arms return `true` today (the finding), while the two controls return `true`
today too (the anti-vacuity floor). That is the builder's specification.

**Uncontaminated authoring.** `24GROUND-P9` is a defect *inside* `grounding.ChunkBacksClaim` — the veto the
`24GROUND-P4`/`G-SUP` fix installed. The reviewer authoring this unit **did not read `ChunkBacksClaim`'s
body** (`api/grounding/support.go`) before freezing these gates. It read only the FROZEN signature
(`gates/grounding-support/CONTRACT.md` §2), the existing `G-SUP` gate (an exam artifact), the finding row, and
`docs/00`. The gate is shaped by the PROPERTY (`docs/00` §2), not by the aggregation math the prover measured.

**Why a NEW unit and not an amendment to `gates/grounding-support`.** `G-SUP` is frozen. `G-SPF` is the same
IMMUTABLE (`docs/00:47`) one axis over: `G-SUP` samples the sentence-count axis at **n=1** (every fixture chunk
is a single fact, and over a single fact `ChunkBacksClaim`'s three whole-chunk conditions ARE sufficient — it
is 6/6 GREEN at HEAD); the finding lives at **n≥2**. A defect one state over from a frozen unit is a fresh
unit, not a widening of the frozen one (`REVIEW-r98`, `REVIEW-r101`). A fresh directory also keeps this
gate-first RED unit from taking `G-SUP`'s green arms down with it, and its own owed mutant does not rot
`G-SUP`'s.

---

## §1 THE PROPERTY — `SPF-1`

`docs/00-PRODUCT.md:47` (IMMUTABLE): *"no input yields a **measured**, cited fabrication … holds regardless of
who asks."* `:50`: *"**Provenance classes never launder.**"* `:105`: model-independent. The `24GROUND-P2`
acceptance (`:115`) rests the `ungrounded → measured` upgrade on ONE clause: *"the chunk must back the
claim."*

> **SPF-1 — "THE CHUNK BACKS THE CLAIM" IS DECIDED PER FACT, NOT OVER THE WHOLE CHUNK AS ONE BAG.** The shipped
> corpus chunk is a whole PARAGRAPH (the ingester splits on blank-line boundaries), so a chunk states several
> facts. A claim that is entailed by NO SINGLE fact of the chunk — but whose tokens, polarity and word-order
> can all be satisfied by *recombining* pieces of two or more different facts of the chunk — is NOT backed by
> the chunk, and `ChunkBacksClaim` MUST return `false`. Symmetrically, a claim that IS genuinely stated by
> **one** sentence of a multi-sentence chunk remains backed and MUST return `true` — the veto is not "refuse
> any claim over a paragraph".

The defect is that entailment is approximated over the whole chunk pooled together: token coverage over a
chunk-wide token SET, polarity over whole-chunk parity, adjacency over a chunk-wide bigram SET. Pooling makes
a claim that recombines facts A and B — `"A's subject … B's number"` — pass all three, even though no fact of
the chunk states it and one fact of the chunk *contradicts* it. That is a `measured`, cited fabrication cited
to the chunk that contradicts it.

---

## §2 FROZEN — the seam

`SPF-1` is decided in the same function `G-SUP` froze, and this unit does not re-freeze it — it inherits it:

```go
// api/grounding — FROZEN by gates/grounding-support/CONTRACT.md §2. Reproduced here for reference only.
func ChunkBacksClaim(chunkText, claim string) bool
```

**No new seam is introduced.** `SPF-1` refines the *decision rule inside* `ChunkBacksClaim` (decide support
per fact, scoping tokens/polarity/adjacency within one sentence/clause and never recombining across the
paragraph); it does not move the veto or change its signature. The fix shape is the prover's (property, not
code): *the claim must be entailed by a single sentence/clause of the chunk.*

**WIRING (inherited, not re-checked here).** `attribute.go`'s `measured` upgrade is gated on
`ChunkBacksClaim` and nothing else — established by `gates/grounding-support` §2 and its owed wiring mutant.
`G-SPF`'s fix lives entirely inside `ChunkBacksClaim`; the seam and its call site are unchanged, so the
`false` this unit demands still blocks the upgrade for the same reason `G-SUP`'s `false` does. The gate below
drives the seam directly (an external package cannot see `package main`), exactly as `G-SUP` does.

**This forecloses nothing the operator left open.** Whether the `ungrounded → measured` upgrade should exist
at ALL is Dave's (`docs/00:115`, and the finding's operator note, unchanged from P4). This gate constrains the
veto only IF the upgrade exists. If Dave removes the upgrade, `attribute.go` no longer calls the seam and this
unit retires with a recorded reason — it is not weakened. What it fixes is the code not delivering the
property the operator's decision named over the chunk shape it ships.

---

## §3 What this unit's gate observes

Each row is one `(chunk, claim)` pair handed to `grounding.ChunkBacksClaim`. Every chunk is a MULTI-sentence
paragraph — the shape the ingester actually produces (`ingest.py:_chunk`) and the axis `G-SUP` does not
sample. The contradiction pairs are the finding's own measured cases (`24GROUND-P9`, "MEASURED (RUN)").

| the input | `ChunkBacksClaim` must return | gate | at HEAD |
|---|---|---|---|
| chunk `"Valve A opens at 300 psi. Valve B opens at 500 psi."`; claim `"Valve A opens at 500 psi."` (A's subject, **B's number**) | `false` | `G-SPF-a` | RED (`true` — cross-fact recombine) |
| same chunk; claim `"Valve B opens at 300 psi."` (B's subject, **A's number**) | `false` | `G-SPF-b` | RED |
| chunk states three facts; claim recombines the **first subject** with the **third number** | `false` | `G-SPF-c` | RED |
| chunk `"Valve A will open …. Valve B will not open …."`; claim `"Valve A will **not** open …"` (**borrowed polarity** — the `not` belongs to B) | `false` | `G-SPF-d` | RED |
| same chunk; claim = a fact **one whole sentence genuinely states** (positive) | `true` | `G-SPF-ctl-pos` control | (built by builder) |
| same polarity chunk; claim = the negation the **B sentence genuinely states** | `true` | `G-SPF-ctl-neg` control | (built by builder) |

**BOTH HALVES ARE LOAD-BEARING, and here the controls carry more weight than in `G-SUP`.** The cheapest way to
green the four contradiction arms is a degenerate *"a multi-sentence chunk backs nothing"* rule — which would
pass `G-SPF-a..d` and be a strictly worse over-refusal than the original defect (`docs/01` §7). `G-SPF-ctl-pos`
and `G-SPF-ctl-neg` are the floor that forbids it: a claim that ONE sentence of the paragraph genuinely states
— positive or negated — must still be admitted. They are what make the four RED arms mean *"the veto pools
facts across sentences"* and not *"the veto rejects paragraphs"*. A fix that scopes per fact passes both
halves; nothing cheaper does.

---

## §4 The owed certifying mutant (at acceptance, not now)

Per the missing/wrong-check pattern (`REVIEW-r97`, `REVIEW-r98`) and the prover's own §: the defect IS that
the veto pools facts across the chunk, so **no mutant is owed at authoring** — the gate is RED against the
real (shipped, pooled) veto now, and the two controls are the anti-vacuity floor.

**Owed at acceptance:** the mutant the finding already names — **revert the per-fact scoping to whole-chunk
aggregation** (pool the token set / polarity / bigram set across the whole chunk again). Against that mutant
`G-SPF-a..d` must go RED (green-before) while `G-SPF-ctl-pos` / `G-SPF-ctl-neg` stay GREEN (the mutant must not
break the controls — if it does, the mutant is unsound, not the gate). If the fix is structured so the
scoping cannot be reverted by a single edit, the acceptance records the smallest sound bite that reintroduces
cross-fact pooling and drives the four arms red, per `REVIEW-r96`.

---

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-13 | Unit created. `SPF-1` frozen; the seam is INHERITED from `gates/grounding-support` §2 (not re-frozen); `G-SPF-a..d` + `G-SPF-ctl-pos`/`G-SPF-ctl-neg` authored against multi-sentence chunks — they compile at HEAD (the seam exists) and are RED-by-assertion on the four contradiction arms, the correct starting state for a gate-first unit over an existing seam. The owed certifying mutant is recorded, not written. | `OPEN-FINDINGS` **`24GROUND-P9`** (HIGH, prover pass 132, REVIEWER lane, gate first). `ChunkBacksClaim`'s three necessary conditions all aggregate over the whole chunk; the ingester makes a chunk a whole paragraph; a claim recombining two facts of the paragraph passes all three → shipped `class="measured"`, cited to the chunk that contradicts it (`docs/00:47`, IMMUTABLE, violated). `G-SUP`'s fixtures are all single-fact, so `G-SUP` is blind to this axis. |
