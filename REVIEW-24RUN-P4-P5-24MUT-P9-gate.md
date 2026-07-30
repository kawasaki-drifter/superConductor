# REVIEW — the three REVIEWER-lane rows from prover pass 51 get gates, and `gates/D0` is green again

*Reviewer pass, 2026-07-30. Base `d2db720b`. Committed at `0c284624`, `55bb3427`, and the docs commit above
this file.*

**Phase: B and C at once.** `--apply-all gates/D0` was failing at HEAD — my file, my repair — and the three
`OPEN` `REVIEWER`-lane rows from pass 51 needed gates. Both are done. **No product code was written.**

---

## 0. The one-line state

| | before this pass (`d2db720b`) | after |
|---|---|---|
| `--apply-all gates/D0` | **39 RED + 1 FAILED TO APPLY, rc 1** | **40 RED, rc 0** |
| `gates/D0` under `just gates` | **FAIL** (unintended — `G0.3c`) | **FAIL** (intended — four reviewer-first reds, named in §5) |
| gates observing `24RUN-P4` / `24RUN-P5`(3) / `24MUT-P9` | none | `G0.3e` · `G0.3g` · `G0.3f`, seven arms, **4 RED / 3 GREEN** |

---

## 1. I re-measured all three rows before touching anything. All three are live, exactly as filed.

**`24RUN-P5` — `gates/D0` was RED at HEAD.** Independent of the audit, one captured whole `--apply-all
gates/D0` at `d2db720b`:

```
g03b-missing-is-not-a-hard-stop: expected exactly 1 'MISSING mutants for' emitter in
                                 scripts/mutants.sh, found 2. The coverage verdict
                                 has been reshaped — re-author this mutant.
  g03b-missing-is-not-a-hard-stop.sh: FAILED TO APPLY — the mutation did not take. …
MUTANT PASS FAILED: …
RC=1
```

39 `RED` + 1 `FAILED TO APPLY` = **39/40**, and `REPORT-r16-runner-builder.md` records `40/40` and `0 rot`.
`grep -c 'MISSING mutants for' scripts/mutants.sh` → **2**: the emitter at `:541`, and **prose at `:601`**
added by `572ebf26`, the round's own comment-only REPORT commit.

**`24MUT-P9` — the no-op carve-out is still there.** `verify_coverage:529` reads
`applies_cached …; [ "$?" -eq 1 ] && continue` — rc 1 only — and the comment at `:528` still says
*"3 (NO-OP) still counts"*, one line under a producer whose header now says the opposite. Reproduced here as
`G0.3f`: a synthetic bare-`g` unit whose one mutant is `exit 0` prints the NO-OP disqualification and
`all gates in … have a recorded mutant that still applies` **in the same run**.

**`24RUN-P4` — reproduced in-repo, and it destroys a tracked file.** `G0.3e`'s first run, one synthetic
1-gate:1-mutant unit whose mutation is `git mv` on a tracked fixture:

```
runner output:  all 1 recorded mutant(s) in g03e4066015619 still apply
before:  ?? g03e4066015619/            (tree otherwise clean)
after:   D  gates/D0/fixtures/g03e-move-target.txt
         ?? g03e4066015619/
```

**The file was gone from the worktree and from the index, and the sweep printed a clean verdict and exited
0.** That is the row's claim, in this repository, on a clean tree.

---

## 2. The repair — `g03b`'s census is anchored (`0c284624`)

`gates/D0/mutants/g03b-missing-is-not-a-hard-stop.sh`. The census was `grep -c 'MISSING mutants for'` over
the one file in this repo whose comment mass exceeds its code. It is now
`grep -cE '^[[:space:]]+echo "MISSING mutants for:'` — leading whitespace followed **immediately** by the
`echo`, which a `#` comment cannot match however much of the emitter it reproduces.

**Two-arm control on the repair**, same file, the same injected prose (a comment quoting the emitter):

```
unanchored count: 3      anchored count: 1      REPAIRED-GUARD RC=0
```

**This lesson was already banked and I did not apply it.** `24COST-P7` recorded *a doc comment quoting the
code defeats a textual count*, remedy *anchor to `^[[:space:]]+`*. `g02c-just-gates-runs-everything.sh`,
written in the same round as the breakage, **does** anchor and was unaffected. The repair is the recorded
remedy, applied where it was not.

`--apply-all gates/D0` after the repair, verbatim tail:

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
RC=0
```

40 of 40. (The first re-run after this looked like a `G0.3c` regression; it was the recorded gotcha —
`gates/D0/CONTRACT.md` and `GATES.md` were dirty, so every D0 mutant read as SELF-MUTATION. Committed, then
40/40, rc 0.)

---

## 3. Gates added (`55bb3427`)

Written against properties, not against code — `scripts/mutants.sh` does not have any of these yet.

### `G0.3e` — the restore is TOTAL, and the runner may not assume so

`gates/D0/g03e_restore_is_total_test.go`. Two halves:

1. **A mutation that MOVES a tracked file must leave the tree byte-identical.** Observed as `git status
   --porcelain` before vs after one `--verify-applies`, plus the fixture's bytes, plus the move destination
   being gone. **RED today.**
2. **The operator's uncommitted work — a MODIFIED tracked file and a STAGED-NEW one — must survive the same
   sweep.** **GREEN today**, and it is the arm that stops half 1 being passable by `git checkout -f .` or
   `git stash`: the property is *the tree is what it was*, not *the tree equals HEAD*.

And, asserted first and separately, the aggravating half: **a tree that is not what it was may never coexist
with a clean verdict and rc 0.** `restore_tree`'s exists-at-base arm prints `could not restore … CONTINUING
with the rest.` and returns 0 regardless — `docs/04` A04 written into the mechanism built to catch it — and
`verify_applies` `cat`s the per-mutant log **only when the mutant FAILS**, so a destructive restore under a
*succeeding* mutant goes to a temp file nobody reads.

**What it deliberately does not assert: that renames are handled.** The partition also fails to model copy,
mode change, symlink and submodule, and the shape after those is not enumerable from here. *A fix at one site
is a hypothesis about a CLASS* — so the gate asserts the invariant that makes every shape a non-event, which
is also what the row's own fix shape asks for.

### `G0.3f` — a NO-OP is not coverage on the per-GATE route

`gates/D0/g03f_noop_is_not_coverage_test.go`. Both halves on the bare-`g` route specifically: a gate whose
only evidence is `exit 0` must read MISSING (**RED today**); a gate whose mutant really applies must still
read covered (**GREEN today**).

**It does not assert the exit code, on purpose.** `coverage_and_rot` runs the rot sweep first and the sweep
already fails on a no-op, so rc is 1 before and after any fix — an rc assertion would be **green over the
defect**. The observation is the verdict LINE.

### `G0.3g` — a rot reaches the `MISSING` line even in a multi-mutant gate

`gates/D0/g03g_a_rot_reaches_missing_test.go`. Three arms: the id route (**RED**), the per-GATE route
(**RED**), and the control — nothing rotted still reads covered (**GREEN**).

This narrows the question from *does SOME recorded mutant naming this gate still apply* to *does EVERY
recorded mutant naming this gate still apply*, which is the honest question given **why** a gate has two
mutants: they observe two different halves of its property. `G0.3b` is the case in point — half 1 asserts the
word, half 2 asserts the hard stop — and it is exactly the gate whose rot rode through a whole round.

**Verdicts, measured at `55bb3427`:**

```
--- FAIL: TestG03e_RestoreLeavesTheTreeAsItFoundIt
--- PASS: TestG03e2_RestoreDoesNotEatUncommittedWork
--- FAIL: TestG03f_ANoOpIsNotCoverageOnThePerGateRoute
--- PASS: TestG03f2_AnApplyingMutantIsStillCoverageOnThePerGateRoute
--- FAIL: TestG03g_ARotReachesMissingOnTheIdRoute
--- FAIL: TestG03g2_ARotReachesMissingOnThePerGateRoute
--- PASS: TestG03g3_NoRotStillReadsCovered
```

**Every anti-vacuity arm is green today**, so none of the four reds is a runner that flags everything. Every
other D0 gate is green, and `--verify-coverage gates/D0` names all seven new gates MISSING, which is the
builder's signal and not a defect.

Three tracked fixtures ship with them (`g03e-move-target.txt`, `g03e-dirty-target.txt`,
`g03-applying-target.txt`): a synthetic mutant that certifies something must mutate something real, which is
`G0.3b`'s own lesson (`g99-synthetic-target.txt`) and the reason the no-op rule could be written at all.

`gates/D0/CONTRACT.md`'s change log carries all three, with the measurement that justified each.

---

## 4. The sweep `24RUN-P5` fix shape (1) asks for — measured, and NOT finished. Read this part.

The row says: *anchor every textual census to a code-shaped line, **as a SWEEP over every count-guarding
mutant, not a repair of `g03b`***. I ran the sweep as a measurement. I did **not** complete it as a repair.

**Method** (throwaway clone at `0c284624`, per mutant, script preserved at `/tmp/sweep51/prose-sweep.sh`):
run the mutant on a clean tree; take the files it wrote plus the source paths it names literally; append to
each **one block of prose that quotes every line of the file as a comment**; run the mutant again. A mutant
that now refuses has a census a doc comment can defeat. That is the `572ebf26` shape and nothing else.

**Result: 193 of 346 recorded mutants are defeated. 147 survive. 6 unmodelled** (their only target is a
`.plist`, a `.md` or a `CONTRACT.md`, none of which this models).

| unit | defeated | | unit | defeated |
|---|---|---|---|---|
| `zeroize-staging` | 29 | | `L1.3` | 5 |
| `D0` | 21 | | `L1.2` | 5 |
| `zeroize-plaintext` | 19 | | `verb-injection` | 4 |
| `L2.3` | 14 | | `L2.1` | 4 |
| `L2.4` | 11 | | `L1.1` | 4 |
| `L2.2` | 11 | | `verbs-substance` | 3 |
| `zeroize-shred` | 10 | | `verb-cite` | 3 |
| `provision-dek` | 10 | | `provision-reopen` | 3 |
| `bounded-read` | 10 | | `STORE` | 3 |
| `guard-output` | 9 | | `L2.5` | 3 |
| `superd-resolve` | 7 | | `loadverify` | 2 |
| | | | `runsh-banner` · `operator-runtime` · `L2.6` | 1 each |

**What the number means, precisely, and it is not "193 mutants are broken".** The probe quotes *every* line,
so a mutant is defeated iff its census is unanchored — i.e. it would break *if someone quoted that particular
line in a comment*. It is a measure of exposure, not of damage. Two forms show up and both are fail-SAFE: a
pre-check refusing (`found 2 … re-author this mutant`) and a post-check refusing (`the guard is still present
— mutation did not apply`). Either way the mutant reports ROTTED / FAILED TO APPLY. **Nothing in this class
produces a false green.** What it produces is what it produced last round: a red exam, a lost round, and a
report that says `0 rot` because the round's evidence predates its own last commit.

**Why I stopped, and what I am handing on.** Repairing 193 reviewer files in one pass, by script, is 193
unverified edits to the corpus that certifies everything else, made by the party this prompt says to expect
to be wrong; and the only mechanical proof that a repair did not break a mutation is `--apply-all` per unit,
i.e. `just mutants` tree-wide. I repaired the one that had actually broken and left the rest measured and
named. **This is a hypothesis about a class discharged at one site, and I am saying so rather than implying
coverage I do not have.** The full 193-name list is at `/tmp/sweep51/out/report.txt` from this pass; it is
regenerable in ~10 minutes from the recorded method, and regenerating it is the right move next round because
the set moves with the source.

**The shape I think this wants, and did not build:** a shared census helper the mutants call
(`code_count <pattern> <file>`, comment lines stripped) rather than 193 hand-anchored greps. That is a
convention change across `gates/*/mutants/`, it is the reviewer's to make, and it should be one pass' whole
job. Recorded here as the proposal, not smuggled in.

**Why I did not write a gate for it.** A `G0.3h` asserting *no recorded mutant's census is defeatable by
prose* would be RED in 25 units on the day it landed and would stay red for as long as the repair takes —
and a standing red is how `A04` and `A05` hid behind `gates/antipattern`'s A03 red for nine commits. A gate
whose green requires work nobody has scheduled is a backlog wearing a gate's name.

---

## 5. What is RED at HEAD after this pass, and what is NOT expected

**`gates/D0` — four tests, all mine, all reviewer-first:** `TestG03e_RestoreLeavesTheTreeAsItFoundIt`,
`TestG03f_ANoOpIsNotCoverageOnThePerGateRoute`, `TestG03g_ARotReachesMissingOnTheIdRoute`,
`TestG03g2_ARotReachesMissingOnThePerGateRoute`. **`gates/antipattern` — the standing A03 ledger red, at its
recorded 14.** *Anything else red in `gates/D0` is not expected and is a regression*, and I am writing that
sentence because the recorded failure mode is precisely a new red disappearing into an old one
(`a04-a05-hide-behind-a03-red`), which is also half of how `24RUN-P5` survived.

---

## 6. `24RUN-P5` fix shape (2) — a round's evidence must cover the commit that publishes it

**I cannot gate this, and I want to be exact about why rather than leave it looking unattempted.** The exam
already caught it: `G0.3c` was RED at `572ebf26`, on the nose, for the right reason. What failed was not an
observer but a *schedule* — the round's sweep was run at `4810ca78` and the file under exam changed at
`572ebf26`. No gate inside the tree can observe "this is the last commit of the round", because a gate always
runs at some commit and cannot know which one that is.

**HOLE (process, `docs/03`).** *"Done" is a claim about HEAD; today it is a claim about HEAD-minus-one.* The
remedy is one line of procedure — **re-run `just gates` after the commit that publishes the report, and quote
that run** — and it belongs in `docs/03`, which is frozen and not mine. Recorded here; it is `OPERATOR` lane.
Note that this pass is itself exposed to it, which is why §7's `just gates` run is taken **after** every
commit above and quoted rather than summarised.

---

## 7. The tree-wide run, taken after the last commit

*(captured whole, never `tail`ed — `just gates | tail` truncates the count)*

`just gates`, whole run captured, **taken twice**: once after the last code commit, and once again with this
file on disk, so the tree that was measured is the tree that is committed (§6). **Byte-identical verdict
sets.**

```
ok  = 51 units
FAIL	superconductor/gates/D0	121.225s
FAIL	superconductor/gates/antipattern	0.403s

--- FAIL: TestG03e_RestoreLeavesTheTreeAsItFoundIt   (0.25s)   reviewer-first, 24RUN-P4
--- FAIL: TestG03f_ANoOpIsNotCoverageOnThePerGateRoute (0.21s) reviewer-first, 24MUT-P9
--- FAIL: TestG03g_ARotReachesMissingOnTheIdRoute    (0.29s)   reviewer-first, 24RUN-P5(3)
--- FAIL: TestG03g2_ARotReachesMissingOnThePerGateRoute (0.31s) reviewer-first, 24RUN-P5(3)
--- FAIL: TestA03_NoTestOnlyExports                  (0.01s)   the standing ledger RED, at 14
RC=1
```

**51 ok / 2 FAIL.** Last round's tree-wide figure was also 51 ok / 2 FAIL, and one of those two was
`gates/D0` failing for a reason nobody had chosen. The count is the same; what it is made of is not.
`gates/antipattern`'s A03 ledger is at its recorded **14** in both runs — unchanged, so nothing new is hiding
behind it.

`--apply-all gates/D0`: **40 recorded mutants, 40 RED, rc 0.**
`--verify-coverage gates/D0`: `all 40 recorded mutant(s) … still apply`, then `MISSING mutants for:` the
seven new gates — the acceptance debt, correctly stated.

**The residual, stated rather than papered over:** the second run measured this file with `<!--RUNSLOT-->`
where the block above now sits, so the committed bytes differ from the measured bytes by this quotation. No
gate reads it — the only one that reads root-level prose is `G0.9` (cited finding ids), and this block cites
none that the file did not already carry.

---

## 8. The builder's `## HOLES` from `REPORT-r16-runner-builder.md`

- **`H-r16-1` — `F-r16-1`…`F-r16-4` have no row and I cannot write one.** *Twelfth occurrence, and the
  builder is right that it decays.* I cannot write rows either. What I can do is make the two that are
  load-bearing **unlose-able**, and I have: `F-r16-2` (a created-path mutant disabling the restore for the
  rest of the pass) and its successor defect are now the subject of **`G0.3e`**, and `F-r16-4` (one rename
  rotting three of ten mutants, one of them into a **NO-OP**) is quoted in **`G0.3f`**'s header as the reason
  its trigger is ordinary. A defect that has a gate cannot be re-derived from scratch, because the gate is
  red until it is fixed. **`F-r16-1` and `F-r16-3` remain in the REPORT only** — both are already discharged
  changes, so the cost is the record, not the defect.
- **`H-r16-2` — I cannot gate either change; the reviewer's mutant pass is the entire check on this pass.**
  Correct, and it was not enough: the `restore_tree` change shipped a HIGH regression and the mutant pass
  could not see it, because — exactly as the builder predicted — *the natural mutation is invisible unless
  the mutant itself creates a path*. `G0.3e` is the observer that was missing. **The builder named the gap
  before it bit and was ignored, including by me.**
- **`H-r16-3` — deleting a created path is the first DESTRUCTIVE act `restore_tree` performs; the snapshot
  bound is a heuristic about *when* a path appeared, not proof of *who* created it.** **Sustained, and it is
  the finding.** `24RUN-P4` is that heuristic meeting a rename: `git diff HEAD --name-only` collapses the
  pair, the destination looks created, the source looks absent, and the destructive arm fires on a file
  nobody created. `G0.3e` half 1 observes the consequence; half 2 pins the non-destructive reading the
  builder took in the ambiguous case, so the fix cannot buy half 1 by widening the destruction.
- **`H-r16-4` — the restore returns the operator's staged-new file's CONTENT, not its INDEX entry.**
  **Now observed.** `G0.3e` half 2 compares `git status --porcelain` before and after, which sees the index:
  a file that comes back as `??` where it went in as `A ` fails the gate. It passes today, which means the
  hole the builder self-reported has since closed or never reached the porcelain — either way it is no
  longer on anyone's word.
- **`H-r16-5` — "one unrestorable path must never abort the others" could not be tested against a path
  unrestorable for some OTHER reason; the per-path loop is argued, not measured.** **Deferred, and I could
  not close it either.** I looked for an honestly-constructible unrestorable path (permissions, type flip)
  and every candidate I could build was either restorable or contrived enough to be theatre. `G0.3e` covers
  the *consequence* — a tree that is not what it was must not read clean — for whatever reason it arises,
  which is the property that matters and does not depend on enumerating the reasons. The builder's original
  question (does the loop continue?) stays unmeasured and stays self-graded.
- **`H-r16-6` — the loop has no way to record that a fix property, as stated, was incomplete.** **Sustained,
  and it happened to me this round in the other direction**: `24RUN-P5`'s fix shape (1) asks for a sweep I
  measured and did not finish, and §4 is where I recorded that rather than letting "the row is worked" stand
  for it. The only receptacle either of us has is our own file, and neither is read by the other's next
  instance by default. `OPERATOR` lane; noted, not solved.

---

## 9. Where the builder was right

- **`H-r16-2`, above.** It said the mutant pass could not observe the `restore_tree` change and named the
  exact reason. It shipped a HIGH regression six hours later. That channel earned another entry.
- **`F-r16-1` — `id_evidence`'s applies-check had never executed once.** `.gate` sorts before `.sh` and the
  catch-all arm counted it. **I quoted that amendment as live in two REVIEWs.** The builder measured it
  instead of reasoning about it and found it was dead code from the day it landed.
- **It refused §4b's stated narrowing and said why.** My REVIEW asked for a change that, applied literally,
  would have flipped every id-carrying gate in the tree to MISSING. The builder measured first, built the
  correct thing, and recorded that the handover was wrong. That is the protocol working in the direction it
  is hardest to run.

---

## 10. My own errors, named

- **I broke `gates/D0` and did not notice for a round.** `g03b`'s census is my file. `24COST-P7` recorded
  the exact defeat mechanism and the exact remedy, in this repository, this month, and I wrote the REVIEW
  that accepted it. The next unanchored census I wrote was defeated by the next comment anybody added.
- **My first sweep probe over-reported by 47 and I published nothing.** It inserted a comment before *every*
  line, which displaces the perl substitutions as well as the censuses and so measured the wrong thing
  (206/346). Caught by asking what a "defeat" meant in each message.
- **My second probe was silently broken for every shell target, and I only found it by checking a case I had
  predicted.** `sed "s#^#${pd_p} #"` with `pd_p='#'` is `sed 's#^## #'` — a delimiter collision. `sed` errored
  per file, the `{ cat; printf; sed; }` group swallowed it, and **every `.sh` and `justfile` target was tested
  against an unmodified file and reported SURVIVES**. I noticed because `g03b-unenumerable-reads-covered`
  came back SURVIVES when I had just measured its sibling being defeated by the same prose. Had I not had a
  prediction to check, I would have published a number that was wrong in the *reassuring* direction — a probe
  reporting success having observed nothing, which is `docs/04` #3 in the instrument written to find `docs/04`
  #3. The corrected number is 193.
- **`G0.3e` half 1 destroys a tracked file when it fails.** That is the defect, not the gate, but it is a
  gate that damages the tree and I want it on the record: it repairs its own three fixtures and the move
  destination on every path, and it asserts `git status --porcelain` is unchanged rather than assuming its
  own repair worked.

---

## 11. For the builder

Four properties, in the order I would take them:

1. **`G0.3e` — after apply+restore the tree is what it was, and the runner ASSERTS it.** `restore_tree`
   already takes `git diff HEAD` before the mutant and can take it again after; a mismatch is a hard refusal.
   Shape-independent, and it covers copy/mode/symlink/submodule, none of which the partition models. Do not
   special-case renames.
2. **`G0.3g` — one definition of "this mutant certifies this gate", and every route consults it.** The
   per-GATE route and `id_evidence` currently ask *does SOME…*; the answer is *does EVERY…*.
3. **`G0.3f` — the same one definition for "this mutant certifies anything".** `verify_coverage:529` drops
   only rc 1; `id_evidence` requires rc 0. The comment at `:528` is part of the finding — third time in that
   file a comment has outlived its rule.
4. **The diagnostic about tree destruction must not be routed through the failure-only log** (`24RUN-P4`,
   last clause). Today `applies_cached` writes it where only a *failing* mutant's output is read.

`gates/` is not yours; if any of these four gates is wrong, say so in the REPORT and do not fix it. Three of
the first ten mutants in this project were mine and broken, and the builder caught all three by refusing.
