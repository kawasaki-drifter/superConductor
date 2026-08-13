# TODO — build `24REC-P19` (gate `gates/record-fault-partial-schema`, `G-PSC`)

## The gate (frozen, REVIEWER's — do not edit)
- Unit `gates/record-fault-partial-schema`, test `TestGPSC_ATableNamedRecordIsNotTheRecordSchema`.
- RED at authoring on the shipped binary (finding cell: `-repair-record-anchor` over a valid non-zero
  SQLite file that carries the `record` table and NOTHING ELSE exits 0 and MINTS `record_anchor`).
- Both halves: positive control repairs a REAL faulted store (exit 0, keeps `record_anchor`);
  finding cell must REFUSE non-zero AND leave `record_anchor` absent.

## The finding
`storeFileMustAlreadyCarryTheRecordSchema` (the P18 fix) checks only `name='record'`. A file with the
`record` table and none of the rest passes it; `Open`→`migrate` then mints `record_anchor`+the rest.
`record` is the FIRST object migrate emits ⇒ an interrupted first provision lands here.

## The fix (CONTRACT §4 + test "WHAT MUST HAPPEN INSTEAD")
Widen the check to ask the **CLASS**: *would `Open`/`migrate` have to CREATE any object?* — NOT a hand-list
of table names (an enumerated list is the same proxy one table on). If the file is missing ANY object the
product's own `migrate` creates, refuse non-zero, mint nothing. `Open`'s create-if-absent stays correct on
the BOOT path — the guard belongs to the ACT.

Chosen mechanism: read the subject's schema-object names through the EXISTING non-creating `mode=rw`
connection; compute the complete object set by running the product's OWN `migrate` against a private
in-memory db (no hand-list, no disk write); refuse if the subject is missing any of them.

## Constraints (do NOT rot)
- KEEP the call-site branch verbatim: `if xerr := storeFileMustAlreadyCarryTheRecordSchema(storePath); xerr != nil { return out, xerr }`
  (`g-mst` anchors on it). Also keep `storeFileMustAlreadyExist` call branch (`g-prf-e`).
- Only the CALL text is anchored by any mutant; the function BODY + comment are free to change.
- Use `ref := &Store{db: db}` (NOT `s := &Store{db: db}` — that literal in store.go is g22f's anchor;
  different file + different var name = safe).
- Widening the same function keeps `g-mst` green-before / red-after (fully-tableless still refused).

## Plan
1. [ ] Rewrite `storeFileMustAlreadyCarryTheRecordSchema` body: class-based completeness check.
2. [ ] Add helpers `schemaObjectNames`, `completeStoreObjectNames`, `missingFrom`.
3. [ ] Update the function doc comment to describe P19 (stale comment = trap).
4. [ ] `go build ./services/knowledge/ ./cmd/scd/`.
5. [ ] `go test -tags gate -count=1 -run TestGPSC ./gates/record-fault-partial-schema/` → GREEN.
6. [ ] Prove the check BITES: confirm G-MST still green (fully-tableless refused), positive control passes.
7. [ ] Commit. Write REPORT-24REC-P19-builder.md with HOLES.

## HOLES
- (none yet)
