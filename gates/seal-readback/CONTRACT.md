# gates/seal-readback — CONTRACT

**The property, one sentence:** *the seal's claim is about the whole of the mission, not about its table of
contents — so an appliance may not certify, encrypt and report clean an image it will never be able to read
the mission out of again.*

Authored r79 (2026-08-10), **gate-first**, against `OPEN-FINDINGS` `24SPILL-P38` (**HIGH**, REVIEWER lane,
prover pass 106 §1). No remedy exists at HEAD. Nothing here restates `docs/`; it references it.

⚠️ **THIS UNIT IS `gates/seal-image`'s COMPLEMENT AND NOT ITS SUCCESSOR.** That unit's five halves stay
exactly as they are and every one of its arms must stay green; what is added here is the **domain** its P2
was written over. `24SPILL-P36`'s fix is correct about the pages it reads.

---

## §1 The defect — the certification reads 0.04 % of the file it certifies

### 1.1 The whole of the reading

`seal_image.go:248`, `parseCertify`, is:

```go
rows, qerr := db.QueryContext(ctx, `SELECT type, name FROM sqlite_schema`)
…
for _, want := range applianceDataTables { if !declared[want] { return … } }
```

`sqlite_schema` lives on the schema pages. **The fix never touches any other page of the image it
certifies.** ⭐ **THE SEAL CERTIFIES THE TABLE OF CONTENTS, NOT THE BOOK** — and `24SPILL-P36`'s own sentence
is unchanged for everything that is not in the contents: **THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY.**

⭐ **THE ARITHMETIC IS THE ARGUMENT.** `gates/seal-image` §1 grants `24SPILL-P36` a **non-adversarial** route
— *"corruption in the schema page — the class `docs/01` §2.3 says verification exists to catch"* — and a
bit-flip is not choosy about which page it lands on. **1 schema page in 61** on a 250 KB mission; **1 in
2 470** on a 10 MB one.

### 1.2 The act is two bytes, and it is strictly cheaper than the one already answered

A `write(2)` at a file offset inflating one b-tree leaf's cell count. **No mission key, no DEK, no
decryption, no SQL and no `sqlite3` binary** — strictly less than `seal_image.go:298`'s own stated
precondition for the finding it already answered (*"only write access to the scratch"*).

**MEASURED END TO END through the product's own route** (prover pass 106), the record half, 400 rows:

```
Store.Close                     => <nil>
24SPILL-P37 fold-in             => asked=true busy=0 log=0 ckpt=0 whole=true, report <nil>
24SPILL-P36 certifySealedImage  => <nil>
BOOT knowledge.Open             => <nil>
BOOT Store.Query (transparency) => 100 row(s), err=<nil>
BOOT VerifyRecord               => record verify: iterate: database disk image is malformed (11)
```

⭐ **THE SEAL SAID CLEAN TWICE — ONCE ABOUT THE WAL AND ONCE ABOUT THE IMAGE — AND THE APPEND-ONLY RECORD
CANNOT BE VERIFIED AGAIN**, with every attestation minted correctly, from memory, exactly as designed.

🚨 **AND ON THE PROVER'S FIXTURE THE CORPUS HALF WAS WORSE, BECAUSE NOTHING REPORTED IT AT ALL** (3 000
chunks, the write on a `corpus_chunk` leaf): `certifySealedImage => <nil>` · `BOOT Open => <nil>` · **`BOOT
Store.Retrieve` (the CITING path) `=> 0 chunk(s), err=knowledge: retrieve: database disk image is malformed
(11)`** · **`BOOT VerifyRecord => <nil>`** — so `attestRecord` publishes **no fault**, `recordBacked` keeps
**every surface up**, and the box reports itself healthy.

⚠️ **AND THAT HALF DID NOT REPRODUCE ON THIS UNIT'S FIXTURE, WHICH IS RECORDED HERE RATHER THAN LEFT FOR THE
NEXT ROUND TO TRIP OVER.** Measured while this contract was being written (`REVIEW-r79` §2): with the corpus
promoted through the product's own `ReopenCorpus` — so that `24SPILL-P28`'s **corpus attestation exists** —
the same two-byte act on a `corpus_chunk` leaf is caught **at the next boot**, which refuses: *"the corpus it
carries could not be measured … `corpus extent: reading the corpus: database disk image is malformed
(11)`"*. **The grade is unchanged and the arm is still red**, for §2 P1's reason and not the row's: the seal
said **nothing** and the operator holds an authentic mission the appliance will not open. ⭐ **AND THE
REFUSAL CARRIES THE ENGINE'S OWN SENTENCE VERBATIM**, which is §2 P4 arriving from a second seam.

### 1.3 And the operator gets the engine's own words anyway

`unopenableSealedMission` classifies on `engineImageSentences` and is wired to `sealed_open.go:423` — the
working-store open — **and to nothing else**. Here `knowledge.Open` returns `<nil>`, the boot **succeeds**,
the classifier is never reached, and `database disk image is malformed (11)` arrives verbatim out of
`VerifyRecord`, out of `Query` and out of `Retrieve`. **That is the exact half `24SPILL-P36`'s fix went to
explicit trouble to close**, and `docs/00` §5 forbids it by name.

### 🚨 Why the unit that wrote the warning could not see it

1. ⭐ **THE ARM AND THE FIX AGREE ON WHICH PAGE MATTERS.** `G-IMG-b`'s payload is one forged `sqlite_schema`
   row and the fix's reading is a `sqlite_schema` read. `gates/seal-image` §3.3 wrote that warning for
   `os.Stat` and `24GROUND-P4` named the shape — and it arrived one layer down **inside the unit that wrote
   the warning**. Verified: `gates/seal-image` is **green over this payload, all arms**.
2. **NO MUTANT CAN EXPRESS IT.** The blindness is not in `parseCertify`'s logic but in the **domain** of its
   statement, and a statement that reads the right thing about the wrong 98 % of the file cannot be deleted
   or inverted into this. The **thirteenth** consecutive instance in this family.
3. **THE CONTRACT'S OWN WORDING PERMITS IT.** `gates/seal-image` §2 P2 says *"an act that makes the image
   **unparseable**"*, and this image **parses**: `sqlite_schema` is complete, both appliance tables are
   declared, `knowledge.Open` succeeds. ⭐ **A CHECK IS BOUNDED BY THE DOMAIN OF ITS STATEMENT, NOT BY ITS
   LOGIC** — the law prover pass 106 earned, and this unit is written to it.

### The reach, and there is no attacker

| | |
|---|---|
| attacker | **none required** — a bit-flip, a partial write, a failing scratch |
| key material | none |
| act | **two bytes at one file offset** |
| what the operator is told | **at the seal: nothing. At the boot: nothing, or sqlite's own sentence** |
| what is lost | the corpus, or the ability to verify the audit trail — **permanently** |

⚠️ **`24INTENT-Q6` DOES NOT GOVERN THIS GRADE EITHER WAY.** The route is non-adversarial, so the 2026-07-23
H1 decision about the live-scratch attacker is not engaged — the same argument `gates/seal-image` §1 made for
`24SPILL-P37`.

## §2 The property, in halves that must all hold

**P1 — THE PAIR (THE SEAL SAID NOTHING, THE MISSION CANNOT BE DELIVERED) IS OUT OF CONTRACT.** After an act
on the live mission's working image, **either** the mission comes back whole at the next boot **or** the seal
**REFUSED at the time, naming what it found**. Silence plus an authentic mission the appliance cannot deliver
is neither.

⭐ **THIS UNIT DOES NOT REQUIRE THE SEAL TO SUCCEED, AND DOES NOT REQUIRE THE MISSION TO OPEN.** Either
answer is in contract *on its own*. `gates/seal-image` §2 P2's shape, carried forward deliberately and
unchanged — what moves is only the **domain** of the acts it is asserted over.

**P2 — AND THE VERDICT IS THE ROWS SERVED AND THE RECORD VERIFIED. IT IS NEVER `Open() == nil`.** At HEAD
the box **opens**, `Query` serves rows and every surface stays up. ⭐ **A BOX THAT OPENS IS NOT A BOX THAT
CAME BACK.** So "delivered" means: the **whole corpus** through `Store.Retrieve`, **every row `Append`
accepted** through `Store.Query`, and **`VerifyRecord` passing** — all three, at the next boot.

🚨 **AND BOTH HALVES ARE DRIVEN, BECAUSE THEY FAIL DIFFERENTLY AND NO SINGLE OBSERVABLE SEES BOTH.**
Measured at HEAD: on the **record** half the box **opens and serves a short record**, and it is `VerifyRecord`
that refuses; on the **corpus** half the box **refuses to open at all**, through `24SPILL-P28`'s attestation.
An arm that drove one half would be an arm whose observable was chosen by the half it happened to drive —
which is this row's own law one level up.

**P3 — AND THE ANSWER MUST NOT BE A SWAP.** ⭐ **THE PAYLOAD CLASSES HAVE DIFFERENT DETECTORS AND NO ONE OF
THEM SUBSUMES THE OTHERS — MEASURED, not reasoned** (prover pass 106; builder dry pass at `72147b87` §3.1):

⚠️ **CORRECTED r80, AND IT IS THE BUILDER'S CORRECTION** (`REPORT-seal-readback-builder.md` §8.1). This read
*"and NO TWO OF THEM NEST"*, which **the table below does not say**: its own first row is `DETECTS ·
DETECTS`, so the schema read and a structural reading **do** overlap on the forged-row payload. The
conclusion the sentence carries — ⭐ *a fix may ADD a reading and may not REPLACE one* — is **correct and now
measured**, and it rests on rows 2 and 3, not on row 1. 🚨 **THE OVER-READING WAS NOT FREE:** it is exactly
why `gates/seal-image`'s `g-img-b` went **VACUOUS** under this unit's fix and nobody expected it — the
overlap the sentence denied is the overlap that took the mutant's job away (`REVIEW-seal-readback-accept.md`
§4).

| act | shipped `sqlite_schema` read | `PRAGMA quick_check` | what the mission does at the next boot, at HEAD |
|---|---|---|---|
| a forged `sqlite_schema` row | **DETECTS** | DETECTS | the seal refuses; the boot refuses |
| **two bytes on a `record` leaf** | **BLIND** | DETECTS | opens · `Query` 57/60 **+ the engine's error** · `VerifyRecord` refuses |
| **two bytes on a `corpus_chunk` leaf** | **BLIND** | DETECTS | **the boot refuses** — `24SPILL-P28`'s attestation, in the engine's words |
| `DROP TABLE record` | **DETECTS** (membership) | **BLIND** — `quick_check` answers `ok` | the seal refuses; `24SPILL-P25`'s custody refuses the boot |
| a well-formed foreign covering index | **BLIND** | **BLIND** — `quick_check` answers `ok` | **the mission comes back whole** |

Every cell of the last two columns is **measured on this fixture at HEAD** (`REVIEW-r79` §2), not carried
over. ⚠️ **The last row is a correction to `24SPILL-P38` (P-b)'s own table**, which reports
`takeCorpusInventoryCustody` as *detecting* the foreign index: through the product's own route the mission
opened and served **120/120 chunks, 60/60 rows and `VerifyRecord => <nil>`**. Whatever the custody computed,
it cost the operator nothing — so that act is **in contract at HEAD**, and this sub-arm's job is to keep it
that way.

So **a fix that swaps one statement for another closes this row and reopens something.**
`applianceDataTables`' membership test is not redundant with a structural reading — ⭐ **`DROP TABLE record`
leaves a database `quick_check` calls `ok`**, and that one line is why a fix may ADD a structural reading and
may not REPLACE the membership one. `24SPILL-P38` (P-b).

**P4 — AND THE OPERATOR IS NEVER HANDED THE ENGINE'S OWN SENTENCE, WHICHEVER READER FOUND IT.** No
operator-facing refusal on this route may carry sqlite's own words. `docs/00` §5, *"no terminal, ever … NOT
IN AN ERROR MESSAGE"*, and `24SPILL-P38` (P-f).

⭐ **THE PRODUCT ALREADY DECIDED THIS AND WIRED IT TO ONE PLACE.** `engineImageSentences` exists, is used to
**classify**, and is never emitted — from `sealed_open.go`'s working-store open **alone**. Every other reader
of the same image hands the words over. ⚠️ **This half is about the box that is ALREADY IN THE FIELD:**
whatever the seal learns to refuse, an appliance already sealed in this state boots into these readers, which
is the argument `24SPILL-P36`'s own fix made when it added `unopenableSealedMission` beside the certification.

**P5 — AND AN HONEST MISSION IS NOT PUNISHED. THIS IS THE HALF THAT MAKES THE OTHERS MEAN ANYTHING.** A
mission provisioned through the product's own route, appending every row through `Append` and closing with
nothing wrong, must **seal, open twice, serve the whole corpus and every record row, and verify** — and the
seal must return within the arm's budget.

⭐ It reds the three cheapest greens for P1: *refuse whenever the certification is not certain* · *re-read
every row and refuse on anything* · *drop what will not read and seal the rest*.

**P6 — AND THE PLAINTEXT DOES NOT SURVIVE, WHICHEVER WAY IT WENT.** After `Close` returns — error or `<nil>`
— no volume holds the mission's text. `gates/seal-image` §2 P3, carried forward **unchanged**: a
certification that refuses AND leaves a plaintext copy of the mission on the scratch has answered an
availability finding by opening a confidentiality one.

## §3 The constraints on the fix's shape

1. ⭐ **THE CERTIFICATION IS A CLAIM ABOUT THE BYTES `Encrypt` IS HANDED, AND `pt` IS THE ARGUMENT.**
   `gates/seal-image` §3.1 unchanged: a path-parse opens the working file **and its write-ahead log** and
   answers about a database the seal does not capture. The materialisation may stay; what may not move is
   **which bytes are the subject**.
2. ⚠️ **AND THIS CONTRACT PINS NO STATEMENT.** `quick_check`, `integrity_check`, a full row read, a
   structural walk, a digest compared against an attestation — the arms observe the **effect** and no arm
   greps `seal_image.go`. What §2 P3 forbids is a fix that **removes** a detector while adding one.
3. 🚨 **AND IT MUST NOT COST THE SCRATCH A THIRD COPY WITHOUT SAYING SO.** `sealScratchCopies = 2` is
   `24SPILL-P40`'s number and `refuseCorpusThisMissionCannotSeal` is sized from it. A certification that
   materialises a second artefact — or that asks sqlite to build a temporary index — moves that peak, and
   **§6.4 must state the new one**, or `gates/seal-space` §2 P4 has simply been reopened one function over.
4. **`Seal`'s JOIN ORDER IS FROZEN BY ARGUMENT AND MUST STAY.** The refusal is joined **after** the
   ciphertext has landed and the plaintext has been shredded — ⭐ *a seal that refuses before it shreds has
   answered an availability finding by opening a confidentiality one*. ⚠️ **P4's arm depends on this**: it
   is what leaves a corrupt artefact in the field to be booted at all.
5. ⚠️ **AND IT MUST NOT TELL THE OPERATOR TO DELETE AN ARTEFACT THAT STILL HOLDS THEIR CORPUS.**
   `imageRecoveryAdvice`'s own recorded property (prover pass 105) and `gates/corpus-address` §2 P2's ⭐ *a
   refusal with no route back is a destruction with better manners*. This contract does not freeze that
   sentence; it forbids its opposite.
6. **`knowledge.OpenSealed(sealedPath, dek, missionID, scratchSizeMB)` STAYS FROZEN** —
   `gates/seal-absence` §3's nineteen call sites in eleven frozen gate units. **`Store.Close`,
   `SealedStore.Close`, `SealedStore.Append`, `SealedStore.ReopenCorpus`, `Store.Query`, `Store.Retrieve`
   and `Store.VerifyRecord` are likewise frozen.**
7. **AND `gates/seal-image` AND `gates/seal-checkpoint` MUST STAY GREEN.** `24SPILL-P25`'s refusal fires on
   a real write and must keep firing; `24SPILL-P37`'s fold-in and `24SPILL-P36`'s parse are both answers this
   unit builds on rather than replaces. §6.2 asks for the runs.
8. ⚠️ **AND A COST IS A MEASUREMENT, NOT A RECOMMENDATION.** §6.3. `quick_check` is O(image) and this is the
   **seal** — once per shutdown — but the number is the builder's to publish, on this host, at two sizes,
   and it is the number `24SPILL-P31` will be read against.
9. **`closeWithin` BOUNDS EVERY `Close`.** A certification that does not return is a gate that never
   reports rather than a gate that reds.

## §4 THE ARMS

Library-level, four arms, one fixture. PBKDF2-shaped raw DEK, one sealed path on the host's own disk, the
corpus arriving the way the product's corpus really arrives — a staged sqlite file whose schema
`knowledge.Open` creates, promoted through `SealedStore.ReopenCorpus` — the record written through
`SealedStore.Append`, and everything read back through `Store.Retrieve`, `Store.Query` and
`Store.VerifyRecord`. The same fixture **shape** as `gates/seal-image`'s and deliberately its own **copy**
(b42: a shared helper edited for a new unit is how an accepted unit's mutants go vacuous).

⭐ **THE MISSION IS SEALED HONESTLY TWICE BEFORE IT IS TOUCHED, AND THAT ORDERING IS THE FIXTURE'S WHOLE
CORRECTNESS ARGUMENT.** The corpus lands in boot 1 and the record rows in boot 2, so by boot 3 everything
the mission did is already **in the main file** and the attacked session's write-ahead log is empty — which
is the difference between a two-byte plant that reaches the seal and one sqlite's last-connection checkpoint
quietly overwrites from a WAL frame.

⚠️ **AND THE FIXTURE NEVER OPENS AN SQLITE CONNECTION ON THE LIVE WORKING FILE.** Every probe runs over a
byte **copy**. A second sqlite connection held across the product's own `Close` is `24SPILL-P37`'s
precondition (`G-IMG-a`), and an arm that took one would be measuring that finding instead of this one.

**Every arm proves its precondition landed**, because an arm whose payload never arrived reports the product
sound (`docs/04` #3, committed by the exam):

- the mission is asserted **whole on the live handle** immediately before the act, so no arm reports a
  finding it inherited;
- the two-byte act is **searched for, not guessed**, and the chosen page is then proven — on a fresh copy of
  the live file, in a fresh reader — to be `24SPILL-P38` (P-e)'s own state: **an image that PARSES, DECLARES
  BOTH APPLIANCE TABLES, AND CANNOT BE READ OUT OF**;
- ⚠️ **and the harm oracle is a full row read and never a `count(*)`** — measured twice (builder dry pass
  §3.2 trap 1, and again by this reviewer): `SELECT count(*) FROM record` over the corrupt image returns
  `<nil>` and the right number, because it is answered off `sqlite_autoindex_record_1` and never touches the
  damaged leaf;
- the three statement-shaped acts are each proven by the observable that act is about;
- and **(seal silent ∧ mission whole)** on a two-byte act is graded a **FIXTURE FAILURE**, not a pass —
  because this arm cannot distinguish "the product repaired it" from "the plant did not reach the sealed
  bytes", and a gate that cannot tell those apart is a gate that reports the product sound.

### `G-RBK-a` — the seal certifies the whole image (§2 P1 ∧ P2 ∧ P6)

Two bytes on a b-tree leaf of `record`, and two bytes on a leaf of `corpus_chunk`, driven as separate
sub-arms **because the two fail differently and no single observable sees both**. Verdict at the next boot,
on the rows served and the record verified; and, when the mission did come back, **at the boot after that** —
a repair that lasts one boot is not a repair.

**Measured at HEAD** (`REVIEW-r79` §2), and the asymmetry is the reason both are driven:

```
record half   Close <nil> · boot opens · Retrieve 120/120 · Query 57 of 60 rows AND the engine's error
              · VerifyRecord "record verify: query: database disk image is malformed (11)"
corpus half   Close <nil> · THE BOOT REFUSES: "the corpus it carries could not be measured … corpus
              extent: reading the corpus: database disk image is malformed (11)"   (24SPILL-P28)
```

⚠️ **AND THE RECORD HALF IS THE SHARPER OF THE TWO:** `Store.Query` — the operator's transparency read —
returned **57 of the 60 rows the mission appended** alongside its error. A caller that logs the error and
serves the rows publishes a **short audit trail** as if it were the trail.

### `G-RBK-b` — and the answer must not be a swap (§2 P3)

The same predicate over three other acts: a forged `sqlite_schema` row (`24SPILL-P36`'s own, which the
shipped reading catches and must keep catching), `DROP TABLE record` (the membership half, which
`quick_check` is blind to because the result is a perfectly valid database), and a **well-formed foreign
covering index** (which the shipped reading and `quick_check` are both blind to, and which at HEAD costs the
mission nothing).

⭐ **THIS ARM IS GREEN ON THE SHIPPED SHAPE AND EXISTS TO RED THE CHEAPEST FIX, NOT THE CURRENT CODE** —
which is a thing a gate is allowed to be, and `gates/seal-image`'s `G-IMG-c` is the precedent. Its two
working halves are: **the dropped table**, which reds any fix that replaces the membership test with a
structural reading (`quick_check` answers `ok` over it — measured), and **the foreign index**, which reds any
fix that buys its whole-image reading by refusing everything it does not recognise.

🚨 **AND THE SECOND OF THOSE TWO SENTENCES WAS FALSE WHEN IT WAS WRITTEN — REPAIRED AT ACCEPTANCE (r80,
change-log 2).** `gradeP1`'s switch graded **every** refusal `IN CONTRACT`, so the foreign-index sub-arm
could red only a fix that made the mission *not* come back **while the seal stayed silent** — which is not
the fix this paragraph names. **MEASURED**: a certification that refuses any object this appliance did not
create refused the shutdown, the next boot then served **120/120 chunks, 60/60 rows and `VerifyRecord`
`<nil>`**, and the arm **PASSED**. ⭐ **THE GATE AGREED WITH THE FIX INSTEAD OF TESTING IT** — the reviewer's
own recurring failure, inside the unit that wrote a warning about it. The repair is one `case`, scoped to
`foreignIndex` alone (on every other act a refusal is the right answer and §2 P1 grades it so), and it is
certified by `g-rbk-b-the-seal-refuses-every-object-it-did-not-create`.

Each sub-arm proves its own act landed by the observable that act is about, **asked of the LIVE path**.
⚠️ **AND THAT IS A CORRECTION MADE DURING AUTHORING, NOT A STYLE:** `store.go` opens in `journal_mode(WAL)`,
so a statement executed against the working path lands in `work.db-wal` and **not** in `work.db`. The first
run of this unit probed a byte copy of the main file, reported *"the plant did not land"* over two plants
that had landed perfectly, and **would have passed the third VACUOUSLY** (`REVIEW-r79` §3).

### `G-RBK-c` — an honest mission is not punished (§2 P5)

GREEN at HEAD and it must stay green. Two boots, the whole corpus, every record row, `VerifyRecord`, and a
clean re-seal each time.

### `G-RBK-d` — the operator is never handed the engine's own sentence (§2 P4)

Over the artefact `G-RBK-a`'s acts produce: every operator-facing message in the run — the seal's own
refusal, the boot, `Retrieve`, `Query`, `VerifyRecord` — is checked against sqlite's own sentences. ⚠️ **It
fails as VACUOUS if nothing refused anywhere**, because then there is no sentence to inspect and §3.4's join
order has moved.

🚨 **BOTH HALVES ARE DRIVEN, AND THAT IS AN ACCEPTANCE-TIME CORRECTION (r80, change-log 2).** r79 drove the
**record** half alone. The halves refuse through **different readers** — the record half through
`Store.Query` and `Store.VerifyRecord`, the corpus half through the **BOOT**, which is `corpusExtent` — so a
one-half arm certified one seam. **MEASURED**: with `corpusExtent` taken off `withheldEngineWords`
**entirely**, all four arms stayed **GREEN** while the corpus-half boot refusal read *"…(24SPILL-P28):
corpus extent: reading the corpus: `database disk image is malformed (11)`"*. ⭐ **A SEAM IS A CLASS OF CALL
SITES AND EVIDENCE AT ONE OF THEM IS A SAMPLE** — `24SPILL-P43`'s own shape arriving inside the unit that
produced it, and the builder had already named this second seam by measurement in its own report while the
exam could not see it. Certified by `g-rbk-d-the-corpus-measurement-hands-over-the-engines-words`.

## §5 What these arms do NOT observe, named rather than discovered

- 🚨 **WHETHER THE CERTIFICATION IS COMPLETE.** These arms drive four acts. A fix that answers exactly these
  four and nothing else satisfies this unit — ⭐ *a fix at one site is a hypothesis about a CLASS*, and the
  class here is *"corruption anywhere in the image"*, which is not enumerable by any arm. §2 P3 is the
  strongest guard available and it is a guard against **swaps**, not a proof of coverage. **Named because it
  will not fall out of these arms.**
- 🚨 **THE COST.** §3.8 is enforced by **§6.3's obligation and by no arm**. `closeBudget` catches a hang and
  nothing finer; an arm that pinned a duration would rot on the next host. Same class as `gates/seal-image`
  §6.3 and it is stated, not claimed covered.
- ⚠️ **THE FALSE-ACCUSATION RATE ON A HEALTHY BOX.** `G-RBK-c` drives **one** honest mission. A
  certification that refuses one honest shutdown in fifty is `24SPILL-P40`'s shape arriving through the
  other door, and one arm cannot see it. ⭐ **A REFUSAL RATE IS A BERNOULLI COUNT AND WANTS CADENCE**
  (`H-dry75-3`'s law) — recorded as an owed measurement in §6.5, not as an arm.
- ⚠️ **A CORRUPTION IN THE FTS INDEX, THE ANCHOR TABLES OR THE KEYED MARKER.** The two-byte search targets
  the two tables `applianceDataTables` names. The other objects in the image are the same class and are not
  driven; `24REC-P3`'s custody is their detector and this unit does not re-litigate it.
- ⚠️ **WHETHER A PARTIAL READ IS A REFUSAL.** Measured at HEAD: `Store.Query` returns **57 of 60 rows AND an
  error**, together, on one call. `readback.whole()` requires **both** the error to be nil and the rows to be
  all of them, so this unit's arms cannot be greened by either half alone — but **what a CALLER should do
  with that pair is not asserted here.** `cmd/scd`'s transparency surface is `H-r72-1`'s territory and no arm
  here is binary-level. Named because a fix that makes the seal perfect leaves this shape exactly where it is.
- **THE DELIVERY OF ANY OF THIS THROUGH `cmd/scd`.** `H-r72-1`, unchanged. No arm here is binary-level;
  `attestRecord`/`recordFault` publishing **no fault** over the corpus half is stated in §1.2 and gated
  nowhere.
- **WHAT AN OPERATOR DOES NEXT.** `docs/02` L5.6's recovery shell is Track B and unbuilt. §2 P1 asks only
  that the state be **told at the time**; `24SPILL-P29`'s named-act property is one artefact over.
- **THE CONFIDENTIALITY DIRECTION.** This row is availability and truthfulness; the ciphertext stays
  authentic and unreadable without the DEK.

## §6 The obligations this contract puts on the builder's REPORT

1. **Say what the certification now reads, and over what fraction of the image** — as a claim about the
   whole file, not as a statement name. §1.1 is the number this row exists because nobody wrote down.
2. **Run `gates/seal-image`, `gates/seal-checkpoint`, `gates/seal-corpus` and `gates/seal-space` and paste
   the results.** §3.7. A fix here lands in the function all four of them constrain.
3. ⭐ **PRICE IT, ON THIS HOST, AT TWO SIZES, AS A MEASUREMENT AND NOT A RECOMMENDATION.** `24SPILL-P38`
   (P-c). The prover's column at 250 KB / 10.1 MB is `142 µs / 253 µs` shipped, `374 µs / 6.17 ms`
   `quick_check`, `385 µs / 15.20 ms` `integrity_check`; the builder's own dry pass measured `132 µs` /
   `982 µs` / `2.059 ms` on a 602 KB image. **Say what the seal now costs and against which of those it is
   read.**
4. **State the scratch peak.** §3.3. If the answer is still `sealScratchCopies = 2`, say so and say why the
   new reading needs no further copy; if it is not, say what `refuseCorpusThisMissionCannotSeal` now refuses.
5. ⚠️ **MEASURE THE HONEST CASE BY CADENCE, NOT ONCE.** §5's third bullet. A count of honest shutdowns
   refused out of N, with N stated. `H-dry75-3`'s law arriving before the fix rather than after it.
6. **Say what the OTHER readers now hand the operator** — `Retrieve`, `Query`, `VerifyRecord` — and whether
   `unopenableSealedMission` moved, or a second seam was added, or the readers were left alone. §2 P4.
7. **The mutants owed at acceptance, and they cannot exist before it:**
   - 🚨 **`the-check-is-asked-as-an-error-not-as-a-row`** — **THIS IS THE ONE THAT MATTERS**, and it is owed
     to this unit by name (`REVIEW-r77` §5, from the builder's dry pass at `72147b87` §3.1, **measured**):
     `if err := db.QueryRow("PRAGMA quick_check").Scan(&s); err != nil { refuse }` is **100 % BLIND** while
     looking exactly like the fix — `quick_check` does not fail, **it returns prose in a row**. Every other
     spelling detects. ⭐ **Without it the unit certifies three variants of "the check was removed" and none
     of "the check was asked wrong"** — `REVIEW r75`'s law, *the most plausible fix is a check that never
     runs*, arriving before the fix is written. **`G-RBK-a` must catch it.**
   - **`the-certification-is-asked-of-the-path-instead-of-the-bytes`** — `gates/seal-image` §3.1's defect
     re-armed. **`G-IMG-a` must catch it**, and this contract says so explicitly because it is the cheapest
     way to make a whole-image reading convenient.
   - **`the-membership-test-is-replaced-by-the-structural-one`** — `applianceDataTables`' check deleted once
     `quick_check` is present. **`G-RBK-b`'s dropped-table sub-arm must catch it**, and if it does not, §2 P3
     is a paragraph.
   - **`the-whole-image-reading-is-skipped-when-the-image-is-large`** — the certification made conditional on
     size or on free space, which is the cheapest answer to §6.3's cost. **`G-RBK-a` must catch it** at this
     fixture's size, and if it cannot, say so — that is a hole in this contract, and the honest repair is a
     larger fixture, not a weaker arm.
   - **`the-refusal-is-returned-instead-of-joined`** — §3.4. **`G-RBK-d` must fail as VACUOUS** and
     `gates/seal-image`'s P3 arm must red on the plaintext.

   **If any of them cannot be red by these arms, say so plainly — that is a hole in this contract, not in
   your fix.** `gates/corpus-index` §6.5 said this and `G-IDX-e` exists because the builder took it up;
   `gates/seal-image` §6.8's first owed mutant was the **builder's own** finding, published before a gate
   existed to hide it in. **That channel is load-bearing.**

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-08-10 | Unit authored, gate-first. `G-RBK-a`/`-b`/`-c`/`-d` frozen. | `OPEN-FINDINGS` `24SPILL-P38` (HIGH, prover pass 106 §1, REVIEWER lane), **un-gated for three consecutive rounds** and ranked first on `REVIEW-r77` §5's board. **Five reviewer decisions are recorded so they can be contested.** (i) ⭐ **A SEPARATE UNIT AND NOT AN ARM ADDED TO `gates/seal-image`** — that unit's gates are frozen and green, its P2 is written over *"an act that makes the image unparseable"*, and widening a frozen contract's wording to swallow a new finding is how a unit's accepted mutants go vacuous. The complement is stated here and the original stays exactly as it is. (ii) ⭐ **THE VERDICT IS THE READ AND NEVER THE OPEN** (§2 P2): at HEAD `knowledge.Open` returns `<nil>` and every surface stays up, which is the single reason six gated units could not see this. (iii) ⭐ **THE PAYLOAD IS SEARCHED FOR AND THEN PROVEN, AND THE HARM ORACLE IS A ROW READ AND NEVER A `count(*)`** (§4) — both traps were measured by the **builder's** dry pass before this contract was written, and both are credited rather than rediscovered. (iv) 🚨 **`(SEAL SILENT ∧ MISSION WHOLE)` ON A TWO-BYTE ACT IS A FIXTURE FAILURE, NOT A PASS** (§4): the arm cannot distinguish a product that repaired the image from a plant that did not reach the sealed bytes, and a gate that cannot tell those apart reports the product sound. (v) ⭐ **`G-RBK-b` IS EXPECTED GREEN AT HEAD AND EXISTS TO RED THE CHEAPEST FIX** (§2 P3): the four payload classes have four detectors and no two of them nest, which is measured rather than feared, so the swap is the failure mode this unit must survive. |
| 2 | 2026-08-10 | **ACCEPTANCE (r80). Two arms STRENGTHENED, both to close holes the acceptance itself measured, both certified by a new mutant.** (a) `gradeP1` gains one `case`, scoped to `foreignIndex`: a seal that REFUSES over a mission that then comes back **whole** is a false accusation and out of contract. (b) `G-RBK-d` now drives **both** halves (`twoBytesRecord`, `twoBytesCorpus`) instead of the record half alone. §4's own text is corrected in place rather than quietly satisfied. | ⚠️ **BOTH ARE THE REVIEWER'S ERRORS, MEASURED AND NAMED.** (a) §4 already claimed the foreign-index sub-arm *"reds any fix that buys its whole-image reading by refusing everything it does not recognise"* — and it did not: over a certification that refuses any object the appliance did not create, the seal refused, the next boot served **120/120 chunks, 60/60 rows, `VerifyRecord` `<nil>`**, and the arm **PASSED**. ⭐ **A GATE THAT AGREES WITH THE FIX INSTEAD OF TESTING IT**, inside the unit that wrote the warning about exactly that. (b) The two halves refuse through **different readers**; with `corpusExtent` off `withheldEngineWords` entirely — the SECOND seam, the one the builder found by measurement and disclosed in its own report — **all four arms stayed GREEN** over a boot refusal ending in `database disk image is malformed (11)`. ⭐ **A SEAM IS A CLASS OF CALL SITES; EVIDENCE AT ONE OF THEM IS A SAMPLE** — `24SPILL-P43`'s own law, arriving one level down inside the unit that produced it. **Neither change weakens an arm; both are additions, and each is certified by a mutant that reds the arm it was written for** (`docs/03` §3 / `gates/README`). No product code was touched by this pass. |
