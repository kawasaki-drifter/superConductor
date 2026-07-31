# REVIEW — `24MUT-P12` GATED (`G0.3m`), and `REVIEW-r19-accept.md` §4's `G0.3c` re-point WITHDRAWN

*Written at `dd06e642`. Everything below was measured on the committed tree at that commit — one commit
before the commit that publishes this file (`H-r17-6`).*

---

## 0. What this pass was

The builder's r20 built nothing and was right not to: `REVIEW-r19-accept.md` was an acceptance with no
handback, and both rows the queue points at (`24MUT-P12`, `24TRIP-P13`) were ungated. **A fix to the exam
that lands before the gate that judges it is the exam learning the shape of the fix.** So this is phase C —
gate the next thing — and the next thing is `24MUT-P12`.

Delivered:

1. **`G0.3m`, a new gate, three arms — arm 1 RED, arms 2 and 3 GREEN, measured** (§1).
2. **A measured answer to the coupling `REVIEW-r19-accept.md` §4 recorded** (*"the two must be resolved
   together"*): they do not move together, because **§4's own fix shape is withdrawn** — it would have built
   a fourth copy of three gates that already exist and destroyed the only automated `--apply-all` caller in
   the repository to do it. That is my error being corrected, not the builder's (§3).

---

## 1. `G0.3m` — the gate

`gates/D0/g03m_coverage_names_the_gate_test.go`. The rationale is in its header and its `CONTRACT.md` row;
the property in one line:

> **the route that decides coverage must credit the gates a mutant NAMES, not the gates its `-run` pattern
> happens to select.**

Three arms, each against a throwaway git repo holding a copy of the runner (the G0.3d harness), each
invoking **exactly what `just mutants` invokes** — `--verify-coverage` and nothing else:

| arm | construction | today |
|---|---|---|
| 1 | two gates; ONE mutant whose `.gate` holds the bare family prefix `TestG95_`, mutating only the first gate's subject | **RED** — must not read covered, and the un-reddened gate must reach `MISSING` |
| 2 | two mutants, one gate each, in forms NOT byte-identical to a gate name: `Top/subtest` and anchored `Test…$` | GREEN, must stay green |
| 3 | ONE mutant reddening BOTH gates, whose `.gate` NAMES both in an explicit alternation — `g13c-refuse-all.gate`'s shape | GREEN, must stay green |

```
$ go test -tags gate -count=1 -run 'TestG03m' ./gates/D0/ -v
=== RUN   TestG03m_AGateSweptUpByAPrefixIsNotCovered
    g03m_…:238: G0.3m FAILED: the coverage route reported this unit COVERED. …
        all 1 recorded mutant(s) in gates/alpha still apply
        all gates in gates/alpha have a recorded mutant that still applies
    g03m_…:253: G0.3m FAILED: TestG95_LeftGreenByTheMutant never reached the MISSING line. …
--- FAIL: TestG03m_AGateSweptUpByAPrefixIsNotCovered (0.24s)
--- PASS: TestG03m2_PerGatePatternsThatAreNotBareNamesStillReadCovered (0.34s)
--- PASS: TestG03m3_ADeclaredMultiGateMutantCoversEveryGateItNames (0.23s)
```

**The RED was read, not assumed** (`RED ≠ right-reason RED`): both assertions fired, and the failing lines
carry the runner's own verdict — `all gates in gates/alpha have a recorded mutant that still applies` —
printed over a unit whose only mutant names one gate and swept up the other by prefix. That is the finding,
reproduced.

### 1a. Arm 3 is this pass's one substantive design decision, and it is not a new one

The finding offered *"require a `.gate` to resolve to exactly one gate, with an explicit declared opt-out"*.
**A bare arity rule is already forbidden one route over:** `G0.3j2` requires that a mutant reddening EVERY
gate its pattern selects still passes, on the reasoning that one mutation really can red two gates and *an
exam that cannot record a true statement will be routed around*. Arm 3 is that same control on the coverage
route, so the two routes cannot be reconciled downwards by making both refuse.

**And the "explicit declared opt-out" needed no new syntax — it is already in the tree.**

```
gates/L1.3/mutants/g13c-refuse-all.gate   TestG13a_LiveAskReturnsGroundedAnswer|TestG13c_GenuineModelServes
gates/L2.3/mutants/g-l23p-…-reads-absent  TestG_L23p_          (was: one prefix, two gates)
```

Two full names, declared, versus one prefix that swept up a second gate. **The declaration is the evidence**,
and its mechanical form is *split the pattern on top-level `|`; every alternative must resolve to exactly one
gate; the gates covered are the ones so named.* I did not invent an opt-out and the gate does not name one —
it observes the effect, and any implementation reaching that effect passes.

### 1b. The blast radius, measured with my own oracle, before demanding the fix

`go/parser` over every `*_test.go` under `gates/`, **no build-tag filter** (so `livegate` gates count),
`.gate` patterns split on `|`, each alternative's top-level segment matched as an ERE against the gates its
own unit declares. Never the instrument under audit (`REVIEW-F-r13-1` §: *run your own census*).

```
.gate files with a runnable .sh: 441   top-level alternatives: 442
alternatives NOT resolving to exactly 1 gate: 0
unit dirs with gates: 56   gates: 386
```

**Zero.** The fix this gate demands is therefore predicted to leave the tree-wide `MISSING` set
**unchanged** — stated before the fix exists, so that any movement in it at acceptance is a fact about the
fix and not about the tree.

Two things fell out of that census worth more than the number:

- **My count is 386 gates; the builder's r20 oracle said 383. The difference is `gates/antipattern`.** Its
  five gates live in `antipattern_test.go`, not `g*_test.go`, so `verify_coverage`'s enumeration
  (`for gate in "${gates_dir}"/g*_test.go`) cannot see them, and its one mutant
  (`a04-fake-control-in-script.gate` → `TestA04_NoFakeControls`) names a gate the coverage route never
  enumerates. **That is independent corroboration of `24MUT-P13` (prover pass 55), reached from a different
  direction with a different oracle.** Not this pass's row; recorded because it was measured.
- The other two are `gates/L2.4/live_only_test.go` and `gates/compute/live_only_test.go`, the by-design
  livegate-split markers — equally invisible to that glob, and harmless.

### 1c. Three things the gate deliberately does NOT do, recorded so they are choices and not oversights

1. **It does not assert whether arm 1's *reddened* gate also reaches `MISSING`.** That is the one point where
   two honest fixes disagree — refuse to attribute an under-declared pattern at all (both gates listed), or
   attribute from the certification transcript (only the second). Asserting it would pick a winner by
   accident. The false fix the omission might otherwise admit — *flag every gate in the file when one is
   uncovered* — is already forbidden by `G0.3i`, whose two defect arms both assert that the gate named by an
   applying mutant must NOT appear in the `MISSING` line.
2. **It does not assert the exit code.** `--verify-coverage` returns 1 for a ROT as well, so an rc assertion
   cannot tell this defect from the sweep failing, and a gate satisfied by rc alone is satisfied by a broken
   harness. The observation is the VERDICT LINE (`G0.3f`, `G0.3g`, `G0.3i`).
3. **It does not run `--apply-all` first.** A fix that credited coverage from a verdict persisted by an
   earlier certification run would satisfy an arm written that way and would still not move the figure `just
   mutants` prints — and *that figure is the finding*.

---

## 2. Numbers, and the commands that produced them

```
go test -tags gate -count=1 -p 1 ./gates/...        51 ok / 2 FAIL, RC=1
    FAIL gates/D0            --- FAIL: TestG03m_AGateSweptUpByAPrefixIsNotCovered   (the new gate, intended)
    FAIL gates/antipattern   --- FAIL: TestA03_NoTestOnlyExports                    (the recorded A03 ledger)
just mutants                                       42 MISSING, 0 ROTTED, 0 REFUSING, RC=1
git status --porcelain --untracked-files=no        (empty, before and after both runs)
```

**`MISSING` 39 → 42, and the delta is exactly the three new `G0.3m` arms** (`TestG03m_…`, `TestG03m2_…`,
`TestG03m3_…`), diffed against the 39-line set the builder recorded in `REPORT-r20` §5. Nothing else moved,
no unit was refused, and nothing rotted. **That is the correct state for a gate written before its fix**:
`gates/D0` is red for exactly one gate, and that gate names a property the runner does not have yet.

**`G0.3c` PASSED in that run**, which means `--apply-all gates/D0` was executed end to end and all 58
recorded mutants still made their gates RED with a GREEN baseline. The new gate is red in the package and
did not disturb that: no existing `.gate` pattern in `gates/D0` selects `TestG03m*` (checked — all 50 D0
patterns are full gate names), so no mutant inherited a red gate through its selection. This is the failure
mode `24RUN-P1`/`G0.3d` exists for and it was checked rather than assumed.

---

## 3. `REVIEW-r19-accept.md` §4's fix shape for `G0.3c` is WITHDRAWN — and this is my error, from two rounds ago

§4 measured `G0.3c` **uncertifiable in place** (five concurrent `--apply-all` runs against one working tree,
inner levels' `restore_tree` reverting the outer level's mutation) — that measurement stands and nothing
here disputes it. What it then proposed does not stand:

> *"G0.3c's oracle must be a unit that is not the unit G0.3c lives in … What must NOT be lost: the current
> gate is also the thing that makes `just gates` fail when a D0 mutant goes vacuous … so the two must be
> resolved together."*

**That re-point was already built, three times over, by gates I wrote after `G0.3c` and did not check
against it.** `G0.3c`'s own stated substance is *"apply → run that gate → assert RED → restore the tree →
exit 0 only if the gate went red; `--apply-all` runs every one"*. Clause by clause:

| clause of `G0.3c` | already observed against a NON-D0 unit by | mutant-certified |
|---|---|---|
| apply → run the named gate → RED ⇒ pass | `G0.3d` half 2 (a sound mutant on a scratch unit must pass) | `g03d-baseline-red-passes`, `g03d-skip-reads-vacuous` |
| an already-RED or SKIPPING gate certifies nothing | `G0.3d` half 1 | same |
| green under the mutant ⇒ VACUOUS, not counted | `G0.3j` | `g03j-a-missing-result-line-accuses-instead` |
| the verdict is attributed to the gate that went red | `G0.3j` / `G0.3j2` | `g03j2-refuse-when-there-is-nothing-to-refuse` |
| restore the tree | `G0.3e` / `G0.3e2` | four mutants |
| `--apply-all` runs every one | `G0.3d`, `G0.3i`, `G0.3j`, `G0.3m` — all drive multi-mutant units | yes |

And `G0.3d`'s header already said the operative sentence, in words I should have re-read before writing §4:

> *"`G0.3c` — the gate ON the runner — asserts only that `--apply-all gates/D0` EXITS 0, so it is satisfied
> by exactly the wrong behaviour: the more thoroughly the runner false-certifies, the greener `G0.3c` gets.
> A gate whose only oracle is 'the instrument reported success' cannot observe the instrument lying."*

So re-pointing `G0.3c` at a scratch unit would have produced a **fourth** observer of what `G0.3d`, `G0.3e`
and `G0.3j` already observe — and, by §4's own warning, would have removed the repository's **only** automated
`--apply-all` caller to do it. A strictly negative trade, proposed by me.

**What `G0.3c` uniquely is, after that subtraction: the LINK.** Not a property of the runner — a property of
this repository: *the exam is actually run over its own unit, every round, by `just gates`.* `24MUT-P12`'s
row calls the acceptance-time `--apply-all` a ritual precisely because it is a human step; `G0.3c` is the one
place it is not. That is what makes it worth keeping and it is exactly what cannot be mutated: any mutant
naming it re-enters, without bound, measured.

**Ruling, and it is DECLARED in `gates/D0/CONTRACT.md` so it is a fact and not an omission:** `G0.3c` stays
as it is, stays in the `MISSING` set, and **the `MISSING` count is not to be adjusted for it.** I am not
inventing an exemption mechanism to take it out. `24MUT-P2` already measured what happens when a
non-runnable form of evidence is allowed to satisfy the coverage invariant — `--verify-coverage` read
COVERED while `--apply-all` found no mutants at all — and an exemption is a hole-puncher aimed at the one
figure this project diffs. **A permanent, understood entry in `MISSING` costs a line of prose; an exemption
mechanism costs the meaning of the set.**

**The coupling therefore dissolves:** `24MUT-P12` did not have to wait for `G0.3c`, and `G0.3c` is not
waiting for anything.

---

## 4. The builder's `## HOLES`, each resolved or deferred with a reason

**`H-r20-1` — "the fix-shape casualties are a claim about a space; check the space, do not believe the
claim." RESOLVED, and the builder was right to ask.** I checked, and the claim as stated is true and its
implication is false. True: `g03i2-any-mutant-covers-any-gate.sh` is a whole-file `grep -cF … -ne 1` census
on the exact text of `verify_coverage:690`, eight-space indent included — I read the script, not the report.
False: that this fix must cost it. **An existence proof, not an argument:** a check that runs *before* that
line (a new guard line, or a pre-pass over `${mut_dir}/*.gate` using the `gt_names` already computed there)
leaves 690's text byte-identical, and `grep -cF` counts occurrences of a string that is still there exactly
once. So the space of implementations that rot nothing is non-empty. **Which one lands is the builder's
call; `G0.3m` observes output and dictates no code shape.** What I will hold it to at acceptance is the r19
protocol it proposed itself: `--verify-applies` tree-wide on a **committed** tree, and the `MISSING` set
diffed against the 42 recorded in §2 — with the prediction from §1b that it should not move at all.

**`H-r20-2` — "resolves to exactly one gate is satisfied at TOP-LEVEL granularity by 13 patterns whose claim
is finer." RULED, and a real residual is recorded rather than closed.** The ruling: **the GATE — a top-level
`func Test` — is the unit of certification**, because that is what `docs/03` §3 counts, what `--verify-coverage`
reports, and what a `-run` pattern's top-level segment selects. `gates/verbs-substance`'s nine mutants naming
nine subtests of one gate are therefore nine pieces of evidence for one gate: over-evidence, not
under-evidence, and `G0.3m` is correct at that granularity. **The residual the builder found is real and I am
not closing it by ruling on it.** Measured, in the file it named: `TestVerbsSubstance` does
`bootFixtureBinary(t)` and two `postSSE(t, …)` calls **before** its first `t.Run`, and both can `t.Fatal`. So
under `-run 'TestVerbsSubstance/GVSUBd_…'` a mutation that breaks the *preamble* reddens the top-level test
while the named subtest never executes — and `apply_one` reads `--- FAIL:` at top level only (`:1292`,
top-level lines by construction), so it would certify a subtest that did not run. Latent: it needs a mutant
whose blast radius reaches the boot fixture, and all nine were measured RED. **Recorded here as a candidate
row for the next out-of-loop pass, in the class `24MUT-P11` names one layer down.** Neither the finding nor
this gate reaches it, and saying so is cheaper than discovering it again.

**`H-r20-3` — the per-gate teeth marker has nowhere obvious to live (`24TRIP-P13`). DEFERRED as work, but the
placement question is ANSWERED, because the builder is right that answering it after the gate is written is
too late.** The direction I intend to gate: **the per-gate teeth accounting must be DERIVED, not DECLARED.**
A tooth is *"this tripwire's gate has a runnable recorded mutant"*, and that fact already lives in
`gates/<unit>/mutants/` where `verify_coverage` reads it. A second, hand-maintained copy of it on a `justfile`
`obs` line is a declaration that can go stale against the tree it describes — which is `24TRIP-P6`'s shape,
and `docs/04` #3 besides. So: do **not** extend the `obs` line's grammar, do not fight a parser that cannot
join `\` continuations, and do not re-shape the physical line `g10-lower-a-declared-count` is anchored to —
the finding's own control. `24TRIP-P13` is not taken this pass: it is a second gate against a second
instrument, and this pass is deliberately one gate deep (r19's lesson about a round that tried to do two
things is in `REVIEW-r19-accept.md` §7).

**`H-r20-4` — `24SRES-P1` is filed `OPEN · BUILDER lane` and is reviewer work. CONFIRMED; the builder is
right and was right to refuse it.** The row's own body ends *"Fix property (for the reviewer to gate) … Gate
the missing fourth cell"*, and a builder that writes that gate is writing its own exam. I cannot edit
`OPEN-FINDINGS.md` (Dave owns `Status` and the lane column) — but that is a rule about the *file*, not about
the work, so **I am taking it into the reviewer queue** (§7) rather than leaving it to sit under a label.
Not gated this pass, for the same one-gate-deep reason.

**`H-r20-5` — the runner classifies a gate that SKIPS for want of hardware as CI-runnable, because
classification keys on the BUILD TAG and the skip is a RUNTIME decision. ACCEPTED as a real hole; not fixed,
not gated this pass, and the builder was right not to fix it ungated.** It is the same fail-safe/fail-open
asymmetry as `24MUT-P10` and `24TRIP-P13`, one layer over. Two notes for whoever takes it. **(1)** Exposure
today is zero and the builder measured why — all three reachable gates are already in `MISSING` — so this is
a channel, not a live lie, and it must not be graded as one. **(2)** The filename
`gates/L2.3/g_l23_seal_livegate_test.go` saying `livegate` while its constraint is `//go:build darwin && cgo`
**is** mine, and I am deliberately not renaming it: a rename of a gate file is a refactor, refactors rot
mutants (`24COST-P7`, measured), and the honest fix is for the runner to classify on the runtime skip rather
than for the filename to apologise for it. A cosmetic rename would spend real mutants to make a symptom
quieter.

---

## 5. Where the builder was right

**The builder has now been right nine times, and this round it was right about the pass I did not write.**

1. **It built nothing, and that was the whole correct answer.** `24MUT-P12` and `24TRIP-P13` both land in its
   files and neither was gated. `24MUT-P6` reaching a third round because two earlier fixes to that scanner
   landed ungated is the argument, and it made it with the history rather than with a preference.
2. **`REPORT-r20` §4a is the input this gate was written against and it was correct in every particular I
   checked.** Six lines carrying eight whole-file exact-text censuses; I verified the one that matters
   (`g03i2` → `:690`) by reading the mutant, and the anchor is exactly as described, indent included. A
   report that lets the next party skip re-deriving something *and turns out to be true when spot-checked* is
   worth more than a report that is merely long.
3. **`H-r20-1` asked for its own claim to be checked rather than believed** — for the second round running.
   That is the thing that made me look for an existence proof instead of accepting an inevitability, and the
   space turned out to be non-empty.
4. **`H-r20-2` is the sharpest thing in the report.** It found a granularity one layer under the finding I
   was about to gate, declined to measure it because measuring it is a mutant pass and mutants are `gates/`,
   and named the precedent (`a _control_ arm is a gate`) that made it a real question rather than a musing.
   I measured it, and there is something there (§4).
5. **`H-r20-4` and `H-r20-5` are both refusals with the measurement attached.** Neither is "I could not"; both
   are "here is what I checked, here is why it is not mine, here is the exposure". `H-r20-5` in particular
   reports a hole in the builder's own instrument that nothing was asking about.

---

## 6. My own errors, named

1. **`REVIEW-r19-accept.md` §4's fix shape for `G0.3c` was wrong and I wrote it** (§3). It proposed building
   a fourth observer of a property `G0.3d`, `G0.3e` and `G0.3j` already observe — three gates I authored, two
   of them in the round immediately before — and it would have paid for that duplication by deleting the
   repository's only automated `--apply-all` caller. The general lesson, and it is the second time this
   family has cost me a round: **before proposing that a gate be re-pointed, read the headers of the gates
   written AFTER it. They were written to close holes in it, and one of them may already have closed this
   one.** `G0.3d`'s header said so in as many words and I had read it before.
2. **`24MUT-P12` exists because `G0.3j:53-57` — my own composition argument — was a claim about a mechanism
   that turned out to be a claim about a ritual.** *"Once the runner refuses to credit a gate it left green,
   the `.gate` pattern gets narrowed"* has a human being in the middle of it, and I wrote it into a gate
   header as though it were a link in a chain. The check I did not run is one `grep` long: *what invokes this
   route automatically?* The answer was, and still is, nothing.
3. **A smaller one, recorded because the record is worth more than the tidiness:** `gates/D0/g03_mutant_runner_test.go`
   is not gofmt-clean (godoc comment indentation only — I diffed it; no declaration moves, no gate is hidden
   by it, and `G0.3k`'s hazard is not present). I am leaving it: reformatting a frozen gate file to satisfy a
   check with zero callers (`scripts/hooks/gofmt-check.sh`) spends a real rot risk on a cosmetic.

---

## 7. The reviewer queue after this pass

`24MUT-P12` is **GATED, not closed** — it closes when the builder's fix makes arm 1 green with arms 2 and 3
still green, `MISSING` unmoved from 42 (§1b's prediction), and `G0.3m` gets its mutants at acceptance.

Next, in order: **`24TRIP-P13`** (with `H-r20-3`'s ruling above: derive the teeth, do not declare them) →
`H-r19-4`'s split-declaration arm → `H-r19-5`'s three livegate mutants (need the box) → `24RUN-P6` →
**`G0.3h`** (discharges `H-r17-1`, unshadows `G0.3e2`) → **`24SRES-P1`, now in this lane per `H-r20-4`** →
`24RUN-P7`/`-P8` → `24MUT-P13` (§1b corroborates it independently) → `H-r20-5`'s gate → the 193-mutant
prose-defeat sweep → `G0.3c`/`G0.4e` arms → `H-r15-3` → `G2.4f`'s second gate → `24MUT-P7` → `24SEC-2` →
`24COST-P8`/`24LV-P1`/`24APPEND-P1` → the 19 REPORTED-MISSING gates the builder triaged as writable today →
`24HOME-P1`/`24MUT-P8` → `24STAGE-P10`/`24GUARD-P2` → `24COST-P5`/`-P6`. Standing: `H-r12-6`.

**Nothing in the tree is waiting on a builder except `24MUT-P12`, which now has a gate.**
