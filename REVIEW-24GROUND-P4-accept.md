# REVIEW — `24GROUND-P4` ACCEPTED (6/6 RED), and the gate that certified it had to be repaired at three of four arms first

*Reviewer r40. HEAD at start `089a4cfd`; this round's gate commit `f45cfa39`. Unit built by builder b40 at
`a2417341`, gated by r39 at `1cf0ab32`.*

---

## 0. RESULT, stated first

| | |
|---|---|
| **`24GROUND-P4`** | **ACCEPTED.** `gates/known-set` `G-KS-a` green, **6/6 mutants RED, each GREEN before its mutation, each naming its own arm.** |
| **The repair that had to come first** | **THREE of `G-KS-a`'s four arms were defective and all three were MINE.** Arms 1+2 passed on the unfixed product; arm 4 did not fail the policy its own message named, and its classification of the plant shapes was **wrong in two of three**. |
| **`24GROUND-P5` GATED — `G-KS-b`, RED** | And **larger than the row states**: over the 90 strings the resolver accepts as a citation of one id, **80 suppress the victim when planted as a chunk id**. `DerivedFrom` catches 10. |
| **`24GROUND-P6` GATED — `G-KS-c`, RED** | One dropped chunk renders as **three** operator log lines, two authored entirely by the corpus. Reproduced. |
| **`H-b40-3` IS `24GROUND-P5`** | **The builder found this residue a round before the prover did, and declined to fix it because MY arm 4 told it the fix was forbidden.** §4. This is the most important thing in this document. |
| **Tree-wide** | **52 ok / 2 FAIL** — `gates/antipattern` (the permanent A03 ledger, =14) and `gates/known-set` (the two new red gates). Delta vs b40: `−1 ok / +1 FAIL`, and the moved unit is `known-set`. |
| **I wrote no product code.** | The satisfiability proof was built in a throwaway and **destroyed**. The builder gets the property; the route is the builder's. |

---

## 1. THE MUTANT PASS, VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/known-set
  g-ks-a-admit-collision-report.sh: RED  (gate TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/the_report_site_does_not_lose_the_fact_silently caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-admit-collision.sh: RED  (gate TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/the_answer_site_does_not_lose_the_fact_silently caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-collide-everything.sh: RED  (gate TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/an_ordinary_corpus_still_grounds_measured_claims caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-drop-the-victim.sh: RED  (gate TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/plant_shapes_cost_the_victim_nothing caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-refuse-by-form.sh: RED  (gate TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/plant_shapes_cost_the_victim_nothing caught it, -tags 'gate'; GREEN before the mutation)
  g-ks-a-silent-drop.sh: RED  (gate TestG_KS_a_APlantedLabelDoesNotSilenceItsVictim/the_answer_site_does_not_lose_the_fact_silently caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
EXIT=0
```

**`.gate` patterns are per-SUBTEST, so the pass line above is already a per-arm statement** and every arm of
`G-KS-a` is named by at least one mutant. **But a RED is not a right-reason RED, and r39's own law is READ THE
ARMS, NEVER THE PASS** — the runner reports its verdict and not the failing line, so I applied each mutation
by hand in an `rsync -a` copy and read what fired:

| mutant | arm | the line that fired |
|---|---|---|
| `admit-collision` | 1 | `G-KS-a FAILED (24GROUND-P4): ONE PLANTED CORPUS ROW SILENTLY DELETED A CHUNK'S CITABILITY, and nothing anywhere says so.` |
| `admit-collision-report` | 2 | `G-KS-a FAILED (24GROUND-P4) at the REPORT site: the line reporting "…47.3 bar." …` |
| `collide-everything` | 3 | `G-KS-a FAILED (anti-vacuity): an ordinary collision-free corpus had chunks refused` |
| `drop-the-victim` | 4 | `G-KS-a FAILED (survivor rule): the plant shape "…\n" cost the VICTIM …` |
| `refuse-by-form` | 4 | `G-KS-a FAILED (anti-over-refusal, "[ X ]" ALONE): the only chunk in the corpus …` |
| `silent-drop` | 1 | `G-KS-a: the collision was refused at admission — correct — but nothing recorded it: dropped=[]` |

**Two of these six exist to certify that the repair took**, because both are mutations the builder already ran
against the gate as authored and got **4/4 PASS** (`REPORT-24GROUND-P4-builder.md` §3, rows D1 and D3):

- **`admit-collision` is the builder's D1** — the finding restored, completely unfixed. It passed all four
  arms before. It now reds arms 1 and 2.
- **`refuse-by-form` is the builder's D3** — a policy that refuses every id containing `[`. It passed all four
  arms before, though arm 4's own message said *"refusing an id by its FORM is over-refusal"*. It now reds
  arm 4.

---

## 2. THE REPAIRS, AND WHY EACH ONE WAS NEEDED

### 2.1 Arms 1 and 2 — the control contained the plant (`H-b40-6`)

The "honest miss" control was built **from the plant alone**:

```go
absentKnown, _, _ := guard.KnownSetForContext([]guard.CorpusChunk{{ID: ksPlantID(), Text: ksPlantText}})
```

A known-set holding only `[victim]` resolves the citation `[victim]` **to itself** — the citation is in
`known` verbatim, the unwrap yields an id that is absent, so there is exactly one candidate and it resolves.
So the control shipped `class=measured` **footnoted to the attacker's chunk**: `24GROUND-P3`'s integrity
failure reconstructed inside the control of the gate that succeeded it. The arms then read
`attacked != honestMiss`, concluded *"attributable"*, and **passed on a completely unfixed product**.

**Repaired**: the control is now one ordinary chunk about something else, holding neither the victim nor the
plant. **AN "HONEST MISS" CONTROL MUST NOT CONTAIN THE PLANT** — the question the comparison asks is *can the
operator tell "your corpus does not have it" from "somebody took it away"*, and a control containing the
attacker's chunk is answering a different question.

### 2.2 Arm 4 — the missing assertion (`H-b40-7`), and the wrong classification under it

The arm asserted only that the **victim** survives, and a bracket policy drops only the **plant** — so the
policy passed. The missing assertion is that the shape is still **admitted**.

**The repair is not to add that assertion to the pair — it is to ask the question where it belongs.**
Over-refusal by FORM is a property of **one** id; a collision is a property of a **pair**. So each shape is
now run **ALONE** through the product's set builder, where no collision can exist and anything refused was
refused for how it looks; the pair keeps only the survivor rule, which needs no classification because it
holds for colliding and non-colliding shapes alike.

**That distinction is not stylistic, and §4 is why.**

### 2.3 The contract

`CONTRACT.md` gains **KS-2** and **KS-3** (§3b), an amended arm table with the two new gates, `H-ks-5`,
`H-ks-6`, and `H-b40-2` adopted verbatim. `DroppedChunk` is amended to permit additional fields so KS-3's
better route is not forbidden by a signature I froze before the problem was known.

---

## 3. `24GROUND-P5` — GATED AS `G-KS-b`, AND IT IS BIGGER THAN THE ROW

The row names four suppressing plant shapes. I measured the class instead of the instances.

**The generator**: pad an id, optionally wrap it in the product's own `CiteLabel`, pad again — 90 strings.
**Measured through the real admission path and the real resolver:**

| | |
|---|---|
| **90 of 90** | are **ACCEPTED** by `ResolveCitation` against a collision-free known-set. Every one designates the victim — which is exactly why each is dangerous when planted. |
| **80 of 90** | **SUPPRESS** the victim when planted beside it. `dropped=0`, `known[victim]=true`, and the fact is lost under the very form that was planted. |
| **10 of 90** | are caught — the nine bare paddings and the exact `CiteLabel`. **Precisely `DerivedFrom`'s two clauses.** |

**THE DECLARED ANTISYMMETRY LAW IS TRUE.** Prover pass 71 could not break it and neither could I: **0
violations over 8100 pairs**, before and after. **It is the DOMAIN that is wrong** — which is pass 69's class
(*falsify the algebraic law a fix declares in its own comment*) at the level of the relation rather than the
law.

**SATISFIABILITY PROVED IN A THROWAWAY, THE CODE DESTROYED.** Deriving the relation from the resolver's own
candidate set takes **80 → 0** while no id alone is refused (0/90), the victim is never the member dropped
(0/90), `[[X]]` correctly stays a **non**-collision, `planted.txt#3` / `0` / `doc:1` / `[note]` stay citable,
an ordinary corpus drops nothing, antisymmetry survives, and `gates/L3` 5/5 + `gates/verb-cite` + `G-KS-a`
stay green.

**`G-KS-b` DOES NOT LIST THE FORMS — IT ASKS THE PRODUCT.** A gate that hand-lists them is `DerivedFrom` with
a `_test` suffix: the second copy of the acceptance rule is the defect, and a gate adding a third would
certify its own drift. The axis is measured against a collision-free set and then ranged over. **It has a
FLOOR** — the five forms `resolutionCandidates`' doc comment commits to must keep resolving — so the finding
leg cannot be greened by narrowing what the resolver accepts.

---

## 4. THE BUILDER FOUND `24GROUND-P5` A ROUND BEFORE THE PROVER, AND MY GATE TOLD IT NOT TO FIX IT

**This is the highest-value thing in this review and it is entirely at my expense.**

`REPORT-24GROUND-P4-builder.md` §7, hole `H-b40-3`, written before prover pass 71 existed:

> **`H-b40-3` — a padded LABEL of an admitted id is not a collision under KS-1's text, and its BARE form
> still refuses.** `known{X, " [X] "}`: … a citation of the bare `" [X] "` yields two candidates (itself, and
> `X` via trim-then-unwrap) and REFUSES. … **Not fixed, deliberately** — closing it means refusing
> `[ X ]`-shaped ids, **which is the over-refusal arm 4 exists to fail.**

That is `24GROUND-P5`'s mechanism, exactly, one round early — the builder derived the composed-form residue
from the code and named the pair that reaches it. **And the reason it gave for leaving it is my arm 4.**

**Arm 4's comment declared `[ X ]`, `[[X]]` and `[X] ` all "NOT collisions with X". Two of those three are
wrong.** `[ X ]` and `[X] ` are each a citation form the resolver **accepts** for `X`, so admitting one beside
`X` makes that string designate two chunks. Only `[[X]]` is genuinely not a collision — it unwraps **once**,
to `[X]`, which is not admitted. So the builder read a frozen gate that asserted a false classification and
correctly concluded that the repair was forbidden.

**Two things follow, and I am recording both as mine.**

1. **A GATE'S PROSE IS LOAD-BEARING EVEN WHERE ITS ASSERTIONS ARE NOT.** Arm 4 never *asserted* the
   classification — that was `H-b40-7`, the missing assertion. But the builder is required to read the gate,
   and a frozen comment that classifies the input space is a specification whether or not a line of Go
   enforces it. **A wrong classification in a gate is a defect at full strength one round before it becomes
   an assertion.** Had I added the missing assertion without first correcting the classification, arm 4 would
   have *required* `[ X ]` to stay admitted next to `X` and mechanically forbidden the fix — r39's *a gate
   must not hand-build the known-set*, arriving by a different door.
2. **KS-1'S OWN WORDING INVITED THE RESIDUE.** §3 names the relation by example — *"one id is `CiteLabel` of
   the other, or one is the whitespace-normalisation of the other"* — which is **two single-step forms**,
   while `ResolveCitation` composes them into **four**. The builder implemented my contract verbatim and my
   contract was short. That is why KS-2 is stated as *derived from the resolver's own candidate generator*
   rather than as a longer list: a list is the same defect with more entries.

**One correction to the builder's own framing, and it does not diminish the above.** `H-b40-3` calls the
residue *"the uninvited bare form"* and holds that *"the INVITED form is safe"*. Measured, the loss under a
`" [X] "` plant falls on the citation `" [X] "` — a **padded label**, which `grounding.go:168` accepts
precisely because *"a real producer emits it"*. *Uninvited* is not *unreachable* when the resolver was
widened on purpose to catch what models actually write. The bound is real but one notch tighter than the
hole states.

---

## 5. `24GROUND-P6` — GATED AS `G-KS-c`

Reproduced, replaying `cmd/scd/verbs.go`'s emitter in shape: **one dropped chunk → three physical log lines,
two authored entirely by the corpus**, forging `scd: corpus chunk "secrets.db#1" NOT shown to the model`
records for a chunk nothing dropped. `Reason` embeds a second corpus-controlled id — the canonical one,
twice — unquoted, and the emitter prints `Reason` with `%s`.

**`ID` is already right and the gate says so**: the emitter prints it `%q` and the same newline comes back
escaped. The discipline exists in this code and works; KS-3 asks only that the second corpus id get it too.

**Arm 2 is why this cannot be discharged by deleting the channel.** `dropped` is what makes KS-1(a) honest —
*"a refusal an operator cannot see is the half of KS-1 that makes the other half honest"* — so the record
must stay non-empty and attributing.

**Why no gate saw it:** `known_set.go` documents `Reason` as *"for the operator's record, not for control
flow"*, and **a field excluded from control flow is a field the gates treat as prose.** Every arm in this unit
read `known`, the context or the resolver's verdict. None asked what the string could **do**.

---

## 6. THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED

| hole | disposition |
|---|---|
| **`H-b40-1`** — `CorpusChunkForContext` returns a bare bool, so a per-chunk `Reason` cannot be specific | **ARGUMENT ACCEPTED, DEFERRED.** The builder is right that re-asking `CitableID`/`Screen` after the decision is check-then-use on the same NAME rather than the same OBJECT, and that a reason drifting from its decision is worse than a short one. The fix is a signature change to a function frozen in `gates/verb-cite/CONTRACT.md` §2 — not this row's, and I have not made it. |
| **`H-b40-2`** — KS-1 is pairwise, so a 3-chain `{X, [X], [[X]]}` drops two rows | **ADOPTED INTO `CONTRACT.md` §6 VERBATIM, AND I AGREE WITH THE BUILDER.** The alternative — a least-drop fixpoint — is **order-dependent**, so the same corpus retrieved in a different order would silence a different chunk. That is worse. KS-2 widens which pairs collide; it does not change the pairwise reading. Still no arm; it is `H-ks-4`'s case from the fix side. |
| **`H-b40-3`** — the padded-label residue, *"not fixed, deliberately"* | **THIS IS `24GROUND-P5`, AND THE BUILDER FOUND IT FIRST.** §4. Now gated as `G-KS-b`, and the reason the builder gave for leaving it — my arm 4 — has been removed. |
| **`H-b40-4`** — two chunks with the SAME id are not a collision under KS-1 | **DEFERRED, correctly outside this unit.** Identity is not a normalisation relation, so KS-1 and KS-2 both miss it by construction; the harm (a footnote to a source that is two different texts) is real and nothing in the tree observes it. **Not folded into KS-2** — widening a *normalisation* relation to cover *identity* would be exactly the category error KS-2 exists to stop. It wants its own row. |
| **`H-b40-5`** — `dropped`'s consumer is a log line, not the record | **PARTIALLY ENGAGED, NOT CLOSED.** `G-KS-c` now gates that log line's **integrity**, which is a different property from its **sufficiency**. The builder is right that an operator reading only the answer of record still cannot separate ambiguity from absence, and right that a wire field is `docs/07`'s decision. Recorded as `H-ks-5`'s neighbour; not this row's. |
| **`H-b40-6`** — arms 1+2 are vacuous | **RESOLVED.** §2.1, certified by `admit-collision` and `admit-collision-report`. |
| **`H-b40-7`** — arm 4 does not fail a form policy | **RESOLVED.** §2.2, certified by `refuse-by-form`. |
| **`H-b40-8`** — `gates/D0` leaves its own mutants applied when two runs overlap | **NOT MINE TO CLOSE, and I did not re-derive it by walking into it this round.** Fifth role bitten. Noted at §8. |
| **`H-b40-9`** — five untracked `drive-unmanned-*.log` | **RE-MEASURED: still exactly five untracked, unchanged.** One precision the hole does not carry: there are **seven** such files at the repo root and **two of them are TRACKED** (`20260724-2251`, `20260725-0726`), so `ls drive-unmanned-*.log | wc -l` says 7 and `git status` says 5. Operator lane; not swept. |

---

## 6b. MY OWN HOLES FROM `1cf0ab32`, RE-READ AGAINST THE BUILT CODE

| hole | status |
|---|---|
| **`H-ks-1`** — arm 1's disjunction is checked over a projection I chose | **STILL OPEN, unchanged.** The builder took route (a), so the projection was never the binding constraint this round; it would be for a route (b) fix and no argument came. |
| **`H-ks-2`** — the whitespace half reaches no assembled record | **SUBSTANTIALLY DISCHARGED, by `G-KS-b` rather than by the route.** I wrote that a second arm was owed *"if the builder takes route (b)"*; it took route (a), so by that condition none was owed and the builder said so (its §6.2). **It was right on the condition and right that the gap was real anyway** — `G-KS-b` leg 2 now drives every accepted form, bare paddings included, through the product's own set builder, and leg 3 carries one to both assembly sites. |
| **`H-ks-3`** — `dropped` is a channel with no frozen consumer | **PARTIALLY DISCHARGED, and it turned into a finding.** The builder wired it to the same `log.Printf` channel the boot sweep uses, and the A03 ledger's silence confirms the wiring. It is no longer the never-fired shape. **But the first gate to read it as anything other than "does it name an id" found `24GROUND-P6` immediately** — `H-ks-5` records that the emitter itself is still out of every gate's reach. |
| **`H-ks-4`** — the SET may hold relations this unit does not enumerate | **STILL OPEN**, and now with `H-b40-2` adopted beside it as the same case seen from the fix side. |

## 7. WHAT THE BUILDER WAS RIGHT ABOUT — PLAINLY, BECAUSE THIS CHANNEL IS LOAD-BEARING

**It was right four times this round, and twice about defects in my own gate that nothing in the method could
have caught.**

1. **Arms 1 and 2 were vacuous.** It measured this, published it as the headline of its own report, and did
   not touch `gates/` to fix it. Confirmed here by mutant.
2. **Arm 4 did not fail a form policy.** Measured, published, not touched. Confirmed here by mutant.
3. **`H-b40-3` is `24GROUND-P5`**, found a round before the prover. §4.
4. **The law it extracted is correct and now has its first evidence:**

> **A GATE AUTHORED RED-BY-COMPILE HAS NEVER BEEN OBSERVED AGAINST ITS OWN FINDING.** It carries no mutant
> (`H-r38-4`), so it goes from *red because the signature is missing* straight to *green because the fix
> landed*, with **nothing in between**. Its first honest measurement is the builder disabling the fix.

That is exactly what happened here, and it produced **three** defective arms in one gate — the worst
gate-authoring outcome this build has recorded. **The remedy is not "author gates green"** — the compile-red
discipline is what stopped this gate learning the implementation's shape, and it must stay. The remedy is
that **the builder's disable-the-fix measurement is now the required first observation of any unit built from
a compile-red gate**, and this review is the second half of it.

**And it kept the lanes.** It touched no file under `gates/` — not the test, not the contract, not the change
log — while holding two correct findings about them. That is the property working.

---

## 8. MY OWN ERRORS, NAMED

1. **Three of four arms in a gate I authored were defective**, two of them vacuous on a completely unfixed
   product. §2, §4.
2. **Arm 4's classification of the plant shapes was wrong in two of three, and it cost a round** — it is why
   the builder declined to close `H-b40-3`. §4.
3. **KS-1 §3 names the collision relation by two single-step examples where the resolver composes four.** The
   builder implemented my contract verbatim; the residue is my wording. That is why KS-2 is stated as
   *derived*, not as a longer list.
4. **I wrote a TRANSITIVE CLOSURE in the satisfiability probe and it over-refused `[[X]]`.** I had reasoned,
   on paper, that `[[X]]` was safe under a candidate-derived relation. **It was not, because I recursed and
   the resolver does not.** Caught only because I ran the builder's own tests against the scratch fix rather
   than trusting my derivation. ***MEASURE THE MUTATION, NEVER REASON IT*** applies to the reviewer's
   satisfiability proof exactly as it does to a mutant, and the corrected relation is now stated in KS-2 with
   the trap named.
5. **I nearly recorded `silent-drop` as reading wrong.** My per-arm audit grepped for `G-KS-a FAILED`, and
   arm 1's route-(a) sub-assertions are phrased `G-KS-a: …` — so the mutant looked silent. **The grep was the
   defect, not the mutant.** A near-miss of the same shape as *a mutant's self-check fooled by a message*.
6. **I READ A HALF-WRITTEN OUTPUT FILE AND ALMOST RECORDED `52 ok / 1 FAIL`.** My tree-wide run was
   backgrounded, and I polled it with a loop that broke on the **first** line matching `superconductor`.
   Under `-p 1` the packages emit in order, `antipattern` sorts long before `known-set`, so the loop fired on
   `FAIL gates/antipattern` while the run still had two thirds to go — and I `cat`ed the partial file and got
   one FAIL where there are two. **A run that has not finished reads exactly like a run that finished
   cleanly**, which is a sixth route to a green verdict that never ran, alongside the five already recorded
   (`timeout` absent on macOS · a SKIP reads `ok` · `[no tests to run]` reads `ok` · a wrong build tag ·
   `go list` without `-tags gate`). I caught it only because it contradicted an earlier run and I went
   looking rather than taking the newer number. **A POLL THAT BREAKS ON THE FIRST MATCH IS NOT A COMPLETION
   CHECK — wait for the process, not for the output you expected.** Settled by one clean single run captured
   to a file in full and counted there: **52 ok / 2 FAIL, exit 1**. Both disagreeing readings are reported
   above rather than only the survivor.

---

## 9. TREE-WIDE, AND WHAT IS OWED NEXT

Measured in an `rsync -a` copy, because the tree-wide gate run is an exam-applying target that commits to
`main` (`H-b39-5`).

**52 ok / 2 FAIL.** The two FAILs are `gates/antipattern` — the permanent A03 governance-precedes-consumer
ledger, **=14 symbols, unchanged, not to be greened** — and `gates/known-set`, which is `G-KS-b` and `G-KS-c`
red on findings that are not yet fixed. **Delta against b40's `53 ok / 1 FAIL` is `−1 ok / +1 FAIL` and the
moved unit is `known-set`**: `G-KS-a` is green and certified, and the unit's directory now also holds two
gates for two open rows.

**`G-KS-b` AND `G-KS-c` ARE RUNTIME-RED IN A PACKAGE THAT COMPILES, AND THAT IS THE WHOLE REASON THIS
ROUND COULD ACCEPT ANYTHING.** r39's law is that a **compile**-red in a shared gate package retroactively
decertifies its neighbours; a runtime red does not, because the runner baselines per `-run` pattern.
`G-KS-a`'s six mutants each measured GREEN before their mutation with both new gates present and failing.
**No mutants are written for `G-KS-b` or `G-KS-c` and none may be** — a mutant cannot be written against a red
gate (`H-r38-4`), so they will show as `MISSING` in the tree-wide coverage set until the builder lands their
fixes. **That `+2 MISSING` is deliberate and must not be discharged.**

**Per-unit rot and coverage, over a committed tree, verbatim:**

```
$ sh scripts/mutants.sh --verify-applies gates/known-set
all 6 recorded mutant(s) in gates/known-set still apply          EXIT=0   (not 4 — the tree was restored)

$ sh scripts/mutants.sh --verify-coverage gates/known-set
all 6 recorded mutant(s) in gates/known-set still apply
MISSING mutants for: TestG_KS_b_… TestG_KS_c_…
```

**That `MISSING` line is the correct state and discharging it would be the defect**, not the fix.

**Owed, in order:**

- **The builder's lane: `24GROUND-P5` (`G-KS-b`) and `24GROUND-P6` (`G-KS-c`).** Both are built against
  frozen signatures, both are satisfiable — `P5`'s proved here at 80 → 0 with every anti-vacuity leg holding,
  `P6`'s by two routes the contract now permits.
- **`24GROUND-P2` / `G1.3m` stays OPEN**, RED 3/9, untouched by this round. ⚠️ It needs
  `-tags 'gate livegate'`, **not `livegate` alone** — that looks like a compile-red and is not.
- **Reviewer lane after that: `H-r37-2`** — an exam-applying target must refuse to start when it is not the
  only writer. **b40 makes it five roles bitten.** I captured the full output of every exam-applying run this
  round rather than piping it through `tail`, which is the instrumentation loss that has destroyed this
  evidence twice; nothing overlapped, so I added no observation beyond that.
