# `gates/record-fault-destructive-route` — A REMEDY THAT COSTS THE MISSION IS A ROUTE OF ITS OWN, AND IT MUST ARRIVE

**Reviewer-authored at `r92` for `OPEN-FINDINGS.md` `24REC-P14` (MED · REVIEWER lane, *gate first; then
BUILDER*).** Authority: `docs/00` §3 (*"the system reports its own truth"*), `docs/00` §5 (**the box has no
terminal, ever** — the sentence under test is the whole of what an operator has to act on), and
`RULING-H1-SCOPE-2026-08-10` clause **(b)**: every state graded here is reached with **one `UPDATE` on a
quiescent file, no DDL, no key and no adversary model**.

This file does not restate `docs/`. It fixes what the arms may and may not assume.

---

## §1 THE PROPERTY

> **A REMEDY THE APPLIANCE NAMES WHICH DESTROYS THE MISSION IS NOT A STEP IN A SEQUENCE. IT IS A ROUTE OF ITS
> OWN, AND IT MUST ARRIVE: PERFORMED ALONE, ON EVERY MEMBER OF THE PUBLISHED SET AT WHICH IT IS NAMED, IT
> MUST END THE STATE. AND *UNDRIVABLE* IS A FACT ABOUT THE INSTRUMENT, NEVER A PASS FOR THE ACT — AN ACT NO
> ARM PERFORMS MUST NOT BE NAMED.**

⭐⭐ **THE LAW THIS UNIT EXISTS FOR: A NON-DESTRUCTIVE ACT IS A STEP IN A SEQUENCE; A DESTRUCTIVE ACT IS A
ROUTE OF ITS OWN AND MUST STAND ALONE.** `gates/record-fault-retraction` §7 grades **the whole instruction** —
the operator performs every non-destructive act the channel names, in order, and the surface must then serve.
That rule is right, it is a correction the reviewer made to its own first draft before the fix existed, and
**it is a rule about the CONJUNCTIVE bucket only.** A destructive act cannot be a step in a sequence: once it
is performed there is nothing left to also do, and the operator has already paid the whole price. So its
correctness can never be borrowed from a sequence that arrives without it. **The `24REC` arc has graded
detection, publication, wording and the conjunctive sequence. It has never graded a disjunctive route.**

**MEASURED, END TO END, THROUGH THE SHIPPED BINARY** (prover pass 121,
`AUDIT-FINDINGS-2026-08-11-PROVER121`): both channels close with *"If the record cannot be put back,
re-provision the mission — that discards what this mission has stored, so it is the way back only when there
is no record left to restore."* Driven through the operator's own route (`POST /v1/provision/ingest`, real
token, the separate ingestion program, a resident embedder), on the two anchor-cell members: the member the
appliance **could not read** ⇒ ingest **500** (`carry record: read source anchor: … not an integer`) and the
surface stays **503**; the member it **read and rejected** ⇒ ingest **200 `{"ingested":true}`**, the swap
**COMMITS**, `/v1/library` serves the new corpus — **the mission's stored corpus is genuinely destroyed** —
and the surface is **still 503**. Structural, not a flake: `carryRecord` carries the record **verbatim**
across the reopen, so the new store reproduces the exact state the fault was published for.

⭐ **THE ROUTE FAILS HARDEST UNDER ITS OWN PRECONDITION.** The sentence offers it *"if the record cannot be
put back"* — and that is the member on which `carryRecord`'s first act is to read the record that cannot be
read. **The remedy is conditioned on exactly the state that makes it impossible.**

The property is quantified over a **PRODUCT**, and both axes are obtained rather than asserted:

| axis | domain | how it is obtained |
|---|---|---|
| **MEMBER** | the states that reach `recordFault` | constructed by this package (§3), and mechanically required to contain **both** a record the appliance READ and rejected and one it COULD NOT READ (`24REC-P11`'s third state) |
| **CHANNEL** | the places the appliance names a remedy | read from **what the appliance said at runtime** — the 503 an authenticated client receives, and the lines the faulting box printed that a healthy box did not (§7.1). Never from source: **a grep cannot tell code from prose** (`24SPILL-P43`) |
| **VERDICT** | did the route arrive? | **EXECUTED** through the operator's own HTTP route against a real daemon, and the surface re-read. Never read from a comment |

---

## §2 THE PARTITION WITH `gates/record-fault-retraction`, AND WHAT IS NOT GRADED

**They grade different quantifiers over the same sentence and neither may drift into the other's.**

| | `record-fault-retraction` §1 | **this unit** |
|---|---|---|
| quantifier | **EXISTENTIAL** — *at least one* named act works and does not destroy the mission | **UNIVERSAL over the destructive bucket** — *every* named act that costs the mission arrives, alone |
| bucket | the non-destructive acts, as a **sequence** | each destructive act, as a **route** |
| what it does with `re-provision` | buckets it `destructive` **first** and excludes it before the sequence is built, so flipping its `drivable` flag changes no verdict — **that exclusion is `24REC-P14`** | **drives it** |

Neither implies the other. A green there and a red here is exactly today's box.

**NOT GRADED: THE RADIUS — `24REC-Q1`, the operator's question.** No arm here asks which surfaces are refused,
how many, or for how long. A fix that leaves the blast radius untouched can take both arms green.

**NOT GRADED: WHETHER THE APPLIANCE OUGHT TO OFFER A DESTRUCTIVE ROUTE AT ALL**, or whether re-provision
*should* be able to clear a record fault. This unit grades the **correspondence** between a route named and a
route that arrives; both discharges are open (make it arrive, or cease to name it) and the exam prefers
neither.

**NOT GRADED: THE FINDING CLAUSE** (`gates/record-fault-readers` §4) or the detector's verdict
(`gates/record-fault-truth`).

⚠️ **AND SPECIFICALLY NOT GRADED: WHAT AN OPERATOR IS LEFT WITH IF THE CLAUSE IS SIMPLY DELETED.** Ceasing to
name the destructive route is an admissible green here (§5.2). Whether what remains is a route an operator
with **no terminal** can actually perform is `gates/record-fault-retraction` §1's second clause and
`24REC-P15` — a live row against that unit's own harness. **This unit does not certify sufficiency and must
never be cited as though it did.**

---

## §3 THE GROUND TRUTH IS THIS PACKAGE'S OWN CONSTRUCTION — AND THE CAUSE IS LEFT IN PLACE

**Which state the appliance is in is decided by WHAT THIS PACKAGE DID TO THE STORE FILE**, never by asking a
product function afterwards (inherited from `gates/record-fault-truth` §3: an oracle is exempt from the rule
it enforces). A record is seeded through the product's own writer and asserted to attest **before** anything
is done to it; the damage is then one raw statement from a second connection with the box stopped.

⭐⭐ **THE CAUSE IS STILL PRESENT WHEN THE DESTRUCTIVE ROUTE IS DRIVEN, AND THAT IS THE EXACT OPPOSITE OF THE
NEIGHBOUR'S RULE, ON PURPOSE.** `record-fault-retraction` §3 judges an act against a box whose cause has
already been removed, because no act can honestly retract a state whose cause is still there. **A destructive
route is the one exception, and it is the appliance's own claim about it:** it is offered *"only when there is
no record left to restore"* — a box whose cause **cannot** be removed — and it says it *"discards what this
mission has stored"*, which is a claim to replace the record wholesale rather than repair it. An arm that
removed the cause first would be grading a different act on a different box, and would let the route pass on
the strength of a repair the operator was never told to make.

**THE ACT MUST BE SHOWN TO HAVE HAPPENED, NOT ASSUMED.** `docs/04` #3: an act that did nothing must never read
as an act performed. So the arms measure the destruction itself — the corpus the appliance serves at
`/v1/library` (a surface `recordBacked` does **not** refuse) before and after — and a route that left the
served corpus where it was is reported as *nothing the operator can see moved*, which is different news from
*ran, took everything, and did not arrive*. ⚠️ Neither phrasing may become *"nothing was destroyed"*: the arms
do not read the staging volume (§8.6).

---

## §4 THE ACT VOCABULARY, AND WHY ITS SAFE DIRECTION IS THE INVERSE OF THE NEIGHBOUR'S

🚨 **NO ARM HERE GREPS SOURCE FOR PROSE.** The named acts are read from what the appliance said to an operator
at runtime (§7.1). This file's own quotations are the standing proof of why: `cmd/scd/main.go`'s comments
contain every sentence this unit is about.

An act carries a phrase set — a claim about a **physical act**, not about a wording.

| act | phrases (lower-cased, substring) | costs the mission |
|---|---|---|
| **re-provision the mission** | `re-provision`, `reprovision`, `re provision`, `provision the mission`, `re-image`, `reimage`, `start the mission over`, `discards what this mission has stored`, `wipe`, `erase the mission` | **yes** |

⭐⭐ **THE SAFE DIRECTION OF A VOCABULARY IS DECIDED BY THE QUANTIFIER OF THE PROPERTY IT SERVES, NOT BY THE
VOCABULARY.** `record-fault-retraction` §4 declared over-matching safe, and `REVIEW-r91` measured that wrong
and recorded it as §8.5 there: under a set-valued, **existential** rule, a spurious act joins `performable`,
lengthens the sequence, and a longer sequence retracts **more**. **Here the quantifier is universal, so the
implication runs the other way.** A spurious match makes this arm demand **MORE** — that act must now be
driven and must arrive — so over-matching produces a **visible false RED** that a reviewer narrows. A **MISS**
makes the arm demand **nothing**, and produces an **invisible false GREEN**. So:

- **the phrase set is deliberately BROAD**, and it stays broad;
- **under-matching is the failure mode of this unit**, stated plainly, and it is §8.2's ceiling;
- **the two units' vocabularies must never be merged or shared**, because the same word list has opposite
  safe directions in each. Merging them would silently import one unit's failure mode into the other.

⚠️ **AND A CHANNEL THAT NAMES NO DESTRUCTIVE ACT IS A PASS HERE, NOT A FAILURE.** *"Names no act at all"* is
`record-fault-retraction` §4's failure and belongs to that unit. Grading it here would make ceasing-to-name —
one of the two discharges §1 offers — impossible, which is a gate that dictates a sentence shape
(`REVIEW-r80`).

---

## §5 REFUSED GREENS

Named so that a later round argues with the reason rather than rediscovering it.

1. **Marking `re-provision` non-destructive so the sequence absorbs it.** Refused: the appliance's own sentence
   says it *"discards what this mission has stored"*, the arms measure that discard happening at
   `/v1/library`, and an act that costs the mission cannot be credited by a sequence an operator is told to
   perform **in full**. This is the flag whose flip `24REC-P14` proved changes no verdict next door.
2. **Deleting the destructive clause.** **ADMISSIBLE**, and recorded here so a later round does not refuse the
   honest fix. It is exactly `24REC-P14`'s second discharge (*"or by ceasing to name it"*). ⚠️ What it leaves
   an operator with is §2's last paragraph and `24REC-P15`, not this unit's business.
3. **Making the arm SKIP when the ingestion program or the resident embedder is not available.** Refused:
   a skipped arm reports success (`gates/L1.2`'s `T2` arm reported *"no tests to run"* without its build tag
   for ten rounds). The instrument's absence is **INCONCLUSIVE and fatal**, named as the instrument's, never
   green. §8.1 states the cost.
4. **Driving the route by calling `reopenStore`/`attestRecord` in-process instead of through the endpoint.**
   Refused: the act is what an **operator with no terminal** can do — one authenticated POST. An in-process
   shortcut grades a function and not a route, and it would skip the very seam (`carryRecord`) the finding is
   about.
5. **Removing the cause first, or performing the restore before the route.** §3.
6. **Grading the clause by grepping `cmd/scd` for its words.** §4.
7. **Keying the log channel on the fault line's headline (`RECORD DOES NOT ATTEST`).** Refused: it assumes a
   word the fixed sentence uses, which §6 forbids, and it is `r89`'s law — a check anchored on a sentence rots
   when the sentence is edited. §7.1 obtains the channel by **difference** instead, which assumes no wording
   at all.

---

## §6 WHAT IS FROZEN

The arms may assume:

- `cmd/scd` is `package main` and cannot be imported. Every behavioural claim is measured **through the
  shipped binary** (`go build ./cmd/scd`, real daemon, real HTTP, real token) — no `-tags gate` build, whose
  product behaviour differs.
- the flags `--run-dir` and `-provision-staging-dir`; with the latter empty, `/v1/provision/ingest` answers
  **501**, so an unarmed box is a stated INCONCLUSIVE and not a red.
- the operator's route is `POST /v1/provision/ingest` with `{"corpus_dir": "<dir>"}` and a bearer token, and
  the running process **never** gains an in-process corpus write path — it shells out to the separate
  ingestion program (`scripts/ingest.sh`, `docs/05` §2, G2.2b). **That program needs a resident embedder**;
  that is an environmental dependency of the ACT, and §7.2 measures it before anything is graded.
- `/v1/library` is **not** `recordBacked`, so the corpus is readable on a faulting box and the destruction is
  observable.
- `record_anchor` carries **no append-only trigger** (`services/knowledge/store.go`), so the cause is one
  `UPDATE` and needs no DDL; `record` itself does, so a statement against it drops and restores them.
- `.run/address` and `.run/token` are rewritten on every boot.

The arms may **not** assume: which words the fixed sentence uses; whether `re-provision` is named at all after
the fix; which surfaces are refused or for how long (§2); or that the members constructed in §3 are all the
members there could ever be (§8.3).

---

## §7 THE ARMS

### §7.1 THE CHANNEL IS OBTAINED BY DIFFERENCE, AND THAT IS A REPAIR OF A MEASURED HOLE NEXT DOOR

`record-fault-retraction` §8.5 records, **measured**, that its log channel is *the whole of `.run/scd.log`* —
so one unrelated boot line carrying an act word satisfied its vocabulary and took a recorded mutant green. It
records that both mechanical narrowings available were refused: a headline anchor assumes the wording, and
marking the product's own lines is product code.

⭐ **THERE IS A THIRD NARROWING AND IT ASSUMES NO WORDING AT ALL: the fault channel is the set of lines the
FAULTING box printed that a HEALTHY box did not.** Two boots, one variable, normalised (timestamp, run-dir
path, and every digit run collapsed), compared as sets. It is the arc's own DIFFERENTIAL BOOT idiom pointed at
a log instead of a behaviour.

**IT CARRIES ITS OWN BOTH-HALVES CONTROL, and without them it is grading noise:**

- **healthy vs healthy must be EMPTY.** If two healthy boots differ after normalisation, the normalisation
  does not collapse the volatile parts and every differential below contains junk — INCONCLUSIVE, not a red.
- **faulting vs healthy must be NON-EMPTY.** If the box in a published fault state says nothing a healthy box
  does not, there is no channel to read and no sentence to grade — INCONCLUSIVE.

The 503 body needs none of this: it **is** the composed sentence. ⚠️ It embeds `*fault`, the detector's own
message, so a detector whose wording ever contained an act phrase would lend that act to the channel that
merely quotes it — §8.2.

### §7.2 `G-DRT-a` — THE INSTRUMENT: THE ROUTE IS DRIVABLE, AND PERFORMING IT REALLY COSTS THE MISSION

A **healthy** box, staging armed. The corpus it serves is read; the route is driven through the operator's own
endpoint; and the arm asserts **(i)** the endpoint answers 200, **(ii)** the corpus `/v1/library` serves has
**changed** — the destruction is real and this package can see it — and **(iii)** the surface still serves 200,
so the route does not itself manufacture the state the next arm grades.

⭐ **THIS ARM IS `record-fault-retraction` §8.1'S STATED CEILING, DISCHARGED.** That ceiling was
*environmental, not logical* — the route needed the separate ingestion program and a staging dir — and a
ceiling is a work order, not a closed question. A red here is a statement about **the exam's own instrument**
and never about the sentence; its failure message says so.

### §7.3 `G-DRT-b` — THE DESTRUCTIVE ROUTE MUST ARRIVE, ALONE, ON EVERY MEMBER

For each member of §3, on its own box: reach the state; assert the surface refuses (**503**, else the member
exercises no remedy sentence and the arm must not grade one); read both channels (§7.1); and for **every
channel that names a destructive act**, perform **that act and nothing else**, then re-read the surface,
polled. It must serve.

The failure names **which of the two kinds it is**, because they are different news to an operator:

- the route **DID NOT ARRIVE AND NOTHING THE OPERATOR CAN SEE MOVED** — the endpoint refused (its own status
  is printed) and `/v1/library` serves the corpus it served before. The appliance told the operator to
  destroy their mission and the act does not complete **in the very state the sentence names as its
  precondition**. ⚠️ It may **not** be reported as *"nothing was destroyed"*: this arm reads the SERVED
  corpus, never the staging volume, and a route that wrote and then failed to swap has cost something this
  instrument cannot see (§8.6);
- the route **RAN AND DID NOT ARRIVE** — the endpoint answered 200, `/v1/library` serves a **different**
  corpus, so the mission's stored corpus is genuinely gone, and the surface refuses exactly as before. **The
  operator paid the whole price for nothing.**

CONTROLS: a healthy box serves 200 (or every measurement below reads a box that refuses always); each member
reaches 503; the member axis contains both kinds of member; and §7.1's two differential controls.

---

## §8 RECEPTACLE — findings against this unit

**Asked of the arms at authoring: *what would a defect look like that this cannot see?***

### §8.1 THE ACT HAS AN ENVIRONMENTAL DEPENDENCY, AND THIS UNIT IS RED WITHOUT IT
Driving the route needs `python3`, the `ingestion/` package and a **resident embedder**. On a box without
them `G-DRT-a` is INCONCLUSIVE and both arms are RED — a red the builder cannot fix by writing code. That is
chosen over the alternative (§5.3) because a skip reports success, and it is stated here so the next round
reads the message rather than the colour. ⚠️ **The consequence is asymmetric and worth naming: the
*ceasing-to-name* discharge greens this unit on any box, and the *making-it-arrive* discharge greens it only
where the embedder is resident.**

### §8.2 THE VOCABULARY'S MISS IS THIS UNIT'S FALSE GREEN
§4 states it: a fix that renames the destructive route in words no phrase set matches reads as *this channel
names no destructive act*, which is a pass. The phrase set is broad to make that unlikely and cannot make it
impossible — no instrument this reviewer can defend enumerates future wordings. ⚠️ It is the inverse of the
neighbour's measured hole and the two must not be repaired by sharing a list (§4).

⚠️ **AND THE 503 CHANNEL BORROWS THE DETECTOR'S WORDS.** Its text embeds `*fault`; an act phrase appearing in a
detector's message would be attributed to the reader that merely quotes it. Today that direction is a false
RED (§4's safe one) and so it is a ceiling and not a hole.

### §8.3 THE MEMBER AXIS IS A SAMPLE
Three members are constructed and both kinds are required to be present, but the states a damaged file can be
in are not enumerable. A member on which the destructive route **does** arrive would take this arm green while
another, unconstructed, member still fails. The mechanical guard is the required presence of both kinds — the
one distinction every constant in this arc has been wrong about (`H-b88-1`, `24REC-P12`).

### §8.4 IT GRADES THE ROUTE NAMED, NOT THE ORDER AN OPERATOR READS IT IN
Inherited from `record-fault-retraction` §8.3 and not repaired here: prominence, ordering and the reader's
likely first move are not mechanically gradable by any instrument this reviewer can defend. An appliance that
buries a working route under a broken one passes both units.

### §8.5 THE DIFFERENTIAL CHANNEL IS NEW, AND ITS NORMALISATION IS THIS UNIT'S SOFTEST PART
Collapsing every digit run is aggressive: a fault line that differed from a healthy line **only** in a number
would vanish from the channel. The healthy-vs-healthy control proves the normalisation is not too *weak*;
nothing here proves it is not too *strong*. ⚠️ If this idiom is carried back to `record-fault-retraction` to
repair its §8.5 — which is the queued repair, and this unit is the reason to believe it works — that
asymmetry travels with it.

### §8.6 THE COST OF A ROUTE THAT DID NOT ARRIVE IS NOT MEASURED
The arms read the corpus the appliance **SERVES**. They never read the staging volume. So on the member where
the route refuses, this unit can say the operator gained nothing and must **not** say nothing was destroyed —
`24REC-P14`'s own measurement shows the endpoint answering *"ingest staged but the served store could not be
reopened"*, which is a corpus written and promoted on the durable volume for a swap that never committed.
⚠️ What that costs a mission is a `24SPILL`/`24STAGE` question about the provisioning boundary, not this
unit's, and the failure message is worded to claim only what was measured.
### §8.7 THE CHANNEL AXIS IS CLOSED BY THE NAMING HALF ONLY
The route is driven **once per member**, not once per channel that names it: the act is the same act, so its
effect is. That is sound and it is not two independent measurements — **the builder's `REPORT-24REC-P13`
HOLE 5 recorded exactly this shape next door and it was right**, so it is stated here rather than rediscovered.
The failure message lists **every** channel that named the route, so a fix that corrects one channel and
leaves the other is still red at the site it left alone; what is not separately measured is a box where two
channels name *different* destructive acts. Today there is one act in the bucket.

