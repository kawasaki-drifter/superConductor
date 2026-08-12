# PROVER PASS 128 — out-of-loop falsifier

**HEAD audited:** `4dbcfde2` (`24REC-P18: the repair guard also refuses a valid-but-tableless store`).
**Delta since last prover pass (127 @ `8dd859bd`):** reviewer `r98` (`3650ff46`, gated `24REC-P18` as the new
unit `gates/record-fault-mintable-subject` / `G-MST`) + builder `4dbcfde2` (built the fix:
`storeFileMustAlreadyCarryTheRecordSchema`). This pass audits that fix — the discharge of *my own* pass-127
finding.

**Toolchain:** go1.26.4 darwin/arm64, macOS 26.5.1, `/usr/bin/sqlite3` for fixture manufacture. Throwaway
clone `/tmp/p128`, shipped binary built with **no `-tags gate`**, run from a neutral CWD exactly as
`recordRepairActLine` composes it. **ALL VERDICTS RUN, NOT READ.** Probes torn down; the live tree carries only
this file, the OPEN-FINDINGS row and the AUDIT-LOG line.

**1 FINDING: `24REC-P19` (MED, REVIEWER — gate first).** The `24REC-P17`/`P18` defect surviving *P18's own
fix* one further state over on the same axis.

---

## 1. The finding — `24REC-P19`: a table named `record` is not the record SCHEMA

### Where
- `services/knowledge/record_repair.go:128` → `storeFileMustAlreadyCarryTheRecordSchema` (`:347`), the P18
  guard: it opens `mode=rw` and asks `SELECT name FROM sqlite_master WHERE type='table' AND name='record'`.
  ErrNoRows → refuse; a row → **pass**.
- `record_repair.go:132` `Open(storePath)` → `store.go:152` `migrate()` runs the full schema as
  `CREATE TABLE IF NOT EXISTS record …; … record_anchor …; record_keyed …; corpus_chunk …;` + the two
  append-only triggers + `record_time` index + the FTS tables.
- `record_repair.go:148` `if s.VerifyRecord(ctx) == nil { … "nothing to do … RESTART it"; return nil }` →
  `cmd/scd` renders that as a log line and **exits 0**.

### The property claimed
The guard's own doc-comment states the predicate twice, in these words:

- `:127` — *"The real predicate is 'Open would not have to CREATE anything here', and only the file's own
  schema answers it."*
- `:325` — *"THE PREDICATE IS 'Open WOULD NOT HAVE TO CREATE ANYTHING TO ADJUDICATE THIS FILE'."*
- `:316` — *"the size==0 branch above refuses one way a file can lack that schema, and this refuses the
  other."*

That last sentence is the tell: it frames "lacks the record schema" as a **binary** — either size==0, or no
`record` table — and closes both. But there is a **third** way a file can be one Open must CREATE into: the
file carries the table named `record` and **none of the rest of the store schema** (`record_anchor`,
`record_keyed`, the triggers, the corpus tables). The check implemented (`a table named 'record' exists`) is a
**proxy** for the predicate stated (`Open creates nothing`), and the proxy admits that third state.

### The effect measured
Manufactured `s1.db` = a valid SQLite file carrying **only** the exact product `record` DDL, empty (a partial
init one `CREATE` statement past P18's fixture — `record` is the *first* table `migrate` emits, `store.go:270`,
so an interrupted first provision lands here; RULING-H1-SCOPE-2026-08-10 (b), no adversary):

```
=== s1.db BEFORE the act ===
size = 12288 bytes
table record
table sqlite_sequence          # auto, from AUTOINCREMENT

=== scd -repair-record-anchor /tmp/p128/probe/s1.db   (neutral CWD) ===
scd: record repair: nothing to do — the record in the store file at "…/s1.db" attests as it stands,
     and this act has written nothing to it. … RESTART it and read the surface again.
EXIT=0

=== s1.db AFTER the act — what Open→migrate MINTED ===
table corpus_chunk            table corpus_fts_docsize      table record
table corpus_chunk_source     table corpus_fts_idx          table record_anchor
table corpus_fts              trigger record_no_delete      table record_keyed
table corpus_fts_config       trigger record_no_update      index  record_time
table corpus_fts_data         …
```

Six tables, two triggers and an index that were **not there** before the act ran were minted *by the act's own
`Open`*, and the act then reported *"nothing to do — attests as it stands … RESTART it"*, **exit 0**. The
guard's stated predicate — *"Open would not have to CREATE anything to adjudicate this file"* — is measured
**false**: Open created the entire store bar the one empty table that was already there. This is verbatim the
`24REC-P17` law (*"AN ACT THAT CAN CREATE THE ARTEFACT IT ADJUDICATES CANNOT REPORT ON IT"*) and the exact
failure surface P17 and P18 both exist to close, reproduced through a file the P18 guard **passes**.

### Why the gate and its mutant miss it
- `gates/record-fault-mintable-subject`'s finding cell (`mstMakeTablelessStore`, `harness_test.go:160`)
  manufactures a **fully tableless** file (`CREATE __init_marker__; DROP __init_marker__;`) and even asserts
  `!mstHasRecordTable` as an anti-vacuity guard (`:190`). So the fixture's subject is, by construction, the
  *complement* of `s1.db`: it has no `record` table, and the guard's `ErrNoRows` branch refuses it. **No arm
  varies the axis "the file has the `record` table but not the rest of the store."**
- The certifying mutant P18 owes at acceptance (re-introduce the size-only check) reds on the fully-tableless
  cell — it says nothing about a file that already carries `record`.
- Pass-97's law applies again: the third state has **no code branch to mutate** — the fix would have to *widen*
  the schema check, so a mutant would have to ADD the missing coverage, not delete an existing line.

### Reachability / blast radius
- **Reachable, non-adversarial.** `record` is the first object `migrate` emits (`store.go:270`) and the schema
  string carries no `BEGIN/COMMIT`, so each `CREATE` autocommits individually; an interrupted first provision
  (power loss, killed process — the same RULING-H1-SCOPE (b) partial-init class P18 was *accepted* over) that
  completes exactly one statement leaves `s1.db`. It is at least as reachable as P18's premise — arguably more,
  since it needs *one more* statement to have landed, not zero.
- **Operator-facing harm = P17's, exactly.** P17's guard was built against a *mistyped path* landing on a
  stray file (`storeFileMustAlreadyExist`'s doc: *"a single mistyped character … arrive here"*). This hole
  reopens that for the subclass of stray files that carry a table named `record` (an old partial store, a
  backup fragment, any unrelated SQLite DB with such a table): the act mints a full store there and answers
  *"attests … RESTART it"* exit 0, at the one recovery surface `docs/00 §3` says the operator cannot check,
  with `CONTRACT.md §5` freezing exit-0 = DONE and the L5.6 Repair button as the intended caller. The operator
  is told their lost mission is fine while looking at a file that was never it.
- **Blast is BOUNDED, and I measured the bound (a CLEARED sub-probe below):** the false-attest is confined to
  the **0-row cold-shaped** state. `migrate` writes tables only — never an anchor row (the genesis anchor is
  written by `ensureKeyedGenesis` on `InstallAnchorKey`, or by the first `Append`, neither of which runs during
  `Open`). So a guard-passing file with `record` **rows** but no matching anchor cannot read as `attests`
  (`verifyRecord` returns *"rows present but the anchor is missing"*), and the act refuses it. This hole cannot
  launder N **lost attested rows** into an "attests"; its harm is the false reassurance + spurious mint over a
  cold/incomplete store, not silent row loss. Graded **MED** for that reason — the same grade and the same
  reasoning P18 carried.

### The shape of the fix (a property for the reviewer to gate, NOT code)
The guard's predicate is the one its own comment already names and does not implement: **"Open would not have
to CREATE *anything* to adjudicate this file"** — i.e. the file must already carry the *complete* store schema
`migrate` would otherwise mint (at minimum `record_anchor`, the two append-only triggers, `record_keyed`, and
the corpus tables), not merely a table named `record`. Equivalently and more robustly: the act should detect
that `Open`'s `migrate` **created any object** and refuse/abort rather than adjudicate — a check stated by the
class (*did migrate mint?*) rather than by an enumerated list of table names, which is `walkChainFrom`'s own
*"a fix at one site is a hypothesis about a class"* discipline (`record_chain.go`). A hand-list of "also check
`record_anchor` exists" would be the same proxy one table further along and would fall the day migrate learns a
new object.

**Gate arm (property, for a reviewer who has not read this probe to author):** hand the act a valid, non-zero
SQLite file that carries an empty `record` table and **nothing else**; require a **non-zero exit** AND that the
act **minted nothing** (the file's `sqlite_master` is unchanged after — still just `record` + `sqlite_sequence`,
no `record_anchor`, no triggers, no corpus tables). **Certifying mutant:** narrow the schema check back to
"a table named `record` exists" (i.e. today's shipped check) — the arm must red, because that check passes the
subject.

### Distinctness (checked, not assumed)
- **≠ `24REC-P17`** (size==0 / absent): `s1.db` is 12288 bytes and present; P17's `case info.Size()==0` and
  `ErrNotExist` branches do not fire.
- **≠ `24REC-P18`** (non-zero, **no** `record` table): the P18 guard's `ErrNoRows` branch refuses P18's
  subject; `s1.db` has a `record` table, so the guard's *success* branch admits it. It is precisely the
  complement of P18's fixture on the one axis P18's own comment framed as binary.
- **≠ the queued zero-byte/truncated "HOLE 3":** that is `size==0`, which the shipped `storeFileMustAlreadyExist`
  `case info.Size()==0` branch (`record_repair.go:303`) already refuses (verified: absent and rows-present
  states both fall safe, below). `24REC-P19` is a non-zero file with a partial schema — an UNHANDLED state, not
  a re-grade of an existing guard.

---

## 2. Tripwires (§3) this pass

- **Record append-only — GREEN, RUN.** Direct `UPDATE record SET id=… WHERE seq=1` and `DELETE FROM record
  WHERE seq=1` on a real product-written store both refused at the storage layer
  (`Error: stepping, record is append-only (docs/02 L2.2) (19)`), rows intact (`S2-CANARY-0..2` all present).
- **Seal fails closed** — unreachable-by-prover this pass (no sealed-store fixture built). Last genuinely
  proven by execution: prover 98 (`gates/seal-generation` 5/5, three-boot differential).
- **Provenance never launders** — not re-run; the live over-grounding breach is already the OPEN row
  `24GROUND-P4` (measured live at prover 127). No new probe this pass.
- **Record deletion/edit** — covered by the append-only run above.
- **No unauthenticated loopback file read** — unreachable-by-prover this pass (no running server booted). Last
  template: `24SEC-1` traversal.

## 3. CLEARED (probes that did NOT break — recorded so the next pass need not re-run them blind)

- **C1 — rows-present-no-anchor is refused (the blast bound).** A real product-written store (3 canaries,
  pre-verified attesting) with `record_anchor` **dropped** (anchor-table bit rot), run through the act:
  **DECLINED, exit 1** — *"this store has NO anchor row at all … the wiped-reads-as-cold case the anchor
  exists to defeat (24REC-P2)"* — and all three canaries survive untouched. So `24REC-P19` cannot launder lost
  attested rows; it is confined to the 0-row cold path.
- **C2 — P18's own fix holds on its subject.** A fully-tableless non-zero file is refused (the P18 guard's
  `ErrNoRows` branch), consistent with `gates/record-fault-mintable-subject` GREEN.
- **C3 — append-only triggers on the minted store hold** (T4, above).

## 4. Probe classes run this pass

Partial-schema / interrupted-init state manufacture (the P18 axis, one point further on present/absent);
act-mints-its-own-subject re-measurement on the shipped binary; blast-bounding (does the hole reach *lost
attested rows*, or only cold states); guard-predicate-vs-implementation differential (comment's stated
predicate measured against the shipped check); append-only tripwire by direct DML. **Not run:** live-server
loopback probes, sealed-store fixtures, provenance-launder (already an open row).
