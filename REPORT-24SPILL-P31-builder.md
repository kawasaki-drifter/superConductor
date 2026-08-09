# REPORT — `24SPILL-P31` / `gates/corpus-schema`

**Builder round b71.** Started at `9c784601` (the reviewer's last `wip r70:` commit), HEAD at
`7acfc157` + this report.

⭐ **A CHECK ANCHORED ON AN UNATTESTED DECLARATION IS A CHECK THE ATTACKER RE-AIMS.**
**The fix: the appliance DEFINES the structure the citing path resolves through; it does not FIND it.**

---

## §1 The gate

```
go test -tags gate -count=1 -v ./gates/corpus-schema/     ok 31.955s   4 RUN, 4 PASS, no skip

--- PASS: TestGSchA_ASubstitutedDeclarationDoesNotChooseWhichAttestedDocumentAnswers (8.52s)
      the citing path returned the attested chunk "chunk-g1-0" for its own sentence after the
      declaration was substituted: [chunk-g1-0 (doc-g1-0.pdf#p1)]
--- PASS: TestGSchB_AChecksOwnAnchorMayNotBeTheAttackersSentence (7.75s)
      … even though the index agreed perfectly with the content table the attacker declared for it
--- PASS: TestGSchC_TheSameDeclarationInsideTheProvisioningArtefact (3.87s)
      … at the promotion AND at the boot after it
--- PASS: TestGSchD_AnHonestMissionWorksTwiceAndStillAcceptsANewCorpus (11.55s)
```

**The RED before, measured on this box at `9c784601` and not assumed:** `G-SCH-a`, `-b` and `-c` FAIL, each
with the citing path returning `chunk-g1-1` — the decoy — for `chunk-g1-0`'s own sentence. `G-SCH-d` green.
Exactly the state `CONTRACT.md` §4 predicts, which is what makes the four greens above mean something.

---

## §2 What I built

Three files: one new (`services/knowledge/corpus_schema.go`), two touched by a total of **one call, one
struct field and one splice**.

### The authority, and where it lives

`corpusIndexDDL` is the one declaration this product defines for `corpus_fts`. **`store.go`'s `migrate()`
now builds the schema FROM that constant** rather than carrying its own copy of the statement. The authority
and the act that establishes the structure are therefore the same string, and cannot drift.

That direction is the one worth spelling out: a drifted authority does not fail open, it **fails loud and
wrong** — it would re-declare and rebuild every honest mission on the box, on every boot, forever. Which is
why `corpus_schema_test.go`'s first test does not reason about it but **measures the round trip**:

```
sqlite stores:      CREATE VIRTUAL TABLE corpus_fts USING fts5(text, content='corpus_chunk', content_rowid='rowid')
the appliance says: CREATE VIRTUAL TABLE IF NOT EXISTS corpus_fts USING fts5(text, …)
```

### The act, at both seams

`takeCorpusSchemaCustody` runs from inside `takeCorpusIndexCustody`, **before** `fts5Tables` — so it inherits
both existing seams (`checkSealedMission` at the boot, `ReopenCorpus` at the promotion) and, with them, the
ordering guarantee that `corpus_chunk` has already been put beside its attestation.

For each structure the appliance defines: read the store's own stored declaration, canonicalise both sides
(case, whitespace, `IF NOT EXISTS`, trailing `;`), compare. **On a match, nothing happens at all.** On a
mismatch: `DROP` the structure that was found, `CREATE` the one this appliance defines, rebuild it from the
content table **our** declaration names, then re-verify *both* halves — that the store now holds this build's
declaration, and (through `fts5Rebuild`) that the index agrees with the content table. Any failure is a
refusal. Then the finding is published, and `cmd/scd` writes it to the operator's log.

### 🚨 The two design decisions that were forced by things other than the property

1. **THE SCHEMA CUSTODY PUBLISHES ITS OWN FINDING, FROM ITS OWN FILE.** The obvious spelling is to widen
   `takeCorpusIndexCustody`'s `if len(finding.Diverged) > 0 { … }` to `|| len(finding.Redeclared) > 0`.
   **Those four lines are the verbatim anchor of `gates/corpus-index`'s
   `g-idx-e-the-repair-is-silent` mutant**, and editing them would have rotted a frozen mutant of a unit
   accepted the same day, to save a four-line function. Likewise nothing new is declared inside
   `takeCorpusIndexCustody` between `finding := …` and its `return nil`: that whole region is what
   `g-idx-e-the-index-is-rebuilt-unconditionally` deletes, and a variable left dangling there would have
   turned that mutant into a **compile failure**, which its own over-apply self-check does not catch — a
   mutant that rots silently while still reporting "applied". The rot perimeter was worked out **before** the
   first edit and is written down in `TODO-24SPILL-P31-builder.md`; the measured result is **0 rotted across
   the 15 units whose mutants touch these files** (§7).
2. **THE ATTACKER'S OWN DDL TEXT IS NOT IN THE OPERATOR'S SENTENCE** (`H-b71-4`). `.run/scd.log` is durable
   storage *outside* the seal and `H-b69-9` already records that `CorpusIndexFinding` reaches it deliberately.
   Composing a substituted `CREATE …` into that line hands whoever wrote it a chosen-plaintext write to a
   file the seal does not cover — **a `24SPILL`-family defect manufactured by the fix for one.** Every name in
   the sentence is a product constant.

---

## §3 `CONTRACT.md` §6's five obligations, answered in order

### §6.1 — what the appliance treats as the AUTHORITY, and where it lives

**`knowledge.Open`'s own schema, as the Go constant `corpusIndexDDL`, in the binary.** It is not merely *a*
copy of the declaration — `migrate()` executes that same constant to bring the structure into being, so it is
the definition itself.

It satisfies §3.2 (*whatever is compared against must not travel inside the artefact it certifies* —
`24SPILL-P27`'s law, fourth instance) because it is not in the store at all, and §3.5 (*it must not require
the operator to have anything*) because it is not in a file beside the store either. The attacker in every
arm of this unit holds a path to a database and nothing else; **there is no act available to that attacker
that changes what the binary says.**

### §6.2 — REFUSE, REPAIR or REPORT; and if it repairs, what it rebuilds FROM

**It REPAIRS and REPORTS.** §3.1 deliberately did not pre-commit this, and recorded the argument that the
brick case is weaker here than at `gates/corpus-index`. I agree with that argument and still repair, for a
different reason than the one §3.1 rebutted:

- **`CREATE VIRTUAL TABLE IF NOT EXISTS` LEAVES AN EXISTING DECLARATION ALONE.** So the day this product's
  fts5 declaration legitimately moves — a tokenizer, a column, a `prefix=` index — every mission sealed by the
  previous release carries a declaration that is not the running build's. A refusal turns a routine software
  upgrade into a fleet of bricked appliances, and the only operator remedy available today (`corpusLossRefusal`:
  *remove the store and the commitment*) **discards an intact record along with the corpus** (`H-b68-2`, open).
  `docs/00` §3: *"an unattended appliance that can destroy its own data on a misread signal is a worse failure
  than capture."* No honest ingestion run produces a substituted declaration — but an honest **release** does.
- **THE REPAIR READS NOTHING THE ATTACKER WROTE, STRUCTURALLY AND NOT BY LUCK.** It rebuilds from
  `corpus_chunk` — named by the *product constant*, never by the found declaration. `content='sc_shadow'` is
  not consulted, not parsed, not rebuilt from. This is the whole of §2 P2, and it is why the fix DROPs and
  re-CREATEs rather than repairing in place: a fix that noticed the DDL had changed and then rebuilt would
  have moved the defect one step and entrenched it. **Measured** (§4, probe 2): that spelling reds three arms.
- **AND THE SOURCE HAS ALREADY BEEN CHECKED.** At the boot seam `checkSealedCorpus` has put `corpus_chunk`
  beside the seal's own attestation of it and refused on disagreement; at the promotion seam `corpusExtent`
  has attested the rows the promotion itself just installed. Rebuilding a cache from a *checked* source is
  just the cache.

**And once the declaration is the appliance's own, `24SPILL-P30`'s content check is anchored on attested
ground for the first time.** The two fixes compose: `corpus_index.go` asks whether the index agrees with the
content table its declaration names, and this makes that declaration — and therefore that table — the
product's. Neither is sufficient alone; that is the finding, stated as a fix.

### §6.3 — a mission whose schema legitimately MOVED

Three cases, and only the first exists in this tree:

| case | what happens |
|---|---|
| **the declaration is today's** | one `sqlite_schema` row is read and compared against a constant. Nothing is written, no finding, no log line. Measured at **4–9 µs**, flat (§6.4). |
| **the declaration is a PREVIOUS RELEASE's** (a `migrate()` that moved it) | the structure is re-declared to the current definition and rebuilt from the attested corpus, and **the operator is told**. The mission keeps working. This is the case a refusal would brick, and it is why the answer is a repair. |
| **the declaration is nobody's** (the attack) | identical act, identical sentence. |

**⚠️ AND THE APPLIANCE CANNOT TELL THE SECOND FROM THE THIRD** (`H-b71-3`). It could: a list of every
declaration this product has *ever* defined would separate "the previous release's" from "nobody's", and the
sentence could then say which. **That list has exactly one element today, so building it now would be a
one-element census — a discrimination with nothing to discriminate, which is the shape that reads as covered
and measures nothing.** The moment the declaration first moves is the moment to build it, and the operator's
sentence says plainly, today, that the appliance *cannot tell which of the two routes was used*. That is the
honest version of not knowing.

`G-SCH-d` only drives the versions this tree has, and I am not claiming more than it measured: an honest
mission across two seal cycles and a legitimate re-provisioning through the product's own route.

### §6.4 — the measured cost on the boot path: **O(schema), and it is not close**

In-process on this box (best of 20 for the honest path; a corpus of ~70-character chunks):

| chunks | **declaration check (honest)** | whole `24SPILL-P30` custody, same store | re-declare + rebuild (the repair) |
|---|---|---|---|
| 0 | **8.7 µs** | 53 µs | 0.98 ms |
| 1 000 | **6.9 µs** | 2.8 ms | 5.2 ms |
| 20 000 | **4.4 µs** | 43 ms | 72 ms |

**It does not grow with the corpus, at all** — the three numbers differ by less than run-to-run noise, and the
20 000-chunk figure is the *smallest* of the three. It is one indexed `sqlite_schema` lookup and a string
comparison against a constant. Against `H-b68-3`'s O(corpus) attestation and `REPORT-24SPILL-P30-builder`
§6.4's measured 157 ms at 20 000 chunks, **this adds roughly one ten-thousandth of what is already there**,
and the finding's own note that it would be O(schema) is confirmed rather than repeated.

The repair path *is* O(corpus) — it is a rebuild — and it is not on the ordinary boot path.

### §6.5 — the three mutants owed, MEASURED rather than predicted

§6.5 asks for them to be named and for any that cannot be red to be said plainly. I did better than name
them: I wrote all three, ran them against the arms **in a scratch clone so the real tree was never dirty**,
and deleted them. Two of the contract's three predictions are right; **one is measurably wrong, and it is the
one the contract cares most about.**

| # | the mutant | contract predicts | **MEASURED** |
|---|---|---|---|
| 1 | the authority is a copy stored **inside the store** (§3.2's forbidden shape) | `G-SCH-a` catches it | **it depends entirely on WHEN the copy is written, and the contract does not say.** See below. |
| 2 | detect the substitution, then **repair by rebuilding from the current declaration** | `G-SCH-b` catches it, **`G-SCH-a` must NOT** | **`G-SCH-a`, `-b` AND `-c` all red.** The predicted discrimination does not exist. |
| 3 | check the declaration at the **OPEN seam only** | `G-SCH-c` catches it | **exactly `G-SCH-c` red, `-a`/`-b`/`-d` green.** Perfect. |

**Mutant 1 splits into two spellings and only one of them is a defect these arms can see.**

- *Boot-time record* — the copy is written into the store at the end of each custody pass and compared on the
  next boot: **all four arms GREEN, the mutant survives.** The attacker in these arms writes the declaration
  and nothing else, so the recorded copy still holds the honest DDL and the check still bites. §3.2 is
  violated in form and the arms cannot see it.
- *Seal-time attestation* — the copy is refreshed in `SealedStore.Close()`, i.e. it **actually travels inside
  the artefact it certifies**, which is what `24SPILL-P27`'s law is about: **`G-SCH-a` and `G-SCH-b` RED**,
  `-c` and `-d` green. This is the reddable one and it is the one worth writing.

**So §6.5's first owed mutant is writable — but only in the seal-time spelling, and the contract should say
so**, or a reviewer will write the boot-time one, watch it survive, and conclude the fix is weaker than it is.

**Mutant 2's prediction is the one I would change.** §2 P2's stated purpose is a discrimination — *"`G-SCH-b`
must catch it and `G-SCH-a` must NOT"* — and it is not there, for a measurable driver reason:
`INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild')` over the attacker's contentless `fts5(text)` index
**succeeds as a no-op** rather than erroring, so `G-SCH-a`'s decoy survives the "repair" and that arm reds too.
`G-SCH-b` is still the arm that forecloses the shape — but it forecloses it *alongside* `G-SCH-a`, not
*instead of* it. The contract's claim that P2 is the arm that decides the fix's shape is right; the claim that
it is the *only* one that would notice is not.

---

## §4 The delivery — measured once, then deleted

`CONTRACT.md` §5 bullet 1 names the delivery of a report as something these arms cannot see, and carries it as
reviewer-lane `H-r70-2`. My answer is REPORT, so I measured it rather than leaving it named: a throwaway test
in `package main` built the `G-SCH-c` artefact, promoted it through `SealedStore.ReopenCorpus`, and called the
**shipped consumer** `(*server).reportCorpusIndex` with the log captured.

```
scd: CORPUS INDEX DECLARATION WAS NOT THIS APPLIANCE'S AND HAS BEEN RE-DECLARED (24SPILL-P31) — at the
promotion of an ingested corpus, the sentence this store holds for the search index the citing path
resolves through (corpus_fts) was not the one this appliance defines. THE STRUCTURE WAS DISCARDED AND
RE-DECLARED from this build's own schema, then rebuilt from corpus_chunk — the table the APPLIANCE's
declaration names, never the one the found declaration named — and the result was re-verified against
both. […] This appliance put the structure back; it cannot undo the access, and it cannot tell you which
of those two routes was used. CHECK THE PROVENANCE OF THE INGESTED CORPUS AS WELL AS THE BOX.

citing path after the promotion: [chunk-0]        ← the victim, not the decoy
```

**It was deleted and is not in the tree.** It mounts a RAM scratch, and `PROVER99` records that a probe which
mounts a RAM scratch manufactures gate reds; a permanent one in `go test ./...` would be a hazard traded for a
convenience. What survives is this measurement and the argument, which is the honest form.

**⚠️ It is still not the full delivery.** It drives `reportCorpusIndex` directly, not `cmd/scd` booting from
`launchd` and writing `.run/scd.log` across two boots. That remains `H-r70-2`, and it belongs to the prover.

---

## §5 `## HOLES`

### 🚨 `H-b71-1` — THE REVIEWER'S r70 PASS IS UNFINISHED, AND I BUILT ON IT ANYWAY

**There is no `REVIEW-r70*.md` in this tree.** What exists is five `wip r70:` commits ending at `9c784601`,
and:

- `gates/corpus-schema/CONTRACT.md` cites *"REVIEW r70 §3"*, *"`REVIEW-r70` `H-r70-1`"* and *"`H-r70-2`"* as
  though the document were written;
- `gates/corpus-index/CONTRACT.md` change-log row 2 records a full **acceptance** ("mutant pass 4/4 RED, arms
  5/5 green") citing a review file that does not exist;
- `gates/scan-destination/g_cellc_effect_test.go` records *"REVIEW r70 §1, hand-back 2 of b69"*.

I took the unit because `PROMPT-BUILD` §0 forbids stalling and the gate directory is **committed and
complete** — four arms, a contract with a frozen change log, and a measured RED at HEAD. That was the right
call and I would make it again. **But the hand-backs r70 intended for me are not readable**, and two of the
things I most needed from it (`H-r70-1`'s widened `scan-destination` route, `H-r70-2`'s delivery recipe) are
cited to a document I cannot open. **Nothing in the loop notices an unfinished round**; a `wip` prefix is not
a state anything reads. That is the hole, and it is an operator-lane one.

### `H-b71-2` — the appliance still ADOPTS AND REPAIRS an fts5 index it did not define

`fts5Tables` still enumerates every `USING fts5` table in the store and `takeCorpusIndexCustody` still
integrity-checks and rebuilds each one. Under `P-a`'s own principle that is the wrong verb for a structure the
appliance never defined. I left it alone on purpose: it is **not on the citing path** (`Retrieve` names
`corpus_fts` literally), no arm drives it, and `gates/corpus-index` §5's new final bullet is the reviewer
explicitly refusing to gate the opposite. Widening past the contract to fix an unmeasured thing is how a gate
learns the implementation's shape. **Named so it is a decision, not an oversight.**

### `H-b71-3` — one historical declaration makes the version-move discrimination vacuous

§6.3 above. The list of "every declaration this product has ever defined" has one element; a one-element
census clears a name and measures nothing.

### `H-b71-4` — the attacker's DDL text is deliberately not reported

§2 decision 2 above. The operator is told *that* the declaration was substituted and not *to what*. The cost
is real; the alternative is a chosen-plaintext write to a file outside the seal.

### `H-b71-5` — `sqlite_schema` is read as text, and here that is the structure itself

`H-b69-6` recorded *"it is still a test on text"* as `fts5Marker`'s honest limit. **It is a strictly weaker
limit here, and the difference is worth stating rather than inheriting the caveat.** sqlite **re-parses**
`sqlite_schema.sql` to construct the virtual table on every open: for a vtab the stored statement *is* the
definition, so a declaration that reads as this appliance's **behaves** as this appliance's. There is no third
thing that could be right while the text is wrong. The residual runs only the other way — a declaration
meaning the same thing spelled differently is treated as foreign and repaired — and that costs one rebuild
and one log line.

### `H-b71-6` — 🚨 HAND-BACK: `gates/zeroize-staging` `G-STG-w` IS FLAKY, AND IT IS NOT MINE

```
--- FAIL: TestG_STG_w_TheDestructionResolvesTheFinalComponentThroughTheDirectoryItChecked
    G-STG-w FIXTURE FAILED: no attempt of 150 was ADMITTED — every call refused at the directory check
    and the destroying open was never reached, so nothing was ever resolved twice.
```

**Attribution, measured in two clean `/tmp` clones rather than argued:** at `9c784601` (before my first line
of code) the full package failed **2 runs out of 3** with this exact text; at my HEAD it fails similarly. It
passes every time when run alone with `-run TestG_STG_w`. **It is a pre-existing load-sensitive fixture, not a
regression of mine, and I have not touched it** — it is under `gates/`.

The arm's own guard is what fires: its swapper wins the race so consistently that the destruction is never
*admitted*, and the fixture correctly refuses to certify a window that never opened. That is the guard working
— but a guard that fires on two runs in three makes the unit's green a coin toss, and a coin-toss gate teaches
the loop to re-run rather than to read. **Remedy is the reviewer's:** either the swap cadence backs off until
at least one attempt is admitted, or the arm retries the admission budget instead of failing the fixture.

### `H-b71-7` — the `gofmt` perimeter is still open and is now three files, not six

`H-b69-10` recorded r68's cleared perimeter as 3 files against a tree of 6. Measured now across every tracked
non-gate `.go` file: **`cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`, `services/seal/seal_darwin.go`**.
`services/knowledge` is clean, including everything I wrote. Not repaired — reformatting a file is a candidate
rot event for every mutant anchored in it, and `verbs_prod.go` in particular is thick with them. Recorded so
the number does not have to be re-measured.

### `H-b71-8` — ⚠️ `gofmt` REWRITES `''` INSIDE A DOC COMMENT INTO A TYPOGRAPHIC QUOTE

Cost me a confusing `gofmt -l` hit on a file whose *code* was already formatted: a comment quoting the SQL
literal `coalesce(…, '')` gets silently rewritten to `coalesce(…, ”)` by the Go 1.19+ doc-comment formatter.
Worth knowing before someone concludes their tree is unformattable. Reworded rather than fought.

---

## §6 Where I think the contract is right, and the one line I would change

**Right, and worth saying:** §3.1's refusal to pre-commit the answer, with the argument recorded *and* the
counter-argument invited, is what made §6.2 above possible to write honestly. And splitting this from
`gates/corpus-index` rather than widening it was correct for a reason beyond the freeze — `G-SCH-b` could not
have existed inside a contract whose §3.1 had already blessed the rebuild shape.

**The one line I would change** is §6.5's parenthetical on mutant 2: *"`G-SCH-b` must catch it and `G-SCH-a`
must NOT, which is the discrimination §2 P2 exists for."* Measured false (§3.5 above): `'rebuild'` over a
contentless fts5 index is a successful no-op on this driver, so `G-SCH-a` reds too. The discrimination §2 P2
exists for is real, but it is between *shapes of fix*, not between *arms*. This is a `REPORT` argument, not an
edit: the row belongs to the reviewer at acceptance.

---

## §7 Everything that ran

```
go test -tags gate -count=1 -v ./gates/corpus-schema/          ok  31.955s   4 RUN, 4 PASS, no skip
go test -tags gate -count=1 -p 1 ./gates/corpus-index/         ok  43.003s   5/5, unchanged
go test -count=1 ./...                                         all green (whole non-gate suite)
go build ./... && go vet ./services/knowledge/                 clean
gofmt -l services/knowledge/                                   clean (H-b71-7 for the tree)
sh scripts/mutants.sh --exam-residue                           rc=0, no output
```

**Neighbouring frozen units, driven individually, one serial invocation:**

```
seal-corpus       ok 29.203s     seal-absence      ok 38.675s     seal-generation  ok 30.783s
seal-repair       ok 88.625s     seal-checkpoint   ok 17.725s     bounded-read     ok  6.223s
record-wiring     ok 21.561s     scan-destination  ok  0.493s     L2.2             ok  0.429s
L2.3              ok 30.349s     L2.4              ok  0.584s     L2.5             ok  0.271s
knowledge-spill   ok  0.984s     provision-reopen  ok  7.758s     hostile-job      ok  0.985s
durable-channel   ok  0.601s     remote-host       ok  4.602s     rest-plaintext   ok  4.675s
zeroize-plaintext ok  6.518s     zeroize-shred     ok  0.249s     SPINE s1–s6      ok
```

**The full tree, one serial invocation** (`go test -tags gate -count=1 -p 1 ./gates/...`):

```
72 ok, 1 FAIL

gates/antipattern   FAIL — A03, THE KNOWN COMMITTED LEDGER. **A03 LEDGER SIZE: 14, UNMOVED.**
                           Nothing I added is in it: the new surface is one unexported method, one
                           unexported function set and one field on an already-exported struct.
                           A04 green.
gates/zeroize-staging  ok 36.078s IN THIS RUN — and FAIL in 2 of 3 earlier runs, at my HEAD *and*
                           at 9c784601. That is H-b71-6, and the coin toss is the point of it.
```

**`--verify-applies`, one unit per invocation** (the root exits 0 having checked nothing), for every unit
whose mutants patch a file I touched, plus every unit whose mutants patch anything in
`services/knowledge/`:

```
corpus-index   4    L2.2          17    record-wiring    12    scan-destination  4
knowledge-spill 4   seal-checkpoint 5   provision-reopen  7    L2.1              8
L2.4           17   D0            84    L1.3              9    seal-corpus       5
seal-absence    6   seal-generation 5   seal-repair       7    bounded-read     11
zeroize-plaintext 22  zeroize-staging 34   hostile-job    8    rest-plaintext    5
remote-host    25   L2.3          19    L2.5              5

23 units, 328 recorded mutants: ALL STILL APPLY. ROT: ZERO.
```

**⚠️ One thing I got wrong and it is worth recording:** I ran two gate packages without `-p 1` and both went
RED — two packages mounting RAM scratches concurrently. `H-b60-12` is exactly this and I still did it. The
serial re-run is green. **A red from a parallel gate invocation is not evidence of anything.**

---

## §8 The state of the unit

`gates/corpus-schema` is **4/4 green** with the RED-before measured at `9c784601`. Its mutants do not exist
yet and cannot: three are owed at acceptance, all three have been **written, run and deleted** (§3.5), and
their measured verdicts — including the two places the contract's predictions are wrong — are above.

**I cannot declare this done.** Done is the gate green **plus** the reviewer's mutant pass, and the mutant
pass is what makes the green sufficient.
