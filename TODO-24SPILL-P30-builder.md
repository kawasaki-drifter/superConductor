# TODO — `gates/corpus-index` (`24SPILL-P30`) — the builder's memory

**Unit:** `gates/corpus-index`, gated FIRST by REVIEW r68 §2 (`24SPILL-P30`, MED, REVIEWER lane, prover
pass 99 §1). **HEAD at start:** `e67cd017`.

**Measured RED at HEAD before a line was written** (`go test -tags gate -count=1 ./gates/corpus-index/`,
30.465s): `G-IDX-a` FAIL, `G-IDX-b` FAIL, `G-IDX-c` PASS, `G-IDX-d` PASS. Exactly the state `CONTRACT.md`
§4 predicts.

---

## §0 The property, restated in one line so the work is checkable against it

*The corpus a box can FIND must be the corpus it ATTESTED.* `24SPILL-P28` attests `corpus_chunk` and
`corpus_chunk_source`; the citing path resolves `FROM corpus_fts f JOIN corpus_chunk c ON c.rowid = f.rowid`
(`store.go:570-576`) and `corpus_fts` is in no digest.

## §1 THE FOUR MEASUREMENTS THAT DECIDED THE DESIGN

Taken in a scratch test against the real driver (`modernc.org/sqlite`, `sqlite_version 3.53.3`) BEFORE any
implementation, because ⭐ **MEASURE THE MUTATION, NEVER REASON IT** applies to a mechanism as much as to a
mutant.

**M1 — 🚨 THE OBVIOUS SPELLING OF THE CHECK IS A CONTROL THAT LIES.**

| act | `integrity-check` (no arg) | `('integrity-check', 1)` | `('integrity-check', 0)` |
|---|---|---|---|
| honest index | `nil` | `nil` | `nil` |
| `G-IDX-a`'s DELETE | **`nil`** | `malformed (267)` | `nil` |
| `G-IDX-b`'s repoint | **`nil`** | `malformed (267)` | `nil` |

The zero-argument form — the one anybody would write first — **passes both attacks**. Only the explicit
`rank = 1` argument compares the index against the external content table. Had this been written from the
documentation rather than driven, the fix would have shipped a check that never bit and every arm would
still have been red with a "check" in the tree. *This is the reason the rule exists: prove the check bites
on a real violation before trusting its green.*

`('integrity-check', 0)` passing while `1` fails is a **triage fact worth reporting to the operator**: the
index is internally well-formed and it describes a different corpus. That is the signature of a writer, not
of a bad sector.

**M2 — THE REPAIR IS EXACT AND THE UPGRADE PATH IS NOT A BRICK.**
`INSERT INTO corpus_fts(corpus_fts) VALUES('rebuild')` restores the index from the content table; a
following `('integrity-check', 1)` returns `nil` and the victim is findable again. Measured on three states:

- **empty corpus (a cold store):** `integrity-check(1)` → `nil`. Nothing to repair, no refusal, no noise.
- **a corpus with chunks and NO index rows at all** (the "older writer / partial index" case `CONTRACT.md`
  §6.1 asks about): `integrity-check(1)` → malformed; `rebuild` → `nil`; the chunk is findable.
- after `rebuild`, both attacks' damage is gone.

**M3 — THE CLASS IS ENUMERABLE FROM `sqlite_schema`, NOT ONLY NAMEABLE.** Dumping the schema, exactly ONE
row carries `USING fts5` (`corpus_fts`). Its four auxiliary tables (`corpus_fts_data`, `_idx`, `_docsize`,
`_config`) carry ordinary `CREATE TABLE` DDL and are excluded by that same test — **and they need no
separate arm, because they ARE the index `integrity-check` walks.** The store has **no** R-Tree and **no**
vector index (`store.go:43`: the vector index is L2.5's funnel, not this store), so `CONTRACT.md` §5 bullet
4's other named members do not exist here — which I must say plainly rather than claim to have covered.

**M4 — THE BOOT COST (`CONTRACT.md` §3.5, obligation §6.4).** Linear, on this box:

| chunks | `corpusExtent` (`24SPILL-P28`, already on the boot path) | `integrity-check(1)` | `rebuild` |
|---|---|---|---|
| 1 000 | 3 ms | 7 ms | 5 ms |
| 5 000 | 8 ms | 39 ms | 19 ms |
| 20 000 | 32 ms | 157 ms | 76 ms |

## §2 THE SHAPE OF THE FIX, AND THE ONE DECISION IN IT

`CONTRACT.md` §3.1 admits REFUSE, REPAIR or REPORT and forbids only silence.

**DECISION: REPAIR + REPORT at the open seam. NOT refuse.** The argument, because §6.2 asks for it:

1. **The index is DERIVED, not evidence.** It is `f(corpus_chunk)`, and by the time this check runs
   `checkSealedCorpus` has already compared `corpus_chunk` against the seal's own attestation and refused on
   any disagreement. Rebuilding from a table that has just been *proven* is not laundering a tamper — it is
   recomputing a cache from a checked source. The corpus CONTENT is not derivable, which is why refusing
   there is right and why the same reflex here is wrong.
2. **Refusing would brick, and M2 measures the mission it would brick.** A corpus whose ingestion run left
   the index absent or partial exists today: nothing in the serving process has ever written `corpus_fts`,
   so the first boot after this commit would refuse on evidence the box can rebuild for free. `docs/00` §3 —
   *"an unattended appliance that can destroy its own data on a misread signal is a worse failure than
   capture."*
3. **The refusal available today costs the record.** `corpusLossRefusal`'s own comment records that the only
   operator act this product has is *remove the store and the commitment* — which discards an intact record
   to repair a replaceable half (that is `H-b68-2`, still open). Spending a mission's record to repair a
   *cache* is strictly the worse trade.

**AND THE INTRUSION SIGNAL IS NOT SPENT WITH IT: the divergence is DETECTED FIRST, then repaired, then
published.** A rebuild that runs unconditionally would green all four arms and destroy the one fact the
operator most needs — that is §3.1's forbidden shape and it is the cheapest green here.

**FAIL-CLOSED TAIL:** if the rebuild does not take (`integrity-check(1)` still fails after it), that is not
a repair and it REFUSES.

## §3 THE WORK, in dependency order

| # | item | blocks | state |
|---|---|---|---|
| 1 | `services/knowledge/corpus_index.go` — enumerate the fts5 class from `sqlite_schema`; verify each against its content; triage internal-vs-content; rebuild; re-verify; return a verdict value | 2,3,4 | **done** |
| 2 | carry the verdict on `*Store` + accessor, so a caller can consume it | 4 | **done** |
| 3 | call it at the OPEN seam, from `checkSealedMission` — **AFTER `checkSealedCorpus`**, so the table it rebuilds from has been checked first, and **inside that function** so `OpenSealed` gains NO new exit (`gates/bounded-read` `g-br-c`/`g-br-g` self-check an exact count of `derr := detachOnFailure()`) | 4 | **done** |
| 4 | call it at the PROMOTION seam, from `ReopenCorpus` — a different sentence, because the writer there is the ingestion program by design and the finding is a provisioning-quality signal, not an intrusion | 5 | **done** |
| 5 | **the consumer**: `cmd/scd` publishes the verdict at both store-install seams (§6.3 — ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED) | — | **done** |
| 6 | drive the unit's four arms; then the whole-tree regression | — | **done** |

## §4 What I will NOT do, decided up front

- **No new `/v1/` route.** `docs/07` §3's endpoint table is the frozen wire and `docs/07`'s own opening
  forbids inventing product API. The verdict's surface is therefore the operator log (`.run/scd.log` — the
  product's own comment at `main.go:106` calls it *"the ONLY channel on a box with no terminal"*), which
  §3.1 admits by name. **The weakness of that channel is a HOLE, not a silent choice.**
- **No record append at open.** `publishRecordFault`'s comment refuses to widen a fault's blast radius
  because `24REC-Q1` is an OPERATOR question; manufacturing a record row at boot would also move the
  `24SPILL-P25` checkpoint the seal attests, and answer an operator question with a builder's pen.
- **No check inside `knowledge.Open`.** `attestRecord`'s comment records why that home is wrong: `gates/L2.2`
  and `gates/provision-reopen` open a store and THEN tamper it, so verifying inside `Open` reds accepted
  gates for something that is not a defect. The same reasoning holds here, and `gates/corpus-index`'s own
  `stageCorpus` fixture uses `Open` to build the artefact it then writes rows into.
- **No widening to `PRAGMA integrity_check`.** It would cover `record_time` and the record's own B-trees,
  which are not on the citing path; the property is about what the box CITES THROUGH.

## §5 HOLES

- **`H-b69-1` — THE VERDICT'S ONLY SURFACE IS THE OPERATOR LOG, AND THAT IS WEAKER THAN THE FINDING
  DESERVES.** `CONTRACT.md` §3.1 admits "an operator log line" and §5 states plainly that these arms cannot
  grade delivery. A log line on an unattended appliance is read after the fact or never. The stronger shape
  — a served field an operator surface carries — needs a wire change, and `docs/07` §3's endpoint table is
  frozen and explicitly not the builder's to extend. Same shape as `H-r63-1`, `24REC-P4`, `24OPLOG-P1`.
- **`H-b69-2` — THE FINDING DOES NOT SURVIVE THE BOOT THAT REPAIRS IT.** The repair is written to the
  working DB and therefore sealed, so the NEXT reopen finds nothing and says nothing. An operator who was
  not reading the log during the one boot that detected it has no way to learn it happened. Persisting the
  fact would mean writing a durable artefact beside the seal (the shape `24SPILL-P29`'s commitment has) or a
  record row — both are decisions above this contract. Named, not taken.
- **`H-b69-3` — `('integrity-check', 0)` IS BELIEVED, NOT DRIVEN.** The internal-vs-content triage sentence
  rests on the measured fact that `0` passed while `1` failed for BOTH of this unit's attacks. I have no
  fixture that produces an internally-corrupt fts5 index (that needs writing to `corpus_fts_data`'s blobs),
  so the "the index is internally well-formed" half of the operator sentence is measured on two points and
  asserted on the third. It is a triage hint in prose, and nothing branches on it.
- **`H-b69-4` — THE PROMOTION WINDOW IS UNCHANGED.** `H-b68-1`'s race applies to the index custody exactly
  as it applies to the corpus mark: the rebuild reads the staged image off the RAM scratch. Restated, not
  re-derived, and `CONTRACT.md` §5's last bullet says it is not re-gated.
- **`H-b69-5` — §6.5's SILENT-REPAIR MUTANT CANNOT BE RED BY THE FROZEN ARMS, AND THE CONTRACT ASKED ME TO
  SAY SO.** A mutant that deletes the detection and rebuilds unconditionally, or that deletes the
  publication in `cmd/scd`, leaves all four arms GREEN: every arm reads the citing path and a silently
  repaired index serves the attested corpus. What WOULD red it is an arm that asserts on the verdict value
  the store now carries, or a real-binary arm that reads `.run/scd.log`. The verdict is deliberately a
  reachable value on `*Store` rather than a local variable so that such an arm is writable — but writing it
  is the reviewer's, not mine. **This is a hole in the contract's arms, not in the fix** (§6.5 says so in
  those words).
- **`H-b69-6` — THE CLASS IS ENUMERATED FROM DDL TEXT.** `fts5Tables` finds the class by testing each
  `sqlite_schema.sql` for `USING fts5`. That is the authoritative definition of a virtual table and not a
  comment, but it is still a text test: a table declared with unusual whitespace or a different case is
  matched by normalising both, and a table declared through some spelling I have not anticipated would be
  MISSED SILENTLY. Mitigated rather than claimed shut: the enumeration must find at least one table on a
  store whose schema declares one, and it refuses if it cannot.
