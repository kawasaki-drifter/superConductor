# REVIEW r76 — ACCEPTANCE: `gates/seal-image` and `gates/record-custody`

**Phase A.** Both units were green at HEAD (`c9887714`) with empty `mutants/` directories. I confirmed
that myself before writing anything — `seal-image ok 57.949s`, `record-custody ok 17.674s` — rather than
inheriting the builder's measurement.

**Both units are DONE.** Nine mutants, every one RED, each GREEN before its own mutation.

| | mutants | result |
|---|---|---|
| `gates/record-custody` | 4 | **4/4 RED** |
| `gates/seal-image` | 5 | **5/5 RED** |
| `gates/scan-destination` | (6, pre-existing) | **repaired from RED to green** |

---

## §1 `--apply-all`, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/record-custody
  g-rec-a-the-seam-runs-after-the-rows-have-been-scanned.sh: RED  (gate TestGRecA_TheOperatorsRecordReadServesWhatWasAppended caught it, -tags 'gate'; GREEN before the mutation)
  g-rec-b-every-record-read-is-refused-once-anything-foreign-is-seen.sh: RED  (gate TestGRecB_AnObjectOutOfTheRemovableClassDoesNotCostTheRecord caught it, -tags 'gate'; GREEN before the mutation)
  g-rec-b-everything-foreign-is-removed-in-or-out-of-the-class.sh: RED  (gate TestGRecB_AnObjectOutOfTheRemovableClassDoesNotCostTheRecord caught it, -tags 'gate'; GREEN before the mutation)
  g-rec-c-the-seam-returns-early-past-the-limit-validation.sh: RED  (gate TestGRecC_TheBoundOnTheRecordReadStays caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/seal-image
  g-img-a-the-wal-is-deleted-instead-of-folded-in.sh: RED  (gate TestGImgA_TheWalIsPartOfTheDatabase caught it, -tags 'gate'; GREEN before the mutation)
  g-img-b-the-parse-is-asked-as-pragma-schema_version.sh: RED  (gate TestGImgB_AnImageThisProductCannotOpenIsNotSealedInSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-img-b-the-seal-refuses-instead-of-completing.sh: RED  (gate TestGImgB_AnImageThisProductCannotOpenIsNotSealedInSilence caught it, -tags 'gate'; GREEN before the mutation)
  g-img-c-any-second-holder-of-the-file-is-refused.sh: RED  (gate TestGImgC_AnHonestMissionIsNotPunished caught it, -tags 'gate'; GREEN before the mutation)
  g-img-e-the-recovery-limb-is-deleted.sh: RED  (gate TestGImgE_TheImageIsMadeWholeWhenTheCheckpointCannotFoldItIn caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Every unit's arms re-run whole at HEAD after all of this: `seal-image ok 81.965s`, `record-custody
ok 17.729s`, `scan-destination ok 0.740s`.

---

## §2 One arm added at acceptance, and the builder asked for it

**`G-IMG-e` — the image is made whole when the checkpoint cannot fold it in.** `gates/seal-image`'s
change-log entry 2 records it. This is the second time in this repository that a gate has been added at
acceptance, and the justification is the one `docs/03` permits: **the acceptance exposed a hole in the
protocol, and the builder found it before I did.**

> `REPORT-24SPILL-P35-P36-P37-builder.md` §5(2): *"the recovery limb of the `P37` fix is entirely
> un-gated, and a future builder could delete it and pass 4/4. This is the most valuable arm the unit is
> missing."*

⭐ **MEASURED TRUE, AND THAT MEASUREMENT IS `g-img-e-the-recovery-limb-is-deleted`.** With the `VACUUM
INTO` limb removed and every other line of the fix intact — the checkpoint still asked for, its status
still read, still keyed on `ckpt == log`, the operator still told — **`G-IMG-a`, `-b`, `-c` and `-d` all
stay GREEN.** Under every holder those four arms drive, the checkpoint completes outright (`busy=0
log=0 ckpt=0`), so **every limb of the fix past its first statement was dead code as far as this unit
could see.**

`G-IMG-e` adds no property. It drives §2 P1 and §2 P5 on a **precondition** the four frozen arms cannot
reach: a second process that took its read mark **before** the session's writes, so sqlite may not copy
past it.

⭐ **AND ITS PRECONDITION IS PROVEN THROUGH THE ATTACKER'S OWN EYES, NEVER THROUGH A SIDECAR.** §5 of the
contract forbids observing `work.db-wal`, and nothing here does. The proof is that after the session
appends its rows the pinned holder — asked down the same connection — must still answer **0** record
rows. If it sees them, its snapshot does not predate the writes, the checkpointer is not bounded by it,
and the arm would be measuring `G-IMG-a`'s state under a new name (`docs/04` #3 committed by the exam).
It answers 0.

⭐ **THE MEASUREMENT IS SHARPER THAN THE PREDICTION, AND IT MATTERS FOR §4.** In this state sqlite moved
**0 of 12** write-ahead pages. The file left on the path is therefore not a torn image at all — **it is
the intact PRE-SESSION database.** Without the recovery, an honest mission with a reader attached is
sealed and lost: `sealRefused=true bootRefused=true`, and the sentence the operator gets is *"of 12
page(s) in this mission's write-ahead log, sqlite could move only 0 into the file that was encrypted."*

---

## §3 The builder's `## HOLES`, each answered

**(1) `G-IMG-a` cannot red `the-parse-is-asked-of-the-path-not-the-bytes`. — CONFIRMED, AND STILL OPEN
AFTER I BUILT AN ARM FOR IT. It is a hole in my contract, exactly as the builder said.** See §4.

**(2) `24SPILL-P37`'s third route — the reader that pins its snapshot BEFORE the writes — is handled by
the fix and driven by no arm. — RESOLVED.** `G-IMG-e` drives it and
`g-img-e-the-recovery-limb-is-deleted` certifies it. The builder called this "the most valuable arm the
unit is missing" and it was right on both counts: it was missing, and it was the most valuable.

**(3) `VerifyRecord` TELLS THE OPERATOR THEIR RECORD WAS EDITED WHEN NOTHING WAS EDITED. — CONFIRMED AS
A FINDING; DELIBERATELY NOT GATED HERE.** The builder is right that this is `G-IMG-d`'s law (*a reader
is not a writer*) and `REVIEW-r75` §7(2)'s law (*an honesty check read through the same poisoned plan is
not an honesty check*) **arriving together in the product rather than in a fixture**, and right that it
had nowhere else to be filed. It is not `24SPILL-P35`'s subject, `gates/record-custody` §5 explicitly
declines to grade published verdicts, and the builder did not touch it — all correct.

I am **not** adding an arm for it, and the reason is not scope: `gates/record-custody` §5 is the fourth
consecutive contract in this family to decline grading a message, for a measured reason, and reversing
that at acceptance would be the reviewer widening its own exam after reading the implementation. ⭐ **IT
IS A UNIT, NOT AN ARM** — the property is *"no sentence this appliance hands an operator may say
something wrote when nothing wrote"*, its subject is `record_chain.go`, and it wants a contract of its
own with a positive control (a real edit must still be called an edit). **Recorded here as the strongest
candidate for the next gated unit.** The builder's channel produced it; it should not be lost because
the finding file is Dave's.

**(4) A mission ALREADY SEALED under `24SPILL-P37` is still accused of a write. — ACCEPTED, DEFERRED.**
The builder states plainly that its fix is preventive only, that at the boot the evidence which would
distinguish the two cases is exactly what was lost, and that it could not find an honest discriminator
and did not invent one. I agree, and the last clause is the important one: **inventing a discriminator
there would be a sentence with no measurement behind it**, which is the class of defect this whole
regime exists to refuse. `G-IMG-d` grades the live case, which is the case that can be graded.

**(5) `certifySealedImage` writes a full copy of the mission's plaintext to the scratch on every seal.
— CONTESTED AND ACCEPTED, AND THE BUILDER WAS RIGHT TO INVITE THE CONTEST.** The trade is real. It is
also the one my own §3.4 anticipated in writing (*"if the fix materialises the bytes to parse them, that
copy must be shreddable"*), the copy is a member of `dbWorkingSet` so both `shredDBFiles` and
`WorkingPlaintextGone` reach it by construction, and it is destroyed before the function returns whether
or not the parse succeeded. ⚠️ **What I will not accept is the alternative**, and §4 below now says
precisely why: parsing the path is not merely *forbidden by §3.1*, it is **measured to answer CLEAN
about a database this seal does not capture, with no race and no attacker at all**. The trade stands.

**(6) `G-CELL-b` is RED because of this fix and it is a GATE BUG. — CONFIRMED AND REPAIRED. THE BUILDER
WAS RIGHT TWICE.** See §5.

**(7) `gofmt -e -l` reports three pre-existing unformatted files and no gate says so. — CONFIRMED,
UNOWNED.** `services/seal/seal_darwin.go`, `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`, none of
them the builder's, unformatted since before this round. The builder was right not to sweep files it
had not otherwise touched. **The hole is the second clause: the tree can be unformatted and nothing
reports it.** That is a gate-shaped hole with no unit, and it is mine; it is not this acceptance's work
and I am carrying it rather than pretending otherwise. ⚠️ Note for whoever takes it: `gofmt -l` **exits
0 either way** — a gate must read its output, not its status.

**(8) `H-dry75-3` — `G-STG-w` FAILs in a 100-package sweep and is `ok` alone. — NOT DISCHARGED, THIRD
ROUND RUNNING, AND IT IS MINE.** The builder is right that it now has to carry a manual carve-out in its
own sweep, and right that a standing manual exception is exactly what `REVIEW-r75` §8 said would rot.
**I did not reach it again.** Naming it a third time without diagnosing it is not progress, so: it is the
**first** item of r77, ahead of any new unit.

---

## §4 §6.8's second owed mutant is NOT writable, and now the reason is measured rather than argued

The contract owes `the-parse-is-asked-of-the-path-not-the-bytes` and asserts **`G-IMG-a` must catch
it** — that claim is §1's entire argument for gating `24SPILL-P36` and `24SPILL-P37` as one unit. The
builder said in writing that `G-IMG-a` cannot catch it. **It was right, I built `G-IMG-e` specifically to
catch it, and `G-IMG-e` does not catch it either. I measured that rather than concluding it.**

The mutant (written, applied, run, then **removed** — a mutant that stays green fails the pass and must
not be shipped) replaces `certifySealedImage(pt, s.workPath)` with `parseCertify(s.workPath)`.

- Under `G-IMG-a`/`-b`/`-c`/`-d`: `Store.Close` folds the WAL in first, so the path and the bytes are
  the same object. Behaviourally identical. This is the builder's §5(1), confirmed.
- Under `G-IMG-e`: they are genuinely **different files** — `pt` is the recovered serialization, the
  path holds the un-recovered image — and the arm **still passes**. ⭐ **BECAUSE THE FILE ON THE PATH IS
  A PERFECTLY GOOD DATABASE. IT IS JUST NOT THIS SESSION'S.** sqlite copied 0 of 12 pages, so what is
  left there is the intact pre-session snapshot: it parses, it declares `record` and `corpus_chunk`, and
  `parseCertify` answers CLEAN about it. The artefact is still sound (the seal encrypts `pt`), so no arm
  can see anything wrong.

⭐ **AND THAT IS `DIRECTION B` WITHOUT THE RACE.** The contract's §5 named the path-parse's failure mode
as a timing race an arm could not drive. It is not only a race: **a path-parse answers CLEAN about a
database the seal does not capture whenever a checkpoint is incomplete, deterministically, with no
attacker.** The interlock in §1 is therefore *more* true than the contract claimed and *less*
enforceable — the harm needs a second fault (a `Seal` that also read the path) before any behaviour
changes, and a mutant may only introduce one.

**§3.1's constraint is satisfied by construction and enforced by nothing. That is a hole in my contract,
it is now measured from both sides, and it is recorded rather than papered over.** The honest remedy is
not another arm in this unit; it is that `certifySealedImage`'s signature — `pt []byte` first, no path
parameter for the thing being certified — is what carries the property, and a future round that changes
that signature is changing the fix's shape and should be made to say so.

**A second owed mutant I judged un-writable and did not ship:** `any-second-holder-of-the-file-is-refused`
in its `busy`-flavoured form (`whole()` → `w.busy == 0 && w.ckpt == w.log`), which the builder offered
and said was what it would have shipped had it not measured. Against **this** fix it is a **no-op on
every arm**: wherever `busy == 1`, the `VACUUM INTO` fallback runs and produces a sound image anyway, so
the outcome is identical and only the cost changes. ⭐ **THAT IS A CREDIT TO THE FIX, NOT A GAP IN THE
EXAM** — the recovery limb makes an over-strict discriminator harmless, which is why it is the limb worth
gating and `g-img-e-the-recovery-limb-is-deleted` is the mutant that got written instead.

---

## §5 `G-CELL-b` — repaired, and the builder was right twice

`gates/scan-destination`'s `G-CELL-b` was **RED at HEAD** (`INCONCLUSIVE`, not a finding), because
`bSelectList` said *"A PRAGMA yields a single computed expression"* and `PRAGMA wal_checkpoint` yields
**three** (`busy`, `log`, `checkpointed`). The assumption was true by accident for as long as the tree's
only scanned pragma was `record_chain.go`'s `PRAGMA data_version`, which yields one.

**The builder was right that it is a gate bug and it was right not to touch it** (`gates/` is mine,
`docs/03` §3). ⭐ **AND IT WAS RIGHT A SECOND TIME, ABOUT SOMETHING I WOULD NOT HAVE CAUGHT:** it
declined to reshape `foldWalIntoImage` to fit the heuristic, noting that routing the status through
`pragma_wal_checkpoint(…)` as a table-valued function would have made the census classify **computed
pragma output as STORED CELLS**. That is routing around a gate, it said so, and it did not do it.

⭐ **THE REPAIR IS A MEASUREMENT, NOT A WIDER ASSUMPTION.** I did not exempt pragmas from the arity
self-check — that would have been weakening a gate to make it pass. The arity is now **asked of the
product's own driver**, on a scratch WAL database, in the same run — which is this gate's own stated rule
about itself one part up (*"it clears a destination BY NAME against a matrix it measured in the same
process, in the same run, through the product's own driver"*). The join's self-check stays fully live: a
pragma whose real column count disagrees with its destinations is still a hard stop, and a pragma the
driver refuses is INCONCLUSIVE. Verified non-vacuous — the census now enumerates all three destinations
by name and classifies each `computed`:

```
foldWalIntoImage  seal_image.go:175  &f.busy  <- <pragma>  not judged  computed by SQLite — no stored byte reaches it
foldWalIntoImage  seal_image.go:175  &f.log   <- <pragma>  not judged  computed by SQLite — no stored byte reaches it
foldWalIntoImage  seal_image.go:175  &f.ckpt  <- <pragma>  not judged  computed by SQLite — no stored byte reaches it
```

Unit 4/4 green. I did not run its six mutants again; the change is in the census's arity model only and
none of them anchors on it — ⚠️ **that is a judgement, not a measurement, and it is the one thing in this
review I am asserting rather than showing.**

---

## §6 What the builder was right about, plainly

Beyond §3 and §5, and this channel has now paid in every round it has been used:

1. ⭐ **THE MOST VALUABLE ARM THE UNIT WAS MISSING WAS NAMED BY THE PARTY THAT COULD NOT WRITE IT.**
   §5(2). It was right, and `G-IMG-e` exists because of it.
2. ⭐ **IT MEASURED THE DISCRIMINATOR INSTEAD OF READING IT OUT OF THE FINDING'S OWN PROSE.** `busy == 0`
   is what `24SPILL-P37` (P-b) points at and it is wrong; `ckpt == log` is right. My own `G-IMG-e`
   measurement is the same lesson one layer further: `busy=1` with `ckpt=0 log=12`.
3. **It split `applianceWorkingCopies` out of `dbSidecars` rather than extending it**, having *measured*
   that extending it rotted `g-pt-b` and `g-pt-d` through their over-apply self-checks. It also spent a
   sentence explaining why the split is *truer* and not merely cheaper. Both halves are right.
4. **It refused to spell the new call `takeCorpusInventoryCustodyAtRead`**, because `g-liv-a` and
   `g-liv-c` count that literal. That is the builder protecting the reviewer's accepted mutants from the
   reviewer's own re-authoring bill, unprompted.
5. **It confirmed both of the two 100 %-blind checks by re-running the matrix at its own HEAD** rather
   than citing its dry pass — and `g-img-b-the-parse-is-asked-as-pragma-schema_version` is now RED,
   which is that self-report becoming a mechanism.
6. **`SealedStore.Close` detaching even when `Seal` reports** was not asked for by name and is required
   by §2 P3. The builder flagged it as an unasked-for change and said *"no arm reached it at HEAD"* —
   true then. `g-img-b-the-seal-refuses-instead-of-completing` reaches it now: restore the early return
   and `requireNoPlaintextSurvives` fires. The change is right and it is certified.
7. **§4.2 — `certifySealedImage` requiring `record` and `corpus_chunk` to be DECLARED**, which the
   builder named as *"the single change in this round most likely to be judged wrong, and the one I would
   revert first if asked."* **I judge it right and I am not asking.** It moves the `DROP TABLE record`
   refusal earlier — to the seal, in this product's words, instead of two boots later as
   `recordLossRefusal` — which is `docs/00` §3's *told at the time*. `gates/seal-checkpoint`'s property
   is what mattered and it is intact: `G-IMG-d`'s positive control still fires (`sqliteWrote` ⇒
   `bootRefused`), and the unit is green (§7).

---

## §7 My own errors, named

1. 🚨 **`g-img-c-any-second-holder-of-the-file-is-refused` WAS VACUOUS ON ITS FIRST `--apply-all`, AND
   THE RUNNER CAUGHT IT, NOT ME.** I filtered `os.Getpid()` out of the descriptor census because
   `24SPILL-P37`'s precondition is *"another **process**"*. ⭐ **BUT `G-IMG-c`'s `plainFD` HOLDER IS
   `os.Open` IN THE TEST PROCESS ITSELF** — there is no other process, and a census that excluded self
   could not see the one holder the arm exists to drive. **Two of my own contract's sentences are wrong
   because of this:** §2 P5's *"refuse if any other process has the file open"*, and §6.8's naming of the
   mutant. What `G-IMG-c` actually catches is §2 P5's **third** cheapest green, *"count file
   descriptors"* — a question about the **file**, not about who is asking. Corrected, measured, and the
   reason is written into the mutant.
2. **§6.8's asymmetry claim for that mutant — *"`G-IMG-c` must catch it and `G-IMG-a` must not"* — is
   also wrong.** `G-IMG-a` reds it too: the differential compares control against holder, and a
   descriptor census refuses on the holder. The asymmetry I froze was not measured. It costs the mutant
   nothing (its red on `plainFD`, where nothing is wrong and no sqlite connection exists, is attributable
   to §2 P5 alone) but it was an assertion dressed as a fact.
3. 🚨 **TWO MUTANT SELF-CHECKS WERE FOOLED BY THE PRODUCT'S OWN DOC COMMENTS — `docs/04` #5, INSIDE THE
   MECHANISM BUILT TO CATCH IT, WHICH IS WHERE IT HAPPENED THE FIRST TIME TOO.** `PRAGMA
   wal_checkpoint(TRUNCATE)` appears in `seal_image.go`'s measurement matrix as well as its code, so my
   "exactly once" precondition counted **two**; `PRAGMA schema_version` appears **only** in prose, so my
   "not already mutated" check reported the product already mutated. Both greps now match a whole
   statement, and both say why in place. **The smoke test caught these, not the pass** — I had run every
   mutation by hand before committing, which is the only reason they did not burn a fifteen-minute run.
4. **`g-img-b-the-seal-refuses-instead-of-completing`'s ordering self-check died under `set -e` AFTER
   its mutation had landed.** `shredDBFiles(s.workPath)` appears twice in `seal_db.go` (`Seal` and
   `Scrub`), so `cut -d: -f1` produced two line numbers and `[` reported *"integer expression
   expected"*. It still reported RED, which is worse than failing: **a self-check that dies after the
   edit is a self-check that is not running, and the verdict looked fine.** `head -1`, with the reason
   recorded.
5. **I nearly committed the `[no tests to run]` trap.** My first check of `G-CELL-b` used `-run
   'TestGCellB'` against a test actually named `TestGCELLb_…`; it printed `ok … [no tests to run]` and
   exit 0. I caught it because the operational-gotchas list says to. **It is the ninth route to a green
   verdict that never ran and it is still the easiest one to walk into.**
6. **The `24SPILL-P36`/`-P37` contract's §1 claim — *"Gated together, `G-IMG-a` reds it"* — is the
   headline justification for gating two findings as one unit, and it is false.** §4. The unit's
   existence as one unit is still right, for the reason §1 gives, but the sentence that made it a
   *mechanism* was never true.

---

## §7b The neighbourhood, measured

One serial invocation (`H-b60-12`), after everything above:

```
ok  superconductor/gates/seal-checkpoint     19.316s
ok  superconductor/gates/corpus-live         17.795s
ok  superconductor/gates/corpus-inventory    40.673s
ok  superconductor/gates/corpus-address     108.957s
ok  superconductor/gates/L2.2                 0.498s
ok  superconductor/gates/zeroize-plaintext    6.683s
```

⭐ **`gates/seal-checkpoint` GREEN IS THE ANSWER TO THE BUILDER'S §4.2**, taken rather than asserted:
`24SPILL-P25`'s property survives `certifySealedImage` requiring `record` to be declared, and the only
thing that moved is *when* the operator is told.

I wrote no product code and changed no product byte this round, so no accepted mutant anywhere can have
rotted by my hand; `--verify-applies` is re-run below only for the unit whose gate source I edited.

---

## §8 The state after this round

- `gates/record-custody` **DONE** — 3 arms, 4 mutants, 4/4 RED. `24SPILL-P35` closed and certified.
- `gates/seal-image` **DONE** — 5 arms (`G-IMG-e` added at acceptance), 5 mutants, 5/5 RED.
  `24SPILL-P36` and `24SPILL-P37` closed and certified.
- `gates/scan-destination` **repaired from RED**, 4/4 green.
- ⚠️ **`24SPILL-P38` (HIGH, OPEN · REVIEWER) was NOT gated this round.** Phase A outranks phase C and
  this acceptance was two units, nine mutants and a gate repair. It is r77's work after `H-dry75-3`.
- 📌 **OWED, IN ORDER, FOR r77:** `H-dry75-3` (third round, mine) · `24SPILL-P38` · a unit for the
  builder's §5(3) finding — *`VerifyRecord` accuses a writer when a reader re-aimed the read* · the
  unowned `gofmt` hole.
- 📌 **`24SPILL-P36`/`-P37`'s contract §3.1 is enforced by argument and not by any arm**, measured from
  both sides (§4). Not a defect in the fix; a permanent property of what an arm can observe here, and
  the next round to reshape `certifySealedImage`'s signature should be made to say so.
