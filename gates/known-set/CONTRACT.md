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

## 3b. FROZEN — the obligation, second reading (added r40, 2026-08-01)

**KS-2. THE COLLISION RELATION IS THE RESOLVER'S OWN, DERIVED AND NOT RESTATED.**

Two admitted ids collide **iff one is reachable from the other under the same normalisation the resolver
applies when it decides what a citation designates.** One declaration; a round that adds an accepted citation
form changes one place, and the set builder follows it without being edited.

**WHY KS-1 WAS NOT ENOUGH, and it is a lesson about how KS-1 was written rather than about the builder.**
KS-1 §3 names the relation by *example* — *"one id is `CiteLabel` of the other, or one is the
whitespace-normalisation of the other"*. That is two single-step forms. `ResolveCitation` accepts **four**,
because it composes them: the citation verbatim, the citation trimmed, the label unwrapped, and the unwrapped
label trimmed. **The composed forms are where the residue lives, and my own §3 wording invited the omission.**

**MEASURED (r40 §1, and it is larger than `24GROUND-P5` states).** Over the 90 strings generated by padding
an id, optionally wrapping it in the product's own `CiteLabel`, and padding again:

| | |
|---|---|
| **90 of 90** | are **ACCEPTED** by `ResolveCitation` against a collision-free known-set — every one designates the victim, which is exactly why each is dangerous planted |
| **80 of 90** | **SUPPRESS** the victim when planted beside it — `dropped=0`, `known[victim]=true`, and the fact is lost under the form that was planted |
| **10 of 90** | are caught: the nine bare paddings and the exact `CiteLabel` — precisely `DerivedFrom`'s two clauses |

**THE DECLARED ANTISYMMETRY LAW IS TRUE.** Prover pass 71 could not break it and neither could I (0 violations
over 8100 pairs, before and after). **It is the DOMAIN that is wrong**, and the one-sweep-no-fixpoint argument
the law buys is not at risk: every candidate is no longer than the string it came from, and strictly shorter
unless it is that string, so a derived id is always the longer one.

**SATISFIABILITY PROVED IN A THROWAWAY AND THE CODE DESTROYED.** Deriving the relation from the resolver's own
candidate set — **one unwrap, not a transitive closure** — takes the 80 suppressing plants to **zero** while
no id alone is refused (0/90), the victim is never the member dropped (0/90), `[[X]]` correctly stays a
**non**-collision, `planted.txt#3` / `0` / `doc:1` / `[note]` stay citable, an ordinary corpus drops nothing,
antisymmetry survives, and `gates/L3` 5/5 + `gates/verb-cite` + `G-KS-a` stay green. **The builder gets the
property, never the code, and the route is the builder's.**

**⚠️ THE TRANSITIVE CLOSURE IS THE WRONG ANSWER AND I WROTE IT FIRST.** Recursing the normalisation makes
`[[X]]` reachable from `X` and drops it — over-refusal. The relation must stop where `resolutionCandidates`
stops. **Measured, not reasoned; I reasoned it and was wrong (r40 §5).**

> **⚠️ CORRECTED 2026-08-01 (r41), AND THE CORRECTION MATTERS MORE THAN THE WARNING.** This paragraph used to
> continue *"and it reds `G-KS-a` arm 4 and the builder's own tests."* **THE FIRST HALF WAS FALSE.** Builder
> b41 applied the mutation both ways — the closure inside the shared enumeration (D3) and inside `DerivedFrom`
> alone, which is what r40 actually described (D3b) — and **MEASURED: `gates/known-set` 10/10 GREEN,
> `gates/L3` 5/5 GREEN, `gates/verb-cite` GREEN.** A legal corpus id refused for its SHAPE, and every gate in
> the tree green. Only the builder's own unit test caught it (b41 §4).
>
> **A SENTENCE IN A FROZEN CONTRACT THAT SAYS "AND THE GATE CATCHES THIS" IS A SPECIFICATION OF THE GATE.**
> It is not commentary: it is the sentence a builder reads to decide a trap is already held, and b41 records
> nearly taking it. r40's own law — *a gate's PROSE is load-bearing even where its assertions are not* — was
> earned by a wrong CLASSIFICATION; this is the same law with a wrong **coverage claim**, and the coverage
> claim is the more dangerous of the two because nothing executes it.
>
> **THE ARM IS NOW WRITTEN**: `G-KS-b` leg 4 (`H-b41-1`). It asks the property the whole unit was missing —
> *an id the resolver does NOT accept as a citation of the victim must still be admitted when planted beside
> it* — and it carries a FIXED ceiling as well as a measured complement, because the closure widens what the
> product accepts and would otherwise classify its own witness out of scope.

**KS-3. THE REFUSAL RECORD IS NOT CORPUS-WRITABLE.**

`DroppedChunk` exists so that a refusal is attributable — it is what discharges KS-1(a). **A record whose
content the attacker authors is not a record.** No corpus-controlled string may reach an operator-facing line
in a form that lets it forge or bury one: **one refused chunk renders as one line, whatever the corpus.**

Measured (r40 §3): `Reason` interpolates a **second** corpus-controlled id — the canonical id, twice —
unquoted, and `cmd/scd` prints `Reason` with `%s`. **One dropped chunk produced three physical log lines, two
authored entirely by the corpus**, forging `scd: corpus chunk "secrets.db#1" NOT shown to the model` records
for a chunk nothing dropped. `ID` is already correct: the emitter prints it `%q` and the same newline comes
back escaped — **the discipline is present in this code and works**, and KS-3 asks only that the second
corpus id get it too.

**Route is the builder's.** Quoting the canonical id inside `Reason` satisfies KS-3; so does **carrying it as
a field of `DroppedChunk`** and leaving the escaping to the emitter that knows its sink. **§4's signature is
amended to permit the second**: `DroppedChunk` may gain fields. It may not lose `ID` or `Reason`, and
`Reason` must stay non-empty and attributing — `G-KS-c` arm 2 is what stops KS-3 being discharged by deleting
the channel KS-1(a) needs.

## 3c. FROZEN — the obligation, third reading (added r41, 2026-08-01)

**KS-4. A REFUSAL RECORD'S CLAIM ABOUT THE SURVIVOR MUST BE TRUE, NOT MERELY PRESENT.**

**Whatever id a refusal record names as the surviving canonical must itself be a member of the known-set that
same call returns.**

**WHY KS-1 AND KS-3 WERE NOT ENOUGH, and it is a lesson about what an attributability obligation is.** KS-1(a)
asks that the refusal be RECORDED. KS-3 asks that the record not be corpus-WRITABLE. Neither asks that what it
SAYS is so, and `G-KS-c` is exactly that gap made executable: arm 1 counts physical lines, arm 2 asks
non-empty and *some id is named* — and `ksDroppedNamesTheCollision`, the only reader of `Reason` in this unit,
is satisfied by `d.ID`, the refused chunk's OWN id. **A mutant cannot red what no arm asserts**, so all
thirteen certified mutants are blind here by construction rather than by oversight.

> **A REFUSAL PRESENT IS NOT A REFUSAL REACHED; A REASON PRESENT IS NOT A REASON TRUE.** This project's law #1
> one level up, and it generalises past this unit to every attributability obligation in the tree.

**MEASURED (prover pass 72), and the fixture is a CHAIN rather than a pair.** Over `{X, [X], [[X]]}` driven
through the real assembly and `verbs.go`'s exact `log.Printf`: `known = {X}`, and the operator is told
*"…for the admitted chunk `"[X]"` … The canonical chunk keeps its place"* — **on the line below one recording
that `[X]` was dropped too.** Both claims false; the real survivor `X` is named nowhere. `canonicalOf[i]` is
the first admitted label `i` derives from, taken from pass 1's `labels`, **which still holds the chunks pass 2
is about to drop.** CENSUS: HEAD **196 of 15,292** dropping triples mis-attribute; parent `d89e7ff8` **79 of
6,649**. **PRE-EXISTING, NOT A REGRESSION — the rate is flat**, and the count rose only because `24GROUND-P5`'s
widened relation drops more triples at all.

**IT DOES NOT REOPEN `H-b40-2` AND IT CONSTRAINS ONLY THE NAMING.** That hole adjudicates the over-DROP and
concludes a least-drop fixpoint is ORDER-DEPENDENT and worse; I agree and freeze nothing new about which
chunks go. **The record is fixable without touching the drop policy at all** — following `canonicalOf` to its
root terminates, because the relation is antisymmetric by strict length decrease (0 violations over 8,100
ordered pairs, measured twice). **Route is the builder's**, as always: naming the root, naming nothing, or
carrying the survivor in a new field of `DroppedChunk` (§4 already permits extra fields) each satisfy KS-4 —
but see `H-r41-2` for what the last of those costs this gate.

**AND IT IS r40's LAW FROM A THIRD DIRECTION — ASK EACH PROPERTY AT THE LEVEL IT LIVES AT.** The truth of the
record is a **SET-level** property: whether the named survivor survived is a question about the whole call's
output. Every arm in this unit asks it of a **PAIR**, where the canonical member trivially survives and the
question cannot fail. Same shape as `H-b41-1` one round earlier and one level down, where a too-wide relation
was asked of ids ALONE — **a property gated at a level where its failure mode cannot occur is not gated.**

### 3c-bis. AMENDED r42, at the acceptance — the width of `G-KS-d` arm 1 is now a stated cost with an escape

**`G-KS-d` arm 1 forbids a record from naming a DROPPED id in ANY role, which is wider than KS-4** — KS-4
constrains the id named **as the surviving canonical**. `H-b42-2`, disclosed by the builder rather than
inherited from a substring test, and **upheld**.

**THE WIDTH IS FORCED BY THE PROXY, AND THE DIRECTION IS NOT NEGOTIABLE.** A free-text substring test cannot
see ROLES. It also cannot be flipped into a requirement: `X` is a substring of `[X]`, so the pre-KS-4 record —
which named `[X]` and nothing else — would have satisfied *"some named id is in `known`"* **on the finding
itself**. Only the prohibition can fail on the defect, so only the prohibition is gated, and the cost is that
the strictly more informative record b42 describes (*"a form of `[X]`, which was itself refused; the chunk
that keeps its place is `X`"*) is refused by the exam though KS-4 permits it.

**THE ESCAPE IS PRE-AUTHORISED IN SHAPE AND IT IS NOT A GATE TO ROUTE AROUND.** A builder who wants to name a
dropped chunk in a non-survivor role must carry the survivor claim **structurally** — §4 already permits
`DroppedChunk` to gain fields — and that is a **contract amendment plus a gate arm that reads the field
exactly**, requested in a `## HOLES` entry, not a widening of `Reason` that quietly makes arm 1 vacuous.
`H-r41-2` anticipated the field and called the substring test *"deliberately false-POSITIVE-bearing, because
that direction can only make the assertion harder to satisfy"*: **that sentence is now known to be
arm-dependent and it is corrected in `H-r42-1`.** It is true under arm 1's universal quantifier and FALSE
under arm 2's existential — where the same bias made the anti-vacuity arm itself vacuous, measured.

### 3c-ter. AMENDED r43, at the acceptance — `H-r42-1` was one clause short, and the missing clause cost a FALSE RED

**`H-r42-1` says a proxy's error direction is a property of the QUANTIFIER it is used under. IT IS A PROPERTY
OF THE QUANTIFIER *AND THE PREDICATE* TOGETHER.** `H-b43-6`, raised by the builder against the reviewer's own
gate at the round where that gate first went green, **upheld and re-measured in the live tree before the
amendment**.

r42 learned the arm-dependence from an ∃/∀ split — safe under arm 1's universal, fatal under arm 2's
existential — and generalised it **one step short**. `G-KS-d` arm 1 and `G-KS-e` arm 1(a) are the **same ∀**,
over the **same records**, through the **same proxy**, and the substring bias is safe in one and fatal in the
other:

| arm | what a spurious extra name must satisfy | safe? |
|---|---|---|
| `G-KS-d` arm 1 | be **in `known`** | **yes** — a padded twin is admitted, so it passes |
| `G-KS-e` arm 1(a), as authored | be **THE RESOLVER'S ONE TARGET** | **no** — there is exactly one, and the spurious name is not it |

**MEASURED, over a corpus on which the product is CORRECT.** `citationForms` TRIMS and does not PAD, so over
`{" X", "  X", "[  X]"}` the two padded ids are not derived from each other and **both are admitted**;
`"[  X]"` unwraps to `"  X"` and goes; `ResolveCitation("[  X]", known) = ("  X", true)` and the record names
exactly that. `ksdNames` is `strings.Contains`, and `" X"` **is a substring of** `"  X"`:

```
dropped "[  d45c…]" -> resolve ("  d45c…",true)
   substring-names " d45c…"   *** OLD ARM 1(a) FIRES ***
   substring-names "  d45c…"  OK
```

**WHY NOTHING SAW IT:** arm 1's fixture is the chain and arm 2's is the pair — **no padded ids in either** —
and `G-KS-b`, this unit's padded-id gate, never reads a refusal record. The arm was satisfiable on its own
fixture and honestly green; it was **latently** unsatisfiable, one fixture line away, in a unit whose KS-2 is
*about* padded collisions.

**THE REPAIR, AND WHAT IT COSTS.** Arm 1(a) is restated as an implication whose antecedent is EXISTENTIAL over
the named survivors — *the record names some admitted chunk ⇒ a citation of the refused id reaches one* —
with (b) unchanged beneath it. Over-naming can then only make the antecedent true where the true name already
made it true. **The arm can no longer see a record that names the resolver's target AND some other admitted
chunk**, which is exactly the case the substring proxy cannot distinguish from the artefact above. That is a
stated cost, not a discovery deferred: **no free-text arm can hold it.**

**THE WEAKENING IS PAID FOR IN THE SAME COMMIT.** `G-KS-e` arm 3 puts the padded corpus IN the gate, so the
whole class of defect that pads, trims or normalises the id it names can now fail somewhere, and
`g-ks-e-trim-the-named-id` is the measurement that it does. A predicate made to ask less, with no fixture
added, is a smaller gate wearing a repair's clothes.

**`H-r43-1` — THE STRUCTURAL ESCAPE IS NOW OWED BY TWO ARMS, NOT ONE.** §3c-bis records that naming a dropped
chunk in a non-survivor role needs the survivor claim carried as a FIELD of `DroppedChunk` (§4 permits it).
That same field dissolves this defect **completely** — a field read exactly is not a substring test at all —
and would also make KS-5(b) exact on both recording branches. **THREE separate defects in this unit now trace
to reading a structured claim out of English prose** (`H-b42-1`'s three ways, `H-r42-1`, `H-b43-6`), and *a fix
at one site is a hypothesis about a CLASS*. **It is not taken this round** and the reason is recorded rather
than implied: it is a product change with a blast radius (`cmd/scd`'s printer, every consumer of `Reason`),
the free-text arms are sound as amended, and **the round in front of this one is `24REC-P4` — an append-only
record with no production writer at all**, which outranks making a record's claim machine-readable. It is the
first item for the next gating of this unit.

## 3d. FROZEN — the obligation, fourth reading (added r42, 2026-08-01)

**KS-5. A REFUSAL RECORD'S CLAIM MUST BE TRUE OF THE RESOLVER, NOT MERELY OF THE ID IT NAMES.**

**Whenever a refusal record names an admitted chunk `K` for a refused id `R`, `ResolveCitation(R, known)` must
return `(K, true)` against the known-set that same call returns; and whenever `ResolveCitation(R, known)`
returns some `(K, true)`, the record must name `K`.**

**WHY KS-4 WAS NOT ENOUGH, AND IT IS THE SAME LESSON ONE CLAUSE FURTHER IN.** KS-4 landed and worked — the
named id is now the chunk that really kept its place, **C1 = 0 over 3,428,425 triples** (prover pass 73, 275
ids, 75× the builder's own space), and the dead-end fail-safe is confirmed unreachable 0/3.43M. What survives
is the **sentence around the id**. Over the chain `{X, [X], [[X]]}` the record for `[[X]]` says this id *"is a
citation form the resolver accepts for another chunk admitted from this same retrieval"* and that the chunk
keeping its place is `X` — while **`DerivedFrom("[[X]]", "X")` is `false`** (the product's own collision
relation: these two never collided, because `citationForms` unwraps ONCE and never closes) and
**`ResolveCitation("[[X]]", known)` is `("", false)`** (a citation of the refused id reaches nothing at all).
**CENSUS: C3 = 329** records where citing the refused id does not reach the named keeper, **C2 = 337** where
the partner the sentence calls *"admitted"* was itself not shown.

> **A REFUSAL PRESENT IS NOT A REFUSAL REACHED; A REASON PRESENT IS NOT A REASON TRUE; A REASON WHOSE NOUN IS
> TRUE IS NOT A REASON WHOSE CLAIM IS TRUE.** Law #1 of this project, now three levels up, and the third level
> was bought by a round that fixed the second and shipped the first two intact.

**THE HARM IS THE ONE THE UNIT EXISTS TO UNDO, REACHED BY A DIFFERENT ROUTE.** An operator debugging *"why is
my valve document never cited?"* is told the reservoir chunk kept its place; the natural reading is *they
collided, the content is still reachable through that one, stop looking*. All three are false. `docs/00` §5 —
they cannot build software — is why they cannot find that out, and `verbs.go:353` cites that line against
precisely this.

**IT IS DERIVED FROM THE RESOLVER, WHICH IS THE POINT.** The record's claim is *"citing this id reaches that
chunk"*, so the obligation is stated over `ResolveCitation` rather than over `DerivedFrom` restated beside it
— `24GROUND-P5`'s own law (a relation stated over the wrong domain) arriving at the record, and pass 70's
warning that a gate re-implementing the relation would agree with a wrong implementation.

**IT DOES NOT REOPEN `H-b40-2` AND IT DOES NOT REOPEN KS-4.** Nothing new is frozen about which chunks go, and
the id KS-4 names is correct and stays. **Route is the builder's**: making the claim true where it can be made
(the second direction is what forbids discharging this by silence), or **naming nobody and saying that the
chunk this one collided with was itself not shown** — the branch KS-4 already built — where it cannot.
**ANTI-VACUITY IS ALREADY MEASURED, so the honest-silence route cannot be taken everywhere:** 490 pair records
name a keeper with **0 violations** of this property today, and `G-KS-e` arm 2 asks exactly that.

## 3e. FROZEN — the obligation, fifth reading (added r42, 2026-08-01)

**KS-6. THE RECORD AND THE CONTEXT ARE A PARTITION.**

**A chunk recorded as refused must not have its text in the model context that same call returns; and a chunk
whose text is not in that context must be recorded as refused.**

**THIS OBLIGATION IS THE BUILDER'S, AND IT COMES WITH THE MEASUREMENT THAT LICENSES ADDING A GATE AT AN
ACCEPTANCE.** `H-b42-4`: b42's first shape for KS-4 built `known` and `context` in one loop and composed the
refusal records in a second, so the partition was stated twice; under it, a defect at either statement shows a
chunk to the model AND records it as refused. **All sixteen arms of this unit stayed green over that state**,
and the builder reverted the shape rather than request a gate — then recorded the hole anyway, because
*"unreachable by construction"* is exactly what `24GROUND-P4` was told about the set-level decision. **The
unreachability is a property of today's single switch. The obligation is a property of the product.**

**EVERY OTHER OBLIGATION IN THIS UNIT IS SATISFIED IN THE FORBIDDEN STATE**, which is why none of them see it:
the refusal is recorded (KS-1a), unforgeable (KS-3), names a chunk that really survived (KS-4) and makes a
true claim about it (KS-5) — **and the record is still a lie**, in the one direction none of them look. It is
also `24GROUND-P4`'s grounding harm running backwards: the chunk reaches the model's context, its label is not
in `known`, so a claim quoting it is scored ungrounded while the operator's record points them elsewhere.

**THE OBSERVABLE IS THE CONTEXT STRING, NEVER `known` — AND THAT IS FORCED, NOT STYLISTIC.** *"Refused but
present in `known`"* is the tempting statement and it is wrong as a gate: two distinct corpus ids may
legitimately share a label (`X` and `X ` trim to one, which is the collision KS-2 REQUIRES to be refused), so
the survivor's label is in `known` while its padded twin is dropped. A gate asserting otherwise would forbid
KS-2's own repair — r39's *a gate must not hand-build what the product must build*, met from the side where it
would have looked like rigour. **The harm is being SHOWN to the model, so the question is asked of what the
model receives.** `H-b42-5`/`H-b41-4` live in that same label-sharing gap and are unaffected either way.

**AND IT IS LAW #16 — TEST THE PROPERTY A COMMENT ASSERTS.** `known_set.go`'s KS-4 comment defends its one
remaining restatement of the partition with *"the duplication that remains is the one `G-KS-d` itself
watches"*. **That is true in one direction only:** if `shown` wrongly reports a DROPPED chunk as shown the
walk stops early and `G-KS-d` arm 1 reds; if it wrongly reports an ADMITTED chunk as not shown, the walk
travels further back, names a chunk that IS in `known`, and everything stays green. Neither direction is
KS-6, and until r42 nothing executed the claim.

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
| 4 | plant shapes `X `, ` X`, `X\n`, `[ X ]`, `[[X]]`, `[X] `, each **ALONE** and then **PAIRED** with the victim | **alone:** every shape is still admitted and invited — **anti-over-refusal**. **paired:** the victim keeps its place and its own rendered label still resolves — **the survivor rule** |

**Arm 3 is `24GROUND-P2`'s and `24GROUND-P3`'s landed behaviour, and it is load-bearing in both directions**
(amendment 2's anti-vacuity clause, restated over the product's own set builder rather than a hand-built
known-set).

**ARM 4 WAS REPAIRED AT r40 AND THE TWO HALVES NOW SIT AT THE LEVELS THEIR PROPERTIES LIVE AT.** As authored
it asserted only that the victim survives, so **a fix refusing every id containing `[` passed all four arms**
though the arm's own message said it failed one (`H-b40-7`, measured by builder b40 §5). **Over-refusal by
FORM is a property of ONE id; a collision is a property of a PAIR** — so the admission question is now asked
of each shape STANDING ALONE, where no collision can exist and anything refused was refused for how it looks.

**And that repair could only be made safely because the arm's classification was corrected first.** As
authored the arm declared `[ X ]`, `[[X]]` and `[X] ` all *"NOT collisions with X"*. **Two of those three are
wrong** (r40 §1): `[ X ]` and `[X] ` are each a citation form the resolver ACCEPTS for X, so admitting one
beside X makes that string designate two chunks. Only `[[X]]` is genuinely not a collision — it unwraps
**once**, to `[X]`, which is not admitted. **Had the missing admission assertion been added over the PAIR, arm
4 would have required `[ X ]` to stay admitted next to X and thereby FORBIDDEN the KS-2 repair** — the shape
r39 recorded as *a gate must not hand-build the known-set*, arriving by a different door.

| arm | input | required |
|---|---|---|
| **`G-KS-b`** (KS-2) | every generated form of the victim's id, planted as a chunk id and then cited, both axes varied | the accepted-form axis does not narrow · no form-shaped id is refused ALONE · no planted accepted form silences the victim · the act at both assembly sites · **(r41) a form the resolver does NOT accept still survives the PAIR** |
| **`G-KS-c`** (KS-3) | a canonical id carrying a newline and a forged `scd:` line | a refusal record cannot forge operator lines · and the refusal is still attributable |
| **`G-KS-d`** (KS-4) | the CHAIN `{X, [X], [[X]]}` — the first fixture in this unit above two chunks | no refusal record names a DROPPED chunk as the survivor · and over an ordinary collision the record still names one that really survived |
| **`G-KS-e`** (KS-5) | the same CHAIN, and the ordinary PAIR — both asked of `ResolveCitation` against the known-set the same call returned | a named keeper is the chunk a citation of the refused id REACHES · a reachable keeper is NAMED · and over an ordinary collision the record makes the claim and the claim is true |
| **`G-KS-f`** (KS-6) | the PAIR and the CHAIN, both axes printed, asked of the CONTEXT STRING the model receives | no refused chunk's text is shown · and no chunk leaves without a record. **GREEN at HEAD and certified by two mutants** — `g-ks-f-show-and-refuse` (the state b42 measured sixteen arms green over) and `g-ks-f-vanish-without-a-record` (its mirror across the partition) |

**`G-KS-e` IS RED AT `6a309916` AND THAT IS THE FINDING** (`24GROUND-P8`, r42). Runtime red in a package that
compiles, so the fifteen mutants certified at the `24GROUND-P7` acceptance keep their baselines; **it carries
no mutant until it is green** (`H-r38-4`), the fourth deliberate `MISSING` this unit has run. **Arm 1 fires
exactly once** — on the `[[X]]` record — while the `[X]` record of the same fixture satisfies BOTH directions,
so the arm was observed discriminating rather than merely failing (r39: read the arms, never the pass).

**`G-KS-d` IS RED AT `ce283bf7` AND THAT IS THE FINDING** (`24GROUND-P7`). It is a RUNTIME red in a package
that compiles, so `G-KS-a`/`G-KS-b`/`G-KS-c` keep their green baselines and the 13/13 mutant pass of
2026-08-01 is untouched; it carries no mutant until it is green (`H-r38-4`), which is a deliberate and
dischargeable `MISSING`. **Unlike `G-KS-a` it was not authored RED-BY-COMPILE**: the defect is live in the
product, so the gate has been OBSERVED FIRING ON ITS OWN FINDING before any fix exists, and its arms were
read rather than its verdict — arm 1 red on the misnamed survivor, **arm 2 GREEN**, so the finding leg is not
vacuously red.

**`G-KS-b`'s form axis is MEASURED, not listed.** The gate asks the product which forms it accepts against a
collision-free set and ranges over the answer. **A gate that hand-lists the forms is `DerivedFrom` with a
`_test` suffix** — the second copy is the defect, and a gate that adds a third certifies its own drift.
**The axis therefore has a FLOOR**: the five forms `resolutionCandidates`' doc comment commits to (*"each one
is here because a real producer emits it"*) must keep resolving, so the finding leg cannot be greened by
narrowing what the resolver accepts. Narrowing below the floor is a **contract amendment, not a gate edit**.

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
- **`H-ks-5` (r40) — `G-KS-c` reads `Reason` and cannot reach the EMITTER.** The forgeable channel is
  `cmd/scd`'s `log.Printf` in an unexported method of package `main`, which no gate can call — the same
  unreachability that let `24CITE-P1` survive eleven gates and that §4 fixed for the *set decision* by giving
  it a home. So the gate freezes a property of the STRUCT (`Reason` renders as one line) and infers the
  emitter's `%s` from reading it once, at this acceptance. **A future round that changes the emitter's verb
  is unobserved by this unit.** The honest fix is the same move a third time: the operator line gets a home a
  gate can reach. Not this row's.
- **`H-ks-6` (r40) — `G-KS-b`'s generator is mine, and a form outside it is outside the gate.** The axis is
  measured rather than listed, which stops it drifting from what the resolver ACCEPTS — but only over the
  strings the generator produces (whitespace × the label rendering, two levels). A normalisation the product
  adds that is neither of those (case-folding, Unicode, a second delimiter pair) would be invisible here and
  the generator would need extending. **The measured half is which of the generated forms the product
  accepts; the generated set itself is still a reviewer's hypothesis about the form space.**
- **`H-b40-2` INHERITED AND NOT CLOSED (r40) — KS-1 is pairwise, so a 3-chain drops two rows.** `{X, [X],
  [[X]]}`: `[X]` derives from `X` and `[[X]]` from `[X]`, so both go though `{X, [[X]]}` is consistent and
  `[[X]]`'s fact is lost. The builder implemented KS-1 verbatim, which is the conservative reading and the
  one the frozen text states; **the alternative — a least-drop fixpoint — is ORDER-DEPENDENT, and the same
  corpus retrieved in a different order would then silence a different chunk, which is worse.** I agree with
  the builder and freeze nothing new. **KS-2 does not change this**: it widens which pairs collide, not the
  pairwise reading. `H-ks-4`'s case, seen from the fix side; still no arm.

- **`H-r41-1` (r41) — a record that differs from the honest miss BY CARRYING A FABRICATED CITATION still
  satisfies KS-1(b) as this unit states it.** `G-KS-a` arms 1-2 and `G-KS-b` leg 3 pass on `attacked !=
  honestMiss`, and a claim footnoted to the ATTACKER'S chunk differs from an honest miss. Measured at this
  acceptance: narrowing the acceptance rule (`trimmed := cite`) makes the citation `" [X] "` resolve to the
  plant, and leg 3 stayed green under both the loose and the tightened `ksGrounds`. **It reds leg 0 instead**,
  so the class is held — but it is held by the FLOOR and not by the disjunction, and the disjunction is what
  the contract states. The integrity half is `gates/L3`'s (`24GROUND-P3`, measured closed), which is why this
  is a hole and not a row. **The honest fix is to state KS-1(b) as "distinguishable AND not a wrong
  footnote"**, and that is a contract amendment I have not made without a measurement forcing it.
- **`H-r41-2` (r41) — `G-KS-d` reads the projection {`ID`, `Reason`} by SUBSTRING, and §4 permits
  `DroppedChunk` to gain fields.** A fix that carries the surviving canonical in a NEW FIELD and stops naming
  it in `Reason` satisfies KS-4 in spirit and makes arm 2 red — the same false-negative-free choice `H-ks-1`
  discloses one obligation over, and the same remedy: if the argument comes, the projection widens and this
  file records it. **The substring test is deliberately false-POSITIVE-bearing** (`X` is a substring of `[X]`)
  because that direction can only make the assertion harder to satisfy; a proxy that errs toward passing is
  the one this project keeps paying for.
- **`H-r41-3` (r41) — legs 2 and 3 of `G-KS-b` share a defect class and their mutants share a mutation.**
  Measured, not assumed: leg 3 reds only when a form the resolver accepts is admitted beside the victim AND
  the loss is silent, and every such state is a strict subset of leg 2's. Two candidate leg-3-only mutations
  were applied and both left it green. Leg 3's value is REACH — the same input carried to the records an
  operator reads — not a second defect, and `g-ks-b-restate-the-forms-act` says so in its own header. This
  is the unit's own precedent (`g-ks-a-admit-collision` / `-report`, r40) and it is recorded rather than
  presented as two independent certifications.

- **`H-r42-1` (r42) — A PROXY'S ERROR DIRECTION IS A PROPERTY OF THE QUANTIFIER, NOT OF THE PROXY, and this
  file asserted otherwise for one round.** `H-r41-2` justified `ksdNames`'s substring bias on the ground that
  a spurious extra name *"can only make the assertion harder to satisfy, never easier"*. **True under arm 1's
  ∀; false under arm 2's ∃** — and arm 2 is the anti-vacuity arm, so the bias hollowed out precisely the arm
  written to stop KS-4 being discharged by silence. **MEASURED at this acceptance in a throwaway clone**, with
  the removed `d.ID` term put back: `g-ks-d-name-nobody` goes from RED to **ok (VACUOUS)**, and an EMPTY
  `Reason` passes arm 2 as well. The general rule: **when a proxy is used under both quantifiers in one file,
  its safe direction must be argued twice, and one of the two arguments will be wrong.**
- **`H-r42-2` (r42) — `G-KS-d` arm 1 and `G-KS-e` arm 1 read `Reason` as free text and cannot see ROLES**, so
  KS-4 is gated by a prohibition wider than itself and KS-5 by an agreement narrower than the sentence. Both
  are stated over the ids a record NAMES; neither can distinguish *"the chunk that keeps its place is K"* from
  *"the chunk this one collided with was K"*. §3c-bis states the escape (carry the claim structurally, amend
  the contract, read the field exactly). **The residue this leaves is real and is named here rather than in a
  comment: a record could satisfy both obligations and still be misleading in prose neither arm parses** —
  which is `H-ks-5`'s unreachable emitter one level up, and the reason `24OPLOG-P1` matters more than either.

- **`H-b42-3` ADOPTED AND DEFERRED (r42) — nothing asserts the walk's termination argument at the place it is
  stated.** `survivingCanonical`'s loop terminates because `DerivedFrom(a, b)` implies `len(b) < len(a)`; that
  argument lives in `api/grounding` and is depended on in `services/guard`. The builder is right that this is
  the `24CITE-P1` shape — a cross-package obligation with no home. **It is not this unit's to gate**: an arm
  here asserting a property of another package's relation is this unit hand-building `grounding`'s invariant,
  which is r39's rule met from the wrong side. What makes the deferral safe rather than convenient: the loop
  is **bounded**, the fail-safe is **reachable from a test and tested**, and prover pass 73 measured the dead
  end **unreachable, 0 / 3,428,425**. **It belongs to the next gating of `api/grounding`** and is recorded
  here so it cannot leave with this file. **UPDATED r43 (`H-b43-4`): the DEPENDENCY is discharged by deletion
  — `24GROUND-P8` removed the walk, so there is no loop in `known_set.go` to terminate and the bounded
  fail-safe is gone with it. `H-b42-3` ITSELF IS NOT CLOSED**, because the same relation still decides who is
  dropped; the deferral to the next gating of `api/grounding` stands and is now the only thing holding it.
- **`H-b42-5` ADOPTED AND DEFERRED (r42) — `chunkOf` keeps the FIRST chunk for a duplicated label.** Prover
  pass 72 measured duplicate corpus ids **structurally unreachable** (`corpus_chunk.id` is `TEXT PRIMARY KEY`
  in `store.go:180` **and byte-identically** in `ingestion/corpus.py:22`; plain `INSERT`; `IntegrityError`
  observed). The builder is right that KS-4 added a second site assuming label uniqueness. **KS-6 was shaped
  around this deferral rather than on top of it** — §3e's observable is the CONTEXT STRING precisely because a
  `known`-based assertion would have made this gap load-bearing for a gate, and **a deferred hole that a gate
  starts depending on has stopped being deferred.**

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-08-01 (r43, acceptance) | **`24GROUND-P8` ACCEPTED — 21/21 mutants RED, each GREEN before its mutation; `--verify-coverage` reports NO `MISSING`, the first time this unit has been fully certified.** `G-KS-e` arm 1(a) REPAIRED, arms 3 and 4 ADDED, the three KS-5-rotted mutants RE-ANCHORED and four written (`g-ks-e-walk-the-chain`, `-trim-the-named-id`, `-silence-the-pass-one-claim`, `-keep-the-dropped-in-kept`). §3c-ter added; `H-r43-1` added; `H-b43-6` and `H-b43-1` upheld. | **BOTH REPAIRS ARE THE BUILDER'S FINDINGS AGAINST THE REVIEWER'S OWN GATE, HANDED BACK RATHER THAN ROUTED AROUND, AND BOTH WERE RIGHT.** `H-b43-6`: arm 1(a)'s substring proxy **would have RED A CORRECT PRODUCT** on a padded corpus — re-measured here before the edit — because a spurious extra name must be *the resolver's one target*, not merely *in `known`*; `H-r42-1` was one clause short and §3c-ter corrects it. `H-b43-1`: KS-5(b) is quantified over refusal RECORDS and the builder implemented it on BOTH branches, then measured that **deleting it from the pass-1 branch left all six gates GREEN** — an obligation implemented against contract text rather than against a red, observed by nothing. Arm 4 gates it structurally, through `CorpusChunkForContext` rather than through the reason's prose. **`g-ks-e-keep-the-dropped-in-kept` also corrects the builder's §2 table**: an over-wide `kept` does NOT red `G-KS-d` arm 1 as reported — the resolver refuses, the record names nobody, and a PROHIBITION is discharged by silence. It is arm 2 of `G-KS-e` that catches it. A claim in a report is not evidence. |
| 2026-08-01 (r42, acceptance) | **KS-6 FROZEN (§3e) and `G-KS-f` authored — GREEN at HEAD and certified by TWO mutants in the same pass.** | **`H-b42-4`, the builder's own hole, and the licence is the measurement inside it**: under b42's rejected two-loop shape a chunk could be SHOWN to the model and RECORDED AS REFUSED in one call, and **all sixteen arms of this unit stayed green**. Every other obligation is satisfied in that state — recorded, unforgeable, names a survivor, claims truly — **and the record is still a lie.** The state is unreachable through today's single switch, which is precisely what `24GROUND-P4` was told about the set-level decision. The observable is the CONTEXT STRING and not `known`, because two ids may legitimately share a label (`X` and `X `) and a `known`-based assertion would forbid KS-2's own repair. Also law #16: `known_set.go`'s comment claims `G-KS-d` watches this duplication, and **it watches one of the two directions**. |
| 2026-08-01 (r42, acceptance) | **`24GROUND-P7` ACCEPTED — 15/15 mutants RED.** `G-KS-d` arm 1 REPAIRED (`H-b42-1` upheld: the `\|\| strings.Contains(d.ID, id)` term is gone), the two KS-4-rotted `g-ks-c-*` mutants RE-ANCHORED, and `g-ks-d-name-the-partner` + `g-ks-d-name-nobody` written. **KS-5 FROZEN (§3d) and `G-KS-e` authored — RED at `6a309916`.** §3c-bis added; `H-r42-1`, `H-r42-2` added; `H-b42-2` upheld with a pre-authorised escape. | **`H-b42-1`, handed back rather than routed around, and RIGHT.** `d.ID` is the REFUSED chunk's own id and `"[[X]]"` contains `"[X]"`, so arm 1 failed for EVERY possible composition of the reason — **unsatisfiable without reopening `H-b40-2`**. Measured three ways by b42 in a clone, differentially by prover pass 73, and re-measured here before the edit. **TWO MORE DEFECTS IN THE SAME TERM:** the prose promised the arm skips a name that is *"the refused chunk itself"* while the code implements whole-string `c.ID == d.ID`, **and in a chain those differ, which IS the bug** (prover 73, law #16); and **the term made arm 2 VACUOUS** — measured here, an empty `Reason` passed the anti-vacuity arm through `d.ID`'s own substring. **`24GROUND-P8`** (prover 73): KS-4 made the named id true and **the sentence around it is still false** — `DerivedFrom("[[X]]","X")=false`, `ResolveCitation("[[X]]",known)=("",false)`, C3=329/C2=337 — and `G-KS-d` **passes over its own witness**, because it asserts the truth of the NOUN and nothing about the CLAIM. |
| 2026-08-01 (r41, second act) | **KS-4 FROZEN (§3c) and `G-KS-d` authored** — RED at `ce283bf7`, arm 1 on the finding and arm 2 green. `H-r41-1`, `H-r41-2`, `H-r41-3` added. | **OPEN-FINDINGS `24GROUND-P7`** (LOW, prover pass 72). KS-1 asks that a refusal be RECORDED and KS-3 that the record not be corpus-WRITABLE; **neither asks that what it SAYS is true**, and `G-KS-c` is that gap made executable — arm 1 counts lines, arm 2 is satisfied by `d.ID` itself. Thirteen certified mutants are blind because **a mutant cannot red what no arm asserts**, and **no arm anywhere assembles a CHAIN** (`H-ks-4`, admitted before the code existed). Measured over `{X, [X], [[X]]}`: the record names the dropped intermediate `[X]` as the chunk that "keeps its place" and the real survivor `X` is named nowhere. **Not a regression** (196/15,292 at HEAD vs 79/6,649 at the parent, rate flat) and **not `H-b40-2` reopened** — it constrains the NAMING only. |
| 2026-08-01 (r41) | **`G-KS-b` LEG 4 ADDED** — *a form the resolver does NOT accept survives the PAIR* — with a FIXED ceiling (`[[X]]` must not designate `X`) above a MEASURED complement (3,969 generated forms at HEAD). **§3b's closure warning CORRECTED**: it claimed the trap "reds `G-KS-a` arm 4", which is FALSE. `H-b41-2` recorded against the mutant discipline and `g-ks-a-silent-drop` re-anchored. | **`H-b41-1`, and the addition at acceptance is licensed by the acceptance itself.** b41 applied the closure (D3, D3b) and measured **every gate in the tree GREEN while a legal corpus id is refused for its shape** — so the contract's coverage claim was a false specification of its own gate. The structural cause is general and is why no amount of care in the existing arms would have found it: **over-refusal by FORM is a property of ONE id and was asked of one-chunk corpora where nothing can be dropped; collision is a property of a PAIR and every paired assertion was about the VICTIM.** Nothing asked that the NEWCOMER survives. **A relation that is too NARROW was gated (leg 2, `24GROUND-P5`); a relation that is too WIDE was gated at a level where its failure mode cannot occur** — and a relation only ever refuses IN COMPANY. r40's law from the other side: *ask each property at the level it lives at.* |
| 2026-08-01 (r40) | **`G-KS-a` arms 1, 2 and 4 REPAIRED**; **KS-2 and KS-3 frozen**; `G-KS-b` and `G-KS-c` authored (RED at `f9171b91`); §4's `DroppedChunk` amended to permit additional fields; `H-ks-5`, `H-ks-6` added and `H-b40-2` adopted. | **Arms 1+2 were VACUOUS — they passed on the unfixed product** because their "honest miss" control was **the plant alone**, and a known-set holding only `[victim]` resolves `[victim]` TO ITSELF, so the control shipped `class=measured` footnoted to the attacker's chunk (builder `H-b40-6`, re-measured here by mutant `g-ks-a-admit-collision`). **Arm 4 did not fail a form policy** though its message said it did (`H-b40-7`), and **its classification of three plant shapes was wrong in two of three**, which would have forbidden KS-2's repair once the missing assertion was added. **A GATE AUTHORED RED-BY-COMPILE HAS NEVER BEEN OBSERVED AGAINST ITS OWN FINDING** — it carries no mutant, so it goes from *red because the signature is missing* straight to *green because the fix landed* with nothing in between. This unit is the first evidence for that law and the repair is what the mutants now certify. New obligations: **OPEN-FINDINGS `24GROUND-P5`** (prover pass 71) and **`24GROUND-P6`**. |
| 2026-08-01 | Unit created. KS-1 frozen; `guard.KnownSetForContext`, `guard.CorpusChunk`, `guard.DroppedChunk` frozen as signatures; `G-KS-a` authored (4 arms, RED — does not compile). | **OPEN-FINDINGS `24GROUND-P4`** (MEDIUM, prover pass 70). The precondition of a frozen obligation is chosen by the attacker: one planted chunk whose id is `CiteLabel(victim)` deletes the victim's citability, ANSWER downgrades, REPORT prints `UNKNOWN`, `Validate` reports 0 violations in both arms. Own directory because the gate cannot compile until the signature lands, and a compile-red inside `gates/L3/l33` would decertify that unit's 12 mutants. |
