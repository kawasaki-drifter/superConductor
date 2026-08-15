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

## §5 BLOCKED — the builder's argument is CONFIRMED, and this unit is DEFERRED with a revival condition

**The builder was right** (`REPORT-24GROUND-Q1-SWS-builder.md` §2, HOLE 1), and the defect is in this exam, not
in the build. `SWS-1` mandates a **meaning-aware** veto; these arms observe
`grounding.ChunkBacksClaim(chunkText, claim string) bool` from an external `//go:build gate` package. That
signature offers **no `ctx`, no `error`, no engine, and no injection point**, so `docs/08` §3's mechanism —
drive the seam with an **injected deterministic fixture** — cannot be applied to it. Every reachable
implementation of a meaning-aware veto behind that signature reds these arms by construction: fail-closed on an
absent engine reds both floors; fall back to lexical reds both recombinations. A driving gate that cannot be
driven by the mechanism it drives toward is not a specification, it is a deadlock.

**And it is greened by the mechanism `24GROUND-Q1` retired** — the builder measured it: a four-line clause split
greens `G-SWS` 4/4, and widened it greens `G-SPC` too. A gate whose cheapest green is the forbidden mechanism
points the bounty the wrong way. Both facts together are why no arm here is being adjusted to "make it
buildable": the arms are right and the seam is wrong.

**DEFERRED, not weakened. No arm changes.** `SWS-1` stands and the four witnesses stand.

**Revival condition (both parts, together):**

1. **An injection point for the veto** — an `Entailer`-shaped seam in `api/grounding` that keeps
   `ChunkBacksClaim` as the veto's ONE home (`gates/grounding-support/CONTRACT.md` §2) while letting an engine
   be installed or passed, so a deterministic arm can drive a **scripted** entailer (`docs/08` §3's fixture
   shape). Freezing that seam is REVIEWER work and is the next move on this unit. When it exists, `G-SWS` is
   **re-authored** against it: deterministic arms then certify what a deterministic arm honestly can — the
   **wiring** (the veto consults the engine; a `no` blocks the upgrade; an absent or failed engine fails closed
   rather than falling back to the lexical admit). The **discrimination itself** is a model behaviour and
   belongs in a `//go:build livegate` twin (`docs/08` §2, `G1.3m` the precedent). `G-SWS` as authored asks one
   deterministic arm to do the livegate's job — that is the reviewer's error, named.
2. **`gates/grounding-veto-coverage` (`G-VCV`, `24GROUND-P12`) lands with it.** A meaning-aware veto installed
   at `ChunkBacksClaim` is still not consulted for the claims the model cites itself, which is the majority
   path — so a perfect NLI veto behind this seam changes nothing at `docs/00:47` on its own. The (b)-redirect
   and veto **coverage** are one job, and shipping either alone buys a green and no guarantee.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 3 | 2026-08-15 | **Retired from the standing-FAIL set: a documented `t.Skip` at the top of `TestGSWS_VetoRefusesWithinSentenceRecombination` turns the driving FAIL into a declared deferral. The `t.Skip` sits ABOVE the frozen witnesses — NO arm changed, no assertion weakened; the four witnesses and `SWS-1` stand.** Revive by deleting the `t.Skip` when §5's revival condition lands (the `api/grounding` injection seam + the meaning-aware veto), at which point the gate drives RED again and §4's mutant comes due. | Operator, Dave-directed (token-efficiency). Carried as a driving FAIL the unit taxed every round — the loop re-verified each round that the mandated redirect was still undone and recorded "no change" (`24INTENT-Q8`; `24GATE-P1` on why an all-noise-or-intent red trains its reader to stop reading). The §5 deferral and revival condition are unchanged; only the per-round re-check is retired. |
| 2 | 2026-08-13 | **§5 added: unit DEFERRED (BLOCKED), with the block confirmed and a two-part revival condition recorded. NO arm changed, no assertion weakened.** | Builder HOLE 1 of `REPORT-24GROUND-Q1-SWS-builder.md`, upheld. The mandated meaning-aware mechanism cannot be observed through the frozen `ChunkBacksClaim` signature (no injection point — `docs/08` §3's fixture mechanism is inapplicable), while the retired clause-granularity mechanism greens the unit 4/4 (builder-measured). A gate red in both directions is a deadlock, and leaving it on the frontier routes the next builder into the same wall. `OPEN-FINDINGS` §preamble: deferred-with-a-reason and forgotten must not look alike. Reviewer error named in `REVIEW-r123` §3. |
| 1 | 2026-08-13 | Unit created. `SWS-1` frozen; two RED within-sentence-recombination witnesses + two floor controls authored; they compile against the frozen `ChunkBacksClaim` signature and FAIL at HEAD (the lexical veto admits both recombinations), the correct starting state. Owed certifying mutant recorded, not written. | `docs/00` decision log 2026-08-13 (`24GROUND-Q1` (b)-redirect, operator-decided). The lexical per-sentence veto cannot separate facts inside one sentence (measured: a shared bridging token defeats the bigram-adjacency guard), so `docs/00:47`'s zero is unreachable on the lexical axis; a meaning-aware veto is mandated. |
