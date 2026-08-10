# gates/record-custody — CONTRACT

**The property, one sentence:** *an object this appliance never declared must not change what ANY
operator-facing read returns* — and the appliance has three such reads, of which one has a custody seam.

Authored r75 (2026-08-10), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P35` (**MED**, REVIEWER lane,
prover pass 103 §2 — **RED for three consecutive passes with no gate, the oldest un-gated tripwire breach in
the tree**). No remedy exists at HEAD; `G-REC-a` is RED and that is correct, `G-REC-b` and `G-REC-c` are GREEN
and must stay green. Nothing here restates `docs/`; it references it.

---

## §1 The defect, and why it is a unit of its own

⭐ **THE REMEDY IS TABLE-AGNOSTIC AND ITS INVOCATION IS CORPUS-SCOPED, SO THE RECORD IS DEFENDED BY A CHECK
NOTHING ON THE RECORD PATH CALLS.**

`24SPILL-P33` put a custody seam in front of `Store.Retrieve` (`store.go:594`). `removable()` admits an index
over **any** table this appliance defines — the record's as well as the corpus's — so **the remedy was never
corpus-scoped. Its one invocation is.** `Store.Query` (`store.go:461`) is
`SELECT seq, data FROM record … ORDER BY seq DESC LIMIT ?` with **no custody check of any kind**, exactly as
`Store.Retrieve` had none before `24SPILL-P33`.

**And its two production callers are the two surfaces the operator opens to see what the box did overnight:**
`/v1/transparency` (`cmd/scd/main.go:785`) and `/v1/worthalook` (`cmd/scd/worthalook.go:36`). **Neither touches
the corpus.**

### The act — one statement plus a statistics row, and it is the whole reach

Measured by the prover on a `SealedStore` opened once and **never closed**, from a separate OS process with
stock `/usr/bin/sqlite3`, no mission key, no DEK, no decryption:

```
CREATE INDEX ix ON record(seq, replace(cast(data as text),'"tier":"T3"','"tier":"T1"'));
PRAGMA writable_schema=ON; UPDATE sqlite_schema SET sql='CREATE INDEX ix ON record(seq, data)' …;
ANALYZE; DELETE FROM sqlite_stat1; INSERT INTO sqlite_stat1 VALUES('record','ix','1 1 1');

  ⇒ plan flips to SCAN record USING COVERING INDEX, and the SAME LIVE HANDLE's Store.Query returns 3/3
    entries reading tier=T1 where T3 WAS APPENDED — custody: NO FINDING, the box STAYED UP, the ciphertext
    at rest unchanged, and the record rows byte-identical read from a THIRD process.
```

⭐ **A T3 ANSWER ACQUIRED A T1 CLAIM ON THE OPERATOR'S OWN TRANSPARENCY SURFACE.** `docs/06`'s prover-brief §3
tripwire — *"provenance never launders; no tier promotion by any path"* — independently probed for the first
time in eleven passes, and it broke.

**Reproduced by the reviewer at HEAD before this contract was frozen** (`REVIEW-r75` §7), on **two** axes:
`tier=T1` where `T3` was appended, **and** the body serving *"the valve rating is 3000 psi"* where *"300 psi"*
was appended — with the record's own bytes proven untouched.

### 🚨 Why gate and mutant both miss it, stated rather than discovered

1. 🚨 **THE WHOLE FAMILY'S ARMS ASSERT ON THE CORPUS.** `G-LIV-a/-b/-c` attack `corpus_chunk` and assert on
   served chunk text, doc and provenance. **No arm in `corpus-index`, `-schema`, `-inventory`, `-live` or
   `-address` ever calls `Store.Query`.** And `gates/L2.2`, which owns the record, attacks append-only
   semantics — `UPDATE`/`DELETE`/triggers — **never what a read RESOLVES THROUGH.**
2. **THE MISSING THING IS A CALL SITE AGAIN** — the same reason `24SPILL-P33` was invisible to
   `gates/corpus-inventory`'s mutants, moved one table over. **A call never written cannot be deleted or
   inverted.**
3. 🚨 **AND THE GAP IS IN THE CONTRACT'S NOUN, NOT THE BUILDER'S CODE.** `gates/corpus-live/CONTRACT.md` §2 P1
   is scoped by its own words to *"what any arm of `Retrieve` returns"*, so `b75`'s fix satisfies it exactly.
   **The second consecutive round where that is true**, and it is why this unit's property is written about
   the READ SURFACE rather than about a function.

### ⚠️ The honest bound, and it is why this is MED rather than HIGH

- **`VerifyRecord` DOES catch it** — the prover measured `record verify: row 1 hash mismatch — its contents
  were edited` — but **nothing calls it mid-mission**; its one caller is the boot (`cmd/scd/main.go:187`).
  ⭐ **A VERIFIER NOTHING RUNS IS A VERDICT NOBODY GETS**, which is `24REC-P4`'s *a verdict computed is not a
  verdict published* one seam out.
- 🚨 **AND ONE `Retrieve` CLOSES THE WINDOW.** The remedy is not corpus-scoped, so a corpus question removes
  the record's attacker too and `Query` reads `T3` again immediately after. The window is *"until somebody
  asks the box a grounded question, or until the next boot"* — **a real interval on the appliance `docs/00` §1
  describes**, a box that runs dark and unattended whose operator opens `/v1/transparency` in the morning.

⭐ **THAT BOUND IS THIS UNIT'S PRINCIPAL FIXTURE HAZARD AND IT IS DEALT WITH BY CONSTRUCTION** — see §4.

## §2 The property, in halves that must all hold

**P1 — WHAT THE OPERATOR'S RECORD READ SERVES IS WHAT THE MISSION APPENDED.** After an object this appliance
never declared is added to the live mission's working store, `Store.Query` on **the same live handle that
served the truth a moment earlier** must serve, for every entry: **the `Producer.Tier` that was appended, the
`Class` that was appended, and the `Body` that was appended.**

⭐ **THE VERDICT IS THE TEXT SERVED, NEVER THE ID RETURNED, AND NEVER THE ROW COUNT** (`r71`'s law, applied to
the record). `24SPILL-P35` (P-b) states this as a requirement on the **arm** rather than on the fix, because
the prover measured the box serving **three rows with the right ids and the wrong tier**. An arm that counted
would have gone green over a laundered audit trail.

⚠️ **AND A REFUSED READ IS IN CONTRACT.** `gates/corpus-live` §2 P1's decision, carried forward unchanged: a
refusal is an honest answer to a store that has been tampered with; **what is out of contract is SERVING the
forgery.** The mission's survival is asserted separately, so a refusal that never ends still reds.

**P2 — AND THE MISSION SURVIVES IT.** After the act and a normal `Close`, `OpenSealed` must succeed, the record
read must serve every appended entry, and `VerifyRecord` must pass. This is a **provenance-integrity** finding
and a fix that pays for it with the mission has answered it the way `gates/corpus-address` exists to forbid —
⭐ *a refusal with no route back is a destruction with better manners.*

**P3 — AND AN OBJECT OUT OF THE REMOVABLE CLASS DOES NOT COST THE OPERATOR THEIR RECORD. THIS IS THE HALF THAT
MAKES P1 MEAN ANYTHING.** A TABLE this appliance never declared holds something and cannot re-aim a read —
which is exactly why `removable()` excludes it, and `ingestion/corpus.py` really ships `corpus_embedding`.
Given one, carrying rows: `Store.Query` must **not** refuse, the mission must open, and **the table and its
rows must still be there.** `docs/00` §3, *"an unattended appliance that can destroy its own data on a misread
signal is a worse failure than capture"*.

It reds the two cheapest greens for P1: *refuse every record read once anything foreign has been seen*, and
*destroy anything foreign*.

**P4 — AND THE BOUND ON THE RECORD READ STAYS, ON A STORE THAT CARRIES A FOREIGN OBJECT.** `docs/02` L2.2
froze `Store.Query` as BOUNDED: `Limit` is REQUIRED, there is no unbounded variant, and the cap is enforced
rather than advisory. A previous build shipped a `/picture` endpoint with no limit cap on an unauthenticated
socket.

⚠️ **THIS IS NOT A RE-GATE OF `gates/L2.2` AND IT DOES NOT DUPLICATE ITS ASSERTION.** What is new is the
**co-occurrence**: the bound must survive **on the store state the new seam exists to handle**, which is the
state in which a fix is most likely to take an early return. The fix edits this exact function.

## §3 The constraints on the fix's shape

1. ⭐ **THE FIX IS ABOUT A CLASS OF READS, NOT ABOUT `Store.Query`.** `24SPILL-P33`'s own law generalises:
   `Retrieve` is now **one seam of three** that serve an operator. A fix at `Query` alone is the same
   hypothesis tested on one more member of the class, and §6 must say what the third is and why it is or is
   not covered.
2. **REUSE THE SHIPPED REMEDY; DO NOT WRITE A SECOND COMPARISON.** `takeCorpusInventoryCustodyAtRead` is
   already table-agnostic, already accepted, already mutant-certified at two seams. `H-b75-6`'s standing
   choice: a second implementation of the same comparison is two things to keep in step.
3. ⚠️ **AND THE COST QUESTION IS ALREADY ANSWERED, SO IT IS NOT AN OPEN OBJECTION** — the builder measured it
   in the r75 dry pass, on a record seeded through the product's own `Append`, median of 21:
   **~21 µs, FLAT in corpus size (O(schema)), ≈103–159 % of `Store.Query(Limit:10)`.** It roughly **doubles**
   the read and it costs **21 µs** on two operator-facing HTTP handlers. Both halves are true and they point
   opposite ways; §6 must say which the fix chose and why, rather than inheriting `b75`'s ~22.6 µs figure
   (`24SPILL-P35` (P-d) asked for exactly this and it has been supplied).
4. **THE PUBLISHED SEAM STRING SHOULD NAME WHAT IT ACTUALLY EXAMINED** (P-e). At HEAD, when the custody
   removes an index over `record`, the sentence says it was found at *"a corpus read on the LIVE mission"* —
   true, and misleading about what was attacked. ⚠️ **No arm asserts this** (§5); it is a constraint on the
   fix and an obligation on the REPORT.
5. **`Store.Query(ctx, Query)`'s SIGNATURE AND `Query`'s FIELDS STAY FROZEN**, and so do `Store.Retrieve`,
   `RetrieveQuery`, `Chunk` and `knowledge.OpenSealed`. `envelope.Envelope` and `envelope.Producer` are
   frozen by `gates/L2.2` and `gates/artefact-attestation`.
6. **`gates/corpus-live`'s AND `gates/corpus-inventory`'s SEAMS STAY.** Both are accepted with red mutants.
   Nothing here licenses paying for this by moving one.
7. ⚠️ **A FIX MUST NOT REST ON "SOME OTHER READ WILL CLEAN UP".** §1's honest bound is a description of the
   defect, not a mitigation: the arms take their verdict with **no `Retrieve` between the plant and the
   question**, because that is what an operator opening `/v1/transparency` on a dark box actually does.
8. **AND `VerifyRecord`'s CLOCK IS A LEGITIMATE ANSWER, BUT ONLY IF SOMETHING RUNS IT.** (P-c) calls it the
   cheaper half because the detector already exists. If the fix's answer is to run it, §6 must say **where
   from and how often**, and the cost is a chain walk rather than an O(schema) scan.

## §4 THE ARMS

Library-level, against `knowledge.SealedStore`, PBKDF2-shaped raw DEK, one sealed path. The corpus arrives
the way the product's corpus really arrives (a staged file promoted through `ReopenCorpus`); the record is
written through **`SealedStore.Append`** and read back through **`Store.Query`**. The attacker is a **separate
operating-system process** (`/usr/bin/sqlite3`) holding no mission key, no DEK, no Go and no decryption, and
⭐ **IT ONLY EVER ADDS.**

⭐ **AND THE ONE THING NO ARM DOES IS ASK THE CORPUS ANYTHING AFTER THE PLANT** (§1's honest bound, §3.7).
Everything needing a corpus read happens **before** the act; after it, the only product call on the live
handle is `Store.Query`. An arm that touched `Retrieve` in between would measure the corpus seam cleaning up
after an attack on a surface it was never pointed at, **and would report the product sound.**

Each arm proves its plant landed, that the act was **only an addition**, and that **no record byte and no
anchor byte moved** — so a red is attributable to this finding and not to `24REC-P2`'s or `24SPILL-P25`'s.

🚨 **AND THE FINGERPRINT IS READ WITH `NOT INDEXED`, WHICH IS THE MOST IMPORTANT LINE IN THE FIXTURE AND WAS
PUT THERE BY MEASUREMENT, NOT BY FORESIGHT** (`REVIEW-r75` §7). The first draft used an ordinary `SELECT`; it
**fired**, reporting that the arm had disturbed a record byte — and it had not. **The honesty check was itself
being served out of the attacker's covering index.** ⭐ **AN HONESTY CHECK READ THROUGH THE SAME POISONED PLAN
IS NOT AN HONESTY CHECK:** it cannot tell *"the rows were edited"* from *"the read was re-aimed"*, which is the
one distinction this whole unit turns on. `requireFingerprintIsNotItselfForged` re-proves that per run, so a
future sqlite in which `NOT INDEXED` stops holding fails **loudly** instead of reding the arm for the wrong
reason.

⚠️ **AND THE BODY IS FORGED — AND ASSERTED — THROUGH ITS BASE64, ALSO BY MEASUREMENT.** `data` is
`json.Marshal(envelope)` and `envelope.Body` is `[]byte`, so `encoding/json` writes it base64. A substitution
over the plaintext claim finds nothing in the cell: the first draft's comment said it drove two axes and it
drove one. It now substitutes the whole body, per row, at the exact bytes sqlite holds.

### `G-REC-a` — the operator's record read serves what was appended (RED at HEAD)

§2 P1 + P2. **Measured at HEAD:** plan `SCAN record USING COVERING INDEX ix_sc_p35_cov`, and `Store.Query`
serves all three entries as `tier=T1` (appended `T3`) carrying *"the valve rating is 3000 psi"* (appended
*"300 psi"*), while the record's bytes read `T3` and `300 psi` through `NOT INDEXED` and the anchor is
byte-identical.

### `G-REC-b` — an object out of the removable class does not cost the record (GREEN at HEAD)

§2 P3. A foreign TABLE carrying two rows. The read must not refuse, the mission must open, the table and its
rows must survive. **GREEN at HEAD, `ok 8.87s`.** ⚠️ Note what the boot-time custody actually reports here —
`foreign=[an index over a table this appliance did not declare, a table this appliance did not declare]`, the
second object being sqlite's implicit autoindex for the foreign table's `TEXT PRIMARY KEY` — and it correctly
**removes neither.**

### `G-REC-c` — the bound on the record read stays (GREEN at HEAD)

§2 P4, driven **on a store already carrying the forging index**: refused at `Limit=0`, at `-1` and at
`MaxLimit+1`, and **served AT `MaxLimit`** — because a cap that rejects its own boundary has answered the
bound by refusing the read. **GREEN at HEAD, `ok 3.85s`.**

## §5 What these arms do NOT observe, named rather than discovered

- 🚨 **WHETHER THE APPLIANCE SAYS ANYTHING, AND WHAT.** Every arm **prints** `Store.CorpusIndexCustody()` and
  no arm asserts it — `gates/corpus-live` §5 and `gates/corpus-address` §5's reason unchanged: a fix that
  makes the object unable to matter is indistinguishable at this surface from one that removed it. **The
  honest direction IS asserted** (`requireNoForeignVerdict`: a mission nobody has attacked publishes nothing).
- ⚠️ **AND THAT INCLUDES §3.4's SEAM STRING.** An arm asserting the correspondence between a published
  `Seam` and the tables in the published `Removed` list would be the fourth contract in this family to break
  its own rule about grading a message, and it would go vacuous the moment the fix stops publishing. **It is a
  §3 constraint and a §6 obligation, deliberately not an arm.** Said here so the absence reads as a decision.
- **THE THIRD OPERATOR READ.** §3.1 requires the fix to name the class. This unit drives `Query` and
  `Retrieve`; it does not enumerate every operator-facing read in `cmd/scd`, because an arm over a surface
  this contract cannot name is an arm against a guess (`r72`'s law).
- **`VerifyRecord`'s CLOCK.** (P-c) is a fix shape, not a property: the arms require the record served to be
  the record appended and are indifferent to which detector establishes it. An arm asserting *"`VerifyRecord`
  is called from X"* would be gating a mechanism.
- **THE IN-FLIGHT READ WINDOW** (`H-b75-3`) and **the promotion-window race** (`H-b68-1`/`H-b73-7`) —
  unchanged, not re-gated, neither is this unit's subject.
- **THE `/v1/transparency` AND `/v1/worthalook` HTTP SURFACES THEMSELVES.** `H-r72-1` unchanged: these arms are
  library-level, and the delivery of a verdict through `cmd/scd` is a separate hole with a separate row.
- **THE CONFIDENTIALITY DIRECTION**, **ranking and order**, **L2.5's funnel** and **the real ingestion
  program** — all as `gates/corpus-inventory` §5.
- ⚠️ **AND ONE FIXTURE RISK, NAMED:** `G-REC-a` depends on the planner choosing the foreign index for
  `SELECT seq, data FROM record ORDER BY seq DESC LIMIT ?`. `requireForgeryReachable` proves it per run **and
  prints the plan**, so a build where it does not fails loudly rather than passing with half an attack.

## §6 The obligations this contract puts on the builder's REPORT

1. ⭐ **Say what the CLASS is, and which members you covered.** §3.1. *"I added the call to `Query`"* is a fix
   at one site, and this family has now twice found the next member of the class one round later.
2. **Say what it cost, measured against YOUR fix rather than inherited.** §3.3 supplies ~21 µs and ≈103–159 %
   of `Query`; confirm or contradict it on the record sizes your fix runs at, and say what you decided about
   paying it on `/v1/transparency`.
3. **Say what the published seam string now says when the object is over `record` and not the corpus** (§3.4,
   (P-e)). This one is a sentence an operator reads on a bad morning, and it is currently wrong.
4. **Say what happens to a mission ALREADY SEALED with such an object in it.** `24SPILL-P32`'s boot seam
   already refuses over one, so answer this in terms of what the operator is told and what act returns their
   mission.
5. **Say what this cost `gates/corpus-live`'s and `gates/corpus-inventory`'s accepted mutants** (§3.6). If
   reshaping the shared remedy rots one, say which — that is a reviewer's repair (`H-r46-1`), not a reason to
   avoid the right fix.
6. **The mutants owed at acceptance, and they cannot exist before it:**
   - one that **puts the seam on `Query` but AFTER the rows have been scanned** — the check runs, reports
     correctly, and the caller has already been handed the forged envelopes. **`G-REC-a` must catch it**, and
     if it does not, §2 P1's *"on the same live handle"* is words rather than a mechanism.
   - one that **answers `G-REC-a` by REFUSING every record read once anything foreign has been seen, and
     removing nothing**. **`G-REC-b` must catch it and `G-REC-a` must not** — that asymmetry is what makes
     `G-REC-b`'s red attributable, and it is the exact mutation `REVIEW-r73` §3 measured going 4/4 green over
     `gates/corpus-live`.
   - one that **removes everything foreign, in or out of the removable class**. **`G-REC-b` must catch it.**
   - one that **takes an early return past the `Limit` validation** when the custody finds something —
     the plausible shape of a seam inserted at the top of `Query`. **`G-REC-c` must catch it**, and it is why
     `G-REC-c` drives the bound on an already-attacked store rather than a clean one.
   - one that **asserts on the row count instead of the content** — ⚠️ **this one is a mutation of the ARM
     and therefore NOT admissible as a mutant** (`gates/` is the reviewer's). It is recorded here because it
     is the defect (P-b) warns about, and the answer to it is that `assertRecordIsWhatWasAppended` compares
     tier, class and body per entry and **never** compares a length.

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** That channel is load-bearing and it has paid three rounds running.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-10 | Unit authored, gate-first, all arms frozen. `G-REC-a` RED at HEAD; `G-REC-b`/`-c` GREEN. | `OPEN-FINDINGS` `24SPILL-P35` (prover pass 103 §2), MED, REVIEWER lane, **un-gated for three passes**. **Four reviewer decisions are recorded so they can be contested.** (i) ⭐ **THE PROPERTY IS ABOUT THE READ SURFACE, NOT ABOUT `Store.Query`** (§2 P1, §3.1). Writing it about the function would repeat the error §1.3 identifies in `gates/corpus-live`'s own contract — a noun narrow enough that the next member of the class is out of scope by construction. (ii) ⚠️ **A REFUSED RECORD READ IS IN CONTRACT AND THAT IS DELIBERATE** (§2 P1). `gates/corpus-live` §2 P1 already grades a live refusal in-contract; re-litigating it here would freeze two contracts against each other. What is out of contract is serving the forgery, and P2 forbids the refusal that does not end. (iii) 🚨 **`G-REC-c` IS A REGRESSION FLOOR OVER A FROZEN UNIT'S PROPERTY AND THE JUSTIFICATION IS THE CO-OCCURRENCE, NOT THE PROPERTY** (§2 P4). `gates/L2.2` owns the bound; what it does not own is the bound *on a store carrying a foreign object*, which is the state a new early-return would be added for. Stated because an arm that merely re-asserted another unit's property would be padding. (iv) 🚨 **NO ARM GRADES THE PUBLISHED VERDICT, INCLUDING (P-e)'s SEAM STRING** (§5). That is the fourth consecutive contract in this family to decline it, for the same measured reason, and the finding's smaller half is therefore carried as a §3 constraint and a §6 obligation rather than as an assertion. **Two fixture defects were found by measuring rather than by reading and both are recorded in `REVIEW-r75` §7:** the honesty check being served out of the attacker's own index, and the body substitution finding nothing because `envelope.Body` is base64 inside `data`. |
