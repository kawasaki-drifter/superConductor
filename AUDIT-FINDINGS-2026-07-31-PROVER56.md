# PROVER PASS 56 — `a14d9f19`, 2026-07-31

**Base of the previous pass:** `0fd08013` (prover 55). **HEAD audited:** `a14d9f19`.

**The delta since my last base, measured, not assumed:** `git diff --stat 0fd08013 HEAD` — ten files, of which
exactly two are executable: `gates/D0/g03m_coverage_names_the_gate_test.go` (new, 291 lines) and
`scripts/mutants.sh` (+178). The rest is documentation. `git diff 111fcac7 HEAD -- '*.go' ':(exclude)gates/*'`
is **EMPTY over 57 commits** — production Go is byte-identical, again. So this pass is an instrument pass: the
subject is the `24MUT-P12` fix and the gate that authorised it.

All work in a disposable clone `/tmp/pv56` checked out at the committed HEAD, plus scratch harnesses under
`/tmp/pv56probe`. Nothing in the live tree was touched except this file and the two rows in `OPEN-FINDINGS.md`.

---

## §1 — `24MUT-P14` (MED). THE PRE-PASS AND THE LINE IT GUARDS DECOMPOSE A `-run` PATTERN DIFFERENTLY, AND THE LINE THAT DECIDES IS THE ONE THAT DISAGREES WITH `go test`.

### Where

- `scripts/mutants.sh:868` — `printf '%s\n' "${t}" | grep -Eq "${p%%/*}"`, the per-GATE selection. **This is
  the line that decides coverage**, and it is byte-identical to what `24MUT-P12` led with; the round
  deliberately guarded *beside* it rather than rewriting it (`:615-626`, and the rule is right — rewriting it
  rots `g03i2`).
- `scripts/mutants.sh:433` `top_alternatives` / `:494` `alternatives_resolve_to_one` — the new pre-pass
  predicate, and `:636-665` the block that applies it.
- `gates/D0/g03m_coverage_names_the_gate_test.go` — arm 2 (`Top/subtest` and `Test…$` forms stay covered) and
  arm 3 (a declared alternation covers every gate it names). **Both green. Their intersection is the defect.**

### The property claimed

The gate's title: *"the coverage route credits the gates a mutant NAMES, not the gates its pattern happens to
select"*. And the pre-pass's own header, on the hazard it took care over (`:481-484`):

> `grep -E`, NOT awk's regex engine, and that is deliberate: the selection at the bottom of `verify_coverage`
> is `grep -Eq`, and a pre-pass that decides what a pattern matches with a DIFFERENT engine than the line it
> guards can disagree with it. **One engine, one answer.**

The engine was unified. **The DECOMPOSITION was not**, and that is the same class of disagreement one level up.

- The **pre-pass** splits the pattern's top-level `|` first, then takes each alternative's first `/`-segment
  (`top_alternatives` → `${ar_a%%/*}`).
- The **selection** takes the first `/`-segment of the **whole pattern** (`${p%%/*}`), which discards every
  alternative written after the first `/`, and discards the subtest constraint without asking what it did.

### The effect measured

Harness: G0.3m's own `g03mScratch` rebuilt by hand in `/tmp/pv56probe` (two gates in one id-less
`g_pair_test.go`, subjects outside the gate dir, real git repo, a copy of the runner under test). **Both of the
gate's control arms were reproduced GREEN first** — arm 2 `RC=0`, arm 3 `RC=0` — so the harness is the gate's,
not mine. Every scratch tree verified clean (`git status --porcelain` empty) after every run.

#### Arm A — UNDER-CREDIT. A false accusation against a gate whose mutant certifies it.

`.gate` = `TestG95_ReddenedByTheMutant/whole|TestG95_LeftGreenByTheMutant`; ONE mutant, reddening BOTH subjects.
This is arm 3's shape (a declared alternation) written on arm 2's gates (the `Top/subtest` form).

```
--verify-coverage gates/alpha   MISSING mutants for: TestG95_LeftGreenByTheMutant          RC=1
--apply .../g95-both.sh         RED (gate TestG95_ReddenedByTheMutant/whole|TestG95_Left…  RC=0
                                     caught it, -tags 'gate'; GREEN before the mutation)
```

**The oracle — `go test` itself, mutation applied by hand:**

```
go test -tags gate -run 'TestG95_ReddenedByTheMutant/whole|TestG95_LeftGreenByTheMutant'
  --- FAIL: TestG95_ReddenedByTheMutant
  --- FAIL: TestG95_LeftGreenByTheMutant        <- both gates genuinely redden
```

**AND THE VERDICT IS DECIDED BY WORD ORDER.** Swap the two alternatives, change nothing else:

```
.gate = TestG95_LeftGreenByTheMutant|TestG95_ReddenedByTheMutant/whole
--verify-coverage   all gates in gates/alpha have a recorded mutant that still applies   RC=0
```

Same declaration, same mutant, same two gates, **opposite verdicts, selected by which alternative is written
first.**

#### Arm B — OVER-CREDIT. `24MUT-P12`'s own defect, still open, and it needs no alternation at all.

`.gate` = `TestG95_ReddenedByTheMutant/renamed` — a subtest name that does not exist (the shape a subtest
rename leaves behind). A second, well-formed mutant covers the other gate.

```
--verify-coverage gates/alpha   all gates in gates/alpha have a recorded mutant that still applies   RC=0
--verify-applies gates/alpha    all 2 recorded mutant(s) in gates/alpha still apply                  RC=0
--apply .../g95-alpha.sh        GREEN (gate TestG95_ReddenedByTheMutant/renamed STAYED GREEN under
                                       this mutant — the gate is VACUOUS)
```

**Both automated observers say covered. The by-hand route says vacuous.** That is `24MUT-P12` verbatim — two
routes, opposite verdicts, byte-identical input — surviving its own fix through the `/` segment instead of
through a bare prefix. `--verify-applies`, the rot observer, cannot see it either: the `.sh` still applies
fine; it is the `-run` pattern that no longer selects anything that can redden.

With an alternation the pre-pass actively **blesses** it, because each alternative's `%%/*` resolves to exactly
one gate:

```
.gate = TestG95_LeftGreenByTheMutant|TestG95_ReddenedByTheMutant/nosuchsubtest   (mutant reddens only beta)
--verify-coverage   all gates … have a recorded mutant that still applies                RC=0
--apply             NOT CERTIFIED — TestG95_ReddenedByTheMutant … the gate is VACUOUS
```

#### Which decomposition is right: `go test` is the oracle, and it agrees with the pre-pass

Measured on the scratch package, mutation applied, one `-run` at a time:

| `-run` pattern | tests that RAN |
|---|---|
| `A/whole` | A only |
| `A/whole\|B` | **A and B** |
| `ZZZNOSUCH/whole\|B` | **B** |
| `A/whole\|ZZZNOSUCH` | A |
| `A/who\|le\|B` | **A and B** |
| `A/nosuchsub` | A runs and **PASSES** (subtest filtered out → vacuous) |
| `B\|A/nosuchsub` | B FAILS, A **PASSES** |

(`A` = `TestG95_ReddenedByTheMutant`, `B` = `TestG95_LeftGreenByTheMutant`.)

The rule that fits all seven: **split the top-level alternation first, then take each alternative's first
`/`-segment as the top-level selector and apply the rest as a subtest filter.** That is the pre-pass's
decomposition for the first half — and `${p%%/*}` is neither half.

### Why the gate and its mutant both missed it

**The two arms that would have caught it are both in the file, green, and never combined.** Arm 2 exercises the
`Top/subtest` form with one gate per mutant. Arm 3 exercises a declared alternation with plain names. Arm A
above is arm 3's `|` on arm 2's `/`, and no arm builds it — the classic case of two green controls whose
*intersection* is untested.

Arm B is out of scope by an explicit ruling, not by oversight: `REVIEW-24MUT-P12-gate.md` §4 (`H-r20-2`) set
the unit of certification at the **GATE**, a top-level `func Test`, *"because that is what docs/03 §3 counts,
what this function reports, and what a `-run` pattern's top-level segment selects"*. The first two clauses are
true. **The third is the one measured false above** — a pattern's top-level segment is not what selects the
test when the pattern carries a `/`, because the discarded tail can filter the gate down to nothing. The ruling
was sound as an accounting decision and its cost was never measured.

And the pre-pass's `${ar_a%%/*}` performs the same discard, so the guard cannot see the hole it stands in front
of.

### Reachability / blast radius

Independent census at HEAD (my own walk over `find gates -name '*.gate'`, not the instrument under audit):

- **441** `.gate` files (the builder's r21 census said 440 — one fewer; the figure at this HEAD is 441).
- **13** carry a `/`. All four units: `bounded-read` (1), `verbs-substance` (9), `zeroize-staging` (3).
- **Exactly 1** carries a `|`: `gates/L1.3/mutants/g13c-refuse-all.gate`, two plain names, no `/`.

So **arm A has ZERO live instances** — no `.gate` in the tree has both. **Arm B has 13 live carriers and zero
live instances**: I checked every one of the 13 named subtests against the gate file that declares it, and all
13 still resolve.

> **Recorded so the next pass does not re-file it.** A literal-only oracle (`grep -o 't\.Run("[^"]*"'`) reports
> `gates/bounded-read/mutants/g-br-a-the-loadout-is-read-unbounded.gate` → `the_loadout_manifest` as STALE. It
> is **not**. That subtest is table-driven: `g_br_class_test.go:143` `t.Run(strings.ReplaceAll(c.what, " ",
> "_"), …)` over a case whose `what: "the loadout manifest"` is at `:123`. Any check written for this finding
> must resolve table-driven subtest names or it will cry wolf at that fixture.

**The triggers are both mundane, and one of them is prescribed by the fix itself.** Arm A is what a reviewer
gets by following the new diagnostic — *"NAME every gate it reddens in an explicit alternation"* — on any of
the 13 subtested gates. Arm B is *rename a subtest*: an edit that looks like tidying, which is `24MUT-P12`'s
own framing of why its channel mattered.

**Nothing shipped is wrong.** This is a defect in the instrument that decides *done*.

### The shape of the fix (a property, not code)

*The route that decides coverage and the pre-pass that guards it must decompose a `-run` pattern the way
`go test -run` resolves it — top-level alternation first, then each alternative's first `/`-segment — so that
the two cannot reach different answers about the same pattern.* Separably, and this is the half the `H-r20-2`
ruling put out of scope: **the `/`-tail is a claim in its own right.** A `.gate` that names a subtest must name
one that exists, because a subtest filter that matches nothing leaves the gate green under its own mutant, and
neither automated route can currently see that.

**Anti-vacuity arms.** (1) The G0.3m scratch unit with `.gate` = `A/whole|B` and one mutant reddening both must
NOT report `B` MISSING — and the **order-swapped control** `B|A/whole` must return the identical verdict, which
is the arm that makes the property unfakeable by a special case. (2) A `.gate` naming a subtest that does not
exist must not read covered. **Controls that must stay green:** G0.3m arms 2 and 3 verbatim, and `g13c`'s
alternation.

---

## §2 — `24RUN-P9` (LOW). ONE OF `verify_coverage`'S TWO REFUSALS ARRIVES AS A FINDING, AGAINST ITS CALLER'S OWN WRITTEN RULE.

### Where

`scripts/mutants.sh:1078` (`verify_coverage "${car_dir}" || car_rc=1`) × `:1054-1057` (the rule, and the
refusal that honours it) × `:802-805` (`verify_coverage`'s *other* refusal, `return 2`) × `justfile:81-84`
(the `case "$?"` that routes `2` to `refused` and everything else to `fail=1`).

### The property claimed — in `coverage_and_rot`'s own words, at `:1054`

> A refusal must not arrive as `1`, because 1 is the verdict "this unit has a rot or an uncovered gate" — **a
> caller that cannot tell a refusal from a finding will eventually be written to tolerate one of them.**

### The effect measured

Same clone, same scratch unit, with one extra gate file whose scan ends inside an unterminated raw string —
`F-fd-2`'s shape, the exact condition `gate_tests` returns rc 3 for:

```
--verify-coverage gates/nosuchunit   (enumerable_or_refuse, honoured at :1057)          RC=2
--verify-coverage gates/alpha        mutants: cannot enumerate the gates in …/g_second_test.go
                                       — REFUSING to judge this unit's coverage.        RC=1
```

**One refusal reaches the caller as a refusal; the other reaches it as a finding**, because `:1078` collapses
every non-zero return of `verify_coverage` to `1`. `just mutants` then increments `fail`, not `refused`, so the
block it prints for this case —

> mutants: could not JUDGE $refused directory/-ies at all … **That is not a coverage verdict in either
> direction — nothing was certified and nothing was cleared.**

— **cannot fire for this class at all**, and the operator is told instead that *"a gate has no recorded mutant,
or its recorded mutant no longer APPLIES"* about a unit where nothing was judged.

**Second order, and it is `24RUN-P6`'s channel reached by a different trigger:** a refused unit emits ZERO
`MISSING` lines. Its gates leave the `MISSING` set silently while the exit code stays `1` — so the one figure
this project's standing instruction says to diff between rounds gets *smaller because less was measured*.

### Why the gate and its mutant both missed it

The rule is enforced at `:1057` for the refusal `coverage_and_rot` itself owns, and nowhere for the refusal it
merely forwards. The one place the distinction is expressed in executable form is the `case` in the justfile,
which is not compiled by any gate — and gates/D0's coverage arms all build units that enumerate cleanly, so no
arm has ever driven a `verify_coverage` refusal to a caller and read the code it arrived as.

### Reachability / blast radius

**Latent.** The tree-wide census completed this pass with 0 refusals, so no gate file is unscannable today.
Blast radius is operator-facing honesty on the instrument; no shipped behaviour is affected. Graded LOW on that
basis, not on structure — structurally it is the same conflation the caller's own comment predicts.

### The shape of the fix

*Every refusal `verify_coverage` can return must reach `--verify-coverage`'s caller as a refusal, not as a
finding.* **Anti-vacuity arm:** a synthetic unit with one unscannable gate file must make `just mutants` print
the "could not JUDGE" block and must NOT print the "a gate has no recorded mutant" summary. **Control:** a unit
with a genuine uncovered gate must still take the `fail=1` path.

---

## §3 — THE TRIPWIRES, EXECUTED THIS PASS

`just tripwire` in the clone at HEAD: **EXIT=0, 25 observations, every deterministic line `EXECUTED this
round` and green.**

| tripwire (PROMPT-PROVE §3) | observed |
|---|---|
| no unauthenticated file read on the loopback API | `TestGStoreI_TraversalTagFailsClosed` green (1/1) |
| the record is append-only (surface) | `TestG22a_RecordIsAppendOnly` green (1/1) |
| the record is append-only (**EFFECT**) | `TestG22g_RecordRefusesRawDML` green (1/1) |
| record tamper-EVIDENT (DDL) | `TestG_L22h_` green (**5/5**, declared as five) |
| record survives reopen, unsealed | `TestGReopenG_UnsealedReopenCarriesRecord` green (1/1) |
| record survives reopen, sealed | `TestGReopenE_RecordSurvivesCorpusReopen` green (1/1) |
| provenance never launders | `TestG12g_SandboxProvenanceIsComputedOnly` green (1/1) |
| sandbox READ containment | `TestG12j_ReadContainedByEnforcement` green (1/1) |
| the seal fails closed (shipped family, canary + orphan sweep) | `TestG_L23e_`, `TestG_L23g_` green (1/1 each) |

**UNREACHABLE-THIS-ROUND, and the target says so rather than counting it:** the *seal-fails-closed EPHEMERAL
twins* — `TestG_L23[abcd]_`, **1 ran / 3 skipped of 4 declared**, because the screen is LOCKED and the SEP will
not issue a key. Identical to pass 55. A SKIP is not a pass and the runner prints a different word for it.

**`the sandbox denies network, by enforcement, on real hardware` remains UNREACHABLE-BY-PROVER**, and has been
for many consecutive passes. The index carries READ containment (`G1.2j`) and provenance, not network denial by
enforcement. **This is a load-bearing §3 property that no automated pass on this host can see, and it belongs
in front of Dave** — restating it, not re-filing it.

**The exam's own state, re-measured independently rather than inherited:** `just mutants` at HEAD in the clone —
**42 gate names MISSING across 11 lines, 0 ROTTED, 0 refusals, exit 1.** Reproduces the builder's r21 and the
reviewer's figures exactly.

---

## §4 — CLEARED (what I could not break)

- **`top_alternatives` — the new awk parser. Clean.** All ten inputs its header claims to have been proven on
  reproduce exactly, and it survived fourteen adversarial inputs the header does not list: `A|`, `|A`, `A||B`,
  `A[B|C` (unterminated bracket), `A(B|C` (unbalanced paren), `A)B|C`, `A\\|B` (escaped backslash then a real
  top-level `|` → correctly `<A\\> <B>`), `A[[:alpha:]]|B`, `A[]]|B`, `A[^]]|B`, `A\`, `[|]`, `A[a-z(]|B`,
  `A(|)B|C`. Bracket-expression handling including the `[]…]` / `[^]…]` literal-`]` forms and POSIX `[: :]`
  classes is correct in every case. The builder's "proven to bite before it was trusted" claim holds under an
  independent sweep. **The defect in §1 is not in this function** — it is in the fact that the line it guards
  does not use it.
- **The pre-pass's diagnostic fires zero times on this tree**, as the builder predicted — confirmed by a
  completed tree-wide run containing no "do NOT name a single gate" line.
- **The incomplete-union direction is verdict-safe.** A unit with an unscannable gate file cannot reach a
  `MISSING` line or a covered line: the per-gate loop's `return 2` really does precede both. The pre-pass's
  claim at `:633-635` is true as stated. (What it costs is §2's exit code, not a wrong verdict.)
- **All 13 `Top/subtest` `.gate` patterns in the tree still resolve to a real subtest** — including the
  table-driven one that a naive oracle mis-flags.
- **G0.3m arms 2 and 3 reproduce green** in a hand-rebuilt copy of their own harness, so the fix's controls are
  real controls and not artefacts of the gate's fixture.
- **MISSING = 42, ROT = 0** reproduced tree-wide against the two figures published this round.

## §4b — THE INTENT PASS: NOT RUN, DELIBERATELY, AND THE REASON IS A MEASUREMENT

Passes 53, 54 and 55 all fall on **2026-07-31**, and so does this one. Pass 55 declined §4b on the ground that
re-running it inside one day measures the same thing repeatedly — the error `24PLAN-P1` corrects (**per DAY,
not per context window**). That reason still holds and the delta since is one gate file and one shell function.
Owed on the next pass following a production-Go change.

**The observation the next §4b will need, re-measured rather than quoted:** `git diff 111fcac7 HEAD -- '*.go'
':(exclude)gates/*'` is **empty across 57 commits**. Every round in that span went into the exam and its
instrument. That is equally consistent with "the instrument needed hardening" and with drift, and it is not
mine to adjudicate from a compressed summary — it belongs in front of the frozen `docs/00`. **Recorded as an
observation for whoever runs §4b next, not filed as a row.**

---

## §5 — PROBE CLASSES RUN THIS PASS

**NEW:**

- **Two parsers of one string — diff the DECOMPOSITIONS, not the engines.** When a fix adds a guard beside the
  line it guards, the guard and the line are two answers to one question; the builder unified the regex engine
  and I asked whether they split the input the same way. They did not.
- **Intersect two green control arms.** A gate that proves feature X in one arm and feature Y in another has
  not proved X∧Y. G0.3m's arm 2 (`/`) and arm 3 (`|`) are each green; their combination is the defect.
- **Use the real tool as the oracle for a model of the real tool.** `${p%%/*}` is a *model* of `go test -run`
  selection. Running `go test -run` on seven discriminating patterns settled which of the two competing models
  is right — and it was the one that does not decide.
- **Probe the remedy the error message prescribes.** A new diagnostic that tells the operator what to write is
  a specification; writing exactly that, on the tree's existing shapes, is a probe.
- **Grade a fix by what its authorising RULING put out of scope.** `H-r20-2` chose the GATE as the unit of
  certification and gave three reasons; the third was a claim about `-run` semantics, and it was testable.
- **Trace both refusal paths out of a function and compare the code each ARRIVES as** — not whether a refusal
  exists, but whether the caller can still tell it from a finding.

**REPEATED:** disposable clone at a committed HEAD · rebuild the gate's own harness by hand and reproduce its
controls before trusting it · my own census rather than the instrument under audit · adversarial sweep of a new
parser against inputs its header does not list · tree-wide `just mutants` and `just tripwire` executed, not
inherited · grade by MEASURING reach and record it when that demotes the row (both rows demoted: §1 to MED with
0 live instances, §2 to LOW as latent) · record what could not be broken.

**NOT RUN, named:**

- `--apply-all` tree-wide (deferred every pass since 55; it costs minutes per unit and no `just` target runs it).
- The `apply_one` **abort-mid-selection** direction — still needs a multi-select pattern, and the only one is
  livegate `g13c`.
- The `g13c` alternation itself, on hardware — **and §1 raises its stake**: it is the tree's one multi-gate
  pattern and the only covering evidence its two gates have.
- `24SCRATCH-P1`'s cross-uid step — **FIFTEENTH** consecutive pass. A missing capability, not a to-do.
- The LIVE sandbox arm, `G13e`, the ephemeral seal twins, six of eight `24TRIP-P11` entries, `gates/D0` under
  `--apply-live`.
- The pass-49/50/52 product rows and every other product-lane probe, **deliberately**: production Go is
  byte-identical across 57 commits, re-measured this pass. Re-running them would measure `111fcac7` again.
