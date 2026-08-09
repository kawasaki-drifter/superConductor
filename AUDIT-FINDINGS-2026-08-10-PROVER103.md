# PROVER pass 103 — out-of-loop falsification at HEAD `19f91980`

**Date:** 2026-08-10 · **HEAD:** `19f91980` (BUILDER b75, `24SPILL-P33`) · **Tree:** `/tmp/p103`, disposable
clone, live repo touched only to append this file and two `OPEN-FINDINGS.md` rows.

**Two OPEN findings (`24SPILL-P34` HIGH, `24SPILL-P35` MED), four cleared probes, five tripwires executed.**

---

## 0. The accepted unit was falsified first, and it delivers

`gates/corpus-live` at HEAD: **4/4 GREEN, 31.077s.** b75's `24SPILL-P33` fix does what it says. The read
seam exists, `takeCorpusInventoryCustody` is called from `Store.Retrieve` unchanged, `corpus_inventory.go` is
byte-identical, and pass 102's `P-LIVE-1`/`P-LIVE-2` are closed. Both findings below are surfaces that fix
leaves or, in `P34`'s case, a surface it **widens**.

---

## 1. `24SPILL-P34` (HIGH) — THE ATTACKER CHOOSES THE NAME, AND A NAME THE REMEDY CANNOT SPELL IS A PERMANENT REFUSAL

⭐ **A CLASS THE REMEDY ADMITS AND AN IDENTIFIER THE REMEDY CANNOT ADDRESS ARE TWO DIFFERENT SETS, AND THE
ATTACKER PICKS WHICH ONE THE OBJECT LANDS IN.**

### Where

- `services/knowledge/corpus_inventory.go:~289` — `removeForeignObject`'s first statement:
  `if !safeIdentifier(o.name) { return fmt.Errorf("it is declared under a name this appliance cannot address …") }`
- `services/knowledge/corpus_index.go:283` — `safeIdentifier`, which is `[A-Za-z_][A-Za-z0-9_]*` and nothing else.
- `services/knowledge/corpus_inventory.go:346` — the fail-closed `return` that converts that into a refusal.
- `services/knowledge/seal_corpus.go:397` (boot seam) — where the refusal decides whether the mission opens.
- `services/knowledge/store.go:594` (`24SPILL-P33`'s new read seam) — where the refusal now also decides
  whether a live box answers at all.
- `cmd/scd/repair.go:46` — the only repair verb, which does not match this refusal.

### The property claimed

`gates/corpus-inventory/CONTRACT.md` §2 P1 and `gates/corpus-live/CONTRACT.md` §2 P1: refuse, remove, or fail
naming the object; silence is not in contract. `corpus_inventory.go` reasons the refusal explicitly — *"A name
this cannot quote is an object this cannot REMOVE, and an unremoved member of the class is the whole finding.
'I could not establish it' is never 'nothing was changed'."*

### The effect measured

**ONE statement.** Stock `/usr/bin/sqlite3`, separate OS process, **no mission key, no DEK, no decryption, no
`PRAGMA writable_schema`, no `ANALYZE`, no statistics row, and not even a covering index**:

```sql
CREATE INDEX "ix-p103-brick" ON corpus_chunk(id, doc_id, text);
```

At HEAD (`19f91980`), probe `P-NAME-1`:

```
boot2 BEFORE — the box answers: 1 chunk(s), first = "…the valve rating is 301 psi"
boot2 AFTER  — Store.Retrieve err=knowledge: this mission cannot answer out of the structure it is
               standing on (24SPILL-P33): … it is declared under a name this appliance cannot address
               (index, 13 bytes) (24SPILL-P32) …          (served 0 chunk(s))
boot2 Close: <nil>                    ← the ordinary seal ACCEPTS it; the object is sealed inside
boot3 OpenSealed err= … name this appliance cannot address (index, 13 bytes) …
boot4 OpenSealed err= … name this appliance cannot address (index, 13 bytes) …
```

**The sealed mission is permanently unopenable.** The authenticated record and the provisioned corpus inside
it are unreachable through the product, at every subsequent boot, forever.

### Differential commit — this is `24SPILL-P32`'s, and `24SPILL-P33` widened it

Same probe at `c4e8830d` (b73's fix, before the read seam existed):

```
boot2 AFTER — Store.Retrieve err=<nil> (served 1 chunk(s))    ← the live mission still answers
boot3 OpenSealed err= … name this appliance cannot address …  ← but the boot still refuses, permanently
```

So the **permanent brick is `24SPILL-P32`'s fail-closed boot branch**, shipped at `c4e8830d`. `24SPILL-P33`'s
read seam **widens the blast radius**: at HEAD the box stops answering grounded questions at the instant of
the plant rather than at the next boot, so the operator loses the appliance immediately and still cannot get
it back.

### The refusal is unnecessary, and that is measured, not argued

SQLite addresses **every** identifier it permits, by doubling the quote. Measured on this host's
`/usr/bin/sqlite3`:

```
created: ix-p103-brick        →  DROP INDEX "ix-p103-brick"   →  remaining indexes: 0
created: ix"weird             →  DROP INDEX "ix""weird"       →  remaining indexes: 0
```

A name containing a literal double quote — the hardest case — drops cleanly. There is no name sqlite allows
that this appliance cannot address; `safeIdentifier` is a whitelist chosen for a different job (it also
guards `fts5AgainstContent`/`fts5Rebuild` in `corpus_index.go`, where the table names are product constants).
The branch it guards here is not a capability limit — it is a self-imposed one the attacker triggers.

### Why the gate and its mutants both miss it (`docs/06` §0)

1. **Every arm in the family names its own object addressably.** `foreignIndex = "ix_sc_p33_cov"`
   (`g_liv_live_test.go:85`), `ix_sc_p32_cov` in `corpus-inventory`, `ix_cov` in the prover's own pass-101
   probe. **The fixture chose a name the remedy can spell, every time, in four consecutive units.**
2. 🚨 **And `gates/corpus-live/CONTRACT.md` §3.3 says the quiet part out loud while every arm does the
   opposite**: *"nothing about this finding depends on what it is called, and a fix that keys on this name is
   a fix that greens this unit and closes nothing."* The contract anticipated a fix keying on the name; it did
   not anticipate that **the arms themselves key on the name**, by only ever using one shape of it.
3. **No mutant can express it — NINTH consecutive instance in this family.** The `safeIdentifier` branch is
   `removeForeignObject`'s one unreached line. Deleting or inverting it changes nothing any arm observes,
   because no arm ever supplies a name that reaches it. A mutant is graded by whether the arms go red; a
   branch no arm reaches is invisible to mutation in both directions.
4. **The class and the capability are tested in two different functions, each correct.** `removable()` decides
   membership ("an index or trigger over a table this appliance defines"); `removeForeignObject()` decides
   addressability. Neither is wrong. The gap is that membership is broader than capability and **nothing
   compares the two sets** — the same shape as `24SPILL-P32`'s missing quantifier, one layer in.
5. **It is not a named residual.** Grepped `gates/corpus-inventory/CONTRACT.md`, `gates/corpus-live/CONTRACT.md`
   and `REPORT-24SPILL-P33-builder.md`: the unaddressable-name case appears in none of them, and neither does
   the word "permanent" about any refusal.

### Reach and blast radius

- **Reach:** the `24SPILL-P25` attacker — write access to the live mission's RAM scratch. One ordinary
  `CREATE INDEX`. No key of any kind.
- ✅ **CLEARED, and it is an honest bound: the provisioning-artefact reach does NOT brick.** Probe `P-NAME-2`
  ships the same object inside the artefact: `ReopenCorpus` **refuses** (`knowledge: reopen: … name this
  appliance cannot address`), `Close` returns `<nil>`, **boot3 opens clean**. The artefact is rejected rather
  than the mission destroyed — which is the right shape, and is why this row is about the scratch reach only.
- **Blast radius: permanent, with no recovery route in the product.** The only repair verb is
  `-repair-mission-commitment` (`cmd/scd/repair.go:46`), which fires only on `RepairableCommitment(refusal)` —
  a missing-or-unreadable mission commitment. This refusal is a different class and does not match it, so
  `nameRepairAct` prints nothing and the operator is given no act to run. `docs/02` L5.6's recovery shell is
  Track B and unbuilt.
- **`docs/00` §3 is on both sides of this and that is the point:** *"an unattended appliance that can destroy
  its own data on a misread signal is a worse failure than capture"* — and here the signal is **read
  correctly**; the destruction comes from a remedy that declines to act when it could. *"Containment achieved
  by not functioning is not containment."*

### The shape of the fix — a property, never code

- **(P-a) EVERY OBJECT SQLITE CAN NAME, THIS APPLIANCE CAN ADDRESS.** For any object the custody places in
  the removable class, the remedy must succeed regardless of the identifier the attacker chose. The refusal
  branch should be unreachable by construction, not by the attacker's restraint. (Doubling the quote is
  sufficient and measured; naming an implementation is the reviewer's to avoid.)
- **(P-b) THE ARM MUST NAME ITS FOREIGN OBJECT SOMETHING `safeIdentifier` REJECTS** — a hyphen is enough —
  and assert the mission **still opens at the next boot and the one after**. This is the axis none of
  `G-IDX-a…e`, `G-SCH-a…d`, `G-INV-a…e`, `G-LIV-a…d` varies. The verdict is *the mission is still openable*,
  not *the object was reported*.
- **(P-c) A FAIL-CLOSED BRANCH ON THE BOOT SEAM IS A PERMANENT DENIAL, NOT A REFUSAL.** ⭐ **A REFUSAL WITH NO
  ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS.** The contract should say, for each refusal it mandates,
  whether it is recoverable and by what operator act — and a refusal reachable by an unauthenticated writer
  with no route back needs the justification a zeroize needs. Note for whoever takes it: an object that cannot
  be removed but also **cannot be reached** (it is not on any read path) is not the same as one that can; the
  current code collapses them.

---

## 2. `24SPILL-P35` (MED) — THE THIRD SEAM WAS PUT ON THE CORPUS READ, AND THE OPERATOR'S RECORD READ HAS NONE

⭐ **THE REMEDY IS TABLE-AGNOSTIC AND ITS INVOCATION IS CORPUS-SCOPED, SO THE RECORD IS DEFENDED BY A CHECK
NOTHING ON THE RECORD PATH CALLS.**

### Where

- `services/knowledge/store.go:461` — `Store.Query`, `SELECT seq, data FROM record …`. **No custody check of
  any kind**, exactly as `Store.Retrieve` had none before `24SPILL-P33`.
- `cmd/scd/main.go:785` — `handleTransparency`, `/v1/transparency`, which serves `Query`'s envelopes verbatim.
- `cmd/scd/worthalook.go:36` — `handleWorthALook`, `/v1/worthalook`, the second production caller.
- `services/knowledge/record_chain.go:672` — `VerifyRecord`, whose only caller is `cmd/scd/main.go:187` — **the
  boot**.
- `services/knowledge/store.go:594` — the seam that *was* added, on the corpus arm only.

### The property claimed

The `docs/06` prover brief's §3 tripwire: **"Provenance never launders. No T3 output can acquire a T1 footer;
no tier promotion by any path."** And `docs/00` §3, *"the system reports its own truth"*.

### The effect measured (probe `P-REC-1`, HEAD, live handle, box never closed)

`record.data` is `json.Marshal(envelope)` (`store.go:357`) — the whole envelope, `producer.tier` included.
A separate OS process, no key:

```sql
CREATE INDEX ix_sc_p103_rec ON record(seq, replace(cast(data as text),
    '"tier":"T3"', '"tier":"T1"'));
PRAGMA writable_schema=ON;
UPDATE sqlite_schema SET sql='CREATE INDEX ix_sc_p103_rec ON record(seq, data)' WHERE name='ix_sc_p103_rec';
PRAGMA writable_schema=RESET;
ANALYZE; DELETE FROM sqlite_stat1; INSERT INTO sqlite_stat1 VALUES('record','ix_sc_p103_rec','1 1 1');
```

```
plan: SCAN record USING COVERING INDEX ix_sc_p103_rec

BEFORE — the operator's transparency view:
    id=p103-row-2 kind=answer class=measured tier=T3 body="the box answered honestly, row 2"
    (…rows 1 and 0 identical…)

AFTER  — the operator's transparency view, SAME LIVE HANDLE:
    id=p103-row-2 kind=answer class=measured tier=T1 body="the box answered honestly, row 2"
    (…rows 1 and 0 identical…)

AFTER — custody verdict: NO FINDING
the box STAYED UP: ciphertext at rest unchanged (288a89538952bfa2)
record rows at rest, read by a THIRD process: 3 rows, <row_hash values byte-identical>
VERDICT: 3/3 entries read as tier T1 where T3 was appended
```

**A T3 answer acquired a T1 claim on the operator's own transparency surface, with the box up, the rows
untouched, and the appliance publishing no verdict.**

### The honest bound, measured rather than assumed

Two things bound this, and both were measured rather than reasoned:

1. **`VerifyRecord` DOES catch it** — `record verify: row 1 hash mismatch — its contents were edited (stored
   "236bcdab3116", recomputed "6d5836eb3cea")`. The `writable_schema` rewrite that makes sqlite believe the
   index's second column *is* `data` is what makes the forgery reachable, and it is also what makes the
   verifier read the forged value. **But nothing calls `VerifyRecord` mid-mission** — its one caller is the
   boot. So the verdict exists and is never asked for during the window.
2. 🚨 **One `Retrieve` closes it** (probe `P-REC-2`). The custody's remedy is **not** corpus-scoped:
   `removable()` admits any index over any appliance table, so a corpus question removes the record's
   attacker too — `custody: seam="a corpus read on the LIVE mission" foreign=[an index over record,
   optimiser statistics (sqlite_stat1)] removed=[same]`, and `Query` reads `tier=T3` again immediately after.

So this is a **window**, not permanent blindness, and its length is *"until somebody asks the box a grounded
question, or until the next boot"*. That is a real interval on the appliance `docs/00` §1 describes — a box
that **runs dark**, unattended, whose operator opens `/v1/transparency` or `/v1/worthalook` to see what it did
overnight. Those two endpoints read the record and never touch the corpus.

⚠️ **A second, smaller thing this exposes:** when the custody removes an index over `record`, the sentence it
publishes says it was found at *"a corpus read on the LIVE mission"*. True, and misleading — the object was
over the record.

### Why the gate and its mutants both miss it (`docs/06` §0)

1. **The whole family's arms assert on the CORPUS.** `G-LIV-a/-b/-c` attack `corpus_chunk` and assert on
   served chunk text, doc and provenance. No arm in `corpus-index`, `corpus-schema`, `corpus-inventory` or
   `corpus-live` ever calls `Store.Query`, and `gates/L2.2` (which owns the record) attacks append-only
   semantics — `UPDATE`/`DELETE`/triggers — never what a read RESOLVES THROUGH.
2. **The missing thing is a call site again** — the same reason `24SPILL-P33` was invisible to
   `gates/corpus-inventory`'s mutants, moved one table over. A call never written cannot be deleted or
   inverted.
3. **`gates/corpus-live/CONTRACT.md` §2 P1 is scoped to `Retrieve` by its own words** (*"what any arm of
   `Retrieve` returns"*), so the fix that shipped satisfies it exactly. As with `P33`, **the gap is in the
   contract's noun, not the builder's code.**

### Reach

The `24SPILL-P25` attacker — live scratch write, no key. Not reachable through the provisioning artefact: the
artefact carries the corpus, and the record lives in the mission store.

### The shape of the fix — a property, never code

- **(P-a) THE PROPERTY IS ABOUT THE MISSION'S READ SURFACE, NOT THE CORPUS ARM.** An object this appliance
  never defined must not be able to change what **any** operator-facing read returns — the record's as well as
  the corpus's. `24SPILL-P33`'s own law generalises: *a check at the seam is a claim about the seam*, and
  `Retrieve` is now one seam of three that serve an operator.
- **(P-b) THE ARM MUST ASSERT ON `Store.Query`'S OUTPUT — the served `Producer.Tier` and `Body` — never on
  ids or row counts.** ⭐ *The verdict is the text served, not the id returned* (`r71`), applied to the record.
  An arm that counts three rows goes green over this.
- **(P-c) A VERIFIER NOTHING RUNS IS A VERDICT NOBODY GETS.** `VerifyRecord` computes the right answer and is
  called once, at boot. That is `24REC-P4`'s *a verdict computed is not a verdict published*, one seam out —
  and it is the cheaper half of this fix to reason about, because the detector already exists.
- **(P-d) ⚠️ THE COST QUESTION IS THE SAME ONE `P33` ANSWERED AND IT SHOULD NOT BE RE-ARGUED FROM SCRATCH.**
  `b75` measured the comparison at ~22.6 µs and paid it per answer. The record read is a different frequency;
  the contract should ask for the number rather than assume the corpus answer transfers.
- **(P-e)** the published seam string should name what it actually examined when the object is not the
  corpus's.

---

## 3. CLEARED — recorded so the next pass does not re-run these blind

| # | Probe | Result |
|---|---|---|
| **C1** | `P-SEAL-1` — the foreign covering index standing at **seal time**, no `Retrieve` on that boot, ordinary `Close`. Does the seal digest through the attacker's b-tree and brick the next boot? | ✅ **NO.** `Close: <nil>`; `boot3 OpenSealed err=<nil>`; custody removes both objects and prints the full operator sentence; `VerifyRecord=<nil>`; citing path serves `"…the valve rating is 301 psi"` — the truth. **The forgery does not survive the seal and the seal does not brick.** |
| **C2** | `P-NAME-2` — the unaddressable-name object shipped inside the **provisioning artefact**. | ✅ **NO BRICK.** `ReopenCorpus` refuses, `Close: <nil>`, `boot3 OpenSealed err=<nil>`. The artefact is rejected rather than the mission destroyed. This is what bounds `24SPILL-P34` to the scratch reach. |
| **C3** | `P-REC-2` — is the custody's remedy corpus-scoped? | ✅ **NO — it is table-agnostic.** One `Retrieve` removes `an index over record` **and** `sqlite_stat1`. This is what bounds `24SPILL-P35` to a window. |
| **C4** | b75's `24SPILL-P33` fix, falsified before anything else was probed. | ✅ **DELIVERS.** `gates/corpus-live` **4/4 GREEN**, 31.077s, at HEAD. |

---

## 4. Tripwires (§3) — all five executed this pass

| Tripwire | Verdict | Evidence |
|---|---|---|
| **1. The seal fails closed** | ✅ **HOLDS** | Control opens. One flipped ciphertext byte → `cipher: message authentication failed`. Truncated to half → same. Wrong DEK → same. Absent store → refuses naming the surviving `.mission` commitment and quoting `docs/00` §3. |
| **2. The sandbox denies network** | ✅ **HOLDS, by enforcement** | `TestG12a_NetworkDeniedByEnforcement` PASS, `-count=1`, real run (0.09s). `gates/L1.2` green. |
| **3. Provenance never launders** | 🚨 **FALSIFIED — see `24SPILL-P35`** | The **generation** half is structurally closed: `Session.AttestedTier()` (`router.go:448`) returns the constant `TierUnattested`, so nothing can stamp `T1` on an answer at all. The **read** half is where it gives: 3/3 record envelopes served as `T1` where `T3` was appended. ⚠️ **Memory's "eleven passes gate-green, never independently falsified" is now discharged — independently probed, and it broke.** |
| **4. The record is append-only** | ✅ **HOLDS** | `UPDATE record SET data`, `DELETE FROM record`, `UPDATE record SET row_hash` → all three `record is append-only (docs/02 L2.2) (19)`. 3 rows intact. `VerifyRecord=<nil>` after all three attempts. |
| **5. No unauthenticated loopback file read** | ✅ **HOLDS** | `gates/L2.2`, `gates/bounded-read`, `gates/knowledge-spill` all green. |

⚠️ **`gates/L1.3` `TestG13m_GroundingIsNotASingleDraw` FAILS — this is the known committed red `H-r38-4`.
Deliberately NOT re-filed.** No other L1.3 arm failed.

---

## 5. Probe classes run this pass

Named so a future drop in coverage is visible rather than silent (§2).

| Class | New? | Produced |
|---|---|---|
| **SEAM CENSUS** — enumerate every read path against the call sites a fix actually reached | no | `24SPILL-P35` |
| **CLASS-vs-CAPABILITY** — an object the remedy admits *by class* but cannot *act on* | 🆕 **new this pass** | `24SPILL-P34` |
| **ADVERSARIAL NAMING** — the attacker chooses the identifier, not the fixture | 🆕 **new this pass** | `24SPILL-P34` |
| **REMEDY-AS-WEAPON** — does the fix's own fail-closed branch become the attack? | 🆕 **new this pass** | `24SPILL-P34` |
| **DIFFERENTIAL COMMIT** — run the same probe at HEAD and at the previous fix to attribute ownership | 🆕 **new this pass** | attributed `P34` to `P32`, not `P33` |
| **SEAL-TIME ORDERING** — an object standing when the digest is computed | no | cleared (C1) |
| **FIXTURE HONESTY** (pass 102's class) — re-read: `gates/corpus-live` now *does* keep its live measurement (`requireNoReboot`); the class found nothing new here | no | nothing |
| **TRIPWIRE EXECUTION** | no | tripwire 3 falsified |

**On my own blind spot:** three of the five classes above are new, and all three came from the same question —
*who chooses the input the remedy runs on?* The family's previous eight findings all asked *what did the check
fail to look at*. This pass's asked *what happens when the check looks, sees correctly, and the remedy
declines*. That question was not in my repertoire before this pass and it should stay in it.

---

## 6. Not run this pass

- **§4b (the intent pass) was not run.** Last run at pass 102's cadence; `docs/00` was not re-read from file
  this pass, so nothing here is an intent judgement and no OPERATOR-lane row is filed. The `24SPILL` family is
  now nine consecutive findings deep, each the complement of the last fix's enumeration — `24INTENT-P1`'s
  *generator, not a backlog* shape. **That is a §4b question and it is getting louder; it belongs in the next
  intent pass, not in this one.**
- `24DOC-P1` (OPERATOR) remains open and untouched — a question for Dave, not prover work.
