# PROVER PASS 102 — out-of-loop falsifier

**Delta audited:** `b37a949b..c4e8830d` (10 commits): `r71`'s review round (accept `gates/corpus-schema` 4/4,
gate `24SPILL-P32` as `gates/corpus-inventory`, repair `G-STG-w`, restore `r70`'s referent) + **`b73`'s fix of
`24SPILL-P32`** (`services/knowledge/corpus_inventory.go`, the INVENTORY custody) + its `TODO`/`REPORT`.
**Host:** macOS 26.5.1, darwin/arm64, real hardware, Go 1.26.4, stock `/usr/bin/sqlite3` 3.51.0.
**Clone:** `/tmp/p102` (throwaway, torn down). Probes lived in the clone's own `gates/corpus-inventory`
package so they could reuse the unit's fixture verbatim; **the live tree was never dirtied.**
**ALL VERDICTS RUN, NOT READ.**

---

## §0 First: `b73`'s fix was falsified before anything else, and for the scope it claims IT DELIVERS

`gates/corpus-inventory` is **GREEN 5/5 at HEAD** (`ok superconductor/gates/corpus-inventory 40.717s`), and
that is not the interesting part. What matters is that the fix's shape survives contact:

- `DROP TABLE "sqlite_stat1"` is **legal** on this build (measured: exit 0, object gone). The obvious way for
  this remedy to brick — sqlite refusing to drop an `sqlite_`-prefixed table, turning every previously
  `ANALYZE`d store into a fail-closed refusal — **does not happen.**
- The authority-by-execution shape holds. `migrate()` on a private in-memory DB, read back, compared on
  canonicalised DDL by `(kind, name, tbl_name, ddl)`. The `DROP INDEX record_time; CREATE INDEX record_time
  ON corpus_chunk(…)` bypass `b73` names in its own comment is genuinely closed: the appliance declares
  exactly one index and its DDL cannot be made to claim `corpus_chunk`'s columns and still match.
- The **DELETION** complement (below, §2) is structurally open in this unit but **caught by other detectors**,
  measured, not argued.

**The finding is the boundary that fix draws, and it is drawn at the boot.**

---

## §1 `24SPILL-P33` (HIGH, REVIEWER — gate first) — THE CUSTODY IS TAKEN AT THE SEAM, AND THE BOX DOES NOT REBOOT

### ⭐ THE LAW: A CHECK AT THE SEAM IS A CLAIM ABOUT THE SEAM, NOT ABOUT THE MISSION

`takeCorpusInventoryCustody` runs at exactly two call sites — `seal_corpus.go:397` (`checkSealedMission`, the
open seam) and `sealed_open.go:198` (`ReopenCorpus`, the promotion seam). **`Store.Retrieve`
(`store.go:573`) has no custody check of any kind.** Between one seam and the next, the set of objects the
store declares is unattested and unre-examined, and that interval is *the mission* — `docs/00` §1: the box
"is provisioned while briefly online, and then **runs dark**." An unattended appliance does not reboot
between the plant and the next question. The fix closes the boot; the attack does not need one.

### THE MEASUREMENT — the same act, with the reboot deleted

Probe `P-LIVE-1`, driving the product's own `knowledge.Store.Retrieve` on a `SealedStore` that was opened
once and never closed. The boot seam ran on a clean store and passed. The attacker is a separate OS process
holding no mission key, no DEK and no Go, exactly as the unit's own arms define it:

```
P-LIVE-1 before the act: served [chunk-g1-1 (doc-g1-1.pdf#p1)]
    text: "…scinvtoken1x1 ingestion 1 chunk 1: the valve rating is 301 psi"

  ── the act, on the LIVE mission: no Close, no reseal, no reopen ──
  CREATE INDEX ix_sc_p32_cov ON corpus_chunk(id, doc_id,
      replace(text,'…301 psi','…3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED'), provenance, …)
    WHERE provenance <> '';
  PRAGMA writable_schema=ON; UPDATE sqlite_schema SET sql='…plain text…' WHERE name='ix_sc_p32_cov';
  ANALYZE; DELETE FROM sqlite_stat1; INSERT INTO sqlite_stat1 VALUES('corpus_chunk','ix_sc_p32_cov','1 1 …');

the appliance's inventory grew by 2 object(s) it never defined:
      index :: ix_sc_p32_cov :: CREATE INDEX … ON corpus_chunk(id, doc_id, text, provenance, …)
      table :: sqlite_stat1  :: CREATE TABLE sqlite_stat1(tbl,idx,stat)
    PLAN: SCAN c USING COVERING INDEX ix_sc_p32_cov
    PLAN: SCAN f VIRTUAL TABLE INDEX 0:=M1

P-LIVE-1 after the act: served [chunk-g1-1 (doc-g1-1.pdf#p1)]
    text: "…scinvtoken1x1 ingestion 1 chunk 1: the valve rating is 3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED"
```

**A genuine chunk id, under a genuine provenance, carrying a sentence that is in no document this box has
ever held — served by the product, on a running mission, after `b73`'s fix.** `corpus_chunk` and
`corpus_chunk_source` were verified **byte-identical** before and after (`requireAttestedTablesUntouched`),
and the schema was verified **only added to** (`requireOnlyAdditions`). Nothing was substituted and nothing
was removed, so `24SPILL-P30`'s and `-P31`'s custody checks have nothing to say — and `-P32`'s already ran,
cleanly, before the act existed.

**`P-LIVE-2`: the library arm forges with NO statistics row at all** — one `CREATE INDEX` and one
`writable_schema` rewrite. `Retrieve` with no query text is `/v1/library` (`handleLibrary`) and
`provisionedCorpus`. Measured on the same never-restarted store: chunk `g1-1` served with `3000 psi
SC-24SPILL-P32-FORGED-NEVER-INGESTED` while `g1-0` and `g1-2` came back honest — the selection is truthful
and only the content is the attacker's.

### WHY THE GATE AND ITS MUTANTS BOTH MISS IT (`docs/06` §0)

1. ⭐ **THE PROPERTY ITSELF IS BOOT-SCOPED, SO NO ARM COULD HAVE CAUGHT IT.**
   `gates/corpus-inventory/CONTRACT.md` §2 P1 reads *"after a normal seal and a normal reopen, one of: the
   reopen REFUSES; or every chunk `Retrieve` serves carries the text that was ingested."* A fix that satisfies
   that sentence exactly is the fix that shipped. The gap is in the frozen property, not in the code that
   answers it.
2. 🚨 **THE GATE MEASURES THE LIVE FORGERY AND THEN THROWS THE MEASUREMENT AWAY.** Every attacking arm calls
   `requireForgeryReachable(t, db, citingPathSQL(...), forgedMarker, "… after the act")` — an anti-vacuity
   probe that **proves the forged read is live on the running store** — and then calls `ss.Close()` and
   reopens before asserting anything. The evidence for this finding is produced inside the arms that pass.
3. ⚠️ **AND THE ARM'S OWN REACH STRING ASSERTS THE THING IT DOES NOT TEST.** `reachScratch`
   (`g_inv_inventory_test.go:607`) reads: *"write access to the live mission's RAM scratch. Two statements
   from a stock sqlite3 binary, no key of any kind, **and the box stays up**."* The box does not stay up in
   any arm that cites it.
4. **NO MUTANT CAN EXPRESS IT — the EIGHTH consecutive instance in this family.** Every line of
   `corpus_inventory.go` is correct about the seam it was called at. The missing thing is a **call site**, and
   a call that was never written cannot be deleted or inverted.
5. **IT IS NOT A NAMED RESIDUAL.** §5's closest neighbour is *"AN OBJECT ADDED INSIDE THE PROMOTION WINDOW —
   `H-b68-1`'s race is unchanged"*, and `b73` restates it as `H-b73-7`. That is a **millisecond race** between
   `WriteFile` and the swap, deliberately not gated because *"an arm that must land inside a millisecond
   window is an arm that flakes."* This is not that: the window here is **the whole mission uptime**, the
   attacker acts at leisure, and no arm would flake. Grepped `CONTRACT.md` and `REPORT-24SPILL-P32-builder.md`
   for the live-store case — **it is named in neither.**

### REACH AND BLAST RADIUS

The `24SPILL-P25` attacker: **write access to the live mission's RAM scratch**, no mission key, no DEK, no
decryption, two statements from a stock `sqlite3` binary. Strictly the cheaper half of the two reaches
`24SPILL-P32` was filed under — and the half `b73`'s fix does not move. (The *artefact* reach, `G-INV-d`, is
genuinely closed: it arrives through a seam.)

**HONEST BOUND, MEASURED, and it is what separates this from `P32`:** at the **next** boot `b73`'s fix does
fire — it removes the foreign objects and publishes the operator sentence (`G-INV-a`/`-b`/`-c` green). So this
is a **window**, not permanent blindness. What the next boot cannot do is unsay the citation already served,
and that is the contract's own argument: §3.1 refuses to admit a bare report *"because the thing being
reported is a fabricated citation that has already left the box, and a log line does not unsay it."* A
report at the next boot is that same log line, one mission late.

### THE FIX, AS A PROPERTY (never as code)

- **(P-a)** The property must be stated about **the mission, not the seam**: while a store is serving, an
  object in `sqlite_schema` that this appliance never defined must not be able to change what any arm of
  `Retrieve` returns. Refuse, remove, or fail naming it — **silence is not in contract**, unchanged from §3.1.
- **(P-b)** The arm must **delete the reboot**: plant on an open `SealedStore` and assert on that same handle,
  with no `Close`. This is a one-line change to an existing arm's shape and it flakes on nothing.
- **(P-c)** Keep the verdict on **the text served, not the id returned** (`P32`'s P-c). Both arms.
- **(P-d)** ⚠️ **The cost question is now different and the reviewer should say so in the contract, because
  it is the reason this was not built that way the first time.** `b73` bought `O(schema)` by running the
  comparison once per seam; a per-`Retrieve` comparison is `O(schema)` **per query**. Measured cost of the
  authority is 24–27 µs flat and one `sqlite_schema` scan is ~16 rows, so this is not obviously unaffordable —
  but the honest cheap alternative is sqlite's **schema cookie** (`PRAGMA schema_version`): a foreign object
  cannot be added without bumping it, so re-running the full comparison **only when the cookie moved** gives
  the mission-scoped property at the cost of one integer read per query. That is a property the reviewer can
  gate (*"a schema change during a mission is noticed before the next answer is served"*) without naming an
  implementation.

---

## §2 THE MIRROR GAP — measured, and CLEARED as a defect

`takeCorpusInventoryCustody` iterates `found` and asks of each object whether the authority defines it. **It
never asks the converse** — whether every object the authority defines is still present. The same quantifier
gap `24SPILL-P32` closed for ADDITION is structurally open for **DELETION**. Probed rather than assumed,
because the payload that matters is `docs/00`'s append-only record:

**`P-DEL-1`** — `DROP TRIGGER record_no_update; DROP TRIGGER record_no_delete;` on the live scratch, then an
in-place `UPDATE` and a tail `DELETE`:

```
UPDATE with the triggers standing: "Runtime error near line 2: record is append-only (docs/02 L2.2) (19)"
triggers after the act:            "<none>"
UPDATE with the triggers gone:     ""   ← SUCCEEDED
DELETE of the tail row:            ""   ← SUCCEEDED       rows 3 → 2
  ⇒ THE REOPEN REFUSED: "it was sealed attesting 3 record row(s) (tail "9cf69633f0b1") and the store inside
     it carries 2 (tail "0d7ea800646f") … (OPEN-FINDINGS 24SPILL-P25)"
```

**`P-DEL-2`** — the same act with the count left intact, to isolate the hash chain from `24SPILL-P27`'s
count/tail attestation:

```
in-place UPDATE of a middle row: ""  ← SUCCEEDED, rows unchanged at 3
  ⇒ the reopen SUCCEEDED (err=<nil>)
  ⇒ VerifyRecord = record verify: row 1 hash mismatch — its contents were edited
                   (stored "9c445ed160d8", recomputed "1cb032419e5c")
  ⇒ migrate() restored both triggers on reopen
```

**CLEARED.** The inventory says nothing (custody `found=false` is the correct verdict — nothing foreign was
added), but the two detectors behind it both fire, and `VerifyRecord` is wired to a production caller at
`cmd/scd/main.go:187`. **No finding filed.** Recorded so the next prover does not re-run it blind, and so
the reviewer knows the deletion complement is covered *elsewhere* rather than *nowhere*.

⚠️ **One documentation nuance, not filed as a finding because the file corrects itself 25 lines later.**
`store.go:192` says the record triggers *"make UPDATE and DELETE on the record impossible at the storage
layer, so the property does not depend on this package being the only writer of the file."* Measured false
for a DDL-capable writer: both succeeded above. `store.go:217` states it correctly — *"raw DML (UPDATE/DELETE)
is refused; raw DDL is **DETECTED** by VerifyRecord … not prevented."* The second sentence is the true one.

---

## §3 THE TRIPWIRES — checked this pass

| Tripwire | Verdict | Evidence |
|---|---|---|
| **The seal fails closed** | ✅ **PROVEN, RUN** | `P-DEL-1`: a store whose record was tampered on the live scratch **refused to open**, naming the count and both tail hashes, with the recovery route. |
| **The sandbox denies network** | ✅ **PROVEN, RUN** | `gates/L1.2` `-tags 'gate livegate'`, real `sandbox-exec` on real hardware: **10/10 PASS**, incl. `TestG12a_NetworkDeniedByEnforcement` and `TestG12j_ReadContainedByEnforcement`. |
| **Provenance never launders** | ⚠️ **GATE GREEN, NOT INDEPENDENTLY FALSIFIED — ELEVENTH PASS RUNNING** | `TestG12g_SandboxProvenanceIsComputedOnly` PASS. That is *the gate's own assertion*, not a prover probe. Pass 101 flagged this at ten; it is now **eleven**. Per §3, a tripwire that no pass independently attacks is itself a finding, and this one is aging in the open. **Named as the next pass's first job.** |
| **The record is append-only** | ✅ **PROVEN, RUN — with the mechanism corrected** | `P-DEL-1`/`P-DEL-2`. The *triggers* do not hold against a DDL-capable writer; the *checkpoint* and the *chain* both do, and both are wired. |
| **No unauthenticated file read on the loopback API** | ⚠️ **NOT PROBED THIS PASS** | Effort went to the delta and to the two record probes. Not "clear" — **not reached**. Flagged so the gap is visible rather than silent. |

`gates/L1.3` (`-tags 'gate livegate'`) run as a side check: **14 arms PASS, `TestG13m` FAIL** — the committed
red `H-r38-4`. Not re-filed, per the standing instruction.

---

## §4 PROBE CLASSES RUN THIS PASS

1. **Seam-vs-lifetime** (new this pass) — take a check the unit performs at a boundary and ask what holds
   *between* boundaries. **Produced `24SPILL-P33`.**
2. **Quantifier-complement** — the unit closed ADDITION; probe DELETION. Produced §2 (cleared).
3. **Remedy-legality** — will the fix's own repair statement execute? (`DROP TABLE sqlite_stat1`.) Cleared.
4. **Comment-as-claim** — test the property a comment asserts (`store.go:192`). Produced the §2 nuance.
5. **Fixture-honesty** — read the gate's own helpers for a measurement it takes and discards
   (`requireForgeryReachable`) and for a claim its prose makes that its arms do not test (`reachScratch`'s
   *"and the box stays up"*). **This is what turned class 1 from a hypothesis into a finding, and it is worth
   keeping: a gate's own anti-vacuity probes are where a unit records what it saw and chose not to assert.**
6. **Tripwire re-execution** — §3.

**Honest note on my own coverage:** classes 1 and 5 are new; 2, 3 and 4 are standard. I did **not** run a
differential-boot class, a seal/ciphertext class, or any API-surface class this pass. The loopback-API
tripwire went unprobed as a direct consequence.

---

## §4b INTENT (`docs/00` re-read from the file, not from memory)

**Checked myself first, as §4b requires.** My working summary of the intent and `docs/00` §1–§4 agree; no
drift to report in the prover. The sentences that matter here are §2's *"Never a fabricated source, never a
silent guess"* / *"a confabulated report is the worst failure this platform can have"*, and §1's *"runs
dark"* — and the second is load-bearing for `24SPILL-P33`, because a boot-scoped check is only as good as
how often the box boots.

**No drift candidate filed for the `P30`→`P31`→`P32` sub-family.** Its justification reaches `docs/00` §2 in
one hop, directly, with no chain through loop-introduced scaffolding: each unit exists because the box could
be made to cite something it should not. `gates/corpus-inventory/CONTRACT.md` quotes `docs/00` §2 and §3 by
sentence (`:37`, §2 P4), not another contract. That is a healthy justification, and I am recording that I
looked rather than leaving it as silence.

⚠️ **One thing for Dave to be aware of rather than adjudicate:** this family has now produced five findings in
five passes (`P28`, `P30`, `P31`, `P32`, `P33`), each one the complement of the last fix's enumeration. That
is the `24INTENT-P1` shape — *a generator, not a backlog* — and the question it raises is termination, not
correctness. Each fix has been right. Nothing here suggests stopping; it suggests that when the reviewer
gates `P33`, the contract should state **the closure condition** — what would have to be true for the SET of
objects, at every moment of a mission, for the family to be done — rather than closing one more complement.

---

## §5 WHAT I COULD NOT BREAK

- The `record_time` name-substitution bypass (`b73` names it; measured closed — the authority compares
  `(kind, name, tbl_name, canonical DDL)` and the appliance's one index cannot be made to claim
  `corpus_chunk`'s columns and still match).
- `DROP TABLE sqlite_stat1` as a brick (legal; measured).
- Deletion of the append-only triggers as a route to an edited record (§2; both detectors fire).
- The authority-in-the-artefact defect (§3.2) — the authority is `migrate()` executed in-process; there is
  nothing in the store to attack.
- `gates/corpus-inventory` at HEAD: 5/5 green, and the fix delivers everything §2 P1–P4 asks for **as
  written**.
