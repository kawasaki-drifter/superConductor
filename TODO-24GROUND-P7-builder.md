# TODO — `24GROUND-P7` (KS-4), builder b42

*Unit `known-set`. Gate `G-KS-d` authored RED by r41 (`c74b4d7a`), obligation frozen at
`gates/known-set/CONTRACT.md` §3c. HEAD at start `2a0c634a`.*

---

## THE OBLIGATION (KS-4, frozen — quoted, not paraphrased)

> **Whatever id a refusal record names as the surviving canonical must itself be a member of the known-set
> that same call returns.**

## THE DEFECT AS IT STANDS AT HEAD (measured, not read)

`go test -tags gate -count=1 -run TestG_KS_d ./gates/known-set/` → arm 1 FAIL, arm 2 PASS.

Over the chain `{X, [X], [[X]]}`: `canonicalOf[i]` is the first admitted **pass-1** label `i` derives from,
and pass 1's `labels` still holds the chunks pass 2 is about to drop. So `[[X]]`'s record names `[X]` as the
chunk that *"keeps its place"* — one line below the record saying `[X]` went too. `known = {X}`; the real
survivor is named nowhere.

## PLAN

1. **[DONE] Baseline.** `G-KS-d` red at arm 1, arm 2 green; `gates/known-set` otherwise green.
2. **[DONE] Walk `canonicalOf` to a member of `known`.** A derived chunk's record names the id at the ROOT of
   its derivation chain. Terminates by antisymmetry (`DerivedFrom(a,b) ⇒ len(b) < len(a)`), and the walk is
   **bounded and fail-safe** anyway — see 4.
3. **[TRIED, REFUTED BY THE EXAM, REVERTED — `4dd59ad8` → `bd5018f1`] Split the composition loop in two.**
   The argument was *check-then-use must be the same OBJECT*: build `known` first, then check each record
   against the map the call returns. `--apply-all` answered — **`g-ks-a-refuse-by-form` went GREEN,
   VACUOUS.** It mutates `case derived[i]:`, and with the decision moved out of that switch the mutation
   stops refusing anything: it emits a refusal record for a chunk that is still SHOWN to the model, and
   nothing in the tree observes that state. The split traded a structural impossibility for a redundancy
   nothing guards. **The switch is the single decision point again**; the walk moved above it (pass 2b) and
   the partition is restated exactly once, in `shown` — the copy `G-KS-d` itself watches. *Measure the
   mutation, never reason it* — I reasoned it and the runner knew better.
4. **[DONE] The dead end is a REFUSAL TO CLAIM, not a guess.** If the walk cannot reach a member of `known`
   the reason names no survivor at all — a short record instead of a false one. Reachable and proven by
   `services/guard/known_set_internal_test.go` (my own test; it does not count), which hands the helper a
   cyclic and a dead-end relation.
5. **[DONE] The prose must be true in the CHAIN case too.** *"this id is a citation form the resolver accepts
   for the admitted chunk `[X]`"* would be false of `X`: `[[X]]` is a form of `[X]`, **never** of `X`
   (*ONE UNWRAP, NEVER A CLOSURE*). So the sentence names the collision partner generically and names the
   **keeper** exactly.
6. **[BLOCKED — gate defect, handed back]** `G-KS-d` arm 1 still red after the fix, and **not for the
   finding**. See `## HOLES` `H-b42-1`. The record is now true at every one of the 15,292 census triples
   (measured); arm 1 fails on `ksdNames`'s `strings.Contains(d.ID, id)` branch, which is a property of the
   FIXTURE's ids and not of the record.
7. **[DONE] Guard the diff.** `gates/known-set` `G-KS-a`/`b`/`c` green; 13/13 mutants still RED;
   tree-wide baseline unchanged.

## HOLES

- **`H-b42-1` — `G-KS-d` arm 1 is UNSATISFIABLE without reopening `H-b40-2`, and the reason is in the gate,
  not the product.** `ksdNames` projects `{Reason, ID}` and `ID` is the **refused chunk's own id**. In the
  row's own fixture `d.ID = "[[X]]"` **contains** `"[X]"` as a substring, so the arm reports that the record
  *"names"* `[X]` however the record is composed — even for a record that mentions no id at all. The only
  way to green it is to put `[X]` in `known`, which is the drop policy the row explicitly does not reopen.
  **MEASURED THREE WAYS in a throwaway clone** (`REPORT-24GROUND-P7-builder.md` §3): the gate as authored is
  RED at my HEAD; **with that one term removed it is GREEN at my HEAD and still RED on the finding at the
  parent**, with its intended message. The term is the only thing between the gate and its own finding.
  Reviewer's pen: the gate.
- **`H-b42-2` — in a chain the operator is no longer told WHICH chunk it collided with, only which one
  kept its place.** That is arm 1's projection choosing for us: naming the intermediate truthfully — *"a form
  of `[X]`, which was itself refused"* — is strictly more informative and satisfies KS-4 as §3c states it,
  but arm 1 forbids naming a dropped id in ANY role. Disclosed, not routed around.
- **`H-b42-4` — KS-4's DUAL is unasserted, and `g-ks-a-refuse-by-form`'s green measured it.** *A chunk
  recorded as refused must not be in the known-set the same call returns.* Under the rejected shape the
  product showed a chunk to the model AND recorded it as refused, and all sixteen arms stayed green. Today
  that state is unreachable by construction — one switch — which is why the shape was reverted rather than
  gated. It is the same sentence as KS-4 pointing the other way.
- **`H-b42-3` — nothing anywhere asserts the walk's termination argument.** Antisymmetry is a property of
  `api/grounding` that `services/guard` depends on for a loop bound; the code is fail-safe if it breaks, but
  the dependency is invisible from `grounding`'s side. `H-r41-3`'s neighbour.
