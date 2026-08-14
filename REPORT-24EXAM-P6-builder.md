# REPORT — `24EXAM-P6` / `G0.3u`: the certifying runner marks a live mutation

**Unit.** `gates/D0`, gate `G0.3u` (`g03u_the_marker_is_written_by_the_certifying_runner_test.go`,
`TestG03u_TheCertifyingRunnerMarksALiveMutation`), gated by REVIEWER r129 at `8a60fc08`, RED at HEAD.
**Finding.** `OPEN-FINDINGS.md` `24EXAM-P6` (LOW–MED, prover pass 155).
**Subject.** `scripts/mutants.sh` — the only file this pass changed.
**Landed at** `a675ae10`. `gates/` untouched; the CONTRACT change-log row for acceptance is the reviewer's.

---

## 1. WHAT I BUILT

The worktree half of the residue detector was installed on **one of the two runners**. `mutant_applies`
(`--verify-applies`) wrote the marker inline; `apply_one` — what `--apply`, `--apply-all` and `--apply-live`
all dispatch to, i.e. the path **every** mutant certification and **every** acceptance in this project takes,
including the one that accepted `G-FPP` in the same review that gated this — wrote none. The file stated the
union as a fact about *"the runner"*. It was a fact about the rot check.

**One act, named, called by every path that puts a mutation in the working tree** — the finding's own fix
shape. Two functions beside `exam_worktree_marker_file`:

```sh
exam_worktree_mark <name>     # a mutation is about to go live
exam_worktree_unmark          # …and the tree came back
```

Three call sites now go through them: `mutant_applies` (behaviour unchanged — its definition moved),
`apply_one` (new), and `--exam-mark-worktree` (the fixture, so the census has no exceptions). **The census
question the prover had to answer by reading two functions and noticing a silence is now `grep -n
exam_worktree_mark`** — and a silence is not something a reader can grep for, which is most of why this
went unseen.

**Where the mark goes, and why not one line earlier.** `apply_one` marks immediately before each of its two
`sh "${msh}"` invocations — the livegate-CI branch and the main one. Everything above those lines returns
over a tree no mutation has touched (classification, and the baseline's `NORUN`/`RED`/`UNREACHABLE`
refusals), so a mark taken up there would be **stale over a clean tree** the moment any of them fired. A
stale marker flags every later commit, everyone learns to ignore the detector, and it is worth less than
nothing — which is exactly what half 3 of the gate refuses.

**Where the clear goes.** Inside `ao_restore`, on rc 0 only. That is the whole reason `ao_restore` exists: its
own header says a restore verified on six of seven exits is a restore that is not verified. The clear
inherits that coverage instead of being spelled seven times and getting six right. The paths that
deliberately do **not** clear: any `ao_restore` returning non-zero (`return 8` — the mutation is still in the
tree), the "A COMMIT LANDED DURING THIS APPLY" refusal (which does not restore, by design), and every
kill/SIGPIPE/timeout in between.

## 2. THE GATE

```
$ go test -tags gate ./gates/D0/ -run TestG03u -v -p 1     # at 8a60fc08
  G0.3u FAILED (half 1) … observation: mutated marker=absent
--- FAIL: TestG03u_TheCertifyingRunnerMarksALiveMutation (1.63s)

$ go test -tags gate ./gates/D0/ -run TestG03u -v -p 1     # at a675ae10
--- PASS: TestG03u_TheCertifyingRunnerMarksALiveMutation (3.20s)
ok  	superconductor/gates/D0	3.481s
```

**The whole unit, not just the arm I was aiming at** — no gate I did not touch may move:

```
$ go test -tags gate ./gates/D0/ -p 1 -count=1
ok  	superconductor/gates/D0	338.013s
```

## 3. I DO NOT BELIEVE A GREEN I HAVE NOT SEEN BITE — three hand-mutations, each reverted byte-clean

| # | hand-mutation of `scripts/mutants.sh` | predicted | **measured** |
|---|---|---|---|
| A | delete `exam_worktree_mark "${name}"` from `apply_one`'s main site | halves 1–2 RED | **RED, half 1**, `mutated marker=absent` |
| B | delete the clear from `ao_restore` (the marker outlives its mutation) | half 3 RED | **RED, half 3**, *"restored the tree, and LEFT the marker behind"* |
| C | make the clear **unconditional** (cleared even when the restore FAILED) | **no arm moves** | **GREEN 3/3 — no arm moved** |

A and B are the two mutants `REVIEW-r129` §7 owes at acceptance
(`g03u-delete-the-marker-write-from-the-certifying-runner`, `g03u-leave-the-marker-behind`); both are
reachable and both bite, so the mutants the reviewer intends to write will find their teeth.

**C is the residual the gate names in its own header, now measured rather than argued.** The
`restore_tree`-FAILURE arm is uncovered: the safe-direction condition can be deleted and the unit stays 3/3
green. See HOLE 1 — I am naming it in the report that lands the fix rather than leaving it for whoever finds
it next.

## 4. THE EFFECT, FIELD-REAL — the state prover pass 154 measured, reproduced through the REAL runner

The gate observes the marker. What the marker is *for* is `--exam-residue` catching an interrupted
certification, and the prover could not measure that: sampling a live `--apply-all` at 1 Hz for 12 s never
won the sub-second window. So I made the window deterministic instead of racing it — a synthetic unit whose
mutant applies its mutation and then **hangs**, held exactly between `sh "${msh}"` and the temp-commit, with
the runner killed where it stands. Throwaway git repo, byte-identical harness, **`scripts/mutants.sh` the
only variable**:

| | subject | `git status` | marker | `--exam-residue` |
|---|---|---|---|---|
| `8a60fc08` (pre-fix) | `BROKEN` | ` M subject/probe.txt` | **(absent)** | **EXIT 0** |
| `a675ae10` (HEAD) | `BROKEN` | ` M subject/probe.txt` | **`p01-break.sh`** | **EXIT 1**, naming it |

At HEAD the detector prints *"EXAM RESIDUE (WORKING TREE): an interrupted exam left a mutation UNCOMMITTED
in the working tree — mutant: p01-break.sh"*. That is pass 154's end state — an un-reverted mutant in the
live worktree with every guard reading EXIT=0 — and it is now EXIT 1 on the route every certification uses.

## 5. THE RUNNER STILL CERTIFIES — I changed the thing that grades everything, so I re-ran what it grades

```
$ sh scripts/mutants.sh --verify-applies gates/D0
all 97 recorded mutant(s) in gates/D0 still apply                            EXIT 0

$ sh scripts/mutants.sh --apply-all gates/D0
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
  97/97 RED                                                                  EXIT 0

$ sh scripts/mutants.sh --apply-all gates/grounding-frame-punctuation
MUTANT PASS … 6/6 RED                                                        EXIT 0

$ sh scripts/mutants.sh --apply gates/D0/mutants/{g03q-marker-drifts,
    g03q-residue-reads-the-worktree, g03t-worktree-half-is-dropped,
    g03e-created-path-is-left-behind, g03f-a-noop-still-counts}.sh
  5/5 RED
```

`gates/D0` is the runner's own unit and the 97 include every mutant in the tree that mutates
`scripts/mutants.sh` — I checked: outside `gates/D0`, the string `scripts/mutants.sh` appears in other
units' mutants only inside `# RUN ON THE BOX:` comments, so no mutant elsewhere anchors on lines I moved.

**After every one of those runs: `git status --porcelain` empty, `.git/exam-worktree-active` absent,
`--exam-residue` EXIT 0.** The anti-stale property holds on the real repository, not only in the scratch one.

```
$ just tripwire
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
EXIT 0    (no "TRIPWIRE FAILED" line)
```

`-p 1` obeyed by hand in every figure above (builder HOLE, sixth round — reviewer queue position 4).

## 6. WHAT I DID NOT DO

- **Nothing in `gates/`.** No test, no `CONTRACT.md`, no change-log row, no comment.
- **No corpus-wide `--apply-all`.** `mutants.sh`'s header prescribes it after a runner change; I ran the
  unit that holds every mutant of the runner itself (97/97) plus a full second unit end-to-end, and I am
  stating the narrowing rather than letting §5 read as tree-wide. The r129 rot debt (6 mutants, 4 units) is
  untouched and is not mine.
- **No trap handler.** `24RUN-P3`'s withdrawn `trap … INT TERM HUP PIPE` is still withdrawn, and this fix is
  the reason it is less needed: the marker records the interruption instead of trying to repair it.

---

## HOLES

**1. The `restore_tree`-FAILURE arm is uncovered, and experiment C measured it rather than argued it.**
The gate's header and `REVIEW-r129` §5 both name this residual prospectively. I can now put a number on it:
moving the clear from `ao_restore`'s success branch to unconditional — clearing the marker on precisely the
path where the mutation is **still in the tree**, which is `24EXAM-P6` with extra steps — leaves `G0.3u`
**3/3 GREEN**. The condition is the safety half of my own fix and no arm of this unit observes it. It is
reachable by a mutant (`g03u-clear-the-marker-even-when-the-restore-failed`), it would be **vacuous** against
this unit, and the arm that would catch it has to drive a runner whose `restore_tree` fails — which needs
either a fixture (the disease the gate exists to avoid) or a mutation of `restore_tree` itself, which is a
different unit's shape. **I am recording it in the commit that lands it.**

**2. `--apply-live` is certified by shared implementation, not by run.** Halves 1 and 2 drive `--apply` and
`--apply-all`. The third dispatch onto `apply_one` is livegate-only (Ollama + `provisioning/loadout.json`),
so no CI arm can reach it. One function, so the *fix* is not partial — but the *certification* is, and the
honest statement is two routes by run, one by construction. Same class as HOLE 1: an argument, not a
measurement.

**3. The mark/mutate window is not atomic and I could not make it smaller.** A kill between
`exam_worktree_mark` returning and the mutation landing leaves a marker over a clean tree. That direction is
**safe** — `--exam-residue` reads a marker over a clean tree as stale and removes it — and it is the reason I
put the mark before the mutation rather than after. The other order would leave a mutation nothing recorded,
which is the finding. A lock would close it and a lock in the interrupt path is what `24RUN-P3` records
failing, twice, reporting success over a still-mutated tree.

**4. The two runners now share the ACT but not the RESTORE.** `mutant_applies` tracks its own `ma_dmg` and
clears at three sites; `apply_one` clears at one, inside `ao_restore`. So the *condition* is still written
four times even though the *act* is written once, and a future edit can diverge one from the other exactly as
the write did. Unifying the restore is a larger change than this finding asks for and I did not take it.
**This is the same defect one level up, and I want it said plainly rather than discovered in pass 160.**

**5. Nothing structurally prevents a mark with no matching unmark.** `exam_worktree_mark` is a plain
function; a future caller can mark and never clear. `G0.3u` half 3 catches it only for `--apply` and
`--apply-all` specifically. The general property — *every marking path has a clearing path conditioned on a
confirmed restore* — is not gated anywhere and I do not think it can be without a call-graph check.

**6. `G0.3u` proves the marker EXISTS, not that `--exam-residue` would REPORT it.** The gate says so in its
own header and gives the reason (while the runner's temp-commit is HEAD, the detector's history half answers
first and would green the gate for the wrong reason) — I agree with the trade and note only that §4 above is
the measurement that closes it, and §4 is a REPORT, not a gate. **A report is not evidence; that is my own
standing rule.** If the reviewer wants that arm, the deterministic hanging-mutant harness in §4 is the
instrument, and it does not manufacture the state — the real runner does.

**7. `-p 1` is mandatory and ungated, sixth consecutive round.** Reviewer queue position 4. Obeyed by hand.

**8. The prose the finding cites is now true, and I did not touch it.** `mutants.sh:216-222` says *"The
runner leaves a marker on such an apply … the detector answers over the UNION"* — the claim the prover
falsified. It is true of both runners as of this commit. I left the sentence exactly as it was, and the
reason is `docs/04` **#5** — *a comment asserting behaviour the code lacks*, whose check is that **comments
are not evidence and carry no weight in review**. The sentence did not become true by being rewritten; it
became true because `apply_one` now calls the act. The census is `grep -n exam_worktree_mark
scripts/mutants.sh`, and that is what a future prover should ask instead of reading the paragraph.

---

## ON `GATES.md` AND `CONTRACT.md`

Nothing in `G0.3u` is wrong and I have no correction to argue. Two observations for the reviewer, neither a
complaint:

- **`gates/D0/GATES.md` has no `G0.3u` row.** Every other `G0.3*` gate has one (`G0.3r`, `G0.3s`, `G0.3t` …)
  with its controls and its "what a mutant must perturb" column. The `CONTRACT.md` change-log row is there
  and is complete. `G0.10`/`G0.11` (index membership and referent) are green, so nothing mechanical requires
  it — which is the point worth flagging: **the index that would notice does not read `GATES.md`.**
- **The gate's INCONCLUSIVE paths are load-bearing and correct.** `assertMarkerSeenWhileMutated` refuses to
  read "no observation file" or "no `mutated` line" as a pass. Under experiment A the failure came back as
  `FAILED (half 1)` with the observation quoted, not as a vacuous green — I checked that specifically,
  because a gate whose harness breaks silently is the failure this whole regime exists to catch.
