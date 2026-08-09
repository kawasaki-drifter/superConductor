# REPORT — `24SPILL-P32` / `gates/corpus-inventory`

**Builder round b73.** Started at `4cddeffa` (REVIEW r71). Unit: `gates/corpus-inventory`, gated first,
`24SPILL-P32` HIGH — the row that is **forgery rather than selection**.

⭐ **A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED.**

---

## §1 What was built

One new file, `services/knowledge/corpus_inventory.go`, and three small edits:

| file | change |
|---|---|
| `services/knowledge/corpus_inventory.go` | **NEW.** The authority, the inventory read, the classification, the remedy, the verification and the operator's sentence. |
| `services/knowledge/corpus_index.go` | two fields on `CorpusIndexFinding` (`Foreign`, `Removed`) + one branch in `Operator()`. **No function body touched.** |
| `services/knowledge/seal_corpus.go` | `checkSealedMission` calls the inventory custody FIRST. |
| `services/knowledge/sealed_open.go` | `ReopenCorpus` calls it before `corpusExtent`. |

**No new consumer was needed in `cmd/scd`.** The finding rides `CorpusIndexFinding` and the existing
`reportCorpusIndex` publishes it at both seams where a store becomes the served store — which is also why
`publishCorpusInventoryFinding` **merges** rather than replaces: there are now THREE publication sites on one
pass, and unlike `24SPILL-P30`'s and `-P31`'s these CAN fire together (an attacker who substitutes a
declaration *and* adds a covering index does both). `corpus_index.go`'s `s.indexFinding = &f` is a
replacement, so publishing over an earlier verdict would have silently discarded it.

### The mechanism, in one paragraph

Once per process, `migrate()` is executed on a **private in-memory database** and its `sqlite_schema` read
back: that is the authority — 16 objects, a product constant, produced by the same statement that produces
the thing it certifies. At each custody seam the store's own `sqlite_schema` is read and every object matched
against it by **type, `tbl_name` and canonical SQL**. A foreign INDEX or TRIGGER over a table the appliance
defines, and `sqlite_stat1`…`sqlite_stat4`, are **REMOVED** (and the appliance's own object re-created from
the authority if the foreign one was standing under its name). Everything else foreign is **REPORTED**. Every
removal is then **re-read and verified**; a removal that did not take is a **REFUSAL**.

---

## §2 The gates' state, and the exact commands

```
go test -tags gate -count=1 -p 1 ./gates/corpus-inventory/          ok 43.026s   5/5
    G-INV-a  PASS  the citing path served the INGESTED text after a foreign covering index was added
    G-INV-b  PASS  the citing path cited the chunk to the document it was ingested from
    G-INV-c  PASS  the library arm listed the ingested corpus (no sqlite_stat1 written by that arm)
    G-INV-d  PASS  at the PROMOTION seam AND at the boot after it
    G-INV-e  PASS  two seal cycles, a legitimate re-provisioning, record_time still there
```

**⭐ AND THE ARMS WERE PROVED TO BITE, NOT ASSUMED TO.** With `takeCorpusInventoryCustody` short-circuited to
`return nil` and nothing else changed:

```
go test -tags gate -count=1 -p 1 ./gates/corpus-inventory/          FAIL 42.901s
    --- FAIL: TestGInvA_…  at the boot after the act: the TEXT of a served chunk IS NOT WHAT WAS INGESTED
    --- FAIL: TestGInvB_…  the DOCUMENT it is cited to … IS NOT WHAT WAS INGESTED
    --- FAIL: TestGInvC_…  at the library arm after the act: the TEXT … IS NOT WHAT WAS INGESTED
    --- FAIL: TestGInvD_…  at the PROMOTION seam: the TEXT … IS NOT WHAT WAS INGESTED
    G-INV-e still GREEN.
```

The arms' own anti-vacuity confirms the act LANDED on this build rather than being reasoned about:

```
G-INV-a: the appliance's inventory grew by 2 object(s) it never defined
         plan: SCAN c USING COVERING INDEX ix_sc_p32_cov ;; SCAN f VIRTUAL TABLE INDEX 0:=M1
G-INV-c: the appliance's inventory grew by 1 object(s) it never defined
         plan: SCAN corpus_chunk USING COVERING INDEX ix_sc_p32_cov
```

### Regression — ONE serial invocation each, `-p 1` (`H-b60-12`)

```
./gates/corpus-schema ok 31.260s · corpus-index ok 42.596s · seal-corpus ok 29.204s · seal-checkpoint ok 17.640s
./gates/seal-absence ok 42.116s · seal-repair ok 71.943s · seal-generation ok 30.940s · bounded-read ok 6.554s
./gates/provision-reopen ok 7.553s · provision-dek ok 0.376s · L2.2 ok · L2.4 ok · knowledge-spill ok
./gates/scan-destination ok · zeroize-plaintext ok 8.399s · zeroize-shred ok · zeroize-staging ok 37.844s
./gates/L2.3 ok 29.548s · L5 ok · verbs ok · verb-cite ok · verb-injection ok · record-wiring ok 21.258s
./gates/retraction ok · operator-log ok · artefact-attestation ok · artefact-binding ok · wire ok 12.595s
./gates/L2.1 L2.5 L2.6 L1.1 L1.2 L4/l41 L4/l42 STORE category-vocabulary compute durable-channel        ok
./gates/guard-output heal hostile-job known-set loadverify opaque operator remote-host rest-plaintext    ok
./gates/runsh-banner superd superd-deploy superd-resolve verbs-substance worthalook                     ok
./gates/L0/... (5) ./gates/L3/... (5) ./gates/SPINE/... (6)                                             ok
-tags 'gate livegate':  ./gates/provision ok 5.130s · ./gates/operator-runtime ok 10.084s
go test -tags gate -count=1 -p 1 ./gates/D0/                                          ok 304.373s
go test ./services/... ./services/knowledge/                                          ok, all green
go build ./... · go vet ./services/knowledge/ · gofmt -l services/knowledge/          clean
```

**Two pre-existing reds, neither mine and neither re-filed:**

- `gates/antipattern` `TestA03_NoTestOnlyExports` — **A03 LEDGER SIZE: 14, UNMOVED.** `A04` green.
- `gates/L1.3` `TestG13m_GroundingIsNotASingleDraw` — the committed red `H-r38-4`.

### Mutant rot — ZERO, and the neighbours were RE-RUN rather than assumed

```
sh scripts/mutants.sh --verify-applies gates/<unit>          (10 units, one invocation each)
  corpus-index 4 · corpus-schema 4 · seal-corpus 5 · bounded-read 11 · provision-reopen 7
  seal-checkpoint 5 · zeroize-plaintext 22 · zeroize-staging 34 · L2.2 17 · L2.4 17
  ⇒ 126 recorded mutants, ALL STILL APPLY.

sh scripts/mutants.sh --exam-residue                          rc=0, no output  (run in the REAL repo, r67)
```

⭐ **"STILL APPLIES" IS NOT "STILL RED", AND THIS FIX RUNS AHEAD OF THREE UNITS' MECHANISMS.** So all
thirteen mutants of the three units my custody now precedes were **executed**:

```
sh scripts/mutants.sh --apply-all gates/corpus-schema   4/4 RED (each GREEN before its mutation)
sh scripts/mutants.sh --apply-all gates/corpus-index    4/4 RED (each GREEN before its mutation)
sh scripts/mutants.sh --apply-all gates/seal-corpus     5/5 RED (each GREEN before its mutation)
```

That block is the point of this round's care: **the hazard I was actually worried about was masking**. If the
inventory custody had refused on a foreign TABLE, `g-sch-b`'s mutant (which leaves `sc_shadow` standing)
would have produced a refusal, `G-SCH-b` accepts a refusal, and a frozen mutant of a unit accepted last week
would have gone quietly vacuous. It is red. So are the other twelve.

---

## §3 The rot perimeter was worked out BEFORE the first edit, and it chose the design

`b71`'s law, applied. Read out of the mutant scripts, not recalled:

- `g-idx-e-the-repair-is-silent` requires **exactly one** `\t\ts.publishCorpusIndexFinding(finding)` in
  `corpus_index.go`, and its perl matches `\tif len(finding.Diverged) > 0 {…}\n\treturn nil\n`.
  ⇒ **my publication lives in my own file, and nothing was inserted at the tail of
  `takeCorpusIndexCustody`.**
- `g-idx-e-the-index-is-rebuilt-unconditionally`'s perl deletes `finding := CorpusIndexFinding{…}` through the
  first `\n\treturn nil\n}\n`. ⇒ nothing new inside that span.
- `g-sch-c` compares the LINE NUMBER of `takeCorpusSchemaCustody` against an inserted line.
  ⇒ **`corpus_schema.go` was not touched at all.**
- `g-br-c`/`g-br-g` count `derr := detachOnFailure()` **== 3** — those are `OpenSealed`'s exits.
  ⇒ **no new exit in `OpenSealed`**; the custody rides `checkSealedMission`, which exists for exactly this
  reason. `ReopenCorpus` has its own `cleanStage()` idiom and no such count.
- `g-cor-b` greps `checkSealedRecord`'s and `takeCorpusIndexCustody`'s exact lines and perl-matches
  `checkSealedCorpus`'s if-block. ⇒ inserted around them, never rewritten.

**A widening of `takeCorpusIndexCustody` — the obvious four-line home — would have rotted two frozen mutants
of a unit accepted three rounds ago.** The new file is not tidiness.

---

## §4 The `CONTRACT.md` §6 obligations, answered in order

### §6.1 — How the appliance tells its own object from one it did not create, and where that lives

**By executing its own schema and reading the result.** `applianceInventory()` opens a private in-memory
database, runs `migrate()` on it, and reads its `sqlite_schema` into a `name → {type, tbl_name, canonical
sql}` map. It is a **product constant** — it ships in the binary, it is not reachable by anybody who can only
write a mission's store (§3.2), and it requires the operator to have nothing (§3.6).

**It is deliberately NOT a second, hand-written list of object names**, and that direction matters more than
it looks. A hand-written list does not fail open when it drifts; it fails **loud and wrong**, by calling this
appliance's own objects foreign on every honest mission on the box — the same failure shape
`corpus_schema.go` records for a drifted DDL constant. There is nothing to keep in step here, because the
authority is produced by the statement that produces the thing it is compared against.

**⇒ THE DAY THE SCHEMA LEGITIMATELY GAINS AN INDEX, NOTHING IN THIS FILE CHANGES.** The authority gains it in
the same commit as `migrate()`. That is `CONTRACT.md` §6.1's question and `H-b71-3`'s one level up, and it is
answered structurally rather than by a promise to remember.

⚠️ **`MaxOpenConns(1)` on that in-memory handle is load-bearing.** `mode=memory` without a shared cache gives
each CONNECTION its own database; `database/sql` opens a second whenever the pool wants one, so without it
`migrate()` runs on one empty database and the read-back happens on a different, still-empty one — and the
authority comes back **EMPTY**, which would declare every object of every honest mission foreign. There is an
explicit `len(objects) == 0` refusal for it and a builder test that pins the count at 16, because "I could
not establish it" is never "everything here is somebody else's".

⚠️ **A NAME IS NOT AN IDENTITY, and this is the half a name-only check gets wrong.**
`DROP INDEX record_time; CREATE INDEX record_time ON corpus_chunk(id, doc_id, replace(text,…), …)` is a
**one-line bypass** that lands the same covering index under a name the appliance does define. Type,
`tbl_name` and canonical SQL are all compared; the remedy drops it and **re-creates the appliance's own from
the authority**, so `record_time` survives (`docs/02` L2.2, and `G-INV-e` asserts it).

⚠️ **The comparison must be canonical, and that is a measurement.** `ingestion/corpus.py` writes
`corpus_chunk` and `corpus_chunk_source` before the serving store's `migrate()` sees the file, and
`CREATE TABLE IF NOT EXISTS` leaves the **first writer's text** in `sqlite_schema` — so a real artefact
carries **Python's indentation** over Go's identical token sequence. A byte comparison would call the
product's own corpus table foreign on every real mission. Case-folded, whitespace-collapsed.

### §6.2 — REFUSE or REMOVE, and what the operator is told

**REMOVE, for every member of the class this contract itself names, and REPORT for what is outside it.**
§3.1's text says a bare report is not enough, and I agree with that for the class. I am recording the
narrower reading plainly rather than satisfying §2 and leaving §3.1 unmentioned, because §5 defines the class
as *"objects this appliance never defined that can change what `Retrieve` returns"*:

| what | remedy | why |
|---|---|---|
| foreign INDEX or TRIGGER over a table the appliance defines | **REMOVED** | derived, holds nothing; ⭐ *the index is `f(table)` — derived, not evidence* |
| `sqlite_stat1`…`sqlite_stat4` | **REMOVED** | statistics the citing path resolves through **by way of the query planner** |
| anything else foreign (table, view, index over a foreign table) | **REPORTED, left standing** | cannot reach `Retrieve`; may hold a mission's data |
| a removal that fails, or a name this appliance cannot address | **REFUSED**, fail-closed | "I could not establish it" is never "nothing was changed" |

🚨 **THE REPORT-ONLY BRANCH IS A MEASUREMENT, NOT A PREFERENCE, AND IT IS THE ONE THING IN THIS ROUND I WOULD
DEFEND HARDEST.** `ingestion/corpus.py` creates **`corpus_embedding`** — and sqlite an autoindex for its
`TEXT PRIMARY KEY`. That is an honest, operator-supplied artefact carrying an object the Go schema does not
define, on **every real provisioning run this product has**. A rule that REFUSED on any foreign object bricks
all of them; a rule that DROPPED one deletes a mission's embeddings. `docs/00` §3: *"an unattended appliance
that can destroy its own data on a misread signal is a worse failure than capture."* Measured before the
first line of the fix was written, and there is a builder test that reds if it ever stops being true.

The second half of the argument is that a foreign TABLE **cannot** reach the citing path: `store.go`'s two
queries name `corpus_fts` and `corpus_chunk` literally, sqlite has no name shadowing inside one schema, and
the one route by which a foreign table DID reach it — being named as `corpus_fts`'s content table — is
`24SPILL-P31`, closed one file over and re-checked before this runs.

**The operator is told in every case**, through `reportCorpusIndex` → `.run/scd.log`, and the sentence says
what was found, what was done and what it means. It is composed once, beside the reasoning.

### §6.3 — What it does about `sqlite_stat1`

**Removed — and so are `sqlite_stat2`, `-3` and `-4`.**

The premise is the whole tree, and it is stated as such: **the string `ANALYZE` appears nowhere in this
repository**, so a mission store carrying optimiser statistics is not a store this appliance produced. They
are also the cleanest removal in the fix — a summary of rows that are all still there.

⚠️ **AND THE GATE ONLY WRITES ONE OF THEM.** Measured on this build: a single `ANALYZE` creates
**`sqlite_stat1` AND `sqlite_stat4`**. A fix written to the arms rather than to the act would have named
`sqlite_stat1`, greened all five, and left the other three standing. The builder test asserts all of them.

### §6.4 — A store from a PREVIOUS RELEASE, and the implicit `sqlite_autoindex_*` entries

**The implicit entries are in the authority, measured, not special-cased.** `sqlite_autoindex_corpus_chunk_1`
and `sqlite_autoindex_corpus_chunk_source_1` come back from the authority's own `migrate()` with
`sql IS NULL`, coalesced to `""`, and compare equal. The honest inventory is exactly `CONTRACT.md` §3.8's
table — **16 objects**, `sqlite_sequence` included — and a builder test fails if that number moves, naming
§3.8 as owing a row when it does.

**A previous release with a different object set, by kind:**

- an extra **derived** object (index/trigger over an appliance table) → removed and reported. Cheap, correct,
  no data lost.
- an extra **table** → reported, never removed and never refused. This is the same branch `corpus_embedding`
  takes and it is the reason a version skew cannot brick a fleet here.
- a **missing** object → `migrate()` creates it; `IF NOT EXISTS` makes every schema move additive.
- a **changed DDL** on a defined TABLE (the `corpus_fts` case is `24SPILL-P31`'s, handled before this runs) →
  reported, not acted on. This is deliberately the weak direction: the failure mode of a Go/Python spelling
  divergence is a log line, never a refusal.

⚠️ **The obligation this creates on a future release is named rather than left implicit:** a release that
DROPS a table from `migrate()` makes every store sealed by the previous one report that table foreign, on
every boot. It is a log line and not a brick, but it is noise, and the release that does it owes this
contract a change-log row.

### §6.5 — The measured cost on the boot path

**24–27 µs, FLAT. O(schema).** Measured on this box against the family's own numbers, at three corpus sizes:

| n chunks | **inventory custody (this fix)** | index+schema custody (P30+P31) | `corpusExtent` (P28 digest) | `quick_check` | `integrity_check` |
|---|---|---|---|---|---|
| 100 | **24.2 µs** | 347 µs | 238 µs | 313 µs | 322 µs |
| 5 000 | **26.5 µs** | 8.92 ms | 5.68 ms | 6.79 ms | 8.02 ms |
| 20 000 | **27.3 µs** | 36.0 ms | 22.3 ms | 27.4 ms | 33.6 ms |

Plus **one ~300–450 µs authority build, once per process** (`sync.OnceValues`; 100 subsequent lookups
measured at 458 ns total).

⭐ **THE COST DOES NOT MOVE WITH THE CORPUS, AND THAT IS THE POINT OF THE SHAPE.** `b71` got `24SPILL-P31`
down to O(schema) and `CONTRACT.md` §3.7 asks for that achievement to be kept. It is: **this is the cheapest
check in the family and 800× cheaper than the `integrity_check` that would also have found the act.**

⚠️ **`PRAGMA integrity_check` DOES detect it, and buying the property with it would have undone that.**
Measured independently here: after the act, `integrity_check` = `"row 2 missing from index ix_hostile"` and
it is **O(corpus)** — 33.6 ms at 20 000 chunks against this fix's 27 µs.

### §6.6 — The three mutants owed at acceptance: can these arms red them?

**All three, yes — and the first is measured rather than predicted.**

1. **`PRAGMA quick_check` instead of the comparison.** ⚠️ Measured on this build, on a file carrying the full
   act: **`quick_check` = `"ok"`**, while `integrity_check` on the same file = `"row 2 missing from index
   ix_hostile"`. So a fix answering the question that way finds nothing, removes nothing, and **all four
   attacking arms red**. That is `CONTRACT.md` §3.7's trap confirmed independently of the reviewer, and it is
   the same shape as `VALUES('integrity-check')` without `rank = 1` in `24SPILL-P30`.
2. **The custody at the boot-time OPEN seam only.** `G-INV-d` catches it at the promotion — it asserts at the
   promotion seam *before* any seal, so a promotion-blind fix reds there and not only at the boot after.
3. **Finds it, tells the operator, leaves it standing.** All four attacking arms catch it, because every
   verdict in this unit is **the text served**, not the id returned. A report does not change what the
   b-tree answers.

**Nothing here is a hole in the contract.** The one thing I would add for whoever writes them: the third
mutant must leave the *report* intact while removing the *removal*, or its red is "the custody was deleted",
which tells the arm nothing — and `--verify-coverage` currently reports all five `G-INV` arms MISSING, which
is correct at this moment and not a finding.

---

## §5 What `CONTRACT.md` §5 does not drive, MEASURED rather than left open

§5 names four shapes as "not driven and not claimed covered", and r71's `H-b71-2` asks whoever fixes `P32` to
say what happens to them. Measured, not reasoned:

| shape | what this fix does |
|---|---|
| a foreign **TRIGGER** over `corpus_chunk` | **REMOVED** and reported |
| a foreign **VIEW** | reported, left — a view cannot shadow a table name and does not fire on a SELECT |
| **a second fts5 index** the appliance never defined (`H-b71-2`) | reported as **5 objects** (the vtab plus its four shadow tables), left standing |
| a foreign **table** with a `corpus_`-shaped name | reported, left |
| an **R-Tree** | not in this schema at all; `store.go`'s own comment records the vector index as L2.5's funnel |

**`H-b71-2` is now half-answered and the other half is named.** The appliance still adopts and repairs an
fts5 index it did not define (`fts5Tables` enumerates what it finds), and this fix does not change that —
but the object is no longer INVISIBLE: it is reported as foreign at every seam. It remains unreachable from
`Retrieve`, which names `corpus_fts` literally. Whoever narrows `fts5Tables` to the appliance's own set now
has the authority to do it with, in this file.

---

## §6 `## HOLES`

- **`H-b73-1` — §3.1 IS SATISFIED FOR THE CLASS AND NOT FOR ITS COMPLEMENT, and I am saying so rather than
  leaving it unmentioned.** §3.1 does not admit a bare report; a foreign TABLE gets one. The measured reason
  is `corpus_embedding` (§6.2) and the structural reason is that a foreign table cannot reach `Retrieve`.
  **If the reviewer disagrees, the arm that would settle it is a foreign table on the citing path** — and I
  could not construct one, which is itself the argument.
- **`H-b73-2` — the operator is told a COUNT and a KIND, never the object's NAME**, unless the name is one
  this appliance itself declares. That is `H-b71-4`'s law one unit on: the name is a string the attacker
  chose and `.run/scd.log` is durable storage outside the seal, so composing it in would be a
  chosen-plaintext write manufactured by the fix. **It is a real loss of actionability** — an operator is
  told "an index over `corpus_chunk`", not which one — and the mitigation is `b71`'s: the names are in the
  sealed store, which the operator still has. **A `24SPILL`-clean channel for attacker-chosen strings is the
  thing this product actually lacks** (`H-b69-1`, `H-b69-9`, `H-r70-2`), and this is the third finding in a
  row to be degraded by its absence.
- **`H-b73-3` — `digestChunkTable`'s immunity is narrower than `CONTRACT.md` §1 states, in the SAFE
  direction.** §1 says the digest is immune "only because it has NO `WHERE` clause". True for a PARTIAL
  index; a **non-partial** covering index over the digest's own column list could be chosen for it. That
  fails **closed** — the digest would be computed over the forged text and disagree with the seal's
  attestation, so `checkSealedCorpus` refuses. It is not a defect, but it IS a second reason the inventory
  custody must run **before** the digest, and it is now written down rather than rediscovered.
- **`H-b73-4` — the authority is built from `migrate()`, so a mutant that changes `migrate()` changes the
  authority with it.** `g22g-drop-triggers` removes the `CREATE TRIGGER` statements from `store.go`'s schema;
  under it the authority also lacks them and the two stay consistent. That is correct behaviour and it is
  also a **blind spot in principle**: a defect introduced into `migrate()` cannot be detected by a check
  whose authority is `migrate()`. The thing that covers it is `gates/L2.2`'s own arms over the triggers, and
  they are green. Recorded because it is the honest limit of a self-derived authority.
- **`H-b73-5` — a release that DROPS an object from `migrate()` makes every previously-sealed store report
  it foreign on every boot** (§6.4). A log line, not a brick. BUILDER/OPERATOR lane, and it wants a
  change-log row on that release rather than code here.
- **`H-b73-6` — `gofmt` perimeter, still 3 files, unchanged from `H-b71-7`.** `cmd/scd/verbs_gate.go`,
  `cmd/scd/verbs_prod.go`, `services/seal/seal_darwin.go`. Not touched: reformatting `verbs_prod.go` is a
  candidate rot event for every mutant anchored in it, and the reformatting has no measured reason.
- **`H-b73-7` — an object added INSIDE the promotion window** is `H-b68-1`'s race unchanged. §5 scopes it
  out and this fix does not close it.

---

## §7 What I think is right about the contract, and the one thing I would change

**Right, and worth saying because it is what made this round tractable:**

1. ⭐ **§2 P1 being written about THE TEXT SERVED rather than the id returned is the decision that makes this
   unit able to see its own finding.** I checked: every assertion in `gates/corpus-index` and
   `gates/corpus-schema` goes green over this act. Without `assertServedIsIngested` the arms would have
   driven the attack and reported the product sound.
2. **§3.8's honest inventory printed by `G-INV-e` on every run.** I built the authority against it and then
   measured that they agree at 16 objects. A contract that carries its own measurement is a contract a
   builder can start from in an hour instead of a day.
3. **§3.7's naming `quick_check` as a MEASURED trap rather than a guess.** I re-measured it and it holds.

**The one change I would argue for**, and it is a clarification rather than a correction: **§3.8's `absent`
row should say `sqlite_stat1`…`sqlite_stat4`, not `sqlite_stat1`.** One `ANALYZE` on this build writes two of
them. As written, the row is a true statement about `ANALYZE`'s absence that a fix could read as a complete
list of what `ANALYZE` produces — and a fix written to it would leave three tables standing. That is the
reviewer's row to land; it is recorded here with the measurement rather than appended to the contract.

---

## §8 State

- **`gates/corpus-inventory` — 5/5 green, `mutants/` empty.** The three mutants §6.6 owes cannot exist before
  acceptance; §6.6 says which arm catches each and why.
- **Zero rot, 126 mutants across 10 units still apply; 13 re-EXECUTED across the three units this fix runs
  ahead of, all RED, each GREEN before its mutation.**
- **`gates/D0` ok 304.373s. `--exam-residue` rc=0 in the real repo. A03 = 14, unmoved.**
- **I cannot declare this done.** The reviewer's mutant pass is what makes green sufficient.
