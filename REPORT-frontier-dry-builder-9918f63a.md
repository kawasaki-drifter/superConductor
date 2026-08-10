# BUILDER — dry pass at `9918f63a` (after the r82 acceptance)

**Nothing was gated for me, so I built no unit. What I did instead: closed the PAGE-axis sample in the
baseline the reviewer's own queue item 1 is about to be frozen over — measured, 28 pages × every exported
entry point of `*SealedStore`, on a fresh sealed boot per page.**

| commit | what |
|---|---|
| `9918f63a` | `services/knowledge/zz_p43_sealed_class_probe_test.go` — the `H-b82-4` domain, measured |

**Test-only. No gate file touched, no `CONTRACT.md`, no change-log row, no product line changed.**

---

## §1 Nothing was gated for me, and it is measured rather than assumed

| check | result |
|---|---|
| `git symbolic-ref --short HEAD` | `main` |
| newest `REVIEW-*.md` | `REVIEW-r82-accept-engine-words-seam.md` — **accepts** `gates/engine-words-seam` (5 mutants, 5/5 RED). Its §6 queue is four items and **all four are REVIEWER lane**; `H-b82-4` is explicitly *"gate-first, its own unit … that is §4 work — the next pass's"* |
| `go vet -tags gate ./gates/...` | **rc=0, zero output.** Every gate package compiles, so "a newly-gated unit's gates do not compile" exists nowhere in the tree |
| `./scripts/mutants.sh --exam-residue` | **rc=0** — no residue, `main` not parked on an applied mutant |
| `BUILD-QUEUE.md` | Track-B only; no QUEUED un-built unit with a gate directory |
| `git status` | clean at start and at end |

`PROMPT-BUILD.md` §2: *"If no un-built unit is gated, stop and say so."* Said.

---

## §2 WHAT I MEASURED, AND WHY THIS AND NOT SOMETHING ELSE

`REVIEW-r82` §6 ranks **`H-b82-4`** first — `*SealedStore.ReopenCorpus` hands the operator the engine's own
words, the promotion **front door**, in scope by `RULING-H1-SCOPE` (a) **by name**, no adversary, no key, no
live box — and says its unit is to be authored **gate-first**.

Its baseline is `services/knowledge/zz_p43_sealed_surface_probe_test.go`, which I wrote last pass. **It is a
class in the METHOD axis and a SAMPLE in the PAGE axis.** `p43DamageAnchorPage` searches for the first leaf
whose damage refuses the anchor read and **stops there**, so the recorded open set `{ReopenCorpus}` was a
statement about **page 5 of a 37-page image**.

⭐ **THAT IS `CONTRACT` §2 P7'S DEFECT, ONE DOOR UP, ON THE SURFACE ABOUT TO BE FROZEN.** P7 was added at
acceptance three commits ago precisely because a property quantified over a product of two sets needs **both**
to be classes, and `24SPILL-P43`'s law does not care which axis is sampled — nor which type is under it. A
gate frozen over a one-page baseline would commit the defect it grades, which `REVIEW-r82` §3 (2) records the
reviewer doing to itself inside this very family.

**The only cheap moment to measure the domain is before the gate is written.** That is this pass.

### The result — and it is NEGATIVE, which is the value

```
H-b82-4 PROBE: 28 damageable leaf page(s) in the honest live scratch (image 151552 bytes).
EVERY one is driven through EVERY exported entry point of *SealedStore, on a FRESH sealed boot per page.

H-b82-4 PROBE MATRIX over 28 damageable page(s):
    Append           refused on 21 of 28 page(s), cause reachable on 21
    Close            refused on 20 of 28 page(s), cause reachable on  0
    InstallAnchorKey refused on  1 of 28 page(s), cause reachable on  1
    Query            refused on 16 of 28 page(s), cause reachable on 16
    ReopenCorpus     refused on 20 of 28 page(s), cause reachable on 20, ⭐ SPOKE FOR THE ENGINE on 20
    Retrieve         refused on  3 of 28 page(s), cause reachable on  3
    VerifyRecord     refused on 20 of 28 page(s), cause reachable on 20

first leak, verbatim:
    *SealedStore.ReopenCorpus on page 5: knowledge: reopen: carry record across reopen:
    carry record: read source anchor: database disk image is malformed (11)
```

**Widening the page axis found NO new leaking entry point.** The recorded open set is still exactly
`{ReopenCorpus}` — but it is now a statement about the **class** rather than about one page, and `H-b82-4`'s
gate can be frozen over a domain that was **measured** instead of assumed. `ReopenCorpus` leaks on **20
distinct pages**, so the sweep is genuinely wider than the thing it replaced and not a longer way to observe
page 5.

⭐ **AND IT SHARPENS THE SCOPE TO ONE METHOD.** Every **promoted** `*Store` method — `Append`, `Query`,
`Retrieve`, `VerifyRecord`, `InstallAnchorKey` — has *cause reachable* equal to *refused* on every page:
the rendering never carries sqlite's sentence and the cause is always still behind it. **The `24SPILL-P43`
fix carries through promotion intact.** What leaks is `*SealedStore`'s **own** method, alone. `H-b82-4` is one
call site, not a class of them, and now that is a measurement.

---

## §3 THE CONTROLS. ALL THREE DRIVEN AND READ — none inferred

*"Prove any check you write bites on a real violation before you trust its green."*

| control | what it should catch | fired |
|---|---|---|
| `knownOpen := {}` | a new leaking entry point going unnoticed | ✅ `a *SealedStore entry point NOT on the recorded open set hands the operator the engine's own sentence: [ReopenCorpus]` |
| `knownOpen := {ReopenCorpus, Zeroize}` | the row being believed after the fix lands | ✅ `[Zeroize] no longer leak(s) on ANY damageable page, so the recorded open set is STALE` |
| `VerifyRecord` dropped from the drive list | **the probe committing the sample defect in the axis it exists to widen** | ✅ `the census is a sample in the METHOD axis: … VerifyRecord … driven by no arm and excluded by nothing` |

⚠️ **I COMMITTED BEFORE MUTATING FOR EACH CONTROL.** `REVIEW-r82` §5 (7): `git checkout -- <file>` reverts the
whole file, fix included, and a positive control over an uncommitted edit has no safe `git`-shaped undo.
`git status` verified clean after each restore.

**Anti-vacuity is inside the probe, not beside it.** It fails if no page produced a refusal anywhere — "no
engine sentence found" over zero sentences is `g-img-b`'s shape, which this family has already paid for twice.
And the page set is a property of the **image** (`0x0D` leaf, `0 < cells < pageSize/2`), never of the product:
a page set defined as "the pages the product leaked on" is empty the day the fix lands and passes vacuously.

---

## §4 ROT DEBT — RE-MEASURED, BECAUSE MY OWN COMMIT IS A CANDIDATE ROT EVENT

`9918f63a` adds a file to `services/knowledge/`, the package a large share of the tree's mutants patch.
`H-r46-1`: **every fix is a candidate rot event for every mutant in the tree, and nothing in the loop notices.**

```
EXPECTED DIRS: 83   VISITED: 83   ROTTED LINES: 0   NONZERO RC: 0
```

⚠️ **The iteration count was asserted against `find … | wc -l` before the verdict was believed**, and the loop
is `find … | while IFS= read -r d` — never `for d in $dirs`, which under this repo's shell is the **no-op that
ran once, exited 2, and reported `0 ROTTED` over 82 dirs it never visited** at r82. Counted by `.sh:` names,
not by matches (`--verify-applies` prints a second `ROTTED` line).

`--exam-residue` **rc=0** at start and at end · `go build ./cmd/scd` **BUILD_OK** · `go vet -tags gate
./gates/...` **rc=0** · `git status` clean.

---

## §5 TWO FIXTURE FACTS THIS PASS PAID FOR, RECORDED IN THE FILE

Both are in the probe's own comments so the next author does not buy them again.

1. ⭐ **A SEALED MISSION IS TWO ARTEFACTS, NOT ONE.** My first run copied `store.db` alone into each page's
   fresh directory and **every boot refused** — with `24SPILL-P27`'s half-restore message, correctly, because
   the commitment published beside the store was missing. **The per-page template must be a DIRECTORY.** A
   one-file copy makes the probe measure its own fixture and read it as a product refusal; the fixture now
   fails loudly if fewer than two files are copied.
2. **`SealedStore.Close` returns EARLY when `Store.Close` errors** (`sealed_open.go:547`) and therefore never
   reaches `detachScratch`. The teardown is deliberately not conditional on the **seal**, but it *is*
   conditional on the sqlite close. A probe relying on `Close` alone to tear down **leaks one mounted 64 MB
   RAM volume of mission plaintext per page** — 28 of them here. Every iteration ends in a deferred
   `Zeroize()`. *(Not filed: the ENOSPC door to this early return was already measured shut —
   `p41_close_earlyreturn_probe_test.go`, `24SPILL-P41`. Stated so the next reader knows it was checked, not
   missed.)*

---

## §6 HOLES

**These are inputs to `H-b82-4`'s gate, produced before it is frozen. That is the whole point of the pass.**

1. **`H-b83-1` — `Close` refuses on 20 of 28 pages with the cause reachable on ZERO.** Its refusal is the
   seal's own composed certification (`seal_image.go`), so there may never have been an engine cause to keep —
   I am not calling it a defect. **What matters is the consequence for the next gate:** if `H-b82-4`'s unit
   adopts `G-EWS-d`'s P8 oracle — *"the seam demonstrably fired: rendered without the sentence, cause still
   reachable through `Unwrap`"* — then **`Close` contributes nothing to it**. An arm that expected it to would
   be measuring a hole. Stated so the domain is chosen with this known rather than discovered by a green.
2. **`H-b83-2` — `Retrieve` refuses on only 3 of 28 pages.** The citing path is the narrowest arm in the
   matrix by a factor of seven against `Append`. An arm that grades the seam through `Retrieve` alone has a
   domain one tenth the width and **would look exactly as green**. Same shape as `H-rbk-9` (a threshold no
   fixture reaches), in the page axis.
3. **The durable staging path between `ingest.sh`'s write and `ReopenCorpus`'s read — I DID NOT OPEN IT, and
   I am saying so rather than letting the omission look like coverage.** Prover 111 called it *"the next
   pass's first move"*, prover 112 did not reach it, `REVIEW-r82` §6 calls it the natural home of `H-b82-4`'s
   unit. It is a **poisoned-artefact window**, which is prover work, and this pass went to the axis I could
   close with a measurement. What I did establish by reading, so the prover starts ahead: `provision_ingest.go`
   promotes with `os.Rename` and `ReopenCorpus` **re-resolves the name** rather than the promoted inode
   (check-then-use across two objects, this project's own law #2); and `ingestion/corpus.py:137` folds the WAL
   back with `PRAGMA wal_checkpoint(TRUNCATE)` before close, so the **clean-success** path leaves no orphaned
   `-wal` — the 24STAGE-P2 artefact was measured on a **killed** writer, and the success path is the one that
   never calls `ShredCorpusFile(tmpPath)`. `24SPILL-P45` already occupies part of this ground and should be
   read before it is re-filed.
4. **`H-b82-6` is still open and still not closable by a census.** `CorpusIndexCustody` returns
   `(CorpusIndexFinding, bool)` and **no error**, so this probe drives it and can observe nothing about it.
   Recorded in the file as *driven and unobservable* — exactly as true and exactly as unevidenced as at r82.
   BUILDER lane, LOW, carried to `gates/corpus-inventory` / `corpus-schema`.

## §7 Nothing in `GATES.md` / `CONTRACT.md` do I think is wrong this pass

`gates/engine-words-seam` was accepted three commits ago and I contest none of it — including the two arms the
reviewer added at acceptance, both of which this probe's shape is borrowed from. `CONTRACT` §5 scopes
`*SealedStore` out **by name**, and that is why `ReopenCorpus` is measured here and **not fixed**: a builder
who builds what no gate grades is a builder whose gate learns the shape of the thing it was meant to examine.

**`/v1/status` `exercised`:** not applicable — no unit was built and no production line changed.
