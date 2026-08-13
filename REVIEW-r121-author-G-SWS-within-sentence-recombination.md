# REVIEW r121 — author `G-SWS`: the support veto must refuse a within-sentence recombination (`24GROUND-Q1` (b)-redirect)

**Phase:** operator-directed authoring (Dave, in-session) of the driving gate for the `24GROUND-Q1` (b)-redirect (`docs/00` decision log 2026-08-13). Gate authored RED at HEAD; the meaning-aware veto is the builder's unit; the certifying mutant is owed at acceptance.

**HEAD before:** `4bcd845c`. **This pass:** gate + CONTRACT + this review.

## 1. What I did

Authored `gates/grounding-support-within-sentence/` (`G-SWS`, `TestGSWS_VetoRefusesWithinSentenceRecombination`), RED at HEAD. It pins `SWS-1`: the veto must refuse a WITHIN-SENTENCE recombination — a claim that borrows one fact's number/entity from another fact of the same sentence via a shared bridging token — while admitting a genuine within-sentence fact. Two RED witnesses (valves/opens, loops/runs-at) + two floor controls. Verified by RUN: the shipped per-sentence lexical veto (`grounding.ChunkBacksClaim` → `sentenceBacksClaim` condition 3) admits both recombinations (`backs=true, want=false`) and admits both floors — RED for the right reason, floors holding.

`G-SUP`/`G-SPF` handle the CROSS-sentence recombination (per-fact split); this is the WITHIN-sentence case the split cannot reach, and the one `24GROUND-Q1` ruled unreachable on the lexical axis. CONTRACT §1–§4; mutant owed at acceptance (§4).

## 2. The gated-and-ready unit for the builder (TRACKB-GROUND)

**`G-SWS` is the gate for the `24GROUND-Q1` (b)-redirect meaning-aware veto.** The builder's unit: replace the lexical bigram-adjacency signal in `sentenceBacksClaim` with a meaning-aware entailment check the air-gap can host — a small local NLI specialist (`docs/01` §1 efficient specialists) or a constrained model-based entailment veto in the attribution-turn shape (model asserts, product vetoes). Green `G-SWS` (both recombinations refused, both floors admitted) AND keep `G-SUP`/`G-SPF`/`G1.3m` green. At acceptance, land the §4 certifying mutant.

## 3. What I did NOT do

Did not build the veto (builder-lane) and did not write the certifying mutant (owed at acceptance — the runner certifies green-before/red-after, and there is no green until the fix). The gate is not on the per-round tripwire (a driving RED unit is not a green invariant); it is routed to the builder by this review per PROMPT-BUILD §2. Verified at authoring: `just tripwire` GREEN, D0 finding-routing + membership meta-gates GREEN, `go build ./...` clean.
