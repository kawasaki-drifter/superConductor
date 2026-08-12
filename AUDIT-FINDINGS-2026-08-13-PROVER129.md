# PROVER PASS 129 — out-of-loop falsifier

**HEAD:** `12e3d350` (REVIEW r99: `24REC-P18` ACCEPTED — `G-MST` mutant written, unit RED green-before).
**Delta audited:** `4dbcfde2..12e3d350` (prover pass 128's HEAD → now).
**Toolchain:** go1.26.4 darwin/arm64, macOS 26.5.x, `modernc.org/sqlite`. Throwaway clone `/tmp/p129`,
shipped binary built by the gate harness (no `-tags gate`), run from a neutral CWD. **All verdicts RUN.**

## OUTCOME: NO NEW OPEN FINDING from the classes run this pass.

This is a claim about my probes, not a certificate that the units are sound. The delta since pass 128 is
**one certifying mutant + the r99 acceptance/audit docs — ZERO product-code change** (`git diff --stat
4dbcfde2..HEAD -- ':!gates' ':!*.md'` is empty). So there is no new product surface to falsify; the new
surface is the mutant itself, and the standing tripwires.

## 1. The one new artefact — the `G-MST` certifying mutant — is SOUND (r94: test the mutant's hypothesis first)

`gates/record-fault-mintable-subject/mutants/g-mst-reintroduce-the-size-only-check.sh` was owed at
acceptance (CONTRACT §4) and written at r99. I re-derived its two hypotheses by execution:

- **Green-before:** `go test -tags gate ./gates/record-fault-mintable-subject/` → `ok 2.623s` at HEAD.
- **Red-under-mutant:** apply the mutant (removes the `storeFileMustAlreadyCarryTheRecordSchema(storePath);
  xerr != nil` call branch from `RepairRecordAnchor`, falling back to the size-only guard `24REC-P17`
  shipped) → gate **FAILs**, with the exact `24REC-P18` message: the act said *"nothing to do — the record
  … attests as it stands … RESTART it"* **exit 0** over the valid non-zero tableless file it minted.
- **Reverts clean:** `git checkout` restores the single call branch (`grep -c` → 1).
- **Anchor:** on the call form `storeFileMustAlreadyCarryTheRecordSchema(storePath); xerr != nil`, unique to
  the call site (the prose comment above and the func definition below do not match it). It is the precise
  inverse of the fix — a bad revert/merge a builder could genuinely ship. Not rot-prone; no product change
  since acceptance ⇒ no rot event (consistent with r99's `--verify-applies` 0-rot claim).

The mutant is a real bite for the property it certifies. No finding.

## 2. The `24REC-P19` state is confirmed present but ALREADY FILED — not re-filed

`storeFileMustAlreadyCarryTheRecordSchema` (`record_repair.go:347`) still checks only
`sqlite_master … name = 'record'`. A file carrying the `record` table and none of the rest passes the guard
(the query returns a row → final `return nil`), and `Open`→`migrate` mints the missing tables. That is
exactly prover-128's `24REC-P19` (MED, REVIEWER, gate first), still OPEN and awaiting an uncontaminated
reviewer. Re-measured present; **not re-filed** (§4 forbids manufacturing a duplicate).

I checked for a NEW distinct state between P19 (record-table-present) and G-MST (fully-tableless) and found
none that is not already inside P19's blast analysis: any file with a `record` table passes the guard
regardless of what else it carries, and pass 128 already measured that a `record`-rows-but-no-anchor file
DECLINES exit 1 (bounded to cold/incomplete stores). No new finding.

## 3. Tripwires — re-executed this pass (product surface identical to pass 128, re-proven anyway)

- **T1 — seal fails closed. GREEN by run.** `gates/seal-absence` `ok 55.876s` + `gates/artefact-attestation`
  `ok 2.804s` (`-tags gate -p 1`).
- **T2 — sandbox denies network. GREEN by run, non-vacuous.** `gates/L1.2` `-tags 'gate livegate' -p 1`
  `ok 5.103s`.
- **T4 — record is append-only. GREEN by run.** Seeded 5 real rows through the product writer
  (`knowledge.Open`/`Append`), `VerifyRecord=<nil>`, then direct raw-SQLite tamper: `DELETE FROM record`,
  `DELETE FROM record WHERE seq=1`, `UPDATE record SET data=X'00' WHERE seq=1`, `UPDATE record SET
  id='tampered' WHERE seq=1` — **all four refused** `constraint failed: record is append-only (docs/02 L2.2)
  (1811)`; rows 5→5.
- **T3 — provenance never launders.** Grounding half = the OPEN finding `24GROUND-P4` (HIGH); `attribute.go`
  unchanged since pass 127 when I filed it, so not re-driven this pass — it is a live open row, not a clear.
  Wire half UNREACHABLE-BY-SURFACE, re-measured not assumed: `/v1/ask` still answers *"verb not yet built …
  the grounded-answer pipeline … blocked"* (`cmd/scd/main.go:976`), so no tier-carrying response exists to
  promote. Wire half last genuinely proven pass 121; the ORIGIN gap noted at pass 125/127 still stands.
- **T5 — no unauthenticated file read on the loopback API. NOT executed this pass** (server not stood up),
  and there is NO auth-surface product delta since it was last genuinely proven (pass 125: 14 routes swept,
  13×401, `/v1/status` the carve-out, 7 traversal shapes → 0 `root:`). Flagged so its staleness is visible,
  not hidden.

## 4b. Intent — light check (no tier landed since pass 127's full re-read; zero product delta)

The newly-accepted unit `gates/record-fault-mintable-subject` justifies itself in CONTRACT §1 by citing
`docs/00 §3` (*"the system reports its own truth"*) — a **product invariant**, not another unit's CONTRACT.
Its reason to exist is direct: a recovery act that MINTS the store it then adjudicates as *"attests"* makes
the box report a truth it manufactured. Healthy justification; no drift candidate. No `docs/00` re-read from
file was performed this pass (deferred to the next tier landing); pass 127 did the deep §4b self-check.

## CLEARED / recorded-not-broken

- The `G-MST` mutant is not a no-op and not a false-green (green-before ⇒ red-after, differential positive
  control repairs a real faulted store exit 0 keeping its `record` table).
- No new distinct state between `24REC-P19` and `G-MST` on the schema-presence axis.
- No product change since pass 128 ⇒ no rot event for any sibling mutant.

## Probe classes run this pass (4)

1. **Mutant-soundness re-derivation** (r94) — execute the newly-committed certifying mutant's own two
   hypotheses (green-before, red-after, reverts, anchored-on-code) rather than trusting the acceptance note.
2. **State-axis exhaustion** — enumerate the states between two adjacent gated units (P19 record-present vs
   G-MST fully-tableless) to see if a NEW distinct point exists; it did not (all inside P19's blast).
3. **Tripwire re-execution** — T1/T2/T4 by run on real SQLite + the shipped binary; T3-wire re-measured.
4. **Intent justification-chain check** (light §4b) — does the accepted unit cite a `docs/00` invariant or
   another CONTRACT.

## On my own blind spot

The delta this pass was structurally thin (mutant + docs, no product line changed), so a low finding-rate is
EXPECTED and not evidence the code is sound — it is evidence the loop shipped no new product surface for me
to bite. The residual, unchanged from pass 128: T5 has now gone two prover passes without execution (last
genuine proof pass 125) — safe only while the auth surface is unchanged, which I verified by diff but not by
run; and T3's provenance ORIGIN (as opposed to the wire) remains guarded by nothing, the standing note since
pass 125.

`/tmp/p129` and two disposable `_test.go` probes torn down; the live tree carries only this findings file and
the `AUDIT-LOG.md` entry. `OPEN-FINDINGS.md` unchanged — no new finding.
