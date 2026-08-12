# CONTRACT — `gates/record-fault-partial-schema` (`G-PSC`)

**Frozen by REVIEWER at the pass that gated `OPEN-FINDINGS` `24REC-P19` (round after r99). Owner: REVIEWER.
The builder never edits `gates/`.** This gate is RED at authoring — that is the finding, and it is the
builder's specification.

**Uncontaminated authoring (r97's law).** `24REC-P19` is a defect inside the `24REC-P18` guard. r99 read that
guard at P18's acceptance and is disqualified from gating this next-state hole. This unit was authored by a
reviewer who did **not** read `storeFileMustAlreadyExist` / `storeFileMustAlreadyCarryTheRecordSchema` or any
of the guard's internals; the fixture is built from the file's runtime schema and the gate observes only the
act's exit status and the file system.

## §1 THE PROPERTY

`docs/00` §3 (*"the system reports its own truth"*), the same authority as `24REC-P17`/`G-PRF-e` and
`24REC-P18`/`G-MST`. The recovery act `-repair-record-anchor` (`docs/02` L5.6's Repair button names it as the
intended caller) must **adjudicate a record store that already exists**, never create the store it then reports
as attesting.

> **A TABLE NAMED `record` IS NOT THE RECORD SCHEMA.** If the file the act names carries a table named `record`
> but not the rest of the store — no `record_anchor`, no append-only triggers, no corpus tables — the act must
> refuse **non-zero** and mint nothing, never answer *"nothing to do — the record attests … RESTART it"* over a
> store whose rest it created.

This is `24REC-P17`/`P18`'s defect **one further state over on the same axis** (*does the named file already
carry the record STORE*): `G-PRF-e` moved that axis between ABSENT and PRESENT; `G-MST`
(`storeFileMustAlreadyCarryTheRecordSchema`, the P18 fix) refuses a valid file that carries **no** `record`
table, checking `SELECT name FROM sqlite_master WHERE type='table' AND name='record'`. That check is a proxy
for the predicate its own comment names — *"Open would not have to CREATE anything to adjudicate this file"* —
and the proxy has a **third gap**: a file carrying the `record` table and **none of the rest** passes
`name='record'`, yet `Open`→`migrate` still runs `CREATE TABLE IF NOT EXISTS record_anchor …` and mints the
whole rest of the store. `record` is the FIRST object `migrate` emits, so an interrupted first provision lands
exactly here (RULING-H1-SCOPE-2026-08-10 (b) — no adversary, no key, no live box).

## §2 SIGNATURES THIS GATE BINDS (public surface only — NOT the guard)

- `cmd/scd` CLI flag `-repair-record-anchor <path>` — the act line the box prints composes
  `<absExe> -repair-record-anchor <absStorePath>` and carries **nothing but the store** (`recordRepairActLine`).
  The gate runs exactly that. A wrong flag fails the POSITIVE CONTROL INCONCLUSIVE.
- `knowledge.Open(path) (*knowledge.Store, error)` · `(*Store).Append(ctx, envelope.Envelope) error` ·
  `(*Store).VerifyRecord(ctx) error` · `(*Store).Close() error` — the product's own writer, used ONLY to (a)
  seed the positive control's real store and (b) read back the EXACT `record` DDL `migrate` emitted, so the
  fixture never hardcodes the schema.
- `envelope.New(id, time.Time, envelope.Kind, envelope.Class, envelope.Producer, []byte) (Envelope, error)`.

⚠️ **The gate does NOT bind, name, or read the guard, its table-name check, or any of its internals.** It
observes the EFFECT — the act's exit status and the file's schema — so it cannot be shaped by, and cannot rot
with, the guard's implementation.

## §3 WHAT THE EXAM MAY DO (and the one rule it obeys)

The sibling units' law holds here: the exam may perform an act only if the product provides a means, and it
supplies the act **nothing but a path**. Every write this package performs is either the product's own writer
(seeding a real store, and opening a throwaway store to read its `record` DDL) or the manufacture of a
**partial-schema subject** — a fresh file into which only the product's own `record` DDL is replayed, leaving
the real, empty `record` table and nothing else. Handing the act such a file supplies no value, no argument,
and no capability.

## §4 THE MUTANT OBLIGATION

**No mutant is owed at authoring.** The `record`-present-rest-absent state has no code branch to mutate — the
missing widening of the check does not exist to be deleted (`REVIEW-r67`: a mutant for a NEGATIVE property must
ADD code). This is exactly `G-MST`'s position at r98 and `G-PRF-e`'s at r96.

**One mutant IS owed at ACCEPTANCE**, once the builder's schema-completeness guard branch exists: narrow the
new branch back to the P18 check (*a table named `record` exists* / `name='record'`), and
`TestGPSC_ATableNamedRecordIsNotTheRecordSchema` must go RED. `24REC-P19`'s own FIX SHAPE names it (*re-narrow
the check to today's "a table named record exists"*). Anchor it on the new branch, not on a sentence, and NOT
on a hand-list of table names — the finding's law is that an enumerated table list is the same proxy one table
on; the branch the builder ships should ask the CLASS (did `Open`/`migrate` have to create any object?), and
the mutant re-narrows that to the single name.

## §5 BOTH HALVES

- **Positive control** — the SAME binary's SAME flag over a REAL faulted store (its third state: the anchor's
  count cell unreadable; FULL schema present) must exit 0 and repair, WITHOUT losing the `record_anchor` table
  it already had. This makes the finding cell a differential (the act is not merely refusing everything) and
  guards the one hardcoded string, the flag spelling.
- **Finding cell** — a valid, non-zero SQLite file carrying the `record` table and none of the rest. The act
  must exit non-zero AND leave `record_anchor` absent. Anti-vacuity is checked before the act: the file is
  there, is non-zero, is a valid database, DOES carry `record`, and does NOT carry `record_anchor` (else it is
  the zero-byte / garbage / fully-tableless / already-a-store case, not this one).

## §6 WHAT THIS ARM DELIBERATELY DOES NOT GRADE

- The **zero-byte** state — the P17 builder's HOLE 3, an EXISTING `size==0` branch gradeable by deleting it.
- The **fully-tableless** state — `24REC-P18` / `G-MST`, whose `ErrNoRows` (`name='record'` absent) branch
  refuses the `record`-absent COMPLEMENT of this subject. This arm is that subject's complement one point over.
- The **sentence** (`24REC-P17` P2 / the record-fault prose) — `docs/00` §5's question, not the exam's. This
  arm grades the exit status and the file system only.

## §7 DISTINCTNESS (measured, so the arm is not read as re-litigating a frozen unit)

`≠ G-PRF-e` (ABSENT — the file is present, non-zero, valid). `≠ G-MST` (its subject has NO `record` table and
is refused; this subject HAS `record` and is waved through). `≠ HOLE 3` (zero-byte — this is `size>0`, a full
`record` DDL). The finding measured the blast bounded: `migrate` writes tables, never anchor ROWS, so a
guard-passing file with `record` ROWS but no anchor DECLINES exit 1 — this hole launders only cold / incomplete
stores, never LOST attested rows (MED, not HIGH).
