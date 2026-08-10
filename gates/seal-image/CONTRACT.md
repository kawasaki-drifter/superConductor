# gates/seal-image — CONTRACT

**The property, one sentence:** *what `Seal` encrypts must be the database this product just closed, and a
database this product can open again* — the seal reads a **file**, and neither question is ever asked.

Authored r75 (2026-08-10), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P37` (**HIGH**, REVIEWER lane,
prover pass 105) and `24SPILL-P36` (**HIGH**, REVIEWER lane, prover pass 104). No remedy exists at HEAD;
`G-IMG-a`, `-b` and `-d` are RED and that is correct, `G-IMG-c` is GREEN and must stay green. Nothing here
restates `docs/`; it references it.

---

## §1 The defect — two questions, one line apart, neither asked

`seal_db.go:885` is the whole of it:

```go
func (s *SealedDB) Seal() error {
	pt, err := os.ReadFile(s.workPath)   // #nosec G304 -- our own working path
	…
```

**`24SPILL-P37` — ARE THESE BYTES *THE* DATABASE?** `store.go:116` opens with
`_pragma=journal_mode(WAL)`, so from that line on the database is `work.db` **plus `work.db-wal`**.
`Store.Close()` (`store.go:133`) is `db.Close()`; folding the WAL in is sqlite's **implicit, conditional,
unreported** last-connection checkpoint, and **there is no `PRAGMA wal_checkpoint` anywhere in this tree**.
A second process that merely **holds an sqlite connection** takes that checkpoint away: sqlite cannot get the
lock, **skips it, reports nothing**, and `Close()` returns `<nil>`. `Seal` then encrypts a main file missing
everything the session did, under the real mission key, and `detachScratch()` (`sealed_open.go:517`) destroys
the `-wal` three lines later.

⭐ **A `-wal` THAT SURVIVES THE SQLITE CLOSE IS THE STATEMENT "THE IMAGE I AM ABOUT TO SEAL IS NOT THE
DATABASE" — AND THE PRODUCT DISCARDS IT.**

**`24SPILL-P36` — ARE THESE BYTES *A* DATABASE?** One forged `sqlite_schema` row whose `type` cell disagrees
with its `sql` cell. sqlite enforces the agreement and **rejects the whole image**. `Close()` returns `<nil>`,
every attestation is minted **correctly, from memory, exactly as designed** — the record checkpoint
(`24SPILL-P25`), the corpus attestation (`-P28`), the generation (`-P27`), the `.mission` commitment (`-P24`)
— and wrapped around bytes that can never be parsed again.

⭐ **THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY.**

### 🚨 Why they are ONE unit, and it is measured rather than argued

`REPORT-frontier-dry-builder-ebbeb06b.md` §2 Q3, the builder's own dry-pass measurement: the obvious
implementation of `24SPILL-P36`'s fix is `parseCheck(s.workPath)` beside that `ReadFile`, **and sqlite opens
by path.** Under `24SPILL-P37`'s condition a path-parse opens `work.db` **and** `work.db-wal`, replays the
WAL, finds a perfectly sound three-row mission and answers **CLEAN** — about a database the seal does not
capture.

**Gated apart, that implementation is green on every `P36` arm and closes nothing. Gated together, `G-IMG-a`
reds it.** ⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS** (`docs/04`; the gate/mutant law list), and
here the two findings are the same statement's two halves: *the bytes I am sealing are not the database.*

The converse also holds and is why `G-IMG-b` is not folded into `G-IMG-a`: a checkpoint that makes the image
whole says nothing about whether it parses, and a mission whose WAL was folded in perfectly can still carry
one forged row.

### 🚨 Why five consecutive gated units could not see `24SPILL-P37`, stated rather than discovered

1. 🚨 **THE UNIT OF THE BUG IS A FILE FIVE UNITS HAVE NEVER NAMED.** `gates/corpus-index`, `-schema`,
   `-inventory`, `-live` and `-address` all reason about objects **inside** the database. **Not one arm in
   this repository has ever looked at `work.db-wal`.**
2. 🚨 **`Store.Close()` RETURNS `<nil>` IN BOTH THE HONEST AND THE DESTROYED CASE**, and that is the value the
   arms assert on. **Measured at HEAD, both halves of `G-IMG-a`: `Close returned <nil>`.**
3. **NO MUTANT CAN EXPRESS IT — the ELEVENTH consecutive instance in this family.** The failing step is
   sqlite's, implicit and silent; **no product line performs the checkpoint**, so none can be deleted or
   inverted, and a statement absent cannot be mutated.
4. 🚨 **THE ARMS AND THE ATTACK AGREE.** Every sealed-mission fixture in the tree closes with **no other
   connection open**, because that is what a test process looks like. `24GROUND-P4`'s shape, new place.
5. ⚠️ **`24SPILL-P25`'s FIX IS WHAT MAKES IT PERMANENT** — the fourth finding in this family where a correct
   fix converted a soft failure into a permanent denial. Taking the record mark **from memory** is right, and
   it is what turns a silent shortfall into `recordLossRefusal`.

### And `24SPILL-P36`'s own reason, which is different

🚨 **THE FAILURE PRECEDES EVERY CHECK THE FAMILY BUILT.** `takeCorpusInventoryCustody`,
`takeCorpusIndexCustody`, `checkSealedRecord`, `checkSealGeneration` and the corpus digest all run on an
**open** store, and `knowledge.Open` dies first. And ⭐ **EVERY FIXTURE IN FIVE UNITS PLANTS AN OBJECT THAT
PARSES** — `ix_cov`, `ix_sc_p32_cov`, `ix-p34-probe`, `H-r73-1`'s forged VIEW. **The axis nobody varies is
whether the store survives its own reopen.**

### The reach, and it is the cheapest in the family

| | `24SPILL-P37` | `24SPILL-P36` |
|---|---|---|
| key material | **none** | none |
| SQL | **one `SELECT`** | one `INSERT` |
| writes | **none** | one |
| non-adversarial route | ⭐ **YES** — any process holding an sqlite connection across shutdown | partial write / bit-flip in the schema page |

⭐ **`24SPILL-P37` IS STRICTLY CHEAPER THAN THE `24SPILL-P25` ATTACKER THIS WHOLE FAMILY ASSUMES**, and
because it has a non-adversarial route it does **not** rest on the adversary `docs/01`'s 2026-07-23 H1
decision declined to defend against. ⚠️ **`24INTENT-Q6` therefore does not govern its grade either way**, and
this contract does not wait on that ruling. `24SPILL-P36`'s live-scratch route does rest on that adversary;
its **non-adversarial** route (corruption in the schema page — the class `docs/01` §2.3 says verification
exists to catch) does not, and `G-IMG-b` is driven for the property, not for the attacker.

## §2 The property, in halves that must all hold

**P1 — WHAT IS SEALED IS THE DATABASE THE PRODUCT JUST CLOSED.** For two missions provisioned identically
through the product's own route, which then do identical work in an identical second session, **differing
only in whether a second process held an sqlite connection open across `Close`**: the two must reach the
**same outcome**, and both must come back with **everything the mission did** — the whole corpus, every
record row `Append` accepted, `VerifyRecord` passing — **at the next boot and at the one after**.

⭐ **THE VERDICT IS THE ROWS SERVED, AND IT IS NEVER `Close() == nil`.** That is the value the product returns
in both cases, and it is the single reason this survived five gated units. ⭐ **AND IT IS NEVER A COUNT TAKEN
OUT OF SQLITE** either: the record's verdict is what `Store.Query` **serves**, with the **bodies** that were
appended, which is why this fixture's record ids carry no clock.

⚠️ **AND A MATCHING OUTCOME TUPLE IS NOT SUFFICIENT ON ITS OWN.** Both halves refusing identically is an
equally out-of-contract answer to a mission that did nothing wrong, so P1's second sentence is asserted
independently of its first.

**P2 — AND IT IS A DATABASE THIS PRODUCT CAN OPEN.** After a single-statement act that makes the image
unparseable, the pair **(the seal said nothing, the next boot refuses)** is out of contract.

⭐ **AND THIS UNIT DELIBERATELY DOES NOT REQUIRE THE SEAL TO SUCCEED, OR THE MISSION TO OPEN.** Either answer
is in contract *on its own*: the mission opening, or the seal having **REFUSED, naming what it found**. What
`docs/00` §3 forbids is **silence plus an authentic unopenable artefact**. This is `gates/corpus-address` §2
P2's shape — *a refusal with no route back is a destruction with better manners* — with the boundary drawn one
step earlier, at the act that produced the artefact.

**P3 — AND THE PLAINTEXT DOES NOT SURVIVE THE REMEDY, WHICHEVER WAY IT WENT.** After `Close` returns —
error or `<nil>` — **no volume holds the mission's text**.

🚨 **REFUSING TO SEAL IS NOT AN ANSWER, AND `Seal`'s OWN COMMENT SAYS SO:** refusing *"would leave the
mission's plaintext unsealed and unshredded on the scratch, which is a worse answer"*. `SealedStore.Close` is
`Store.Close` → `Seal` → `detachScratch`, so **a `Seal` that returns an error skips the teardown** and the RAM
scratch stays mounted with the mission on it. `docs/00` §1. Both rows' (P-b) say this in their own words and
it is why P3 is asserted in **every** arm rather than in one.

**P4 — AND THE BOX REPORTS ITS OWN TRUTH: A READER IS NOT A WRITER.** A process that **destroyed** the record
and a process that **opened a connection and read one row** must not reach the same outcome; and no sentence
handed to the operator may say that something **wrote** when nothing wrote.

🚨 **MEASURED AT HEAD, AND THE TWO SENTENCES ARE BYTE-IDENTICAL** (`REVIEW-r75` §2): *"something that was not
this appliance **wrote** to the mission's working database … it needed no mission key, no DEK and no
decryption, only **write access** to the RAM scratch"* — published over a process that took no write lock at
all. `docs/00` §3, *"The system reports its own truth."*

⚠️ **AND THE WRITER HALF IS `gates/seal-checkpoint`'s FROZEN PROPERTY, WHICH THIS ARM REQUIRES TO STAY.**
`24SPILL-P25` is a real write attack, the accusation is **true** there, and the refusal must still fire. What
is out of contract is the two being **indistinguishable**. This contract does not re-litigate that unit's
sentence; it requires the appliance to earn it.

**P5 — AND AN HONEST MISSION IS NOT PUNISHED. THIS IS THE HALF THAT MAKES THE OTHERS MEAN ANYTHING.** A
mission whose second session appends every row it appends and closes with **nothing wrong** — including one
across whose `Close` a plain `open(2)` **file descriptor** is held — must seal, open twice, serve the whole
corpus and every record row, and publish no accusation.

⭐ **THE PRECONDITION OF `24SPILL-P37` IS AN SQLITE CONNECTION, NOT A FILE DESCRIPTOR** (prover pass 105,
graded weakest holder first: plain `open(2)` ⇒ opens with 3 rows; `sqlite3` + `SELECT 1;` **merely idle** ⇒
bricked). P5 drives the descriptor so **the fix cannot answer the finding at the wrong layer.** It reds the
four cheapest greens: *refuse whenever anything looks off* · *refuse if any other process has the file open* ·
*count descriptors / consult `lsof`* · *delete the `-wal` and read the main file*.

## §3 The constraints on the fix's shape

1. ⭐ **THE CHECK MUST CERTIFY THE BYTES THAT ARE SEALED, NOT THE PATH.** §1's interlock, and the builder's own
   Q3 measured the racy shape being **defeated by the same writer it was written against** (`DIRECTION B`:
   forged before the read, restored after ⇒ the permanent brick sealed with the check GREEN). A path-parse is
   permitted **only** if the fix has already made the path and the bytes the same thing — e.g. a checkpoint
   that truncated the WAL first. That ordering is the fix's to establish, not the arms'.
2. **THE CHECKPOINT MUST BE ASKED FOR, NOT INHERITED.** `24SPILL-P37` (P-b): an explicit
   `PRAGMA wal_checkpoint(TRUNCATE)` returns a status this product can read. ⚠️ **And it can only be executed
   by the connection that still holds the lock** — `H-b76-2`'s trap inverted: here the **live handle is the
   only one that can still do the work**, which is the opposite of `24SPILL-P36`'s constraint one line away.
   ⚠️ **The arms assert the EFFECT and not this mechanism** (§5), because a fix that materialises a recovered
   serialization instead is equally sound.
3. 🚨 **`os.Stat(workPath+"-wal") == nil` IS NOT THE DISCRIMINATOR, AND THE REVIEWER MEASURED THAT BEFORE
   FREEZING AN ARM.** `24SPILL-P37` (P-a) proposes it as *"one `os.Stat`, O(1)"*. On this host
   `/usr/bin/sqlite3` leaves a **zero-length `work.db-wal` and a 32 768-byte `work.db-shm` standing** after an
   honest last-connection close — stable at t+0 ms / t+50 ms / t+500 ms (`REVIEW-r75` §3). The builder's own
   Q5 measured the `modernc` driver removing both on close under `file:%s`. **So existence-vs-length is
   host- and driver-dependent and must be measured on the product's own close before anything depends on it.**
   Existence alone would refuse honest missions, which is P5.
4. 🚨 **AND THE PARSE MUST NOT ITSELF SPILL.** The builder's Q5: `?mode=ro` — the DSN a read-only check
   obviously reaches for — is **the one that leaves `-wal`/`-shm` standing after close**, because a read-only
   connection cannot delete files it opened. `?mode=ro&immutable=1` creates nothing **and is the semantically
   correct question**, because `Seal` captures the main file only and a normal DSN may replay a WAL and answer
   *"openable"* about a database the seal does not capture. ⚠️ **And if the fix materialises the bytes to
   parse them, that copy must be shreddable:** `shredDBFiles` walks `dbWorkingSet(workPath)` and **would not
   reach a temp name of its own** (Q4's caveat, the builder's).
5. ⚠️ **A WAIT IS NOT A REMEDY.** A fix that blocks until it can take the checkpoint lock waits on a process
   with no reason to let go, and an appliance that cannot shut down has not sealed and has not shredded.
   **The arms bound `SealedStore.Close` with a watchdog** (§4) so that shape is a **red** and not a gate that
   never reports.
6. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN** — `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units.
   **`Store.Close`, `SealedStore.Close`, `Store.Query`, `Store.Retrieve`, `RetrieveQuery` and `Chunk` are
   likewise frozen.**
7. **`gates/seal-checkpoint`'s AND `gates/corpus-*`'s SEAMS STAY.** §2 P4 requires `seal-checkpoint`'s
   refusal to keep firing on a real write attack. Nothing here licenses paying for this by removing a custody
   seam or by relaxing `recordLossRefusal`.
8. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING** — no backup, no manifest kept elsewhere, no second
   box (`gates/seal-repair` §3.2).
9. ⚠️ **IF THE ANSWER IS TO STOP USING WAL, SAY WHAT THAT COSTS.** `store.go:116`'s own comment says *"WAL for
   durable append"*, and a rollback journal makes `24SPILL-P37` unreachable by construction. That is a
   **legitimate** answer and this contract does not forbid it; what it forbids is changing the durability
   mode without §6 recording what was traded (`docs/01` §7).
10. ⚠️ **THE COST QUESTION IS ANSWERED FOR ONE SHAPE AND NOT THE OTHER.** The builder measured the sound P36
    parse at **833 µs on a 7.5 MB image, once per seal** — 25× cheaper than `PRAGMA integrity_check` on the
    path — and `sqlite_schema`-count at a **flat 261 µs**. The checkpoint's cost is **unmeasured** and is
    §6's to report.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path. The corpus arrives
the way the product's corpus really arrives — a staged sqlite file whose schema `knowledge.Open` creates,
promoted by `SealedStore.ReopenCorpus` — and it is read back through **`Store.Retrieve`, both arms**. The
record is written through **`SealedStore.Append`** and read back through **`Store.Query`**.

⭐ **THE ATTACKED SESSION IS THE SECOND BOOT, NOT THE FIRST, AND THAT IS THE ONE FIXTURE DECISION THE WHOLE
UNIT RESTS ON.** The mission is provisioned and sealed **honestly** once; the record rows are appended in a
**later** session, so they live only in that session's WAL. **A fixture that appended before its only `Close`
would have nothing in the WAL to lose and would pass vacuously** — which is precisely how this defect
survived five gated units.

The second process is a **separate operating-system process** (`/usr/bin/sqlite3`) holding no mission key, no
DEK, no Go and no decryption. ⭐ **AND IN THE HEADLINE ARM IT DOES NOT WRITE.** It is parameterised by
**what it does and by nothing else** — `nobody` · `plainFD` · `sqliteIdle` · `sqliteWrote` · `forgedSchema` —
which is what makes `G-IMG-a` and `G-IMG-d` differentials over two different axes of the same scenario.

**Every arm proves its precondition landed**, because an arm whose attacker never arrived reports the product
sound (`docs/04` #3 committed by the exam):

- `holdSQLiteConnection` makes the holder **answer the mission's own record count** through `.once` (a dot
  command that closes the file it wrote, so the observation does not depend on how a pipe buffers — measured,
  `REVIEW-r75` §3). An answer of `recordRows` proves **both** that a live sqlite connection exists **and that
  it is attached to the file this mission is served out of**.
- the forging act proves itself by **a fresh process no longer being able to read the image at all**. Stated
  that way round on purpose: after the act `sqlite_schema` is unreadable, so an inventory-shaped check would
  itself fail, and a name-shaped one would be a fix's target.
- the write control proves `record` is no longer declared.

**`closeWithin` bounds every `Close` in the file** (§3.5).

### `G-IMG-a` — the WAL is part of the database (RED at HEAD)

⭐ **A DIFFERENTIAL, AND IT IS THE POINT OF THE UNIT.** Two identical missions do identical work. In one, a
second process opens an sqlite connection and **sits there**. Same outcome required (§2 P1), and **both**
missions must open twice and serve everything.

**Measured at HEAD:** control ⇒ `sealRefused=false bootRefused=false`, 3 chunks and 3 record rows at both
boots. Holder ⇒ **`Close returned <nil>`** and then *"it was sealed attesting 3 record row(s) (tail
`1876675ffd3e`) and the store inside it carries 0 (tail ``)"* — **permanent**.

### `G-IMG-b` — an image this product cannot open is not sealed in silence (RED at HEAD)

`24SPILL-P36`'s single statement. §2 P2 + P3. **Measured at HEAD:** `Close returned <nil>`, then
*"knowledge: open working store: knowledge: schema …: database disk image is malformed: malformed database
schema (sc_img_p36_mismatch) (11)"* — the engine's own sentence, handed to the operator, which `docs/00` §5
forbids **by name**.

### `G-IMG-c` — an honest mission is not punished (GREEN at HEAD, must stay green)

§2 P5, driven twice: `nobody`, and a **plain `open(2)` descriptor** held across `Close`. **GREEN at HEAD,
`ok 22.987s`.** Its whole value is in what it reds.

### `G-IMG-d` — a reader is not a writer (RED at HEAD)

§2 P4, a differential over **what the second process did**. The writer half is the **positive control** and
`gates/seal-checkpoint`'s property: it must refuse. **Measured at HEAD: both halves refuse, and the two
sentences are byte-identical.**

## §5 What these arms do NOT observe, named rather than discovered

- ⚠️ **WHETHER `work.db-wal` EXISTS, OR HOW BIG IT IS. DELIBERATELY.** §3.3: the reviewer measured that
  existence is not the discriminator on this host and refused to freeze an arm on a mechanism it had just
  falsified. Every verdict is on the rows served.
- 🚨 **THE `DIRECTION B` RACE** (builder Q3): the forgery planted **after** `Seal`'s read and restored after.
  It needs the attacker to win a timing race, and **an arm that plants before `Seal` grades the racy
  implementation and the sound one identically.** So this contract states the requirement in **§3.1** and
  cannot enforce it mechanically. Named because it will not fall out of the arms — the builder said exactly
  this and was right.
- 🚨 **THE ENOSPC ROUTE TO `24SPILL-P37`** — the same state with **no second process at all**, which prover
  pass 105 names as its own next candidate and explicitly does not claim measured. Not driven here.
- ⚠️ **THE SELF-INFLICTED ROUTE.** `24SPILL-P37`'s own note: a leaked in-use `*sql.Rows` at `Close()`, or any
  future second handle on `workPath`, reproduces the state with no external process. **No such site exists at
  this HEAD** (`sql.Open("sqlite", …)` has two call sites and the other is an in-memory inventory), so an arm
  for it would be an arm against a guess (`r72`'s law). It is **one feature away** and is recorded so the
  next round does not rediscover it.
- 🚨 **THAT THE REFUSED ARTEFACT STILL CONTAINS THE OPERATOR'S CORPUS.** Prover pass 105 measured it under the
  front door with the same key: `corpus_chunk`=1 row, `sqlite_schema`=16 objects, `record`=0 — **while the
  refusal instructs the operator to remove that artefact.** Asserting it here would require the exam to
  decrypt the seal itself, putting the seal's wire format inside the gate; and the honest remedy is a **named
  operator act**, which is `24SPILL-P29`'s frozen property one artefact over. **§2 P4 asserts only the half
  that can be observed from outside: the box must not say something wrote.** The other half is stated, not
  claimed covered.
- **A NAMED RECOVERY ACT.** `gates/corpus-address` §5's reason, unchanged: `cmd/scd/repair.go`'s
  `-repair-mission-commitment` is a different class and `docs/02` L5.6 is Track B and unbuilt. If the fix's
  answer to §2 P2 is an operator act, §6 requires the REPORT to name it and gating it is the next unit's work.
- **THE ARTEFACT-REACH DIRECTION FOR `24SPILL-P36`.** Prover pass 105 measured it **CLEARED** — fail-closed at
  `sealed_open.go:183` — so `P36` is live-scratch-only. Not re-driven, and `gates/corpus-address` §2 P4 holds
  the artefact-direction property for this family.
- **DELIVERY OF THE VERDICT THROUGH `cmd/scd`.** `H-r72-1` unchanged. These arms are library-level.
- **THE CONFIDENTIALITY DIRECTION.** Both rows are availability and audit-trail integrity; the ciphertext
  stays authentic and unreadable without the DEK.
- ⚠️ **AND ONE FIXTURE RISK, NAMED:** if `Close` is refused, `detachScratch` never runs and the arm leaves a
  RAM device mounted. §2 P3 **detects** it (that is the assertion) but the fixture cannot tear it down —
  `SealedStore` exports no detach, and `Zeroize()` would destroy the DEK the next boot needs. A run that reds
  on P3 may therefore leave `/Volumes/sc-img-*` behind, and that is a fixture cost, not a product finding.

## §6 The obligations this contract puts on the builder's REPORT

1. **Say what the checkpoint status was, and what you did when it was not `OK`.** §3.2. A checkpoint whose
   return value is dropped is the same silence one layer up.
2. 🚨 **Say which statement forces the parse, and measure it rather than reason it.** The builder's own Q1
   already measured **two** plausible checks 100 % blind over the forged image (`sql.Open` alone; **`PRAGMA
   schema_version`**). Name yours and show it red on a forged image and clean on a healthy one.
3. ⭐ **Say whether your check certifies the bytes or the path, and if the path, say what makes them the same
   thing.** §3.1. *"They are the same file"* is the answer this family has already been given once and it was
   wrong (Q3, DIRECTION B).
4. **Re-measure §3.3 on the product's own close** — does `work.db-wal` exist, at what length, on the honest
   path and the held one? The reviewer's measurement is with `/usr/bin/sqlite3` and is one host.
5. **Say what happens to a mission ALREADY SEALED in either state.** Every box in the field that was shut down
   with a second connection open is in that state, and a fix that only prevents new ones has not answered
   `docs/00` §3.
6. **Say what this cost `gates/seal-checkpoint`'s accepted mutants, and `gates/corpus-*`'s.** If reshaping
   `Seal` or `Store.Close` rots one, say which — that is a reviewer's repair to make (`H-r46-1`), not a reason
   to avoid the right fix.
7. ⚠️ **If you changed the journal mode, say what durability that traded** (§3.9).
8. **The mutants owed at acceptance, and they cannot exist before it:**
   - ⭐ **`the-parse-is-asked-as-PRAGMA-schema_version`** — **this is the builder's, not the reviewer's**
     (`H-dry75-4`, `REPORT-frontier-dry-builder-ebbeb06b` §2 Q1), and it is the most important one in the
     directory. It is a **coherent** fix, not a broken one: fresh connection, before the encrypt, O(schema),
     not the live handle — satisfying every word of `24SPILL-P36` (P-a) — and it is **100 % blind**.
     **`G-IMG-b` must catch it.** If it does not, §2 P2 is words rather than a mechanism.
   - **`the-parse-is-asked-of-the-path-not-the-bytes`** — §1's interlock, built. **`G-IMG-a` must catch it**,
     and it is the reason this unit is not two units.
   - **`the-wal-is-deleted-instead-of-folded-in`** — the cheapest green for `G-IMG-a` and it destroys the
     session. **`G-IMG-a` must catch it and `G-IMG-c` must catch it too.**
   - **`the-seal-refuses-instead-of-completing`** — §2 P3 / (P-b). **`G-IMG-a`/`-b` must catch it on the
     mission's survival AND `requireNoPlaintextSurvives` must catch it on the scratch.**
   - **`any-second-holder-of-the-file-is-refused`** — the over-broad answer. **`G-IMG-c` must catch it and
     `G-IMG-a` must not**, and that asymmetry is what makes `G-IMG-c`'s red attributable.

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** `gates/corpus-index` §6.5 said this and `G-IDX-e` exists because the builder took it up;
   `gates/corpus-live` §6.6 said it and the builder came back with a measurement the reviewer then reproduced
   and confirmed. **That channel is load-bearing, and mutant (1) above is it working: the builder found the
   blind fix in a pass where it built nothing, and said so in writing before a gate existed to hide it in.**

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-10 | **`G-IMG-e` ADDED AT ACCEPTANCE**, and the `secondProcess` axis gains `sqlitePinnedTxn`. No arm was changed and no property was added: `G-IMG-e` drives §2 P1 and §2 P5 on a PRECONDITION the four frozen arms do not reach — a reader that took its read mark BEFORE the session's writes. | **The acceptance exposed a hole in this contract and the BUILDER named it first**, which is why the addition is legitimate under `docs/03` rather than a reviewer widening its own exam after seeing the code. `REPORT-24SPILL-P35-P36-P37-builder.md` §5(2): *"the recovery limb of the `P37` fix is entirely un-gated, and a future builder could delete it and pass 4/4. This is the most valuable arm the unit is missing."* **Measured true:** with the recovery limb deleted, `G-IMG-a`, `-b`, `-c` and `-d` all stay GREEN, and `G-IMG-e` reds — under `sqliteIdle` the checkpoint completes outright (`busy=0 log=0 ckpt=0`), so every limb of the fix past its first statement was dead code as far as this unit could see. ⭐ **AND THE MEASUREMENT IS SHARPER THAN THE PREDICTION:** in this state sqlite moved **0 of 12** write-ahead pages, so the file left on the path is not a torn image at all — it is the intact PRE-SESSION database, and without the recovery the mission is sealed and lost (`sealRefused=true bootRefused=true`). §6.8's second owed mutant is still **not writable** and the reason is now precise rather than argued — see `REVIEW-r76` §4. |
| 1 | 2026-08-10 | Unit authored, gate-first, all arms frozen. `G-IMG-a`/`-b`/`-d` RED at HEAD; `G-IMG-c` GREEN. | `OPEN-FINDINGS` `24SPILL-P37` (prover pass 105 §1) and `24SPILL-P36` (prover pass 104 §1), both HIGH, both REVIEWER lane. **Five reviewer decisions are recorded so they can be contested.** (i) ⭐ **TWO FINDINGS, ONE UNIT, AND THE REASON IS MEASURED** (§1): the obvious `P36` fix is `parseCheck(s.workPath)`, and under `P37`'s condition a path-parse answers CLEAN about a database the seal does not capture. Gated apart, that ships. This is the first time in this family two rows have been gated together, and the justification is an interlock rather than convenience. (ii) 🚨 **THE ARMS DO NOT OBSERVE `-wal` AT ALL, AND THAT IS A DEPARTURE FROM `24SPILL-P37` (P-a)'s OWN PROPOSED DISCRIMINATOR** (§3.3, §5). The reviewer measured `os.Stat` existence FALSIFIED as a discriminator on this host before freezing an arm on it — `/usr/bin/sqlite3` leaves a zero-length `-wal` and a 32 768-byte `-shm` after an honest close. The finding's fix advice is recorded as advice; the arms take their verdict on the rows. (iii) ⭐ **THE ATTACKED SESSION IS THE SECOND BOOT** (§4). A fixture that appends before its only `Close` has nothing in the WAL to lose and passes vacuously; this is the one fixture decision the whole unit rests on and it is stated rather than left in the code. (iv) ⚠️ **`G-IMG-b` PERMITS THE SEAL TO REFUSE AND PERMITS THE MISSION TO OPEN; WHAT IT FORBIDS IS THE PAIR** (§2 P2). A contract that demanded the mission open would have been an instruction to invent a repair path for an artefact that has none; one that demanded a refusal would have licensed the plaintext spill `Seal`'s own comment warns about. (v) ⭐ **`G-IMG-d` REQUIRES `gates/seal-checkpoint`'s SENTENCE TO KEEP FIRING** on a real write attack, and asserts only that the appliance must earn it. Two contracts frozen against each other is how a unit becomes unfixable, and the writer half is a positive control rather than a re-litigation. |
