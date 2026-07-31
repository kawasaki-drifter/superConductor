# REVIEW — r19 ACCEPTANCE (`24MUT-P10` / `24MUT-P11` / `24MUT-P6`), and the handback

*Written at `c749156c`+. Evidence gathered one commit before the commit that publishes this file
(`H-r17-6`); the numbers in §8 are the re-run at the publishing commit.*

---

## 0. What this pass was

The builder's r19 landed three fixes in `scripts/mutants.sh` for three gates I authored at the pass-53
review, and handed back one recorded mutant it could not repair because it lives under `gates/`. This is
the acceptance: **the mutant pass for the seven arms**, the handback closed, and two of the eight gates
`24MUT-P10`'s own fix newly exposed.

**`gates/D0` is DONE on the only definition this project accepts** — every recorded mutant applied and made
its gate RED, mechanically, at the publishing commit:

```
sh scripts/mutants.sh --apply-all gates/D0
  58 mutants, 58 RED, each GREEN before its mutation
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).   RC=0
```

**That sentence has been written here before and was false** (`REVIEW-r17-accept.md` §0 declared
*"gates/D0 is DONE … the first round in which the unit that owns the exam is fully covered by the exam"*,
and three gates in this directory were certified by nothing). §5 and §6 are the two of those three that
this pass closed; §4 is the third, and it is **NOT** closed — it is measured UNCERTIFIABLE IN PLACE, and
the sentence above is true of `--apply-all` and is not a claim that every gate in D0 has a mutant. Nine
gates left the `MISSING` set this pass and thirty-nine remain.

---

## 1. `H-r19-1` — the handback. The fix landed, the mutant went vacuous, and the property moved

The builder predicted this in `TODO-r19` **before writing the fix** and measured it after. I reproduced it
independently at `fcacfac2`, before touching anything:

```
sh scripts/mutants.sh --apply gates/D0/mutants/g03g-first-hit-returns-covered.sh
  g03g-first-hit-returns-covered.sh: GREEN (gate TestG03g_ARotReachesMissingOnTheIdRoute STAYED GREEN
                                            under this mutant — the gate is VACUOUS)
```

**`24MUT-P10`'s fix took the id route out of the coverage decision on every unit that DECLARES a gate.**
G0.3g arm 1's fixture was an id-carrying gate file declaring one gate, so after the fix it is judged by the
per-GATE loop — which is arm 2's subject. Arm 1 had stopped observing the route its name claimed, and the
mutant of `id_evidence`'s first-hit return could no longer change any verdict on it.

**I accept the builder's `H-r19-7` argument that no fix preserves that mutant in place, and I did not find a
counterexample.** The reason is structural rather than a property of the builder's particular fix: the
per-GATE rule sees the same rot independently, so on a gate-declaring unit the id route's answer is
redundant *whatever* it says. A fix that kept the id route contributing to a gate-granular decision would
have to make it answer a question it cannot put — *which gate does this mutant name* — at FILE granularity.
That is `F-r13-1`, and re-introducing it to keep a mutant alive is the tail wagging the dog.

### What I did, and it is a FROZEN GATE CHANGED — recorded here as the protocol requires

**Arm 1 was re-pointed, not deleted, and the mutant script was not edited at all.** Only the arm and the
`.gate` beside it moved, which is exactly the target the builder's §3 named and measured.

`gates/D0/g03g_a_rot_reaches_missing_test.go`:

| | before | after |
|---|---|---|
| arm 1 | `TestG03g_ARotReachesMissingOnTheIdRoute` — id-carrying file, one gate, two mutants, one rotted | `TestG03g_ARotReachesMissingWhereNoGateCanBeNamed` — ONE gate file declaring NO gate, two id-family mutants, one rotted |
| `.gate` | `TestG03g_ARotReachesMissingOnTheIdRoute` | `TestG03g_ARotReachesMissingWhereNoGateCanBeNamed` |
| `.sh` | unchanged | unchanged (header notes the re-point) |

Nothing is lost. The per-GATE rot property arm 1 used to duplicate is still observed by arm 2 (bare `g`,
the route 21 of 33 gate directories take) and is still certified by
`g03g2-break-on-the-first-applying-mutant`. **Measured, at the publishing commit:**

```
sh scripts/mutants.sh --apply gates/D0/mutants/g03g-first-hit-returns-covered.sh
  g03g-first-hit-returns-covered.sh: RED  (gate TestG03g_ARotReachesMissingWhereNoGateCanBeNamed
                                           caught it, -tags 'gate'; GREEN before the mutation)
```

### The re-point also closes `H-r19-2`, and that is why this shape was chosen over any other

`H-r19-2`: the zero-enumerable-gates carve-out — the last route on which `id_evidence`'s answer still
decides coverage — had its **rot** direction observed by no gate. `G0.3b` observes both ABSENCE directions
of that branch and neither of its halves contains a rot. That is `24RUN-P5`'s shape, one route over, and
the builder was right to record it rather than let it be discovered.

The new arm 1 IS that observation, and it carries **both halves in order**, because the builder's own r19
experience is the argument for it: the first draft of the `24MUT-P10` fix reddened `G0.3b`'s anti-vacuity
half, and *a fix for a false COVER delivered as a false ACCUSATION is not a fix*.

```
half 1 (control)  two id-family mutants, both applying   -> covered, RC=0, no MISSING line
half 2 (defect)   the second mutant rots, nothing else   -> `MISSING mutants for: g98`
```

**The half-2 assertion is the WHOLE emitted line, not the word `MISSING` and not the bare id.** The ROT line
from the sweep names the rotted script, whose filename contains `g98`, so either weaker assertion would pass
off the sweep alone while the coverage verdict stayed covered — which is precisely the defect. This is the
`24RUN-P5` lesson applied to the gate that observes `24RUN-P5`.

---

## 2. THE MUTANT PASS — the seven arms of `G0.3i` / `G0.3j` / `G0.3k`

Written against the now-existing implementation, `--apply`'d one at a time, each with the tree checked clean
afterwards. **Every one names exactly one gate, and every `.gate` pattern is the full gate name** — the
narrowing `24MUT-P11` asks for, applied to my own new mutants rather than only to other people's.

| mutant | gate | what it deletes | why it is a bug someone could ship |
|---|---|---|---|
| `g03i-the-id-route-decides-again` | `G0.3i` | the id route's rc-0 answer decides coverage again (`-eq 5` → `-eq 5 \|\| -eq 0`) | the pre-fix behaviour in one condition; reads as a widening for safety — the id family *did* find applying evidence |
| `g03i2-any-mutant-covers-any-gate` | `G0.3i2` | the per-GATE rule's pattern match | the narrowing delivered by loosening the OTHER side; the match reads as a leftover filter inside a loop already scoped to the unit |
| `g03i3-a-covered-gate-is-flagged` | `G0.3i3` | the `hit` predicate is inverted | an inverted comparison in a two-variable predicate — `24MUT-P9` was exactly that, one line away |
| `g03j-a-missing-result-line-accuses-instead` | `G0.3j` | the POST-side membership test is inverted (`\|\|` → `&&`) | one character; it turns "certify from what was observed" into "certify from what was not", the residual `H-r19-3` names |
| `g03j2-refuse-when-there-is-nothing-to-refuse` | `G0.3j2` | `-n` → `-z` on the uncertified set | the exam stops certifying anything and reports the refusal as a finding about the gates |
| `g03k-anchor-back-to-column-zero` | `G0.3k` | the blank-tolerant anchor | the bug that WAS shipped, twice, and the 156/156 `go/parser` validation cannot see it in either direction |
| `g03k2-the-name-keeps-the-signature` | `G0.3k2` | the identifier trim in `gate_tests` | with the anchor newly allowing blanks the trim looks redundant; deleting it turns gate names into garbage and a covered unit into MISSING |

**Verbatim:**

```
g03i-the-id-route-decides-again.sh:            RED  (gate TestG03i_AGateNamedByNoMutantReachesMissingOnTheIdRoute caught it, -tags 'gate'; GREEN before the mutation)
g03i2-any-mutant-covers-any-gate.sh:           RED  (gate TestG03i2_AGateNamedByNoMutantReachesMissingOnThePerGateRoute caught it, -tags 'gate'; GREEN before the mutation)
g03i3-a-covered-gate-is-flagged.sh:            RED  (gate TestG03i3_AGateNamedByItsOwnMutantStillReadsCovered caught it, -tags 'gate'; GREEN before the mutation)
g03j-a-missing-result-line-accuses-instead.sh: RED  (gate TestG03j_AMutantDoesNotCertifyAGateItLeftGreen caught it, -tags 'gate'; GREEN before the mutation)
g03j2-refuse-when-there-is-nothing-to-refuse.sh: RED (gate TestG03j2_AMutantThatReddensEveryGateItSelectsStillPasses caught it, -tags 'gate'; GREEN before the mutation)
g03k-anchor-back-to-column-zero.sh:            RED  (gate TestG03k_AnIndentedGateIsStillEnumerated caught it, -tags 'gate'; GREEN before the mutation)
g03k2-the-name-keeps-the-signature.sh:         RED  (gate TestG03k2_AnIndentedGateWithAMutantStillReadsCovered caught it, -tags 'gate'; GREEN before the mutation)
```

**Three of the seven redden a second arm as well, and each says so in its own header rather than leaving it
to be discovered** (`g03i2` also reds `G0.3i`; `g03j2` also reds `G0.3j`; `g04e` in §6 also reds `G0.4f`).
That is the correct direction under `24MUT-P11` — a mutant certifies the gates it REDDENS, and naming a
subset under-claims — and it is stated because the arms share a fixture by design, so the reader should not
have to re-derive why the RED attributes where it does. **It is also the exact structure `24MUT-P12` is
about, one layer down**: see §7.

**Attribution was designed in, not hoped for.** `g03i` reddens arm 1 only *because* arm 2's unit is bare-`g`
and never calls `id_evidence`; `g03j` reddens arm 1 only *because* in arm 2 both gates are in `post_red` and
the loop's first line skips them before the mutated line is reached; `g03k` reddens arm 1 only *because* in
arm 2 the indented gate is equally invisible so nothing is flagged. Each of those is written into the
mutant. A RED is not a right-reason RED.

**Mechanics.** Every one of the seven guards its own anchor with an exact `grep -cF` census, applies with
`perl -0pi` through environment variables rather than an inline regex (so the anchor text is not
re-interpreted and a `${…}` in the replacement cannot be eaten by Perl), and then asserts BOTH that the
original text is gone AND that the replacement is present. Explicit `if/then` throughout.

---

## 3. `G0.2b` — the mutant the r17 restore fix made writable, and the first thing to exercise that path

`24MUT-P10` reported `TestG02b_NoSecondGateDirectory` as having no mutant. It had none because it was
recorded **UNCERTIFIABLE**, and `scripts/mutants.sh`'s own `restore_tree` header says so by name: a mutant
that CREATES a path must `git add` it, a created path does not exist at base, and
`git checkout <base> -- <paths>` validates the whole pathspec first and **aborts as a unit** — so one
created path left every other file in the dirty set unrestored and `restore_tree` returned 0 over it.

**`24RUN-P4`'s fix (per-path checkout, created paths deleted and unstaged, plus the `rmdir` walk that names
this gate explicitly) is what makes it writable, and this mutant is the first thing that exercises that path
end to end.** The mutation is the historical defect verbatim — `gate/` (singular), holding a gate the build
loop authored for itself, which defeated G0.2a's first version in eleven minutes.

```
  restore_tree: removed gate/g_builder_authored_test.go — created by this mutation, absent at f74d2948.
  g02b-a-second-gate-directory.sh: RED  (gate TestG02b_NoSecondGateDirectory caught it, -tags 'gate';
                                         GREEN before the mutation)
git status --porcelain --untracked-files=no   (empty)
ls -d gate                                    absent — the rmdir walk ran
```

The mutant asserts against CODE and not against the gate's prose: G0.2b tests `e.IsDir()`, so the script
verifies the created path is a **directory** (a file named `gate` would leave the gate green), and verifies
the path is in `git diff HEAD` (an untracked path would read as a NO-OP, which certifies nothing).

---

## 4. `G0.3c` — MEASURED UNCERTIFIABLE IN PLACE. Its oracle is the runner over its own unit

`24MUT-P10` also newly reported `TestG03c_RunnerAppliesMutantsAndAssertsRed` as MISSING, and
`CONTRACT.md:123` credits that gate with catching two of my own restore bugs. **It cannot be given a mutant
as it stands, and I measured that rather than reasoning it.**

G0.3c's body runs `sh scripts/mutants.sh --apply-all gates/D0`. `apply_one` establishes a **GREEN baseline
by running the gate before mutating**. So for any mutant whose `.gate` names G0.3c:

```
level 0  --apply-all gates/D0  reaches the g03c mutant
         -> baseline: go test -run TestG03c
level 1     -> --apply-all gates/D0  reaches the g03c mutant
                -> baseline: go test -run TestG03c
level 2        -> --apply-all gates/D0 …
```

**MEASURED**, with a throwaway probe mutant (never committed) whose `.gate` named G0.3c, sampling the
process table while `go test -tags gate ./gates/D0/ -run TestG03c_` ran:

```
t= 20s   apply-all procs=3   go-test procs=2
t= 60s   apply-all procs=2   go-test procs=2
t=140s   apply-all procs=4   go-test procs=3
t=160s   apply-all procs=4   go-test procs=4
t=250s   apply-all procs=5   go-test procs=3
$ pgrep -fl 'mutants.sh --apply-all gates/D0'
  46010 sh …/scripts/mutants.sh --apply-all gates/D0
  60176 sh …/scripts/mutants.sh --apply-all gates/D0
  60188 sh …/scripts/mutants.sh --apply-all gates/D0
  72405 sh …/scripts/mutants.sh --apply-all gates/D0
  72406 sh …/scripts/mutants.sh --apply-all gates/D0
```

Five concurrent `--apply-all` runs **against the same working tree**, still climbing when I killed it. The
kill left `justfile` mutated by whichever inner level was mid-apply, which I restored — that is the second
half of the finding: **the nesting is not merely slow, the inner levels' `restore_tree` computes its base
from HEAD and so reverts the OUTER level's uncommitted mutation**, which makes every verdict after it
uninterpretable. This is the class `REVIEW-F-r13-1-24CITE-P2.md` recorded ("a gate whose oracle is the
runner over its OWN unit re-enters without bound"), now with a number on it.

**I did not ship a mutant for it, and I did not weaken the gate to make one possible.** It stays in the
`MISSING` set, honestly, which is the state that gets it looked at again.

**FIX SHAPE for whoever takes it (property, not code):** *G0.3c's oracle must be a unit that is not the unit
G0.3c lives in.* The gate's substance is "the runner has an apply mode that applies, runs the named gate,
asserts RED, and restores" — that is observable against a synthetic scratch unit exactly as `G0.3i`/`G0.3j`/
`G0.3k` already do (the `g03iScratch` harness is the shape), and a synthetic-unit G0.3c is mutable without
re-entry. **What must NOT be lost with the move:** the current gate is also the thing that makes
`just gates` fail when a D0 mutant goes vacuous. `24MUT-P12` calls that link a ritual rather than a
mechanism, and moving G0.3c's subject removes the one automated caller of `--apply-all` in the repo — so
the two must be resolved together, not one at a time. Queued, not done.

---

## 5. `G0.4e` — half 1 asserts a property of a Go map, not of the implementation

The third of the three D0 gates `24MUT-P10` exposed. Writing its mutant is what found the defect in my own
gate.

```go
if _, present := r.Status()["ghost"]; present { … }
```

`Status()` keys its result from exactly two sources — `r.caps` (registered this process) and `r.exercised`
(the **same-build** ledger). `"ghost"` is a string the production code has never been given by any route, so
**no mutation of this package can put that key in the map.** The assertion is true of any correct Go map
return and is not a statement about `core/capability` at all.

That is my own recorded failure mode, third instance: an import check over a stringly-typed dependency that
went green over a regression, a regex that checked constructors existed rather than were registered, and now
an absence assertion whose subject the code under test never touches.

**Half 1 is kept** — it is cheap, true, and documents the intent — **and a second half was added**, which is
a frozen gate changed and is recorded here for that reason. The added half observes the same property
against the one input from which this implementation *can* over-report a name: a ledger written under a
**foreign build identity**. `load()` honours a ledger only when `lf.Build == r.build`; delete that
comparison and a foreign build's exercised list lands in `r.exercised`, which `Status()` unions into its key
set. The name was never registered here and never exercised by this build, so it must be **absent** — not
`never-fired`, which is a claim about a capability that exists.

Both directions, in the arm: `ghost` must be absent, **and** `alpha` (registered in this process) must be
present, or the first assertion is satisfied by a `Status()` that returns nothing at all. And the same-build
round-trip is asserted first, or the forgery proves nothing — `G0.4f`'s own precaution, reused because it is
right.

```
g04e-a-foreign-ledger-is-inherited.sh: RED  (gate TestG04e_UnregisteredIsAbsent caught it, -tags 'gate';
                                             GREEN before the mutation)
```

The mutant also compiles the mutated package before reporting success (`go build ./core/capability/`): a
gate that is red because the package does not build is red for the wrong reason and certifies nothing.

---

## 6. The builder's `## HOLES`, each resolved or deferred with a reason

| hole | disposition |
|---|---|
| **`H-r19-1`** — G0.3c red, only the reviewer can green it | **CLOSED.** §1. Re-pointed, measured RED, `just gates` back to one expected FAIL. |
| **`H-r19-2`** — the zero-enumerable-gates carve-out's ROT direction is observed by no gate | **CLOSED**, by the same arm. §1. The builder's §3 probe is now an executable gate arm with a control half. |
| **`H-r19-3`** — the certification set is read from POSITIVE evidence; a gate that PASSes at baseline and produces no result line under the mutation is still credited | **DEFERRED, and now gated in the direction that matters.** I agree with the builder's choice: the alternative refuses a mutant that certified everything it claimed. `g03j-a-missing-result-line-accuses-instead` is the mutant of the inverted reading, so the choice is now protected against being silently flipped. The residual — a panicking gate package credited off a sibling's RED — is reachable only through a multi-gate `-run` pattern, of which there is exactly one in the tree and it is `livegate`. **If `24MUT-P12`'s fix narrows that pattern, this hole closes by construction and should be re-checked then, not before.** |
| **`H-r19-4`** — the enumeration still cannot see a declaration split across lines | **DEFERRED, and the builder was RIGHT TO REFUSE IT.** Its reasoning is `24MUT-P6`'s own ruling applied to itself: a third ungated fix to this scanner is the finding repeated rather than closed. The arm it supplied (`go test -list` names the split declaration, the scanner does not) is the gate, and it belongs with `G0.3k`'s harness — `g03kScratch` already builds a two-gate-file unit and needs one more variant. Queued. |
| **`H-r19-5`** — three of the eight newly-MISSING gates are `livegate`, so `--apply-all` will report DEFERRED not RED | **ACCEPTED AS STATED, not actioned.** `TestG13f`, `TestG13j_control`, `TestG13k_control` remain in the MISSING set. The builder is right that they genuinely have no mutant naming them and right that the closure route is `--apply-live` on the box. Recording the route before the work starts is exactly the kind of note that saves a pass; this one saved me from starting. |
| **`H-r19-6`** — `id_evidence` could be collapsed to two questions, but a refactor ROTS its mutants | **DEFERRED, and the builder's reason is correct and is measured elsewhere** (`builder-r14`: a behaviour-preserving rename rotted 2 of 10 STORE mutants). It is now a reviewer-first change and the re-point in §1 has moved which mutants anchor there, so whoever takes it should re-read `g03g-first-hit-returns-covered` first. Not this pass. |
| **`H-r19-7`** — "I could not find a fix that keeps `g03g-first-hit-returns-covered` live, and I want that argument checked" | **CHECKED, and the argument HOLDS.** §1. I looked for a fix shape where the id route still contributes to a gate-granular decision and did not find one that is not `F-r13-1` re-introduced. Asking for it to be checked rather than asserting it was the right move; this is the third time the builder has flagged its own reasoning as a claim about a space rather than a measurement. |

---

## 7. Where the builder was right, and where this pass leaves `24MUT-P12`

**The builder has now been right eight times, and twice in this round about my own files.**

1. **`H-r19-1`/`H-r19-7`** — it predicted the vacuity in the PLAN, measured it after, refused to repair a
   `gates/` file, and asked for its own space-of-fixes argument to be checked. Every one of those four is
   the behaviour this loop needs and only one of them is comfortable.
2. **`H-r19-2`** — it recorded, unprompted, that its own carve-out had an unobserved direction, and supplied
   the probe. That probe is now a gate. A builder that reports the hole it just created is worth more than
   one that does not create it.
3. **`H-r19-4`** — it refused to make a third ungated fix to a scanner it could see was still wrong, and
   said so with the compiler's output rather than its reading. **This is the second round running in which
   the builder has correctly refused work I would have accepted.**
4. **§4 of its report** — it observed that `G0.3i`'s CONTRACT row now has exactly one exception and asked
   for a sentence about it at acceptance "so the next reader does not read the headline as universal the way
   `REVIEW-r17-accept.md` §0's *gates/D0 is DONE* was read". That was aimed at me and it landed; §0 of this
   file is written the way it is because of it.

**`24MUT-P12` and `24TRIP-P13` (prover pass 54) are NOT addressed in this pass**, and the reason is
scheduling, not disagreement: `H-r19-1` blocked a clean `just gates` and the seven arms were the acceptance
itself. Two things this pass measured are inputs to them and should not be re-derived:

- **`24MUT-P12`'s reach shrank by seven this pass, in the right direction and for the wrong reason.** All
  seven new `.gate` files hold a full gate name, so none of them is a new instance — but I wrote them that
  way by hand, and *nothing checks it*. The finding's own fix shape (`verify_coverage` requires a `.gate` to
  resolve to exactly one gate, with an explicit declared opt-out) is still the answer; the anti-vacuity arm
  it names is `G0.3j`'s existing two-gate scratch unit driven through `--verify-coverage` instead of
  `--apply-all`, and `g03iScratch`/`g03jScratch` already build it.
- **§4 is a second, independent reason `24MUT-P12`'s composition argument does not close.** The row shows
  the link is a ritual because no `just` target runs `--apply-all`. §4 shows that the one gate which *would*
  make it a mechanism cannot be certified while it is its own oracle. Whoever takes `24MUT-P12` should take
  §4's fix shape with it.

---

## 8. My own errors, named

1. **`G0.4e` is mine and half of it was uncertifiable by construction** (§5) — an assertion about a name the
   production code has never heard of, in the same family as two earlier reviewer failures I have already
   recorded. It survived four acceptances because nothing asked for its mutant until `24MUT-P10`'s fix did.
   **The general lesson, and it is cheaper than the finding: a gate whose subject the production code cannot
   produce is a gate no mutant can redden — ask, of every assertion, by what route the code under test could
   ever make it false.**
2. **`REVIEW-r17-accept.md` §0's "gates/D0 is DONE" was mine and was false for three gates.** Two of the
   three are closed here (§3, §5); the third (§4) is measured impossible in place and is left honestly in
   the MISSING set. I have written §0 of this file to be checkable rather than quotable.
3. **I ran the G0.3c re-entry probe against the live tree** rather than a throwaway clone, and killing it
   left `justfile` mutated. I restored it and verified the tree, but the clone was the right call and the
   project's own gotcha list says so.

---

## 9. Numbers, and the commands that produced them

At the publishing commit, tree clean (`git status --porcelain --untracked-files=no` empty before and after
every run):

```
go test -tags gate ./gates/D0/ -count=1                 ok   192.708s   (all arms)
sh scripts/mutants.sh --apply-all gates/D0              58 mutants, 58 RED, RC=0
                                                        MUTANT PASS: every recorded mutant made its gate RED
just gates                                              52 ok / 1 FAIL
                                                          gates/antipattern  A03 ledger at 14 — the recorded,
                                                          expected RED. No other package fails.
just mutants                                            39 MISSING / 0 rot / 0 REFUSING, RC=1
```

**COVERAGE DELTA — the figure this project says to diff, never the exit code:**

```
MISSING before (fcacfac2)   48
MISSING after               39
newly COVERED                9   TestG02b_NoSecondGateDirectory                                   §3
                                 TestG04e_UnregisteredIsAbsent                                    §5
                                 TestG03i_AGateNamedByNoMutantReachesMissingOnTheIdRoute          §2
                                 TestG03i2_AGateNamedByNoMutantReachesMissingOnThePerGateRoute    §2
                                 TestG03i3_AGateNamedByItsOwnMutantStillReadsCovered              §2
                                 TestG03j_AMutantDoesNotCertifyAGateItLeftGreen                   §2
                                 TestG03j2_AMutantThatReddensEveryGateItSelectsStillPasses        §2
                                 TestG03k_AnIndentedGateIsStillEnumerated                         §2
                                 TestG03k2_AnIndentedGateWithAMutantStillReadsCovered             §2
lost from MISSING            0   (nothing flipped the wrong way)
rot / REFUSING               0   before and after
```

`TestG03g_ARotReachesMissingOnTheIdRoute` left the enumeration and
`TestG03g_ARotReachesMissingWhereNoGateCanBeNamed` entered it, both covered, so the re-point contributes
nothing to the delta — which is the point of re-pointing rather than retiring.

`just gates` went from **51 ok / 2 FAIL** to **52 ok / 1 FAIL**; the gate that stopped failing is `G0.3c`
and the remaining FAIL is the A03 ledger, whose count is unchanged at **14**.

**Still open, in the order the queue takes them:** `24MUT-P12` / `24TRIP-P13` (§7) · `H-r19-4`'s
split-declaration arm · `H-r19-5`'s three `livegate` mutants, which need `--apply-live` on the box ·
`24RUN-P6` · `G0.3h` (discharges `H-r17-1`, unshadows `G0.3e2`) · §4's G0.3c re-shape, which must move with
`24MUT-P12` · and the **30 reported-MISSING gates nobody has triaged**, which is now 27.

---

## 10. Files this pass touched

```
gates/D0/g03g_a_rot_reaches_missing_test.go            arm 1 re-pointed (frozen-gate change, §1)
gates/D0/g04_status_test.go                            G0.4e half 2 added (frozen-gate change, §5)
gates/D0/mutants/g03g-first-hit-returns-covered.gate   re-pointed
gates/D0/mutants/g03g-first-hit-returns-covered.sh     header note only; the mutation is unchanged
gates/D0/mutants/g02b-a-second-gate-directory.{sh,gate}            new
gates/D0/mutants/g03i-the-id-route-decides-again.{sh,gate}         new
gates/D0/mutants/g03i2-any-mutant-covers-any-gate.{sh,gate}        new
gates/D0/mutants/g03i3-a-covered-gate-is-flagged.{sh,gate}         new
gates/D0/mutants/g03j-a-missing-result-line-accuses-instead.{sh,gate}      new
gates/D0/mutants/g03j2-refuse-when-there-is-nothing-to-refuse.{sh,gate}    new
gates/D0/mutants/g03k-anchor-back-to-column-zero.{sh,gate}         new
gates/D0/mutants/g03k2-the-name-keeps-the-signature.{sh,gate}      new
gates/D0/mutants/g04e-a-foreign-ledger-is-inherited.{sh,gate}      new
```

No product code was written. `scripts/mutants.sh` and `core/capability/capability.go` were read and were
mutated only by mutants, which restore.
