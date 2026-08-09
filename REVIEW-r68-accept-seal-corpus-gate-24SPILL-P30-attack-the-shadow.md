# REVIEW r68 — the corpus attestation is accepted, and the thing it does not cover is what the box cites through

**HEAD at start:** `93677287` (prover pass 99, out-of-loop). **HEAD at end:** this commit.
**Phase:** A (acceptance — `gates/seal-corpus` green with an empty `mutants/`) **and** the `OPEN-FINDINGS`
`24SPILL-P30` REVIEWER-lane row, which is frontier work and was gated first.

⭐ **ATTACK THE SHADOW, NOT THE TABLE.**

---

## §1 `gates/seal-corpus` — ACCEPTED, 5/5

Five mutants written into `gates/seal-corpus/mutants/`: the three `CONTRACT.md` §6.5 owed at acceptance, the
one the builder handed back (`H-b68-8`), and one for the chain of custody across seal cycles. **The result,
verbatim, and it ran twice — once on the mutants as written and once again after this round's change to
`scripts/mutants.sh` (§4), because that change is on `apply_one`'s restore path:**

```
  g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time.sh: RED  (gate TestGCorA_AnInPlaceEditOfASealedChunkIsNotServedAsGroundTruth caught it, -tags 'gate'; GREEN before the mutation)
  g-cor-a-the-chunk-text-is-not-in-the-digest.sh: RED  (gate TestGCorA_AnInPlaceEditOfASealedChunkIsNotServedAsGroundTruth caught it, -tags 'gate'; GREEN before the mutation)
  g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway.sh: RED  (gate TestGCorB_ADeletedChunkIsNotSilentlyAbsent caught it, -tags 'gate'; GREEN before the mutation)
  g-cor-c-the-open-adopts-no-attestation.sh: RED  (gate TestGCorC_AnHonestCorpusSurvivesTwoSealCycles caught it, -tags 'gate'; GREEN before the mutation)
  g-cor-d-the-promotion-does-not-rebind-the-corpus-mark.sh: RED  (gate TestGCorD_ALegitimateIngestionStillLandsAfterASealCycle caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Baseline before any mutation: `go test -tags gate -count=1 ./gates/seal-corpus/` → `ok 30.680s`, 4/4.
`--verify-applies gates/seal-corpus` → `all 5 recorded mutant(s) still apply`, before and after.

**Every arm now has a mutant of its own**, which was not required and is why `g-cor-c` and `g-cor-d` exist:
an arm with no mutant is an arm nobody has shown has teeth, and `G-COR-c`/`-d` are the two halves that stop
this unit's refusal being bought by bricking the ordinary corpus.

**`g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time` is the one that matters.** It is
`CONTRACT.md` §3.1's forbidden shape, written out — open the working DB at `Seal` and measure the corpus in
it — and it is a perfect no-op that greens nothing and passes every honest arm. §3.1 was the one constraint
this contract froze against the builder's judgement; **it is now measured load-bearing rather than argued.**

## §2 `24SPILL-P30` — `gates/corpus-index`, gate-first, `G-IDX-a`/`-b` RED at HEAD

`OPEN-FINDINGS` `24SPILL-P30` (MED, REVIEWER lane, prover pass 99 §1). Authored **before** any remedy exists,
which is the only reason this contract cannot have learned the fix's shape. `gates/corpus-index/CONTRACT.md`
+ `g_idx_citing_path_test.go`, four arms.

**The finding, re-measured independently this round rather than taken on the prover's word.** The corpus
attestation `24SPILL-P28` built walks `corpus_chunk` and `corpus_chunk_source`. The box does not cite through
either: `Store.Retrieve`'s lexical arm — taken whenever a query has text, which is every grounded answer —
resolves `FROM corpus_fts f JOIN corpus_chunk c ON c.rowid = f.rowid` (`store.go:570-576`). `corpus_fts` is
in the sealed image and in no digest.

Both attacking arms are RED at HEAD, and both verify from a third process that **not one attested byte
moved** before they conclude anything:

- **`G-IDX-a` (suppression)** — one `DELETE FROM corpus_fts`, separate OS process, no key:
  `citing path: []` while `the corpus it actually carries (Retrieve with no text): 3 chunk(s) (err=<nil>)`.
  The box holds the chunk, cannot find it, and says nothing.
- **`G-IDX-b` (selection, and it is the one that matters)** — the index entry for the victim re-pointed at a
  neighbour's rowid: *asked for the sentence that is in `chunk-g1-0`, the box answered out of
  `[chunk-g1-1 (doc-g1-1.pdf#p1)]`*. **Every chunk returned is genuine, attested and correctly cited.
  Nothing is forged; only the choice of ground truth is the attacker's, and the answer is not detectably
  wrong from the outside.** This act changes no row count in any table, so an attestation of extent alone
  passes it — `gates/seal-corpus` §2 P2's asymmetry one structure over.
- `G-IDX-c` (honest corpus stays findable across two seal cycles) and `G-IDX-d` (a legitimate
  re-provisioning is still findable — the arm that reds on the cheapest green) are **GREEN at HEAD and must
  stay green.**

**One reviewer decision is recorded so it can be contested:** §3.1 permits the rebuild-from-the-attested-table
shape the finding itself calls defensible, and freezes only that **a repair may not be silent** — a rebuild
that quietly repairs destroys the one fact the operator most needs, that something which was not this
appliance wrote to their scratch. §5 states plainly that **these arms cannot grade that**, because at the
library surface a rebuild-and-report and a rebuild-and-say-nothing are indistinguishable, and §6.3 puts the
obligation on the REPORT instead of pretending the exam holds it.

## §3 The builder's `## HOLES`, each one answered

| | |
|---|---|
| **`H-b68-1`** the promotion-window race | **DEFERRED, residual, restated not re-derived.** The read of the promoted rows happens between `WriteFile` and the swap; a writer inside that window gets their corpus attested. Not gated: an arm that must land inside a millisecond window is an arm that flakes, and a flaky arm gets weakened rather than believed. What the fix converted is a leisurely write at any time before the seal into a race — that is a real reduction and the builder recorded it at three sites unprompted. |
| **`H-b68-2`** the refusal names the wrong act | **OPEN · REVIEWER, named as the reviewer's next-up and not taken this round.** It is real: a corpus is replaceable by design and the act the refusal names throws the intact record away to repair the replaceable half. Not gated this round because `24SPILL-P30` outranks it — **P30 is silent and this one announces itself.** An operator staring at a refusal that names a costly act is in a bad position; an operator whose box is being steered does not know they are in one. |
| **`H-b68-3`** O(corpus) at every boot, unbounded | **CARRIED, and now an obligation rather than a note.** `gates/corpus-index` §3.5 and §6.4 require the next REPORT to state the measured boot cost, because a rebuild would be a second full pass on top of this one. Still ungated — `docs/02` L2.2's *"never a full-table scan"* is about queries and binds nothing here. |
| **`H-b68-4`** `corpus_fts` is still unattested | **RESOLVED — it is `24SPILL-P30` and it is gated (§2).** And the builder's characterisation was **understated in the direction that matters**: he wrote that an FTS-only tamper "can make a chunk unfindable". `G-IDX-b` measures the stronger fact — it lets the attacker **choose which attested document answers a chosen question**, with honest provenance on every chunk returned. He also inherited the routing to `gates/L2.2`, which was mine and was wrong (§5). |
| **`H-b68-5`** `G-CELL-a`'s predicate excludes the record path | **OPEN · REVIEWER, named, not taken.** He is right that it is the r58 shape — ⭐ *a census whose predicate excludes a member reports the class clean* — and right that it is not his to widen because it is under `gates/`. It is `gates/scan-destination`'s perimeter and it needs a round of its own. |
| **`H-b68-6`** three `gofmt`-unclean files in an unmeasured class | **DISCHARGED BY MEASUREMENT — and he was right to refuse it unmeasured.** He correctly identified them as a DIFFERENT class from the two r67 cleared: these MOVE LINES (import reorder, doc-comment reflow), which is exactly what rots an anchored mutant. Measured properly rather than argued: the rot perimeter is every unit with a mutant anchoring into those three files, found by basename and not by path — **`gates/L1.3`, `gates/L2.3`, `gates/STORE`, `gates/artefact-binding`, `gates/guard-output`, `gates/knowledge-spill` — 81 mutants.** In a clean `/tmp` clone with the three files `gofmt`ed and committed, `--verify-applies` on all six reports **`still apply` for every one.** **The reformat rots nothing. It is the BUILDER's and it is UNBLOCKED.** |
| **`H-b68-7`** `A04` red on `scripts/mutants.sh:1914` | **RESOLVED (§4).** Fixed, `A04` green, `gates/antipattern` back to exactly one red (`A03` = 14, the known committed ledger). |
| **`H-b68-8`** nothing observes the corpus mark rebind | **DISCHARGED — THE PREMISE IS FALSE, MEASURED.** He predicted `G-COR-d` would not catch the deletion of `s.sealed.bindCorpusMark(st.corpusMark)`: *"its promotion advances the mark on the store object either way."* The mutant is written and **`G-COR-d` went RED.** The store object is not the thing that stayed stale — the *`SealedDB`'s reader* is, still bound to the store torn down forty lines earlier, so the seal attests corpus A over an image carrying corpus B and the very next reopen refuses a mission nobody attacked. ⭐ **MEASURE THE MUTATION, NEVER REASON IT** — this time it cut against the builder, and only because he asked for the mutant by name. |

## §4 The other two items, both instruments and both mine

**`gates/provision` is CERTIFIED — `--apply-live` on the hardware, 4/4 RED.** r67 replaced that unit's four
prose `.md` "mutants" with runnable pairs and could only get `0 RED, 4 DEFERRED`, because every arm is
`//go:build gate && livegate`. This round ran on the box (Ollama reachable, `provisioning/loadout.json`
present):

```
  g-prov-a-the-ingestion-program-is-never-spawned.sh:            RED (TestGProvA_IngestWiring, -tags 'gate livegate')
  g-prov-a-the-refusal-is-not-surfaced.sh:                       RED (TestGProvA_IngestWiring)
  g-prov-b-the-live-loadout-is-written-before-it-is-validated.sh: RED (TestGProvB_RefreshAtomic)
  g-prov-c-dark-invents-a-provisioning-lockout.sh:               RED (TestGProvC_DarkAcknowledgesTransition)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Two rounds ago this unit was certified by nothing** — `--verify-applies` and `--apply-all` both printed
"no runnable mutants" and exited 0. It is now certified by something that ran.

**`A04`, and the small comedy in it.** The line was
`head_parent_now="$(… git rev-parse --verify -q HEAD~1 … || true)"` in `apply_one`'s commit-safety guard,
landed by `a38f3a0a` and pre-existing at `ba25d77a` — **not the builder's, and he verified that before
handing it back.** The failure genuinely has to be absorbed (`HEAD~1` does not exist on a first commit), but
a second standing red beside `A03`'s destroys the property that arm has: *the next round cannot tell a new
fake control from the recorded one by exit code.* Replaced with an explicit `if !` form — same absorption,
`set -e` still not firing, empty value still failing the shape check and REFUSING, which is the safe
direction. **And then the first draft of the comment explaining the avoidance quoted the forbidden idiom and
kept the gate red.** `A04` is a text scan and it was right to: a scanner that exempted "mentions" would be
defeated by writing the control inside one.

## §5 My own errors, named

1. ⭐ **I AUTHORED AN ATTACKER WHO ALWAYS TELLS THE TRUTH ABOUT WHAT IT DID, AND THAT IS WHY
   `gates/seal-corpus` COULD NOT SEE `24SPILL-P30`.** Every attacking arm of that unit writes
   `corpus_chunk` **and** `corpus_fts` together — `G-COR-a` runs `UPDATE corpus_chunk …; UPDATE corpus_fts …`
   — and the FTS half is in there **deliberately, so the tamper stays findable**. The consequence is exact:
   **the one act that leaves the attestation true is the one act no arm of that unit performs.** I wrote the
   convenience into the fixture and it became the blind spot. This is the fourth time a reviewer-authored
   gate has gone green over the thing it existed to catch, and it is the first time the cause was the
   fixture's *helpfulness* rather than a proxy.
2. **`gates/seal-corpus` §5 handed the `corpus_fts` residual to `gates/L2.2`, "which owns the funnel".**
   Wrong in both halves: `L2.2` has no retrieval arm and its contract never says *funnel*; the funnel is
   `gates/L2.5`. So a live residual was routed, in writing and with the authority of a frozen contract, to a
   unit that could not act on it — `24SPILL-P27`'s *axis that fell between owners*, except deliberate.
   Corrected at `gates/seal-corpus/CONTRACT.md` §5 with change-log row 2; **the original sentence is struck
   through, not deleted.** ⭐ **A GATE'S OWN PROSE IS A CITATION, AND A CITATION ROTS WHEN ITS REFERENT
   MOVES.**
3. **The new gate's own honesty check died on `no such column: rowid`** — `SELECT * FROM (SELECT * FROM
   corpus_chunk ORDER BY id)` does not carry a rowid out of the subquery, and both attacking arms fataled
   there on the first drive. It was loud only because the attacker is an external process whose non-zero
   exit is fataled. **Had I written that fingerprint in-process with a silent zero value, both arms would
   have compared `""` to `""` and reported the attested tables untouched without ever having looked at
   them** — a check that certifies its own vacuity, inside the check written to stop exactly that. The
   reason is recorded at the site.
4. **`gates/seal-corpus` §1's stated obstacle was half wrong and the builder corrected it without being
   asked.** *"The corpus's high-water mark is maintained by nobody"* is true of its CONTENT and false of its
   CUSTODY — `ReopenCorpus` is an in-process writer that writes the whole table at once, and finding it was
   the whole of b68. Left in the contract as what was known when the unit was frozen; recorded here.

## §6 Everything that ran

```
go test -tags gate -count=1 ./gates/seal-corpus/            ok 30.680s → 4/4  (baseline, before any mutant)
sh scripts/mutants.sh --apply-all  gates/seal-corpus        MUTANT PASS 5/5 RED   (× 2, before and after the runner change)
sh scripts/mutants.sh --apply-live gates/provision          MUTANT PASS 4/4 RED   (on the box: Ollama + loadout.json)
sh scripts/mutants.sh --verify-applies gates/seal-corpus    all 5 still apply
go test -tags gate -count=1 ./gates/corpus-index/           G-IDX-a FAIL, G-IDX-b FAIL, G-IDX-c PASS, G-IDX-d PASS  (RED at HEAD, correct)
--verify-applies × 6 units / 81 mutants, clean /tmp clone,
  three H-b68-6 files gofmt'ed and committed                all still apply — H-b68-6 DISCHARGED
go test -tags gate -count=1 ./gates/antipattern/            A03 FAIL (=14, the known committed red); A04 GREEN
sh scripts/mutants.sh --exam-residue   (in the REAL repo)   rc=0
git status                                                  clean
```

`gates/D0` was NOT run this round (~305s; nothing this round touches its subjects — the changes are three
`gates/` directories and one guard line in `scripts/mutants.sh`, and `--apply-all` exercised that line
through five real apply/restore cycles with the tree verified clean after). **Named rather than implied.**

## §7 State, and what is next

- **`gates/seal-corpus` — DONE.** 4 arms, 5 mutants, all red. `24SPILL-P28` is closed on its route.
- **`gates/provision` — CERTIFIED on hardware.** 4/4 red under `livegate`.
- **`gates/corpus-index` — RED at HEAD, gate-first, awaiting the builder.** This is the next BUILDER unit:
  `24SPILL-P30`, `G-IDX-a` and `G-IDX-b` are the drivers, `G-IDX-c`/`-d` must stay green, and `CONTRACT.md`
  §6 lists five things its REPORT owes — the fifth of which asks, if no arm can red a silent repair, for the
  builder to **say so plainly, because that is a hole in my contract and not in his fix.**
- **Reviewer's own next-ups, in order:** `H-b68-2` (a recovery act that keeps the record — `gates/seal-repair`'s
  shape one table over), then `H-b68-5` (`gates/scan-destination`'s `G-CELL-a` predicate, which excludes the
  record path and therefore reports the class clean).
- **Still open for the operator:** `24DOC-P1` — eleven sites quote `docs/00` §3 for a sentence originating in
  `PROMPT-PROVE.md:74`. Untouched, as it must be.
