# PROVER PASS 113 — out-of-loop falsifier, HEAD `5f8778e9`, 2026-08-11

Base for comparison: pass 112 at `0f6827e1`. Delta = REVIEW **r82** (`gates/engine-words-seam` ACCEPTED,
`G-EWS-d` + §2 P7/P8 added at acceptance) + the builder's `H-b82-4` domain probe (`9918f63a`) and its dry
report (`5f8778e9`).

Orientation: `./scripts/mutants.sh --exam-residue` → **rc=0, no output** (measured, not assumed). Live tree
clean. All probes run in a `/tmp/p113` copy; the live tree carries only this file, the `OPEN-FINDINGS` row and
the `AUDIT-LOG` entry.

---

## 1. THE FINDING — `24SPILL-P47`

### 1.1 Where

| | |
|---|---|
| the composition | `services/knowledge/corpus_index.go:342` — `fts5Rebuild`: `fmt.Errorf("rebuilding it from the attested corpus failed: %w", err)` |
| the three seams that carry it | `seal_corpus.go:412` `corpusIndexSeamOpen` — **THE BOOT OF A SEALED MISSION** · `sealed_open.go:263` `corpusIndexSeamPromotion` — `ReopenCorpus` · `corpus_live.go:100` `corpusIndexSeamRead` |
| the seam that is not there | `withheldEngineWords` has **eight** call sites (`record_chain.go:102/691`, `store.go:178/425/572/701`, `seal_corpus.go:269/272`) and **not one of them is in `sealed_open.go`**. `knowledge.OpenSealed` and `*SealedStore.ReopenCorpus` return unseamed. |
| the guard that does not reach | `seal_image.go:556` `unopenableSealedMission` classifies the failure to **OPEN** the working store. `engine_words.go`'s own header states why that is not enough: *"over 24SPILL-P38's payload the box OPENS, so that one call site is never reached"*. `takeCorpusIndexCustody` runs **after** the open succeeds. |

### 1.2 The property claimed

`services/knowledge/engine_words.go`, its own headline: **"THE OPERATOR NEVER READS A DATABASE ENGINE'S
DIAGNOSTICS."** `docs/00` §5 verbatim: *"no terminal, ever. Not in the recovery UI, **not in an error
message**, not as a stack trace leaking through a failure path."*

### 1.3 The effect MEASURED

**ARM D — the boot.** One fresh sealed mission per page. Honest FTS corpus promoted through the product's own
`ReopenCorpus`; the two-byte `24SPILL-P38` act planted on the **live** scratch working file; `Close()` (the
seal captures it and is written whichever way it went, `24SPILL-P36`/`-P37`); then `knowledge.OpenSealed`
again — the boot every field box takes on every start.

```
D CONTROL (no plant): Close=<nil>  boot=<nil>
D: 14 damageable leaf page(s) in the LIVE working image of a promoted FTS corpus.
  page 9    REFUSED  ⚠️ BOOT LEAKS "database disk image is malformed"
  page 11   REFUSED  ⚠️ BOOT LEAKS "database disk image is malformed"
  page 15..26  REFUSED  (12 pages, no engine sentence — correctly withheld)
D RESULT: 2 of 14 damaged pages made the BOOT hand the operator the engine's own sentence.
```

The whole sentence, as the operator receives it:

```
knowledge: sealed store "/var/folders/64/…/store.db": knowledge: the search index "corpus_fts" that the
citing path resolves through does not agree with the attested corpus it indexes, and rebuilding it from the
attested corpus failed: database disk image is malformed (11) (24SPILL-P30). This box cannot ground an
answer in a corpus it cannot find, and an index that decides WHICH attested document answers is part of the
mission's ground truth
```

sqlite's own sentence, sqlite's own result code, **and an absolute host filesystem path**.

**ARM C — the promotion (the front door `RULING-H1-SCOPE` (a) names).** The same act on the **staging
artefact** — the operator-supplied corpus on durable storage, where `cmd/scd/provision_ingest.go` promotes
from — driven through `ReopenCorpus`, over the whole damage class, one fresh sealed mission per page:

```
C CONTROL (undamaged): promote=<nil>  retrieve=<nil> chunks=10  Close=<nil>
C RESULT: 0 of 14 damaged staging artefacts were ACCEPTED by the promotion.
  page 9, page 11 — the PROMOTION's own refusal carries "database disk image is malformed"
```

⭐ **The promotion is fail-closed over the whole class — that half is CLEARED (§3).** What it is not is
silent: the refusal it hands back speaks for the engine.

**AND THE GATE IS GREEN OVER ALL OF IT.** `go test -tags gate ./gates/engine-words-seam/` → `ok 6.342s` at
HEAD with every leak above live.

### 1.4 Why the gate and its mutants both miss it — TWO reasons, and the second is new

**(i) By name.** `gates/engine-words-seam/CONTRACT.md` §5, first bullet: *"P3 censuses `*knowledge.Store`'s
exported methods. It does not census `*SealedStore`, `knowledge.Open`/`OpenSealed`'s own returns beyond the
one call each arm makes…"* — a recorded, honest exclusion. This is the half already queued as `H-b82-4`.

**(ii) ⭐ THE DAMAGE CLASS IS A PROPERTY OF THE FIXTURE'S SCHEMA, AND A PAGE SWEEP IS ONLY AS WIDE AS THE
TABLES THE FIXTURE HAS.** This is the half nothing in the loop can currently see, and it is a defect in the
*evidence the queue is relying on*, not only in the gate.

`G-EWS-d` was added at acceptance precisely to make the damage site a **class** — §2 P7: *"a property
quantified over a product of two sets needs both to be classes"*. `damageablePages` enumerates *"EVERY leaf
table b-tree page of an image whose cell count the two-byte act can inflate"*, and its own comment insists it
is *"A PROPERTY OF THE IMAGE AND NEVER OF THE PRODUCT"*. Both true. **But a page only exists because a table
put it there** — so the enumeration is a class over the image and a **sample over the schema**, and nothing
in the arm can tell the difference, because a fixture with no search index has no fts5 pages to *be*
enumerated. The arm reports *"24 damageable pages driven, none leaked"* and is honest and wrong.

**MEASURED, NOT ARGUED, ON BOTH PARTIES' OWN EVIDENCE:**

- `gates/engine-words-seam`'s fixture damages **the record**. `G-EWS-d` reports 24 pages; none of them is an
  fts5 page, so `takeCorpusIndexCustody`'s repair path cannot fire and `corpus_index.go:342` is unreachable
  from every arm in the unit.
- The builder's **own domain census for `H-b82-4`** — `services/knowledge/zz_p43_sealed_class_probe_test.go`
  at `9918f63a`, the measurement REVIEW-r82 §6 ranks first and which the reviewer queue is scoped by —
  contains **ZERO occurrences of `corpus_chunk` and ZERO of `corpus_fts`** (counted). It is a record-only
  mission. It swept 28 pages × every exported entry point, fresh sealed boot per page, and concluded the leak
  set is **EXACTLY `{ReopenCorpus}`** with the boot clean on all 28. **Arm D above boots the same product on
  the same act and the boot leaks** — the difference is not the axis they swept, it is the *tables their
  mission had*.

⭐ So the queue's picture of `H-b82-4` is understated in a way its own sweep could not reveal: `H-b82-4` is
recorded as *"ONE call site"*. **It is at least two**, and the second — `OpenSealed` — has the wider reach.

### 1.5 Reachability and blast radius

- **No adversary, no mission key, no DEK, no live box.** `RULING-H1-SCOPE-2026-08-10` (b), verbatim: *"full
  disk, bit rot, partial write"*. The act is two bytes at one file offset.
- **The boot is the widest operator surface in the product** — every start of every sealed mission. On a box
  with no terminal, `cmd/scd`'s boot log is the operator's only channel.
- **The promotion half is scope (a) BY NAME** — *"the POISONED PROVISIONING ARTEFACT promoted through the
  front door (`ReopenCorpus`)"*.
- **What it does NOT cost.** Nothing is destroyed and nothing is laundered. The mission is refused
  fail-closed both ways, and the *seal's own* refusal at `Close` is clean — it is this appliance's sentence
  with no engine words in it (§3 C4). `24SPILL-P38`'s fix works. This is a `docs/00` §5 truthfulness breach
  on the operator's worst morning, graded the way `24SPILL-P43` and `-P46` were.

### 1.6 The shape of the fix — a property, never code

1. **The seam's class is not `*Store`'s exported method set. It is every operator-facing exit of the
   package**, and the two the field actually goes through — `knowledge.OpenSealed` and
   `*SealedStore.ReopenCorpus` — are on neither the seam nor any census.
2. ⚠️ **AND THE GATE THAT GRADES IT NEEDS A FIXTURE WITH A CORPUS *AND* A SEARCH INDEX.** This is the
   binding constraint and it is the finding's own law: an arm that sweeps *"every damageable page"* of a
   record-only mission reports the class and measures a sample of it. The fixture's schema is a quantified
   axis in its own right, alongside the entry points (P3) and the pages (P7).
3. ⚠️ **`engineImageSentences` MUST NOT SIMPLY GROW** — `gates/engine-words-seam` §3.1 forbids forking it and
   the sentence here is already **on** the list. This is the **CALL-SITE** axis, not `24SPILL-P46`'s sentence
   axis. The two findings are complements and neither subsumes the other.
4. ⚠️ **The absolute host path is a second leak in the same string** and `24SPILL-P46` (C) already names that
   exit as observed by no arm in this family. Whoever gates one should decide about the other rather than
   inherit it.

---

## 2. THE PROBE CLASSES RUN THIS PASS

1. ⭐ **VARY THE FIXTURE'S SCHEMA, NOT THE PAGE.** Pass 110 swept damage *sites*; pass 112 swept the damage
   *act*; r82 made the site a class. This pass swept the **table set that manufactures the sites**. *The
   generalisation to run next: every sweep in this tree that enumerates a page/row/object class out of a
   fixture, and calls the enumeration the class.*
2. **THE WAY IN vs THE WAY OUT.** Where a certification exists on one direction of a boundary, ask whether
   the other direction has it (`certifyImageReadsOut` at the seal; nothing at the promotion → arm C).
3. **THE EARLY RETURN ABOVE A FIX MADE FOR EXACTLY THAT SHAPE** (arm B).
4. **DRIVE THE PRODUCT'S OWN SEALED ROUTE END TO END** — promote, plant live, seal, **re-boot** — rather than
   calling a method on a fixture (arms C/D).
5. The tripwires (§4).

⚠️ **ON MY OWN COVERAGE.** Two of my oracles started **vacuous** and both were caught by arm A's control
before anything was concluded: (a) the canary scanned only `work.db`, which is 4096 bytes under
`journal_mode(WAL)` — the mission was in `work.db-wal`; (b) the canary was in `envelope.Body`, which the
`data` column carries **base64**, so a raw-string scan of the image could not see it. Moved to the `ID`
column and re-verified live (`CANARY IN CLEAR=true [work.db-wal]` before close, `false` after). **Third
consecutive pass** an oracle of mine has started vacuous. The standing correction from pass 112 — *read the
schema before writing the act* — is necessary and was not sufficient; the missing rule is **prove the oracle
FIRES on the honest fixture before trusting it on the damaged one**, which is the control arm's real job.

---

## 3. CLEARED — recorded so the next prover does not re-run them blind

- **C1 — `SealedStore.Close`'s early return on `Store.Close()` (`sealed_open.go:543`) is NOT reachable via a
  full scratch.** The one line above the comment documenting that exact defect being fixed for `Seal()`. Real
  64 MB `ram://` volume filled to ENOSPC (62 MB written, then `no space left on device`): `Store.Close`
  returned nil — `foldWalIntoImage`'s failure is routed through `setImageFoldIn` and not returned, exactly as
  `store.go`'s comment says — so `Seal()` and `detachScratch()` both ran, **volume gone, plaintext gone,
  sealed artefact written (8436 B)**. Control: honest close, volume gone. The `24SPILL-P37` routing holds.
  ⚠️ The early return is still *structurally* the shape `24SPILL-P36` was filed for; I could not reach it
  with no adversary and I am recording that as **not reproduced**, not as **safe**.
- **C2 — the promotion is fail-closed over the whole staging damage class.** 0 of 14 damaged staging
  artefacts promoted; the served mission was never replaced. `takeCorpusInventoryCustody` + `corpusExtent` +
  the fts5 agreement check catch all 14.
- **C3 — `certifyImageReadsOut` is not emitted.** `seal_image.go:434` counts `PRAGMA quick_check`'s prose
  rows and reports the count; the prose itself reaches no operator surface. The comment asserting it is true.
- **C4 — the shutdown seal's own refusal carries no engine words.** Arm D's `Close` on a damaged image
  returns `imageDoesNotReadOut` — *"1 of the checks this appliance makes over the whole file came back
  wrong"* — in this appliance's voice, with a recovery statement. `24SPILL-P38`'s fix works and says so
  honestly.
- **C5 — a fourth site for `24SPILL-P46`, not a new row.** Arm B's `SealedStore.Close` under ENOSPC returns
  `database or disk is full (13)` **plus two absolute host paths**, delivered by
  `cmd/scd/shutdown.go:51`'s `log.Printf` to the operator's only channel. Same sentence-axis defect P46
  already carries; recorded here so P46's site list is widened rather than a duplicate filed.

---

## 4. TRIPWIRES

**NOT RE-EXECUTED THIS PASS, and said plainly rather than implied.** All five were executed live and held at
pass 112 (`0f6827e1`, one round ago): T1 seal fails closed (5/5 tamper shapes refused), T2 sandbox denies
network on real Seatbelt with an arriving unsandboxed control, T3 no tier promotion, T4 record append-only
(5/5 UPDATE/DELETE refused at the trigger, INSERT half driven to completion), T5 no unauthenticated read on
the loopback API (56 requests, 13/14 routes 401, 7 traversal shapes → `[]`/404).

The delta since is three commits, none of which touches the seal, the sandbox, the router, the record's
triggers or the API surface. **T1 is additionally corroborated by this pass's own arms:** every one of the 14
missions in arm D sealed and re-opened under `OpenSealed`, and the damaged ones were **refused, never
degraded to open** — 14/14 fail-closed, with the honest control booting cleanly. The other four are
**unexecuted-this-pass**, last genuinely proven at pass 112.

---

## 5. WHAT I DID NOT OPEN

- **§4b (the intent pass) was not re-run.** `RULING-H1-SCOPE` is four commits old and the loop has not yet
  worked through the partition it created; a fifth operator question before then is noise. I did re-read
  `docs/00` §5 **from the file** before grading, and it read as I had it — no drift in myself to report.
- **`corpusIndexSeamRead`** (`corpus_live.go:100`, the live corpus read) is the third seam carrying
  `corpus_index.go:342` and I drove only two of the three. It returns through `*Store`, which **is** on the
  seam at `store.go:701`, so I expect it withheld — **expected, not measured**, and named rather than
  implied.
- The **pair problem** (`Query` returning rows *and* an error) and `Store.Query`'s non-engine
  `encoding/base64` leak remain where `gates/seal-readback` §5 and `gates/engine-words-seam` §5 left them.
