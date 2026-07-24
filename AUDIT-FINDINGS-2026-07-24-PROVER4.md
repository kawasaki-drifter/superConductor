# PROVER pass 4 — out-of-loop falsifier @ HEAD c794fa6 (2026-07-24)

**Toolchain: Go 1.26.4 — verdicts RUN, not READ.** Working copy `/tmp/sc-prover4` (disposable), live tree
carries only this appended finding-record.

## Delta since last audited SHA (90ce5f9 → c794fa6)

Two commits, **zero new product units, gates, or mutants**:

- `ce5865c` — my own prover pass 3 (AUDIT-FINDINGS-2026-07-24-PROVER3.md + AUDIT-LOG.md, docs only).
- `c794fa6` — reviewer round 4: added `REVIEW-frontier-dry-ce5865c.md` only, a DRY re-verify that
  **correctly adds no gate and no mutant** (the frontier is DRY; the only remaining findings are
  unauthorable-by-reviewer 24L24-F3 or the operator fork 24REC-P1 DDL).

`git diff --name-only 90ce5f9..HEAD -- '*.go' | grep -v '^gates/'` → **empty**. No accepted unit to falsify
under §1. So this pass is the mandatory §3 tripwire sweep + §4b self-check, by execution.

## §3 tripwires — checked EVERY pass, by execution

Gate tree compiles: `go build -tags gate ./gates/...` → **exit 0**.

`just tripwire` → **exit 0**. Deterministic subset `ok`: STORE (0.29s), L2.2 (0.56s), L1.2 (0.78s).

| Tripwire | Gate | Status this pass | Teeth (mutant → tripwire exit 1) |
|---|---|---|---|
| no-unauthenticated-file-read | STORE/TestGStoreI_TraversalTagFailsClosed | **GREEN** | `gstorei-revert-traversal-guard` → exit 1 ✓ |
| record-append-only (EFFECT/DML) | L2.2/TestG22g_RecordRefusesRawDML | **GREEN (DML half)** | `g22g-drop-triggers` → exit 1 ✓ |
| record-append-only (surface proxy) | L2.2/TestG22a_RecordIsAppendOnly | GREEN | (proxy — regex, not load-bearing) |
| provenance-never-launders (computed) | L1.2/TestG12g_SandboxProvenanceIsComputedOnly | **GREEN** | `g12g-launder-measured` → exit 1 ✓ |
| sandbox-denies-network | L1.2/TestG12a (LIVE) | **unreachable-by-prover** | LIVE hardware — not runnable in this env |
| provenance-never-launders (tier swap) | L1.3/TestG13e (LIVE) | **unreachable-by-prover** | LIVE hardware — not runnable in this env |
| seal-fails-closed | L2.3 (UNBUILT — `gates/L2.3` ABSENT) | **unreachable-by-prover** | **NEVER genuinely proven, any pass** |

All three deterministic tripwires re-proven **with teeth** by execution this pass (each mutant reddens
`just tripwire` to exit 1, reverted clean). The three LIVE/unbuilt tripwires are printed
`unreachable-per-round` by the target — visible, not silent (the 24TRIP-P1 design).

**Standing staleness note (§3):** `seal-fails-closed` (L2.3) has been `unreachable-by-prover` for every pass
of this engagement and has **never been genuinely proven** — the gate does not exist (`gates/L2.3` absent, the
unit is UNBUILT). This is the load-bearing at-rest defence for BOTH the corpus and the append-only record
(docs/00 §3, lines 56-59). It is already in front of Dave as 24REC-P1 arm (b) and the L2.3 sequencing decision;
re-flagged here so its staleness stays visible, not to open a new row.

## 24REC-P1 DDL hole — re-measured, UNCHANGED / OPEN

Disposable probe (`zzz_prover_ddl_probe_test.go`, torn down; tree clean after): raw 2nd sqlite connection to
the store file — the "attacker with file write" store.go:78 models.

```
rows before attack: 1
DROP TRIGGER record_no_delete   SUCCEEDED
DROP TRIGGER record_no_update   SUCCEEDED
DELETE FROM record              SUCCEEDED, rows affected: 1
rows after DROP TRIGGER+DELETE: 0
DROP TABLE record               SUCCEEDED
rows after production reopen:   0   (Open's CREATE TABLE IF NOT EXISTS recreates empty)
RESULT: wiped==cold — a destroyed trail is indistinguishable from a fresh appliance
```

Identical to passes 1–3: SQLite triggers are DML-only, so `DROP TRIGGER`/`DROP TABLE` bypass the append-only
enforcement, and `Store.Open` silently recreates an empty record (the docs/00 §2/§3 never-fired-vs-working
failure at the record level). G2.2g never attempts DDL, so wiring it into the tripwire (90ce5f9) narrows the
DML half **without** closing the at-rest/DDL half. That half rests on the UNBUILT L2.3 seal. **Operator fork
still owed** — arm (a) tamper-evidence (seq-continuity) vs arm (b) correct-the-claim (at-rest = seal's job).
No change; not a new finding.

## §4b self-check — no prover self-drift

Re-read `docs/00-PRODUCT.md` from the file (not memory), first. My compressed working summary of the intent
matches the file: air-gapped NATSEC appliance; three verbs; model provenance→trust tier bound to weights not
name; grounding/citation structural; injection defence always on; provenance classes never launder; operational
access mode = content-refusal/redaction off and **nothing else**; crypto-shred SE seal, passive capture-response,
total scope one key sealing **BOTH** corpus + append-only record; bounded self-heal, no free-form shell;
never-fired visible. §3 lines 56-59 confirm the append-only record's at-rest integrity is the L2.3 seal's job —
the intent-anchored reading of 24REC-P1 arm (b). No self-drift to record. No new unit landed → no full §4b
intent trace owed this pass (last full trace: cf713b8; run on slower cadence per §4b).

## Ledger integrity

- A03 RED at **12** ledger entries (Validate, CanCiteAs, Names, NewSlotManager, NewTool, Rank, Screen,
  Spotlight, Unspotlight, NewShell, Load, NewManifest) — the intended governance-precedes-consumer ledger, no
  unexpected entry.
- Tracked tree **clean** after all probes torn down.

## Probe classes run this pass (§2 — the guard on the prover's own blind spot)

1. **Frontier delta analysis** — git diff since last audited SHA; confirmed no new gateable unit (DRY).
2. **Standing tripwire execution + teeth** — 3 deterministic tripwires, each mutant-reddened to exit 1.
3. **Raw-2nd-connection DDL attack** — DROP TRIGGER+DELETE, DROP TABLE, production reopen (24REC-P1 re-measure).
4. **§4b intent self-check** — docs/00 re-read from file vs compressed summary.
5. **Ledger integrity** — A03 count/entries, gate-tree compile, clean-tree.

Not run (env-limited): LIVE tripwires (sandbox-net, tier-swap, seal) — unreachable-by-prover, no LIVE hardware.

## Verdict

**No OPEN finding from the classes run this pass.** This is a claim about my probes, not about the code: the
frontier is DRY (no new unit to falsify), the deterministic tripwires hold with teeth, and the two standing
findings (24REC-P1 DDL half, 24L24-F4 ledger↔frozen-doc) are UNCHANGED and awaiting Dave. The loop is a fixed
point over c794fa6 only when reviewer, builder, and prover are all idle here — this pass is the prover's idle
signal for c794fa6, with the DDL hole and the never-proven L2.3 seal still on record for the operator.
