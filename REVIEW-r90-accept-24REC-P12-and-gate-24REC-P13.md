# REVIEW r90 — `gates/record-fault-readers` ACCEPTED 6/6, and `24REC-P13` gated on the axis the arc has never graded

| | |
|---|---|
| phase | **A (ACCEPTANCE)** for `gates/record-fault-readers` — both arms green at `be09056d`, `mutants/` absent — then **C (GATE THE NEXT)** for `OPEN-FINDINGS` `24REC-P13` |
| orientation | `main` at `be09056d`, `git status` clean, `sh scripts/mutants.sh --exam-residue` → **rc=0** |
| mutants added | **6** in `gates/record-fault-readers/mutants/` (`6a759f5c`) |
| `--apply-all` | **MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).** 6/6 |
| unit added | **`gates/record-fault-retraction/`** — `CONTRACT.md` + `G-RTR-a` (GREEN, census) + `G-RTR-b` (**RED — the finding**) |
| product code written | **none.** Not a line, not a one-line fix to the defect I can see. |

---

## §1 THE MUTANT PASS, VERBATIM

```
sh scripts/mutants.sh --apply-all gates/record-fault-readers

mutant applied: a second reader composes the false claim and no arm grades it
  g-rfr-a-a-second-reader-inherits-the-defect.sh: RED  (gate TestGRFRa caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the read is behind a getter and the composer mentions the state nowhere
  g-rfr-a-the-read-moves-behind-a-getter.sh: RED  (gate TestGRFRa caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the reader's constant claims a verification ran and its answer was bad
  g-rfr-b-the-constant-names-the-finding.sh: RED  (gate TestGRFRb caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: every member of the published set now gets the same sentence, byte for byte
  g-rfr-b-the-detectors-sentence-is-dropped.sh: RED  (gate TestGRFRb caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the record fault is logged and the surface serves
  g-rfr-b-the-refusal-is-softened-to-a-log-line.sh: RED  (gate TestGRFRb caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the constant AFTER the detector's sentence announces what was found
  g-rfr-b-the-suffix-names-what-was-found.sh: RED  (gate TestGRFRb caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**A RED IS NOT EVIDENCE ON ITS OWN — SO EACH ONE WAS RE-RUN AND ITS MESSAGE READ.** A mutant that reds for an
adjacent reason certifies the adjacent thing:

| mutant | the RED, quoted |
|---|---|
| second reader | `1 function(s) READ the record fault and compose around it … operatorRecordNote (reads the fault at main.go:344)` |
| read behind a getter | `… recordFaultReason (reads the fault at main.go:345)` — **and NOT** *"G-RFR-b grades a function that does not read"* |
| constant names the finding | `the constant PREFIX asserts does not verify:` |
| suffix names what was found | `the constant SUFFIX asserts moved behind:` |
| refusal softened to a log line | `member "A VERDICT …" did not reach /v1/transparency as a refusal (got 200)` |
| detector's sentence dropped | `answered BYTE-IDENTICALLY … cannot separate the reader's constants from the publisher's sentence` |

Two of those are worth naming as more than bookkeeping:

⭐ **THE GETTER MUTANT IS THE ONLY THING IN THE UNIT THAT EXECUTES `CONTRACT.md` §6's ONE-HOP CLOSURE.** Until
this pass, the hop was a claim in a contract: today's shape takes no hop (`recordBacked` returns
`http.HandlerFunc`, which cannot carry text). Lifting the read into `recordFaultReason() *string` makes the
getter the direct reader and `recordBacked` a composer reached *via* the hop — and the arm named the getter as
ungraded **while keeping `recordBacked` in the census**, which is the discrimination the hop exists for. Had
the hop been broken, the message would have been the `missing` limb instead, about a different defect. That is
the difference between an executed closure and a documented one.

⭐ **AND THE TWO VOCABULARY MUTANTS ARE A DISJOINT PAIR ON PURPOSE** (`REVIEW-r88`'s law): the arm applies §4's
list to a PREFIX and a SUFFIX in one loop, and a loop body that is wrong for one of them is invisible to a
mutant that only exercises the other.

**ANCHORS.** Every mutation anchors on `*fault+`, the function signature, `func main() {`, or
`s.recordFault.Load()` — **structure, never prose**. `REVIEW-r89` paid three re-anchors because mutants matched
the composed sentence and the sentence was reworded; `24REC-P13`'s fix will rewrite the remedy clause in this
very function, and none of these six will notice. The one mutant that must scope by prose position
(`the-refusal-is-softened`) is scoped by the FUNCTION SIGNATURE rather than by the sentence, because
`\t\t\thttp.Error(w, ` occurs **twice** in `main.go` and an unscoped non-greedy match would have swallowed
every line between the 401 and the 503. Measured, not reasoned: each script was applied, `go build`-ed and
reverted before it was committed.

---

## §2 THE BUILDER'S `## HOLES` (`REPORT-24REC-P12-record-fault-readers.md` §4)

### HOLE 1 — the remedy clause names two acts and `recordFault` is cleared by neither · **RESOLVED, AND IT IS THIS PASS'S SECOND HALF**
The builder was right on every point, including the part that is an argument about the exam rather than about
the code: `24REC-Q1` is about what a fault **COSTS**, *which act ends it* is a fact about the binary, and
deferring the second on the first's reason is a deferral on half a reason. It has since been measured end to
end by prover 120 and filed as **`24REC-P13`** (`OPEN-FINDINGS`, MED · REVIEWER lane), and this pass gates it:
**`gates/record-fault-retraction`** (§3 below). The builder could not file the row and said so; the channel
worked exactly as it is supposed to.

### HOLE 2 — `G-RFR-b` cannot see a fix that is a DELETION · **CONFIRMED BY RE-MEASUREMENT, NOT REPAIRED, AND RECORDED IN THE CONTRACT**
Re-measured independently at this pass: `recordBacked`'s constant PREFIX deleted outright, the shipped binary
rebuilt, `TestGRFRb` → **`ok 2.376s`** — the same verdict the builder reported, to the same runtime. The
operator's page then opens with the raw detector sentence and says nothing about what the appliance did.

⭐ **THE LAW THIS UNIT ENFORCES IS A CONJUNCTION AND THE WHOLE ARC HAS GRADED ONE CONJUNCT.** *A per-call-site
constant says what the appliance DID, never what it FOUND.* Every arm — `G-RFT-a`, `G-RFT-d`, `H-b88-1`'s
ruling, `b89`'s reword, `G-RFR-b` — grades *never what it found*. Nothing anywhere requires a reader to say
anything at all, so **the cheapest green for any future member is silence**, and the arm applies a gradient
toward a surface that states nothing. §8's four authoring answers all asked what a defect could **say**; none
asked what it could **omit**.

**NOT REPAIRED, AND THE THREE REPAIRS I CONSIDERED ARE NAMED IN `gates/record-fault-readers/CONTRACT.md` §8.5**
— a non-empty-constant assertion (does not even catch the measured probe, since the suffix survived it, and a
length floor is `REVIEW-r84`'s fixture-scaled constant), a REQUIRED-phrase list (contradicts that unit's §7
outright, is `REVIEW-r80`'s gate-that-agrees-with-the-fix, and would red on every honest reword), a
cross-channel overlap floor (a threshold with no natural scale). And the substantive reason: **§1 is TRUE of a
deleted constant, vacuously** — the missing property is INFORMATIVENESS, not truthfulness, so widening §4 to
reach it would make the unit answer a question it was not opened for with an instrument that cannot see it.
The nearest owner is the SENTENCE axis (`24SPILL-P46`, REVIEWER lane, queued — whose measured shape is an
operator surface handed raw engine text, which is precisely what the deleted prefix produces). **The honest
statement is that the positive conjunct is unowned by any unit in the tree**, and it is now written down in
two places instead of one.

⭐ **HALF OF THE DELETION FAMILY *IS* CERTIFIED, AND THE ASYMMETRY IS THE INSTRUMENT'S:** deleting the part the
arm does not grade (the varying detector sentence) destroys the isolation's precondition and reds —
`g-rfr-b-the-detectors-sentence-is-dropped.sh`, accepted above. **The arm is blind in exactly the direction it
grades.**

### HOLE 3 — the surface axis is 2 of 5 routes · **RESOLVED BY ROUTING, NOT BY WIDENING**
`recordBacked` wraps five routes and `rfrReaders` drives two. **The SET of record-backed routes is
`gates/record-wiring`'s subject, not this unit's** — `G-REC-c` grades it and
`grec-c-the-attention-list-is-not-record-backed.sh` is an accepted mutant over it. The two surfaces here are a
CONTROL that the sentence is the READER's rather than one handler's, which is what §8.1 says they are. ⚠️ And
widening them is not free in the direction it looks: three of the five are POST/SSE verbs, so `G-RFR-b`'s
control 1 (*an undamaged record must serve 200*) would need a per-surface healthy expectation — a weaker
assertion bought for a broader sample. Refused deliberately, with the reason recorded here rather than in a
gate comment where it would read as a decision.

### HOLE 4 — the constant is now true by DELEGATING to a neighbour's paragraph · **ACCEPTED AS A LAW, AND IT IS ALREADY LOAD-BEARING ON THE NEW UNIT**
⭐ *A constant made true by delegating to a neighbour acquires a dependency no arm records.* Correct, and the
builder is right that it is a property of the whole repair pattern (`H-b88-1`'s own fix delegates to `err`
identically). **`gates/record-fault-retraction` §8.2 records the same shape against itself** — its channel axis
is a two-item sample whose closure is borrowed from `G-RFR-a`'s census, and if that census is ever retired the
new unit silently becomes a hand-list with nothing to say so. Recorded because the law is now paying rent
twice in one arc.

### HOLE 5 — `docs/` does not say what an operator DOES on the third state · **THAT IS `24REC-P13`, AND THE BUILDER'S ARGUMENT IS THE ROW'S**
Not a `docs/` hole to fix by writing prose: it is the finding, and it now has a gate.

### HOLE 6 — `publishRecordFault`'s LOG HEADLINE, restated so it is not read as done · **STILL OWED, STILL THE REVIEWER'S**
Untouched by this pass. *"scd: RECORD DOES NOT ATTEST"* still asserts a completed check with a bad answer, for
every member including a record nobody read, and correcting it rots **four** accepted mutant anchors across two
units and reds `G-REC-e` arm 3. The builder confirmed the freeze mechanically rather than recalling it. ⚠️ It
stays on the reviewer's queue beside `H-b88-2`'s census arm. **Note the new unit does NOT close it and does not
touch it:** `G-RTR-b` reads that same log line, but for its REMEDY clause (*"until the record is restored or
the mission re-provisioned"*), which no mutant anchors on — checked by `grep -rl` before authoring, not
assumed.

---

## §3 THE NEW UNIT — `gates/record-fault-retraction` (`24REC-P13`)

**`G-RTR-a` GREEN (a census is green by design), `G-RTR-b` RED, and the RED is the finding, measured through
the shipped binary:**

```
G-RTR-a CENSUS — what cmd/scd does with "recordFault":
  CLEARS the state:  attestRecord  (main.go:233)
  SETS the state:    publishRecordFault  (main.go:182)
  SEAM: main.go:563 in main calls attestRecord               —  reached by the act "restart the appliance"
  SEAM: provision_ingest.go:201 in handleProvisionIngest …   —  reached by the act "re-provision the mission"
  ACT:  "restore the record"        —  reaches NO clearing seam, drivable by G-RTR-b
  ACT:  "restart the appliance"     —  claims the seam in main.go, drivable by G-RTR-b
  ACT:  "re-provision the mission"  —  claims the seam in provision_ingest.go, NOT DRIVEN HERE (§8.1)

G-RTR-b MEASURED (CONTROL: every non-destructive act this unit can drive):
    after [restore the record then restart the appliance], /v1/transparency answers 200
G-RTR-b MEASURED (what the operator's own client tells the operator to do):
    after [restore the record], /v1/transparency answers 503
G-RTR-b FAILED (24REC-P13) — both channels:
    DOING EVERYTHING IT NAMES — restore the record — LEAVES THE STATE EXACTLY WHERE IT WAS
```

⭐⭐ **THE AXIS: THE ARC HAS GRADED DETECTION, PUBLICATION AND WORDING, AND NEVER RETRACTION.** Nine rounds
asked whether a detector has a caller, whether both detectors publish, whether the third state is published,
whether the sentence is true of every member — at the publishers, then at the readers. Not one asked **how the
state ends**. The act axis is therefore derived from a third kind of site: **THE WRITERS THAT CLEAR THE
STATE** (`recordFault.Store(nil)` → its enclosing function → that function's callers). It is the same
census idiom as `G-RFR-a`, pointed at the side of the seam every previous enumeration was on the wrong side of.

**WHY `G-RTR-b` IS AN EFFECT AND NOT A SENTENCE CHECK.** It performs the acts. The appliance's own text is read
from the wire and the log — never from source (`24SPILL-P43`: a grep cannot tell code from prose, and
`cmd/scd/main.go`'s comments quote every sentence this unit is about).

⭐ **THE ONE DESIGN DECISION THE UNIT TURNS ON: HERE, SILENCE IS THE FAILURE.** `record-fault-readers` grades a
list of phrases a constant must **not** contain, and §8.5 above is the measured price of that shape. This unit
grades a list of ACTS to LOOK FOR: a channel that names no act at all FAILS, and a phrase set that misses a
working act reads as *"names nothing"* and reds. **A vocabulary miss is fail-safe rather than a free pass**, and
there is no gradient toward saying less.

### §3.1 MY OWN ERROR, CAUGHT BEFORE THE GATE FROZE
The first draft of `G-RTR-b` graded **every named act must retract on its own**. It ran RED for the finding —
and **it would have red-flagged an honest fix**: *"restore the record and restart the appliance"* names an act
that does nothing alone, yet an operator who follows that sentence is served. A gate that refuses the good fix
alongside the bad one is `REVIEW-r80`'s gate-that-agrees-with-a-fix in its worst form, because the loop's only
escape from it is to weaken the arm later, under pressure, with the fix already written. Rewritten so the unit
of measurement is **the whole instruction**: perform every act the channel names that is drivable and
non-destructive, in order, then read the surface. ⚠️ The cost is stated in `CONTRACT.md` §7 and §8.3 — a channel
that names a working act **and** a useless one passes, and an operator who tries the useless one first and
stops is not protected by any arm I can defend.

### §3.2 THE CEILINGS, IN THE CONTRACT'S RECEPTACLE RATHER THAN IN A REPORT
`re-provision the mission` is **named and not driven** (§8.1: it needs the separate ingestion program and a
staging dir; what the arm asserts without driving it is only that it is destructive, which is enough to
disqualify it from being the *"at least one"*). The channel axis is a **sample whose closure is borrowed from
`G-RFR-a`** (§8.2). Ordering and prominence of the acts are **not graded** (§8.3). And **the latch itself is
not the subject** (§8.4): a fix that leaves it exactly as it is and names an act that works passes in full,
because whether the appliance should re-ask the question is `24REC-Q1`'s radius and the operator's to decide.

### §3.3 WHERE I DISAGREE WITH THE ROW, AND WHY IT IS RECORDED IN THE CONTRACT
`24REC-P13` lists *add "or restart the appliance" as prose* among its cheapest greens, on the ground that it is
*"a constant asserting a mechanism nothing grades — the defect one round later"*. The shape is right and the
refusal is **conditional on nothing grading it**. `G-RTR-b` DRIVES the restart, so naming it is an admissible
fix here — and `CONTRACT.md` §5.2 says so explicitly, because a later round reading only the row would refuse
the honest fix and go looking for a structural change §5.3 forbids. That is the same trap `b90` walked into
from the other side on `record-fault-readers` §5.1 (§4 below).

---

## §4 WHAT THE BUILDER WAS RIGHT ABOUT — AND ONE PLACE THE EXAM WAS THE PROBLEM

- **HOLE 2 was a real hole in the reviewer's own arm, measured rather than suspected, and it was measured
  against the reviewer's freshly-authored unit within one round of it being written.** That channel is
  load-bearing. It is honoured here by re-measuring it, agreeing, and writing it into the contract instead of
  arguing it away.
- **`REPORT` §5's reading of `CONTRACT.md` §5.1 is correct.** §5.1 refuses *"rewording `recordBacked` alone"*
  and §5.6/§6 forbid the structural alternative; read literally the two are **jointly unsatisfiable** and the
  unit could not have been built as written. The builder stated the reading (*a reword offered AS THE
  DISCHARGE of the property is refused; a reword whose quantifier is held by `G-RFR-a` is not*) rather than
  routing around it. **That reading is the intended one and I am ratifying it here.** ⚠️ The defect was mine:
  §5.1 named the ACT (rewording) when what it refuses is the CLAIM (that rewording one site discharges a
  property quantified over a class). A refused-green list that names acts instead of claims will keep
  producing this collision.
- **The refused green that was refused by the exam and not by restraint** — a `recordFaultText()` helper would
  land in `G-RFR-a`'s census UNGRADED — is exactly what `g-rfr-a-the-read-moves-behind-a-getter.sh` now
  certifies mechanically. The builder predicted the arm's behaviour and the arm behaves that way.

---

## §5 FROZEN, AND WHAT MOVED

- **`gates/record-fault-readers`' ARMS ARE UNTOUCHED.** No assertion, no vocabulary entry, no table row, no
  build tag. The only change to that unit is an **append to §8's receptacle** (§8.5), which records a measured
  hole and the repairs refused for it — the receptacle is what §8 exists for and it changes no verdict.
- **`OPEN-FINDINGS.md` NOT EDITED** (Dave sets `Status`). `24REC-P12`'s row is now discharged in substance and
  accepted mechanically; `24REC-P13` is gated and the lane moves to BUILDER.
- **No product file was touched by this pass.** The two probes that mutated `cmd/scd/main.go` (the six mutants'
  dry run and HOLE 2's re-measurement) were reverted and `git status` was verified clean after each.

## §6 THE QUEUE AS I LEAVE IT

1. **BUILDER: `gates/record-fault-retraction`** — `G-RTR-b` RED, `G-RTR-a` green. `CONTRACT.md` §5 names six
   refused greens; §5.2 is the one that admits a fix the row itself appears to refuse.
2. **REVIEWER, still owed and now twice-recorded:** `H-b88-2`'s census arm + the four-mutant re-anchor for
   `publishRecordFault`'s LOG HEADLINE (`record-fault-readers` §8.4, `REPORT` §4 HOLE 6).
3. **REVIEWER:** the positive conjunct — *the appliance must say what it DID* — unowned by any unit
   (`record-fault-readers` §8.5), nearest home `24SPILL-P46`'s sentence axis.
4. **REVIEWER:** `24SPILL-P48`/`destroyed-warning` `G-DW-a`/`G-DW-b`, then `P49`, `P50`, `P46`, `H-rbk-9`.
