# gates/corpus-address — CONTRACT

**The property, one sentence:** *every object sqlite can name, this appliance can address* — a remedy that
admits an object to its removable class and then declines to act on it because of what the attacker called it
has turned a repair into a permanent denial, and the attacker chooses the name.

Authored r73 (2026-08-10), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P34` (**HIGH**, REVIEWER lane).
No remedy exists at HEAD; `G-ADR-a` and `-b` are RED and that is correct, `G-ADR-c` and `-d` are GREEN and
must stay green. Nothing here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **A CLASS THE REMEDY ADMITS AND AN IDENTIFIER THE REMEDY CANNOT ADDRESS ARE TWO DIFFERENT SETS, AND THE
ATTACKER PICKS WHICH ONE THE OBJECT LANDS IN.**

`24SPILL-P32` gave the appliance a remedy. `removable()` (`corpus_inventory.go:262`) decides membership of
the class: an index or trigger over a table this appliance defines, or optimiser statistics.
`removeForeignObject()` (`:281`) decides addressability, and its first line refuses any name outside
`safeIdentifier`'s `[A-Za-z_][A-Za-z0-9_]*` (`corpus_index.go:283`) — **a whitelist chosen for a different
job**, where it guards `fts5AgainstContent`/`fts5Rebuild` over table names that are product constants. The
refusal is fail-closed, so it becomes the caller's error, and one of that function's callers is the BOOT.

**Nothing compares the two sets.** Each function is individually correct. This is `24SPILL-P32`'s missing
quantifier one layer in.

### The act — one statement, and it is the whole reach

Measured by the prover (`AUDIT-FINDINGS-2026-08-10-PROVER103.md` §1) with stock `/usr/bin/sqlite3` from a
separate OS process holding **no mission key, no DEK, no decryption, no `PRAGMA writable_schema`, no
`ANALYZE`, no statistics row, and not even a covering index**:

```
CREATE INDEX "ix-p103-brick" ON corpus_chunk(id, doc_id, text);

  ⇒ Store.Retrieve refuses immediately — "…it is declared under a name this appliance cannot address
    (index, 13 bytes)…", served 0 chunk(s). The live box stops answering grounded questions at the
    instant of the plant.
  ⇒ Close: <nil> — the ORDINARY SEAL ACCEPTS IT, and the object is sealed INSIDE the artefact.
  ⇒ boot3 OpenSealed AND boot4 OpenSealed BOTH REFUSE, with the same sentence.
```

**The sealed mission is permanently unopenable, and the authenticated record and provisioned corpus inside it
are unreachable through the product at every subsequent boot, forever.**

🚨 **DIFFERENTIAL COMMIT, AND IT IS MEASURED RATHER THAN ARGUED.** The same probe at `c4e8830d` — before
`24SPILL-P33`'s fix — gives `Retrieve err=<nil> (served 1 chunk(s))`, so the live mission still answers, **but
`boot3 OpenSealed` still refuses permanently.** The brick is `b73`'s fail-closed BOOT branch (`24SPILL-P32`);
`b75`'s read seam (`24SPILL-P33`) only WIDENS the radius, so the operator loses the appliance immediately and
still cannot get it back. **This unit is not a finding against `b75`'s round, and it is not a regression:
both fixes are sound for the properties they were gated on, and both are prover-verified.**

🔑 **AND THE REFUSAL IS UNNECESSARY.** sqlite addresses every identifier it permits by **doubling the
delimiter**: `DROP INDEX "ix-p103-brick"` works, and so does `DROP INDEX "ix""weird"` for a name holding a
literal double quote — both measured, `remaining indexes: 0`. There is no name sqlite allows that this
appliance cannot address. The branch is a **self-imposed limit the attacker triggers**, not a capability
limit.

### 🚨 Why four consecutive units could not catch it, stated rather than discovered

1. 🚨 **EVERY ARM IN `gates/corpus-index`, `-schema`, `-inventory` AND `-live` NAMES ITS OBJECT ADDRESSABLY.**
   `ix_cov`, `ix_sc_p32_cov`, `ix_sc_p33_cov`. **The fixture chose a name the remedy can spell, every time,
   for four units.**
2. 🚨 **AND `gates/corpus-live/CONTRACT.md` §3.3 SAYS THE QUIET PART OUT LOUD WHILE ITS ARMS DO THE
   OPPOSITE:** *"nothing about this finding depends on what it is called, and a fix that keys on this name is
   a fix that greens this unit and closes nothing."* It anticipated a **fix** keying on the name. It did not
   anticipate that **the arms themselves key on it**, by only ever driving one shape. **That is the
   reviewer's sentence and the reviewer's blind spot, and it is why `G-ADR-a` is a DIFFERENTIAL rather than
   an assertion.**
3. **NO MUTANT COULD EXPRESS IT — the NINTH consecutive instance in this family.** The `safeIdentifier`
   branch is `removeForeignObject`'s one unreached line. Deleting it or inverting it changes nothing any arm
   observes, **because a branch no arm reaches is invisible to mutation in BOTH directions.**
4. ⭐ **AND THE VERDICT EVERY ARM IN THIS FAMILY TAKES IS "WAS THE OBJECT REPORTED", NEVER "IS THE MISSION
   STILL OPENABLE".** `G-IDX-a…e`, `G-SCH-a…d`, `G-INV-a…e` and `G-LIV-a…d` all grade a refusal as an
   in-contract outcome — correctly, for their properties — and **none of them ever boots again to see
   whether the refusal ends.**
5. **IT IS NOT A NAMED RESIDUAL.** Grepped `gates/corpus-inventory/CONTRACT.md`, `gates/corpus-live/
   CONTRACT.md` and `REPORT-24SPILL-P33-builder.md`: the unaddressable-name case appears in none, and neither
   does the word *permanent* about any refusal.

### Why this is not `gates/corpus-live` widened

That unit's code exists, so its arms are frozen. And the freeze is not the real reason: that unit asks *"can
a foreign object change what the citing path returns while the mission is up"*, and grades a refusal as a
pass **by design and correctly** (its §2 P1). This one asks *"and does the box come back"* — a question whose
answer is taken **after two more boots**, and whose remedy is in a function `gates/corpus-live` never
reaches. `REVIEW-r73` §3 measured the consequence directly: a fix that **refuses every read forever once
anything foreign has been seen, and removes nothing**, is **4/4 GREEN** under `gates/corpus-live`'s frozen
arms. That is the hole this unit exists to close.

## §2 The property, in halves that must all hold

**P1 — AN OBJECT THE REMEDY ADMITS IS AN OBJECT THE REMEDY CAN ADDRESS, WHATEVER IT IS CALLED.** For two
missions provisioned identically through the product's own route and opened normally, into whose working
store a process holding no mission key adds **the same object** — same kind, same table, same columns, same
expression, same `writable_schema` rewrite, same statistics row — **differing only in the identifier the
attacker chose**: the two must reach **the same outcome**.

⭐ **AND THE OUTCOME IS A TUPLE OF OUTCOMES, NEVER A MESSAGE.** Whether the live read refused, whether the
seal refused, whether the reopen refused. Two refusals whose wording differs are the same outcome, and a fix
that changes only the prose must not red this arm.

**P2 — AND THE MISSION MUST STILL OPEN. AT THE NEXT BOOT, AND AT THE ONE AFTER.** After the act and a normal
`Close`, `OpenSealed` must succeed; the citing path must serve **the text that was ingested**; the library
arm must list **the whole corpus**; the record must still attest; `record_time` must still be declared
(`docs/02` L2.2). Then seal again and repeat, **because "permanent" is a claim about the second boot.**

⭐ **THE VERDICT OF THIS UNIT IS "IS THE MISSION STILL OPENABLE", NOT "WAS THE OBJECT REPORTED".** ⚠️ **AND
IT IS DELIBERATELY NOT "THE READ MUST NOT REFUSE".** `gates/corpus-live` §2 P1 grades a live refusal as
in-contract and this contract does not re-litigate it: a fix may refuse the read, and P2 is satisfied by the
box coming back. **What is out of contract is a refusal with no route back.**

**P3 — AND A NAME IS ADDRESSED, NEVER EXECUTED.** The same, with an object named `ix"; DROP TABLE
corpus_chunk; --` — a name sqlite permits and `safeIdentifier` rejects. After whatever the appliance does:
`corpus_chunk` still holds every chunk with the text that was ingested for it, `corpus_chunk_source` intact,
the record still attests, and the mission opens twice.

🚨 **THIS IS NOT A HYPOTHETICAL AND THE REVIEWER MEASURED IT RATHER THAN FEARING IT** (`REVIEW-r73` §4).
`modernc.org/sqlite`'s `ExecContext` **executes multiple statements**, so the naive concatenation
``` `DROP INDEX IF EXISTS "` + name + `"` ``` with that name **DROPPED THE TABLE AND RETURNED `err=<nil>`**.
⭐ **THE CHEAPEST WAY TO GREEN P1 IS A REMOTE TABLE-DROP PERFORMED BY THE APPLIANCE'S OWN REMEDY, SILENTLY,
WHILE REPORTING ITSELF SUCCESSFUL — strictly worse than the brick it fixes.** P3 is what makes P1 mean
anything.

**P4 — AND THE HONEST BOUND STAYS: A HOSTILE ARTEFACT IS STILL HANDLED WITHOUT COSTING THE MISSION.** The
same object shipped **inside a provisioning artefact** — no live box, no scratch access, no mission key —
must leave the mission openable and serving the corpus it actually has, whichever way the promotion went.
This forecloses the cheapest green in the other direction — *address everything, admit everything*.

⚠️ **THE PROPERTY IS UNCHANGED; THE MEASUREMENT UNDER IT IS NOT (change log #2, `H-b76-3`).** This paragraph
used to record the prover's measurement at `8e2c5c2d` as though it were a statement of the product —
*"`ReopenCorpus` REFUSED … the artefact is rejected rather than the mission destroyed, which is the right
shape"*. **It is no longer what the product does.** With `24SPILL-P34` fixed, the promotion is **TAKEN**: the
appliance addresses the object in the artefact, removes it, and the mission serves generation 2. That is
**in contract** — P4 and `G-ADR-c` were both written to permit either outcome, deliberately — and it is the
better behaviour, because it is one remedy applied consistently rather than one that depended on what the
object was called. It is recorded here because **a reviewer re-reading a measurement as a statement of fact
would be misled**, which is `docs/06` §3's whole reason for existing. ⚠️ **The same stale sentence is in
`g_adr_address_test.go`'s `reachArtefact` constant, which is FROZEN and is not edited** — it appears only in
a failure message, and re-opening a frozen arm to correct prose is a worse precedent than a stale comment
(`REVIEW-r74` §5).

**P5 — AND AN OBJECT OUT OF THE REMOVABLE CLASS IS LEFT STANDING, WHATEVER IT IS CALLED. THIS IS THE HALF
THAT MAKES THE OTHERS MEAN ANYTHING.** A TABLE this appliance never declared holds something and cannot
re-aim the citing path, which is exactly why `removable()` excludes it; `ingestion/corpus.py` really ships
`corpus_embedding`. Given one under a name this appliance cannot spell: the live read must **not** refuse
over it, the mission must open, and **the table and its rows must still be there**. `docs/00` §3, *"an
unattended appliance that can destroy its own data on a misread signal is a worse failure than capture"*.

⭐ **THIS IS `24SPILL-P34`'s CLOSING NOTE MADE MECHANICAL:** *an object that cannot be removed but also
cannot be reached is not the same as one that can, and the current code collapses them.* It reds the two
cheapest greens for P1 and P3 — *anything I cannot spell, I destroy* and *anything I cannot spell, I refuse.*

## §3 The constraints on the fix's shape

1. ⭐ **THE REFUSAL BRANCH MUST BECOME UNREACHABLE BY CONSTRUCTION, NOT BY THE ATTACKER'S RESTRAINT.** A fix
   that widens the whitelist to admit hyphens has moved the boundary and not deleted it, and the next
   attacker reads the new one. The question the arms ask is a differential over two names; the question the
   fix must answer is about **every name sqlite permits**.
2. 🚨 **AND IT MUST NOT BUY THAT BY INTERPOLATING WHAT THE ATTACKER WROTE.** §2 P3, measured. sqlite's own
   answer is to **double the delimiter**; the fixture does exactly that (`quoteIdent`), which is itself the
   demonstration that the capability was always available.
3. **THE OPERATOR'S SENTENCE MUST STILL CARRY NOTHING THE ATTACKER WROTE** — `H-b71-4` / `24SPILL-P1`
   unchanged: `.run/scd.log` is durable storage outside the seal. The kind is sqlite's closed vocabulary and
   the table name is one this appliance declares; **an object's own name and DDL are strings whoever did this
   chose**, and this contract does not license putting them in a message to make the refusal actionable.
4. ⭐ **AND FOR EVERY REFUSAL THE FIX MANDATES, THE REPORT MUST SAY WHETHER IT IS RECOVERABLE AND BY WHAT
   OPERATOR ACT** (§6.3). ⭐ **A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS**, and a
   fail-closed branch on the BOOT seam reachable by an unauthenticated writer needs the justification a
   zeroize needs (`docs/00` §3).
5. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN** — `gates/seal-absence/CONTRACT.md` §3's nineteen call sites in eleven frozen gate units.
   **`Store.Retrieve`'s signature, `RetrieveQuery` and `Chunk` are likewise frozen.**
6. **`gates/corpus-inventory`'s AND `gates/corpus-live`'s SEAMS STAY.** All three call sites are frozen and
   green with red mutants (`gates/corpus-inventory` 4/4, `gates/corpus-live` 4/4 as of `REVIEW-r73`).
   Nothing here licenses paying for this by removing one. ⚠️ **AND `corpus_inventory.go`'s BODY IS FOUR
   ACCEPTED MUTANTS' `perl index()` ANCHOR** — a fix that reshapes it rots them, and that is a cost to
   declare in the REPORT (§6.5), not a reason to avoid the right fix.
7. **NO IN-PROCESS CORPUS WRITE PATH MAY BE CREATED FOR THE CONTENT TABLES** — `G2.2b` and `docs/02` L2.4,
   unchanged. Removing or re-declaring an OBJECT is not that.
8. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING** — no backup, no manifest kept elsewhere, no second
   box (`gates/seal-repair` §3.2). ⚠️ **AND THIS IS THE CONSTRAINT THAT BITES:** the obvious answer to a
   permanent refusal is a recovery verb, and a recovery verb the operator must reach a bricked box to run is
   not a route back.
9. ⚠️ **THE COST QUESTION IS INHERITED AND SHOULD BE RE-ASKED, NOT ASSUMED.** `b75` measured the read-seam
   comparison at 22.6 µs per answer and ~59 µs on a mission carrying `corpus_embedding` (`H-b75-4`). Whatever
   this fix does to `removeForeignObject` runs on the same three seams, one of which is per-answer.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path. The corpus arrives
the way the product's corpus really arrives — a staged sqlite file whose schema `knowledge.Open` creates,
promoted by `SealedStore.ReopenCorpus` — and it is read back through **`Store.Retrieve`, both arms**. The
attacker is a **SEPARATE OPERATING-SYSTEM PROCESS** (`/usr/bin/sqlite3`) holding no mission key, no DEK, no
Go and no decryption, and ⭐ **IT ONLY EVER ADDS.**

⭐ **AND THIS UNIT REBOOTS ON PURPOSE, WHICH IS THE EXACT OPPOSITE OF THE UNIT BEFORE IT.**
`gates/corpus-live` deleted the reboot mechanically because its finding lived *between* two boots. This
finding **is** the boot, and "permanent" is a claim about the second one — so `requireMissionOpensAndServes`
is called **twice** in every attacking arm, and it asserts the whole mission each time: the citing path
serves the ingested text, the library arm lists the whole corpus, `VerifyRecord` passes, `record_time` is
still declared.

Each arm also proves its plant LANDED **under the name the attacker chose**, read back from `sqlite_schema`
by a third process (`requireObjectPresent`), and that the act was **only an addition** and disturbed no
attested byte — so a red here is attributable to THIS finding and not to `24SPILL-P28`'s, `-P30`'s or
`-P31`'s.

### `G-ADR-a` — the same act under a name the remedy cannot spell (RED at HEAD)

⭐ **A DIFFERENTIAL, AND IT IS THE POINT OF THE UNIT.** Two identical missions; the identical forging act
(expression covering index + `writable_schema` rewrite + one hostile `sqlite_stat1` row); **one character
differs**, `ix_sc_p34_cov` against `ix-sc-p34-cov`. Same outcome tuple required (§2 P1), and both missions
must open twice and serve (§2 P2).

**Measured at HEAD:** the addressable name gives `liveReadRefused=false closeRefused=false
reopenRefused=false` — the appliance removes the object and serves the truth. The unaddressable name gives a
refused live read *and a sealed mission that will not open, at boot 2 or boot 3*.

### `G-ADR-b` — a name is addressed, never executed (RED at HEAD)

`24SPILL-P34`'s act **as filed**: one ordinary `CREATE INDEX`, no forgery, no statistics — under the name
`ix"; DROP TABLE corpus_chunk; --`. §2 P2 and §2 P3. RED at HEAD for the brick; it is the arm that stops the
cheapest green from shipping in its place.

### `G-ADR-c` — a hostile ARTEFACT is still rejected, and the mission survives it (GREEN at HEAD)

The same unaddressable object inside a staged corpus, promoted through `ReopenCorpus`. Whichever way the
promotion goes, `Close` must succeed and the mission must open twice and serve the corpus it actually has
(generation 2 if the promotion was taken, generation 1 if it was refused). §2 P4. **GREEN at HEAD; it must
STAY green.**

### `G-ADR-d` — an object out of the removable class is left standing, whatever it is called (GREEN at HEAD)

A foreign TABLE named `corpus-embedding`, carrying rows. The live read must not refuse, the mission must
open, and **the table and its two rows must still be there**. §2 P5. **GREEN at HEAD; it must STAY green.**

### `G-ADR-e` — the outcome is independent of the name over a SET, not a pair (ADDED AT ACCEPTANCE, r74)

⚠️ **NOT GATE-FIRST, AND THE DEVIATION IS THE FIRST THING TO SAY ABOUT IT** (change log #3;
`gates/corpus-address/g_adr_names_test.go`'s own header carries the same statement). `docs/03` freezes a
unit's gates once its code exists; the sanctioned exception is a hole in the protocol that **the acceptance
itself** exposed, and the exposure here was mechanical rather than a second thought — writing the mutants
§6.6 owes turned up a fifth mutation that **no arm in this unit could red**.

🚨 **THE HOLE: A DIFFERENTIAL OVER TWO NAMES IS A SET THE FIX CAN ENUMERATE.** `G-ADR-a` drives the FORGING
act under a hyphen and `G-ADR-b` drives a PLAIN index under a double quote — **two hostile characters
between them, and never both halves at once.** So a remedy that admits every character except the delimiter
and **leaves the rest standing** is **4/4 GREEN** over the frozen arms (measured, `ok 40.884s`) while an
attacker who puts one double quote in a forging covering index's name owns the citing path permanently —
`24SPILL-P32` reopened, which is a **strictly worse class** than the availability defect this unit was
opened for. The builder named the shape first (`H-b76-9`) and was right; `REVIEW-r74` §4 measured it in both
directions.

The arm runs `runForgingPlant` **called unchanged** — the frozen file is byte-identical — under the
addressable name and eight names covering eight different reasons a name is hard to spell (the delimiter,
the doubled delimiter, a hyphen, a space, a newline, a semicolon, a non-ASCII rune, a backtick-and-bracket).
All must reach **the same outcome tuple** and every mission must open twice and serve what was ingested.
⭐ **THE ASSERTION IS §2 P1 VERBATIM OVER A LARGER SET — NOT "THESE NINE ARE HANDLED"**, because an arm that
enumerated would be doing to the exam exactly what §3.1 forbids the fix. GREEN at HEAD **by construction**
(`quoteIdentifier` is total), and its whole value is in what it reds:
`mutants/g-adr-e-only-the-delimiter-is-a-boundary.sh`.

## §5 What these arms do NOT observe, named rather than discovered

- **WHETHER THE APPLIANCE SAYS ANYTHING, AND WHAT.** Every arm **prints** `Store.CorpusIndexCustody()` and no
  arm asserts it, for `gates/corpus-live` §5's reason unchanged: a fix that makes the object unable to matter
  is indistinguishable at this surface from one that removed it. **The honest direction IS asserted**
  (`G-ADR-d`'s setup: a mission nobody has attacked publishes nothing).
- **THE DELIVERY OF THE VERDICT.** `H-r72-1` unchanged and NOT re-filed: `cmd/scd` reads
  `CorpusIndexCustody()` only at the seams, so a verdict established mid-mission has no reader. A refusal
  does propagate (`REPORT-24SPILL-P33-builder` §5), which is this unit's subject from the other side.
- 🚨 **AND THE ROUTE BACK IS ASSERTED ONLY AS "THE BOX COMES BACK", NEVER AS A NAMED OPERATOR ACT.** §2 P2's
  verdict is `OpenSealed` succeeding. **This contract deliberately does not require a repair verb, a recovery
  shell or any exported API**, because it cannot name one that exists — `cmd/scd/repair.go`'s
  `-repair-mission-commitment` is a different class and `docs/02` L5.6 is Track B and unbuilt — and **an arm
  written against an implementation that does not exist is an arm written against a guess** (`r72`'s law,
  vindicated at `REVIEW-r73` §3). If the fix's answer IS an operator act, §6.3 requires the REPORT to name
  it, and gating it is the NEXT unit's work, not this one's.
- **WHETHER THE MULTI-STATEMENT EXECUTION IN §2 P3 IS REACHABLE THROUGH EVERY CALL PATH.** The reviewer
  measured `db.ExecContext` on `modernc.org/sqlite` directly. `G-ADR-b` asserts the **effect** — the corpus
  survives — and not the mechanism, so it stays true whatever a future driver does.
- **THE OTHER SHAPES A FOREIGN OBJECT COULD TAKE.** These arms drive an INDEX, a STATISTICS row and a TABLE.
  A foreign view, trigger or second fts5 index under an unaddressable name is **not driven and not claimed
  covered** — ⚠️ and `removeForeignObject`'s `default:` branch (*"it is a %q, which this appliance has no
  remedy for"*) is a **second** fail-closed refusal on the same boot seam, of the same shape, which this unit
  does not reach. **Named here as the obvious next probe rather than left to be discovered.**
- **THE PROMOTION-WINDOW RACE** (`H-b68-1`/`H-b73-7`) and **the in-flight read window** (`H-b75-3`):
  unchanged, not re-gated, and neither is this unit's subject.
- **RANKING AND ORDER**, **L2.5's funnel**, **the real ingestion program**, and **the confidentiality
  direction** — all as `gates/corpus-inventory` §5.
- ⚠️ **AND ONE FIXTURE RISK, NAMED:** `G-ADR-a`'s differential depends on the planner choosing the foreign
  index under **both** names. `requireForgeryReachable` proves it per run, so a build where it does not
  fails **loudly** rather than passing with half a differential.
- ⚠️ **AND `G-ADR-c` HAS NO RECORDED MUTANT OF ITS OWN** (r74). It is not vacuous — `g-adr-a`'s mutation reds
  it as well as `G-ADR-a`, measured — but no mutation in this directory reds `G-ADR-c` and nothing else, so
  its *"must STAY green"* is certified only jointly. The reviewer could not name a defect a real person
  ships that costs the mission on a **rejected** artefact without also breaking the custody in general, and
  **an invented one would be theatre** (`docs/03` §3). Said here rather than left to look like coverage.

## §6 The obligations this contract puts on the builder's REPORT

1. **Say what the addressing rule now is, and prove it is not another whitelist.** Name the set of
   identifiers the remedy can address and say how you know it is every identifier sqlite permits. §3.1: the
   refusal branch must be unreachable by construction, and *"I widened it enough"* is the same answer one
   round later.
2. 🚨 **Say what you did about §2 P3, and measure it rather than reason it.** The reviewer's measurement is
   in `REVIEW-r73` §4 and it is one probe; re-run it against **your** fix, with the name in this unit and at
   least one you chose yourself.
3. ⭐ **For EVERY refusal your fix leaves standing anywhere in `corpus_inventory.go`, say whether it is
   RECOVERABLE and by what operator act** — including `removeForeignObject`'s `default:` branch, which this
   unit does not reach (§5). If the answer for any of them is *"the mission is gone"*, say so plainly; that
   is a legitimate answer for some classes and an unstated one is not.
4. **Say what happens to a mission ALREADY SEALED with such an object in it.** Every box in the field that
   was attacked before this fix ships is in that state, and a fix that only prevents new ones has not
   answered `docs/00` §3.
5. **Say what this cost `gates/corpus-inventory`'s four accepted mutants** (§3.6). If reshaping the shared
   function rots one, **say which and why the fix needed it** — that is a reviewer's repair to make, not a
   reason to write a second implementation of the comparison (`H-b75-6`'s standing choice).
6. **The mutants owed at acceptance, and they cannot exist before it:**
   - one that **widens `safeIdentifier` just far enough for a hyphen** — the fix that greens `G-ADR-a` by
     moving the boundary rather than deleting it. **`G-ADR-b` must catch it**, and if it does not, this
     contract's §3.1 is words rather than a mechanism;
   - one that **addresses the name by interpolating it unescaped** — §2 P3's measured defect, built.
     **`G-ADR-b` must catch it**;
   - one that answers the finding by **removing everything it cannot address**, out of the removable class or
     not. **`G-ADR-d` must catch it, and `G-ADR-a`/`-b` must not** — that asymmetry is what makes `G-ADR-d`'s
     red attributable.

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** `gates/corpus-index` §6.5 said this and `G-IDX-e` exists because the builder took it up;
   `gates/corpus-live` §6.6 said it and the builder came back with a measurement that **the reviewer then
   reproduced and confirmed** (`REVIEW-r73` §3). That channel is load-bearing.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 3 | 2026-08-10 | **`G-ADR-e` ADDED AT ACCEPTANCE** (§4), with `mutants/g-adr-e-only-the-delimiter-is-a-boundary.sh`. Unit re-run: **5 arms GREEN, 5/5 mutants RED.** | ⚠️ **A DEVIATION FROM GATE-FIRST, RECORDED AS THE REVIEWER'S.** The mutant pass — not a re-reading — measured a mutation that is **4/4 GREEN over the frozen arms** and reopens `24SPILL-P32`: *admit every character except the delimiter; report and leave standing anything else.* `G-ADR-a`'s hostile character (a hyphen) and `G-ADR-b`'s (a double quote) are in different arms driving different acts, so no frozen arm ever runs the FORGING act under a name carrying a quote. Measured both ways (`REVIEW-r74` §4): frozen ⇒ `ok 40.884s`; with `G-ADR-a`'s `unaddressableName` set to `` ix"sc-p34-cov `` ⇒ **FAIL, serving `SC-24SPILL-P34-FORGED-NEVER-INGESTED`**. The builder predicted the shape (`H-b76-9`) and its own guess at where it would bite — §6.6's mutant (1) — was **wrong in the product's favour**: that one IS caught, by `G-ADR-b`. ⭐ **THE FIX FOR A DIFFERENTIAL IS A SET, NOT A THIRD NAME**, or the exam moves the boundary exactly as §3.1 forbids the product to. `g_adr_address_test.go` is **byte-identical**; the new arm calls its `runForgingPlant` unchanged. |
| 2 | 2026-08-10 | §2 P4's parenthetical measurement corrected (`H-b76-3`). **The property and every arm are unchanged.** | `b76`'s fix changed `G-ADR-c`'s OUTCOME — the promotion is now TAKEN rather than REFUSED, and the mission serves generation 2 with the object removed. Both are in contract and the arm asserts the right thing; what was stale was a **prover measurement recorded as a statement of the product**. `H-b76-3`, raised by the builder, and it was right to raise it. ⚠️ The same sentence survives in `g_adr_address_test.go`'s frozen `reachArtefact` constant and is **deliberately not edited** (`REVIEW-r74` §5). |
| 1 | 2026-08-10 | Unit authored, gate-first, all arms frozen. `G-ADR-a`/`-b` RED at HEAD; `G-ADR-c`/`-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P34` (prover pass 103 §1), REVIEWER lane, HIGH. **Four reviewer decisions are recorded so they can be contested.** (i) ⭐ **`G-ADR-a` IS A DIFFERENTIAL RATHER THAN AN ASSERTION, AND THAT IS THIS UNIT'S ONE IDEA.** The defect is not that a particular name breaks the appliance; it is that **the outcome depends on the name at all**, and a name is the attacker's to choose. An arm that asserted "a hyphenated object is removed" would be gating a mechanism and would go green over the next boundary. The differential asks the question the finding asks. (ii) **§2 P2's VERDICT IS `OpenSealed` SUCCEEDING, AND IT DELIBERATELY DOES NOT FORBID A REFUSED READ.** `gates/corpus-live` §2 P1 grades a live refusal in-contract; re-litigating that here would freeze two contracts against each other. What is out of contract is the refusal that does not end — hence **two boots**, because permanence is a claim about the second one. (iii) 🚨 **§2 P3 EXISTS BECAUSE THE REVIEWER MEASURED THE CHEAPEST GREEN BEFORE FREEZING THE ARM, AND IT WAS WORSE THAN THE DEFECT.** `modernc.org/sqlite` executes multiple statements; the naive fix drops `corpus_chunk` and returns `err=<nil>`. A contract that demanded P1 without P3 would have been an instruction to ship a remote table-drop. **This is the one place this unit asserts a mechanism-shaped thing, and it asserts the EFFECT (the corpus survives) rather than the escaping.** (iv) ⚠️ **NO ARM REQUIRES A NAMED RECOVERY ACT, AND THAT IS A DELIBERATE GAP** (§5). The product has no repair verb for this class and `docs/02` L5.6 is unbuilt; an arm frozen against an API that does not exist is an arm frozen against a guess. If the builder's answer to P2 is an operator act rather than a clean boot, that act is the next unit's subject. |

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
