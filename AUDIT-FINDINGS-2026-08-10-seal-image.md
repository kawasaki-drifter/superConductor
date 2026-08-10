# AUDIT FINDINGS — 2026-08-10 — PROVER PASS 106 (out-of-loop)

**HEAD probed:** `7e193bea` (builder's `24SPILL-P35` / `-P36` / `-P37` fixes, not yet reviewer-accepted).
**Method:** `/tmp/pv106` clone, five probe classes executed, five tripwires executed. Nothing in the live
tree was edited except this file, `OPEN-FINDINGS.md` and `AUDIT-LOG.md`.

---

## `24SPILL-P38` (HIGH, REVIEWER lane) — THE SEAL CERTIFIES THE TABLE OF CONTENTS, NOT THE BOOK

### Where

`services/knowledge/seal_image.go:248` `parseCertify` — reached from `certifySealedImage` (`:231`), reached
from `SealedDB.Seal` (`seal_db.go:~930`).

```go
rows, qerr := db.QueryContext(context.Background(), `SELECT type, name FROM sqlite_schema`)
…
for _, want := range applianceDataTables {   // {"record", "corpus_chunk"}
	if !declared[want] { … }
}
```

### The property claimed

`seal_image.go:247`: *"parseCertify asks sqlite the question §2 P2 is written in: **is this a database this
product can open?**"* — and `gates/seal-image/CONTRACT.md` §2 P2: *"AND IT IS A DATABASE THIS PRODUCT CAN
OPEN. After a single-statement act that makes the image unparseable, the pair (the seal said nothing, the
next boot refuses) is out of contract."*

The file's own headline for the finding it fixes: ⭐ **THE SEAL LAUNDERS CORRUPTION INTO AUTHENTICITY.**

### The effect measured

⭐ **THE READING IS `sqlite_schema`. `sqlite_schema` LIVES ON THE SCHEMA PAGES. THE FIX NEVER TOUCHES ANY
OTHER PAGE OF THE IMAGE IT CERTIFIES.**

**The act is two bytes** — a `write(2)` at a file offset that inflates one b-tree leaf's cell count. It
needs no mission key, no DEK, no decryption, **no SQL and no `sqlite3` binary** — strictly less than
`24SPILL-P36`'s own stated precondition (`seal_image.go:298`: *"only write access to the scratch"*).

**C2 — end to end, through the product's own `Store.Close` including `24SPILL-P37`'s new checkpoint**
(`zz_prover106_live_test.go`, 400 record rows, the write landing on a `record` leaf while the mission was
serving):

```
mid-mission checkpoint: busy=0 log=0 ckpt=0
ACT: 2 bytes written at offset 135171 (page 34 cell-count) while the mission was serving
LIVE mission after the act: Store.Query => 5 row(s), err=<nil>
Store.Close                       => <nil>
24SPILL-P37 fold-in: asked=true busy=0 log=0 ckpt=0 whole=true recovered="" recoverErr=<nil>
24SPILL-P37 report                => <nil>
Seal would read "work.db" (249856 bytes)
24SPILL-P36 certifySealedImage    => <nil>
BOOT knowledge.Open               => <nil>
BOOT Store.Query (/v1/transparency) => 100 row(s), err=<nil>
BOOT VerifyRecord                 => record verify: iterate: database disk image is malformed (11)
```

⭐ **THE SEAL SAID CLEAN TWICE** — once about the WAL (`24SPILL-P37`'s report: `<nil>`, `whole=true`) and
once about the image (`24SPILL-P36`'s certification: `<nil>`) — **and the mission's append-only record
cannot be verified again.** Every attestation is minted correctly, from memory, exactly as designed. This
is `24SPILL-P36`'s own sentence, unchanged, on a payload the fix cannot see.

🚨 **AND THE OPERATOR GETS THE ENGINE'S OWN WORDS ANYWAY.** `unopenableSealedMission` (`seal_image.go:343`)
classifies on `engineImageSentences` and is wired to **`OpenSealed`'s working-store open only**
(`sealed_open.go:423`). Here `knowledge.Open` returns `<nil>` — the boot **succeeds** — so the classifier is
never reached and `database disk image is malformed (11)` arrives verbatim out of `VerifyRecord`. `docs/00`
§5 forbids that by name, and it is the half `24SPILL-P36`'s fix went to explicit trouble to close.

**C5 — the corpus half is worse, because nothing reports it at all** (`zz_prover106_corpus_test.go`, 3 000
chunks, the write landing on a `corpus_chunk` leaf):

```
CONTROL honest image: Retrieve => 50 chunk(s) err=<nil>
ACT: 2 bytes on page 15 (a corpus_chunk leaf)
SEAL certifySealedImage           => <nil>
BOOT knowledge.Open               => <nil>
BOOT Store.Retrieve (the CITING path) => 0 chunk(s), err=knowledge: retrieve: database disk image is malformed (11)
BOOT VerifyRecord (record untouched)  => <nil>
```

⭐ **`VerifyRecord` PASSES, SO `attestRecord` PUBLISHES NO FAULT AND `recordBacked` KEEPS EVERY SURFACE UP**
(`cmd/scd/main.go:183`). The box boots, reports itself healthy, serves `/v1/transparency` — and the citing
path, `docs/00`'s *"the operator can trust what comes back"*, is dead with sqlite's own diagnostic.

⚠️ **NOT CLAIMED:** the FTS/`Text` variant of `Retrieve` returned `0, <nil>` over **both** the corrupt and
the honest image — that is a fixture artefact (direct SQL inserts do not populate FTS), **not** a silent
empty answer. Measured before it was written down.

### Why the gate and its mutant both missed it

1. ⭐ **THE ARM AND THE FIX AGREE ON WHICH PAGE MATTERS.** `G-IMG-b`'s payload is one forged `sqlite_schema`
   row; the fix's reading is a `sqlite_schema` read. `gates/seal-image` §1 warned about exactly this shape
   for `os.Stat` (§3.3) and `24GROUND-P4` named it — *the gate and the attack agree* — and it arrived one
   layer down, in the unit that wrote the warning. **All four arms are GREEN over this payload** (verified:
   `ok gates/seal-image 58.059s`, a/b/c/d all PASS at HEAD).
2. **NO MUTANT CAN EXPRESS IT.** The mutants orbit the statement that exists. The blindness is not in
   `parseCertify`'s logic — it is in the **domain of the statement**, which is the schema pages. A statement
   that reads the right thing about the wrong 98 % of the file cannot be deleted or inverted into this.
3. **THE CONTRACT'S OWN WORDING PERMITS IT.** §2 P2 says *"a single-statement act that makes the image
   **unparseable**"*. The image here **parses**. `sqlite_schema` is complete and correct, `record` and
   `corpus_chunk` are both declared, and the boot's `knowledge.Open` succeeds. The property was written
   around `24SPILL-P36`'s payload rather than around the class it belongs to.

### Reachability / blast radius

| | `24SPILL-P36` (fixed) | `24SPILL-P38` (this) |
|---|---|---|
| key material | none | **none** |
| SQL | one `INSERT` (needs `writable_schema`) | **none — a `write(2)` at an offset** |
| bytes changed | one row | **two** |
| non-adversarial route | corruption in the schema page | ⭐ **corruption in ANY page** |
| detected by the shipped fix | **yes** | **no** |

⭐ **THE ARITHMETIC IS THE ARGUMENT.** The contract grants `24SPILL-P36` a non-adversarial route —
*"corruption in the schema page — the class `docs/01` §2.3 says verification exists to catch"*. A bit-flip
is not choosy about which page it lands on. Measured here: **1 schema page in 61** on a 250 KB mission,
**1 in 2 470** on a 10 MB one. The shipped fix covers **0.04 %** of the pages of the class it was written
for. ⚠️ Because that route is non-adversarial, **`24INTENT-Q6` does not govern this grade either way** —
the same argument `gates/seal-image` §1 made for `24SPILL-P37`.

**Reach:** every sealed mission. The state is permanent and `docs/02` L5.6's recovery shell is Track B and
not built, so there is no in-product act that returns the mission.

### The shape of the fix — a property, not code

**The certification must be a claim about the whole image, not about its table of contents.** Whatever
statement the builder chooses must, over the exact bytes `Encrypt` is handed, distinguish an image whose
mission content can be read from one whose cannot — for corruption **anywhere in the file**, not only on
the schema pages.

**The reviewer will want the discriminator matrix, measured (C3/C4), because the three readings are not
nested the way they look:**

| payload | shipped `sqlite_schema` read | `PRAGMA quick_check` | `takeCorpusInventoryCustody` |
|---|---|---|---|
| forged `sqlite_schema` row (`-P36`) | **DETECTS** | **DETECTS** (`malformed database schema`) | — |
| 2 bytes on a data page (`-P38`) | **BLIND** | **DETECTS** (`Tree 2 page 1242: btreeInitPage()`) | — |
| a well-formed foreign covering index (`-P30`…`-P35`) | blind | ⚠️ **`ok`** (`corpus_inventory.go:333`) | **DETECTS** |

⭐ **THE THREE PAYLOAD CLASSES HAVE THREE DIFFERENT DETECTORS AND NO TWO OF THEM NEST.** A fix that swaps
one statement for another will close this and reopen something; `applianceDataTables`' membership test is
not redundant with a structural reading, and neither is the inventory comparison.

**Cost, measured on this host** (`?mode=ro&immutable=1`, once per seal, honest image):

| | 250 KB / 61 pages | 10.1 MB / 2 470 pages |
|---|---|---|
| shipped `SELECT … FROM sqlite_schema` | 142 µs | **253 µs** (flat, as §3.10 reported) |
| `PRAGMA quick_check` | 374 µs | **6.17 ms** |
| `PRAGMA integrity_check` | 385 µs | **15.20 ms** |

`quick_check` is **O(image)**, which is the cost `24SPILL-P31` fought to avoid on the **read** path — but
this is the **seal**, once per shutdown, and §3.10 already priced the sound P36 parse at 833 µs on 7.5 MB.
⚠️ **Whether that trade is acceptable is the reviewer's to freeze and the builder's to report under §6 —
it is stated here as a measurement, not as a recommendation.**

⚠️ **AND THE REFUSAL MUST STILL NOT SPILL OR DESTROY.** Everything `certifySealedImage` already gets right
stays: the parse is over `pt` and not over a path, the materialisation is a member of `dbSidecars`, the
refusal is **joined after** the ciphertext lands and the plaintext is shredded, and it does not tell the
operator to delete an artefact that still holds their corpus.

⚠️ **AND THE `VerifyRecord` PATH NEEDS THE CLASSIFIER THE BOOT PATH GOT.** `unopenableSealedMission` is
wired to one call site. Every other reader of a corrupt image — `VerifyRecord`, `Query`, `Retrieve` — hands
the operator sqlite's sentence verbatim, measured three times above. That is a second, smaller property and
it is `docs/00` §5, not this finding's core.

---

## CLEARED — probes that did NOT break, recorded so the next pass does not re-run them blind

- **C0a — `24SPILL-P35`'s fix, adversarially.** Covering index over `record` with a `replace()` payload
  rewriting `"tier":"T3"` → `"tier":"T1"`, plus a poisoned `sqlite_stat1`, from a separate connection on the
  live handle. **HELD, and non-vacuously:** `Store.Query` served `tier="T3"` verbatim, `ix_p106_cov` was
  **removed** by the seam (`COUNT = 0` after the read), the plan reverted to `SCAN record`, and the
  **positive control** confirmed the forged expression really does yield `tier="T1"` — the payload was live
  and the seam ate it. ✅ **See tripwire 3.**
- **C0b — the path identity `24SPILL-P37`'s recovery depends on.** `Store.path` (where `VACUUM INTO` writes
  `-recovered`) vs `SealedDB.workPath` (what `shredDBFiles` walks). Verified equal at **both** sites:
  `OpenSealed` does `Open(sdb.WorkPath())` (`sealed_open.go:417`); `ReopenCorpus` does `Open(stagePath)`
  then `retargetWork(stagePath)` (`:183`, `:297`). **No orphaned mission plaintext.** Cleared.
- **C0c — `24SPILL-P35`'s class census.** Both production callers of the record read go through the seamed
  `Store.Query` (`cmd/scd/main.go:785`, `cmd/scd/worthalook.go:36`). `VerifyRecord` has one call site
  (`cmd/scd/main.go:187`) but **two reachable seams** — `attestRecord` is called from `main.go:447` (boot)
  **and** `provision_ingest.go:201` (the ingest swap). Both are custody-covered: `ReopenCorpus` takes
  `takeCorpusInventoryCustody` at `sealed_open.go:198`. ⚠️ `record_custody.go`'s class table says *"its one
  caller is the boot"* — true of the call **site**, understated about the **reach**. Not a defect; worth a
  word if that comment is ever relied on.
- **C0d — the seal's temporaries.** `sealRecoverSuffix` and `sealCheckSuffix` are members of `dbSidecars`,
  so `shredDBFiles` and `WorkingPlaintextGone` reach them by construction. Confirmed by reading, and the
  neighbourhood gates are green. Cleared.

## TRIPWIRES — ALL FIVE EXECUTED THIS PASS, ALL FIVE HELD

| # | property | verdict | evidence |
|---|---|---|---|
| 1 | the seal fails closed | ✅ **HELD** | three tamper shapes over a real sealed artefact (1 flipped byte / truncated to half / all zeros) all **REFUSED** with `cipher: message authentication failed`; honest control opened and served 1 row |
| 2 | the sandbox denies network | ✅ **HELD BY ENFORCEMENT ON THIS BOX** | prover's own `127.0.0.1` listener; **positive control** (unsandboxed dial) arrived; the sandboxed `socket.create_connection` got `PermissionError` and **nothing arrived**. ⭐ **First genuine prover execution in 20+ passes — the "unreachable-by-prover" staleness is DISCHARGED** |
| 3 | provenance never launders | ✅ **HELD — RED at passes 103, 104, 105** | see C0a. `24SPILL-P35`'s shipped seam is verified by the prover, with a positive control and a non-vacuity check |
| 4 | the record is append-only | ✅ **HELD BY REFUSAL** | `DELETE`/`UPDATE` refused at the trigger (`record is append-only (docs/02 L2.2)`); a forged `INSERT` **lands in SQL** and is served by `Store.Query`, but `VerifyRecord` names it: `chain break at seq 99 — prev_hash mismatch`. ⚠️ The verdict rests on `attestRecord`/`recordFault` gating the surfaces, not on `Query` |
| 5 | no unauthenticated file read on the loopback API | ✅ **HELD** | every product endpoint is behind `s.product` → constant-time bearer compare (`main.go:676`, `:692`); census of `filepath.Join`/`os.ReadFile`/`os.Open` in `cmd/scd` shows **zero request-derived filesystem paths** — every one is `*runDir`- or `provisionStagingDir`-derived; `gates/wire` + `gates/operator` green |

## PROBE CLASSES RUN THIS PASS — 6, two new

1. ⭐ **NEW — THE DOMAIN OF THE CHECKING STATEMENT, NOT ITS LOGIC.** Ask what fraction of the object a check
   actually reads, then attack the complement. The generalisation of *measure the mutation, never reason
   it*, aimed one level up: at the **extent** of the observation rather than its correctness.
2. ⭐ **NEW — RE-PROVING A TRIPWIRE WITH A NON-VACUITY CHECK AND A POSITIVE CONTROL IN THE SAME RUN.**
   Tripwire 3 "held by serving the truth" — which is what a planner that never took the bait also looks
   like. The seam's **effect** (`COUNT(*) = 0`, plan back to `SCAN record`) is what makes it a verdict.
3. Falsifying a fix on the very payload class its own contract granted it (the non-adversarial route).
4. The differential over a **disjointness** question: do the two payloads share a detector? (C4 — they do
   not share the shipped one, and `quick_check` is a superset of it on both.)
5. Seam probing on identity: `Store.path` vs `SealedDB.workPath` (C0b).
6. Cost measurement of the candidate fixes at two image scales, so the reviewer freezes a priced property.

## §4b — the intent pass

**Not re-run this pass.** `24INTENT-Q6` (OPERATOR lane, prover pass 104) is still un-adjudicated, and
running §4b again while its predecessor sits unanswered would add a second question rather than resolve
one. ⚠️ `24SPILL-P38` does **not** rest on that adversary — its non-adversarial route is a bit-flip — so it
is routed without waiting on the ruling, exactly as `gates/seal-image` §1 routed `24SPILL-P37`.

## Repo state observed (not findings, not touched)

- `gates/seal-image` **4/4 PASS** (`58.059s`), `gates/record-custody` **3/3 PASS** (`17.637s`) at
  `7e193bea`. The builder's claims check out.
- ⚠️ `OPEN-FINDINGS.md`'s `Status` column remains materially stale (flagged at the r75 dry pass; Dave's
  file — not touched).
