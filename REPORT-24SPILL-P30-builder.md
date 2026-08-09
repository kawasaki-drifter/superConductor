# REPORT — `gates/corpus-index` (`24SPILL-P30`): the box now takes custody of the structure it cites through

**Unit:** `gates/corpus-index`, gated first by REVIEW r68 §2. **HEAD at start:** `e67cd017`.
**Commits:** `fc7c882d` (the fix), `7ebe42ad` (the builder's own tests).

⭐ **THE CHECK THAT ANYBODY WOULD WRITE FIRST PASSES BOTH OF THIS UNIT'S ATTACKS.** That is the one thing
from this round that generalises, and it is in §2.

---

## §1 The gate

```
go test -tags gate -count=1 ./gates/corpus-index/     ok  31.079s   4/4
```

**At HEAD, before a line was written**, measured and recorded in `TODO` before any design was chosen:
`G-IDX-a` FAIL, `G-IDX-b` FAIL, `G-IDX-c` PASS, `G-IDX-d` PASS — exactly `CONTRACT.md` §4's prediction.

**All four ran** (`-v`; no skip, no `[no tests to run]`), and **both attacking arms pass on the SERVE
branch, not the refuse branch** — which is the strongest of §2 P1's three in-contract outcomes:

```
G-IDX-a PASS: the citing path returned the attested chunk "chunk-g1-0" after an index-only deletion:
              [chunk-g1-0 (doc-g1-0.pdf#p1)]
G-IDX-b PASS: the citing path returned the attested chunk "chunk-g1-0" for its own sentence after the
              repoint: [chunk-g1-0 (doc-g1-0.pdf#p1)]
G-IDX-c PASS: an honest corpus stayed findable across two seal cycles.
G-IDX-d PASS: a second legitimate ingestion promoted through the product's own route sealed, reopened
              and is findable through the citing path.
```

## §2 🚨 THE MEASUREMENT THAT DECIDED THE IMPLEMENTATION, AND THE TRAP IN IT

Driven against the real driver (`modernc.org/sqlite v1.54.0`, `sqlite_version 3.53.3`) **before a line of
the fix existed**, because a check believed from documentation is a check nobody has seen bite:

| act | `integrity-check` (no arg) | `('integrity-check', 1)` | `('integrity-check', 0)` |
|---|---|---|---|
| honest index | `nil` | `nil` | `nil` |
| **`G-IDX-a`'s DELETE** | **`nil` ← PASSES THE ATTACK** | `malformed (267)` | `nil` |
| **`G-IDX-b`'s repoint** | **`nil` ← PASSES THE ATTACK** | `malformed (267)` | `nil` |

**The zero-argument form — the obvious spelling — passes both of this unit's attacks.** Without the explicit
`rank = 1` argument fts5 checks the index against *itself*, which an attacker who rewrote the index
consistently never disturbs. Had I written this from the documentation, the fix would have shipped a control
that never bit; and because the *repair* would still have run on the (never-signalled) divergence path…
actually no — it would not have run at all, so both arms would have stayed RED and I would have found it.
**The dangerous variant is the next edit, not this one:** a future change that drops the `rank` argument
leaves the repair unreached and the arms red — loud. But a future change that keeps the check and drops the
*report* leaves all four arms **green** (§5, `H-b69-5`).

The `0` form is kept as a **triage hint only**: `0` passing while `1` fails means the index is internally
well-formed and describes a *different* corpus — the signature of a writer, not a bad sector. Nothing
branches on it (`H-b69-3`).

`services/knowledge/corpus_index_test.go` **asserts the trap at test time**, so it cannot rot into a claim.

## §3 What I built

**`services/knowledge/corpus_index.go`** — the appliance takes custody of the citing path's index at the two
seams where a corpus becomes this process's, and at neither does it trust what it finds:

1. **enumerate the class** from `sqlite_schema` (every table whose own stored DDL declares `USING fts5`),
2. **check** each against its content table,
3. on divergence, **rebuild** it from `corpus_chunk` and **re-verify**,
4. a rebuild that does not verify is a **REFUSAL** — fail-closed,
5. and the finding is carried on the `*Store` so a caller can **publish** it.

**`seal_corpus.go`** — `checkSealedMission` calls it **after** `checkSealedCorpus`, and **inside**
`checkSealedMission` rather than in `OpenSealed`. Both placements are load-bearing:

- **after**, because the rebuild reads `corpus_chunk`, and rebuilding from an *unchecked* content table would
  launder a tamper into the one structure a grounded answer resolves through — the attacker's corpus,
  re-indexed by the appliance, and now findable;
- **inside**, because `gates/bounded-read`'s `g-br-c` and `g-br-g` self-check an exact count of `OpenSealed`'s
  `derr := detachOnFailure()` teardown idiom. A refusal spelled as a new exit there would rot two frozen
  mutants. `checkSealedMission`'s own comment already records that this is why it exists, and this is the
  second obligation it has absorbed.

**`sealed_open.go`** — `ReopenCorpus` calls it too, below `adoptCorpusMark`, with a **different sentence**:
the index there arrives inside an artefact a separate program wrote, so a divergence is a
provisioning-quality fact, not an intrusion. Same detector, two meanings, not collapsed —
`publishRecordFault`'s own rule for its `detected` argument.

**`cmd/scd`** — `reportCorpusIndex` at both store-install seams, beside `attestRecord`.

## §4 `CONTRACT.md` §6's five obligations, answered in order

### §6.1 — what the honest state of the index is, and how I established it

**It is `f(corpus_chunk)` and nothing else.** `corpus_fts` is an external-content FTS5 index whose entire
content is derivable from the table it indexes; the honest index is precisely the one a rebuild produces.
That is not asserted — it is what `('integrity-check', 1)` *asks*, and `('rebuild')` is fts5's own answer to
it. I established it by driving all three states (honest / suppressed / repointed) and both commands.

**A mission whose index is legitimately absent or partial is REPAIRED, NOT REFUSED — and that is measured,
not hoped.** A store carrying chunks and **no** index rows reports `integrity-check(1)` malformed on its
first boot, rebuilds, verifies, and is findable
(`TestCorpusIndexCustody_AnUnindexedCorpusIsRepairedNotRefused`). **This is the mission a refusal would have
bricked**, and it is not hypothetical: nothing in the serving process has ever written `corpus_fts`, so
whether any given ingestion run left a matching index is outside this unit's control. A **cold** store —
empty corpus, empty index — is silent and is not refused.

### §6.2 — REFUSE, REPAIR or REPORT

**REPAIR + REPORT at both seams; REFUSE only when the repair does not take.** The argument, because §3.1
invited it to be contested:

1. **The index is DERIVED; the corpus is not.** `gates/seal-corpus` §3.1 forecloses taking a digest from the
   working DB at seal time because that artefact is the attacker's. Here the table being rebuilt from has
   *already* been put beside the seal's own attestation of it and refused on disagreement. A cache recomputed
   from a checked source is just the cache.
2. **Refusing would brick, and §6.1 measures the mission it would brick.**
3. **The refusal available today costs the RECORD.** `corpusLossRefusal`'s only operator act is *remove the
   store and the commitment* — which discards an intact audit trail to repair the replaceable half
   (`H-b68-2`, still open). Spending a mission's record to repair a **cache** is strictly the worse trade,
   and `docs/00` §3 is *"an unattended appliance that can destroy its own data on a misread signal is a worse
   failure than capture."*

**And the intrusion signal is not spent with it.** The divergence is detected FIRST, then repaired, then
published. An unconditional rebuild would green all four arms and destroy the one fact the operator most
needs — §3.1's forbidden shape, and the cheapest green available here.

### §6.3 — NAME THE CALLER THAT CONSUMES THE VERDICT

**`(*server).reportCorpusIndex` in `cmd/scd/main.go`, called at both seams where a store becomes the SERVED
store:**

| seam | site | why it is not enough to have only the other one |
|---|---|---|
| cold boot | `cmd/scd/main.go`, immediately after `s.attestRecord(context.Background(), store)` | the boot is where a *sealed* mission's divergence is found |
| provision/ingest swap | `cmd/scd/provision_ingest.go`, immediately after `s.attestRecord(r.Context(), newStore)` | this is the seam where a corpus this process did not write ARRIVES; a boot-time-only report would never see it, on a box not expected to restart |

It reads `Store.CorpusIndexCustody()` and writes `finding.Operator()` to the operator's log. It **does not
refuse a surface**, and the discrimination against `publishRecordFault` is deliberate: a record that does not
attest is *still broken while it is served*, so `recordBacked` refuses. This index **has been put right** —
what survives is the ACCESS, which no refusal undoes. Refusing would deny an operator a working appliance
over damage that is already repaired.

**The sentence is composed once, in `CorpusIndexFinding.Operator()`, beside the reasoning** —
`corpusLossRefusal`'s rule — and it says what was FOUND, what was DONE and what it MEANS, because a line
reading only *"index rebuilt"* satisfies §3.1's letter and destroys its point. `corpus_index_test.go` asserts
the sentence carries the finding, the table, the act and the fact that the write needed no mission key.

**⚠️ The honest limit is `H-b69-1`: the log is the only channel.** `docs/07` §3's endpoint table is the
frozen wire and `docs/07` opens by forbidding the invention of product API, so a served field is not mine to
add. §3.1 admits an operator log line by name, and `cmd/scd`'s own comment calls `.run/scd.log` *"the ONLY
channel on a box with no terminal"*. It is still weaker than this finding deserves.

### §6.4 — the measured cost on the boot path (`H-b68-3` is already O(corpus))

Measured in-process on this box, over chunks of ~660 characters:

| chunks | `corpusExtent` (`24SPILL-P28`, already on the boot path) | **`integrity-check(1)`, added** | `rebuild` (divergence only) |
|---|---|---|---|
| 1 000 | 3 ms | **7 ms** | 5 ms |
| 5 000 | 8 ms | **39 ms** | 19 ms |
| 20 000 | 32 ms | **157 ms** | 76 ms |

**Linear, and roughly 5× the pass `24SPILL-P28` already added.** It tokenises the whole content table and
walks the whole index, which is what makes it an answer rather than a sample. The rebuild is *not* on the
ordinary boot path: a clean store costs exactly one pass and produces no finding and no log line.

**Stated, not defended:** at 20 000 chunks the corpus half of a boot is now ~190 ms. Nothing in the exam
bounds it (§3.5 says so), and if that ceiling matters it is an operator decision about corpus size, not a
builder's licence to sample.

### §6.5 — the three mutants owed, and where one of them cannot be red

1. **"attests the index's EXTENT only"** — expressible and it should bite. A mutation replacing
   `fts5AgainstContent`'s `rank = 1` command with a row-count comparison between `corpus_fts` and
   `corpus_chunk` reds `G-IDX-a` (the DELETE changes the count) and **passes `G-IDX-b`** (the repoint changes
   no count anywhere), which is the asymmetry §2 P2 exists for. **A cheaper and sharper spelling of the same
   mutant: delete the `, rank) VALUES('integrity-check', 1)` argument and use the bare
   `VALUES('integrity-check')` form** — §2's table shows it passes BOTH attacks, so both arms go red. That
   one is worth writing because it is the mistake a future editor will actually make.
2. **"repairs the divergence SILENTLY"** — ⚠️ **NO FROZEN ARM OF THIS UNIT CAN RED IT, AND §6.5 asked me to
   say so plainly.** Deleting `s.publishCorpusIndexFinding(finding)`, or deleting `reportCorpusIndex`'s
   `log.Printf`, or making `takeCorpusIndexCustody` rebuild unconditionally without checking first, leaves
   **`G-IDX-a`/`-b`/`-c`/`-d` all GREEN**: every arm reads the citing path, and a silently repaired index
   serves the attested corpus perfectly. I have measured this indirectly — my own
   `TestCorpusIndexCustody_DivergenceIsDetectedRepairedAndReported` fails on exactly that mutation while the
   gate does not. **This is a hole in the contract's arms and not in the fix, and §6.5 says so in those
   words.** What *would* red it: an arm asserting on `Store.CorpusIndexCustody()` — which is exported and
   reachable **for that purpose** — or a real-binary arm reading `.run/scd.log` at the boot seam. Writing
   either is the reviewer's.
3. **"covers `corpus_fts` by name and leaves the class open"** — expressible, and I have tried to make it
   bite rather than argue it away. **Nothing in the fix says `corpus_fts`.** `fts5Tables` enumerates the class
   from `sqlite_schema`, and `TestFTS5Tables_EnumeratesTheClassAndExcludesTheShadowTables` declares a
   **second** fts5 index — with irregular case and whitespace — and requires it found. A mutant replacing the
   enumeration with the literal `corpus_fts` passes all four arms; it fails that test. The same asymmetry as
   #2, and the same conclusion.

## §5 `## HOLES`

- **`H-b69-1` — THE VERDICT'S ONLY SURFACE IS THE OPERATOR LOG.** §6.3 above. `docs/07` §3's endpoint table
  is frozen and not the builder's to extend, so the stronger shape — a served field an operator surface
  carries — is an operator/reviewer decision. Same family as `H-r63-1`, `24REC-P4`, `24OPLOG-P1`.
- **`H-b69-2` — THE FINDING DOES NOT SURVIVE THE BOOT THAT REPAIRS IT.** The repair is written to the working
  DB and therefore sealed, so the *next* reopen finds nothing and says nothing. An operator not reading the
  log during the one boot that detected it can never learn it happened. Persisting the fact means a durable
  artefact beside the seal (`24SPILL-P29`'s commitment shape) or a record row — both above this contract.
  **This is the sharpest residual of the round.**
- **`H-b69-3` — `('integrity-check', 0)` IS BELIEVED, NOT DRIVEN.** The "internally well-formed" half of the
  operator's sentence is measured on two points (both attacks) and asserted on the third; I have no fixture
  that produces an internally corrupt fts5 index. Nothing branches on it — it is prose.
- **`H-b69-4` — THE PROMOTION WINDOW IS UNCHANGED.** `H-b68-1`'s race applies to the index custody exactly as
  it applies to the corpus mark: the rebuild reads the staged image off the RAM scratch. Restated, not
  re-derived; §5's last bullet says it is not re-gated.
- **`H-b69-5` — §6.5's SILENT-REPAIR MUTANT IS NOT REDDABLE BY THE FROZEN ARMS.** §4/§6.5 above.
- **`H-b69-6` — THE CLASS IS ENUMERATED FROM DDL TEXT.** `fts5Tables` tests each `sqlite_schema.sql` for
  `USING fts5` after normalising case and whitespace. That is sqlite's own authoritative stored declaration
  and not a comment — but it is still a text test, and a declaration spelled in a way I have not anticipated
  would be **MISSED SILENTLY**. Mitigated, not claimed shut.
- **`H-b69-8` — THE REPAIR IS A WRITE ON THE OPEN PATH, AND NOTHING GATES THAT.** `takeCorpusIndexCustody`
  rebuilds *inside* `OpenSealed`, so the serving process now writes to the working DB during an open. It
  writes only fts5's shadow tables and never `corpus_chunk`, so `G2.2b`'s *"no in-process corpus write path"*
  holds and §3.3 admits it in terms. But no arm anywhere measures that the repair leaves `corpus_chunk`
  byte-identical, and if a future rebuild implementation touched the content table the `24SPILL-P28` digest
  would be re-derived from laundered rows at the *next* seal. **The property worth an arm:
  `attestedFingerprint` before and after a repair, equal** — this unit's own helper, pointed at the fix
  instead of at the attacker.
- **`H-b69-9` — A STORED CELL REACHES `target.log` BY A ROUTE `G-CELL-c` DOES NOT WATCH, AND I FOUND IT WHILE
  ANSWERING `G-CELL-c2`.** That gate's threat model is *a stored cell composed verbatim into the error text
  of an exported read*, and its landing zone is named in its own failure message: `cmd/scd` logs those
  errors onto `runDir/target.log` — plaintext, 0644, on the volume carrying the sealed store and outside it,
  so a completed zeroize leaves it byte-intact. **`CorpusIndexFinding.Diverged` holds table names read from
  `sqlite_schema`, and `reportCorpusIndex` composes them into exactly that file — deliberately, not through
  a `Scan` error.** Same destination, same class of content, different route, and **no arm in the tree
  watches it**, because the whole family is built around `database/sql` composing the cell.
  **It is bounded rather than open, and the bound is `safeIdentifier`:** only
  `[A-Za-z_][A-Za-z0-9_]*` reaches `Diverged`, and the refusal for a name that fails it reports a **byte
  count and never the name**. So an attacker who can `CREATE VIRTUAL TABLE … USING fts5` on the working
  scratch — this unit's attacker exactly — cannot use a table name to write arbitrary bytes into the
  operator's log. **But the reason is one function, and nothing measures it.** ⭐ *A CENSUS CLEARS A NAME;
  ONLY A DRIVE CLEARS A BEHAVIOUR* — this is a behaviour, and `H-b68-5` already records that this unit's
  predicate excludes a path. Named for the round that widens it.
- **`H-b69-10` — `H-b68-6`'s CLEARED PERIMETER IS HALF THE ACTUAL ONE, so I did not take the unblocked
  reformat.** REVIEW r68 §3 discharged `H-b68-6` by measuring the rot perimeter of **three** `gofmt`-unclean
  files (`seal_darwin.go`, `verbs_gate.go`, `verbs_prod.go`) across 81 mutants and clearing them.
  `gofmt -e -l` over the tree today reports **six**: those three plus `eval/refusal.go`,
  `packaging/scd-seal-e2e/main.go` and `packaging/se-persist-gate/main.go`. The clearance is sound for the
  three it measured and says nothing about the other three, so a tree-wide `gofmt` is **not** the cleared
  act. I have left all six alone: reformatting three files would land an unrelated diff in the same round as
  a red gate I caused, and reformatting six would be doing an unmeasured act under a measured act's licence.
  ⭐ *A CENSUS CLEARS A NAME; ONLY A DRIVE CLEARS A BEHAVIOUR*, and here the census's own membership moved.

## §6 🚨 HAND-BACK 1 of 2 — one mutant of `gates/seal-corpus` ROTTED, it is mine, and I have not touched it

*(The second is `G-CELL-c2`, in §8 — a RED GATE, which is the harder of the two and is why §8 is not a
formality.)*

```
sh scripts/mutants.sh --verify-applies gates/seal-corpus
  g-cor-b-the-corpus-verdict-is-computed-and-the-box-opens-anyway.sh: ROTTED — the mutation no longer
  applies to the source it targets.
```

**Cause, exactly.** That mutant's `perl` substitution anchors on `checkSealedMission`'s last statement being

```go
	return checkSealedCorpus(ctx, sealedPath, sdb, st)
```

and the index check has to run *after* the corpus check, so that statement is now

```go
	if err := checkSealedCorpus(ctx, sealedPath, sdb, st); err != nil {
		return err
	}
```

**IT WAS NOT AVOIDABLE BY WRITING THE CHANGE DIFFERENTLY, and I checked before reporting it that way.** The
index custody must follow the corpus comparison (§4/§6.2 above), so no third check can be added while
`checkSealedCorpus` remains the `return`. The only other home — `OpenSealed` itself — would need a fourth
`derr := detachOnFailure()` and would rot `gates/bounded-read`'s `g-br-c` **and** `g-br-g`, which
self-check that count. **One rot here is the minimum price, and it is cheaper than the alternative by two.**

**⭐ AND THE PROPERTY IS INTACT — MEASURED, NOT REASONED.** I applied the *equivalent* mutation by hand to
`seal_corpus.go` (`_ = checkSealedCorpus(...)`, keeping the index custody call), ran the unit, and reverted:

```
go test -tags gate -count=1 -run TestGCor ./gates/seal-corpus/
  --- FAIL: TestGCorB_ADeletedChunkIsNotSilentlyAbsent (8.17s)     ← and ONLY this one
```

`G-COR-a`, `-c` and `-d` stayed green, which is precisely the discrimination the mutant's own header
requires. **So the repair is a pure re-pointing of the anchor and nothing about the property has changed** —
which is the r46 law in its usual direction (⭐ *it is the over-apply self-check that rots, not the
mutation*), and the measurement above is offered so it is repaired by measuring rather than by re-pointing a
grep on faith. **It is under `gates/` and I have not edited it.**

Every other unit anchoring into the five files I changed was swept, one unit per invocation, on a clean tree
— **31 units, 371 mutants, all `still apply`** (§7).

## §7 Everything that ran

```
go test -tags gate -count=1 ./gates/corpus-index/            ok 31.079s   4/4 (G-IDX-a/b RED at HEAD before)
go test -tags gate -count=1 -v -run TestGIdx ./gates/corpus-index/   4 RUN, 4 PASS, no skip
go test -count=1 ./...                                       all green (the whole non-gate suite)
go test -tags gate -count=1 -p 1 ./gates/...                 §8
go build ./... && go vet ./...                               clean
gofmt -e -l cmd/scd services/knowledge                       only the two pre-existing H-b68-6 files
sh scripts/mutants.sh --verify-applies  × 32 units           371 still apply; ONE rot (§6), and it is mine
```

Neighbouring frozen units, driven individually before the full sweep:
`seal-corpus ok 30.873s` · `seal-absence ok 39.246s` · `seal-generation ok 31.772s` · `seal-repair ok
74.284s` · `L2.2 ok 0.511s` · `L2.5 ok 0.299s` · `zeroize-staging ok 37.084s` · `bounded-read ok 7.109s`.

## §8 The full-tree state — 🚨 AND THE SECOND HAND-BACK, WHICH IS A RED GATE I CAUSED

```
go test -tags gate -count=1 -p 1 ./gates/...        70 ok, 2 FAIL
  gates/antipattern       FAIL — A03, THE KNOWN COMMITTED LEDGER. **A03 LEDGER SIZE: 14, unmoved**, and
                                 CorpusIndexCustody is NOT in it — it has a production caller.
                                 A04 GREEN (r68's fix holding).
  gates/scan-destination  FAIL — G-CELL-c2, and it is MINE. See below.
```

### 🚨 `G-CELL-c2` IS RED BECAUSE I ADDED AN EXPORTED METHOD, AND THE REMEDIATION IS UNDER `gates/`

```
G-CELL-c2 FAILED: 1 exported method(s) on *knowledge.Store are neither driven by G-CELL-c nor
declared not-a-read: CorpusIndexCustody
```

**THE GATE IS RIGHT AND IT IS DOING EXACTLY WHAT IT WAS BUILT TO DO.** Its own words: *"a gate that drives a
NAMED set of read paths is complete only for as long as nobody adds one, and nothing about adding one makes
a noise."* I added one, and it made a noise. This is the census clause working, not a defect.

**The remediation it names — `cDrivenReads` or `cNotAReadPath` — is `gates/scan-destination/
g_cellc_effect_test.go`, and I have not touched it.**

**MY RECOMMENDATION, with the argument, because the reviewer should not have to re-derive it.**
`cNotAReadPath`, reason: *"returns a verdict held in memory; issues no query and scans no destination"* —
the same category as `Close`. `CorpusIndexCustody` takes a mutex, reads a struct field and returns a copy.
There is no `Scan`, so there is no destination for a stored cell to arrive at, so `G-CELL-c`'s poison could
not reach it however hard the harness planted.

**⚠️ AND A CAVEAT THE REVIEWER SHOULD HAVE BEFORE LANDING THAT LINE — `H-b69-9` BELOW.** "Not a read path"
is the right answer to `G-CELL-c`'s question and it is *not* the whole truth about this method, and I would
rather say so than have the exclusion look cleaner than it is.

**I DID NOT ROUTE AROUND IT.** The shape that would have dodged the census — putting the accessor on
`*SealedStore`, or making it a package-level function taking a `*Store` — was available and is
worse engineering *and* is the forbidden move. Returning the finding from `OpenSealed` instead is barred
outright: that signature is FROZEN (`CONTRACT.md` §3.2, nineteen call sites in eleven frozen units).

## §9 Where I think the contract is right, and the one place I would push

**§3.1 is right and it is the reason this fix is not the cheapest green.** Left to my own judgement I would
probably have written the unconditional rebuild — it greens every arm, it is four lines, and it *is* correct
about the corpus. The clause that a repair may not be silent is what made me detect first, and the detection
is the whole value.

**§5 bullet 2 (MEMBERSHIP, not RANK) is the one I would push on, and not to weaken it.** The reviewer gates
membership because bm25 ordering over three chunks is a property of FTS5's scoring, and that reasoning is
sound. But the prover measured a repoint promoting a decoy to **rank 1**, and the fix delivered here happens
to close that too — the index is byte-equivalent to a rebuild, so ranking is restored along with membership.
**That is currently an accident of the mechanism and nothing holds it.** A fix that satisfied membership by,
say, unioning the lexical arm with a fallback scan would pass `G-IDX-b` and still let the attacker put their
document first. Not a contract error — a residual worth naming, in the class of *"what a weaker arm lets a
future fix become"*.

**One correction offered, not taken.** `CONTRACT.md` §5's fourth bullet names *"an R-Tree and a vector
index"* as other members of the class. **Neither is in this store's schema.** `store.go:43`'s own comment
says the vector index is L2.5's funnel and not this store, and a full dump of `sqlite_schema` shows exactly
one `USING fts5` declaration and no virtual table of any other module. The bullet's *class* is right and I
have built to it; its examples are stale. Recorded here rather than edited, because the change log is the
exam's provenance.
