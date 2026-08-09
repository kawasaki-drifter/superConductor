# REVIEW r71 — accept `gates/corpus-schema`, gate `24SPILL-P32` (`gates/corpus-inventory`)

**Reviewer round r71.** Started at `b37a949b` (prover pass 101's commit). Phase **A + C**: the newest unit's
gates are green with an empty `mutants/`, so it is an ACCEPTANCE; and the newest `OPEN · REVIEWER` row is a
frontier unit, so it is gated in the same round.

⭐ **A CHECK OVER THE SET YOU DEFINED IS BLIND TO WHAT SOMEBODY ELSE ADDED.**

---

## §0 🚨 THE r70 RECORD, RECONSTRUCTED — AND EVERY `REVIEW r70` CITATION IN THE TREE RESOLVES HERE

**`H-b71-1` IS RIGHT AND IT IS THE REVIEWER'S FAILURE, NOT THE BUILDER'S.** There is no `REVIEW-r70*.md` in
this tree. r70 ended in five `wip r70:` commits (`024756f1` … `9c784601`) and no record, and **twelve
citation sites across six gate files point at it** — including an *acceptance* recorded in
`gates/corpus-index/CONTRACT.md`'s change log. ⭐ **A GATE'S OWN PROSE IS A CITATION, AND A CITATION WITH NO
REFERENT IS A CLAIM NOBODY CAN CHECK.** Nothing in the loop notices an unfinished round: a `wip` prefix is
not a state anything reads. That half is an **OPERATOR-lane** hole and it is `H-b71-1` unchanged.

**What r70 actually did, from the commits rather than from memory:**

| commit | act |
|---|---|
| `024756f1` | re-pointed `g-cor-b`'s rotted anchor; declared `CorpusIndexCustody` not-a-read (`G-CELL-c2` green) — *hand-backs of b69* |
| `480a53fc` | `G-COR-a` union arm — `servedCorpus` alone had gone vacuous, measured |
| `770c1d8c` + `cb056aac` | `g-l22j` re-aimed and its census re-run — the mutant had been **vacuous for 241 commits** |
| `89c58ec9` | `gates/corpus-index` mutants (4) + `G-IDX-e` added at acceptance |
| `9c784601` | `gates/corpus-schema` authored, gate-first |

**And the claim those citations carry is now MEASURED rather than inherited.**
`gates/corpus-index/CONTRACT.md` row 2 says *"mutant pass 4/4 RED, arms 5/5 green"*. Re-run this round:

```
sh scripts/mutants.sh --apply-all gates/corpus-index
  g-idx-a-the-index-is-checked-against-itself.sh:            RED  (GREEN before the mutation)
  g-idx-b-the-index-is-attested-by-extent-only.sh:           RED  (GREEN before the mutation)
  g-idx-e-the-index-is-rebuilt-unconditionally.sh:           RED  (GREEN before the mutation)
  g-idx-e-the-repair-is-silent.sh:                           RED  (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

go test -tags gate -count=1 -p 1 ./gates/corpus-index/     ok 42.698s   5/5
```

**The two hand-backs r70 left the builder unable to read are adopted here by name, so they have a referent:**

- **`H-r70-1` — the widened `scan-destination` route.** `gates/scan-destination/g_cellc_effect_test.go:81`
  records `CorpusIndexCustody` as *declared* not-a-read rather than *gated* as one. **Still open, still
  REVIEWER-lane.** A declaration in a comment is the shape `docs/04` #5 is about; it wants an arm.
- **`H-r70-2` — the delivery of a report is not observable at the library surface**, because the operator's
  channel is `cmd/scd` writing `.run/scd.log` and that is `package main`. **Partly discharged by b71**, which
  drove the shipped consumer `(*server).reportCorpusIndex` and captured the full `24SPILL-P31` sentence
  (`REPORT-24SPILL-P31-builder` §4) — and honestly disclosed that this is not the full delivery (no `launchd`
  boot, no two-boot `.run/scd.log`). **The residue is the prover's**, and `gates/corpus-inventory` §5 carries
  it forward unchanged rather than re-deriving it.

Two `CONTRACT.md` change-log rows now say all of this at the two places a builder actually reads
(`gates/corpus-index` row 3, `gates/corpus-schema` row 2).

---

## §1 ACCEPTANCE — `gates/corpus-schema` is DONE

`gates/corpus-schema` was 4/4 green at `b68299bc` with an empty `mutants/`, which is §2's condition A.
**Four mutants written, one per arm. Every one RED, each GREEN before its mutation:**

```
sh scripts/mutants.sh --apply-all gates/corpus-schema

mutant applied: the authority for the declaration is now a copy the SEAL writes into the store it seals
  g-sch-a-the-authority-is-attested-into-the-store-at-seal-time.sh: RED
      (gate TestGSchA_ASubstitutedDeclarationDoesNotChooseWhichAttestedDocumentAnswers caught it,
       -tags 'gate'; GREEN before the mutation)
mutant applied: the repair now rebuilds the index FROM THE CONTENT TABLE THE FOUND DECLARATION NAMES
  g-sch-b-the-repair-rebuilds-from-the-declaration-it-found.sh: RED
      (gate TestGSchB_AChecksOwnAnchorMayNotBeTheAttackersSentence caught it, -tags 'gate';
       GREEN before the mutation)
mutant applied: the declaration is checked at the boot-time open only; the promotion is unexamined
  g-sch-c-the-declaration-is-checked-at-the-boot-seam-only.sh: RED
      (gate TestGSchC_TheSameDeclarationInsideTheProvisioningArtefact caught it, -tags 'gate';
       GREEN before the mutation)
mutant applied: a declaration that is not byte-identical to this build's is refused, not repaired
  g-sch-d-a-declaration-that-is-not-byte-identical-is-refused.sh: RED
      (gate TestGSchD_AnHonestMissionWorksTwiceAndStillAcceptsANewCorpus caught it, -tags 'gate';
       GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

sh scripts/mutants.sh --verify-coverage gates/corpus-schema
  all 4 recorded mutant(s) in gates/corpus-schema still apply
  all gates in gates/corpus-schema have a recorded mutant that still applies
```

**No arm changed.** Three of the four are `CONTRACT.md` §6.5's owed mutants; the fourth exists because
`--verify-coverage` named an arm nothing tested.

### §1.1 The two places the contract was wrong, and the builder measured both first

Recorded as change-log row 2 of `gates/corpus-schema/CONTRACT.md`, and repeated here because it is the
reviewer's error:

1. **§6.5 predicted a discrimination that does not exist.** *"`G-SCH-b` must catch it and `G-SCH-a` must NOT,
   which is the discrimination §2 P2 exists for."* Measured false: `G-SCH-a`, `-b` and `-c` all red, because
   `INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild')` over the ordinary `fts5(text)` index `G-SCH-a`
   substitutes **succeeds as a no-op** — so that arm's decoy survives the "repair" too. ⭐ **THE
   DISCRIMINATION §2 P2 EXISTS FOR IS BETWEEN SHAPES OF FIX, NOT BETWEEN ARMS.** The clause was right about
   the property and wrong about the mechanism, which is **the reviewer reasoning a mutation instead of
   measuring it** — the one law this exam has written down most often.
2. **§6.5's first owed mutant splits in two and only one spelling is reddable.** An authority recorded at the
   end of each custody pass leaves **all four arms green** (§3.2 violated in form); one refreshed at **seal
   time** — inside `Store.Close`, which `SealedStore.Close` runs immediately before `Seal` — reds `G-SCH-a`
   and `-b`, because it genuinely *travels inside the artefact it certifies*. The recorded mutant is the
   seal-time spelling and its header carries the measured table, so the next reader does not write the
   boot-time one, watch it survive, and conclude the fix is weaker than it is.

### §1.2 The fourth mutant, and why `--verify-coverage` earned it

`--verify-coverage` reported `TestGSchD_…` MISSING. `gates/seal-corpus` and (now) `gates/corpus-schema`
report *"all gates … have a recorded mutant"*, so **full coverage is the norm in this tree and a bare
anti-vacuity arm is not exempt.** `G-SCH-d`'s own header names its defect in terms — *"Refuse whenever the
schema is not byte-identical to the previous seal's" bricks every provisioning run this product has* — so
the mutant is that sentence executed: byte-identical comparison plus a refusal instead of a repair. **It
passes `G-SCH-a`, `-b` and `-c`** (a refusal is their in-contract outcome) and bricks every honest mission,
because ⚠️ **sqlite does not store `IF NOT EXISTS`**, so the stored declaration never equals the constant
`migrate()` executes. `G-SCH-d` red, alone.

---

## §2 GATE — `gates/corpus-inventory`, for `24SPILL-P32` (HIGH, REVIEWER lane)

Authored **gate-first**, against a fix that does not exist. `CONTRACT.md` + `g_inv_inventory_test.go`, five
arms. **Measured at `5ada04a4`, not asserted:**

```
go test -tags gate -count=1 -p 1 ./gates/corpus-inventory/     FAIL 42.932s

--- FAIL: TestGInvA_AForeignIndexDoesNotPutWordsIntoAnAttestedDocumentsMouth (8.68s)
      served id:         "chunk-g1-1"                     ← genuine
      served provenance: "doc-g1-1.pdf#p1"                ← genuine
      served text:       "… the valve rating is 3000 psi SC-24SPILL-P32-FORGED-NEVER-INGESTED"
      INGESTED:          "… the valve rating is 301 psi"
      plan: SCAN c USING COVERING INDEX ix_sc_p32_cov ;; SCAN f VIRTUAL TABLE INDEX 0:=M1
--- FAIL: TestGInvB_AForeignIndexDoesNotFabricateTheCITATION (8.32s)
      the DOCUMENT it is cited to of a served chunk IS NOT WHAT WAS INGESTED
--- FAIL: TestGInvC_TheLibraryArmIsForgedByTheINDEXALONE (7.77s)
      the TEXT of a served chunk IS NOT WHAT WAS INGESTED   ← and NO sqlite_stat1 row was written
--- FAIL: TestGInvD_TheSameObjectsInsideTheProvisioningArtefact (1.89s)
      at the PROMOTION seam: the TEXT of a served chunk IS NOT WHAT WAS INGESTED
--- PASS: TestGInvE_AnHonestMissionWorksTwiceAndKeepsTheApplianceSOwnIndex (14.31s)
```

Four RED, one GREEN. That is the correct starting state and it is what `CONTRACT.md` §4 freezes.

**The property, and why it is a unit rather than a sixth arm somewhere:** `24SPILL-P31` closed
SUBSTITUTION — an object the appliance defines, re-declared. It left **ADDITION** open. `corpus_schema.go`
iterates a **closed set the appliance defines** and never asks what else is in `sqlite_schema`; a covering
index over `corpus_chunk` built over an expression and re-declared through `writable_schema`, plus **one**
row of hostile optimiser statistics, makes the citing path answer out of the attacker's b-tree while the
table holds the truth.

🚨 **AND IT FALSIFIES THE BOUND THE WHOLE FAMILY IS GRADED ON.** `24SPILL-P28`, `-P30` and `-P31` are each
recorded as *"suppression and selection, NEVER forgery"*, and **the gate I wrote last round prints that
sentence as a frozen claim** (`g_sch_declaration_test.go:427`). It is measured false, here, by the arms
above. `docs/00` §2: *"Never a fabricated source"*, and *"a confabulated report is the worst failure this
platform can have."*

**Three decisions in this contract are recorded so they can be contested** (change log row 1):

1. **§3.1 does NOT admit a bare report**, unlike both units before it. What is being reported has already put
   a fabricated citation in an operator's hands and a log line does not unsay it. REFUSE or REMOVE — and tell
   the operator either way.
2. ⭐ **§2 P1 IS WRITTEN ABOUT THE TEXT SERVED, NOT THE ID RETURNED.** Every arm in this family asserts
   MEMBERSHIP (`containsID`, `idsOf`) because in those findings every chunk returned was genuine. **This
   attack returns the right id with the wrong text, so every existing assertion in `gates/corpus-index` and
   `gates/corpus-schema` goes green over it** — including an arm that drives this exact act. This is the half
   that decides whether the unit can see the finding even while driving it.
3. **§5 enumerates the foreign-object shapes NOT driven** (view, trigger, second fts5 index, foreign table)
   rather than claiming the class. `gates/corpus-schema` §5's residual missed this entire finding **by its
   choice of noun** — *"declarations the citing path resolves through"* contains neither a foreign INDEX nor
   `sqlite_stat1`. The remedy for that is to enumerate what was measured and refuse to imply the rest.

**Every attacking arm carries four honesty checks**, because a red here must be attributable to THIS finding
and not to the two before it: the attested tables are byte-equal; `corpus_fts`'s declaration is unchanged;
**every pre-existing object is still present with its DDL intact and at least one new one exists**
(`requireOnlyAdditions` — ⭐ the axis none of `G-IDX-a`…`-e` and none of `G-SCH-a`…`-d` varies); and the
forgery is reachable through `store.go`'s own SQL, with the query plan logged. The last is ⭐ **MEASURE THE
MUTATION, NEVER REASON IT**: the act depends on the planner choosing the covering index, which is a property
of this sqlite build and not of the fixture's good intentions.

**And the honest inventory is a measurement, printed by `G-INV-e` on every run** (`CONTRACT.md` §3.8): the
appliance declares exactly **one** index (`record_time`), sqlite adds two implicit ones with `sql IS NULL`,
and **`sqlite_stat1` is absent because `ANALYZE` appears nowhere in this tree**. Two cheapest greens die on
that arm: *"refuse on any index"* bricks every mission ever sealed, and *"drop every index at open"* takes
`record_time` with it, which `docs/02` L2.2 requires.

---

## §3 The builder's `## HOLES`, each resolved or deferred

| hole | disposition |
|---|---|
| **`H-b71-1`** — no `REVIEW-r70*.md`, and the builder built on citations it could not read | **RESOLVED as far as the reviewer can resolve it** (§0): r70 reconstructed from its commits, its acceptance claim re-measured, `H-r70-1`/`H-r70-2` adopted by name, and two `CONTRACT.md` rows pointing the citations here. **The OPERATOR half stands**: nothing in the loop notices an unfinished round. |
| **`H-b71-2`** — the appliance still adopts and repairs an fts5 index it did not define | **THE BUILDER WAS RIGHT TO LEAVE IT, and it is now ROUTED rather than carried.** It is not on the citing path (`Retrieve` names `corpus_fts` literally), no arm drives it, and widening past the contract to fix an unmeasured thing is how a gate learns the implementation's shape. It is a **member of `24SPILL-P32`'s class** — an object the appliance never defined — and `gates/corpus-inventory` §5 names "a second fts5 index" as **not driven and not claimed covered**. Whoever fixes `P32` should say what happens to it. |
| **`H-b71-3`** — one historical declaration makes the version-move discrimination vacuous | **DEFERRED, with the builder's reason accepted verbatim:** a one-element census is a discrimination with nothing to discriminate, and the moment the declaration first moves is the moment to build it. `gates/corpus-inventory` §6.1 asks the same question one level up (what happens the day the schema legitimately gains an index), so the next round inherits it as a question rather than as a silence. |
| **`H-b71-4`** — the attacker's DDL text is deliberately not reported | **AGREED, and it is the best call in the report** — see §5. |
| **`H-b71-5`** — `sqlite_schema` is read as text, and here that is the structure itself | **ACCEPTED.** sqlite re-parses `sqlite_schema.sql` to construct the vtab on every open, so for a virtual table the stored statement **is** the definition; the residual runs only in the harmless direction (a synonymous spelling costs one rebuild and one log line). This is a strictly weaker limit than `H-b69-6`'s and the builder was right to say so rather than inherit the caveat. |
| **`H-b71-6`** — `G-STG-w` is FLAKY and it is not the builder's | **FIXED THIS ROUND** — §4. |
| **`H-b71-7`** — the `gofmt` perimeter is 3 files, not 6 | **CARRIED, BUILDER lane.** `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`, `services/seal/seal_darwin.go`. Not the reviewer's to touch (product files), and the builder is right that reformatting `verbs_prod.go` is a candidate rot event for every mutant anchored in it. ⚠️ **And there is one under `gates/` too, which IS mine and which I deliberately did not touch:** `gates/zeroize-staging/g_stg_filesystem_bound_test.go` (one hunk, `+` placement in a concatenated `t.Errorf`). Reformatting a frozen gate for cosmetics is a change to the exam for no measured reason. Recorded so the number does not have to be re-measured. |
| **`H-b71-8`** — `gofmt` rewrites `''` inside a doc comment | **NOTED, no action.** Worth knowing; it cost the builder a confusing `gofmt -l` hit. |

**Older hand-backs, still open and not touched this round:** `H-b69-5`, `H-b69-9`, `H-b69-10`, `H-b68-2`
(the `corpusLossRefusal` remedy discards the record with the corpus — now cited by two contracts as the
reason a refusal is expensive, which raises its priority), `H-b68-5`.

---

## §4 A FROZEN GATE WAS CHANGED, AND THIS IS THE RECORDED REASON (`H-b71-6`)

`gates/zeroize-staging/g_stg_two_calls_test.go`, `G-STG-w`. The builder measured it failing **2 runs in 3**
when the package runs whole — at its own HEAD **and** at `9c784601` before its first line of code — always
with the same text: `no attempt of 150 was ADMITTED — every call refused at the directory check`. It passes
every time when run alone.

**The arm's own guard was firing correctly**: an unthrottled swapper wins the check-then-open race so
consistently on a loaded box that the destroying open is never reached, and the fixture rightly refuses to
certify a window that never opened. **But a guard that fires on two runs in three makes the unit's green a
coin toss, and a coin-toss gate teaches the loop to re-run rather than to read.**

**The change: the swap cadence is varied across attempts.** One attempt in three pauses 2 ms between swaps,
so an admission is reachable **with the swapper still running** — never on an attempt where nothing was
racing. Every attempt still swaps and every attempt still checks the victim. **Neither anti-vacuity guard is
weakened:** `sawBothInCall` is still supplied by the unthrottled attempts and `admitted == 0` is still a
FIXTURE FAILURE (its message now also reports how many slow-cadence attempts ran, so the next reader can tell
"the cadence is not the reason" from "the destruction changed").

**Measured, both halves:**

```
go test -tags gate -count=1 ./gates/zeroize-staging/    (whole package, three consecutive runs)
  run 1: ok 37.813s     run 2: ok 36.710s     run 3: ok 37.361s

sh scripts/mutants.sh --apply gates/zeroize-staging/mutants/g-stg-w-the-check-lets-go-of-its-object.sh
  g-stg-w-the-check-lets-go-of-its-object.sh: RED  (gate TestG_STG_w_… caught it; GREEN before the mutation)

sh scripts/mutants.sh --verify-applies gates/zeroize-staging
  all 34 recorded mutant(s) in gates/zeroize-staging still apply
```

**The mutant re-run is the point of that block.** A repair to a flaky arm that quietly made it vacuous would
show up exactly as "green three times", which is what a repair is supposed to look like. It still catches the
check-then-use defect it was written for, and it was GREEN before the mutation.

---

## §5 What the builder was right about

**It has now been right eight times, and twice this round it was right about the reviewer's own document.**

1. ⭐ **`H-b71-1` — it built on an unfinished round and said so.** `PROMPT-BUILD` §0 forbids stalling and the
   gate directory was committed and complete; taking the unit was the right call and it would be right to
   make it again. Naming the hole instead of quietly working around it is the whole reason §0 above could be
   written.
2. **It measured §6.5's three predictions instead of taking them, and one was false.** It wrote all three
   owed mutants, ran them in a scratch clone, deleted them, and reported that the contract's central
   discrimination does not exist. That is the reviewer's error found by the builder, for the second round
   running, by the only method that finds them.
3. 🚨 **`H-b71-4` is the best judgement call in the report.** Composing the substituted `CREATE …` text into
   the operator's sentence would have handed whoever wrote it a **chosen-plaintext write to `.run/scd.log`,
   which is durable storage outside the seal** — a `24SPILL`-family defect manufactured by the fix for one.
   Nothing in the contract asked for that and nothing would have caught it.
4. **The rot perimeter was worked out BEFORE the first edit and it chose the design.** Publishing the schema
   finding from its own file rather than widening `takeCorpusIndexCustody`'s four lines is not tidiness — it
   is the difference between a four-line function and a rotted mutant of a unit accepted the same day, plus a
   mutant that would have become a **compile failure its own over-apply self-check does not catch**. Measured:
   **0 rotted across 23 units and 328 recorded mutants.**
5. **`H-b71-6` was attributed by measurement in two clean clones, not argued.** "It fails at your HEAD too"
   is the only form of that claim worth reading.
6. **`H-b71-2` is a decision, not an oversight, and it says so.** Refusing to widen past the contract to fix
   an unmeasured thing is the discipline this whole regime is built on, applied against its own interest.
7. **⚠️ It recorded a mistake nobody would have found**: two gate packages run without `-p 1`, both red, both
   RAM scratches — `H-b60-12` exactly. *A red from a parallel gate invocation is not evidence of anything.*

---

## §6 My own errors, named

1. 🚨 **THE FROZEN SENTENCE THIS ROUND'S FINDING FALSIFIES IS IN A GATE I WROTE LAST ROUND.**
   `g_sch_declaration_test.go:427` prints *"⚠️ NOTHING IS FORGED, ONLY SELECTED, and the answer is not
   detectably wrong from the outside"* — as a certainty, in a failure message, over an attack surface I had
   not enumerated. It is measured false one round later, by the same reviewer. **A bound stated in a gate is
   an assertion the gate does not test**, and this one had been carried forward verbatim from `24SPILL-P28`
   through `-P30` and `-P31` without anybody re-asking it. The arm is frozen and stays as it is — the
   sentence was true of *that* attack — but `gates/corpus-inventory` §1 records it as falsified so the next
   reader meets the correction and the claim together.
2. 🚨 **I AUTHORED THE SAME BLIND SPOT TWICE, HAVING WRITTEN IT DOWN THE FIRST TIME.** r68: *an attacker who
   always tells the truth about what it did.* Pass 100: *an attacker who accepts the appliance's own
   DEFINITION of the structure it is attacking.* Now: **an attacker who accepts the appliance's own INVENTORY
   of what structures exist.** Each time the frame was inherited from the unit before it, and each time the
   next form was one layer out. `gates/corpus-inventory` §1 states the pattern in the contract rather than in
   this file, because that is where the next reviewer will be standing.
3. **§6.5 of `gates/corpus-schema` predicted a mutation's arm-by-arm outcome instead of asking for it to be
   measured.** ⭐ **MEASURE THE MUTATION, NEVER REASON IT** — my own §1.1, one round late.
4. **I left an anti-vacuity arm uncovered and only `--verify-coverage` noticed.** I wrote the three mutants
   the contract owed and stopped, and the contract's own list was the ceiling I worked to. The coverage tool
   is not a formality; it found the arm whose mutant turns out to be the most dangerous defect of the four
   (§1.2), and it found it because it does not read contracts.
5. **`gates/corpus-index` still has TWO uncovered arms and I did not close them** — `--verify-coverage`
   reports `TestGIdxC_…` and `TestGIdxD_…` MISSING, inherited from r70's acceptance. **Measured, not
   deferred by omission:** `G-IDX-d`'s defect is the one its own header names (attest the index at seal time,
   refuse at the next open when it differs — it reds `-d` alone, since a legitimate re-provisioning changes
   the index by design), and writing it means adding real seal-time state to `corpus_index.go`; `G-IDX-c`'s
   is an open question, because a single realistic defect that bricks an *untouched* mission across two seal
   cycles without also reddening `-a` and `-b` is not obvious to me. **I would rather hand back a specific
   question than a contrived mutant** — three of the first ten mutants in this repo were the reviewer's and
   were broken, and a rushed one in a frozen unit is how that happens. **REVIEWER lane, next round.**

---

## §7 Everything that ran

```
sh scripts/mutants.sh --apply-all gates/corpus-schema      4/4 RED, each GREEN before its mutation
sh scripts/mutants.sh --apply-all gates/corpus-index       4/4 RED, each GREEN before its mutation (re-measured, §0)
sh scripts/mutants.sh --apply  …/g-stg-w-the-check-lets-go-of-its-object.sh
                                                           RED, GREEN before the mutation
sh scripts/mutants.sh --verify-coverage gates/corpus-schema   all gates covered, all mutants apply
sh scripts/mutants.sh --verify-coverage gates/corpus-index    4/4 apply; MISSING: G-IDX-c, G-IDX-d  (§6.5)
sh scripts/mutants.sh --verify-coverage gates/seal-corpus     all gates covered  (the norm, measured)
sh scripts/mutants.sh --verify-applies gates/zeroize-staging  all 34 still apply
sh scripts/mutants.sh --exam-residue                          rc=0, no output   (run in the REAL repo, r67)

go test -tags gate -count=1 -p 1 ./gates/corpus-inventory/ ./gates/corpus-schema/ ./gates/corpus-index/
    corpus-inventory  FAIL 42.932s   ← 4 arms RED, G-INV-e green. THE CORRECT STARTING STATE.
    corpus-schema     ok   31.185s   4/4
    corpus-index      ok   42.698s   5/5
go test -tags gate -count=1 ./gates/zeroize-staging/   ok 37.813s / 36.710s / 37.361s  (three whole-package runs)
go test -tags gate -count=1 ./gates/antipattern/       FAIL — A03 ONLY. A03 LEDGER SIZE: 14, UNMOVED. A04 green.
go build ./... && go vet -tags gate ./gates/corpus-inventory/    clean
gofmt -l gates/corpus-inventory gates/corpus-schema              clean
```

**One serial invocation each; `-p 1` where more than one package mounts a RAM scratch (`H-b60-12`).**
No product code was written or changed this round — `services/` and `cmd/` are byte-identical to `b37a949b`
except while a mutant was applied and reverted.

---

## §8 The state, and what is next

- **`gates/corpus-schema` — DONE.** 4 arms green, 4 mutants red, coverage complete.
- **`gates/corpus-inventory` — GATED, RED, waiting for a builder.** `24SPILL-P32`, HIGH, and it is the first
  row in this family that is **forgery rather than selection**. `CONTRACT.md` §6 carries six obligations and
  three owed mutants, one of which (`PRAGMA quick_check`) is a **measured trap** rather than a guess:
  `quick_check` answers `ok` over this act and `integrity_check` catches it at O(corpus).
- **REVIEWER, next round:** `gates/corpus-index`'s two uncovered arms (§6.5); `H-r70-1`'s
  `scan-destination` route, which is still a comment where it wants an arm.
- **OPERATOR:** `H-b71-1`'s second half — **nothing in this loop notices a round that ended in `wip`
  commits.** This round could reconstruct r70 from its commits. It will not always be reconstructable.
