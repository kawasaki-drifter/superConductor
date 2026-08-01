# REPORT — `24RUN-P13`: the act that closes an incident is conditioned on the detector

*Builder pass at `48a05024` → `a3002f8a`. Gate `G0.3s` (`gates/D0`), six arms, three RED at hand-off.
The whole fix is in `scripts/mutants.sh`, which is the only file `residueRepo` copies.*

**Result: `G0.3s` six arms green; the whole `gates/D0` suite green; `--verify-applies gates/D0` →
all 79 still apply; the four mutants anchored in the two functions I restructured re-measured ONE
ARM AT A TIME, each still reddening exactly the arm it was aimed at.**

---

## 1. What I built

`exam_clear` decided by reading `git log -1 --format=%s` — HEAD's subject, one commit wide — while
`exam_residue`, eighty lines above it in the same file, already computed the answer over the bounded
range and was never called. The comment sitting on it said *"it cannot stop someone committing on
top and then clearing — nothing can."* That was false, and the thing that can was in the same file.

### `exam_residue_scan` — one definition of the question, two consumers

`exam_clear` had to be conditioned on **the same question `--exam-residue` answers, over the same
range it is about to retire**. Two shortcuts were available and both are defects this unit has
already paid for:

- **`exam_clear` asks its own, narrower question** — that is the row itself.
- **`exam_clear` parses `--exam-residue`'s rendering** — three separate defects in this unit have
  had "compared a rendering instead of the thing rendered" as their root, and `G0.3s`'s own
  `residueShas` helper exists because the *gate* refused to do it.

So the decision moved into `exam_residue_scan`; `exam_residue` renders its answer and `exam_clear`
decides on it. The scan publishes `er_hits` / `er_scope` / `er_head` **in shell variables**, because
POSIX `sh` has no other way to hand a caller a list — and the caller rule that follows is absolute
and is written at the definition: **a caller may not wrap it in `$( )`**, because a command
substitution is a subshell and every finding would be discarded at the closing paren. Not
hypothetical: `ec_report="$(exam_residue 2>&1)"` was my first draft, and it would have turned the
conditioning into an unconditional clear that *looked* conditioned.

### `--exam-clear [--dismiss <sha>…]`

- The **`HEAD` refusal stays first and unconditional**; `--dismiss` cannot reach it. A widened
  control that quietly deletes the narrow one is this project's recorded shape, so the narrow one is
  still there, ahead of everything.
- **Then** the conditioning: scan → rc 2 **widens** the refusal · clean → record · RED → every
  residue in the range must be NAMED, or it refuses and prints the ones that were not.
- Both clauses **name what they act on**: the refusal renders sha/subject/mutant for each
  unaccounted residue, the dismissal renders them for each one retired.
- Shas are resolved with `git rev-parse --verify <arg>^{commit}` at parse time, so an abbreviation
  read straight out of the detector's own report is accepted and an unresolvable one is refused
  rather than silently accounting for nothing.

### The remediation text, which had become a lie

`--exam-residue` printed *"close the incident deliberately: `sh scripts/mutants.sh --exam-clear`"* —
an act that, after this round, **refuses in exactly the state that message prints in**. It now names
`--dismiss` and says the bare form refuses. Nothing gates that string; I checked (`grep` over every
`gates/**/*.go`) before changing it.

## 2. The commands I ran, and what they said

```
go test -tags gate -count=1 -p 1 -run TestG03s -v ./gates/D0/
    before: clean-records ok · head-refuses ok · head-refuses-even-when-named ok
            buried-refuses FAIL · buried-dismissal-records FAIL · partial-dismissal-refuses FAIL
    after:  all six --- PASS, each one RUN and PASSED explicitly (not a skip reading `ok`)

go test -tags gate -count=1 -p 1 ./gates/D0/          →  ok  283.679s   (the WHOLE unit)
sh scripts/mutants.sh --verify-applies gates/D0        →  all 79 recorded mutant(s) still apply
                                                          (run AFTER committing — over a dirty tree
                                                           it reports false ROT tree-wide)
```

**I did not produce a tree-wide `just gates` baseline, and §5 is why.** The scoped target is green;
the tree-wide one is the reviewer's measurement and it cannot safely be taken while anything else
is landing commits.

### The four mutants I put at risk, measured one arm at a time

I restructured the two functions that carry four certified mutants' anchors. Every anchored line is
**byte-identical** — but *a line that still applies is not a line that still bites*, and
`--verify-applies` cannot tell the difference. So each was applied to the tree on its own, its gate
run with `-v`, and the tree restored:

| mutant | anchor | gate | measured |
|---|---|---|---|
| `g03q-residue-reads-the-worktree` | `er_log=` | `TestG03q` | **FAIL** (no subtests) |
| `g03r-residue-asks-head-only` | `er_range=` bounded | `TestG03r` | **only `buried` FAIL**; quiescent / cleared-after-repair / never-cleared PASS |
| `g03r-clear-is-ignored` | the clean-point write | `TestG03r` | **only `cleared-after-repair` FAIL** |
| `g03r-absent-clean-point-reads-clean` | `er_scope=` unbounded | `TestG03r` | **only `never-cleared` FAIL** |

Each still reds **exactly** the arm it was aimed at and nothing else — the one-to-one mapping the
reviewer established at acceptance is intact. Applied to the working tree with the mutant script and
restored with `git checkout --`, deliberately rather than through `--apply`: the same measurement
without putting a `temp-mutant` commit on `main` at all.

I also confirmed the restructuring cannot cross unit boundaries: `gates/D0` is the only unit whose
mutants **edit** `scripts/mutants.sh` (six other units mention the path in prose only).

### The ungated argument paths, smoked in a scratch repo

| input | rc |
|---|---|
| `--exam-clear` over a clean repository | 0 |
| `--exam-clear --force` (unknown option) | 2 |
| `--exam-clear deadbeef` (bare argument) | 2 |
| `--exam-clear --dismiss` (nothing named) | 2 |
| `--exam-clear --dismiss <unresolvable>` | 2 |
| `--exam-clear --dismiss <7-char abbreviation of the residue>` | 0, and it renders the full sha |

## 3. `H-r36-1` — THE CHEAP FIXTURE EXISTS, AND I MEASURED IT

**This is the highest-value thing in this report.** `CONTRACT.md` records the rc=2 polarity of
`exam_clear` as *recorded, not gated*, on the ground that "rc=2 requires a repository whose object
store is broken and every fixture for it is a fixture for git rather than for this property", and
adds: *"If a cheap fixture is ever found, this becomes an arm."*

**It is three lines: delete the loose object of ONE INTERMEDIATE commit.** `HEAD`'s own object stays
readable, so `git rev-parse --verify HEAD` still succeeds and `exam_clear` reaches the detector
rather than bailing out at its own earlier "HEAD does not resolve" rc=2 — which is exactly what
makes this a fixture for *this* property and not for git:

```
git init; c1; --exam-clear; c2; c3          # a bound recorded, two commits above it
P=.git/objects/<HEAD~1 sha, split 2/38>
chmod u+w "$P"; rm -f "$P"                  # loose objects are mode 444 — the chmod is required

git rev-parse --verify --quiet HEAD   → rc 0, HEAD resolves
sh scripts/mutants.sh --exam-residue  → rc 2  "could not read this repository's history (git exit 128)"
sh scripts/mutants.sh --exam-clear    → rc 2  "REFUSES — the detector could not answer (exit 2)"
```

No packing, no `GIT_DIR` games, no directory permissions the test framework then cannot clean up.
**`H-r36-1` is dischargeable and this is a gate the reviewer can write.** I have not written it,
because it is a gate.

**And it is worth writing rather than leaving recorded**, because the polarity is one line and the
tempting inversion is ordinary: `exam_residue_scan; [ $? -eq 1 ] && refuse` reads perfectly and
silently records a clean point over a repository nothing could scan. That is the exact shape of
`g03r-absent-clean-point-reads-clean` — a fail-safe inverted — one function over.

## 4. What I did not do

- **`H-r36-3`** — `G0.3s` asserts the naming by looking for the commit's **sha**. I render sha,
  subject *and* mutant name for every hit in both directions, which is what the contract's prose
  asks for; the gate observes less than that. I did not weaken the output to match the gate, and I
  did not touch the gate.
- **`F-r35-2` / `H-r36-7`** — the 48 mutants with an unguarded `grep -c` count assignment. Reviewer
  files; untouched, still owed as its own round.
- **`H-r36-5`** — `gofmt -l gates/D0/` still reports `g03_mutant_runner_test.go`. `gates/` is not
  mine; unchanged and unstaged.
- **The live `.git/exam-clean-point` (`6b415e85`, with `cf0d1d0a` in its ancestry).** Under this
  round's code a bare `--exam-clear` in this repository would now refuse and name `cf0d1d0a`.
  Deleting that file to re-open the incident is an operator act and I have not performed it — but
  see `H-b37-2`.

## 5. A MEASURED OPERATIONAL FINDING, PAID FOR IN THIS PASS

**`just gates` IS AN EXAM-APPLYING TARGET, AND A COMMIT LANDED DURING IT IS DESTROYED SILENTLY.**

`gates/D0`'s runner gates exercise `scripts/mutants.sh` against the live repository, so a tree-wide
`go test -tags gate ./gates/...` produces a stream of `temp-mutant …` commits each followed by
`reset: moving to <the HEAD it started from>`. I committed this report while such a run was in
flight. The reflog:

```
a3002f8a HEAD@{0}: reset: moving to a3002f8a...
a755ef2e HEAD@{1}: commit: temp-mutant g03k-anchor-back-to-column-zero.sh
a3002f8a HEAD@{2}: reset: moving to a3002f8a...
8fedcc6a HEAD@{3}: commit: temp-mutant g03j2-refuse-when-there-is-nothing-to-refuse.sh
a3002f8a HEAD@{4}: reset: moving to a3002f8a...
514943b1 HEAD@{5}: commit: temp-mutant g03j-a-missing-result-line-accuses-instead.sh
53112b1c HEAD@{6}: commit: 24RUN-P13: builder report and TODO ...    ← MINE, GONE
```

**`53112b1c` was erased by the next restore, along with the report file it added, and `git status`
was clean afterwards.** The runner's restore resets to the HEAD it recorded before applying, so
anything committed after that snapshot is dropped without a word. The recorded gotcha *"NEVER run
two exam-applying targets at once"* is the same mechanism seen from one side; this is the other
side, and it is worse, because the second party is not an exam — it is anyone committing.

**Two further facts fell out of it, both measured:**

1. **Killing the run left `main` parked on a `temp-mutant` commit** (`4c92a504`, the
   `g03r2-driver-asks-the-narrow-question` mutation of `drive.sh`) **with `git status` clean.** That
   is `24RUN-P11` reproduced by an ordinary `^C`, in this repository, today.
2. **This round's own detector found it, named it, and its printed remediation was correct.**
   `--exam-residue` → rc 1, naming `4c92a504`, subject and mutant. I inspected the commit
   (`git show`: two lines in `drive.sh`, exactly the recorded mutation and nothing else) and undid
   it with `git reset --hard a3002f8a`; detector back to rc 0. The tool did the job it was widened
   for, on a residue nobody planned.

**A guard is owed here and I have not written one, because it is a gate.** The candidate property:
*a target that applies mutations to the live repository must refuse to start when it is not the only
writer* — the same shape as `refuse_on_index_lock`, which already exists eight lines from the code
that does this, and which does not cover it.

## HOLES

- **`H-b37-1` — `H-r36-1` is dischargeable and the contract records it as ungatable.** §3. Not a
  hole in my work; a hole in a recorded decision, filed as a hole because the fixture belongs in a
  gate.
- **`H-b37-2` — re-opening the live incident is now a two-step act nobody has written down.**
  Deleting `.git/exam-clean-point` makes `--exam-residue` red over the whole history (no bound → the
  unbounded branch, `H-r35-3`), and the *only* way back is
  `--exam-clear --dismiss cf0d1d0a` — a bare `--exam-clear` will refuse, correctly, forever. That is
  the design working as specified, but the operator instruction that exists today is "delete that
  file", which now strands the loop until someone finds the second half. Nothing in the repo says it.
- **`H-b37-3` — a commit landed during an exam-applying target is destroyed silently, and nothing
  refuses.** §5, measured, with the reflog. `refuse_on_index_lock` is the existing shape of the
  answer and does not cover this.
- **`H-b37-4` — `--dismiss <sha>` where the sha is a real commit but NOT a residue in range.**
  Contract silent. Implemented as *accepted and ignored*: it accounts for nothing, so it can license
  nothing, and the completeness check is unaffected. The alternative — refusing — would make a stale
  operator note fatal at the exact moment the loop is trying to restart. Ungated either way.
- **`H-b37-5` — a dismissal is still recorded nowhere durable** (`H-r35-4`). My output says so in as
  many words (*"this output is the only artefact there is"*), which is honest and is not a record.
  Operator question about a file format; I did not invent one.
- **`H-b37-6` — `exam_residue_scan` publishes through globals**, because POSIX `sh` cannot return a
  list any other way. The caller rule (*never inside `$( )`*) is stated at the definition and
  **nothing enforces it**. A future caller that wraps it in a command substitution gets an
  unconditional clear that looks conditioned — the same silence as a vacuous mutant. The tooth that
  exists today is `G0.3s/buried-refuses`, and it covers `exam_clear` only; a second caller would be
  unobserved.
- **`H-b37-7` — `--exam-clear` still has no caller** (the contract's own §"No wiring observer").
  Now that the closing act can *refuse*, the absence is louder: nothing in `drive.sh` ever exercises
  the path an operator is instructed to run, so the first time it runs in anger is the first time it
  runs at all. `H-r36-6` states the conditional; this is the same hole from the other end.

## What I think is wrong with `GATES.md` / `CONTRACT.md`

**Nothing in the requirements.** `G0.3s`'s six arms are the property, the two green-at-HEAD controls
are load-bearing (`clean-records` in particular: without it the whole gate is passed by a clear that
refuses unconditionally), and the reviewer's re-fixturing of `G0.3r/cleared-after-repair` was
necessary — under this fix the bare form on that arm refuses, exactly as predicted, and the arm
passes because it names the residue.

One correction to the contract's *reasons*: §"RECORDED, NOT GATED — the polarity when the detector
cannot answer" states that every fixture for rc=2 "is a fixture for git rather than for this
property". §3 measures a counter-example. The distinction that makes it a fixture for this property
is that **`HEAD` must still resolve** — breaking the object store wholesale really does make it a
fixture for git, because `exam_clear` then returns 2 from its own `rev-parse` and never reaches the
detector at all. Deleting one *intermediate* object is the discriminating version, and it is cheap.
