# REPORT — builder round 16: both handed-over runner items built, and the restore defect is **not** confined to `G0.2b`

*Builder pass, 2026-07-30. Base `f0169194`. Committed at `a3f0ade5` and `4810ca78`.*

**Both `scripts/` items from `REVIEW-F-r13-1-24CITE-P2.md` §9 are built and measured both ways. Neither is
the change the row asked for, and in both cases the measurement is why.**

- **`id_evidence`'s applies-check had never executed once.** Not "was weak" — never ran. Every mutant has a
  `.gate` sibling, `.gate` sorts before `.sh`, and the old catch-all arm returned COVERED off it. Applying
  §4b's stated narrowing on its own would have flipped every id-carrying gate in the tree to MISSING.
- **The created-path restore defect is not about `G0.2b`.** Measured end-to-end: **one created-path mutant
  disables the restore for every mutant after it in the same pass, and the runner prints `RED` and exits 0
  while production source accumulates live mutations.** After three mutants the tree held all three.

Zero production Go changed. Zero files under `gates/` changed.

---

## 1. What I built

### 1a. `id_evidence` — a `.gate` is not evidence; prose is evidence only for a livegate gate (`a3f0ade5`)

`scripts/mutants.sh`. Three changes: `.gate` is skipped outright, a new `gate_is_livegate` reads the
`//go:build` constraint line, and the caller passes the gate file through (livegate-ness is a property of
the GATE, and `gates/L2.4` holds both kinds).

### 1b. `restore_tree` — the dirty set is partitioned by existence at base (`4810ca78`)

Paths present at base are checked out **one at a time**; paths absent at base are deleted, unstaged, and
their empty created directories pruned. A created path the **snapshot** already holds is the operator's own
staged-new work and is never deleted — **that third term is not in the stated fix property**, and it is what
keeps the change non-destructive.

---

## 2. `F-r16-1` — the applies-check on the primary id path had never run

`id_evidence` globbed `${ie_dir}/${ie_id}*` with two `case` arms: `*.sh` (applies-checked) and `*)` (counted
unconditionally). **346 `.sh`, 346 `.gate`, zero unpaired in either direction** — and `.gate` sorts before
`.sh`. So for every id the first hit was the `.gate`, it fell into `*)`, and the function returned 0 having
never looked at a mutant.

Probe (a faithful copy of the function with `applies_cached` stubbed to shout), all nine D0 ids:

```
id=g05d:  NON-.sh SHORT-CIRCUIT: g05d-names-from-the-ledger.gate -> covered, no applies-check
          => COVERED
```

**End-to-end**, throwaway clone at `f0169194`, rotting `gstoreh` the realistic way — rename a local in
production source, `info` → `st`, behaviour identical, tree committed clean first:

```
$ sh scripts/mutants.sh --verify-coverage gates/STORE        # OLD runner
  gstoreh-revert-size-guard.sh: ROTTED — the mutation no longer applies to the source it targets.
  all gates in gates/STORE have a recorded mutant that still applies
```

**Two adjacent lines of one run contradicting each other, and the coverage verdict is the false one.** With
the fix, same rot, same clone:

```
  gstoreh-revert-size-guard.sh: ROTTED — …
  gstoree-available-skips-presence.sh: ROTTED — …
  MISSING mutants for: TestGStoreE_FailsClosed TestGStoreH_AvailableImpliesNonEmptyBlobs
REAL RC=1
```

So the H-p4-5 amendment ("a `.sh` counts as coverage only if it still APPLIES") was **dead code on this path
from the day it landed**, and has been quoted as live in two rounds since. It was live only on the per-GATE
fallback (`id == "g"`), which does its own `.sh`-exists + `applies_cached` check and is correct. This is
`docs/04` #3 on a **third** distinct route into this one function, after `24MUT-P2` (the `ls -A` fallback)
and `F-r13-1` (the per-file collapse).

**Two-arm control on the new discriminator** — synthetic unit, same `.md`, only the constraint differs:

```
ARM A: //go:build livegate, only .md evidence   -> all gates in gates/zz-probe have a recorded mutant
ARM B: //go:build gate,     THE SAME .md        -> MISSING mutants for: TestGZZ_Probe
OLD RUNNER, ARM B                               -> all gates in gates/zz-probe have a recorded mutant
```

That last line is §4b's defect reproduced in isolation and closed.

**Tree-wide, before vs after at HEAD: byte-identical.** 41 units, coverage verdicts unchanged, and the five
reported-MISSING sets (`L2.2` `L2.3` `guard-output` `operator-runtime` `provision`) are exactly the ones
`f0169194` recorded. The fix adds no accusation; it only stops one from being suppressed.

### The discriminator had to be the build line, and it is not a detail

`grep -l livegate gates/*/g*_test.go` returns **35 files**, and `gates/D0/g06_tripwire_honesty_test.go` is
one of them — the word appears in its prose **ten times** and its constraint is `//go:build gate`. A
carve-out keyed on that grep would hand the "nothing can be applied in CI" exemption to a gate that runs in
CI every round. `docs/04`: comments are not evidence.

---

## 3. `F-r16-2` (**the one I would escalate**) — a created-path mutant poisons the rest of the pass

§4a records this as *"`G0.2b` is honestly uncovered"*. I reproduced the reviewer's measurement against the
real `restore_tree` text, and then asked what happens **after** — which is where it stops being about
`G0.2b`.

Probe mutant (throwaway clones, planted in both, deleted after) that creates `gate/g_probe_test.go` and
stages it. **Old runner, three mutants run in sequence:**

```
$ --apply g02b-second-gates-dir.sh
error: pathspec 'gate/g_probe_test.go' did not match any file(s) known to git
  g02b-second-gates-dir.sh: RED  (gate TestG02b_NoSecondGateDirectory caught it …)   RC=0
$ --apply g05d-names-from-the-ledger.sh
error: pathspec 'gate/g_probe_test.go' did not match any file(s) known to git
  g05d-names-from-the-ledger.sh: RED  …                                              RC=0
$ --apply g01-break-run.sh
error: pathspec 'gate/g_probe_test.go' did not match any file(s) known to git
  g01-break-run.sh: RED  …                                                           RC=0

=== TREE AFTER THREE MUTANTS ===
M  core/capability/capability.go     <- Names() still reads the ledger
A  gate/g_probe_test.go              <- still there
M  scripts/run.sh                    <- line 2 is still `exit 0`
```

**Every verdict was RED, every exit code was 0, and all three mutations are live in the tree.** Because
`git checkout <base> -- <paths>` validates the whole pathspec first, the one unrestorable path makes the
restore abort as a unit — so from the moment a created-path mutant runs, **no mutant in the rest of the pass
is ever restored**, and the runner says nothing beyond a `git` stderr line it does not check.

That is `24RUN-P3`'s shape (a repair path that reports success and repairs nothing) with a blast radius of
*the remainder of the run*, inside the mechanism built to catch exactly that. It is also a quiet corruption
of the working tree by a tool the loop runs unattended.

**Same three mutants, new runner:**

```
  g02b-second-gates-dir.sh: RED …
  g05d-names-from-the-ledger.sh: RED …
  g01-break-run.sh: RED …
=== TREE AFTER THE SAME THREE ===
(clean)
```

**`G0.2b` is now certifiable** — RED, attributed, tree clean. The reviewer's §4a fix property is discharged;
the row it should be filed under is larger than the one it was filed under.

**Why the empty directory had to go too.** `G0.2b` reads `os.ReadDir(root)` and flags a *directory* named
`gate`/`checks`/`gates*` — the file inside is irrelevant. A restore that removed `gate/g_probe_test.go` and
left `gate/` behind would leave the gate permanently RED. `rmdir` only ever removes an empty directory, so
the pruning cannot reach anything the mutation did not create.

---

## 4. `F-r16-3` — the livegate prose carve-out certifies nothing, and its stated premise is false

I built §4b's narrowing as asked. Then I measured what it is worth. **Disabling the arm entirely — prose
never counts, for any gate — changes no coverage verdict anywhere in the tree.**

```
$ diff <coverage, carve-out live> <coverage, carve-out disabled>
=== IDENTICAL ===
```

Every id-carrying gate is covered by an applying `.sh` or falls through to the per-GATE check. **Nothing in
this tree is certified by prose.** (This also corrects my own planning note: my census asked which file
`id_evidence` matches *first*, but the loop continues past a non-qualifying entry, so
`gates/L1.3/g13_live_serving_test.go` is covered by `g13b-neuter-digest.sh`, not by the `.md` beside it. I
had that wrong in `TODO-r16-runner-builder.md` §census until I measured it.)

**And the justification is measurably false.** The carve-out's stated reason — *"the one case where nothing
can be applied in CI"* — does not describe livegate mutants. `apply_one` **applies a livegate mutation in
CI**, asserts it took, restores it, and defers only the **verdict** (`mutants.sh` ~line 717; the reviewer's
own L2.4 run reads *"12 livegate mutants DEFERRED to the box"*, and those twelve are `.sh` files that the
tree-wide `--verify-applies` sweep exercises every round). Applying a mutation is a source edit; it is the
RED that needs the hardware.

**So the honest rule is the one §4b's last sentence already states, with no exception: a mutant is a `.sh`
or it is prose.** I did not delete the arm, because how much evidence a gate needs is a judgement about
`gates/`, not about `scripts/`. It is one line to remove and it is measured to cost nothing.

---

## 5. `F-r16-4` — one behaviour-preserving rename rotted three of ten mutants

Incidental, and worth a line because it sizes the rot problem. My `info` → `st` rename in
`services/inference/ollama_store.go` — no behaviour change, `go build` clean — took `gates/STORE` from

```
all 10 recorded mutant(s) in gates/STORE still apply          (pristine f0169194)
```

to **two ROTTED (`gstoree`, `gstoreh`) and one NO-OP (`gstored`)**. Three of ten mutants stopped certifying
anything, from one rename in one function. `H-p4-5`'s *"a rotted mutant is silent"* is a stronger statement
than it reads: the trigger is not a refactor, it is a variable name.

---

## 6. The frontier, re-measured at `4810ca78`

```
$ just gates                    52 × ok, 1 × FAIL (gates/antipattern)
                                A03 ledger = 14, symbol for symbol the recorded set. Unchanged.
$ for u in gates/*/; do sh scripts/mutants.sh --verify-applies "$u"; done
                                0 rot tree-wide; 4 units rc=2 (L0 L3 L4 SPINE — no mutants dir), unchanged
$ for u in gates/*/; do sh scripts/mutants.sh --verify-coverage "$u"; done
                                identical to f0169194; 5 units MISSING, the same five
$ sh scripts/mutants.sh --apply-all gates/D0      40/40 RED, RC=0, tree clean after   (whole run captured)
$ go build ./... && go build -tags gate ./gates/...        exit 0
```

`--apply-all gates/D0` is the end-to-end exercise of the new `restore_tree`: 40 mutants, ~120 restores, no
`removed` line (no created-path mutant exists in the tree yet), tree clean at the end.

---

## 7. Commands, verbatim

```sh
sh -n scripts/mutants.sh
for u in gates/*/; do sh scripts/mutants.sh --verify-applies  "$u"; done
for u in gates/*/; do sh scripts/mutants.sh --verify-coverage "$u"; done
sh scripts/mutants.sh --apply-all gates/D0
just gates
go build ./... && go build -tags gate ./gates/...
```

Throwaway clones (`/tmp/r16-before`, `/tmp/r16-after`, `/tmp/r16-pristine`, `/tmp/g02b-old`, `/tmp/g02b-new`,
`/tmp/rt-probe`) carried every destructive arm — the rots, the poisoned tree, the probe mutant, the synthetic
`zz-probe` unit. All deleted. **Nothing under `gates/` was written, in this repository or in any clone that
outlived the measurement.**

---

## HOLES

- **`H-r16-1` — `F-r16-1`…`F-r16-4` have no row and I cannot write one.** `OPEN-FINDINGS.md` is not mine.
  Twelfth occurrence. `F-r16-2` is the one that should not wait for a round trip: it is a HIGH-shaped defect
  (a tool the unmanned loop runs leaves production source mutated while reporting success) and today it lives
  only in this file. **If it is not given a row it will be re-derived from scratch, which is precisely what
  §6 of the last REVIEW recorded happening to `F-r15-1`/`F-r15-2`.**
- **`H-r16-2` — I cannot gate either change.** `G0.3b` is the observer over `verify_coverage` and it lives in
  `gates/`. Both edits are to the instrument that decides *done*, and the only observer I may write is a test
  that does not count. **The reviewer's mutant pass is the entire check on this pass** — and the mutant for
  `restore_tree`'s partition is the interesting one, because the natural mutation (revert to the `xargs`
  batch) is invisible unless the mutant itself creates a path.
- **`H-r16-3` — deleting a created path is the first DESTRUCTIVE act `restore_tree` performs.** Every prior
  path was additive. The snapshot term bounds it, but the bound is a heuristic about *when* a path appeared,
  not proof of *who* created it. In the ambiguous case I took the non-destructive reading (leave it; the
  snapshot restores its content), and the cost is that such a mutant's creation survives the restore.
- **`H-r16-4` — the restore returns the operator's staged-new file's CONTENT, not its INDEX entry.** The
  snapshot copy-back restores the bytes; nothing re-runs `git add`. Measured: content intact, staging lost.
  The prior behaviour on this path was a total abort, so it is strictly better, but the header sentence
  "returns the working tree to its PRE-MUTATION state" is now true of the worktree and not of the index.
- **`H-r16-5` — I could not test "one unrestorable path must never abort the others" against a path that is
  unrestorable for some OTHER reason** (permissions, a directory/file type flip at base). The created-path
  case is the only unrestorable kind I could construct, and the per-path loop is argued — not measured — to
  hold for the rest. Self-graded, per `H-r15-3`'s precedent.
- **`H-r16-6` — the loop still has no way to record that a fix property, as stated, was incomplete.** §4b's
  fix property would have broken the tree if applied literally; §4a's understated its own severity by a
  large margin. Both are now only in this file. The channel works — but it is one-directional and it decays.

## What I think is wrong in the handover, with the argument

**`REVIEW-F-r13-1-24CITE-P2.md` §4b's fix property is incomplete, and §4a's is under-scoped.** Neither is a
`GATES.md` or `CONTRACT.md` objection — both are `scripts/` — so I have acted on the corrected versions and
am recording the disagreement rather than stopping:

1. *"`id_evidence` should accept non-`.sh` evidence only for a `livegate` gate"* — applied literally to the
   old body, this flips every id-carrying gate in the tree to MISSING, because the `.gate` sibling is
   non-`.sh` evidence too. The row could not have known; it had not measured the glob order. §2.
2. *"the one case where nothing can be applied in CI"* — false of livegate mutants, which the runner applies
   in CI and defers only the verdict for. The carve-out is therefore vacuous, and measured to be. §4.
3. *"Until then `G0.2b` is honestly uncovered"* — true but far too narrow. The same defect silently disables
   the restore for **every mutant after** a created-path mutant, leaving production source mutated at rc 0.
   That is not an uncovered gate; it is a tool that corrupts the tree it is auditing. §3.
