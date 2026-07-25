---
name: prover-pass2-df110eb-g22g-verified-ddl-open
description: Prover pass 2 (df110eb) — verified reviewer's G2.2g DML-refusal gate honest+non-foreclosing, re-proved 24REC-P1 DDL hole still OPEN, no new finding
metadata:
  type: project
---

**2026-07-24, HEAD `df110eb`, base `cf713b8`. PROVER pass 2** (Go 1.26.4, RUN not READ).
Detail: `AUDIT-FINDINGS-2026-07-24-PROVER2.md`. Delta since pass 1 = 2 commits, **0 new product units**
(`aa491ac` landed my prior findings; `df110eb` = reviewer round 2). So §1 had nothing new — the pass verified
the reviewer's response to my own [[prover-pass-cf713b8-appendonly-ddl-hole]] finding.

**G2.2g VERIFIED honest + correctly scoped (NOT over-reached).** Reviewer authored `gates/L2.2/g22g_raw_dml_test.go`
([[24rec-p1-g22g-effect-gate-nonforeclosing]]): opens a raw 2nd sqlite conn, asserts UPDATE/DELETE refused by
triggers, anti-vacuous (proves 1 row visible first). CLEAN PASS; `g22g-drop-triggers` mutant (neutralises both
BEFORE triggers, G2.2a stays blind) → **RED by effect** (raw UPDATE succeeds). Gates ONLY the DML intersection
BOTH 24REC-P1 operator arms agree on — issues no DDL, adds no seq-continuity → forecloses neither arm.

**24REC-P1 DDL/at-rest half RE-PROVED UNCHANGED/OPEN by execution.** Disposable probe: `DROP TRIGGER
record_no_delete; DELETE` (rows 1→0), `DROP TABLE record` (gone), `Open()` recreates empty (0 rows) = wiped==cold.
G2.2g green throughout (never attempts DDL). **docs/00 §3 re-read from file:** *"the single SE-wrapped DEK seals
BOTH stores… append-only record"* → confirms arm (b) is the intent-anchored reading: record at-rest integrity is
the **L2.3 seal's job, and L2.3 is UNBUILT + NEVER proven any prover pass** (§3 staleness finding stands).

**Tripwires:** 4 deterministic GREEN with teeth re-executed this pass — gstorei / g22a / g22g / g12g mutants ALL
RED. sandbox-net (G12a LIVE) + tier-swap (G13e LIVE) + seal-fails-closed (L2.3 unbuilt) all unreachable-by-prover.
**§4b self-check:** compressed intent matched docs/00 §2-§3 — no prover self-drift.

**NO new finding.** 24REC-P1 (DML gated, DDL open) + [[24l24-f4]]/24L24-F4 (docs/02 ledger↔frozen mismatch,
corroborated by reviewer's cf713b8 DECLINE) both stand, awaiting Dave's Status. Loop prover-idle over df110eb
but for those two operator-lane rows. GOTCHA: `M justfile` uncommitted = reviewer's tripwire edit wiring G22g in
— leave it. Probe classes run: gate-honesty/anti-over-reach · seam scope-boundary (DDL vs DML) ·
silent-recreate · tripwire teeth re-exec · intent self-drift.
