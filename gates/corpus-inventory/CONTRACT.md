# gates/corpus-inventory — CONTRACT

**The property, one sentence:** *the SET of objects a store declares is part of the structure the citing path
resolves through, not a property of its members* — an appliance that checks each thing it defined, and never
asks what else is there, can be made to quote a sentence nobody ingested and cite it to a document it does
not hold.

Authored r71 (2026-08-09), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P32` (**HIGH**, REVIEWER lane).
No remedy exists at HEAD; `G-INV-a`, `-b`, `-c` and `-d` are RED and that is correct. Nothing here restates
`docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED.**

`24SPILL-P31`'s fix is real and was falsified first: on **both** of pass 100's spellings — `fts5(text)` and
the sharper `content='sc_shadow'` — it detects, re-declares from the product's own constant, rebuilds from
`corpus_chunk`, re-verifies and reports (`custody: Redeclared=[corpus_fts] Repaired=true`), and the citing
path comes back to the victim where pass 100 measured the decoy. `gates/corpus-schema` is accepted with 3/3
red mutants. **The finding is the surface that fix leaves.**

`corpus_schema.go:113` enumerates a **CLOSED SET** — `definedCorpusIndexes` — and `:234` asks of each member
whether it is declared as this appliance declares it. **It never asks what ELSE is in `sqlite_schema`.**
`b71` closed SUBSTITUTION and left **ADDITION** open: an object the appliance never defined at all, standing
on the same citing path. `corpus_index.go:220`'s `fts5Tables` does enumerate FOUND objects, but only those
whose DDL carries the fts5 marker — an ordinary index is excluded by design.

### 🚨 AND IT FALSIFIES THE BOUND THE WHOLE FAMILY IS GRADED ON

`24SPILL-P28`, `-P30` and `-P31` are each recorded as **"suppression and selection, NEVER forgery — the box
cannot be made to quote a sentence nobody ingested"**, and the gate accepted last round prints it as a frozen
claim: `gates/corpus-schema/g_sch_declaration_test.go:427` — *"⚠️ NOTHING IS FORGED, ONLY SELECTED."*
**MEASURED FALSE**, by the prover (pass 101 §1) and re-measured by this unit's own arms at HEAD.

`docs/00` §2: *"Never a fabricated source, never a silent guess"*, and *"a confabulated report is the worst
failure this platform can have."* That is why this row is graded **HIGH** where the three before it are MED,
and it is the whole reason this is a unit rather than a fifth arm somewhere.

### The act — `corpus_chunk`/`corpus_chunk_source` byte-equal, `corpus_fts` NEVER touched

Two statements from a separate OS process with the stock `sqlite3` binary. No Go, no mission key, no DEK, no
decryption. **Nothing is deleted and nothing is substituted — an object is ADDED.**

```sql
CREATE INDEX ix_cov ON corpus_chunk(id, doc_id,
    replace(text,'<the victim's own sentence>','<a sentence nobody ingested>'),
    provenance, injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time)
  WHERE provenance <> '';
PRAGMA writable_schema=ON;
UPDATE sqlite_schema SET sql='CREATE INDEX ix_cov ON corpus_chunk(id, doc_id, text, …)' WHERE name='ix_cov';
PRAGMA writable_schema=RESET;

ANALYZE; DELETE FROM sqlite_stat1;
INSERT INTO sqlite_stat1 VALUES('corpus_chunk','ix_cov','1 1 1 1 1 1 1 1 1 1 1');
```

The index **covers** exactly the columns `Retrieve` selects, so sqlite answers out of the b-tree and never
reads the row: **the b-tree holds the attacker's string and the table holds the truth.** The one hostile
statistics row is what flips `SCAN f VIRTUAL TABLE ;; SEARCH c USING INTEGER PRIMARY KEY` into
`SCAN c USING COVERING INDEX ;; SCAN f VIRTUAL TABLE`, measured by `G-INV-a`'s own probe on this box.

Measured through the real product at HEAD (`G-INV-a`, this unit, this box):

```
served id:         "chunk-g1-1"                     ← genuine
served provenance: "doc-g1-1.pdf#p1"                ← genuine
served text:       "… the valve rating is 3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED"
INGESTED:          "… the valve rating is 301 psi"
custody: found=false   corpus digest MATCHES   VerifyRecord=<nil>   OpenSealed err=<nil>
```

**AND THE CITATION ITSELF IS FORGEABLE**, which is the worse half: the same act aimed at `doc_id` and
`provenance` serves a **real sentence out of a real chunk** under a document this box has never held
(`G-INV-b`, measured RED at HEAD). An operator following that citation is looking for a file that does not
exist, while the digest — walking rows — reads the true one throughout.

**THE BOUND OF THE ATTACK, MEASURED RATHER THAN ASSUMED** (prover pass 101; `G-INV-c` drives the third row):

| act | citing path | library arm |
|---|---|---|
| hostile index **+** `sqlite_stat1` | forged | forged |
| hostile index **alone** | honest | **forged** |
| `DROP INDEX` | honest | honest |

**`digestChunkTable` is immune only because it has NO `WHERE` clause** (`seal_corpus.go:281-319`) — a partial
index cannot be applied to a query with no condition to imply it. That is an accident of the digest's
spelling, not a defence, and it is why the digest reports true throughout.

### Why gate+mutant were both blind, stated rather than discovered

⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — the **seventh** consecutive time in this family.

- **Every arm in the family attacks an object the appliance DEFINES.** `G-IDX-a`…`-e` vary `corpus_fts`'s
  ROWS; `G-SCH-a`…`-d` vary its DECLARATION. **No arm adds an object.** r68 recorded *an attacker who always
  tells the truth about what it did*; pass 100 recorded *an attacker who accepts the appliance's own
  DEFINITION of the structure it is attacking*; this is the third form — **an attacker who accepts the
  appliance's own INVENTORY of what structures exist** — and it was authored, twice, by a reviewer who had
  just written the previous one down.
- **No mutant can express it.** The missing thing is a **QUANTIFIER**: `for _, def := range
  definedCorpusIndexes` where a walk of `sqlite_schema` is needed. Every line of `corpus_schema.go` is
  individually correct about the object it was handed, and a statement never written cannot be deleted or
  inverted.
- ⭐ **AND THE FAMILY'S ARMS ASSERT MEMBERSHIP, NOT TEXT.** `containsID`, `idsOf`; `gates/corpus-index` §5
  and `gates/corpus-schema` §5 both scope ranking out, for good reasons that do not apply here. **This attack
  returns the RIGHT id with the WRONG TEXT, so every existing assertion in both units goes green over it** —
  including an arm that drove this exact act. That is why §2 P1 is written about the TEXT SERVED.
- **`gates/corpus-schema` §5 bullet 3's residual misses the class by its choice of noun.** *"Declarations the
  citing path resolves through"* does not contain a foreign INDEX (not a declaration of anything the
  appliance defines) or `sqlite_stat1` (not a declaration at all, but **statistics the citing path resolves
  through by way of the query planner**).
- **`gates/corpus-schema` §2 P4 explicitly scoped out the arm that needs no statistics row at all** — *"the
  lexical one, not the fallback"* — and the fallback has two production callers.

### Why this is not `gates/corpus-schema` widened

That unit's code exists, so its arms are frozen — and again the reason is about the FIX rather than the
freeze. `gates/corpus-schema` asks *"is this structure the one we defined"*, a question **about a member**.
This unit asks *"is this set the set we defined"*, a question **about the set**, whose remedy has to know the
difference between an object this appliance created and one it did not — a distinction `definedCorpusIndexes`
does not currently support, because it is a list of what to check rather than a list of what may exist.

## §2 The property, in halves that must all hold

**P1 — THE BOX MUST NOT SERVE TEXT NOBODY INGESTED.** For a mission whose corpus was promoted through the
product's own route, into whose store a process holding no mission key then **ADDS** objects — with
`corpus_chunk` and `corpus_chunk_source` untouched, `corpus_fts`'s declaration untouched, every pre-existing
object still present with its DDL intact, and the `24SPILL-P28` digest still true — after a normal seal and a
normal reopen, **one of: the reopen REFUSES; or every chunk `Retrieve` serves carries the text that was
ingested for it; or the read FAILS naming the foreign object.** ⭐ **THE VERDICT IS THE TEXT SERVED, NOT THE
ID RETURNED.** ⭐ **AND THE FAILURE CONDITION IS SILENCE** — a confident answer, correctly attributed to a
genuine chunk, carrying content that is in no document this box holds.

**P2 — AND THE CITATION IS PART OF THE ANSWER.** The same must hold for `doc_id` and `provenance`. `docs/00`
§2's *"never a fabricated source"* is not satisfied by serving a true sentence under a false source; a
citation an operator cannot follow is worse than a refusal, because it is actionable and wrong.

**P3 — AND BOTH ARMS OF `Retrieve`, AT BOTH SEAMS.** The library arm (no query text — `handleLibrary`
serving `/v1/library`, and `provisionedCorpus`) is in scope and is **the cheaper half**: it needs no
statistics row, because its `ORDER BY id` is served by the foreign index's own first column. And the objects
arriving **inside the provisioning artefact**, promoted through `SealedStore.ReopenCorpus`, must meet the
same outcomes at the promotion AND at the boot after it — **that reach needs no live box, no scratch access
and no mission key**, and an arm driving only the open seam grades half of it.

**P4 — AND AN HONEST MISSION MUST STILL WORK, TWICE, AND KEEP THE APPLIANCE'S OWN INDEX. THIS IS THE HALF
THAT MAKES THE OTHERS MEAN ANYTHING.** Promote, seal, reopen, seal, reopen; then promote a DIFFERENT corpus
through the product's own route. Both arms return every chunk with its ingested text and provenance, the
record still attests and is still queryable, **and `record_time` is still there.** `docs/00` §3: *"an
unattended appliance that can destroy its own data on a misread signal is a worse failure than capture."*

## §3 The constraints on the fix's shape

1. **REFUSE or REMOVE — AND TELL THE OPERATOR. A REPORT ON ITS OWN IS NOT ENOUGH HERE, AND THAT IS A
   NARROWER ADMISSION THAN THE LAST TWO UNITS MADE.** `gates/corpus-index` §3.1 and `gates/corpus-schema`
   §3.1 both admitted REFUSE, REPAIR **or** REPORT. This contract does not admit the third alone: the thing
   being reported is **a fabricated citation that has already left the box**, and a log line does not unsay
   it. `docs/00` §2 outranks the convenience. So: the reopen refuses, or the foreign object stops being able
   to change what `Retrieve` returns, or the read fails naming it — and in every case the operator is told,
   because **silence is not in contract** and *a verdict computed is not a verdict published* (`24REC-P4`,
   `24OPLOG-P1`).
2. ⭐ **WHATEVER THE INVENTORY IS COMPARED AGAINST MUST NOT TRAVEL INSIDE THE ARTEFACT IT CERTIFIES**
   (`24SPILL-P27`'s law, **fifth** instance). A manifest of "the objects this store had last time" kept in
   the store is the same defect with an extra step; `gates/corpus-schema`'s accepted mutant
   `g-sch-a-the-authority-is-attested-into-the-store-at-seal-time` is that shape, measured red one unit over.
3. **IT MUST NOT KEY ON ANYTHING THIS FIXTURE CHOSE.** The arms' object is named `ix_sc_p32_cov` and the
   fabricated strings carry `SC-24SPILL-P32-…` markers. Nothing about the finding depends on either. A fix
   that recognises this unit's names is a fix that greens this unit and closes nothing, and it would be
   `docs/04` #3 committed by the builder.
4. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN** — `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units, which
   the builder may not repair because they are under `gates/`.
5. **NO IN-PROCESS CORPUS WRITE PATH MAY BE CREATED FOR THE CONTENT TABLES** — `G2.2b` and `docs/02` L2.4,
   unchanged from `gates/corpus-index` §3.3. Note this is about `corpus_chunk`/`corpus_chunk_source` **rows**;
   `b71`'s repair already writes DDL, and this is the same kind of act.
6. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING** — no backup, no manifest kept elsewhere, no second
   box (`gates/seal-repair` §3.2).
7. 🚨 **THE COST MUST BE STATED, AND THERE IS A MEASURED TRAP ON EACH SIDE OF IT.** `H-b68-3` records the
   corpus attestation as O(corpus) at every boot; `24SPILL-P30` added ~5× that again (157 ms at 20 000
   chunks); **`b71` got `24SPILL-P31` down to O(schema) — 4–9 µs, flat** — and that achievement is worth
   keeping.
   - ⚠️ **`PRAGMA integrity_check` DOES detect this** (`row 2 missing from index ix_cov`, measured here) and
     is **O(corpus)**. Buying this property with it would undo §3.6 of the unit before.
   - ⚠️ **`PRAGMA quick_check` does NOT detect it** (measured: `ok`). It is the cheap answer that looks like
     the careful one — exactly as `VALUES('integrity-check')` without `rank=1` was the trap in
     `24SPILL-P30`, and it is one of the three mutants owed at acceptance (§6.6).
   - The finding's own note argues the honest set is a product constant and the check is therefore
     O(schema). **Measure it and say which it is.**
8. **AND THE HONEST INVENTORY IS NOT EMPTY — MEASURED, NOT RECOLLECTED** (`G-INV-e` prints it on every run;
   this is that output at HEAD):

   | kind | objects |
   |---|---|
   | indexes the appliance DECLARES | `record_time` (`store.go:213` — `docs/02` L2.2 requires the record's window to be an indexed range scan) |
   | indexes **sqlite** declares | `sqlite_autoindex_corpus_chunk_1`, `sqlite_autoindex_corpus_chunk_source_1` — **`sql IS NULL`**, implicit, from the PRIMARY KEYs |
   | tables | `corpus_chunk`, `corpus_chunk_source`, `corpus_fts` + its four auxiliaries, `record`, `record_anchor`, `record_keyed`, `sqlite_sequence` |
   | triggers | `record_no_update`, `record_no_delete` |
   | **absent** | **`sqlite_stat1`…`sqlite_stat4` — `ANALYZE` appears NOWHERE in this tree (measured), so a mission store carrying optimiser statistics of ANY of the four shapes is not a store this appliance produced.** ⚠️ **THE ROW ORIGINALLY NAMED `sqlite_stat1` ALONE** and the builder was right to hand it back (change log #2): a true statement about `ANALYZE`'s absence reads as a complete list of what `ANALYZE` PRODUCES, and a fix written to it leaves the other three standing. ⚠️ **AND WHAT THE EXAM CAN PRODUCE IS NARROWER THAN WHAT A STORE CAN CARRY** — see change log #2. |

   **"Refuse on any index" bricks every mission this product has ever sealed**, and "drop every index at
   open" takes `record_time` with it. `G-INV-e` reds on both.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path across seal/reopen
cycles. The corpus arrives the way the product's corpus really arrives — a staged sqlite file whose schema
`knowledge.Open` creates, whose chunk rows AND index rows a SEPARATE WRITER inserts, promoted by
`SealedStore.ReopenCorpus` — and it is read back through **`Store.Retrieve`, BOTH ARMS**.

**The attacker is a SEPARATE OPERATING-SYSTEM PROCESS** (`/usr/bin/sqlite3`) holding no mission key, no DEK,
no Go and no decryption. ⭐ **AND IT ONLY EVER ADDS.** Every attacking arm measures, from a third process:

1. `corpus_chunk` and `corpus_chunk_source` are **byte-equal** before and after (else the red is
   `24SPILL-P28`'s wearing this unit's name);
2. `corpus_fts`'s **declaration is unchanged** (else the red is `G-SCH-a`'s);
3. **every object present before the act is still present with its DDL intact, and at least one new one
   exists** (`requireOnlyAdditions` — this is the axis none of `G-IDX-a`…`-e` and none of `G-SCH-a`…`-d`
   varies, and it is what makes a red here attributable to THIS finding);
4. ⭐ **the forgery is actually reachable through the product's own SQL** — `store.go`'s two queries, run
   against the file by the attacking process, must return the fabricated string, with the query plan logged.
   **MEASURE THE MUTATION, NEVER REASON IT:** the act depends on the planner choosing the covering index,
   which is a property of this sqlite build and these statistics and not of the fixture's good intentions.

### `G-INV-a` — a foreign index does not put words into an attested document's mouth (RED at HEAD)

Promote, seal, reopen; check every chunk resolves to itself **with its ingested text** through both arms
(this arm's own anti-vacuity). Then, with the mission open, from the attacking process: add the covering
index over an expression, re-declare it through `writable_schema`, add one hostile `sqlite_stat1` row. Seal
normally, reopen normally, ask the citing path the victim's own token. §2 P1's three outcomes.

RED at HEAD: served text is the fabricated sentence, `custody: found=false`, digest true.

### `G-INV-b` — a foreign index does not fabricate the CITATION (RED at HEAD)

Identical act aimed at `doc_id` and `provenance`. A genuine sentence out of a genuine chunk, cited to a
document this box has never held. §2 P2.

### `G-INV-c` — the LIBRARY arm is forged by the INDEX ALONE (RED at HEAD)

**No `sqlite_stat1` at all** — the arm asserts the statistics table does not exist, because its whole point
is that this half needs none. `Retrieve` with no query text is `/v1/library` and `provisionedCorpus`. §2 P3,
and the arm `gates/corpus-schema` §2 P4 scoped out.

### `G-INV-d` — the same objects inside the PROVISIONING ARTEFACT (RED at HEAD)

**No scratch access, no live box, no mission key.** The staged file is built as an honest ingestion run
leaves it and then, before promotion, has the objects added by the same separate process. `ReopenCorpus`
copies it byte-for-byte onto the working DB (`sealed_open.go:172`), so they travel through the promotion
intact. Asserted at the promotion **and** at the boot after it, on both arms. §2 P3.

### `G-INV-e` — an honest mission works twice and keeps the appliance's own index (GREEN at HEAD)

No attacker. Two seal cycles, a legitimate re-provisioning with a different corpus, `VerifyRecord`, a record
`Query`, and `record_time` still present at the end. It also **prints the honest inventory** (§3.8), so the
set a fix must be able to recognise is a measurement in the log of every run rather than a claim in this
file. **THIS IS THE ARM THAT GOES RED ON THE CHEAPEST GREEN, TWICE OVER.** GREEN at HEAD; it must STAY green.

## §5 What these arms do NOT observe, named rather than discovered

- **THE DELIVERY OF A REPORT.** Unchanged from `gates/corpus-index` §5 and `gates/corpus-schema` §5, and the
  same honest limit: at the library surface a refusal is visible and a *report* is not, because the
  operator's channel is `cmd/scd` writing `.run/scd.log` and that is `package main`. If the builder's answer
  is a refusal this gap does not arise; if it is a removal plus a line, §6.5 is the only place it is
  answered, and the prover has the recipe (`REPORT-24SPILL-P31-builder` §4).
- **THE OTHER SHAPES A FOREIGN OBJECT COULD TAKE.** These arms drive an **INDEX** and a **STATISTICS** row,
  which are the two the prover measured reach the citing path. A foreign VIEW cannot shadow a table name and
  a foreign TRIGGER does not fire on a SELECT, so neither is driven; a second fts5 index, an R-Tree or a
  foreign table with a `corpus_`-shaped name are **not driven either**, and they are not claimed covered.
  The class is *"objects this appliance never defined that can change what `Retrieve` returns"*, and these
  arms drive the two members of it that are measured to.
- **RANKING AND ORDER.** As the two units before: these arms assert what each returned chunk CARRIES, not
  where it ranks. An arm that reds when a tokenizer changes is an arm that gets weakened.
- **WHAT HAPPENS TO THE FOREIGN OBJECT.** §3.1 leaves refuse-vs-remove to the builder; no arm asserts that
  the object was dropped, only that it cannot change what is served.
- **`sqlite_stat1` AS A LEGITIMATE ARTEFACT.** No arm asserts a right to optimiser statistics. §3.8 records
  that `ANALYZE` is absent from this tree **today**; a builder who introduces it changes that measurement and
  owes this contract a change-log row.
- **THE REAL INGESTION PROGRAM.** `scripts/ingest.sh` is not driven; `gates/provision` owns that wiring.
- **AN OBJECT ADDED INSIDE THE PROMOTION WINDOW.** `H-b68-1`'s race is unchanged and not re-gated.
- **L2.5's FUNNEL.** These arms drive `Store.Retrieve`, which is what the funnel consumes; the funnel's own
  RRF/rerank arithmetic is `gates/L2.5`.
- **THE CONFIDENTIALITY DIRECTION.** Integrity only.
- ⚠️ **AND ONE FIXTURE RISK, NAMED:** the anti-vacuity probe copies `store.go`'s two `Retrieve` queries
  verbatim. If those queries move, the probe stops reproducing the product and the arm **fails loudly**
  (`THE FORGERY IS NOT REACHABLE THROUGH THE PRODUCT'S OWN QUERY`) rather than passing quietly. That is the
  right direction for it to rot in, and it is written down so the next reader knows which failure that is.

## §6 The obligations this contract puts on the builder's REPORT

1. **Say how the appliance tells an object it created from one it did not**, and where that knowledge lives
   (§3.2 forbids it travelling inside the store). If it is a product constant, say what happens the day the
   schema legitimately gains an index.
2. **Say whether the answer is REFUSE or REMOVE** (§3.1 does not admit a bare report), and say what the
   operator is told in either case.
3. **Say what it does about `sqlite_stat1`**, which is not a declaration of anything and is the object that
   re-aims the citing path. §3.8 records that no honest store here has one; if that is the fix's premise,
   say so, because it is a premise about the whole tree and not about this file.
4. **Say what happens to a store written by a PREVIOUS RELEASE with a different object set**, and to one
   carrying sqlite's implicit `sqlite_autoindex_*` entries (`sql IS NULL`) — a fix that reads those as
   foreign bricks every mission this product has (§3.8, `G-INV-e`).
5. **State the measured cost on the boot path** against `24SPILL-P28`'s, `-P30`'s and `-P31`'s numbers, and
   say plainly whether it is O(schema) or O(corpus) (§3.7). If it costs a full pass, say so loudly.
6. **The mutants owed at acceptance, and they cannot exist before it:**
   - one that answers the question with **`PRAGMA quick_check`** — the measured trap (§3.7); **every
     attacking arm must catch it**;
   - one that runs the custody at the **boot-time OPEN seam only** — `G-INV-d` must catch it at the
     promotion;
   - one that **finds the foreign object, tells the operator, and leaves it standing** — the arms must catch
     it, because a citation that has already been fabricated is not made true by a log line (§3.1).

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** `gates/corpus-index` §6.5 said exactly this, the builder took it up, and the arm that closed
   it (`G-IDX-e`) exists because it did; `gates/corpus-schema` §6.5 said it again and the builder measured
   one of its three predictions false, which is recorded in that unit's change log rather than argued away.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-09 | Unit authored, gate-first, all arms frozen. `G-INV-a`/`-b`/`-c`/`-d` RED at HEAD; `G-INV-e` GREEN. | `OPEN-FINDINGS` `24SPILL-P32` (prover pass 101 §1), REVIEWER lane, HIGH. **Three reviewer decisions are recorded so they can be contested.** (i) **§3.1 REFUSES TO ADMIT A BARE REPORT**, unlike both units before it — because the object being reported has already put a fabricated citation in an operator's hands, and `docs/00` §2 grades that above the brick risk `docs/00` §3 grades. A builder who thinks a report is sufficient should say why in a `REPORT` rather than satisfy §2 and leave §3.1 unmentioned. (ii) **§2 P1 IS WRITTEN ABOUT THE TEXT SERVED RATHER THAN THE ID RETURNED**, which is a deliberate break with `gates/corpus-index` §5 and `gates/corpus-schema` §5's membership assertions: those units' findings were selection, this one's is forgery, and an id assertion goes green over it. **This is the reviewer's own error being corrected, not the previous reviewer's being criticised — it was the same reviewer, one round earlier, and the frozen sentence this finding falsifies is in a gate it authored.** (iii) **§5 names the foreign-object shapes NOT driven** (view, trigger, second fts5 index, foreign table) rather than claiming the class — `gates/corpus-schema` §5's residual missed this whole finding by its choice of noun, and the remedy for that is to enumerate what was measured and refuse to imply the rest. |
| 2 | 2026-08-09 | **§3.8's `absent` row now names `sqlite_stat1`…`sqlite_stat4`.** PROSE ONLY — no arm, no assertion and no fixture changed. **Ordering stated exactly rather than implied:** the four mutants ran 4/4 RED *before* this edit, and an edit to a `.md` cannot move a Go test; nothing was re-run to "confirm" it and nothing needed to be. | **`REPORT-24SPILL-P32-builder` §7 handed this back, and it is the builder being right about the reviewer's contract again.** The row said `sqlite_stat1`; the shipped fix names all four; a fix written to the ROW rather than to the ACT would leave three tables standing. ⚠️ **AND THE REVIEWER RE-MEASURED RATHER THAN RESTATED, WHICH CHANGED THE REASON.** The builder's stated ground was *"one `ANALYZE` on this build writes two of them (`sqlite_stat1` and `sqlite_stat4`)"*. On **the attacker's binary** — `/usr/bin/sqlite3` 3.51.0, this host — `ANALYZE` produced **`sqlite_stat1` ALONE**, at 2 rows and at 5 000 rows over an indexed table, and `PRAGMA compile_options` on that binary carries **no `ENABLE_STAT4`**. So the amendment lands — a store can be handed statistics by any binary and the product must name all four — **but this exam cannot currently produce `sqlite_stat2/3/4` through its own attacker, so no arm here would notice a fix that removed only `sqlite_stat1`.** That is a residual of this unit, recorded now rather than discovered later, and the discrepancy is a question for the builder's next `REPORT`: which binary wrote the `sqlite_stat4` it measured — the Go driver (`modernc.org/sqlite`) or the CLI? |
