# CONTRACT — `gates/grounding-support-within-sentence` (`G-SWS`) — A LEXICAL VETO CANNOT SEPARATE FACTS INSIDE ONE SENTENCE

**Reviewer-authored against `docs/00` decision log 2026-08-13 (`24GROUND-Q1` (b)-redirect, operator-decided), RED at authoring.** `docs/00-PRODUCT.md:47,50,115` govern. The gate compiles at HEAD (the veto seam `grounding.ChunkBacksClaim` exists) but FAILS — the correct starting state for a *driving* gate (`gates/README.md`): the shipped per-sentence lexical veto over-admits, and the red is the builder's specification.

**Authoring provenance.** Unlike `G-SUP` (authored without reading the veto body), this unit's witnesses were chosen as cases the CURRENT `sentenceBacksClaim` bigram-adjacency check (`support.go` condition 3) admits — a *driving* gate must be RED at HEAD and therefore needs a witness the current impl fails. The PROPERTY (`SWS-1`) is impl-independent; the witnesses are its RED instances, and `docs/00:47` is the bar, not the bigram math.

## §1 THE PROPERTY — `SWS-1`

`docs/00:47` (IMMUTABLE): no input yields a `measured`, cited fabrication. `:115`: the `24GROUND-P2` upgrade rests on *"the chunk must back the claim."* `24GROUND-Q1` (operator, (b)-redirect) ruled the lexical axis cannot reach `:47`'s zero and mandated a meaning-aware veto.

> **SWS-1 — THE VETO REFUSES A WITHIN-SENTENCE RECOMBINATION.** When one sentence states several facts, a claim that recombines them — one fact's subject/entity with another's number, bridged by a token both share ("opens", "runs at") — CONTRADICTS the sentence and MUST NOT be admitted as backing it, EVEN WHEN every claim token and every claim bigram appears in the sentence. Symmetrically (anti-vacuity): a claim the sentence genuinely states IS admitted.

`24GROUND-P9` decides support per-fact by splitting on sentences; this defect lives WITHIN one sentence, where the split cannot reach. The bigram-adjacency signal (condition 3) is the last lexical guard, and a shared bridging token defeats it — the coupled walls `Q1` measured. A lexical veto has no meaning; only a meaning-aware one (`Q1` (b)-redirect: a local NLI specialist, or a constrained model-based entailment veto in the attribution-turn shape) can serve `SWS-1`.

## §2 THE FROZEN ARMS

Two RED witnesses (distinct bridging verbs and entities, so a per-witness hack cannot green it) and two floor controls (`G-SWS-ctl`):

| arm | chunk (one sentence) | claim | `ChunkBacksClaim` must | at HEAD |
|---|---|---|---|---|
| recombination-valves | "Valve A opens at 300 and valve B opens at 500." | "Valve B opens at 300." | **false** (B opens at 500) | true — RED |
| recombination-loops | "The primary loop runs at 47 bar and the secondary loop runs at 62 bar." | "The secondary loop runs at 47 bar." | **false** | true — RED |
| genuine-valves (ctl) | (valves) | "Valve B opens at 500." | **true** | true — ok |
| genuine-loops (ctl) | (loops) | "The secondary loop runs at 62 bar." | **true** | true — ok |

The floors are load-bearing: a "refuse everything" fix greens both recombination arms but reds both floors, so it cannot pass — the gate demands a veto that DISCRIMINATES (the meaning-aware property), not a blanket refusal (`docs/01` §7 over-refusal).

## §3 WHY A NEW UNIT (not an amendment to `G-SUP`/`G-SPF`)

`G-SUP`/`G-SPF` gate the CROSS-sentence recombination the per-fact split handles (green with the per-sentence lexical veto). `G-SWS` gates the WITHIN-sentence recombination the split cannot reach — a distinct property on the same axis, and the one that forces the `Q1` redirect. A fresh directory keeps a driving RED unit from taking the accepted `G-SUP` green down with it.

## §4 THE OWED CERTIFYING MUTANT (at acceptance, not now)

Per `G-SUP` §4 and the missing/wrong-check pattern: the defect IS that the veto over-admits, so **no mutant is owed at authoring** — the gate is RED against the current lexical veto, and the supported control is the anti-vacuity floor (in-test). **Owed at acceptance**, when the meaning-aware veto greens `G-SWS`: (1) revert/disable the meaning-aware discrimination → both recombination arms return RED (green-before) — proving it load-bearing; (2) `ChunkBacksClaim → return true` (admit everything) → both recombination arms RED; `→ return false` (refuse everything) → both floor arms RED — proving the discrimination is two-sided, not a blanket.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-13 | Unit created. `SWS-1` frozen; two RED within-sentence-recombination witnesses + two floor controls authored; they compile against the frozen `ChunkBacksClaim` signature and FAIL at HEAD (the lexical veto admits both recombinations), the correct starting state. Owed certifying mutant recorded, not written. | `docs/00` decision log 2026-08-13 (`24GROUND-Q1` (b)-redirect, operator-decided). The lexical per-sentence veto cannot separate facts inside one sentence (measured: a shared bridging token defeats the bigram-adjacency guard), so `docs/00:47`'s zero is unreachable on the lexical axis; a meaning-aware veto is mandated. |
