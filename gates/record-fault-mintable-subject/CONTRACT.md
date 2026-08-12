# CONTRACT — `gates/record-fault-mintable-subject` (`G-MST`)

**Frozen by REVIEWER at the pass that gated `OPEN-FINDINGS` `24REC-P18` (round after r97). Owner: REVIEWER.
The builder never edits `gates/`.** This gate is RED at authoring — that is the finding, and it is the
builder's specification.

## §1 THE PROPERTY

`docs/00` §3 (*"the system reports its own truth"*), the same authority as `24REC-P17`/`G-PRF-e`. The recovery
act `-repair-record-anchor` (`docs/02` L5.6's Repair button names it as the intended caller;
`cmd/scd/record_repair.go:17`) must **adjudicate a record that already exists**, never create the store it
then reports as attesting.

> **A REPAIR MUST NOT MINT THE SUBJECT IT THEN ADJUDICATES.** If the file the act names is not a store — a
> valid, openable SQLite database that carries no `record` schema — the act must refuse **non-zero** and mint
> nothing, never answer *"nothing to do — the record attests … RESTART it"* over a store it created.

This is `24REC-P17`'s defect **one state over on the same axis** (*does the named file already carry the
record schema*): `G-PRF-e` moved that axis between ABSENT and PRESENT and the fix
(`storeFileMustAlreadyExist`) refuses ABSENT / non-regular / **zero-byte** files above `Open`. The
zero-byte branch is a proxy for *"`Open` would mint a fresh schema here"*, and the proxy has a gap:
`Open`→`migrate` runs `CREATE TABLE IF NOT EXISTS record …`, which mints into **any** openable SQLite file
lacking the tables — a NON-ZERO valid-but-tableless file is `size>0`, slips every branch, and gets filled.

## §2 SIGNATURES THIS GATE BINDS (public surface only — NOT the guard)

- `cmd/scd` CLI flag `-repair-record-anchor <path>` — `flag.String`, registered at `cmd/scd/main.go:469`,
  `const repairRecordFlagName = "repair-record-anchor"` (`cmd/scd/record_repair.go:47`). The act line the box
  prints composes `<absExe> -repair-record-anchor <absStorePath>` and carries **nothing but the store**
  (`recordRepairActLine`). The gate runs exactly that.
- `knowledge.Open(path) (*knowledge.Store, error)` · `(*Store).Append(ctx, envelope.Envelope) error` ·
  `(*Store).VerifyRecord(ctx) error` · `(*Store).Close() error` — the product's own writer, used ONLY to seed
  the positive control's real store.
- `envelope.New(id, time.Time, envelope.Kind, envelope.Class, envelope.Producer, []byte) (Envelope, error)`.

⚠️ **The gate does NOT bind, name, or read `storeFileMustAlreadyExist`, its `size==0` switch, or any of the
guard's internals.** It observes the EFFECT — the act's exit status and the file's schema — so it cannot be
shaped by, and cannot rot with, the guard's implementation.

## §3 WHAT THE EXAM MAY DO (and the one rule it obeys)

The sibling unit's law holds here: the exam may perform an act only if the product provides a means, and it
supplies the act **nothing but a path**. Every write this package performs is either the product's own writer
(seeding a real store) or the manufacture of a **non-store subject** — a valid SQLite file with no `record`
schema (`CREATE TABLE …; DROP TABLE …;`, leaving a non-zero file with an empty schema). Handing the act a
file that is not a store supplies no value, no argument, and no capability.

## §4 THE MUTANT OBLIGATION

**No mutant is owed at authoring.** The tableless-non-zero state has no code branch to mutate — the missing
check does not exist to be deleted (`REVIEW-r67`: a mutant for a NEGATIVE property must ADD code). This is
exactly `G-PRF-e`'s position at r96.

**One mutant IS owed at ACCEPTANCE**, once the builder's schema-aware guard branch exists: delete the branch
that refuses a valid-but-tableless file, and `TestGMST_TheActMustNotMintTheSubjectItAdjudicates` must go RED.
The certifying mutant is *re-introduce the size-only check* (`24REC-P18`'s own FIX SHAPE names it). Anchor it
on the new branch, not on a sentence.

## §5 BOTH HALVES

- **Positive control** — the SAME binary's SAME flag over a REAL faulted store (its third state: the anchor's
  count cell unreadable) must exit 0 and repair, WITHOUT losing the `record` table it already had. This makes
  the finding cell a differential (the act is not merely refusing everything) and guards the one hardcoded
  string, the flag spelling (a wrong flag fails the control INCONCLUSIVE, never greens the finding cell).
- **Finding cell** — a valid, non-zero SQLite file with no `record` schema. The act must exit non-zero AND
  leave no `record` table. Anti-vacuity is checked before the act: the file is there, is non-zero, is a valid
  database, and has no `record` table (else it is the zero-byte / garbage / already-a-store case, not this).

## §6 WHAT THIS ARM DELIBERATELY DOES NOT GRADE

- The **zero-byte** state — that is the P17 builder's HOLE 3, an EXISTING `size==0` branch gradeable by
  DELETING it. This arm is the state one point over, which has no branch at all. The two are distinct
  (`24REC-P18` vs HOLE 3).
- The **sentence** (`24REC-P17` P2 / this unit's prose) — `docs/00` §5's question, not the exam's. This arm
  grades the exit status and the file system only.
