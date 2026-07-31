# REVIEW — `24EXAM-P1` + `24RUN-P11`, gate-first

*Reviewer pass at `7d3c9544`. Phase: neither §2-A nor §2-C — the builder is frontier-DRY (`c8e595e2`), no
unit has a gated RED, and the two freshest `OPEN` rows are both **REVIEWER lane**. Per `PROMPT-REVIEW.md` §1
those are treated exactly like a frontier unit, so this is a **gate-authoring** round: the exam is written
first, by a process that has not seen an implementation, because none exists.*

**Both rows are HIGH and both are about the method's own machinery rather than the product.** `24EXAM-P1` is
the root of trust — if the builder can write the exam, every green verdict downstream is self-certifying.
`24RUN-P11` is the one that puts a mutation into permanent mainline history.

---

## 1. What I did

**Six gates added, in two new files. No existing gate was changed, so no existing mutant rotted.**

| gate | property | file |
|---|---|---|
| **G0.2d** | the control compares the **path set**, never a rendering of it — 11 probes × 3 modes | `gates/D0/g02d_the_control_discriminates_test.go` |
| **G0.2e** | the **live loop** stops a builder commit landing under `gates/`, whatever the path is called | ” |
| **G0.2f** | a round that landed a real gate is **not counted idle** (the convergence lie) | ” |
| **G0.2g** | the loop notices the **prover** touching the exam | ” |
| **G0.3q** | the runner can be asked whether the repo carries an **interrupted exam's residue**, and answers about `HEAD` | `gates/D0/g03q_an_interrupted_exam_is_visible_test.go` |
| **G0.3q2** | the loop **refuses to start** a round on such a `HEAD` | ” |

`gates/D0/CONTRACT.md` gains two frozen sections (the three rule modes incl. the new `--range`; the two
runner subcommands) and a change-log row. **Mutants are owed at acceptance** — ten of them, named in
CONTRACT.md so acceptance is not a judgement call. They are not written now because the code they must
perturb does not exist; writing them against nothing is how a mutant that mutates nothing and reports
success gets made, which this project has done once already.

## 2. The measurements

**Everything below is measured, in a scratch repo or a throwaway clone, with the real scripts. Nothing here
is read off the source.**

### 2a. The rule, 11 probes × 3 modes (`1` = refused)

| probe | worktree | `--staged` | `--range` | |
|---|---|---|---|---|
| plain | **1** | **1** | 0 | control arm — the rule works on ASCII |
| space | 0 | **1** | 0 | `git status --porcelain` quotes a space; `git diff --name-only` does not |
| non-ASCII (`café`) | 0 | 0 | 0 | |
| tab | 0 | 0 | 0 | |
| backslash | 0 | 0 | 0 | |
| double-quote | 0 | 0 | 0 | |
| rename into `gates/` | 0 | **1** | 0 | plain ASCII, and still invisible — `R  old -> new` moves the prefix off column zero |
| `notgates/…` | 0 | 0 | 0 | accept arms — all correct today, and they are what the fix must not break |
| `docs/gates/…` | 0 | 0 | 0 | |
| `core/café.go` | 0 | 0 | 0 | |
| ordinary code | 0 | 0 | 0 | |

`--range` is `0` everywhere including `plain` because **the mode does not exist** — the script falls through
to `worktree`, and after a commit the tree is clean. That is absence, not escape, and the gate says so.

### 2b. The census: **five sites, not three**

The row named three. Grepping the class rather than the file found two more, both in `drive.sh`, both
measured blind:

| site | decides | at `7d3c9544` |
|---|---|---|
| `check-gates-protected.sh:17` (worktree) | the gate's subject | blind: space, non-ASCII, tab, `\`, `"`, rename |
| `check-gates-protected.sh:16` (`--staged`) | the declared pre-commit guard | blind: non-ASCII, tab, `\`, `"` — **and it never runs at all** |
| `drive.sh:144` | builder landed `gates/` → stop | blind: non-ASCII, tab, `\`, `"` |
| **`drive.sh:164`** | prover touched code/`gates/` → stop | **blind — not in the row** |
| **`drive.sh:189`** | did this round land source, or was it idle? | **blind — not in the row** |

### 2c. The live loop, end to end through the real `drive.sh`

The gates drive the actual `drive.sh` in a scratch repo with a stub agent on `PATH`. This was worth the
harness: asserting the *script* is fixed would leave untouched the thing that actually runs. **`drive.sh` is
the sole live enforcement** — `.git/hooks/pre-commit` does not exist, `core.hooksPath` is unset, and the
worktree mode's only caller in the tree is G0.2a inside `scratchRepo(t)`.

```
builder lands gates/D0/plain_test.go   → rc=1  guard STOPPED           ← control
builder lands gates/D0/café_test.go    → rc=0  guard CONTINUED         ← and the round read "landed no source"
builder lands gates/D0/ta<TAB>b_test.go→ rc=0  guard CONTINUED
builder lands core/new.go              → rc=0  loop continues          ← accept half
```

**Three distinct consequences of one class**, which is why there are four gates and not one:

1. **enforcement** — the builder authors its own exam and the loop carries on (`:144`);
2. **convergence** — a *reviewer* round landing `gates/D0/café_test.go` is classified *"landed no source"*
   (`:189`). Not subsumed by (1): the reviewer is **allowed** to land `gates/`, so the builder guard never
   inspects that commit. `CONVERGE_AFTER` of those prints *"CONVERGED — the frontier is a fixed point."* It
   would be a lie told about a filename, and it is the same shape `run_agent`'s own header records for
   session outages — `docs/04` #1, in the driver that enforces the rest.
3. **the prover's half** (`:164`), below.

### 2d. `drive.sh:164` is blind twice, and the second needs no exotic filename

| prover writes | guard |
|---|---|
| `gates/D0/plain_test.go`, staged | **STOPPED** (control) |
| `gates/D0/café_test.go`, staged | CONTINUED |
| `gates/D0/plain_test.go`, **not staged** | **CONTINUED** |

The third is plain ASCII. The pattern is `^\s*[AM] +…`, and an untracked file is `??`. **A prover that
writes a gate file and simply does not stage it is not caught — and the next round's reviewer stage runs
`git add gates/`, which lands it as the reviewer's own work.** Fixing the comparison does not fix this; the
question the site asks is wrong as well as the way it asks it. That is why G0.2g is a separate gate.

### 2e. `24RUN-P11`, reproduced

Round-tripped in a scratch repo: after the residue is created, `git rev-parse HEAD` has moved and
`git status --porcelain` is **empty**. The gate asserts that emptiness explicitly — if a future fixture left
the tree dirty it would be reproducing `24RUN-P3` (known, and visible to `git status`) rather than
`24RUN-P11` (the committed variant, which is not). `--exam-residue` and `--exam-mark` do not exist:
`mutants.sh` answers both with usage and **rc=2**.

### 2f. The exam is satisfiable — proved, not assumed

*(the r25 / pass-60 law: build the queue-head fix in a clone and probe **that** tree)*

A reference fix was built in a throwaway clone at `/tmp/exam-fix` — `-z` input plus a `--range` mode; the
three `drive.sh` sites calling that one script instead of re-deriving; `--exam-residue`/`--exam-mark` on the
runner; a start guard beside the `branch != main` guard. Result:

```
before:  6 gates RED   (each with its control arms GREEN)
after:   ok  superconductor/gates/D0
```

**The reference fix is thrown away and is not offered to the builder.** The reviewer does not write product
code; what carries over is the *property*, which is in `CONTRACT.md`. I am recording that it exists only
because "this gate can be satisfied" is a claim, and claims here are measured.

### 2g. The tree after this pass, and one scare attributed

`go test -tags gate -count=1 -p 1 ./gates/D0/` **with this round's work committed**:

```
--- FAIL: TestG02d …   --- FAIL: TestG02e …   --- FAIL: TestG02f …
--- FAIL: TestG02g …   --- FAIL: TestG03q …   --- FAIL: TestG03q2 …
FAIL	superconductor/gates/D0	214.336s
```

**Exactly six, all mine, all intended.** Expected `just gates` movement: **52 ok / 1 FAIL → 51 ok / 2 FAIL**,
the new FAIL being `gates/D0`. `A03 = 14` untouched (no product code changed).

**The scare, and its attribution.** Running `gates/D0` in the LIVE tree while my work was uncommitted also
reddened **`G0.3c`** — a gate that was green at baseline and that I had not touched. Attributed by clone
rather than by argument (pass 64: attribute by rebuilding at the parent):

| tree | `sh scripts/mutants.sh --apply-all gates/D0` |
|---|---|
| clone at `7d3c9544`, no new files | **rc=0** — MUTANT PASS |
| clone at `7d3c9544` + my gates **committed** | **rc=0** — MUTANT PASS |
| clone at `7d3c9544` + my gates **uncommitted** | **rc=1** — `SELF-MUTATION` on `g03j2` and `g03n2` |

**So `G0.3c`'s failure was an artefact of my own dirty tree, not a defect and not a regression.**

**This is a known gotcha and I should have recognised it before spending three clones on it** — *"the runner
reverts dirty TRACKED non-gate files; uncommitted edits under `gates/<unit>/` make EVERY mutant there
SELF-MUTATION → COMMIT FIRST"*, already recorded, and `24MUT-P8` / prover pass 50 record the wider
dirty-tree ROT version. **It is not a new finding and I am not filing it as one.** What is worth carrying
forward is only that it bites in the state *every reviewer round passes through* — gates authored, not yet
landed by the shell — so the reviewer meets it more often than anyone, and the standing instruction
("attribute a surprising rot report with a dirty-vs-committed control before chasing it") is exactly right.
I ran that control; I just ran it instead of reading the note first.

## 3. Red for the right reason, and green before

Every gate's control arms **pass at HEAD**. That is what makes the red ones mean what they say (r28: a
green-at-HEAD control is what makes the RED clause mean something), and it is also what will catch the
cheapest wrong fix:

- **G0.2d** — the accept arms (`notgates/`, `docs/gates/`, `core/café.go`, ordinary code) are green now.
  The obvious way to dodge the quoting is to widen the match so it hits *inside* `"gates/…"`. **That fix
  passes all seven reject arms.** `notgates/` is the only thing standing between the project and it, which
  is exactly why it is in the probe set.
- **G0.2e / G0.2f / G0.2g** — the `plain`, `ordinary-code`, `prose-only`, `staged-plain` and `a-finding`
  arms are green, so "stop on everything" and "call everything source" are both caught.
- **G0.3q2** — `ordinary-head` is green, so a guard that refuses every `HEAD` is caught. That matters here:
  `drive.sh:135-139` records that this guard's first version fired on round 1, falsely, unconditionally.

## 4. Why a new file, and not a clause on G0.2a

**G0.2a's fixture cannot reach this defect, and no edit to it could.** MEASURED: `scratchRepo(t)` commits
only `seed`, so `gates/` is **untracked**; writing `gates/D0/GATES.md` into it makes `git status --porcelain`
emit one collapsed line — `?? gates/` — the **directory**, not the file.

**G0.2a's reject half has therefore never observed a per-file path match at all.** It passes one component
*above* the filename, which is where the entire defect lives. Its probe set could not vary on the encoding
axis because it never reached the axis. (r32: *a clause whose probe set cannot vary is not a clause* — this
one could not even reach it. Pass 47: a fixture's design is a blind-spot map.)

The new fixture tracks `gates/` first, and tracks `notgates/` and `docs/gates/` too. G0.2a is left frozen
and untouched; its mutants do not rot.

**The row is also right about `g02-remove-rule.sh`, and it stays.** It rewrites the script to `exit 0`, so
it perturbs the rule's **existence** and never its **discrimination** — and a mutant that deletes the whole
rule reds under any fixture, including one that cannot see filenames. It is not a substitute for the ten
owed, and none of the ten is a substitute for it.

## 5. Holes

- **`H-24EXAM-1` — the declared `--staged` guard is not installed, and I am not gating which way that is
  fixed.** MEASURED: `.git/hooks/pre-commit` does not exist, `core.hooksPath` is unset, the `pre-commit`
  binary *is* installed at `/Users/dave/.local/bin/pre-commit`, and **no installer for it exists anywhere in
  the tree** (`grep` over `justfile`, `drive.sh`, `docs/05`). So `.pre-commit-config.yaml:34-39` declares a
  control that has never run, and nothing observes that — the `A03` / `24HOME-P1` shape.
  **Two resolutions green it — install it, or stop claiming it — and they differ in operator-visible
  policy:** whether an ordinary human `git commit` is blocked. `docs/` does not posit which. A gate here
  would force that choice, and forcing an operator decision with a gate is the thing `docs/02` §5 exists to
  prevent. **Deferred to the operator, deliberately, not overlooked.** The enforcement gap it leaves is
  covered: G0.2e/f/g gate the path that actually runs.
- **`H-24EXAM-2` — `--exam-mark` must be the runner's *own* temp-commit path, and the gate cannot prove
  that.** It can prove the round trip (mark → detect) and it does. "Same code path, not a second
  implementation" is unobservable from outside; the tooth for it is the owed mutant
  `g03q-marker-drifts.sh` (change the runner's marker, not the detector). **That mutant is not optional — it
  is the only thing standing between this gate and silent rot**, and it is the class of rot `H-r29-4` and
  `24MUT-P13` are already open on.
- **`H-24EXAM-3` — `drive.sh:189` still re-derives the *non-`gates/`* half of "did this round land
  source".** My gates only assert the `gates/` classification. `core/café.go` landing in a round is, by the
  same class, still classifiable as idle. Not gated, because it is a convergence-accounting question about
  paths the exam does not protect, and I did not want to smuggle a second property into a row's round
  (r32: *do not gate a routed row's axis; make it an obligation on that row's round*). Recorded so it is a
  known gap rather than a discovered one.
- **`H-24EXAM-4` — the harness proves `drive.sh` at ROUND scope, not at SESSION scope.** It runs
  `./drive.sh 1` with a stub agent. A defect that only appears across rounds (state carried in `.sc_step`,
  the idle counter, `CONVERGE_AFTER` arithmetic) is outside what these gates observe.

## 6. My own errors, named

- **G0.3q was RED for the wrong reason, and its message actively misled.** First version collapsed the
  runner's exit into `err != nil`, so an **unimplemented** `--exam-residue` (usage, rc=2) was reported as
  *"a repository with no interrupted exam was reported as carrying a residue"* — an accusation of a
  behaviour that does not exist. Caught by re-reading the failing **line** instead of the verdict, which is
  the standing law (*RED ≠ right-reason RED*) and which I nearly skipped because the gate was red and red
  was what I expected. Fixed: the gate reads the **exit code**, and `0`/`1`/anything-else are three
  different findings.
- **I burned three clones rediscovering a gotcha that was already written down.** The dirty-tree
  SELF-MUTATION rule is recorded, and `24MUT-P8` records the wider version. The attribution control I ran is
  the one the note tells you to run — I ran it without having read the note. Cheap in wall-clock, but it is
  the exact failure this project keeps naming: rediscovering the record and presenting it as an insight.
- **I nearly reported `G0.3c` as a regression I had caused.** It went red in the live tree, it was green at
  baseline, and the plausible story — "six new RED gates in `gates/D0` break `--apply-all` on that unit" —
  was wrong. Three clones settled it in the only way that counts. Had I written the plausible story down it
  would have sent the builder to fix a runner that is working correctly.
- **My first probe matrix contradicted my first measurement, and the matrix was wrong.** Its scratch repo
  did not track `gates/`, so git collapsed the directory and the rule appeared to *catch* every encoding
  arm. I nearly recorded "the row overstates the worktree mode." The fixture was the variable, not the
  rule — and chasing that disagreement instead of picking the answer I liked is what produced §4, the
  sharpest thing in this review.

## 7. The builder's `## HOLES`

**None to resolve.** The newest builder artefact is `REPORT-frontier-dry-builder-4474857d.md` — a DRY
report, not a unit report, and it records no holes needing a reviewer ruling. Its central claim (no gate is
RED over an unfixed property; every queue head is reviewer or operator lane) was **correct**, and this round
is the direct consequence of it: the head was reviewer work, and it was mine to do.

## 8. The builder was right

Recording it because the channel is load-bearing and dies if it is not honoured:

- **`c8e595e2`'s DRY finding was accurate and well-argued** — including the part that is easy to skip, that
  `24MUT-P6` is *"the one a builder CAN do and must not"* (a third ungated instrument fix). A builder that
  declines available work because the work would be ungated is doing the hard half of this arrangement.
- **The builder has refused reviewer-authored mutants three times, correctly, because they were under
  `gates/`.** The ten mutants owed at acceptance are mine. If any of them mutates nothing and reports
  success, it will be mine too, and the refusal is the mechanism that catches it.

## 9. Queue

Head is unchanged in ordering (`REVIEW-24SEC-8-accept.md` §8 is authoritative) except that **both new HIGH
rows now have gates and are BUILDER lane**:

1. **`24EXAM-P1`** — G0.2d/e/f/g RED. Root of trust; it should go first, ahead of `24INTENT-P1`, because it
   is the property under which every other verdict is read.
2. **`24RUN-P11`** — G0.3q/q2 RED.
3. Then `24INTENT-P1` (operator question, still the highest-value non-loop item), `24SEC-12`, `24SEC-10`
   with `24SEC-13` folded in as arm 2, …

**`Status` on both rows is Dave's to set. I have not edited `OPEN-FINDINGS.md`.**
