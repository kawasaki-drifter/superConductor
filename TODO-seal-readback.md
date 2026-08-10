# TODO — gates/seal-readback (24SPILL-P38)

**Unit:** `gates/seal-readback`, gated by REVIEWER r79 at `30341e59`, gate-first, four arms.
**Finding:** `OPEN-FINDINGS` `24SPILL-P38` (HIGH) — ⭐ *the seal certifies the table of contents, not the book.*

## 0. Orientation — executed, verbatim

```
git symbolic-ref --short HEAD                      main
./scripts/mutants.sh --exam-residue                rc=0, no output (CLEAN — no applied temp-mutant)
git status --short                                 clean
go test -tags gate -count=1 ./gates/seal-readback/  FAIL 69.854s
```

**The arms at HEAD, measured by me, not copied from `REVIEW-r79`:**

| arm | state | what it said |
|---|---|---|
| `G-RBK-a/1` (two bytes on a `record` leaf) | **RED** | `Close() <nil>` · boot opens · `Query` 57/60 + the engine's error · `VerifyRecord` refuses |
| `G-RBK-a/2` (two bytes on a `corpus_chunk` leaf) | **RED** | `Close() <nil>` · **the boot refuses** (`24SPILL-P28`'s corpus attestation) |
| `G-RBK-b/3,4,5` | green | the seal refuses the forged row and the dropped table; the foreign index costs nothing |
| `G-RBK-c` | green | the honest mission comes back twice |
| `G-RBK-d` | **RED** | `Store.Query` hands the operator `database disk image is malformed` |

Three arms red. That agrees with r79 §2 exactly.

## 1. The gap, stated as a property and not as a diff

`parseCertify` (`seal_image.go:336`) is `SELECT type, name FROM sqlite_schema` + a membership test on
`applianceDataTables`. **Its statement's DOMAIN is the schema pages.** Two bytes on any other page produce an
image that parses, declares both tables, and cannot be read out of — and every attestation is minted
correctly around it.

**Two independent halves are owed, and they are independent:**

- **H1 (§2 P1 ∧ P2) — the certification must be about the whole image.** `G-RBK-a/1`, `G-RBK-a/2`.
- **H2 (§2 P4) — no reader may hand the operator sqlite's own sentence.** `G-RBK-d`. ⚠️ **H1 does not fix
  H2**: `Seal`'s join order (§3.4, frozen) means the corrupt artefact is still written and still booted, so
  the readers are still reached. A fix that only lands H1 leaves `G-RBK-d` red.

## 2. The plan, in order

1. **[H1] the whole-image reading.** Add a structural reading to `parseCertify`, **ADDED beside the
   membership test and never replacing it** (§2 P3 — `DROP TABLE record` leaves a database `quick_check`
   answers `ok` over, measured by the gate's own fixture at line 679).
   - 🚨 **THE SPELLING IS THE FIX.** `PRAGMA quick_check` **does not fail — it returns prose in a ROW**
     (builder dry pass at `72147b87` §3.1). `QueryRow(...).Scan(&s); if err != nil` is 100 % blind while
     looking exactly like the fix. Read the rows, compare the VALUE, and refuse a zero-row answer too.
   - the refusal carries **none** of the engine's words and does **not** tell the operator to delete the
     artefact (§3.5, `imageRecoveryAdvice`).
2. **[H2] the readers.** Classify on `engineImageSentences` and **REPLACE** the text — ⭐ *a fix that only
   adds a wrapper leaves that sentence in place.* `Store.Query`, `Store.Retrieve`, `Store.VerifyRecord` at
   minimum; the corpus-extent read named in CONTRACT §1.2 as a **second seam** carrying it too.
   - ⚠️ **CENSUS FIRST, FIX SECOND.** ⭐ *A fix at one site is a hypothesis about a CLASS.* Drive the corrupt
     image through every exported reader and **measure** which ones speak for the engine, rather than
     patching the three the arm happens to inspect.
3. **[§6.1] the coverage fraction.** ⭐ The reviewer's r79 §7 puts this on this round: *"if the fraction is
   stateable it is gateable."* Measure it — mutate **every** page of a real mission image, and report, as a
   fraction, what the new reading detects of the acts that actually harm the mission.
4. **[§6.3] the cost, at two sizes, on this host.** A measurement, not a recommendation.
5. **[§6.4] the scratch peak.** Prove the new reading materialises no third copy — measure the working
   directory across the certification, do not reason about it.
6. **[§6.5] the honest case by CADENCE.** N honest shutdowns, refusals out of N. `H-dry75-3`'s law.
7. **[§6.2] the neighbouring units.** `gates/seal-image`, `gates/seal-checkpoint`, `gates/seal-corpus`,
   `gates/seal-space` — run and paste.
8. **`REPORT-seal-readback-builder.md`** with §6.1–§6.7 answered and the owed mutants judged.

## 3. Standing traps to honour (paid for by earlier rounds)

- ⚠️ **the mutant runner and any RAM-scratch probe must not run concurrently** (prover 109) — the collision
  presents as a PRODUCT refusal.
- ⚠️ **fixture volumes are never named `sc-`** ... except the gate's own already are (`/Volumes/sc-rbk-*`);
  my probes must not collide with `SweepOrphanedScratch`.
- ⚠️ `go test ./gates/L4/...` exits 0 saying nothing; `just gates` is red by design.
- ⚠️ end any script that mutates the tree with `go build ./cmd/scd` — a RED from a build failure is
  indistinguishable from a RED from the gate.

## HOLES

*(filled as they are found; this is the highest-value thing this pass produces)*

- **`H-rbk-1` — `G-RBK-b`'s foreign-index sub-arm cannot red the fix it is written against.** CONTRACT §4
  says it *"reds any fix that buys its whole-image reading by refusing everything it does not recognise"*.
  But `gradeP1`'s third case is `case o.sealRefused: t.Logf("IN CONTRACT")` — **a seal that REFUSES the
  foreign index is logged in contract and the sub-arm passes.** The only thing that reds an
  over-refusing fix is `G-RBK-c`, and `G-RBK-c`'s honest image contains no foreign index, so a fix with a
  correct whitelist of its own objects passes both. **TO BE MEASURED, not argued** — apply a deliberate
  over-refusal and run the arm.
