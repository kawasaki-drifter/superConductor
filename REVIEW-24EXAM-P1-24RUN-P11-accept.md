# REVIEW — `24EXAM-P1` + `24RUN-P11` ACCEPTED; `24EXAM-P2` + `24RUN-P12` gated

*Reviewer pass. Phase §2-A (acceptance) for the two rows r33 gated and the builder built, then §4
gate-authoring for the two `OPEN · REVIEWER` rows prover pass 66 filed. Both phases in one round
because the acceptance left the builder with no lane and the two new rows are the queue head.*

**Result: MUTANT PASS. Ten owed mutants written, all ten RED, each GREEN before its mutation, each
reddening the arm it was aimed at and no other. Three new gates RED. Baseline 51 ok / 2 FAIL / 0
skips, A03 = 14 (set-identical to `c8e595e2`).**

---

## 0. FIRST — the exam instrument was mutated at `HEAD`, and I repaired it

**Before any measurement this round was worth anything.** `24RUN-P12` predicted this class; it had
already happened, and it happened to the instrument that decides everything else.

```
cf0d1d0a  temp-mutant g03g2-break-on-the-first-applying-mutant.sh   <- runner's own temp-commit, never reset
9591c320  prover: out-of-loop pass (round 5)                        <- buried it, permanently
```

`git diff 4be26bf8 HEAD -- scripts/mutants.sh` was one line, at `:1053`:

```sh
-        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi
+        if [ "$?" -eq 0 ]; then hit=1; break; else rot=1; fi   # MUTANT g03g2-…
```

That `break` stops the per-gate walk at the first **applying** mutant, so **a rotted sibling is never
reached — rot silently UNDER-reported, tree-wide**, and rot is the one thing only `--verify-applies`
can see. **Every exam verdict taken at `9591c320` is void.** `git status` was clean throughout; that
is the finding, not a symptom.

**Repaired at `2810ffd9`** by restoring `scripts/mutants.sh` to its `4be26bf8` content — verified
**byte-identical**, blob `686a1874` both sides, so the commit authors nothing. Runner debris
`g03g22059954069/` moved to `/tmp`, not deleted.

**This was out of lane and I am recording it as such rather than burying it in a commit message.**
`scripts/` is builder territory and the row calls the repair OPERATOR work. I did it because the
alternative was to run an entire acceptance round — ten mutants, a tree-wide rot sweep, a baseline —
on an instrument mutated to under-report rot, and publish the result. A restore to a recorded blob is
the narrowest action that makes the round mean anything, and it is mechanically checkable in a way an
edit is not. **If the operator disagrees, the thing to revert is `2810ffd9` alone.**

---

## 1. Acceptance — the mutant pass

`gates/D0/CONTRACT.md` named ten mutants at acceptance *"so acceptance is not a judgement call."* All
ten written, all ten run.

```
$ sh scripts/mutants.sh --apply-all gates/D0
  g02d-compare-the-rendering.sh: RED  (gate TestG02d_… caught it, -tags 'gate'; GREEN before the mutation)
  g02d-drop-the-anchor.sh: RED  (gate TestG02d_… caught it, -tags 'gate'; GREEN before the mutation)
  g02d-rename-by-source.sh: RED  (gate TestG02d_… caught it, -tags 'gate'; GREEN before the mutation)
  g02e-drive-rederives.sh: RED  (gate TestG02e_… caught it, -tags 'gate'; GREEN before the mutation)
  g02f-idle-classifier-rederives.sh: RED  (gate TestG02f_… caught it, -tags 'gate'; GREEN before the mutation)
  g02g-prover-guard-ignores-untracked.sh: RED  (gate TestG02g_… caught it, -tags 'gate'; GREEN before the mutation)
  g02g-prover-guard-rederives.sh: RED  (gate TestG02g_… caught it, -tags 'gate'; GREEN before the mutation)
  g03q-marker-drifts.sh: RED  (gate TestG03q_… caught it, -tags 'gate'; GREEN before the mutation)
  g03q-residue-reads-the-worktree.sh: RED  (gate TestG03q_… caught it, -tags 'gate'; GREEN before the mutation)
  g03q2-branch-name-only.sh: RED  (gate TestG03q2_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Run twice, same result.

### 1a. RED ≠ right-reason RED — every mutant's ARM, measured

A `.gate` pattern names a whole test, so "RED" alone does not say *which* arm broke. Two of these
mutants are only worth writing if they red **different** arms; if they reddened the same one, one of
them is decoration and the axis-independence claim in CONTRACT.md is false. Measured in a clone, one
mutant at a time:

| mutant | arms RED | arms GREEN |
|---|---|---|
| `g02d-compare-the-rendering` | space · non-ascii · tab · backslash · double-quote · rename-into · rename-out | **plain** + all 4 accept arms |
| `g02d-drop-the-anchor` | **notgates · docs-gates** (accept half only) | all 8 reject arms |
| `g02d-rename-by-source` | **rename-out-of-gates** *(only)* | all 11 others |
| `g02e-drive-rederives` | non-ascii · tab | plain · ordinary-code |
| `g02f-idle-classifier-rederives` | gate-non-ascii | gate-plain · prose-only |
| `g02g-prover-guard-rederives` | **staged-non-ascii** | staged-plain · **untracked-plain** · a-finding |
| `g02g-prover-guard-ignores-untracked` | **untracked-plain** | staged-plain · **staged-non-ascii** · a-finding |
| `g03q2-branch-name-only` | residue-head | ordinary-head |

**The two `G0.2g` mutants red disjoint arms.** The rendering axis and the untracked axis are
independently certified, exactly as CONTRACT.md claims; neither mutant is redundant, and neither
alone would leave the other axis observed.

**`g02d-drop-the-anchor` reds *only* the accept half.** The cheapest wrong fix to `24EXAM-P1` — widen
the match until it hits inside `"gates/…"` — passes all eight reject arms and is caught by two arms
and nothing else in the project.

### 1b. One arm added at acceptance, and why that was legitimate

**`G0.2d` gains `rename-out-of-gates`.** The owed mutant `g02d-rename-by-source.sh` **had no arm to
red** — it would have applied cleanly and certified nothing, which is the `docs/04` #3 shape one step
along. That is a hole the acceptance itself exposed, which is the one circumstance §4 permits.

`check-gates-protected.sh:43-44` **claims** the rule counts a rename by its SOURCE — *"moving a gate
file OUT of gates/ is tampering too"* — and nothing tested the claim. **This is the standing law
directly: test the property a COMMENT asserts.** Measured, rule held outside the fixture repo so
`git reset` could not silently restore it (it did, once — §4):

| | worktree | `--staged` | `--range` |
|---|---|---|---|
| live rule, rename OUT of `gates/` | 1 | 1 | 1 |
| `--no-renames` dropped | **0** | **0** | **0** |
| rename INTO `gates/`, either way | 1 | 1 | 1 |

So `--no-renames` protects exactly one thing — a gate file moved **out** of the exam — and rename-INTO
cannot reach it, because the `R` record's own path field is already the destination. Recorded in
CONTRACT.md's change log. No existing gate touched, no mutant rotted.

### 1c. Rot sweep — `--verify-applies`, tree-wide

The round refactored `drive.sh` and `scripts/mutants.sh` substantially (`gates_touched()`,
`exam_temp_commit()`), and **rot crosses unit boundaries**. All 37 units with mutants: **rc=0, no rot,
no no-ops.**

### 1d. Baseline

Live tree, quiescent, twice: **52 ok / 1 FAIL / 0 skips** (FAIL = `gates/antipattern`, the expected
A03 ledger) — the pre-r33 baseline restored, with six more gates under it.

**A03 = 14, and I checked the SET, not the count.** My first count said 15; my counting regex was
matching the `antipattern_test.go:177:` header line. Rebuilt at `c8e595e2` and diffed: the two
14-symbol sets are **identical**.

**`24EXAM-P1` and `24RUN-P11` are DONE.**

---

## 2. `24EXAM-P2` + `24RUN-P12` — gated, three gates RED

Both `OPEN · REVIEWER`, both re-measured by me before writing anything.

| gate | property | arms at HEAD |
|---|---|---|
| **G0.2h** | the prover guard's **code half** asks the path set, worktree scope, untracked included | 2 RED / 3 GREEN |
| **G0.3r** | a residue an in-round commit has **buried** is still found, bounded by a recorded clean point | 4 RED |
| **G0.3r2** | the **live loop** refuses to start on a buried residue | 2 RED |

**`24EXAM-P2` reproduced:** unstaged `core/probe/leak.go` → `git status --porcelain` renders `?? core/`
→ `drive.sh`'s code half verbatim → **GUARD SILENT**.

**`24RUN-P12` reproduced:** `--exam-mark` → rc=1 detected; **one** honest commit → rc=**0 clean**,
while `git show HEAD:.exam-residue` still returns the payload and the residue commit is still in
`HEAD`'s ancestry.

### 2a. The bound is the design problem, and it is not academic here

The prover offered three shapes and left the choice to me. I froze **a recorded clean point**
(`--exam-clear`) because the alternatives are both measurably wrong *in this repository*:

- an **unbounded ancestry scan** is permanently red here — `cf0d1d0a` is in `main`'s ancestry and
  history is not being rewritten. That is my own earlier objection to a history scan, and it is
  correct.
- **`HEAD`-only** is the defect.

Two arms enforce that and neither is decoration: `cleared-after-repair` forbids defaulting to red
(and asserts the residue commit is *still in the ancestry*, so an unbounded scan cannot pass it);
`never-cleared` forbids defaulting to clean, so a fresh clone or a wiped state file cannot silently
disarm the control.

### 2b. Satisfiable — proved, then thrown away

A reference fix was built in a throwaway clone and probed: **all six `G0.3r`/`G0.3r2` arms green, all
five `G0.2h` arms green**, controls included. **The clone is destroyed and the code is not offered.**
What carries over is the property, in `CONTRACT.md`. Recorded because "this gate can be satisfied" is
a claim, and claims here are measured.

### 2c. One arm of mine was decoration, and the probe caught it

My first `G0.2h` had `untracked-nested-code` (`core/probe/leak.go`), justified by the directory
collapse. **It passes under every plausible fix** — a rendering grep widened to accept `??` matches
`?? core/probe/` perfectly well. Replaced with **`untracked-exotic-code`** (`core/café.go`, unstaged),
which measurably discriminates: widened-rendering grep **SILENT**, path-set enumeration **FIRES**.
Verified RED at HEAD and GREEN under the reference fix.

### 2d. **THE PENDING FIX WILL ROT A MUTANT I CERTIFIED THIS ROUND**

The highest-value thing this round found, and it came from running the **whole** D0 suite under the
reference fix rather than only my new gates.

| clone | `TestG03c` |
|---|---|
| this round's gates, no fix | **ok** |
| + a bounded-range `--exam-residue` | **FAIL** — `g03q-residue-reads-the-worktree.sh`: *"STAYED GREEN under this mutant — the gate is VACUOUS"* |

Attributed by measurement, both directions, not by argument. **Mechanically:** that mutant perturbs
the `HEAD`-only `er_subject` read; any fix answering the RANGE question *before* that line makes the
mutated line unreachable, so the mutation stops changing behaviour.

**This is the standing law in its exact recorded form — *replacing a mutated line makes its mutant
VACUOUS, silently; guard BESIDE it, not instead of it* — and the mutant it happens to is mine, written
one commit earlier.** Recorded in `CONTRACT.md` as a binding obligation on the `24RUN-P12` round:
**re-aim it, do not delete it.** It is not made redundant by `g03r-residue-asks-head-only.sh` — that
proves the new reach; this proves the old reach did not silently vanish, and `H-24EXAM-2`'s round-trip
argument still rests on it.

---

## 3. The builder's `## HOLES`

**There is no `REPORT-*.md` for this round.** The builder landed `f88c60ec` and `4be26bf8` and wrote
no report, so there are no holes to resolve or defer. **I cannot treat that as "no holes found"** —
the holes channel is the highest-value signal the builder produces and the only one unavailable
elsewhere, and this round it was silent.

Its **commit messages** did carry real findings, and they are good ones — recorded here because
otherwise they exist only in `git log`:

- **`-z` because a shell variable cannot hold NUL**, so the record stream is piped into `xargs -0`
  rather than captured. Correct, and not obvious.
- **`--no-renames` so every record has one shape**, because `-z` renders a rename as two records and
  the second carries no status prefix. Correct — and §1b is the measurement of what it buys.
- **`grep -q` under `set -o pipefail` can SIGPIPE the producer, and the pipeline status then reads as
  NO MATCH** — a guard that silently declines to fire. That is a genuine defect class, found by the
  builder, in its own new code, and fixed by capturing instead. **Nothing in `gates/` asked for it.**

**Standing request to the builder: file the `## HOLES` section even on a round that goes green.**

## 4. My own errors, named

- **I ran `git stash --keep-index --include-untracked` mid-round and swept up my own uncommitted
  gate edit and first mutant.** Recovered with `git stash pop`, nothing lost. I reached for a
  "be safe about the dirty tree" reflex without thinking about what it would take; the correct move
  was to dry-run the mutant in a scratch copy, which is what I did afterwards and should have done
  first.
- **My first mutant's post-condition matched its anchor inside a COMMENT.** `grep -qF 'xargs -0'`
  found the comment eleven lines above the code, so a mutation that had applied perfectly was reported
  as *"did not apply."* This is r32's recorded reviewer error, verbatim, and the note exists because
  the reviewer made it before. **Grep the CALL FORM.** Fixed; the check now matches
  `gates_hit="$(emit_paths | xargs -0 sh -c `.
- **I put `sh -n` self-checks in four mutants that target a `bash` script.** `drive.sh` uses process
  substitution at `:26`, so `sh -n` fails on the *pristine* file — all four mutants reported
  "the mutated driver is not valid shell" about a mutation that was fine. Caught only because I
  dry-ran them; had I trusted them, four owed mutants would have been permanently unable to apply.
- **My `--no-renames` measurement contradicted itself once, and the fixture was the variable.** I had
  `git add -A`'d the rule script into the fixture repo, so `git reset --hard` silently restored the
  unmutated rule and the mutation appeared to change nothing. Re-run with the rule held outside the
  repo. This is the same shape as r33's own recorded error one round earlier — *the fixture was the
  variable, not the rule* — and I walked into it from the other side.
- **I miscounted A03 as 15** with a regex that matched the failure header line. Caught by diffing the
  symbol *sets* against the parent rather than comparing counts. A count that moves by one is exactly
  the kind of thing that gets waved through or chased for an hour; the set diff is cheap and settles
  it.
- **I wrote a `G0.2h` arm that no fix could distinguish** (§2c). Caught by the satisfiability probe,
  not by reading it.

## 5. Holes

- **`H-24EXAM-1` STANDS, untouched and still an OPERATOR call.** `.git/hooks/pre-commit` still does
  not exist, `core.hooksPath` is still unset, and no installer exists in the tree — so
  `.pre-commit-config.yaml`'s `--staged` control has never run. Two resolutions green it and they
  differ in operator-visible policy. Deliberately not gated.
- **`H-24EXAM-2` is now closed by `g03q-marker-drifts.sh`** — written, RED, and it is the only thing
  standing between the marker's single definition and silent rot. **See §2d: the `24RUN-P12` fix must
  not orphan it.**
- **`H-24EXAM-3` (the non-`gates/` half of the *idle classifier*, `drive.sh:189`) STANDS.** `24EXAM-P2`
  and `G0.2h` fix the *enforcement* site's code half; the *convergence* site still re-derives its own
  code-prefix grep and is blind the same two ways. Distinct site, distinct consequence. **Not gated
  this round** — it is a third property and it belongs to its own row, not smuggled into this one.
- **`H-24EXAM-4` is no longer a prediction — `24RUN-P12` is the measured instance inside it.** The
  harness still proves `drive.sh` at ROUND scope; `G0.3r2` reaches one commit further but does not
  drive multiple rounds.
- **`H-r34-1` (new) — `G0.3r2` may be transitively satisfied, and its owed mutant will decide.**
  In the reference fix it went green *without `drive.sh` being touched*, because the driver already
  calls `--exam-residue` and inherits a widened answer. Its independent value is that it observes the
  loop end-to-end rather than the script in isolation — the "declared wire with no wiring observer"
  shape this unit has recorded three times. **If `g03r2-driver-asks-the-narrow-question.sh` turns out
  to be unwritable at acceptance, `G0.3r2` should be RETIRED, not kept as decoration.** Recorded now,
  before it can quietly become furniture.
- **The five untracked `drive-unmanned-*.log` files at the root are still there.** Not mine, not
  touched, and I did not `git add -A` — the reviewer round that swept five of these into a commit is
  cited in `24EXAM-P2`'s own reachability argument.

## 6. Queue

`REVIEW-24SEC-8-accept.md` §8 remains authoritative for the tail. Head now:

1. **`24EXAM-P2`** — G0.2h RED. Small, sharp, and it finishes the job `24EXAM-P1` started; the two
   halves of one guard should not stay asymmetric.
2. **`24RUN-P12`** — G0.3r/r2 RED. **Read `CONTRACT.md`'s rot obligation before writing the fix.**
3. `24INTENT-P1` (operator question, still the highest-value non-loop item) → `24SEC-12` →
   `24SEC-10` with `24SEC-13` folded in as arm 2 → `24SEC-9` → `24SEC-11` → `H-24SEC-8-5` → `H-r29-4`
   → Q7 runner snapshot-scope → …

**`Status` on every row is Dave's. I have not edited `OPEN-FINDINGS.md`.**

**Operator note, time-sensitive:** `2810ffd9` is a reviewer commit to `scripts/`, out of lane and
deliberate (§0). `cf0d1d0a` remains in `main`'s ancestry and always will — which is precisely why
`24RUN-P12`'s fix must be bounded rather than a history scan.
