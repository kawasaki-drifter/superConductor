# TODO — gates/seal-readback (24SPILL-P38)

**Unit:** `gates/seal-readback`, gated by REVIEWER r79 at `30341e59`, gate-first, four arms.
**Finding:** `OPEN-FINDINGS` `24SPILL-P38` (HIGH) — ⭐ *the seal certifies the table of contents, not the book.*

## 0. Orientation — executed, verbatim

```
git symbolic-ref --short HEAD                       main
./scripts/mutants.sh --exam-residue                 rc=0, no output (CLEAN)
git status --short                                  clean
go test -tags gate -count=1 ./gates/seal-readback/  FAIL 69.854s — a/1, a/2, d RED; b, c green
```

Agrees with `REVIEW-r79` §2 exactly.

## 1. The gap — two INDEPENDENT halves

- **H1 (§2 P1 ∧ P2)** the certification's DOMAIN is the schema pages. `G-RBK-a/1`, `G-RBK-a/2`.
- **H2 (§2 P4)** every reader hands over sqlite's sentence. `G-RBK-d`.
  ⚠️ **H1 does not fix H2** — `Seal`'s frozen join order writes the corrupt artefact anyway, so the readers
  are still reached. Measured: after H1 alone, `G-RBK-d` was still RED.

## 2. State — ALL DONE

| # | item | state |
|---|---|---|
| 1 | H1 `certifyImageReadsOut`, ADDED beside the membership test | ✅ `6fd21f9a` |
| 2 | H2 `engine_words.go`, a second seam, text REPLACED not wrapped | ✅ `59f9a320` |
| 3 | §6.1 the coverage fraction, SWEPT | ✅ **0/105 → 105/105**, 0 laundered |
| 4 | §6.3 the cost at two sizes | ✅ 504 µs @139 KB · 18.47 ms @4.19 MB |
| 5 | §6.4 the scratch peak | ✅ sampled 2.00×, `sealScratchCopies = 2` unmoved |
| 6 | §6.5 the honest case by CADENCE | ✅ **0 refused of 200** over 5 distinct images |
| 7 | §6.2 the neighbouring units | ✅ see `REPORT-seal-readback-builder.md` §6 |
| 8 | the rot census, before and after | ✅ **my fix introduces ZERO rot** |
| 9 | `REPORT-seal-readback-builder.md` | ✅ written |

## 3. Traps that FIRED this pass (paid for, recorded)

- 🚨 **`H-r56-6` FIRED.** A `--verify-applies` sweep over a DIRTY tree reported **60+** rotted mutants across
  ten units. The same sweep on a clean tree reported **one**. ⭐ *A rot report taken over uncommitted work is
  not a rot report.* Commit, then sweep — every time.
- 🚨 **`docs/04` #5 FIRED, ON MY OWN PROSE.** `gates/L2.2`'s `g22c` mutates the first occurrence of `Query`'s
  lower-bound guard and then greps the file to prove it is gone. A comment of mine quoted that line verbatim;
  the grep found the PROSE and the mutant refused to apply over a mutation that had applied perfectly.
  ⭐ **A GREP CANNOT TELL CODE FROM PROSE — and a builder's comment is prose.**
- ⭐ **`--verify-applies` is the ONLY channel that sees a comment-induced rot.** Nothing else would have.

## HOLES

All carried into `REPORT-seal-readback-builder.md` §7, which is the copy the reviewer reads.

- **`H-rbk-1`** — `G-RBK-b`'s foreign-index sub-arm cannot red the fix it is written against. **MEASURED.**
- **`H-rbk-2`** — 🚨 `gates/seal-image`'s `g-img-b` is now **VACUOUS**. **MEASURED with the runner.**
- **`H-rbk-3`** — `gates/seal-absence`'s `g-abs-d` was **ALREADY ROTTED before this pass**. **MEASURED** in a
  worktree at `2ec25af5`. The rot debt was recorded as ZERO at r74; it is not zero.
- **`H-rbk-4`** — the certification is O(image) and the honest number is **~4.4 ms/MB** with a populated FTS
  index, not the prover's 0.6 ms/MB. A 1 GB mission pays ~4.5 s at every shutdown.
- **`H-rbk-5`** — `Store.Query` still returns rows AND the error together. Out of scope by CONTRACT §5, but
  the sanitised sentence now makes the pair *harder* to notice, not easier.
