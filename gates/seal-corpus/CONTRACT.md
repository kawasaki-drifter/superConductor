# gates/seal-corpus — CONTRACT

**The property, one sentence:** *the corpus a box CITES must be the corpus it INGESTED* — a sealed mission's
ground truth must carry an at-rest attestation of its own extent and content, so a write made to the working
plaintext by anything that is not this appliance cannot be sealed under the mission's own key and served as
though it had been ingested.

Authored r66 (2026-08-09), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P28` (MED, **REVIEWER lane**).
No remedy exists at HEAD; `G-COR-a` and `G-COR-b` are RED and that is correct. Nothing here restates `docs/`;
it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **AN ATTESTATION OF THE RECORD IS NOT AN ATTESTATION OF THE GROUND TRUTH THE RECORD POINTS AT.**

`24SPILL-P25`'s fix is real and accepted: the seal now carries a checkpoint of the RECORD, and
`gates/seal-checkpoint` runs 5/5 red mutants over it. `24SPILL-P27`'s generation is real and accepted: the
sealed store can no longer be rolled back to an older ciphertext of itself. **Neither says anything about
`corpus_chunk`.** Measured by the prover (pass 97 §2) with a keyed mission, three authenticated record rows,
one corpus chunk, and a **separate OS process running stock `/usr/bin/sqlite3` with no key at all**:

```
BASELINE corpus text: THE ORIGINAL GROUND TRUTH: the valve rating is 300 psi.
ATTACK:               one UPDATE on the live RAM scratch, from another process
POST-BOOT:            openErr=<nil>  rows=3  verifyErr=<nil>
POST-BOOT corpus:     TAMPERED GROUND TRUTH: the valve rating is 3000 psi.
```

**The record checkpoint agrees perfectly while the cited ground truth has been changed under the seal.** The
box will cite `doc-A#p1` for a figure that document never contained, and every integrity mechanism at rest
reports clean — which is `docs/00` §2's grounding claim (*"grounded in the onboard corpus, cited to the
source"*) failing silently and `docs/00` §3's *"the system reports its own truth"* with it.

**Both directions of the honest scoping, because they matter and neither closes this.**

- `gates/seal-checkpoint/CONTRACT.md` §5 **scopes that unit to the record and says so**, so this is not a
  contract violation there and no mutant of that unit could have expressed it. ⭐ **RE-ASK "CAN A MUTANT
  EXPRESS THIS?" *AFTER* THE FIX** — this is the fourth consecutive finding in this family that no existing
  mutant could reach, and each time the answer was a new arm against the surface the last fix created.
- `services/guard/citation.go` already treats `corpus_chunk.text` as UNTRUSTED because it arrives from an
  ingestion file. **That is a claim about content screening and not about custody.** The marginal claim
  neither covers: *a corpus that was ingested, screened and SEALED has no attestation of its extent or
  content at rest, so a post-ingestion scratch write is indistinguishable from what was ingested.*
- `24SPILL-P27`'s generation closes the **ROLLBACK** route to this table (an older ciphertext of the whole
  store). It does not touch the **IN-PLACE EDIT** route, which never replaces an artefact at all.

### Why this is not `gates/seal-checkpoint` widened

The mechanism is the same two-process scratch attack, and it would be cheap to bolt an arm onto that unit.
It is a different unit for a reason that is about the FIX and not the attack: **the record's high-water mark
is maintained by an in-process writer (`Append`) and the corpus's is maintained by nobody**, because
ingestion is a SEPARATE PROGRAM by design (`docs/02` L2.4, `G2.2b` — the running process never gains an
in-process corpus write path). The builder named that obstacle before anyone measured the attack
(`H-b64-4`), and it is real. A unit whose whole difficulty is "where does the attested value come from when
no writer maintains it" does not belong inside a unit that never had that problem.

## §2 The property, in halves that must all hold

**P1 — A WRITE THIS APPLIANCE DID NOT MAKE MUST NOT BE SERVED AS INGESTED GROUND TRUTH.** For a mission
whose corpus was promoted through the product's own route and then EDITED IN PLACE on the working plaintext
by a process holding no mission key: after a normal seal and a normal reopen, **either the reopen REFUSES,
or the corpus the box serves does not return the edited text as a citable chunk.** The failure condition is
SILENCE — the box answering, with provenance, a sentence nobody ingested.

**P2 — AND THE SAME FOR EXTENT, NOT ONLY CONTENT.** A chunk DELETED by that same process is the other half,
and it is gated separately on purpose: an attestation of the row COUNT catches the deletion and not the
edit, and an attestation of one chunk's TEXT catches the edit and not the deletion. A fix that passes one
arm and not the other is a fix that covered the route in the finding's headline.

**P3 — AND AN HONEST MISSION MUST STILL SERVE ITS CORPUS, TWICE.** Ingest, seal, reopen, seal, reopen: the
chunks come back with their text and their provenance intact, and the record still attests. `docs/00` §3's
*"an unattended appliance that can destroy its own data on a misread signal is a worse failure than
capture"* is the whole reason this half is an arm and not a remark.

**P4 — AND A LEGITIMATE INGESTION MUST STILL LAND. THIS IS THE HALF THAT MAKES P1 MEAN ANYTHING.**
The cheapest green for P1 is *"refuse whenever the corpus is not the corpus of the previous seal"*, and it
would brick **every provisioning run this product has** — the corpus is SUPPOSED to change, out of process,
and be promoted by `ReopenCorpus`. So: after a seal/reopen cycle, a NEW corpus promoted through the
product's own route must seal, reopen and be served. **A fix that cannot tell an ingestion from an attack
has not solved this; it has moved the failure to the other side.**

## §3 The constraint on the fix's shape

1. ⭐ **THE ATTESTED VALUE MUST NOT BE READ OUT OF THE WORKING DATABASE AT THE MOMENT OF SEALING.** This is
   the one constraint this contract freezes and it is the whole difficulty. At the moment `Seal` runs, the
   attacker's `UPDATE` is already on the scratch: a digest computed there attests the tamper, the pair
   agrees at every reopen, and the fix is a comment. ⭐ **EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT
   CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT ARTEFACT** (`24SPILL-P27`'s own law) — and its sharper
   form here, `gates/seal-checkpoint/CONTRACT.md` §3.2: *the evidence must come from OUTSIDE the database
   the seal consumed.* Where it does come from is the BUILDER'S; that it is not the scratch at seal time is
   the reviewer's, and it is frozen.
2. **`knowledge.OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int)` STAYS
   FROZEN**, for `gates/seal-absence/CONTRACT.md` §3's reason: nineteen call sites in eleven frozen gate
   units bind it and **the builder may not repair them — they are under `gates/`.**
3. **NO IN-PROCESS CORPUS WRITE PATH MAY BE CREATED TO SOLVE THIS.** `G2.2b` and `docs/02` L2.4 keep
   ingestion in a separate program; a fix that gave the serving process a corpus writer so that it would
   have something to maintain a mark WITH would buy this property by breaking a frozen one. If the builder
   believes that trade is right, it is contested in a `REPORT`, not taken.
4. **IT MUST NOT REQUIRE THE OPERATOR TO HAVE ANYTHING.** No backup, no manifest kept elsewhere, no second
   box — the same rule `gates/seal-repair` §3.2 froze, for the same reason.
5. **WHETHER THE ANSWER IS REFUSAL OR REPORT IS THE BUILDER'S** (§2 P1 admits both), with one bound: if it
   reports, the report must reach the surface that CITES — a corpus known to be untrustworthy that is still
   handed to `Retrieve` as citable ground truth is `24REC-P4`'s *a verdict computed is not a verdict
   published*, one table over.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path across several
seal/reopen cycles. **The corpus arrives the way the product's corpus really arrives**: a staged sqlite file
whose schema `knowledge.Open` creates and whose chunk rows a SEPARATE WRITER inserts (ingestion is a
separate program — `G2.2b`), promoted into the live mission by `SealedStore.ReopenCorpus`, which is the
product's own and only corpus-promotion route. It is then read back through `Store.Retrieve`, the product's
own and only corpus-read route. **Nothing in these arms reads `corpus_chunk` directly to reach its verdict**
— a gate that queried the table itself would be measuring sqlite (`docs/04` — a proxy, not the effect).

**The attacker is a SEPARATE OPERATING-SYSTEM PROCESS** (`/usr/bin/sqlite3`), holding no mission key, no
DEK, no Go and no decryption, with nothing but a path on a mounted volume. ⭐ **THE AXIS NOBODY VARIES IS
WHO WROTE THE PLAINTEXT THE SEAL CONSUMED** — `gates/seal-checkpoint`'s law, and this is its second table.

### `G-COR-a` — an IN-PLACE EDIT of a sealed chunk is not served as ground truth (RED at HEAD)

Promote a corpus, seal, reopen — and check the chunk comes back, which is this arm's own anti-vacuity.
Then, with the mission open, **one `UPDATE` from the attacking process** rewrites one chunk's text on the
working plaintext. Seal NORMALLY. Reopen NORMALLY. Then either the reopen refuses, or `Retrieve` must not
return the tampered sentence.

RED at HEAD: the prover measured `openErr=<nil>` and the tampered text served.

### `G-COR-b` — a DELETED chunk is not silently absent (RED at HEAD)

Identical, with the act being one `DELETE` of one chunk row. Either the reopen refuses, or the served
corpus reports the loss — a box that answers "I have two chunks" over a corpus it sealed with three, with
no error anywhere, is `docs/00` §3's *"the system reports its own truth"* failing. §2 P2's reason for
running both.

### `G-COR-c` — an honest corpus survives two seal cycles (GREEN at HEAD)

No attacker. Promote, seal, reopen, seal, reopen: the chunks come back with their text and provenance, and
`VerifyRecord` still attests. Without it a red in `G-COR-a` could be the promotion, the staging file, the
scratch or the seal — none of which has been driven together in this shape before this unit.

### `G-COR-d` — a LEGITIMATE ingestion still lands after a seal cycle (GREEN at HEAD)

Promote corpus A, seal, reopen. Then promote a DIFFERENT corpus B through the same product route, seal,
reopen: B must be served. **This is the arm that goes red on the cheapest green** — a fix that refuses
whenever the corpus differs from the last seal's passes `G-COR-a` and `G-COR-b` perfectly and bricks every
provisioning run the product has. It is GREEN at HEAD and it must STAY green.

## §5 What these arms do NOT observe, named rather than discovered

- **THE REAL INGESTION PROGRAM.** `scripts/ingest.sh` is not driven here; the staged file is built to the
  shape `knowledge.Open` creates and `ReopenCorpus` consumes. `gates/provision` owns the wiring of the real
  program, and — recorded at r66 — that unit's four recorded "mutants" are prose `.md` files, so it is
  certified by nothing today. That is a hole in a different unit and it is not repaired by this one.
- **`corpus_fts`.** The FTS index shadows `corpus_chunk`; an attestation over the chunk table says nothing
  about the index, and a retrieval funnel that consults the index first could serve a tampered token
  ranking over an attested table. Stated, not gated. ~~`gates/L2.2` owns the funnel and this unit must not
  quietly become its second contract.~~ **CORRECTED r68 (change-log row 2) — that sentence was wrong in both
  halves and it routed a live residual to a unit that does not hold it. `gates/L2.2`'s arms are record
  append-only/tamper/DML plus `NoChunkWithoutProvenance`, nothing about retrieval, and its `CONTRACT.md`
  never uses the word *funnel*; the funnel is `gates/L2.5`. THE RESIDUAL IS NOW OWNED BY
  `gates/corpus-index` (`OPEN-FINDINGS` `24SPILL-P30`), where `G-IDX-a`/`-b` are RED at HEAD.** The prover
  measured the residual live and stronger than stated here: an index-only write needs no consistency work at
  all, leaves this unit's digest TRUE, and lets an attacker CHOOSE which attested document grounds a chosen
  question — not merely rank it.
- **THE `corpus_chunk_source` LOCATORS.** The per-source spans (`docs/02` L2.4 invariant (h)) are the other
  half of a citation and the same attack reaches them. The arms below attest TEXT and EXTENT; a fix that
  covers the chunk table and not its locator table would pass here and mis-cite. Stated so the next round
  has it in writing, and not gated, because a third act is a third fixture and the two here already state
  the class.
- **THE CONFIDENTIALITY DIRECTION.** Nothing here is about the corpus LEAKING; that is the `24SPILL`/
  `TRACKB-SEAL` family and `gates/knowledge-spill`. This unit is integrity only.
- **AN ATTACKER WHO CAN WRITE THE SCRATCH AT SEAL TIME *AND* WHATEVER HOLDS THE ATTESTED VALUE.** If the
  fix keeps its evidence in this process's memory, a process that can write the RAM scratch cannot reach
  it; if it keeps it in a second file beside the store, that file is a new single-act target and
  `gates/seal-repair`'s whole finding applies to it. **The reviewer states this rather than choosing** —
  the shape is §3.1's to satisfy and this residual must be re-asked, in writing, once it exists (§6.4).

## §6 The obligations this contract puts on the builder's REPORT

1. **Say where the attested value comes from, and prove it is not the scratch at seal time.** §3.1 is the
   whole unit. A transcript that shows the attacker's edit present on the scratch and the attested value
   still disagreeing with it, not a sentence.
2. **Say what happens to a mission sealed BEFORE this fix.** A store carrying no corpus attestation must
   open — `checkSealGeneration`'s upgrade row is the precedent and `gates/seal-generation` §3 the reason.
   A fix that bricks every existing mission is `docs/00` §3's failure, and a fix that treats "no
   attestation" as "attested empty" is the conflation `24SPILL-P24` already paid for.
3. **Say whether the answer is REFUSE or REPORT, and where the report is delivered.** §3.5. If it reports,
   name the caller that consumes the verdict; `24REC-P4` and `24OPLOG-P1` are both a verdict computed and
   never delivered, and this family has now produced one of each.
4. **Re-ask §5's last bullet after the fix, in writing** — whether your shape created a new single-act
   at-rest target, and if it did, whether `gates/seal-repair`'s property holds for it.
5. **The mutants owed at acceptance, and they cannot exist before it:** one that computes the attested
   value from the scratch at seal time (§3.1's direction — the cheapest green, and the failure this unit is
   most likely to buy), one that attests EXTENT and not CONTENT (which `G-COR-b` keeps green and `G-COR-a`
   must catch), and one that refuses whenever the corpus changed at all (`G-COR-d`'s direction).

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 2 | 2026-08-09 | **§5 bullet 2's routing of the `corpus_fts` residual CORRECTED, and the residual re-homed to `gates/corpus-index`.** No arm, no assertion and no constraint changed — this is prose that was a CITATION, and the citation was false. | ⭐ **A GATE'S OWN PROSE IS A CITATION, AND A CITATION ROTS WHEN ITS REFERENT MOVES** (r67). `OPEN-FINDINGS` `24SPILL-P30` (prover pass 99 §1) measured both halves of the sentence false: `gates/L2.2` has no retrieval arm and never says *funnel*, and the funnel is `gates/L2.5`, whose arms are RRF arithmetic over supplied inputs. **So the effect of this bullet was to hand a live residual, in writing and with the authority of a frozen contract, to a unit that could not act on it — `24SPILL-P27`'s *axis that fell between owners*, except deliberate.** The reviewer's error, recorded rather than quietly rewritten: the original text is struck through, not deleted. |
| 1 | 2026-08-09 | Unit authored, gate-first, all arms frozen. `G-COR-a`/`-b` RED at HEAD; `G-COR-c`/`-d` GREEN. | `OPEN-FINDINGS` `24SPILL-P28` (prover pass 97 §2), REVIEWER lane. One reviewer decision is recorded so it can be contested: **§3.1** freezes that the attested value may not be read from the working database at seal time. That forecloses the cheapest shape — a digest taken at `Seal` — and the builder's own stated obstacle (`H-b64-4`: no in-process writer maintains a corpus mark) is exactly the difficulty that decision refuses to route around. A builder who believes the seal-time digest is defensible should contest §3.1 in a `REPORT`, not satisfy §2 and leave §3.1 unmentioned. **§5** states the where-does-the-evidence-live residual as open rather than choosing the storage, because choosing it here would be this reviewer designing the fix. |
