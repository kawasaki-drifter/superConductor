# TODO — `24EXAM-P2` + `24RUN-P12` (builder, r35)

Lane: `REVIEW-24EXAM-P1-24RUN-P11-accept.md` §6 — `24EXAM-P2` then `24RUN-P12`, both GATED, both
builder lane. Contract: `gates/D0/CONTRACT.md` §"The prover guard's CODE half" and §"The residue
survives BURIAL".

## 0. Measured baseline, before writing anything

`go test -tags gate -count=1 -p 1 -run 'TestG02h_|TestG03r_|TestG03r2_' ./gates/D0/`

| gate | arms RED at `60eeb2c6` | matches the reviewer's table |
|---|---|---|
| `G0.2h` | `untracked-code`, `untracked-exotic-code` (2 RED / 3 GREEN) | yes |
| `G0.3r` | `buried`, `quiescent`, `cleared-after-repair`, `never-cleared` (4 RED) | yes |
| `G0.3r2` | `buried-residue`, `ordinary-history` (2 RED) | yes |

`G0.3r`/`G0.3r2` are red on `--exam-clear` being absent, except `never-cleared`, which is red on the
defect itself (buried residue reported CLEAN, exit 0).

## 1. THE CONSTRAINT THAT DECIDES THE PLACEMENT — measured, not reasoned

`driveHarness` (`gates/D0/g02d_the_control_discriminates_test.go:184-208`) copies **exactly three**
files into the scratch repository it drives:

    drive.sh · scripts/check-gates-protected.sh · scripts/mutants.sh

**So a new script cannot be the home of the code half.** It would be absent in every `G0.2h` arm, the
call would exit 127, `code could not answer → Stopping` would fire, and the transcript would not
contain `THE PROVER TOUCHED` — the three GREEN arms would pass for the wrong reason and the two RED
arms would stay red. The fix must live in one of those three files.

That leaves two placements, and this is the price of each against the mutant corpus
(`builder-24sec8`: PRICE A PLACEMENT AGAINST THE MUTANT CORPUS FIRST):

| placement | mutants rotted | verdict |
|---|---|---|
| inline in `drive.sh` | none | works, but it re-derives a path-set comparison in the driver — the shape `24EXAM-P1` exists to remove, and a fix at one site that is not a fix to the class |
| a `--code` mode in `check-gates-protected.sh`, **beside** the `gates/` block, touching no anchored line | **none, if and only if** three anchors stay byte-identical | **chosen** |

The three anchors that must not move:

1. `gates_hit="$(emit_paths | xargs -0 sh -c ` … through … `' _ "${strip}")"` —
   `g02d-compare-the-rendering.sh` splices that whole region with `awk`, starting at the first line
   and ending at the line containing `_ "${strip}")"`. **Adding an argument to the `xargs` call
   breaks the terminator and the splice runs to EOF.** So the code block gets its own `xargs` call
   and adds nothing to that one.
2. `      gates/*) printf "%s\n" "${p}" ;;` — `g02d-drop-the-anchor.sh`, count must stay 1.
3. the three `emit_paths` case lines with `--no-renames` — `g02d-rename-by-source.sh`, count 1 each.
   **This is why the worktree read cannot gain `-uall`** (see HOLES).

`emit_paths` is REUSED (it is outside the spliced region and outside all three anchors), so the `-z`
record stream has one implementation, which is the contract's "one implementation, not five".

## 2. Work items, in order

1. **[24EXAM-P2] `scripts/check-gates-protected.sh` gains `--code`** — worktree scope, refusing
   `core/ services/ api/ cmd/ ingestion/`, over the same `-z` record stream, matched per PATH.
   Placed *before* the `gates/` block and returning from there: **guard BESIDE, not instead of**
   (the standing law). Worktree scope only — `--staged`/`--range` code modes have no caller and a
   mode with no caller is a stub.
2. **[24EXAM-P2] `drive.sh` prover guard** — `gates_touched --code` replaces the
   `grep -E '^\s*[AM] +(core/|…)'` capture. `gates_touched`'s NAME is not changed: three certified
   mutants anchor on `  if gates_touched; then` and `gates_touched --range "$before" "$after"`.
3. **[24RUN-P12] `scripts/mutants.sh --exam-clear`** — record `HEAD` in `<git-dir>/exam-clean-point`.
   Untracked by design: recording a clean point must not itself be a commit inside the loop, and a
   fresh clone must read RED, not clean.
4. **[24RUN-P12] `scripts/mutants.sh --exam-residue` widened** — scan `<clean-point>..HEAD`; with no
   clean point recorded, scan the whole history (fail-safe). Unresolvable clean point ⇒ treated as
   absent ⇒ unbounded. `git log` failing ⇒ exit 2, never 0.
5. **Run `--exam-clear` on the LIVE repository after landing.** Not optional: `cf0d1d0a` is in
   `main`'s ancestry forever, so without a recorded clean point the widened detector is RED here and
   **`drive.sh` refuses to start every round**. The repair happened at `2810ffd9`; `--exam-clear` is
   the act that records it.
6. Re-run the three gates, then the whole `gates/D0` suite (the pending fix's ROT is what the *whole*
   suite measures — r34's law).
7. `REPORT-*.md` with `## HOLES` — filed even if green (the reviewer's standing request; last round
   had no report at all).

## 3. THE ROT THIS ROUND OWES — stated before it is measured

`gates/D0/CONTRACT.md` §"AN EXISTING MUTANT WILL ROT IN THIS ROUND": the `24RUN-P12` fix kills
`g03q-residue-reads-the-worktree.sh`, which perturbs `exam_residue`'s `HEAD`-only subject read. **The
mutant is in `gates/` and the builder may not touch it — the re-aim is the reviewer's, at
acceptance.** What this round owes is to (a) not delete it, (b) not route around it, and (c) name the
line that carries the `HEAD`-vs-history decision afterwards, measured, so the re-aim is one move.

**Design choice, and it is deliberate:** the widened `exam_residue` has ONE decision path, not a
`HEAD`-first fast path with a scan behind it. A redundant `HEAD` read kept alive only so an existing
mutant keeps applying is dead logic written for the exam rather than for the property. The
consequence is that the mutant **rots (fails to apply) rather than going vacuous (silently green)** —
which is the better of the two failures: rot is reported by `--verify-applies` and reaches the
`MISSING` set (`G0.3g`), vacuity is only ever seen by an `--apply-all`. **To be MEASURED both ways,
not asserted.**

## HOLES

- **`H-r35-1` — `check-gates-protected.sh`'s worktree read still collapses untracked directories,
  and I could not fix it without rotting a certified mutant.** `git status --porcelain -z` reports a
  wholly-untracked directory as one record naming the DIRECTORY. `-uall` fixes it; the line is
  `g02d-rename-by-source.sh`'s anchor (count must be 1, matched on `porcelain -z --no-renames`), so
  adding `-uall` rots that mutant. **It is not a MISS for the `--code` question** — a collapsed
  record is always a prefix of the paths it stands for, so `core/` still matches `core/*` — but the
  offender PRINTED is a directory rather than the file, and `CONTRACT.md` names the same collapse as
  the reason `G0.2a`'s reject half has never observed a per-file path match. Reviewer's call: it is a
  one-token edit plus a re-authored mutant.
- **`H-r35-2` — `drive.sh`'s idle classifier still re-derives the CODE prefixes** (`:189`, the
  non-`gates/` half). That is `H-24EXAM-3`, which the reviewer explicitly declined to gate this round
  ("a third property, its own row"), so it is **left alone deliberately, not overlooked**. With
  `--code` in place the fix is a `--range` mode on the same script. Recorded so the two prefix lists
  now sitting in the tree are a known state, not a discovered one: the classifier's list is WIDER
  (`app/ eval/ scripts/ justfile go.(mod|sum)`) because it answers a different question — "did this
  round land source" — so they are not a copy of each other and must not be merged blindly.
- **`H-r35-3` — the clean point is per-clone, and nothing observes that the LIVE clone has one.**
  A fresh clone of this repository reads RED until an operator runs `--exam-clear`, by design
  (`never-cleared`). That means the very first round in any new clone stops. Correct fail-safe,
  operator-visible cost, no gate observes it.

---

## STATUS AT HANDOFF (r35 builder done)

All six work items DONE. `REPORT-24EXAM-P2-24RUN-P12-builder.md` is the deliverable; this file is
memory only.

- `db8a0ecc` 24EXAM-P2 — G0.2h ok, TestG02* all ok
- `6b415e85` 24RUN-P12 — G0.3q/G0.3q2/G0.3r/G0.3r2 all ok
- live `--exam-clear` run at `6b415e85` after verifying the `2810ffd9` repair independently
- `gates/D0` FAILs on `G0.3c` ALONE — the contract-predicted rot, reviewer's file, NOT touched
- tree-wide `--verify-applies`: exactly 1 rot; `MISSING` set +1 (`TestG03q_`), nothing else moved
- `just gates` 51 ok / 2 FAIL / 0 skips, twice, SET-identical; A03 = 14, set unchanged

Holes `H-r35-1`…`-5` and findings `F-r35-1`/`-2` are in the REPORT, not here.
