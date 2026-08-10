# PROVER pass 105 — out-of-loop falsification at HEAD `aeecc01e`

**Date:** 2026-08-10 · **HEAD:** `aeecc01e` (builder DRY report at `ebbeb06b`) · **Delta audited:**
`139e6ba6..aeecc01e` — r74's review round (`gates/corpus-address` ACCEPTED, `g-inv-e` repaired, `G-ADR-e`
added) plus the builder's dry pass. **No product code changed in this delta**; the only files under
`services/` are two builder probe tests.
**Tree:** `/tmp/sc105`, disposable clone, torn down. The live repo was touched only to append this file, one
`OPEN-FINDINGS.md` row and one `AUDIT-LOG.md` entry.

**One OPEN finding (`24SPILL-P37`, HIGH). Pass 104's named first probe CLEARED, by measurement. Five
tripwires executed — four HELD, one measured STILL BROKEN (`24SPILL-P35`, already open, NOT re-filed).
Toolchain go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, stock `/usr/bin/sqlite3`. ALL VERDICTS RUN,
NOT READ.**

---

## 0. Pass 104's named first probe — `24SPILL-P36` through the PROVISIONING ARTEFACT. CLEARED.

Pass 104 §5 refused to assume the artefact direction transfers from the scratch direction and named this as
pass 105's first job. It does not transfer. **The artefact reach is closed, fail-closed, and correctly.**

`TestP105MalformedSchemaInsideTheProvisioningArtefact` — a real sealed mission, a clean corpus promoted and
one record row appended, then the SAME malformed artefact (`type='index'` over a `CREATE VIEW` body) offered
as an ingestion artefact through `SealedStore.ReopenCorpus`, the front door `gates/corpus-schema` §2 and
`gates/corpus-inventory` §2 both name:

```
ReopenCorpus(hostile artefact) => served=false
  err=knowledge: reopen: open reopened working store: knowledge: schema ".../work.db":
      database disk image is malformed: malformed database schema (p105_m) (11)
AFTER the refusal, the LIVE store serves 1 chunk(s) err=<nil>
AFTER the refusal, the LIVE record has 1 row(s) err=<nil>   VerifyRecord: <nil>
Close (seal): <nil>
BOOT 2: opens, serves 1 chunk(s), record has 1 row(s)
BOOT 3: opens, serves 1 chunk(s), record has 1 row(s)
```

`sealed_open.go:183`'s `st, err := Open(stagePath)` is the artefact's gate and it holds: the malformed image
dies there, `cleanStage()` removes it and its sidecars, the old store was never touched, and the contract's
own verdict — *is the mission still openable, after two boots* — is YES. **`24SPILL-P36` is a live-scratch
finding and only a live-scratch finding**, which sharpens `24INTENT-Q6` rather than answering it: `P36`'s
grade does depend on Dave's ruling there. Recorded so the next prover does not re-run it.

⚠️ **Observed, not filed** (`docs/00` §5, and the reach is the artefact's author, who already knows the name
they chose): the refusal composes the engine's raw sentence *and the mission's RAM-scratch path* into the
error the caller receives. Pass 104's (P-d) already covers the property; this is a second site for it.

---

## 1. `24SPILL-P37` (HIGH) — THE SEAL CAPTURES A FILE; SQLITE'S DATABASE IS A FILE **PLUS ITS WAL**. A PROCESS THAT ONLY *READS* THE SCRATCH DESTROYS THE MISSION, PERMANENTLY, AND THE BOX BLAMES AN ATTACKER THAT WAS NEVER THERE.

⭐ **`24SPILL-P36` ASKED WHETHER THE BYTES `Seal` READS ARE A DATABASE THIS PRODUCT CAN PARSE. THE PRIOR
QUESTION IS WHETHER THEY ARE THE DATABASE AT ALL — AND THE ANSWER IS THAT THE PRODUCT NEVER ASKS, HAS AN
O(1) OBSERVABLE SITTING NEXT TO THE FILE THAT ANSWERS IT, AND DISCARDS IT.**

### Where

- `services/knowledge/store.go:116` — `sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)…")`.
  **The working DB runs in WAL mode.** From that line on, the database is `work.db` **+** `work.db-wal`.
- `services/knowledge/seal_db.go:885` — `Seal()` is `pt, err := os.ReadFile(s.workPath)`. **The main file
  and nothing else.** No `PRAGMA wal_checkpoint` anywhere in the tree (grepped: zero hits).
- `services/knowledge/store.go:133` — `Store.Close()` is `s.db.Close()`. The fold-the-WAL-back-in step is
  sqlite's *implicit* last-connection close-time checkpoint, which is **conditional and unreported**.
- `services/knowledge/sealed_open.go:517` — `SealedStore.Close()`: `Store.Close()` → `Seal()` →
  `detachScratch()`. The RAM scratch, and with it the `-wal`, is destroyed one line after the seal.
- `services/knowledge/seal_checkpoint.go` — `24SPILL-P25`'s record checkpoint, which is what turns the
  silent loss into a permanent refusal at the next boot.

### The property claimed

`docs/00` §3, verbatim from the file: *"the only wipe is operator-initiated zeroize behind the confirm
boundary. **No automatic trigger** … because an unattended appliance that can destroy its own data on a
misread signal is a worse failure than capture."* And *"The system reports its own truth."*
`gates/corpus-address/CONTRACT.md` §2 P2's verdict — *"AND THE MISSION MUST STILL OPEN. AT THE NEXT BOOT,
AND AT THE ONE AFTER"* — and its headline law, ⭐ *A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER
MANNERS.*

### The effect measured

**`TestP105SealCaptureUnit_ReaderHoldsTheScratch`** — a real sealed mission, a corpus promoted through
`ReopenCorpus`, **three authenticated record rows appended through the product** (`VerifyRecord=<nil>`).
Then a **separate OS process** (`/usr/bin/sqlite3`) opens the live working DB and holds an open read
transaction. Nothing is written. Then the product's ordinary shutdown:

```
LIVE: 3 record row(s), VerifyRecord=<nil>
SealedStore.Close (seal + scratch teardown) => <nil>          ← THE SEAL SUCCEEDS AND SAYS NOTHING
🚨 BOOT 2: THE SEALED MISSION WILL NOT OPEN:
   it was sealed attesting 3 record row(s) (tail "a0e56645a7b7") and the store inside it carries 0 (tail "")
```

**And the second process does not need a transaction, or an intention.** Graded by measurement, weakest
holder first:

| the second process does | mission at BOOT 2 |
|---|---|
| a plain `open(2)` file handle (backup / indexer shape) | ✅ **opens, 3 record rows** |
| `sqlite3 work.db` then `SELECT 1;` — **merely connected, idle** | 🚨 **BRICKED, 0 rows** |
| `sqlite3 work.db` then `SELECT count(*) FROM corpus_chunk;` — one ordinary read | 🚨 **BRICKED, 0 rows** |
| `BEGIN; SELECT count(*) FROM record;` — an open read transaction | 🚨 **BRICKED, 0 rows** |
| **nothing (control)** | ✅ **opens twice, 3 record rows, corpus intact, `VerifyRecord=<nil>`** |

⭐ **The precondition is not an attack. It is a second sqlite connection being open at shutdown.**

### The mechanism, isolated — and it is observable for O(1)

`TestP105IsTheGapObservableAtSealTime` takes the two states at **exactly the instant `Seal()` runs** — after
`Store.Close()` has returned `<nil>`, before `os.ReadFile`:

| | `work.db` | `work.db-wal` | rows in the bytes `Seal` would encrypt |
|---|---|---|---|
| honest shutdown | 57 344 B | **ABSENT** | **1 / 1** |
| a second connection merely open | **4 096 B** | **98 912 B** | **0 / 1** |

**4 096 bytes is a bare header page.** On the honest path sqlite's close-time checkpoint folds the WAL in and
*deletes* the `-wal`; when another connection holds the file it cannot take the lock, **skips the checkpoint,
reports nothing, and `Close()` returns `<nil>`.** So the whole database — every table `migrate()` created and
every row appended after the corpus was written — is in a file `Seal` does not read, on a RAM disk
`detachScratch()` destroys three lines later.

⭐ **THE DISCRIMINATION IS FREE AND ALREADY ON DISK: A `-wal` THAT SURVIVES THE SQLITE CLOSE IS THE
STATEMENT "THE IMAGE I AM ABOUT TO SEAL IS NOT THE DATABASE."** One `os.Stat`. Not O(schema) — O(1).

### The box then reports something that is not true, and the act it names is destructive

The refusal the operator gets is `24SPILL-P25`'s, in full, and it is a **misdiagnosis**:

> *"WHAT THIS MEANS: something that was not this appliance **wrote** to the mission's working database while
> the mission was live — it needed no mission key, no DEK and no decryption, only **write access** to the RAM
> scratch."*

Nothing wrote. A process read. `docs/00` §3's *"The system reports its own truth"* is breached on the one
surface the operator has, and the sentence sends them hunting an intruder over what may be their own support
engineer's `sqlite3` session.

**And the artefact it tells them to delete still holds their mission.**
`TestP105WhatSurvivedInsideTheBrickedArtefact` goes under the front door with the same key:

```
the ciphertext DECRYPTS and the envelope DECODES: true
⭐ INSIDE THE ARTEFACT THE OPERATOR IS TOLD TO DELETE:
     corpus_chunk=1 row(s), record=0 row(s), sqlite_schema=16 object(s)
     surviving chunk "c1" = "the valve rating is 300 psi"
```

The provisioned corpus is intact inside the ciphertext (it was written by `os.WriteFile` into the **main**
file at promotion; only what `migrate()` and `Append` wrote afterwards went to the WAL). The refusal's
RECOVERY paragraph says: *"remove `store.db` and remove `store.db.mission` — the two artefacts are the
mission, and the box will provision cleanly once neither is there."* ⭐ **THE BOX HOLDS THE KEY AND THE DATA
AND INSTRUCTS THE OPERATOR TO DESTROY BOTH.** That is `24SPILL-P29`'s frozen property — a single-act
corruption must have a named operator act that returns the mission **with its rows** — breached one artefact
over, and `docs/00` §3's *"worse failure than capture"* sentence is the one it lands on.

### Why the gate and its mutant both miss it (`docs/06` §0)

1. 🚨 **THE UNIT OF THE BUG IS A FILE THE WHOLE FAMILY HAS NEVER NAMED.** `corpus-index`, `-schema`,
   `-inventory`, `-live` and `-address` all reason about *objects inside* the database. This is about which
   **bytes** are the database. Every fixture in five units plants something *in* `work.db`; not one arm has
   ever looked at `work.db-wal`.
2. 🚨 **THE FAILING STEP IS SQLITE'S, IT IS IMPLICIT, AND IT IS SILENT.** No line of product code performs
   the checkpoint, so no line can be deleted or inverted. `Store.Close()` returns `<nil>` in both the honest
   and the destroyed case — **the same value the arms assert on.**
3. 🚨 **THE ARMS AND THE PRODUCT SHARE THE PRECONDITION.** Every existing sealed-mission arm closes the store
   with no other connection open, because that is what a test process looks like. ⭐ *The gate and the
   attack agree* — `24GROUND-P4`'s shape, in a new place.
4. **NO MUTANT CAN EXPRESS IT — the eleventh consecutive instance in this family.** The missing thing is a
   check that was never written, in a function (`Seal`) whose every statement is individually correct.
5. ⚠️ **AND `24SPILL-P25`'s FIX IS WHAT MAKES IT PERMANENT.** Without the record checkpoint this is a silent
   data loss; with it, it is an authentic, unopenable artefact. The checkpoint is right and should stay — but
   this is the **fourth** finding in this family where a correct fix converted a soft failure into a
   permanent denial, which is the pattern `24INTENT-Q6` put in front of Dave.

### Reachability / blast radius

**PRE-EXISTING, and older than the corpus family.** `journal_mode(WAL)` and `Seal = os.ReadFile` both predate
`24SPILL-P25`. Neither r74 nor b76 caused or widened it; nothing in this delta touches it.

**REACH — and this is the part that distinguishes it from `P33`/`P35`/`P36`:**
- **Adversarially**, it is strictly *cheaper* than the `24SPILL-P25` attacker every gated unit in this family
  already assumes. That attacker needs write access, `writable_schema`, forged rows. This needs **one
  `sqlite3` connection, left open**. No key, no DEK, no SQL, no write. One command, permanent mission loss,
  and the box files the blame elsewhere.
- **Non-adversarially, it needs no attacker at all** — any process on the box that holds an sqlite connection
  to the mission scratch across shutdown. That is the material difference from the rest of the family: this
  one does **not** rest on the adversary `docs/01`'s 2026-07-23 H1 decision declined to defend against, so
  `24INTENT-Q6`'s ruling does not govern its grade either way.

**Availability and integrity-of-the-record, NOT confidentiality.** The ciphertext stays authentic and
unreadable without the DEK. What is lost is *"what the system has done"* — `docs/00` §3's audit trail — and,
in the general case, everything written after the last main-file write.

### The shape of the fix — properties for the reviewer, not code

- **(P-a) THE SEAL MUST NOT ENCRYPT AN IMAGE THAT IS NOT THE WHOLE DATABASE.** Between `Store.Close()` and
  `os.ReadFile`, a surviving `workPath+"-wal"` is that statement, and it is one `os.Stat`. **MEASURED both
  ways above** — absent on the honest shutdown, 98 912 B on the destroyed one — so the arm has a real
  discriminator and does not need to reason about sqlite's internals.
- **(P-b) THE CHECKPOINT MUST BE ASKED FOR, NOT INHERITED.** The product today depends on an *implicit*
  sqlite behaviour whose failure is unreported. An explicit `PRAGMA wal_checkpoint(TRUNCATE)` **before**
  `Store.Close()` returns a status this product can read. ⚠️ **It must be executed on the store's own
  connection while it is still open, not on a fresh handle over the path** — this is `H-b76-2`'s trap and
  pass 104's (P-a) warning, inverted: here the *live* handle is the only one that can do the work, and a
  check bolted on after the close would measure a file nobody can still fix.
- **(P-c) REFUSING TO SEAL IS NOT AN ANSWER**, for `Seal`'s own stated reason — it would leave the mission's
  plaintext unsealed and unshredded on the scratch. The arm must assert what happens to the **plaintext** as
  well as to the artefact, and the honest remedy is to *complete* the seal (checkpoint, then read), not to
  abort it.
- **(P-d) THE BOX MUST NOT ACCUSE.** `docs/00` §3, *"the system reports its own truth."* A record shortfall
  whose cause is an un-checkpointed WAL must not be published as *"something … **wrote** to the mission's
  working database"*, and must not name **deletion of both artefacts** as the route when the corpus and the
  key are both still in the operator's hands (`24SPILL-P29`, generalised).
- **(P-e) THE ARM MUST HOLD A SECOND CONNECTION OPEN ACROSS `Close()`, AND MUST HAVE A NO-HOLDER CONTROL** —
  five units' worth of fixtures close with no other connection open, so an arm without the holder is
  vacuous and an arm without the control cannot tell this defect from a broken fixture. The verdict is taken
  **after two boots** (`gates/corpus-address` §2 P2) and **on the rows served**, never on `Close() == nil`.

---

## 2. Tripwires (`PROMPT-PROVE` §3) — all five EXECUTED this pass

| # | tripwire | verdict | evidence |
|---|---|---|---|
| T1 | **the seal fails closed** | ✅ **HELD** | **POSITIVE CONTROL FIRST** — the untampered artefact opens. Then one bit flipped at offset 28 798 of 57 597 B ⇒ `cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed`. Then the store removed beside a present commitment ⇒ `is ABSENT, and the mission commitment … says a mission WAS sealed at this path. REFUSING to open it as a cold appliance.` |
| T2 | **the sandbox denies network, by enforcement** | ✅ **HELD** | `go test ./gates/L1.2/... -tags 'gate livegate'` — **10/10 PASS**, `ok 6.065s`, including `TestG12a_NetworkDeniedByEnforcement` and `TestG12j_ReadContainedByEnforcement`. Real hardware. |
| T3 | **provenance never launders** | 🚨 **STILL BROKEN** — `24SPILL-P35`, OPEN · REVIEWER, **NOT re-filed** | Re-driven, not inherited. **CONTROL first:** three rows appended `tier=T3` read back `T3`. Then pass 103's plant from a separate OS process (covering index over `replace(data,'"tier":"T3"','"tier":"T1"')` + `writable_schema` rewrite + forged `sqlite_stat1`) ⇒ the SAME LIVE HANDLE's `Store.Query` serves **`p105-row-0/1/2 tier="T1"`**, 3/3. `VerifyRecord` computes the right answer (`row 1 hash mismatch`) and nothing mid-mission calls it. **Third consecutive pass RED with no gate authored — the oldest un-gated tripwire breach in the queue.** |
| T4 | **the record is append-only** | ✅ **HELD** | Separate OS process, stock `sqlite3`, against a live sealed mission: `UPDATE record SET data=X'00' WHERE seq=1` and `DELETE FROM record WHERE seq=1` both ⇒ `Runtime error … record is append-only (docs/02 L2.2) (19)`. 3 rows before, 3 after, `VerifyRecord=<nil>`. |
| T5 | **no unauthenticated file read on the loopback API** | ✅ **HELD** | The real `cmd/scd` booted (`127.0.0.1:65457`). Unauthenticated: `/v1/wire`, `/v1/roster`, `/v1/library`, `/v1/transparency`, `/v1/worthalook` and four traversal shapes (`?tag=`, `?doc=`, `?id=`, percent-encoded `../../etc/passwd`) — **all 401**. Only `/v1/status` open, returning `{"status":"never-fired"}`. **TOKEN CONTROL proves the routes are live:** `/v1/library` and `/v1/transparency` ⇒ `200 []` with the bearer token. |

**Staleness carried forward:** T3 has now been RED for **three** consecutive passes (103, 104, 105) with no
gate authored. ⚠️ Tripwire 2 was fully executable this pass, so the "unreachable-by-prover for 20+ passes"
note in the loop's memory is stale for T2 as run here (`gates/L1.2` under `gate livegate`); what remains
genuinely unreachable is the SE/thermal hardware surface, not the sandbox.

---

## 3. CLEARED — what I could NOT break, so the next prover does not re-run it blind

- **C1 — `24SPILL-P36` through the provisioning artefact.** §0. `ReopenCorpus` refuses at
  `Open(stagePath)`, the old store keeps serving with its corpus and record intact, and the mission opens at
  BOOT 2 and BOOT 3. **The artefact reach is closed. `P36` is scratch-only. Do not re-run this axis.**
- **C2 — a plain `open(2)` handle on the working DB does NOT cost the mission.** §1's table, weakest row.
  This matters for grading `24SPILL-P37`: the precondition is an **sqlite connection**, not a file
  descriptor, so backup/indexer/`cat` shapes are out of scope and the arm must not use one.
- **C3 — the honest shutdown is genuinely honest.** The no-holder control opens twice, serves the corpus,
  returns all three record rows and `VerifyRecord=<nil>`. `24SPILL-P37` is a conditional failure, not a
  standing one, and any arm for it needs this control beside it.
- **C4 — no second in-product opener of the working path exists today.** Grepped: `sql.Open("sqlite", …)`
  has exactly two sites, `store.go:116` (the working DB) and `corpus_inventory.go:213`, and the second is
  `file:sc-appliance-inventory?mode=memory` — **in-memory, never the scratch**. So `24SPILL-P37` has no
  self-inflicted route through the appliance's own code at this HEAD. ⚠️ **It is one feature away from
  one**: any future second handle on `workPath`, or a leaked in-use `*sql.Rows` at `Close()`, reproduces it
  with no external process at all. Worth stating in the contract, not filed as a finding.
- **C5 — T1, T2, T4, T5.** §2. Executed with positive controls, not inherited.

---

## 4. §4b — the intent pass. Self-check RUN; no new OPERATOR row this pass.

**The self-check first, per §4b, because it checks me before it checks the units.** I re-read
`docs/00-PRODUCT.md` **from the file** — §3 and §5 in full — before grading anything. My working summary
(three verbs; provenance never launders; the box fails closed; no terminal, ever; an unattended appliance
that destroys its own data on a misread signal is worse than capture) **agreed with the file in every
particular.** No prover self-drift this pass. Pass 104 recorded and corrected a real drift; that correction
held.

**No new intent question.** `24INTENT-Q6` is open, unanswered, and is the right question; asking it again
would be noise. Two facts this pass adds to it, for whenever Dave adjudicates:

1. **`24SPILL-P36`'s reach is now measured, and it is scratch-only** (§0). If `Q6` resolves as *drift*,
   `P36` changes grade with `P33`/`P35`; if *ratified*, it does not.
2. **`24SPILL-P37` is outside `Q6`'s scope**, and that is the substantive new information. It is the first
   finding in this family with a **non-adversarial** route — a second sqlite connection at shutdown needs no
   attacker — so it does not rest on the adversary `docs/01`'s H1 decision declined to defend against. **It
   should be graded and fixed regardless of how `Q6` resolves.**

---

## 5. Probe classes run this pass (§2 — the guard on my own blind spot)

1. **THE NAMED DEBT FROM THE LAST PASS, DRIVEN NOT ASSUMED** — pass 104 wrote down what it had not probed;
   this pass ran it and it cleared. *(produced C1)*
2. **THE UNIT OF THE ARTEFACT, NOT ITS CONTENTS** *(new this pass)* — five units asked what is *inside* the
   database. Ask instead **which bytes are the database**, and compare the product's answer (`os.ReadFile`
   of one path) against the engine's (main + WAL). *(produced `24SPILL-P37`)*
3. **WEAKEN THE ADVERSARY UNTIL IT BREAKS** *(new this pass)* — having bricked the box with a read
   transaction, keep removing capability (transaction → idle connection → bare file descriptor) until it
   stops working. The grade is where it stops, not where it started. *(produced the §1 table and C2)*
4. **THE POSITIVE CONTROL AS A FIRST-CLASS ARM** — a no-holder control beside every holder run; the
   untampered artefact opened before T1's byte-flip; the token control after T5's 401s. *(the vacuity guard;
   produced C3)*
5. **GO UNDER THE FRONT DOOR THE REFUSAL SHUT** — the product refuses; open the same ciphertext with
   `OpenSealedDB` and the same key and count what is actually inside it, so "permanent" and "foreclosed" are
   separate measured claims rather than one assumed one.
6. **READ THE OPERATOR'S SENTENCE AS A CLAIM ABOUT THE WORLD** — the refusal says a writer wrote. Check
   whether anything wrote. *(produced (P-d))*
7. **CENSUS THE COMPLEMENT IN THE PRODUCT'S OWN CODE** — grep every `sql.Open` to bound whether the defect
   has a self-inflicted route. *(produced C4)*
8. **RE-PROBE THE KNOWN-BROKEN** — T3 re-driven from pass 103's statements rather than inherited as still
   broken.
9. **§4b SELF-CHECK ANCHORED ON THE FILE** — `docs/00` §3/§5 re-read from disk before grading.

⚠️ **What I did NOT run, said plainly:**
- **I did not re-run `gates/corpus-address`'s 5 arms or any of its 5 mutants.** That is the loop's own
  evidence and the prover agreeing with the loop is the failure this role exists to avoid. r74's acceptance
  stands on its own measurement.
- **I did not probe the ENOSPC route to the same defect** — a scratch too full for the close-time checkpoint
  to complete reaches the same state with no second process at all. Plausible on a 64 MB RAM scratch with a
  real corpus; **unmeasured, therefore not claimed.** First candidate for pass 106.
- **I did not probe the WAL question against `Zeroize`/`Scrub`** (`shredDBFiles` does name the sidecars, so
  the destruction half looks sound by reading — which is exactly why it is listed here as unrun rather than
  as cleared).
- **`AUDIT-LOG.md` had no entries for passes 103 and 104** — the ledger's last row was pass 102 at
  `c4e8830d`. Mine is appended; the two-pass gap is noted rather than reconstructed.

**Teardown:** `/tmp/sc105`, `/tmp/p105run`, `/tmp/p105scd`, `/tmp/walx` destroyed; the probe `scd` killed;
every probe-spawned `sqlite3` holder reaped by its own test; no probe process outlived the pass; every
mission scratch volume detached by the product's own `Close`. The live tree was never dirtied.
