# PROVER PASS 131 — out-of-loop falsifier

**HEAD `9cf23b7d` · delta audited `8c70644d..9cf23b7d` · 2026-08-13**
**Toolchain: go1.26.4 darwin/arm64, macOS 26.5.1, `modernc.org/sqlite`, `just 1.55.1`, codesign identity present.
`/usr/bin/sandbox-exec` present. ALL VERDICTS RUN, NOT READ.**

## Result: NO NEW OPEN FINDING

A claim about the classes of probe run this pass, not a certificate that the code is sound.

## What was accepted since the last pass

The only unit accepted since prover pass 130 (which audited HEAD `8c70644d`) is **`24REC-P19` / `gates/record-fault-partial-schema` (`G-PSC`)**, accepted by reviewer **r101 (`9cf23b7d`)**.

**ZERO product-code change in the delta.** `git diff --stat 8c70644d HEAD -- '*.go'` is empty. The `record_repair.go`
guard `storeFileMustAlreadyCarryTheRecordSchema` / `completeStoreObjectNames` that pass 130 measured sound is
byte-identical at HEAD. The whole delta is r101's acceptance: the owed certifying mutant
`g-psc-renarrow-the-reference-to-the-record-table.sh` + `.gate` and the acceptance doc.

So §1 falsification reduces to (a) is the one new artefact — the acceptance mutant — sound, and (b) the standing
tripwires. Pass 130 already did the deep want/have object-set audit (13 objects incl. all four FTS5 shadows,
cold + populated, no false-refuse); re-deriving it would be re-running established work, not a fresh probe.

## (a) The one new artefact — the r101 mutant — is SOUND, verified by RUN

r94's law: test the mutant's hypothesis first. In a disposable clone `/tmp/p131` (torn down):

- **green-before:** `go test -tags gate -run TestGPSC_ATableNamedRecordIsNotTheRecordSchema
  ./gates/record-fault-partial-schema/` → `ok 2.563s`.
- **apply** `g-psc-renarrow-the-reference-to-the-record-table.sh` → `MUTANT APPLIED: re-narrowed
  completeStoreObjectNames to the single table 'record' — P18 proxy restored`. It replaces the migrate-read-back
  reference set with the one-element literal `map[string]struct{}{"record": {}}`, anchored on
  `completeStoreObjectNames`'s return (the helper the fix introduced), **not** on the call-site branch (G-MST's
  anchor) and **not** on a comment.
- **red-after:** `FAIL`. The failure is the verbatim `24REC-P19` laundering — over a `record`-table-present /
  rest-absent store the act answers *"nothing to do — the record … attests as it stands … RESTART it"* while
  `Open`→`migrate` mints `record_anchor` and the rest. The mutant reproduces exactly the finding it names, so
  G-PSC has real teeth on the property.

It is surgical (narrows only the CLASS the guard asks against), which is the point: `24REC-P18`'s
fully-tableless subject stays refused, so G-MST stays green — confirming the two units are distinct, consistent
with r100/r101 and pass 130.

**⚠️ Vacuous-pass trap re-observed (recorded for the next prover):** `go test -run TestGPsc …` and `-run
TestGPsc_…` both print `ok … [no tests to run]` — a GREEN that ran nothing, because the test is
`TestGPSC_ATableNamedRecordIsNotTheRecordSchema` (upper `PSC`). Always confirm the exact test name; a mistyped
`-run` is a silent vacuous green.

## (b) Tripwires — ALL FIVE RE-PROVEN BY EXECUTION THIS PASS. T5 STALENESS CURED.

The full deterministic `just tripwire` recipe ran GREEN — every index line printed its own OBSERVED count
(`deterministic subset GREEN`). The load-bearing results:

- **T5 no-unauthenticated-file-read — GREEN BY RUN (1/1 EXECUTED).** This was flagged NOT-RUN for passes
  125→130 (rising staleness); **executed this pass.** `./gates/STORE/ TestGStoreI_TraversalTagFailsClosed`
  (the 24SEC-1 `parseTag→manifestPath` traversal, all four public methods driven, escape refused). Extended the
  template to the current loopback surface: all 14 `/v1/*` product routes go through `s.product`→`s.tokenOK`
  (per-run Bearer token); the content readers `handleLibrary`/`handleTransparency` resolve via internal store
  queries (`Retrieve`/`Query`), **not** client-supplied paths — no request→FS-path read primitive there. The
  one client-string→path is `handleProvisionIngest`'s `corpus_dir` → `exec bash ingest.sh` (a token-gated
  write/ingest during online provisioning, not a read-back to the caller).
- **T4 record append-only — GREEN BY RUN.** surface (`TestG22a_RecordIsAppendOnly`) + EFFECT
  (`TestG22g_RecordRefusesRawDML`) + tamper-EVIDENT DDL (`TestG_L22h_` 5/5).
- **T1 seal-fails-closed — GREEN BY RUN.** EPHEMERAL twins `TestG_L23[abcd]_` compiled, **codesigned**
  (identity present on this box) and ran 4/4; plus persistent custody / wrap / loader-reopen refusals and the
  zeroize-plaintext family, all green.
- **T2 sandbox-denies-network — GREEN BY LIVE ENFORCEMENT (non-vacuous).** `go test -tags 'gate livegate' -run
  TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` → `PASS 0.08s`. Verified NOT vacuous: the test asserts the
  control listener is reachable **directly** first (positive control, `:31`), uses `generousLimits()` not a
  zero `Limits{}` (`:48`, avoids the empty-outcome vacuity trap), and fails if the sandboxed code REACHES the
  listener (`:57`) — real enforcement, not profile-text.
- **T3 provenance-never-launders —** wire GREEN by run (`TestG12g_SandboxProvenanceIsComputedOnly`); **tier
  LIVE GREEN by run this pass** (`go test -tags 'gate livegate' -run TestG13e ./gates/L1.3/` →
  `TestG13e_MlxLabelledSwapStillRefused PASS 1.59s`, executed not skipped). **The ORIGIN half stays OPEN as
  `24GROUND-P4`** (the F1 class-upgrade in `attribute.go` — a claim upgrading to `measured` while contradicting
  its lexically-nearest chunk; `attribute.go` untouched since pass 127, not re-driven this pass). That is a
  known recorded OPEN row, not a new finding: **the tripwire guards the provenance WIRE, nothing guards the
  provenance ORIGIN.**

The LIVE/unbuilt block (`sandbox-denies-network` via the recipe, the provision LIVE arms, the opaccess-runtime
arms) is honestly marked unreachable-per-round by the recipe and NOT claimed. I ran the two the recipe parks
that this box can in fact enforce (T2, T3-tier) directly.

## §4b intent pass (light — no new tier landed since pass 127's deep pass)

`docs/00-PRODUCT.md` re-read FROM FILE, not memory. The delta is a reviewer acceptance of my own arc's fix; it
adds no capability. The record-fault family (`P15`→`P19`) traces to `docs/00 §3`: the record is append-only and
the box "tells the truth about … what it has never actually done" — and to the §2 REPORT/ANSWER invariant that
a recovery act must never launder a lost store into "attests." The P17→P18→P19 arc is one law — *an act must
not create the artefact it adjudicates* — narrowed three states along one axis; that is a correction TOWARD
intent, not accretion away from it. No drift candidate. My working summary of the intent matched the file (no
prover self-drift to report). The standing scope question — does `docs/00`'s *"recover"* cover the new
`-repair-record-anchor` capability class (24REC-P15 (a)) — remains DAVE'S, already recorded r96; not re-filed.

## Probe classes run this pass (the guard on my own blind spot)

1. Product-change delta since last sound audit (`git diff --stat 8c70644d..HEAD -- '*.go'` — empty).
2. New-artefact soundness by RUN (r101 mutant green-before / red-after, disposable clone).
3. Loopback API request→resource-derivation sweep (auth middleware + every handler's path-derivation) — the T5
   template extended to the current 14-route surface.
4. Tripwire re-execution — all five, including two LIVE enforcement runs (T2 network, T3-tier).

**BLIND-SPOT NOTE:** the delta is one reviewer-acceptance commit with zero product change, so a low finding-rate
is EXPECTED and is NOT evidence of universal soundness. The distinctive value of this pass over 128/129/130 is
that **T5 was actually executed** after three passes flagged as not-run, and the full tripwire suite + both LIVE
tripwires this box supports were re-proven green in one round.

## Teardown

`/tmp/p131` and its one applied-mutant run torn down. Live tree carries only this findings file and the
`AUDIT-LOG.md` entry. `OPEN-FINDINGS.md` unchanged (no finding; Status is Dave's).
