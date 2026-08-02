# REPORT — TRACKB-SEAL Session 1 (plaintext AT REST)

**Mode:** ATTENDED, operator-led (Dave). The loop is retired to scheduled-only (`docs/03` §7).
**Authority:** `docs/00` §1/§3 > `docs/02` > `SESSION-TRACKB-SEAL.md`.

---

## Exit criteria — status

| # | Criterion | Status |
|---|---|---|
| 1 | Census committed, every non-seal durable write ruled | **DONE** — `959fb547` |
| 2 | STAGE-P1 early return fixed, proven by driving `st == nil` | **DISCHARGED — no fix needed** |
| 3 | SPILL-P6 second logger closed | **DONE**, and one NEW disclosure found and closed |
| 4 | Standing detector GREEN and RED-provable | **DONE** — `2b179efc`, 3 arms, 2 mutants executed |
| 5 | `just tripwire` green before first and after last commit | before ✓ / after: pending |
| 6 | `./drive.sh 4` as scheduled falsifier after the fixes | pending |

## What the census found that the ledger did not

The brief named three members and said *don't trust the list*. Deriving the perimeter from the LINKER
(`go list -deps ./cmd/scd ./cmd/superd` → 25 packages, no build tags so the shipped default is in scope)
gave 32 write sites and 3 child-process writers.

- **STAGE-P1**: live in the brief's terms, but its line reference was stale (`main.go:370`, not `:175`) —
  and the defect itself was **already fixed**, at a different site: `ReopenCorpus`'s deferred shred
  (`sealed_open.go:112–134`, from 24COST-P1) runs on every exit including the `st == nil` ones.
- **SPILL-P1**: fixed, confirmed by reading as the brief directs.
- **SPILL-P6**: closed *at the named site*; the CHANNEL was not ruled — `.run/target.log` has 81 other
  `log.*` writers.
- **NEW — COMPUTE** (`CENSUS §4`): `job.py`, the model-generated code, plus the compute scratch, written to
  `$TMPDIR` — measured to be the same durable device as the sealed store — with `os.RemoveAll` (unlink, no
  overwrite), behind a `defer` no abnormal exit reaches, and named by **no zeroize half**.
- **NEW — the RECORD read path** (`CENSUS §5`): measured DISCLOSING a stored cell verbatim onto
  `target.log`.

## The three things worth remembering

1. **A census whose predicate excludes a member reports the class clean.** `gates/scan-destination`
   G-CELL-a *does* enumerate the record reads — and marks them "reported only — not a corpus read".
2. **A gate that observes a fixture observes the fixture's properties.** G-L23e claims a whole-volume
   canary scan and walks a `t.TempDir()` over an A03 zero-caller constructor.
3. **A fix's claimed coverage is a hypothesis.** Two defects in my own work were caught by driving it, not
   reading it — and one was a comment asserting coverage the code did not have.

## Owed to the reviewer (I did not touch `gates/` except the authorised unit)

- `24CANARY-P1` — G-L23e observes a fixture. Now has a working sibling in `gates/rest-plaintext`.
- **NEW** — `gates/scan-destination` G-CELL-a's census predicate is corpus-only; the record read path was
  outside it and was disclosing. Fixed in the product; the gate's perimeter is the reviewer's.

## The detector (criterion 4) — `gates/rest-plaintext`

Three arms, two recorded mutants, both EXECUTED. The matrix is the evidence that no arm subsumes another:

| | mutant A (main drops the half) | mutant B (half destroys nothing) |
|---|---|---|
| **G-REST-a** deterministic | GREEN | **RED** |
| **G-REST-b** half census (source) | **RED** | GREEN |
| **G-REST-c** live, shipped binary | **RED** | **RED** |

G-REST-a's GREEN under mutant A is not a weakness discovered late — it is the limitation `CONTRACT` §3
DECLARES, and the mutant is what proves the declared hole is real rather than rhetorical.

The live arm needs **hdiutil only, no Ollama**: it plants the artefacts the ingest path promotes rather
than provisioning through the embedder. A gate that needs a resident model runs on hardware days, and this
property has to be observable more often than that.

## Two defects in my own work, both caught by driving it rather than reading it

1. Wiring alone put `<root>/l12run-*/job.py` a **sibling** of the per-run tree, so the per-run shred missed
   the generated code — while the comment at the call site said it covered it. `sandbox.WithWorkBase` now
   rebases per run and the handler fails closed if it cannot.
2. A first draft added `NewRunnerIn`; with the rebase in place nothing in production called the zero-arg
   form, and **A03 immediately and correctly named `NewRunner` as a zero-caller export.** The second
   constructor was deleted rather than annotated. The A03 ledger is byte-identical to its baseline (14),
   verified by diff against a clean clone.

`G-REST-b` also failed on its own arithmetic before it ever saw a product defect (it required 2 appended
halves where `main()` composes 3 — `keyHalves` is SPREAD at the declaration, `ShredHalf` is APPENDED). Left
recorded in the code as the cheapest demonstration that the count is load-bearing.

## `gates/D0` `TestG03e2` — I caused it, and I mis-ruled it first

`gates/D0` went RED on `TestG03e2_RestoreDoesNotEatUncommittedWork`. **The cause was mine.**
`scripts/mutants.sh` COMMITS each mutation as `temp-mutant <name>` and resets afterwards; I killed a
`just gates` run mid-mutation — having carelessly launched two exam runs in one command block, the second
time this session the tree-mutating exam bit me — so `f8d53d9c temp-mutant g03e2-restore-reverts-to-head.sh`
stayed on main and every commit after it carried the mutation.

**What was live on main:** `restore_tree`'s snapshot copy-back — the arm that puts the operator's own
uncommitted work back after a mutation — replaced by `:`. The runner's protection against eating unstaged
work, disabled, in the shipped runner. G-L23e's lesson one directory over: the guard present and doing
nothing.

**Why every cleanliness check said the tree was fine.** The mutation was COMMITTED, so `git status
--porcelain` was empty and stayed empty across four of my own commits. ⭐ **A CLEAN `git status` IS NOT A
CORRECT TREE WHEN THE MUTANT RUNNER COMMITS** — the residue lives in HISTORY, which is exactly why D0 has a
residue detector that reads a RANGE rather than `git status`.

**And I ruled it wrong first, which is the part worth keeping.** I reported it as "not this session's —
main-repo-local state", on the evidence that fresh clones of `3ed2a74f`, `959fb547` and `2b179efc` all
PASSED while main failed 3/3. That comparison was sound; the conclusion drawn from it was not. **Every one
of those clones predates the residue commit**, so I had compared main against three trees that could not
contain the thing I was looking for. The bisect was right and its RANGE was short by the one commit that
mattered — the same defect shape as a census whose perimeter excludes the member that discloses, which this
session already found twice elsewhere.

Repaired in `scripts/mutants.sh` by an explicit unwind commit, matching this repo's precedent (`d42bb037`)
rather than rewriting history. `TestG03e2` passes after the repair.

## Owed to the reviewer (I did not touch `gates/` except the authorised unit)

- `24CANARY-P1` — G-L23e observes a fixture. Now has a working sibling in `gates/rest-plaintext`.
- **NEW** — `gates/scan-destination` G-CELL-a's census predicate is corpus-only; the record read path was
  outside it and was disclosing. Fixed in the product; the gate's perimeter is the reviewer's.

## The detector (criterion 4) — `gates/rest-plaintext`

Three arms, two recorded mutants, both EXECUTED. The matrix is the evidence that no arm subsumes another:

| | mutant A (main drops the half) | mutant B (half destroys nothing) |
|---|---|---|
| **G-REST-a** deterministic | GREEN | **RED** |
| **G-REST-b** half census (source) | **RED** | GREEN |
| **G-REST-c** live, shipped binary | **RED** | **RED** |

G-REST-a's GREEN under mutant A is not a weakness discovered late — it is the limitation `CONTRACT` §3
DECLARES, and the mutant is what proves the declared hole is real rather than rhetorical.

The live arm needs **hdiutil only, no Ollama**: it plants the artefacts the ingest path promotes rather
than provisioning through the embedder. A gate that needs a resident model runs on hardware days, and this
property has to be observable more often than that.

## Two defects in my own work, both caught by driving it rather than reading it

1. Wiring alone put `<root>/l12run-*/job.py` a **sibling** of the per-run tree, so the per-run shred missed
   the generated code — while the comment at the call site said it covered it. `sandbox.WithWorkBase` now
   rebases per run and the handler fails closed if it cannot.
2. A first draft added `NewRunnerIn`; with the rebase in place nothing in production called the zero-arg
   form, and **A03 immediately and correctly named `NewRunner` as a zero-caller export.** The second
   constructor was deleted rather than annotated. The A03 ledger is byte-identical to its baseline (14),
   verified by diff against a clean clone.

`G-REST-b` also failed on its own arithmetic before it ever saw a product defect (it required 2 appended
halves where `main()` composes 3 — `keyHalves` is SPREAD at the declaration, `ShredHalf` is APPENDED). Left
recorded in the code as the cheapest demonstration that the count is load-bearing.

## Open, and NOT caused by this session: `gates/D0` `TestG03e2`

`gates/D0` fails in the main working repository on `TestG03e2_RestoreDoesNotEatUncommittedWork`, which
reports `A gates/D0/fixtures/g03e-staged-new.txt` as an unrestored path.

**It is not this session's doing, and that was established by execution rather than assertion:** fresh
clones of the session-start commit `3ed2a74f`, of the census commit `959fb547`, and of this session's HEAD
`2b179efc` all **PASS**, run back to back. The main repository fails **deterministically** (3/3); clones
pass **deterministically**. So the cause is main-repo-local state that a clone does not inherit — it is not
tracked content, not `.git/info/exclude`, not assume-unchanged bits, and not `.git/exam-clean-point`
(copying that into a passing clone did not reproduce it). I did not identify it further and stopped rather
than keep pulling on a thread outside this session's property.

Consequence to state plainly: **the exam is not all-green in the working repository.** 63 units `ok`;
`gates/antipattern` is the standing expected-RED A03 ledger (unmoved, 14) and `gates/D0` is the above.
`docs/03` §7 classifies exam-integrity findings as RETIRED-MOOT while the loop is off, which is why this is
reported rather than fixed here — and it REOPENS on any loop restart, which criterion 6 is.

## Owed to the reviewer

- `24CANARY-P1` — G-L23e observes a fixture. It now has a working sibling in `gates/rest-plaintext`, but
  the row is still open and the gate still claims something it does not do.
- **NEW** — `gates/scan-destination` G-CELL-a's census predicate is *"the enclosing function reads a corpus
  table"*, so it enumerates the record read path and marks it "reported only". That path was MEASURED
  disclosing. Fixed in the product; widening the gate's perimeter is the reviewer's.
- **NEW** — `gates/D0` `TestG03e2` above.

### The residue dismissal — recorded here because nothing else records it

`./drive.sh 4` refused to start: the residue detector correctly reported `f8d53d9c` as BURIED (honest work
committed on top of it). A repair cannot remove a commit from history, so the tree being fixed does not
clear the incident — closing it is a deliberate act that costs **naming every residue the new bound
retires**.

Verified by hand before dismissing, because the tool requires none of it:

1. `f8d53d9c` touched exactly one file, one line (`scripts/mutants.sh`).
2. `scripts/mutants.sh` at HEAD is **byte-identical** to `2b179efc`, the last pre-residue commit.
3. The only surviving `MUTANT g03e2` strings are inside the mutant SCRIPTS under `gates/D0/mutants/`,
   where they belong.
4. `restore_tree`'s snapshot copy-back is live again.
5. The range `d42bb037..HEAD` contains exactly ONE `temp-mutant` commit — so naming one IS naming every.

```
sh scripts/mutants.sh --exam-clear --dismiss f8d53d9c16f0eb2f1432f14c7de3e5884a44aea1

EXAM CLEAN POINT RECORDED: d9364fb760bee62a10b6d8417cfecdc6a1298de0
  DISMISSED — named by this act, and therefore declared inspected:
    f8d53d9c16f0eb2f1432f14c7de3e5884a44aea1
      subject: temp-mutant g03e2-restore-reverts-to-head.sh
```

The tool's own words: *"Nothing durable records who dismissed these, when, or why: this output is the only
artefact there is."* Dismissed by Claude during TRACKB-SEAL Session 1, 2026-08-02, on the five checks above,
with `gates/D0` re-run FULLY GREEN (286 s) after the repair and before the dismissal.
