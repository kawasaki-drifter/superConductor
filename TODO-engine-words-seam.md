# TODO — `gates/engine-words-seam` (24SPILL-P43) + `H-r81-1`

**Unit taken:** `gates/engine-words-seam`, gated first by r81 at `f2042602`
(`REVIEW-r81-gate-24SPILL-P43-engine-words-seam.md`). `mutants/` is empty and that is correct.

**Orientation, measured at `f2042602`:**

| | |
|---|---|
| `git symbolic-ref --short HEAD` | `main` |
| `git status` | clean |
| `./scripts/mutants.sh --exam-residue` | **no output, rc 0 — no residue** |
| `go test -tags gate -count=1 ./gates/engine-words-seam/` | **RED**: `G-EWS-a` both sub-arms, `G-EWS-c`; `G-EWS-b` green |
| `go test -tags gate -count=1 ./gates/antipattern/ -run TestA04` | **RED — `H-r81-1`, not mine to have caused, mine to fix** |

---

## 1. The gap, against `CONTRACT.md` §2

`withheldEngineWords` (the seam) EXISTS and is correct. **What is missing is a set of CALL SITES.**
Today's seam call sites (measured, `grep -rn 'withheldEngineWords(' services/ cmd/`):

| site | file | on the seam? |
|---|---|---|
| `Store.Query` | `store.go:527` | ✅ |
| `Store.Retrieve` | `store.go:656` | ✅ |
| `Store.VerifyRecord` | `record_chain.go:680` | ✅ |
| `corpusCheckpoint` ×2 | `seal_corpus.go:269,272` | ✅ |
| **`Store.Append`** | `store.go:383` | ❌ **the finding** |
| **`Store.InstallAnchorKey`** | `record_chain.go:89` | ❌ (`CONTRACT` §6.4 asks explicitly) |
| **`Store.Close`** | `store.go:164` | ❌ |
| `Store.CorpusIndexCustody` | `corpus_index.go:416` | n/a — returns no error |

**The class was derived MECHANICALLY, not by grep** (`CONTRACT` §6.1): `reflect.TypeOf((*knowledge.Store)(nil))`
→ 7 exported methods — `Append`, `Close`, `CorpusIndexCustody`, `InstallAnchorKey`, `Query`, `Retrieve`,
`VerifyRecord`. The same mechanism the gate's own census uses, run against the product rather than the arm.

## 2. Ordered work

1. **[BLOCKING, red gate] `H-r81-1` — `gates/antipattern` `A04` is RED at HEAD.**
   `scripts/git-hooks/pre-commit:19-20`, two SILENT `|| exit 0` fail-opens introduced by `7e7d600e`
   (`24EXAM-P1`'s own enforcement half). The repair the file already knows: fail open if you must, but SAY SO
   on stderr, as `:40`–`:44` does. A red gate is a hard stop; clear it before anything else so every
   measurement below is taken over an honest tree.
2. **`Store.Append` onto the seam — the finding itself.** Outermost return, delegating body
   (`s.appendEnvelope`), matching the shape `Query`/`Retrieve`/`VerifyRecord` already use. NOT per-read:
   `anchorAgreementTx` alone has four reads that can carry the engine's words, and hand-listing them is
   `24SPILL-P43`'s own defect.
3. **`Store.Close` and `Store.InstallAnchorKey` onto the seam** — the rest of the class §2 P1 names. Neither
   is what the finding measured; both are members of the class the finding is about.
4. **Run the unit**; then the neighbours whose frozen arms read these messages: `gates/L2.2`,
   `gates/record-wiring`, `gates/record-custody`, `gates/seal-readback`, `gates/seal-image`, `gates/L2.1`.
5. **Measure the complement `CONTRACT` §5 names** — `*SealedStore`'s own exported methods — and report what
   it says rather than reasoning about it.
6. **`REPORT-engine-words-seam-builder.md`**, answering `CONTRACT` §6.1–§6.5 including the owed mutant.

## 3. What blocks what

- (1) blocks nothing technically but is a **red gate**, so it precedes committing anything else.
- (2) is the finding. (3) is the class (2) is a member of; doing (3) without (2) would be routing around.
- (5) is measurement only — it must not turn into a second finding's fix smuggled into this one
  (`CONTRACT` §5 scopes `*SealedStore` OUT deliberately).

## STATE AT `9bc8bc7d` — ALL SIX ITEMS DONE

1. ✅ `H-r81-1` — `A04` green (`e8d062ca`); both fail-open branches driven and read; A04 re-fired on a probe.
2. ✅ `Store.Append` on the seam, outermost return (`bad6ff87`).
3. ✅ `Store.Close` + `Store.InstallAnchorKey` too — and `InstallAnchorKey` was **measured leaking** on a
   page the gate never touches, so item 3 stopped being tidiness and became the finding's own law arriving
   inside the fix for it.
4. ✅ Unit green (all three arms); 15 neighbouring gates re-run serially, all `ok`; tree-wide
   `--verify-applies` = **1 rot**, `H-b82-1`, unavoidable and reported.
5. ✅ `*SealedStore` measured — **`ReopenCorpus` LEAKS** (`H-b82-4`), pinned by a two-directional baseline.
6. ✅ `REPORT-engine-words-seam-builder.md`, answering `CONTRACT` §6.1–§6.5 including the owed mutant,
   which was **measured** (`InstallAnchorKey` off the seam ⇒ all three arms stay GREEN).

## HOLES

- **`H-b82-1` — CONFIRMED BY THE TREE-WIDE SWEEP (the only rot in 82 gate dirs). SEAMING
  `InstallAnchorKey` ROTS A REVIEWER MUTANT, AND THERE IS NO PLACEMENT THAT DOES NOT.**
  `gates/seal-readback/mutants/g-rbk-d-the-records-own-verification-hands-over-the-engines-words.sh:70`
  asserts, AFTER its own mutation, that `record_chain.go` contains **zero** `withheldEngineWords(` call sites
  — *"this file had exactly one call site"*. `InstallAnchorKey` is defined in `record_chain.go:89`, so any
  honest seam for it makes that count 1 and the mutant **refuses to apply** (loudly — it is not vacuous).
  The sibling mutant `g-rbk-d-the-operators-record-read-…:51,72` already does this correctly with a
  BEFORE/AFTER count, which is the one-line repair; it is the reviewer's to land, not mine. Recorded so
  `H-r46-1`'s rot debt is a measured number and not a discovery.
- **`H-b82-2` — RESOLVED INTO `H-b82-4`: `CONTRACT` §5's first residual is OPEN, measured.**
  `*SealedStore` has 11 exported methods, 4 of them its own; `ReopenCorpus` hands over the engine's words
  through the promotion front door. Not fixed — §5 scopes it out by name and no gate grades it. Report §4.
- **`H-b82-3` — `Store.Query`'s `illegal base64 data at input byte 408`.** r81 §6.3 scoped it OUT of this
  unit and said *"it wants its own row and I cannot write one"*. `OPEN-FINDINGS` is Dave's; I cannot write
  one either. Parked here so it is not lost between two lanes that both cannot file it.
- **`H-b82-5` — the gate's DAMAGE-SITE set is a hand-written list of two pages** while its entry-point set
  is reflected over. The finding's law does not care which axis is sampled; the owed mutant is the proof.
- **`H-b82-6` — `CorpusIndexCustody` carries no sentence BY COMMENT.** Comments are not evidence; nothing
  asserts a finding's fields cannot carry an engine sentence into `.run/scd.log`. Different unit's property.
