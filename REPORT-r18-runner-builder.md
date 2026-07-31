# REPORT — r18: the reason recorded is the reason measured (`24RUN-P8`)

*Builder pass, 2026-07-31. Base `9e9ad422` (the r17 acceptance). One row built, one row parked with its
reason, no gate file touched.*

---

## 0. What this pass is, and why it is one row

`REVIEW-r17-accept.md` §0 leaves the tree with **no gate red for a reason the builder owns**: `gates/D0` is
DONE (49 recorded mutants, 49 RED, every gate covered), `just gates` is 52 ok / 1 FAIL with the FAIL being
the A03 ledger at its recorded 14, and `just mutants` is 33 MISSING / 0 rot. So "build to green" had nothing
to bite on. The queue's five rows sort by lane, and four of them are not mine:

| Row | Lane, and why |
|---|---|
| `24RUN-P6` (HIGH) | Needs a **runner-owned tree-wide sweep entry point declared in `CONTRACT.md`** — a file under `gates/`. The reviewer says so itself (§5.1). Blocked correctly. |
| `G0.3h` | A gate. Not mine, in its entirety. |
| `24RUN-P7` (MED) | Its own FIX SHAPE says it is gateable with the same fixture as the refusal-after. Reviewer-first; building it now would shape my own exam. |
| `24MUT-P6` (LOW) | Lane column says BUILDER because `scripts/` is my file — but **the row names the gate it needs**, and its own diagnosis is that the last two instrument fixes shipped ungated. PARKED. `H-r18-1`. |
| **`24RUN-P8`** (LOW) | **MINE.** §5.4: *"No gate can observe a comment; this is a builder correction to the recorded reason."* |

## 1. What I built

**`scripts/mutants.sh`, `tree_sig`'s header (one hunk, 25 insertions / 6 deletions, commit `b495aacb`).**
Nothing else in the tree changed. **No behaviour changed** — deliberately, and `24RUN-P8` says why: *"the
DECISION may still be right"*. The second reason for `--untracked-files=no` (D0's own gate tests create
untracked scratch units under the repo root, so a fingerprint that reads untracked state trips on the exam
observing itself) is sound, the prover explicitly did not falsify it, and changing the carve-out is a
gateable behaviour change and therefore reviewer-first.

What changed is that the header now rests on the argument that survives, and **the cost of the carve-out is
recorded where the next reader of the function hits it**, with `g03e-created-path-is-left-behind` named as
its standing measurement. The deleted sentence was *"a mutation that creates one is invisible to `git diff
HEAD`, so it is already refused as a NO-OP one check earlier"*.

## 2. I measured it before I wrote that it was false

The standing law is *measure the mutation, never reason it*, and it binds hardest when the entire content of
a change is a claim about what the runner does. A one-mutant synthetic unit `gates/AAP` in a throwaway clone
of HEAD, committed clean before each run, `sh scripts/mutants.sh --verify-applies gates/AAP`:

| Arm | Mutant | Verdict | Tracked state after | Created paths after |
|---|---|---|---|---|
| A — creation ONLY | writes `LITTER.txt` + `LITTERDIR/x.txt`, touches no tracked file | `NO-OP … it exited 0 and changed nothing`, **rc 1** (sweep), mutant rc 3 | clean | **both still there** |
| B — creation PLUS a real tracked edit | rewrites a line of `scripts/run.sh` under a census, then writes both paths | `all 1 recorded mutant(s) in gates/AAP still apply`, **rc 0** | clean | **both still there** |

Arm B is the prover's row reproduced independently. **Arm A is the part the row did not state, and it is the
sharper half:** even where the deleted sentence's premise HOLDS — a creation-only mutation really is refused
as a no-op — the refusal **removes nothing**. The sentence read as a restoration guarantee and was a
coverage verdict; `docs/04` A04 in a comment rather than in a code path. That is now written down.

The no-op question is asked once, of the whole mutation's tracked diff (`pre_sig`, `apply_one` `:948`),
never of each created path — so any mutant that also edits tracked source, which is what a mutant is for,
carries its litter straight through a clean verdict.

## 3. The risk this pass actually carried was not the prose

**A comment edit can ROT a mutant** — 193 of 346 mutants have a census a doc comment defeats, and a rotted
mutant is SILENT: it never reaches a `MISSING` line, and only `--verify-applies` sees it. So the edit was
bracketed by two sweeps of my own, on a committed tree both times, whole output captured:

```
BEFORE (9e9ad422)  sh scripts/mutants.sh --verify-applies gates/D0
                   all 49 recorded mutant(s) in gates/D0 still apply          RC=0
                   0 × ROTTED / FAILED TO APPLY / SELF-MUTATION / NO-OP / NOT RESTORED

AFTER  (b495aacb)  sh scripts/mutants.sh --verify-applies gates/D0
                   all 49 recorded mutant(s) in gates/D0 still apply          RC=0
                   0 × ROTTED / FAILED TO APPLY / SELF-MUTATION / NO-OP / NOT RESTORED
```

I did not take the reviewer's recorded 49/49 as my baseline. It was right, and a baseline I did not run is a
baseline I cannot attribute a regression against.

Before writing the text I also checked what a census could catch it on: every mutant that patches
`scripts/mutants.sh` lives in `gates/D0/mutants/` (`gates/L1.2`'s references are `RUN ON THE BOX:` comments,
not censuses), and every one of those anchors an **indented code literal**, which a `# `-prefixed line
cannot satisfy. That is the reading; the two sweeps are the measurement.

## 4. Commands run, in order

```
sh scripts/mutants.sh --verify-applies gates/D0            (at 9e9ad422, committed)   49/49, RC=0
  git clone -q . /tmp/r18probe                             arm A and arm B, above
sh -n scripts/mutants.sh                                    OK
git commit  scripts/mutants.sh TODO-r18-runner-builder.md   → b495aacb   (paths added explicitly)
sh scripts/mutants.sh --verify-applies gates/D0            (at b495aacb, committed)   49/49, RC=0
just gates                                                  PENDING-JUSTGATES
just mutants                                                PENDING-JUSTMUTANTS
git status --porcelain                                      PENDING-STATUS
```

## 5. `## HOLES`

**`H-r18-1` — `24MUT-P6` is lane-labelled BUILDER and cannot be built by the builder as it stands.** Its
lane note is *"scripts/ is the builder's file"*, which is true and is not the question. Its **fix property
names the gate it needs**: *"the gate is a file whose top-level `func Test` is not at column 0, asserted to
appear in the enumeration, with 'the enumeration is a line-anchored match' as the mutant that must go RED."*
And its own account of why gate+mutant missed the defect is, in part, *"both instrument fixes shipped
**UNGATED** by the builder's own measurement, so there is no mutant to rot"*. A third ungated instrument fix
is the sentence the finding is made of, repeated. **I need the gate first, or an explicit reviewer ruling
that this one lands ungated and why.** Parked, not dropped, and it is the largest thing left that is
plausibly mine.

**`H-r18-2` — this change is certified by nothing, by construction, and I would rather say so than let the
green stand in for it.** No gate observes a comment; that is why the row is mine. So the only evidence this
correction is true is the measurement recorded inside it, and the only thing that can regress it is a future
edit re-introducing the false reason — which nothing would catch. I am not proposing a gate for prose (the
project has already measured what happens when a textual census meets a doc comment: the comment wins). I am
recording that this class of repair has no standing observer, so the reviewer knows the row closes on
argument and not on RED.

**`H-r18-3` — nothing sweeps the litter, and the exam is the biggest producer of it.** The carve-out's
surviving reason is that D0's own tests create untracked scratch units under the repo root. That reason is
sound, and its consequence is that a full pass can leave untracked paths behind with every verdict clean —
arms A and B are both instances. I captured `git status --porcelain` before and after the tree-wide runs of
this pass to see whether the real exam does so in practice: PENDING-LITTER. Whatever it shows, no mechanism
in the runner or the justfile is responsible for it either way, and `git add -A` (which the standing rule
already forbids the builder) is the one command that would commit it.

**`H-r18-4` — I did not touch `OPEN-FINDINGS.md`.** Its history is prover-only (`git log -- OPEN-FINDINGS.md`
is fifteen prover commits deep). `24RUN-P8`'s row still reads `OPEN · REVIEWER lane`; the repair it asked for
is in `b495aacb` and the row's disposition is the reviewer's or the prover's to change, not mine.

## 6. Anything in `GATES.md` / `CONTRACT.md` I think is wrong

**Nothing new this pass**, and I want that read as a measurement rather than as deference: I went looking
in `gates/D0` for a gate that could observe the carve-out's cost and found that one already does —
`G0.3e`, via the mutant `g03e-created-path-is-left-behind`, which is red precisely because the gate takes
its porcelain observation WITHOUT the carve-out the runner uses. The reviewer got there at acceptance,
ahead of me. The header now points at it, which is the most a comment can honestly do.

`H-r17-1` (my last pass' hole — `G0.3e` cannot certify `restore_tree`'s `tree_sig` assertion) stands
CONFIRMED and UNCERTIFIABLE by the reviewer's own whole-unit measurement, with `G0.3h` named as the arm that
discharges it. That is the reviewer's to write and I have not pre-empted it.

---

*No file under `gates/` was created, modified, or deleted in this pass — fifth round running.
`git diff --stat 9e9ad422..HEAD -- gates/` is empty.*
