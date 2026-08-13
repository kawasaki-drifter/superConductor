# PROVER pass 148 — audit of r118's landing of 24TRIP-P17 (de-camouflage finding-routing gate G0.9)

**HEAD** `146cb32d` · **date** 2026-08-13 · disposable clone `/tmp/scprobe` · all verdicts RUN (go1.26.4).
**Delta since pass 147 (`d1bea582`):** reviewer r118 (`d53f19bf` gates, `83328ea4` REVIEW) LANDED the fix
to prover pass 147's own `24TRIP-P17`, plus a dry builder hand-back (`146cb32d`, no product/gate change).
Gates-only delta; no product change.

## Verdict: NO NEW FINDING from the classes run this pass. The r118 fix is SOUND by run.

`24TRIP-P17` was the finding-routing integrity gate G0.9 (`TestG09_CitedFindingIdsHaveLedgerRows`, discharges
`24LEDGER-P1` HIGH) being RED at HEAD **and** observed by nothing per round. r118 cleared the false RED and
de-camouflaged. I falsified all three legs of the fix by execution.

### Leg 1 — the false-RED clearing is SOUND (citation census, both ids)
G0.9 was red because `24GROUND-P11` and `24REC-P20` were cited with no ledger row. r118 declared both in
`knownUnrouted` and raised `maxKnown` 3→5. I verified by RUN that this is the narrow, honest fix and not an
escape-hatch:
- **Both ids are genuinely hypothetical self-disqualification devices, never recorded findings.** `grep` across
  the tree: every citation of each is prose in a REVIEW/REPORT/CONTRACT naming "a `24GROUND-P11` one
  granularity finer" / "a hypothetical `24REC-P20` next-state hole" — a reviewer disqualifying itself from a
  future finding. Neither has a first-column ledger row (`grep -nE '^\|.*24GROUND-P11|^\|.*24REC-P20'
  OPEN-FINDINGS.md` returns only body mentions inside `24GROUND-Q1`/`24TRIP-P17` rows, no id-column row).
  `24GROUND-P11`'s axis is RETIRED by `24GROUND-Q1` (RESOLVED (b)-redirect) → permanently dangling ref.
- **The clearing cannot be reached by reviewer-editable citation excision** (Arm A1): both ids are also cited
  in `REPORT-post-r117-builder.md`, a builder file the reviewer cannot edit. So `knownUnrouted` is the
  narrowest available fix; it does not foreclose the OPERATOR fork (whether hypothetical ids should be
  coinable in gate-parseable shape at all), and it does not add a general "hypothetical" scanner bypass (which
  would be a permanent blind spot).
- **The `maxKnown` raise carries its required reason** in `gates/D0/CONTRACT.md`'s change log (2026-08-13 r118
  entry, verified present) — the visibility mechanism the doctrine demands. `len(knownUnrouted)=5 == maxKnown`,
  at the ceiling; any NEW real unrouted id still reds (not on the list), and the both-directions check still
  reds if a row is ever filed for one of the two (deters the escape-hatch trap).
- MEASURED: `go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows ./gates/D0/` → **ok 0.879s**, and
  `git status` CLEAN before and after (the scoped run does not trip `gatesD0-test-makes-commits`).

### Leg 2 — the de-camouflage is REAL (observed 1/1 per round)
`just tripwire` → **deterministic subset GREEN**, and the new line prints
`finding-routing-integrity (24LEDGER-P1 meta-gate) -> ./gates/D0/ TestG09_CitedFindingIdsHaveLedgerRows
green (1/1 EXECUTED this round)`. `--run` names the test VERBATIM (full name), so there is no vacuous-skip
trap — the observer confirms 1 test EXECUTED, not 0. Tree CLEAN after `just tripwire`. G0.9's own anti-vacuity
guards (rows<50 fatal, cited<20 fatal) are unchanged, so a walk that read nothing would red, not green.

### Leg 3 — the certifying mutant is FAITHFUL
`g10-delete-the-finding-routing-observation.sh` deletes exactly the three physical `obs` lines (verifies the
frozen-ledger neighbour above and worthalook line below survive). Applied it and ran G0.10 scoped:
`go test -tags gate -run TestG10_EverySection3TripwireHasALine ./gates/D0/` → **FAIL** (membership: the recipe
makes no observation for the declared `finding-routing-integrity` tripwire), tree clean after `git checkout
justfile`. Right gate, right reason. G0.9's own teeth (`g09-cite-a-finding-with-no-row`) unchanged.

## The regress is REAL but ALREADY SURFACED — not re-filed
The de-camouflage is protected against ASYMMETRIC removal (delete the obs line → G0.10 reds) but not SYMMETRIC
removal (delete the obs line AND the declaredIndex entry). And G0.10/G0.11/G0.12 — the meta-gates that protect
the G0.9 obs line and the whole tripwire index — are themselves NOT run per round (only under the full
`./gates/...` sweep, which mutates the tree, and `just mutants`). So the watchers of the watcher are camouflaged
by the same mechanism. **This is not a new finding:** the reviewer explicitly surfaced it in
`REVIEW-r118-…:§residual` ("the structural fix … is to observe the D0 meta-gate LAYER per round … a larger
unit … recorded here as an open hole for a future reviewer pass / the operator") and it is documented inside
the OPEN `24TRIP-P17` row body ("the whole D0 meta-gate layer G09/G10/G11/G12 is camouflaged"). The reviewer
correctly declined to build a `G0.13` carrier — it would itself be an unobserved gates/D0 meta-gate, moving the
camouflage rather than removing it. The treadmill is named and routed; I add nothing.

## §3 tripwires — ALL GREEN BY RUN this pass (strong state, 4 of 5 LIVE)
1. **Seal fails closed** — LIVE: EPHEMERAL twins `TestG_L23[abcd]_` 4/4 EXECUTED, signed *Apple Development
   (DUQ6HW6GK5)*; persistent custody `L23j` 1/1, fails-closed `L23m` 3/3, loader-reopen `L23n` 2/2.
2. **Sandbox denies network** — LIVE by enforcement: `TestG12a_NetworkDeniedByEnforcement` **ok 0.297s**.
3. **Provenance never launders** — `TestG12g_SandboxProvenanceIsComputedOnly` 1/1.
4. **Record append-only** — surface `TestG22a` 1/1 + EFFECT `TestG22g_RecordRefusesRawDML` 1/1.
5. **No unauthenticated file read** — `TestGStoreI_TraversalTagFailsClosed` 1/1.

## §4b intent / self-drift
Re-read `docs/00-PRODUCT.md` from the file BEFORE judging. My working summary matched the file — no self-drift.
The freshest change-log line (`24GROUND-Q1` RESOLVED (b)-redirect: veto goes meaning-aware, lexical granularity
axis retired) is a correction TOWARD intent (`docs/00:47`'s immutable over-grounding zero), not drift. The D0
meta-gate machinery is governance integrity (docs/03 method) that keeps the §3 tripwires honest — its
justification is scaffolding-cited (24LEDGER-P1 → the reopen-channel META SEVERE), and the growing regress is a
real cost, but the reviewer has already surfaced exactly that as the OPEN `24TRIP-P17` open hole for the
operator. Not manufacturing a duplicate §4b question.

## Probe classes run this pass
proxy-vs-effect on the new per-round observation (does the obs line actually EXECUTE the routing scanner);
citation-census soundness of the false-RED clearing (both hypothetical ids, row-absence, uneditable-file
reach); mutant faithfulness (apply → right gate reds scoped → tree clean); vacuous-`-run`/anti-vacuity check;
CONTRACT-changelog presence for the sanctioned `maxKnown` exception; §3 tripwire re-proof by run (2 LIVE);
§4b intent + prover self-drift. No self-drift observed.
