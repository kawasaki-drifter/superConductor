# PROVER pass 5 — HEAD aa0d5ad (2026-07-25)

Toolchain: Go 1.26.4 — verdicts **RUN, not READ**. Work done in a disposable `/tmp` clone; live tree carries
only this finding + the AUDIT-LOG line.

## Delta since last prover pass (round 4 @ c794fa6)

1 commit: `aa0d5ad` "gates: reviewer pass (round 5)". Full diff `c794fa6..aa0d5ad` = **three doc files only**
(`AUDIT-FINDINGS-2026-07-24-PROVER4.md`, `AUDIT-LOG.md` +1 line, `REVIEW-frontier-dry-d396e0d.md`). **Zero
`*.go`, zero `gates/`, zero mutants.** Reviewer round 5 was a DRY re-verify doc — correctly added no
gate/mutant. **No newly-accepted product unit exists to falsify under §1.** Pass reduces to the mandatory §3
tripwire sweep + §4b self-check, both by execution.

## §3 tripwire sweep — executed this pass

Gate tree compiles: `go build -tags gate ./...` exit 0.
`just tripwire` exit 0 — deterministic subset GREEN (STORE 0.315s / L2.2 0.554s / L1.2 0.782s).

| Tripwire | Mechanism | This pass |
|---|---|---|
| no-unauthenticated-file-read | STORE/TestGStoreI (traversal fail-closed) | **GREEN**, in standing subset |
| record-append-only (surface) | L2.2/TestG22a | GREEN |
| record-append-only (EFFECT, DML) | L2.2/TestG22g (raw 2nd-conn UPDATE/DELETE refused) | **GREEN + teeth re-proven** |
| provenance-never-launders (computed) | L1.2/TestG12g | GREEN |
| sandbox-denies-network | L1.2/TestG12a (LIVE) | **unreachable-by-prover** (LIVE hardware) |
| provenance-never-launders (tier) | L1.3/TestG13e (LIVE) | **unreachable-by-prover** (LIVE hardware) |
| seal-fails-closed | L2.3 (UNBUILT) | **unreachable-by-prover — NEVER proven any pass** |

**Teeth re-proven by execution:** applied `g22g-drop-triggers` to `services/knowledge/store.go` → `TestG22g`
FAIL ("a raw UPDATE against the record SUCCEEDED … the append-only guarantee is enforced by the
record_no_update trigger, and it is gone"); reverted → GREEN. The tripwire has real teeth at the DML level.

## 24REC-P1 DDL/at-rest hole — re-measured UNCHANGED / OPEN

`store.go` is **byte-identical** to c794fa6 (`git diff` = 0 lines), so the hole measured at pass 4 is
unchanged by construction; re-measured freshly anyway (RUN not READ) via a raw 2nd-connection probe:

```
records seeded: 1
raw UPDATE err (want refused):  constraint failed: record is append-only (docs/02 L2.2) (1811)   ← DML guard holds
after DROP TRIGGER: DELETE err=<nil> rowsAffected=1                                                ← hole
DROP TABLE err (want nil=hole): <nil>                                                              ← hole
reopen SUCCEEDED, record count=0  (0 => wiped==cold, silent)                                       ← silent
```

The append-only triggers refuse raw UPDATE/DELETE (the DML tripwire, gated by G2.2g). But raw `DROP TRIGGER`
then `DELETE`, or `DROP TABLE record`, destroys the audit trail with no error; production `Open()` silently
recreates an empty `record` (wiped == cold). No in-process guard sees DDL — G2.2g never attempts it.

**Intent anchor (§4b, re-read from docs/00 §3):** the at-rest tamper resistance of the append-only record is
the **SE-seal's job** ("The store is sealed under a Secure-Enclave-held key … the single SE-wrapped DEK seals
BOTH stores (provisioned corpus + append-only record)"), i.e. L2.3 — which is **UNBUILT** (`gates/L2.3`
absent). So the DDL half is closed at rest by the seal, not by an in-process guard — this is 24REC-P1 **arm
(b)**, the intent-anchored reading. Already an OPEN row awaiting Dave; not re-routed.

## §3 staleness escalation — L2.3 seal

`seal-fails-closed` has been **unreachable-by-prover on every prover pass** (cf713b8, df110eb, 90ce5f9,
c794fa6, aa0d5ad = 5 passes) because `gates/L2.3` does not exist. Per §3, "a tripwire that has been
unreachable for many passes is itself a finding: the project has a load-bearing property no automated pass can
see." This is already tracked as 24REC-P1 arm (b) / L2.3 sequencing; re-flagged here for staleness
visibility, **not manufactured as a new row.**

## §4b intent self-check

Re-read `docs/00` §3 from the file (unchanged since last pass; `git diff` = 0). My compressed intent-summary
— append-only record protected at rest by the SE seal (L2.3), append-only triggers are the runtime DML
defence — **matches the file exactly.** No prover self-drift.

## Probe classes run this pass

- gate-compile sweep (`-tags gate`) — exit 0
- tripwire subset execution + **teeth** (g22g-drop-triggers mutant → RED → revert → GREEN)
- raw-2nd-connection DDL/DML effect probe against the record store (24REC-P1 re-measure)
- byte-identity check of the audited unit's source vs last-measured HEAD
- §4b frozen-doc re-read + self-drift check

Not run (unreachable-by-prover): sandbox network enforcement (g12a, LIVE), tier-swap laundering (g13e, LIVE),
seal-fails-closed (L2.3, UNBUILT).

## Conclusion

**No new OPEN finding from the classes run this pass.** The frontier is DRY (docs-only round-5 commit). The
two standing rows — **24REC-P1** (DML gated by G2.2g, DDL/at-rest hole OPEN, rests on UNBUILT L2.3 seal) and
**24L24-F4** (docs/02 L2.4 ledger↔frozen-doc mismatch, OPERATOR question) — stand unchanged, awaiting Dave.
The loop is a fixed point over aa0d5ad: reviewer round 5 DRY, builder DRY, prover silent.
