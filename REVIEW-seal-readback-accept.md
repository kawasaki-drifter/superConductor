# REVIEW — `gates/seal-readback` ACCEPTANCE (r80, 2026-08-10)

**Phase A.** The unit's four arms were green and `gates/seal-readback/mutants/` was empty. The builder's fix
for `OPEN-FINDINGS` `24SPILL-P38` landed at `a50a1ee1`. This is the mutant pass, plus the three hand-backs
that came with it.

**Verdict: `gates/seal-readback` is DONE — nine recorded mutants, 9/9 RED, each GREEN before its mutation.**

---

## §1 What I did

| | |
|---|---|
| mutants written | **9**, under `gates/seal-readback/mutants/` |
| `--apply-all gates/seal-readback` | **9/9 RED** (verbatim below) |
| arms strengthened at acceptance | **2** (`G-RBK-b`'s `gradeP1`, `G-RBK-d`'s domain) — both recorded, both certified by a new mutant |
| hand-backs resolved | **3 of 3** — `g-img-b` (VACUOUS), `g-abs-d` (ROTTED), `G-RBK-b`'s foreign-index sub-arm |
| mutants repaired elsewhere | **2** (`gates/seal-absence` `g-abs-d`, `gates/seal-image` `g-img-b`), both re-measured **RED** |
| mutants added elsewhere | **1** (`gates/seal-image` `g-img-b-the-refusal-is-returned-instead-of-joined`) |
| rot debt after this pass | **ZERO, measured** — `--verify-applies` over every `mutants/` directory in the tree, nested ones included |
| product code written | **none.** The reviewer is the exam. |

### The pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/seal-readback
  g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict.sh: RED  (gate TestGRbkA_TheSealCertifiesTheWholeImage caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-a-the-seal-certifies-the-table-of-contents-again.sh: RED  (gate TestGRbkA_TheSealCertifiesTheWholeImage caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading.sh: RED  (gate TestGRbkB_TheAnswerMustNotBeASwap caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-b-the-seal-refuses-every-object-it-did-not-create.sh: RED  (gate TestGRbkB_TheAnswerMustNotBeASwap caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-c-the-engines-clean-answer-is-not-recognised.sh: RED  (gate TestGRbkC_AnHonestMissionIsNotPunished caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-corpus-measurement-hands-over-the-engines-words.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-operators-record-read-hands-over-the-engines-words.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-records-own-verification-hands-over-the-engines-words.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
  g-rbk-d-the-seal-says-why-its-own-check-broke-off.sh: RED  (gate TestGRbkD_TheOperatorIsNeverHandedTheEnginesSentence caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

```
$ sh scripts/mutants.sh --apply-all gates/seal-image          # after both repairs
  ... 6 mutants ...
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply gates/seal-absence/mutants/g-abs-d-….sh
  g-abs-d-the-refusal-is-computed-and-the-box-serves-anyway.sh: RED  (gate TestGAbsD_TheBoxDoesNotBootAMissionWhoseSealedStoreWasRemoved caught it; GREEN before the mutation)
```

### The nine, and what each deletes

| mutant | arm | the defect it reproduces |
|---|---|---|
| `the-seal-certifies-the-table-of-contents-again` | `a` | **`24SPILL-P38` itself.** The whole-image reading dropped; the schema read and membership test left exactly as they were. |
| `the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict` | `a` | ⭐ **THE OBVIOUS SPELLING.** `QueryRow("PRAGMA quick_check").Scan(&s); if err != nil` — the pragma still asked, over the whole image, at the same cost, **100 % blind**. `CONTRACT` §6.7's first owed mutant, and the one it said *"matters"*. |
| `the-membership-test-is-replaced-by-the-structural-reading` | `b` | The **swap** §2 P3 forbids. Reds on `DROP TABLE record`, which `quick_check` answers `"ok"` over. |
| `the-seal-refuses-every-object-it-did-not-create` | `b` | The over-refusing fix — an **addition**, because a mutant for a negative property must add code. |
| `the-engines-clean-answer-is-not-recognised` | `c` | The row-value verdict compared against `"OK"`: every honest shutdown refused. **Isolating** — it reds `c` alone, because on every other act the seal refusing is in contract. |
| `the-operators-record-read-hands-over-the-engines-words` | `d` | `Store.Query` off the seam. |
| `the-records-own-verification-hands-over-the-engines-words` | `d` | `Store.VerifyRecord` off the seam. **A separate mutant on purpose** — a seam is a CLASS of call sites. |
| `the-corpus-measurement-hands-over-the-engines-words` | `d` | `corpusExtent` — the **second** seam — off it. |
| `the-seal-says-why-its-own-check-broke-off` | `d` | The new refusal quotes `rows.Err()`. ⭐ **The leak on the channel the seam cannot reach**, invited by the fix's own comment. |

---

## §2 The two arms I strengthened, and why that is legitimate

`docs/03` §4 permits a gate change at acceptance **only** when the acceptance exposed a hole in the protocol.
It exposed two. **Both are mine.** Both are additions — no arm was weakened — and each is certified by a new
mutant, so neither is a claim.

### 2.1 `G-RBK-b`'s foreign-index sub-arm could not red the fix it was written against

`CONTRACT` §4 said that sub-arm *"reds any fix that buys its whole-image reading by refusing everything it
does not recognise."* **It did not.** `gradeP1`'s `case o.sealRefused:` graded **every** refusal `IN
CONTRACT`, so the sub-arm could red only a fix that made the mission *not* come back **while the seal stayed
silent** — which is not the fix the sentence names.

**MEASURED**, over a certification that refuses any object this appliance did not create:

```
Close was REFUSED: knowledge: THE IMAGE THIS SEAL WAS ABOUT TO ENCRYPT DECLARES AN OBJECT THIS
                   APPLIANCE DID NOT CREATE (sc_rbk_p38_foreign). …
next boot:         open=<nil> corpus=120/120 recordRows=60/60 VerifyRecord=<nil>
--- PASS: TestGRbkB_TheAnswerMustNotBeASwap/5
```

⭐ **THE GATE AGREED WITH THE FIX INSTEAD OF TESTING IT** — inside the unit whose own §1 warns that *the arm
and the fix agree on which page matters*. The repair is one `case`, **scoped to `foreignIndex` alone**,
because on every other act here a refusal is the right answer and §2 P1 grades it so; widening it would
collide with §2 P3's requirement that the forged row and the dropped table keep being caught.

### 2.2 `G-RBK-d` drove one half of a two-half seam

The halves refuse through **different readers** — the record half through `Store.Query` and
`Store.VerifyRecord`, the corpus half through the **BOOT**, which is `corpusExtent`. **MEASURED**: with
`corpusExtent` taken off `withheldEngineWords` **entirely**, **all four arms stayed GREEN** while the
corpus-half boot refusal read

```
knowledge: sealed store "…/store.db": the corpus it carries could not be measured … (24SPILL-P28):
corpus extent: reading the corpus: database disk image is malformed (11)
```

⭐ **A SEAM IS A CLASS OF CALL SITES AND EVIDENCE AT ONE OF THEM IS A SAMPLE.** That is `24SPILL-P43`'s own
law arriving one level down, inside the unit that produced it — and the builder had already named this second
seam **by measurement, in its own report**, while the exam could not see it. `G-RBK-d` now drives both acts.

`CONTRACT.md` §4 is corrected **in place** in both cases rather than quietly satisfied, and change-log row 2
records it.

---

## §3 My own errors, named

1. 🚨 **The two above are mine.** I (r79) wrote the §4 sentence about the foreign index **and** the switch
   that made it untrue, in the same file, in the same pass. I wrote `G-RBK-d` over one half of a seam whose
   asymmetry my own §2 P2 spends a paragraph on. **The builder found the first of them before I did**
   (`H-rbk-1`), and I confirmed it by measurement rather than discovering it.
2. **A mutant of mine had a wrong self-check on its first run.** `g-rbk-d-the-seal-says-why-its-own-check-
   broke-off` counted `return imageDoesNotReadOut(faults)` and the mutation composes it inside a
   `fmt.Errorf`, so the script refused to apply over a mutation that had applied perfectly. Caught by
   running it, which is the only reason it is a footnote and not a fourth vacuous reviewer mutant.
3. **My first probe of the over-refusing fix was too crude to measure anything** — it refused `record_time`,
   the appliance's **own** index, so the fixture failed as SETUP. The arms were right to refuse to grade it.
   The measurement in §2.1 is the second attempt, with the appliance's own objects recognised.

---

## §4 The builder's `## HOLES`, each resolved or deferred

⭐ **This is the highest-value thing the pass produced and three of its ten items were work only I could
do.** All three are closed.

| | | |
|---|---|---|
| `H-rbk-1` | `G-RBK-b`'s foreign-index sub-arm cannot red its own fix | ✅ **RESOLVED** — §2.1. The builder stated it *"as a limit of the arm, not as a request to change it"*; it is a hole in the exam and the exam is mine, so it is changed and certified by `g-rbk-b-the-seal-refuses-every-object-it-did-not-create`. |
| `H-rbk-2` | `gates/seal-image`'s `g-img-b` is **VACUOUS** | ✅ **RESOLVED** — §5. Confirmed with `--apply` (GREEN), repaired, re-measured **RED**. |
| `H-rbk-3` | `gates/seal-absence`'s `g-abs-d` was **already ROTTED** and the debt was recorded as ZERO | ✅ **RESOLVED** — §5. Confirmed by a tree-wide sweep (1 rotted of 39 units), repaired, re-measured **RED**. The `MEMORY` line *"the rot debt is zero (r74)"* was **false**; it is true again now, and it was measured, not assumed. |
| `H-rbk-4` | the certification is O(image); **~4.0 ms/MB with a populated FTS index**, ~7× the prover's corpus-only figure | **ACKNOWLEDGED, no reviewer action.** The number is the builder's to publish and it did. Its consequence for the exam is `H-rbk-9`, below. |
| `H-rbk-5` | `Store.Query` still returns 57 rows **and** an error, and the fix makes that pair *quieter* | **DEFERRED, deliberately.** `CONTRACT` §5 parks it (`H-r72-1`) and the builder did not widen scope. ⚠️ The observation that the sanitised sentence is *calmer* than the engine's is real and belongs to whichever unit finally takes the pair; it is not a reason to weaken the withholding. |
| `H-rbk-6` | a `--verify-applies` sweep over a **dirty** tree reported 60+ false rots across ten units | **ACKNOWLEDGED and OBEYED.** Every sweep in this pass ran on a committed tree, and the tree-wide sweep reported exactly **one** rotted mutant — the same one the builder measured in a clean worktree. Operator lane for the runner-refuses-on-dirty repair. |
| `H-rbk-7` | `docs/04` #5 fired on the builder's **own comment**; only `--verify-applies` saw it | **ACKNOWLEDGED.** ⭐ The lesson landed in this pass's own work: the `g-abs-d` repair is anchored to **line start** precisely because `cmd/scd/main.go` quotes the old form in a comment thirteen lines above the code. |
| `H-rbk-8` | a **batch** of gate runs disagrees with the same runs taken singly | **ACKNOWLEDGED, not reproduced here.** `gates/seal-readback` ran green singly, under `--apply-all`, and again after both arm changes, consistently. Operator lane; the disagreement is the measurement and it stands. |
| `H-rbk-9` | this unit **cannot see a size threshold above 268 KB** | ⚠️ **DEFERRED, OPEN, and named as reviewer work.** The fixture image is 274 432 B, so the owed mutant `the-whole-image-reading-is-skipped-when-the-image-is-large` reds only for thresholds below that, and every threshold worth writing is above it. **I did not write a fixture-scaled version**: a mutant whose constant is chosen to be catchable certifies nothing and reads as coverage. `CONTRACT` §6.7 already says the honest repair is a **larger fixture, not a weaker arm** — that is a fixture-runtime decision (the unit is 65 s today) and it is the next reviewer's first item. **Named, not silently dropped.** |
| `H-rbk-10` | `--apply-all`'s tree restore **destroys uncommitted `TODO-`/`REPORT-` files** | **ACKNOWLEDGED and OBEYED** — every mutant script and gate edit in this pass was committed before any runner invocation, which `H-rbk-6` independently requires. Operator lane. |

### The builder's §8 contract corrections, both landed

1. ✅ **§2 P3's *"no two of them nest"* over-read its own table.** The table's first row is `DETECTS ·
   DETECTS`. Corrected in place to *"no one of them subsumes the others"*, with the note that the conclusion
   — ⭐ *a fix may ADD a reading and may not REPLACE one* — rests on rows 2 and 3. 🚨 **The over-reading was
   not free: the overlap the sentence denied is exactly what took `g-img-b`'s job away**, which is why
   nobody expected that vacuity.
2. ✅ **§4's claim for the foreign-index sub-arm.** Corrected — §2.1.

### And a correction of mine to the contract, measured

`CONTRACT` §6.7's fifth owed mutant said of *the-refusal-is-returned-instead-of-joined* that **"`G-RBK-d`
must fail as VACUOUS"**. **It does not.** Measured: with `Seal` returning the certification's refusal at the
moment it is computed, **the whole of `gates/seal-readback` stays GREEN, all four arms** — because the seal's
own refusal is a non-empty operator-facing sentence, so `seen > 0` and the vacuity guard never fires. What
reds is `gates/seal-image`: `G-IMG-b` on the property and `G-IMG-d`'s positive control beside it. The mutant
is therefore recorded **there**, where it measurably reds, as
`g-img-b-the-refusal-is-returned-instead-of-joined` — and `G-IMG-d` had **no recorded mutant at all** before
this pass.

---

## §5 The two repairs outside this unit

### `gates/seal-image` `g-img-b` — VACUOUS, not rotted

```
$ sh scripts/mutants.sh --apply gates/seal-image/mutants/g-img-b-the-parse-is-asked-as-pragma-schema_version.sh
  g-img-b-…: GREEN (gate TestGImgB_… STAYED GREEN under this mutant — the gate is VACUOUS)
```

`24SPILL-P38`'s fix added `PRAGMA quick_check` to `parseCertify`, and `quick_check` **also detects
`G-IMG-b`'s forged `sqlite_schema` row**. The mutation still applied perfectly — the builder lifted the block
out whole precisely to keep that anchor byte-identical — and the arm simply stopped depending on it.

⭐ **A MUTANT ROTS BY EFFECT AS WELL AS BY ANCHOR, AND THIS IS THE FIRST EFFECT-ONLY INSTANCE IN THIS TREE.**
`--verify-applies` cannot see it; `--verify-coverage` counts the file and is satisfied; only running the
mutant sees it. **The channel that saw it was the builder telling the reviewer.**

Repaired so the mutant means its own name: *"the parse is asked as `PRAGMA schema_version`"* now replaces
**both** readings, because the certification is now two statements. ⚠️ **And that is not a weaker bug but a
more likely one** — `gates/seal-readback` §6.3 obliges the builder to price the new reading, `24SPILL-P31` is
the row it will be read against, and *"the seal is O(image) now, make it O(1) again"* is exactly the pressure
under which two statements become one header word. Re-measured **RED**.

### `gates/seal-absence` `g-abs-d` — ROTTED by `24SPILL-P39`

Tree-wide `--verify-applies` over every `mutants/` directory, nested ones included: **one** rotted mutant,
and it is this one. `24SPILL-P39` rewrote the deferred sealed close from `_ = sealed.Close()` to
`shutdown.sealReported(*missionID, storePath, sealed.Close())` — **a fix, not a regression** — and half (B) of
the mutant, which guards that defer so the fallback boot does not nil-deref, stopped applying. ⭐ **The
script's own half-applied self-check is what caught it**; a mutant without one would have reported a red it
did not cause.

The repair matches the **property** (*the line that defers the sealed close*) rather than an argument list —
the r66 repair's own law — and is anchored to **line start**, because `main.go` quotes the old form in a
comment thirteen lines above (`docs/04` #5, `H-rbk-7` from the other side). Re-measured **RED**.

**`H-r46-1` stands and it was unpaid for six rounds:** every fix is a candidate rot event for every mutant in
the tree, and nothing in the loop notices. This pass paid it and re-measured the debt at **zero**.

---

## §6 What the builder was right about

- 🚨 **`H-rbk-2`, `H-rbk-3` and `H-rbk-1` — three hand-backs, all three confirmed by measurement, all three
  real.** Two of them are defects in mutants the reviewer certified and one is a defect in an arm the
  reviewer wrote and then described inaccurately in its own contract.
- ⭐ **`H-rbk-3` was measured in a `git worktree` at the commit BEFORE the builder's first product change**,
  so it could prove the rot was not its own. That is the right way to hand something back and it is why no
  time was spent arguing about attribution.
- ✅ **The `docs/04` #5 discipline held twice in one pass** — once when the builder's comment rotted `g22c`,
  and once when this reviewer had to anchor a repair away from a comment quoting the same code.
- ✅ **§8's two prose corrections were both right**, and the first of them explains the second hand-back:
  the exam over-read its own table, and the overlap it denied is what made `g-img-b` vacuous.
- ✅ **The fix's shape is right where it would have been easy to be wrong.** `withheldEngineWords`
  **replaces** the text rather than wrapping it — `fmt.Errorf("%w")` and `errors.Join` both compose the
  wrapped error's `Error()` into their own, so a wrapper is a longer message with the engine's words still in
  it — and it is a **no-op** on every error that is already this appliance's own sentence, which is the half
  that keeps it from becoming a blanket. Both are asserted by the mutants above and neither was asked for in
  those words by the contract.

---

## §7 What these mutants still do NOT certify

Named rather than left to be discovered, in the shape `CONTRACT` §5 uses:

- 🚨 **A SIZE THRESHOLD ABOVE 268 KB** — `H-rbk-9`, open, reviewer lane, first item next pass.
- **`the-certification-is-asked-of-the-path-instead-of-the-bytes`** — `CONTRACT` §6.7's second owed mutant.
  `G-IMG-a` is claimed to catch it; **not measured this pass**, and it belongs in `gates/seal-image`'s
  directory. Open.
- **Whether the certification is COMPLETE.** These arms drive five acts. `CONTRACT` §5 says this already and
  nine mutants do not move it: a fix that answers exactly these five and nothing else passes.
- **The `(rows, error)` pair through `cmd/scd`.** `H-r72-1` and `H-rbk-5`. No arm here is binary-level.
- **`Store.Append`.** `24SPILL-P43` (MED, OPEN, REVIEWER lane) — the record's **production writer** is not on
  the `withheldEngineWords` seam, and `G-RBK-d` does not drive it. That row is gate-first reviewer work and
  is **not** discharged by this pass; ⭐ its (P-c) is precisely the law §2.2 above re-learned — **the
  evidence must be a sweep over the class, not a sample.**

---

## §8 Queue

1. 🚨 **`24SPILL-P43`** (MED, OPEN · REVIEWER, gate first) — `Store.Append` off the seam. Its own (P-c)
   requires the gateable property to be a **census over both the anchor page and the tail page**, because a
   gate that merely adds `Append` to `G-RBK-d`'s message list over the existing payload passes without fixing
   anything. **`dbstat` is available in `modernc.org/sqlite`** — attribute pages to objects rather than
   searching for the first that qualifies.
2. **`H-rbk-9`** — a larger fixture for `gates/seal-readback`, so a size-conditional certification can be
   redded.
3. **`24SPILL-P41`, `24SPILL-P42`** (both MED, OPEN · REVIEWER, gate first) — unchanged from `REVIEW-r79`.
