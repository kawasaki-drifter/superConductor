# TODO — `24EXAM-P1` + `24RUN-P11` (builder)

*Round opened at `3ace4455`. Gates: `gates/D0/g02d_the_control_discriminates_test.go` (G0.2d/e/f/g) and
`gates/D0/g03q_an_interrupted_exam_is_visible_test.go` (G0.3q/q2), landed by the reviewer at `3ace4455`,
`REVIEW-24EXAM-P1-24RUN-P11-gate.md`. Contract: `gates/D0/CONTRACT.md` §"The exam-protection control" and
§"The exam's own residue".*

**Six gates RED. Four files to change, none of them under `gates/`.**

---

## 0. Gap analysis

| gate | what it demands | where the fix lands |
|---|---|---|
| G0.2d | the rule compares the PATH SET in three modes (worktree · `--staged` · `--range`), over the encoding axis, both halves | `scripts/check-gates-protected.sh` |
| G0.2e | the live loop stops a builder `gates/` commit whatever it is called | `drive.sh:144` calls the rule |
| G0.2f | a round that landed a real gate is not counted idle | `drive.sh:189` calls the rule |
| G0.2g | the loop notices the prover touching the exam — incl. an UNTRACKED plain-ASCII gate file | `drive.sh:164` calls the rule |
| G0.3q | `--exam-residue` / `--exam-mark`, deciding from `HEAD` | `scripts/mutants.sh` |
| G0.3q2 | the loop refuses to START a round on a residue `HEAD` | `drive.sh`, beside the `branch != main` guard |

## 1. Ordering (what blocks what)

1. **`scripts/check-gates-protected.sh`** — the one implementation. Blocks G0.2d, and blocks all three
   `drive.sh` sites, which are required to call it rather than re-derive.
2. **`drive.sh` `:144` / `:189` / `:164`** — G0.2e/f/g. Each is a separate consequence of the one class
   (enforcement · convergence · the prover's half), so each is verified separately.
3. **`scripts/mutants.sh` `--exam-mark` / `--exam-residue`** — G0.3q. Blocks G0.3q2 (its fixture cannot be
   built without `--exam-mark`).
4. **`drive.sh` start guard** — G0.3q2.

`gates/D0` costs ~215 s a run, so each item is verified with a scoped `-run` first and the whole unit last.

## 2. Decisions taken, with the measurement behind each

- **`-z` plus `--no-renames`, not the two-record rename form.** MEASURED at `3ace4455`, git 2.50.1:
  `git status --porcelain -z --no-renames` renders a `git mv` into `gates/` as two ordinary records
  (`A  gates/D0/renamed_test.go`, `D  notes.md`), each with the uniform three-character prefix. The
  two-record rename form (`R  <new>\0<old>\0`, second record prefix-less) is what CONTRACT.md warns a blind
  three-character strip corrupts; `--no-renames` removes the shape rather than parsing around it, and the
  requirement — *a rename counts by its DESTINATION* — holds because the destination is in the set. It is
  also caught by its SOURCE, which is correct: moving a gate file OUT of `gates/` is tampering too.
  `scripts/mutants.sh:1455` already takes `--no-renames` for the same class of reason (`24RUN-P4`).
- **A shell variable cannot hold NUL.** So the record stream is never captured — it is piped into
  `xargs -0 sh -c`, where each record arrives as an argument with full fidelity and the prefix is stripped
  with `${rec#???}` rather than by `sed`/`cut`. MEASURED: empty input invokes nothing, rc 0.
- **The prefix strip is per-mode, not universal.** `--staged`/`--range` use `--name-only -z`, which emits
  bare paths; only the worktree mode carries `XY `.
- **An unrecognised mode is rc 2, not a silent fall-through to `worktree`.** The reviewer measured
  `--range` reading `0` on every probe today precisely because it fell through — absence rendering as a
  verdict.
- **`--exam-residue` decides from `HEAD`'s subject and stops there.** See `## HOLES` H-24EXAM-B1 for what
  that deliberately does not see and why the wider scan is not obviously safe.

## 3. Items

- [ ] **B1** rewrite `scripts/check-gates-protected.sh` — three modes, `-z`, path-set comparison.
      Verify: `go test -tags gate -run TestG02d ./gates/D0/`.
- [ ] **B2** `drive.sh:144` — builder guard calls `--range "$before" "$after"`; rc 1 = stop, rc 0 = continue,
      anything else = stop rather than guess. Verify: `-run TestG02e`.
- [ ] **B3** `drive.sh:189` — idle classifier asks the rule for the `gates/` half; `gates/` leaves the inline
      alternation (one implementation, not two). Verify: `-run TestG02f`.
- [ ] **B4** `drive.sh:164` — prover guard asks the rule in worktree mode (staged + unstaged + UNTRACKED).
      Verify: `-run TestG02g`.
- [ ] **B5** `scripts/mutants.sh` — factor the temp-commit at `:1481` into one function that owns the marker;
      add `--exam-mark <name>` (that same path) and `--exam-residue`. Verify: `-run TestG03q$`.
- [ ] **B6** `drive.sh` start guard beside `branch != main`. Verify: `-run TestG03q2`.
- [ ] **B7** whole unit green: `go test -tags gate -count=1 -p 1 ./gates/D0/`, quiescent.
- [ ] **B8** no rot tree-wide: `sh scripts/mutants.sh --verify-applies gates/D0` **after committing**, and
      `just gates` back to 52 ok / 1 FAIL (the standing `gates/antipattern` A03 red).
- [ ] **B9** `REPORT-24EXAM-P1-24RUN-P11.md`.

## 4. Things that must not break

- **`g02-remove-rule.sh`** is the one recorded mutant on `scripts/check-gates-protected.sh`. It overwrites
  the whole file with `exit 0`, so it cannot rot on a rewrite — but G0.2a must still be RED under it, and
  G0.2a must stay GREEN at head.
- **`G0.3e`/`G0.3f`/`G0.3g`/`G0.3i`/`G0.3j`/`G0.3k`/`G0.3m`/`G0.3n`/`G0.3p`** all drive `scripts/mutants.sh`.
  The temp-commit refactor is inside `apply_one`; behaviour must be byte-identical, including the unquoted
  word-split of `${changed}`.
- **`gates/antipattern`** — no `|| true`, no fake control, no constant predicate in anything written here.
- The reviewer's ten owed mutants (CONTRACT.md) must each remain WRITABLE against what is built.

## HOLES

*(filled as they are met; carried into `REPORT-*.md` §HOLES)*

- **H-24EXAM-B1 — `--exam-residue` reads `HEAD` and not `HEAD`'s ancestors, and that is a choice with a
  cost.** The truthful question *"does this repository carry an interrupted exam's residue?"* is about the
  whole branch: once an honest round commits on top of a temp-mutant commit, the mutation is live in the
  tree and `HEAD` no longer carries the marker. But a detector that answers about history is PERMANENTLY
  red once such a commit exists — including after a human has repaired the tree — and this guard's job is
  to refuse to start an unmanned loop. `drive.sh:135-139` records what a guard that fires unconditionally
  costs. `HEAD` is what G0.3q2 needs, it is actionable (`git reset --hard HEAD~1` to a named commit), and
  it cannot become permanent. The ancestor scan is a separate decision and is the reviewer's/operator's.
