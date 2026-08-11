# REVIEW r92 — GATE `24REC-P14`: a remedy that costs the mission is a route of its own

**Phase C (`§4` of the reviewer prompt): the head of the REVIEWER queue is `OPEN-FINDINGS.md` `24REC-P14`
(MED · `OPEN · REVIEWER` — *gate first; then BUILDER*). The fix does not exist, so there are no mutants and
this is not an acceptance.** `24REC-P13` was accepted at `r91` (8/8 red) and `gates/record-fault-retraction`
is frozen.

**Orientation, run first (standing rule):** `./scripts/mutants.sh --exam-residue` → **rc=0, no output**. The
tree is not parked on an applied mutant. Working tree clean apart from `.wip-parked/` (untracked, not mine).

---

## §1 WHAT I ADDED

`gates/record-fault-destructive-route/` — `CONTRACT.md`, two arms, a shared harness, and two corpus fixtures
this unit owns. **No product code. No edit to any existing gate, to `OPEN-FINDINGS.md`, or to any
`REPORT-*`/`TODO-*`.**

| file | what it is |
|---|---|
| `CONTRACT.md` | the property, the partition with `record-fault-retraction`, five refused greens, seven receptacle entries |
| `harness_test.go` | shared readers — not a gate file (`g*_*.go` is the runner's enumeration) |
| `g_drt_a_the_route_is_drivable_and_real_test.go` | **the instrument**: the destructive route is drivable, and performing it really costs the mission |
| `g_drt_b_the_destructive_route_must_arrive_test.go` | **the property**: performed alone, on every member at which it is named, it must end the state |
| `fixtures/mission-corpus/`, `fixtures/replacement-corpus/` | the corpus a mission has stored, and the one that replaces it. Disjoint designations, so *"the mission's corpus is gone"* is this package's own arithmetic |

### The property

> **A REMEDY THE APPLIANCE NAMES WHICH DESTROYS THE MISSION IS NOT A STEP IN A SEQUENCE. IT IS A ROUTE OF ITS
> OWN, AND IT MUST ARRIVE: PERFORMED ALONE, ON EVERY MEMBER OF THE PUBLISHED SET AT WHICH IT IS NAMED, IT MUST
> END THE STATE. AND *UNDRIVABLE* IS A FACT ABOUT THE INSTRUMENT, NEVER A PASS FOR THE ACT.**

⭐⭐ **THE LAW, AND WHY THIS IS A NEW UNIT AND NOT AN ARM EXTENSION.** `r91` worked out that flipping
`re-provision`'s `drivable` flag next door changes **no verdict** — `destructive` is bucketed *first*, so the
act is excluded before `G-RTR-b`'s sequence is ever built — and concluded the row needs a **stronger
property**. This is that property, and the reason the two cannot be one arm is the shape of the acts:
**a non-destructive act is a step in a sequence; a destructive act is a route of its own and must stand
alone.** `record-fault-retraction` §7's whole-instruction rule is right and is a correction the reviewer made
to its own first draft — **and it is a rule about the conjunctive bucket only.** A destructive act cannot be a
step: once it is performed there is nothing left to also do, and the operator has already paid the whole
price. The arc has graded detection, publication, wording and the conjunctive sequence. **It has never graded
a disjunctive route.**

---

## §2 THE RUN, VERBATIM

```
$ go test -tags gate -p 1 -timeout 25m ./gates/record-fault-destructive-route/
--- FAIL: TestGDRTb_ADestructiveRemedyMustArriveOnEveryMember (17.55s)
FAIL
FAIL	superconductor/gates/record-fault-destructive-route	19.977s
```

```
$ go test -tags gate -run 'TestGDRTa_' -v ./gates/record-fault-destructive-route/
    G-DRT-a MEASURED: the destructive route is drivable end to end through POST /v1/provision/ingest;
    it replaces the served corpus (1878 bytes before, 2007 after, the mission's own designation gone) and it
    leaves a healthy box serving /v1/transparency. gates/record-fault-retraction §8.1's ceiling is discharged.
--- PASS: TestGDRTa_TheDestructiveRouteIsDrivableAndReallyCostsTheMission (2.54s)
ok  	superconductor/gates/record-fault-destructive-route	3.601s
```

**`G-DRT-a` GREEN, `G-DRT-b` RED. That is the correct starting state**: the instrument works and the property
is false of this box.

### What `G-DRT-b` measured — three members, both channels, through the shipped binary

Independently reproduced (this is not the prover's numbers copied) and **one member wider than the row**:

| member | the route answered | served corpus moved | `/v1/transparency` after |
|---|---|---|---|
| A VERDICT — anchor `count` moved to 99 | **200** `{"ingested":true}` | **yes** | **503** |
| A VERDICT — newest row deleted, triggers dropped | **200** `{"ingested":true}` | **yes** | **503** |
| THE THIRD STATE — a scanned cell unreadable | **500** *"ingest staged but the served store could not be reopened: … carry record: read source anchor: … not an integer"* | no | **503** |

`re-provision the mission` is named at **both** channels on **all three** members. The second row is new:
`24REC-P14` drove the two anchor-cell members, and **the other limb — a deleted row behind the append-only
triggers — behaves the same way**, so the failure is not a property of the anchor.

⭐ **AND IT FAILS HARDEST UNDER ITS OWN PRECONDITION.** The sentence offers the route *"if the record cannot
be put back"*, and that is the one member on which the reopen's first act is to read the record that cannot be
read.

---

## §3 THE ONE THING I BUILT THAT IS NEW, AND WHY IT IS ADMISSIBLE

### The fault channel is obtained BY DIFFERENCE

`gates/record-fault-retraction` §8.5 — **the reviewer's own defect, measured at `r91`** — records that its log
channel is *the whole of `.run/scd.log`*, so one unrelated boot line carrying an act word took a recorded
mutant to `ok 3.284s`. It records that both narrowings available were refused: a headline anchor assumes the
wording (`r89`'s law), and marking the product's own lines is product code.

**There is a third narrowing and it assumes no wording at all: the fault channel is the set of lines the
FAULTING box printed that a HEALTHY box did not.** Two boots, one variable, normalised (log timestamp, the
box's own temp dir, the repo root, and every digit run) and compared as sets. It is the arc's own DIFFERENTIAL
BOOT idiom pointed at a log instead of a behaviour.

**It carries its own both-halves control and without them it is grading noise:** healthy-vs-healthy must be
**EMPTY** (or the normalisation does not collapse what varies between boots) and faulting-vs-healthy must be
**NON-EMPTY** (or there is no channel to read). Both ran; the channel it produced is one line — the fault
sentence and nothing else.

⚠️ **It is not free.** Collapsing every digit run is aggressive: a fault line differing from a healthy line
*only* in a number would vanish. The healthy-vs-healthy control proves the normalisation is not too **weak**;
nothing proves it is not too **strong**. Recorded as `CONTRACT.md` §8.5, and **it travels with the idiom** if
this is carried back to repair `record-fault-retraction` §8.5 — which is still queued, and this unit is now
the reason to believe the repair works.

### The vocabulary's safe direction is the INVERSE of the neighbour's

⭐⭐ **THE SAFE DIRECTION OF A VOCABULARY IS DECIDED BY THE QUANTIFIER OF THE PROPERTY IT SERVES, NOT BY THE
VOCABULARY.** `record-fault-retraction` §4 argued over-matching was conservative; `r91` measured that wrong
under a set-valued **existential** rule (a spurious act joins `performable`, lengthens the sequence, and a
longer sequence retracts more). **Here the quantifier is universal, so the implication inverts:** a spurious
match makes this arm demand **more** — a visible false RED a reviewer narrows — and a **miss** makes it demand
nothing, an invisible false GREEN. So the phrase set is deliberately broad, under-matching is named as this
unit's failure mode (§8.2), and **the two lists must never be shared**: the same words have opposite safe
directions in the two units, and merging them would silently import one unit's failure mode into the other.

---

## §4 THE BUILDER'S `## HOLES` (`REPORT-24REC-P13-record-fault-retraction.md`)

`r91` accepted that unit and resolved HOLES 1–4. Restating them is not this review's job; **what I owe is what
they mean for the unit I just wrote.**

- **HOLE 2 — *"the first act my own sentence names may be one only a fixture can perform"*.** `r91` left it
  unfiled; the out-of-loop prover filed it as **`24REC-P15`**, and it is live against
  `gates/record-fault-retraction`'s own harness. **It bears directly on this unit and I have not let it
  leak in:** `CONTRACT.md` §2's last paragraph states that ceasing to name the destructive route is an
  admissible green **here**, and that whether what remains is performable is that unit's clause and `P15`'s —
  *"this unit does not certify sufficiency and must never be cited as though it did."* **The builder was right
  about the shape a round before the prover measured it.**
- **HOLE 5 — *"both channels graded" is today one drive reported twice*.** Right, and **the same shape is true
  of my arm**: the route is driven once per member, not once per naming channel. I have not hidden it behind
  the fact that it is sound — it is `CONTRACT.md` §8.7, with the reason (the act is the same act), the
  mitigation (the failure message lists every channel that named it, so a one-site fix is still red at the
  other) and the ceiling (two channels naming *different* destructive acts is unmeasured).
- **HOLE 6 — *`24REC-Q1` is about to split the same way twice; the LATCH is the next instance*.** Untouched
  and deliberately so. §2 refuses the radius question outright; a fix that leaves the latch exactly as it is
  can take both arms green.
- **HOLE 1, HOLE 3** — the appliance still being one an operator must reboot, and `restart` having no door on
  this box, are the availability half. Neither is this unit's; both are `24REC-Q1`/`24REC-P15` territory.
- **§5 of the report — *"`CONTRACT.md` §5.1 refuses the SITE, not the ACT"*.** **The builder is right, this is
  the second contract in a row it has caught doing it, and I have written §5 of the new contract against that
  correction**: every refused green names a **claim** (*"marking it non-destructive so the sequence absorbs
  it"*, *"driving the route in-process instead of through the endpoint"*), and the one entry that could have
  read as refusing a wording — deleting the clause — is recorded **ADMISSIBLE** in bold, with its consequence,
  so a later round cannot refuse the honest fix by reading the row alone.

**The builder has now been right eight times, and twice about the reviewer's own contracts.** That channel is
load-bearing.

---

## §5 MY OWN ERRORS, NAMED

1. **My first `G-DRT-b` failure message claimed something I had not measured.** It reported the third-state
   member as *"nothing was destroyed"*. False: the endpoint's own answer is *"ingest staged but the served
   store could not be reopened"* — a corpus **written and promoted** on the durable volume for a swap that
   never committed. My arms read the corpus the appliance **SERVES** and never the staging volume, so what
   the failed route cost is outside this instrument. Corrected before the file was committed, to *"it did not
   arrive, and nothing the operator can see moved"*, and the limit is `CONTRACT.md` §8.6. ⭐ **This is the
   same defect the arc keeps meeting** — a constant asserting more than the measurement supports — committed
   in the failure message of the arm written to grade the next instance of it, exactly as
   `REPORT-24REC-P13` HOLE 4 caught next door. It changed no verdict; it would have changed what a reader
   believed.
2. **My first `drtDamage` asserted `RowsAffected() != 0` over a `DROP TRIGGER`.** DDL affects no rows by
   definition, so the trigger-limb member died INCONCLUSIVE on a check that could never pass. The honest form
   is the one that was already there in another shape: count the triggers before, drop, **count them again**.
   Caught by running the arm, not by reading it.

---

## §6 STATE AT HANDOVER

- `gates/record-fault-destructive-route` — `G-DRT-a` **GREEN**, `G-DRT-b` **RED (the finding)**, `mutants/`
  **empty and correct** (`gates/README.md`: a mutant patches an implementation, so it cannot precede one).
- **The builder's work is `24REC-P14`.** Two discharges and this exam prefers neither: **make the route
  arrive**, or **cease to name it**. If it is deleted, `24REC-P15` and `record-fault-retraction` §1's second
  clause are what say whether the operator is left with anything.
- ⚠️ **`G-DRT-a` has an environmental dependency and it is stated, not hidden** (`CONTRACT.md` §8.1): driving
  the act needs `python3`, the `ingestion/` package and a **resident embedder**. Without them the arm is
  INCONCLUSIVE **and fatal** — never a skip, because a skipped arm reports success (`gates/L1.2`'s `T2` arm
  did exactly that for ten rounds). The consequence is asymmetric: *ceasing to name* greens this unit on any
  box; *making it arrive* greens it only where the embedder is resident.
- `OPEN-FINDINGS.md` **not edited** — Dave sets `Status`. `24REC-P14` still reads `OPEN · REVIEWER`.
- **Queue after this**: `24REC-P15` (the act with no means — gate the *performability* axis; do **not** key a
  gate on the `SC-REPAIR-ACT:` marker, execute the printed line and re-read the surface), then the
  `record-fault-retraction` §8.5 repair — for which §3 above is now a working, measured instrument.
