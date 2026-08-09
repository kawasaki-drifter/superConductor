# TODO — `gates/corpus-inventory` (`24SPILL-P32`, HIGH, builder)

Gated by REVIEW r71 at `4cddeffa`. Four arms RED (`G-INV-a`/`-b`/`-c`/`-d`), `G-INV-e` GREEN and must stay
green. Contract: `gates/corpus-inventory/CONTRACT.md`.

⭐ **A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED.**

---

## 0. The rot perimeter, worked out BEFORE the first edit (b71's law)

Measured from the mutant scripts themselves, not recalled:

| file | what is anchored | what that forbids |
|---|---|---|
| `corpus_index.go` | `g-idx-e-the-repair-is-silent` requires **exactly one** `\t\ts.publishCorpusIndexFinding(finding)`; its perl matches `\tif len(finding.Diverged) > 0 {…}\n\treturn nil\n` | **no second two-tab publication in this file**; **nothing inserted at the tail of `takeCorpusIndexCustody`** |
| `corpus_index.go` | `g-idx-e-the-index-is-rebuilt-unconditionally`'s perl deletes `finding := CorpusIndexFinding{…}` → first `\n\treturn nil\n}\n` | nothing new inside that span |
| `corpus_index.go` | `g-idx-a`/`-b` perl on the `VALUES('integrity-check', 1)` line | do not touch `fts5AgainstContent` |
| `corpus_schema.go` | four `g-sch-*` mutants, incl. a LINE-ORDER check on `takeCorpusSchemaCustody` | **do not touch this file at all** |
| `seal_corpus.go` | `g-cor-b` perl on `checkSealedCorpus`'s if-block; greps requiring `checkSealedRecord`'s and `takeCorpusIndexCustody`'s exact lines | may insert around them, may not rewrite them |
| `sealed_open.go` | `g-br-c`/`g-br-g` count `derr := detachOnFailure()` **== 3** — those are `OpenSealed`'s exits only | **no new exit in `OpenSealed`**; `ReopenCorpus` is free |
| `sealed_open.go` | `g-cor-a`/`-d`, `g-chk-a` grep `st.adoptCorpusMark(promoted)`, `s.sealed.bindCorpusMark(...)` | may insert between `Open(stagePath)` and `corpusExtent` |

**⇒ THE DESIGN THIS CHOOSES:** a NEW FILE `services/knowledge/corpus_inventory.go`; two call sites
(`checkSealedMission`, `ReopenCorpus`); the ONLY edit to an anchored function is two new struct fields on
`CorpusIndexFinding` and one branch in `Operator()`, both outside every perl span.

## 1. What was MEASURED before any code (`zzprobe_test.go`, deleted after)

1. **The honest inventory is 16 objects** and is exactly `CONTRACT.md` §3.8 plus `sqlite_sequence`
   (AUTOINCREMENT creates it at CREATE TABLE time, so it is present in an EMPTY store).
2. **`migrate()` on a private in-memory DB reproduces it byte-for-byte in ~300–450 µs.** That is the
   authority: a product constant EXECUTED, so it cannot drift from the schema it certifies, and it travels
   in the binary and not in the artefact (§3.2).
3. 🚨 **`ANALYZE` on this build creates `sqlite_stat1` AND `sqlite_stat4`.** The gate writes only `stat1`;
   a fix that names only `stat1` closes half the act.
4. **`DROP TABLE sqlite_stat1` and `DROP INDEX <foreign>` both succeed through this driver.**
5. 🚨 **THE REAL INGESTION ARTEFACT CARRIES AN OBJECT THE GO SCHEMA DOES NOT DEFINE.**
   `ingestion/corpus.py` creates `corpus_embedding` + `sqlite_autoindex_corpus_embedding_1`.
   **A fix that REFUSES on any foreign object bricks every real provisioning run.** This is the measured
   answer to §6.4 and it decides the remedy's shape.
6. 🚨 **The real artefact also stores PYTHON's SPELLING of `corpus_chunk` / `corpus_chunk_source`** (4-space
   indent; Go's is tabs), because `IF NOT EXISTS` leaves the first writer's text. **A byte comparison of
   stored DDL bricks every real mission**; the comparison must be whitespace/case-canonical, and a
   canonicalised mismatch on a TABLE must not be a refusal.
7. **The `G-SCH` shapes add tables**: `fts5(text)` leaves `corpus_fts_content`; `content='sc_shadow'` leaves
   `sc_shadow`. If foreign TABLES refused, `gates/corpus-schema`'s mutants would ROT (their arms accept a
   refusal, so the mutant would stop reddening).
8. **No gate fixture anywhere else creates an index, a trigger or statistics on a mission store** — grepped.

## 2. The fix's shape

`takeCorpusInventoryCustody(ctx, seam)`:

1. Build (once per process) the **authority**: name → {type, tbl_name, canonical sql} from a fresh
   in-memory `migrate()`.
2. Read the store's own `sqlite_schema`.
3. An object is **the appliance's** iff the authority names it AND type, tbl_name and canonical sql agree.
   ⚠️ Name alone is not enough: `DROP INDEX record_time; CREATE INDEX record_time ON corpus_chunk(…)` is a
   one-line bypass of a name-only check.
4. **REMEDY, by whether the object can reach the citing path** (the contract's own class, §5):
   - foreign `index`/`trigger` whose `tbl_name` is a table THE APPLIANCE DEFINES → **REMOVE**
     (and, if the authority names that object, RE-CREATE it from the authority's DDL, so `record_time`
     survives a substitution);
   - `sqlite_stat1`…`sqlite_stat4` → **REMOVE** (pure derived statistics; `ANALYZE` is nowhere in this tree);
   - anything else foreign → **REPORTED, not removed**: it cannot change what `Retrieve` returns, it may
     hold data, and `corpus_embedding` proves honest artefacts carry them.
5. **Re-read and verify** every removal took. A removal that did not take is a **REFUSAL** (fail-closed).
6. **PUBLISH** through the existing `CorpusIndexFinding` / `reportCorpusIndex` channel, MERGING rather than
   overwriting (three publication sites can now fire on one pass; `s.indexFinding = &f` would drop P31's).
7. ⚠️ **NO ATTACKER-CHOSEN NAME IN THE OPERATOR'S SENTENCE** (`H-b71-4`): object names are the attacker's
   string and `.run/scd.log` is durable storage outside the seal. Counts, sqlite's own closed kind
   vocabulary, and the APPLIANCE's table names only.

**ORDER: FIRST, before `checkSealedRecord`/`checkSealedCorpus` at the open seam and before `corpusExtent` at
the promotion.** Every check below it reads THROUGH the objects this store declares; a check asked through an
object the appliance did not define is a check somebody else answered. Same argument P31 used for putting the
declaration first.

## 3. Order of work

1. ✅ rot perimeter + measurements (above)
2. `services/knowledge/corpus_inventory.go` — authority, inventory, classification, remedy
3. `corpus_index.go` — two fields + one `Operator()` branch (the only anchored-file function edit)
4. call sites: `seal_corpus.go:checkSealedMission`, `sealed_open.go:ReopenCorpus`
5. `go test -tags gate -count=1 -p 1 ./gates/corpus-inventory/` → 5/5
6. REGRESSION, one serial invocation, `-p 1`: `corpus-schema`, `corpus-index`, `seal-corpus`,
   `seal-checkpoint`, `bounded-read`, `provision-reopen`, `L2.2`, `L2.4`, `seal-absence`, `zeroize-*`
7. `--verify-applies` on every unit whose file this round touched (corpus-index, corpus-schema, seal-corpus,
   bounded-read, provision-reopen, seal-checkpoint, zeroize-plaintext, zeroize-staging) — **commit first**,
   a dirty tree makes those reports lie (`H-r56-6`)
8. measure the boot-path cost (§6.5) and write `REPORT-24SPILL-P32-builder.md`

## HOLES

- **H-b73-1 — `PROMPT-BUILD` §0 vs. a contract clause I am not satisfying in the letter.**
  `CONTRACT.md` §3.1 refuses to admit "a bare report". My fix REMOVES every member of the class the contract
  itself names (§5: *"objects this appliance never defined that can change what `Retrieve` returns"*) and
  REPORTS the objects outside it. The out-of-class residue is therefore report-only, and the measured reason
  is §1.5: refusing on a foreign TABLE bricks every real provisioning run, and dropping one destroys data on
  a misread signal (`docs/00` §3). Argued in `REPORT` §6.2 rather than left silent.
- **H-b73-2 — the operator is told a COUNT and a KIND, never the object's NAME.** That is `H-b71-4`'s law
  applied one unit on, and it is a real loss of actionability. The names are in the sealed store, which the
  operator still has. Recorded because §3.1 says "tell the operator" and this is exactly how much is told.
- **H-b73-3 — `digestChunkTable` is immune to a PARTIAL covering index only.** `CONTRACT.md` §3 says the
  digest's immunity is "an accident of the digest's spelling". A NON-partial covering index over the digest's
  own column list could be chosen for it — in which case the digest would be computed over the forged text
  and DISAGREE with the seal's attestation, i.e. it fails CLOSED. Measured direction, not a defect, but it is
  a reason the inventory custody must run BEFORE the digest and it is written down.
- **H-b73-4 — a foreign object added INSIDE the promotion window** is `H-b68-1`'s race unchanged; §5 already
  scopes it out.

---

## DONE (b73)

`gates/corpus-inventory` 5/5 green at `0c808a56`. Full account in `REPORT-24SPILL-P32-builder.md`.
Zero mutant rot (126 still apply across 10 units); 13 mutants of the three units this fix runs ahead of were
RE-EXECUTED and are all still RED. `gates/D0` ok 304.373s. Cost: **24–27 µs, flat, O(schema)**.

The four holes above are superseded by `REPORT` §6's seven (`H-b73-1` … `H-b73-7`).
