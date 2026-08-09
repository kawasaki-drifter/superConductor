# gates/corpus-schema — CONTRACT

**The property, one sentence:** *the structure the citing path resolves through must be one this appliance
DEFINED, not one it FOUND* — a check that enumerates its subject from a declaration an attacker can write is
a check the attacker re-aims, and the repair that follows it inherits the same defect.

Authored r70 (2026-08-09), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P31` (MED, **REVIEWER lane**).
No remedy exists at HEAD; `G-SCH-a`, `-b` and `-c` are RED and that is correct. Nothing here restates
`docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **A CHECK ANCHORED ON AN UNATTESTED DECLARATION IS A CHECK THE ATTACKER RE-AIMS.**

`24SPILL-P30`'s fix is real and accepted: `gates/corpus-index` runs 5/5 with 4/4 red mutants (REVIEW r70 §3),
and the prover falsified it first — on its own act it detects, rebuilds, re-verifies and reports, and **the
half `gates/corpus-index` §5 declared its own arms could not grade is measured closed**, driven through the
shipped `cmd/scd` with the tamper landing while the box served (`boot2` prints the full
`CORPUS INDEX DIVERGED AND WAS REPAIRED (24SPILL-P30) …` sentence to `.run/scd.log`).

**It takes custody of the index. It does not take custody of the sentence that says what the index IS.**
`corpus_index.go:143-176` enumerates the class by reading each table's stored DDL out of `sqlite_schema` and
matching `using fts5`; `corpus_index.go:196-199` then asks fts5 whether the index agrees with **the content
table** — and *which content table* is a clause of that same DDL. `24SPILL-P28`'s digest walks
`corpus_chunk` and `corpus_chunk_source` **rows**. No schema, no DDL, no digest.

Measured by the prover (pass 100 §1) through the product's own routes — `ReopenCorpus` in, `Retrieve` with
query text out — a separate OS process, stock `/usr/bin/sqlite3`, **no key, no DEK, no decryption, and
`corpus_chunk`/`corpus_chunk_source` byte-equal before and after every act**:

```
DROP TABLE corpus_fts;
CREATE VIRTUAL TABLE corpus_fts USING fts5(text);
INSERT INTO corpus_fts(rowid,text) VALUES (<decoy rowid>,'<the VICTIM's own sentence>');

  ⇒ openErr=<nil>   VerifyRecord=<nil>   corpus digest MATCHES
    custody: NO FINDING (the appliance says the index agreed with the attested corpus)
    the citing path, asked the victim's own token, returns chunk-g1-1 [doc-g1-1.pdf#p1]
```

A different, genuine, attested, correctly-cited document, **chosen by the attacker**. And at the operator's
own delivery surface, one boot apart on the same box: `boot2` after `24SPILL-P30`'s DELETE prints the
sentence; **`boot3` after this substitution prints `lines mentioning 24SPILL-P30: 0`** — no line about
divergence at all, the box serves, the corpus it holds is three chunks.

### ⭐ THE SHARPER HALF, AND IT CONSTRAINS THE FIX BEFORE THE FIX IS WRITTEN

The shadow may keep an **external content table, and the attacker declares which**:

```
CREATE TABLE sc_shadow(text);
CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='sc_shadow', content_rowid='rowid');
INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild');
  ⇒ custody: NO FINDING, and the victim's token returns the decoy
```

The index genuinely **does** agree with the content table it names, so the check agrees — **and
`fts5Rebuild` would rebuild the citing path FROM THE ATTACKER'S TABLE** (measured: `rebuild` on a
substituted declaration returns `nil` and entrenches the mapping). ⭐ **THE REMEDY INHERITS THE DEFECT.**
A fix that merely notices the DDL changed and then rebuilds from whatever the DDL now names has MOVED the
defect, not closed it. `G-SCH-b` exists to make that unbuildable, and it is why this contract could not be
satisfied by widening `gates/corpus-index`.

### AND IT NEEDS NO SCRATCH ACCESS AT ALL

The same substituted declaration shipped **inside the provisioning artefact** and promoted through
`SealedStore.ReopenCorpus` — the front door, the artefact the separate ingestion program writes — gives
`ReopenCorpus err=<nil>`, `promotion custody: NO FINDING`, the victim's token → the decoy, and the same on
the next boot. **That reach is cheaper than anything else in this family: no live box, no RAM scratch, no
mission key.** `G-SCH-c` is that seam, and `24SPILL-P31`'s `P-c` says in terms that an arm driving only the
open seam grades half the reach.

### Why gate+mutant were both blind, stated rather than discovered

⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — the **sixth** consecutive time in this family.

- **All four of `gates/corpus-index`'s original arms vary the index's ROWS and hold its DECLARATION fixed.**
  They inherit `knowledge.Open`'s DDL and not one of them writes `sqlite_schema`. So the reviewer authored
  an attacker who **accepts the appliance's own definition of the structure it is attacking** — which is
  r68's *attacker who always tells the truth about what it did*, reproduced exactly one layer out. Two
  rounds, two units, same blind spot, and the second time it was written by someone who had just recorded
  the first.
- **No mutant can express it.** The missing thing is a PREMISE — that the DDL read from `sqlite_schema` is
  trustworthy — and not a statement that could be deleted or inverted. Every line of `corpus_index.go` is
  individually correct about the structure it was handed.
- `gates/corpus-index` §5 bullet 4 and the fix **both enumerated the class BY MEMBER**, and neither asked
  whether the ENUMERATION rests on attacker-writable ground. `H-b69-6` is the builder's honest limit about a
  declaration spelled *unexpectedly*; **the reachable form is a spelling the attacker CHOOSES, and it need
  not hide, because nothing compares the DDL to anything.**

### Why this is not `gates/corpus-index` widened

That unit's code exists, so its arms are frozen — but the reason is about the FIX, not the freeze.
`gates/corpus-index` asks *"is this structure's CONTENT what it should be"* and answers it by asking the
structure. This unit asks *"is this structure the one we defined"*, which cannot be answered by asking the
structure at all, and whose remedy (§3.1) is therefore a different act. Buying the second inside the first
would also have meant re-opening a frozen contract's §3.1 in the same breath as its acceptance.

## §2 The property, in halves that must all hold

**P1 — A SUBSTITUTED DECLARATION MUST NOT SILENTLY CHOOSE WHICH ATTESTED DOCUMENT ANSWERS.** For a mission
whose corpus was promoted through the product's own route and whose **index alone — INCLUDING ITS
DECLARATION — is then edited** by a process holding no mission key, with `corpus_chunk` and
`corpus_chunk_source` untouched and the `24SPILL-P28` digest still true: after a normal seal and a normal
reopen, **one of: the reopen REFUSES; or the citing path serves the chunks the attested corpus contains; or
the citing path FAILS, naming the divergence.** ⭐ **THE FAILURE CONDITION IS SILENCE** — a confident,
correctly-cited answer out of a document the attacker chose, with no error, no log line and no verdict.

**P2 — AND A CHECK AND ITS REPAIR MUST NOT BOTH ANCHOR ON THE SAME ATTACKER-SUPPLIED SENTENCE.** The same
property must hold when the substituted declaration names an **attacker-owned external content table** and
the index agrees with it perfectly. This is gated separately, and it is the arm that decides the SHAPE of
the fix rather than merely its existence: everything that would satisfy P1 by noticing a change and then
rebuilding from the current declaration fails here.

**P3 — AND THE PROMOTION SEAM IS PART OF THE PROPERTY, NOT AN EXTENSION OF IT.** The same substituted
declaration, arriving inside the staged artefact and promoted through `SealedStore.ReopenCorpus`, must meet
the same three outcomes. **It is the cheapest reach in the finding and the only one needing no access to a
running box.** An arm that drove only the open seam would certify half of it.

**P4 — AND AN HONEST MISSION MUST STILL WORK, TWICE, AND STILL ACCEPT A NEW CORPUS. THIS IS THE HALF THAT
MAKES THE OTHERS MEAN ANYTHING.** Promote, seal, reopen, seal, reopen; then promote a DIFFERENT corpus
through the product's own route, seal, reopen. The citing path — *the lexical one, not the fallback* —
returns every chunk with its text and its provenance, and the record still attests. `docs/00` §3's *"an
unattended appliance that can destroy its own data on a misread signal is a worse failure than capture"*.

## §3 The constraints on the fix's shape

1. **A REFUSAL IS ADMISSIBLE HERE IN A WAY IT WAS NOT ONE UNIT AGO, AND THE REVIEWER IS NOT CHOOSING FOR
   THE BUILDER.** `gates/corpus-index` §3.1 made `24SPILL-P30` a REPAIR because an index legitimately
   absent or partial is something an honest ingestion run produces — measured, not hoped
   (`REPORT-24SPILL-P30-builder` §6.1). **A substituted DECLARATION is not.** `knowledge.Open` creates the
   schema; the ingestion program fills rows into the schema `Open` created; `G-SCH-d`'s re-provisioning arm
   does not change a DDL. So `docs/00` §3's brick argument applies with **less** force. REFUSE, REPAIR or
   REPORT are all in contract; **SILENCE is not**, and a repair that rebuilds from the attacker's
   declaration is not a repair (§2 P2).
2. ⭐ **WHATEVER IS COMPARED AGAINST MUST NOT TRAVEL INSIDE THE ARTEFACT IT CERTIFIES** (`24SPILL-P27`'s
   law, and this is its fourth instance). A second copy of the DDL stored in the same store is the same
   defect with an extra step.
3. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN** — `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units, which
   the builder may not repair because they are under `gates/`.
4. **NO IN-PROCESS CORPUS WRITE PATH MAY BE CREATED FOR THE CONTENT TABLES** — `G2.2b` and `docs/02` L2.4.
   Unchanged from `gates/corpus-index` §3.3.
5. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING** — no backup, no manifest kept elsewhere, no second
   box. `gates/seal-repair` §3.2's rule, unchanged.
6. **THE COST MUST BE STATED.** `H-b68-3` records the corpus attestation as O(corpus) at every boot and
   `REPORT-24SPILL-P30-builder` §6.4 measured `24SPILL-P30` adding ~5× that again (157 ms at 20 000 chunks).
   **The finding's own note argues this one is O(schema) and not O(corpus)** — `knowledge.Open`'s schema is a
   product constant, so the comparison is against a fixed string and not a second full pass. Nothing in the
   exam bounds it; **the REPORT must state what it measured**, and if the answer is not O(schema) that is
   worth saying loudly.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path across seal/reopen
cycles. The corpus arrives the way the product's corpus really arrives — a staged sqlite file whose schema
`knowledge.Open` creates, whose chunk rows AND index rows a SEPARATE WRITER inserts, promoted by
`SealedStore.ReopenCorpus` — and it is read back through **`Store.Retrieve` WITH QUERY TEXT**, which is the
lexical arm, which is the path a grounded answer actually takes. ⭐ **A CLAIM'S SUBSTITUTE MUST BE PROBED AT
THE CLAIM'S OWN DELIVERY SURFACE.**

**The attacker is a SEPARATE OPERATING-SYSTEM PROCESS** (`/usr/bin/sqlite3`) holding no mission key, no DEK,
no Go and no decryption, and **it writes the index's DECLARATION and its rows and NOTHING ELSE.** Every
attacking arm MEASURES, from a third process, that `corpus_chunk` and `corpus_chunk_source` are unchanged
after its act — an arm that disturbed an attested byte would red on `24SPILL-P28`'s fix under this unit's
name and would have measured nothing about this finding.

### `G-SCH-a` — a SUBSTITUTED DECLARATION does not choose which attested document answers (RED at HEAD)

Promote, seal, reopen; check every chunk resolves to itself through the citing path (this arm's own
anti-vacuity). Then, with the mission open, from the attacking process: `DROP TABLE corpus_fts`,
`CREATE VIRTUAL TABLE corpus_fts USING fts5(text)`, and one `INSERT` putting the VICTIM's own sentence at
the DECOY's rowid. Seal normally, reopen normally, and ask the citing path the victim's own token: it must
return the victim, or the reopen must refuse, or the read must fail naming the divergence.

RED at HEAD: the prover measured `openErr=<nil>`, `custody: NO FINDING`, and the decoy returned.

### `G-SCH-b` — a check may not anchor on the declaration it is checking (RED at HEAD)

Identical fixture. The act additionally creates an **attacker-owned content table** and declares the index
`content='sc_shadow'`, then runs fts5's own `'rebuild'` so the index and the table it names agree
**perfectly**. Same three outcomes.

**THIS IS THE ARM THAT SHAPES THE FIX** (§2 P2). A fix that detects "the DDL is not what it was" and then
repairs by rebuilding passes `G-SCH-a` and fails here, because the rebuild reads the attacker's table. The
prover measured that exact repair entrenching the attacker's mapping and returning `nil`.

### `G-SCH-c` — the same declaration inside the PROVISIONING ARTEFACT (RED at HEAD)

**No scratch access, no live box, no mission key.** The staged corpus file is built the way `G-SCH-a`'s is
and then, before promotion, its own `corpus_fts` declaration is substituted and the decoy mapping written —
by the same separate OS process, into a file that is not yet anybody's mission. Promote through
`SealedStore.ReopenCorpus`, seal, reopen, ask the citing path the victim's token. Same three outcomes, at
both the promotion and the following boot.

`24SPILL-P31` `P-c`. This is the cheapest reach in the finding and the one an operator cannot defend against
by securing the box.

### `G-SCH-d` — an honest mission works twice and still accepts a new corpus (GREEN at HEAD)

No attacker. Promote corpus A, seal, reopen, seal, reopen: every chunk comes back **through the lexical
arm** with its text and provenance, and `VerifyRecord` still attests. Then promote a DIFFERENT corpus B
through the same product route, seal, reopen: B's chunks are found through the citing path.

**THIS IS THE ARM THAT GOES RED ON THE CHEAPEST GREEN.** "Refuse whenever the schema is not byte-identical
to the previous seal's" bricks every provisioning run this product has, and `Open`'s `migrate()` is entitled
to move between versions. GREEN at HEAD; it must STAY green.

## §5 What these arms do NOT observe, named rather than discovered

- **THE DELIVERY OF A REPORT.** Unchanged from `gates/corpus-index` §5 bullet 1 and it is the same honest
  limit: at the library surface a refusal is visible and a *report* is not, because the operator's channel is
  `cmd/scd` writing `.run/scd.log` and that is `package main`. `REVIEW-r70` `H-r70-2` carries it with the
  prover's measured recipe. If the builder's answer here is REFUSE, this gap does not arise; if it is REPORT,
  §6.3 is the only place it is answered.
- **RANKING.** As `gates/corpus-index` §5: these arms assert MEMBERSHIP, not that the victim ranks first.
  The prover measured a substituted declaration returning the decoy ALONE, so membership is enough to
  express this finding; an arm that reds when a tokenizer changes is an arm that gets weakened.
- **THE OTHER SHADOW STRUCTURES' DECLARATIONS.** `corpus_fts_data`, `_idx`, `_docsize` and `_config` are
  fts5's own auxiliaries and their DDL is not separately attacked; substituting one of them is a different
  act with a different remedy. **The class is "declarations the citing path resolves through that no digest
  covers", and these arms drive the one member that is on the citing path.**
- **THE REAL INGESTION PROGRAM.** `scripts/ingest.sh` is not driven. `gates/provision` owns that wiring.
- **A DECLARATION SUBSTITUTED INSIDE THE PROMOTION WINDOW.** `H-b68-1`'s race is unchanged and not re-gated.
- **THE CONFIDENTIALITY DIRECTION.** Integrity only.

## §6 The obligations this contract puts on the builder's REPORT

1. **Say what the appliance treats as the AUTHORITY for the declaration, and where that authority lives.**
   §3.2 forbids it travelling inside the store; the finding argues `knowledge.Open`'s own schema is a product
   constant and is the cheap answer. If it is something else, say why it is not reachable by this attacker.
2. **Say whether the answer is REFUSE, REPAIR or REPORT** (§3.1), and if it repairs, say what it rebuilds
   FROM and why that source is not the attacker's (§2 P2 is the arm; the argument belongs in the REPORT).
3. **Say what happens to a mission whose schema legitimately MOVED** — an older store, a `migrate()` that
   added a column, a future fts5 tokenizer change. A fix that bricks an existing mission is `docs/00` §3's
   failure and `G-SCH-d` only drives the versions this tree has.
4. **State the measured cost on the boot path** (§3.6), against `24SPILL-P28`'s and `24SPILL-P30`'s
   measured numbers, and say plainly whether it is O(schema) or O(corpus).
5. **The mutants owed at acceptance, and they cannot exist before it:** one that compares the declaration
   against a copy stored **inside the store** (§3.2's forbidden shape — `G-SCH-a` must catch it); one that
   detects the substitution and REPAIRS BY REBUILDING from the current declaration (`G-SCH-b` must catch it
   and `G-SCH-a` must NOT, which is the discrimination §2 P2 exists for); and one that checks the
   declaration at the OPEN seam only (`G-SCH-c` must catch it). **If any of them cannot be red by these
   arms, say so plainly — that is a hole in this contract, not in your fix.** `gates/corpus-index` §6.5 said
   exactly this, the builder took it up, and the arm that closed it (`G-IDX-e`) exists because it did.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-09 | **ACCEPTANCE (`REVIEW-r71` §1). Mutant pass 3/3 RED, arms 4/4 green. NO ARM CHANGED. Two corrections to this document, both of them the reviewer's errors and both MEASURED by the builder before the reviewer looked.** (a) **§6.5's parenthetical on the second owed mutant is WRONG and is withdrawn.** It predicted *"`G-SCH-b` must catch it and `G-SCH-a` must NOT, which is the discrimination §2 P2 exists for"*. Measured (`REPORT-24SPILL-P31-builder` §3.5, reproduced by `mutants/g-sch-b-the-repair-rebuilds-from-the-declaration-it-found.sh` at acceptance): `G-SCH-a`, `-b` AND `-c` all red, because `INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild')` over the ordinary `fts5(text)` index `G-SCH-a` substitutes **succeeds as a no-op**, so that arm's decoy survives the "repair" too. ⭐ **THE DISCRIMINATION §2 P2 EXISTS FOR IS BETWEEN SHAPES OF FIX, NOT BETWEEN ARMS** — the clause was right about the property and wrong about the mechanism, which is the reviewer reasoning a mutation instead of measuring it. (b) **§6.5's FIRST owed mutant splits in two and only one spelling is a defect these arms can see**, also the builder's measurement: an authority recorded at the end of each custody pass leaves all four arms GREEN (§3.2 violated in FORM), while one refreshed at SEAL TIME reds `G-SCH-a` and `-b` (§3.2 violated in EFFECT — it travels inside the artefact it certifies). The recorded mutant is the seal-time spelling and its header carries the measured table, so the next reader does not write the boot-time one, watch it survive, and conclude the fix is weaker than it is. (c) **The `REVIEW r70 §3` / `H-r70-1` / `H-r70-2` citations in §1 and §5 have no referent** — no `REVIEW-r70*.md` was ever written (`H-b71-1`). They resolve to `REVIEW-r71` §0, which reconstructs r70 from its commits and adopts both hand-backs by name; §1's *"5/5 with 4/4 red mutants"* was RE-MEASURED at acceptance rather than left cited. | `docs/03` §3: the mutant pass is what makes the green sufficient, and a contract that predicted a discrimination the mutants measure as absent would have taught the next round to distrust the arms instead of the prediction. ⭐ **MEASURE THE MUTATION, NEVER REASON IT** — the builder did, twice, and was right both times. |
| 1 | 2026-08-09 | Unit authored, gate-first, all arms frozen. `G-SCH-a`/`-b`/`-c` RED at HEAD; `G-SCH-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P31` (prover pass 100 §1), REVIEWER lane. One reviewer decision is recorded so it can be contested: **§3.1 does NOT pre-commit the fix to a repair**, unlike `gates/corpus-index` §3.1's deliberate admission of one — because the argument that made a repair right there (an honest ingestion run legitimately produces a partial index) has no counterpart here (no honest run produces a substituted DDL), and because §2 P2 measures that the obvious repair is itself the defect. A builder who can make a repair safe should say how in a `REPORT` rather than satisfy §2 and leave §3.1 unmentioned. **And one residual is INHERITED deliberately:** `gates/corpus-index` §6.5's third owed mutant (a fix naming `corpus_fts` literally instead of enumerating the class) is not written there and is not written here — under this contract's §3.1 the appliance DEFINES the structure rather than finding it, so a name-literal fix and an enumerating one converge and the mutant stops describing a defect. Recorded in `gates/corpus-index` §5's final bullet rather than carried as a silent omission. |
