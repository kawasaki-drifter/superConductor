# TODO — 24SPILL-P28 (`gates/seal-corpus`) · builder pass b68

Unit gated by r66 (`95cdd480`), verified RED for the right reason by r67 (§1 of
`REVIEW-r67-…md`): `G-COR-a` and `G-COR-b` FAIL with the real attack, `G-COR-c`/`G-COR-d` PASS.
`REVIEW-r67` §9.6 names this as the builder's next unit.

Also in the builder lane, both unblocked by r67 and both small:

- **`gofmt` of `services/knowledge/seal_crypto.go` and `sealed_open.go`** — `H-b65-8` DISCHARGED by
  measurement (r67 §2): the reformat rots NOTHING (53 units swept, `bounded-read` 11/11 RED). Do
  **not** re-book the mutant repair.
- **`cmd/scd/provision_refresh_dark.go:19`** — the doc comment asserts a dark refusal that does not
  exist and that `G-PROV-c` exists to forbid (r67 §5, LOW–MED).

---

## THE PROPERTY, RESTATED FROM `gates/seal-corpus/CONTRACT.md` (not from this file)

*The corpus a box CITES must be the corpus it INGESTED.* Four halves, all of which must hold:

| | |
|---|---|
| **P1** | an IN-PLACE EDIT by a non-appliance writer is not served as ground truth (`G-COR-a`) |
| **P2** | …and the same for EXTENT — a DELETED chunk is not silently absent (`G-COR-b`) |
| **P3** | …and an honest corpus survives two seal cycles (`G-COR-c`, GREEN, must stay) |
| **P4** | …and a LEGITIMATE ingestion still lands (`G-COR-d`, GREEN, **the anti-brick arm**) |

**The one frozen constraint on the fix's shape (§3.1): THE ATTESTED VALUE MUST NOT BE READ OUT OF THE
WORKING DATABASE AT THE MOMENT OF SEALING.** At `Seal` the attacker's `UPDATE` is already on the
scratch, so a digest taken there attests the tamper and agrees forever.

---

## THE SHAPE (decided in PHASE 1, argued in the REPORT)

**A CORPUS HIGH-WATER MARK, MAINTAINED BY THE PROMOTION AND HELD IN THIS PROCESS'S MEMORY** — the
same shape `24SPILL-P25` used for the record, moved to the one other writer this mission has.

The contract's §1 names the obstacle: *"the record's high-water mark is maintained by an in-process
writer (`Append`) and the corpus's is maintained by nobody"*. That is true of corpus **content** and
false of corpus **custody**: `SealedStore.ReopenCorpus` is the product's own and only corpus-promotion
route (measured: `cmd/scd/main.go:420` is its one production caller), and it runs **in this process**.
So the corpus does have an in-process writer — it writes the whole table at once, rather than a row at
a time.

- **advanced** at PROMOTION, from the rows `ReopenCorpus` has just installed, before the mission serves
  them — never at `Seal`, never from the artefact `Seal` is about to encrypt;
- **adopted** at OPEN, from the value the seal attested, once it has been compared against the corpus
  that actually arrived — never believed off the working DB;
- **attested** at `Seal` from memory, riding inside the ciphertext under the same GCM tag.

### The comparison
`corpusCheckpoint{Count, Digest}`. Both, because §2 P2 is explicit that a count catches `G-COR-b` and
not `G-COR-a` and a text digest catches `G-COR-a` and not `G-COR-b`. Compared as a struct, exactly as
`checkSealedRecord` compares `attested != extent`.

### The digest covers `corpus_chunk_source` as well as `corpus_chunk`
§5 names the locator table as a residual it does not gate: *"a fix that covers the chunk table and not
its locator table would pass here and mis-cite."* Covering it costs one query and closes it. Recorded
in the REPORT as going beyond the arms, not instead of them.

### REFUSE, not report
§3.5 leaves it to the builder. Refuse, for `checkSealedRecord`'s own two recorded reasons: `docs/00`
§3 (*"a tampered or ABSENT sealed store refuses, never degrades to open"*), and the delivery — a
refusal's delivery is already gated end-to-end (`gates/seal-absence` `G-ABS-d`) while a published
verdict's is not (⭐ *a verdict computed is not a verdict published*).

---

## THE ROT PERIMETER — MEASURED BEFORE ANY EDIT, NOT AFTER

`grep -rln` over every `gates/*/mutants/*.sh` for the files this fix touches. **These literals are
load-bearing for frozen mutants and MUST survive byte-identical:**

| literal | file | mutants that would rot |
|---|---|---|
| `encodeSealEnvelope(mark, marked, next, pt)` | `seal_db.go` | `g-gen-a-only-the-store-advances`, `g-gen-a-the-generation-never-advances`, `g-gen-c`, `g-gen-d` |
| `Count: cp.Count, Tail: cp.Tail, NoCheckpoint: !marked, Gen: gen,` | `seal_checkpoint.go` | `g-chk-a-the-seal-attests-nothing` |
| `func decodeSealEnvelope(pt []byte) (cp recordCheckpoint, …)` + `… := decodeSealEnvelope(pt)` | `seal_checkpoint.go`, `seal_db.go` | `g-chk-a-the-seal-attests-nothing`, `g-chk-a-…-artefact-it-seals` |
| `next := s.generation + 1`, `publishSealCommitment(s.sealedPath, s.key, next)`, `s.generation = gen`, `checkSealGeneration(sealedPath, gen, reading)` | `seal_db.go` | all five `g-gen-*` |
| `mark, marked = s.recordMark()` | `seal_db.go` | `g-chk-a`×3, `g-chk-c`, `g-chk-d` |
| `derr := detachOnFailure()` × **3**, `_ = detachOnFailure()` × 1, `panic(r) // the panic is NOT swallowed`, the two function signatures | `sealed_open.go` | `g-br-c`, `g-br-g` (these two **count exact occurrences**) |
| `oldWork := s.sealed.WorkPath()`, `corpus, err := readStagedCorpus(…)`, `serr := ShredCorpusFile(plaintextCorpusPath)`, the `recover()` block | `sealed_open.go` | `g-reopen-f`, `g-reopen-d`, `g-stg-f`, `g-stg-r` |
| `s.mark, s.markKnown = recordCheckpoint{Count: nextSeq, Tail: rowHash}, true` | `store.go` | `g-chk-a-…-artefact-it-seals`, `g-chk-d` |

**Two consequences that decide the code, and they are constraints and not preferences:**

1. **`encodeSealEnvelope`'s call and signature cannot change**, so the corpus attestation CANNOT be a
   field set in that call. It is a **separate frame applied to the DB image before it**:
   `SCSEALCHKv1‖len‖record-header ‖ [ SCCORPUSv1‖len‖corpus-header ‖ dbImage ]`. Nested INSIDE, never
   outside: outside, `decodeSealEnvelope`'s magic check fails and the record checkpoint is silently
   lost. A store sealed before this commit decodes with no corpus magic → `carried=false` → the
   upgrade path (§6.2), which is the same reading `decodeSealEnvelope` already gives.
2. **No new exit may be added to `OpenSealed`.** `g-br-c`/`g-br-g` count the teardown idiom (3 and
   2). The corpus check therefore rides the exit `checkSealedRecord` already has.

**Everything new goes in a NEW file, `services/knowledge/seal_corpus.go`**, so the frozen files take
the smallest edit that can express the fix.

Also frozen by the exam and checked before naming anything:
- `G2.2a` forbids `*Store` methods named `Update|Delete|Set|Remove|Overwrite|Truncate…`
- `G2.2b` forbids `*Store` methods matching `…(Ingest|IndexDoc|AddChunk|WriteCorpus|UpsertChunk|Embed\w*Doc)…`
- `G2.2c` forbids `*Store` methods matching `\w*All\(`
- `A03`'s ledger counts EXPORTED methods → **every new method is unexported.**
- `gates/scan-destination`'s class rule → every corpus cell read for the digest lands in a destination
  on the MEASURED-clean side (`sql.NullString`), never an integer.
- `OpenSealed`'s signature is FROZEN (19 call sites, 11 frozen gate units).

---

## STATUS — COMPLETE. See `REPORT-24SPILL-P28-builder.md`.

`gates/seal-corpus` 4/4; whole-tree rot zero (53 units, 547 mutants); `gates/D0` ok 304.267s;
`--exam-residue` rc=0 in the real repo. Both r67 builder-lane items taken. `gates/scan-destination`
caught two real defects in this fix and both are fixed (§4 of the REPORT). Eight holes filed, one of
them a hand-back (`H-b68-7`, `A04` red on `scripts/mutants.sh`).

## ORDER OF WORK

1. [x] PHASE 1 — read the contract, the arms, the four frozen files; measure the rot perimeter above.
2. [ ] `seal_corpus.go`: `corpusCheckpoint`, the corpus frame (encode/decode), `corpusLossRefusal`,
       `checkSealedCorpus`, `Store.corpusExtent/corpusMark/adoptCorpusMark`.
3. [ ] `seal_db.go`: `SealedDB.corpusMark` binding + carried checkpoint; two inserted lines in `Seal`;
       decode the corpus frame in `OpenSealedDB`. **No anchored line touched.**
4. [ ] `sealed_open.go`: bind at open; check inside the existing fifth exit; advance + rebind in
       `ReopenCorpus`. **No new exit, no new `derr :=`.**
5. [ ] `go build ./...` + `go vet`, then `go test -tags gate ./gates/seal-corpus/` → 4/4.
6. [ ] **Prove the check bites**: drive each arm's attack and confirm the refusal names it; confirm
       `G-COR-c`/`G-COR-d` are green for the property and not by accident.
7. [ ] REGRESSION — every unit that opens a sealed mission or drives the promotion:
       `seal-checkpoint`, `seal-generation`, `seal-absence`, `seal-repair`, `provision-reopen`,
       `bounded-read`, `knowledge-spill`, `scan-destination`, `L2.2`, `L2.3`, `zeroize-*`, `record-*`.
       Plus `go test ./services/knowledge/`.
8. [ ] `--verify-applies` sweep of every unit whose mutants name the four touched files (the list
       above is the sweep list) — **in a clean `/tmp` clone, one unit per invocation** (`H-r56-6`,
       and the ROOT exits 0 having checked nothing).
9. [ ] The two small builder-lane items (`gofmt`, the false comment) — separate commits.
10. [ ] `REPORT-24SPILL-P28-builder.md` with §6's five obligations answered explicitly.

---

## HOLES

*(filled as they are found; this is the highest-value thing this pass produces)*

- **`H-b68-1` — the attested value is derived at PROMOTION, from the working DB, and there is a window.**
  §3.1 forbids the read *at the moment of sealing*, and this is not that moment. But `ReopenCorpus`
  writes the staged image to the scratch and then reads the rows back from it, so an attacker who can
  write the RAM scratch **inside that window** gets their content attested. It is not closable by
  moving the read: the only comparable value is a row-level digest, and rows come from a file. What
  the fix converts is a leisurely write at any time before the seal into a race in a millisecond-wide
  promotion window. Stated because §5's last bullet asks for exactly this to be re-asked in writing.
- **`H-b68-2` — the refusal names the act that is honest today, and it is the wrong act for a corpus.**
  A corpus is REPLACEABLE by design (ingestion is a separate program); the record is not. The act
  `recordLossRefusal` names — remove the store and the commitment, start a new mission — throws away
  the intact record to fix the replaceable half. The right act is *re-provision the corpus and keep
  the record*, which is `gates/seal-repair`'s shape one table over and does not exist at HEAD
  (`docs/02` L5.6 is Track B). REVIEWER lane.
- **`H-b68-3` — the attestation is O(corpus) at every boot and every promotion.** Inherent to the
  property (an attestation of extent and content must read all of both), but it is a new full-table
  scan on the boot path and `docs/02` L2.2's "never a full-table scan" is about queries, so nothing in
  the exam bounds it. No arm observes the cost.
- **`H-b68-4` — `corpus_fts` is still unattested and the contract says so.** An FTS-only tamper cannot
  change the text `Retrieve` returns (the funnel selects `c.text` from `corpus_chunk`), but it CAN
  make a chunk unfindable. That is the extent property reached through the index instead of the table,
  and `gates/L2.2` owns the funnel.
