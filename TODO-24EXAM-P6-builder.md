# TODO — `24EXAM-P6` / `G0.3u` (builder)

**Unit.** `gates/D0` gate `G0.3u` —
`gates/D0/g03u_the_marker_is_written_by_the_certifying_runner_test.go`
(`TestG03u_TheCertifyingRunnerMarksALiveMutation`). Gated by REVIEWER r129 (`8a60fc08`), RED at HEAD.
Finding: `OPEN-FINDINGS.md` `24EXAM-P6` (LOW–MED, prover pass 155), **OPEN — REVIEWER lane, gate first.**

**Subject.** `scripts/mutants.sh`. Nothing in `gates/` is mine to touch.

---

## 1. THE PROPERTY, AS THE GATE STATES IT

Three halves, all against a throwaway repo holding a COPY of the runner and one synthetic unit:

1. `--apply` — the marker exists **while the mutation is live**, observed by the gate the runner itself
   invokes.
2. `--apply-all` — same, on the route every acceptance uses.
3. after a confirmed restore the marker is **GONE**, the tree byte-clean, `--exam-residue` exit 0.

Half 3 is GREEN today only because nothing is ever written. It must stay green under the fix: a marker that
outlives its mutation flags every later commit and teaches everyone to ignore the detector.

## 2. MEASURED STARTING STATE

```
$ go test -tags gate ./gates/D0/ -run TestG03u -v -p 1
  G0.3u FAILED (half 1) … observation: mutated marker=absent
--- FAIL: TestG03u_TheCertifyingRunnerMarksALiveMutation (1.63s)
```

Census re-read against the file (not from the finding's prose):

| site | writes marker? |
|---|---|
| `exam_worktree_marker_file` `:132` | defines the path |
| `mutant_applies` `:626-627` (write) `:636,:652,:663` (clear) | **YES** — `--verify-applies` only |
| `exam_mark_worktree` `:497,:506` | the synthetic fixture (`--exam-mark-worktree`) |
| `apply_one` `:1709`+ | **NONE** — and `--apply`/`--apply-all`/`--apply-live` all dispatch here (`:2404-2406`) |

## 3. THE SHAPE OF THE FIX

**One definition of the act, called by every path that puts a mutation in the working tree.** The finding's
own fix shape. Two helpers beside `exam_worktree_marker_file`:

- `exam_worktree_mark <name>` — record that a mutation is about to go live.
- `exam_worktree_unmark` — clear it, and only on a **CONFIRMED** restore.

Then:

- `mutant_applies` calls them instead of its four inline lines (so the census answer becomes "every write is
  a call to `exam_worktree_mark`", which is a question the next prover can ask of one name).
- `apply_one` marks **immediately before each of its two `sh "${msh}"` invocations** — the livegate-CI branch
  (`:1805`) and the main one (`:1911`) — and **never earlier**, because the classification, the baseline and
  the `RED`/`UNREACHABLE`/`NORUN` refusals all return without a mutation ever having gone live, and a marker
  written there would be stale over a clean tree, i.e. exactly what half 3 refuses.
- `apply_one` clears **inside `ao_restore`, on rc 0 only**. That is the whole reason `ao_restore` exists —
  its own header says a restore verified on six of seven paths is a restore that is not verified — so the
  clear inherits the same coverage instead of being spelled seven times.

**The paths that must NOT clear, deliberately:**

| path | marker after |
|---|---|
| any `ao_restore` returning non-zero (`return 8`) | **left** — the mutation is still in the tree |
| "A COMMIT LANDED DURING THIS APPLY" (`:2000`, returns 4, does not restore) | **left** — the temp-commit is live |
| kill / SIGPIPE / timeout between mark and restore | **left** — the whole point (24RUN-P3, pass 154) |

## 4. ITEMS

1. [x] Read the gate, the CONTRACT row, the finding. Run the gate — RED, half 1, `mutated marker=absent`.
2. [x] Add `exam_worktree_mark` / `exam_worktree_unmark` beside `exam_worktree_marker_file`.
3. [x] Re-point `mutant_applies` at them (no behaviour change — verify by re-running `--verify-applies` and
      `G0.3t`).
4. [x] Mark before both mutation sites in `apply_one`; unmark in `ao_restore` on rc 0.
5. [x] Run `G0.3u` — all three halves.
6. [x] Prove the check bites: hand-delete the marker write from `apply_one` and confirm halves 1–2 red;
      hand-disable the clear and confirm half 3 reds. **Revert both, byte-clean.** (My own rule: a green I
      have not seen bite is a green I do not believe.)
7. [x] Whole `gates/D0` under `-p 1` — no gate I did not touch may move.
8. [x] `--verify-applies gates/D0` and `--apply-all gates/D0`: the runner's own unit still certifies, and no
      marker is left behind afterwards.
9. [x] `just tripwire`.
10. [x] `REPORT-24EXAM-P6-builder.md` with `## 5. MEASURED AT `a675ae10` — the figures, so this file can be read alone

| check | result |
|---|---|
| `G0.3u` | **3/3 GREEN** (RED half 1 at `8a60fc08`) |
| whole `gates/D0` `-p 1 -count=1` | **ok, 338.013s** |
| bite A — delete the mark from `apply_one` | **RED half 1** |
| bite B — delete the clear from `ao_restore` | **RED half 3** |
| bite C — make the clear UNCONDITIONAL (HOLE 1) | **GREEN 3/3 — no arm moved. Prediction held.** |
| `--verify-applies gates/D0` | all **97** still apply |
| `--apply-all gates/D0` | **97/97 RED**, MUTANT PASS |
| `--apply-all gates/grounding-frame-punctuation` | **6/6 RED** |
| the killed-runner control (scratch repo, only `mutants.sh` swapped) | pre-fix `marker=(absent)`, `--exam-residue` **EXIT 0** → HEAD `marker=p01-break.sh`, **EXIT 1** naming it |
| `just tripwire` | **GREEN**, EXIT 0 |
| after every run: `git status --porcelain` / `.git/exam-worktree-active` | **empty / absent** |

Report: `REPORT-24EXAM-P6-builder.md`.

## HOLES`.

## 5. MEASURED AT `a675ae10` — the figures, so this file can be read alone

| check | result |
|---|---|
| `G0.3u` | **3/3 GREEN** (RED half 1 at `8a60fc08`) |
| whole `gates/D0` `-p 1 -count=1` | **ok, 338.013s** |
| bite A — delete the mark from `apply_one` | **RED half 1** |
| bite B — delete the clear from `ao_restore` | **RED half 3** |
| bite C — make the clear UNCONDITIONAL (HOLE 1) | **GREEN 3/3 — no arm moved. Prediction held.** |
| `--verify-applies gates/D0` | all **97** still apply |
| `--apply-all gates/D0` | **97/97 RED**, MUTANT PASS |
| `--apply-all gates/grounding-frame-punctuation` | **6/6 RED** |
| the killed-runner control (scratch repo, only `mutants.sh` swapped) | pre-fix `marker=(absent)`, `--exam-residue` **EXIT 0** → HEAD `marker=p01-break.sh`, **EXIT 1** naming it |
| `just tripwire` | **GREEN**, EXIT 0 |
| after every run: `git status --porcelain` / `.git/exam-worktree-active` | **empty / absent** |

Report: `REPORT-24EXAM-P6-builder.md`.

## HOLES

1. **The `restore_tree`-FAILURE arm is uncovered, and it is the one the finding calls direct.** The gate says
   so in its own header and `REVIEW-r129` §5 names it as the residual. My fix puts the clear behind
   `ao_restore`'s rc, so the arm's *implementation* is there — but nothing observes it, and no arm of `G0.3u`
   can: forcing a restore failure from outside the runner needs a fixture, which is the disease this gate
   exists to avoid. **A mutant CAN reach it**: move the clear from `ao_restore`'s success branch to
   unconditional, and no arm of this unit moves. **MEASURED (bite C): GREEN 3/3 — the prediction held.**
   Recorded here and in the report that lands the fix, rather than left for the next round.
2. **`--apply-live` is not observed by any half.** Halves 1 and 2 drive `--apply` and `--apply-all`; the third
   dispatch onto `apply_one` is livegate-only and needs Ollama, so no CI arm can reach it. It is fixed by the
   same lines (one function), so the fix is not partial — but the *certification* is, and the honest statement
   is that two of three routes are certified by run and the third by shared implementation.
3. **The mark/restore window is not atomic and cannot be.** A kill BETWEEN `sh "${msh}"` landing a mutation
   and `exam_worktree_mark` returning would still leave an unmarked dirty tree — the mark is one `printf` to
   a file in the git dir, taken before the mutation, so the window is inverted (marked-but-not-yet-mutated,
   the safe direction: `--exam-residue` clears a marker over a clean tree). I could not make it smaller
   without a lock, and a lock in the interrupt path is what 24RUN-P3 records failing.
4. **`mutant_applies` and `apply_one` now share the act but not the RESTORE.** `mutant_applies` tracks its own
   `ma_dmg` and `apply_one` uses `ao_restore`; the two clear sites are therefore two lines, not one, and a
   future edit can still diverge one from the other. Unifying the restore is a bigger change than this
   finding asks for and I did not take it.
5. **Nothing prevents the marker being written by a path with no restore at all.** `exam_worktree_mark` is a
   plain function; a future caller can mark and never unmark. The gate would catch it only if it left a
   marker after `--apply`/`--apply-all` specifically (half 3).
6. **`-p 1` is still mandatory and ungated** — sixth round; the reviewer's queue position 4. Obeyed by hand
   in every figure in the report.
