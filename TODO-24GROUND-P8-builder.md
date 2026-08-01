# TODO — `24GROUND-P8` (KS-5), builder b43

*Unit `known-set`. Gated RED by r42 at `e8e41ae2` (`G-KS-e`), accepted-and-handed-over at `3eef520d`.
This file is my memory. HEAD at start: `3eef520d`.*

---

## 0. THE OBLIGATION, AS FROZEN (`gates/known-set/CONTRACT.md` §3d)

> **KS-5.** Whenever a refusal record names an admitted chunk `K` for a refused id `R`,
> `ResolveCitation(R, known)` must return `(K, true)` against the known-set that same call returns; and
> whenever `ResolveCitation(R, known)` returns some `(K, true)`, the record must name `K`.

**Both directions, and the second one is universal over `dropped` — not over the collision branch alone.**
`G-KS-e` arm 1 iterates `for _, d := range dropped` and asks `ksCitingReaches(d.ID, known)` of every record,
whatever branch composed it.

## 1. BASELINE, MEASURED BEFORE ANY EDIT (HEAD `3eef520d`)

```
$ go test -tags gate -count=1 -run TestG_KS_e ./gates/known-set/
--- FAIL … /a_named_keeper_is_the_chunk_a_citation_of_the_refused_id_reaches
    the refusal record for "[[d45c…]]" names the surviving chunk "d45c…" — and a citation of
    "[[d45c…]]" resolves to ("", false).
```

Read the failing LINE (r39): **arm 1 direction (a)**, firing once, on the chain's leaf. Arm 2 green.

## 2. THE DEFECT IN THE PRODUCT, NAMED PRECISELY

`known_set.go` pass 2b resolves the keeper with `survivingCanonical(canonicalOf[i], derivedFrom, shown)` —
**a WALK up the derivation chain to the first shown label**. That answers *"which chunk did the collision
that removed me ultimately leave standing"*. KS-5 asks a different question: **"what does a citation of my id
now designate"**. Over the chain `{X, [X], [[X]]}` those differ:

| | walk | `ResolveCitation(id, known)` |
|---|---|---|
| `[X]` | `X` | `X` — agree |
| `[[X]]` | `X` | **`("", false)`** — `citationForms` unwraps ONCE, so `X` is not a form of `[[X]]` |

**And the walk can also be wrong in the other direction**, which nothing has measured yet: `canonicalOf[i]` is
the FIRST pass-1 label `i` derives from. If that one is dropped and a DIFFERENT form of `i` is shown, the walk
follows the first one's chain while the resolver lands on the second. Same class, opposite sign.

**So the walk is not a mechanism to repair — it is the wrong question.** §3d says it out loud: *"IT IS
DERIVED FROM THE RESOLVER, WHICH IS THE POINT"* — a hand-built relation kept beside `ResolveCitation` is
pass 70's *the gate and the attack agree* with the gate replaced by the product.

## 3. THE ITEMS, PRIORITISED

| # | item | blocks | state |
|---|---|---|---|
| 1 | **Pass 2b asks the RESOLVER.** `keeper[i], keeperFound[i] = grounding.ResolveCitation(chunks[i].ID, kept)` where `kept` is the known-set projected from the existing `shown` closure. | 2, 3 | **DONE** |
| 2 | **Delete the walk and its state** — `survivingCanonical`, `derivedFrom`, `canonicalOf`. Dead once (1) lands; dead code that looks like a mechanism is the thing `24CITE-P1` was about. | 4 | **DONE** |
| 3 | **KS-5 direction (b) on BOTH recording branches.** The pass-1 (screen/CitableID) refusal record must name the keeper too when a citation of its id reaches one. | 4 | **DONE** |
| 4 | **The prose must match the new mechanism.** The fail-safe's *"following that back did not reach a chunk that stayed"* describes the deleted walk (law #16). | 5 | **DONE** |
| 5 | **My own tests**: `known_set_internal_test.go`'s `TestSurvivingCanonicalFailSafeBites` tests a deleted function; the census test measures C1 and must now measure C3. | — | **DONE** |
| 6 | **Run `--apply-all` and report the rot honestly.** Three mutants anchor on the walk. **Do not repair them and do not reshape the product around them.** | — | **DONE — 3 ROTTED, reported** |

## 4. THE MUTANT ROT THIS FIX FORCES — PREDICTED BEFORE THE EDIT, THEN MEASURED

`grep`ped every anchor in `gates/known-set/mutants/*.sh` first, because a rot I discover afterwards is a rot
I might be tempted to design around.

| mutant | anchor | why no correct fix can leave it standing |
|---|---|---|
| `g-ks-d-name-the-partner` | ROT pre-check `survivingCanonical(canonicalOf[i], derivedFrom, shown)` ×1, and `canonicalOf[i] = other` ×1 | it mutates **the walk** into naming the collision partner. KS-5 deletes the walk. |
| `g-ks-d-name-nobody` | guard-the-diff `survivingCanonical(…)` ×1; regex over the exact `reason +=` clause | same |
| `g-ks-c-hand-roll-the-quoting` | guard-the-diff `survivingCanonical(…)` ×1; `strconv.Quote(survivor[i])` ×1 | same — **and r42 wrote of its previous re-anchoring that "no fix for that row could have left this anchor standing"**. Twice now, same reason. |

**14 of 17 keep their anchors**, and that was a constraint on the fix's SHAPE, not on its content: the switch,
its three cases, `known[admitted[i].label] = true`, `context.WriteString(admitted[i].line)`, both
`dropped = append(dropped, DroppedChunk{` sites and `if grounding.DerivedFrom(admitted[i].label, other) {` are
untouched because **the fix has no business touching them**, not because they are grepped.

**I am not repairing the three.** A builder does not write `gates/` and a mutant is a gate (`docs/03` §2, and
b42's refusal at the last acceptance which r42 §8 recorded as load-bearing). They are reported in §7 of
`REPORT-24GROUND-P8-builder.md` with the anchor each one needs.

## 5. WHY `kept` IS PROJECTED FROM `shown` AND NOT BUILT AS A SECOND PARTITION

The resolver needs the FINAL known-set, and `known` is written inside the record loop, so the record cannot
be composed against it in the same pass. Two routes:

- **build `known` first and let the switch render it** — the shape b42 wrote, MEASURED and REVERTED
  (`H-b42-4`), which moves the decision out of the switch and admits the show-and-refuse state `G-KS-f` now
  forbids. **Not taken.**
- **project the known-set from `shown`**, the closure pass 2b already has and which the file already names as
  its one deliberate restatement of the partition. **Taken.**

**And the divergence is gated in BOTH directions, which is why the projection is safe rather than merely
convenient.** `ResolveCitation`'s codomain is exactly `kept`. If `kept ⊋ known` the record names a chunk the
call did not return → **`G-KS-d` arm 1 reds**. If `kept ⊊ known` the record falls silent where a citation
does reach a survivor → **`G-KS-e` arm 1(b) / arm 2 reds**. Neither direction is an argument; both are arms.

## HOLES

- **`H-b43-1` (raised, LOW).** `G-KS-e` arm 1 quantifies over **every** record in `dropped`, but its fixture
  produces only collision records — no chunk in `ksdChain()` is refused by pass 1. So direction (b) over the
  **pass-1 branch is asserted by no arm anywhere**, and I implemented it against the CONTRACT text rather than
  against a red. It is reachable from a real corpus: plant `[X]` beside `X` with injection-tainted text and
  `[X]` is refused by `Screen`, not by the collision rule, while `ResolveCitation("[X]", known)` still reaches
  `X`. r41's law, one more time — **a property gated at a level where its failure mode cannot occur is not
  gated** — and here the level is the BRANCH. A fixture is one line: give `ksdChain()`'s middle chunk tainted
  text. **I did not write it: it is an arm, and arms are the reviewer's.**
- **`H-b43-2` (raised, LOW).** The collision reason's shared prefix still says the id is a citation form
  *"for another chunk admitted from this same retrieval"*. In the silence branch that chunk was admitted by
  **pass 1** and then dropped by pass 2 — prover pass 73's census **C2 = 337** is exactly this clause. The
  suffix now corrects it in the same sentence (*"the chunk this one collides with was itself not shown"*), so
  the record as a whole is not false; the clause read alone still is. Nothing gates prose, which is the point
  of the hole.
- **`H-b43-3` (raised, LOW).** With the walk gone, `derived[i]` is the ONLY consumer of the pass-2 sweep, so
  the sweep can now `break` on the first hit with nothing else to record — it already did, but the `break`
  was previously load-bearing for WHICH partner `canonicalOf` captured. **Nothing observes that the sweep
  stops at the first partner rather than the best one any more**, and nothing needs to; recorded so that a
  future reader does not restore `canonicalOf` believing it was load-bearing.
- **`H-b43-4` (inherited, unchanged).** `H-b42-3` — the antisymmetry argument that made the deleted walk
  terminate lived in `api/grounding` and was depended on here. **The dependency is now gone**: there is no
  loop left in `known_set.go` to terminate. That does not discharge `H-b42-3` (the relation is still
  depended on for the DROP decision) but it does shrink it, and r42 deferred it to the next gating of
  `api/grounding`.
- **`H-b43-5` (raised, MED — and it is not this unit's).** `24OPLOG-P1`. Everything KS-1…KS-6 make true is
  observed by this unit only as `[]DroppedChunk`, a Go value. Prover pass 73 measured the supervised path's
  `Stderr` as `/dev/null` (`cmd/superd/main.go:344`). **Six obligations on a sentence nobody receives.** Not
  my lane this pass — it is `OPEN · BUILDER` and I took the gated row first — but it is the honest frame for
  this one and it stays at the top of my queue.
