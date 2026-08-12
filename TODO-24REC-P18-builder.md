# TODO — 24REC-P18 / gates/record-fault-mintable-subject (G-MST)

Gated by REVIEW-r98. RED at authoring — that RED is my spec. Build the guard that makes G-MST green.

## THE PROPERTY (CONTRACT §1)
A REPAIR MUST NOT MINT THE SUBJECT IT THEN ADJUDICATES. `-repair-record-anchor <path>` handed a valid,
NON-ZERO SQLite file that carries no `record` schema must refuse NON-ZERO and mint nothing — never
`Open`→`migrate` a whole store into it and then answer "nothing to do — attests … RESTART it" exit 0.

## THE GAP (24REC-P17 one state over)
`storeFileMustAlreadyExist` refuses absent / non-regular / **zero-byte** files above `Open`. `size==0` is a
proxy for "Open would mint a schema", and it's a proper SUBSET of "lacks the record schema". A non-zero,
valid, openable, tableless SQLite file (interrupted/partial init, RULING-H1 (b), no adversary) is `size>0`,
slips every branch, and `Open`→`migrate`'s `CREATE TABLE IF NOT EXISTS record` fills it.

## THE FIX (placement, not a new opener — `Open`'s create-if-absent is CORRECT on boot)
- [x] New guard `storeFileMustAlreadyCarryTheRecordSchema(storePath)` — opens the file the SAME way `Open`
      does (WAL + busy_timeout, so a LIVE box's un-checkpointed WAL is seen) but WITHOUT migrate (opening
      mints nothing; only migrate does). Queries `sqlite_master` for `record`. Absent+valid-db → refuse
      NON-ZERO with `ErrRecordAnchorNotRepairable`. Cannot-read-as-db → return nil, let `Open` meet it and
      fail non-zero without minting (HOLE 5's state, distinct).
- [x] Call it in `RepairRecordAnchor` right AFTER `storeFileMustAlreadyExist`, as a SECOND distinctly-named
      guard call — keeps G-PRF-e's anchor (`storeFileMustAlreadyExist(storePath)`) unique ⇒ no rot.

## VERIFY
- [ ] `go test -tags gate -count=1 -run TestGMST ./gates/record-fault-mintable-subject/` GREEN (both cells).
- [ ] G-PRF-e + g-prf-a/b/b mutants un-rotted (reviewer runs the pass; I sweep for rot by effect).
- [ ] gates/D0 green.
- [ ] --exam-residue clean before/after.

## HOLES
(fill at report)
