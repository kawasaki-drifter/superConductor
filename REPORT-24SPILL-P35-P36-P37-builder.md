# REPORT — `24SPILL-P35` (`gates/record-custody`) and `24SPILL-P36`+`-P37` (`gates/seal-image`)

**HEAD at start:** `92d35671` (REVIEW r75). **Three `OPEN · REVIEWER` rows were gated and all three were RED
at HEAD; all three are now green.** Four commits, all product code plus two probe files.

| unit | at HEAD | now |
|---|---|---|
| `gates/record-custody` | `G-REC-a` **RED**, `-b`/`-c` green | **`ok 19.572s`** — 3/3 |
| `gates/seal-image` | `G-IMG-a`/`-b`/`-d` **RED**, `-c` green | **`ok 57.243s`** — 4/4 |

I confirmed both units RED here before writing a line, rather than inheriting the reviewer's measurement.

---

## §1 What I built

### `24SPILL-P35` — `services/knowledge/record_custody.go` (new), one call in `Store.Query`

`takeRecordCustodyAtRead` delegates to the **shipped** `takeCorpusInventoryCustody` (CONTRACT §3.2 — no
second comparison). `corpus_inventory.go` and `corpus_live.go` are **not edited, not one byte**.

⚠️ **The call is NOT spelled `takeCorpusInventoryCustodyAtRead(ctx)`, and that is deliberate.**
`gates/corpus-live`'s accepted mutants `g-liv-a` and `g-liv-c` both assert
`grep -cF 'takeCorpusInventoryCustodyAtRead(ctx)' store.go` **== 1**. A second occurrence of that text would
have rotted two accepted mutants for no property (`H-r46-1`). The delegation is shared; the call is this
seam's own.

**It sits AFTER the `Limit` bound and BEFORE the read**, and both halves are load-bearing — §6.6's first and
fourth owed mutants are exactly those two mistakes.

### `24SPILL-P36`+`-P37` — `services/knowledge/seal_image.go` (new) + four wiring sites

1. **`Store.Close`** asks for `PRAGMA wal_checkpoint(TRUNCATE)` on the **live handle** and reads the status.
2. **`Seal`** reads `fold.image(s.workPath)` — the recovered serialization when one was needed — and then
   **certifies `pt`, the byte slice about to be encrypted.**
3. **`SealedStore.Close`** now detaches **even when `Seal` reports**.
4. **`OpenSealed`** no longer hands the operator sqlite's own sentence.

---

## §2 `gates/seal-image` §6 — the obligations, answered in order

### §6.1 — the checkpoint status, and what was done when it was not OK

🚨 **THE OBVIOUS DISCRIMINATOR IS FALSE, AND SO IS THE SECOND-MOST-OBVIOUS ONE.** Measured before a line of
the fix existed (`services/knowledge/p37_checkpoint_probe_test.go`, the product's own handle against a real
separate `/usr/bin/sqlite3`):

```
holder                              PRAGMA wal_checkpoint(TRUNCATE)      the MAIN FILE ALONE afterwards
──────────────────────────────────────────────────────────────────────────────────────────────────────
nobody                              busy=0  log=0   ckpt=0               3 of 3 record rows
connected, idle                     busy=0  log=0   ckpt=0               3 of 3 record rows   ← P37's holder
inside an open READ TRANSACTION     busy=1  log=36  ckpt=36              3 of 3 record rows   ← COMPLETE
read txn pinned BEFORE the writes   busy=1  log=40  ckpt=28              0 of 4 — "database disk image is
                                                                          malformed"
```

⭐ **SO THE DISCRIMINATOR IS `ckpt == log`, AND IT IS NEITHER `busy == 0` NOR `log == 0`.** `busy` is about a
**lock**; `log` is about the WAL's **length**; only `ckpt == log` is about whether every frame that was in
the write-ahead log is now in the file about to be sealed. **Both of the cheaper readings refuse an honest
mission** the moment any reader happens to be inside a transaction — which is §2 P5, and it is the same shape
as the `os.Stat(workPath+"-wal")` discriminator the reviewer measured false before freezing an arm on it
(§3.3), arriving one layer down. *(`log`/`ckpt` are `(-1,-1)` for a database not in WAL mode, and `-1 == -1`
is the right answer there too: there was no write-ahead log, so nothing was left out.)*

**When `ckpt < log`: `VACUUM INTO`.** It reads through the live connection — which sees the WAL — and writes
a complete standalone database needing **no checkpoint lock**, so it is not a wait (§3.5). Measured
recovering **4 of 4 rows in 3.3 ms** from the exact state where the checkpoint moved 28 of 40 pages, and
**1.3 ms** in the read-transaction case. `Seal` then encrypts that file. If the recovery also fails, the
operator is told, at the time, in `walFoldIn.report`.

⭐ **AND THE FOURTH ROW IS THE REVIEWER'S ONE-UNIT JUDGEMENT ARRIVING AS ONE MEASURED FACT.** A partial
checkpoint does not leave a **short** database, it leaves a **malformed** one. **`24SPILL-P37`'s state IS
`24SPILL-P36`'s artefact.** Gated apart, a `P37` fix that keyed on `busy` and a `P36` parse of the path would
each have looked right.

### §6.2 — which statement forces the parse, measured rather than reasoned

`p36_seal_parse_probe_test.go`'s matrix, re-run at this HEAD:

```
candidate                                          | healthy | forged (ONE row)
---------------------------------------------------+---------+------------------
sql.Open ONLY (no statement)                       | clean   | clean          ← 100% BLIND
PRAGMA schema_version                              | clean   | clean          ← 100% BLIND
db.Ping()                                          | clean   | ERROR
SELECT count(*) FROM sqlite_schema                 | clean   | ERROR
SELECT count(*) FROM corpus_chunk                  | clean   | ERROR
PRAGMA quick_check                                 | clean   | ERROR
PRAGMA integrity_check                             | clean   | ERROR
knowledge.Open (the reference — what the boot does) | clean  | ERROR
```

**Mine is `SELECT type, name FROM sqlite_schema`, iterated to exhaustion.** sqlite defers the schema parse
until something needs it; reading `sqlite_schema`'s rows is what needs it. It is `O(schema)`, and it is the
same family as the reference (`knowledge.Open`) without `migrate()`'s writes.

🚨 **`PRAGMA schema_version` IS CONFIRMED 100 % BLIND** — §6.8's first owed mutant, which is mine
(`H-dry75-4`), is a real and coherent fix that closes nothing. **`G-IMG-b` must red it.**

**And the check is not only "does it parse".** It also requires the image to declare `record` and
`corpus_chunk`. That second half is what makes `G-IMG-d`'s writer arm refuse **at the seal** rather than two
boots later (see §4).

### §6.3 — bytes or path

⭐ **THE BYTES.** `certifySealedImage(pt, workPath)` takes the byte slice as its argument; a path is not a
parameter. `pt` has already been read and is exactly what `Encrypt` is handed, so nothing any other process
does to the scratch from that moment changes what was certified. **This closes `DIRECTION B`** — my own dry
pass measured the path shape being defeated by the same writer it was written against (forged before the
read, restored after ⇒ the permanent brick sealed with the check GREEN).

The materialisation exists only because sqlite parses files and not byte slices, and it is destroyed before
`certifySealedImage` returns. **It is `?mode=ro&immutable=1`**, measured (§3.4, dry-pass Q5) and re-measured
here:

```
file:%s                       during=[work.db-shm work.db-wal]  after-close=[(none)]
file:%s?mode=ro               during=[work.db-shm work.db-wal]  after-close=[work.db-shm work.db-wal]  ← SPILLS
file:%s?mode=ro&immutable=1   during=[(none)]                   after-close=[(none)]                   ← MINE
```

**Cost of the race-free shape: 289 µs at 90 KB, 372 µs at 962 KB, 803 µs at 7.5 MB — once per seal.**

### §6.4 — `§3.3` re-measured on the product's own close

The reviewer's measurement is `/usr/bin/sqlite3`'s close; mine is `Store.Close`'s, on the same host, **with
the fix in place**:

```
honest close:            t+0/50/500 ms   main 57344 B   -wal ABSENT    -shm ABSENT   → 3 of 3 rows
close with a holder:     t+0/50/500 ms   main 57344 B   -wal 0 B       -shm 32768 B  → 3 of 3 rows
```

⚠️ **AND THIS CONFIRMS §3.3 FROM THE OTHER SIDE.** On the product's own close the `modernc` driver *removes*
both sidecars on the honest path but leaves a **zero-length `-wal` and a 32 768-byte `-shm`** whenever a
holder is present — so `os.Stat(workPath+"-wal") == nil` would have refused **exactly the case the fix now
handles correctly**, and existence-vs-length remains host- and driver-dependent. **No line of this fix
observes a sidecar.** The verdict is what sqlite *moved*.

At HEAD, without the fix, the same held close left `main 4096 B, -wal 148352 B` and **0 of 3 record rows in
the file `Seal` encrypts** — the finding, reproduced on the product's own close.

### §6.5 — 🚨 what happens to a mission **ALREADY SEALED** in either state

**This is the half the fix does not answer, and it is stated rather than left to be discovered.**

- **Already sealed under `P37`** (a box shut down with a second connection open): the artefact holds a main
  file missing that session's work. It **opens**, and `checkSealedRecord` refuses it with
  `recordLossRefusal` — *unchanged*, and **that sentence is still wrong about what happened**: it says
  something *wrote*. Nothing wrote. My fix prevents new ones and does not improve old ones, and I could not
  find an honest way to distinguish them at the boot: at that point the WAL is gone, and a short record and a
  destroyed record are the same bytes. ⚠️ **`G-IMG-d` passes today because the reader case no longer refuses
  at all**, not because the appliance learned to tell the two apart on an artefact already in that state.
- **Already sealed under `P36`**: the artefact will not parse. It now refuses in **this product's words**
  with `unopenableSealedMission`, and — deliberately — **it does not tell the operator to delete it.** Prover
  pass 105 measured that artefact still holding the corpus and sixteen schema objects while the refusal one
  seam over named its removal as the route back.
- **There is no in-product act that returns either mission.** `docs/02` L5.6's recovery shell is Track B and
  unbuilt; `cmd/scd/repair.go`'s `-repair-mission-commitment` is a different class. Both refusals say so.

### §6.6 — what this cost the accepted mutants

**Measured on a committed tree, one unit per invocation.** `--verify-applies` clean on: `corpus-live` (4),
`corpus-inventory` (4), `corpus-index` (4), `corpus-schema` (4), `corpus-address` (5), `L2.2` (17),
`record-wiring` (12), `seal-checkpoint` (5), `seal-corpus` (5), `seal-generation` (5), `seal-absence` (6),
`seal-repair` (7), `zeroize-plaintext` (22), `zeroize-shred` (12), `zeroize-staging` (34), `bounded-read`
(11), `provision-reopen` (7), `rest-plaintext` (5), `knowledge-spill` (4), `scan-destination` (4).

**FINAL ROT DEBT: ZERO.**

🚨 **But it was not zero on the first shape, and the way it rotted is worth the reviewer's attention.** My
first version put the seal's two temporaries into `dbSidecars`. That **rotted `g-pt-b` and `g-pt-d`** — and
**not by their mutation**, which applied fine, but by their **over-apply self-check** pinning the literal
`var dbSidecars = []string{"-wal", "-shm", "-journal"}`. ⭐ **IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT
THE MUTATION** (`REVIEW-r74`'s law), measured rather than predicted.

I moved them to their own list, `applianceWorkingCopies`, which holds the same property — `dbWorkingSet` is
still the **one** place both the destruction and the observation get their paths from — and is truer:
`dbSidecars` is a fact about **sqlite**, the new list is a fact about **this appliance**, and folding them
together made `dbWorkingSet`'s own name for them ("every sidecar sqlite may have written") false.

### §6.7 — the journal mode

**Unchanged.** `store.go:116` still opens `journal_mode(WAL)` and `store.go:116`'s comment ("WAL for durable
append") still holds. §3.9's alternative — dropping WAL, which makes `P37` unreachable by construction — was
not taken, so nothing was traded.

### §6.8 — the owed mutants

All five are writable against this fix, and I say so per mutant because the contract asks:

| owed mutant | writable? | which arm should red it |
|---|---|---|
| `the-parse-is-asked-as-PRAGMA-schema_version` | **yes** — replace `parseCertify`'s body with a `PRAGMA schema_version` scan. Confirmed 100 % blind above. | `G-IMG-b` |
| `the-parse-is-asked-of-the-path-not-the-bytes` | **yes** — `certifySealedImage(pt, workPath)` → `parseCertify(workPath)`. ⚠️ **See §5 hole (1): I do not think `G-IMG-a` can red this one**, and that is a hole in the contract rather than in the fix. | `G-IMG-a` |
| `the-wal-is-deleted-instead-of-folded-in` | **yes** — replace `foldWalIntoImage`'s pragma with `shredFile(s.path + "-wal")`. | `G-IMG-a` **and** `G-IMG-c` |
| `the-seal-refuses-instead-of-completing` | **yes** — return `ferr`/`ierr` from `Seal` before `shredDBFiles`, and/or restore `SealedStore.Close`'s early return. | `G-IMG-a`/`-b` on survival, `requireNoPlaintextSurvives` on the scratch |
| `any-second-holder-of-the-file-is-refused` | **yes** — `walFoldIn.whole()` → `w.busy == 0 && w.ckpt == w.log`. ⭐ **This is not a strawman: `busy` is the reading the finding's own prose points at, and it is what I would have shipped had I not measured.** | `G-IMG-c` must red it, `G-IMG-a` must not |

---

## §3 `gates/record-custody` §6 — the obligations, answered in order

### §6.1 — the CLASS, and which members are covered

Written down in `record_custody.go` rather than in this report alone, because *this family has twice found
the next member one round later*. **The class is: every read that resolves through sqlite's query planner on
the live handle and whose result reaches an operator or an attestation.**

| member | state |
|---|---|
| `Store.Retrieve` | seamed at `24SPILL-P33` |
| `Store.Query` | **seamed here** |
| `Store.VerifyRecord` | **the third — and it is settled by MEASUREMENT, not by a call graph** (below) |
| `Store.Append`'s chain read | the write path, not a read surface; different axis (`24SPILL-P25`) |
| `CorpusIndexCustody()` | an in-memory memo. No SQL, no planner. Out of the class. |

**`VerifyRecord` measured under the forging index** (`p35_record_class_probe_test.go`):

```
Q1: VerifyRecord FAILED CLOSED — it is not silently re-aimable. The chain hash is over the bytes that
    were APPENDED, so a re-aimed read produces a mismatch and never a false pass.
Q2: "record verify: row 1 hash mismatch — its contents were edited"
```

So it is **not** an unseamed member, and the fix is complete for the class today. ⚠️ **But see §5 hole (3):
that sentence is wrong, and it is wrong in exactly the way `G-IMG-d` exists to forbid one artefact over.**

### §6.2 — what it cost, measured against MY fix

```
  200 corpus rows: seam median 39.583µs | seamed Store.Query(10) median 53.000µs | seam = 74.7% of the read
 5000 corpus rows: seam median 21.958µs | seamed Store.Query(10) median 45.042µs | seam = 48.8% of the read
40000 corpus rows: seam median 27.708µs | seamed Store.Query(10) median 41.833µs | seam = 66.2% of the read
```

**FLAT in corpus size — `O(schema)`, confirmed.** ~22–40 µs, and it is roughly half of the seamed read,
i.e. **it roughly doubles `Store.Query`**, which agrees with the reviewer's inherited 103–159 % add-on
figure. §3.3 notes both halves point opposite ways; **I chose to pay it unconditionally**, for
`corpus_live.go`'s recorded reason: the two cheap gates are `PRAGMA schema_version` (**settable under
`writable_schema=ON`, which is a statement this attacker already runs** — and now independently confirmed
100 % blind by the `P36` matrix in §2) and `PRAGMA data_version` (documented UNPREDICTABLE ACROSS
CONNECTIONS, and `Query` reads through a pool). **22 µs on two HTTP handlers is not a number worth buying a
disarmable check with.**

### §6.3 — what the published seam string now says

`recordSeamRead = "a record read on the LIVE mission"`. With `describeForeign` already rendering *"an index
over record"*, the operator gets both halves: **where the appliance was standing when it looked, and what the
object stood over.**

⚠️ **One residue, named:** a record-shaped object found at a **corpus** read still reads *"a corpus read on
the LIVE mission"*. That is correct rather than a leftover — the seam names the read, not the object — but it
is the sentence (P-e) complained about, and I am not claiming (P-e) is fully discharged. **No arm asserts
this**, by the contract's own §5 decision.

### §6.4 — a mission ALREADY SEALED with such an object

`24SPILL-P32`'s boot seam already refuses/removes over one at `OpenSealed`, so the artefact opens and the
object is removed before anything is served — **and the operator is told through
`Store.CorpusIndexCustody()`**. No act is required of them. This fix changes nothing about that path.

### §6.5 — what it cost the accepted mutants

**Nothing.** `corpus-live` 4/4, `corpus-inventory` 4/4 still apply, plus the eighteen other units in §2's
§6.6 list.

### §6.6 — the owed mutants

All five shapes are writable against this fix. The **fifth is correctly ruled inadmissible** by the contract
(it is a mutation of the arm), and its answer stands: `assertRecordIsWhatWasAppended` compares tier, class
and body per entry and never compares a length.

---

## §4 What I changed that the contracts did not ask for, said plainly

1. **`SealedStore.Close` now detaches even when `Seal` reports.** Not asked for by name; required by §2 P3.
   At HEAD, `Seal` returning *anything* — including the pre-existing soft reports about the record mark, the
   corpus attestation and the commitment — skipped `detachScratch` and left the mission's RAM volume mounted.
   ⚠️ **That was already true before this round and no arm reached it**, because at HEAD `Seal` only reports
   on wiring faults. **The key is still destroyed only on a clean seal**, deliberately: crypto-shredding the
   DEK on the way out of a *reported* failure turns a refusal into the destruction `gates/corpus-address`
   exists to forbid.
2. **`certifySealedImage` requires `record` and `corpus_chunk` to be declared**, not merely that the image
   parses. This is why `G-IMG-d`'s writer arm now refuses **at the seal** with a `24SPILL-P36` sentence
   rather than two boots later with `recordLossRefusal`. ⚠️ **`gates/seal-checkpoint` is still green** — I
   ran it — but the reviewer should know that the *timing* of that refusal moved for the `DROP TABLE record`
   case, and decide whether `24SPILL-P25`'s property is still being taken where that unit means it to be.
   **This is the single change in this round most likely to be judged wrong, and it is the one I would revert
   first if asked.**

---

## §5 HOLES

1. 🚨 **I do not believe `G-IMG-a` can red §6.8's second owed mutant, and the contract predicts this in its
   own §5.** `the-parse-is-asked-of-the-path-not-the-bytes` is `certifySealedImage(pt, …)` →
   `parseCertify(workPath)`. Because `Store.Close` now folds the WAL in *before* `Seal` reads, **the path and
   the bytes really are the same thing on every arm this unit drives**, so the mutant is behaviourally
   identical under `G-IMG-a`, `-b`, `-c` and `-d`. The interlock the unit was built on — a path-parse
   answering CLEAN about a database the seal does not capture — is closed by the `P37` half rather than
   detected by the `P36` half. **§3.1's constraint is therefore satisfied by argument and by construction,
   and it is not enforced by any arm.** The contract says exactly this about `DIRECTION B` and says the
   requirement "will not fall out of the arms"; I am recording that the same is true of the interlock itself
   once the fix is ordered this way. **If the reviewer wants it enforced, the arm needed is one where the
   fold-in is impossible and the parse must still be right** — the `ckpt < log` state, which no arm reaches.
2. 🚨 **`24SPILL-P37` HAS A THIRD ROUTE THIS FIX DOES NOT CLOSE AND NO ARM DRIVES: the reader that pins its
   snapshot BEFORE the session's writes.** I measured it (`busy=1 log=40 ckpt=28`, and the main file is
   *malformed*, not merely short). **My fix handles it** — `ckpt != log` ⇒ `VACUUM INTO` ⇒ 4 of 4 rows — but
   that path is exercised only by my own probe, never by a gate. The unit's holder connects *after* the
   appends and stays idle, which is the case the explicit checkpoint alone already solves. ⭐ **So the
   recovery limb of the `P37` fix is entirely un-gated**, and a future builder could delete it and pass 4/4.
   **This is the most valuable arm the unit is missing.**
3. ⚠️ **`VerifyRecord` TELLS THE OPERATOR THEIR RECORD WAS EDITED WHEN NOTHING WAS EDITED.** Measured:
   `record verify: row 1 hash mismatch — its contents were edited`, published over a store whose record bytes
   are byte-identical and whose *read was re-aimed*. ⭐ **This is `G-IMG-d`'s law — a reader is not a writer
   — and `REVIEW-r75` §7(2)'s law — an honesty check read through the same poisoned plan is not an honesty
   check — arriving together IN THE PRODUCT rather than in a fixture.** It is not `24SPILL-P35`'s subject
   (the fix makes `Query` serve the truth), `gates/record-custody` §5 explicitly does not grade published
   verdicts, and I did not touch it. **It is a finding and I am filing it here because I have nowhere else to
   put one.** `docs/00` §3, *"The system reports its own truth."*
4. ⚠️ **A mission already sealed under `24SPILL-P37` is still accused of a write.** §2 §6.5 above. The fix is
   preventive only, and at the boot the evidence that would distinguish the two cases is exactly what was
   lost. I could not find an honest discriminator and did not invent one.
5. ⚠️ **`certifySealedImage` writes a full copy of the mission's plaintext to the scratch on every seal.** It
   is RAM-backed, it is a member of `dbWorkingSet` so both the shred and the observation reach it, and it is
   destroyed before the function returns whether or not the parse succeeded. But it is **new mission
   plaintext at rest for the length of one parse**, and on a box whose scratch fell back to durable storage
   that is a real `TRACKB-SEAL` surface. **The alternative — parsing the path — is the one §3.1 forbids.** I
   took the trade knowingly and it should be contested if the reviewer disagrees.
6. 🚨 **`gates/scan-destination`'s `G-CELL-b` IS RED BECAUSE OF THIS FIX, AND I BELIEVE IT IS A GATE BUG.
   I have not touched it.** `g_cellb_stored_cell_census_test.go:463`:

   ```
   G-CELL-b INCONCLUSIVE: foldWalIntoImage (seal_image.go:175) scans 3 destination(s) but the SQL this
   census joined to it selects 1 expression(s):
     PRAGMA wal_checkpoint(TRUNCATE)
   ```

   **The association is CORRECT** — the nearest literal really is that pragma. What disagrees is the
   census's own model: `bSelectList` (line 577) is

   ```go
   if strings.HasPrefix(u, "PRAGMA") {
       return []string{"<pragma>"}     // "A PRAGMA yields a single computed expression."
   }
   ```

   ⭐ **AND THAT IS NOT TRUE OF EVERY PRAGMA.** `PRAGMA wal_checkpoint` returns **three** columns
   (`busy`, `log`, `checkpointed`). Until this round the tree's only scanned pragma was
   `record_chain.go:413`'s `PRAGMA data_version`, which returns one — so the census has never met a
   multi-column pragma and its one-expression assumption was true by accident.

   **The property is not at risk, by the census's own words.** Its `PART 2` header says *"only a bare
   column reference in a SELECT list is a cell. COUNT(*), MAX(seq), a literal and a PRAGMA are computed
   by SQLite and no stored byte reaches them"* — so all three of these destinations are `computed`
   however many there are, and a mis-association on a PRAGMA cannot manufacture a false clean. **Only
   the arity self-check breaks.**

   **The repair is the reviewer's** (`docs/03` §3) and I think it is one line: have `bSelectList` return
   `len(call.Args)` copies of `<pragma>`, or exempt a PRAGMA from the arity check and classify its
   destinations `computed` directly. I have deliberately **not** reshaped `foldWalIntoImage` to satisfy
   the heuristic — scanning into a `[]any` slice so the census counts one argument, or routing the
   status through `pragma_wal_checkpoint(...)` as a table-valued function so it counts three, would both
   be worse code written to fit an AST census, and the second would additionally make the census
   classify computed pragma output as **stored cells**. **That is routing around the gate and I did not
   do it.**

7. ⚠️ **`gofmt -e -l` reports three files unformatted, and none of them are mine:**
   `services/seal/seal_darwin.go`, `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`. **Pre-existing** —
   `seal_darwin.go` is unformatted at `HEAD~2` and the last commit touching any of them is `07903507`. Not
   fixed, because a formatting sweep across files I did not otherwise touch is a diff nobody asked for. **But
   `gofmt` is not clean on this tree and no gate says so.**
8. ⚠️ **`H-dry75-3` is unchanged and is now mine to carry too.** `G-STG-w` FAILs in a large sweep and is `ok`
   alone. The reviewer named it as r76's first item and did not reach it. My full-tree sweep result is
   reported in §6 **with that unit carved out by hand**, which is exactly the standing manual exception
   `REVIEW-r75` §8 says rots.

---

## §6 The exact commands

```sh
# the units, confirmed RED at 92d35671 before anything was written
go test -tags gate -count=1 -p 1 ./gates/seal-image/ ./gates/record-custody/    → FAIL, FAIL

# the measurements the fix's shape was chosen from
go test -count=1 -run 'TestProbeP37Q1|TestProbeP37Q2|TestProbeP37Q3|TestProbeP37Q4' -v ./services/knowledge/
go test -count=1 -run 'TestProbeP36Q1|TestProbeP36Q4|TestProbeP36Q5' -v ./services/knowledge/
go test -count=1 -run 'TestProbeP35' -v ./services/knowledge/

# the units, green
go test -tags gate -count=1 -p 1 ./gates/record-custody/   → ok  19.572s
go test -tags gate -count=1 -p 1 ./gates/seal-image/       → ok  57.243s

# the neighbourhood, one serial invocation each (H-b60-12)
go test -tags gate -count=1 -p 1 ./gates/corpus-live/ ./gates/corpus-inventory/ ./gates/corpus-index/ \
    ./gates/corpus-schema/ ./gates/corpus-address/ ./gates/L2.2/ ./gates/record-wiring/     → 7 × ok
go test -tags gate -count=1 -p 1 ./gates/seal-checkpoint/ ./gates/seal-corpus/ ./gates/seal-generation/ \
    ./gates/seal-absence/ ./gates/seal-repair/ ./gates/zeroize-plaintext/ ./gates/zeroize-shred/ \
    ./gates/bounded-read/ ./gates/provision-reopen/ ./gates/rest-plaintext/ ./gates/knowledge-spill/
                                                                                            → 11 × ok

# rot, on a COMMITTED tree, ONE UNIT PER INVOCATION
sh scripts/mutants.sh --verify-applies gates/<unit>     × 20 units    → all clean

go build ./... && go vet ./services/knowledge/    → rc=0
```

**Full-tree sweep:** see §7.

---

## §7 The full sweep

*(filled in below once the ~50-minute serial `./gates/...` run completed — see the appended section.)*
