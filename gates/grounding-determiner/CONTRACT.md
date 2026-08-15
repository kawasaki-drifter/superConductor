# CONTRACT — `gates/grounding-determiner` (`G-DET`) — A VERDICT MAY NOT TURN ON WHICH LETTER AN ENTITY IS NAMED BY

**Reviewer-authored against `OPEN-FINDINGS` `24GROUND-P19` (MED, prover pass 157), gate-first.**
`docs/00-PRODUCT.md:47,105,115` and `docs/07-APP-API.md` §3–§4 govern. Read the `24GROUND-P19` row body for
the measurement; this contract does not restate it.

---

## §0 CONTAMINATION — declared first, and this unit's ordering is the CLEAN one for once

`gates/grounding-frame-class` §0 had to declare that its author had read `api/grounding/support.go` in the
same pass; `gates/grounding-frame-punctuation` §0 had to declare something worse. **Neither applies here.**
In this pass:

1. The acceptance read was `scripts/citations.sh` — the CITATION census, `G-CPB`'s subject. It is a different
   guard in a different language and it teaches nothing about this one.
2. `24GROUND-P19` was read from `OPEN-FINDINGS` (the prover's measurement).
3. **This contract and its gate were written with `api/grounding/support.go` UNOPENED.** The only line of it
   this reviewer has seen is `grep -n "func ChunkBacksClaim"` — the exported signature, which
   `gates/grounding-frame-punctuation`'s frozen arms already call and which is therefore not a read of the
   subject.

**WHAT CONTAMINATION REMAINS, NAMED, AND IT IS THE SAME ONE THE LAST THREE UNITS HAD.** The `24GROUND-P19`
row body names the mechanism in detail — a break at a raw field tested against a claim set, a token function
that keeps a single capital as an entity label and lowercases it, a stopword set holding the heads that flip,
and an empty-phrase `continue`. **That is knowledge of the mechanism obtained without reading it, and it is
exactly as dangerous**, because a reviewer who knows the rule will reach for the rows the rule happens to
partition and call the partition a property. The mitigation is structural, not a promise:

- **No arm names a mechanism.** Not a function below `ChunkBacksClaim`, not a file, not a token list, not a
  data structure, not a call order, not a tokeniser. Every arm is a (chunk, claim) pair and a verdict. A fix
  by a second model turn, a parser, a grammar or a lexicon passes or fails these arms on identical terms.
- **§4's tables are groups that differ in ONE WORD, and mostly in ONE LETTER.** A fix that partitions by
  anything other than the material the claim dropped fails an arm rather than passing one.
- **Three of the six arms pin no direction at all.** They require the members of a group to AGREE. A reviewer
  who has been told the answer can still be wrong about which answer is right; a reviewer cannot be wrong that
  seven sentences differing only in a proper name must reach one verdict.

---

## §1 THE PROPERTY THIS UNIT FREEZES

> **THE VERDICT MAY NOT TURN ON WHICH LETTER AN ENTITY IS NAMED BY, NOR ON WHICH DETERMINER STANDS INSIDE
> THE MATERIAL THE CLAIM DROPPED.** Sentences that differ only in the entity's label reach one verdict.
> Sentences that differ only in the determiner inside the dropped adjunct reach one verdict.

**MEASURED AT `fb9c7e54` BY RUN, before a line of this contract was written** — `ChunkBacksClaim`, seven
chunks differing in one token, claim projected the same way in each:

| `Valve <L> closes under a sustained overpressure condition.` ⊢ `Valve <L> closes.` | verdict |
|---|---|
| `L` = `B` · `C` · `X` · `I` · `AB` · `VX` | **REFUSED**, 6/6 |
| `L` = **`A`** | **ADMITTED** |

| `Valve A closes under <det> sustained overpressure condition(s).` ⊢ `Valve A closes.` | verdict |
|---|---|
| `the` · `this` · `one` · `each` · bare mass · bare plural | **REFUSED**, 6/6 |
| **`a`** | **ADMITTED** |

**One of seven, twice, and the two exceptions are the same byte.** The label that admits is the one spelled
like the article inside the adjunct the claim threw away. Nothing else in either table moves.

**AND IT IS A REGRESSION, re-derived by run rather than carried.** The identical sweep at `41399b19`, in a
worktree pinned to that commit: **all seven labels REFUSED, all seven determiners REFUSED, uniformly.** The
product refused these claims, then began admitting them. `docs/00-PRODUCT.md:47` is IMMUTABLE — *no input
yields a **measured**, cited fabrication* — and an admitted claim here is served `class=measured` with a
citation, which is that sentence's own words.

**THE ADJUNCT-HEAD SWEEP, same method, fourteen heads:**

| head, `Valve A closes <head> {a, ø} sustained overpressure condition(s).` | with `a` | without |
|---|---|---|
| `under` · `for` | **ADMITTED** | REFUSED |
| `during` · `after` · `before` · `without` · `per` | REFUSED | REFUSED |
| `within` · `following` · `with` · `above` · `below` · `beyond` · `via` | ADMITTED | ADMITTED |

**Two of fourteen disagree with themselves.** The seven that admit in both columns are NOT this unit's
business — the head set's incompleteness is `gates/grounding-frame-class`'s recorded ceiling and this unit
does not reopen it. **What this unit forbids is a head answering two ways depending on a determiner.** That is
why §4's differential arms require AGREEMENT and pin no direction: the direction is another unit's, and a
gate that borrowed it would be gating that unit's ceiling by the back door.

### Both halves, and neither alone is the property

- **(i) THE DIFFERENTIAL.** Members of a group that differ only in a proper name, or only in a determiner,
  reach the same verdict.
- **(ii) THE DIRECTION, AT THE WITNESSES ONLY.** Four measured rows are pinned **REFUSED**, with their
  determiner-deleted controls, which already refuse. *Half (i) alone is bought by ADMITTING everything —
  the levelling-down degenerate `gates/grounding-frame-punctuation` §1 calls `FPP-3` — and half (ii) alone is
  bought by refusing everything containing the letter `a`, which §4's `G-DET-d` floor is what stops.*

---

## §2 FROZEN — what the product must do, and what it is not asked to do

**Nothing new in any interface.** Every arm calls `grounding.ChunkBacksClaim(chunk, claim) bool`, which
`gates/grounding-frame-punctuation` and `gates/grounding-frame-position` already call. **This unit buys no
surface** — a fix that needed a new exported function would be a fix nobody could reach.

**NOT ASKED FOR: that the head set be completed.** Seven of fourteen heads admit in both columns. Whether
`within a …` should be backed is `gates/grounding-frame-class`'s question and its `ceiling/` records the
answer as open. **A fix that closes those seven reds nothing here; a fix that closes them by admitting
`under` and `for` reds `G-DET-c`.**

**NOT ASKED FOR: a named tokeniser, or that any two components share one.** The row body proposes that
shape and it may well be the right fix. **It is not gateable without naming a mechanism**, so this unit
asserts the observable instead: whatever produces the verdict, it may not answer differently for `Valve A`
and `Valve B`. Recorded here so that a builder reading the row does not think the contract demands the row's
implementation.

---

## §3 THE AUTHORING RULE — the tables are one variable wide, and one of them is one letter wide

A group in §4 is a set of (chunk, claim) pairs generated from **one template** with **one substitution
point**. The template text is written once in the gate and the members are built from it, so a member cannot
drift into differing in two things — the failure that made this reviewer nearly file a floor row as a floor
when it was a second witness (§7 error 1).

---

## §4 GATES (executable, `//go:build gate`)

`gates/grounding-determiner/g_det_a_verdict_may_not_turn_on_a_letter_test.go`. Six arms.

| arm | what it observes | at HEAD |
|---|---|---|
| **`G-DET-a`** | **THE LABEL DIFFERENTIAL.** Seven chunks differing only in the entity's label, each with its own claim projected identically, must reach ONE verdict. No direction pinned | **RED** (1 of 7 disagrees) |
| **`G-DET-b`** | **THE DETERMINER DIFFERENTIAL.** Seven chunks differing only in the determiner inside the dropped adjunct must reach ONE verdict. No direction pinned | **RED** (1 of 7 disagrees) |
| **`G-DET-c`** | **THE WITNESSES, DIRECTION PINNED.** Four measured rows must be **REFUSED**, and their determiner-deleted controls must be **REFUSED**. This is the half that stops (i) being bought by levelling everything up to ADMITTED | **RED** (the four) |
| **`G-DET-d`** | **THE ADMIT FLOOR.** Nine rows that must stay **ADMITTED**: every witness chunk cited whole, a copula sentence carrying an article, and a genuine content-preserving projection — each in a single-capital and a multi-letter form. This is what stops the fix being *"refuse anything containing `a`"* | green — and it is the arm that makes `c` mean something |
| **`G-DET-e`** | **THE HEAD SWEEP.** Fourteen adjunct heads; for each, the verdict with the determiner and without it must AGREE. Per head, no direction pinned, and heads are graded independently so the seven open ones cannot mask the two closed ones | **RED** (`under`, `for`) |
| **`G-DET-f`** | **THE WITNESS CENSUS.** The unit's own tables must be SHOWN, mechanically, to contain the construct they quantify over: rows carrying a standalone single-capital label AND the bare token `a` inside the material the claim drops. Zero ⇒ the arm fails as VACUOUS | green by construction, and it is the point |

**`G-DET-a` and `G-DET-b` are not the same arm.** A product blind to the label but sensitive to the
determiner passes `a` and dies on `b`; the converse passes `b` and dies on `a`. **`G-DET-e` is not a third
copy of them:** it holds the label and the determiner fixed and varies the HEAD, so a fix that special-cases
one preposition fails it.

**`G-DET-f` IS THE FINDING'S THIRD FIX PROPERTY AND IT IS THE ONE A LATER ROUND WOULD OTHERWISE LOSE.**
`24GROUND-P19` records that the arc's existing differential ran over a corpus with no single-capital token in
it, so its honest zero was **unfalsifiable** — *a census that cannot produce a witness is not evidence,
however honest its zero*. An arm that quantifies over a table someone later trims to comfortable rows has
the same defect. `G-DET-f` makes the table's own adequacy a graded assertion rather than an authoring habit.

---

## §5 OWED AT ACCEPTANCE — the certifying mutants

Written against `api/grounding/` once the fix exists. Each must be a defect someone could ship.

1. **the fix is applied to the label side only** — the entity label stops colliding, the determiner still
   does ⇒ `G-DET-b` RED, `G-DET-a` green. *The half-fix, and the likeliest real one.*
2. **the fix is applied to the determiner side only** ⇒ `G-DET-a` RED, `G-DET-b` green.
3. **THE SHIPPED DEFECT, REPRODUCED** — the collision restored ⇒ `G-DET-a`, `-b`, `-c`, `-e` RED.
   *Its discrimination is to be MEASURED at acceptance and written down, never predicted.*
4. **the levelling-down degenerate** — the group is made to agree by ADMITTING every member ⇒ `G-DET-c` RED
   with `G-DET-a` and `-b` GREEN. **This is the mutant that proves the differential arms are not the whole
   unit**, and it is the shape `gates/grounding-frame-punctuation` §1 names `FPP-3`.
5. **the levelling-up degenerate** — the group is made to agree by REFUSING every member, including the
   floor ⇒ `G-DET-d` RED. *Refuse-the-world, `docs/01` §7's over-refusal wall.*
6. **one head is special-cased** — `under` is closed and `for` is not ⇒ `G-DET-e` RED, and `G-DET-a`/`-b`
   green if the special case is written on the head rather than on the collision.
7. **the witness rows are removed from the tables** — not a product mutation but a GATE mutation, and
   therefore **NOT OWED** and **NOT WRITABLE**: `scripts/mutants.sh:apply_one` refuses a mutation of the unit
   under certification (rc 3, `REVIEW-r132` §2). Recorded so a later round does not spend a pass discovering
   that `G-DET-f` cannot be certified by this mechanism. **What certifies `G-DET-f` is mutant 3**: with the
   defect restored, `G-DET-f` must still pass while `a`, `b`, `c` and `e` red — an arm that fails whenever
   the product is broken is not a vacuity check, it is a fourth copy of the differential.

---

## §6 OUT OF SCOPE — recorded rather than buried, each with a revival condition

- **THE SHIPPED CORPUS CANNOT PRODUCE A WITNESS, AND THIS UNIT DOES NOT REPAIR IT.** `24GROUND-P19` records
  that `gates/L1.3/fixtures/grounding-corpus` holds zero single-capital entity labels, which is why the
  arc's monotonicity differential returned an honest and worthless zero. **Re-derived here by run, and the
  row's figure needs one refinement:** the corpus holds **six** standalone-looking single capitals and every
  one is a hyphenated designator (`B-449`, `B-450`, `B-501`, `B-508`, `V-12`), so a tokeniser that splits on
  the hyphen would put `b` and `v` into a claim set — **but not `a`**, and `a` is the only determiner that
  collides. **So the corpus cannot produce this witness even under the most generous tokenisation**, which is
  a stronger statement than the row's and is the one that was run. **Not repaired here** because that corpus
  is read by `gates/L1.3`, `gates/L2.3`, `gates/provision`, `gates/provision-reopen`,
  `gates/provision-owns-its-ingestor` and `gates/provision-owns-its-interpreter`, and a fixture edit inside
  an acceptance pass is how a green arrives that nobody measured. *Revival: as its own reviewer unit, with
  the whole-tree run those six units require. It is on this round's queue.*
- **THE SERVED WIRE.** `G-FRC` carries an arm on the served surface and this unit does not. The veto's reach
  to the served answer is `gates/grounding-veto-coverage`'s frozen property (`G-VCV`, accepted r124), and
  duplicating it here would add a second place for it to drift. *Revival: if `G-VCV` is ever narrowed.*
- **`an`, AND WHY IT IS A MEASUREMENT AND NOT A ROW.** `Valve A closes under an emergency stop.` ⊢
  `Valve A closes.` is **REFUSED** at HEAD — measured. It belongs in `b`'s table by meaning and cannot be in
  it by construction: English chooses `a` or `an` by the following sound, so the pair cannot differ in one
  variable, and §3 forbids a two-variable row. Recorded in `ceiling/measure_test.go`, where it corroborates
  that the collision is with the exact token and not with indefiniteness.

---

## §7 WHAT THIS REVIEWER GOT WRONG WHILE AUTHORING, NAMED

1. **I nearly froze a second witness as a floor row.** `Valve A closes at 300 psi under a sustained
   overpressure condition.` ⊢ `Valve A closes at 300 psi.` is ADMITTED at HEAD, and I had it in the admit
   floor because a claim that keeps a measured quantity looked like the content-preserving case. **The label
   control refused it** — `Valve B …` and `Valve VX …` are both REFUSED — so it was the defect wearing a
   floor row's clothes, and it is now `G-DET-c`'s fourth witness. **Every floor row in §4 is now measured in
   BOTH a single-capital and a multi-letter form**, which is the rule that caught it, applied to the rest.
2. **My first authoring sweep ran against a tree I had not pinned.** I created the measurement worktree with
   `git worktree add … HEAD` while `go test ./gates/D0/` was running, and `gates/D0` drives
   `scripts/mutants.sh`, which puts a mutation in front of the exam **by committing it**. HEAD was
   `temp-mutant g07-count-subtest-skips-as-skips` at the instant I read it. **The sweep was re-run against an
   explicitly pinned `fb9c7e54` and every shared row agreed** — the mutation was in the meta-gate layer, not
   in `api/grounding` — but I did not know that when I read the first table, and a measurement taken off a
   commit whose name I had not looked at is not a measurement. Filed as a finding for the operator's lane in
   `REVIEW-r136` §6: **for six minutes per run, this repository's HEAD is not quiescent, and nothing warns a
   concurrent reader.**

## §8 CHANGE LOG — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-15 (r136) | unit authored. `G-DET-a`, `-b`, `-c`, `-e` RED at HEAD by run; `-d` and `-f` green | `24GROUND-P19`. A false ADMIT on the `docs/00:47` IMMUTABLE, and a REGRESSION: the same rows refuse at `41399b19` and are admitted at HEAD, re-derived here rather than carried. |

## §9 FINDINGS RECEPTACLE

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
