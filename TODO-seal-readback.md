# TODO — gates/seal-readback (24SPILL-P38)

**Unit:** `gates/seal-readback`, gated by REVIEWER r79 at `30341e59`, gate-first, four arms.
**Finding:** `OPEN-FINDINGS` `24SPILL-P38` (HIGH) — ⭐ *the seal certifies the table of contents, not the book.*

**STATUS: BUILT. All four arms green. `REPORT-seal-readback-builder.md` written. The reviewer's mutant pass
is what makes green sufficient — I cannot declare this done.**

## 0. Orientation — executed, verbatim

```
git symbolic-ref --short HEAD                       main
./scripts/mutants.sh --exam-residue                 rc=0, no output (CLEAN)
git status --short                                  clean
go test -tags gate -count=1 ./gates/seal-readback/  FAIL 69.854s — a/1, a/2, d RED; b, c green
```

Agrees with `REVIEW-r79` §2 exactly. Re-ran rather than inherited.

## 1. The gap — two INDEPENDENT halves

- **H1 (§2 P1 ∧ P2)** the certification's DOMAIN is the schema pages. `G-RBK-a/1`, `G-RBK-a/2`.
- **H2 (§2 P4)** every reader hands over sqlite's sentence. `G-RBK-d`.
  ⚠️ **H1 does not fix H2** — `Seal`'s frozen join order writes the corrupt artefact anyway, so the readers
  are still reached. **Measured: after H1 alone, `G-RBK-d` was still RED.**

## 2. State — ALL DONE

| # | item | state |
|---|---|---|
| 1 | H1 `certifyImageReadsOut`, ADDED beside the membership test, never replacing it | ✅ |
| 2 | H2 `engine_words.go`, a second seam, text REPLACED not wrapped | ✅ |
| 3 | the anchor-preserving reshape (H-r46-1 / r74) | ✅ `6fd21f9a` |
| 4 | §6.1 the coverage fraction, SWEPT | ✅ **0/130 → 130/130**, 0 laundered |
| 5 | §6.3 the cost at two sizes | ✅ 366 µs @160 KB · 18.56 ms @4.61 MB (**~4.0 ms/MB**) |
| 6 | §6.4 the scratch peak | ✅ sampled 2.00×, `sealScratchCopies = 2` unmoved, no leftovers |
| 7 | §6.5 the honest case by CADENCE | ✅ **0 refused of 200** over 5 distinct images |
| 8 | §6.6 the reader census, BOTH halves, real producer | ✅ 8 refusals, **0 speak for the engine** |
| 9 | §6.2 the neighbouring units | ✅ **9 units, all green individually** |
| 10 | the rot census × 3 (pre-fix worktree, mid, final) | ✅ **my fix rots NOTHING** |
| 11 | the EFFECT sweep (`--apply-all` × 3 units) | ✅ seal-corpus 5/5 · record-custody 4/4 · seal-image **4/5** |
| 12 | `REPORT-seal-readback-builder.md` | ✅ |

## 3. Traps that FIRED this pass (paid for, all in the REPORT §7)

- 🚨 **`H-r56-6` FIRED AT SCALE.** `--verify-applies` over a DIRTY tree reported **60+ rotted mutants across
  ten units**. The identical sweep on a clean tree reported **one**. ⭐ *A rot report taken over uncommitted
  work is not a rot report.* **Commit, then sweep — every time.**
- 🚨 **`docs/04` #5 FIRED ON MY OWN PROSE.** `gates/L2.2`'s `g22c` mutates the first occurrence of `Query`'s
  lower-bound guard and greps to prove it is gone. A comment of mine quoted that line verbatim; the grep
  found the PROSE and the mutant refused to apply over a mutation that had applied perfectly.
  ⭐ **A GREP CANNOT TELL CODE FROM PROSE — AND A BUILDER'S COMMENT IS PROSE.**
- 🚨 **THE MUTANT RUNNER'S TREE RESTORE ATE THIS FILE MID-RUN.** `--apply-all` restores the working tree and
  destroys uncommitted changes to **any tracked file**, `TODO-`/`REPORT-` included. **Commit before every
  runner invocation** — the same rule `H-r56-6` already requires.
- ⭐ **`--verify-applies` is the ONLY channel that sees a comment-induced rot**, and only `--apply-all` sees
  rot by EFFECT. Both were needed this pass and each found something the other could not.

## HOLES

All ten are in `REPORT-seal-readback-builder.md` §7, which is the copy the reviewer reads.

- **`H-rbk-1`** — `G-RBK-b`'s foreign-index sub-arm cannot red the fix it is written against (`gradeP1`'s
  `case o.sealRefused` logs IN CONTRACT). **Limit of the arm, not a request to change it.**
- **`H-rbk-2`** — 🚨 `gates/seal-image`'s `g-img-b` is now **VACUOUS**. **MEASURED twice** — single `--apply`
  and the whole-unit `--apply-all`. REVIEWER lane; `gates/` is not mine to repair.
- **`H-rbk-3`** — 🚨 `gates/seal-absence`'s `g-abs-d` was **ALREADY ROTTED before this pass**, measured in a
  worktree at `2ec25af5`. The rot debt was recorded as ZERO at r74; **it is not zero.**
- **`H-rbk-4`** — the certification is O(image); ~**4.0 ms/MB** with a populated FTS index vs the prover's
  ~0.6 ms/MB. A 1 GB mission pays ~4 s at every shutdown. Do NOT answer it with a threshold.
- **`H-rbk-5`** — `Store.Query` still returns rows AND the error together (parked by CONTRACT §5), and the
  sanitised sentence makes that pair *less* conspicuous, not more.
- **`H-rbk-6`** — the dirty-tree rot report. **`H-rbk-7`** — `docs/04` #5 on my own comment.
- **`H-rbk-8`** — 8 of 9 neighbour gates `FAIL` in a batch and `ok` singly, same HEAD. Cause not isolated.
- **`H-rbk-9`** — this unit cannot see a size threshold above **268 KB** (its fixture image is 274 432 B), so
  the owed `…-skipped-when-the-image-is-large` mutant is invisible for every threshold worth writing. The
  contract invited exactly this; **the repair is a larger fixture and it is the reviewer's.**
- **`H-rbk-10`** — the runner's tree restore destroys the builder's uncommitted notes.
