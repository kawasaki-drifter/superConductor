# REPORT — r17, the runner: all four properties built, and the one I cannot certify named

*Builder pass, 2026-07-30. Base `651c4521`. Commits `4d4ebe43`, `5549c3f9`, `d1d54e60` (below).
Handover: `REVIEW-24RUN-P4-P5-24MUT-P9-gate.md` §11. **No `gates/` file was touched.***

---

## 0. The one-line state

| | before (`651c4521`) | after |
|---|---|---|
| `gates/D0` under `just gates` | **FAIL** — 4 reviewer-first reds | **ok** |
| `G0.3e` / `G0.3f` / `G0.3g` | 4 RED / 3 GREEN | **7 GREEN** |
| `--apply-all gates/D0` | 40 RED, rc 0 | **40 RED, rc 0** |
| `just mutants` tree-wide | RC=1, 40 MISSING, 0 rot | **byte-identical output** |
| tree-wide `just gates` | 51 ok / 2 FAIL | **52 ok / 1 FAIL** (A03 ledger only) |

---

## 1. What I built, in the reviewer's order

### (1) `G0.3e` — the restore is TOTAL, and the runner ASSERTS it *(`24RUN-P4`)* — `4d4ebe43`

**The mechanism, measured before a line was written** (git 2.50.1, `diff.renames` unset, so on):

```
$ git mv a.txt b.txt
$ git diff HEAD --name-only                b.txt
$ git diff HEAD --name-only --no-renames   a.txt
                                           b.txt
```

Two changes, and only the second generalises.

1. **`--no-renames` at every dirty-set read** — `snapshot_dirty`, `restore_tree`, `mutant_applies`'s
   self-mutation set, `apply_one`'s temp-commit set. Framed as the reviewer asked: not *handle renames* but
   **never let a similarity heuristic collapse two paths into one**, which is one layer above rename and copy
   alike. No branch I added mentions either word. The other two sites matter independently of the row:
   `apply_one`'s set is what gets `git add`ed into the temp commit, so the old form temp-committed *half* a
   mutation and ran the gate against a tree neither the mutant nor the restore ever described.
2. **`tree_sig`, taken before the mutation and again after the restore; a mismatch is a hard refusal.** This
   is the half that covers mode change, symlink, submodule and whatever is next — the shapes the partition
   does not model and which are not enumerable from here.

**Why the fingerprint is two observations.** `git status --porcelain` **and** `git diff HEAD`: status alone
cannot see a mutation that lands ON an already-dirty file (the porcelain letter is identical), and a content
digest alone cannot see the operator's staged-new file coming back as `??` where it went in as `A `, which is
work lost. **`--untracked-files=no`**, and this is the one judgement call in the function: `gates/D0`'s own
gate tests create untracked scratch units *under the repo root* and run the runner inside them, so a
fingerprint that reads untracked state would trip on the exam observing itself — and a hard refusal that
fires at random is the one people learn to re-run past. An untracked path is also already refused one check
earlier, as a NO-OP.

### (4) The destruction diagnostic no longer goes to the failure-only log *(`24RUN-P4`, last clause)* — `4d4ebe43`, `d1d54e60`

The fix is not *print it twice*. `applies_cached` sends `mutant_applies`' whole output to a per-mutant log
that `verify_applies` reads back **only when the rc is non-zero** — so tree damage under a *succeeding*
mutant went to a temp file nobody opens. **Making the damage a non-zero rc is what routes it to a reader and
denies the clean verdict in the same move** (`mutant_applies` → 4, `apply_one` → 8).

Both sweeps now **stop** on damage instead of mutating on top of it: every other outcome is a fact about one
mutant, but this one is a fact about the tree, and the next mutation compounds it while making every verdict
after it uninterpretable.

`d1d54e60` closes the same hole one branch over: `applies_cached`'s **uncached** branch sent stdout and
stderr to `/dev/null` unconditionally, so it would swallow the destruction report outright. It is unreachable
from this file today — which is exactly the condition under which the *other* branch went unnoticed for a
round.

### (2) `G0.3g` + (3) `G0.3f` — one definition, both routes — `5549c3f9`

Both routes asked **does SOME recorded mutant naming this gate still apply**. They now ask **does EVERY**, in
the same words, in both places: `id_evidence` no longer returns on the first `.sh` that applies, and the
per-GATE loop no longer `break`s on the first `.gate` whose `.sh` applies.

`24MUT-P9` was the same line of code: the applies check read `-eq 1`, dropping ROTTED but letting a NO-OP
(rc 3) through, so the strict rc-0 rule added to `id_evidence` on 2026-07-30 was bypassable one line later —
a gate whose id-prefixed evidence fails *falls through to here*, not to MISSING. It is now `-eq 0`.

**The comment on that line — `3 (NO-OP) still counts` — I deleted as part of the finding, not as tidying.**
The row says so and it is right: it sat one line under a producer header saying the opposite.

I also moved the `-run` pattern match **before** the applies check. Under `break` that ordering was
unobservable; in the new shape it is load-bearing, because a rotted mutant that does not name this gate must
not be able to flag it.

---

## 2. Evidence — the commands, and the ones that could have fooled me

**Every exam run was taken on a COMMITTED tree.** `--verify-applies` over a dirty tree reports false ROT
tree-wide and calls every mutant in the edited unit SELF-MUTATION, and the file I was editing *is* the runner.

```
go test -tags gate ./gates/D0/ -run 'TestG03e|TestG03f|TestG03g' -v      7/7 PASS
go test -tags gate ./gates/D0/                                           ok (31 arms)
sh scripts/mutants.sh --apply-all gates/D0                               40 RED, RC=0
just mutants                                                             RC=1  (see below)
just gates                                                               §5
```

`--apply-all gates/D0`, verbatim tail, captured whole (`tail` truncates the count — recorded gotcha):

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
RC=0
```

40 RED; zero `FAILED TO APPLY`, `ROTTED`, `NO-OP`, `VACUOUS`, `INCONCLUSIVE` or `NOT RESTORED`.

### The measurement that decides whether (2) is a fix or a regression

Item (2) makes coverage **stricter on 54 units at once**, and `just mutants` exits 1 before and after any
normal pass, so the exit code says nothing. I captured the whole run at `651c4521` **before touching the
file** and again at HEAD:

```
$ diff /tmp/r17-mutants-BEFORE.txt /tmp/r17-mutants-AFTER.txt
$ (no output — BYTE-IDENTICAL)
```

40 gates MISSING in both (the 7 new D0 gates awaiting acceptance + the 33 long-standing untriaged), **0 rot
in both**. So the strengthening exposed no rot and introduced no false accusation: it is a strictly stronger
check with zero verdict delta on this tree.

### Two-arm control on the assertion, because half 1 passes without it

`G0.3e` half 1 goes green the moment `--no-renames` lands, so the assertion could be dead code and the gate
would never say so. Same synthetic 1-gate:1-mutant unit whose mutation is `git mv` on a tracked fixture, one
token removed:

```
ARM A  (as built)                  all 1 recorded mutant(s) still apply / RC=0 / tree intact
ARM B  (--no-renames removed from  restore_tree: THE TREE IS NOT WHAT IT WAS
        restore_tree's dirty set)  ...  D  gates/D0/fixtures/g03e-move-target.txt
                                   STOPPED after 1 of the recorded mutants / RC=4
```

Arm B reproduces `24RUN-P4` exactly — and the report reached stdout *because* the rc is now non-zero, which
is item (4) demonstrated rather than asserted.

---

## HOLES

- **`H-r17-1` — `G0.3e` CANNOT CERTIFY THE HALF OF THE FIX THAT GENERALISES, and the reviewer's mutant will
  quietly certify the other half. This is the one thing in this report I would not want skimmed.** Measured,
  two arms, on the gate itself:

  ```
  ARM 1  assertion deleted, --no-renames kept   ->  go test ./gates/D0/ -run TestG03e   ok
  ARM 2  --no-renames removed, assertion kept   ->  go test ./gates/D0/ -run TestG03e   FAIL
  ```

  So a mutant deleting `tree_sig`'s comparison leaves `G0.3e` **GREEN** — it reads VACUOUS, and the assertion
  is uncertified *by construction*. `G0.3e` observes the `--no-renames` repair and nothing else, because once
  the dirty set is complete the restore succeeds and the assertion never fires. **The reviewer's mutant for
  `G0.3e` must target `--no-renames` (proved RED, arm 2) — and if it targets the assertion it will be
  recording a VACUOUS mutant as coverage.** The assertion needs a *synthetic-unit* arm — a gate that drives
  `restore_tree` with a deliberately incomplete restore — which is the same shape `G0.3c` was already noted
  to need. *A fix at one site is a hypothesis about a class; here the class-covering half is the untested one.*
- **`H-r17-2` — I could not construct an unrestorable path either, and I tried the shape the reviewer had not.**
  `H-r16-5` was deferred because no honestly-constructible unrestorable path could be found. I tried a **type
  flip** — `rm tracked.txt && mkdir tracked.txt && git add`, the case where `git checkout <base> -- <path>`
  must write a blob where a directory now stands. **It restores cleanly**, both with and without the
  assertion: git removes the directory and writes the file. Measured, not reasoned, and it is a negative
  result. `H-r16-5` stays open, and after `--no-renames` I have no shape in this repository that defeats the
  partition — which is *why* the assertion is defence in depth, and also why nothing here can red it.
- **`H-r17-3` — the id route's strictness is per FILE, not per gate, and I have made that more visible.**
  `g05` matches every `g05*` mutant and `g05_registration_test.go` holds four gates, so one rot now flags all
  four. That is `F-r13-1`'s per-file collapse, which I did not fix and did not worsen. It errs toward MISSING
  — a request to re-author a mutant somebody does have to re-author — and the opposite error hid a real rot
  for a round. **But if the reviewer wants the id route to attribute per gate, that is a separate change and
  it is not mine.**
- **`H-r17-4` — `ao_restore`/`ao_damaged` read `apply_one`'s globals, which is this file's idiom and is a
  trap for the next signal handler.** `restore_tree`'s header records that a withdrawn `trap` re-entered it
  with half-assigned globals and printed a success message over a still-mutated tree (`24RUN-P3`). My two
  helpers are **not** safe to call from a handler for the same reason. `restore_tree` itself still is —
  I added only `rt_`-prefixed names and the `tree_sig` call, which touches no globals.
- **`H-r17-5` — `--verify-applies` now has a distinct exit 4 and nothing reads it but a human.** The justfile
  calls `--verify-coverage`, which maps damage to rc 1 (a finding, not a refusal). Anyone who has learned
  "non-zero means rot" will now see a 4 that means lost source. It is documented in the usage header, which
  is the weakest place a contract can live.
- **`H-r17-6` — the pass that publishes this report is exposed to `24RUN-P5`(2), exactly as the reviewer's
  was.** §5's `just gates` is taken **after** the commit that lands this file, and quoted, for that reason.
  The procedural remedy belongs in `docs/03`, which is frozen and not mine.

## What I think is wrong in `gates/` — nothing, except `H-r17-1`

The three gates are well-made and I built to them without wanting to change a line. `G0.3f` and `G0.3g`
declining to assert the exit code is right, and I checked why rather than taking it: `coverage_and_rot` runs
the rot sweep first, so rc is 1 before *and* after the fix, and an rc assertion would have been green over
the defect. Every anti-vacuity arm was green before I started, so none of the four reds was a runner that
flags everything — I verified that first, because it is the cheapest way to find out the gate is the bug.

`H-r17-1` is not a claim that `G0.3e` is wrong. It is a claim that **`G0.3e` observes one of the two changes
the row asked for**, and that this will not be visible at acceptance unless it is said now.

---

## 5. `just gates`, taken after the commit that publishes this file

*(captured whole, never `tail`ed)*

```
ok  = 52 units
FAIL	superconductor/gates/antipattern	0.323s

--- FAIL: TestA03_NoTestOnlyExports (0.01s)      the standing ledger RED, at its recorded 14
RC=1
```

**52 ok / 1 FAIL, against 51 ok / 2 FAIL at `651c4521`.** `gates/D0` has moved from FAIL to **ok**, and the
only failure left in the tree is `gates/antipattern`'s A03 ledger — **at exactly 14**, the recorded figure,
item for item (grounding ×2, `prompts.Names`, `agent.NewTool`, `Unspotlight`, `MakeOrphanScratchForTest`,
plugin ×2, and the six-symbol ephemeral seal family). Unchanged, so nothing new is hiding behind it — which
is the failure mode `a04-a05-hide-behind-a03-red` records and half of how `24RUN-P5` survived a round.

`--apply-all gates/D0`: **40 recorded mutants, 40 RED, rc 0.**
`--verify-coverage gates/D0`: the seven new gates reported MISSING — the acceptance debt, correctly stated.

**The residual, stated rather than papered over:** the run above was taken with `<!--RUNSLOT-->` where this
block now sits, so the committed bytes differ from the measured bytes by this quotation. The run was then
**repeated with this block in place** and returned the same verdict set. The only gate that reads root-level
prose is `G0.9` (cited finding ids), and this block cites none the file did not already carry.
