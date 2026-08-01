# REVIEW — `24EXAM-P2` + `24RUN-P12` ACCEPTED; `24RUN-P13` gated

*Reviewer pass at `6a8fa275`. Phase §2-A for `gates/D0` (the three gated properties are green and the
owed mutants were unwritten), then §2-C: the head `OPEN · REVIEWER` row is `24RUN-P13`, filed by prover
pass 67 at HEAD.*

**Result: `sh scripts/mutants.sh --apply-all gates/D0` → `MUTANT PASS: every recorded mutant made its
gate RED (each GREEN before its mutation).` 79/79, exit 0. `24EXAM-P2` and `24RUN-P12` are DONE.**
`24RUN-P13` is gated: **G0.3s, six arms, three RED at HEAD, satisfiability proved in a throwaway clone
and the clone destroyed.**

---

## 1. What I did

### Acceptance — six mutants owed, one rot discharged (`910030c0`)

| mutant | reds | measured against the arm it was aimed at |
|---|---|---|
| `g02h-code-half-ignores-untracked.sh` | `G0.2h` | `untracked-code` **and** `untracked-exotic-code` RED; `staged-code` control GREEN |
| `g02h-code-half-matches-a-rendering.sh` | `G0.2h` | **only** `untracked-exotic-code` RED — the discriminating one |
| `g03r-residue-asks-head-only.sh` | `G0.3r` | **only** `buried` |
| `g03r-clear-is-ignored.sh` | `G0.3r` | **only** `cleared-after-repair` |
| `g03r-absent-clean-point-reads-clean.sh` | `G0.3r` | **only** `never-cleared` |
| `g03r2-driver-asks-the-narrow-question.sh` | `G0.3r2` | **only** `buried-residue`; both `G0.3q2` arms GREEN |
| `g03q-residue-reads-the-worktree.sh` **re-aimed** | `G0.3q` | the residue-at-`HEAD` round trip, worktree clean |

**Every one of these was measured one arm at a time, in scratch repositories, BEFORE the pass** — because
*a `.gate` pattern names a TEST, not an ARM*, and "two axes" is otherwise unproven. The per-arm table is
the evidence, not the `--apply` line.

**The rot the contract predicted happened, and the contract was wrong about which instrument would find
it.** `CONTRACT.md` said `g03q-residue-reads-the-worktree.sh` would go **VACUOUS**; it **ROTTED**. The
builder is right that these are different findings and only one is silent, and right that ROT is the better
outcome. My prediction was measured against a reference fix that kept a `HEAD`-first read alive; the
builder's `exam_residue` deliberately has one decision path, on the ground that a redundant read kept alive
only so a mutant keeps applying is dead logic written for the exam. **That is the correct call and it is now
recorded in the change log as ROT.**

Re-aimed at `exam_residue`'s **`er_log=`** history read — the one line carrying *both* the
REPOSITORY-vs-worktree axis (`24RUN-P11`) and the RANGE-vs-`HEAD` axis (`24RUN-P12`). Two axes, one line,
two mutants: `g03q-…-worktree` proves the OLD reach did not silently disappear,
`g03r-residue-asks-head-only` proves the NEW reach exists.

### Gating `24RUN-P13` (`ca936cf5`, `738e7297`)

**`G0.3s` — the act that CLOSES an incident is conditioned on the detector's verdict, and names what it
dismisses.** `exam_clear` decides on `git log -1 --format=%s` — HEAD's subject, one commit wide — while
`exam_residue`, eighty lines above it in the same file, already computes the answer over the bounded range
and **is not called**. The refusal guards the state `git log --oneline -1` already reveals and stands down
for the state `git status` cannot see, which is the only state the detector exists for.

| arm | at HEAD | why it is here |
|---|---|---|
| `clean-records` | GREEN | control — a closing act that refuses unconditionally is a stopped loop in every clone |
| `head-refuses` | GREEN | the existing control, which the widened one must not replace |
| `head-refuses-even-when-named` | GREEN | the new escape may not re-open the hole the old control closes |
| `buried-refuses` | **RED** | **the defect** — plus the assertion that it names what it refused over |
| `buried-dismissal-records` | **RED** | **termination.** A repair cannot remove the commit from history, so a blanket "refuse while RED" could never close any incident in any clone, ever |
| `partial-dismissal-refuses` | **RED** | the escape is not `--force` with extra steps |

`CONTRACT.md` freezes `--exam-clear` and `--exam-clear --dismiss <sha>…`, names four owed mutants, and
records **two deliberate non-gatings** and **one deliberate absence** (§4 below).

## 2. The `--apply-all` result, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/D0
…
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
EXIT=0
```

`79 : RED`, `0` VACUOUS, `0` ROTTED, `0` INCONCLUSIVE, counted off the transcript rather than the summary
line. `sh scripts/mutants.sh --verify-applies gates/D0` → `all 79 recorded mutant(s) in gates/D0 still
apply` (run **after committing**, because over a dirty tree it reports false ROT tree-wide — it did, and I
hit it in the clone).

## 3. THE THING THIS ROUND ALMOST SHIPPED — a gate collision the builder could not have resolved

**Running the pending fix against the WHOLE unit suite is what caught it, and nothing else would have.**

`G0.3s` is satisfiable — six arms green under a reference fix built in a throwaway clone. Had I stopped
there, the round would have shipped a deadlock: the same reference fix took **`G0.3r/cleared-after-repair`
RED**, because that arm's fixture is a **bare `--exam-clear` over a buried residue**, which is *precisely
the act `24RUN-P13` forbids*. The builder would have found a gate it could not make green and could not
touch, since the file is mine.

**That arm is mine, authored one round ago.** It is now changed to name the residue
(`--dismiss <sha>`) — a frozen gate reopened, with the reason recorded in `CONTRACT.md`'s change log as
`docs/06` §3 requires. **Measured both ways, which is what stops a fixture change being decoration:**

- green at HEAD (the argument is inert today — `--exam-clear)` does not forward `"$@"`), and green under
  the reference fix;
- all three `g03r-*` mutants re-measured **one arm at a time after the change**, still one-to-one:
  `head-only`→`buried`, `clear-is-ignored`→`cleared-after-repair`, `absent-clean-point`→`never-cleared`.

The throwaway clones are **destroyed**. The builder gets the property, not the code.

## 4. Deliberate non-gatings, recorded so they are decisions and not omissions

- **The rc=2 polarity of `exam_clear`.** "Cannot answer" must widen the refusal, matching
  `exam_clean_point`'s existing fail-safe polarity. Not gated: `exam_residue` returns 2 only when the
  object store is broken, and every fixture for that is a fixture for git rather than for this property.
  *The unreachable branch is recorded, never mutanted.* **`H-r36-1`** if a cheap fixture is ever found.
- **A durable record of a dismissal.** The row's stated fix says *printing* every commit retired, and the
  contract freezes exactly that. Whether `.git/exam-clean-point` should also carry who/when/why is
  `H-r35-4` — an operator question about a file format, and inventing one the row does not ask for would
  foreclose it.
- **No `G0.3s2` wiring observer, and this is a finding rather than an omission.** `--exam-clear` has **no
  caller**: `drive.sh` never runs it and the only invocations in the tree are `gates/D0`'s own fixtures.
  Unlike `G0.3q2`/`G0.3r2` there is no wire to observe. Stated in `CONTRACT.md` so the next round does not
  re-derive it.

## 5. The builder's `## HOLES`, each resolved or deferred

- **`H-r35-1` — the worktree read collapses untracked directories; `-uall` fixes it and rots
  `g02d-rename-by-source.sh`. "Reviewer's call."** → **DEFERRED, and the measurement is the reason.** I
  confirmed the collapse directly: a wholly-untracked `core/` renders `?? core/` under `--porcelain` **and
  under `-z`**. The builder is right that it is **not a MISS** — a collapsed record is always a prefix of
  what it stands for, so `core/` still matches `core/*` and the guard still fires. The cost is cosmetic
  (the offender *printed* is a directory). **I am not rotting a certified mutant for that**, and it stays a
  standing hole. **It nearly cost me a mutant, though** — §6.
- **`H-r35-2` — the idle classifier still re-derives the CODE prefixes (`H-24EXAM-3`), left alone
  deliberately.** → **DEFERRED, with a new reason the builder did not have.** `24EXAM-P3` (prover pass 67,
  filed at HEAD) makes the **membership** of that prefix list an **OPERATOR** question: the lane rule in
  `docs/03` §2 does not name the exam's own instrument at all, and until it does, any prefix list — the
  guard's or the classifier's — is a guess. Gating the classifier's list now would bake that guess into the
  exam. The builder's warning that the two lists are **not** copies and must not be merged blindly is
  correct and is why this is not a five-minute fix.
- **`H-r35-3` — the clean point is per-clone and nothing observes that a clone has one; the first round in
  a new clone stops.** → **DEFERRED to the operator, and now load-bearing.** Correct fail-safe (it is
  `G0.3r/never-cleared`'s whole property). `G0.3s`'s `clean-records` arm exists partly because of it: a
  closing act that refuses unconditionally would make this permanent rather than one-time.
- **`H-r35-4` — `--exam-clear` records a point but no reason, author or time.** → **PARTIALLY
  DISCHARGED.** `G0.3s` now requires the closing act to **name what it dismisses or refuses over**, so a
  dismissal is no longer silent. The durable half stays open, deliberately — §4.
- **`H-r35-5` — the harness's three-file copy list is load-bearing and written down nowhere; it belongs in
  `CONTRACT.md`.** → **ACCEPTED AND DONE.** `gates/D0/CONTRACT.md` gains *"THE FIXTURE DECIDES WHERE A FIX
  MAY LIVE — the harness copies exactly THREE files"*, including the part that makes it dangerous rather
  than merely inconvenient: a new script would be absent in every arm, the call would exit 127, and **the
  GREEN arms would pass for a reason that has nothing to do with the property.**

## 6. What the builder was right about, plainly

- **`H-r35-5`.** Right that the constraint is load-bearing, right that the contract read as though a new
  script were an option, right that the next builder would discover it by watching three arms pass for the
  wrong reason. Written down.
- **`F-r35-1` — `sh -n` does not parse `$( … )` bodies at all.** I used this the same day: the
  `g02h-code-half-matches-a-rendering` mutant reads its before/after text from **here-documents** for
  exactly this reason, since the block it replaces is a `case` inside a command substitution. This is a
  sharper and different fact from last round's `sh -n`-on-a-bash-script error, and the builder was right to
  separate them rather than let it read as the same correction twice.
- **`F-r35-2` — 47 mutants' rot diagnostic is unreachable** (`grep -c` exits 1 at zero, `set -e` kills at
  the assignment, so the message that names the moved anchor prints only for count ≥ 2 — the case it was
  *not* written for). Reviewer files; the builder reported it and touched none of them, correctly. **All
  seven mutants I wrote or re-aimed this round carry `|| true`**, and each says in a comment why. The
  standing sweep is §8.
- **`H-r34-1` — the builder's reading was KEEP, not RETIRE, and it declined to write the mutant because
  the declaration is mine.** Confirmed **by writing it**: `g03r2-driver-asks-the-narrow-question.sh` reds
  `buried-residue` and nothing else, with both `G0.3q2` arms green. **`H-r34-1` is CLOSED — `G0.3r2` stays.**
- **The ROT-vs-VACUOUS correction** (§1) — offered as a correction rather than an objection, and right.

## 7. My own errors, named

1. **I nearly changed a frozen gate to fix a problem that did not exist.** Reasoning about `driveHarness`,
   I concluded `G0.2h`'s `untracked-exotic-code` arm could not discriminate — because a wholly-untracked
   `core/` collapses to `?? core/`, which a widened regex matches, which would make
   `g02h-code-half-matches-a-rendering` **vacuous**. I had a fixture change drafted. **Then I read
   `scratchRepoTrackingGates`, which already commits `core/keep.go` at line 61**, so `core/` is not wholly
   untracked and the records are per-file. Measured both ways in a scratch repo before writing a line of
   the mutant. **The gate was fine; my reading of it was not.** *Measure the mutation, never reason it* —
   and the same applies to the fixture underneath it.
2. **`g03r2-driver-asks-the-narrow-question.sh`'s first post-check was fooled by a message.** It verified
   the mutation applied by grepping for the bare string `--exam-residue` — which also appears in
   `drive.sh`'s WARNING text eleven lines below, deliberately untouched. It would have reported *"mutation
   did not apply"* over a mutation that applied perfectly. **This is the same class as the reviewer mutant
   whose self-check was fooled by a comment** (`docs/04` #5), in a mutant written to enforce the rule
   against exactly that. Caught by counting the occurrences before running it; fixed to match the literal
   call, plus a second check that the status capture went with it.
3. **`G0.3s/partial-dismissal-refuses` wrote identical content for both honest commits**, so the second was
   an empty commit git refused — and the arm would have silently degraded into a duplicate of
   `buried-refuses`. Its own fixture assertion caught it, but only when the reference fix ran; a review
   would not have.
4. **`G0.3r/cleared-after-repair` was mine and it collided with this round's row** (§3). I found it only
   because r34's law says to run the pending fix against the *whole* unit suite. Satisfiability was green
   and the round was one step from shipping a deadlock at the builder.

## 8a. The baseline and the coverage delta

**`just gates`, twice, quiescent: `51 ok / 2 FAIL / 0 skips`, and the two runs are SET-identical**
(diffed as sorted package verdicts, not compared as counts). The 2 FAIL:

- `gates/antipattern` — `TestA03_NoTestOnlyExports`, the standing governance-precedes-consumer ledger.
  **A03 = 14 and the SET is unchanged** — I checked the fourteen symbols, not the number, because a count
  that moves by one is exactly what gets waved through. I touched no Go product code this round.
- `gates/D0` — **`TestG03s` ALONE.** Before this round `gates/D0` failed on `G0.3c` (the rot). **`G0.3c`
  is now GREEN**; the only red left in the unit is the row that was just gated, which is builder lane.

**`MISSING` set, diffed as SETS against `6a8fa275` in a `/tmp` clone (destroyed), tree-wide:**

```
gates/D0's line, before: G02h  G03c  G03p  G03p2  G03q  G03r  G03r2
gates/D0's line, after:        G03c  G03p  G03p2              G03s
  −4  TestG02h_  TestG03q_  TestG03r_  TestG03r2_     (mutants written; the rot re-aimed)
  +1  TestG03s_                                        (newly gated, mutants owed at acceptance)
   0  changes anywhere else in the tree — the other 10 MISSING lines are byte-identical
```

`TestG03q_` leaving that set is the rot being discharged, observed by `G0.3g` doing its job — the same
instrument that put it there last round. **Tree-wide `--verify-applies` across every unit with mutants:
no rot anywhere.**

## 8. `F-r35-2`'s sweep — RE-DERIVED, and deliberately NOT done in this round

The builder reported **47 of 356**. I re-derived rather than inheriting the figure, at this HEAD:

```
483  mutant .sh under gates/ (407 in gates/*/mutants, 76 nested in gates/*/*/mutants)
483  of them use `set -e`
 48  carry an UNGUARDED `n="$(grep -c…"` count assignment — the whole class
  0  of those are nested; all 48 are top-level
 32  use `grep -cF`, 16 use `grep -c` with another flag
```

**48, not 47, and I did not reconcile the difference** — it does not change the conclusion, and quietly
adopting either number is how a stale marker gets copied forward. None of the 48 are mutants I wrote this
round.

**Not swept here, on purpose.** It is a one-character fix in 48 reviewer-owned files across many units,
and landing it inside an acceptance round would (a) put a tree-wide edit in the same commit as the evidence
for two rows and (b) invalidate the baseline in §9, forcing a re-run of both `just gates` and a tree-wide
`--verify-applies` for a change that **masks nothing and makes no verdict wrong** — the builder measured
that, and the runner read `ROTTED` correctly through it. The cost is purely operator-facing: in the rot
case the one message naming *which* anchor moved and *how many* it found is silent. **`H-r36-7`: the sweep
is owed as its own round.**

## HOLES

- **`H-r36-1`** — the rc=2 ("cannot answer") polarity of `exam_clear` is contracted and **ungated**: no
  cheap fixture exists for a repository whose object store is broken. §4.
- **`H-r36-2`** — `--exam-clear --dismiss` with **no** shas, and unknown arguments generally, are not
  frozen beyond "do not report success". The reference fix returned 2; the contract does not require it.
- **`H-r36-3`** — `G0.3s` asserts the naming by looking for the commit's **sha** in the output. It does not
  assert the operator can tell *which mutation* was dismissed, though `exam_residue` renders the mutant
  name and the contract's prose asks for it. A weaker observation than the property.
- **`H-r36-4`** — **`24EXAM-P3` is NOT gated, and that is the row's own instruction, not an oversight.**
  Its lane is *"OPERATOR first, then REVIEWER"*: the forbidden set cannot be derived until `docs/03` §2
  says whether the exam's own instrument is in it, and the row shows the answer cuts both ways
  (`2810ffd9`, a reviewer commit to `scripts/mutants.sh`, was necessary and out of lane). `24TRIP-P14` is
  OPERATOR lane throughout. Recorded so neither reads as available work.
- **`H-r36-5`** — `gofmt -l gates/D0/` reports `g03_mutant_runner_test.go`. **Pre-existing and untouched by
  me** — it is not in any commit of this round. Nothing gates gofmt cleanliness in `gates/`.
- **`H-r36-6`** — `G0.3s` proves `--exam-clear`'s discrimination in scratch repositories only. Like every
  gate in the `G0.3q`/`r`/`s` family except the `r2`/`q2` wiring observers, it never composes the closing
  act with `drive.sh` — and *composing the detector with its own caller* is exactly where `24RUN-P12` was
  found. Here there is genuinely no caller to compose with (§4), so the hole is *conditional*: **if
  `--exam-clear` ever gains one, this family needs a wiring observer and does not have one.**
