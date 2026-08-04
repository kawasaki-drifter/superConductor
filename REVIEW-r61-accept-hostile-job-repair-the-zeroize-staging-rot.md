# REVIEW r61 — ACCEPT `gates/hostile-job` (8/8 mutants RED) · repair 15 rotted mutants in `gates/zeroize-staging`

**Phase A (`docs/03` §2): ACCEPTANCE.** `gates/hostile-job` was green at HEAD with four of its eight arms
uncovered; the `24SPILL-P19`/`P20` fixes had flipped `G-HJ-a` and `G-HJ-c` from RED to GREEN, which is the
event `H-r38-4` (*a mutant cannot be written against a RED gate*) was waiting for.

**No product code was written or changed by this round.** `git diff --stat 23d7fb5b..HEAD -- ':!gates' ':!*.md'`
is empty.

---

## 1. What I did

### 1.1 `gates/hostile-job` — the four remaining mutants

`--verify-coverage` named them before I wrote a line, which is the point of having it:

```
$ sh scripts/mutants.sh --verify-coverage gates/hostile-job
all 4 recorded mutant(s) in gates/hostile-job still apply
MISSING mutants for: TestGHJe_Controls_TheDestructionStillClearsTheOrdinaryTree
                     TestGHJc_NothingTheRunStartedCanWriteAfterTheRunIsDestroyed
                     TestGHJb_TheRefusalSurvivesWhereItIsRight
                     TestGHJa_AJobCannotMakeItsOwnOutputIndestructible
```

| mutant | the defect it ships | reds |
|---|---|---|
| `g-hj-a-the-census-discharge-is-deleted` | `containmentRefusal`'s census discharge deleted — every multi-named regular file refused again, `24SPILL-P19` reverted | `G-HJ-a` |
| `g-hj-b-the-multi-name-refusal-is-deleted` | the multi-name refusal deleted outright, at **both** sites — `24STAGE-P4` restored | `G-HJ-b` |
| `g-hj-c-the-profile-permits-the-fork-again` | `(allow process-fork)` put back into the Seatbelt profile — `24SPILL-P20` reverted | `G-HJ-c` |
| `g-hj-e-controls-a-dangling-symlink-bricks-the-tree` | a dangling symlink refused instead of pruned — an ordinary owned tree never comes back clean | `G-HJ-e`'s CONTROLS |

**The `--apply-all` result, verbatim:**

```
$ sh scripts/mutants.sh --apply-all gates/hostile-job
  g-hj-a-the-census-discharge-is-deleted.sh: RED  (gate TestGHJa_AJobCannotMakeItsOwnOutputIndestructible caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-b-the-multi-name-refusal-is-deleted.sh: RED  (gate TestGHJb_TheRefusalSurvivesWhereItIsRight caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-c-the-profile-permits-the-fork-again.sh: RED  (gate TestGHJc_NothingTheRunStartedCanWriteAfterTheRunIsDestroyed caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-d-own-root-honours-a-chmod-0.sh: RED  (gate TestGHJd_AJobCannotBlindTheCensusThatProvesTheDestructionSafe caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-e-controls-a-dangling-symlink-bricks-the-tree.sh: RED  (gate TestGHJe_Controls_TheDestructionStillClearsTheOrdinaryTree caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-e-own-root-refuses-a-fifo.sh: RED  (gate TestGHJe_AJobCannotPermanentlyDenyTheApplianceItsOwnZeroize caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-f-own-root-swallows-an-outside-hardlink.sh: RED  (gate TestGHJf_TheOwnedRootPowerDoesNotReachTheOperatorStagingTree caught it, -tags 'gate'; GREEN before the mutation)
  g-hj-g-symlink-out-refused-not-removed.sh: RED  (gate TestGHJg_RemovingLitterDoesNotFollowItOutOfTheRoot caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-coverage gates/hostile-job
all 8 recorded mutant(s) in gates/hostile-job still apply
all gates in gates/hostile-job have a recorded mutant that still applies
```

**`gates/hostile-job` IS DONE.** That is the only way anything becomes done here.

### 1.2 `gates/zeroize-staging` — 15 rotted mutants, all 15 repaired and re-measured

The commit before this round (`23d7fb5b`) repaired the four mutants the `24SPILL-P22`/`P23` split rotted and
**flagged the rest, correctly, as older debt it would not absorb**: *"--verify-applies shows ~8 rotted in
zeroize-staging incl. g-stg-a/b/d/h, which were ALREADY rotted at HEAD before this fix."* Measured this
round, it was **15 of 34** — 44% of that unit's certification was dead, which means fifteen gates were
certified by a file existing rather than by anything executing. The debt dates from `24SPILL-P19`'s census
(`6e572cbc`), not from the split.

All fifteen are re-anchored, and **each was verified GREEN-before / RED-after individually** before the
family run — not merely made to apply again. The final pass:

```
$ sh scripts/mutants.sh --verify-applies gates/zeroize-staging
all 34 recorded mutant(s) in gates/zeroize-staging still apply

$ sh scripts/mutants.sh --apply-all gates/zeroize-staging
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**A tree-wide rot census followed, one unit per invocation** (the ROOT form exits 0 having checked nothing —
`operational-gotchas`), over all 67 units carrying mutants: **zero rot anywhere.** The debt is back to the
state r59 last measured.

### 1.3 The `23d7fb5b` verification that was owed

That commit said *"verification (applies AND still reds its gate) follows"* for the four mutants it
re-anchored. It had not happened. **An APPLY is not a RED**, and a re-anchored mutant that applies is exactly
the artefact that reads as certification while certifying nothing. Measured this round:

- `gates/rest-plaintext --apply-all` → **5/5 RED**, including both re-anchored ones (`g-rest-b`, `g-rest-d-unlink`)
- `g-stg-c` and `g-stg-g` applied individually → **RED** each

---

## 2. The two findings this round produced, both about gates and both mine

### 2.1 `G-HJ-b`: MY OWN CONTRACT NAMED THE WRONG SITE, and the one-site mutant proved it

`gates/hostile-job/CONTRACT.md` §6 — which I wrote at r60 — named the owed mutant as *"the refusal is
deleted outright (`containmentRefusal`'s `names > 1` arm removed)"*. I wrote exactly that. **`G-HJ-b` stayed
GREEN.**

```
Destroy() err = "…/staging/corpus-b.txt: is a regular file with 2 names (hard links), so these bytes are
reachable from somewhere this destruction is not scoped to — it was NOT overwritten and NOT removed…"
Gone()=false            [seal_db.go:502 — descriptorRefusal, NOT staging_shred.go:461]
```

**The rule is enforced twice, independently**: once by the TRAVERSAL (`containmentRefusal`, on the count the
walk established) and once at the DESCRIPTOR THE OVERWRITE IS ABOUT TO WRITE (`descriptorRefusal`, on the
fstat, after the open). `24SPILL-P19`'s fix never relaxed the second — it made it *unreachable* for the case
it legalised, by removing the surplus names FIRST so the object genuinely has one name by the time it is
written (`stagingScan.surplusNames`, *"THE ORDER"*).

⭐ **A RULE ENFORCED AT TWO SITES NEEDS A MUTANT THAT DELETES BOTH — AND UNTIL ONE IS WRITTEN, NOTHING IN THE
EXAM KNOWS THERE ARE TWO.**

**This is not a vacuity finding and I want to be precise about that**, because it would be easy to bank it as
one. Under the one-site deletion the product was still correct in every respect `G-HJ-b` asserts: it refused,
it named the entry, the operator's bytes were intact, `Gone()` was honestly false. Green was the RIGHT
answer. What was wrong was my mutant, and behind it my contract, which described a single-site refusal that
has been double-sited since `24STAGE-P4`. The recorded mutant now deletes both guards and `G-HJ-b` reds with
`24STAGE-P4` verbatim — the operator's file outside the root overwritten, `Destroy()` `<nil>`, `Gone()` true.

**The discrimination `CONTRACT` §5 exists for is now MEASURED rather than argued.** Cross-run both ways:

| applied | `G-HJ-a` | `G-HJ-b` | `G-HJ-d` | controls |
|---|---|---|---|---|
| `g-hj-a` | **RED** | GREEN | RED | RED (`HLINK`) |
| `g-hj-b` | GREEN | **RED** | GREEN | — |
| `g-hj-e-controls` | — | — | — | **RED** (`DANGLING`), denial arms GREEN |

Neither mutant reds the other's arm. A unit whose arms all fail in the same direction cannot tell a fix from
a deletion; this one now demonstrably can.

### 2.2 `G-HJ-c`'s assertions had never executed, on this box, ever

`G-HJ-c` passes at HEAD **by refusal** — the profile denies the fork, the arm logs it and returns in about a
second (`CONTRACT` §4 anti-vacuity 1). That is the property holding and the arm is right to pass. It also
means the destruction, the 9-second wait and the re-walk — the entire subject of the arm — are dead code
until something permits the fork again. `g-hj-c` is the only thing that has ever run them. A gate whose
assertions have never executed is certified by nothing, so this mutant is not a formality on a green arm; it
is the arm's first execution, and it takes ~20 s instead of ~1 s, which is itself the evidence.

### 2.3 The rot pattern, and the one mutant that had become a NO-OP

Of the 15 rotted mutants, the split by cause is worth recording because it is not what the word "rot"
suggests:

| cause | count | what actually happened |
|---|---|---|
| the OVER-APPLY SELF-CHECK rotted, the mutation was fine | **7** | `g-stg-i`, `g-stg-n`×3, `g-stg-o`, `g-stg-p`, and `g-stg-b`'s survivor count |
| the anchor moved (the mutation's target line) | 6 | the census moved the plaintext append out of the walk |
| the anchor was NOT UNIQUE | 1 | `g-stg-b2` matched a bare `survivors = append(survivors, err)` at three tabs with no `/g`, so it rewrote **the first in the file** — and `24SPILL-P19` inserted a new loop AHEAD of it, so the mutation silently moved to a different defect |
| the mutation had become a **NO-OP** | 1 | `g-stg-j-names` |

⭐ **IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION** (`H-r46-1`'s law, re-earned 7 times in one
unit). Every one of those seven was repaired by re-stating the property the check measures, never by
re-pointing a grep at whatever is there now.

⭐ **AN ANCHOR THAT IS NOT UNIQUE IS A HYPOTHESIS ABOUT FILE ORDER.**

**And the new one, which is the most dangerous of the four:**

⭐ **WHEN THE CODE A MUTANT TARGETS IS REPLACED, RE-ASK WHETHER THE MUTATION STILL EXPRESSES THE DEFECT — NOT
ONLY WHETHER IT STILL APPLIES.** `g-stg-j-every-file-has-too-many-names` widened a link-count bound
(`names > 1` → `names >= 1`) in the traversal. That bound no longer exists; its successor is
`containmentRefusal`'s `e.names <= 1` early return, and widening *that* changes nothing, because the census's
second discharge (`censusComplete && foundInRoot == e.names`) catches an ordinary single-named file one line
later and returns nil anyway. Had I re-pointed the anchor at the nearest-looking line, the mutant would have
applied, compiled, and mutated **nothing** — `docs/04` #3, a name pointing at nothing, recorded as evidence
that the gate is sound. The defect is now re-expressed where it lives, at the count itself
(`entry.names = names + 1`): every single-named file claims a name the census cannot account for, every
regular file is refused, and the zeroize can never complete. Verified RED on the anti-vacuity subtest.

---

## 3. The builder's `## HOLES`, resolved or deferred

**There is no `REPORT-*.md` for the `24SPILL-P22`/`P23` fix (`91bf986e`), which is the highest-value channel
this loop has and it went missing for a HIGH-severity destroyer change.** The fix was landed by the
reviewer/prover hand on the builder's behalf (the commit says so). The substance survived in the commit
message, and I am treating that message as the report; recording the gap so it is not read later as "the
builder had no holes."

From `91bf986e`'s message, treated as the report:

1. **"Unreported-by-builder but verified benign: three `staging_shred_*_test.go` unit tests thread the new
   `operatorSupplied` arg…"** — RESOLVED, and the honesty is the useful part: it flags a change nobody asked
   about rather than letting it pass as incidental. Path-A tests stayed on path A; I confirmed no gate arm
   moved.
2. **"Status stays OPEN until mutants certify + prover falsifies."** — RESOLVED for the mutant half by this
   round: `G-HJ-d`/`e`/`f`/`g` were certified at `546b2b7d` and `G-HJ-a`/`b`/`c`/controls now are. The prover
   half is not mine. `Status` is Dave's; I have not touched `OPEN-FINDINGS.md`.
3. **`23d7fb5b`'s "SEPARATE, OLDER DEBT — NOT absorbed here: ~8 rotted in zeroize-staging"** — RESOLVED, and
   the estimate was low: it was 15. Absorbed in full this round (§1.2). Scoping that commit to the four its
   own change caused was the right call — a repair pass that quietly widens is a repair pass nobody can audit.
4. **`546b2b7d`'s "Flagged for the builder (not edited here, lane hygiene): `StagingHalf`'s code comment
   repeats the '24STAGE-P4 restored' overclaim"** — STILL OWED, still builder-lane, still not edited by me.
   Confirmed present at `staging_shred.go`. It is a comment asserting a property that was measured false
   (`CONTRACT` §5.6); `docs/04` #5 is what makes that worth a line rather than a shrug.

## 4. Two `OPEN · REVIEWER` rows measured as discharged (Status is Dave's; I have not edited the file)

- **`24REST-P1`** (MED — *the standing effect detector cannot tell an unlink from a shred*). The row's own
  fix shape is *"hold the inode open across the destruction and read it afterwards."* `G-REST-d`
  (`gates/rest-plaintext/g_rest_bytes_test.go`) does exactly that and is certified by
  `g-rest-d-the-half-unlinks-instead-of-shredding`, **measured RED this round**. r59 landed both, after the
  row was filed. **Residual, stated so it is not read as a full closure:** the row's REACH clause names all
  five halves; `G-REST-d` observes the COMPUTE half — the one `24SPILL-P18` actually arrived in. The other
  halves are still graded on existence.
- **`24REST-P2`** (LOW — *the contract claims an arm drives the real sandbox runner; no arm imports it*).
  `gates/rest-plaintext/CONTRACT.md` §3 now carries an explicit `CORRECTION, r59 (24REST-P2)` block that
  states the sentence was false and measured false, says what `G-REST-a` actually does, and points at
  `G-REST-d` as the arm that does drive the runner. Re-measured: `g_rest_bytes_test.go` 9 references to
  `sandbox`, `g_rest_composition_test.go` 11.

## 5. Things the builder was right about

1. **Refusing to absorb the older rot into `23d7fb5b`.** *"This commit is scoped to the 4 THIS change
   rotted."* Scoping a repair to its cause is what let this round measure the real number (15, not the
   estimated 8) against a clean baseline instead of inheriting a mixed one.
2. **`91bf986e`'s refusal to make `treeOwnership` a flag.** *"the power belongs to the CALL SITE —
   ShredOwnedRoot vs ShredStagingDir"*, and the reasoning is explicitly `24TRIP-P6`'s two-lists defect. It is
   also what made `g-hj-f` writable as a one-identifier mutation, which is the property `CONTRACT` §5.5 asks
   for: a bound a reviewer can see in a diff.
3. **Keeping the name `ShredStagingDir` rather than renaming to `ShredOperatorStaging`** — *"renaming made it
   a 15th A03 test-only export."* That is the builder noticing its own fix would move a different gate's
   ledger, and choosing the smaller change. Correct, and not obvious.
4. **`546b2b7d`'s handling of the `g-hj-f` vacuity** — it caught a gate of mine staying green under its own
   mutant, said so plainly, rewrote the fixture to the real (narrower) bound and recorded that *"24STAGE-P4
   restored" was an overclaim*. That is the mutant step working, on a reviewer artefact, and it is the
   precedent §2.1 above follows.

## 6. My own errors, named

1. **`gates/hostile-job/CONTRACT.md` §6 (r60, mine) named ONE site for a rule that has TWO.** The full
   account is §2.1. The contract is the thing that is supposed to stop a mutant being derived from whatever
   shape the fix happens to take, and here it steered the mutant wrong. It was the `--apply-all` run that
   caught it, not me reading.
2. **I nearly re-pointed `g-stg-j-names`'s anchor at the nearest-looking bound.** `containmentRefusal`'s
   `e.names <= 1` is one keystroke from the old `names > 1` and reads like the same check. Widening it is a
   no-op (§2.3). I caught it by asking what the census would do next rather than by matching the shape — but
   the honest version is that the *shape* is what I reached for first, and the only reason it did not ship is
   that this file's own law says to measure.
3. **I raised `g-stg-k`'s added-line bound from 1 to 2 by reasoning and it was wrong.** The replacement is
   two lines, so I assumed two additions; git aligns the second (it is byte-identical to a line inside the
   block being replaced) and records one. `g-stg-h`'s bound of 2 is 2 because it mutates that file at two
   separate SITES, not because its replacement is two lines. The script's own check caught me. The measured
   value and the reason are now in the script, because the next person will reason the same way.
4. **I ran `scripts/mutants.sh --apply` on a re-authored mutant before committing it** and got
   `SELF-MUTATION — the mutant modified the gate dir it is certifying`. The runner is right and the guard is
   load-bearing; the re-anchor loop for the remaining fourteen was done by hand (apply · run the one gate ·
   `git checkout -- services/`) and only re-run through the runner from a committed baseline.
5. **A `python3` heredoc patch silently half-applied across a three-file loop** (an assertion threw on a
   fourth, unrelated script mid-iteration), and the two unpatched scripts then reported `FAIL` against a
   partially-mutated tree — which for a moment looked like two gates being RED at HEAD. It was not. Recorded
   because a batch edit that fails halfway through, in a loop that also runs the verification, manufactures
   exactly the reading the exam exists to prevent.

## 7. Files

```
gates/hostile-job/CONTRACT.md                                        §6 rewritten (8/8 measured) + §6.1, §6.2, change log
gates/hostile-job/mutants/g-hj-a-the-census-discharge-is-deleted.{sh,gate}                NEW
gates/hostile-job/mutants/g-hj-b-the-multi-name-refusal-is-deleted.{sh,gate}              NEW (two sites)
gates/hostile-job/mutants/g-hj-c-the-profile-permits-the-fork-again.{sh,gate}             NEW
gates/hostile-job/mutants/g-hj-e-controls-a-dangling-symlink-bricks-the-tree.{sh,gate}    NEW
gates/zeroize-staging/mutants/  15 scripts re-anchored:
    g-stg-a · g-stg-b · g-stg-b2 · g-stg-d · g-stg-h · g-stg-i · g-stg-j ·
    g-stg-j-names (RE-EXPRESSED, not re-anchored) · g-stg-j-refusal · g-stg-k ·
    g-stg-n-every-device · g-stg-n-as-shipped · g-stg-n-recorded-anyway · g-stg-o · g-stg-p
```

## 8. State at the end of this round

```
gates/hostile-job        ok   8 arms, 8 mutants, 8 RED, 0 MISSING, 0 rot
gates/rest-plaintext     ok   5 mutants, 5 RED  (G-REST-c, a livegate arm, is still MISSING a mutant — pre-existing, owed to a box pass)
gates/zeroize-staging    ok   34 mutants, 34 RED, 0 rot
gates/zeroize-plaintext  ok
tree-wide rot census     0 rotted mutants across all 67 units carrying mutants (one unit per invocation)
```

**Still owed, and not this round's:** `24SPILL-P21` (MED, latent) is gated (`G-REST-e` + the A03 ledger, both
mutant-certified at `8980000d`) and awaits a BUILDER fix. `G-REST-c`'s missing mutant is a livegate arm and
needs the box. The `StagingHalf` comment overclaim (§3.4) is builder-lane.
