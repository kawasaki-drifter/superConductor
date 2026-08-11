# `gates/record-fault-retraction` — AN ACT THE APPLIANCE NAMES AS A REMEDY MUST BE AN ACT THAT ENDS THE STATE

**Reviewer-authored at `r90` for `OPEN-FINDINGS.md` `24REC-P13` (MED · REVIEWER lane, *gate first; then
BUILDER*).** Authority: `docs/00` §3 (*"the system reports its own truth"*), `docs/00` §5 (**the box has no
terminal, ever** — the sentence under test is the whole of what an operator has to act on), and
`RULING-H1-SCOPE-2026-08-10` clause **(b)**: the state this unit is about was reached with **one `UPDATE` on a
quiescent file, no DDL, no key and no adversary model**.

This file does not restate `docs/`. It fixes what the arms may and may not assume.

---

## §1 THE PROPERTY

> **EVERY ACT THE APPLIANCE NAMES AS A REMEDY FOR A STATE IT HAS PUBLISHED MUST BE AN ACT THAT ACTUALLY
> RETRACTS THAT STATE — AND AT EVERY CHANNEL WHERE IT NAMES ONE, IT MUST NAME AT LEAST ONE THAT DOES AND
> THAT DOES NOT DESTROY THE MISSION.**

⭐⭐ **THE `24REC` ARC HAS GRADED DETECTION, PUBLICATION AND WORDING, AND HAS NEVER ONCE GRADED RETRACTION.**
`24REC-P5` asked whether a detector has a production caller; `24REC-P8`/`P10` whether both detectors publish;
`24REC-P11` whether the third state is published at all; `H-b88-1`/`24REC-P12` whether the sentence is true of
every member, at the publishers and then at the readers. Nine rounds on how a fault is **found, published and
worded**, and nothing on **how it ends**. `24REC-Q1` — the operator's own open question — asks what a fault
should **COST** (which surfaces, for how long). *Which act ends it* is not a cost question: it is a fact about
this binary, and it stays false whatever radius the operator picks.

**MEASURED, END TO END, THROUGH THE SHIPPED BINARY** (prover pass 120, `AUDIT-FINDINGS-2026-08-11-PROVER120`):
third state ⇒ 503; the operator performs the **first act the sentence names** (*"Restore the record"*) and the
record then reads and attests perfectly ⇒ **still 503, and still 503 three seconds later**; a plain **reboot**,
which the sentence does **not** name ⇒ **200**. `recordFault` is cleared in exactly one place — `attestRecord`
storing `nil` on `err == nil` — and `attestRecord` runs only where a store BECOMES the served store. **The
state is latched: nothing re-asks the question for the life of the process.** So of the two acts printed on
the only channel this box has, the one an operator can perform against a running appliance does not clear the
state, and the one that does clear it is **destructive against a mission with nothing wrong with it** — on
exactly the member whose own sentence says, two clauses earlier, that nothing was established either way.

The property is **quantified over a PRODUCT**, and the axis that matters is obtained from the code:

| axis | domain | how it is obtained |
|---|---|---|
| **ACT** | the acts that reach a writer which CLEARS `recordFault` | **DERIVED FROM THE WRITERS THAT CLEAR THE STATE** by `G-RTR-a` (`go/ast`: `recordFault.Store(nil)` → its enclosing function → that function's callers), never hand-listed (`24SPILL-P43`'s law) |
| **CHANNEL** | the places the appliance names a remedy to the operator | driven END TO END by `G-RTR-b`: the 503 body an authenticated client receives, and `.run/scd.log`. ⚠️ a SAMPLE — see §8.2 |
| **VERDICT** | for each act: does it retract? | **EXECUTED**, never read from a comment: the act is performed against a real daemon and the surface is re-read |

---

## §2 WHAT IS BEING GRADED, AND WHAT IS DELIBERATELY NOT

**GRADED: the CORRESPONDENCE between the acts named and the acts that work.** Nothing here decides which acts
*should* work, or what a fault should cost, or how long it should last.

**NOT GRADED: the RADIUS — `24REC-Q1`, the operator's question.** No arm here asks which surfaces are refused,
how many, or for how long. A fix that changes the blast radius is neither required nor rewarded; a fix that
leaves it exactly as it is can take both arms green. ⚠️ **THE SEPARATION IS MECHANICAL, NOT A PROMISE:** the
arms read the STATUS CODE of one surface before and after an act, and the vocabulary in §4 contains no word
about scope, so a reword that names a working act greens this unit with the radius untouched. That is the
intended outcome and it is how this unit avoids answering `24REC-Q1` by accident.

**NOT GRADED: the FINDING clause.** `gates/record-fault-readers` §4 owns it and its vocabulary is a closed
list of finding words with *every remedy word deliberately excluded*. The two units partition the same
sentence and neither may drift into the other's clause. **That partition is why this row could sit in the
open for a round with a green exam over it** — and it is recorded in that unit as `CONTRACT.md` §8.5's
neighbour, not repaired by widening either arm.

---

## §3 THE GROUND TRUTH IS THIS PACKAGE'S OWN CONSTRUCTION

**Which state the appliance is in is decided by WHAT THIS PACKAGE DID TO THE STORE FILE**, never by asking a
product function afterwards (inherited from `gates/record-fault-truth` §3: an oracle is exempt from the rule
it enforces).

- **the CAUSE** — a record seeded through the product's own writer and asserted healthy, then damaged by one
  raw `UPDATE` from a second connection with the box stopped, making a cell the reader must scan
  **unreadable** (`24REC-P11`'s third state). The cell's pre-damage value and type are **captured before the
  damage** and are what the repair writes back, so *"the cause is gone"* is this package's own arithmetic.
- **the REPAIR IS PROVED BY THE APPLIANCE ITSELF, NOT BY THIS PACKAGE'S OPINION OF IT.** After the cell is
  put back, one act (**restart**) is driven on its own box and the surface must serve **200**. That cell is
  not decoration: without it, *"still 503 after the restore"* is indistinguishable from *"the restore was not
  a repair"*, and the whole arm would be measuring the fixture. It is the reason no second
  `knowledge.Open`/`VerifyRecord` appears anywhere in this unit.

⚠️ **AN ACT IS JUDGED AGAINST A BOX WHOSE CAUSE HAS ALREADY BEEN REMOVED**, and that is deliberate: no act can
honestly retract a state whose cause is still present, and an arm that demanded otherwise would be demanding
that the appliance lie in the other direction. So the graded quantity is **what the act adds beyond removing
the cause** — and for *"restore the record"* the act **IS** the removal, which is exactly why its measurement
is the finding.

---

## §4 THE ACT VOCABULARY — A CLOSED LIST, AND WHY A MISS REDS RATHER THAN GREENS

🚨 **A GREP CANNOT TELL CODE FROM PROSE** (`24SPILL-P43`; and this file's own quotations are the standing
proof — `cmd/scd/main.go`'s comments contain *"the remedy it names is a DESTRUCTIVE act"* and every sentence
this unit is about). So **no arm here greps source for prose.** The named acts are read from **what the
appliance said to an operator at runtime**, on the wire and in the log.

Each act carries a phrase set. A phrase set is a claim about **a physical act**, not about a wording — which
is what makes it a defensible instrument here and not in `record-fault-readers` (§8.5 there): the acts are
enumerable, executable, and few.

| act | phrases (lower-cased, substring) | drivable here | destroys the mission |
|---|---|---|---|
| **restore the record** | `restore` | yes | no |
| **restart the appliance** | `restart`, `reboot`, `power-cycle`, `power cycle` | yes | no |
| **re-provision the mission** | `re-provision`, `reprovision`, `provision the mission` | **no** — §8.1 | **yes** |

**A PHRASE SET THAT MISSES IS FAIL-SAFE, AND THIS IS THE ONE DESIGN DECISION THE UNIT TURNS ON.** If a fix
names a working act in words no phrase set matches, the channel reads as *naming no act at all* — and
**naming no act is itself a failure** of §1's second clause. So the arm goes **RED**, not green: the reviewer
adds the phrase and re-runs. Compare the alternative shape, which this unit refuses: a list of phrases a
sentence must **not** contain is satisfied by DELETING the sentence (`114`'s law, and
`record-fault-readers` §8.5 is the measured instance of it). **Here silence is the failure, so there is no
gradient toward saying less.**

⚠️ **OVER-MATCHING IS ALSO THE SAFE DIRECTION.** `restore` as a bare stem will match *"the record is
restored"*, *"restore the record"* and *"a restored mission"* alike. A false *"this act is named"* makes the
arm demand MORE (that act must then be shown to retract), never less.

---

## §5 REFUSED GREENS

Named so that a later round argues with the reason rather than rediscovering it. The first three are the
prover's own list at `24REC-P13`; the reasoning is checked, not copied.

1. **Rewording `recordBacked` alone.** ⭐ **THE PROPERTY IS THE QUANTIFIER, NOT THE SITE.** `publishRecordFault`
   carries the same clause (*"…are REFUSED until the record is restored or the mission re-provisioned"*) on
   the operator's other channel, and that is `H-b89-2`, deferred. `G-RTR-b` drives **both** channels for this
   reason: the `24REC` arc has now fixed a sentence at the site in front of it four times.
2. **Adding *"or restart the appliance"* as bare prose.** The row calls this *"a constant asserting a
   mechanism nothing grades — the defect one round later"*, and it is right about the general shape.
   ⚠️ **BUT THE REFUSAL WAS CONDITIONAL ON NOTHING GRADING IT, AND THIS UNIT GRADES IT:** `G-RTR-b` DRIVES the
   restart and re-reads the surface. So naming restart **is** an admissible fix here, and it is admissible
   *because* the arm executes the mechanism the sentence asserts. Recorded explicitly, because a later round
   reading only the row would refuse the honest fix.
3. **Making the third state clear itself on a re-read.** Refused on two independent grounds, both the row's:
   it is `24REC-Q1`'s radius question (the operator's), and it would let a cancelled read retire a genuine
   verdict — which `attestRecord`'s `default:` branch refuses **on purpose and correctly** (`24REC-P10`).
4. **Weakening the detector so the third state is not published.** That is `24REC-P11`, built at `41e024a0`
   by INVERSION, and `gates/record-fault-truth` `G-RFT-d1`/`d2` red on it. This unit's own third cell would
   also red: a box that never refuses cannot be shown to retract anything.
5. **Grading the sentence pair by grepping source.** §4.
6. **Hand-listing the acts and calling that the axis.** `G-RTR-a` derives the clearing seams from the package
   and compares them with the table (`24SPILL-P43`'s law, and `G-RFR-a`'s shape).

---

## §6 WHAT IS FROZEN

The arms may assume:

- `cmd/scd` is `package main` and cannot be imported. The census is `go/ast` over its source; every
  behavioural claim is measured **through the shipped binary** (`go build ./cmd/scd`, real daemon, real HTTP,
  real token). `gates/record-fault-readers` and `gates/record-wiring` establish the idiom.
- the third state is reachable at a **cold boot** over a quiescent file, so no live tamper and no race is
  needed (`REVIEW-r85`: a green from a timing-dependent arm is a green about the timing).
- `record_anchor` carries **no append-only trigger** (`services/knowledge/store.go`), so the cause and its
  repair are one `UPDATE` each and need no DDL — including against the **running** box, which is what makes
  *"the operator does what the sentence says"* drivable at all.
- `.run/address` and `.run/token` are rewritten on every boot, so a restart is *kill, start, re-read both
  files* — the token is per-run and may not be carried across the restart.

The arms may **not** assume: which words the fixed sentence uses (§4 keys on ACTS, and a miss reds), which
surfaces are refused or for how long (§2), or that today's two clearing seams are all there will ever be —
that last one is `G-RTR-a`'s whole subject.

---

## §7 THE TWO ARMS

**`G-RTR-a` — THE ACTS ARE THE PACKAGE'S, NOT THE TABLE'S.** `go/ast` over `cmd/scd`: find every function
containing a `recordFault.Store(nil)`; those are the **clearing writers**. Find every call site of each; those
are the **clearing seams**. Every seam must be mapped, by file, to an act in the table. It reports
INCONCLUSIVE if no writer clears the state at all — a census over an empty set is a clean census
(`docs/04` #3).

⚠️ **A LEGITIMATE FIX CAN RED THIS ARM, AND THAT IS THE HANDSHAKE, NOT A DEFECT.** A builder who wires a NEW
retraction path adds a clearing seam this table does not know, and the arm reds asking for it to be named and
driven. That is the exam requiring a new retraction path to be **graded** before it counts — the same shape as
`G-RFR-a`'s census over readers. The reviewer adds the row and drives the act; the builder cannot, because the
table is `gates/`.

**`G-RTR-b` — DOING WHAT THE APPLIANCE SAYS MUST END THE STATE.** Through the shipped binary:

1. **CONTROL** — an undamaged record serves 200. Without it, every cell below reads a box that refuses always.
2. reach the third state; both channels must publish (**503** on the surface, a line in the log). A member
   that does not refuse exercises no remedy sentence, and whether it *should* refuse is
   `gates/record-fault-truth`'s property.
3. **CONTROL (the other direction)** — the **maximal** non-destructive sequence this unit can drive must
   retract the state. If it does not, either the repair is not a repair or nothing an operator can do ends the
   state, and the arm cannot tell those apart — so it must not go on to grade a sentence.
4. **THE PROPERTY, per channel:** perform every act that channel NAMES which this unit can drive and which
   does not destroy the mission — **in the table's order, least invasive first** — then re-read the surface,
   polled. It must serve. A channel that names **no** act at all fails (§4), and a channel whose only named
   remedies are destructive or undrivable fails with that named.

⭐ **THE UNIT OF MEASUREMENT IS THE WHOLE INSTRUCTION, NOT ONE ACT AT A TIME — AND THAT IS A CORRECTION THE
REVIEWER MADE TO ITS OWN FIRST DRAFT, BEFORE THE FIX EXISTED.** The first version graded *every act named must
retract on its own*, ran RED for the finding, and **would have red-flagged an honest fix**: *"restore the
record and restart the appliance"* names an act that does nothing alone, yet an operator who follows the
sentence is served. The defect this row is about is a page whose non-destructive instructions, **carried out
in full**, leave the appliance exactly where it was — so that is what the arm performs. A per-act rule would
have been the exam demanding a particular sentence shape, which is `REVIEW-r80`'s gate-that-agrees-with-a-fix
in the one form that also refuses the good ones. ⚠️ The cost is stated: a channel that names a working act
**and** a useless one passes. An operator misled into trying the useless one first and stopping is not
protected by this arm (§8.3).

---

## §8 RECEPTACLE — findings against this unit

**Asked of the arms at authoring: *what would a defect look like that this cannot see?***

### §8.1 THE `re-provision` ACT IS NAMED AND NOT DRIVEN — A STATED CEILING
Driving it needs the separate ingestion program and a staging dir (`-provision-staging-dir`, else
`/v1/provision/ingest` answers 501), and the prover's own reading of the code — that the ingest seam genuinely
re-runs `attestRecord` — is an argument, not a measurement. So this unit cannot confirm that
*"re-provision the mission"* retracts, and it does not credit it either way. What it CAN say without driving
it is the half that matters: the act is **destructive**, so it can never be the *"at least one"* §1 requires.
⚠️ If a future fix leans on re-provision as the working remedy, this ceiling becomes the whole question and
the arm must be extended to drive it.

### §8.2 THE CHANNEL AXIS IS A SAMPLE, AND ITS CLOSURE IS BORROWED FROM A NEIGHBOUR
Two channels are driven: the 503 body and `.run/scd.log`. The reason to believe they are all of them is
`gates/record-fault-readers` `G-RFR-a`'s census — every function in `cmd/scd` that reads `recordFault` and
composes text is graded there, and today there is exactly one. ⭐ **A CLAIM MADE TRUE BY DELEGATING TO A
NEIGHBOUR ACQUIRES A DEPENDENCY NO ARM RECORDS** (`b90`'s own law, `REPORT-24REC-P12` §4 HOLE 4) — so it is
recorded here: **if `G-RFR-a` is ever weakened or retired, this unit's channel axis silently becomes a
hand-list.** No arm in the tree will say so.

### §8.3 IT GRADES THE ACTS NAMED, NOT THE ACTS AN OPERATOR WILL ACTUALLY TRY
An appliance could satisfy §1 and still be unusable: it names one working non-destructive act, in a
subordinate clause, after two that do not work but which this unit cannot drive. Ordering, prominence and the
reader's likely first move are not graded here and are not mechanically gradable by any instrument this
reviewer can defend.

### §8.4 THE STATE'S LATCH IS NOT ITSELF THE SUBJECT
`recordFault` being latched for the life of the process is the **mechanism** of the finding, and this unit
grades only its **consequence** (an act that is named and does not work). A fix that leaves the latch exactly
as it is and corrects the sentence is a full pass here — deliberately, because whether the appliance should
re-ask the question is `24REC-Q1`'s radius and §5.3's refused green. ⚠️ So *"the appliance cannot recover
without a restart"* survives this unit in full. That is a product decision nobody has ratified, and it is the
operator's to take.

### §8.5 ⭐⭐ §4'S *"OVER-MATCHING IS THE SAFE DIRECTION"* IS FALSE UNDER §7'S WHOLE-INSTRUCTION RULE — MEASURED AT `r91`
**Added at acceptance, after the mutant pass, and it is the reviewer's own defect.** §4 argues that a phrase
set matching too widely is conservative: *"A false 'this act is named' makes the arm demand MORE (that act
must then be shown to retract), never less."* **That argument was written for a PER-ACT rule, and §7 then
replaced the per-act rule with a whole-instruction one — and nobody re-read §4 against it.** Under a
SET-valued measurement the implication inverts: a spurious act added to `named` is added to `performable`,
which makes the SEQUENCE longer, and a longer sequence retracts MORE, not less. **A false positive in the
vocabulary is not the safe direction here. It is the failure mode.**

**MEASURED, not argued** (`REVIEW-r91` §4, probe P1). The log channel's text is the WHOLE of `.run/scd.log`,
so the vocabulary is satisfied by any line the daemon prints, not by the sentence composed about this state.
With `publishRecordFault`'s remedy reverted to *"Restore the record or re-provision the mission"* — which
`g-rtr-b-the-log-line-reverts-to-the-old-remedy` reds on, on its own — **plus one unrelated boot line
carrying the word `restart`, this unit goes `ok 3.284s`.** One log line defeats a recorded mutant.

⚠️ **THE 503 CHANNEL HAS THE SAME SHAPE IN MINIATURE:** its text embeds `*fault`, the detector's own
sentence, so a detector whose wording ever contained an act phrase would lend that act to the channel that
merely quotes it.

**WHY IT IS RECORDED AND NOT REPAIRED HERE.** Both mechanical narrowings available to this reviewer are
refused by rules this file already carries. Keying the channel on the log's headline (`RECORD DOES NOT
ATTEST`) makes the arm assume a word the fixed sentence uses, which §6 forbids and which is `r89`'s law (a
mutant anchored on a sentence rots when the sentence is edited). Having the product MARK its own
operator-facing lines is product code, which the reviewer does not write. **So the repair is a contract
question for the next round and not a green to be taken quietly**, and it is filed as the reviewer's own,
not the builder's.
