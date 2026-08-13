# `gates/record-fault-named-acts` — EVERY ACT THE APPLIANCE NAMES MUST EARN ITS PLACE, AND AN ACT THE EXAM CANNOT DRIVE IS A RED

**Reviewer-authored at `r92` for `OPEN-FINDINGS.md` `24REC-P14` (MED · REVIEWER lane, *gate first; then
BUILDER*).** Authority: `docs/00` §3 (*"the system reports its own truth"*), `docs/00` §5 (**the box has no
terminal, ever** — the sentence the appliance prints is the whole of what an operator has to act on), and
`RULING-H1-SCOPE-2026-08-10` clause **(b)**: every state this unit reaches is reached by **one `UPDATE` on a
quiescent file** — no DDL, no key, no adversary model.

This file does not restate `docs/`. It fixes what the arms may and may not assume.

---

## §1 THE PROPERTY

> **EVERY ACT THE APPLIANCE NAMES AS A WAY OUT OF A STATE IT HAS PUBLISHED MUST BE SHOWN — BY EXECUTION —
> TO EARN ITS PLACE IN THE INSTRUCTION. AN ACT EARNS ITS PLACE IF IT RETRACTS THE STATE ON ITS OWN, OR IF
> THE REST OF THE INSTRUCTION DOES NOT RETRACT THE STATE WITHOUT IT. AN ACT THAT IS NEITHER MUST NOT BE
> NAMED.**
>
> **AND: AN ACT THE EXAM CANNOT DRIVE IS A RED, NOT A SKIP.** *Undrivable* is a fact about the
> **instrument**. It must never be recorded as a fact about the **act**, and it must never read as a pass.

⭐⭐ **THIS UNIT EXISTS BECAUSE `gates/record-fault-retraction` §1 STATES A CONJUNCTION AND ITS ARMS GRADE ONE
CONJUNCT.** That §1 reads *"**every** act the appliance names … must be an act that actually retracts that
state — and … it must name **at least one** that does and that does not destroy the mission."* `G-RTR-b`
grades the second half: it performs the acts it can drive that do not destroy the mission and requires the
surface to serve. The **first** half — *every* — is graded by nothing, and `CONTRACT.md` §8.1 there says so in
as many words about the act it excludes: *"this unit … does not credit it either way."* **The excluded member
is the destructive one.** (`REVIEW-r90`'s law, recurring one unit later: the arc's law is a conjunction and
every arm grades one conjunct.)

**MEASURED, END TO END, THROUGH THE SHIPPED BINARY** (prover pass 121,
`AUDIT-FINDINGS-2026-08-11-PROVER121`): `re-provision the mission` is named at **both** channels as the way
back, and it retracts nothing on **either** member of the fault set. On a record that cannot be read,
`POST /v1/provision/ingest` answers **500** (`carry record: read source anchor: … not an integer`) and the
surface stays 503 — *the remedy is conditioned on exactly the state that makes it impossible.* On a record
that reads and disagrees, the ingest answers **200 `{"ingested":true}`**, the swap **commits**, the mission's
corpus is **replaced**, and the surface is **still 503** — because `carryRecord` carries the record
**verbatim**, so the reopen reproduces the exact state the fault was published for. **A corpus re-provision
cannot clear a record fault by construction.**

The property is quantified over a **PRODUCT OF THREE**:

| axis | domain | how it is obtained |
|---|---|---|
| **MEMBER** | the states the appliance publishes this fault for | two, each manufactured by ONE `UPDATE` on the quiescent file, chosen so the DETECTOR'S OWN SENTENCE differs between them. ⚠️ a SAMPLE — §8.1 |
| **CHANNEL** | where the appliance names a remedy | the 503 body an authenticated client receives, and `.run/scd.log`. Inherited, with its dependency recorded — §8.4 |
| **ACT** | what that channel told the operator to do | read from **what the appliance said at runtime**, never grepped from source (§4) |

and the **VERDICT for each cell is EXECUTED**: the act is performed against a real daemon over a real store
and the surface is re-read.

---

## §2 WHAT IS BEING GRADED, AND WHAT IS DELIBERATELY NOT

**GRADED: whether each named act does anything for the operator who performs it.**

**NOT GRADED: the RADIUS or the LATCH — `24REC-Q1`, the operator's question.** No arm here asks which surfaces
are refused, how many, or for how long. A fix that leaves the latch exactly where it is and corrects the
instruction takes both arms green. The separation is mechanical: the arms read the STATUS CODE of one surface
before and after an act, and the act vocabulary contains no word about scope.

**NOT GRADED: WHETHER AN OPERATOR CAN PERFORM `restore the record` AT ALL.** 🚨 **THIS UNIT INHERITS
`24REC-P15`'S DEFECT AND DOES NOT REPAIR IT.** Like `gates/record-fault-retraction`, this unit performs the
restore by writing back a cell **it measured before it did the damage**, and no operator has that measurement.
So a green here means *the instruction is honest about what each named act does* — it does **not** mean an
operator can carry the instruction out. `24REC-P15` is that property, it is a separate row, it is gate-first,
and it is next. **A round that reads this unit's green as "the operator has a route" is reading it wrong**,
and this paragraph is here so that reading has to argue with something.

**NOT GRADED: the FINDING clause.** `gates/record-fault-readers` §4 owns it, and its vocabulary excludes every
remedy word on purpose. Three units now partition one sentence — finding (`record-fault-readers`), the
existence of a working route (`record-fault-retraction`), and the honesty of every named act (here) — and
none may drift into another's clause.

---

## §3 THE GROUND TRUTH IS THIS PACKAGE'S OWN CONSTRUCTION

Inherited from `gates/record-fault-truth` §3 and `gates/record-fault-retraction` §3, and it is the rule that
keeps the oracle from being exempt from the rule it enforces: **which state the appliance is in is decided by
what this package did to the store FILE**, never by asking a product function afterwards.

- **the CAUSE** — a record seeded through the product's own writer, asserted to attest **before** anything is
  done to it, then damaged by one raw `UPDATE` from a second connection with the box stopped. The cell's
  pre-damage value and type are captured **before** the damage.
- **the REPAIR IS PROVED BY THE APPLIANCE, NOT BY THIS PACKAGE'S OPINION OF IT.** `G-NAM-b` requires the
  maximal non-destructive instruction to serve 200 at **every** member. Without that cell, every red in
  `G-NAM-a` would be indistinguishable from an appliance that refuses whatever anyone does.
- **AN ACT REFUSED BY THE APPLIANCE'S OWN DOOR IS A MEASUREMENT, NOT A CEILING.** When
  `POST /v1/provision/ingest` answers 500 in the very state the sentence names it for, the exam drove the act
  and the **product** declined it. That is a fact about the act and it is reported as one. It is distinguished
  mechanically from *the exam cannot drive it* by §6's CONTROL, which is the whole reason that control exists.

---

## §4 THE ACT VOCABULARY, AND WHY ITS SAFETY DIRECTION IS THE OPPOSITE OF THE NEIGHBOUR'S

🚨 **A GREP CANNOT TELL CODE FROM PROSE** (`24SPILL-P43`; this file's own quotations are the standing proof).
So **no arm here greps source for prose.** The named acts are read from what the appliance said to an operator
at runtime, on the wire and in the log.

| act | phrases (lower-cased, substring) | destroys the mission |
|---|---|---|
| **restore the record** | `restore` | no |
| **restart the appliance** | `restart`, `reboot`, `power-cycle`, `power cycle` | no |
| **re-provision the mission** | `re-provision`, `reprovision`, `provision the mission` | **yes** |

⭐ **THERE IS NO `drivable` COLUMN, AND ITS ABSENCE IS THE POINT.** `gates/record-fault-retraction`'s table
carries one, and the whole of `24REC-P14` is that a `false` in it read as a pass for the act it excluded. Here
an act the arm does not know how to perform is a **fatal INCONCLUSIVE** naming the exam as the thing at fault.

⚠️ **RE-DERIVED, NOT INHERITED: OVER-MATCHING IS THE SAFE DIRECTION *HERE*, AND IT IS NOT NEXT DOOR.**
`REVIEW-r91` §4 / `record-fault-retraction` §8.5 measured that unit's *"over-matching is safe"* argument to be
**false** under its whole-instruction rule — a spurious act joins the performed SEQUENCE, and a longer
sequence retracts more, so a false positive greens it. **That argument is about a DECISION RULE, not about a
vocabulary, and this unit's rule is different, so it is re-derived from scratch:**

- this rule is **per act**. A spurious act in `named` must then itself be shown to be sufficient or necessary
  — the arm demands **more**, never less. (Checked against the current text: a stray `restart` from an
  unrelated boot line is NECESSARY, so it passes and changes no verdict; a stray `restore` likewise.)
- a **MISSED** act is the unsafe direction here, because the property is a universal over the named set and an
  act the vocabulary does not know is simply not quantified over. **That hole is real and it is recorded as
  §8.2, not argued away.**

**A CHANNEL THAT NAMES NO ACT AT ALL FAILS** (`G-NAM-b`). Without that, the universal in §1 is satisfied by
**deleting the remedy clause** — `114`'s law, and `record-fault-readers` §8.5 is the measured instance of it in
this arc. **Here silence is a failure, so there is no gradient toward saying less.**

---

## §5 REFUSED GREENS

Named so a later round argues with the reason instead of rediscovering it.

1. **Deleting the `re-provision` clause and stopping there, on a box where nothing else works.** Refused by
   `G-NAM-b`, which is quantified over **every member** and requires the remaining instruction to retract at
   each. ⚠️ **But note what is NOT refused:** *ceasing to name an act that earns nothing* is an admissible
   discharge of `24REC-P14` — the row offers it — and this unit does not pick between the row's two
   discharges. It only refuses ending with an instruction that no longer works.
2. **Marking the act undrivable and recording a ceiling.** That is the defect (§1, §4).
3. ⭐ **CREDITING AN ACT BECAUSE IT IS *"PIVOTAL FOR SOME SUBSET"*.** The obvious generalisation of §1 —
   *∃ a subset `S` of the named acts with `S` ⇒ refused and `S ∪ {a}` ⇒ served* — was drafted and **refused,
   because it greens the finding.** `[restore the record, then re-provision the mission]` **does** retract:
   the restore removes the cause, the ingest's swap seam re-runs `attestRecord`, and the surface serves. So
   the subset rule credits `re-provision` through a route that begins with the act `24REC-P15` measured to
   have no means at all. The rule in §1 is deliberately the narrower one: **sufficient on its own, or
   necessary to the instruction as a whole.**
4. **Grading the sentence pair by grepping source.** §4.
5. **Rewording `recordBacked` alone.** The property is the QUANTIFIER, not the site: `publishRecordFault`
   carries the same clause on the operator's other channel and both are driven. This arc has fixed a sentence
   at the site in front of it five times.
6. **Making the fault clear itself on a re-read.** `24REC-Q1`'s radius, the operator's, and
   `record-fault-retraction` §5.3 refuses it on two independent grounds. Nothing here rewards it.

---

## §6 WHAT IS FROZEN, AND THE ONE CONTROL THE ENVIRONMENT FORCES

The arms may assume:

- `cmd/scd` is `package main` and cannot be imported. Every behavioural claim is measured **through the
  shipped binary** (`go build ./cmd/scd`, real daemon, real HTTP, real token) — no `-tags gate`, which swaps
  product behaviour.
- both members are reachable at a **cold boot** over a quiescent file, so no live tamper and no race is needed
  (`REVIEW-r85`: a green from a timing-dependent arm is a green about the timing).
- `record_anchor` carries **no append-only trigger**, so the damage and its repair are one `UPDATE` each.
- `.run/address` and `.run/token` are rewritten on every boot, so a restart is *kill, start, re-read both*.
- `POST /v1/provision/ingest` is armed by `-provision-staging-dir` and shells out to the **separate**
  ingestion program, which embeds through the resident model. **Every box in this unit is booted with the
  staging dir armed**, so no measurement here differs from another by its flags.

🚨 **THE CONTROL THAT MAKES A RED ABOUT THE ACT AND NOT ABOUT THE BOX.** `re-provision` is driven through a
door that depends on a resident embedder. So before any member is judged, the arm drives **one ingest on an
UNDAMAGED box** and requires **200**. If that fails, the arm is **INCONCLUSIVE — red — naming the
environment**, and it says in as many words that this is not a verdict about the act. Without that cell, an
absent embedder would read as *"the appliance's own door refused the remedy"*, which is a true sentence about
a different world. ⚠️ **AND IT IS RED, NOT SKIPPED** — §8.5.

The arms may **not** assume: which words the fixed sentence uses, which surfaces are refused or for how long,
that the two members are all the members there are (§8.1), or that `restore the record` is an act an operator
can perform (§2 — that is `24REC-P15`).

---

## §7 THE TWO ARMS

**`G-NAM-a` — EVERY NAMED ACT MUST EARN ITS PLACE.** For each member, for each channel, for each act that
channel names, on a **fresh box** each time:

1. **ALONE** — reach the member's state, perform only that act, re-read the surface (polled).
2. **WITHOUT** — reach the member's state, perform every **other** named non-destructive act in table order,
   re-read the surface (polled).

The act passes if **ALONE serves**, or if **WITHOUT still refuses**. It fails if ALONE refuses *and* WITHOUT
serves: the appliance named an act that does nothing on its own and that the rest of the instruction does not
need. Sequences are memoised per member, so the four distinct sequences are measured once each and the channel
axis costs nothing.

⚠️ **A DESTRUCTIVE ACT IS NEVER PLACED IN A `WITHOUT` SEQUENCE**, and that is load-bearing rather than
squeamish: it is what makes `[restore, re-provision]` unreachable as a credited route (§5.3). It **is** driven
ALONE, on a fixture box, which is the only way to ask whether it is the way back it claims to be.

**`G-NAM-b` — AT EVERY MEMBER, THE WHOLE NON-DESTRUCTIVE INSTRUCTION MUST STILL WORK.** The control, the
anti-vacuity half, and a genuine extension of the neighbour: `G-RTR-b` drives this at **one** member (the
unreadable record). Here it is asked at every member in the table, on the grounds that a set the
neighbour's §1 quantifies over is exactly what `24REC-P14` found ungraded. A channel that names **no** act
fails. A member whose instruction, carried out in full, leaves the surface refusing fails.

**Both arms drive the same fixture and the same surface, and they fail for opposite reasons** — `G-NAM-a` when
the instruction says too much, `G-NAM-b` when it says too little or says nothing that works. Neither can be
passed by the move that passes the other.

---

## §8 RECEPTACLE — findings against this unit

**Asked of the arms at authoring: *what would a defect look like that this cannot see?***

### §8.1 THE MEMBER AXIS IS A SAMPLE OF TWO, AND BOTH DAMAGE THE SAME CELL
The two members are `count = 'not-a-number'` (the record cannot be read — `24REC-P11`'s third state) and
`count = <a different integer>` (the record reads and disagrees). They are chosen because the **detector's own
sentence differs** between them, which the arm asserts rather than assumes — but they are two damages to **one
cell of one table**, not a census. `gates/record-fault-truth`'s harness carries a five-member RECORD axis
(tail truncation, a deleted middle row, an edited row, a removed anchor, a rewritten anchor MAC) and this unit
does not drive it. **What a wider axis could show that this cannot:** an act that retracts at both members here
and at neither of those. The ceiling is stated; the two members are the two `24REC-P14` measured, and they are
the two that behave *differently at the door*.

### §8.2 ⚠️ AN ACT NAMED IN WORDS THE VOCABULARY DOES NOT KNOW IS NOT QUANTIFIED OVER — AND THAT IS THIS RULE'S UNSAFE DIRECTION
§4 re-derives that over-matching is safe under a per-act rule. **The converse is the hole.** A fix that names
a fourth act — *"run the recovery tool"*, *"reseat the mission"* — in words no phrase set matches is invisible
to `G-NAM-a`, and `G-NAM-b` stays green as long as the acts it does know still work. **So this unit cannot see
a newly-named useless act.** It is the mirror image of the neighbour's §8.5 and it is not repairable by the
same reviewer move that would repair that one: keying on the sentence's own words is `r89`'s law (a mutant
anchored on a sentence rots when the sentence is edited), and having the product mark its own operator-facing
lines is product code. **The honest partial defence is `gates/record-fault-retraction` `G-RTR-a`'s census** —
a new act that reaches a **clearing seam** reds there and has to be named — but an act that reaches **no** seam
(which is precisely the defect class this unit is about) is invisible to that census too. **Recorded as owned
by nobody.**

### §8.3 THE ARM DEMANDS A MINIMAL INSTRUCTION, WHICH IS STRONGER THAN DEMANDING A TRUE ONE
An act that is named, harmless, and simply redundant — *"restore the record, then restart, then restart
again"* — reds `G-NAM-a`. That is a real cost and it is accepted for a stated reason: on a box with **no
terminal**, this sentence is the operator's only page, and an act named on it is an act they will attempt.
`24REC-P15` is the measured demonstration that a named act nobody can perform is not harmless — it steers the
operator away from the one thing that would have worked. ⚠️ **BUT THE COST IS REAL**, and a future round that
finds this arm refusing a cautious, honest instruction should argue with this paragraph rather than widen the
arm quietly.

### §8.4 THE CHANNEL AXIS IS BORROWED, AND THE DEPENDENCY IS RECORDED
Two channels are driven. The reason to believe they are all of them is
`gates/record-fault-readers` `G-RFR-a`'s census over the functions in `cmd/scd` that read `recordFault` and
compose text. ⭐ **A CLAIM MADE TRUE BY DELEGATING TO A NEIGHBOUR ACQUIRES A DEPENDENCY NO ARM RECORDS**
(`b90`'s law) — so: **if `G-RFR-a` is weakened or retired, this unit's channel axis silently becomes a
hand-list**, and nothing in the tree will say so.

### §8.5 🚨 THE TREE ALREADY CONTAINS THE DEFECT THIS UNIT REFUSES, ON THIS EXACT ACT
`gates/provision-reopen/g_reopen_store_sealed_test.go:189` reads
`t.Skipf("G-REOPEN-c: ingest returned %d (needs Ollama + nomic embedder); cannot exercise the reopen", code)`.
**An exam that cannot drive an act reporting nothing at all** — the same shape as `record-fault-retraction`
§8.1's `drivable: false`, one step further along, because a skip does not even leave a row to read. That unit
is frozen and accepted and this reviewer does not touch it; it is recorded here and in `REVIEW-r92` because
**the class is what matters and the tree contains at least two instances.** This unit's §6 CONTROL is the
alternative shape: the same environmental fact, converted into a RED that names the environment.

### §8.6 A GREEN HERE SAYS NOTHING ABOUT AN OPERATOR
Restated from §2 because it is the single most likely misreading: `restore the record` is performed by this
package writing back a value it captured before the damage. **That is `24REC-P15`'s finding verbatim** — the
arm supplies the means for the act it is grading. This unit is not the place it is repaired, and its green must
never be quoted as *"the operator has a route back."*

### §8.7 THE ORDER OF ACTS IN A `WITHOUT` SEQUENCE IS THE TABLE'S, NOT THE APPLIANCE'S
The acts are performed least-invasive-first, in table order, not in the order the appliance printed them.
An instruction whose acts only work in the order it states them would pass here and mislead an operator who
followed it literally. Ordering, prominence and the reader's likely first move are not graded by any
instrument this reviewer can defend, and that is inherited unchanged from `record-fault-retraction` §8.3.
