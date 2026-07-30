# PROVER PASS 52 — HEAD `732d8385` (2026-07-30)
## The refusal is real, and it is scoped one level below the loop that runs it

**Range `572ebf26..732d8385`** — the reviewer's `651c4521` (G0.3e/f/g) and the builder's r17 (`4d4ebe43`,
`5549c3f9`, `a785d837`, `414e387b`, `732d8385`). **Zero production Go, again**: the whole delta is
`scripts/mutants.sh` (+340) and three new `gates/D0` gates. So this pass is aimed at the instrument, which is
where the round put its work.

Round 17 built a genuine control. `tree_sig` is a real fingerprint, the two-observation design (porcelain for
the index/worktree split, `git diff HEAD` for content) genuinely sees what neither half sees alone, and
`--no-renames` at all four dirty-set sites genuinely closes 24RUN-P4's destruction. **I could not break any of
those.** What I broke is the sentence around them: *"both sweeps STOP rather than mutate on"*, and *"the
restore is total"*.

---

## 24RUN-P6 (HIGH) — the tree-damage stop is per-UNIT, and the damaged unit leaves NO trace in the census the project reads

**Where.** `scripts/mutants.sh:802-808` (`coverage_and_rot`, the rc-4→rc-1 collapse) × `:269` and `:277-284`
(`verify_applies`' stop, which is inside the per-unit loop) × **`justfile:79-86`** (the tree-wide loop —
`case "$?" in 0) ;; 2) refused=… ;; *) fail=1 ;;` and then **`done`**) × `:1470-1475` (the `--verify-applies`
dispatch arm, the one route that does preserve rc 4).

**The property claimed.** `mutants.sh:12-14`: *"EXIT 4 is distinct and means THE WORKING TREE WAS NOT RESTORED
… It is not a coverage finding; it is lost source."* `:277-279`: *"TREE DAMAGE IS NOT [a fact about one
mutant] … Stop, with a code of its own."* `restore_tree:1368`: *"**REFUSING TO MUTATE ANY FURTHER**."*

**The effect measured.** In a clean clone of HEAD I made the tree damaged the way an ordinary operator does —
one staged edit (`git add README.md`) — and ran the justfile's own loop body over the first three units in the
justfile's own order:

```
STAGED BEFORE: M  README.md
########## UNIT gates/D0 ##########
STOPPED in gates/D0 after 1 of the recorded mutants: THE WORKING TREE WAS NOT RESTORED.
  … the remaining mutants in this unit were NOT run …
mutants: NOT judging the coverage of gates/D0 — the tree is not what it was (see above).
### rc=1
########## UNIT gates/L0/l01 ##########
all 3 recorded mutant(s) in gates/L0/l01 still apply
all gates in gates/L0/l01 have a recorded mutant that still applies
### rc=0
########## UNIT gates/L0/l02 ##########
all 3 recorded mutant(s) in gates/L0/l02 still apply
all gates in gates/L0/l02 have a recorded mutant that still applies
### rc=0
LOOP END fail=1 refused=0
STAGED AFTER:  M README.md
```

Three separate defects sit in that transcript.

1. **THE STOP DOES NOT REACH THE LOOP THAT RUNS THE SWEEP.** `verify_applies` breaks out of *its* mutant loop
   and `coverage_and_rot` declines to judge *that* unit — and then returns to `justfile:81`, which files the
   result under `*) fail=1` and **carries on to the next unit**. The runner says *"REFUSING TO MUTATE ANY
   FURTHER"* and six mutants later it has mutated further. In the real `just mutants` that is the remaining
   ~32 units and ~300 mutants, each applied to the tree the runner has just declared it cannot vouch for, and
   each printing a clean verdict.

2. **THE DISTINCT EXIT CODE IS COLLAPSED ON THE ONLY ROUTE USED TREE-WIDE.** Measured on the same trigger,
   same unit, same commit:

   | route | exit |
   |---|---|
   | `mutants.sh --verify-applies gates/D0` | **4** |
   | `mutants.sh --verify-coverage gates/D0` | **1** |

   `just mutants` uses `--verify-coverage` (`justfile:80`). rc 1 is the code an ordinary uncovered gate
   returns, and per this project's own standing note **`just mutants` exits 1 before and after any normal
   pass** — so at the tree-wide level the code carrying *"lost source"* is the code that means *"Tuesday"*.
   The comment at `:801` calls this *"A finding, not a refusal — rc 1 — because something WAS observed and it
   was bad"*; the distinction it is protecting (refusal=2 vs finding=1) is real, but it spends the one
   signal that distinguishes **lost source** from **an uncovered gate**, which is the larger of the two
   distinctions and the one `:12-14` was written to make.

3. **AND THE DAMAGED UNIT EMITS NOTHING TO THE CENSUS.** This is the half that makes it HIGH.
   `coverage_and_rot` returns at `:808` *before* `verify_coverage` runs, so no `MISSING` line is ever printed
   for that unit. Measured — `grep -c MISSING` over the three captured unit logs: **`gates/D0` 0**, `l01` 0,
   `l02` 0. All **40** of `gates/D0`'s gates went unjudged, and the output is byte-indistinguishable *in the
   MISSING set* from a unit where all 40 are covered. This project's standing instruction is
   **"MEASURE THE COVERAGE DELTA, NEVER THE EXIT CODE"** — diff the `MISSING` sets between rounds. A round
   that damages the tree in unit 1 therefore reports, through the exact instrument the project prescribes,
   *no coverage regression at all*. It is 24RUN-P5's shape one layer up: **a fact that cannot reach the line
   everyone reads is a fact nobody reads.**

**Why the gate and its mutant both missed it.** `G0.3e`/`G0.3f`/`G0.3g` are `gates/D0` tests that invoke the
runner **on a synthetic unit** — one gatesdir at a time, which is the correct attribution discipline
(H-p4-5) and is exactly why it cannot see this. The defect is not in any single-unit invocation; it is in the
`for` loop in the **justfile**, which no gate in `gates/D0` calls and no mutant in `gates/D0/mutants/` can
mutate. The builder verified the per-unit stop and reported it as *the* stop. `docs/06` §0: the observation
was made at the level the mechanism was written at, not at the level it is used at.

**Reachability / blast radius.** Live today. The trigger I used is not exotic — it is one `git add`, and the
existing gotcha *"`--verify-applies` over a DIRTY tree reports false ROT tree-wide — COMMIT FIRST"* is a
process mitigation that this defect now silently depends on. Consequence is not lost source (that is
24RUN-P7); it is that **a whole unit can drop out of the coverage census with no MISSING line and an exit
code the project is told to ignore.** Under a genuinely persistent destructive mutant class — 24RUN-P4's
rename shape, which was in this tree until four commits ago — the loop repeats the destruction once per
remaining unit.

**Shape of the fix — a property, not code.** *A tree-damage verdict must terminate the tree-wide sweep, not
the unit sweep, and must be distinguishable from an ordinary coverage failure in both the exit code and the
census output.* Two sub-properties worth gating separately: (a) given a damage event in the first unit of a
multi-unit sweep, **no mutant in any later unit is applied**; (b) a unit that was not judged is **named in
the census output** as unjudged — the reader diffing MISSING sets must be able to tell "no gates missing"
from "no gates examined". Note (b) is the general form of a bug this loop has now hit twice.

---

## 24RUN-P7 (MED) — the restore is not total: it destroys the index/worktree split of every dirty file, including files no mutant touched

**Where.** `scripts/mutants.sh:1311-1320` (`restore_tree`: `rt_c` is the **entire** `git diff HEAD` dirty set,
and each path gets `git checkout "${rt_base}" -- "${rt_p}"`, which rewrites **index and worktree**) ×
`:1231-1240` (`snapshot_dirty`, which copies **worktree content only** — no record of index state is ever
taken) × `:1348-1353` (the copy-back, worktree only) × `:1220-1229` (`tree_sig`, which correctly detects the
result).

**The property claimed.** Commit `4d4ebe43`: *"builder: **the restore is total**, and the runner asserts it."*
`tree_sig`'s own header, `:1204-1206`, names the exact state at issue: *"the INDEX/worktree SPLIT. The
operator's staged-new file coming back as `??` where it went in as `A ` is work this runner lost."*

**The effect measured.** Isolated, in a scratch repo, the restore sequence exactly as `restore_tree` performs
it (`git checkout HEAD -- f.txt`, then `cp` the snapshot back):

```
before:  MM f.txt      staged blob: "STAGED version"     worktree: "WORKTREE version"
after:    M f.txt      staged blob: "HEAD content"       worktree: "WORKTREE version"
```

The worktree content is returned byte-for-byte — that half works. **The staged version is gone**, reverted to
HEAD, and it was never committed and never snapshotted, so nothing in the runner holds a copy. Reproduced in
the real clone at HEAD through the real runner (transcript in 24RUN-P6 above): `M  README.md` → ` M
README.md`.

**The part that widens it.** `rt_c` is not the set of paths the *mutant* touched — it is every dirty tracked
path in the repo. The mutant that destroyed my staged `README.md` was `gates/D0/mutants/g01-break-run.sh`,
whose entire payload is `perl -pi -e ... scripts/run.sh`. **It never touched README.md.** So the blast radius
is *any* staged work anywhere in the checkout, destroyed by the first mutant of the first unit regardless of
what that mutant targets.

**Why the gate and its mutant both missed it.** `G0.3e` was built and measured against `restore_tree`'s
*content* obligations — modify, create, move — over a tree whose dirtiness is unstaged. Staged-but-uncommitted
state is the one shape `snapshot_dirty` has never modelled, and because `tree_sig` *does* detect it, the round
read the resulting refusal as the control working rather than as the restore failing. **Detection is not
restoration.** The assertion half of r17 is sound and is what let me find this; the restore half is what the
commit title claims and it is false. (This is also, honestly, a pre-existing destruction that r17 made
*visible* for the first time — the defect is old, the claim is new.)

**Reachability / blast radius.** Live. Mitigated in practice by the standing "COMMIT FIRST" gotcha, which is
process, not mechanism. Post-r17 the operator now at least gets a loud refusal after the loss rather than a
silent one — but the loss is already done, and per 24RUN-P6 the sweep then continues.

**Shape of the fix — a property.** *A tracked path that was staged before the pass is staged, with the same
blob, after it.* The honest alternatives are to record index state as well as worktree content (the snapshot
is currently half a snapshot), or to **refuse before mutating** when the tree carries staged work — a
precondition rather than a post-mortem. Worth the reviewer noting that a refusal-before is gateable with the
same fixture as the refusal-after, and is the one that does not lose the work.

---

## 24RUN-P8 (LOW) — `tree_sig`'s untracked carve-out is justified by an argument that fails for any mutant that also touches a tracked file

**Where.** `scripts/mutants.sh:1211-1218` (the `--untracked-files=no` rationale) × `:1221` (the observation).

**The property claimed.** *"An untracked path is not something restore_tree can be held responsible for: a
mutation that creates one is invisible to `git diff HEAD`, **so it is already refused as a NO-OP one check
earlier**."*

**The effect measured.** A one-mutant synthetic unit whose mutant edits `scripts/run.sh` (so the mutation is
emphatically not a no-op) **and** creates `LITTER.txt` and `LITTERDIR/x.txt`:

```
all 1 recorded mutant(s) in gates/AAP still apply
rc=0
after: LITTER.txt   LITTERDIR      <-- both still present
tracked state: (clean)
untracked:  ?? LITTER.txt   ?? LITTERDIR/
```

The no-op check tests the **whole mutation's** tracked diff, not each created path, so it does not fire; and
neither `rt_c` (which is `git diff HEAD`, blind to untracked) nor `tree_sig` sees the creations. Clean verdict,
litter retained.

**Assessment, stated honestly.** The *decision* may well still be right — the header's second reason (gates/D0's
own tests create untracked scratch units under the repo root, and a fingerprint that reads untracked state
would trip on the exam observing itself) is sound and I did not falsify it. What is false is the **first**
reason, and it is load-bearing in the text: the no-op check does not cover this case. Blast radius is
accumulated litter, not lost source; `git commit -a` does not sweep untracked files, though `git add -A`
does. Filed LOW and mainly so the carve-out rests on the argument that survives.

---

## CLEARED — what I could not break

- **`tree_sig` as a fingerprint.** The two-observation design does what its header says. I confirmed the
  porcelain half catches a pure index/worktree-split change with byte-identical content (24RUN-P7's shape),
  which no content digest of any kind could see. The stated justification for each half is measured-true.
- **`--no-renames` at all four sites.** 24RUN-P4's destruction is genuinely closed. `git mv`-shaped mutation:
  source now appears in the dirty set, is restored from base; destination is deleted by the created-path arm.
- **`restore_tree`'s created-path arm against the snapshot.** The third term (`[ -f "${rt_sd}/${rt_p}" ]`
  → `continue`) correctly protects the operator's own staged-new work from the deletion arm.
- **File→directory replacement** of a tracked path: `git checkout <base> -- <path>` restores it cleanly,
  rc 0, status clean. Not a damage shape.
- **Staged deletion** (`git rm --cached`) of a tracked file: appears in the dirty set, restored cleanly.
- **`apply_all`'s damage path.** rc 8 → `damaged=1` → `break` → the `MUTANT PASS ABORTED` banner → `exit 1`.
  `--apply-all`/`--apply-live` take a single gatesdir and are **not** looped tree-wide anywhere in the
  justfile or `drive.sh`, so 24RUN-P6 does **not** reach them. The exit code is nonetheless the same `1` as
  an ordinary failed pass — noted, not filed, because the banner is unmissable and the pass does stop.
- **Damage arising inside `verify_coverage` rather than `verify_applies`**: not reachable, because
  `applies_cached` memoises per mutant-content hash and `verify_applies` sweeps the same `*.sh` set first.
- **The subshell-pipe restore loops** (`:1313`, `:1349`): variables set inside are lost as always, but the
  sig check at `:1359-1373` sits outside them and catches the consequence. The design absorbs it.
- **Tree state at HEAD.** `just gates` — **52 ok / 1 FAIL**, the FAIL being `TestA03_NoTestOnlyExports` with
  **14** ledger symbols, unchanged. The builder's r17 tree claim reproduces exactly.

## TRIPWIRES (§3)

- **Seal fails closed** — deterministic subset GREEN via `just tripwire`; the LIVE/SE twins
  **unreachable-by-prover**, as for this loop's entire automated history (`24TRIP-P11`'s shape).
- **Sandbox denies network** — **unreachable-by-prover** (LIVE, `L1.2/TestG12a_NetworkDeniedByEnforcement`).
- **Provenance never launders** — deterministic half GREEN; the tier arm (`L1.3/TestG13e`) LIVE,
  **unreachable**.
- **Record append-only** — GREEN.
- **No unauthenticated file read on loopback** — `gates/STORE` GREEN; **caveat unchanged and it is the
  load-bearing half: `24SEC-2` is still live.**

**Standing tripwire staleness finding, restated:** tripwires 1 and 2 have never been genuinely proven by any
automated pass in this loop's history. That is itself the finding.

## PROBE CLASSES RUN

**NEW this pass:**
- **Take the round's own headline sentence and ask at which LEVEL it is true.** "Both sweeps stop" was
  measured at the function; the sweep that runs is the justfile loop above it. The gap between *the level a
  control is written at* and *the level it is invoked at* is a whole probe class, and `gates/D0`'s
  single-gatesdir discipline structurally cannot enter it.
- **Ask what the ERROR path emits to the CENSUS, not just what it returns.** A route that returns early
  before the reporting step contributes nothing to the set the project diffs — silence that reads as success.
- **Trigger the new control the way an ordinary operator would**, not the way the finding that motivated it
  did (one `git add`, not a crafted rename). A control whose only measured trigger is the original exploit is
  a control measured once.
- **Distinguish DETECTION from REPAIR when a round claims both.** r17 asserts and restores; the assertion
  passes, the restore does not, and the passing assertion is what makes the failing restore visible.
- **Read a justification's clauses separately and falsify each.** `tree_sig`'s carve-out has two reasons; one
  is false and one is sound, and the conclusion survives on the second alone.
- **Two-arm exit-code table across routes to the same event** (`--verify-applies` 4 vs `--verify-coverage` 1).

**REPEATED:** synthetic one-gate/one-mutant unit for attribution · scratch-git-repo isolation of a single
git primitive before reasoning about it · tree-wide `just gates` on a committed tree · tripwire execution ·
reading the builder's own header and commit titles as a blind-spot map.

**NOT RUN, named:**
- `24SCRATCH-P1`'s cross-uid read — **ELEVENTH** pass. A missing capability, not a to-do.
- The LIVE seal/SE twins, the sandbox enforcement arm, `gates/D0` under `--apply-live`, six of eight
  `24TRIP-P11` parked LIVE entries, the true-OOM regime.
- The four pass-49 and two pass-50 rows, and `24HOME-P1`/`24MUT-P8` — **deliberately**: production Go is
  byte-identical since `111fcac7`, so each stands exactly as filed.
- **§4b (the intent pass) — NOT owed this pass.** Run in full at pass 51 against `docs/00` from the file;
  the delta since is 340 lines of one shell script. Next full §4b when a tier lands or in ~2 passes.
- A full `just mutants` tree-wide run under a damage trigger. The three-unit measurement establishes the
  loop's behaviour from the justfile's own loop body; running all 33 units would have added ~300 mutant
  applications and no new information. **Stated so the bound is visible rather than implied.**

## PROCESS

Work done in a disposable `/tmp/pv52` clone plus two scratch git repos; every probe unit, mutant and mutation
torn down and the clone verified `git status` clean at `732d8385`. Live-tree execution limited to `just gates`
and `just tripwire`. Three rows appended to `OPEN-FINDINGS.md`, all **REVIEWER lane**; `Status` untouched —
that is Dave's.
