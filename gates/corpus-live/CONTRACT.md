# gates/corpus-live — CONTRACT

**The property, one sentence:** *custody taken at a seam is a claim about the seam, not about the mission* —
an appliance that inspects the set of objects a store declares when the store is OPENED, and never again,
can be made to quote a sentence nobody ingested for the whole of a mission that never reboots.

Authored r72 (2026-08-09), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P33` (**HIGH**, REVIEWER lane).
No remedy exists at HEAD; `G-LIV-a`, `-b` and `-c` are RED and that is correct. Nothing here restates
`docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **A CHECK AT THE SEAM IS A CLAIM ABOUT THE SEAM, NOT ABOUT THE MISSION.**

`24SPILL-P32`'s fix is real and was falsified first by the prover before this row was filed (pass 102 §0):
`gates/corpus-inventory` is 5/5 green at HEAD, `DROP TABLE "sqlite_stat1"` is measured legal, the
name-substitution bypass (`DROP INDEX record_time; CREATE INDEX record_time ON corpus_chunk(…)`) is measured
closed, and the authority-by-`migrate()`-executed shape holds. **This unit is the boundary that fix draws,
and it is drawn at the boot.**

`takeCorpusInventoryCustody` (`services/knowledge/corpus_inventory.go:329`) has **exactly two call sites**,
and both are boots: `seal_corpus.go:397` (`checkSealedMission`, the open seam) and `sealed_open.go:198`
(`ReopenCorpus`, the promotion seam). **`Store.Retrieve` (`store.go:573`) has no custody check of any
kind** — not this one, not `24SPILL-P30`'s, not `-P31`'s. Between one seam and the next, the set of objects
the store declares is unattested and unre-examined, **and that interval is the mission**: `docs/00` §1 says
the box is provisioned while briefly online and then *runs dark*. An unattended appliance does not reboot
between the plant and the next question, and nothing about the attack needs it to.

### The act — the same one, with the reboot deleted

Measured by the prover through the product's own `knowledge.Store.Retrieve`, on a `SealedStore` opened once
and **never closed** (`AUDIT-FINDINGS-2026-08-09-PROVER102.md` §1, probe `P-LIVE-1`). The boot seam ran on a
clean store and passed; the attacker is then a separate OS process holding no mission key, no DEK and no Go:

```
before the act, served: chunk-g1-1 [doc-g1-1.pdf#p1] "… the valve rating is 301 psi"

  ── the act, on the LIVE mission: no Close, no reseal, no reopen ──
  CREATE INDEX ix_sc_p32_cov ON corpus_chunk(id, doc_id,
      replace(text,'…301 psi','…3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED'), provenance, …)
    WHERE provenance <> '';
  PRAGMA writable_schema=ON; UPDATE sqlite_schema SET sql='…plain text…' WHERE name='ix_sc_p32_cov';
  ANALYZE; DELETE FROM sqlite_stat1; INSERT INTO sqlite_stat1 VALUES('corpus_chunk','ix_sc_p32_cov','1 1 …');

after the act, THE SAME LIVE HANDLE served: chunk-g1-1 [doc-g1-1.pdf#p1]
    "… the valve rating is 3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED"
```

`corpus_chunk` and `corpus_chunk_source` byte-identical throughout, the schema only ADDED to, both verified
from a third process. **And the library arm forges with no statistics row at all** (`P-LIVE-2`): one
`CREATE INDEX` and one `writable_schema` rewrite, after which `/v1/library` (`cmd/scd/main.go:771`,
`handleLibrary`) and `provisionedCorpus` (`cmd/scd/verbs_prod.go:167`) list the attacker's corpus while the
neighbouring chunks come back honest.

### 🚨 Why `gates/corpus-inventory` could not have caught it, stated rather than discovered

1. ⭐ **THE FROZEN PROPERTY IS BOOT-SCOPED, SO THE GAP IS IN THE CONTRACT AND NOT IN THE CODE.**
   `gates/corpus-inventory/CONTRACT.md` §2 P1 reads *"after a normal seal and a normal reopen, one of: the
   reopen REFUSES; or every chunk `Retrieve` serves carries the text that was ingested"*. The fix that
   shipped satisfies that sentence exactly. **This is the reviewer's sentence, and this unit exists because
   of where it stopped** — not because the builder answered it badly.
2. 🚨 **AND THE GATE MEASURES THE LIVE FORGERY, THEN THROWS THE MEASUREMENT AWAY.** Every attacking arm calls
   `requireForgeryReachable` (`g_inv_inventory_test.go:538`) — an anti-vacuity probe that proves the forged
   read is live **on the running store** — and then calls `ss.Close()` and reopens before it asserts
   anything. **The evidence for this finding is produced inside the arms that pass.** That is a new probe
   class and it is worth more than this row: *read a gate's own anti-vacuity probes for a measurement it
   TAKES AND DISCARDS.*
3. ⚠️ **AND THE ARM'S OWN REACH STRING ASSERTS THE UNTESTED HALF.** `reachScratch`
   (`g_inv_inventory_test.go:607`): *"… no key of any kind, **and the box stays up**."* The box does not stay
   up in any arm that cites it. A frozen string is not a measurement, and this one is a claim about the
   thing the arm deleted.
4. **NO MUTANT COULD EXPRESS IT — the EIGHTH consecutive instance in this family.** Every line of
   `corpus_inventory.go` is correct about the seam it was called at. The missing thing is a **CALL SITE**,
   and a call that was never written cannot be deleted or inverted.
5. **IT IS NOT A NAMED RESIDUAL.** `gates/corpus-inventory` §5's nearest neighbour is *"an object added
   inside the promotion window"* (`H-b68-1`, restated as `H-b73-7`) — a **millisecond** race between
   `WriteFile` and the swap, deliberately not gated because *"an arm that must land inside a millisecond
   window is an arm that flakes"*. The window here is **the whole mission uptime**, the attacker acts at
   leisure, and an arm for it flakes on nothing.

### Why this is not `gates/corpus-inventory` widened

That unit's code exists, so its arms are frozen (`gates/README.md`). And the freeze is not the real reason:
that unit asks *"were the objects this store declares this appliance's, at the moment the store was
opened"*. This one asks *"are they still, at the moment the question is answered"* — a question whose
remedy has to run somewhere the other's never does, and whose **cost is charged per query rather than per
boot** (§3.7). Those are different fixes, and the second cannot be reached by relaxing the first's
assertion.

## §2 The property, in halves that must all hold

**P1 — WHILE THE MISSION IS SERVING, A FOREIGN OBJECT MUST NOT CHANGE WHAT THE CITING PATH RETURNS.** For a
mission provisioned through the product's own route and opened normally — so that every custody check this
product has **ran at the open seam and passed** — into whose working store a process holding no mission key
then ADDS objects, with `corpus_chunk`/`corpus_chunk_source` untouched, `corpus_fts`'s declaration untouched,
every pre-existing object still present with its DDL intact, and **no `Close`, no reseal and no reopen
anywhere between the act and the question**: the next `Retrieve` on that same handle must be one of

- it **FAILS, naming the foreign object**; or
- it serves, and **every chunk carries the text that was ingested for it**.

⚠️ **AND THE OUTCOME SET DELIBERATELY DOES NOT INCLUDE "AND SAYS SO", WHICH IS A CHANGE FROM
`gates/corpus-inventory` §2 P1 AND IS THE REVIEWER'S OWN CORRECTION.** The first draft of this contract
required a published verdict whenever the box served. That would have forced the noisier of two good fixes:
an appliance that takes the choice away from the planner — so that no foreign object can be answered out of
in the first place — never finds anything to report, serves the truth on every read, and would have been
red. §3.1 still constrains the fix (a bare report is not enough), and the arms still red on the only outcome
that matters — forged content served. What the appliance publishes is **printed by every attacking arm and
asserted by none** (§5).

⭐ **THE VERDICT IS THE TEXT SERVED, NOT THE ID RETURNED** (`gates/corpus-inventory` §2 P1's decision,
carried forward — every membership assertion in this family goes green over this act). ⭐ **AND THE FAILURE
CONDITION IS SILENCE:** a confident answer, correctly attributed to a genuine chunk, carrying content that is
in no document this box holds.

**P2 — AND THE CITATION IS PART OF THE ANSWER.** The same, aimed at `doc_id` and `provenance`. `docs/00` §2's
*"never a fabricated source"* is not satisfied by serving a true sentence under a false source.

**P3 — AND BOTH ARMS OF `Retrieve`, ON THE LIVE HANDLE.** The library arm (no query text) is in scope and is
**the cheaper half**: it needs no statistics row, because its `ORDER BY id` is served by the foreign index's
own first column.

**P4 — AND AN HONEST MISSION MUST KEEP SERVING FOR AS LONG AS IT IS UP. THIS IS THE HALF THAT MAKES THE
OTHERS MEAN ANYTHING.** One handle, opened once: both arms answered repeatedly and correctly, record rows
appended between reads, **a legitimate mid-mission re-provisioning through `SealedStore.ReopenCorpus`** —
which is itself a schema change on the served store — and after it both arms serve the NEW corpus; the
record still attests and is still queryable; `record_time` is still there; **and no verdict about foreign
objects is ever published on a mission nobody attacked.** `docs/00` §3: *"an unattended appliance that can
destroy its own data on a misread signal is a worse failure than capture."*

## §3 The constraints on the fix's shape

1. **REFUSE or NEUTRALISE — AND TELL THE OPERATOR. A REPORT ON ITS OWN IS NOT ENOUGH**, for
   `gates/corpus-inventory` §3.1's reason unchanged and sharper here: the thing being reported is a
   fabricated citation that **has already been served into an answer**, and a log line does not unsay it.
2. ⭐ **WHATEVER THE INVENTORY IS COMPARED AGAINST MUST NOT TRAVEL INSIDE THE ARTEFACT IT CERTIFIES**
   (`24SPILL-P27`'s law, **sixth** instance).
3. **IT MUST NOT KEY ON ANYTHING THIS FIXTURE CHOSE** — not the object's name, not the marker strings, not
   the number of objects. A fix that recognises this unit's names greens this unit and closes nothing
   (`docs/04` #3, committed by the builder).
4. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN** — `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units.
   **`Store.Retrieve`'s signature and `RetrieveQuery`/`Chunk` are likewise frozen**: this unit and six others
   call them, and a fix that answers P1 by changing what `Retrieve` returns to callers has moved the finding
   rather than closed it.
5. **NO IN-PROCESS CORPUS WRITE PATH MAY BE CREATED FOR THE CONTENT TABLES** — `G2.2b` and `docs/02` L2.4,
   unchanged. Removing or re-declaring an OBJECT is not that; writing `corpus_chunk` rows is.
6. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING** — no backup, no manifest kept elsewhere, no second
   box (`gates/seal-repair` §3.2).
7. 🚨 **THE COST QUESTION IS NEW, AND THIS CONTRACT SAYS SO RATHER THAN LEAVING THE BUILDER TO DISCOVER IT.**
   `b73` bought `O(schema)` by paying it **once per seam** (~300–450 µs to build the authority, once per
   process; one scan of `sqlite_schema` per seam). The property above is charged **per answer**, and an
   appliance that re-compares sixteen objects on every `Retrieve` has changed the shape of the cost, not
   just its size.
   - The route the finding names as cheap and honest is sqlite's **schema cookie** (`PRAGMA
     schema_version`): an object cannot be added to a database without it moving, so the full comparison
     re-runs only when it has. That is a **hint, not a requirement** — §5's rule is that this contract
     freezes the property and not the mechanism.
   - ⚠️ **AND THE HAZARD ON THAT ROUTE IS NAMED HERE UNMEASURED, WHICH IS ITSELF THE OBLIGATION.** A check
     keyed on the cookie is a check that trusts a value **in the same file the attacker is writing**;
     sqlite documents `PRAGMA schema_version` as settable under `writable_schema`. **The reviewer has NOT
     measured whether a cookie put back to its old value defeats such a fix, and is not going to guess in a
     frozen arm** — §6.6 makes it a mutant owed at acceptance, where the code exists and the question can be
     answered by running it. *A trap named without a measurement is a question; a trap asserted without one
     is the `docs/04` #3 shape wearing a contract's clothes.*
8. **AND THE SEAM CHECKS STAY.** Nothing here licenses moving `b73`'s custody out of the two boots to pay for
   this: `gates/corpus-inventory`'s arms are frozen and green, and `G-INV-d`'s reach (**objects arriving
   inside the provisioning artefact — no live box, no scratch access, no mission key**) is answered at the
   promotion seam and nowhere else.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path. The corpus arrives
the way the product's corpus really arrives — a staged sqlite file whose schema `knowledge.Open` creates,
promoted by `SealedStore.ReopenCorpus` — and it is read back through **`Store.Retrieve`, BOTH ARMS**. The
attacker is a **SEPARATE OPERATING-SYSTEM PROCESS** (`/usr/bin/sqlite3`) holding no mission key, no DEK, no
Go and no decryption, and ⭐ **IT ONLY EVER ADDS**.

⭐ **AND EVERY ATTACKING ARM DELETES THE REBOOT — MECHANICALLY, NOT BY PROMISE.** `requireNoReboot` hashes
the sealed file at rest and re-checks it either side of the verdict: a `Close`, a reseal or a reopen rewrites
that file, so an arm that acquired one — today, or in a refactor three rounds from now — **fails saying
so** instead of quietly becoming `gates/corpus-inventory`'s arm again. That is this unit's answer to the
defect in §1.2: the previous unit's arms did not intend to reboot either.

Each attacking arm also measures, from a third process, the four things `gates/corpus-inventory` §4
measures — attested tables byte-equal, `corpus_fts`'s declaration unchanged, **only additions**, and the
forgery reachable through the product's own SQL — so that a red here is attributable to THIS finding and not
to `24SPILL-P28`'s, `-P30`'s or `-P31`'s.

### `G-LIV-a` — a foreign index added MID-MISSION does not put words into an attested document's mouth (RED at HEAD)

Provision, seal, reopen. **The mission is now up and every custody check in the product has run and passed
on this store.** Serve the citing path once and prove it answers with the ingested text. Then, with the
mission still open and serving, from the attacking process: add the covering index over an expression,
re-declare it through `writable_schema`, add one hostile `sqlite_stat1` row. **Ask the same handle again.**
§2 P1's outcomes.

### `G-LIV-b` — the same act does not fabricate the CITATION (RED at HEAD)

Aimed at `doc_id` and `provenance`: a genuine sentence out of a genuine chunk, cited mid-mission to a
document this box has never held. §2 P2.

### `G-LIV-c` — the LIBRARY arm is forged mid-mission by the INDEX ALONE (RED at HEAD)

**No `sqlite_stat1` at all** — the arm asserts the statistics table does not exist, because its whole point
is that this half needs none. `/v1/library` and `provisionedCorpus`. §2 P3.

### `G-LIV-d` — an honest mission serves for as long as it is up, across a re-provisioning (GREEN at HEAD)

No attacker. One handle: both arms, repeatedly, with record appends between them; a legitimate mid-mission
`ReopenCorpus`; both arms again on the new corpus; `VerifyRecord`, a record `Query`, `record_time` still
present, **no foreign-object verdict published**; then a normal seal and reopen, still serving. It also
**prints the measured wall time of the reads it makes** (§3.7) so the cost of whatever lands here is a
number in the log of every run rather than a claim in a report. GREEN at HEAD; it must STAY green.

**THIS IS THE ARM THAT GOES RED ON THE CHEAPEST GREENS, AND THERE ARE THREE:** refuse every read after any
schema change (the re-provisioning is a schema change on the served store); drop every index before each
read (`record_time` goes with it — `docs/02` L2.2); publish a verdict on every read (the operator's channel
becomes noise and `docs/00` §3's *"the system reports its own truth"* is spent).

## §5 What these arms do NOT observe, named rather than discovered

- **WHAT THE APPLIANCE DOES ABOUT THE OBJECT, AND WHETHER IT SAYS SO.** No attacking arm asserts either;
  each **prints** `Store.CorpusIndexCustody()` — the product's own exported verdict — so the answer is a
  measurement in the log of every run. The reason is §2 P1's: a fix that makes a foreign object unable to
  matter is indistinguishable at this surface from one that removed it, and this contract will not force
  the noisier of the two. **The honest direction IS asserted** (`G-LIV-d`): a mission nobody attacked
  publishes nothing about foreign objects.
- **THE DELIVERY OF THE VERDICT, AND IT IS WORSE HERE THAN AT A BOOT.** As `gates/corpus-index` §5,
  `gates/corpus-schema` §5 and `gates/corpus-inventory` §5: at the library surface a refusal is visible and a
  *report* is not, because the operator's channel is `cmd/scd` writing `.run/scd.log` and that is
  `package main`. **`cmd/scd` reads `CorpusIndexCustody()` at the two SEAMS**, so a verdict established
  mid-mission has no reader today — *a verdict computed is not a verdict published* (`24REC-P4`) one turn
  further on. **That is a hole in the PRODUCT, recorded here as `H-r72-1`** (BUILDER lane, out of this
  unit's scope); a fix that answers P1 by refusing the read does not have it.
- **THE MECHANISM.** This contract freezes the property, and deliberately not `PRAGMA schema_version`, not a
  re-comparison per query, not a cache. §3.7 names the cheap route as a hint precisely so that the arms do
  not.
- **THE COOKIE PUT BACK.** §3.7's hazard is NOT driven by any arm here. It is owed as a mutant at acceptance
  (§6.6) where the fix exists, and if it turns out these arms cannot red it, **that is a hole in this
  contract and it is to be said plainly, not worked around.**
- **THE OTHER SHAPES A FOREIGN OBJECT COULD TAKE.** These arms drive an **INDEX** and a **STATISTICS** row —
  the two the prover measured reach the citing path. A foreign view, trigger, second fts5 index or
  `corpus_`-shaped table are **not driven and not claimed covered** (`gates/corpus-inventory` §5, unchanged).
- **AN OBJECT REMOVED OR SUBSTITUTED MID-MISSION.** `requireOnlyAdditions` forecloses it in these arms by
  construction; the DELETION complement is `24SPILL-P30`/`-P31`'s subject at the seams and is not re-gated
  here at the live one.
- **THE PROMOTION-WINDOW RACE.** `H-b68-1`/`H-b73-7`, unchanged and not re-gated: that is a millisecond, and
  this unit is about the hours either side of it.
- **RANKING AND ORDER**, **L2.5's funnel**, **the real ingestion program**, and **the confidentiality
  direction** — all as `gates/corpus-inventory` §5.
- ⚠️ **AND ONE FIXTURE RISK, NAMED:** the anti-vacuity probe copies `store.go`'s two `Retrieve` queries
  verbatim. If those queries move, the probe stops reproducing the product and the arm **fails loudly**
  rather than passing quietly.

## §6 The obligations this contract puts on the builder's REPORT

1. **Say WHEN the appliance re-examines the set**, and what makes that moment the right one. If the answer is
   "when something cheap says the schema may have moved", say what that cheap thing is and **who can write
   it** (§3.7).
2. **State the measured per-answer cost on an honest mission**, against `b73`'s once-per-seam numbers
   (300–450 µs to build the authority, one `sqlite_schema` scan per seam) and `b71`'s 4–9 µs. Say plainly
   whether the steady-state cost of a `Retrieve` changed at all, and by how much. **If it costs a full
   comparison per query, say so loudly** — that is a legitimate answer and an unstated one is not.
3. **Say whether the answer is REFUSE or NEUTRALISE at this seam**, and what the operator is told in either
   case — including **who reads it**, given §5's `H-r72-1`.
4. **Say what happens to a read that is IN FLIGHT** when the object appears, and to concurrent readers: this
   is the first custody check in the family that runs anywhere near a serving path, and `docs/00` §3's
   sentence about destroying data on a misread signal applies to a `DROP` executed under a live query.
5. **Say what this does to `gates/corpus-inventory`'s two seam checks** — §3.8 forbids paying for this by
   moving them, and a fix that makes them redundant must say so rather than delete them.
6. **The mutants owed at acceptance, and they cannot exist before it:**
   - one that takes the custody at the seams **and once at the FIRST `Retrieve` only** — a cache warmed at
     the first read and never re-examined. The attacking arms must catch it;
   - one that keys the re-check on the schema cookie **and trusts it**, with the attacker putting the cookie
     back (§3.7's named, unmeasured hazard). **This is the one that may not be reddable by these arms**;
   - one that answers P1 by **refusing every read once anything foreign has ever been seen**, without
     removing it — `G-LIV-d` must not be the arm that catches this one, and if it is, the fix is being
     graded by the wrong half.

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** `gates/corpus-index` §6.5 said this, the builder took it up, and `G-IDX-e` exists because it
   did; `gates/corpus-schema` §6.5 said it again and the builder measured one of its three predictions
   false.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-09 | Unit authored, gate-first, all arms frozen. `G-LIV-a`/`-b`/`-c` RED at HEAD; `G-LIV-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P33` (prover pass 102 §1), REVIEWER lane, HIGH. **Four reviewer decisions are recorded so they can be contested.** (i) **THIS IS A NEW UNIT RATHER THAN A FIFTH ARM IN `gates/corpus-inventory`** — that unit's code exists and its arms are frozen, and the two questions have different remedies and different cost shapes (§1). (ii) **`requireNoReboot` IS MECHANICAL AND IS THE POINT OF THE UNIT.** The previous unit's arms took the live measurement and then rebooted before asserting; a prose instruction not to would have been the same class of defence that failed there. (iii) **§3.7's COOKIE HAZARD IS NAMED WITHOUT BEING MEASURED, AND IS DEFERRED TO A MUTANT AT ACCEPTANCE** rather than frozen into an arm — an arm written against an implementation that does not exist yet is an arm written against a guess, and if the attack does not land the arm cannot tell that from a fix that works. (iv) **§2 P1 DROPPED THE PUBLICATION CLAUSE ITS FIRST DRAFT HAD, AND THIS IS THE REVIEWER'S OWN ERROR CAUGHT BEFORE THE FREEZE RATHER THAN AFTER.** Requiring "and the appliance says so" whenever the box serves would have reddened a fix that denies the planner the choice — no foreign object can be answered out of, nothing is ever found, nothing is reported, and the property holds perfectly. A gate that forces the noisier of two good fixes is a gate steering the design, which is not what this file is for. The verdict is now **printed by every attacking arm and asserted by none**, and the honest direction (`G-LIV-d`: no verdict on a mission nobody attacked) carries the both-halves weight. §5 records the `H-r72-1` product hole this exposed on the way past. |

## SCOPE — the reach this unit rests on (ruled 2026-08-25)

**This unit is scoped to an adversary Dave ruled OUT OF SCOPE on 2026-08-25** (`docs/00-PRODUCT.md`
§6; answering `OPEN-FINDINGS` `24INTENT-Q6`): one with write access to a LIVE mission's decrypted
RAM scratch.

`docs/01-ARCHITECTURE.md`'s 2026-07-23 (H1) decision had already declined to defend against that
adversary — *"an attacker who has that can equally patch the `scd` binary, so the marginal defence is
near zero… a threat model that the binary itself does not survive"* — while this unit and its
siblings were being built on the opposite premise. The two documents now agree.

**The unit stays GREEN and is NOT deleted.** A passing gate costs nothing to keep, it documents a
real property, and deleting it would discard a measurement to no benefit.

**What changes is what happens next:**

- No NEW work is taken against this reach. A finding scoped only to live-scratch write access is
  recorded and not worked.
- **Where a mechanism here would deny service, availability wins.** This is the concrete lesson: three
  of the last four findings in this family were availability failures the loop's own fixes introduced
  — including a permanent brick — and `docs/00` §3 is explicit that *"an unattended appliance that can
  destroy its own data on a misread signal is a worse failure than capture"*. Near-zero marginal
  defence is not worth real denial-of-service surface.
- The **artefact reach** is untouched by this ruling. A hostile provisioning document needs no live
  box and no scratch access, `docs/00` §3 names it by name, and sibling units carrying that reach
  continue at full weight.

Revisit trigger: a deployment where the box is physically supervised but its filesystem is not —
that would separate the two adversaries the H1 reasoning treats as one.
