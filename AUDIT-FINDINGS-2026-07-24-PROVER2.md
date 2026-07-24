# PROVER pass 2 — HEAD `df110eb` (base `cf713b8`)

**Toolchain:** Go 1.26.4 — verdicts RUN, not READ. Worked in `/tmp/prover-df` (disposable copy); live tree
carries only this file + the AUDIT-LOG line.

## Scope this pass

Delta since the last prover pass (`cf713b8` → `df110eb`) is **two commits and zero new product units**:
- `aa491ac` — my own prior prover findings (24REC-P1, 24L24-F4) landed into `OPEN-FINDINGS.md` / logs.
- `df110eb` — reviewer round 2: authored `gates/L2.2/g22g_raw_dml_test.go` (+ `g22g-drop-triggers` mutant)
  in response to **24REC-P1**, and wired `TestG22g` into the `just tripwire` deterministic set (uncommitted
  `M justfile`).

So §1 has no new unit to falsify. The work is: verify the reviewer's response to my own finding is honest and
did not silently over-reach, and re-prove the §3 tripwires by execution.

## Verified — the reviewer's G2.2g response to 24REC-P1 is honest and correctly scoped

**Property claimed by G2.2g:** the record refuses raw DML (`UPDATE`/`DELETE` from a second, raw connection to
the store file) by EFFECT — not the G2.2a source-regex proxy.

**Measured:**
- G2.2g CLEAN → `ok superconductor/gates/L2.2 0.376s` (PASS).
- `g22g-drop-triggers` mutant applied (neutralises both `BEFORE UPDATE`/`BEFORE DELETE` triggers in
  `services/knowledge/store.go`, no Go method added so G2.2a stays blind) → G2.2g **RED by effect**:
  `raw UPDATE against the record SUCCEEDED`. Certified.

**The gate is scoped to the intersection both arms of 24REC-P1 agree on, and does NOT foreclose either.** Its
own header states it asserts nothing about DROP-detectability and adds no seq-continuity. Confirmed against the
code: it only issues `UPDATE`/`DELETE`, never DDL. The DML half of 24REC-P1 is now gated by effect — genuine
progress on my finding, not a shaped-to-exploit gate (the reviewer never saw my probe; the mutant they wrote
is the same mechanism I measured, arrived at independently from the property).

## Re-proven OPEN — the DDL hole (24REC-P1 at-rest half) is unchanged

Disposable probe `TestProver_DDLDestroysTrailSilently` (torn down; never committed), raw 2nd connection:
- rows before: **1**
- Arm 1 `DROP TRIGGER record_no_delete; DELETE FROM record` → **rows deleted = 1** (trigger is DDL-removable).
- Arm 2 `DROP TABLE record` → **succeeded, table gone**.
- Reopen via `Open()` → `CREATE TABLE IF NOT EXISTS` recreates an **empty** record → rows after: **0**.

**HOLE CONFIRMED OPEN:** DDL destroys the trail; `Open()` silently recreates it empty, so a wiped trail and a
cold appliance are indistinguishable (the `docs/00` §2/§3 never-fired-vs-working failure at the record level).
G2.2g stays GREEN through all of this because it never attempts DDL — exactly as its scope comment claims.

**Intent anchor (re-read `docs/00` §3 from file this pass):** *"the single SE-wrapped DEK seals BOTH stores
(provisioned corpus + append-only record)."* So the record's at-rest tamper-resistance is, by design, the
**L2.3 crypto-shred seal's** job — arm (b) of 24REC-P1 is the `docs/00`-anchored reading. L2.3 is **unbuilt**,
so today the store.go:99 claim "even raw SQL against the file is refused" is true at the DML layer and false at
the DDL/at-rest layer, with no defence in place. This is not a new finding — it is 24REC-P1, still OPEN,
awaiting Dave's fork adjudication + L2.3 sequencing.

## §3 Tripwires — this pass

Deterministic set (`just tripwire`) GREEN, each with certified-RED teeth re-executed this pass:

| tripwire | gate | mutant | verdict |
|---|---|---|---|
| no-unauthenticated-file-read | STORE/TestGStoreI_TraversalTagFailsClosed | gstorei-revert-traversal-guard | **RED** ✓ |
| record-append-only (surface) | L2.2/TestG22a_RecordIsAppendOnly | g22a-add-delete-method | **RED** ✓ |
| record-append-only (EFFECT, new) | L2.2/TestG22g_RecordRefusesRawDML | g22g-drop-triggers | **RED** ✓ |
| provenance-never-launders (computed) | L1.2/TestG12g_SandboxProvenanceIsComputedOnly | g12g-launder-measured | **RED** ✓ |

**Unreachable-by-prover this pass** (no hardware; not proven, not cleared):
- **sandbox-denies-network** — L1.2/G12a, LIVE (`-tags 'gate livegate'`, real Seatbelt). Last genuinely proven
  on-box: L1.2 acceptance (per `l12-g12i-kill-latency` / L1.2 audit); not this pass.
- **provenance-never-launders (tier swap)** — L1.3/G13e, LIVE weights. Deterministic proxy is g12g (covered);
  the tier-bound-to-weights effect needs the box.
- **seal-fails-closed** — **L2.3 UNBUILT; NEVER genuinely proven, across every prover pass.** Per §3 a tripwire
  unreachable for many passes is itself a finding: the append-only record's at-rest integrity (24REC-P1 arm b)
  and the corpus-at-rest seal both rest on a load-bearing `docs/00` §3 property that no automated pass can see.
  Already surfaced (24REC-P1 body); re-flagged here so its staleness stays visible.

## §4b Intent — self-check only (no new tier landed)

Full intent pass was run last pass (produced 24L24-F4). No tier landed since — only a reviewer gate. Ran the
§4b self-check: re-read `docs/00` §2–§3 from the file; my working summary of the intent (cited-to-source,
tier-bound-to-weights-fail-closed, provenance-never-launders, append-only record, seal-at-rest) **matches the
file — no prover self-drift detected.** Full unit-by-unit intent trace deferred to the next tier landing, on
cadence.

## Probe classes run this pass

1. Gate-honesty / anti-over-reach — did the reviewer's fix to my finding observe the effect, and only the
   agreed intersection? (G2.2g clean+mutant).
2. Seam/scope-boundary — the DDL vs DML boundary the new gate draws; probed the excluded side (DROP
   TRIGGER/TABLE) to confirm the hole the gate deliberately leaves is still open.
3. Silent-recreate / never-fired-vs-working — does destruction present as a cold start? (Open() reopen).
4. Tripwire teeth re-execution — every deterministic tripwire mutant re-applied and confirmed RED.
5. Intent self-drift (§4b) — re-read `docs/00` from file, compared to compressed summary.

**Not run (named so silence is auditable):** LIVE-hardware tripwires (sandbox net, tier swap, seal); no new
product code to falsify, so no fresh seam/traversal/format/latent-hostile-input matrix this pass.

## Findings

**No new OPEN finding.** The one live prover finding in this domain (24REC-P1) is re-confirmed at HEAD: DML half
now effect-gated (progress), DDL/at-rest half still OPEN awaiting Dave + L2.3. 24L24-F4 (docs/02 ledger↔frozen
mismatch) also stands — corroborated by the reviewer's own `cf713b8` DECLINE of 24L24-F3 as unauthorable.
Loop is prover-idle over `df110eb` except for the two operator-lane rows already awaiting Dave.
