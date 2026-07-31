# REPORT — r19, the builder pass on `scripts/mutants.sh` (`24MUT-P10`, `24MUT-P11`, `24MUT-P6`)

*Written at `b0c56b3d`. Evidence gathered one commit before the commit that publishes this file (`H-r17-6`),
and §6 is the re-run at the publishing commit.*

---

## 0. What this pass was

Three gates landed in `gates/D0` after my r18 commit, all three observing `scripts/mutants.sh`, which is the
builder's file:

| gate | finding | reviewer commit |
|---|---|---|
| **G0.3i** (3 arms) | `24MUT-P10` (HIGH) — coverage is REPORTED per gate and DECIDED per file | `5c923e73` |
| **G0.3j** (2 arms) | `24MUT-P11` (MED) — a mutant certifies the gates its PATTERN selects | `5c923e73` |
| **G0.3k** (2 arms) | `24MUT-P6` (LOW) — the enumeration anchors at column 0 | `69434e89` |

**Measured at `69434e89`, before a line was edited:** the three defect arms RED, the four control arms GREEN.
Identical to the reviewer's own recorded measurement.

**All seven arms are green now.** One gate elsewhere in `gates/D0` went red as a consequence, it is the
reviewer's file, and §3 is that handback.

## 1. What I built

### 1.1 `gate_tests` — the enumeration finds every gate Go can declare *(`385938e3`, `24MUT-P6`)*

The state machine was AST-grade and its anchor was grep-grade. A column-0 anchor carries an unstated second
condition — *and at column 0* — which is gofmt's property, not Go's. The anchor now admits leading blanks, in
the test and in the name extraction.

**Measured twice, because the standing `143/143 go/parser` validation is honest and blind — every file in
that corpus is gofmt'd, so the corpus cannot contain the counterexample:**

```
156/156   every gate file in the tree agrees with go/parser after the change   (the corpus is 156 now, not 143)
4/4       a probe file the corpus could never hold: tab-indented, space-indented, a tab between keyword and
          name, plus a declaration in a raw string, one in a block comment, one in a line comment, and a
          METHOD named Test*. The scan returns the four real declarations and nothing else; go/parser agrees.
372 = 372 the tree-wide enumeration is BYTE-IDENTICAL before and after — no gate in the real corpus changes
          hands, which is exactly what a gofmt'd corpus should say.
```

### 1.2 `verify_coverage` — the per-GATE rule is now the ONE rule *(`637168f7`, `24MUT-P10`)*

The id route answered *does SOME mutant in this file's id family still apply* and then went on to the next
FILE, skipping the only code that ever asks whether a mutant NAMES this gate. **The fix is a narrowing and it
adds no new rule** — it lets the rule the runner already had be the one that decides.

What survives of the id route is **prose for a `livegate` gate**: a note has no `.gate` beside it, so it can
never name a gate, and for a gate CI cannot run it is the only evidence that can exist. `id_evidence` answers
that case with a code of its own (**5**), so a caller can act on it without also acting on the answer that
certified gates no mutant had ever named — the two were one return value apart, and were the same return
value for two rounds.

**The measured delta is exactly the finding's claim, and nothing else moved:**

```
MISSING before   40   (the standing 33, + the 7 arms of the three new gates)
MISSING after    48
newly MISSING     8   TestG02b_NoSecondGateDirectory
                      TestG03c_RunnerAppliesMutantsAndAssertsRed
                      TestG04e_UnregisteredIsAbsent
                      TestG12c_HonestJobRuns
                      TestG13f_MlxLabelledGenuineServes
                      TestG13j_control_DirectBootServesSentinel
                      TestG13k_control_ServeableLoadoutReportsUp
                      TestG24f_ProvenanceStaysAccurate
lost from MISSING 0   (nothing flipped the wrong way)
rot / REFUSING    0   before and after
```

Eight, tree-wide, named in advance by `24MUT-P10` and reproduced here by the fix. Two of them are the
`_control_` arms the same review DECLARED owe mutants.

### 1.3 The second carve-out, which I did not plan and G0.3b forced *(same commit)*

With the id route narrowed and nothing else changed, **`G0.3b`'s ANTI-VACUITY half went RED**: one gate file
whose contents are a one-line comment, one recorded mutant that really applies, reported `MISSING`.

That is *a runner that flags everything* — the failure this project has shipped twice and which `G0.2a` and
`G0.3a` exist for. **A fix for a false COVER delivered as a false ACCUSATION is not a fix.** Where the
enumeration yields no gate, the per-GATE question — *which gate does this mutant name* — cannot be put at
all, and the function's own header already settles that in a one-gate-file directory "no gates found" is a
fact about the DIRECTORY. So id-prefixed evidence that still applies is accepted **there, and only there**.

It is the one place the id route still decides anything, and it is not a hole: with the fixed runner, that
same route still denies coverage on a rot (§3 measures it).

### 1.4 `apply_one` — a mutant certifies what it REDDENS *(`b0c56b3d`, `24MUT-P11`)*

`gate_rc` is the PACKAGE exit code for the whole `-run` selection and a `-run` pattern is an unanchored
regex, so one failing test plus one passing test was indistinguishable from all-failing: a gate could be
GREEN before the mutation and GREEN under it — this function's own definition of VACUOUS — and be counted as
caught, with the verdict naming the PATTERN.

**Fix shape (b), which `CONTRACT.md` requires and `G0.3j2` enforces:** the certification set is read from the
`-v` transcript `apply_one` already captures. Pattern arity is a fact about a filename; redness is the
property. Two decisions inside it are mine and are stated because they are the parts a reviewer should
attack:

- **Both sides are POSITIVE evidence** — observed PASS at baseline, observed PASS *or SKIP* under the
  mutation. A mutation that panics the gate package can leave no result line for a test that really did red,
  and inferring "left green" from a MISSING line would refuse a mutant that certified everything it claimed.
  The residual is `H-r19-3`.
- **A GREEN baseline whose transcript cannot be read back is a runner error (rc 2), not an empty
  certification set.** An empty set would answer "everything is certified" from nothing at all.

**Blast radius, measured before landing rather than assumed** — for every one of the 432 recorded `.gate`
files, how many gates in its own unit does its pattern select:

```
431   select exactly one gate
  1   selects two: gates/L1.3/mutants/g13c-refuse-all.gate   (deliberate: it reddens both, and says so)
```

and over `gates/D0`'s 49 mutants under `--apply-all`, **not one is refused by the new rule**. A pattern that
selects exactly one gate cannot be affected by this change, structurally: the baseline set has one member and
a non-zero package rc means that member failed.

## 2. Gate state

```
go test -tags gate ./gates/D0/ -run 'TestG03i|TestG03j|TestG03k'   7/7 arms PASS
go test -tags gate ./gates/D0/                                     31 arms PASS, 1 FAIL — G0.3c, see §3
sh scripts/mutants.sh --verify-applies gates/D0                    all 49 still apply, RC=0, 0 ROTTED
                                                                   (run after EVERY prose edit — 193 of 346
                                                                   mutants have a census a comment defeats)
just gates                                                         51 ok / 2 FAIL
                                                                     gates/antipattern  A03 ledger at 14 — the recorded, expected RED
                                                                     gates/D0           G0.3c — §3
just mutants                                                       48 MISSING / 0 rot / 0 REFUSING, RC=1
git status --porcelain --untracked-files=no                        empty
```

## 3. THE HANDBACK — one recorded mutant is now VACUOUS, and it is not mine to repair

**`gates/D0/mutants/g03g-first-hit-returns-covered.sh`.** Its target is the id route's first-hit return.
After `24MUT-P10` the id route's *covered* answer no longer short-circuits anything on a unit that declares
gates, so the mutation cannot change that verdict:

```
g03g-first-hit-returns-covered.sh: GREEN (gate TestG03g_ARotReachesMissingOnTheIdRoute STAYED GREEN
                                          under this mutant — the gate is VACUOUS)
```

which fails `--apply-all gates/D0` and therefore reds **G0.3c**. Every other one of the 49 is RED as before.

**This was PREDICTED IN `TODO-r19` BEFORE THE FIX WAS WRITTEN, and measured after** — it is inherent to any
correct fix of `24MUT-P10`, not a choice I made. G0.3g arm 1's unit has the rotted mutant NAMING its gate, so
the per-GATE rule catches that rot independently of anything `id_evidence` answers. The mutant's own sibling
`g03g3` says the same thing about the neighbouring arm: *"coverage there is the OR of two routes"*. Remove
one side of an OR and a mutant of that side stops changing the answer.

**THE PROPERTY IS NOT LOST — IT MOVED, AND HERE IS WHERE, MEASURED.** `id_evidence`'s
`does EVERY id-family mutant still apply` accumulation is still decisive on the zero-enumerable-gates route
(§1.3). A `G0.3b`-shaped unit — one gate file declaring no gates, in a single-gate-file directory — with TWO
id-family mutants, one applying and one rotted:

```
FIXED RUNNER              ROT in <unit>: a recorded mutant no longer applies …
                          MISSING mutants for: g98                                        RC=1

+ g03g-first-hit-returns-covered APPLIED BY HAND
                          ROT in <unit>: a recorded mutant no longer applies …
                          all gates in <unit> have a recorded mutant that still applies   RC=1
```

The contradictory adjacent lines — the ROT line and the covered line in one run, which is the shape
`24RUN-P5` was made of — come straight back. **So the re-authoring target is a `G0.3b`-shaped unit rather
than a `G0.3g`-shaped one**, and the mutant script itself needs no change at all: only the `.gate` it names
and the arm that drives it. I have not touched either. `gates/` is not mine, in its entirety.

## HOLES

### `H-r19-1` (the §3 handback) — G0.3c is RED and only the reviewer can green it

Stated separately from §3 because it is the one thing in this report that blocks a clean `just gates`. **Do
not read `just gates` 51/2 as a regression in the runner**: 48 of D0's 49 mutants are RED, the 49th is
vacuous *because the defect it reproduced is fixed*, and the arm that drove it needs re-pointing at the route
the property now lives on. Measured target in §3.

### `H-r19-2` — the zero-enumerable-gates carve-out is the last file-granular decision, and NO gate observes its rot direction

`G0.3b` observes both directions of that branch for ABSENCE (no mutant → MISSING; a mutant → covered). Its
**rot** direction — a unit with zero enumerable gates and a rotted id-family mutant must reach `MISSING` — is
live (I measured it in §3, and it is the only reason that carve-out is not a hole) but **is observed by no
gate**. It is the exact shape `24RUN-P5` cost a round on, one route over. If the reviewer wants it gated, the
arm is the §3 probe verbatim.

### `H-r19-3` — the certification set is read from POSITIVE evidence, and that leaves one residual

A gate that goes from PASS at baseline to **no result line at all** under the mutation (the gate package
panics, and go prints the panic without a top-level result for that test) is still credited, provided some
other gate in the same selection went red. I chose that deliberately — the alternative refuses a mutant that
certified everything it claimed — but it is a hole and it should be recorded as one rather than discovered.
**Reachability: it needs a multi-gate `-run` pattern, and there is exactly one in the tree**
(`g13c-refuse-all`, livegate, deferred in CI). If the reviewer prefers the strict reading, the change is one
condition and the anti-vacuity arm has to be a mutant that panics the package.

### `H-r19-4` — the enumeration still cannot see a declaration split across lines

`func` on one line and the name on the next is legal Go, and the scan returns nothing for it. **Measured with
the oracle G0.3k requires — the COMPILER, not my reading and not a second parser:**

```
go test -tags gate -list '.*' ./gates/alpha/     TestSplitAcrossLines   <- it is -run-targetable
                                                 TestNormal
the scanner                                      TestNormal             <- one of the two
go/parser                                        both
```

Same class as `24MUT-P6` and the same reachability argument (not gofmt-stable, nothing in the loop enforces
gofmt — `scripts/hooks/gofmt-check.sh` still has zero callers). **I did not fix it**, for the reason
`24MUT-P6`'s own ruling gives: a third ungated fix to this scanner is the finding repeated rather than
closed. It needs a gate first, and the arm above is that gate, ready to be written against a two-gate-file
scratch unit exactly as `G0.3k`'s is.

### `H-r19-5` — three of the eight newly-MISSING gates are `livegate`, so their mutants cannot be certified in CI

`TestG13f_MlxLabelledGenuineServes`, `TestG13j_control_DirectBootServesSentinel`,
`TestG13k_control_ServeableLoadoutReportsUp` are in `gates/L1.3`'s livegate file. A mutant written for them
APPLIES in CI and DEFERS its verdict (`24RUN-P2`), so certifying them means `--apply-live` on the box. That
is not an objection to flagging them — they genuinely have no mutant naming them — but the reviewer should
know the closure route before starting, because the deterministic route will report `DEFERRED` and not `RED`.

### `H-r19-6` — `id_evidence` now has almost nothing left to decide, and collapsing it is a REFACTOR

Its only decisive answers are now rc 5 (prose/livegate) and rc 0 on the zero-enumerable-gates route. The
function could be reduced to those two questions. **I did not do it**, and the reason is recorded rather than
implied: a refactor that moves a gated function ROTS its mutants (`builder-r14`, measured; a
behaviour-preserving rename rotted 2 of 10 STORE mutants), and three recorded mutants anchor inside that
function and its caller. It is a reviewer-first change, after `H-r19-1` is closed.

### `H-r19-7` — I could not find a fix for `24MUT-P10` that keeps `g03g-first-hit-returns-covered` live, and I want that argument checked

The argument is in §3 and it is a claim about a space of fixes, which is the kind of claim this loop has been
wrong about before. What I measured is that the mutation changes no verdict on a unit that declares gates,
*for the specific reason* that the per-GATE rule sees the same rot independently. If the reviewer sees a fix
shape where the id route still contributes to a gate-granular decision, that is a better fix than mine and I
would rather be handed it than have the mutant retired.

## 4. `GATES.md` / `CONTRACT.md` — nothing I think is wrong

Both new contract rows describe what I built, and `G0.3j`'s row chooses between the finding's two fix shapes
in a way the arms then enforce, which is the shape a contract row should have. One observation, not an
objection: **`G0.3i`'s row says `verify_coverage` "decides coverage at the granularity it REPORTS it at" —
and after this pass there is exactly one route where those two granularities still differ** (§1.3,
`H-r19-2`), because on that route there is no gate name to report. The row is not wrong; the exception is
worth a sentence in whatever row lands at acceptance, so the next reader does not read the headline as
universal the way `REVIEW-r17-accept.md` §0's "gates/D0 is DONE" was read.

## 5. Commands run, in order

```
go test -tags gate ./gates/D0/ -run 'TestG03i|TestG03j|TestG03k' -count=1 -v    (the starting measurement)
just mutants                                                                    (baseline: 40 MISSING, 0 rot)
sh scripts/mutants.sh --verify-applies gates/D0                                 (baseline: 49/49)
<the enumeration + arity censuses, kept as files>
<edit gate_tests>          go test … -run TestG03k                              2/2 PASS
<edit verify_coverage>     go test … -run 'TestG03i|TestG03f|TestG03g|TestG03b|TestG03k'
<edit apply_one>           go test … -run TestG03j                              2/2 PASS
go test -tags gate ./gates/D0/ -count=1
sh scripts/mutants.sh --verify-applies gates/D0                                 (after every prose edit)
just gates
just mutants
<the §3 probe, hand-applied and restored from a copy taken first>
```
