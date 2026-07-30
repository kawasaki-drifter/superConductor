# REVIEW — r17 ACCEPTANCE: nine mutants for the seven runner gates, and the two things they cannot certify

*Reviewer pass, 2026-07-31. Base `a0b6c698`. Phase A (`docs/03` §2): `gates/D0` green, seven gates with no
recorded mutant. **No product code was written. `scripts/mutants.sh` was read for the first time at §3, after
the gates were frozen and green** — reading it at gating time is the disease, and these gates were authored
against `24RUN-P4`/`24RUN-P5`/`24MUT-P9` before the implementation existed.*

---

## 0. The one-line state

| | before (`a0b6c698`) | after |
|---|---|---|
| `gates/D0` recorded mutants | 40 | **49** |
| `--apply-all gates/D0` | 40 RED, rc 0 | **49 RED, rc 0** |
| `--verify-coverage gates/D0` | **7 gates MISSING** | **all gates covered, rc 0** |
| `just mutants` tree-wide | 40 MISSING, 0 rot | **33 MISSING, 0 rot** |
| `just gates` tree-wide | 52 ok / 1 FAIL | **52 ok / 1 FAIL** (A03 ledger, at 14) |

**`gates/D0` is DONE** by `docs/03` §3's definition — every gate has a recorded mutant that makes it red, and
the pass has run. It is the first round in which the unit that owns the exam is fully covered by the exam.

---

## 1. What I did

Nine mutants for the seven gates, in `gates/D0/mutants/`. Two gates get two each, because two mutants on one
gate is what `G0.3g` exists to make mean something: they observe DIFFERENT halves of the property, and after
r17 both routes ask *does EVERY recorded mutant naming this gate still apply*.

| Mutant | Gate | What it deletes | The defect it reproduces |
|---|---|---|---|
| `g03e-restore-forgets-the-moved-source` | `G0.3e` | `--no-renames` from `restore_tree`'s dirty-set read | `24RUN-P4`: rename detection collapses two paths to one, the moved source is never checked out, both paths leave the tree under a clean verdict |
| `g03e-created-path-is-left-behind` | `G0.3e` | the created-path `rm -f` (the `removed …` message stays) | a repair path that reports success having repaired nothing — and one **`tree_sig` cannot see**, because an unstaged-and-left file is untracked |
| `g03e2-restore-reverts-to-head` | `G0.3e2` | the snapshot copy-back | the restore returns the tree to HEAD instead of to what it was; the operator's uncommitted edit is destroyed |
| `g03e2-staged-new-file-is-deleted` | `G0.3e2` | the created-path arm's snapshot carve-out | the operator's staged-new file is deleted as if the mutant had created it — the failure `snapshot_dirty` exists to prevent |
| `g03f-a-noop-still-counts` | `G0.3f` | the per-GATE route's rc-0 predicate (back to `-ne 1`) | `24MUT-P9`: a mutant that mutates nothing counts as coverage, one line after the rule written to close it |
| `g03f2-an-applying-mutant-stops-counting` | `G0.3f2` | the per-GATE route's positive evidence (`hit=1`) | the anti-vacuity half — a coverage check that reports MISSING no matter what |
| `g03g-first-hit-returns-covered` | `G0.3g` | `id_evidence`'s per-mutant accumulation (back to first-hit `return 0`) | `24RUN-P5` (3): a rot behind an applying sibling never reaches `MISSING` |
| `g03g2-break-on-the-first-applying-mutant` | `G0.3g2` | the per-GATE loop's full traversal (re-adds `break`) | the same wrong question by a different mechanism, on the route 21 of 33 gate directories take |
| `g03g3-no-rot-denies-coverage` | `G0.3g3` | the rot denial's polarity | the control: the narrowing made strict in the wrong direction, so every covered unit flips to MISSING |

**`--apply-all gates/D0`, verbatim tail, captured whole** (`tail` truncates the count — recorded gotcha):

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
RC=0
```

**49 RED. Zero `FAILED TO APPLY`, `ROTTED`, `NO-OP`, `VACUOUS`, `INCONCLUSIVE`, `NOT RESTORED`,
`SELF-MUTATION`, and zero `GREEN (gate …)`** — measured by counting each string in the captured run, not by
reading the last line. The tree was **committed before every exam run** (`--verify-applies` over a dirty tree
reports false ROT tree-wide and calls every mutant in the edited unit SELF-MUTATION).

### The coverage delta, which is the measurement that counts

`just mutants` exits 1 before and after any normal pass, so the exit code says nothing.

```
BEFORE (a0b6c698):  40 MISSING, 0 rot   — the 7 new D0 gates + 33 long-standing untriaged
AFTER:              33 MISSING, 0 rot   — no TestG0* among them; gates/D0 reports fully covered
```

The delta is exactly the seven, and nothing anywhere else in the tree moved. `just gates`: **52 ok / 1 FAIL**,
the failure being `gates/antipattern`'s A03 ledger at **exactly 14** entries — the recorded figure, so nothing
new is hiding behind it (`a04-a05-hide-behind-a03-red`).

### A RED is not a right-reason RED — I re-read every failing line

Each mutation was applied in a throwaway clone and its gate run with `-v`, because the runner reports only a
verdict. Seven of the nine red on the gate's own assertions, at the line written for that defect:

```
g03e-restore-forgets-the-moved-source   :198 porcelain changed  :202 g03e-move-target.txt IS GONE
g03e-created-path-is-left-behind        :189 the SILENT half    :198 porcelain  :211 destination still live
g03f-a-noop-still-counts                :66  reported COVERED off a no-op       :74  no MISSING line
g03f2-an-applying-mutant-stops-counting :94  did not pass over an applying mutant
g03g-first-hit-returns-covered          :71  covered verdict over a ROT         :78  rot never reached MISSING
g03g2-break-on-the-first-applying-mutant:98  per-GATE route covered over a ROT  :104 no MISSING line
g03g3-no-rot-denies-coverage            :128 did not pass with TWO applying mutants (arm g03g3pg)
```

`g03e-created-path-is-left-behind` firing line **189** is the load-bearing one: line 189 is the clause that
says *the runner reported a clean sweep with exit 0 over a tree that is not what it was*. The mutated runner
detected nothing, because the path it leaves behind is untracked and `tree_sig` reads
`--untracked-files=no`. That is `24RUN-P8`'s residue reached through the gate rather than argued about.

The other two are in §3.

---

## 2. The builder's `## HOLES`

**`H-r17-1` — `G0.3e` cannot certify the `tree_sig` assertion. CONFIRMED, and it is worse than the builder
measured.** The builder measured one gate. I deleted the assertion outright — `restore_tree`'s
`[ -n "${rt_want}" ] || return 0` replaced with a bare `return 0` — and ran the **whole unit**:

```
go test -tags gate ./gates/D0/ -count=1      ok   superconductor/gates/D0   152.020s   (all 31 arms)
```

**No gate in `gates/D0` observes the assertion.** So it is recorded here as **UNCERTIFIABLE**, the same way
`G0.2b` was recorded uncertifiable rather than merely uncovered, and **no mutant was written for it**: a mutant
against it would read `GREEN → VACUOUS`, and recording one as coverage is precisely `24CITE-P2`'s shape. The
builder was right to raise this in a way that could not be skimmed, and it was right about the remedy — the
`G0.3e` mutant targets `--no-renames`, where the red is real.

**Why the assertion stays anyway, and this is not me protecting the builder's code:** it is the only half of
the r17 fix that closes the CLASS. The partition models create and modify; mode change, symlink and submodule
are not modelled and the shape after those is not enumerable. An uncertifiable defence-in-depth check is worth
having and worth being honest about. What it needs is a **synthetic-unit arm that drives `restore_tree` with a
deliberately incomplete restore** — the same shape `G0.3c` was already noted to need. That is a new gate, it is
mine, and it is §4 work for the next pass, listed in §5.

**`H-r17-2` — no honestly-constructible unrestorable path; the type-flip restores cleanly. ACCEPTED as a
negative result, `H-r16-5` stays open.** I did not re-run it; a measured negative result is evidence and
re-running it would be theatre. One correction to its framing, in the builder's favour: it says *"after
`--no-renames` I have no shape in this repository that defeats the partition"*. There is one, and this
acceptance found it — `g03e-created-path-is-left-behind`. It does not defeat `git checkout`; it defeats the
**fingerprint**, by leaving damage where `--untracked-files=no` cannot look. It is a mutation rather than a
naturally-occurring shape, so it does not reopen `H-r16-5`, but it is the honest answer to "no shape defeats
it": one does, and `G0.3e` catches it because the gate observes porcelain WITHOUT the carve-out the runner uses.

**`H-r17-3` — the id route attributes per FILE, not per gate. DEFERRED, deliberately, and I am the one who
pays for it.** My four `g03e*` mutants all match id `g03e`, so a rot in any one of them flags BOTH `G0.3e`
gates. That is `F-r13-1`'s per-file collapse and I am accepting it: it errs toward MISSING, which is a request
to re-author a mutant somebody does have to re-author, and the opposite error hid a real rot for a whole round.
The builder was right that changing it is a separate change and not its own. It stays on the queue as
`F-r13-1`, not as a hole in this unit.

**`H-r17-4` — `ao_restore`/`ao_damaged` read `apply_one`'s globals and are not safe to call from a signal
handler. DEFERRED, no mutant, and the reason is stated rather than hidden.** The trap is latent: no handler
calls them today. I could not construct a gate that observes it without the gate having to deliver a signal at
a chosen instruction, which makes the observation a race — and a gate that fires at random is the one people
learn to re-run past. Recorded as a hole in this file so the next signal-handler change has something to hit.
The builder was right to name it while writing it, which is when it was cheapest to see.

**`H-r17-5` — exit 4 is distinct and nothing but a human reads it. CONFIRMED LIVE by the prover, and it is now
`24RUN-P6`(2).** The builder wrote *"anyone who has learned 'non-zero means rot' will now see a 4"*; the
prover measured the opposite failure one layer up — the distinct code is **collapsed to rc 1** on
`--verify-coverage`, which is the only route `just mutants` uses. So the hole was real and its consequence was
larger than the hole said. No action here: it is a reviewer-lane row and §5's first item.

**`H-r17-6` — the pass that publishes the report is exposed to `24RUN-P5`(2). ACCEPTED, and I ran under the
same rule.** Every number in §0 and §1 was gathered on a **committed** tree at the commit BEFORE the one that
publishes this file, which is the standing law. §4 records the re-run.

---

## 3. What I got wrong, and what this acceptance found in my own gates

**`G0.3e2`'s two mutants do not red it on its own assertions. That is my error, in the gate I wrote.** Both
red — the pass is real — but both red at **line 252, the `INCONCLUSIVE` guard**:

```
g03e2-restore-reverts-to-head       :252 the sweep did not pass over an ordinary applying mutant
g03e2-staged-new-file-is-deleted    :252 (same)
```

Reverting a tracked file's content or unstaging a staged one both change `git diff HEAD`, so **r17's
`tree_sig` assertion catches the damage first**, `mutant_applies` returns 4, the sweep does not pass, and my
guard fires before the `marker` and staged-file assertions are ever evaluated. The gate observes a true
property — *a tree that is not what it was may not coexist with a clean verdict* — but not the one that line
was written for, and the message it prints ("this arm never reached the property it exists to observe") is
misleading about why.

**Are those assertions sound, or dead?** Measured, not reasoned — the assertion removed and each mutation
applied on top:

```
assertion deleted + g03e2-restore-reverts-to-head     :256 porcelain changed   :263 the operator's edit was REVERTED
assertion deleted + g03e2-staged-new-file-is-deleted  :256 porcelain changed
```

**Sound, and shadowed.** Each fires on exactly the right line the moment the shadow is lifted.

So `G0.3e` and `restore_tree`'s assertion **shadow each other in both directions**: the assertion is
uncertifiable while the gate stands (§2), and the gate's half-2 assertions are unreachable while the assertion
stands. Neither is dead; both are unobservable *in the presence of the other*. This is not a reason to weaken
either — that would be weakening a gate to make an exam tidier, which `docs/03` §6 forbids and which is how
armour gets written over a blind spot. It is the reason the synthetic-unit arm in §5 is not optional: it is the
one arm that can drive `restore_tree` directly, with the assertion in play and the gate's own subjects out of
it.

**Recorded honestly rather than papered over:** the two `g03e2-*` mutants are counted as coverage because they
make their gate RED for a true reason, and their headers say in full what line they red on and why. If a later
round decides that a red on an `INCONCLUSIVE` guard is not coverage, these two are where it starts, and
nothing here is hiding.

**My second error, smaller:** `G0.3g3`'s arm 1 (the id route) cannot be red by any mutation of `id_evidence`
alone, because coverage is the OR of two routes — `id_evidence` returning 1 falls THROUGH to the per-GATE
check, which certifies the unit correctly. So the control's id-route half is uncertifiable by construction, and
`g03g3-no-rot-denies-coverage` reds on arm 2 (`g03g3pg`). The mutant's header says so. The false-COVERED
direction at the id route is observable (`g03g-first-hit-returns-covered` proves it); only the false-MISSING
direction is not.

---

## 4. What the builder was right about

- **`H-r17-1`, in full, and it is the reason this acceptance did not record a vacuous mutant.** It measured
  its own fix against my gate, found the half my gate cannot see, and put it at the top of its holes saying it
  was the one thing it would not want skimmed. It was right, and re-measuring it across the whole unit made it
  bigger, not smaller.
- **Declining to assert rc in `G0.3f`/`G0.3g` — and checking WHY rather than taking it.** Its report says it
  verified that `coverage_and_rot` runs the rot sweep first, so rc is 1 before and after, and an rc assertion
  would have been green over the defect. That is the correct reason and it is the reason I wrote.
- **Verifying every anti-vacuity arm was green before it started**, because that is the cheapest way to find
  out the gate is the bug. Two of three gates in one review round were mine, went green, and were wrong.
- **It touched no file under `gates/`.** Fourth round running.

## 5. Handover — the next pass is §4, and these are its rows

1. **`24RUN-P6` (HIGH, `OPEN` · REVIEWER)** — the tree-damage STOP is scoped to the unit, not to the tree-wide
   loop that runs the sweep; rc 4 collapses to rc 1 on the only route `just mutants` uses; and the damaged unit
   emits **zero** `MISSING` lines, so 40 unjudged gates read exactly like 40 covered ones through the instrument
   this project's standing instruction says to read. It subsumes `H-r17-5`. Its fix shape needs a **tree-wide
   sweep entry point that the runner owns**, which is a CONTRACT declaration and therefore mine to author
   before the builder can build it.
2. **`G0.3h` — the synthetic-unit arm for `restore_tree`** (§2, §3). It discharges `H-r17-1` and unshadows
   `G0.3e2`. Write it against the CONTRACT, not against the function I have now read.
3. **`24RUN-P7` (MED)** — the restore destroys staged INDEX state for every dirty tracked path, including ones
   no mutant touched. `G0.3e2` covers the staged-NEW shape and is blind to staged-MODIFIED (`MM`), which is the
   one the prover measured. **DETECTION IS NOT RESTORATION** — my `g03e2-*` mutants are the proof of that
   sentence in miniature: both are detected, and in both the work is gone.
4. **`24RUN-P8` (LOW)** — the untracked carve-out's FIRST stated reason is false and its SECOND is sound. No
   gate can observe a comment; this is a builder correction to the recorded reason. `g03e-created-path-is-left-behind`
   is the standing measurement that the carve-out has a real cost.
5. Then the queue as it stood: the 193-mutant prose-defeat sweep · `G0.3c`'s synthetic-unit arm (same shape as
   item 2) · `G0.4e` · the 30 reported-MISSING gates nobody has triaged.

**No `gates/` file was changed in this pass** — nine mutants and one `.gate` line each were ADDED, which is
what acceptance is. `CONTRACT.md`'s change log gains no row: no gate was reopened and no rule moved.

---

## 6. Evidence, re-run after the commit that publishes this file

*(`H-r17-6`: §0–§4 were measured one commit earlier, on a committed tree — a round's evidence is gathered one
commit before the commit that publishes it. This section is the re-run, **executed at `26f09f51`, the commit
that publishes this file**, with the file's own bytes in the tree.)*

```
sh scripts/mutants.sh --apply-all gates/D0          49 RED, RC=0
                                                    0 FAILED TO APPLY / ROTTED / NO-OP / VACUOUS /
                                                    INCONCLUSIVE / NOT RESTORED / SELF-MUTATION / GREEN
sh scripts/mutants.sh --verify-coverage gates/D0    all 49 apply; all gates covered; RC=0
just mutants                                        33 MISSING, 0 rot, RC=1 (the standing 33)
just gates                                          52 ok / 1 FAIL — A03 ledger, 14 entries
git status --porcelain --untracked-files=no         empty
```

**Identical to §0–§1 in every figure.** So this file's own bytes changed no verdict — which is the check
`H-r17-6` asks for, not an assurance that it could not have. The only gate that reads root-level prose is
`G0.9` (cited finding ids), and every id cited here has a row in `OPEN-FINDINGS.md`: I checked the FIRST
COLUMN, not presence, and deliberately did **not** cite the three ids declared known-unrouted — citing one of
those from a new file is the cheapest way to red `G0.9` while believing you are being thorough.
