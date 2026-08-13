# PROVER pass 147 — the routing-integrity gate is camouflaged AND red at HEAD (`24TRIP-P17`)

**HEAD `ab9de7a1`. Delta since pass 146 (`e4a1fb7e`) = reviewer r117 (`d89896b0`, `02f91d31`) LANDING
`24TRIP-P16` + a dry builder hand-back (`ab9de7a1`, no product/gate change).** This pass audited the landed
`24TRIP-P16` fix (the fix to prover r8's own finding) and re-proved the §3 tripwires. Disposable clone
`/tmp/pXpass`, every probe torn down, all verdicts RUN on the box (go1.26.4 / ollama 0.32.9).

---

## Part A — the `24TRIP-P16` fix is SOUND by run (cleared, not argued)

r117 landed two properties. Both hold under execution:

**Property 2 (census correctness) — CLEARED.** `a03DeadSet` now maps the bare root import `"superconductor"`
→ dir `"."`, crediting `ExtractIngestor`'s caller at `cmd/scd/ingestor_bundle.go:24`.
- At HEAD: `TestA03Ledger_TheStandingSetIsFrozen` GREEN (ledger back to **14**), `TestA03RootExport…` GREEN.
- **Certification claim verified by RUN:** the reviewer states the census property is certified via the LEDGER
  gate (the census gate has no faithful own-mutant — its subject `a03DeadSet` is gate-dir-internal, self-mutation
  refused). I reverted the census fix to the slash-only prefix in the clone and ran both gates:
  `TestA03Ledger_TheStandingSetIsFrozen` → **FAIL** (`ADDED ./ExtractIngestor`, 14→15) and `TestA03RootExport…`
  → **FAIL**. So any regression of the census fix reds a gate (`TestA03Ledger`) that HAS a real runnable mutant
  (`a03ledger-a-new-zero-caller-export`). The claim holds.
- **Narrowness verified by RUN:** the switch fires only on `p == "superconductor"` exactly; `services/seal/UnsealDEK`
  stays in the dead set (anti-vacuity half still passes) and the ledger stayed at 14 (no blanket-credit). The fix
  is complete for the root package across all import forms (unnamed/aliased/dot) and cannot over-credit — only the
  module root is bare-importable.

**Property 1 (observability) — CLEARED.** `just tripwire` → **rc=0 GREEN**; the new line prints
`frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire) … green (1/1 EXECUTED this round)`. The g12 certifying
mutant is faithful by RUN: I deleted the `obs` line from the `justfile` in the clone and
`TestG12_FrozenLedgerDeltaDetectorIsCarried` went **RED**; restored.

**No `24TRIP-P16` finding.** The fix is right, narrow, observed, and its certifying mutants are sound.

---

## Part B — NEW FINDING `24TRIP-P17` (MED · REVIEWER, with an OPERATOR sub-question)

### THE FINDING-ROUTING INTEGRITY GATE `G0.9` IS RED AT HEAD **AND** CAMOUFLAGED — THE SAME 24TRIP-P16 CLASS ONE META-GATE OVER, LEFT BEHIND BY THE POINT-FIX

`gates/D0/g09_finding_routing_test.go` — `TestG09_CitedFindingIdsHaveLedgerRows` — is the gate that discharges
`24LEDGER-P1` (HIGH): it fails when a finding-id string is cited in the tree with no first-column row in
`OPEN-FINDINGS.md`, because *"an id with no row is in no lane."* It is RED at HEAD and no per-round recipe runs
it, so it has ridden red invisibly.

The builder found the red and handed it back in `REPORT-post-r117-builder.md` (§2) but a builder cannot file an
`OPEN-FINDINGS` row — so the routing-integrity defect is *itself* an unrouted finding, documented in a REPORT
with no ledger row. Exactly the state `24LEDGER-P1` exists to forbid. I file it, and I add the measurement the
hand-back did not have.

### Property claimed
`just tripwire` GREEN + the routine loop == "the gates are honest and green." `G0.9` in particular claims that
every cited finding-id has a lane.

### Effect measured (RUN, on the box)
1. `go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows ./gates/D0/` → **FAIL (rc=1)** at HEAD:
   ```
   G0.9 FAILED: 2 finding id(s) are cited in the tree with NO row in OPEN-FINDINGS.md:
     `24GROUND-P11` cited in REPORT-post-r117-builder.md, REVIEW-r105-…, gates/grounding-support-per-clause/CONTRACT.md
     `24REC-P20`   cited in REPORT-post-r117-builder.md, REVIEW-r101-accept-24REC-P19-partial-schema.md
   ```
2. `just tripwire` → **rc=0 GREEN** on the SAME tree while `G0.9` is RED. The routine per-round green is silent
   about routing integrity.
3. `G0.9` is in **no** per-round recipe: `grep -niE 'TestG09|G0\.9|CitedFinding' justfile` → the only hit is a
   prose comment (`justfile:433`); it is not an `obs` line in `tripwire`. `just gates` *does* cover `./gates/D0/`
   via the `./gates/...` wildcard, but `just gates` is not a per-round path — it is the heavy/LIVE recipe (it
   times out here booting daemons) **and** the full `gates/D0` package mutates the working tree
   (`gatesD0-test-makes-commits`: a sibling D0 test appends to `scripts/run.sh` / makes commits), so it is
   avoided. Net: `gates/D0` is never run whole per round, and `G0.9` is never run scoped either.
4. Both ids are **hypothetical self-disqualification devices**, not recorded findings:
   `REVIEW-r105:75` (*"disqualifies me from gating any `24GROUND-P11` one granularity finer"*),
   `gates/grounding-support-per-clause/CONTRACT.md:19`, `REVIEW-r101:109` (*"a hypothetical `24REC-P20`"*).
   Confirmed by RUN: `grep -cE '^\| 24GROUND-P11 ' OPEN-FINDINGS.md` = 0, same for `24REC-P20`. `G0.9`'s scanner
   matches the `NN<UPPER>-P<N>` id shape inside these prose hypotheticals and has **no "hypothetical" category** —
   its remediation offers only "FILE THE ROW" or "fix the typo". `24GROUND-P11`'s axis is retired by
   `24GROUND-Q1`, so its citation is a **permanently** dangling reference.
5. **NEW measurement (beyond the hand-back):** a *scoped* `-run TestG09_CitedFindingIdsHaveLedgerRows ./gates/D0/`
   run leaves the tree **CLEAN** — `git status --short` = 0 lines before and after, exit 1. So the
   tree-mutation objection (the builder's stated reason `gates/D0` is avoided) applies **only to the full D0
   package, not to the scoped selection.** The de-camouflage is therefore directly available, identical in shape
   to what r117 just did for the frozen-ledger detector.

### Why the gate and its mutant both miss it (the structural reason)
`G0.9`'s own mutants (if any) certify its *scanner logic* — they cannot catch "this gate is not run per round,"
which is a recipe-membership property. Recipe-membership is what `G0.10` (`declaredIndex`, recipe↔declaration)
is for — but `G0.10` lives in the **same unobserved `gates/D0` package**. The whole D0 meta-gate layer (`G09`
routing, `G10` recipe↔declaration, `G11`, `G12` carrier) is camouflaged by the same tree-mutation avoidance.
`24TRIP-P16` de-camouflaged one detector (the frozen-ledger one, which lives in `gates/antipattern`, not D0);
`G0.9` is the adjacent meta-gate the point-fix stepped over, and it is not merely unobserved — it is currently
RED, which is how the camouflage is demonstrable rather than latent.

### Reachability / blast radius
No runtime data / provenance / seal breach today; the state is loud-red (when run) not silent-green — so MED,
not HIGH. But the meta-gate whose sole job is *"no finding goes unrouted"* is itself non-functional per round
across its whole scope, and `24LEDGER-P1` graded the underlying class HIGH because a "recorded" finding with no
lane is a live defect that leaves the product mutated (the `g-go-f` silent-brick guard shipped that way once).
The recursion is exact: the watcher is unwatched. Not LOW because while `G0.9` stays red, a *real* future
unrouted id (a genuine finding written "recorded as 24X-Pn" with no row — the very failure `24LEDGER-P1`
measured) adds to the same red and is indistinguishable from today's two false positives, i.e. the gate can no
longer discriminate.

### Two coupled defects (both REVIEWER-authored, one carries an OPERATOR question)
- **(A) `G0.9` over-matches hypothetical ids.** A false-positive shape: reviewers coined gate-parseable ids
  (`24GROUND-P11`, `24REC-P20`) purely to name a disqualification rule. **OPERATOR sub-question:** should a
  hypothetical/forward id be coinable in `NN<UPPER>-P<N>` shape at all, or should `G0.9` learn a "marked
  hypothetical in the sentence" exemption? Either resolves the red; they have different discipline costs.
- **(B) `G0.9` is unobserved per round.** The camouflage. A scoped `obs` line reds `just tripwire` the moment
  any id goes unrouted, instead of riding invisibly.

### Shape of the fix (a property for the reviewer to gate — NOT code, and NOT my exploit)
1. Resolve the two dangling ids at the *citation sites*: excise `24GROUND-P11` (its axis is retired — a row
   would route a finding operator-decision says will never be worked) and reword `24REC-P20`'s citation to
   non-parseable prose; **or** teach `G0.9` an exemption for an id the sentence marks hypothetical. (Reviewer +
   operator fork.)
2. Then add a scoped tripwire line —
   `obs --label "finding-routing-integrity (24LEDGER-P1)" --want 1 --run 'TestG09_CitedFindingIdsHaveLedgerRows' --pkg ./gates/D0/`
   plus the matching `g10 declaredIndex` entry — so the routing gate is observed every round. Verified tree-clean
   this pass, so the `gatesD0-test-makes-commits` objection does not apply to the scoped selection. This is the
   `24TRIP-P16` remedy pattern applied to the meta-gate it stepped over.

Do **not** discharge the red by filing rows for the two hypothetical ids — that records false governance reasons
(`24LEDGER-P1`'s own escape-hatch trap, mirror of `24TRIP-P16`'s add-to-`a03Ledger` trap).

---

## §3 tripwires — all GREEN by RUN this pass; seal fuller than ~8 rounds

- **Seal fails closed — GREEN, and the SE-resident path is LIVE again.** `TestG_L23a` (software-key refused),
  **`TestG_L23b` (SE seal round-trip)**, **`TestG_L23c` (tampered blob refused, no degrade-to-open)**,
  **`TestG_L23d` (crypto-shred)** all PASS under `-tags 'gate livegate'`, plus `TestG_L23m` persistent
  fail-closed 3/3. The SE-entitled arm (`L23b/c/d`) that my prior passes marked *unreachable ~8 rounds
  (SE-entitlement, not lock)* is **reachable and green this pass** — the strongest seal state in many rounds.
- **Sandbox denies network — GREEN LIVE.** `TestG12a_NetworkDeniedByEnforcement` PASS 0.09s against a live
  listener; `TestG12b_WriteContainedAndInherited` PASS.
- **Provenance never launders — GREEN.** `TestG12g_SandboxProvenanceIsComputedOnly` green in `just tripwire`.
- **Record append-only — GREEN.** `TestG22a` (surface) + `TestG22g` (raw-DML refused) green in `just tripwire`.
- **No unauthenticated file read — GREEN.** `TestGStoreI_TraversalTagFailsClosed` green in `just tripwire`.

All deterministic §3 lines printed their own OBSERVED counts (`just tripwire` rc=0). No tripwire unreachable
this pass.

---

## Probe classes run this pass
1. Mutant-soundness by revert (census fix → LEDGER gate reds; certification claim).
2. Narrowness / over-credit probe (anti-vacuity `UnsealDEK` stays dead; ledger stays 14).
3. Observability-by-execution (`just tripwire` count for the frozen-ledger detector).
4. Certifying-mutant faithfulness (g12 obs-line deletion → `TestG12` reds).
5. Camouflage / per-round-observability probe (`G0.9` RED vs `just tripwire` GREEN; **scoped-run tree-cleanliness**).
6. Ledger-routing census (dangling ids → no `OPEN-FINDINGS` row).
7. §3 tripwire execution (net-denial LIVE, seal LIVE incl. SE path, read-containment, append-only, provenance, traversal).
8. §4b intent re-read of `docs/00` from file (no drift — see below).

## §4b intent — no drift, self-check clean
Re-read `docs/00` from file before judging. My working summary (air-gapped appliance; ANSWER/REPORT/COMPUTE;
structural grounding/citation; provenance never launders; seal fails closed / crypto-shred under one SE key;
sandbox; append-only record; self-reported truth / `never-fired`) matches the file — no self-drift to record.
The delta's meta-gate machinery is intent-convergent: the frozen-ledger detector and `G0.9` are loop-machinery
that keep the `docs/00` §3 safety properties observed and keep findings routed (so a live defect cannot ship
cited-as-recorded) — justified by intent, not accreted capability. No `docs/00` line is walked away from.
