# PROVER PASS 158 — out-of-loop falsifier

**HEAD audited:** `2beb3f0f` · **previous pass:** 157 at `1623b043` · **date:** 2026-08-14 · go1.26.4 darwin/arm64

**Delta swept:** `ecc387cf` (pass 157's landing) · `f4e417bb`/`f8f1c867`/`8a60fc08` (**reviewer r129** — six
certifying mutants for `G-FPP`, **ACCEPT `G-FPP` 6/6**, gate `24EXAM-P6` as **`G0.3u`** RED at HEAD) ·
`a675ae10`/`2beb3f0f` (**builder** — the `24EXAM-P6` fix, `G0.3u` 3/3 GREEN, REPORT).

**Disposable clones:** `/tmp/scprove158` (a clone of the live tree) and `/tmp/p158lab` (a throwaway git repo
holding a COPY of `scripts/mutants.sh` and one synthetic unit — the builder's own harness shape). All probes
torn down. The live tree carries only this file, two `OPEN-FINDINGS` rows and one `AUDIT-LOG` entry.

---

## §0 — THE UNIT I WAS SENT TO AUDIT IS FIXED, ITS GATE IS GREEN, AND THE INCIDENT IT NOW RECORDS IS ERASED BY THE NEXT PASS

`24EXAM-P6` is genuinely closed on the axis it was filed on. I confirmed it independently, with the real
runner, on a real kill: `--apply gates/probe/mutants/p02-hang.sh` in `/tmp/p158lab`, killed where it stood,
left ` M subject/probe.txt` **and** `.git/exam-worktree-active = p02-hang.sh`, and `--exam-residue` answered
**EXIT 1** naming the mutant. Pre-fix that state was EXIT 0. `G0.3u` and `G0.3t` are both **PASS at HEAD**
(`go test -tags gate -count=1 -run 'TestG03u_|TestG03t_' ./gates/D0/` → `ok 3.591s`).

What the fix supplied is the **write**. The **clear** it composes with was already there, and the clear does
not read what the write recorded. So the marker now exists on the certification path — and the certification
path removes it without asking whose it is.

---

## §1 — FINDING `24EXAM-P7` (MED) — THE MARK IS KEYED, THE CLEAR IS NOT: THE NEXT PASS ERASES AN INTERRUPTED PASS'S RESIDUE RECORD AND RESTORES ITS MUTATION AS THOUGH IT WERE THE OPERATOR'S OWN WORK

### Where

- `scripts/mutants.sh:155` `exam_worktree_mark "<name>"` — **takes the mutant's name and writes it.**
- `scripts/mutants.sh:162` `exam_worktree_unmark` — **takes no argument and `rm -f`s the file**, whoever wrote it.
- `scripts/mutants.sh:1699` `ao_restore` — `[ "${aor_rc}" -eq 0 ] && exam_worktree_unmark` (the sole clear on the `apply_one` route).
- `scripts/mutants.sh:2216` `snapshot_dirty` — copies **every dirty tracked file's CURRENT content** into the snapshot before the mutation.
- `scripts/mutants.sh:2290` `restore_tree` — copies the snapshot **back**, so the pre-existing dirt is returned byte-for-byte.
- `scripts/mutants.sh:2205` `tree_sig` — the restore verification; it hashes the tree as it found it, so returning a residue faithfully **is** a confirmed restore.
- The precedent that exists for the other half of this class: `scripts/mutants.sh:2058-2067` — *"A COMMIT LANDED DURING THIS APPLY — refusing the reset that would eat it"* (`24RUN-P4`).

### The property claimed

`scripts/mutants.sh:143-153` (the `24EXAM-P6` header): *"every path that puts a mutation in the working tree
calls it … CLEARED ONLY ON A CONFIRMED RESTORE, at every call site."* `gates/D0/CONTRACT.md:475` (`G0.3u`):
the marker *"must be GONE"* after a confirmed restore. `24EXAM-P5`'s closing note (`OPEN-FINDINGS:324`,
operator-written): *"clears it only on a CONFIRMED restore, so a kill or failed restore leaves it."*

All three are statements about **one** apply. None of them says whose marker a confirmed restore may clear,
and the code does not ask.

### The effect measured

Throwaway repo, real runner, real mutants, no fixture for the state under test — the residue is produced by
killing an actual `--apply`.

**Step 1 — an interrupted certification, correctly recorded.** `p04-hang-aux.sh` mutates `subject/aux.txt` and
hangs; the runner is killed where it stands:

```
aux: AUX BROKEN BY MUTANT
marker: p04-hang-aux.sh
 M subject/aux.txt
--exam-residue EXIT=1            <- correct; this is what 24EXAM-P6 bought
```

**Step 2 — the operator runs the next mutant pass.** `gates/probe`'s own mutant, a different subject file, the
acceptance route:

```
$ sh scripts/mutants.sh --apply-all gates/probe
  p01-break.sh: RED  (gate TestP01Sound caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Step 3 — the state after:**

```
aux: AUX BROKEN BY MUTANT        <- THE MUTATION IS STILL LIVE IN THE WORKING TREE
marker: (ABSENT — the incident record is gone)
--exam-residue EXIT=0
 M subject/aux.txt
```

Identical on the per-mutant route (`--apply gates/probe/mutants/p01-break.sh` → same three lines, marker
absent, detector EXIT 0). **1 → 0, with the mutation untouched, and a clean `MUTANT PASS` verdict printed over
it.**

That is prover pass 154's end state exactly — *an un-reverted mutant sitting in the live worktree with every
guard reading EXIT 0* — reconstituted by the runner the fix was installed on, one pass later.

**The mechanism, in the runner's own terms.** `snapshot_dirty` is correct in general and exactly wrong here: it
treats the un-restored mutation as the operator's uncommitted work, snapshots it, restores it byte-faithfully,
`tree_sig` matches what it found, `restore_tree` returns 0, and `ao_restore` clears the marker. Every step is
individually right. The composition destroys the only record that the dirt was not the operator's.

**Second, measured on the way past (same root, one global slot).** A `--apply-all` interrupted after two
different mutants had marked left ` M subject/aux.txt` **and** ` M subject/probe.txt` — two incidents — with
`marker: p02-hang.sh`. **The marker holds one name; the tree can hold several mutations, and the report names
the last writer.**

### Why the gate and its mutants both miss it (`docs/06` §0)

`G0.3u`'s subject is `scratchMarkerRepo` — a repo committed clean, driven through **one** pass at a time. Two
things are therefore unrepresentable in it:

1. **A marker that this pass did not write.** The gate observes marker-present *during* the pass it started and
   marker-absent *after* it. There is no cell in which a prior incident's marker is standing when the pass
   begins, so "the clear removed someone else's marker" is not a proposition the fixture can hold.
2. **Dirt that is not the mutation.** The scratch repo's only source of dirt is the mutant the gate just ran,
   so *"the tree is dirty"* and *"my mutation is live"* are the **same sentence** in the fixture.

And the mutants cannot reach it either: every `G0.3u` mutant perturbs `scripts/mutants.sh`, and the state that
falsifies the property is a **fact about the repository the runner is invoked in**, not about the runner. The
two owed mutants (`g03u-delete-the-marker-write-from-the-certifying-runner`,
`g03u-leave-the-marker-behind`) both make halves that already exist go red; neither can add a prior incident.

This is prover pass 154's law taken one turn further. 154: *a fixture that manufactures the state under test
can only certify the half of the mechanism that reads it.* 158: **a fixture that runs one pass can only
certify the properties of one pass — and every erasure defect lives between two.**

### Reachability / blast radius

- **No race, no adversary, no concurrency.** The trigger is the *ordinary next action* after the ordinary
  interruption: ^C or a kill during a long `--apply-all` (passes 154 and 155 both did exactly this), then run
  the pass again.
- **The dominant route.** `--apply-all` is what every acceptance in this project runs, and it prints
  `MUTANT PASS` over the residue.
- **Blast:** the mutation stays live in product source; `--exam-residue`, the pre-commit hook that consults it
  and `drive.sh`'s round-start guard all return to 0; one `git add -A` then buries a mutation authored to make
  a gate red as honest work, which is `24EXAM-P1`'s recorded failure arriving through the door `24EXAM-P5` and
  `24EXAM-P6` were built to watch.
- **Argument for grading DOWN to LOW–MED, stated so it can be regraded:** the mutation remains visible in
  `git status`, and a `G0.5`-class gate is red against it, so a full `just gates` still catches it — the
  detector is not the only channel. **Argument for MED and not lower:** nothing the loop runs *first* says so,
  the loop's own driver is re-armed to green, and this is the third recurrence of the residue family.

### Fix shape — a property, never code

**An unmark may only remove the marker its own mark wrote.** The write records an identity; the clear must
read it. And the stronger, cheaper half, which the same function already implements for the other half of this
class: **a runner that finds a marker it did not write must REFUSE TO RUN, not restore over it** — the exact
shape of `apply_one`'s existing *"A COMMIT LANDED DURING THIS APPLY — refusing the reset that would eat it"*
guard. Today the runner refuses to eat a foreign **commit** and silently eats a foreign **worktree marker**.

**Gate arm (the property, not my probe):** drive one real interrupted apply to leave a marker, then drive a
second complete pass, and require that after the second pass the first incident is still reported. **Certifying
mutant:** make the clear unconditional-of-identity ⇒ that arm reds. Today it would red nothing.

---

## §2 — FINDING `24EXAM-P8` (LOW–MED) — THE LIVE/STALE DISCRIMINATOR IS "IS THE TREE DIRTY AT ALL", AND `24EXAM-P6` PUT IT ON THE CERTIFICATION PATH

### Where

- `scripts/mutants.sh:255-264` — `exam_residue_scan`'s worktree half: marker present **AND**
  `git status --porcelain --untracked-files=no` non-empty ⇒ live residue; marker present and that output empty
  ⇒ **`rm -f "${ewm}"`** (`:262`), the marker is deleted as stale.
- `scripts/mutants.sh:2205` — `tree_sig` carries the same `--untracked-files=no`, so the restore verification
  that decides whether to unmark is blind to the same thing.
- `scripts/git-hooks/pre-commit:44` · `drive.sh:196` — the two consumers.
- `24EXAM-P5`'s closing note, `OPEN-FINDINGS:324`: *"stale marker over a clean tree self-heals; legitimate WIP
  with no marker never flags."*

### The property claimed

Those two clauses are the whole specification of the worktree half, and between them they name three of the
four cells of `{my mutation is live} × {other uncommitted work}`. **The fourth — legitimate WIP *with* a
marker whose mutation is gone — is not written down anywhere, and it is the cell the loop is normally in.**

### The effect measured — the 2×2, all four cells, real detector

| mutation live | other WIP | `--exam-residue` | marker after | correct? |
|---|---|---|---|---|
| yes | no | **1** | kept | ✓ — the cell `G0.3u` halves 1–2 visit |
| no | no | **0** | cleared | ✓ — the cell `G0.3u` half 3 visits |
| **no** | **yes** | **1** | **kept** | ✗ **FALSE POSITIVE, and it latches** |
| yes | yes | 1 | kept | ✓ verdict — but it names a mutant and no paths |

**The latch, driven to its consequence.** Real killed apply → marker + ` M subject/probe.txt` +
` M notes/keep.txt` (the operator's own work). The detector's report says: *"Restore the mutated file(s)
deliberately — e.g. `git checkout -- <file>` — which clears this marker on the next scan."* I did exactly
that:

```
$ git checkout -- subject/probe.txt          # the incident is now fully repaired
$ git status --porcelain
 M notes/keep.txt                            # only the operator's own work remains
$ sh scripts/mutants.sh --exam-residue
EXAM RESIDUE (WORKING TREE): an interrupted exam left a mutation UNCOMMITTED in the working tree.
  mutant:  p02-hang.sh
EXIT=1                                       # and marker: p02-hang.sh, still there
```

**The printed remedy had already been performed and the detector still reports the incident.** Consequences,
measured and read:

- `git commit` → **COMMIT REFUSED** by the pre-commit hook, over a repaired tree. Measured.
- `drive.sh:196-204` (rc measured, the halt read from source) — rc 1 ⇒ *"drive: HEAD IS AN INTERRUPTED EXAM'S RESIDUE — refusing to start a round on
  it"*, `exit 1`. **The latch halts the whole loop at round start**, and with a message that is *wrong for
  this case* — it says *"The mutation is in HEAD, not in the worktree, so `git status` is clean"*, the
  history-half text that the pre-commit hook was generalised away from and this one was not. Pass 154's own
  law: a guard that fires with a wrong diagnosis is worse than a silent one.
- **`--exam-clear` does not clear it, by design and correctly** — see CLEARED C2 below.
- **No CLI verb clears it.** Dispatch (`--apply`, `--apply-all`, `--apply-live`, `--verify-applies`,
  `--verify-coverage`, `--calibrate`, `--exam-residue`, `--exam-clear`, `--exam-mark`, `--exam-mark-worktree`)
  has no unmark. Nothing in the report names the file, and the string `exam-worktree-active` appears in no
  `docs/` page.
- **The three escapes that do exist are all unstated:** make the whole tree clean; `rm` an undocumented file in
  the git dir; or run any successful mutant pass (**measured: it clears the latch** — which is `24EXAM-P7`
  wearing its useful face). The one the operator will find is `git commit --no-verify`, i.e. the detector
  stops being read — verbatim the failure the fix's own header says it exists to prevent.

**The other direction, same discriminator.** A mutation that exists only as **untracked** paths reads as a
clean tree:

```
$ sh scripts/mutants.sh --exam-residue           # live untracked residue in gates/probe/extra/x.go
EXIT=0
marker after the scan: (DELETED)
residue still in the tree: gates/probe/extra/x.go
$ git commit -m "honest work over live residue"  # permitted
```

The marker is not merely ignored — it is **deleted**, so the evidence is destroyed rather than missed.

### Why the gate and its mutants both miss it

Same structural reason as §1 and it is worth stating separately: in `scratchMarkerRepo` the **only possible
source of dirt is the mutation**, so the discriminator *"the tree is dirty"* and the property
*"my mutation is live"* are not distinguishable propositions there. Half 3 asserts marker-absent **and**
`gitStatusShort == ""` **and** `examResidue == 0` — over a tree that is clean by construction. No mutant can
add operator WIP to a fixture repo, because a mutant edits `scripts/mutants.sh`.

This is pass 156's law arriving somewhere new: the empty cell is not in a gate's frozen table, it is in the
**fix's own stated specification** — the operator's closing note names three cells and the loop lives in the
fourth.

### Reachability / blast radius

Loop integrity only; no shipped-product effect and no lost source. The false-positive half needs a killed
apply plus any WIP — the ordinary state of every round — but is fully recoverable by an operator who knows any
of the three escapes. The untracked half is **not live in the shipped mutant corpus today** (censused, see C4)
and needs either a future mutant that creates a repo path or an interruption inside `g02b`'s two-line window
between `cat >` and `git add`. Graded LOW–MED for both reasons together.

### Fix shape — properties, never code

1. **The marker must record what it marked, not only that it marked** — the paths (`changed` is already
   computed one line later), so live-vs-stale is a question about *those* paths and not about the tree, and so
   the report can name a file for its own remedy to act on.
2. **Untracked residue is residue.** The observable that decides whether a mutation is live, and the
   observable that confirms a restore (`tree_sig`), must both see paths the mutation created. `--untracked-files=no`
   is a correct choice for "did the operator's tree change"; it is the wrong one for "did my mutation go away".
3. **An incident must have a deliberate close.** `24EXAM-P1`'s history half has one (`--exam-clear --dismiss`,
   conditioned on the detector). The worktree half has none, and a control whose only exit is `--no-verify` is
   a control that has already been abandoned.

---

## §3 — TRIPWIRES, executed this pass

`just tripwire` run **alone** in `/tmp/scprove158` (pass 157: this suite is not concurrency-safe) —
**`TRIPWIRE_EXIT=0`, deterministic subset GREEN, every line printing its own observed count.**

- **T5 no-unauthenticated-file-read** — GREEN (`TestGStoreI_TraversalTagFailsClosed`, 1/1 executed).
- **T4 the record is append-only** — GREEN: surface `TestG22a` 1/1, EFFECT `TestG22g` 1/1, tamper-EVIDENT
  `TestG_L22h_` 5/5, both reopen-carry arms 1/1.
- **T3 provenance never launders** — deterministic half GREEN (`TestG12g_SandboxProvenanceIsComputedOnly`
  1/1). The tier half is LIVE; unreachable deterministically.
- **T2 the sandbox denies network** — **UNREACHABLE-PER-ROUND**; the deterministic containment half
  `TestG12j_ReadContainedByEnforcement` GREEN 1/1.
- ⚠️ **T1 the seal fails closed — PARTIAL, SIXTH CONSECUTIVE PASS.** The shipped PERSISTENT family is GREEN by
  run (`L23j` 1/1, `L23m` 3/3, `L23n` 2/2, `L23p` 2/2, `GOpE` 1/1, `GPT[a-f]` 6/6, `L23e` 1/1, `L23g` 1/1) but
  the SE-resident EPHEMERAL twins `TestG_L23[abcd]_` report **1 ran / 3 skipped of 4 declared** —
  *"a SKIP is NOT a pass"*. **Last genuinely proven: pass 152 (`b3d81302`). UNREACHABLE-BY-PROVER.** Six
  passes is long enough that this belongs in front of Dave as a standing fact and not as a per-pass footnote:
  the project has a load-bearing property no automated pass can see.

No `hdiutil`/RAM-disk contamination this pass — the suite was the only thing running.

---

## §4b — INTENT

`docs/00-PRODUCT.md` re-read **from the file**, before judging anything. **No prover self-drift to record**:
my working summary of §1–§3 and of the `:116` `24GROUND-Q1` (b)-redirect matched the file, including the
scope correction passes 155–157 each carried.

**No new OPERATOR row.** Both findings this pass are in the exam harness — `docs/00` says nothing about
mutants, and it should not; the `24EXAM`/`24RUN`/`24MUT`/`24TRIP` family is loop machinery governed by
`docs/06`, and its justification chain bottoming out in the loop is what it *is*, not drift. `24INTENT-Q7`
remains the right open question and gets no new evidence from this pass's units.

One thing worth putting where Dave sees it, as a fact rather than a finding: **`24GROUND-P19`'s `Status` cell
is still EMPTY at HEAD** — filed by pass 157, flagged by r129 as *"not routed, not gated"*, and unchanged
through two commits since. It is the only row in the ledger with no status, and nothing routes it.

---

## CLEARED — recorded so the next prover does not re-run them blind

- **C1 — `24EXAM-P6` is genuinely closed on its own axis.** Real runner, real kill, marker written on the
  `--apply` route, `--exam-residue` EXIT 1. Independently reproduced, not taken from the REPORT.
- **C2 — `--exam-clear` does NOT launder a live worktree residue.** Measured: over a marked, dirty tree it
  records a history clean point and returns 0, **and the marker and the detector's rc 1 both survive it**. The
  exclusion is deliberate and declared at the conditioning comment (*"not HEAD's subject, **not the
  worktree**"*) — a clean point is a bound on history and retires nothing in the tree. Correct as built.
- **C3 — `G0.3u` and `G0.3t` are both PASS at HEAD.** Both findings above are against a green gate.
- **C4 — the untracked-residue cell is not live in the shipped mutant corpus.** Censused all
  `gates/*/mutants/*.sh`: 41 create paths without `git add`, and every one of those writes to `mktemp` outside
  the repo. The single mutant that creates a **repo** path — `gates/D0/mutants/g02b-a-second-gate-directory.sh`
  — `git add`s it and says why in its own comment (*"an UNTRACKED path is invisible to `git diff HEAD
  --name-only`, which is the set restore_tree walks"*). The convention is known; nothing enforces it.
- **C5 — a precision correction to the builder's REPORT, not a defect.** *"Below this line every exit passes
  through `ao_restore`"* is false for one exit: `mutants.sh:2062`, the *"A COMMIT LANDED DURING THIS APPLY"*
  refusal, returns 4 without restoring. That is the **safe** direction — the mutation is live as a temp-commit
  and keeping the marker is right — and the history half names it. Recorded because the sentence is a
  universal and universals in this repo have a habit of being load-bearing later.
- **C6 — the builder's own HOLE 1 (an unconditional clear leaves `G0.3u` 3/3 green) is recorded in its landing
  commit and is NOT re-filed here.** `24EXAM-P7` is a different hole: it is the clear being unconditional in
  *identity* rather than in *rc*, and it fires on the `rc 0` path the builder's hole excludes.

---

## PROBE CLASSES RUN THIS PASS (8)

1. **The two-pass composition probe (NEW — the one that found `24EXAM-P7`).** For any mechanism that RECORDS
   an incident, do not test one run: run it **twice**, with the first interrupted. Every erasure defect lives
   between two passes, and a fixture that drives one pass cannot hold one. Sibling to pass 154's law about
   fixtures that manufacture their own state.
2. **Key/clear asymmetry census.** For every paired write/erase of shared state, ask what the write records
   and what the erase reads. Here: the mark takes a name, the unmark takes nothing.
3. **The full 2×2 of the fix's own specification** (pass 156's law, aimed at a *specification* rather than a
   gate's frozen table) — the operator's closing note named three cells and the loop lives in the fourth.
4. **Deterministic-window construction rather than racing** — a mutant that mutates and then hangs, the runner
   killed where it stands (the builder's own technique, reused; pass 155 lost this race by sampling).
5. **Drive the printed remedy.** Do exactly what the tool's error message says and measure whether it works.
6. **Observable-flag census** — `--untracked-files=no` traced to every place it decides something
   (`exam_residue_scan`, `tree_sig`), then falsified at each.
7. **Consumer trace** — the detector's rc followed into `pre-commit` (measured) and `drive.sh` (read), because
   a detector's verdict is only worth what its consumers do with it.
8. **Tripwire re-execution**, serial and alone.

**NOT RUN, so the gap is visible:** no concurrency probe (two runners in one clone sharing the single marker
slot — implied by §1's root but not measured); no `--apply-live`/hardware route; no SE-resident seal work
(screen locked, sixth pass); **no ingest-screening corpus-plant probe — the remaining half of the injection
surface, now owed for eight passes**; no full `./gates/...` sweep (it temp-commits, r128 hole 6); nothing on
the grounding family this pass, which r129's `G-FPP` acceptance and pass 157's `24GROUND-P19` between them
leave standing.

---

## STANDING RESIDUAL, rotated a seventh time

- **151:** ask the coverage question of every one-place-this-lives.
- **152:** for every equality against a constant, ask what it does NOT match.
- **153:** for every conjunction of necessary conditions, ask what operation it is closed under.
- **155:** for every rule that reads a POSITION in a string, ask what the string looks like when that position
  is not there.
- **156:** for every property asserted over two or more variables, find the empty cell of its own 2×2.
- **157:** for every set-membership test, ask which tokeniser produced the KEY and which the SET; and RUN the
  unstated premise of any shipped PROOF.
- **158: for every mechanism that RECORDS something, run it TWICE with the first run interrupted — and for
  every paired write/erase of shared state, ask what the write RECORDS and what the erase READS. A detector
  is only as good as the second pass over it, and no fixture that drives one pass can hold that question.**
