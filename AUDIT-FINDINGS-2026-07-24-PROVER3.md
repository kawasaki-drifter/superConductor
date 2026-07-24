# PROVER pass 3 — HEAD 90ce5f9 (2026-07-24)

Toolchain: Go 1.26.4 (darwin/arm64). Verdicts **RUN, not READ**. Worked in a throwaway copy
(`/tmp/scprove`); live tree carries only this file + the AUDIT-LOG line.

## Delta since last prover pass (pass 2 @ df110eb, committed 9dd8f0b)

`git log 9dd8f0b..HEAD` = **one** commit, `90ce5f9` (REVIEW 24REC-P1): `justfile` + a review doc.
**Zero** new product `.go`, **zero** new gate, **zero** new mutant. The commit promotes the
already-certified `G2.2g` EFFECT gate into the `just tripwire` deterministic standing subset —
the wiring that was authored at df110eb but lost to the `--apply-all` dirty-file revert (the
documented L1.3 gotcha), re-applied and this time committed.

## Verification of 90ce5f9 by execution (the only new surface)

The reviewer's claim is that `just tripwire` now observes record-append-only by EFFECT (`g22g`),
not only by the `g22a` source-regex proxy. I verified independently, not from the review doc:

1. **`g22g` actually executes in the standing set (not silently skipped).**
   `go test -tags gate -v -run TestG22g_RecordRefusesRawDML ./gates/L2.2/` →
   `=== RUN … --- PASS: TestG22g_RecordRefusesRawDML (0.01s)`. Clean `just tripwire` → all three
   pkgs `ok`, both surface + EFFECT lines printed.

2. **Teeth on the *tripwire subset itself*.** Applied `gates/L2.2/mutants/g22g-drop-triggers.sh`
   to product source (`services/knowledge/store.go` — neutralises both BEFORE triggers), then ran
   the *exact* tripwire `-run` regex over `./gates/L2.2/`:
   ```
   --- FAIL: TestG22g_RecordRefusesRawDML (0.01s)
       g22g_raw_dml_test.go:63: G2.2g FAILED — a raw UPDATE against the record SUCCEEDED …
   ```
   So a `DROP TRIGGER`-shaped DML regression now reds the tripwire **every round**, not just the
   full L2.2 `--apply-all`. Reverted; trigger restored (`grep -c 'BEFORE UPDATE ON record'` = 1).

Verdict: **honest wiring, verified.** It narrows 24REC-P1 (the DML half is now caught per-round by
EFFECT) without foreclosing either operator arm — `g22g` asserts only DML refusal, no seq-continuity
(would be arm a), no DROP-detectability (the at-rest half). No new finding from this commit.

## §3 Tripwires — re-proven this pass, by execution

| Tripwire | Mechanism | This pass |
|---|---|---|
| no-unauthenticated-file-read | STORE `gstorei` | **PROVEN** — clean `ok`; mutant `gstorei-revert-traversal-guard` → `FAIL` (`Available("../../EVIL")==true`) |
| record-append-only (DML) | L2.2 `g22g` EFFECT | **PROVEN** — clean PASS; mutant `g22g-drop-triggers` reds the tripwire subset |
| record-append-only (surface) | L2.2 `g22a` proxy | green in standing run (proxy only — the reason g22g exists) |
| record-append-only (**at-rest / DDL**) | — | **HOLE OPEN, re-measured destroyed** (below) |
| provenance-never-launders (computed) | L1.2 `g12g` | **PROVEN** — clean; mutant `g12g-launder-measured` → `FAIL` |
| provenance-never-launders (tier swap) | L1.3 `g13e` livegate | **unreachable-by-prover** (LIVE weights) — last genuinely proven: the L1.3 audit that certified g13e; not re-runnable here |
| sandbox-denies-network | L1.2 `g12a` livegate | **unreachable-by-prover** (needs real enforcement hardware) — last proven on the box in the L1.2 spike (docs/00 change-log 2026-07-23) |
| seal-fails-closed | L2.3 | **unreachable-by-prover — UNBUILT, NEVER proven any pass**; `gates/L2.3/` does not exist |

### 24REC-P1 at-rest / DDL hole — re-proven UNCHANGED/OPEN at 90ce5f9

Disposable probe (`TestProver_DDLDestroysTrail`, reusing the L2.2 `openAt`/`valid` harness; torn
down after). Against a real store with 1 appended row, a raw second connection:

```
rows before: 1
DROP TRIGGER record_no_update  SUCCEEDED (no DDL guard)
DROP TRIGGER record_no_delete  SUCCEEDED (no DDL guard)
post-drop DELETE SUCCEEDED, rows affected=1 -- TRAIL DESTROYED
rows after drop+delete: 0
DROP TABLE record SUCCEEDED -- schema wiped
after Store.Open reopen: record row count=0 (cold/empty == indistinguishable from never-written)
```

`g22g` gates UPDATE/DELETE via the triggers but **never attempts DDL**, so wiring it into the
tripwire does **not** close the at-rest half. The append-only record at rest is protected by the
**SE seal (L2.3)** — docs/00 §L2.3 (change-log 2026-07-23): "one SE-wrapped DEK seals corpus +
record + loadout refs". L2.3 is UNBUILT. So a captured/copied store file is still silently
editable by raw DDL, indistinguishable from cold. This is the **operator fork** (arm a:
tamper-evidence via seq-continuity + chained hash; arm b: correct the store.go:99 claim — at-rest
is the seal's job) that only Dave can adjudicate. **Unchanged, OPEN.**

## §4b intent self-check (light — no new unit; full pass ran at cf713b8 + pass 2)

Re-read docs/00 from file, not memory. §L2.3 confirms the append-only record's at-rest integrity is
the SE-seal's job (both stores + loadout refs under one DEK, passive capture-response, total
zeroize). My compressed summary matched the file. **No prover self-drift.** The one new commit is a
tripwire assembly of existing certified teeth — reaches docs/00 §62 ("the system reports its own
truth", per-round regression detection) directly; not a drift candidate.

## Probe classes run this pass (guard on the prover's own blind spot)

1. Standing-set-membership verification — does the newly-wired gate *execute*, not skip (`-v` RUN/PASS).
2. Tripwire teeth by mutant on product source — gstorei, g22g, g12g applied, tripwire subset reds.
3. DDL escalation / DML-vs-DDL seam probe — DROP TRIGGER/DROP TABLE + DELETE against real store,
   reopen-recreates-empty (the join `g22g` triggers do not cover).
4. §4b intent self-check — re-read docs/00 §L2.3 from file vs compressed memory.

Not run (marked, not silently skipped): LIVE livegate tripwires (g12a network enforcement, g13e
tier swap) need real hardware/weights — unreachable-by-prover this pass. L2.3 seal unbuilt.

## Conclusion

**No new OPEN finding from the classes run this pass.** The single commit since pass 2 is honest and
verified by execution; it improves the append-only tripwire (proxy → EFFECT, per-round). The two
standing items — **24REC-P1** (DML now gated per-round; **DDL/at-rest half OPEN**, rests on the
unbuilt L2.3 seal) and **24L24-F4** (ledger↔frozen-doc mismatch, operator question) — stand,
awaiting Dave. The loop is at a fixed point over HEAD 90ce5f9 for the deterministic surface;
genuine confidence is blocked on LIVE tripwires (sandbox-net, tier-swap) and the UNBUILT L2.3 seal,
none of which any automated pass has ever proven.
