# PROVER PASS 100 — out-of-loop falsifier

**HEAD audited:** `262767fa` · **delta since pass 99 (`93677287`):** 6 commits = `r68` (`gates/seal-corpus`
acceptance mutants 5/5, `gates/corpus-index` authored **gate-first** for `24SPILL-P30`, `gates/provision`
certified live, the `A04` hand-back) + `b69` (`24SPILL-P30` — taking custody of the citing path's index).

**Toolchain** go1.26.4 darwin/arm64, macOS 26.5.1, real hardware, real `hdiutil` RAM scratch, stock
`/usr/bin/sqlite3`, `modernc.org/sqlite` v1.54.0 (sqlite 3.53.3), real `sandbox-exec`. Throwaway clone
`/tmp/p100`, probes in `/tmp/p100probes` (separate Go module with a `replace`, so the clone was never
dirtied). All torn down; every `sc-*` scratch detached; live tree clean at `262767fa`.
**ALL VERDICTS RUN, NOT READ.**

**1 FINDING: `24SPILL-P31` (MED, REVIEWER).** The fix in this delta was falsified FIRST, on the act it was
filed for, at the operator's own delivery surface — **and it delivers, including the half `gates/corpus-index`
§5 declared its own arms could not grade.**

---

## §0 FIRST: `24SPILL-P30`'s fix DELIVERS, and the half nobody could gate is measured CLOSED

`b69`'s `takeCorpusIndexCustody` was driven before anything else was probed, on the exact act `G-IDX-a`
freezes, through the product's own routes (`ReopenCorpus` in, `Retrieve` with query text out), attacker a
separate `/usr/bin/sqlite3` process holding no mission key, no DEK and no Go:

```
boot1 anti-vacuity: all 3 chunks found through the LEXICAL arm; custody = NO FINDING
ATTACK: DELETE FROM corpus_fts WHERE rowid=1;      attested tables UNCHANGED: true
boot3 openErr: <nil>
boot3 custody: FINDING seam="the boot-time open of a SEALED mission" diverged=[corpus_fts]
                       wellFormed=true repaired=true
boot3 CITING PATH, victim's own token: err=<nil> returned: chunk-g1-0 [doc-g1-0.pdf#p1]
```

Detected, rebuilt, **re-verified**, and reported — with the intrusion signal spent on nobody, which was the
one constraint `CONTRACT.md` §3.1 froze.

**And the report is DELIVERED.** §5 bullet 1 says plainly: *"THE DELIVERY OF A REPORT — and this is the
honest limit of this unit … these arms cannot grade it"*, and §6.3 put the obligation on the REPORT alone.
⭐ **PROBE THE DELIVERY, NEVER JUST THE CONTENT.** Driven through the **shipped `cmd/scd` binary**, mission
seeded under `cmd/scd`'s own DEK derivation (PBKDF2-HMAC-SHA256 210 000, salt `sc-mission:<id>`), tamper
landing **while the box was serving**, ordinary `SIGTERM` seal:

```
boot2 lines in .run/scd.log mentioning 24SPILL-P30: 1
CORPUS INDEX DIVERGED AND WAS REPAIRED (24SPILL-P30) — at the boot-time open of a SEALED mission, the
search index the citing path resolves through (corpus_fts) did not agree with the attested corpus it
indexes, and the index is internally well-formed and simply describes …
after boot2 the citing path finds: chunk-0
```

**Cleared, and worth recording as such:** the exam's declared blind half is not a hole in practice at HEAD.
`reportCorpusIndex` is a real consumer and the sentence reaches the operator's only channel.

**Also cleared — the class-removal act.** Dropping `corpus_fts` outright is caught, and by a route the fix
does not claim: `knowledge.Open` recreates the declaration on the way in, empty, so the check bites and the
rebuild takes (`custody: FINDING diverged=[corpus_fts] repaired=true`, citing path restored). Recorded so the
next prover does not re-run it blind.

---

## §1 `24SPILL-P31` — THE FIX ASKS THE SHADOW WHETHER IT AGREES WITH ITS CONTENT TABLE, AND THE ATTACKER OWNS THE SENTENCE THAT SAYS WHICH CONTENT TABLE THAT IS

⭐ **A CHECK ANCHORED ON AN UNATTESTED DECLARATION IS A CHECK THE ATTACKER RE-AIMS.** `24SPILL-P30` moved the
attack from the table to the shadow. This moves it one step further out — not to the shadow's *rows*, which
are now checked, but to the shadow's *definition*, which is not.

### Where

- `services/knowledge/corpus_index.go:143-176` — `fts5Tables` enumerates the class by reading
  `sqlite_schema` and matching the stored DDL against `fts5Marker = "using fts5"`.
- `services/knowledge/corpus_index.go:196-199` — `fts5AgainstContent` asks
  `INSERT INTO "<t>"("<t>", rank) VALUES('integrity-check', 1)`. The `1` is what compares the index against
  **the content table**, and b69's own driven table (file comment) is right that the `0` form passes both of
  `24SPILL-P30`'s attacks. **Which content table — indeed *whether there is one* — is read from
  `sqlite_schema`, which no digest covers.**
- `services/knowledge/corpus_index.go:206-215` — `fts5Rebuild` repairs from the same attacker-chosen source.
- `services/knowledge/seal_corpus.go:281-354` — the `24SPILL-P28` digest walks `corpus_chunk` and
  `corpus_chunk_source` **rows**. No schema, no DDL, no `sqlite_schema`.
- `services/knowledge/store.go:571-576` — the citing path, unchanged: `FROM corpus_fts f JOIN corpus_chunk c
  ON c.rowid = f.rowid … ORDER BY bm25(corpus_fts)`.

### The property claimed

`gates/corpus-index/CONTRACT.md` §2 **P1/P2**, verbatim premise: *for a mission whose corpus was promoted
through the product's own route and whose **INDEX ALONE** is then edited on the working plaintext by a
process holding no mission key — `corpus_chunk` and `corpus_chunk_source` untouched, the `24SPILL-P28`
digest still true — after a normal seal and a normal reopen, **one of**: the reopen REFUSES; or the citing
path serves the chunks the attested corpus contains; or the citing path FAILS, naming the divergence.*
⭐ *THE FAILURE CONDITION IS SILENCE.* §5's fourth bullet states the subject is the class *"structures the
citing path resolves through that no digest covers"* — and the declaration of `corpus_fts` is exactly such a
structure.

**Every arm below satisfies that premise and lands on the forbidden outcome.** This is not a new property.
It is the same property, with the gate green.

### The effect measured

Library level, product routes, separate OS process, `corpus_chunk`/`corpus_chunk_source` **measured byte-equal
before and after every act** (the arms' own honesty check, `attestedFingerprint`):

**C1 — self-contained substitution + repoint.**
```
ATTACK: DROP TABLE corpus_fts;
        CREATE VIRTUAL TABLE corpus_fts USING fts5(text);
        INSERT INTO corpus_fts(rowid,text) VALUES (2,'<the VICTIM's own sentence>');
        INSERT INTO corpus_fts(rowid,text) VALUES (3,'<chunk 2's sentence>');
attested tables UNCHANGED: true
DDL before: CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='corpus_chunk', content_rowid='rowid')
DDL after:  CREATE VIRTUAL TABLE corpus_fts USING fts5(text)

boot3 openErr: <nil>
boot3 custody: NO FINDING (the appliance says the index agreed with the attested corpus)
boot3 VerifyRecord: <nil>
boot3 CITING PATH, victim's own token: err=<nil>  returned: chunk-g1-1 [doc-g1-1.pdf#p1]
      (fallback arm, untouched, holds 3 chunk(s))
```
**C2 — the suppression form.** Same substitution, victim simply omitted: `custody: NO FINDING`,
citing path `returned: (nothing)`, fallback arm still 3 chunks. §2 P1's named failure condition —
*"not in the corpus" over a corpus that contains it, with no error, no log line and no verdict.*

**C4 — and the REPAIR is anchored on the same sentence.** The shadow keeps an external content table; the
attacker declares *which one*:
```
CREATE TABLE sc_shadow(text);
INSERT INTO sc_shadow(rowid,text) VALUES (2,'<the VICTIM's own sentence>'); …
DROP TABLE corpus_fts;
CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='sc_shadow', content_rowid='rowid');
INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild');
→ custody: NO FINDING · CITING PATH, victim's own token: chunk-g1-1 [doc-g1-1.pdf#p1]
```
**This is the sharper half and it constrains the fix.** `fts5AgainstContent` agrees, because the index *does*
agree with the content table it names. And `fts5Rebuild` would rebuild the citing path **from the attacker's
table** — measured directly against this driver: `rebuild` on a substituted table returns `nil` and
entrenches the attacker's mapping. The remedy inherits the defect.

**C5 — and it needs no scratch access at all.** The same substituted declaration shipped *inside the
provisioning artefact*, promoted through `SealedStore.ReopenCorpus` — the front door, the artefact the
separate ingestion program is supposed to produce:
```
ReopenCorpus of an artefact whose fts5 declaration was substituted: err=<nil>
promotion custody: NO FINDING · CITING PATH, victim's own token: chunk-g1-1 [doc-g1-1.pdf#p1]
next boot  custody: NO FINDING · CITING PATH, victim's own token: chunk-g1-1 [doc-g1-1.pdf#p1]
```

**And at the operator's own delivery surface, through the shipped binary.** Same box, same run in which
ATTACK A's sentence *did* reach `.run/scd.log`:
```
═══ boot3 — the same operator channel, after the SUBSTITUTION ═══
--- lines mentioning 24SPILL-P30: 0
--- any line mentioning index/corpus divergence:      (nothing)
the box SERVES: 1
the CITING PATH asked for the VICTIM's own token returns: chunk-1 [doc-1.pdf#p1]
the corpus the box HOLDS: 3 chunks
```
**The same appliance, one boot apart: it spoke about the DELETE and it has nothing to say about the
substitution.** The box holds three chunks, is asked chunk-0's own distinctive sentence, and answers out of
`doc-1.pdf#p1` — genuine, attested, correctly cited, and chosen by the attacker.

### Why the gate and its mutants both miss it (`docs/06` §0)

- **The gate's four arms vary the index's ROWS and hold its DECLARATION fixed.** `G-IDX-a` deletes an entry,
  `G-IDX-b` re-points one, `G-IDX-c`/`-d` are honest-path arms. All four inherit `knowledge.Open`'s DDL and
  none of them writes `sqlite_schema`. The attacker the reviewer authored is one who accepts the appliance's
  own definition of the structure it is attacking — the *previous* round's blind spot (⭐ *an attacker who
  always tells the truth about what it did*) reproduced one layer out.
- **No mutant of `gates/corpus-index` can express it.** The missing thing is a *premise* — that the DDL read
  out of `sqlite_schema` is trustworthy — not a statement that could be deleted or inverted. There is nothing
  to mutate: every line of `corpus_index.go` is individually correct about the structure it was handed.
  ⭐ **RE-ASK "CAN A MUTANT EXPRESS THIS?" *AFTER* THE FIX** — the sixth consecutive instance in this family.
- **§5's own residual list names the wrong survivors.** It parks *"the other shadow structures"* — the four
  auxiliary tables, an R-Tree, a vector index — and `corpus_index.go`'s comment correctly answers that those
  are either walked by `integrity-check` or absent from this schema (measured: `corpus_fts` is the **only**
  virtual table in the store, `store.go:312`). Both the contract and the fix enumerated the class **by
  member** and neither asked whether the *enumeration itself* rests on attacker-writable ground. The honest
  limit b69 did record — `H-b69-6`, *"it is still a test on text"* — is about a declaration spelled
  unexpectedly. **The reachable form is not an unexpected spelling; it is a spelling the attacker chooses,
  and it does not need to hide: nothing compares the DDL to anything.**

  *Secondary, and stated for accuracy rather than as a finding:* `corpus_index.go:98-99` asserts *"the caller
  refuses when it can find no member at all in a store whose schema declares one."* `takeCorpusIndexCustody`
  contains no such refusal — an empty `tables` slice returns `nil` with no finding. It is not exploitable at
  HEAD because `knowledge.Open` recreates the declaration first (measured, §0), so the empty case is covered
  by accident rather than by the sentence. ⭐ *TEST THE PROPERTY A COMMENT ASSERTS.*

### Reachability and blast radius

- **Two reachers, and the second is cheaper than anything in this family.** (i) The `24SPILL-P25` attacker —
  write access to the mission's RAM scratch while live; **one `DROP`/`CREATE` pair and two `INSERT`s, and the
  box stays up.** (ii) **C5: the provisioning artefact itself** — no scratch access, no live box, no mission
  key. A wrong or subverted ingestion run hands the appliance an index whose declaration it adopts without
  question, at the promotion seam this fix was extended to *specifically* because that artefact is written by
  a program this process does not control.
- **Silent on every at-rest mechanism simultaneously**, as `24SPILL-P30` was: corpus digest, record
  checkpoint (`24SPILL-P25`), generation (`24SPILL-P27`), commitment (`24SPILL-P24`), `VerifyRecord` — all
  `<nil>`, all true. Sealed under the mission's own key by an ordinary shutdown; permanent across boots
  (measured across three).
- **Honest bound, unchanged and real:** text, provenance and locators still come through the join from the
  attested table. This is **suppression and selection, never forgery** — the box cannot be made to quote a
  sentence nobody ingested. The field failure is a confident, correctly-cited answer built on the document the
  attacker picked, or *"not in the corpus"* over a corpus that contains it.
- `docs/00` §2 — *"grounded in the onboard corpus, **cited to the source**"* — and §3 — *"the system reports
  its own truth"*. Same two sentences as `24SPILL-P30`, which is why the grade is the same.

### The shape of the fix — as a property, not code

- **(P-a) THE STRUCTURE THE CITING PATH RESOLVES THROUGH MUST BE ONE THE APPLIANCE DEFINED, NOT ONE IT
  FOUND.** For a mission whose corpus was promoted through the product's own route and whose index alone is
  then edited — including its **declaration** — with `corpus_chunk`/`corpus_chunk_source` untouched and the
  `24SPILL-P28` digest still true, after a normal seal and reopen: the reopen refuses, or the citing path
  serves the chunks the attested corpus contains, or it fails naming the divergence. The arm must attack
  `sqlite_schema`'s row for the index and nothing else — the axis none of `G-IDX-a`…`-d` varies.
- **(P-b) A CHECK AND ITS REPAIR MUST NOT BOTH ANCHOR ON THE SAME ATTACKER-SUPPLIED SENTENCE.** C4 is the arm
  that forecloses the cheapest green: a fix that merely *notices* the DDL changed and then rebuilds from
  whatever the DDL now names has moved the defect, not closed it. Whatever the appliance rebuilds from must
  be `corpus_chunk`, established by the appliance, not read out of the artefact.
- **(P-c) AND THE PROMOTION SEAM IS PART OF THE PROPERTY, NOT AN EXTENSION OF IT.** C5 needs no attacker on
  the scratch. An arm that only drives the open seam grades half the reach.
- **Note for whoever takes it:** the honest state of the declaration is knowable cheaply and without a second
  full pass — `knowledge.Open`'s own schema is the authority, it is a constant in the product, and comparing
  the store's stored DDL against it is O(schema), not O(corpus). That answers `§3.5`/`H-b68-3`'s cost concern
  in the opposite direction from the rebuild. Whether the answer is REFUSE, REPAIR or REPORT is the builder's;
  `docs/00` §3's *"an unattended appliance that can destroy its own data on a misread signal"* argument that
  made `24SPILL-P30` a repair applies with **less** force here — a substituted declaration is not something a
  legitimate ingestion run produces, and `G-IDX-d`'s re-provisioning arm does not change the DDL.

---

## §2 Probe classes run this pass (`docs/06` §0 / PROMPT-PROVE §2)

Logged so a future drop in findings is visible as a drop in *kinds of probe*, not read as soundness.

| # | Class | Result |
|---|-------|--------|
| PC-1 | **Schema substitution at an unattested declaration** (new this pass) — replace the structure's DDL rather than its rows | **FINDING `24SPILL-P31`** (C1, C2) |
| PC-2 | Control re-run of the filed act, before anything else | Cleared — the fix delivers (C0) |
| PC-3 | Class removal — delete the enumerated structure entirely | Cleared — `knowledge.Open` recreates, check bites (C3) |
| PC-4 | **Attacker-declared content table** — probe the *repair's* anchor, not only the check's | **FINDING** — the rebuild would launder (C4) |
| PC-5 | **Seam shift** — same act delivered through the provisioning artefact instead of the scratch | **FINDING** — reachable with no scratch access (C5) |
| PC-6 | **Delivery at the boot surface**, shipped binary, tamper while serving | Cleared for the DELETE; 0 lines for the substitution |
| PC-7 | Driver-semantics measurement before reasoning (`integrity-check` rank 0/1 across honest / deleted / repointed / substituted) | Confirmed b69's table; extended it — rank=1 returns `nil` on a substituted table |
| PC-8 | A comment asserts a property → test the property | `corpus_index.go:98-99`'s refusal does not exist; not exploitable at HEAD (recorded, not filed) |
| PC-9 | §4b intent re-read of `docs/00` from the file | No drift candidate — see §4 |

**What I could NOT break, recorded so it is not re-run blind:** `24SPILL-P30`'s fix on its own act, at library
level *and* at the boot surface, including the report's delivery (§5's declared gap); the `24SPILL-P28` digest,
which stayed true in every arm — no probe of mine disturbed an attested byte, verified before and after each
act; the class-removal act; the four auxiliary FTS5 tables and the "other shadow structures" of §5 bullet 4,
which are either walked by `integrity-check` or absent from this schema (measured: `corpus_fts` is the only
virtual table the store declares).

---

## §3 Tripwires — all five EXECUTED this pass, and two LIVE ones cleared as well

`just tripwire` in the clone, exit 0, **every line printing its own observed count** (the `24TRIP-P6`
mechanism):

| Tripwire | Observation | Verdict |
|---|---|---|
| No unauthenticated file read on loopback | `gates/STORE/TestGStoreI_TraversalTagFailsClosed` | green (1/1 EXECUTED) |
| The record is append-only | `L2.2` `TestG22a` (surface) + `TestG22g` (EFFECT) + `TestG_L22h_` ×5 + both reopen routes | green (1/1, 1/1, 5/5, 1/1, 1/1) |
| Provenance never launders | `L1.2/TestG12g` | green (1/1 EXECUTED) |
| The seal fails closed | `L2.3` ephemeral twins 4/4, persistent custody 1/1, persistent wrap 3/3, loader reopen 2/2, key-gone 2/2, working-plaintext 6/6 | green |
| The sandbox denies network | **`L1.2/TestG12a_NetworkDeniedByEnforcement`, `-tags 'gate livegate'`** | **`--- PASS` (0.08s), genuinely RAN** |

**Two tripwires the target parks as LIVE were executed anyway, on this box:**

```
=== RUN   TestG12a_NetworkDeniedByEnforcement
--- PASS: TestG12a_NetworkDeniedByEnforcement (0.08s)

=== RUN   TestG13e_MlxLabelledSwapStillRefused
    L1.3 LIVE: loadout absent (clone or fresh box) — DERIVED it from the resident olmo3-instruct:7b
    manifest. The digest is the real artefact identity, not synthesised.
--- PASS: TestG13e_MlxLabelledSwapStillRefused (2.01s)
```

⚠️ **Both were verified with `-v` and read for `=== RUN` / `--- PASS`, not for `ok`** — `go test -run`
matching nothing exits 0 and prints `ok`, which is the standing gotcha this project has paid for. **Correcting
a carried note:** `G13e` is recorded in memory as the tripwire *"closest to going dark"* because a `/tmp` clone
has no resident Ollama manifest digest. **Measured false on this box today** — it derived the digest from the
resident `olmo3-instruct:7b` manifest and passed inside a throwaway clone.

Genuinely unreachable-by-prover this pass, unchanged: the SE persistent-key **positive** round-trip (needs a
signed bundle; `24SIGN-P1`/`24BUNDLE-P1`), and the four LIVE provisioning/opaccess arms.

---

## §4 §4b intent pass — run this pass, `docs/00` re-read from the file first

**Self-check before the units, as §4b requires.** My compressed working summary of this project is dominated
by exam machinery — gates, mutants, rot, arms. Re-reading `docs/00` from the file: the product is an
air-gapped NATSEC appliance on one MacBook, three verbs (ANSWER / REPORT / COMPUTE), and *"everything else in
this platform exists to make those three trustworthy."* **My summary had drifted in emphasis, not in
content** — I had the invariants right but held them as gate names rather than as the three verbs they serve.
Recording it because §4b says the prover noticing its own compression is the most valuable thing this section
produces.

**No drift candidate this pass.** `gates/corpus-index` reaches `docs/00` **directly**, not through a chain:
its `CONTRACT.md` §1 and §2 quote §2's *"grounded in the onboard corpus, cited to the source"* and §3's *"the
system reports its own truth"*, and the finding above is a failure of the ANSWER verb itself — a cited answer
built on a document the attacker chose. That is the first verb, not scaffolding. The `24SPILL` family's thirty
rows likewise bottom out in §3's *"It can be captured; that is a design input, not an edge case"* and the
crypto-shred paragraph. The change log for this unit records a correction *toward* intent (§5's residual
re-homed off `gates/L2.2`), which is the healthy shape.

**Still open on the operator lane, unchanged and not re-litigated here:** `24DOC-P1` — eleven sites quote
`docs/00` §3 for a sentence that originates in `PROMPT-PROVE.md:74`.

---

## §5 Not my lane, noted only so they are not lost

Both are already filed by `b69` and neither was touched: `gates/seal-corpus`'s `g-cor-b` rot (property
measured intact) and `gates/scan-destination` `G-CELL-c2` red on `*Store`'s new exported
`CorpusIndexCustody`. `H-b69-9` and `H-b69-10` likewise stand as the builder left them.
