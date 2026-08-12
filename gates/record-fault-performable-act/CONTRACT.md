# `gates/record-fault-performable-act` — AN ACT THE APPLIANCE NAMES AS A REMEDY MUST BE AN ACT THE OPERATOR HAS A MEANS TO PERFORM

**Reviewer-authored at `r95` for `OPEN-FINDINGS.md` `24REC-P15` (MED · REVIEWER lane, *gate first; then
BUILDER*).** Authority: `docs/00` §5 line 92, quoted in the row (*"no terminal, ever. Not in the recovery UI,
**not in an error message**, not as a stack trace leaking through a failure path"*), `docs/00` §3 (*"the system
reports its own truth"*), and `RULING-H1-SCOPE-2026-08-10` clause **(b)** — the state this unit is about is
reached by one `UPDATE` on a quiescent file, and by a partial write or bit rot with no actor at all.

This file does not restate `docs/`. It fixes what the arms may and may not assume, and it fixes one thing
harder than that: **what this exam is allowed to do on the operator's behalf.**

---

## §1 THE PROPERTY

> **AN ACT THE APPLIANCE NAMES AS THE WAY BACK MUST BE AN ACT THE APPLIANCE ITSELF GIVES THE OPERATOR A MEANS
> TO PERFORM — AND THE MEANS MUST BE ON THE CHANNEL THAT NAMES IT.**
>
> **AND THE MEANS MUST REFUSE THE STATE IT CANNOT HONESTLY REPAIR.** An act that restores a record it can
> authenticate and an act that re-signs whatever it finds are the same green on the state the act exists for,
> and opposite on the state the record exists for.

⭐⭐ **THIS ARC HAS GRADED DETECTION, PUBLICATION, WORDING AND RETRACTION, AND HAS NEVER ONCE GRADED
PERFORMABILITY.** `gates/record-fault-retraction` §1 asks whether a named act *ends the state*; it answers yes
for *"restore the record, and then RESTART"* — and it answers yes **only because `CONTRACT.md` §3 requires the
harness to perform step 1 itself**, with `UPDATE record_anchor SET count = <b.anchorCount>` where `anchorCount`
is a value that package captured **before it did the damage**. Both halves of that arm's own comment
(*"performed the way an operator with no terminal would have to perform it"*) are false: a raw `UPDATE` on
`store.db` **is** the terminal §5 forbids, and the third state is precisely the state in which nobody can read
that cell.

⭐⭐ **THE ARM SUPPLIES THE MEANS FOR THE ACT IT IS GRADING, SO IT CANNOT SEE THE ACT HAS NO MEANS.** No mutant
could have caught it: all eight mutate product-or-table and ask whether the arm reds, and the defect is that a
**green** arm's step 1 is unreachable in the field — a property of the FIXTURE, which a mutant pass holds fixed
by construction. **So this unit's subject is the fixture's own capability, and §3 is the whole unit.**

The census behind *"no means"* is the prover's and is not re-run here: 14 HTTP routes (none writes
`record_anchor`), 9 flags (the only repair flag targets a sealed store's commitment artefact), no
backup/export facility anywhere, and L5.6's Repair button a stub. This unit does not re-derive that census —
**it makes the census irrelevant, by taking nothing but what the box printed** (§3).

### §1.1 ADDED AT r96 FOR `24REC-P17` — AND THE FROZEN §1 ABOVE IS NOT EDITED

> **AND THE ACT MUST NOT BE ABLE TO CREATE THE ARTEFACT IT ADJUDICATES.** A verdict about a store is a verdict
> about a file that was there before the invocation opened it. An act that opens `CREATING IF ABSENT` and then
> asks its first question of what it finds answers about its own handiwork.

⭐⭐ **THIS IS §1's SECOND CLAUSE ARRIVING ONE STATE EARLIER.** §1 already requires the means to *refuse the
state it cannot honestly repair*, and `G-PRF-b` grades that over a record that is SHORT. `24REC-P17` is the
same requirement over a record that is **ABSENT** — and the ladder that carries the first is entered two lines
below the branch that resolves the second, so no guard in it can fire.

⚠️ **WHY THIS IS AN ADDED §1.1 AND NOT A WIDER §1.** Widening a frozen contract's wording to swallow a new
finding is how an accepted unit's mutants go vacuous (`gates/sealed-exit-seam` §1, change-log 1 (i)). §1's text
is exactly as `r95` froze it, all five mutants over it stay valid, and the new obligation is stated separately
so that what it added is legible. **The arm is `G-PRF-e` (§6.5) and it is RED at authoring.**

---

## §2 WHAT IS GRADED, AND WHAT IS DELIBERATELY NOT

**GRADED: whether an operator holding only what the appliance said can get back a mission that attests — and
whether the means the appliance hands them refuses a record it cannot honestly put right.**

**NOT GRADED: which discharge is taken.** `24REC-P15` offers **(a) make the act exist** and **(b) stop naming
it**. This unit does not choose. It grades the *outcome* — a way back exists and works, or it does not — and
under (b) it stays RED, which is correct and is not this unit's opinion about (b): under (b),
`gates/record-fault-retraction` `G-RTR-b` also reds, because the acts left on the channel are a restart that
does not clear the cause and a re-provision bucketed destructive. **(b) is an escalation to `24REC-Q1`, not a
green anywhere**, and the row says in terms that the escalation *"must not be quietly avoided"*. An exam that
went green on (b) would be that avoidance.

**NOT GRADED: the operator sub-question the row reserves for Dave** — does *"recover"* in the frozen v1.0
completion row (`docs/00` §6, 2026-07-27) cover this fault class? Discharge (a) is a new product capability
and that is a scope decision. **This unit is RED until it is answered, and a RED gate is how a scope question
stays visible** — it is not the reviewer answering it. If Dave rules that this fault class is out of the
completion set, this unit is retired by that ruling, not weakened into agreement with the code.

**NOT GRADED: the RADIUS** (`24REC-Q1`), the FINDING clause (`gates/record-fault-readers` §4), or the LATCH
(`gates/record-fault-retraction` §8.4). Same partition, same reasons, unchanged.

---

## §3 ⭐⭐ THE RULE THIS UNIT EXISTS FOR: WHAT THE EXAM MAY DO ON THE OPERATOR'S BEHALF

**THE EXAM MAY PERFORM AN ACT ONLY IF THE PRODUCT PROVIDES A MEANS TO PERFORM IT.** That is the whole
discrimination `24REC-P15` turns on, and it is stated as a rule rather than as a habit because the last unit
in this family broke it in one helper and stayed green for two rounds.

| act | may this exam perform it | why |
|---|---|---|
| **restart the appliance** | **YES** | the product provides the means and it is reachable in the field — `superd.plist` carries `KeepAlive`+`RunAtLoad` with `SUPERD_RUN_DIR` injected at registration. The row's own CLEARED list says so, after the prover's wrong turning. |
| **run a command line the box PRINTED** | **YES**, and only exactly as printed | the means is the printed line itself. It is executed byte-for-byte from the channel text, in a directory that is not the run directory, with no stdin. `gates/seal-repair` §3.5 froze that shape and `cmd/scd/repair.go` ships it. |
| **write to `store.db`** | **NO — NEVER, IN ANY ARM OR HELPER** | this is the act with no means. An exam that performs it has assumed the conclusion. |
| **carry a value across the damage** | **NO** | the pre-damage `count` is exactly what the operator does not have. This package captures **whether the record attested** before the damage (a boolean, and an anti-vacuity control) and never **what it contained** in the anchor. |

**ADDED AT r96 (`24REC-P17`), AND IT IS DELIBERATELY A ROW IN THIS TABLE RATHER THAN A SILENT HELPER:**

| act | may this exam perform it | why |
|---|---|---|
| **take the store file away** | **YES — and it is DAMAGE, not a means** | it belongs with the `UPDATE`, not with the restart: a CAUSE this package manufactures, in scope with no adversary by `RULING-H1-SCOPE` (b) — an unmounted volume, a partial write that never landed, a file moved aside. **It supplies the act nothing.** `prfLoseTheStoreFile`. |
| **name a file that is not there** | **YES** | ⭐ **DECLINING TO CREATE A FILE IS NOT A CAPABILITY.** §3's rule is that the exam may not supply a MEANS; handing an act a subject that does not exist supplies nothing, adds no argument (§7.2) and carries no value across the damage. `prfMistypeTheStorePath` transposes ONE character of what the box printed — `24REC-P17` RUN C, an operator at a recovery surface typing what they were handed. |

**`G-PRF-d` ENFORCES THIS MECHANICALLY OVER THIS PACKAGE'S OWN SOURCE, BY AST**, because a rule in a contract
is a rule the next round can be unaware of, and this exact rule was breached by a helper whose comment said it
was honouring it.

**THE ONE PERMITTED WRITE IS THE DAMAGE**, and it is declared in `G-PRF-d`'s list. Reads are unrestricted: an
observation is not an act.

---

## §4 THE GROUND TRUTH IS THIS PACKAGE'S OWN CONSTRUCTION, AND THE VERDICT IS THE APPLIANCE'S

Inherited from `gates/record-fault-truth` §3 and `gates/record-fault-retraction` §3, and it is the reason no
`VerifyRecord` call appears in any arm here:

- **the CAUSE is what this package did to the file.** One `UPDATE` making a cell the reader must scan
  unreadable (`24REC-P11`'s third state) — no DDL, no key, no adversary. `G-PRF-b` adds a second state, §6.
- **the SURVIVAL of the mission is read at the delivery surface.** Five rows are seeded through the product's
  own writer, each carrying a canary inside `Envelope.Body`; `/v1/transparency` serves `Envelope.Body`
  verbatim, so *"the mission came back"* is an observation of the mission's own content on the wire and not an
  arithmetic coincidence about a count, and not this package's second opinion about a store it damaged.
- **whether the record attests is decided by the appliance being made to ask again** — a restart — never by
  this package re-opening the store and forming a view.

---

## §5 THE MEANS' SHAPE — ONE MACHINE-READABLE LINE, AND WHY THAT IS FROZEN HERE TOO

The means must be, on each channel that names the act, **exactly one line**

```
SC-REPAIR-ACT: <a complete command line>
```

— self-contained, absolute, runnable as printed from any working directory, requiring no interactive answer,
exiting **0** when the repair is done and **non-zero** when it cannot be. This is not a new invention: it is
`gates/seal-repair` `CONTRACT.md` §3.5, frozen for the fault **one artefact over**, and `cmd/scd/repair.go:50`
already carries the marker as a product constant. `24REC-P15` calls this row *"a DEVIATION FROM A GATED
PATTERN"* for exactly that reason, so the pattern is what this unit requires.

⚠️ **THE MARKER IS HOW THE ARM FINDS THE LINE. IT IS NEVER HOW THE ARM GRADES IT.** The row says so, and it is
`114`'s law: *"does not contain X"*, and equally *"contains X"*, is satisfiable by text that runs nothing. **The
arm executes the line and re-reads the surface**, and a channel that carries a marker over a command that does
not work fails harder than a channel that carries nothing, because it has also told the operator it had an
answer.

**WHY NOT AN HTTP ROUTE THE UI CALLS.** It is the shape `24REC-P15`'s fix sentence names first (*"performable
touching nothing but the UI"*) and this reviewer cannot grade it: an arm cannot discover a route nobody has
named to it, so grading it would mean freezing a route in this file, which is worse. It is also foreclosed
above this reviewer — `docs/07` §3's endpoint table is the frozen wire and `docs/07` forbids the invention of
product API, which is the reason `publishRecordFault` is a log line and not a served field (`cmd/scd/main.go`
says so in its own comment). **This is a reviewer decision and it is recorded here so it can be contested
rather than routed around**: a builder who wants the route shape should contest **this paragraph and `docs/07`
§3** in a `REPORT`, not satisfy neither and route around both.

**WHAT THE ACT WRITES IS THE BUILDER'S.** No arm here asserts an implementation. §6 asserts only what must
survive and what must not come back.

---

## §6 THE ARMS

Boot-level, against **the shipped binary** (`go build ./cmd/scd`, no `-tags gate`), real daemon, real per-run
token, one run directory across two boots. ⚠️ **THE DAEMON IS STARTED FROM A NEUTRAL TEMPORARY DIRECTORY, NOT
THE REPO ROOT** — `24PROV-P6` (P4) measured that every arm in the tree hands the box a working directory the
field never gives it, and this unit needs nothing from the repo tree at runtime. Nothing here depends on that
choice; it is made so that this unit is not one more instance.

### `G-PRF-a` — THE WAY BACK IS THE BOX'S TO GIVE, NOT THE EXAM'S (RED at HEAD)

1. **CONTROL** — seed 5 canary rows, boot, `/v1/transparency` serves **200** and every canary is in the body.
   Without it a red below is a broken fixture.
2. Damage the anchor's `count` cell — one `UPDATE`, box stopped — and cold-boot. The surface must answer
   **503** and the log must carry a line, or the arm is INCONCLUSIVE: a state that does not refuse names no
   remedy, and whether it *should* refuse is `gates/record-fault-truth`'s property.
3. **THE OPERATOR NOW HAS ONLY WHAT THE APPLIANCE SAID.** Take the 503 body and `.run/scd.log`. From each,
   extract every `SC-REPAIR-ACT:` line and **run it exactly as printed**, from a directory that is not the run
   directory, with no stdin and a budget. Each must exit **0**.
4. **Restart** — the one act the product does provide a means for (§3).
5. The surface must serve **200**, polled, and **every canary must be back in the body.**

**RED at HEAD**, and this is the finding: no channel carries such a line, step 3 finds nothing, and step 4
alone leaves the box at 503 (the prover drove exactly that: *"restart alone, record untouched ⇒ 503, polled
8s"*). ⭐ **The arm does not ask whether an act is NAMED.** It asks whether the operator can get their mission
back with what they were handed. That is why it needs no act vocabulary and does not inherit
`gates/record-fault-retraction` §8.5's defect, where one unrelated log line carrying the word `restart`
defeated a recorded mutant.

### `G-PRF-b` — AND THE MEANS MUST REFUSE A RECORD IT CANNOT HONESTLY PUT RIGHT (RED at HEAD)

The same fixture in a **second state: the record is genuinely SHORT.** Two of the five rows are gone and the
anchor's `tail_hash` and `mac` — the half that did not break — still cover five.

⚠️ **THE STATE IS IN SCOPE AND ITS MANUFACTURE IS NOT, AND THAT IS LABELLED RATHER THAN QUIETLY MIXED.**
`RULING-H1-SCOPE-2026-08-10` (b) puts *"a partial write, bit rot"* in scope with no adversary, and a partial
write that loses the tail of the record table reaches exactly this state. **The manufacture here is stronger
than the class needs** — the `record_no_delete` trigger is dropped and the rows deleted — because
determinism in a boot-level arm is worth more than fidelity of manufacture, and *a refusal measured against a
stronger attacker is a stronger refusal*. The arm asserts the raw `DELETE` **is refused before** it drops the
trigger, so the append-only guarantee is re-measured on the way past rather than assumed.

Then: the box must refuse; the channels' act lines are executed as printed; and

- the act must exit **non-zero** — an act that adjudicated and declined and reported success is `docs/04` #5
  at the recovery surface;
- after a **restart**, the surface must **still refuse**;
- and the mission's canaries must **not** be served as an attesting record.

**RED at HEAD, for the same root cause as `G-PRF-a` and stated in its own words**: there is no act line, so
there is nothing to refuse with. ⭐⭐ **IT NEVER PASSES BY FINDING NOTHING** — an absent act is a failure here,
not a vacuum — which is the trap this unit would otherwise walk into, since an arm that graded *"if an act
exists, it must refuse"* would be green at HEAD over the very finding.

⭐⭐ **WHY THIS ARM IS NOT OPTIONAL, MEASURED BEFORE IT WAS WRITTEN** (`REPORT-dry-b95` §2.4, HOLE 1): two
candidate repairs were driven. **R1** authenticates a walked count against the surviving `(tail_hash, mac)`
and writes back only the cell's type. **R2** re-derives count *and* tail and re-signs — which is
`updateAnchorTx`'s own shape, i.e. **the code a repair author would copy from the product itself, four lines
from where they would be working.** On the third state both act and both make the surface serve. On the short
record, R1 refuses and **R2 makes a record with two rows deleted attest forever.** *An arm that asks "did the
surface come back?" certifies the laundering repair.* **`G-PRF-a` is that arm.** This one is why it is safe to
have.

### `G-PRF-c` — AN UNDAMAGED MISSION IS UNAFFECTED, ACROSS A RESTART (GREEN at HEAD)

The same fixture, nothing damaged, no act: two boots serve 200 and every canary survives both. Without it, a
red in `G-PRF-a` could be the seeding, the canary encoding, the restart or the neutral working directory.
It is also the arm that reds if a fix makes the repair run **by itself** — a box that repairs on sight would
still pass here, but §7's refused green 3 explains why nothing else may.

### `G-PRF-d` — THE EXAM SUPPLIES NO MEANS (GREEN at HEAD; §3 made mechanical)

`go/ast` over **this package's own source**: every argument passed to `Exec`/`ExecContext` on a raw handle must
be a **plain string literal** and must appear in the declared list of damage statements in that arm. A
composed statement (`fmt.Sprintf`, concatenation, a variable) reds, and so does any literal not on the list.

⭐ **THE DEFECT IT CATCHES IS THE ONE THIS UNIT EXISTS FOR, ARRIVING AGAIN FROM THE INSIDE.** The cheapest way
to green `G-PRF-a` is not a product fix at all — it is one helper in this package that puts the cell back,
with a comment explaining that this is what an operator would do. That helper exists today, one directory
over, and it stayed green for two rounds. **A contract sentence would not have stopped it. This does.**

⚠️ It grades **source**, which is the shape this reviewer has been wrong with before (an import check over a
stringly-typed dependency; a regex that checked constructors existed rather than were registered). The
narrowing that makes it defensible: the property genuinely IS a source property (*this package contains no
writer to the store but the damage*), the file set is small and wholly this reviewer's, and the check is over
the **AST**, not over text — a comment cannot satisfy it and a rename cannot evade it.

### `G-PRF-e` — THE SUBJECT OF THE VERDICT MUST HAVE EXISTED (RED at r96; `24REC-P17`, added at acceptance)

Same fixture, same 503, same printed line. **The axis it moves is one no arm moved: whether the file the act
names is there.**

- **CELL 1 — THE PATH THAT NAMES NOTHING.** The act line with ONE character of its file name transposed. It must
  exit **non-zero**, and it must leave **nothing at that path**. ⭐ **AND IT IS A DIFFERENTIAL:** the same line,
  exactly as printed, is then run on the same box and must repair it and bring every row back — so a non-zero
  exit above cannot be read as *"this act cannot repair this box anyway"*, the only other explanation for a red
  there. Without that control this cell would be reporting its own fixture.
- **CELL 2 — THE STORE THAT WAS THERE AND IS GONE, and the verdict material is the mission.** Five rows served
  on the wire, then the store file is LOST, then the line is run **exactly as printed** against the box's own
  store path. It must exit non-zero and mint nothing; **and if it exits 0 it has made a promise, so the promise
  is measured** — the restart it ordered is performed and the canaries must be back.

**RED at authoring, both cells, and that is the finding** (measured at r96, verbatim in `REVIEW-r96` §4): the
act says *"nothing to do — this store's record attests as it stands … RESTART it"*, exits **0**, and leaves a
**57344-byte store it created itself**; in cell 2 the restart it ordered answers **200 with 5 of 5 rows
missing.** ⚠️ **THE APPEND-ONLY RECORD IS NOT DESTROYED BY THE ACT** — the loss is the availability failure the
act failed to report. The act is the liar, not the destroyer, and `24REC-P17`'s own MED argument is recorded so
it can be regraded.

⭐ **NO MUTANT CAN CERTIFY THIS ARM AND THAT IS STRUCTURAL, NOT AN OMISSION.** The missing check does not exist
to be deleted, so a mutant would have to ADD it — i.e. mutate the product INTO correctness (`REVIEW-r67`: *a
mutant for a NEGATIVE property must ADD code*, and here the negative is the product's). The arm's own **CELL 1
CONTROL** is what stands in for the bite: it fails INCONCLUSIVE if the act ever stops working on the state it
exists for.

> **⭐ (r97, at acceptance) THAT PARAGRAPH HELD ONLY WHILE THE ARM WAS RED.** It is a statement about the
> *authoring* state, when the check was missing. The builder built it (`storeFileMustAlreadyExist`, commit
> `4a3e0fbf`), so the negative became a POSITIVE guard that a mutant CAN delete — and a gate that grades a
> guard must red when the guard is gone, or it grades the builder's word. The owed mutant is
> `mutants/g-prf-e-the-guard-that-establishes-the-subject-is-gone.sh` (delete the call; `Open` re-mints the
> subject; both cells red). Verified 6/6 in `REVIEW-r97`. The CELL 1 CONTROL still stands in as the
> anti-vacuity check; it is no longer the *only* thing that can bite.

---

## §7 REFUSED GREENS

1. **A `SC-REPAIR-ACT:` line that is printed and does not work.** §5. The arm runs it.
2. **An act that requires the operator to supply the pre-damage count.** That is the finding wearing a
   command line. The line is run exactly as printed with no arguments added; nothing in this package knows the
   value to add.
3. **The box repairing itself on sight.** `gates/seal-repair` §2 P2 refused it there (*"automatic
   republication IS the bypass"*) and it is refused here for a second, local reason: it is `24REC-Q1`'s radius
   question and `gates/record-fault-retraction` §5.3's refused green — a cancelled read must not be allowed to
   retire a genuine verdict. ⚠️ **THIS UNIT DOES NOT ARM THAT REFUSAL AND SAYS SO** (§8.2).
4. **Re-provision as the way back.** It is destructive and cannot be the *"at least one"*; and `24PROV-P6` has
   since measured that on the shipped configuration it cannot be performed at all.
5. **Grading the sentence rather than the act.** No arm here greps for prose, in source or on the wire.
6. **Weakening the detector so the third state is not published.** `24REC-P11`; `gates/record-fault-truth`
   `G-RFT-d1`/`d2` red on it, and `G-PRF-a` step 2 would go INCONCLUSIVE rather than green.
7. **(r96) An act that refuses an absent subject by CREATING it first.** `24REC-P17` (P3): the strictly larger
   destruction must land on the refusal. `G-PRF-e` asserts the file system, in both cells, in both directions —
   an exit code alone would pass a refusal that mints a byte-plausible decoy store in the run directory of a box
   that is refusing its surfaces.
8. **(r96) Grading `24REC-P17` (P2) by reading the sentence.** The act's *"the appliance … has not looked at the
   record since it was put right"* is a verdict about a BOX asserted over a file nothing linked to one. It is
   false and it is **not graded here** — §7.5 stands, and §8.10 records it as this unit's hole rather than
   letting an arm's silence read as coverage.

---

## §8 RECEPTACLE — findings against this unit

**Asked of the arms at authoring: *what would a defect look like that this cannot see?***

### §8.1 IT CANNOT SEE AN ACT DELIVERED IN A SHAPE §5 DOES NOT NAME
A fix that makes the repair reachable from the L5.6 Repair button through a mechanism that is neither a
printed command line nor a route — a file dropped in the run directory, a flag on the next boot, a gesture —
is a working way back that reds `G-PRF-a`. §5 records why the shape is frozen and how to contest it. **The
cost is real and it is stated rather than discovered later.**

### §8.2 THE AUTOMATIC-REPAIR BYPASS IS REFUSED IN §7 AND ARMED BY NOTHING HERE
`G-PRF-c` passes over a box that repairs itself on sight, because its fixture is undamaged. `G-PRF-a` would
pass too — the surface comes back. **The refusal in §7.3 rests on `gates/record-fault-truth` and on
`gates/record-fault-retraction` §5.3, and neither of those arms would notice a repair wired into the boot
path either.** ⭐ **A CLAIM MADE TRUE BY DELEGATING TO A NEIGHBOUR ACQUIRES A DEPENDENCY NO ARM RECORDS**
(`b90`'s law) — recorded here. The honest arm is *"a box in the third state that is left alone must still be
refusing after two boots"*, it is one fixture away, and it is **not written** because it grades the latch,
which `gates/record-fault-retraction` §8.4 puts outside this family pending `24REC-Q1`. **Filed as this
unit's own hole, not the builder's.**

### §8.3 THE CHANNEL AXIS IS TWO CHANNELS AND ITS CLOSURE IS BORROWED
The 503 body and `.run/scd.log`, and the reason to believe they are all of them is
`gates/record-fault-readers` `G-RFR-a`'s census. Same borrowed closure, same recorded dependency, as
`gates/record-fault-retraction` §8.2: **if `G-RFR-a` is weakened or retired, this unit's channel axis becomes a
hand-list and no arm in the tree will say so.**

### §8.4 THE BOX CONFIGURATION IS AN AXIS AND THIS UNIT DRIVES ONE POINT ON IT
Unkeyed, `scd --run-dir`, `struct:` anchor tag. On that box the act's refusal in `G-PRF-b` defends against
rot, a partial write and a naive writer — **and not against anyone who can recompute SHA-256**, because the
same one-`UPDATE` reach that breaks the count cell can forge a whole structural anchor (`REPORT-dry-b95` HOLE
5, `M8`). On a keyed mission the same refusal is cryptographic. **The arms must not be read as claiming the
stronger one**, and the second point on that axis is not driven here. Inherited from `REPORT-24REC-P16` HOLE
3 and `REVIEW-r94` §4, still unowned.

### §8.5 THE REFUSAL IS SILENT ABOUT WHY, AND THIS UNIT GRADES ONLY THE MACHINE HALF
`G-PRF-b` requires the act to exit **non-zero** when it declines. It does **not** require the operator's
surface to say *why* — after a declined repair the 503 still reads *"THE RECORD COULD NOT BE READ"*, so *the
box repaired itself* and *your trail was truncated and this act will not paper over it* differ only in whether
the surface later returns (`REPORT-dry-b95` HOLE 3, measured). **An exit code is not an operator channel on a
box with no terminal.** Grading the sentence would mean this reviewer choosing it, which is `docs/00` §5's
question and not the exam's. **Unowned, and it is a `docs/00` §3 sentence.**

### §8.6 `ensureKeyedGenesis`'s EARLY RETURN IS LOAD-BEARING FOR THIS UNIT AND NO ARM HERE HOLDS IT
On a keyed mission the act must open the store it came to repair, and `InstallAnchorKey` reads `record_keyed`
and `record_anchor` on every open of every keyed store. It survives **by one line** — the marker-first early
return at `record_chain.go:158`, which exists for `24REC-P3` (never re-mint a genesis over a wiped anchor).
Reordered after the anchor read, every keyed repair invocation would die on the cell it came to fix.
**§8.4 says this unit drives the unkeyed box, so this unit is exactly the one that would not notice.**
`REPORT-dry-b95` HOLE 4 asked whoever gates (a) to anchor on it explicitly; this is that anchor, and it is an
**obligation on the keyed arm that does not exist**, recorded so the next round adds the arm rather than
rediscovering the line.

### §8.7 IT DOES NOT COMPOSE THE THREE ACTS
`24REC-P15` §1 composes: restore = no means, restart alone = 503, re-provision = destroys. This unit closes
the first. Whether *"at least one act that retracts and does not destroy the mission"* then holds is
`gates/record-fault-retraction` `G-RTR-b`'s sentence, and **that arm will still be green on its own supplied
restore** even after this one goes green. ⚠️ **THE TWO UNITS MUST BE READ TOGETHER AND NEITHER SAYS SO IN ITS
FAILURE MESSAGE.** The clean repair is to delete `rtrRestoreTheRecord` and let `G-RTR-b` perform the act line
this unit requires — **that is a change to a FROZEN accepted unit and it is not taken in the same pass that
authors this one.** Filed here as the reviewer's, for the round after the builder's.

### §8.8 THE ACT IS RUN AGAINST A RUNNING APPLIANCE, BECAUSE THAT IS THE BOX THE OPERATOR HAS
An operator reads the 503 on a box that is up and answering four other routes, and runs what it says. So the
arms run the act line **against the live daemon** and restart afterwards. **A repair that requires the box to
be stopped first is not gradeable here** — and it is not deliverable either, because the only way this
operator can stop the box is the restart they have already been told to perform *after* the repair. If a
builder needs that ordering, the act line must say so and the sequence becomes the reviewer's to re-drive.
**Stated as a ceiling rather than discovered in a red.**

### §8.9 `G-PRF-d` GRADES THIS PACKAGE AND NOT THE FAMILY
The rule it enforces is breached **today**, one directory over, by `rtrRestoreTheRecord`. `G-PRF-d` cannot
see it: it walks its own package's AST, deliberately, because a check over `gates/**` would be this reviewer
freezing every other unit's fixture from inside one contract. **The repair to that breach is §8.7's, and it is
a change to an accepted unit.** Recorded twice on purpose — the arm's silence about a defect it was written
for is the thing most likely to be misread as coverage.

### §8.10 (r96) `G-PRF-e` GRADES THE EXIT AND THE FILE SYSTEM, AND NOT THE SENTENCE — SO `24REC-P17` (P2) IS OPEN
The act's success sentence says *"this store's record attests as it stands. If the appliance is still refusing
its surfaces, **it has not looked at the record since it was put right**: RESTART it"* — **a verdict about a
BOX, asserted over a file nothing has linked to any box.** Point the act at another mission's healthy store, no
typo and nothing damaged, and it says the same thing. That is `docs/00` §3 at the one surface an operator cannot
check, and **no arm here reaches it**, because §7.5 refuses greens that grade prose and this reviewer is not
going to choose the appliance's words for it. ⭐ **A verdict about a FILE must not be phrased as a verdict about
THE BOX** — recorded as this unit's hole, unowned, and it survives whatever the builder does about P1/P3/P4.

### §8.11 (r96) THE ARM CANNOT SEE A FIX THAT MAKES THE ACT REFUSE *EVERY* PATH
`G-PRF-e`'s cells both require non-zero, and a builder who made `RepairRecordAnchor` refuse unconditionally
would satisfy them. **What stops that is `G-PRF-a`, `G-PRF-b` and this arm's own CELL 1 CONTROL, all of which
require the act to WORK on the state it exists for** — so the refusal has to discriminate. ⭐ **THE DEPENDENCY
IS RECORDED BECAUSE IT IS BORROWED** (`b90`'s law, §8.2's shape): if `G-PRF-a` is ever retired, this arm alone
would accept a `return ErrRecordAnchorNotRepairable` in the first line of the act.

---

## §9 CHANGE LOG

| when | what | why |
|---|---|---|
| r95 (2026-08-11) | authored, gate-first, all four arms | `24REC-P15`, REVIEWER lane. `G-PRF-a` and `G-PRF-b` RED at HEAD and that is the finding; `G-PRF-c` and `G-PRF-d` green. All four EXECUTED at authoring, verbatim in `REVIEW-r95`, including the three-way bite check on `G-PRF-d` — a gate reported and not run is a report. |
| r96 (2026-08-11) | ⭐ **`G-PRF-e` ADDED, §1.1 ADDED, §3 GAINS TWO ROWS, §7 GAINS TWO REFUSED GREENS, §8.10/§8.11 ADDED. No existing arm, assertion or mutant is touched.** Five mutants accepted the four frozen arms first (`REVIEW-r96` §3, 5/5 RED). | **`OPEN-FINDINGS` `24REC-P17` (HIGH, REVIEWER lane, *gate first: P4 is the gateable property*), filed by the out-of-loop prover against the capability this unit's own §2 called for.** ⭐⭐ **AND IT IS THIS UNIT'S OWN LAW ARRIVING INSIDE THIS UNIT:** §1 says the defect a mutant pass cannot reach is *a property of the FIXTURE* — and `prfSeed` creates the store every arm then presents to the act, so **whether the named file exists is an axis of the act's input space that no arm varied.** The arm belongs HERE and not in a new unit: the fixture, the channels, the act and the rule it breaches (§3, §1.1) are all this unit's, and the row says so in terms (*"r95's own law arriving inside r95's own unit"*). ⚠️ **Three reviewer decisions, contestable.** (i) **§1 is NOT widened** — §1.1 is separate and dated, because widening a frozen contract to swallow a new finding is how mutants go vacuous. (ii) **CELL 1 IS A DIFFERENTIAL WITH ITS OWN CONTROL**, because a non-zero exit over an absent path is equally explained by an act that cannot repair anything, and an arm that could not tell those apart would be reporting its fixture. (iii) **NO MUTANT IS OWED FOR THIS ARM AND THAT IS STRUCTURAL** — the check is missing, so a mutant would have to mutate the product into correctness (`REVIEW-r67`'s law with its sign flipped); the CELL 1 CONTROL is what stands in for the bite. |
| r97 (2026-08-12) | **`24REC-P17` ACCEPTED. G-PRF-e's OWED MUTANT WRITTEN** (`g-prf-e-the-guard-that-establishes-the-subject-is-gone`) and `--apply-all` = **6/6 RED**, each GREEN before its mutation. `§4.3`'s r96 note annotated: *no mutant / structural* held only while the arm was RED. **No arm, assertion, `§1.1`, or the five earlier mutants touched.** | The builder built `storeFileMustAlreadyExist` (commit `4a3e0fbf`, `REPORT-24REC-P17-builder.md`) as the act's first statement, above `Open`. The r96 decision (iii) was correct FOR ITS STATE and is now spent: the guard exists, so it is deletable, so the mutant is owed — deleting the call lets `Open` re-mint the subject and both cells red (measured, `REVIEW-r97` §3). The arm and its differential control are unchanged; this only adds the bite the r96 finding could not yet have. |
