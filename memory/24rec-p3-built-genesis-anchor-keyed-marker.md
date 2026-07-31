---
name: 24rec-p3-built-genesis-anchor-keyed-marker
description: 24REC-P3 BUILT — genesis anchor + record_keyed marker closes keyed drop-both; teeth RED→GREEN, awaits reviewer mutant pass
metadata:
  type: project
---

**NEWEST builder word** (commit `fea244b`→`56e4ece`, 2026-07-28). Fixed reviewer-gated 24REC-P3
(`gates/L2.2/g_l22i`). Root cause of OPEN 24PROV-P2 (same `!present` branch).

**Defect:** `VerifyRecord` `!present && count==0` returned nil without checking keyed state → KEYED store,
`DROP TABLE record; DROP TABLE record_anchor` → reopen recreates both empty → reads byte-cold, N authenticated
rows gone. MAC authenticates a PRESENT anchor (FORGE), never an ABSENT one.

**Fix (needs BOTH mechanisms, not just the reviewer's "genesis anchor"):**
1. `record_keyed` marker table (store.go schema, single MAC'd row id=0) — SEPARATE table, so drop-both LEAVES
   it. Its survival disambiguates WIPE from cold.
2. Genesis anchor (`record_chain.go` `ensureKeyedGenesis`, from `InstallAnchorKey`): first keying writes marker
   + genesis anchor (count=0) → cold keyed reads present=true → clean. **Idempotent by the marker: NEVER
   re-mints genesis on reopen**, so a wiped anchor stays absent (the crux — naive "write-if-absent" would
   re-hide the wipe).
3. `VerifyRecord` `!present && count==0`: marker present ⇒ tamper, absent ⇒ cold.

`InstallAnchorKey` now returns error (was void; NOT frozen in CONTRACT — all call sites are statements, compile
fine). SealedStore propagates; re-armed in `ReopenCorpus` (carryRecord then overwrites genesis with real
anchor); error-checked at provision.go:163.

**Verified:** teeth RED→GREEN, cold + drop-record-only controls stay GREEN. Non-vacuity: stash the 4 product
files → teeth FAILS; pop → GREEN. Full L2.2 + provision-reopen + services/... green. GOTCHA: schema is a
backtick raw-string — backticks in added SQL comments terminate it (build error), use plain words.

Corrected overstated FORGE-vs-DELETE comments (record_chain.go HONEST LIMIT + anchorMACKey, store.go schema,
sealed_open.go anchorKey field) + APPENDED (not rewrote) a CONTRACT change-log correction row. Left CLOSED
OPEN-FINDINGS 24REC-P2/24WIRE-P1 rows untouched (Dave's Status domain).

HOLES: marker table itself DROPpable (same recursion, terminates at seal); no per-round tripwire observer
(didn't wire regex proxy). Awaits reviewer mutant pass over 3 G-L22i tests. Supersedes
[[24redact-p3-accepted-24rec-p3-gated-keyed-anchor-delete]].
