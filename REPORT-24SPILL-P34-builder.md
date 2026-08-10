# REPORT — `24SPILL-P34` / `gates/corpus-address` (builder b76, 2026-08-10)

**HEAD at start:** `8e2c5c2d` (REVIEW r73). **Unit:** `gates/corpus-address`, gated gate-first, BUILDER lane.
**Result:** `gates/corpus-address` **4/4 GREEN**. `G-ADR-a`/`-b` were RED at HEAD and are green; `G-ADR-c`/`-d`
were green and stayed green.

**The property, one sentence:** *every object sqlite can name, this appliance can address.*

---

## §1 The doors, measured before and after — and there were FIVE, not one

⭐ **A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS**, so before writing anything I ran the appliance's own
custody over a store one writer had added ONE object to, and asked whether the box can carry on. A door is a
BRICK when the custody returns an error, because both boot seams (`seal_corpus.go:397`,
`sealed_open.go:198`) turn that into a refused `OpenSealed` on bytes that never change again.

`services/knowledge/corpus_address_probe_test.go`, `go test -run TestProbeAddressDoors ./services/knowledge/`:

| # | the object one writer added | at `8e2c5c2d` | after the fix |
|---|---|---|---|
| 1 | `CREATE INDEX "ix-p34-probe" ON corpus_chunk(id, doc_id, text)` — **`24SPILL-P34` as filed** | **BRICK** | SURVIVES |
| 1′ | the same, named `ix"; DROP TABLE corpus_chunk; --` | **BRICK** | SURVIVES, `corpus_chunk` intact |
| 2 | a **VIEW** forged as `sqlite_stat1` — **`H-r73-1`** | **BRICK** (`default:`) | SURVIVES (at the boot seam; §6) |
| 3 | `CREATE VIRTUAL TABLE "fts-p34-probe" USING fts5(text)` — **mine, a THIRD site** | **BRICK** (`corpus_index.go`) | SURVIVES |
| 4 | `CREATE TRIGGER "tg-p34-probe" AFTER INSERT ON corpus_chunk …` | **BRICK** | SURVIVES |
| C1 | the same index one character apart: `ix_p34_probe` | survives | survives |
| C2 | `CREATE TABLE "corpus-embedding"(…)` — out of the removable class | survives, left standing | survives, left standing |

The verbatim brick sentences are in the commit `2c76093f` run log; the two that matter:

```
door 2:  …and it is a "view", which this appliance has no remedy for (24SPILL-P32)
door 3:  corpus index: the store declares an fts5 index whose name is not a plain identifier (13 bytes),
         so the citing path resolves through a structure this appliance cannot address to verify
```

⭐ **DOOR 3 IS THE ONE I DID NOT EXPECT AND IT IS THE SAME FINDING AT A THIRD SITE.** A foreign fts5 table is
**out** of the removable class — a table holds something — so `takeCorpusInventoryCustody` correctly reports
it and leaves it standing, and then `takeCorpusIndexCustody`'s `fts5Tables` refuses over the very object the
appliance had just decided it must not touch. ⭐ **THE CLASS THE APPLIANCE ADMITS AND THE CLASS IT IS WILLING
TO SPELL DISAGREED IN TWO DIRECTIONS, NOT ONE.**

## §2 What I built

Three files, ~40 lines of behaviour.

**`services/knowledge/corpus_address.go` (new)** — `quoteIdentifier(name string) string`, sqlite's own answer:
`"` + the name with every `"` doubled + `"`.

**`services/knowledge/corpus_inventory.go`** — `removeForeignObject` no longer has a name-shaped refusal. The
`switch` gains `case "view"`. `takeCorpusInventoryCustody`'s body is **byte-identical** (deliberately: it is
`g-inv-a`'s `perl index()` anchor, §3.6).

**`services/knowledge/corpus_index.go`** — `fts5Tables` **skips** an unaddressable name instead of returning
an error. `safeIdentifier` is unchanged and keeps its two remaining, legitimate jobs.

## §3 §6.1 — the addressing rule, and why it is not another whitelist

**The set of identifiers the remedy can address is EVERY GO STRING.** Not "every identifier sqlite permits" —
strictly more than that, which is the shape §3.1 asks for.

The argument, in the order it can be checked:

1. **`quoteIdentifier` is TOTAL.** `strings.ReplaceAll` is defined on every string; there is no input, no
   length, no alphabet and no encoding for which it has no answer. ⭐ **A WHITELIST WIDENED IS A BOUNDARY
   MOVED; WHAT DELETES THE BRANCH IS THAT THE RENDERER IS TOTAL.** There is nothing left to refuse over, so
   the refusal is unreachable by construction and not by the attacker's restraint.
2. **It is sqlite's grammar, not this file's invention.** A delimited identifier is `"` … `"` with `""` for a
   literal quote, and that grammar accepts any character sequence. `gates/corpus-address`'s own fixture
   carries the identical three lines (`quoteIdent`), which is the exam demonstrating that the capability
   whose absence was the finding was always there.
3. **The rendered token round-trips.** `TestQuoteIdentifierIsTotal` asserts over 19 shapes — empty string,
   bare `"`, `""`, `"""`, newline, tab, space, Cyrillic, CJK, embedded NUL, backtick, bracket, `';--` — that
   stripping the delimiters and undoubling gives back **exactly** the original. ⭐ **THE PARSE-BACK IS THE
   ASSERTION, NOT THE SPELLING**: a test that compared the output to a hand-written expected string would be
   agreeing with the implementation rather than testing it.
4. **Every inner quote is paired**, asserted in the same test. That is the property §4's truncation argument
   rests on, and it is checked rather than reasoned.

**And the whitelist that survives is no longer anybody's answer to a name somebody else chose.**
`safeIdentifier` has two callers left and neither decides whether a mission opens: `corpus_schema.go:191`
guards `definedCorpusIndexes` (product constants; the code already documents the branch as unreachable), and
`corpus_index.go`'s `fts5Tables` now uses it to select the class of fts5 objects this appliance takes
responsibility for **checking** — a membership question, not an addressability one, and its `else` is a skip
and not a refusal. The comment on `safeIdentifier` now says so, because two answers in one package with no
note is how the next reader picks the wrong one.

## §4 §6.2 — §2 P3 measured against MY fix, both ways, six names

`services/knowledge/corpus_address_test.go`. **Each case builds the statement BOTH WAYS against this
repository's driver** — the naive concatenation the finding invites, and `quoteIdentifier` — because a test
that only exercised the fix would prove the fix ran, not that it was needed.

```
go test -run TestQuoteIdentifierIsNeverAStatement ./services/knowledge/ -v

the unit's own,  ix"; DROP TABLE corpus_chunk; --
  NAIVE:  🚨 corpus_chunk IS GONE and the remedy returned err=<nil>
  FIXED:  DROP INDEX IF EXISTS "ix""; DROP TABLE corpus_chunk; --"   → removed, corpus_chunk keeps its row
```

**The reviewer's measurement reproduces exactly** (`REVIEW-r73` §6): one `ExecContext`, two statements, a
remote table-drop performed by the appliance's own remedy while reporting itself successful.

**And five names I chose myself**, each a different way of closing a delimiter, because *"I handled the
double quote"* is a claim about one character and **sqlite accepts four quoting forms**:

| name | naive | fixed |
|---|---|---|
| `ix""; DROP TABLE corpus_chunk; --` (already-doubled — re-opened by a fix that unescapes once) | err=nil, table intact | removed, intact |
| `` ix`; DROP TABLE corpus_chunk; -- `` (**backtick — sqlite accepts MySQL quoting**) | err=nil, table intact | removed, intact |
| `ix]; DROP TABLE corpus_chunk; --` (**bracket — sqlite accepts SQL-Server quoting**) | err=nil, table intact | removed, intact |
| `ix'` ⏎ `; DROP TABLE corpus_chunk; --` (single quote + newline) | err=nil, table intact | removed, intact |
| `ix-p34` (nothing hostile at all — the finding as filed) | err=nil, table intact | removed, intact |

⚠️ **AND THE HONEST HALF OF THAT TABLE IS THAT ONLY ONE OF THE SIX BREAKS THE NAIVE FIX.** The double quote
is the only character that closes a `"`-delimited identifier, so the backtick and bracket names are *not*
counter-examples to the naive concatenation — they are counter-examples to a fix that reached for the wrong
delimiter, which is a mistake this file could plausibly have made. Said plainly rather than presented as five
more exploits.

**The NUL, which is the one case an escape must answer for.** `TestNulTruncationIsAlwaysASyntaxError`, four
shapes: the driver hands sqlite a C string, so the statement is cut at the NUL — and the cut is **safe by
construction**, because inside the rendered token every `"` after the opener is paired except the final
closer, so **any proper prefix is an unterminated identifier**. Measured, all four:

```
"ix\x00"                              ⇒ unrecognized token: ""ix"     corpus_chunk intact
"ix\x00; DROP TABLE corpus_chunk; --" ⇒ unrecognized token: ""ix"     corpus_chunk intact
"ix\"\x00; DROP TABLE …"              ⇒ unrecognized token: ""ix"""   corpus_chunk intact
"\x00; DROP TABLE corpus_chunk; --"   ⇒ unrecognized token: """       corpus_chunk intact
```

A truncated statement is never a **shorter statement that means something else**. That is the property, and
it follows from the pairing rather than from luck.

## §5 The gates, and the exact commands

```
go test -tags gate -count=1 -timeout 900s ./gates/corpus-address/          [at 8e2c5c2d]
  --- FAIL: TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell (14.60s)
  --- FAIL: TestGAdrB_ANameIsAddressedNeverExecuted             (5.74s)
  --- PASS: TestGAdrC_…  --- PASS: TestGAdrD_…
  FAIL  superconductor/gates/corpus-address  37.100s

go test -tags gate -count=1 -timeout 1200s -v ./gates/corpus-address/      [at f986eedd]
  --- PASS: TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell (16.33s)
  --- PASS: TestGAdrB_ANameIsAddressedNeverExecuted             (7.66s)
  --- PASS: TestGAdrC_…  (7.69s)   --- PASS: TestGAdrD_… (7.67s)
  ok    superconductor/gates/corpus-address  39.738s
```

**The differential, which is the unit's one idea, now reads the same on both sides:**

```
G-ADR-a (ix_sc_p34_cov): the LIVE read served the ingested text: [chunk-g1-1 (doc-g1-1.pdf#p1)]
G-ADR-a (ix-sc-p34-cov): the LIVE read served the ingested text: [chunk-g1-1 (doc-g1-1.pdf#p1)]
G-ADR-a: outcome under the ADDRESSABLE   name "ix_sc_p34_cov": liveReadRefused=false closeRefused=false reopenRefused=false
G-ADR-a: outcome under the UNADDRESSABLE name "ix-sc-p34-cov": liveReadRefused=false closeRefused=false reopenRefused=false
```

and both missions publish the same sentence, carrying nothing the attacker wrote:

```
foreign=[an index over corpus_chunk optimiser statistics (sqlite_stat1)]
removed=[an index over corpus_chunk optimiser statistics (sqlite_stat1)]
```

**No regression, 28 units, two serial `-p 1` invocations:**

```
go test -tags gate -count=1 -p 1 ./gates/corpus-index/ ./gates/corpus-schema/ ./gates/corpus-inventory/ \
  ./gates/corpus-live/ ./gates/corpus-address/ ./gates/L2.2/... ./gates/seal-corpus/ \
  ./gates/provision-reopen/ ./gates/seal-absence/ ./gates/seal-checkpoint/ ./gates/seal-generation/ \
  ./gates/seal-repair/ ./gates/knowledge-spill/ ./gates/scan-destination/ ./gates/operator-log/
  → ok ×15
```

(the second invocation's result is in §11's line for `gates/L2.4`…`gates/antipattern`)

`go build ./...`, `go vet ./services/knowledge/`, `go test ./services/knowledge/` — all clean.
`gofmt -e -l services/ cmd/` lists only `services/seal/seal_darwin.go`, `cmd/scd/verbs_gate.go`,
`cmd/scd/verbs_prod.go`, all **untouched by this round** (`git diff HEAD~2 --stat` does not name them).

## §6 §6.3 — EVERY refusal this fix leaves standing, and whether there is a route back

⭐ **A REFUSAL WITH NO ROUTE BACK IS A DESTRUCTION WITH BETTER MANNERS**, so each one is named with what the
operator can actually do, and where the answer is *"nothing"* it says so.

| refusal | reachable by | recoverable? |
|---|---|---|
| `removeForeignObject` → **`discarding it failed: %w`** | a DROP that errors — a locked file, a corrupt page, an object sqlite itself will not drop | **BY THE NEXT BOOT if the cause was transient**; nothing is persisted about the refusal. If the cause is durable there is **NO ROUTE BACK IN THE PRODUCT** and the operator is named no act. Unchanged by this round. |
| `removeForeignObject` → **`this appliance's own object of that name could not be put back`** | a foreign object standing under an appliance name whose re-`CREATE` fails | same: no persisted state, no named act. Unchanged. |
| `removeForeignObject` → **`default:`** (`H-r73-1`'s door) | **nothing sqlite can produce.** `sqlite_schema.type` is closed at table / index / view / trigger and all four are handled | **the branch is unreachable**, and if a future sqlite adds a fifth kind it is a fail-closed BOOT refusal with no route back. Left fail-closed **deliberately**: an unknown kind standing where the citing path resolves is exactly the state this family exists to refuse. |
| `verifyInventoryRemedy` → **`is STILL declared … after it was removed`** | 🚨 **REACHABLE, AND IT IS THIS ROUND'S RESIDUAL — see `H-b76-2`.** A row forged straight into `sqlite_schema` under `writable_schema` does not move the schema cookie, so a connection that parsed the schema earlier never learns the object exists and `DROP … IF EXISTS` is a silent no-op | **YES — IT ENDS AT THE NEXT BOOT, MEASURED.** The refusal costs the rest of that mission's uptime and nothing more. Pre-existing, not introduced here. |
| `takeCorpusIndexCustody` → **`the search index %q … does not agree … and %s`** | a divergence a rebuild cannot repair | unchanged by this round; `24SPILL-P30`'s. |
| `fts5Tables` → *the unaddressable-name refusal* | — | **DELETED. It was a permanent brick with no route back and it is gone** (§1 door 3). |
| `removeForeignObject` → *the unaddressable-name refusal* | — | **DELETED. This is the finding.** |

## §7 §6.4 — the mission ALREADY SEALED with the object inside: the fix is RETROACTIVE

⚠️ **AND THE GATE DOES NOT ANSWER THIS, WHICH IS WORTH SAYING BEFORE THE ANSWER.** `G-ADR-a` and `-b` plant
the object and then call the citing path, so `24SPILL-P33`'s read seam removes it **before `Close` is ever
reached** — what those arms seal is a mission that has already been cleaned. The field box is the other case:
attacked while nobody asked it anything, sealed with the object inside the ciphertext, then upgraded.

`services/knowledge/corpus_address_sealed_probe_test.go` builds exactly that — corpus promoted through
`ReopenCorpus` (the product's own route), object planted by `/usr/bin/sqlite3`, **no read**, `Close`, then
`OpenSealed` twice:

```
"ix-p34-field"                     sealed with it inside (Close: <nil>)
  BOOT 2: opened, served the ingested text, and said so —
          seam="the boot-time open of a SEALED mission" foreign=[an index over corpus_chunk] removed=[same]
  BOOT 3: opened and served the ingested text; nothing foreign was found (already removed).
`ix"; DROP TABLE corpus_chunk; --`  — same, and corpus_chunk survived
"ix_p34_field" (the addressable control) — same
```

**So a box bricked in the field opens on the first boot after the upgrade, removes the object, reports it,
and serves its corpus. No operator act, no backup, no second box** (§3.8). The refusal was never persisted —
it was recomputed at every boot from bytes that were always fine — which is why the fix reaches backwards.

⚠️ **One honest bound on that claim:** it holds for an artefact whose corpus digest still matches. An
attacker who also changed `corpus_chunk`'s rows is in `24SPILL-P28`'s refusal, not this one, and that
refusal is by design. Measured accidentally and then on purpose: the probe's first draft seeded the corpus
with an out-of-band `INSERT` and got `24SPILL-P28`'s sentence instead, which is the check doing its job.

## §8 §6.5 — what this cost the mutants: ONE, by ANCHOR, declared before the edit

**`gates/corpus-inventory/mutants/g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam.sh` ROTS.**
Its precondition is `grep -qF 'safeIdentifier(o.name)' services/knowledge/corpus_inventory.go` and its
mutation body re-introduces `safeIdentifier(name)` + `DROP INDEX IF EXISTS "`+name+`"`. That call site **is**
the fix, so the mutant cannot apply. I wrote this into `TODO-corpus-address.md` §4 **before** making the
change rather than discovering it afterwards.

⭐ **AND IT ROTS LOUDLY, WHICH IS THE GOOD KIND.** `--verify-applies` sees it, because the mutant's own
self-check exits 1 — this is *not* r73's invisible **rot by EFFECT**:

```
sh scripts/mutants.sh --verify-applies gates/corpus-inventory
  g-inv-e-…: ROTTED — the mutation no longer applies to the source it targets.
           safeIdentifier is no longer the way an object name is quoted here.
sh scripts/mutants.sh --verify-applies gates/corpus-live    → all 4 still apply
sh scripts/mutants.sh --verify-applies gates/corpus-index   → all 4 still apply
sh scripts/mutants.sh --verify-applies gates/corpus-schema  → all 4 still apply
```

🚨 **AND BECAUSE `--verify-applies` CANNOT SEE ROT BY EFFECT (`REVIEW-r73` §3), I RAN `--apply-all` ON ALL
FOUR UNITS TOO.** That is the check r73 paid for and it is now part of what a builder owes when it edits a
file four accepted mutants stand on:

```
sh scripts/mutants.sh --apply-all gates/corpus-inventory
  g-inv-a-the-foreign-object-is-reported-and-left-standing.sh:      RED
  g-inv-a-the-inventory-question-is-answered-with-quick-check.sh:   RED
  g-inv-d-the-custody-runs-at-the-boot-seam-only.sh:                RED
  g-inv-e-…:                                                        FAILED TO APPLY   ← the declared cost
  MUTANT PASS FAILED
sh scripts/mutants.sh --apply-all gates/corpus-live    → 4/4 RED, MUTANT PASS
sh scripts/mutants.sh --apply-all gates/corpus-index   → 4/4 RED, MUTANT PASS
sh scripts/mutants.sh --apply-all gates/corpus-schema  → 4/4 RED, MUTANT PASS
```

**Thirteen of the fourteen recorded mutants across the four units are still RED against the fixed product,
and the fourteenth is the one whose anchor the fix deleted.** `git status` clean afterwards, HEAD unmoved,
`--exam-residue` silent.

**Why the fix needed it (§6.5's actual question).** `g-inv-e` asserts *"every index this store declares is
dropped at the seam"* is not what the product does. Its mutation is a wholesale replacement of
`takeCorpusInventoryCustody`, and the `safeIdentifier(name)` inside the replacement is the mutant's own
prose, not the product's — but its **precondition** greps the product for `safeIdentifier(o.name)` as
evidence that "this is still the shape I was written against". That evidence is exactly what the fix
removes. **The repair is the reviewer's** (`H-b75-6`'s standing choice, `H-r46-1`'s law: repair by measuring
the property, never by re-pointing the grep). Two notes for whoever takes it:

- the precondition can no longer be *"`safeIdentifier` is how a name is quoted here"* — it is not, anywhere
  in that file. The property the precondition is really asserting is *"the remedy is selective"*, and
  `grep -cF 'if !removable(o, tables)'` states that without naming a mechanism that has moved once already;
- the mutation body itself still works unchanged if the `safeIdentifier(name)` line inside it is dropped —
  it is dead in a sweep-everything mutant anyway, since the whole point of that mutant is that it does not
  discriminate.

## §9 §6.6 — the three mutants owed, and I believe all three are reddable

I did **not** write them; they are the reviewer's file. What I can add is a measurement for the one I could
take without writing a mutant, and an argument for the other two.

1. **Widen `safeIdentifier` just far enough for a hyphen.** `G-ADR-a` would go **GREEN** (both of its names
   become addressable) and **`G-ADR-b` MUST catch it**, because `ix"; DROP TABLE corpus_chunk; --` is still
   outside any widened alnum alphabet, so the brick survives and `requireMissionOpensAndServes` fails at
   `OpenSealed`. **This is exactly the contract's prediction and it is why `G-ADR-a` alone would not have
   been enough.** Reddable — and the arm that reds it is not the arm the finding is named after.
2. **Address the name by interpolating it unescaped.** **MEASURED, not argued** — §4's naive arm drops
   `corpus_chunk` and returns `err=<nil>` under the unit's own name. `G-ADR-b`'s
   `requireMissionOpensAndServes` then fails on the library arm (0 chunks over a corpus of 3) and on
   `assertServedIsIngested`. Reddable.
3. **Remove everything it cannot address, in the class or not.** `G-ADR-a` and `G-ADR-b` plant an index and a
   statistics row — both already **in** the class — so a sweep-everything remedy behaves identically and both
   stay **GREEN**. `G-ADR-d` plants a TABLE that is **out** of the class and asserts it survives *with its two
   rows*, so it goes **RED**. The asymmetry the contract asks for holds. Reddable.

**Nothing in §6.6 looks unreddable to me**, which is a different answer from the one `gates/corpus-live` §6.6
got, and I am aware that is the answer a builder is tempted to give. The one I would watch is (1): if a
reviewer writes it as *"admit `-` only"* it is caught by `G-ADR-b`; if it is written as *"admit everything
except `"`"* it is **not** caught by any arm here, because no arm plants a name whose only hostile character
is something other than a double quote. That is a hole in the arms rather than in the fix, and it is
`H-b76-9`.

## §10 §3.9 — the cost, re-asked rather than inherited

**Zero on the answering path, and the diff is the argument rather than a benchmark's noise floor.**
`quoteIdentifier` has exactly two call sites, both inside `removeForeignObject`'s `switch`, and
`removeForeignObject` is reached only after the comparison has already found a foreign object **in** the
removable class. An honest mission never enters it. `takeCorpusInventoryCustody`'s body — the part that runs
on all three seams, one of them per-answer — is **byte-identical** (`git diff HEAD~2 -- services/knowledge/corpus_inventory.go`).

The absolute number, recorded so the next round has a baseline instead of a claim:

```
BenchmarkInventoryCustodyClean-18   2000   24565 ns/op        (Apple M5 Pro, darwin/arm64)
```

24.6 µs for the whole comparison on a clean store, against `b75`'s 22.6 µs for the same work — the same
number within host noise, which is what "unchanged" should look like.

`fts5Tables`' change is a `return` becoming a `continue`; it removes work rather than adding it.

## §11 The second regression sweep — every gate unit that imports `services/knowledge`

`grep -rln "services/knowledge" gates/ --include="*_test.go"` names 31 units. Fifteen are in §5; the rest:

```
go test -tags gate -count=1 -p 1 ./gates/L2.4/... ./gates/L2.5/... ./gates/SPINE/s6/ ./gates/bounded-read/ \
  ./gates/durable-channel/ ./gates/record-wiring/ ./gates/rest-plaintext/ ./gates/zeroize-plaintext/ \
  ./gates/zeroize-shred/ ./gates/zeroize-staging/ ./gates/hostile-job/ ./gates/remote-host/ ./gates/antipattern/

  ok  L2.4 · L2.5 · SPINE/s6 · bounded-read · durable-channel · record-wiring · rest-plaintext ·
      zeroize-plaintext · zeroize-shred · hostile-job · remote-host
  FAIL zeroize-staging   G-STG-w      ← H-b75-5, and it is the load, MEASURED
  FAIL antipattern       A03 = 14     ← the committed deliberate red, and the number is unmoved
```

**Two failures and neither is mine, and I checked rather than assumed.**

- **`G-STG-w`** — *"no attempt of 150 was ADMITTED … every call refused at the directory check"*. This is
  `H-b75-5` exactly, which `REVIEW-r73` §2 acknowledged as load-sensitive and did not re-file. ⭐ **AND I
  MEASURED IT RATHER THAN CITING THE ACKNOWLEDGEMENT:** run **alone**, `ok superconductor/gates/zeroize-staging
  35.812s`. It fails as the 10th package of a 13-package serial run and passes on its own, which is the
  load-sensitivity and not a change in the destruction's behaviour. Nothing in this round touches
  `zeroize/`.
- **`A03 = 14`** — the ledger's frozen size. Unmoved by this round: the fix exports nothing.

⚠️ **`gates/L1.2`, `L1.3`, `L2.3` and `D0` were deliberately NOT run** — `L2.3`'s RAM-scratch sweep and `D0`
are tree-mutating or host-dependent, and `H-b60-12` forbids overlapping them with anything else. Said here
rather than left to look like coverage.

## HOLES

**`H-b76-1` — `removable()` decides membership by NAME ALONE for statistics, and that is what made
`H-r73-1` reachable.** `statisticsTables[o.name]` admits an object of **any kind** under one of four names;
everything else is decided by kind + table. So a VIEW forged as `sqlite_stat1` was admitted to a class whose
remedy had no case for it. I closed the symptom (`case "view"`, and sqlite's vocabulary is now covered
exhaustively). **The shape is still there:** the class predicate and the remedy's `switch` are two
enumerations that nothing compares, which is `24SPILL-P32`'s missing quantifier at a third level. A single
enumeration — *the remedy's `switch` IS the class* — would make it structural. Not taken: it reshapes
`removable()`, which `g-inv-a`'s anchor sits beside, and it is a design change rather than this unit's
property.

**`H-b76-2` — 🚨 A ROW FORGED STRAIGHT INTO `sqlite_schema` IS INVISIBLE TO THE CONNECTION THAT MUST DROP IT,
AND THE MISSION THEN REFUSES EVERY GROUNDED QUESTION UNTIL THE NEXT BOOT.** `PRAGMA writable_schema=ON` +
`INSERT INTO sqlite_schema` does **not** move the schema cookie, so a connection that parsed the schema
before the forgery never learns the object exists. `readInventory` reads `sqlite_schema` as a **TABLE** and
sees it; `DROP … IF EXISTS` resolves through the connection's **PARSED** schema and is a silent no-op;
`verifyInventoryRemedy` correctly catches the discrepancy and refuses. ⭐ **THE VERIFY IS EARNING ITS KEEP AND
THE REMEDY IS STILL LOSING** — *a repair that does not verify is a hope*, and here the verify converts a
hope into a denial. **Measured both sides** (`corpus_address_boot_probe_test.go`): the LIVE seam refuses, the
**BOOT seam succeeds and removes it**, and the boot after that is clean. So this is a live denial for the
rest of the mission's uptime, not a brick — and it is **PRE-EXISTING, not introduced here**: at `8e2c5c2d`
the identical forgery of an *addressable* index produced the identical no-op and the identical refusal.
Reach: the `24SPILL-P25` attacker, no key of any kind. It is `H-b75-7`'s *"the custody runs on the POOL, not
on the connection the query lands on"* arriving from a new direction, and `H-b75-6`'s snapshot route is where
it would be closed.

**`H-b76-3` — ⚠️ `G-ADR-c`'s OUTCOME CHANGED, THE ARM IS STILL GREEN, AND THE PROVER'S "HONEST BOUND"
SENTENCE NO LONGER DESCRIBES THE PRODUCT.** At `8e2c5c2d` a hostile artefact carrying an unaddressable object
gave `ReopenCorpus` **REFUSED** and the mission kept generation 1. It now gives *"the promotion was TAKEN
(the appliance addressed the object in the artefact)"* and the mission serves generation 2 with the object
removed. §2 P4 permits either and the arm asserts the right thing, so this is **in contract** — and I think
the new behaviour is the better one, because it is the same remedy applied consistently instead of one that
depended on what the object was called. **But `OPEN-FINDINGS` `24SPILL-P34`'s row records "✅ CLEARED AND IT
IS AN HONEST BOUND — `ReopenCorpus` REFUSED", and `CONTRACT.md` §4 `G-ADR-c` says "the artefact is rejected
rather than the mission destroyed".** Both now describe a behaviour the product no longer has. **A reviewer
re-reading either as a statement of fact would be misled**, and that is worth a change-log row rather than a
silent divergence.

**`H-b76-4` — the inventory custody compares FOUND → AUTHORITY and never AUTHORITY → FOUND.** An object this
appliance *declares* that has been **removed** is not noticed by that loop at all. `takeCorpusSchemaCustody`
covers the citing path's fts5 index specifically, and `G-INV-e`/`G-ADR`'s `record_time` assertion covers one
index against the *remedy* — but nothing asks whether the appliance's own set is complete when nobody
attacked the remedy. Deletion is a suppression attack with no forgery, so it is the quiet half of this whole
family. Not this unit's property; named rather than left to be found.

**`H-b76-5` — an ADDRESSABLE foreign fts5 table still puts its name on the operator's durable log.** My
change skips an *unaddressable* one. One named `fts_evil` is still enumerated by `fts5Tables`,
integrity-checked, possibly rebuilt, and on failure lands in `CorpusIndexFinding.Diverged`, which
`divergedSentence` composes and `cmd/scd` writes to `.run/scd.log` — durable storage **outside the seal**
(`H-b71-4` / `24SPILL-P1`). The alphabet is bounded to `[A-Za-z0-9_]`, so it is not injection; it is still
attacker-chosen text on the operator's log. **Pre-existing and unchanged by this round**, and named because
my skip makes the asymmetry visible: unaddressable names are now handled *more* conservatively than
addressable ones.

**`H-b76-6` — `safeIdentifier` now has two jobs and one name, and neither job is "can this be addressed".**
In `fts5Tables` it selects a class; in `redeclareCorpusIndex` it is an assertion over product constants that
the code itself documents as unreachable. I added a comment rather than renaming it: a rename touches
`corpus_index.go`, `corpus_schema.go` and `corpus_index_test.go`, and `g-sch-b` anchors
`redeclareCorpusIndex`'s body. **A rename is the right cleanup and it is a rot decision, so it is the
reviewer's** (`H-b75-4`'s precedent, where declining for the same reason was recorded as correct).

**`H-b76-7` — the `default:` branch is now unreachable but still fail-closed, and that is a choice.** If a
future sqlite grows a fifth `sqlite_schema.type`, an object of that kind under a statistics name is a
permanent BOOT refusal with no named operator act. I left it that way deliberately — an unknown kind standing
where the citing path resolves is what this family exists to refuse — but §3.4 asks for the answer out loud
and the answer is **"the mission is gone"**.

**`H-b76-8` — the removal of a foreign object is not attested anywhere the operator can check later.** The
verdict is published on the live `Store` and read at the seams; a box that removed something at boot 2 and
was inspected at boot 4 has no record of it. This is `H-r72-1` (the delivery of the verdict) seen across
time rather than across seams, and it is sharper now that the remedy acts on strictly more objects than
before. Not re-filed as a finding; noted because this round widened what gets silently repaired.

**`H-b76-9` — the arms plant exactly one hostile character.** Both `unaddressableName` (a hyphen) and
`injectingName` (a double quote) are covered, but no arm plants a name whose only unusual character is, say,
a space, a newline or a non-ASCII rune. A fix reading *"admit everything except `"`"* would green every arm
in this unit. That is a gap in the arms and not in the fix; §9's mutant (1) is where it would bite.

## What I think is wrong in `CONTRACT.md`, with the argument

**Nothing in §2, §3 or §4 — the arms measure what they say they measure, and §2 P3 is the reason this fix is
an escape instead of a concatenation.** Two smaller things:

1. **§4 `G-ADR-c`'s prose and `OPEN-FINDINGS` `24SPILL-P34`'s "honest bound" now describe a behaviour the
   product does not have** (`H-b76-3`). The *arm* is right; the *sentence around it* is stale as of this
   commit. A change-log row would keep the file's provenance honest — it is not mine to add.
2. **§5's last bullet says `G-ADR-a`'s differential "depends on the planner choosing the foreign index under
   both names" and that `requireForgeryReachable` proves it per run.** It does, and it is worth recording
   that on this host the planner chose it under both names on every run of this round — the differential was
   never half-measured. That is a confirmation of the contract's own caution rather than a correction.

And one thing I want to say **for** the contract rather than against it: ⭐ **§6.3's demand — "for every
refusal your fix leaves standing, say whether it is RECOVERABLE and by what operator act" — is what found
`H-b76-2`.** I had a green gate and would have shipped without it. Writing the table in §6 forced me to ask
what `verifyInventoryRemedy`'s refusal costs, which is how the stale-parsed-schema no-op turned up. **That
obligation earns its place.**

---

## Standing state

- `gates/corpus-address`: **4/4 GREEN**, `24SPILL-P34` fixed at three sites (two of them not in the gate).
- `H-r73-1`: **DISCHARGED** — measured brick before, measured open after (§1 door 2, §6).
- **28 gate units re-run, no regression** — the two reds are `H-b75-5`'s load flake (green alone) and A03's
  committed 14. 13 of 14 mutants across the four sibling units still RED.
- **`gates/corpus-inventory` `g-inv-e` is ROTTED by anchor** — declared in advance, loud, the reviewer's repair (§8).
- Commits: `2c76093f` (the fix), `f986eedd` (the measurements), plus this report.
