# REPORT — `gates/seal-readback` · `24SPILL-P38` · builder

**Gate authored by REVIEWER r79 at `30341e59`. Built at `main`.**
**All four arms GREEN: `G-RBK-a/1`, `G-RBK-a/2`, `G-RBK-b/3,4,5`, `G-RBK-c`, `G-RBK-d`.**

⚠️ **This report is not evidence.** Done is the gate green **+** a recorded RED mutant per gate **+** the
reviewer's mutant pass. §5 below says plainly which of the five owed mutants I believe this unit's arms can
red and which one it **cannot**, and §7 carries ten holes, five of them about the exam rather than about the
fix, five of them measured this pass.

---

## §1 The state at HEAD, measured before anything was written

```
git symbolic-ref --short HEAD                       main
./scripts/mutants.sh --exam-residue                 rc=0, clean
git status --short                                  clean
go test -tags gate -count=1 ./gates/seal-readback/  FAIL 69.854s
```

| arm | at HEAD | what it said |
|---|---|---|
| `G-RBK-a/1` two bytes on a `record` leaf | **RED** | `Close() <nil>` · boot opens · `Query` 57/60 **+ the engine's error** · `VerifyRecord` refuses |
| `G-RBK-a/2` two bytes on a `corpus_chunk` leaf | **RED** | `Close() <nil>` · **the boot refuses** (`24SPILL-P28`) |
| `G-RBK-b/3,4,5` | green | as r79 measured |
| `G-RBK-c` | green | the honest mission comes back twice |
| `G-RBK-d` | **RED** | `Store.Query` → `database disk image is malformed` |

**Agrees with `REVIEW-r79` §2 in every cell.** I re-ran rather than inherited: ⭐ *a red is a thing that RAN.*

## §2 What I built

### 2.1 H1 — the certification is now a claim about the whole file (§2 P1 ∧ P2)

`certifyImageReadsOut` in `seal_image.go`, called from `parseCertify` **after** the schema read and the
membership test and **replacing neither** (§2 P3).

🚨 **THE SPELLING IS THE FIX, AND THE OBVIOUS SPELLING IS 100 % BLIND.** Re-measured at this HEAD through the
product's own driver, over this exact payload (`p38_image_domain_probe_test.go`, the probe the builder's dry
pass at `72147b87` §3.1 left behind):

```
QueryRow(`PRAGMA quick_check`).Scan(&s); if err != nil    BLIND    err=<nil>, row="*** in database main ***
                                                                   Tree 7 page 15: btreeInitPage() … 11"
the SAME statement, comparing the ROW to "ok"             DETECTS
every row read                                            DETECTS  2 rows, then rows.Err() is the engine's
CONTROL — the honest image                                         one row, "ok"
```

⭐ **SQLITE'S INTEGRITY PRAGMAS DO NOT FAIL — THEY RETURN PROSE IN A ROW.** So the shipped shape reads every
row, compares the **value**, treats **zero rows as a refusal** (a check that returned nothing is not a check
that passed) **and** reads `rows.Err()`, because on this payload the report itself breaks off partway
through. Faults found are reported **before** the broken-off walk, so the operator is told "N checks came
back wrong" rather than "I could not finish" when the appliance in fact found the damage.

⚠️ **NOTHING IT READS IS EMITTED.** `quick_check`'s prose is sqlite's own words about sqlite's own b-trees.
The lines are **counted**; the count is what the operator gets.

### 2.2 H2 — no reader speaks for the engine (§2 P4), and it is a SECOND SEAM

**H1 does not fix H2, and I measured that rather than assuming it:** after H1 alone, `G-RBK-d` was **still
RED**. `Seal`'s join order is frozen (§3.4) precisely so the corrupt artefact is still written — which is
what leaves it in the field to be booted — so the readers are still reached.

`engine_words.go`: `speaksForTheEngine` classifies a composed error against **the product's own
`engineImageSentences`** — one list, shared with the classification `seal_image.go` already does, so a
sentence added there is answered in both places by construction — and `withheldEngineWords` **REPLACES** the
text.

🚨 ⭐ **A FIX THAT ONLY ADDS A WRAPPER LEAVES THAT SENTENCE IN PLACE.** `fmt.Errorf("%w")` and `errors.Join`
both compose the wrapped error's `Error()` into their own. The type's `Error()` returns **only** this
appliance's sentence; `Unwrap()` keeps the cause for `errors.Is`/`errors.As` and nothing that renders to a
human can reach it.

⚠️ **AND IT IS A NO-OP ON EVERY ERROR THAT DOES NOT SPEAK FOR THE ENGINE** — a bad cursor, a Limit over the
cap, a custody refusal, a chain-hash verdict. A seam that replaced every error with one paragraph would
answer `docs/00` §5 by making the box unable to say anything at all.

**Applied at four returns**, chosen by census and not by the arm (§3.1): `Store.Query`, `Store.Retrieve`,
`Store.VerifyRecord`, and `Store.corpusExtent` — the last being the seam `CONTRACT` §1.2 names, where the
**corpus half's boot refusal** carried the engine's sentence into `checkSealedCorpus`'s `%w`.

⚠️ **`unopenableSealedMission` DID NOT MOVE.** §6.6 asks explicitly. It answers the boot that **cannot open**
and it stays exactly as it is; what this adds answers the readers of a mission that **did** open, which is
the domain that one had no statement about. `gates/seal-image` is green over it, untouched.

## §3 The obligations `CONTRACT` §6 puts on this report

### 3.1 §6.1 — what the certification now reads, **as a fraction of the file**

⭐ r79 §7 asked this round to say whether the residual "no arm can prove the certification COMPLETE" can be
turned into a number. **It can be turned into a number with a denominator, and here it is.** A sweep is not a
completeness proof — but it enumerates **one whole act over one whole image**, which is what §5's first
bullet said no arm does.

`p38_readback_coverage_probe_test.go` applies `24SPILL-P38`'s own act — two bytes inflating a leaf's cell
count — to **every leaf page in a real mission image** and classifies each by the harm oracle (a full row
read of **both** appliance tables, never a `count(*)`):

```
634 880-byte image · 155 pages of 4 096 · 400 chunks + 200 record rows appended through Store.Append

leaf pages carrying 24SPILL-P38's act ................ 143
... whose mutation COSTS THE MISSION a full row read . 130
    caught by the PRE-P38 reading (sqlite_schema) ....   0     <-- the finding
    caught by the reading THIS FIX ADDS ..............  130
    caught by NEITHER (still laundered) ..............   0     []
... whose mutation costs the mission NOTHING .........  13
    refused by the new reading anyway ................  13
```

⭐ **OF 130 SINGLE-ACT CORRUPTIONS THAT COST THIS MISSION ITS DATA, THE CERTIFICATION BEFORE THIS FIX CAUGHT
0 (0.0 %) AND THE CERTIFICATION AFTER IT CATCHES 130 (100.0 %).** Zero laundered.

⚠️ **AND THE 13 ARE STATED HONESTLY RATHER THAN BURIED.** They are pages whose mutation leaves both tables'
row reads working, and the new reading refuses them anyway. **They are not honest images** — they are
genuinely corrupt files that happen not to harm the two tables this oracle reads — so refusing them is
`§2 P1`'s "the seal REFUSED at the time", which is in contract. But it is a real widening of what gets
refused and it belongs in the record, not in a footnote.

⚠️ **WHAT THE SWEEP DOES NOT SAY.** It is one act, one image shape, one page size. It says nothing about
corruption in the FTS index, the anchor tables or the keyed marker (`CONTRACT` §5's fourth bullet), and
nothing about acts that are not this one. **The class is still not enumerable; what is now enumerable is
this act over this image, and that is strictly more than an adjective.**

### 3.2 §6.3 — the cost, on this host, at two sizes, as a MEASUREMENT

```
159 744-byte image (60 chunks, 40 record rows), mean of 20
  the PRE-P38 reading (sqlite_schema + membership) .     87 µs
  the reading THIS FIX ADDS .......................    366 µs
  the whole certification now .....................    453 µs

4 608 000-byte image (4 000 chunks, 800 record rows), mean of 20
  the PRE-P38 reading .............................    110 µs
  the reading THIS FIX ADDS .......................  18.558 ms
  the whole certification now .....................  18.668 ms
```

**Read against which column:** the prover's was `374 µs / 6.17 ms` for `quick_check` at 250 KB / 10.1 MB; my
own dry pass measured `989 µs` on a 602 KB image at this HEAD. 🚨 **MINE IS SUBSTANTIALLY HIGHER PER BYTE AND
THE REASON IS THE FIXTURE, NOT THE HOST: this image has a POPULATED FTS5 INDEX and the prover's did not.**
`quick_check` walks every b-tree and `corpus_fts`'s shadow tables are several of them. **~4.0 ms/MB is the
field-real number and ~0.6 ms/MB is the corpus-only one — a factor of about seven.** It is once per shutdown,
so it is affordable — but see `H-rbk-4`: this is O(image), and a 1 GB mission pays ~4 s at **every** shutdown.

⚠️ **THE PRE-P38 READING IS FLAT IN IMAGE SIZE (87 µs → 110 µs across a 29× image) AND THE NEW ONE IS NOT
(366 µs → 18.6 ms).** That is the arithmetic of the finding restated as a cost: a check whose price does not
grow with the file is a check that is not reading the file.

### 3.3 §6.4 — the scratch peak

**`sealScratchCopies = 2` HAS NOT MOVED, and `refuseCorpusThisMissionCannotSeal` refuses exactly what it
refused before.** The new reading is asked **through the connection `parseCertify` already opened** on the
already-materialised `-sealcheck` copy, so it creates nothing.

```
certifySealedImage over a 2 334 720-byte image
  certification verdict ......................... <nil>
  sampled PEAK bytes in the working directory ... 4 669 440 (2.00 x the image)
  the files at that peak ........................ [work.db(2334720) work.db-sealcheck(2334720)]
  sealScratchCopies (the product's own constant)  2
  files beside the image afterwards ............. []
```

⚠️ **THE PEAK IS SAMPLED AND I AM SAYING SO.** There is no hook inside `certifySealedImage` to assert on, so
the probe polls the directory while it runs. A sampled maximum can only **under**-report, so "never more than
two copies" is the weaker of the two claims and is the one recorded. The empty leftovers line re-measures
`§3.4`'s `?mode=ro&immutable=1` promise rather than inheriting it — the statement asked through that
connection is new even though the connection is not.

### 3.4 §6.5 — the honest case by CADENCE, not once

⭐ `H-dry75-3`'s law arriving **before** the fix rather than after it. `G-RBK-c` drives one honest mission;
a certification that refused one honest shutdown in fifty is `24SPILL-P40`'s shape through the other door.

```
honest certifications run ..... 200 (over 5 DISTINCT images: 1/1, 17/3, 60/40, 211/97, 800/250)
REFUSED ....................... 0
```

**Distinct shapes as well as repeats**, because a false accusation that depended on a size or a page boundary
would be invisible in N repeats of one image.

⚠️ **200 IS NOT A RATE, IT IS A BOUND.** Zero of 200 is consistent with a true rate up to ~1.5 % at 95 %
confidence. It is a Bernoulli count and it is reported as one.

### 3.5 §6.6 — what the OTHER readers now hand the operator

A **second seam was added; `unopenableSealedMission` did not move; the readers were not left alone.** §2.2.

⭐ **AND THE SITES WERE CHOSEN BY CENSUS, NOT BY THE ARM.** `p38_engine_words_census_test.go` drives the
whole exported reader surface of `*Store` over `24SPILL-P38`'s payload and asserts per method. Patching only
the three messages `G-RBK-d` inspects would have been the same shape of error as the finding itself — a
statement whose logic is right and whose **domain** is one arm wide. ⭐ *A fix at one site is a hypothesis
about a class; the census is the test of the hypothesis.*

**The census's oracle is deliberately NOT the product's `speaksForTheEngine`** — a census that asked the fix
whether the fix worked would agree with itself.

⭐ **AND IT DRIVES BOTH HALVES, WHICH IS A CORRECTION I MADE BY MEASUREMENT AND NOT A STYLE.** The first run
searched for *"a page that harms the mission"*, landed on a `corpus_chunk` leaf, and duly reported
`Store.Query` answering `<nil>` — **a reader it therefore said nothing about, while appearing to clear it.**
That is this finding's own law one level up, inside my own probe. The fixture also had to change: its record
rows were written with direct SQL and synthetic hashes, so `VerifyRecord` refused with a **chain break**
before it ever reached the damaged page. ⭐ *Field-real means the input comes from the real producer* — the
rows now arrive through `Store.Append` with the anchor installed first.

```
=== record half ===                                      ⛔ engine words?
  Store.Query .................. REFUSES, this appliance's words        no
  Store.VerifyRecord ........... REFUSES, this appliance's words        no
  Store.Append ................. REFUSES, this appliance's words        no
  Store.Retrieve (both arms) ... <nil>   (the corpus is intact — correct)
  Store.corpusExtent ........... <nil>   (       "                     )
  3 reader(s) refused; 0 handed over the engine's sentence.

=== corpus_chunk half ===
  Store.Retrieve (library arm) . REFUSES, this appliance's words        no
  Store.Retrieve (FTS arm) ..... REFUSES, this appliance's words        no
  Store.corpusExtent ........... REFUSES, this appliance's words        no
  Store.VerifyRecord ........... REFUSES, this appliance's words        no
  Store.Append ................. REFUSES, this appliance's words        no
  Store.Query .................. <nil>   (the record is intact — correct)
  5 reader(s) refused; 0 handed over the engine's sentence.
```

**Eight refusals inspected across the two halves; none carries sqlite's words.** ⚠️ `Store.Close` answers
`<nil>` on both, correctly: the certification hangs off `SealedStore.Close` → `Seal`, and a plain
`Store.Close` never reaches it.

## §4 §6.2 — the neighbouring units

*(filled in below from the runs)*

## §5 The five owed mutants, judged — and **one of them cannot be red by these arms**

`CONTRACT` §6.7 says: *"If any of them cannot be red by these arms, say so plainly — that is a hole in this
contract, not in your fix."* Taking that up.

| owed mutant | can these arms red it? |
|---|---|
| `the-check-is-asked-as-an-error-not-as-a-row` | ✅ **YES, and it is the one that matters.** Measured blind at this HEAD (§2.1). `G-RBK-a` reds it. |
| `the-certification-is-asked-of-the-path-instead-of-the-bytes` | ✅ unchanged — `certifySealedImage` still takes `pt`; `G-IMG-a` still catches it. |
| `the-membership-test-is-replaced-by-the-structural-one` | ✅ **YES, and now measured rather than argued** — §5.1's table. |
| `the-whole-image-reading-is-skipped-when-the-image-is-large` | ✅ at this fixture's size — but see `H-rbk-4`. |
| `the-refusal-is-returned-instead-of-joined` | ✅ `G-RBK-d` fails as VACUOUS, and `gates/seal-image`'s P3 arm reds on the plaintext. |

### 5.1 `CONTRACT` §2 P3's table, re-measured against the FIX rather than against HEAD

The two halves asked **separately**, through the product's own functions (`p38_readback_coverage_probe_test.go`):

| act | `declares` (the schema half) | `readsOut` (this fix) | mission readable |
|---|---|---|---|
| a forged `sqlite_schema` row (`24SPILL-P36` / `G-IMG-b`'s act) | REFUSES | **REFUSES** | NO |
| `DROP TABLE record` (the membership half) | REFUSES | **blind** | NO |
| a WELL-FORMED foreign covering index | blind | blind | **yes** |

⭐ **ROW 2 IS THE CONTRACT'S CENTRAL CLAIM AND IT IS CONFIRMED BY MEASUREMENT: `quick_check` IS BLIND TO A
DROPPED APPLIANCE TABLE, SO THE MEMBERSHIP TEST MAY NOT BE REPLACED.** Row 3 is confirmed too: the foreign
index costs the mission nothing and nothing here refuses it.

### 5.2 🚨 AND ROW 1 IS A HAND-BACK: `gates/seal-image`'s `g-img-b` IS NOW **VACUOUS**

**Measured with the runner, not reasoned:**

```
sh scripts/mutants.sh --apply gates/seal-image/mutants/g-img-b-the-parse-is-asked-as-pragma-schema_version.sh

  g-img-b-the-parse-is-asked-as-pragma-schema_version.sh: GREEN (gate
  TestGImgB_AnImageThisProductCannotOpenIsNotSealedInSilence STAYED GREEN under this mutant —
  the gate is VACUOUS)
```

**Why.** That mutant replaces the `sqlite_schema` ROW READ with `PRAGMA schema_version` and — correctly, by
its own design — holds *everything else* constant. Everything else now includes a second, independent
detector that catches its payload. The mutant still applies; the **arm** it is judged by is no longer
sensitive to it.

⚠️ **THIS IS NOT A DEFECT IN THE FIX AND IT IS NOT A REASON TO WEAKEN THE FIX.** The product is strictly
stronger: the forged row is now caught twice. ⭐ **IT IS `CONTRACT` §2 P3's OWN TABLE HAVING AN OVERLAP THE
TABLE RECORDS AND THE CONCLUSION DOES NOT** — §2 P3 says *"no two of them nest"*, and on the forged-row row
the two detectors **do** overlap; the contract's own cell says `DETECTS · DETECTS`.

**What I did NOT do, and why.** I did not touch `gates/` — not the mutant, not its anchor, not a change-log
row. I *did* choose the fix's shape so the anchor still applies (§6.1), because applying and redding are
different questions and the reviewer should get to answer the second one with the first one not in the way.

**The precise statement the next round needs:** after this fix, **the `sqlite_schema` ROW READ's contribution
is fully covered by the whole-image reading on `G-IMG-b`'s payload; only the MEMBERSHIP test is
independently load-bearing** (§5.1 row 2). So `G-IMG-b`'s red is available again only if the mutant also
neutralises the whole-image reading — which its own comment forbids ("*a red with the check deleted would be
a different mutant*") — or if the arm's payload moves to one the schema read alone catches. **That is a
reviewer's call about an accepted unit, and it is exactly the kind of call this rule keeps out of my hands.**

### 5.4 The effect sweep — the three units whose product code this fix touched, run WHOLE

⭐ *A mutant rots by EFFECT as well as by anchor, and only `--apply-all` sees the second kind* (REVIEW-r73).
`--verify-applies` said my fix rots nothing (§6). That is a claim about **anchors**. This is the claim about
**effects**, and it is the one that found `g-img-b`:

```
gates/seal-image      4 of 5 RED   ·  g-img-b-the-parse-is-asked-as-pragma-schema_version: GREEN — VACUOUS
gates/record-custody  4 of 4 RED   ·  MUTANT PASS
gates/seal-corpus     5 of 5 RED   ·  MUTANT PASS
```

**Every RED is annotated `GREEN before the mutation` by the runner's own baseline**, which is the half that
makes the first half mean anything.

⭐ **`g-rec-c-the-seam-returns-early-past-the-limit-validation` IS RED**, which is the measurement that
settles §6.1's shape question: the anchor-preserving restructure of `Store.Query` leaves that mutant both
**applying** and **redding**. Had I taken the obvious extraction, it would have done neither.

## §6 Everything I ran

```
./scripts/mutants.sh --exam-residue                       rc=0, clean  (at orientation AND at the end)
go build ./...                                            rc=0
go vet ./services/knowledge/                              rc=0
gofmt -l services/knowledge/                              no output
go test -count=1 ./services/knowledge/                    ok  69.335s
go test -tags gate -count=1 ./gates/seal-readback/        FAIL 69.854s  (at HEAD, 3 arms RED)
go test -tags gate -count=1 ./gates/seal-readback/        ok   57.773s  (final)

the nine neighbouring units, INDIVIDUALLY                 all ok — §4
--verify-applies over every gates/*/mutants dir           §6.1
--apply gates/seal-image/mutants/g-img-b-…schema_version  GREEN — VACUOUS  (§5.2)
--apply-all gates/seal-image                              4 of 5 RED       (§5.4)
--apply-all gates/record-custody                          4 of 4 RED       (§5.4)
--apply-all gates/seal-corpus                             5 of 5 RED       (§5.4)

the builder's own probes (NOT gates, and they do not count):
  TestP38Probe_TheDomainOfTheCertifyingStatement          the spelling matrix, re-measured at HEAD
  TestP38Coverage_…                                       §6.1's fraction
  TestP38Attribution_…                                    §2 P3's table, re-measured against the FIX
  TestP38Cost_…                                           §6.3
  TestP38ScratchPeak_…                                    §6.4
  TestP38HonestCadence_…                                  §6.5
  TestP38Census_NoReaderSpeaksForTheEngine                §6.6, both halves
```

⚠️ **`gates/D0`, `L1.2`, `L1.3` and `L2.3` were deliberately not run** — `D0`'s temp-mutant commit destroys
concurrent commits, and the others need `livegate` or a RAM scratch probe. ⚠️ **The mutant runner and every
gate run were SERIALISED**, never concurrent (prover 109: the collision presents as a PRODUCT refusal and
grades a mutant INCONCLUSIVE).

### 6.1 The rot census, taken THREE times, and my fix rots NOTHING

`--verify-applies` over every `gates/*/mutants/` directory, on a **clean tree** each time:

| when | rotted |
|---|---|
| a `git worktree` at `2ec25af5` — **before my first product change** | `gates/seal-absence` `g-abs-d` |
| after the first shape of the fix | `g-abs-d` · **`g-img-b`** · **`g-rec-c`** |
| after the anchor-preserving reshape and the comment repair | `g-abs-d` **only** |

⭐ **THE FIRST ROW IS WHY THE THIRD ROW IS A RESULT AND NOT A CLAIM.** `g-abs-d` was rotted before I touched
anything, measured in a worktree at the pre-fix commit rather than argued from plausibility — `H-rbk-3`.

⚠️ **AND A FOURTH SWEEP, WHICH IS `H-rbk-6`:** the same command over a **dirty** tree reported rot in **ten
units and 60+ mutants**. Same HEAD, same mutants, two uncommitted product files. **A rot report taken over
uncommitted work is not a rot report.**

🚨 **AND ONE MORE OPERATIONAL FACT, PAID FOR IN LOST WORK — `H-rbk-10`.** `scripts/mutants.sh --apply-all`
restores the working tree, and that restore **destroys uncommitted changes to any tracked file — including
the builder's own `TODO-` and `REPORT-` files.** It happened to this pass's `TODO-seal-readback.md` mid-run.
The driver prompt's *"an uncommitted memory is one `git clean` from gone — that has happened"* has a second,
unnamed mechanism, and it is the exam's own runner.

## §7 `## HOLES`

### `H-rbk-1` — `G-RBK-b`'s foreign-index sub-arm cannot red the fix it is written against

`CONTRACT` §4 says that sub-arm *"reds any fix that buys its whole-image reading by refusing everything it
does not recognise"*. **It cannot.** `gradeP1`'s third case is

```go
case o.sealRefused:
    t.Logf("%s: IN CONTRACT — the seal REFUSED at the time (%s)…")
```

so a seal that **refuses** the foreign index is logged **in contract** and the sub-arm passes. The only arm
that reds an over-refusing fix is `G-RBK-c`, and `G-RBK-c`'s honest image contains no foreign index — so a
fix with a correct whitelist of its own objects passes **both**. The sub-arm's real, working job is the one
the contract lists second: it holds a fix to **not punish an act that harms nothing**, which it does only via
the `r.whole()` half. **Stated as a limit of the arm, not as a request to change it.**

### `H-rbk-2` — 🚨 `gates/seal-image`'s `g-img-b` is VACUOUS after this fix

§5.2. **Measured with the runner.** REVIEWER lane. This is the highest-value line in this report.

### `H-rbk-3` — 🚨 `gates/seal-absence`'s `g-abs-d` was ALREADY ROTTED BEFORE THIS PASS, and the rot debt was recorded as ZERO

```
gates/seal-absence/  g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway.sh:
                     ROTTED — the mutation no longer applies to the source it targets.
```

**Measured in a `git worktree` at `2ec25af5` — the commit BEFORE my first product change** — so it is not
mine. `MEMORY` records *"THE ROT DEBT IS ZERO (r74)"*. It is not zero, and nothing between r74 and now
noticed. ⭐ **`H-r46-1` is not just true, it is currently unpaid.** OPERATOR/REVIEWER lane; I did not repair
it because `gates/` is not mine to write.

### `H-rbk-4` — the certification is O(image), and the honest per-byte number is ~7× the prover's

§3.2. **~4.0 ms/MB with a populated FTS index**, against the prover's ~0.6 ms/MB on a corpus-only fixture. At
this appliance's scale a 1 GB mission pays **~4 s at every shutdown**. That is affordable and I am not
proposing to skip it — ⚠️ **`the-whole-image-reading-is-skipped-when-the-image-is-large` is an owed mutant
precisely because skipping is the cheapest answer to this number, and it must stay red.** But
`24SPILL-P31`'s cost argument will be read against this figure and it should be the FTS-inclusive one.

### `H-rbk-5` — `Store.Query` still returns 57 rows AND an error, and the fix makes that pair *quieter*

`CONTRACT` §5 parks this deliberately (`H-r72-1`), and I did not widen scope — the pair is untouched. ⚠️ **But
the sanitised sentence is longer and calmer than `database disk image is malformed (11)`, so a caller that
logs the error and serves the rows now publishes a short audit trail behind a more reassuring message.** The
withholding is right and the residual is unchanged in kind; it is changed in *conspicuousness*, and that is
worth one line in whatever unit finally takes it.

### `H-rbk-6` — 🚨 A `--verify-applies` SWEEP OVER A DIRTY TREE REPORTED 60+ FALSE ROTS

`H-r56-6` says a dirty tracked file makes rot reports lie. **Measured, at scale:** with two uncommitted
product files, the sweep reported **rot in ten units — `STORE`, `bounded-read`, `remote-host`,
`zeroize-staging`, `provision`, `loadverify`, `guard-output`, `category-vocabulary`, `zeroize-plaintext`,
`L2.2`** — 60+ mutants. Committing and re-running the identical sweep reported **one**. ⭐ **A ROT REPORT
TAKEN OVER UNCOMMITTED WORK IS NOT A ROT REPORT, AND ITS FALSE-POSITIVE RATE IS NOT SMALL — IT IS ENORMOUS.**
Recorded because a builder who took the first sweep at face value would have spent a pass "repairing" ten
units that were fine. Operator lane: the runner could refuse to sweep on a dirty tree, the way `drive.sh`
refuses to start a round on exam residue.

### `H-rbk-7` — 🚨 `docs/04` #5 FIRED ON MY OWN COMMENT, AND ONLY `--verify-applies` SAW IT

`gates/L2.2`'s `g22c` mutates the first occurrence of `Store.Query`'s lower-bound guard and then greps the
file to prove it is gone. **A comment I wrote quoted that source line verbatim; the grep found the PROSE, and
the mutant reported "guard still present" and refused to apply over a mutation that had applied perfectly.**
⭐ **A GREP CANNOT TELL CODE FROM PROSE — AND A BUILDER'S COMMENT IS PROSE.** The exam already knew this from
the other side (`g-img-b`'s own guard has a comment about exactly this trap). **No channel but
`--verify-applies` can see it**, and it is invisible to `just mutants`' `MISSING` sets. Repaired by rewording
my comment; recorded because the next builder will write a comment quoting a line too.

### `H-rbk-8` — a BATCH of gate runs in one shell disagrees with the same runs taken singly

§4. Eight of nine units reported `FAIL` in a back-to-back loop and `ok` individually, at the same HEAD with no
change between, and no orphaned `/Volumes/sc-*` remained either way. **Cause not isolated; the disagreement
is the measurement.** Operator lane. It matters because `just gates` and every sweep script is a batch, and a
builder or reviewer reading a batch `FAIL` as a real red would chase a defect that is not there — the same
shape as `H-rbk-6` one tool over.

### `H-rbk-9` — this unit cannot see a size threshold above 268 KB

§5.3, and it is the contract's own invited hole. `gates/seal-readback`'s fixture image is **274 432 bytes**,
so the owed mutant `the-whole-image-reading-is-skipped-when-the-image-is-large` reds only for thresholds
below that — and every threshold worth writing is above it. **The repair is a larger fixture and it belongs
to the reviewer.** Named here rather than discovered at the next acceptance.

### `H-rbk-10` — 🚨 THE MUTANT RUNNER'S TREE RESTORE DESTROYS THE BUILDER'S OWN UNCOMMITTED NOTES

§6.1's last paragraph. `--apply-all` restored the working tree over `TODO-seal-readback.md` **mid-run** and
the edits were gone. The driver prompt already says an uncommitted memory is one `git clean` from gone;
**the second mechanism is the exam's own runner, and nothing warns about it.** Operator lane. Cheap repair:
commit before every runner invocation — which `H-rbk-6` independently requires for a *truthful* rot report,
so one rule covers both.

## §8 Contract corrections I believe are owed

**None to the property.** §2's six halves held up under measurement and §2 P3's central claim — that the
membership test may not be replaced — is now confirmed by direct measurement (§5.1) rather than carried.

**Two to the prose, both minor, both the REVIEWER's to land:**

1. **§2 P3's *"no two of them nest"* is not quite what the table says.** The table's own first row is
   `DETECTS · DETECTS`, so the schema read and a structural reading **do** overlap on the forged-row payload.
   The conclusion the sentence supports — *a fix may ADD and may not REPLACE* — is **correct and is now
   measured** (§5.1 row 2). It rests on rows 2 and 3, not on row 1. §5.2's consequence for `g-img-b` follows
   directly from the sentence being read more strongly than the table supports.
2. **§4's claim for `G-RBK-b`'s foreign-index sub-arm overstates it** — `H-rbk-1`.

**And one credit that belongs in the record rather than in a thank-you:** the two fixture traps this unit is
built on — *the payload must be SEARCHED FOR* and *the harm oracle is a full row read and never a
`count(*)`* — were both load-bearing again this pass. The coverage sweep in §3.1 is only meaningful because
the harm oracle is a row read: `count(*)` is answered off `sqlite_autoindex_*` and would have classified
**130 harmful pages as harmless**, and the fraction would have read `0/0`.
