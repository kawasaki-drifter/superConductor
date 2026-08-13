# REPORT — build `24REC-P19` (`gates/record-fault-partial-schema`, `G-PSC`)

**Commit:** `e03fb916`. **Branch:** main.

## What I built

`24REC-P19`: `RepairRecordAnchor`'s P18 guard `storeFileMustAlreadyCarryTheRecordSchema` checked only
`SELECT name FROM sqlite_master WHERE type='table' AND name='record'`. A valid, non-zero SQLite file that
carries the `record` table and NONE of the rest of the store — the interrupted-first-provision state, since
`record` is the FIRST object `migrate` emits — passed that check, and `Open`→`migrate` then minted
`record_anchor` and the whole rest of the store, after which `VerifyRecord` honestly attested the empty
`record` and the act answered *"nothing to do … RESTART it"*, exit 0.

**The fix (per CONTRACT §4 / the test's "WHAT MUST HAPPEN INSTEAD"): ask the CLASS, not a table name.** I
widened the same guard (kept the function name and, verbatim, its call-site branch — `g-mst`'s anchor) so its
predicate is now the real one, *"Open would not have to CREATE anything to adjudicate this file"*:

- `schemaObjectNames(db)` reads the subject's schema objects (tables/indexes/triggers/views, excluding
  `sqlite_%` internals) through the **existing non-creating `mode=rw` connection** — read-only, mints nothing.
- `completeStoreObjectNames()` computes the complete set **by running the product's own `migrate`** against a
  private `:memory:` database (`SetMaxOpenConns(1)`), so it is never a hand-list and cannot drift from
  `migrate` — a check that also named `record_anchor` would be the same proxy one table on (24REC-P19's law).
- The guard refuses non-zero (`ErrRecordAnchorNotRepairable`) if the subject is **missing any** object the
  reference carries — i.e. if `Open` would have to create even one — and names the missing objects.

`Open`'s create-if-absent is **untouched** (correct on the boot path); the obligation is the ACT's. The
absent-path and non-database-file cases still fall through the read-error arm to `storeFileMustAlreadyExist` /
`Open` (so `G-PRF-e`'s existence-guard mutant stays load-bearing on the absent path).

## Gate state — all green, run from repo root

```
go build ./services/knowledge/ ./cmd/scd/                                 # BUILD OK
go test -tags gate -count=1 -run TestGPSC ./gates/record-fault-partial-schema/   # ok  1.885s  (was FAIL at HEAD)
go test -tags gate -count=1 ./gates/record-fault-mintable-subject/        # ok  1.685s  (G-MST: fully-tableless still refused)
go test -tags gate -count=1 ./gates/record-fault-performable-act/         # ok  13.172s (G-PRF-a: real store still repaired)
gofmt -l services/knowledge/record_repair.go                             # clean
go vet ./services/knowledge/                                             # clean
```

The RED→GREEN flip came only from the guard body; the positive control (full store → repair) and G-MST
(fully-tableless → refuse) stayed green. That triangulates the class check as the load-bearing change: full
store repairs, `record`-only refuses, fully-tableless refuses.

## Rot check (builder-side; the reviewer owns the mutant pass)
- Kept **verbatim** the two anchored call-site branches: `storeFileMustAlreadyCarryTheRecordSchema(storePath); xerr != nil`
  (`g-mst`) and `if xerr := storeFileMustAlreadyExist(storePath); xerr != nil {` (`g-prf-e`). Both still
  `grep`-present (count 1 each). Only the guard **body + doc comment** changed, which no mutant greps.
- New `ref := &Store{db: db}` is in `record_repair.go` with var name `ref` — it does NOT match g22f's
  store.go anchor `s := &Store{db: db}` (different file, different var).
- Did NOT run `gates/D0` (reviewer's; long-running, must not race). Did NOT run any mutant (would dirty the
  tree). Left `.wip-parked/` and `REPORT-24REC-P17-builder.md` (pre-existing untracked) alone.

## The owed acceptance mutant (for the reviewer)
CONTRACT §4: re-narrow the new branch back to `name='record'` and G-PSC must red. The cleanest anchor is
`completeStoreObjectNames`: replace its returned set with just `{"record": {}}` (or replace the
`missingFrom(...)` guard with the single `name='record'` query) — then the `record`-only subject shows nothing
missing, the guard passes, and Open mints the rest. Anchor on the new branch/helper, not on a sentence, and
not on a hand-list of table names (the finding's own law).

## HOLES

1. **STRICTNESS ACROSS SCHEMA EVOLUTION (the one worth the reviewer's judgement).** The guard refuses if the
   file is missing *any* object the CURRENT `migrate` creates. Within one binary this is exact — `migrate` is
   idempotent and a store it created has the current object set, so there is no version skew and no false
   refuse (G-PRF-a's real full store passes). BUT if `migrate` ever GAINS an object, a genuine, complete store
   created by an OLDER `migrate` and met by the recovery act of a NEWER binary would be judged "missing that
   object" and REFUSED — where the BOOT path (`Open`) would silently upgrade it. That is arguably correct by
   the stated predicate (`Open` WOULD create it), and fail-safe (it refuses rather than laundering), but it
   makes the recovery act stricter than the boot path across upgrades. Not a defect today; a property to hold
   in view if `migrate` grows an object and stores can predate it at repair time. I did not narrow the set to
   a "load-bearing subset" because that is exactly the hand-list the finding forbids.

2. **FAIL-CLOSED on a reference-build failure.** If running `migrate` on the in-memory reference ever fails
   (essentially never — it is the product's own DDL on a fresh db), the guard returns a non-sentinel
   "could not run" error → non-zero exit, nothing minted. I chose refuse over proceed (proceeding would let
   Open mint a schema whose completeness could not be checked). Flagging the direction in case the reviewer
   wants "could not run" surfaced differently; the exit-code/mint behaviour the gate grades is unaffected.

3. **REFERENCE MIGRATE PER INVOCATION.** `completeStoreObjectNames` runs `migrate` against a throwaway
   `:memory:` db on every repair call. One-shot CLI, negligible cost, no disk write. It relies on modernc
   sqlite keeping a `:memory:` db alive across `Exec`+`Query` on a single pooled connection
   (`SetMaxOpenConns(1)`); the green positive control exercises exactly that path (it needs the full reference
   set back), so the dependency is verified, not assumed.

4. **`sqlite_%` EXCLUSION.** I exclude SQLite's internal objects (`sqlite_sequence`, `sqlite_autoindex_*`)
   from both sides of the comparison, so the check turns on the objects `migrate` explicitly names (record,
   record_time, the two triggers, record_anchor, record_keyed, corpus_chunk, corpus_chunk_source, and the
   FTS5 `corpus_fts*` objects). This is deterministic across reference and a real complete store. If the
   reviewer would rather the check ALSO require the internal autoindexes, that is a stricter variant with the
   same verdict on this finding's subject (record-only is missing the real objects regardless).

## Contract / gate correctness
Nothing to correct. `G-PSC` is well-formed: both halves present, black-box (exit status + file system only),
anti-vacuity checked, and the owed acceptance mutant in §4 is precise. Distinctness holds after the fix —
`≠ G-PRF-e` (absent), `≠ G-MST` (fully-tableless), `≠ HOLE 3` (zero-byte).

Then stop — the reviewer's mutant pass is what makes this green sufficient.
