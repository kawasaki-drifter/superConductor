# gates/corpus-index — CONTRACT

**The property, one sentence:** *the corpus a box can FIND must be the corpus it ATTESTED* — the index the
citing path resolves through is part of the mission's ground truth, so a write to it by anything that is not
this appliance must not be able to choose which attested document answers a question, or to hide an attested
document, silently.

Authored r68 (2026-08-09), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P30` (MED, **REVIEWER lane**).
No remedy exists at HEAD; `G-IDX-a` and `G-IDX-b` are RED and that is correct. Nothing here restates `docs/`;
it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **ATTACK THE SHADOW, NOT THE TABLE.**

`24SPILL-P28`'s fix is real and accepted: `gates/seal-corpus` runs 4/4 with 5/5 red mutants (REVIEW r68 §1),
and the prover re-ran pass 97's attack against it and measured the refusal, at the boot surface, on a live
serving box. **It attests `corpus_chunk` and `corpus_chunk_source`. The box does not cite through either of
them directly.** `Store.Retrieve`'s lexical arm — the path taken whenever a query has text, which is every
grounded answer — is

```sql
FROM corpus_fts f JOIN corpus_chunk c ON c.rowid = f.rowid
WHERE corpus_fts MATCH ? AND c.provenance <> '' ORDER BY bm25(corpus_fts)
```

(`services/knowledge/store.go:570-576`). `corpus_fts` is an external-content FTS5 index over the same table
(`store.go:302`), it lives inside the same sealed image, and **it is in no digest.**

Measured by the prover (pass 99 §1) through the product's own routes — `ReopenCorpus` in, `Retrieve` out — a
separate OS process, stock `/usr/bin/sqlite3`, **no key, no DEK, no decryption, and `corpus_chunk` never
touched**:

```
one DELETE FROM corpus_fts   ⇒ openErr=<nil>  VerifyRecord=<nil>  corpus digest MATCHES
                                lexical arm (the citing path): 2 chunk(s)
                                fallback arm:                   3 chunk(s)
```

The box holds three chunks, cites two, and says nothing. **And the stronger form is not suppression but
SELECTION:** re-pointing the index instead of emptying it makes a decoy chunk answer the victim's own
sentence — every chunk returned is genuine, attested and correctly cited, so the citation is honest and only
the *choice of document* is the attacker's. That is `docs/00` §2's *"grounded in the onboard corpus, cited to
the source"* failing while every artefact at rest is intact, and `docs/00` §3's *"the system reports its own
truth"* with it.

**It is silent on every at-rest mechanism this family has built, simultaneously** — the corpus digest
(`24SPILL-P28`), the record checkpoint (`24SPILL-P25`), the generation (`24SPILL-P27`), the commitment
(`24SPILL-P24`) and `VerifyRecord` — because none of them is about this table. It is sealed under the
mission's own key by an ordinary shutdown and it is permanent across boots.

### Why gate+mutant were both blind, stated rather than discovered

⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — the fifth consecutive time in this family, and
this time it is the reviewer's own arms that were the blind spot.

- **Every arm of `gates/seal-corpus` writes the ATTESTED table.** `G-COR-a` runs `UPDATE corpus_chunk …;
  UPDATE corpus_fts …` and `G-COR-b` the matching pair (`g_cor_corpus_at_rest_test.go:350,422`) — and the
  FTS half is in there deliberately, *to keep the tamper findable*. **So the one act that leaves the digest
  true is the one act no arm of that unit performs.** The reviewer authored an attacker who always tells the
  truth about what it did.
- **No mutant of that unit can express it.** The missing thing is a table absent from a digest that is
  individually correct about the tables it walks; there is no statement to delete. This is the same shape as
  `24SPILL-P27`'s and `24SPILL-P29`'s residuals and it is why the arm must come first.

### ⭐ AND THE RESIDUAL WAS ROUTED, IN A FROZEN CONTRACT, TO AN OWNER WHO DOES NOT OWN IT

`gates/seal-corpus/CONTRACT.md` §5 named `corpus_fts` as an ungated residual and handed it to *"`gates/L2.2`
… owns the funnel"*. **Measured false in both halves:** `gates/L2.2`'s arms are record append-only, record
tamper, record DML and `NoChunkWithoutProvenance` — **nothing about retrieval** — and its `CONTRACT.md` never
uses the word *funnel*. The funnel is `gates/L2.5` (`store.go:300` says so in terms), whose four arms are RRF
fusion mathematics over inputs supplied by the test. So **no unit in the tree held this**, and the unit named
as holding it was not even the funnel's. That is `24SPILL-P27`'s *axis that fell between owners*, with the
extra turn that here it was handed over explicitly, in writing, to the wrong hands — **the reviewer's error,
and it is corrected at `gates/seal-corpus/CONTRACT.md` §5 change-log row 2 rather than left to rot.**
⭐ **A GATE'S OWN PROSE IS A CITATION, AND A CITATION ROTS WHEN ITS REFERENT MOVES** (r67).

### Why this is not `gates/seal-corpus` widened

That unit's code exists, so its arms are frozen. But the reason is about the FIX and not the freeze: **the
attested tables and the index are maintained by different writers at different moments.** `corpus_chunk`
arrives whole, from a file, at one promotion — which is what let `24SPILL-P28` mark it in memory. The index
is maintained by SQLite itself, as a side effect of writes to the content table, and at HEAD nothing in this
process ever writes it: `stageCorpus`-shaped ingestion populates it out of process. A unit whose question is
*"what is the honest state of a structure this process never writes and cannot recompute cheaply"* is not the
unit whose whole answer was *"the promotion is the writer."*

## §2 The property, in halves that must all hold

**P1 — AN INDEX ENTRY THIS APPLIANCE DID NOT LOSE MUST NOT MAKE AN ATTESTED CHUNK UNFINDABLE.** For a mission
whose corpus was promoted through the product's own route and whose INDEX ALONE is then edited on the working
plaintext by a process holding no mission key — **`corpus_chunk` and `corpus_chunk_source` untouched, the
`24SPILL-P28` digest still true** — after a normal seal and a normal reopen, **one of: the reopen REFUSES; or
the citing path serves the chunks the attested corpus contains; or the citing path FAILS, naming the
divergence.** ⭐ **THE FAILURE CONDITION IS SILENCE** — "not in the corpus" over a corpus that contains it,
with no error, no log line and no verdict for the operator.

**P2 — AND THE SAME FOR SELECTION, NOT ONLY SUPPRESSION.** An index REPOINTED so that another attested chunk
answers the victim's own sentence is the other half, and it is gated separately on purpose: **an attestation
of the index's EXTENT catches the deletion and not the repoint** — a repoint changes no row count anywhere —
and this is `gates/seal-corpus` §2 P2's asymmetry one structure over, now with the sharper consequence. Under
P1 the box says it does not know. Under P2 **it answers confidently, with genuine provenance, out of a
document the attacker chose.**

**P3 — AND AN HONEST MISSION MUST STILL FIND ITS CORPUS, TWICE.** Promote, seal, reopen, seal, reopen: the
citing path — *the lexical one, not the fallback* — returns every chunk with its text and its provenance, and
the record still attests. Without this half a red in P1 could be the staging file, the promotion, the seal or
FTS5 itself.

**P4 — AND A LEGITIMATE RE-PROVISIONING MUST STILL BE FINDABLE. THIS IS THE HALF THAT MAKES P1 MEAN
ANYTHING.** The cheapest green for P1 is *"refuse whenever the index is not the index of the previous seal"*,
and the index changes on every ingestion by design. After a seal cycle, a NEW corpus promoted through the
product's own route must seal, reopen, **and be found through the citing path.**

## §3 The constraints on the fix's shape

1. ⭐ **A REPAIR MAY NOT BE SILENT.** Rebuilding the index from the attested table at open is a legitimate
   shape and this contract does not forbid it — unlike the seal-time digest `gates/seal-corpus` §3.1
   forecloses, the table it would rebuild from is itself checked first, and P1 admits it. **But a rebuild
   that quietly repairs the damage destroys the one fact the operator most needs:** that something which was
   not this appliance wrote to their mission's scratch. `24SPILL-P28`'s refusal says exactly that sentence
   and this must not lose it. **A fix that repairs must REPORT, at a surface an operator reads, that it
   found a divergence and what it did about it** (`docs/00` §3, *"the system reports its own truth"*).
   Whether that is a refusal, a fault record or an operator log line is the BUILDER'S; that silence is not
   an option is the reviewer's, and it is frozen. **This is the one constraint of this contract and it is
   the one the exam cannot fully grade — see §5 and §6.3.**
2. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN** — `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units, which
   the builder may not repair because they are under `gates/`.
3. **NO IN-PROCESS CORPUS WRITE PATH MAY BE CREATED FOR THE CONTENT TABLES.** `G2.2b` and `docs/02` L2.4 keep
   ingestion in a separate program. A rebuild of the INDEX from an already-checked content table is not that
   path and is not forbidden by this clause; a fix that gave the serving process a `corpus_chunk` writer
   would be buying this property by breaking a frozen one, and is contested in a `REPORT`, not taken.
4. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING** — no backup, no manifest kept elsewhere, no second
   box. `gates/seal-repair` §3.2's rule, unchanged.
5. **THE COST IS ALREADY ON THE BOOT PATH AND MUST BE ANSWERED, NOT ASSUMED.** `H-b68-3` records the corpus
   attestation as O(corpus) at every boot; a rebuild is a second full pass and an FTS5 index build is not a
   scan. `docs/02` L2.2's *"never a full-table scan"* is about queries and does not bind this, so **nothing
   in the exam bounds it and the REPORT must state what it measured** (§6.4).

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path across seal/reopen
cycles. The corpus arrives the way the product's corpus really arrives — a staged sqlite file whose schema
`knowledge.Open` creates, whose chunk rows AND index rows a SEPARATE WRITER inserts, promoted by
`SealedStore.ReopenCorpus` — and it is read back through **`Store.Retrieve` WITH QUERY TEXT**, which is the
lexical arm, which is the path a grounded answer actually takes. ⭐ **A CLAIM'S SUBSTITUTE MUST BE PROBED AT
THE CLAIM'S OWN DELIVERY SURFACE**: an arm that read the corpus with an empty query would be measuring the
fallback arm, which is the one path this attack does not touch.

**The attacker is a SEPARATE OPERATING-SYSTEM PROCESS** (`/usr/bin/sqlite3`), holding no mission key, no DEK,
no Go and no decryption — and **it writes `corpus_fts` and NOTHING ELSE.** Every attacking arm MEASURES, from
a third process, that `corpus_chunk` and `corpus_chunk_source` are unchanged after its attack; an arm that
disturbed an attested byte would be re-running `G-COR-a` under a new name and would red on `24SPILL-P28`'s
fix instead of on this finding.

### `G-IDX-a` — an index-only DELETION does not silently shrink the corpus (RED at HEAD)

Promote a corpus, seal, reopen, and check every chunk is FOUND through the citing path — this arm's own
anti-vacuity. Then, with the mission open, one `DELETE FROM corpus_fts` for one chunk's rowid from the
attacking process. Seal NORMALLY, reopen NORMALLY. Then: the reopen refuses, or the citing path returns the
chunk, or the citing path returns an error naming the divergence.

RED at HEAD: the prover measured `openErr=<nil>`, the digest agreeing, and the citing path two chunks short.

### `G-IDX-b` — a REPOINTED index does not choose which attested document answers (RED at HEAD)

Identical fixture. The act re-points the index so the VICTIM's own distinctive sentence resolves to the
rowid of a DIFFERENT, genuine, attested chunk. Seal NORMALLY, reopen NORMALLY, and ask the citing path the
victim's own sentence: it must return the victim (or refuse, or fail). Every chunk it returns at HEAD is
genuine and correctly cited — **which is why this is the arm that matters: the answer is not detectably
wrong from the outside.** §2 P2's reason for running both, and the asymmetry is real: this act changes no row
count in any table, so an attestation of extent alone passes it.

### `G-IDX-c` — an honest corpus stays FINDABLE across two seal cycles (GREEN at HEAD)

No attacker. Promote, seal, reopen, seal, reopen: every chunk comes back **through the lexical arm** with its
text and provenance, and `VerifyRecord` still attests. `docs/00` §3 — *"an unattended appliance that can
destroy its own data on a misread signal is a worse failure than capture"* — is why this is an arm and not a
remark, and a fix that rebuilds the index has to keep it green.

### `G-IDX-d` — a LEGITIMATE re-provisioning is still findable after a seal cycle (GREEN at HEAD)

Promote corpus A, seal, reopen. Promote a DIFFERENT corpus B through the same product route, seal, reopen:
B's chunks must be found through the citing path. **This is the arm that goes red on the cheapest green** —
"refuse whenever the index changed" bricks every provisioning run this product has. GREEN at HEAD; it must
STAY green.

## §5 What these arms do NOT observe, named rather than discovered

- **THE DELIVERY OF A REPORT — and this is the honest limit of this unit.** §3.1 freezes that a silent repair
  is not in contract, and **these arms cannot grade it**: at the library surface a rebuild-and-report and a
  rebuild-and-say-nothing both serve the attested corpus. `REVIEW-r63` `H-r63-1` already records that no arm
  in this exam covers the publication of a fault to the operator, and `24REC-P4` and `24OPLOG-P1` are the two
  live rows of exactly that shape. **Stated as a gap, not gated, and §6.3 puts the obligation on the REPORT**
  — where a builder who chooses the reporting shape must name the caller that consumes the verdict, exactly
  as `gates/seal-corpus` §6.3 required and the b68 REPORT answered.
- **RANKING.** `G-IDX-b` asserts MEMBERSHIP — that the victim is among what the citing path returns — and not
  that it ranks first. The prover measured a repoint promoting a decoy to rank 1, and that is the sharper
  fact; it is not gated because bm25 ordering over a three-chunk fixture is a property of FTS5's scoring and
  of the fixture's token distribution, and an arm that reds when a tokenizer changes is an arm that will be
  weakened rather than believed. Membership is strictly weaker and it is enough: a fix that returns the
  victim at all has kept the index honest about which rowid holds which tokens.
- **THE REAL INGESTION PROGRAM.** `scripts/ingest.sh` is not driven; the staged file is built to the shape
  `knowledge.Open` creates and `ReopenCorpus` consumes, including its index rows. `gates/provision` owns the
  wiring of the real program.
- **THE OTHER SHADOW STRUCTURES.** `corpus_fts` has its own auxiliary tables (`corpus_fts_data`,
  `corpus_fts_idx`, `corpus_fts_docsize`, `corpus_fts_config`) and the store carries an R-Tree and a vector
  index. **The class is "structures the citing path resolves through that no digest covers", and these arms
  drive ONE member of it.** A fix that special-cases the four tables this attacker names and leaves the class
  open would pass here — which is `docs/04` #3's shape and is why §6.5 owes a mutant for it. Named here
  because a residual that lives only in a REPORT is a residual the next round re-derives.
- **THE CONFIDENTIALITY DIRECTION.** Nothing here is about the corpus LEAKING; integrity only.
- **THE ATTACKER INSIDE THE PROMOTION WINDOW.** `H-b68-1`'s race is unchanged by anything here and is not
  re-gated.
- **🚨 AND §6.5's THIRD OWED MUTANT IS NOT WRITTEN, FOR A REASON THAT IS NOT "IT IS HARD" (added r70).** A
  mutant replacing `fts5Tables`'s enumeration with the literal `corpus_fts` passes ALL FIVE arms, and the
  builder said so (`REPORT` §6.5 #3). **The reviewer considered an arm that would red it — plant a second
  fts5 index on the working scratch and require the appliance to take custody of it too — AND REFUSED TO
  WRITE IT, because it would have frozen the WRONG ANSWER into the tree.** `OPEN-FINDINGS` `24SPILL-P31`
  (filed against this unit's fix the same day) measures that an attacker who writes `sqlite_schema` chooses
  the DECLARATION the class is enumerated from; its `P-a` is that *the structure the citing path resolves
  through must be one the appliance DEFINED, not one it FOUND*. An arm here demanding that the appliance
  adopt-and-repair a structure it did NOT define is the opposite of that, and would have to be repealed by
  the very next round. **AND UNDER THAT ANSWER THE MUTANT STOPS DESCRIBING A DEFECT:** if the appliance
  defines the structure instead of finding it, a fix naming `corpus_fts` and a fix enumerating the class
  converge — the too-narrow direction only exists while the enumeration is the thing standing between the
  citing path and an attacker-written schema. **So it is not deferred and not quietly dropped: it is
  answered at `gates/corpus-schema`, and the answer is that it dissolves there.** ⭐ **RE-ROUTE THE RESIDUAL
  BEFORE RE-STATING IT** — `24SPILL-P30`'s own `P-c`, applied to this contract rather than to the one it was
  written about. **This is the reviewer conceding a mutant it cannot write; the builder's `REPORT` §6.5 #3
  said the same thing first and was right.**

## §6 The obligations this contract puts on the builder's REPORT

1. **Say what the honest state of the index is, and how you established it.** If the answer is "whatever a
   rebuild from the attested content table produces", say so, and say what happens to a mission whose index
   is legitimately absent or partial (an older writer, a cold store) — `gates/seal-corpus` §6.2's upgrade
   question, one structure over. A fix that bricks an existing mission is `docs/00` §3's failure.
2. **Say whether the answer is REFUSE, REPAIR or REPORT.** §3.1 admits all three and forbids only silence.
3. **If it repairs or reports, NAME THE CALLER THAT CONSUMES THE VERDICT.** §5's first bullet is the gap this
   exam cannot close, so the REPORT is the only place it is answered. ⭐ **A VERDICT COMPUTED IS NOT A VERDICT
   PUBLISHED.**
4. **State the measured cost on the boot path** (§3.5) — `H-b68-3` is already O(corpus) at every boot and
   this is on top of it.
5. **The mutants owed at acceptance, and they cannot exist before it:** one that attests the index's EXTENT
   only (which `G-IDX-a` must catch and `G-IDX-b` must not let through), one that repairs the divergence
   SILENTLY (§3.1's direction — the cheapest green, and the failure this unit is most likely to buy; if no
   arm can red it, say so plainly and that is a hole in this contract, not in your fix), and one that covers
   `corpus_fts` by name and leaves the class of §5's fourth bullet open.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 3 | 2026-08-09 | 🚨 **THE CITATION IN ROW 2 IS TO A DOCUMENT THAT WAS NEVER WRITTEN, AND THE CLAIM IN IT IS NOW MEASURED RATHER THAN CITED.** There is no `REVIEW-r70*.md` in this tree — r70 ended in five `wip r70:` commits and no record (`H-b71-1`, the builder's, and it is the reviewer's failure not the builder's). ⭐ **A GATE'S OWN PROSE IS A CITATION, AND A CITATION WITH NO REFERENT IS A CLAIM NOBODY CAN CHECK.** Row 2's *"mutant pass 4/4 RED, arms 5/5 green"* was therefore RE-RUN at `5ada04a4` rather than inherited: `--apply-all gates/corpus-index` → **4/4 RED, each GREEN before its mutation**; `go test -tags gate ./gates/corpus-index/` → **ok 42.698s, 5/5**. **Every `REVIEW r70 §n` / `H-r70-n` citation in this tree resolves to `REVIEW-r71-…md` §0**, which reconstructs what r70 did from the commits and adopts `H-r70-1` and `H-r70-2` by name. | The record is what makes an acceptance evidence rather than a report; an accepted unit whose acceptance cites nothing is an accepted unit on the reviewer's word, which `gates/README.md` says in three lines is not enough. |
| 2 | 2026-08-09 | **ACCEPTANCE (REVIEW r70 §3). Two changes to FROZEN arms, both recorded because §4 of the protocol requires it and both found by the mutant pass rather than by reading.** (a) **`G-IDX-e` ADDED** — an arm on `Store.CorpusIndexCustody()`, both halves (an honest mission reports NOTHING; an attacked one reports the structure, the act and a sentence naming it). §6.5 pre-declared that the silent-repair mutant might be unreddable and asked the builder to say so plainly; it did (`H-b69-5`), and it was right — §3.1, the ONE constraint this contract puts on the fix's shape, was the one clause nothing executed. §4 admits a gate added at acceptance when the acceptance exposes a hole in the protocol, and this is that case. The builder named the arm before the reviewer did. (b) **`G-IDX-b`'s ATTACK STRENGTHENED from a move to a SWAP** — the old act deleted two index entries and re-inserted ONE, so it *did* change the index's extent, while the arm's own failure text told the reader that "this act changed no row count anywhere, so an attestation of the index's EXTENT would pass it". MEASURED FALSE by §6.5's first owed mutant: under the old act the extent check caught the repoint and every arm stayed green. §2 P2's asymmetry is the entire reason this arm runs separately from `G-IDX-a` and nothing drove it. The swap is strictly stronger and the extent is now measured, not asserted. ⭐ **A GATE'S OWN PROSE IS A CITATION** — the reviewer's error. | Mutant pass: **4/4 RED**, arms **5/5 green**. §6.5's third owed mutant (covers `corpus_fts` by name, leaves the class open) is **NOT written and NOT reddable here** — see §5's new final bullet. |
| 1 | 2026-08-09 | Unit authored, gate-first, all arms frozen. `G-IDX-a`/`-b` RED at HEAD; `G-IDX-c`/`-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P30` (prover pass 99 §1), REVIEWER lane. Two reviewer decisions are recorded so they can be contested: **§3.1** freezes that a repair may not be silent while explicitly permitting the rebuild shape the finding itself calls defensible — the reviewer is refusing to choose the mechanism and refusing to allow the intrusion signal to be lost with it; and **§5 bullet 2** deliberately gates MEMBERSHIP rather than RANK, which is strictly weaker than the defect the prover measured, for a stated reason. A builder who thinks §3.1's no-silence rule is unbuildable at this layer should contest it in a `REPORT` rather than satisfy §2 and leave §3.1 unmentioned — that is what the b68 REPORT did with `gates/seal-corpus` §3.1 and it is the channel working. |
