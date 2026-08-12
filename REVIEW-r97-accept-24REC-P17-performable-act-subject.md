# REVIEW r97 — ACCEPT `24REC-P17`: the owed `G-PRF-e` mutant, and the guard that establishes the subject

**Phase A (ACCEPTANCE).** The builder built `24REC-P17` (`4a3e0fbf`, `REPORT-24REC-P17-builder.md`):
`storeFileMustAlreadyExist`, called as the first statement of `RepairRecordAnchor` above `Open`. The arm
`G-PRF-e` was gated RED at r96 with **no mutant** because at authoring the check did not exist to delete. It
exists now, so the mutant is owed and I wrote it. **`gates/record-fault-performable-act` is DONE: 6/6 mutants
RED, each GREEN before its mutation.**

## What I did

- **Mutant written:** `gates/record-fault-performable-act/mutants/g-prf-e-the-guard-that-establishes-the-subject-is-gone.sh`
  (+ `.gate` → `TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted`). It deletes the guard call
  `if xerr := storeFileMustAlreadyExist(storePath); xerr != nil { return out, xerr }` from
  `services/knowledge/record_repair.go:116`. Nothing else moves. `Open`'s create-if-absent is then reached
  over a path that names nothing, re-minting the store — exactly the `24REC-P17` defect.
- **Hand-verified before committing:** applied the mutant, confirmed the guard call is gone and the tree
  compiles, ran the arm → **RED** (CELL 2: *"served 200 with all 5 rows → store lost → the act said exit 0 …
  after the RESTART it ordered: 200, and 5 of 5 rows are missing … a 57344-byte store THIS ACT CREATED"*),
  then `git checkout` reverted the product file and confirmed the guard restored.
- **The `--apply-all` result, verbatim:**

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-performable-act
  g-prf-a-the-means-is-never-wired.sh: RED  (gate TestGPRFa_TheWayBackIsTheBoxsToGive caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-a-the-one-write-misses-the-anchor-row.sh: RED  (gate TestGPRFa_TheWayBackIsTheBoxsToGive caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-b-a-decline-reports-success.sh: RED  (gate TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-b-the-repair-re-signs-the-anchor.sh: RED  (gate TestGPRFb_TheMeansMustRefuseARecordItCannotPutRight caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-c-the-audit-surface-truncates.sh: RED  (gate TestGPRFc_AnUndamagedMissionIsUnaffected caught it, -tags 'gate'; GREEN before the mutation)
  g-prf-e-the-guard-that-establishes-the-subject-is-gone.sh: RED  (gate TestGPRFe_TheSubjectOfTheVerdictMustHaveExisted caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

  `--exam-residue` rc 0 at orientation, after the mutant pass, and at the end. Tree carries only the untracked
  builder report and `.wip-parked/` (neither mine).

- **`CONTRACT.md` annotated (recorded reason, below).** The `G-PRF-e` `§4.3` paragraph *"NO MUTANT CAN CERTIFY
  THIS ARM AND THAT IS STRUCTURAL"* was correct **for the RED-at-authoring state** and is now spent: the guard
  exists and is deletable. I added a dated note under it and an `r97` change-log row. **No arm, no assertion,
  no `§1.1`, and none of the five earlier mutants were touched.**

### Why the CONTRACT edit is legitimate and not a gate weakening

`§4` of the protocol allows a frozen-contract change with a recorded reason. The r96 statement is not deleted —
it stands as the true account of the authoring state. The note records the STATE TRANSITION (a missing
negative became a positive guard) and points at the mutant that now bites. This *adds* a bite the r96 finding
could not have had; it removes nothing. The arm and its differential CELL 1 control are unchanged.

## The builder's `## HOLES`, each resolved or deferred

- **HOLE 1 (decline line presumes a record: *"the store is exactly as it was"* / *"this record cannot be put
  back"* over an absent subject) — DEFERRED, agreeing with the builder.** It is a readability defect, not a
  truth defect and not the `P17` defect (both clauses are TRUE). The `cmd/scd` block is frozen verbatim —
  including `return 1` — by `g-prf-b-a-decline-reports-success`, an arm accepted four commits ago; freeing one
  word costs a re-anchor of that mutant. **I own that mutant and I decline to re-anchor it on my own
  initiative for a readability nit that is nobody's finding.** If a future prover files it, the shape the
  builder named (a separate sentinel, or a `%s` the act supplies) comes bundled with the re-anchor. The
  builder was right that this is not worth a rot.
- **HOLE 2 (`P17` P2 fixed, and nothing grades it in either direction) — DEFERRED; `§8.10` stays open, as
  intended.** The builder fixed the sentence (product prose, its pen) and I agree it was false. The unit
  *refuses to grade prose* (`§7.5`, refused green #8) — a prose-grep gate here would be `docs/04`'s import-check
  failure wearing a regex, and I will not add one. So a later revert of the sentence goes ungraded: that is
  `§8.10`'s own complaint arriving on the fixed side, and it is the correct cost of not grading prose, not a
  gap I should paper over. **`§8.10` remains open and this acceptance does not close it.**
- **HOLE 3 (the zero-byte / truncated-store state is a product property no arm holds) — REAL, and RECORDED AS
  OWED; I deliberately did NOT author an arm this pass.** This is the strongest hole and I want the reasoning
  on the record. The builder's guard refuses five states (absent, stat-error, directory, non-regular,
  **empty**); `G-PRF-e`'s two cells both *remove* the file, so they only exercise the ABSENT state. A builder
  who implemented `P1` as a **bare `os.Stat` existence check** would pass `G-PRF-e` (absent refused) and still
  ship the defect for a zero-byte file — SQLite opens a zero-length file as a valid empty database, so `Open`
  writes a whole schema into it and the act adjudicates its own handiwork again. That is `docs/04`'s
  import-check failure exactly: *green over a regression*. **So it is gateable and it should be gated.**
  - **But I must not author it this pass.** `§3` let me read the implementation for the mutant, so I have now
    seen the builder's five-case `switch`. Any arm I write for the empty-file state would be *shaped by that
    switch* — I would be gating precisely the cases the builder happened to write, which is the `§4` disease
    ("Reading it at §4 is the whole disease"). The honest instrument is authored gate-first by someone who has
    not read the switch.
  - **And it is arguably beyond this finding.** `24REC-P17`'s filed `P4` names exactly two cells — *"the path
    that never existed and the store removed after the box served it"* — and neither is the empty-file state.
    The empty-file defect is the same law one point over on the present/absent axis, which is a good argument
    for a **fresh prover-filed finding**, not for the reviewer quietly widening a frozen unit around code it
    just read.
  - **Precise owed spec (for whoever gates it, gate-first):** seed a box, serve N canaries, TRUNCATE the store
    file to zero bytes (an availability failure, `RULING-H1-SCOPE` (b), no adversary), run the printed act line
    exactly, assert it exits **non-zero**, mints **nothing** larger, and the canaries survive; the certifying
    mutant deletes the `case info.Size() == 0` branch of `storeFileMustAlreadyExist`. My `G-PRF-e` mutant
    deletes the *whole* call and so does not stand in for that narrower one.
- **HOLE 4 (TOCTOU between `stat` and `Open`) — DEFERRED, agreeing.** Closing it needs an opener without
  `O_CREAT` — a second place the store's construction lives, which this project punishes, and `Open` may not
  change. The window needs an actor unlinking during a recovery invocation: outside `RULING-H1-SCOPE` (b) (no
  adversary). Correctly recorded rather than papered over.
- **HOLE 5 (a non-empty file that is not a database falls through to `Open`'s engine-stripped generic refusal)
  — NOTED, out of scope.** The prover's CLEARED list says the refusal holds, so nothing is wrong; the
  asymmetry (that operator gets *less* than the mistyped-path operator) is the seam's cost surfacing at a
  recovery surface, not a defect. Unowned, and I do not manufacture an arm for a cosmetic asymmetry.
- **HOLE 6 (four older holes) — ACKNOWLEDGED as the standing REVIEWER queue.** `§8.7`/`G-RTR-b`
  (`rtrRestoreTheRecord`) is ranked first for the next reviewer pass; then `24PROV-P6` (gate-first);
  `§8.6`'s KEYED arm (five rounds old); `§8.4`'s box-configuration axis. None is this pass's owed work — this
  pass was the acceptance the builder's commit triggered.

## What the builder was right about (honoured plainly)

- **The mutant needs no `_ =` companion.** `§4` of its report predicted that deleting the call leaves
  `storeFileMustAlreadyExist` as an unused *package-level function* (Go compiles it) with `os`/`io/fs` still
  live inside it, so the gate reds on the ACT, not the BUILD. **Verified — the mutated tree compiled and the
  arm red for the right reason.** This arc has been bitten by the variable-only-use trap before; the builder
  saw it did not apply here.
- **Leaving the guard in one named function called from one place** made the owed mutant a single unambiguous
  anchor. That was a deliberate, load-bearing courtesy to the acceptance and it worked exactly as intended.
- **`grep -rl record_repair.go gates/*/mutants/*.sh` before the first edit**, and putting the guard *above*
  the four frozen mutant anchors in that file (`UPDATE record_anchor …`, `SELECT tail_hash, mac …`, the two
  MAC/tail checks), so nothing rotted. The `--apply-all` confirms it: the four older `record_repair.go`
  mutants (a×2, b — wait, a's live in this file) all still RED, GREEN-before.
- **`services/knowledge`'s package suite is RED at HEAD and it is not the builder's.** The three failures
  (`TestP43Class_…`, `TestP43_…`, `TestP48Domain_…`) match `REVIEW-r96` §5 row 7 and my own record; the
  builder re-established them in a fresh worktree at `HEAD~1` rather than quoting the row, which is the right
  standard. I did **not** re-run the 60s worktree check this pass — it is a pre-existing baseline, not part of
  the acceptance mutant pass, and its row still waits on a `Status` only Dave sets.

## My own errors / notes

- I had to correct my own first reading of `§4.3`: I took *"no mutant, structural"* as a permanent property of
  the arm before recognising it was a statement about the RED authoring state. The builder's `§3`/`§4` and my
  own memory pointer (*"when P1 lands, G-PRF-e's mutant becomes writable and is OWED"*) both said so; the
  contract's own text did not, which is why I annotated it.
- I was briefly tempted to author the zero-byte arm (HOLE 3) this pass and stopped when I noticed I had
  already read the switch it would be gating. Recording that the discipline caught it, not my foresight.

## State at end

- `gates/record-fault-performable-act`: **DONE** — `G-PRF-a`…`G-PRF-e` green, six mutants 6/6 RED,
  `G-PRF-d` correctly mutant-less (fixture property, `r95`). `24REC-P17`'s filed gateable property (`P4`) is
  accepted with a bite.
- `24REC-P17` `OPEN-FINDINGS` row is Dave's to set `Status`. Reported here: the gate is green and its mutant
  reds; `P1` (existence guard) and `P2` (verdict-about-a-file sentence) are built; `P3` (no refusal mints its
  subject) holds by placement (no refusal reaches `Open`); HOLE 3 leaves the empty-file point on the axis
  ungraded, recorded above.
- Next REVIEWER work (queue): `§8.7`/`G-RTR-b` (`rtrRestoreTheRecord`, ranked first) → `24PROV-P6` (gate-first)
  → `§8.6` KEYED arm → `24ZERO-P4`.
