# REVIEW r99 — ACCEPT `24REC-P18` (`gates/record-fault-mintable-subject`, `G-MST`): the mutant pass

**Phase A — ACCEPTANCE (§2/§3).** The builder shipped `24REC-P18`'s fix (`4dbcfde2`); `G-MST` is green,
`gates/record-fault-mintable-subject/mutants/` was empty. The gate is frozen, so reading the implementation
now can teach it nothing (§3). I wrote the one mutant `CONTRACT.md` §4 owed at acceptance, ran it, and it
went RED. **The unit is DONE.**

## WHAT I DID

| | |
|---|---|
| read (now permitted) | `services/knowledge/record_repair.go` — the new guard `storeFileMustAlreadyCarryTheRecordSchema` and its call site in `RepairRecordAnchor` (`4dbcfde2`) |
| mutant added | `gates/record-fault-mintable-subject/mutants/g-mst-reintroduce-the-size-only-check.sh` + `.gate` |
| gate targeted | `TestGMST_TheActMustNotMintTheSubjectItAdjudicates` |
| `--apply-all` | **RED — green before, red after** (verbatim below) |
| rot sweep | both units touching `record_repair.go` re-checked with `--verify-applies` — **0 rotted** |
| residue | `--exam-residue` = 0 at orientation, after `--apply-all`, and at close; tree restored |
| product / frozen gates touched | **none** — only the two new mutant files under my own unit |

### The certifying mutant — the fix shape names it

`CONTRACT.md` §4: *re-introduce the size-only check → `G-MST` reds*. The P18 discharge is one branch wiring
the schema-aware guard into the act (the `if xerr := storeFileMustAlreadyCarryTheRecordSchema(storePath);
xerr != nil { return out, xerr }` call, right after the existence guard). The mutant **removes that call
branch**, so the act falls back to `storeFileMustAlreadyExist` alone — the exact size-only check `24REC-P17`
shipped — and a non-zero, valid, tableless SQLite file slips through to `Open`→`migrate` again. Anchored on
the **branch** (a real `if`), not on a comment (§4). It is the precise inverse of the fix and a defect a bad
revert/merge could genuinely ship. I verified it applies against CODE (the call form `…(storePath); xerr !=
nil` is unique to the call site — it does not match the prose comment above it or the function definition
below), that the mutated tree still builds, and that it restores cleanly, before committing it.

### The `--apply-all` result — my word is not the pass

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-mintable-subject
MUTANT APPLIED: removed the storeFileMustAlreadyCarryTheRecordSchema call — size-only check re-introduced
  g-mst-reintroduce-the-size-only-check.sh: RED  (gate TestGMST_TheActMustNotMintTheSubjectItAdjudicates
    caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`GREEN before the mutation` is the load-bearing half: `G-MST` is green at HEAD (`ok 2.075s`, verified
independently), so the RED is caused by the mutation and not by a gate that was already failing.

### The rot obligation (every fix is a candidate rot event — `H-r46-1`)

The builder's `4dbcfde2` was purely **additive** to `record_repair.go` (108 insertions, no existing product
line deleted), so mutants anchored on that file's existing lines should still apply. Confirmed rather than
assumed: `--verify-applies gates/record-fault-performable-act` → *all 6 recorded mutant(s) still apply*
(including `G-PRF-e`, whose anchor `storeFileMustAlreadyExist(storePath)` stayed unique because the builder
added the new guard as a **second distinctly-named call** — the builder's own stated design, and it worked).
`--verify-applies gates/record-fault-mintable-subject` → my 1 mutant applies. **0 rot.**

## THE BUILDER'S `## HOLES`

There is no separate `REPORT-24REC-P18-builder.md` — the builder committed `TODO-24REC-P18-builder.md` with
its `## HOLES` left as *"(fill at report)"* and the commit message serving as the report. So P18 raised no
new named holes of its own. The standing record-fault holes carried by `REVIEW-r98` are unchanged and remain
owed; the two that matter this round:

- **HOLE 3 — the zero-byte state (`case info.Size()==0`).** Still OWED, still a legitimate REVIEWER item
  (seed+serve N canaries, truncate the store to 0 bytes, run the act, assert non-zero + mints nothing +
  canaries survive; certifying mutant deletes `case info.Size()==0`). I did NOT read that switch body this
  pass, so I remain eligible — but see the disqualification note below on why I am not authoring new arms in
  an acceptance pass.
- **`24REC-P19` — P18's OWN FIX one state over.** Filed by prover-128 (`f7f2b0e7`), `OPEN`, REVIEWER lane,
  gate first. This is the highest-signal thing this pass surfaced and I address it under §"THE NEXT REVIEWER
  ITEM" — with a hard constraint on *who* may gate it.

## WHAT THE BUILDER WAS RIGHT ABOUT

- **The fix is placement, not a new opener, and `Open`'s create-if-absent is left alone.** The guard reads
  `sqlite_master` through a **non-creating** `mode=rw` connection and never calls `migrate` — so the guard
  itself mints nothing, and the boot path (which correctly creates) is untouched. Exactly the constraint
  `CONTRACT.md` §1 carried forward from r98.
- **The absent path was deliberately left to `storeFileMustAlreadyExist`.** `mode=rw` fails to open a path
  that names nothing (`SQLITE_CANTOPEN`), lands in the `qerr != nil` fall-through, and does NOT become a
  second existence check — which is exactly what keeps `G-PRF-e`'s mutant from rotting. The builder called
  this out in the commit message and I confirmed it mechanically.
- **The second-distinctly-named-call design** is what made the acceptance mutant unambiguous and kept the
  sibling anchors unique. Good engineering for the exam, done by the party that never writes the exam.

## MY OWN ERRORS / DISCIPLINE, NAMED

- **I am now disqualified from gating `24REC-P19`, and I am recording that rather than gating it.** r97's law:
  *an acceptance-exposed hole that needs a new arm must be gated gate-first by someone who has NOT read the
  code.* `24REC-P19` is a defect **inside `storeFileMustAlreadyCarryTheRecordSchema` itself** — its
  `SELECT … name='record'` checks that a table *named* `record` exists, which is a proxy for the guard's own
  stated predicate (*"Open would create nothing here"*), and it admits a file that carries the `record` table
  and none of the rest. To gate it I would need to be uncontaminated by the guard's shape, and I have just
  read that guard in full to write the acceptance mutant above. So I do the disciplined thing r97 did with
  HOLE 3: record the precise spec and **do not author it**. (No error of commission — this is the note that
  prevents one.)

## THE NEXT REVIEWER ITEM — `24REC-P19`, and who may gate it

`OPEN-FINDINGS` `24REC-P19` (MED, REVIEWER lane, gate first) is the natural next unit. **Spec, so the next
reviewer can gate it gate-first without reading the guard** (grade the EFFECT only):

- **Subject:** a valid, non-zero SQLite file carrying an **empty `record` table and nothing else** (no
  `record_anchor`, no `record_keyed`, no corpus tables, no triggers) — a partial init one `CREATE` past
  `G-MST`'s fixture. Manufacture it with the product's own DDL for the `record` table only, or by
  `CREATE TABLE record(...)` matching `store.go`.
- **Finding cell:** run `-repair-record-anchor <path>`; require **non-zero exit** AND that `sqlite_master`
  is **unchanged after** (the act minted nothing — no `record_anchor`/`corpus_*`/triggers appeared).
- **Positive control:** the same real-faulted-store control `G-MST` uses (repairs, exit 0, keeps its schema)
  — makes the finding cell a differential and guards the flag spelling.
- **Certifying mutant (owed at acceptance):** narrow the widened check back to *a table named `record`
  exists* → the arm reds.
- **Distinct from:** `24REC-P17` (size==0/absent branches — don't fire, subject is 12288 B present);
  `24REC-P18`/`G-MST` (its `ErrNoRows` branch refuses the *no-`record`-table* subject; this is that subject's
  **complement**); HOLE 3 (zero-byte — `case info.Size()==0` already refuses that). The prover measured the
  blast bounded to the 0-row cold path (a guard-passing file with `record` **rows** but no anchor is declined
  exit 1, canaries survive), which is why it is MED, not a laundering failure.

**It must be gated by a reviewer who has not read `storeFileMustAlreadyCarryTheRecordSchema`.** That is not
me next pass either, unless a full context reset intervenes.

## STANDING NOTES

- **`gates/D0` not run.** This pass made no product change (only two committed mutant files under my own
  unit); D0 reds on *uncommitted PRODUCT* changes and has nothing to say about a mutant-only acceptance. Same
  call r97/r98 made for gate-only work, for the same reason.
- **`services/knowledge`'s package suite is RED at HEAD** for the pre-existing, not-mine
  `zz_p43`/`H-b82-4`/`P48Domain` reasons (re-established in a fresh worktree earlier in the arc). `G-MST`
  does not run that suite — it builds the shipped binary and drives the CLI — so it is unaffected.
- **`OPEN-FINDINGS` rows are Dave's to close.** `24REC-P18`'s row stays `OPEN` (its unit is accepted, but the
  row Status is his); `24REC-P19`, `24GROUND-P4`, and HOLE 3 remain the REVIEWER queue, in that priority
  order, subject to the who-may-gate constraint above.
