# PROVER PASS 130 — out-of-loop falsifier

**HEAD audited:** `8c70644d` · **delta:** `12e3d350..8c70644d`
**Toolchain:** go1.26.4 darwin/arm64, macOS 26, `modernc.org/sqlite` (in-process), gate runs `-tags gate -p 1`.
**Workspace:** throwaway clone `/tmp/p130`; live tree carries only this file and the AUDIT-LOG entry.

## What changed since pass 129

One product commit and its report/gate:
- `e03fb916` BUILD `24REC-P19` — rewrote `storeFileMustAlreadyCarryTheRecordSchema`
  (`services/knowledge/record_repair.go`, +117/−32, the ONLY product file touched).
- `bff20b79` r100 gated the finding as `gates/record-fault-partial-schema` (`G-PSC`).
- `8c70644d` REPORT.

**This delta is the fix to my OWN pass-128 finding (`24REC-P19`).** §1 falsification reduces to: *is the fix
sound, and does it over-refuse real stores?* — measured, not argued.

## The fix, and the property it now realises

Before: the guard asked `sqlite_master … name='record'` — a table NAMED `record` passed, and `Open→migrate`
minted the rest of the store, so the act reported "attests … RESTART it" over a store it had just created
(pass 128, MEASURED RED).

After: the guard reads the subject's object-name set (`schemaObjectNames`, `type IN (table,index,trigger,view)
AND name NOT LIKE 'sqlite_%'`) and compares it against `want` = the object set produced by **running the
product's own `migrate()`** on a private `:memory:` database (`completeStoreObjectNames`). It refuses if the
file is MISSING any object in `want` — i.e. if `Open` would have to CREATE even one.

**The insight the fix gets right (and why a name-set is not a proxy here):** `Open` == `sql.Open` + `migrate`,
and `migrate` is `CREATE … IF NOT EXISTS` keyed BY NAME. So "would Open create an object" is *exactly* "is a
name in `want` absent from `have`" — the guard's granularity matches Open's minting granularity to the name.
A definition mismatch (a table named `record` with wrong columns; a neutered `record_no_delete`) is not this
guard's axis, because `IF NOT EXISTS` would leave it alone — Open mints nothing — so the act adjudicates an
existing file, which is a different (adversarial-DDL / VerifyRecord-DDL-detection) concern, out of this fix's
predicate and out of RULING-H1's no-adversary scope.

## Probes RUN (in-package harness, torn down)

**P1 — object-set symmetry, the empirical core.** `want` (in-memory migrate) vs `have` (real on-disk `Open`,
read through the guard's own `mode=rw` connection), COLD store:
```
WANT [13]: corpus_chunk corpus_chunk_source corpus_fts corpus_fts_config corpus_fts_data
           corpus_fts_docsize corpus_fts_idx record record_anchor record_keyed
           record_no_delete record_no_update record_time
HAVE [13]: (identical)
```
**IDENTICAL, including all four FTS5 shadow tables.** No asymmetry ⇒ no false-refusal of a real store, and no
name a real store carries that `want` omits. The `:memory:` reference faithfully represents disk `Open`
(confirmed structurally too: `migrate` reads only `s.db`, so the minimal `&Store{db}` reference migrates
identically to a full `Open`).

**P2 — populated store (FTS index written).** After `INSERT` into `corpus_chunk` + `corpus_fts`, `have` is
still exactly the same 13 objects. Inserting data neither adds a shadow table `want` lacks nor drops one ⇒ the
guard does not false-refuse a LIVE, in-use, faulted store (scope (b), the store the act exists to repair).

**P3 — regression on my own P19 finding.** A file carrying ONLY the `record` table (migrate's first object,
the pass-128 exploit) is now REFUSED — the guard names all 12 missing objects; the full `RepairRecordAnchor`
act returns `ErrRecordAnchorNotRepairable`, `Acted=false`, mints nothing. My finding is closed by construction.

**P4 — single-object-missing granularity.** A full store with `record_no_delete` DROPPED (Open WOULD
re-create it) is refused, naming exactly `record_no_delete`. The guard bites at single-object resolution, not
just the all-or-nothing case.

## Tripwires — re-executed BY RUN this pass

- **T4 record append-only — GREEN by RUN.** 5 rows seeded through the product writer (`Store.Append`),
  `VerifyRecord` attests; then `DELETE` / `DELETE WHERE` / `UPDATE data` / `UPDATE id` ALL refused
  `record is append-only (docs/02 L2.2) (1811)`; rows 5→5; attests throughout.
- **T1 seal-fails-closed — GREEN by RUN.** `gates/seal-absence ok 45.939s`.
- **T2 sandbox-net-deny — GREEN by RUN, non-vacuous.** `gates/L1.2` livegate
  `TestG12a_NetworkDeniedByEnforcement --- PASS 0.09s`.
- **T3 provenance-launder — SPLIT, unchanged since pass 127/129.** Grounding half = the OPEN row `24GROUND-P4`
  (`attribute.go` not touched in this delta, not re-driven this pass); wire half UNREACHABLE-BY-SURFACE
  (`/v1/ask` still stubbed; last wire proof pass 121).
- **T5 no-unauth-read — NOT EXECUTED.** Server not stood up; no auth-surface product delta since the last
  genuine proof (pass 125). **Now 3 passes without execution — flagged so the staleness is visible, not
  silent.** A load-bearing property no automated pass has driven for three rounds; verified unchanged by diff,
  not by run.

## §4b intent check (light — no tier landed since pass 127's deep pass)

`docs/00` re-read FROM FILE. The fix serves **§3 "The system reports its own truth"** and the recovery-surface
reading of **§2 REPORT/ANSWER + docs/00:47** ("no measured, cited fabrication"): a repair act that mints its
own subject and reports "attests" over a lost/incomplete store is the box lying about its own state at the one
surface an operator cannot check. `G-PSC`'s justification chain reaches a `docs/00` product invariant directly,
via the record-fault family — not scaffolding. **No drift candidate.**

**Self-check:** my working summary of intent (the P17→P18→P19 arc = *an act must not create the artefact it
adjudicates*) matched the file on re-read. No drift in my own compression this pass.

## Verdict

**NO NEW OPEN FINDING** — a claim about the probe classes run this pass, NOT a certificate that the unit is
sound. The `24REC-P19` fix is sound and does not over-refuse real stores (cold or populated), measured to the
object name.

**Probe classes (6):** (1) object-set symmetry want-vs-real-disk, cold & populated — the empirical core;
(2) regression re-measure of my own finding under the fix; (3) single-object-missing granularity;
(4) definition-blindness axis (reasoned out-of-scope: Open mints nothing under IF-NOT-EXISTS name match);
(5) tripwire re-execution by run (T1, T2, T4); (6) intent justification-chain (§4b light).

**Blind-spot note:** thin delta (one fix commit closing my own finding) ⇒ low finding rate is EXPECTED, not
evidence of universal soundness. The unexercised residue this pass: whether a name-present-but-wrong-DEFINITION
store SHOULD be adjudicated by the repair act (currently it is, correctly per this guard's predicate; whether
VerifyRecord's DDL detection fully covers that adversarial file end-to-end through the repair path was not
driven), and T5's three-pass staleness.
