---
name: prover-pass-cf713b8-appendonly-ddl-hole
description: First prover pass (cf713b8) — 2 findings (record append-only DDL hole, docs/02 L2.4 ledger-mismatch), tripwire status, cleared probe classes
metadata:
  type: project
---

**2026-07-24, HEAD `cf713b8` → committed `aa491ac`. First PROVER pass under the unmanned loop** (drive.sh
round 1; reviewer+builder already DRY). Falsified by execution, Go 1.26.4 RUN not READ. Findings in
`AUDIT-FINDINGS-2026-07-24-PROVER.md` + OPEN-FINDINGS rows.

**FINDING 24REC-P1 (MED) — record append-only tripwire has a silent DDL hole.** `services/knowledge/store.go:14`
claims *"even raw SQL against the file cannot edit it."* MEASURED FALSE: the `BEFORE UPDATE`/`BEFORE DELETE`
triggers refuse UPDATE/DELETE (err 1811), but SQLite triggers are DML-only — `DROP TRIGGER record_no_delete;
DELETE` empties the record (1→0) and `DROP TABLE record` destroys it, no trigger fires. **Silent:** `Open`'s
`CREATE TABLE IF NOT EXISTS` recreates an empty record after a DROP → wiped trail == cold appliance
(never-fired-vs-working). Gate `G2.2a` is a method-name regex + its mutant *adds a matching method* = both proxy,
neither sees the destroy effect. Reach = store file-write (binary-tamper boundary, latent like 24SEC-1); true
at-rest defence is the **L2.3 seal, UNBUILT**. Fix (property, operator picks): tamper-EVIDENCE (seq-continuity +
chained hash → DROP detectable-not-preventable) OR correct the overclaim. Routed REVIEWER+OPERATOR.

**FINDING 24L24-F4 (OPERATOR question, §4b) — ledger↔frozen-doc mismatch.** OPEN-FINDINGS 24L24-F2 is CLOSED
claiming *"three fields fixed in docs/02 L2.4 (source/locator/ingest-id)"* — but `docs/02` L2.4 says only
*"mandatory provenance"*, change log ends 2026-07-17, `git log --since=2026-07-23 -- docs/02` EMPTY, fields grep
nowhere in `docs/`. Confirms [[24l24-f3-not-authorable-docs02-unamended]]: docs/02 IS unamended; the reviewer
(cf713b8 DECLINE of 24L24-F3) was right and the 24L24-F2 CLOSED row overstates. 23META-M1 recurrence — scope
decision governing from ledger+scratch, not the immutable doc. Dave must reconcile before 24L24-F3 is authorable.

**Cleared by EXECUTION (don't re-run blind):** C1 traversal 9-shape hostile matrix + sibling-prefix, all refused
(24SEC-1 tripwire PROVEN broader than the gate's single `..`-shape). C2 two-tier verify seam end-to-end with the
real `VerifyArtefact` — valid serves, weights-blob AND config-blob altered-in-place both refused at step 2,
cache-serves-stale confirmed as documented H1. C3 symlink-in-store followed but needs store-write + valid JSON =
no escalation. C4 tripwire-target teeth: `gstorei` mutant → `just tripwire` exit 1.

**Tripwire status:** no-unauth-file-read PROVEN; record-append-only PARTIAL (DDL hole = 24REC-P1);
provenance-launder(computed) G12g is a source-text purity PROXY (asserts strings `measured`/`inferred` absent
from sandbox pkg), effect not independently reached; tier-swap (G13e), sandbox-denies-net (G12a), seal-fails-
closed all **unreachable-by-prover** (LIVE/unbuilt) — **seal NEVER proven, L2.3 UNBUILT** (§3 staleness finding,
also 24REC-P1's true remedy). Probe classes run: traversal matrix · cross-unit seam · storage-effect-vs-proxy ·
tripwire teeth · intent/ledger-vs-doc. Prover self-check: working intent summary matched docs/00 — no drift.
