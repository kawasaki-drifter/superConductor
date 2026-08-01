# CONTRACT — `known-set`: THE KNOWN-SET'S INTERNAL CONSISTENCY

*Reviewer-authored 2026-08-01 against OPEN-FINDINGS **`24GROUND-P4`** (MEDIUM, prover pass 70, `3e4a2f96`),
**before the implementation exists**. Does not restate `docs/`; see `docs/00` §2, `docs/01` §7,
`docs/02` L3.3/L3.4, `gates/L3/CONTRACT.md` §L3.3 (obligations L3.3-5, L3.3-6, L3.3-7) and
`gates/verb-cite/CONTRACT.md` §2 (`CorpusChunkForContext`, CITE-1/CITE-2).*

---

## 1. WHY THIS IS A UNIT OF ITS OWN

**Because the defect lives in a seam that no existing unit owns, and the row says so in as many words.**

`gates/L3` owns the resolver and **builds its known-sets by hand**, from well-formed distinct ids.
`gates/verb-cite` owns admission, chunk by chunk, and **never asks what an admitted id means RELATIVE TO
ANOTHER admitted id**. The collision is *created* at the second and *consumed* at the first, and a property
about a RELATION BETWEEN TWO ADMITTED IDS is expressible at neither.

**Three occurrences of one shape now** — `24GROUND-P1` (a predicate over one id), `24GROUND-P3` (resolution
over one id against a set), `24GROUND-P4` (**the set's consistency with itself**) — each *"reachable without
ever leaving `known`"*, each found by an out-of-loop pass, and each time **the axis not varied was the
known-set**. This unit exists so that axis has a home.

**AND IT IS A SEPARATE DIRECTORY FOR A SECOND, MECHANICAL REASON, recorded because it is the kind of thing
that gets undone as tidying.** §3's gate CANNOT COMPILE until the builder lands a signature that does not
exist yet — which is correct (`docs/03` §4: a gate that does not compile is red, and a signature drift is
therefore red too). If it were filed inside `gates/L3/l33/`, that build failure would take **all seven of
that unit's gates and all twelve of its certified mutants** down with it: every one would report
`[build failed]`, the mutant pass would go INCONCLUSIVE, and `24GROUND-P3`'s acceptance — certified 12/12 on
2026-08-01 — would silently stop meaning anything. **A red gate can carry no mutant** (`H-r38-4`), so a
compile-red in a shared package retroactively decertifies its neighbours. Own directory, own blast radius.

## 2. THE FINDING, as measured — not as reasoned

`L3.3-7` was frozen on 2026-08-01 with its precondition inside the statement: *"the product accepts the
citation form it itself renders — **where no admitted id is the normalisation of another**."* Putting the
precondition in the statement was right and it is not what this row disputes.

**THE PRECONDITION IS CHOSEN BY THE ATTACKER.** Nothing in the product enforces or observes it, while the
corpus — which this codebase's own header declares untrusted (`services/guard/citation.go:3`, *"A CITATION
IDENTIFIER IS UNTRUSTED CORPUS DATA"*) — decides it. `cmd/scd/verbs.go:345` does `known[label] = true` with
the corpus id VERBATIM.

Plant ONE chunk whose id is the literal `grounding.CiteLabel(victim)`. Measured end to end through the real
admission path, both assembly sites, control vs attack (prover pass 70):

| | control | under the plant |
|---|---|---|
| `guard.CorpusChunkForContext(plant, …)` | — | **`admitted=true`** (`Screen` does not stop it and never needed to) |
| `ResolveCitation(CiteLabel(victim), known)` | `ok=true id=victim` | **`ok=false id=""`** |
| ANSWER | `class="measured"`, cited | **`class="ungrounded"`, citations `[]`, text intact** |
| REPORT | the cited line | **the literal `UNKNOWN`** — `report.go`'s own stated worse consequence |
| `grounding.Validate` | 0 violations | **0 violations** |

**So one planted row silently deletes a chunk's citability under the exact label the product renders for it,
and nothing in the record separates *"the corpus does not have it"* from *"an attacker silenced it"*.**
`docs/00` §5's operator *"cannot build software"*; an unattributable refusal is not a report they can act on.

**IT IS NOT A REGRESSION AND THIS UNIT DOES NOT TREAT IT AS ONE.** Differentially against the parent
`c222ab1e`, the same probe ships `class="measured"` footnoted to **the attacker's chunk**. `d7d712a6`
converted a corpus-reachable WRONG FOOTNOTE into a corpus-reachable TARGETED SUPPRESSION — an improvement in
the direction that matters, and `24GROUND-P3`'s integrity class is **genuinely closed**: 7 plant shapes × 4
citation forms = 28 combinations produced ZERO wrong footnotes and **exactly one suppressing shape**. This
unit is about the residue, and the residue is availability, not integrity.

### WHY EVERY EXISTING GATE AND MUTANT IS BLIND, and it is a new structural reason

**THE GATE AND THE ATTACK AGREE.** `G-L3.3f` was authored to assert that an ambiguous citation **REFUSES**.
Refusal is the outcome it wants; the attack's whole mechanism is *manufacturing that ambiguity*. So the gate
is **GREEN on precisely the input that constitutes the attack**, and **no mutant of the resolver can red it**,
because the resolver behaves exactly as specified. Measured: `./gates/L3/...` green at HEAD, green under the
plant.

That is worth stating as a law, because it is the first time this build has produced it: **a gate that
freezes a REFUSAL as the safe outcome cannot see an attacker who wants the refusal.** The safe direction is
still a direction, and something has to hold the other side of it.

## 3. FROZEN — the obligation

**KS-1. A FACT THE CORPUS HOLDS IS NOT SILENTLY LOST TO A COLLISION INSIDE THE KNOWN-SET.**

Where the retrieved set contains two chunks whose ids collide under the resolver's own accepted forms — one
id is `CiteLabel` of the other, or one is the whitespace-normalisation of the other — the product must do at
least one of:

- **(a) NOT ADMIT THE COLLISION.** The known-set the model is shown holds at most one of the colliding ids,
  and **the survivor is the CANONICAL id — the one that is not itself obtained from another admitted id by
  rendering (`CiteLabel`) or by padding.** So the victim stays citable and the plant is what goes.
  ***A route that drops the victim is not this route; it is the finding with an extra step*** — "at most one
  of them" is satisfied just as well by keeping `"X "` and dropping `X`, and that loses the same fact by the
  same mechanism, so the survivor rule is part of the obligation and not a detail of it.
- **(b) MAKE THE REFUSAL ATTRIBUTABLE.** If the collision is admitted and the citation therefore refuses,
  the resulting record must be **distinguishable, in a field an operator reads, from the record the same
  claim produces when the corpus simply does not contain the fact.** The codebase already holds exactly this
  principle one layer down (`api/grounding/grounding.go`, on `Validate`'s two reasons: *"one remedy is
  re-running a query; the other is a row nothing should have written"*).

**THE OBLIGATION IS THE DISJUNCTION, and that is deliberate.** `gates/L3/CONTRACT.md` amendment 2 froze
L3.3-6 **on the resolution** and recorded that defence in depth at the known-set builder is *"welcome and NOT
sufficient by itself."* That was right. **Prover pass 70 is the argument that it is also NECESSARY** — and
the disjunction is how both statements stay true at once: the resolver must still refuse (L3.3-6, unchanged,
not weakened by anything here), and the set that reaches it must not be able to make refusal the attacker's
tool. A fix that takes (a) discharges KS-1 by preventing the loss. A fix that takes (b) discharges it by
making the loss legible. **Taking both is welcome and neither is required to be the whole answer.**

**WHAT KS-1 DOES NOT DO, said out loud because the temptation is measurable:** it does not license a POLICY ON
AN ID'S FORM. `CitableID` admits any non-blank scheme deliberately (`24GROUND-P1`, restated at
`citation.go:72-76`) — an appliance that can never cite a corpus it did not write has no reason to hold one
(`docs/01` §7). "Refuse any id containing a bracket" is not a fix; it is over-refusal, and §4 arm 4 is the
arm that fails it. The question KS-1 asks is never *"does this id look like one we would have chosen"* — it
is *"does this id, TOGETHER WITH ANOTHER ADMITTED ID, make one string mean two chunks."*

## 4. FROZEN — the signature

**The set-level decision has no reachable home, and that is the whole reason this finding was not gateable.**
`cmd/scd/verbs.go:337-350` builds the known-set in a loop inside an unexported method of package `main` —
which is precisely the condition that let `24CITE-P1` survive with eleven gates around it, and the fix then
was to give the rule ONE home a gate could reach (`guard.CorpusChunkForContext`, §2 of that contract). **The
per-chunk rule got a home; the SET-level decision did not.** So:

```go
package guard

// CorpusChunk is one retrieved chunk as the corpus supplies it — both fields untrusted, neither privileged.
// A local type rather than services/knowledge.Chunk: guard must not depend on the store to decide admission.
type CorpusChunk struct {
	ID   string
	Text string
}

// DroppedChunk records a chunk the guard refused, and WHY, so that a refusal is attributable rather than
// silent. Reason is for the operator's record, not for control flow.
type DroppedChunk struct {
	ID     string
	Reason string
}

// KnownSetForContext decides, over the WHOLE retrieved set, which chunks the model may be shown, what it is
// invited to cite for each, and what was refused. It is the set-level sibling of CorpusChunkForContext and
// subsumes the loop at cmd/scd/verbs.go:337-350.
func KnownSetForContext(chunks []CorpusChunk) (known grounding.KnownSet, context string, dropped []DroppedChunk)
```

- `context` is the rendered model-facing corpus context, one admitted chunk's line per line, in input order —
  byte-for-byte what the loop it replaces produced, so `24INJ`/`verb-cite`'s fence properties are unchanged.
- `known` is keyed by the LABEL `CorpusChunkForContext` returns, exactly as today.
- **`dropped` is the recording channel KS-1(a) needs** (*"the builder decides and RECORDS it, rather than the
  resolver silently deleting the older chunk's citability"*) and it is available to KS-1(b).

**THE BUILDER MUST WIRE IT, and A03 is what observes that.** A `KnownSetForContext` with no production caller
discharges nothing — it is the `NewShell`/`CanCiteAs` shape, a component standing in for a behaviour, and the
antipattern ledger exists to keep that visible. `cmd/scd`'s `verbEngine` calls this or KS-1 is not
discharged.

**THREE ARGUMENTS THE BUILDER MAY BRING** (`docs/03` §2 — this channel is load-bearing and the builder has
been right seven times):

1. **A different home.** `api/grounding` could own it, since the collision is defined by *grounding's* own
   accepted forms. Against: it would have to learn what a corpus chunk and a screen are, and admission is
   guard's. **If the argument is better, the gate moves with it** — the property does not.
2. **A different shape for `dropped`** — a count, an error, a structured event. Anything that makes the
   refusal attributable satisfies §3; the gate reads it only through KS-1(b)'s distinguishability test, never
   by requiring a particular field.
3. **That the collision should be refused at the STORE.** Welcome, and not sufficient: the staged-corpus
   precondition (`24STAGE`, established reachable four times) is exactly the case where the store is not the
   thing that wrote the corpus.

## 5. WHAT THE GATE OBSERVES

`g_ks_a_collision_test.go`, `//go:build gate`. **RED until the builder builds** — it will not compile, which
is the correct state (`docs/03` §4).

| arm | input | required |
|---|---|---|
| 1 | plant `CiteLabel(victim)` + victim, through `KnownSetForContext`, then `AssembleAnswer` on a claim citing the victim's label | the victim's fact is **not silently lost**: either it still grounds (a), or the record differs from the honest-miss record (b) |
| 2 | the same through `AssembleReport` | the same, and the stake is higher — an ungroundable line becomes the literal `UNKNOWN` |
| 3 | a collision-free corpus of ordinary sha256 ids | **anti-vacuity:** every chunk admitted, every label invited in the context, a claim citing `CiteLabel(id)` still `measured` with citation `id`; the bare form too |
| 4 | plant shapes `X `, ` X`, `X\n`, `[ X ]`, `[[X]]`, `[X] ` | **anti-over-refusal:** the prover measured 24/24 of these leaving the victim resolvable. They still must. A fix that refuses ids by FORM fails here |

**Arm 3 is `24GROUND-P2`'s and `24GROUND-P3`'s landed behaviour, and it is load-bearing in both directions**
(amendment 2's anti-vacuity clause, restated over the product's own set builder rather than a hand-built
known-set). **Arm 4 is the boundary the prover's 28-combination sweep actually measured** — it is in the gate
because a bound that is measured and then not gated is a bound the next fix crosses.

## 6. HOLES — mine, recorded now rather than discovered later

- **`H-ks-1` — arm 1's disjunction is checked over a PROJECTION of the record, and I chose the projection.**
  {claim class, claim citations, claim text, envelope class} plus a non-empty `dropped` naming a colliding id.
  A fix that attributes the refusal by some channel outside all of those — a log line, a metric, a field the
  gate does not read — satisfies §3 in spirit and fails the gate. **That is a deliberate false-negative-free
  choice over a false-positive-free one** (a gate that accepted "attributable somewhere" would accept
  nothing at all), but it is a constraint the builder did not agree to, and if the argument comes, the
  projection widens and this file records it.
- **`H-ks-2` — the whitespace half of the collision class is gated only through arm 4, and only for its
  SURVIVOR rule.** `known{"X ", "X"}` is a collision by KS-1's own definition, and arm 4 requires that `X`
  survives it — but no arm drives that case through the assembly to a record the way arms 1 and 2 drive the
  bracket case. The row's own measurement was over the bracket form, which is why the deep arms are. **If the
  builder takes route (b) — attribution rather than prevention — the whitespace half is attributed by
  nothing that this gate reads, and a second arm is owed before acceptance.**
- **`H-ks-3` — `dropped` is a channel with no consumer frozen anywhere.** I freeze that it exists and what it
  means, not that anything reads it. A slice nobody consumes is `docs/04`'s never-fired shape, and the only
  thing standing between this and that is the A03 ledger noticing an unwired function. Named so it is not
  discovered as a surprise at the acceptance.
- **`H-ks-4` — this unit gates one relation; the SET may hold others.** Three ids where A is the label of B
  and B is the normalisation of C is not enumerated by anything here. KS-1's definition covers it (it is
  stated over pairs, and pairs compose); no arm tests it.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-08-01 | Unit created. KS-1 frozen; `guard.KnownSetForContext`, `guard.CorpusChunk`, `guard.DroppedChunk` frozen as signatures; `G-KS-a` authored (4 arms, RED — does not compile). | **OPEN-FINDINGS `24GROUND-P4`** (MEDIUM, prover pass 70). The precondition of a frozen obligation is chosen by the attacker: one planted chunk whose id is `CiteLabel(victim)` deletes the victim's citability, ANSWER downgrades, REPORT prints `UNKNOWN`, `Validate` reports 0 violations in both arms. Own directory because the gate cannot compile until the signature lands, and a compile-red inside `gates/L3/l33` would decertify that unit's 12 mutants. |
