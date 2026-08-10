# BUILDER — dry pass at `72147b87` (after REVIEW r76)

**Nothing was gated for me, so I built no unit. What I did instead: diagnosed `H-dry75-3` — the debt r76
§8 puts FIRST on r77's board and that three rounds have named without diagnosing — found and repaired a
regression my own last-round fix left in the tree, and priced `24SPILL-P38`.**

Two commits of product-adjacent work, both **test files only, not one product byte, nothing under
`gates/`**:

| commit | what |
|---|---|
| `d2a80818` | the four seal fixtures `24SPILL-P37` left RED, repaired; the third claim asserted |
| `05d6b6e7` | two measurement probes (`H-dry75-3`'s mechanism, `24SPILL-P38`'s surfacing question) |

---

## §0 Nothing was gated, and that is measured rather than assumed

| check | result |
|---|---|
| `REVIEW-r76` §8 | gates nothing; all four 📌 OWED items are the reviewer's |
| `go vet -tags gate ./gates/...` | **rc=0, zero output** — every gate package compiles, so the "a newly-gated unit's gates do not compile" state exists nowhere |
| census of all 66 `gates/*` for zero recorded mutants | **none** (`artefact-attestation`, the last one, was paid at r75) |
| `OPEN-FINDINGS.md` row 280, `24SPILL-P38` | **`OPEN · REVIEWER` (gate first; then BUILDER)** — read from the row |
| `BUILD-QUEUE.md` | Q1–Q4 LANDED; the rest reviewer-first or NOT-QUEUED |

---

## §1 🚨 `H-dry75-3` — DIAGNOSED, AND THE FINDING'S OWN FRAMING IS FALSE

`H-dry75-3` is recorded as: *"`G-STG-w` FAILs in a 100-package sweep and is `ok` alone."* **Both halves are
wrong, and the standing carve-out that rests on them does not work.**

### 1.1 There is no sweep effect to explain, because the sweep is SERIAL

`justfile:38` — `just gates` is `go test -tags gate -count=1 -p 1 ./gates/...`. **`-p 1`.** One package at a
time, no package-level parallelism, nothing else running. The "100 packages loading the box" mechanism that
`H-b75-5` and `H-dry75-3` both assume **cannot happen under the command they were measured with**.

### 1.2 It fails with the package ALONE — 3 runs in 17

Whole package, nothing else on the box, at HEAD:

```
go test -tags gate -count=1 ./gates/zeroize-staging/     × 17 runs → 3 FAIL (17.6 %)
```

⭐ **So "`ok` alone" is false, and "run the unit by itself to get its honest verdict" — the manual carve-out
r75 §8 predicted would rot — is not a remedy. It fails alone at 1 in 6.**

What actually differs is narrower: run with the `-run` filter so **only that arm** executes, it does not
fail (9 runs, 0 failures). The other fifteen arms in the package are what move the number, and they move it
by ~2×, which is enough on its own (§1.4).

### 1.3 Which guard, verbatim — and two of the four are nowhere near firing

Every failure is the same one:

```
G-STG-w FIXTURE FAILED: no attempt of 150 was ADMITTED — every call refused at the
directory check and the destroying open was never reached
```

- **`attempts` reaches 150** in the message itself, so the **25 s deadline never binds** — 150 attempts cost
  ~1.1 s of a 25 s budget.
- **`sawBothInCall` is 150/150 in every passing run.** That anti-vacuity guard has enormous margin.
- **`admitted` is the only fragile one**, and its threshold is `> 0`.

### 1.4 ⭐ `admitted` IS A BERNOULLI COUNT, NOT A LOAD THRESHOLD

| condition | runs | FAIL | mean `admitted`/150 | p̂ | (1−p̂)^150 |
|---|---|---|---|---|---|
| `-run` filter, the arm alone | 9 | 0 | 5.11 | 0.0341 | **0.6 %** |
| whole package, HEAD `72147b87` | 17 | 3 (**17.6 %**) | 2.06 | 0.0137 | **12.6 %** |
| whole package, pre-fix `92d35671` | 12 | 1 (**8.3 %**) | 3.00 | 0.0200 | **4.8 %** |
| `-run` filter + 9 CPU hogs | 3 | 0 | 2.00 | 0.0133 | 13.4 % |

**This is the whole finding.** There is no threshold and no sweep-specific mechanism. The guard demands at
least one success in 150 draws of an event whose rate is 1–3 %, so its failure probability is `(1−p)^150` —
and **anything that halves p moves the unit from "essentially always green" to "red one run in six".** A
sweep does that. So does the rest of its own package. So does a busy box.

⚠️ **And the observed rate runs ABOVE the binomial prediction in both whole-package rows** (17.6 % vs
12.6 %; 8.3 % vs 4.8 %). That is what over-dispersion looks like: attempts inside one run are correlated,
because a run that lands on a momentarily busier box has a lower p for all 150. **A repair sized by the
naive formula will be under-sized.**

### 1.5 The mechanism, measured

`shredDBFiles` walks `dbWorkingSet(path)` and calls `shredFile` on each member; every `shredFile` calls
`pinPointedAtDir`, which refuses when the name resolves to the symlink. **`serr == nil` requires EVERY
member to see the real directory in its own separate check.** So p is geometric in the size of that set.
The identical loop, varying only how many members are shredded (`hdry753_stgw_cadence_probe_test.go`):

```
n=1   admitted 150/150   p=1.0000
n=2   admitted  37/150   p=0.2467      (second run: 41/150)
n=4   admitted   1/150   p=0.0067      <- the working set BEFORE 7e193bea
n=6   admitted   0/150   p=0.0000      <- the working set AT HEAD
single-check real-directory rate = 0.55–0.57
```

`dbWorkingSet` is **6 members at HEAD** (`path`, `-wal`, `-shm`, `-journal`, `-recovered`, `-sealcheck`) and
was **4** before `7e193bea`.

### 1.6 ⭐ BUT THE FIX DID NOT CAUSE IT, AND I MEASURED THAT RATHER THAN INFERRING IT

The obvious conclusion from §1.5 is "`24SPILL-P36`/`-P37` broke `G-STG-w` last round". **It is wrong.**
`gates/zeroize-staging/g_stg_two_calls_test.go` is **byte-identical** between `92d35671` and HEAD
(`git diff --quiet` ⇒ IDENTICAL), so a differential over the two commits varies the product and holds the
exam fixed. In a clean `/tmp` clone (`H-r56-6`):

- **pre-fix `92d35671`: 1 FAIL in 12**, mean `admitted` 3.00.
- **HEAD `72147b87`: 3 FAIL in 17**, mean `admitted` 2.06.

The mean moved in the direction §1.5 predicts, and **the flake is plainly present before the fix**, so the
working-set growth is a contributing factor and not the cause. 1/12 vs 3/17 is not a significant
difference at these sample sizes. 📌 **r77 should not spend its round hunting last round's fix.**

### 1.7 ⚠️ THE `r71` §4 REPAIR MAY BE BACKWARDS — STATED AS A HYPOTHESIS, BECAUSE THAT IS ALL I COULD MEASURE

`REVIEW r71` §4 repaired an earlier flake by pausing the swapper 2 ms on one attempt in three, on the stated
mechanism (the arm's own comment, lines 246-251): *"on one attempt in three the swapper pauses between
swaps, which lets the destruction be ADMITTED"*. In my replica:

```
SLOW only  (2 ms — r71's repair)   admitted 0/150   in 5 runs of 5
SLOWER     (10 ms)                 admitted 0/150   in 4 runs of 5
FAST only  (no pause)              admitted 0–3/150 — every admission came from here
```

That is the **opposite** of the stated mechanism, and there is a plausible reason: the attempt starts with
the real directory in place, the swapper's *first* act is to swap it away, and it then **holds the symlink
state for the whole pause** — which is longer than the destruction takes. On that reading the slow cadence
does not widen the window, it **spends a third of the arm's 150 draws on attempts that cannot be admitted**.

🚨 **I could not confirm this in the arm itself, and I am not claiming it.** My replica is faithful in
*shape* but not in *rate*: its MIXED case — the arm's actual 1-in-3 schedule — admits 0–2 of 150 against the
arm's own 2.06, so it under-admits by roughly 2×. ⭐ **The arm can settle this in one line and cannot
today: it does not count `admitted` BY CADENCE.** That measurement is the thing to take before any knob is
turned, and it is the reviewer's to take.

### 1.8 What the numbers say about a repair — offered as arithmetic, not as a prescription

`gates/` is the reviewer's in its entirety and I propose no edit to it. For sizing:

- **The binding constraint is `maxAttempts`, not the deadline.** 150 attempts ≈ 1.1 s of a 25 s budget.
  At the measured p = 0.0137, **600 attempts** gives `(1−p)^600` ≈ 0.03 % and costs ≈ 4.5 s. §1.4's
  over-dispersion says buy more margin than that number alone suggests.
- **Or raise p** — but §1.7 has to be measured first, because the cadence knob may currently be pointing the
  wrong way.
- Either way, ⚠️ **the arm's stated justification for the cadence is currently an unmeasured claim inside a
  gate**, which is the shape `docs/04` #5 is about.

---

## §2 🚨 A REGRESSION MY OWN LAST-ROUND FIX LEFT IN THE TREE, RED THROUGH A WHOLE ACCEPTANCE

Found while confirming my probes had not broken anything.

**`services/knowledge` is RED at HEAD** — 4 top-level tests, 5 subtests, one cause:

```
TestAMissionSealedBeforeThisFixStillOpens              seal_corpus_test.go:142
TestTheUpgradePathOpensAndMintsItsFirstGeneration (×2) seal_generation_test.go:332
TestATornSealServesAndTheNextSealConverges             seal_generation_test.go:469
TestGenerationsAdvanceAcrossSeals                      seal_generation_test.go:562

  sealed at rest, but NO WAL CHECKPOINT WAS TAKEN before the working database was read (24SPILL-P37)
```

**Bisected, not guessed:** green at `92d35671`, **red at `8693f157`** — *my* `24SPILL-P37 + -P36` fix — and
at every commit since, including both r76 acceptance commits.

**The cause.** The fix added a **third** binding between the served `Store` and the `SealedDB`,
`bindImageFoldIn`. Production wires it at both sites (`sealed_open.go:310`, `:443`) and is correct. These
four fixtures wire the bindings **by hand** and were never given the third one.

⭐ **`bindImageFoldIn`'s own doc comment says folding the binds together *"would make forgetting one
invisible at the call site"*. It was right that forgetting is visible — and four call sites forgot, and it
stayed invisible for a round anyway, because nothing looked.**

### 2.1 ⭐ THE HOLE IS THE SECOND CLAUSE, AND IT IS UNOWNED

**`just gates` runs `./gates/...`. Nothing in the loop runs `go test ./...`.** So a fix can break the
product's own package tests and be accepted with a green gate, 5/5 red mutants and a prover pass — which is
exactly what happened. This is the same shape as `REVIEW r76` §3(7)'s `gofmt` hole: a gate-shaped hole with
no unit. `services/knowledge` was the **only** red package in a whole-tree `go test ./...` sweep, so the
scope is one package and the hole is the reporting, not the rot.

### 2.2 Repaired, and the repair is test-only

`d2a80818`. `sdb.bindImageFoldIn(st.imageFoldIn)` restored at all four sites, in production's binding order.
**No product byte changed**, no mutant rotted (`--verify-applies` re-run for four units, §4).

And one more, which I am flagging as an **unasked-for change**:
`TestASealWithNoRecordMarkStillCarriesItsGeneration` stages the wiring fault deliberately and asserts that
losing the marks is *reported*. Its own comment is about **all** the claims sharing one return — and it was
**passing while asserting two of the three**. The fold-in sentence was already in the report and nothing
read it. I added the third assertion and **proved it bites** (mutated the expected substring ⇒ RED;
restored ⇒ GREEN). ⚠️ If the reviewer judges that outside a dry pass's remit, it reverts in one hunk.

---

## §3 `24SPILL-P38`, priced — and the most plausible fix is blind

`p38_image_domain_probe_test.go`, over a field-shaped image (3 000 chunks, the product's own schema through
`Open`), payload = the prover's two bytes inflating one leaf's cell count.

**Precondition held exactly** (or nothing below means anything): shipped `parseCertify` over the corrupt
image ⇒ **`<nil>`** — it parses, it declares both tables, the seal says CLEAN — while
`SELECT id,text FROM corpus_chunk` ⇒ `database disk image is malformed (11)`.

### 3.1 🚨 Q1 — `PRAGMA quick_check` DOES NOT FAIL. IT RETURNS PROSE IN A ROW.

```
QueryRow(quick_check).Scan(&s), err is the verdict      BLIND     err=<nil>  row="*** in database main ***\nTree 7 page 15: btreeInitPage() returns error code 11"
QueryRow(quick_check).Scan(&s), row != "ok"             DETECTS   err=<nil>  row=(as above)
Query(quick_check), all rows                            DETECTS   2 rows; rows.Err()=database disk image is malformed (11)
QueryRow(integrity_check), row != "ok"                  DETECTS   err=<nil>
quick_check WITHOUT immutable=1, row != "ok"            DETECTS   (the shipped DSN is not load-bearing here)
CONTROL: honest image, quick_check row != "ok"          BLIND     err=<nil>  row="ok"     <- non-vacuous
```

⭐ **`if err := db.QueryRow("PRAGMA quick_check").Scan(&s); err != nil { refuse }` is 100 % BLIND while
looking exactly like the fix.** That is `REVIEW r75`'s law — *the most plausible fix is a check that never
runs* — arriving **before** the fix is written. 📌 **It is an owed mutant for whatever unit gates `P38`,
and it is the one that matters**: every other spelling detects, so a gate whose mutants only delete or
invert the statement will certify three variants of "the check was removed" and none of "the check was
asked wrong" (`REVIEW r74` §7.2's error, and `H-dry75-4`'s, arriving a third time).

### 3.2 ⚠️ TWO FIXTURE TRAPS THE ARM WILL WALK INTO, BOTH MEASURED

1. **The harm oracle.** `SELECT count(*) FROM corpus_chunk` over the **corrupt** image returns **`<nil>`** —
   it is answered off an index and never touches the damaged leaf. An arm that proves harm with `count(*)`
   proves nothing. The full row read is the oracle.
2. **The payload page must be SEARCHED FOR, not guessed.** The first non-empty leaf in the file (page 9)
   gives an image that still reads out perfectly. Page 15 was the first satisfying P38's precondition, on
   the second leaf tried. A fixture that takes "the first data page" reports a finding it did not produce.

### 3.3 Q4 — cost at HEAD, through the product's own driver

602 112-byte image, `?mode=ro&immutable=1`:

| | this host, HEAD |
|---|---|
| shipped `SELECT type,name FROM sqlite_schema` | **132 µs** |
| `PRAGMA quick_check` | **982 µs** |
| `PRAGMA integrity_check` | **2.059 ms** |

Same shape as the prover's 250 KB column, so its 10 MB figures (253 µs / 6.17 ms / 15.20 ms) carry.
The materialisation the check would run over already exists — `certifySealedImage` writes `-sealcheck` and
shreds it — so the fix is a second statement on the connection `parseCertify` already opens, and the
`applianceDataTables` membership test can stay beside it, which is (P-b)'s "no two of them nest".

---

## §4 Everything I ran

```
go vet -tags gate ./gates/...                                    rc=0, no output
go test -tags gate -count=1 ./gates/zeroize-staging/   × 17 (HEAD)      3 FAIL / 14 ok
go test -tags gate -count=1 ./gates/zeroize-staging/   × 12 (92d35671)  1 FAIL / 11 ok   [/tmp clone]
go test -tags gate -count=1 -run 'TestG_STG_w_…' ./gates/zeroize-staging/  × 9   0 FAIL
GOMAXPROCS ladder 1/2/4/8/18 × 2                                 admitted 145,139 / 3–5 — NOT the axis
9 CPU hogs, -run filter × 3                                      admitted 1,3,2
go test -count=1 ./...                                           1 red package (§2); every other ok
go test -count=1 ./services/knowledge/                           ok 49.920s  (after d2a80818)
go test -tags gate -count=1 -p 1 ./gates/seal-image/ ./gates/record-custody/ \
    ./gates/seal-checkpoint/ ./gates/scan-destination/ ./gates/zeroize-plaintext/
      ok seal-image 82.744s · record-custody 17.718s · seal-checkpoint 18.525s ·
      scan-destination 0.574s · zeroize-plaintext 7.769s
sh scripts/mutants.sh --verify-applies gates/{seal-image,record-custody,scan-destination,zeroize-staging}
      all 5 / all 4 / all 4 / all 34 still apply         — nothing rotted
go test -tags gate -run 'TestA03_NoTestOnlyExports' ./gates/antipattern/   A03 LEDGER SIZE: 14, unmoved
```

⚠️ **`gates/D0`, `L1.2`, `L1.3` and `L2.3` were deliberately not run** — `D0`'s temp-mutant commit destroys
any concurrent commit, and the others need `livegate` / a RAM scratch.

---

## HOLES

- **`H-b77-1` — NOTHING IN THE LOOP RUNS THE PRODUCT'S OWN TESTS, AND A ROUND WAS ACCEPTED OVER FOUR RED
  ONES.** §2.1. `just gates` is `./gates/...`; `go test ./...` has no reader — no prompt, no `justfile`
  recipe, no driver step. The consequence is measured and not hypothetical: `8693f157` went in, `r76`
  accepted it with a green gate and 5/5 red mutants, and `services/knowledge` was red the whole time.
  Gate-shaped, no unit, and it is the same class as r76 §3(7)'s `gofmt` hole. **I repaired the symptom; the
  hole is not mine to close.**
- **`H-b77-2` — the `gofmt` hole is 13× larger than the round that carried it believes, and most of it is
  the exam's own.** r76 §3(7) names three files. Measured at HEAD: **40 unformatted files tree-wide — 3
  under `services/`+`cmd/`, `eval/` and `packaging/` 3 more, and `34` under `gates/`.** The reviewer's own
  files are 85 % of it. ⚠️ And `gofmt -l` exits 0 either way, so the count has to be read, not statused.
- **`H-b77-3` — `G-STG-w`'s cadence justification is an unmeasured claim inside a gate, and the gate cannot
  measure it.** §1.7. The arm does not count `admitted` by cadence, so the mechanism its own comment states
  has never been checked, and my replica measures the opposite sign. This is `docs/04` #5 — *test the
  property a COMMENT asserts* — sitting inside the exam.
- **`H-b77-4` — `H-dry75-3`/`H-b75-5` are the same finding recorded with a false discriminator, and the
  carve-out built on it does not work.** §1.1/§1.2. Every round since r73 has repeated "it is the load" and
  "it is `ok` alone"; the first is unmeasurable under `-p 1` and the second is false at 1 run in 6.
  Recorded so the correction is not lost with this report.
- **`H-b77-5` — `OPEN-FINDINGS.md`'s Status column is now stale for eight rows** (`24SPILL-P30`…`-P37` all
  read `OPEN · REVIEWER` though every one is fixed, gated, mutant-certified and accepted; `-P35`/`-P36`/
  `-P37` joined the list at r76). `H-dry75-2` unchanged and growing. **Dave's file: flagged, untouched.**
- **`H-b77-6` — the builder lane has been empty for three consecutive rounds and the reason is structural.**
  Every live row in the `24SPILL` family is gate-first, and r77's whole board is reviewer work. Not a
  complaint about this pass — a property of the loop's shape, recorded a third time because it has not
  changed since `H-dry75-5` named it.

## What I think is wrong, with the argument

1. **`H-dry75-3`'s statement should be rewritten before r77 acts on it.** As written it sends the next round
   looking for a sweep interaction that `-p 1` makes impossible. §1 gives the replacement: *"`G-STG-w`'s
   `admitted` guard is a Bernoulli tail — p ≈ 1–3 %, 150 draws, failure probability `(1−p)^150`, measured
   17.6 % at HEAD and 8.3 % before the last fix."*
2. **`gates/zeroize-staging`'s `G-STG-w` comment block (lines 237-251) asserts a mechanism for its own
   repair that my replica measures with the opposite sign.** I am not asking for the cadence to be changed —
   I am asking for the arm to **count `admitted` by cadence**, because that is one line, it settles §1.7,
   and without it the knob cannot be turned honestly in either direction.
3. **`24SPILL-P38`'s gate needs `the-check-is-asked-as-an-error-not-as-a-row` in `§6`'s owed-mutant list.**
   §3.1. Every other spelling of the statement detects; that one is 100 % blind and is the one a competent
   builder writes first. Frozen without it, the unit certifies "the parse was removed" three ways and "the
   parse was asked wrong" not at all.
