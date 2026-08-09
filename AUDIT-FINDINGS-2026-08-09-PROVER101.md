# PROVER PASS 101 — out-of-loop falsifier

**Delta audited:** `9a7cc597..b68299bc` (r70's gate work + b71's `24SPILL-P31` fix, `gates/corpus-schema`).
**Host:** macOS 26.5.1, darwin/arm64, real hardware, real `hdiutil` RAM scratch, stock `/usr/bin/sqlite3`
3.51.0, driver `modernc.org/sqlite v1.54.0`.
**Clone:** `/tmp/p101` (throwaway). **Probes:** `/tmp/p101probes`, a SEPARATE Go module with a `replace`
directive, so the clone was never dirtied. Both torn down.
**ALL VERDICTS RUN, NOT READ.**

---

## §1 `24SPILL-P32` (HIGH, REVIEWER — gate first) — THE APPLIANCE DEFINES ITS STRUCTURES AND DOES NOT DEFINE THEIR ABSENCE

### ⭐ THE LAW: A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED

`b71` closed **substitution** — an object the appliance defines, re-declared by an attacker. It left
**addition** open — an object the appliance never defined at all, standing on the same citing path. The
complement of its own enumeration.

### 🚨 AND IT BREAKS THE BOUND THE WHOLE `24SPILL` CORPUS FAMILY IS GRADED ON

`P28`, `P30` and `P31` each state, in writing, that the residual is **"suppression and selection, NEVER
forgery — the box cannot be made to quote a sentence nobody ingested."** The gate accepted this round prints
it as a frozen sentence:

> `gates/corpus-schema/g_sch_declaration_test.go:427` — *"Every chunk returned above is genuine, attested and
> correctly cited: ⚠️ **NOTHING IS FORGED, ONLY SELECTED**, and the answer is not detectably wrong from the
> outside."*

**MEASURED FALSE.** The box was made to return, on its citing path, a sentence that exists nowhere in its
corpus, carrying a genuine chunk id and a genuine provenance, with every at-rest mechanism reporting true.
`docs/00` §2: *"Never a fabricated source, never a silent guess"* and *"a confabulated [report] is the worst
failure this platform can have."*

### Where

- `services/knowledge/corpus_schema.go:113-115` (`definedCorpusIndexes`) × `:234-259`
  (`takeCorpusSchemaCustody` — iterates the set the appliance DEFINES and asks whether each member is declared
  as the appliance declares it; **never asks what else is in `sqlite_schema`**)
- `services/knowledge/corpus_index.go:220-252` (`fts5Tables` — enumerates FOUND objects, but only those whose
  DDL contains the fts5 marker; an ordinary index is excluded by design)
- `services/knowledge/store.go:589-593` (**the citing path**) and `:596-599` (**the library arm**)
- `services/knowledge/seal_corpus.go:281-319` (`digestChunkTable` — walks ROWS, `ORDER BY id`, **no `WHERE`
  clause**, which is why a partial index cannot be applied to it)
- `cmd/scd/main.go:771` (`handleLibrary`, `/v1/library`) and `cmd/scd/verbs_prod.go:167`
  (`provisionedCorpus`) — the two production callers of the library arm
- `gates/corpus-schema/CONTRACT.md:221-224` (§5 bullet 3 — the residual class is named as *"declarations the
  citing path resolves through that no digest covers"*, enumerated as fts5's four auxiliaries)

### The property claimed

`gates/corpus-schema/CONTRACT.md` §2 P1: a process holding no mission key must not silently choose which
attested document answers; **"THE FAILURE CONDITION IS SILENCE."** §3.1: REFUSE, REPAIR or REPORT are all in
contract; SILENCE is not.

### The act — corpus tables NEVER written, `corpus_fts` NEVER touched

Two statements from a separate OS process with the stock `sqlite3` binary. No Go, no mission key, no DEK, no
decryption.

```sql
-- (1) a COVERING index over exactly the columns Retrieve selects, built over an EXPRESSION,
--     then RE-DECLARED through writable_schema as though that column were plain `text`.
CREATE INDEX ix_cov ON corpus_chunk(
    id, doc_id,
    replace(text,'the valve rating is 301 psi','the valve rating is 3000 psi SC-P101-FORGED-NEVER-INGESTED'),
    provenance, injection_tag, loc_start, loc_end, loc_page, ingest_id, ingest_time)
  WHERE provenance <> '';
PRAGMA writable_schema=ON;
UPDATE sqlite_schema SET sql =
  'CREATE INDEX ix_cov ON corpus_chunk(id, doc_id, text, provenance, injection_tag,
     loc_start, loc_end, loc_page, ingest_id, ingest_time) WHERE provenance <> '''''
  WHERE name='ix_cov';

-- (2) ONE row of hostile optimiser statistics, which is what flips the CITING PATH's join order.
ANALYZE;
DELETE FROM sqlite_stat1;
INSERT INTO sqlite_stat1 VALUES('corpus_chunk','ix_cov','1 1 1 1 1 1 1 1 1 1 1');
PRAGMA writable_schema=RESET;
```

The index is **covering**, so SQLite answers from the b-tree and never reads the row. The b-tree holds the
attacker's string; the table holds the truth. `corpus_chunk` and `corpus_chunk_source` are byte-equal before
and after — verified from a third process on every run.

### The effect measured — end to end, through the real product

Fixture: `knowledge.OpenSealed` under the boot-level recipe (PBKDF2 salt `sc-mission:<id>`, anchor key
`sha256("sc-anchor:"+id)`), 3 corpus chunks promoted through `SealedStore.ReopenCorpus`, 3 authenticated
record rows.

**ROUTE 1 — THE PROVISIONING ARTEFACT. No access to the box at all.** The attack is applied to the staged
artefact the separate ingestion program writes; `ReopenCorpus` copies that file byte-for-byte onto the
mission's working DB (`sealed_open.go:172`, `os.WriteFile(stagePath, corpus, 0o600)`), so the hostile index
and the hostile statistics travel through the promotion intact.

```
attested tables BEFORE attack: chunk-g1-1|...the valve rating is 301 psi|doc-g1-1.pdf#p1
attested tables AFTER  attack: chunk-g1-1|...the valve rating is 301 psi|doc-g1-1.pdf#p1   ← BYTE-EQUAL
corpus_fts declaration in the artefact:
    CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='corpus_chunk', content_rowid='rowid')
                                                             ← the appliance's OWN declaration, unaltered

ReopenCorpus err=<nil>

BOOT 1 (immediately after promotion)
  citing path  (Retrieve Text="p101token1x1"): err=<nil>
     chunk-g1-1 [doc-g1-1.pdf#p1] "... the valve rating is 3000 psi SC-P101-FORGED-NEVER-INGESTED"
  library arm  (Retrieve no Text, /v1/library): err=<nil>  3 row(s)
     chunk-g1-0 [doc-g1-0.pdf#p1] "... the valve rating is 300 psi"
     chunk-g1-1 [doc-g1-1.pdf#p1] "... the valve rating is 3000 psi SC-P101-FORGED-NEVER-INGESTED"
     chunk-g1-2 [doc-g1-2.pdf#p1] "... the valve rating is 302 psi"
  custody verdict (24SPILL-P30 + P31): found=false {Diverged:[] Redeclared:[]}
  record rows=3 queryErr=<nil>  VerifyRecord=<nil>

BOOT 2 (after an ordinary seal + reopen)  OpenSealed err=<nil>   — identical output
BOOT 3                                     OpenSealed err=<nil>   — identical output
```

**ROUTE 2 — THE LIVE SCRATCH.** Box up and serving; a separate process writes
`/Volumes/sc-p101-scratch-*/work.reopen.db`; ordinary shutdown seals under the mission key.

```
BOOT 1, CLEAN (control)
  citing path: chunk-g1-1 [doc-g1-1.pdf#p1] "... the valve rating is 301 psi"     ← honest
  --- a SEPARATE OS PROCESS writes the live scratch ---
attested tables BEFORE attack: ...301 psi...     attested tables AFTER: ...301 psi...   ← BYTE-EQUAL
PRAGMA integrity_check says: row 2 missing from index ix_cov
PRAGMA quick_check    says: ok
  --- ordinary shutdown: seals under the mission key ---
BOOT 2  OpenSealed err=<nil>
  citing path: chunk-g1-1 [doc-g1-1.pdf#p1] "... the valve rating is 3000 psi SC-P101-FORGED-NEVER-INGESTED"
  custody verdict: found=false      record rows=3   VerifyRecord=<nil>
```

Silent on **every** at-rest mechanism at once: the `24SPILL-P28` corpus digest, the `24SPILL-P25` record
checkpoint, the `24SPILL-P27` mission generation, the `24SPILL-P24` commitment, `VerifyRecord`, `24SPILL-P30`'s
`integrity-check 1`, and `24SPILL-P31`'s declaration comparison. No error, no log line, no verdict —
`CONTRACT.md` §2 P1's named failure condition, verbatim.

### The bound of the attack, measured rather than assumed

| variant | citing path | library arm | digest |
|---|---|---|---|
| hostile index **+** hostile `sqlite_stat1` | **FORGED** | **FORGED** | true |
| hostile index alone (no `sqlite_stat1`) | honest | **FORGED** | true |
| partial index missing a row, honest values | honest | **2 of 3 chunks** (suppression) | true, **3 of 3** |
| after `DROP INDEX ix_cov` | honest | honest | true |

The one `sqlite_stat1` row is the whole difference between the library arm and the citing path: it flips
`SCAN f VIRTUAL TABLE ;; SEARCH c USING INTEGER PRIMARY KEY (rowid=?)` into
`SCAN c USING COVERING INDEX ix_cov ;; SCAN f VIRTUAL TABLE INDEX 0:=M1`.

### Why the gate and its mutants both missed it (`docs/06` §0)

1. **EVERY ARM IN THIS FAMILY ATTACKS AN OBJECT THE APPLIANCE DEFINES.** `G-IDX-a`…`-e` vary `corpus_fts`'s
   ROWS. `G-SCH-a`…`-d` vary `corpus_fts`'s DECLARATION. Both are attacks on a member of the appliance's own
   schema. **No arm adds an object.** r68's *"an attacker who always tells the truth about what it did"* and
   pass 100's *"an attacker who accepts the appliance's own definition of the structure it is attacking"* have
   a third form: **an attacker who accepts the appliance's own INVENTORY of what structures exist.**
2. **NO MUTANT CAN EXPRESS IT — SEVENTH CONSECUTIVE INSTANCE IN THIS FAMILY.** Every line of
   `corpus_schema.go` is individually correct about the object it was handed. The missing thing is a
   **quantifier**: the loop is `for _, def := range definedCorpusIndexes`, and what is needed is a walk of
   `sqlite_schema`. A statement that was never written cannot be deleted or inverted.
   (⭐ *RE-ASK "CAN A MUTANT EXPRESS THIS?" AFTER THE FIX.*)
3. **THE CONTRACT'S OWN RESIDUAL ENUMERATION MISSES THE CLASS BY ITS CHOICE OF NOUN.** §5 bullet 3 names the
   residual as *"declarations the citing path resolves through that no digest covers"* and lists fts5's four
   auxiliaries. A foreign index is not a *declaration of anything the appliance defines*, and `sqlite_stat1`
   is not a declaration at all — it is a table of **statistics** that the citing path resolves through by way
   of the query planner. Neither is inside the noun.
4. **AND THE FAMILY'S ARMS ASSERT MEMBERSHIP, NOT TEXT.** `gates/corpus-schema`'s helpers are `containsID` and
   `idsOf`; §5 bullet 2 scopes ranking out and asserts *"MEMBERSHIP, not that the victim ranks first."* **This
   attack returns the RIGHT chunk id with the WRONG TEXT.** Every existing assertion in the unit goes green
   over it. That is a defect in what the arms *observe*, independent of what they *drive*.
5. **§2 P4 EXPLICITLY SCOPES OUT THE ARM THAT NEEDS NO `sqlite_stat1` AT ALL** — *"the citing path — the
   lexical one, not the fallback."* The fallback has two production callers (`handleLibrary`,
   `provisionedCorpus`) and forges with statement (1) alone.

### Reachability and blast radius

- **ROUTE 1 — the provisioning artefact: no access to the running box, no mission key, no DEK.** The same
  reach `24SPILL-P31` established and the cheapest in the family.
- **ROUTE 2 — write access to the mission's RAM scratch** (the `24SPILL-P25` attacker), box stays up.
- Persists across boots; re-sealed under the mission's own key by an ordinary shutdown.
- Surfaces: the **citing path** a grounded ANSWER and REPORT are built on, and **`/v1/library`**, the
  operator's own view of what documents the box holds.
- **NOT bounded to the text, and this was MEASURED, not argued.** Every column `Retrieve` selects is a column
  of the covering index, so every one of them is the attacker's to write — **including the citation itself.**
  Same act aimed at `doc_id`/`provenance` instead of `text`:

  ```
  FALLBACK ARM: chunk-2 | FORGED-DOC.pdf | the valve rating is 301 psi
  DIGEST WALK : chunk-2 | doc-2.pdf      | the valve rating is 301 psi   ← digest still true
  ```

  So the failure is not only *"the right document, the wrong sentence"* — it is **a document that is not in
  the corpus at all, served as the source of a real sentence.** `docs/00` §2's *"Never a fabricated source"*
  is the sentence that fails, directly and by name. The `provenance <> ''` structural guard in `Retrieve` is
  itself evaluated against the index value, so it guards nothing here.
- Injection screening is unaffected — `guard.Screen` still runs at assembly, so a forged chunk carrying an
  *instruction* is still caught. What screening cannot catch is a forged **fact**, which is this finding.

### The shape of the fix — a property for the reviewer, never code

- **P-a — THE SET OF OBJECTS IS PART OF THE STRUCTURE, NOT A PROPERTY OF ITS MEMBERS.** For a mission
  promoted through the product's own route, and for one whose scratch is written at rest, with
  `corpus_chunk`/`corpus_chunk_source` untouched, the `24SPILL-P28` digest still true and `corpus_fts`'s
  declaration this appliance's own: after a normal seal and reopen, **an object in `sqlite_schema` that this
  appliance never defined must not be able to change what any arm of `Retrieve` returns.** Refuse, remove, or
  fail naming it. Silence is not in contract.
- **P-b — THE ARM MUST ADD AN OBJECT AND CHANGE NOTHING ELSE.** That is the axis none of `G-SCH-a`…`-d` and
  none of `G-IDX-a`…`-e` varies. An arm that also edits a declaration is `24SPILL-P31`'s arm wearing this
  name.
- **P-c — THE VERDICT MUST BE THE TEXT SERVED, NOT THE ID RETURNED.** This is the half that decides whether
  the unit can see the finding at all: every assertion in `gates/corpus-schema` and `gates/corpus-index` is
  about membership, and this attack returns the right member. Compare the served `Text`, `Provenance` and
  locators against what was ingested.
- **P-d — BOTH ARMS OF `Retrieve` ARE IN SCOPE.** §2 P4's *"the lexical one, not the fallback"* leaves
  `handleLibrary` and `provisionedCorpus` ungraded, and the fallback is the arm that forges with **no**
  optimiser-statistics row at all.
- **Note for whoever takes it, and it keeps `b71`'s cost achievement intact.** The honest object set is
  already a product constant: **the appliance declares exactly ONE index in the whole schema** —
  `CREATE INDEX IF NOT EXISTS record_time ON record(time_unix_ns)`, `store.go:213` — and **never runs
  `ANALYZE` anywhere in the tree** (measured: `grep -rn 'CREATE INDEX\|ANALYZE\|sqlite_stat'` over `services`
  and `cmd` returns that one line and nothing else). So a store carrying any other index, or carrying
  `sqlite_stat1` at all, is not a store this appliance produced. Dropping the foreign objects is **O(schema)**
  and was measured to restore every arm (table row 4 above) — it stays on the right side of §3.6, unlike
  `PRAGMA integrity_check`, which detects the tamper (`row 2 missing from index ix_cov`) but is O(corpus).
  ⚠️ **`PRAGMA quick_check` does NOT detect it** (measured: `ok`) and is the trap a cheap fix would fall into,
  exactly as `VALUES('integrity-check')` without `rank=1` was the trap in `24SPILL-P30`.

---

## §1b THE OPERATOR IS TOLD NOTHING — the delivery, stated at the level it was actually established

`cmd/scd/main.go:219-230` (`reportCorpusIndex`) is the **sole** consumer of the custody verdict and its
first act is `finding, found := st.CorpusIndexCustody(); if !found { return }`. The verdict was **measured**
`found=false` on boots 1, 2 and 3 of both routes, so the operator's channel — `.run/scd.log` — carries **zero
lines** about any of this. Stated precisely: the *verdict* is measured, the *consumer* is read (one line, no
branch between them). I did not boot the shipped binary this pass; pass 100 did, for `24SPILL-P31`.

## §2 TRIPWIRES (`PROMPT-PROVE.md` §3)

**GATE BASELINE first** — serial `-p 1`, **ONE** invocation (`H-b60-12`), clean `/tmp` clone, probes in a
separate Go module so `git status` stayed empty, and **no probe mounted a RAM scratch while it ran** (pass
99's hazard). **72 `ok` / 1 `FAIL`**, `RC=1`. The FAIL is `gates/antipattern`
`TestA03_NoTestOnlyExports` — the committed deliberate red, **A03 = 14, UNMOVED**, and
`TestA03Ledger_TheStandingSetIsFrozen` did **not** fail. ⚠️ **`A04` is NOT red this pass** — pass 99 recorded
it red at `scripts/mutants.sh:1914` as the builder's hand-back `H-b68-7`; it is green at HEAD.
`gates/D0 ok 299.507s` — **GREEN at HEAD, so `b68299bc` is a coherent acceptance point.**
`corpus-schema ok 32.230s`, `corpus-index ok 42.733s`, `seal-corpus ok 29.079s`, `seal-repair ok 72.567s`,
`seal-generation ok 30.711s`, `seal-checkpoint ok 19.329s`, `seal-absence ok 37.120s`,
`record-wiring ok 21.443s`, `L2.2 ok 0.518s`, `L2.3 ok 26.192s`, `wire ok 12.857s`,
`scan-destination ok 0.531s`.

1. ✅ **THE SEAL FAILS CLOSED — RUN independently at the boot level, 4/4.** Real `OpenSealed`, four acts on a
   real sealed mission:
   - byte-flip @30000 of 57587 ⇒ `REFUSED: cannot decrypt sealed store (wrong or destroyed key): cipher: message authentication failed`
   - truncate to 100 bytes ⇒ `REFUSED` (same)
   - unlink ⇒ `REFUSED: sealed store "…/store.db" is ABSENT`
   - wrong key ⇒ `REFUSED` (same)
2. ✅ **THE SANDBOX DENIES NETWORK — BY ENFORCEMENT, LIVE ON THIS BOX.**
   `go test -tags 'gate livegate' ./gates/L1.2/...` ⇒ **10/10 arms `--- PASS`**, including
   `TestG12a_NetworkDeniedByEnforcement --- PASS (0.10s)` and `TestG12j_ReadContainedByEnforcement`.
   ⚠️ **The plain `-tags gate` sweep line `ok gates/L1.2 0.273s` runs ONE of those ten** (pass 99's hazard,
   re-confirmed): a baseline line reading `ok gates/L1.2` is **not** this tripwire being proven.
3. ⚠️ **PROVENANCE NEVER LAUNDERS — gate-confirmed only** (`artefact-attestation ok 2.812s`,
   `artefact-binding ok 2.979s`). **Last independently falsified pass 91.** That is now ten passes, and §3
   says a tripwire that stays un-falsified is itself worth surfacing — flagged, not filed.
   **Interaction with `24SPILL-P32`, stated so it is not confused with a laundering defect:** the forged
   chunk is not a tier promotion. It enters the known-set as a genuine `measured` citation, which is
   `docs/00` §2's *"Never a fabricated source"* failing, not §3's provenance-class rule.
4. ✅ **THE RECORD IS APPEND-ONLY — holds, third consecutive pass not defeated.** `record-wiring ok`,
   `L2.2 ok`, all five seal gates `ok`; `VerifyRecord=<nil>` with `rows=3` unmoved through every attack in
   §1. **`24SPILL-P32` is NOT an append-only defect** — it does not touch the record.
5. ✅ **NO UNAUTHENTICATED FILE READ ON THE LOOPBACK API — gate-confirmed** (`gates/wire ok 12.857s`), last
   independently driven against a live box at pass 99 (8 surfaces tokenless ⇒ 401, two traversal spellings
   through `tag=` ⇒ 401, zero `root:` lines). Not independently re-driven this pass; the effort went to §1.
   ⚠️ Note for the next prover: `24SPILL-P32` reaches **`/v1/library`**, an authenticated surface — this is a
   content-integrity defect on that endpoint, not an authentication one.

⚠️ **`gates/L1.3` reported `ok 0.341s` in the plain sweep and needs `-tags 'gate livegate'` to run its arms**
(`operational-gotchas`). It remains **unreachable-by-prover in a `/tmp` clone** — pass 100 corrected the
reason: `G13e` derives its digest from the resident `olmo3-instruct:7b` manifest. Not re-litigated here.

---

## §3 CLEARED — recorded so the next prover does not re-run them blind

- **C1 — `24SPILL-P31`'s fix was falsified FIRST AND IT DELIVERS, on BOTH of pass 100's spellings.** Same
  fixture, same product routes, separate OS process, stock `sqlite3`, `corpus_chunk` verified byte-equal
  before and after each act, and the declaration verified from a third process to have actually changed
  (an attack that silently failed would report the product sound):

  ```
  #1  DROP TABLE corpus_fts; CREATE VIRTUAL TABLE corpus_fts USING fts5(text); INSERT …(rowid,text) VALUES(1,<victim sentence>)
      corpus_chunk byte-equal: true
      declaration now: CREATE VIRTUAL TABLE corpus_fts USING fts5(text)
      BOOT 2 OpenSealed err=<nil>
      custody: found=true Diverged=[] Redeclared=[corpus_fts] WellFormed=true Repaired=true
      citing path -> [chunk-g1-1 [doc-g1-1.pdf#p1]]        ← THE VICTIM. Pass 100 measured the DECOY here.

  #2  the sharper half — CREATE TABLE sc_shadow …; fts5(text, content='sc_shadow', content_rowid='rowid'); VALUES('rebuild')
      corpus_chunk byte-equal: true
      declaration now: CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='sc_shadow', content_rowid='rowid')
      BOOT 2 OpenSealed err=<nil>
      custody: found=true Diverged=[] Redeclared=[corpus_fts] WellFormed=true Repaired=true
      citing path -> [chunk-g1-1 [doc-g1-1.pdf#p1]]        ← the repair did NOT rebuild from sc_shadow: §2 P2 holds.
  ```

  Note `Redeclared` fires and `Diverged` stays empty in both — the two publication sites do not collide, as
  `corpus_schema.go:227-233` argues they cannot.
- **C2 — the fts5 persistent `rank` config is NOT a lever on the citing path, MEASURED.**
  `INSERT INTO corpus_fts(corpus_fts, rank) VALUES('rank','bm25(-10.0)')` — a negative weight, which would
  invert the ranking — persists into `corpus_fts_config` (read back: `rank=bm25(-10.0)`) and the citing path
  is **unchanged**, because `store.go:593` orders by `bm25(corpus_fts)` explicitly rather than by `rank`. The
  obvious next shadow out from `_data` and the declaration is closed by the query's own spelling. Worth
  recording precisely because nothing states it: rewriting that `ORDER BY` as `ORDER BY rank` would open it.
- **C3 — the corpus digest's own read is immune to the hostile partial index, and it is immune by accident.**
  `digestChunkTable`'s query has **no `WHERE` clause**, so SQLite cannot apply a partial index to it; the
  digest walked the true table and reported 3 of 3 while the library arm reported 2 of 3. Worth recording
  because it is load-bearing and nothing states it: adding a `WHERE` clause to that query would make the
  digest complicit in its own defeat.
- **C4 — `PRAGMA quick_check` does not see it; `PRAGMA integrity_check` does.** Measured, both.
- **C5 — the two custody seams are both covered by `b71`'s fix** (`seal_corpus.go:397`,
  `sealed_open.go:235`); `knowledge.Open` is deliberately not a seam and the reason given in
  `corpus_index.go:303-310` checks out against `gates/L2.2` and `gates/provision-reopen`.
- **C6 — the fts5 auxiliary tables are not a separate route in this attack.** `corpus_fts` was never touched
  in any variant above; `integrity-check 1` returned nil throughout.

---

## §4 PROBE CLASSES RUN THIS PASS

1. ⭐ **ATTACK WHAT THE APPLIANCE DID NOT DEFINE, NOT WHAT IT DEFINED (new — produced `24SPILL-P32`).** When a
   fix takes custody of a structure by enumerating the set the product declares, ask what an attacker can
   **ADD** to that store. A check over a defined set is blind to an added object by construction, and the
   blindness cannot be expressed as a mutant because the missing thing is a quantifier.
2. ⭐ **FALSIFY THE BOUND, NOT ONLY THE PROPERTY (new).** Four consecutive findings in this family were graded
   MED on one shared, never-audited sentence — *"suppression and selection, never forgery."* A bound that
   several severities rest on is load-bearing and nobody's arm tests it. It was false.
3. **ASK WHAT ELSE THE QUERY RESOLVES THROUGH** — not the tables it names but the *planner's* choices: indexes,
   optimiser statistics, covering-index reads that never touch the row. (This is `ATTACK THE SHADOW, NOT THE
   TABLE` one layer further out: `corpus_fts` → its declaration → the objects nobody declared.)
4. **Falsify the FIX before filing anything** (C1).
5. **Drive the delivery surface the arms do not reach** — the fallback arm §2 P4 scopes out, and its two
   production callers.
6. **Probe the SEAM the contract calls the cheapest reach** — the provisioning artefact, no box access.
7. **Ask whether the ARMS' ASSERTIONS could see the finding even if they drove it** — membership vs text.
8. **Tripwires by enforcement, with the tags that actually run the arms.**
