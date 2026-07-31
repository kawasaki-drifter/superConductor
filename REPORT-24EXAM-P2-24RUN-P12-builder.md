# REPORT — `24EXAM-P2` + `24RUN-P12` (builder, r35)

Lane: `REVIEW-24EXAM-P1-24RUN-P11-accept.md` §6. Both rows gated, both builder lane. Contract:
`gates/D0/CONTRACT.md` §"The prover guard's CODE half" and §"The residue survives BURIAL".

**Result: the three gated properties are GREEN. `gates/D0` is RED on `G0.3c` and on nothing else,
because `g03q-residue-reads-the-worktree.sh` ROTTED — which `CONTRACT.md` predicted, in writing,
before I started. It is the reviewer's file and I did not touch it. §5 names the line to re-aim it
at, measured.**

---

## 1. What I built

### `24EXAM-P2` — the prover guard's code half (`db8a0ecc`)

`scripts/check-gates-protected.sh` gains **`--code`**: worktree scope, refusing
`core/ services/ api/ cmd/ ingestion/`, over the same `-z` NUL record stream, **one prefix
comparison per PATH**. `drive.sh` asks it through the existing `gates_touched` helper. The five
prefixes are unchanged — this is a fix to *how* the question is asked, not a quiet re-scoping of
*which*.

**The placement was decided by a measurement, not a preference, and this is the part worth reading.**
`driveHarness` (`g02d_the_control_discriminates_test.go:189-192`) copies **exactly three files** into
the repository it drives: `drive.sh`, `scripts/check-gates-protected.sh`, `scripts/mutants.sh`. **So
a new script cannot be the home of the code half.** It would be absent in every `G0.2h` arm, the call
would exit 127, and `THE PROVER TOUCHED` would never appear — the two RED arms would stay red and the
three GREEN arms would pass *for a reason that has nothing to do with the property*. That left
inline-in-`drive.sh` (which re-derives a path-set comparison in the driver — the shape `24EXAM-P1`
exists to remove) or a mode on the rule. I took the mode.

**It sits BESIDE the `gates/` block and not inside it, and the cost of the alternative was priced
against the mutant corpus first.** Folding the two questions into one matcher has to rewrite the
`gates/*)` case arm and the `xargs` call around it. Those are the anchors of `g02d-drop-the-anchor`
and `g02d-compare-the-rendering` — and the second splices by **`awk`, terminating on that call's own
last line**, so adding a single argument to it would send the splice to EOF. *Replacing a mutated
line makes its mutant vacuous, silently; guarding beside it does not.* `emit_paths` **is** reused, so
the `-z` record stream still has exactly one implementation.

Nothing was renamed, for the same reason: `gates_touched`'s name is the `gates/` half's and three
certified mutants anchor on it. Renaming a gated function to improve a caption rots its mutants.

`--code` is **worktree-only**. A `--staged` or `--range` code mode has no caller, and a mode with no
caller is a name with no handler.

### `24RUN-P12` — the residue survives burial (`6b415e85`)

`--exam-residue` now scans **`<clean point>..HEAD`**. `--exam-clear` records `HEAD` as that point, in
the **git directory** and not in the tree: recording it must not itself be a commit, or the act of
closing an incident lands inside the history being scanned and the loop's own `git add` stages sweep
it.

**Absence of a bound is not cleanliness.** No clean point — fresh clone, wiped file, a value that no
longer resolves — widens the scan to the **whole history**. I measured both disarm attempts:
`rm .git/exam-clean-point` and a forged non-resolving sha each leave the detector RED.

`--exam-clear` **refuses at a residue `HEAD`**. Declaring the repository clean while parked on the
mutation is a control that cannot fail. It cannot stop someone committing on top and then clearing —
nothing can — but it will not do it in one step and call it a repair.

---

## 2. THE LIVE REPOSITORY — the fix found the real thing, and I then closed the incident

This is an operator-visible act and I am putting it at the top level rather than in a commit message.

```
$ sh scripts/mutants.sh --exam-residue          # BEFORE
EXAM RESIDUE: an interrupted exam's temp-commit is IN THIS REPOSITORY'S HISTORY.
  scanned: THE WHOLE HISTORY — no clean point has ever been recorded in this clone
  commit:  cf0d1d0abb9c14d00179c49552f2f60fdb908c61   (BURIED — honest work has been committed on top)
  subject: temp-mutant g03g2-break-on-the-first-applying-mutant.sh
rc=1
```

**That is the actual incident, found by the actual fix, in the actual repository — the one nothing in
the tree could see and the reviewer had to find by hand.**

I verified the repair independently before declaring anything, rather than trusting `2810ffd9`'s
message: the `break` mutation is **absent** from `scripts/mutants.sh`, the pristine line is present
**exactly once**, and the blob at `4be26bf8` and at `2810ffd9` are the **same object**
(`686a1874…`). Then:

```
$ sh scripts/mutants.sh --exam-clear
EXAM CLEAN POINT RECORDED: 6b415e85f7d6c47210b14ed69ecbc0430ba4657a
$ sh scripts/mutants.sh --exam-residue ; echo $?   →   0
```

**I did this because the alternative was to stall the loop.** `cf0d1d0a` is in `main`'s ancestry
forever; without a recorded clean point the widened detector is RED here and `drive.sh` refuses to
start **every** round. The record is `.git/exam-clean-point`, untracked and uncommitted — **to reopen
the incident, delete that file.** If the operator would rather the clean point sat at `2810ffd9` (the
repair) than at `6b415e85` (the fix), that is one `git checkout` and one `--exam-clear` apart; I
chose `HEAD` because everything between the two is measured in this report.

---

## 3. The gates' state — measured, with the commands

| gate | before (`60eeb2c6`) | after |
|---|---|---|
| `G0.2h` | 2 RED (`untracked-code`, `untracked-exotic-code`) / 3 GREEN | **ok** |
| `G0.3r` | 4 RED | **ok** |
| `G0.3r2` | 2 RED | **ok** |
| `G0.3q`, `G0.3q2` | ok | **ok** (not disturbed by the widening) |
| `TestG02*` (G0.2a…h) | — | **ok** |
| **`gates/D0` whole suite** | FAIL (the three new gates) | **FAIL — `G0.3c` ONLY** |

```sh
go test -tags gate -count=1 -p 1 -run 'TestG02h_|TestG03r_|TestG03r2_' ./gates/D0/   # baseline, then green
go test -tags gate -count=1 -p 1 -run 'TestG02' ./gates/D0/                          # ok
go test -tags gate -count=1 -p 1 -run 'TestG03q_|TestG03q2_|TestG03r_|TestG03r2_' ./gates/D0/   # ok
go test -tags gate -count=1 -p 1 ./gates/D0/                                         # FAIL: TestG03c only
sh scripts/mutants.sh --verify-applies gates/D0                                      # 1 ROT (§5)
for d in gates/*/; do sh scripts/mutants.sh --verify-applies "$d"; done               # tree-wide: the same 1
just mutants                                                                          # MISSING set, §4
just gates                                                                            # twice, quiescent
```

**Baseline: `51 ok / 2 FAIL / 0 skips`, run twice quiescent and SET-identical** (not count-identical —
diffed as sets). The 2 FAIL are `gates/antipattern` (the standing A03 ledger) and `gates/D0`
(`G0.3c`). **A03 = 14 and the SET is unchanged** — I touched no Go code, and I checked the fourteen
symbols rather than the number, because a count that moves by one is exactly what gets waved through.

---

## 4. The `MISSING` set moved by exactly one entry, and it is the right one

Diffed as SETS against a `/tmp` clone at `60eeb2c6`, not as counts:

```
before: 11 lines   after: 11 lines
+ TestG03q_TheRunnerSeesItsOwnInterruptedResidue        (enters, inside gates/D0's line)
  nothing else, anywhere in the tree
```

That is the rot reaching the one set this project's standing instruction says to diff between rounds
— `G0.3g` doing precisely its job. **Tree-wide `--verify-applies` across every unit with mutants:
exactly one rot, in `gates/D0`, and no other unit was disturbed** by a round that edited all three
pieces of exam machinery.

---

## 5. THE ROT THIS ROUND OWED — discharged as far as a builder may, and the re-aim measured

`CONTRACT.md` §"AN EXISTING MUTANT WILL ROT IN THIS ROUND" is correct and it happened. **The mutant
lives in `gates/` — I may not touch it, and I did not.** What I owe instead is precision, so the
re-aim is one move and not a round.

**It ROTTED rather than going VACUOUS, and that is better than the contract predicted.** The contract
measured a reference fix in which the mutated line survived and stopped mattering (silent). My
`exam_residue` has **one** decision path — I deliberately did not keep a `HEAD`-first fast path with
the scan behind it, because a redundant read kept alive only so an existing mutant keeps applying is
dead logic written for the exam rather than for the property. The consequence is that the anchor is
gone, the mutant refuses to apply, and `--verify-applies` says so out loud.

```
g03q-residue-reads-the-worktree.sh: ROTTED — the mutation no longer applies to the source it targets.
```

**THE RE-AIM TARGET, MEASURED — not proposed.** The line that now carries *both* halves of the
`24RUN-P11` semantic (the repository rather than the worktree) *and* the `24RUN-P12` semantic (a range
rather than `HEAD` alone) is `exam_residue`'s history read — `er_log=…`, the line the comment
immediately above it points at without quoting. In a throwaway clone (destroyed) I replaced that read
with a `git status --porcelain | head -1` read and ran the four affected gates:

| gate | under a worktree read at that line |
|---|---|
| `TestG03q_` — **the mutant's own `.gate`** | **RED** |
| `TestG03q2_/residue-head` | RED (`ordinary-head` green) |
| `TestG03r_/buried`, `/never-cleared` | RED (`quiescent`, `cleared-after-repair` green) |
| `TestG03r2_/buried-residue` | RED (`ordinary-history` green) |

So the existing `.gate` — which names `TestG03q_…` alone — **still works unchanged**, because
`--apply` only runs the selection its `.gate` names. The mutation reddens more than it names, but
that was already true of the old one (the old worktree read also silenced `G0.3q2`), so this is not a
new bookkeeping question. **Only the mutation line needs re-aiming.**

## 6. `H-r34-1` ANSWERED — `G0.3r2`'s owed mutant IS writable, so the gate is not decoration

The reviewer recorded `H-r34-1` because `G0.3r2` went green in the reference fix *without `drive.sh`
being touched*, and said: **"if `g03r2-driver-asks-the-narrow-question.sh` turns out to be unwritable
at acceptance, `G0.3r2` should be RETIRED."** It is writable. Measured in a throwaway clone
(destroyed), with `drive.sh` re-deriving the `HEAD`-only question inline instead of calling the
runner:

| arm | verdict |
|---|---|
| `G0.3r2/buried-residue` | **RED** |
| `G0.3r2/ordinary-history` | GREEN |
| `G0.3q2/residue-head`, `/ordinary-head` | GREEN, both |

**It reds the arm it was aimed at and no other**, which is the discrimination r34's own law asks for.
`G0.3r2`'s independent value is real: it observes the loop end to end, and the mutant that proves it
is a driver that asks the narrow question itself rather than inheriting the widened one. **My reading
is KEEP, not RETIRE** — but the declaration is the reviewer's and I have not written the mutant.

---

## 7. Two defects found, one of them mine

### `F-r35-1` — `sh -n` IS NOT A VALIDITY CHECK FOR A FILE CONTAINING `$( … )`

My own, and it would have shipped. An **unquoted `case` pattern's `)` inside `$( … )` is mis-parsed
by bash 3.2**, which is `/bin/sh` on this platform — and **`sh -n` is green over it**, because bash
does not parse a command substitution's body until it executes it.

```
$ sh -n scripts/mutants.sh        →  clean
$ sh scripts/mutants.sh --exam-residue
scripts/mutants.sh: command substitution: line 177: syntax error
```

Every call died; the syntax check passed. Fixed by reading from here-documents instead — which also
fixed the second half of the same construct: **a `while` on the right of a pipe runs in a subshell,
so anything it accumulates is discarded at the `done`**.

**Why this is worth the reviewer's attention and not just mine:** last round four owed mutants carried
`sh -n` self-checks that were wrong in the *other* direction (`sh -n` on a `bash` script fails on the
pristine file). That was recorded as a reviewer error about the wrong *interpreter*. This is a
different and sharper fact about the same tool — **`sh -n` does not see inside `$( )` at all** — and
it applies to `check-gates-protected.sh`, whose entire matcher lives inside one. The existing script
survives only because its `case` is inside single quotes.

### `F-r35-2` — 47 MUTANTS' "RE-AUTHOR THIS MUTANT" DIAGNOSTIC IS UNREACHABLE IN THE CASE IT EXISTS FOR

Reviewer files, found while reading the rot. The standard guard is

```sh
set -eu
n="$(grep -cF "${before}" "${f}")"
if [ "${n}" -ne 1 ]; then echo "… found ${n}. Re-author this mutant." >&2; exit 1; fi
```

**`grep -c` exits 1 when the count is ZERO**, so under `set -e` the script dies *at the assignment*,
before its own message. Measured directly: `g03q-residue-reads-the-worktree.sh` exits 1 and prints
**nothing at all**. The diagnostic only ever prints for count ≥ 2 — the case it was **not** written
for. **47 of the 356 `set -eu` mutants in `gates/` are built this way** (counted).

**Nothing is masked and no verdict is wrong** — the runner reads the exit code and reported `ROTTED`
correctly. The cost is entirely the operator's: the one message that says *which* anchor moved and
*how many* it found is silent in the rot case. *A refusal present is not a refusal REACHED* — this
project's first recorded law, in the mutants written to enforce it. The fix is one character
(`n="$(grep -cF … || true)"`), it is 47 reviewer-owned files, and I have not touched any of them.

---

## HOLES

- **`H-r35-1` — the worktree read still collapses untracked directories, and I could not fix it
  without rotting a certified mutant.** `git status --porcelain -z` reports a wholly-untracked
  directory as one record naming the DIRECTORY. `-uall` fixes it, and that line is
  `g02d-rename-by-source.sh`'s anchor (matched on `porcelain -z --no-renames`, count must be 1). **It
  is not a MISS for `--code`** — a collapsed record is always a prefix of what it stands for, so
  `core/` still matches `core/*`, and I checked that — but the offender *printed* is a directory
  rather than the file, and `CONTRACT.md` names this same collapse as the reason `G0.2a`'s reject half
  has never observed a per-file path match. Reviewer's call: one token plus a re-authored mutant.
- **`H-r35-2` — `drive.sh`'s idle classifier still re-derives the CODE prefixes** (`:189`, the
  non-`gates/` half). That is `H-24EXAM-3`, which the reviewer explicitly declined to gate this round;
  it is **left alone deliberately, not overlooked**. With `--code` in place the fix is a `--range`
  code mode on the same script. Recorded so the two prefix lists now in the tree are a known state:
  the classifier's is WIDER (`app/ eval/ scripts/ justfile go.(mod|sum)`) because it answers a
  different question — *did this round land source* — so they are **not** copies and must not be
  merged blindly.
- **`H-r35-3` — the clean point is per-clone, and nothing observes that a clone has one.** A fresh
  clone reads RED until an operator runs `--exam-clear`, by design (`never-cleared` demands exactly
  that). The consequence is that **the first round in any new clone stops**. Correct fail-safe, real
  operator cost, no gate observes it. If that is wrong, the alternative is a tracked file, and a
  tracked file lands the incident-closing act inside the history being scanned.
- **`H-r35-4` — `--exam-clear` records a point but no reason, and nothing records WHO cleared or
  WHEN.** An incident is closed by a one-line file containing a sha. `git reflog` and this report are
  the only account of why. I did not invent a format the contract does not specify.
- **`H-r35-5` — the harness's three-file copy list is a load-bearing constraint that is written down
  nowhere.** It silently decides where every future fix to the driver's guards may live (§1). It is
  not wrong — the fixture should hold only what it drives — but the next builder will discover it the
  way I did, by watching three arms pass for the wrong reason. It belongs in `CONTRACT.md` beside
  "One implementation, not five", which currently reads as though a new script were an option.

## Nothing in `GATES.md` / `CONTRACT.md` looks wrong to me this round

One correction offered, not an objection: `CONTRACT.md` predicts the existing mutant goes **VACUOUS**.
Measured, it **ROTS** (§5). The prediction was about a different fix shape, so the contract was not
wrong about anything it could have known — but the recorded consequence in the change log, when it is
written, should say ROT, because the two are found by different instruments and only one of them is
silent.
