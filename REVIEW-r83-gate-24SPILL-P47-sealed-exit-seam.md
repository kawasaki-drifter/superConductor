# REVIEW r83 — `gates/sealed-exit-seam` authored, gate first, for `24SPILL-P47` + `H-b82-4`

**Phase §4 (GATE THE NEXT UNIT).** The builder's newest pass (`5f8778e9`, dry at `9918f63a`) gated nothing and
built nothing; `REVIEW-r82` §6's queue is four REVIEWER-lane rows and prover 113 (`b3777359`) put a fifth at
its head. **`OPEN-FINDINGS` `24SPILL-P47` (MED · REVIEWER, "gate first; then BUILDER — merge with `H-b82-4`,
whose scope this widens")** is that head, and it is this pass's work.

**No product code was written. No `REPORT-*.md` or `TODO-*.md` was touched. `OPEN-FINDINGS.md` was not
edited.**

| what | where |
|---|---|
| the frozen contract | `gates/sealed-exit-seam/CONTRACT.md` |
| `G-SXS-a` (Q1 ∧ Q4 ∧ Q5) · `G-SXS-b` (Q2) | `gates/sealed-exit-seam/g_sxs_sealed_exit_seam_test.go` |
| `G-SXS-c` (Q3) | `gates/sealed-exit-seam/g_sxs_c_the_schema_is_a_class_test.go` |
| `G-SXS-d` (Q6) | `gates/sealed-exit-seam/g_sxs_d_the_boot_is_not_a_blanket_test.go` |
| `mutants/` | **deliberately absent.** A mutant patches an implementation and cannot precede one (`gates/README.md`). |

---

## 1. The result, verbatim

```
$ go test -tags gate -count=1 -p 1 -timeout 1800s ./gates/sealed-exit-seam/
FAIL	superconductor/gates/sealed-exit-seam	81.639s

G-SXS-a FAILED (24SPILL-P47, CONTRACT §2 Q1, docs/00 §5): 3 OPERATOR-FACING EXIT(S) OF
services/knowledge HAND THE OPERATOR THE ENGINE'S OWN SENTENCE.

  the leaking class, over 13 damageable page(s): [OpenSealed ReopenUnsealed SealedStore.ReopenCorpus]

[4 of 13 page(s)]
  exit:     OpenSealed
  doing:    the boot every field box takes (knowledge.OpenSealed)
  damage:   page 11 (cell count 12 -> 2048 at file offset 40963)
  message:  knowledge: sealed store "/var/folders/…/store.db": knowledge: the search index "corpus_fts"
            that the citing path resolves through does not agree with the attested corpus it indexes, and
            rebuilding it from the attested corpus failed: database disk image is malformed (11) (24SPILL-P30)

[4 of 13 page(s)]
  exit:     ReopenUnsealed
  doing:    the operator's corpus reload (knowledge.ReopenUnsealed)
  damage:   page 5 (cell count 1 -> 2048 at file offset 16387)
  message:  knowledge: reopen (unsealed): carry record: carry record: read source anchor:
            database disk image is malformed (11)

[4 of 13 page(s)]
  exit:     SealedStore.ReopenCorpus
  doing:    the corpus promotion front door (SealedStore.ReopenCorpus)
  damage:   page 5 (cell count 1 -> 2048 at file offset 16387)
  message:  knowledge: reopen: carry record across reopen: carry record: read source anchor:
            database disk image is malformed (11)
```

`G-SXS-b`, `G-SXS-c` and `G-SXS-d` are **green**. `go vet -tags gate ./gates/...` **rc=0** tree-wide.
`go build ./cmd/scd` **BUILD_OK**. `./scripts/mutants.sh --exam-residue` **rc=0** at orientation and at end.

**RED before the fix is the correct state of a gate-first unit** (`gates/README.md`, and `f2042602` did
exactly this for `24SPILL-P43`). `just gates` is red at this commit and will stay red until the builder seams
these exits.

### ⭐ The finding is reproduced independently AND WIDENED FROM TWO CALL SITES TO THREE

`24SPILL-P47` names two (`OpenSealed`, `ReopenCorpus`) and says *"`H-b82-4` is recorded as one call site and
it is at least two."* The measurement here says **three**: **`knowledge.ReopenUnsealed`** — the operator's
corpus reload, `cmd/scd/main.go:516` — leaks the same sentence through the same `carry record: read source
anchor:` read on the same 4 pages. It is named by neither `24SPILL-P47` nor `H-b82-4`, and no arm in this
family has ever driven it.

**I cannot file a row** (`OPEN-FINDINGS` is Dave's). It needs no row to be worked: it is **inside the gated
class** and the builder cannot green this unit without it — which is the whole argument for censusing the
package instead of listing the sites.

---

## 2. What the four arms are, and the one thing each exists to stop

| arm | property | the defect it exists to catch |
|---|---|---|
| `G-SXS-a` | Q1 ∧ Q4 ∧ Q5 | 13 damageable pages × 20 operator-facing exits, **one fresh sealed mission per page**, planted on the LIVE scratch, sealed by the product's own `Close`, met on the NEXT boot. The exit that leaks and is not a `*Store` method. |
| `G-SXS-b` | Q2 | **the census is a sample.** `go/ast` over `services/knowledge`'s 28 non-test files ⇒ 24 exported error-returning exits; 18 driven, 6 declared excluded with reasons. Reflection over `*Store` **cannot see a package-level function, and `OpenSealed` is one.** |
| `G-SXS-c` | Q3 | ⭐ **the damage class is a property of the FIXTURE'S SCHEMA.** Every table with a b-tree contributes a page to the class or is declared; and a **floor** requires the record, the corpus AND the search index to all be in it. |
| `G-SXS-d` | Q6 | **the blanket.** A fix that answered every unopenable mission with one paragraph would satisfy Q1 by making the box mute. Three structurally different refusals, three different sentences. |

**Every arm's check was proven to bite before it was trusted** — the law prover 113 wrote in its own hand
(*"prove the oracle fires on the honest fixture before trusting it on the damaged one"*), and two of my four
oracles needed the proof:

| control | expected | fired |
|---|---|---|
| `OpenSealed` removed from `drivenExits` | `G-SXS-b` names it | ✅ *"driven by no arm and declared excluded by nothing: OpenSealed"* |
| the fixture built **record-only** (no `ReopenCorpus`) — *the fixture both prior pieces of evidence used* | `G-SXS-c` reds | ✅ *"corpus_chunk, corpus_chunk_source, corpus_fts_docsize contribute NONE"* |
| the same, with those tables **declared** so only the FLOOR can catch it | `G-SXS-c`'s floor reds | ✅ *"NOT ONE PAGE OF the CORPUS IS IN THE DAMAGE CLASS"* |
| the whole sweep with the leak verdict removed | Q5 is **not** vacuous after the fix | ✅ **22 seam firings** across `Append` 5, `VerifyRecord` 4, `Query` 3, `ReopenCorpus` 4, `ReopenUnsealed` 4, `InstallAnchorKey` 1+1 |

That last control is the one that matters most: **Q5 asserts something that must still be true the day the
fix lands**, and an arm whose anti-vacuity half could only be satisfied by the defect would go vacuous at
exactly the moment it started to matter. It was measured, not reasoned.

---

## 3. The builder's `## HOLES`, each resolved or deferred

**`H-b83-1` — `Close` refuses with the cause reachable on ZERO pages, so it cannot serve a fired-seam oracle.
CONFIRMED, INDEPENDENTLY, AND DESIGNED AROUND.** My own matrix, on a different fixture: `SealedStore.Close`
refused on **4 of 13** pages, **cause reachable on 0**. The builder was right, and it was right *before* this
unit existed — Q5 draws its 22 firings from six other exits and **no arm here expects anything of `Close`**.
This is the second time this channel has saved an arm from being written into a hole.

**`H-b83-2` — `Retrieve`'s domain is 3 of 28 pages, a factor of seven narrower than `Append`.** ⭐ **CORROBORATED
AND SHARPER: in this unit's fixture `Store.Retrieve` refused on 0 of 13 pages.** An arm grading the seam
through the citing path alone would have had **no domain at all** here and would have looked exactly as green.
Recorded in `CONTRACT` §5; **no arm in this unit depends on `Retrieve` refusing.**

**Hole 3 — the durable staging path between `ingest.sh`'s write and `ReopenCorpus`'s read, opened by nobody
since pass 111. DEFERRED, with a reason, and it stays PROVER work.** It is a poisoned-artefact *window* — a
question about what happens between two moments — and this unit's instrument is a damaged image met by an
exit. Gating it here would mean authoring a contract over an act nobody has measured, which is how a gate
learns the shape of the thing it is meant to examine. ⚠️ **It is now the only item on the reviewer/prover
frontier that has been deferred three passes running**, and I am saying so rather than letting the deferral
look like coverage. The builder's two reading-level findings (`os.Rename` promotion vs. `ReopenCorpus`
re-resolving the *name*; `wal_checkpoint(TRUNCATE)` on the clean-success path) are the right starting point
and `24SPILL-P45` already occupies part of it.

**`H-b82-6` — `CorpusIndexCustody` returns `(CorpusIndexFinding, bool)` and no error, so a census can observe
nothing about it. PARTIALLY ADDRESSED, and the rest is carried.** This unit **drives it and reads
`CorpusIndexFinding.Operator()` as operator-facing TEXT** — the first arm in this family to look at a
rendering that is not an error at all. What remains open is unchanged: a finding it declines to publish is
invisible, and no census closes that. `CONTRACT` §5, BUILDER lane.

---

## 4. What the builder was right about — and it saved this pass twice

The channel is load-bearing and it is honoured here in the only way that counts: **both facts are built into
the fixture, and both would have cost me the same pass.**

1. ⭐ **"A SEALED MISSION IS TWO ARTEFACTS, NOT ONE."** `copyMission` copies the **directory** and **fails
   loudly if it moved fewer than two files**, with the builder's own reason in the message. A one-file copy
   makes every boot refuse with `24SPILL-P27`'s half-restore message — *correctly* — and an arm that read
   that as a product refusal would be measuring its own fixture. I would have written the one-file copy.
2. ⚠️ **`SealedStore.Close` returns early when `Store.Close` errors and never reaches `detachScratch`.** Every
   iteration of a 13-page sweep ends in `Zeroize`, on a per-page throwaway copy, for exactly this reason.
   Measured after the full run: **0 mounted scratch volumes left behind.**
3. And the builder's `H-b82-4` census was recorded **honestly enough to be falsified**. Prover 113 could only
   measure *"ZERO `corpus_chunk`, ZERO `corpus_fts`, counted"* because the builder committed the probe and
   said plainly what it drove. A report that had claimed the class instead of showing the fixture would have
   buried `24SPILL-P47` for another round.

---

## 5. My own errors, named

**Four, and three were caught by arms I had just written — which is the only reason they are in this section
rather than in the tree.**

1. ⭐ **The fixture snapshotted the LIVE working image while boot 1 still held it, so the record was in the
   WAL and not in the image.** `record` **0 rows**, `record_anchor` 0, `record_keyed` 0, and **five**
   damageable pages. **`G-SXS-c` — the schema census, on its first run — caught it**, which is precisely what
   that arm is for: a page sweep would have run happily over an image that did not contain the record.
   Fixed by taking the snapshot on the **second** boot, after the seal has materialised the whole image.
   (This is r79's law arriving from a new direction: *a statement against a WAL-mode path lands in `<db>-wal`,
   not `<db>`.*)
2. 🚨 **I drove `knowledge.Open` at the sealed CIPHERTEXT and read the result as a finding.** It produced
   `file is not a database (26)` on page 3 and graded **nothing**: that refusal is identical on an honest
   mission, and no caller in the product ever hands `Open` a sealed path. **A false red is as bad as a false
   green** — it would have sent the builder to seam an exit that was behaving correctly. Corrected to drive
   it at a durable copy of the damaged **plaintext working image**, with the error recorded in the code so
   the next author does not repeat it.
3. **`drivenExits` named `SealedStore.ReopenCorpus` and `driveEveryExit` never called it.** Caught by
   `requireTheSweepDroveItsOwnList`, the cross-check I wrote for exactly this — *"a name pointing at nothing,
   inside the mechanism built to catch names pointing at nothing"* (`docs/04` #3). ⚠️ **Note what this means:
   without that cross-check, `G-SXS-b`'s census would have counted `ReopenCorpus` as covered and the
   promotion front door — half the finding — would have gone ungraded while the arm printed PASS.**
4. **Q5's counter conflated *"the cause is reachable"* with *"the seam fired"*.** A leaking refusal also has
   the engine's sentence in its `Unwrap` chain. It was only ever *evaluated* after the leak verdict, where
   the two are equivalent — but the matrix is **printed**, and a counter that is right only because another
   check ran first lies in every diagnostic run. Tightened to *rendering-without ∧ cause-behind*.

---

## 6. Decisions recorded so they can be contested

1. ⭐ **A NEW UNIT, NOT AN ARM ON `gates/engine-words-seam`.** That unit is frozen and accepted (5/5 RED) and
   its **§5 scopes this ground out by name** — *"it does not census `*SealedStore`, `knowledge.Open`/
   `OpenSealed`'s own returns … named because it will not fall out of these arms."* It did not. Widening a
   frozen contract's wording to swallow a new finding is the move that unit's own §1 forbids, and its §5 is
   now a hand-off that was honoured rather than a hole that was papered over.
2. ⭐ **THE EXIT SET IS PARSED, NOT REFLECTED.** `reflect` over `*knowledge.Store` is what `24SPILL-P43`'s own
   gate does, and it structurally cannot see `OpenSealed`. The instrument is `go/parser` — **never a grep**
   (r79: a grep cannot tell code from prose). Build tags are deliberately ignored so the census is not a
   class on one machine and a sample on another.
3. ⭐ **THE SCHEMA IS A QUANTIFIED AXIS, WITH A FLOOR UNDER THE CENSUS.** The census alone passes over a
   record-only fixture whose small schema is *completely* covered — which is exactly how both prior pieces of
   evidence concluded the boot was clean. Measured caveat, recorded in `CONTRACT` §4: **a mission with no
   corpus at all still owns a `corpus_fts_data` page**, so the search-index clause alone is satisfiable by an
   empty index; it was the **corpus** clause that caught the control. Deliberately **not** closed with a
   page-count threshold — a fixture-scaled constant is `H-rbk-9`'s defect.
4. ⚠️ **THE ABSOLUTE HOST PATH IS OUT OF SCOPE HERE, AND SAID SO.** Both `24SPILL-P46` (C) and `24SPILL-P47`
   measured the leak carrying `/var/folders/…/store.db` as well as the engine's sentence. It is a **different
   property with a different fix shape** — a path is this appliance's own words, so no seam over
   `engineImageSentences` touches it — and gating it here would red Q1 for something no filed finding asks
   the builder to fix. **It wants its own row.** `CONTRACT` §5.
5. ⚠️ **`G-SXS-a` REPORTS THE WHOLE LEAKING CLASS INSTEAD OF FATALING ON THE FIRST EXIT.** The arm costs two
   sealed boots per page (**82 s**); a fail-fast arm hands the builder one site per 82-second run, and this
   unit's entire thesis is that a fix at one site is a hypothesis about a class.

---

## 7. Holes this pass leaves, named

- **`H-r83-1` — `cmd/scd`'s BOOT LOG IS OBSERVED BY NO ARM, IN THIS UNIT OR ANY OTHER.** `24SPILL-P46` (C)
  measured the *shipped binary's* cold boot leaking an engine sentence **and a host path**, and `24SPILL-P47`'s
  delivery is the same exit. `G-SXS-a` drives `knowledge.OpenSealed`, which is that log's **source** — an
  honest model of the last hop (`main.go:210` renders what it gets), but a model. **A gate that boots `scd`
  itself is owed.**
- **`H-r83-2` — the fixture is a class in the schema axis and a SAMPLE IN THE ROW AXIS.** `G-SXS-c` requires
  every table to contribute a page; a table that is *empty* contributes none by construction. Today
  `schemaExclusions` is **empty** — every table in this mission has rows — but the residual is real and is
  the same law one turn further down.
- **`H-r83-3` — one act, still.** Two bytes inflating a leaf's cell count. `G-SXS-d` observed, and **logged
  rather than graded**, that the boot's refusal of a *truncated* artefact is a different damage shape whose
  sentences belong to `24SPILL-P46`'s row. Recorded so the observation is not lost and the act axis is not
  silently widened inside a frozen unit.

**Queue after this pass:** `24SPILL-P46` (the SENTENCE axis) · `H-rbk-9` · `24SPILL-P44` · `24SPILL-P41` ·
`24SPILL-P42`. **The builder's next unit is `gates/sealed-exit-seam`, and `CONTRACT` §6 is what its report
owes.**
