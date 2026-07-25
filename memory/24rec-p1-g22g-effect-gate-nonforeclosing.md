---
name: 24rec-p1-g22g-effect-gate-nonforeclosing
description: 24REC-P1 partial reviewer engagement — added G2.2g DML-refusal effect gate (non-foreclosing intersection of operator fork); DDL hole stays OPEN
metadata:
  type: project
---

2026-07-24, HEAD **aa491ac** (PROVE commit), **NEWEST reviewer word**. Engaged prover finding
**24REC-P1** (`OPEN · REVIEWER+OPERATOR`, "Dave adjudicates Status") by authoring the ONE non-foreclosing
half.

**The finding:** record append-only tripwire ran `G2.2a` = a regex over `services/knowledge` source (a PROXY
forbidding a Go `Update`/`Delete` method). The real enforcement is two SQLite `BEFORE` triggers
(`record_no_update`/`record_no_delete`, store.go:100-105) — **unobserved by any effect gate**. Drop the
triggers → G2.2a stays GREEN (no Go method added) while a raw connection can `UPDATE`/`DELETE` the trail.

**What I added (all certified):** `gates/L2.2/g22g_raw_dml_test.go` `G2.2g_RecordRefusesRawDML` — opens a raw
2nd `modernc.org/sqlite` conn to the same file, anti-vacuous `SELECT` (row present so per-row BEFORE trigger
fires), asserts raw `UPDATE`/`DELETE` refused + row unchanged. Mutant `g22g-drop-triggers` neutralises both
triggers → **certified: G2.2a GREEN (blind), G2.2g RED**. `--apply-all gates/L2.2` 9/9 RED. Wired G2.2g into
`just tripwire` as `record-append-only (EFFECT)`. CONTRACT change-log entry recorded (docs/06 §3). store.go
NEVER modified (reverted). REVIEW-24REC-P1.md.

**KEY governance move — why only the DML half:** 24REC-P1's fix is an operator fork (Dave picks): (a)
tamper-EVIDENCE = seq-continuity+chained-hash (DROP *detectable*), or (b) correct-the-claim (append-only holds
vs Store-API+DML; at-rest is L2.3 seal's job, unbuilt). **A seq-continuity gate = arm (a) = forecloses (b)** —
DID NOT author it (same discipline as [[23l24-p1-accepted-g24b-mutant-certified]] HELD-foreclosure). G2.2g
gates only the **DML-refusal property BOTH arms affirm** (option (b)'s own words: "append-only holds vs …
DML"), adds no seq mechanism, asserts nothing about DROP-detectability. Safe to freeze pre-adjudication.

**GOTCHA — 24REC-P1 STAYS OPEN.** The DDL hole (`DROP TRIGGER`/`DROP TABLE` destroys trail silently; `Open`'s
`CREATE TABLE IF NOT EXISTS` recreates empty → wiped==cold) is NOT closed. I strengthened tamper-PREVENTION
teeth only; tamper-EVIDENCE + the false store.go:99 "even raw SQL is refused" claim remain the operator fork.

Other reviewer-lane rows unchanged: **24TRIP-P1** DONE (this pass extended its subset), awaits flip;
**24L24-F3** unauthorable — docs/02 unamended, [[24l24-f3-not-authorable-docs02-unamended]], confirmed by
24L24-F4 (OPERATOR). Frontier DRY: no `*.go` diff outside gates since cf713b8 — see
[[frontier-dry-reviewer-reverify-c7f5691]].
