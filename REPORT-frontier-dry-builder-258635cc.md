# REPORT — BUILDER dry pass at `258635cc` (from `6ea44da5`, after `REVIEW-r84`)

**Nothing was gated for me, and I did not build anything.** `gates/destroyed-warning/CONTRACT.md` §7:
*"CONTRACT ONLY. NO ARM IS AUTHORED. THE BUILDER MUST NOT TREAT THIS DIRECTORY AS BUILDABLE WORK."*
`PROMPT-BUILD.md` §2 says to stop and say so. **Said.** The pass then spent itself on the one thing §7 names
as the blocker, per the dry-pass precedent.

| | |
|---|---|
| product code written | **none** |
| `gates/` files touched | **none** |
| written | `services/knowledge/zz_p48b_manufacture_probe_test.go` (a probe; it does not count) + `TODO-dry-b86-builder.md` |
| commit | `258635cc` |

---

## §1 WHAT I MEASURED AND WHY THAT WAS THE WORK

`REVIEW-r84` §7 and `CONTRACT.md` §4(c) end on the same admission:

> ⚠️ *"Whether `old.Close()` returns an `engineImageSentences` member over a damaged working image is
> **UNMEASURED** and is the first thing §5's arm must establish. If it does not, the route is a structural
> exposure with no demonstrated trigger and the arm must say so rather than assert it."*

And §7: *"The next reviewer pass's first work is to drive §4(c)'s manufacture."* **A manufacture is a domain
measurement, not a gate.** Freezing an arm over a trigger nobody has seen fire is the vacuity the unit was
filed to describe; measuring the trigger is builder work and it is cheap only before the arm exists.

---

## §2 ⭐ A THIRD AXIS, AND THE CONTRACT HAS TWO

§2 quantifies over **SITE** and **WARNING**. §4(b) classifies a composition by **POSITION** — above or below
the seam's defer. Position decides whether the seam *runs after* a composition. **It does not decide whether
the seam can ever FIRE on it.** For that you need a strand that still speaks for the engine *when it arrives*.

Measured against the product's own `speaksForTheEngine` and `withheldEngineWords` — never a restatement of
either (`TestP48bControls_ASeamedStrandCannotSpeakForTheEngine`, 0.00 s):

```
speaksForTheEngine(engine)                       = true    (the instrument bites)
speaksForTheEngine(applianceWarning)             = false   (it discriminates)
speaksForTheEngine(Join(engine, warning))        = true    (contract P2 holds)
speaksForTheEngine(withheldEngineWords(engine))  = FALSE   ⭐
speaksForTheEngine(Join(seamed, warning))        = FALSE   ⭐
```

> ⭐⭐ **A STRAND RETURNED BY AN ALREADY-SEAMED CALLEE CAN NEVER CARRY THE ENGINE'S WORDS, BECAUSE THE SEAM
> REPLACED THEM AT THAT CALLEE'S OWN RETURN. A COMPOSITION ALL OF WHOSE STRANDS COME FROM SEAMED CALLEES IS
> POSITIONALLY EXPOSED AND DYNAMICALLY SILENT — FOREVER.**

The parsed census (`TestP48bProvenance_TheSeamedCalleeCensus`) says **ten** functions of this package return
through the seam. ⚠️ **It also reports two bare method names it CANNOT resolve and refuses to guess:**
`Close` (`(*Store).Close`=SEAMED, `(*SealedStore).Close`=not) and `InstallAnchorKey` (same shape). That is
`docs/04` #3 inside the instrument, and last pass's probe got it wrong by merging them — so this one names
the ambiguity and hands it to a driven run instead.

---

## §3 §4(c) IS DEAD — DRIVEN, NOT READ

`closeErr := old.Close()` at `sealed_open.go:344` binds to `(*Store).Close`, whose entire body ends
`return withheldEngineWords(roleRecord, s.db.Close())`. Driven over the **whole** damage class of an honest
mission (`TestP48bCloseStrand_DrivenOverTheWholeDamageClass`, 4.90 s):

```
17 damageable leaf pages
  Open refused (no close to observe) : 0
  Close returned nil                 : 17
  Close returned non-nil             : 0
  ...and SPOKE FOR THE ENGINE        : 0
```

**Both halves fail at once: the strand is never even non-nil, and §2's law says it could never have spoken
anyway.** `sealed_open.go:353` is a **structural exposure with no demonstrated trigger** — which is precisely
the reading §4(c) asked for and said the arm must state rather than assert.

⚠️ **CONTRACT CORRECTION OWED (the reviewer lands it, not me):** §4(c) currently reads as the *sharpest
instance in the package* and §5 nominates it as *the recommended manufacture*. On this measurement it is
neither. The paragraph's reasoning about what would happen *if* `closeErr` spoke is sound; its premise is
false.

---

## §4 ⭐⭐ AND THE MANUFACTURE THAT IS NOT DEAD IS THE ONE `H-b85-4` ADDED

`OpenSealed`'s **fifth** exit, `sealed_open.go:536` — §4(d)'s list, not §4(c)'s:

```go
cerr := st.Close()            // seamed callee — silent by construction
serr := sdb.Scrub()           // ⭐ "the plaintext survived the destruction" — an operator warning
scratchErr := detachOnFailure()
return nil, errors.Join(err, cerr, serr, scratchErr)
```

`err` is `checkSealedMission`'s, and **it is the one unseamed strand in this package's exposed
compositions.** So this is the only place the natural fixtures can reach the conjunction.

**THE SECOND FAILURE IS MANUFACTURED WITHOUT A RACE.** `Scrub` shreds `work.db` *and its sidecars*,
`-journal` among them, and **a non-empty DIRECTORY cannot be unlinked**. The scratch is created inside
`OpenSealed`, so a watcher plants it — but the window is not narrow: it opens when `work.db-wal` appears
(sqlite is in WAL mode from `Open` and never consults `-journal` again) and closes when the function returns.
That is the whole of `checkSealedMission`. Measured: ~2 500 polls per boot, planted on every attempt.

`TestP48bManufacture_TheFifthExitMatrix` (35.61 s) — **driven twice, one variable:**

```
                                       BENIGN            ENGINE
composition speaks for engine          false             true
top-level independent strands          2                 2
seam REPLACED the whole message        false             true
strands REACHING the operator          2 of 2            0 of 2
```

- **BENIGN** = `recordLossRefusal` (24SPILL-P25), a long sentence of this appliance's with no engine word.
- **ENGINE** = leaf page 9, two bytes at offset 32771: `the search index "corpus_fts" … rebuilding it from
  the attested corpus failed: database disk image is malformed (11)`.

**DESTROYED STRAND 2/2, `speaksForTheEngine=false`** — verbatim, recovered from `engineWordsWithheld.cause`:

```
/Volumes/sc-p48b-engine-b56d88bd/work.db-journal IS STILL THERE after the shred: could not open it to
overwrite the plaintext: … is a directory
could not unlink it: … operation not permitted
the plaintext survived the destruction
```

> ⭐⭐ **IDENTICAL EXIT, IDENTICAL JAM, TWO INDEPENDENT FACTS EITHER WAY. THE ONLY DIFFERENCE IS WHETHER ONE
> STRAND SPOKE FOR THE ENGINE — AND ON THAT DIFFERENCE THE OPERATOR LOST BOTH, INCLUDING ONE THAT CARRIED NO
> ENGINE WORD AT ALL AND HAD NOTHING TO BE WITHHELD FOR.**

**`G-DW-a` now has a fixture that reaches its own precondition.** P3 was asserted in the same arm: the ENGINE
rendering carries no `engineImageSentences` member.

### ⚠️ THE QUALIFICATION, BECAUSE THE ARM MUST NOT OVERCLAIM

At this exit `workPath` is **always on the RAM scratch**, and `detachOnFailure()` runs immediately after
`Scrub`. In my runs it **succeeded** — measured: `/Volumes` census before and after, **zero** `sc-*` volumes
left. So the plaintext the destroyed warning names is torn down by physics moments later. **The destroyed
fact is still a destroyed fact** — 24SPILL-P48 is about independent facts being deleted, and the operator's
report of what its own destruction did is one — **but an arm written here must not say "the plaintext is
still on the disk", because at this exit it is not.** The `scratchErr` strand (*"the scratch could not be
detached either"*), which **would** carry that meaning, did not fire: `hdiutil detach -force` succeeds
through an open handle, so that strand is not forceable by holding the volume busy. **Unmeasured, and I am
marking it as such.**

---

## §5 THE EXACT COMMANDS

```sh
git symbolic-ref --short HEAD                      # main
./scripts/mutants.sh --exam-residue                # rc=0, no output, at start AND at end
go vet ./services/knowledge/                       # clean
go test ./services/knowledge/ -run TestP48b -count=1 -timeout 40m      # ok 28.308s
find gates -type d -name mutants | sort | while IFS= read -r d; do
  ./scripts/mutants.sh --verify-applies "$(dirname "$d")"; done        # 84 dirs, ZERO rot
git worktree add /tmp/sc-b86-parent HEAD~1         # to date the two pre-existing probe reds
```

**Rot debt after my commit: ZERO across all 84 units.** `--exam-residue` rc=0. `git status` clean.
`/Volumes` free of `sc-*` before and after.

---

## §6 `## HOLES`

**`H-b86-1` — `go test ./services/knowledge/` IS RED AT HEAD, AND WAS RED AT `HEAD~1`. MEASURED, NOT
INFERRED.** Two builder probes fail: `TestP43_TheSealedSurfaceIsNotCensusedByTheGate` and
`TestP43Class_TheSealedSurfaceOverTheWholeDamageClass`. Both fail **deliberately and correctly** — their own
message is *"`[ReopenCorpus]` no longer leak(s), so the recorded open set is STALE. That is good news and it
is still a failure."* The `24SPILL-P47` fix closed the leak they baseline against. **I verified this is not
mine** by running both in a worktree at `HEAD~1`: identical failures, same reason.
⭐ **THE HOLE IS NOT THE STALE ROW — IT IS THAT A DELIBERATE RED IS INDISTINGUISHABLE FROM AN ACCIDENTAL ONE,
AND THIS PACKAGE'S SUITE HAS HAD NO GREEN TO REGRESS FROM FOR SEVERAL COMMITS WITH NOBODY ACTING ON IT.**
I did not update the baselines: the probe exists to hold the signal until `H-b82-4` is adjudicated, and
erasing it before the reviewer acts would be the builder deciding a finding's status. `H-b82-4` is still
carried `OPEN · REVIEWER` in `OPEN-FINDINGS.md` (merged into `24SPILL-P47`'s row).

**`H-b86-2` — §4(c) IS MEASURED DEAD AND THE CONTRACT SAYS THE OPPOSITE.** §3 above. §4(c) is titled *"THE
SHARPEST INSTANCE IN THE PACKAGE"* and §5 nominates its route as the recommended manufacture. A reviewer
authoring `G-DW-a` from the contract as frozen would build a permanently vacuous arm — the failure §7 exists
to prevent, arriving through the contract's own recommendation.

**`H-b86-3` — `G-DW-b` AS SPECIFIED WOULD OVER-REPORT, AND IN THE DIRECTION THAT DRIVES A FIX AT A DEAD
SITE.** §5's class arm classifies compositions by §4(b)'s POSITION rule and requires the exposed count to be
**ZERO**. `sealed_open.go:353` is positionally exposed and **dynamically silent forever** (§2's law). A census
that graded position alone would demand it be "fixed", at a site where nothing can ever be destroyed —
§5's own *"the gate driving the wrong fix"* hazard, one axis over from the one it anticipates. **The census
needs the provenance axis: a composition is exposed only if at least one strand's producing call is
UNSEAMED.** That is parse-decidable, and the parser must not key methods by bare name (§2).

**`H-b86-4` — A NEW `--verify-applies` TRAP, ADJACENT TO THE RECORDED ONE.** It takes the **UNIT** directory,
not the `mutants` directory. Given `gates/foo/mutants` it looks for `gates/foo/mutants/mutants`, prints
`no mutants directory at …`, and exits non-zero. My first tree-wide sweep did exactly that and produced 84
consecutive "findings" that were all the same invocation error. **The recorded gotcha says "it needs a
directory argument"; it needs the RIGHT one, and the wrong one is loud rather than silent — which is the only
reason this cost minutes instead of a round.**

**`H-b86-5` — A FIXTURE THAT LOOKS LIKE IT WORKS AND DOES NOT.** `takeCorpusInventoryCustody` **REPAIRS** a
removable foreign object and returns `nil` (24SPILL-P32's repair half). My first BENIGN fixture planted an
uninvited index over `corpus_chunk` expecting a refusal; **the boot SUCCEEDED and the arm graded nothing.**
Recorded so the next author does not spend the same hour. The fixture that does refuse benignly at that exit
is one un-attested `record` row (the triggers refuse UPDATE and DELETE and **do not** refuse INSERT).

**`H-b86-6` — 3 OF 17 DAMAGED ARTEFACTS BOOTED CLEAN WITH THE JAM IN PLACE.** `refused=false` on three pages,
so no exit composed anything and the un-shreddable sidecar produced no report at all. Not a finding — a
property of which pages are detectable — but it is why the ENGINE arm must **search** the damage class rather
than pin a page number. **An arm that pinned page 9 would rot the first time the fixture's schema changed**,
which is `24SPILL-P47`'s own lesson (the damage class is a property of the fixture's schema).

**Carried, not mine, unchanged:** `H-b85-1` (acceptance protocol requires no `REVIEW-*.md` — OPERATOR),
`H-b83-2`, `H-b82-6`, `H-p114-1`.

---

## §7 WHAT I THINK IS WRONG WITH `gates/destroyed-warning/CONTRACT.md`, WITH THE ARGUMENT

I did not touch it. The rows below are the reviewer's to land or reject.

1. **§4(c) should be re-marked as MEASURED AND DEAD** (`H-b86-2`), keeping the reasoning and replacing the
   premise. Its own closing paragraph already licenses this: *"If it does not, the route is a structural
   exposure with no demonstrated trigger and the arm must say so."*
2. **§5's recommended manufacture should move to `sealed_open.go:536`** with the `-journal`-directory jam,
   and should carry §4's qualification about the scratch being detached immediately afterwards.
3. **§2 should gain the STRAND-PROVENANCE axis** and §5's `G-DW-b` should be conditioned on it
   (`H-b86-3`). Without it the class arm is unsound in the direction that matters.
4. **§4(a)'s census says eleven sites in ten functions; my parse says ten functions call the seam.** These
   agree (`(*Store).corpusExtent` makes two calls). Recorded only so the next reader does not read a
   discrepancy into it.

**The unit is still `OPEN · REVIEWER`, still gate-first, and I did not treat it as buildable.** What changed
is that both of its arms now have a measured domain, and one of the two routes it was going to be frozen over
is known to be empty.
