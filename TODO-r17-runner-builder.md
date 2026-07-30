# TODO — r17, the runner (`scripts/mutants.sh`), against `G0.3e` / `G0.3f` / `G0.3g`

*Builder pass, 2026-07-30. Base `651c4521`. Handover: `REVIEW-24RUN-P4-P5-24MUT-P9-gate.md` §11 — four
properties, in the reviewer's stated order.*

## 0. Starting state, measured not assumed

`go test -tags gate ./gates/D0/ -run 'TestG03e|TestG03f|TestG03g' -v` at `651c4521`:

```
--- FAIL: TestG03e_RestoreLeavesTheTreeAsItFoundIt
--- PASS: TestG03e2_RestoreDoesNotEatUncommittedWork
--- FAIL: TestG03f_ANoOpIsNotCoverageOnThePerGateRoute
--- PASS: TestG03f2_AnApplyingMutantIsStillCoverageOnThePerGateRoute
--- FAIL: TestG03g_ARotReachesMissingOnTheIdRoute
--- FAIL: TestG03g2_ARotReachesMissingOnThePerGateRoute
--- PASS: TestG03g3_NoRotStillReadsCovered
```

4 RED / 3 GREEN — byte-for-byte the REVIEW's §3 table. Every anti-vacuity arm is already green, so none of
the four reds is a runner that flags everything, and I am building against reds I have reproduced.

**The mechanism behind `24RUN-P4`, measured in a throwaway repo before writing a line** (git 2.50.1,
`diff.renames` unset ⇒ default true):

```
$ git mv a.txt b.txt
$ git diff HEAD --name-only                b.txt
$ git diff HEAD --name-only --no-renames   a.txt
                                           b.txt
```

That is the whole of it. `--name-only` prints the DESTINATION of a detected rename and nothing else, so the
source is never in the dirty set, is never checked out, and the destination — absent at base — is deleted by
`restore_tree`'s created-path arm.

---

## 1. Items, in the reviewer's order

### R17-1 — `restore_tree` is TOTAL, and the runner ASSERTS it *(G0.3e half 1; 24RUN-P4)* — **BLOCKS R17-4**

Two changes, and the second is the one that generalises.

1. **`--no-renames` on every `git diff HEAD --name-only` in this file.** Not "handle renames" — the fix is
   *never let git's similarity heuristic collapse two paths into one*, which is upstream of rename, copy and
   any future pairing heuristic. Sites: `snapshot_dirty`, `restore_tree`, `mutant_applies`'s self-mutation
   set, `apply_one`'s temp-commit set.
2. **A tree-identity fingerprint taken before the mutation and again after the restore; a mismatch is a hard
   refusal.** This is what covers mode change, symlink, submodule and whatever is next — the shapes the
   partition does not model and which are not enumerable from here.

**The fingerprint must be `-uno`.** `git status --porcelain` full would fold in untracked scratch, and D0's
own gate tests create untracked temp units under the repo root while the runner is running inside them — a
fingerprint that reads those is a flake generator, and a flaky hard refusal is worse than none. Untracked is
also not a thing `restore_tree` can be responsible for: a mutation that creates an untracked path is invisible
to `git diff HEAD` and is already refused as a NO-OP.

Content must be in it, not just status letters: a mutation landing ON an already-dirty file leaves the
porcelain letter unchanged. So the fingerprint is `git status --porcelain -uno` **and** `git diff HEAD`,
hashed together.

### R17-2 — the rot must reach the `MISSING` line on BOTH routes *(G0.3g; 24RUN-P5(3))*

One definition of *this mutant certifies this gate*, consulted by both routes. Today both ask **does SOME
recorded mutant naming this gate still apply**; the answer is **does EVERY one**.

- `id_evidence`: returns 0 on the FIRST `.sh` that applies → must scan them ALL and fail on any that does not.
- `verify_coverage`'s per-GATE loop: `break`s on the first `.gate` whose `.sh` applies → same.

Reorder the per-GATE loop so the `-run` pattern match happens BEFORE the applies check: a mutant that does not
name this gate must not be able to rot it.

### R17-3 — a NO-OP is not coverage on the per-GATE route *(G0.3f; 24MUT-P9)*

`verify_coverage:529` drops only rc 1. The producer returns 3 for NO-OP and the header has said since
2026-07-30 that all three are disqualifying. Falls out of R17-2's rewrite (`-ne 0`, not `-eq 1`), but it is a
separate property with its own gate and its own line: **and the comment at `:528` — "3 (NO-OP) still counts" —
is part of the finding, not commentary on it.** Third time in this file a comment has outlived its rule.

### R17-4 — the destruction diagnostic must not go to the failure-only log *(24RUN-P4, last clause)*

`applies_cached` writes `mutant_applies`' whole output to `${key}.log`; `verify_applies` `cat`s it ONLY when
the mutant's rc is non-zero. So a destructive restore under a SUCCEEDING mutant goes to a temp file nobody
reads. The fix is not "print it twice" — it is that a failed restore MAKES the mutant's rc non-zero (a new
`4`), which routes the diagnostic to the reader and denies the clean verdict in the same move.

Depends on R17-1 (there is no restore verdict to route until the fingerprint exists).

---

## 2. What blocks what

```
R17-1 (--no-renames + fingerprint)
  ├─> R17-4 (route the verdict; needs a verdict to route)
  └─> G0.3e both halves
R17-2 (every, not some) ──> R17-3 falls out, but is verified separately on its own gate
```

R17-2/R17-3 are independent of R17-1 and can land first if R17-1 stalls. They will not: they are one function
each.

**Order of work: R17-1, R17-4 (same commit — the second is the first's verdict), then R17-2+R17-3.**

## 3. Verification plan — and why the obvious one is not enough

Per unit, per item: `go test -tags gate ./gates/D0/ -run <arm> -v`, both the RED arm and its anti-vacuity
partner, every time. Then, before the report:

- `--apply-all gates/D0` captured WHOLE (`tail` truncates the verdict — recorded gotcha), expecting 40 RED.
- `just gates`, whole run captured, expecting **51 ok / 2 FAIL** with D0's failures being exactly the four
  reviewer-first reds shrinking to zero, and `gates/antipattern` A03 at **14**.
- **`just mutants` tree-wide, and diffed against the same run at `651c4521`.** This is the one that matters:
  R17-2 makes coverage STRICTER on 54 units at once, and the standing instruction is *measure the coverage
  delta, never the exit code* — `just mutants` exits 1 before and after any normal pass. A unit that newly
  reads MISSING is a real rot this change has exposed, or a regression I have introduced, and only the diff
  tells them apart.
- **COMMIT BEFORE EVERY EXAM RUN.** `--verify-applies`/`--apply-all` over a dirty tree reports false ROT
  tree-wide and calls every mutant in the edited unit SELF-MUTATION. The file I am editing IS the runner, and
  `gates/D0/mutants/g03-*.sh` target it.

## HOLES

*(filled as they are found; this section is the report's spine)*
