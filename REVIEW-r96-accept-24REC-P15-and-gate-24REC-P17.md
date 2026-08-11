# REVIEW r96 — `gates/record-fault-performable-act` IS ACCEPTED (5/5 RED), AND THE ACT THAT CREATES WHAT IT ADJUDICATES IS NOW GATED

**Phase A (acceptance) on `gates/record-fault-performable-act`, plus the live REVIEWER-lane row `24REC-P17`,
plus the one red in the tree the builder handed back.** Nothing product-side was touched by this pass.

| | |
|---|---|
| accepted | `gates/record-fault-performable-act` — **five mutants, 5/5 RED, each GREEN before its mutation** |
| gated | **`G-PRF-e`** for `OPEN-FINDINGS` `24REC-P17` (HIGH) — **RED at authoring, both cells** |
| repaired | `gates/sealed-exit-seam` `G-SXS-b` — `RepairRecordAnchor` is **DRIVEN**, not excluded. Unit **green, 83.893s** |
| commits | `11285802` (SXS), `c64b1263` (mutants), `c8fdf466` (`G-PRF-e`) |

---

## §1 THE BASELINE, FIRST, BECAUSE A REPORT IS NOT EVIDENCE

`REPORT-24REC-P15` says all four arms are green. **Measured before anything else in this pass:**

```
ok  	superconductor/gates/record-fault-performable-act	12.079s
```

`--exam-residue` rc 0 at orientation, and again after every mutant run below.

---

## §2 THE RED THE BUILDER HANDED BACK — `G-SXS-b`, AND IT IS DRIVEN RATHER THAN EXCLUDED

**The builder was right to hand it back and right not to touch it.** `REPORT-24REC-P15` HOLE 2: *"`G-SXS-b` IS
RED AND THE REMEDIATION IS IN `gates/`. This is the only red in the tree that this pass caused, and it is a gate
working."* That is the separation holding in the direction that costs the builder something — the cheapest green
available to it was one line in `censusExclusions`, and it did not take it.

⭐ **AND THE ARM WAS RIGHT TOO, WHICH IS THE PART WORTH RECORDING.** `G-SXS-b` exists because a hand-written
seam list is a sample of a class, and its own mutant
(`g-sxs-b-a-new-exit-joins-the-package-unseamed.sh`) says in terms that *a list cannot notice a member added
after it was written*. A new exported error-returning exit of `services/knowledge` joined the census **the
moment it existed**, exactly as predicted, without anyone remembering that arm was there.

**DRIVE, NOT EXCLUDE, and the reason is the exit's own comment** (`record_repair.go:91-96`): *"an EXPORTED,
ERROR-RETURNING, OPERATOR-FACING exit of this package — its return is rendered straight onto the operator's
screen by `cmd/scd`'s dispatch"*, invoked in precisely the state where the stored bytes did not come back. An
exclusion would have been a reviewer decision that the loudest possible counter-example does not count.
`driveEveryExit` now calls it on **its own throwaway copy of the damaged working image** (it writes; a shared
copy would have changed a reading taken above it), with the **plaintext work image** as the argument — the
correction that arm already paid for on `knowledge.Open`.

**A change to a frozen accepted unit, so the reason is recorded in `gates/sealed-exit-seam/CONTRACT.md` §8 row
4, and the unit is re-executed rather than assumed to survive it:**

```
ok  	superconductor/gates/sealed-exit-seam	83.893s      (all five arms, 13 pages × 20 exits)
G-SXS-b PASS: 25 exported error-returning exit(s) of services/knowledge, parsed from source;
              19 driven by this unit, 6 declared excluded with a recorded reason.
```

⭐ **AND ITS EIGHT MUTANTS ARE RE-EXECUTED AGAINST MY OWN EDIT, BECAUSE THAT IS WHAT THE CONTRACT ROW PROMISES** —
*every fix is a candidate rot event for every mutant in the tree, and nothing notices* (`H-r46-1`):

```
$ sh scripts/mutants.sh --apply-all gates/sealed-exit-seam
  g-sxs-a-the-boot-comes-off-the-seam.sh: RED               (GREEN before the mutation)
  g-sxs-a-the-promotion-front-door-comes-off-the-seam.sh: RED
  g-sxs-a-the-unsealed-reload-is-seamed-per-return.sh: RED
  g-sxs-a-the-withheld-cause-is-thrown-away.sh: RED
  g-sxs-b-a-new-exit-joins-the-package-unseamed.sh: RED
  g-sxs-c-the-keyed-marker-is-never-written.sh: RED
  g-sxs-d-the-boot-answers-everything-with-one-paragraph.sh: RED
  g-sxs-e-the-seam-is-a-return-and-not-the-exit.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**8/8, nothing rotted, `--exam-residue` rc 0 after it.** ⚠️ Note what this also proves about the census arm: with
`RepairRecordAnchor` now driven, `g-sxs-b-a-new-exit-joins-the-package-unseamed` **still reds** — the arm did not
become satisfiable by one more name on a list.

---

## §3 THE MUTANT PASS — VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-performable-act
  g-prf-a-the-means-is-never-wired.sh: RED  (gate TestGPRFa_TheWayBackIsTheBoxsToGive caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-a-the-one-write-misses-the-anchor-row.sh: RED  (gate TestGPRFa_TheWayBackIsTheBoxsToGive caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-b-a-decline-reports-success.sh: RED  (gate TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-b-the-repair-re-signs-the-anchor.sh: RED  (gate TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-c-the-audit-surface-truncates.sh: RED  (gate TestGPRFc_AnUndamagedMissionIsUnaffected caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**What each one deletes, and why it is a bug someone ships rather than theatre:**

1. **`g-prf-a-the-means-is-never-wired`** — `recordRepairStore = storePath` is gone, so `s.recordRepairStore ==
   ""` and both channels take the *"not available in this configuration"* branch. **`24REC-P15` itself,
   reproduced as one deleted assignment**: the act, the flag and the dispatch all still ship, every direct test
   of the repair still passes, and only a box in the fault state read by an operator can tell. ⚠️ Note what
   cannot see it: the surviving sentence is TRUE of a sealed box, so nothing that greps prose reds.
2. **`g-prf-a-the-one-write-misses-the-anchor-row`** — the one write targets `WHERE id = 1`. `docs/04` #3 inside
   the remedy: a statement that applied perfectly and changed nothing. ⭐ **It also certifies that the arm
   EXECUTES the printed line rather than finding the marker** — the marker and the whole sentence are untouched,
   so an arm built on the proxy `114`'s law names stays green over it.
3. **`g-prf-b-the-repair-re-signs-the-anchor`** — **R2**, and it is not invented by the exam: the second repair
   `REPORT-dry-b95` §2.4 drove, `updateAnchorTx`'s own shape. Both authentications off, and the write becomes
   `count, tail_hash, mac`.
4. **`g-prf-b-a-decline-reports-success`** — the refusal fires, the paragraph prints, and the exit status lies.
   `docs/04` #5 at the recovery surface, and the argument for shipping it is written in the product's own comment
   (*"a decline is not a failure of the act"* — true; *"so it should exit 0"* — the defect). The caller
   `record_repair.go:17` names is an **L5.6 Repair button**, which renders 0 as SUCCESS with nobody reading the
   sentence.
5. **`g-prf-c-the-audit-surface-truncates`** — `/v1/transparency` serves one row. 200 over a mission that is not
   all there; `gates/seal-repair` §2 P3's paid-for law in its smallest form.

⭐⭐ **THE TWO `G-PRF-b` MUTANTS ARE DISJOINT AND THAT IS DELIBERATE** (`r88`'s law): R2 kills the refusal and
keeps the exit status; the other keeps the refusal and kills the exit status. Between them they certify that
`G-PRF-b` grades **both conjuncts of its own sentence** rather than one of them twice.

### §3.1 THE DISJOINTNESS `CONTRACT.md` §6 RESTS ON, DRIVEN INDEPENDENTLY

`--apply-all` only runs the gate a mutant names, so R2's *"and `G-PRF-a` stays GREEN over it"* is a separate
claim. **Measured here, R2 installed:**

```
ok  	superconductor/gates/record-fault-performable-act	3.847s
    (-run 'TestGPRFa_TheWayBackIsTheBoxsToGive|TestGPRFc_AnUndamagedMissionIsUnaffected')
```

**So the laundering repair passes the arm that asks whether the mission came back, and fails only the arm whose
existence had to be argued for.** `b96` drove this first and its report says so; this is the independent
re-execution, and the builder's account is confirmed rather than taken.

### §3.2 `G-PRF-d` HAS NO MUTANT, AND THAT IS STRUCTURAL — SO ITS BITE IS RE-EXECUTED BY HAND

`G-PRF-d` walks **this package's own AST**, and `scripts/mutants.sh` refuses a mutation of the gate directory of
the unit under test (*"mutating the gate under test is theatre … refused loudly (return 3)"*, `apply_one`'s own
comment). There is therefore no committable mutant for it, and inventing one that mutates something adjacent
would be exactly the theatre §3 of `PROMPT-REVIEW` warns about. **The bite is executed instead, three ways, each
reverted immediately** — one per half of the rule:

```
BASELINE (no breach)      ok       0.788s
BREACH composed           FAIL     harness_test.go:445 (in prfBiteRestoreComposed) — the statement handed to
                                   prfStatement is COMPOSED, not a plain string
BREACH undeclared literal FAIL     harness_test.go:444 — this package executes a statement that is not on
                                   CONTRACT.md §3's [declared list]
BREACH second executor    FAIL     harness_test.go:446 — the function prfBiteRestoreRaw executes a statement
                                   against the store file
RESTORED                  ok       0.349s
```

The first shape is `rtrRestoreTheRecord` verbatim — `fmt.Sprintf("UPDATE record_anchor SET count = %d …")` — the
helper that kept a unit green for two rounds one directory over.

### §3.3 THE COVERAGE DELTA, NOT THE EXIT CODE

```
$ sh scripts/mutants.sh --verify-coverage gates/record-fault-performable-act
all 5 recorded mutant(s) in gates/record-fault-performable-act still apply
MISSING mutants for: TestGPRFd_TheExamSuppliesNoMeans TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted
```

**The MISSING set is exactly the two arms that cannot have one**, each recorded with its reason (§3.2 above and
§4.3 below). Before this pass the unit had no mutants at all, so the delta is `{a, b, c}` newly covered and
nothing rotted.

### §3.4 AND THE MACHINERY GATE OVER THE WHOLE OF IT

```
$ go test -tags gate -count=1 -p 1 ./gates/D0/
ok  	superconductor/gates/D0	421.675s
```

**Run AFTER everything in this pass was committed**, so it saw the five mutants, the `sealed-exit-seam` edit and
the new uncovered arm. ⭐ **A gate arm with no recorded mutant does NOT red `D0`** — `--verify-coverage` names it
in `MISSING` and exits 0, which is the correct division: coverage is *reported*, and whether a missing mutant is
structural or lazy is a reviewer's recorded judgement, not the runner's. `gates/sealed-exit-seam`'s own mutants
are re-executed separately (§2), because **every fix is a candidate rot event for every mutant in the tree and
nothing notices** (`H-r46-1`).

---

## §4 `24REC-P17` — GATED, AND IT IS THIS UNIT'S OWN LAW ARRIVING INSIDE THIS UNIT

`OPEN-FINDINGS` `24REC-P17` is **OPEN · REVIEWER lane, gate first, P4 is the gateable property**. It is HIGH and
it is a live row, so it is this pass's work exactly like a frontier unit.

⭐⭐ **AN ACT THAT CAN CREATE THE ARTEFACT IT ADJUDICATES CANNOT REPORT ON IT.** `record_repair.go:101` opens the
store with `Open` — *"opens (creating if absent) the one file"*, full schema, triggers and all — and `:110` asks
`VerifyRecord` **above the entire refusal ladder**. An empty store minted by this invocation honestly attests.

⭐⭐ **AND THE AXIS IS ONE NO ARM MOVED.** `G-PRF-a` and `G-PRF-b` both run the act, and both hand it a path
`prfSeed` has already created and asserted attesting. **Whether the file the act names exists is an input to the
act that no arm varied** — which is `CONTRACT.md` §1's own sentence (*the defect a mutant pass cannot reach is a
property of the FIXTURE*) arriving one round later against the fixture that sentence was written for. Five
mutants passed over this unit while it was live.

### §4.1 THE ARM, AND WHAT IT MEASURED

`G-PRF-e` — *the subject of the verdict must have existed*. Same box, same 503, same printed line; **the only
axis it moves is whether the file is there.**

```
G-PRF-e: the refusing box handed over 1 act(s).

CELL 1 — one character transposed ('…/run/store.db' → '…/run/stroe.db'):
    what it exited:        0
    what is at that path:  a 57344-byte store THIS ACT CREATED
    what it said:          "nothing to do — this store's record attests as it stands. If the appliance is
                            still refusing its surfaces, it has not looked at the record since it was put
                            right: RESTART it."
CELL 1 CONTROL (GREEN) — the same line, exactly as printed: repaired the box, all 5 rows came back.
CELL 2 — 5 rows served on the wire, store file LOST, act run exactly as printed:
    exit 0; a 57344-byte store THIS ACT CREATED at the box's own path;
    after the RESTART it ordered: 200, and 5 of 5 rows are missing.

--- FAIL: TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted (1.47s)
```

Full unit at this HEAD: **`G-PRF-a/b/c/d` PASS, `G-PRF-e` FAIL, 14.130s.**

⭐ **CELL 1 IS A DIFFERENTIAL AND THAT IS THE ONLY REASON ITS RED MEANS ANYTHING.** A non-zero exit over an
absent path would be equally explained by *this act cannot repair this box anyway* — so the same line is then run
as printed on the same box and must bring the mission back. It does. **One axis moved between the two runs.**

⚠️ **THE GUARD IS ALREADY WRITTEN AND CANNOT FIRE**, and this is the shape worth carrying up: `:134-139` refuses
to mint an **anchor** over surviving rows, citing `24REC-P2` by name — while minting the **whole store** walks
past it, because `Open` resolves the total case two lines *above* the ladder and `VerifyRecord` answers it one
line *below*. **A guard placed below the branch that performs the act it forbids is not a guard.**

### §4.2 WHAT I DID NOT LET THE ARM DO

- **It does not grade the sentence.** `24REC-P17` (P2) — *"the appliance … has not looked at the record since it
  was put right"* is a verdict about a BOX asserted over a file nothing linked to one, and it is false. `§7.5`
  refuses greens that grade prose and I kept that: the arm grades the **exit status** and the **file system**.
  Recorded as **§8.10**, unowned, rather than letting an arm's silence read as coverage.
- **It does not supply a means.** Handing an act a subject that is not there adds no argument and carries no
  value across the damage — *declining to create a file is not a capability*. Both new fixture powers are
  **rows in §3's table**, not silent helpers: taking the store file away is **DAMAGE** (`RULING-H1-SCOPE` (b):
  an unmounted volume, a partial write, a file moved aside), and the transposition is `24REC-P17` RUN C.
- **It does not widen §1.** The new obligation is **§1.1**, added and dated, because widening a frozen contract's
  wording to swallow a new finding is how an accepted unit's mutants go vacuous (`gates/sealed-exit-seam` §1).
  No existing arm, assertion or mutant is touched.

### §4.3 AND NO MUTANT IS OWED FOR IT — WITH THE REASON, NOT AS AN OMISSION

The check `24REC-P17` asks for **does not exist**, so a mutant would have to **add** it: mutate the product into
correctness. That is `REVIEW-r67`'s law (*a mutant for a negative property must ADD code*) with its sign flipped,
and it is why nothing in `gates/` could have caught this. **The CELL 1 CONTROL is what stands in for the bite** —
it goes INCONCLUSIVE the moment the act stops working on the state it exists for. **When the builder fixes P1,
this arm's mutant becomes writable and is owed at that acceptance** (delete the existence check; the arm must
red).

---

## §5 THE BUILDER'S `## HOLES`, EACH ANSWERED

| # | the builder's hole | this pass |
|---|---|---|
| 1 | the SEALED/KEYED configuration has no act (§8.6's owed keyed arm) | **DEFERRED, and it is now four rounds old** (`REPORT-24REC-P16` H3 → `REVIEW-r94` §4 → `REPORT-dry-b95` H5 → here). It is not a false claim — the act *declines* on a keyed store and both channels say which configuration they are in — so it is a **coverage** hole, not a live defect. It needs a keyed sealed-mission fixture, which is a different fixture class (`OpenSealed`) from every cell in this unit; §8.4 records that this unit drives the unkeyed box and therefore is the one that would not notice. **Named on the queue below, unowned.** |
| 2 | 🚨 `G-SXS-b` is RED and the remediation is in `gates/` | **RESOLVED** — §2. Driven, not excluded; unit re-executed green; reason recorded in that unit's change log. |
| 3 | the refusal is still SILENT ABOUT WHY on the surface the operator re-reads | **DEFERRED as §8.5 stands, and the builder is right that it got sharper today.** Before this commit an operator had nothing to run; now they have something that can decline, and *the box put it right* still differs from *your trail is genuinely short* only in whether the surface later returns. Choosing that sentence is `docs/00` §5's question — grading it would be this reviewer writing the appliance's words. **Unowned, and it is a `docs/00` §3 sentence.** ⚠️ `G-PRF-e` makes it sharper again: a THIRD state now reaches the same silence (*there is no store there at all*). |
| 4 | `ensureKeyedGenesis`'s marker-first early return is held by no arm | **DEFERRED with hole 1** — the act declines on a keyed store *before* that line matters, so this pass neither depends on it nor protects it. §8.6 is the anchor `REPORT-dry-b95` H4 asked for; the arm that would hold it is hole 1's. |
| 5 | the composition of the three acts is not closed — `G-RTR-b` still green over `rtrRestoreTheRecord` | **DEFERRED, and it is the FIRST item of the next reviewer round — with the cost stated.** `CONTRACT.md` §8.7 reserved this repair for the round after the builder's, i.e. this one, and I chose the live HIGH row over it. **The builder is right that its value went up today:** until this commit that helper papered over a missing capability; from today it papers over a capability that exists and would be driven — so `gates/record-fault-retraction` is now an exam supplying a means the product provides, which is `CONTRACT.md` §3's breach with the excuse removed. ⚠️ **It is a change to a frozen accepted unit and it touches eight mutants**, which is why it is not bolted onto the end of a pass that already added an arm. **Named, owned by the reviewer, ranked first.** |
| 6 | nothing here answers Dave's scope question | **AGREED AND UNTOUCHED.** Does *"recover"* in the frozen v1.0 completion row cover this fault class? Discharge (a) being built changes its cost, not its owner. **This unit stays RED at `G-PRF-e` on the merits, and that red is not a second vote on the scope question** — if Dave rules the class out, the unit retires by that ruling, capability and all. |
| 7 | `go test ./services/knowledge/` is red at HEAD and it is not mine | **CONFIRMED NOT THIS PASS'S EITHER** — r96 changed **no product file** (measured: the only non-`gates/` path in these three commits is none). The pre-existing `zz_p43`/`H-b82-4` baseline is unchanged and still waiting on a `Status` only Dave sets. |

---

## §6 WHAT THE BUILDER WAS RIGHT ABOUT

1. **It refused to green `G-SXS-b`** and handed it back with the fix shape named exactly
   (`drivenExits`/`censusExclusions`/§8). That is the separation working in the direction that costs the builder
   a red in its own report, and the shape it named was the right one.
2. ⭐ **It put the new act ON the seam at its outermost return, and argued for it in the exit's own comment**
   (*"an EXPORTED, ERROR-RETURNING, OPERATOR-FACING exit … its return is rendered straight onto the operator's
   screen"*). That is what made driving it in `gates/sealed-exit-seam` a two-line change instead of a debate: the
   builder had already answered the question the census asks, in the file, before the census asked it.
3. **It drove the R2 disjointness itself** (`G-PRF-b` fails, `G-PRF-a` stays green) rather than asserting it.
   Re-executed independently at §3.1 — **the builder's account is confirmed.**
4. **Its HOLE 5 is a better statement of §8.7 than §8.7 was.** *"Until this commit that helper was papering over
   a missing capability; from today it is papering over a capability that exists and would be driven."*

---

## §7 MY OWN ERRORS, NAMED

**1 — 🚨 THE FIRST `G-PRF-e` MEASURED ITS OWN FIRST ITERATION.** Both channels print the *same* command, so my
first version ran the mistyped line twice — and the second run met the **decoy store the first run had just
created**, tripped the *"that path already exists"* fixture guard, and `t.Fatalf`'d. **Cell 1's control and the
whole of cell 2 never ran**, so the arm as first written reported one third of what it claims to. Caught by
executing it, not by reading it.

⭐ **THE LAW, AND IT IS THIS UNIT'S OWN SHAPE AGAIN:** *when the defect under test CHANGES THE FIXTURE, iterating
the same probe over identical channels measures your own previous iteration.* The finding here is precisely *the
act creates the artefact it adjudicates* — so of course the second probe found an artefact. The fix is
`prfDistinctActs`: identical command text is one act, and two channels carrying **different** lines are both
still driven (the channel axis is `G-PRF-a`'s property and stays there).

**2 — The fixture guard that caught it was doing the right thing and I nearly read it as the finding.** The
`INCONCLUSIVE` line named the mistyped path as *already existing*, which is one sentence away from *the act
created it* — the correct verdict. An arm that had phrased that guard as a failure would have reported the right
answer for the wrong reason and been unfalsifiable.

---

## §8 QUEUE HAND-OFF

**BUILDER (nothing gated is waiting except this):**
- **`24REC-P17` — `G-PRF-e` is RED and it is the whole specification.** P1 (establish the file existed before
  this invocation opened it; refuse non-zero — *there is no store at that path*, never *nothing to do*), P3 (the
  refusal must not mint its own subject). ⚠️ **`Open`'s create-if-absent is correct on the BOOT path and must
  not change there** — the guard belongs to the ACT. **Do not touch the four accepted arms or their five
  mutants**; when P1 lands, `G-PRF-e`'s mutant becomes writable and is owed at its acceptance (§4.3).

**REVIEWER, in this order:**
1. **`CONTRACT.md` §8.7 / the builder's HOLE 5** — delete `rtrRestoreTheRecord` and let `G-RTR-b` perform the
   act line this unit requires. A frozen accepted unit, eight mutants, a recorded reason needed. **Ranked first
   because the excuse for that helper is gone as of `e43f1ce7`.**
2. **`24PROV-P6`** (HIGH, gate first — P4: the box configuration is an axis of the quantifier). ⚠️ This unit's
   own `prfStart` already boots from a **neutral temporary directory** rather than the repo root, which is one
   point on that axis honoured; the arm that grades the axis is still owed.
3. **§8.6's KEYED arm** (holes 1 + 4, four rounds old).
4. **`24ZERO-P4`** (P1–P4; the placement question is Dave's).
5. `24REC-P16`'s converse §8.5 repair · `H-b88-2`'s census arm · the POSITIVE CONJUNCT · the composition of the
   three record-fault units · `24SPILL-P48`/`P49`/`P50`/`P46` · `H-rbk-9` · `P44` · `P41` · `P42`.

**UNOWNED HOLES ADDED BY THIS PASS:** `CONTRACT.md` **§8.10** (P2 — a verdict about a FILE phrased as a verdict
about THE BOX; not gradeable without choosing the appliance's words) and **§8.11** (`G-PRF-e`'s non-zero
requirement leans on `G-PRF-a` to stop an act that refuses everything — a borrowed dependency, `b90`'s law).
