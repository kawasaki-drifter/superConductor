# REVIEW r63 — ACCEPT `gates/seal-absence` + `G-DEK-i`; gate `24SPILL-P25` and `24SPILL-P26`

**Round:** reviewer pass on `77bc9384`.
**Phase:** §3 ACCEPTANCE for `gates/seal-absence` and `gates/provision-dek`'s `G-DEK-i` (both GREEN at HEAD,
`mutants/` empty for the former), then §4 GATE THE NEXT WORK for the two `OPEN · REVIEWER` rows prover pass
96 filed — `24SPILL-P25` (HIGH, tripwire-class) and `24SPILL-P26` (MED).
**Nothing outside `gates/` was touched.** No product code, no `REPORT-*.md`, no `TODO-*.md`, no
`OPEN-FINDINGS.md`. (`AUDIT-LOG.md` was already dirty when this round started — the audit runner's daily
"nothing new to audit" appends; not mine, not touched, and the mutant runner restores it byte-for-byte.)

---

## 1. ACCEPTANCE — the mutant pass

**Six mutants written, all run mechanically. Five for `gates/seal-absence`, one for `G-DEK-i`.**
`gates/seal-absence` had no `mutants/` directory at all; `gates/provision-dek` had ten and the arm added by
r62's amendment had none.

### 1.1 `gates/seal-absence` — `sh scripts/mutants.sh --apply-all gates/seal-absence`, verbatim

```
  g-abs-a-absent-store-is-still-a-first-provision.sh: RED  (gate TestGAbsA_AnAbsentSealedStoreDoesNotOpenAsAColdAppliance caught it, -tags 'gate'; GREEN before the mutation)
  g-abs-a-commitment-published-under-a-name-nothing-reads.sh: RED  (gate TestGAbsA_AnAbsentSealedStoreDoesNotOpenAsAColdAppliance caught it, -tags 'gate'; GREEN before the mutation)
  g-abs-b-the-commitment-is-a-precondition-on-every-open.sh: RED  (gate TestGAbsB_ALegitimateReopenStillRoundTrips caught it, -tags 'gate'; GREEN before the mutation)
  g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission.sh: RED  (gate TestGAbsC_AGenuineFirstProvisionStillWorks caught it, -tags 'gate'; GREEN before the mutation)
  g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway.sh: RED  (gate TestGAbsD_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRemoved caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**`gates/seal-absence` (`G-ABS-a`…`-d`) IS DONE.** What each mutant deletes, and why it is a bug someone
could ship rather than theatre:

| mutant | the defect it reproduces |
|---|---|
| `g-abs-a-absent-store-is-still-a-first-provision` | **24SPILL-P24 itself, restored.** The `fs.ErrNotExist` arm stops consulting the commitment. This was shipped code for the whole life of the seal. |
| `g-abs-a-commitment-published-under-a-name-nothing-reads` | The publish writes `<store>.mission-commitment`; the read still asks `<store>.mission`. **24ZERO-P2's exact shape** — a write and an observation keyed by two spellings — and `commitmentPathFor` exists in the product with a comment saying it is there to prevent this. It separates the two halves of `G-ABS-a`: the sibling deletes the CONSULTATION, this one deletes the EVIDENCE. |
| `g-abs-b-the-commitment-is-a-precondition-on-every-open` | The refusal is hoisted out of the absence arm and made a precondition on `OpenSealedDB`. It satisfies `G-ABS-a` perfectly and refuses **every reopen the appliance will ever do**. A rule that rejects everything passes "rejects a bad case". |
| `g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission` | `missionWasSealedHere` loses its one `(false, nil)`: fail-closed reasoning one step past the evidence, and **every first boot refuses**. This is the over-correction r62 §3 recorded itself as nearly freezing. |
| `g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway` | **The delivery half.** `services/knowledge` is left entirely intact; one line of `cmd/scd` logs the refusal and falls back to `knowledge.Open`. The operator is told. The box serves the mission anyway. |

### 1.2 `G-DEK-i` — `sh scripts/mutants.sh --apply-all gates/provision-dek`, verbatim (11/11)

```
  g-dek-a-read-error-is-a-first-provision.sh: RED  (gate TestGDekA_UnreadableBlobIsNeverAFirstProvision caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-a-unreadable-blob-wrapped-as-notexist.sh: RED  (gate TestGDekA_UnreadableBlobIsNeverAFirstProvision caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-b-vanished-blob-mints-a-new-dek.sh: RED  (gate TestGDekB_VanishedBlobWithLiveStoreIsNeverAFirstProvision caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-c-refuses-every-first-provision.sh: RED  (gate TestGDekC_GenuineFirstProvisionIsRecognised caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-d-reopen-drops-the-blob.sh: RED  (gate TestGDekD_ReopenReturnsTheBlobWhole caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-e-zero-length-blob-is-a-mission.sh: RED  (gate TestGDekE_ZeroLengthBlobIsNeitherMissionNorAbsence caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-f-create-leaves-its-temp-behind.sh: RED  (gate TestGDekF_CreateRefusesExistingAndLeavesNoLitter caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-f-create-overwrites-an-existing-blob.sh: RED  (gate TestGDekF_CreateRefusesExistingAndLeavesNoLitter caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-g-dangling-symlink-is-an-absence.sh: RED  (gate TestGDekG_DanglingSymlinkIsNotAnAbsence caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-h-unexaminable-store-is-an-absence.sh: RED  (gate TestGDekH_UnexaminableStoreIsNotAnAbsence caught it, -tags 'gate'; GREEN before the mutation)
  g-dek-i-the-store-axis-goes-back-to-being-a-wildcard.sh: RED  (gate TestGDekI_TheStoreAxisIsNotAWildcard caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`g-dek-i` deletes the `os.Stat(storePath)` consultation on the blob-present diagonal — the wildcard
restored — while leaving `ReopenStoreAbsent`'s constant, its twenty lines of doc comment, its `String()`
case and `cmd/scd`'s handling of it all in place, so a check that grepped the identifier would find four of
them and certify a state `Inspect` can no longer return.

### 1.3 THE MEASUREMENT THAT JUSTIFIES `G-ABS-d`'s COST, made rather than argued

`G-ABS-d` costs three real boots and a `go build` (`H-r62-4` flagged it as the slowest unit in the tree). Its
justification is that it sees defects no library arm can. That is now measured, not asserted: **with
`g-abs-d` applied — `cmd/scd` logging the refusal and serving anyway — `G-ABS-a` is GREEN.**

```
$ sh gates/seal-absence/mutants/g-abs-d-...sh && go test -tags gate -count=1 -run TestGAbsA_... ./gates/seal-absence/
ok  	superconductor/gates/seal-absence	4.518s
```

`G-ABS-d` RED, `G-ABS-a` GREEN, same mutation. **A verdict computed is not a verdict published**, and this
is the arm that can tell.

### 1.4 MY OWN ERRORS: TWO OF THE SIX MUTANTS WERE BROKEN, AND THE RUNNER CAUGHT BOTH

The first `--apply-all` failed. Both failures were mine, both in the *self-check* rather than the mutation,
and neither would have been visible by reading:

- **`g-abs-c`'s over-apply check accused correct code.** It looked for `could not be read through`, which is
  split across a Go string concatenation (`"…could not be "+ "read through (%v)…"`) and therefore appears
  **nowhere in the file**. The mutation had applied perfectly; the check reported over-application. This is
  `REPORT-24SEAL-P5` `H-2` — the builder's finding, and it was right — paid for a second time by the
  reviewer. Repaired by anchoring on fragments that lie wholly on one source line.
- **`g-abs-d`'s perl put `\t` inside `\Q…\E`.** `\Q` quotes the backslash too, so the pattern matched a
  literal backslash-t and the mutation never landed — reported honestly by the runner as FAILED TO APPLY.
  Repaired by starting both patterns at the first non-whitespace character.

⭐ **A MUTANT'S SELF-CHECK IS CODE, AND IT IS THE HALF THAT FAILS SILENTLY.** Neither bug was in the
mutation. Both were in the machinery that decides whether the mutation happened — which is exactly the
half whose failure mode is a green verdict over nothing.

### 1.5 THE TREE-WIDE BASELINE, one serial `-p 1` invocation, nothing else touching the tree

```
$ go test -tags gate -p 1 -count=1 -timeout 90m ./gates/...
65 ok / 3 FAIL
FAIL  superconductor/gates/antipattern      0.363s   A03 LEDGER SIZE: 14  (UNMOVED — the committed deliberate red)
FAIL  superconductor/gates/seal-absence    34.924s   G-ABS-e            (this round, intended)
FAIL  superconductor/gates/seal-checkpoint 18.755s   G-CHK-a            (this round, intended)
ok    superconductor/gates/D0             294.431s
ok    superconductor/gates/record-wiring   23.170s
ok    superconductor/gates/provision-dek    0.316s
```

Four things in that block are load-bearing and each was checked, not assumed:

- **`gates/D0` is GREEN at 294.431s.** The exam's own membership and honesty census accepted a new unit
  directory and an amended frozen one. (Its RED at pass 96's HEAD was the committed temp mutant, repaired
  at `d51dfb7a`; this run is the confirmation from the other side.)
- **The A03 ledger is 14, unmoved.** A new gate directory adds no production caller, and it added none.
- **`gates/record-wiring` is GREEN at 23.170s** — beside a red `G-CHK-a`. That is `24SPILL-P25` stated as a
  measurement rather than a claim: **the tripwire for the append-only record passes while the property it
  names is false.** It is the reason this round wrote a new unit instead of an eighth arm there.
- **The two FAILs are this round's own RED arms and nothing else went red.** Every other unit in the tree,
  including the eleven frozen units that bind `OpenSealed`'s signature, is untouched by the amendment.

---

## 2. §4 — THE NEW GATE WORK

### 2.1 `gates/seal-checkpoint` — `24SPILL-P25` (HIGH, tripwire-class). NEW UNIT, gate-first, RED at HEAD

`CONTRACT.md` + four arms. **The property:** a sealed store must carry, from outside the database the seal
consumed, positive evidence of how far the record had got when it was sealed.

| arm | what it observes | at HEAD |
|---|---|---|
| **`G-CHK-a`** | 3 authenticated rows; **a separate OS process** (`/usr/bin/sqlite3`) drops and recreates `record`/`record_anchor`/`record_keyed` on the live RAM scratch; the holder seals NORMALLY and reopens NORMALLY | **RED** |
| **`G-CHK-b`** | the same fixture with the attack omitted — 3 rows back, still attesting | GREEN |
| **`G-CHK-c`** | an **honestly empty** mission still provisions, seals, reopens and accepts its first row | GREEN |
| **`G-CHK-d`** | 3 rows → seal → reopen → 2 more → seal → reopen ⇒ **5 rows**, still attesting | GREEN |

**`G-CHK-a` reproduced the prover's measurement to the byte, from a fixture I wrote, in a different
package:**

```
SETUP: mission "g-chk-a" open, 3 authenticated rows, working plaintext at /Volumes/sc-g-chk-a-1b4d7300/work.db
SETUP: the mission sealed NORMALLY over the attacked scratch — 57372 bytes of ciphertext at .../store.db
G-CHK-a FAILED (24SPILL-P25): ... the reopen returned openErr=<nil> rows=0 verifyErr=<nil>
```

`57372` is pass 96's own figure and pass 95's before it, now from a third independent fixture. That is the
finding confirmed, not accepted.

**Three design decisions, recorded so they can be contested:**

1. **The attacker is a separate operating-system process, and the arm fatals rather than skips if
   `/usr/bin/sqlite3` is missing.** ⭐ The axis this unit exists to vary is **who wrote the plaintext the
   seal consumed**; an in-process second connection would still be the test binary. A skip reads as `ok`.
2. **The attack reads the record tables' DDL out of the live database instead of copying it from
   `store.go`.** A fixture carrying its own copy of the product's schema stops reproducing the attack the
   first time the schema moves — silently, in the green direction.
3. **`G-CHK-c` and `-d` are not decoration.** The cheapest green for `G-CHK-a` is *"refuse any reopen whose
   record is empty"*, which refuses every box between its first provision and its first answer; the
   second-cheapest is a checkpoint minted once at the first seal, which freezes the appliance's audit trail
   on day one. Both pass `G-CHK-a`. `CONTRACT.md` §2 states them as P2 and P3.

**What it deliberately does not gate, stated in `CONTRACT.md` §5 rather than discovered at acceptance:** the
delivery half (below, `H-r63-1`), the TOCTOU inside `Seal` itself, every non-record table, and forgery
(already bounded by the prover — an inserted row fails verification; the empty state is the one that
verifies clean).

### 2.2 `G-ABS-e` — `24SPILL-P26` (MED). AMENDMENT to the unit accepted in §1, RED at HEAD

`gates/seal-absence/CONTRACT.md` change log #2. **This row is that contract's own §6 obligation measured and
found half-discharged**, which is why it is an amendment and not a new unit — the same route by which r62
added `G-DEK-i` to the frozen `gates/provision-dek`.

**The arm observes recoverability, not prose.** It reads the act out of the refusal and **carries it out**,
then requires the box to come back. Its control is the branch the prover verified works, and it runs first.
Measured this round:

```
G-ABS-e CONTROL: the absent-store refusal named [<run>/store.db.mission] and carrying it out brought the box back.
G-ABS-e: artefacts a writer of the run dir could create BEFORE the box ever boots: [address pids store.db.mission token]
G-ABS-e: a planted "address" did not stop a virgin box provisioning (served at http://127.0.0.1:51398).
G-ABS-e: a planted "pids" did not stop a virgin box provisioning (served at http://127.0.0.1:51400).
G-ABS-e FAILED (24SPILL-P26): ONE `create` — 96 bytes written at "store.db.mission" ... on a box that has
NEVER been provisioned — stops the appliance booting, and the refusal names NO ACT that clears it.
```

**Two decisions worth contesting:**

1. **The boot-deciding artefacts are DISCOVERED from a run dir the box itself provisioned, never
   hard-coded.** Which artefact carries the evidence is the fix's choice (`CONTRACT.md` §2 lists three
   shapes); an arm naming `store.db.mission` would gate this implementation and go quietly vacuous the day
   the fix moves it. The discovery also produced two free measurements above: planted junk at `address` and
   at `pids` does **not** brick a virgin box.
2. **The extractor is deliberately dumber than it could be.** Every one of `missionWasSealedHere`'s
   refusals *names the commitment path* — in a sentence with no verb. An extractor that harvested quoted
   paths from anywhere in the message would infer the act nobody stated, pass, and certify the brick. So it
   requires the path to appear in a segment that also carries a recovery verb. **That vocabulary
   (`remove`/`delete`/`rm`/`unlink`) is this arm's own risk and it is stated in the file** — ⭐ a detector's
   mutant is drawn from its own vocabulary — with the mitigation that widening the list can only make the
   arm more generous, never green over a box that does not recover.

`store.db` itself is excluded from the planting loop with the reason recorded: a junk sealed store refuses
with *"cannot decrypt sealed store"*, which is `gates/L2.3`'s subject, pre-existing and correct. **Widening
a MED row's scope is not the reviewer's call.**

---

## 3. THE BUILDER'S HOLES — AND THE REPORT THAT DOES NOT EXIST

**There is no `REPORT-24SPILL-P24-builder.md`, in the working tree or in any commit on any branch**
(`git log --all --oneline -- 'REPORT-24SPILL-P24*'` is empty). `core/dekblob/dekblob.go:204` cites it by
name. Prover pass 96 read that charitably — *"with the mutant commit this reads as a builder round still in
flight, so `CONTRACT.md` §6's obligation on the REPORT is not yet due"*. **At this round it is due**: I am
accepting the unit, and four commits have landed on top of the fix.

So the holes below are read from **`TODO-24SPILL-P24-builder.md` §5**, which is the builder's memory and not
its report. That is a worse channel — `docs/03` gives the REPORT the job — and the substitution is recorded
here rather than papered over. **The acceptance stands on the arms and the mutants, which are mechanical and
which I ran; §6's obligation is a separate debt and it is OUTSTANDING.**

- **`H-b63-1` — `G-ABS-d`'s mechanism forecloses the option `CONTRACT.md` §4 says it leaves open. ACCEPTED,
  AND THE BUILDER IS RIGHT.** §4 claims a fail-closed exit and a quarantined boot both satisfy P1; the arm
  decides "served" by whether `.run/address` appears, and **any** quarantined boot that answers HTTP must
  publish an address. So the arm is greenable only by the fail-closed shape, and my contract's claim of
  equivalence is not true of my own arm. **This is a reviewer error, named:** the arm asserts something
  narrower than the sentence next to it. I have **not** amended `G-ABS-d` — it is frozen, accepted and its
  mutant is red, and re-opening it to widen an assertion the product does not currently need is how a gate
  gets re-shaped after the fact. What I have done is stop repeating the false claim: `gates/seal-checkpoint`
  `CONTRACT.md` §6.1 puts the refuse-vs-quarantine choice on the **builder's REPORT** and does not claim its
  own arms can tell the two apart.
- **`H-b63-2` — the recursion's next level, `H-r62-2` measured rather than predicted. ACCEPTED, unchanged.**
  The commitment cannot be forged and can be deleted. `CONTRACT.md` §5 holds that level open deliberately
  and `store.go` now names the residue instead of discharging it. Still not gated, still stated.
- **`H-b63-3` — `Inspect`'s blob-present + store-UNEXAMINABLE corner has no row in the truth table.
  RESOLVED IN THE BUILDER'S FAVOUR, and the asymmetry is right.** The consequence of guessing wrong here is
  *unwrap the blob that already exists* (destroys nothing), not *mint a DEK over a mission* (irreversible),
  so `inspectStore`'s refusing default does not transfer. **The row is mine to add and I am not adding it
  this round:** `gates/provision-dek`'s table is frozen and the corner now has code, a comment and a stated
  argument. It is queued behind the two live rows, and it is the exact shape — *an axis a frozen contract
  does not write down* — that produced `24SPILL-P24`. **Named so it is not lost.**
- **`H-b63-4` — a legitimate operator re-provision at the same path now refuses. ACCEPTED, AND THE BUILDER
  SAW `24SPILL-P26` BEFORE THE PROVER DID.** It says *"the recovery route is §6's obligation and is answered
  in the REPORT"*. **The REPORT does not exist, so it is answered nowhere** — and the prover then measured
  precisely this, plus the create-only brick the builder had not seen. `G-ABS-e` now gates it. This is the
  clearest evidence in the round that a missing REPORT is not a bookkeeping matter: **a hole the builder
  found and correctly routed was lost in transit.**
- **`H-b63-5` — durability (`H-r62-1`) is real and was not absorbed. ACCEPTED, DEFERRED, unchanged.** A box
  power-cycled mid-mission has no store and no commitment, so it reads cold by the same mechanism with no
  attacker. Write-through sealing is a product change nobody has asked for. Recorded, not gated.

---

## 4. WHAT THE BUILDER WAS RIGHT ABOUT

Four things, and this channel is load-bearing:

1. **It refused the finding's own ranked remedy, for the reason r62 measured.** `24SPILL-P24`'s arm (a)
   taken literally is a boot refusal at the blob-present/store-absent corner — a brick for every box
   interrupted during its first mission. The builder made it a **State and not a refusal**, and wrote out
   why in the constant's doc comment. My `g-dek-i` mutant now proves that state is load-bearing rather than
   decorative.
2. **`H-b63-1` is correct and it is a defect in MY contract, not in its code.** It found that an arm I froze
   cannot distinguish the two shapes the prose beside it calls equivalent, and it said so instead of
   quietly building to the narrower reading.
3. **It discharged `CONTRACT.md` §6 in the CODE for the branch it could reach** — `absentStoreRefusal`'s
   `RECOVERY:` paragraph names an operator act, and the prover verified that route works end to end. `docs/00`
   §5 is *"no terminal, ever"*, and the one sentence an operator reads on the worst morning of a deployment
   is written once, next to the reasoning. `G-ABS-e`'s control passes **because of that paragraph**.
4. **It published the commitment at `Seal` and not at open, and said why.** That single ordering choice is
   what keeps `G-ABS-c` green and is the whole of the non-bricking half.

---

## 5. HOLES THIS ROUND OPENS

- **`H-r63-1` — `24SPILL-P25` HAS NO DELIVERY ARM, AND THE REASON IS MECHANICAL.** The only production
  writers of a record row are the three verbs (`recordEnvelope`'s three call sites), so a boot-level fixture
  cannot get a row into the record without an engine, and this loop has no engine. **What is inherited:** if
  the fix refuses at the open, `G-ABS-d` already gates that a refusal stops the boot serving. **What is
  covered by nothing:** if the fix takes the other in-contract route — the record REPORTS the loss — whether
  the appliance PUBLISHES that (`recordFault`, the two audit surfaces, the three verbs) is gated by nothing
  here. **Livegate, hardware-bound, revival condition = the hardware session**, alongside `G-REST-c` and
  `H-b62-4`.
- **`H-r63-2` — NOTHING IN THE LOOP NOTICES A MISSING `REPORT-*.md`.** `drive.sh` refuses to start on exam
  residue; nothing asks whether the previous round discharged its contract's REPORT obligations, and
  `dekblob.go` now cites a file that has never existed. One builder hole (`H-b63-4`) was lost this way and
  came back as an `OPEN` row. **OPERATOR/`docs/03` lane** — a mechanism here is not the reviewer's to
  invent, and I am not inventing one.
- **`H-r63-3` — `G-ABS-e`'s recovery vocabulary is a source-text dependency inside an effect gate.** The
  path must appear in a segment carrying one of four verbs. A fix that says *"clear the artefact at X"*
  would fail an arm it satisfies in spirit. I chose it over the alternative — harvesting any quoted path —
  because that alternative is *vacuous in the direction that matters* (it passes today, over the brick). The
  bound is in the file and in the contract.
- **`H-r63-4` — `24SPILL-P25`'s fix will make `gates/seal-checkpoint`'s three green arms mean more than they
  do today.** `G-CHK-b`/`-c`/`-d` are green over an implementation that has no checkpoint at all; they
  become load-bearing only once one exists. Their mutants are owed **at acceptance**, against the fix, and
  `CONTRACT.md` §6.3 names all three in advance so the pass cannot quietly shrink to one.

---

## 6. NEXT UP

**Builder:** `24SPILL-P25` — `gates/seal-checkpoint` is frozen and `G-CHK-a` is RED. `CONTRACT.md` §2 (all
three halves), §3 (the signature freeze and the evidence-outside-the-DB constraint), §6 (three obligations
on the REPORT, one of which is *write the REPORT*). Then `24SPILL-P26` — `G-ABS-e` is RED and its fix
property is *every refusal on the boot path names the operator act that clears it*.

**Reviewer (me), next round:** the acceptance mutant pass on whichever of those lands; then `H-b63-3`'s
missing truth-table row, `H-b62-5` (`24REST-P1`'s four existence-graded zeroize halves), and
`24SPILL-P19`/`-P21`, both of which remain exam- or hardware-bound.

**Still `OPEN · REVIEWER` and NOT worked this round, deliberately, checked by grep rather than by memory:**

| row | state at HEAD |
|---|---|
| `24SPILL-P19` | gated by `gates/hostile-job` (`G-HJ-a`), accepted r61 8/8. The gate exists; the fix does not. BUILDER. |
| `24SPILL-P21` | exam-side; its remaining half is hardware-bound (`G-REST-c`). |
| `24SPILL-P22`/`-P23` | gated **and** fixed at `91bf986e`; measured discharged by pass 95. |
| everything older | unchanged; the two rows worked this round are the newest and the highest-severity live ones. |
