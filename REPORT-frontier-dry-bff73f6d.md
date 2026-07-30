# REPORT — builder frontier DRY at `bff73f6d`; the coverage invariant is decided per **FILE** wherever a filename carries an id

*Builder pass, 2026-07-30. HEAD `bff73f6d` (`reviewer: REVIEW — round 12 ACCEPTED, 77 mutants RED, and
G-BR-f was mine and was vacuous`). **No unit was built, because there is none to build** — §1 says why, and
it is the reviewer's own §5 saying it.*

**The work this pass produced is §3 and §4.** §3 is a new finding in `scripts/mutants.sh`, measured three
ways: **`--verify-coverage` reports `all gates … have a recorded mutant` over 17 gates that no recorded
mutant selects**, including `G0.2b`/`G0.2c` (the *no second gates-shaped directory* rule) and **`G0.3b`
itself — the gate whose entire subject is "a gate with no mutant is not done"**. §4 re-measures `24MUT-P6`
LIVE at this HEAD and records that it is **absent from the reviewer's owed order**.

**Everything below was executed.** Nothing here was read off a `REVIEW-*.md` and repeated. Both `/tmp` clones
were removed; `git status --short` is byte-identical to its state at the start of the pass.

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit with
a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit, re-measured here:**

- **The newest `REVIEW` gates nothing for the builder, and says so in its own §5:** *"The three REVIEWER-lane
  rows from prover pass 47 are NOT gated in this pass"*, followed by the order for the **next reviewer**
  pass — `24COST-P7`, then `24STAGE-P10` + `H-r12-2`, then `24GUARD-P2` + `H-r12-1` + `H-r12-4`, then
  `24COST-P5`/`P6`. I checked rather than took it: `git diff --name-only a2578858..HEAD` filtered of `gates/`
  and `*.md` is **empty**. The round is `gates/` and root `*.md` and nothing else.
- **`BUILD-QUEUE.md` is exhausted.** Q1+Q2 converged (`491ba86`), Q3 and Q4 landed; the NOT-QUEUED list is
  intact and none of it is loop work.
- **No `gates/<unit>/` is un-built** — `go build -tags gate ./gates/...` exits 0, and a gated-but-unbuilt unit
  cannot compile.
- **The `OPEN · BUILDER lane` rows are each blocked, re-read this pass:** `23STORE-F3`, `24L24-P1`,
  `24LOADOUT-P2` (**CLOSED** in their own Status cells) · `24SEAL-P1`, `24ZERO-P1` (**CLOSED** in their own
  bodies) · `24WIRE-P1` (Part 2 is SE-custody packaging — `BUILD-QUEUE.md` **NOT QUEUED**, Track B) ·
  `24SRES-P1` (its fix property is *"for the reviewer to gate"* and `gates/superd-resolve` is **ok** at HEAD,
  so the gate that exists does not see the defect — re-gating is the reviewer's) · `24MUT-P6` (§4).

**This is a measure-report-stop pass, and that is the correct behaviour when the reviewer's newest word is not
a gating.** §3 could not have been produced by building.

## 2. The frontier, measured this pass

```
$ go build ./...                                 exit 0
$ go build -tags gate ./gates/...                exit 0
$ just gates                                     exit 1 — 52 × ok, 1 × FAIL: gates/antipattern
$ git status --short                             the same six untracked files, none of them mine
```

**The single FAIL is A03 at its recorded ledger of 14**, symbol for symbol: `grounding.Validate` ·
`grounding.CanCiteAs` · `prompts.Names` · `agent.NewTool` · `guard.Unspotlight` ·
`knowledge.MakeOrphanScratchForTest` · `plugin.Load` · `plugin.NewManifest` · `seal.NewSEKey` ·
`seal.NewSoftwareKey` · `seal.SealDEK` · `seal.UnsealDEK` · `seal.NewSealedStore` ·
`seal.PersistentKeyFromEphemeralForTest`. Identical to the reviewer's §1c.

**I did not re-run the mutant pass.** The reviewer ran `--apply-all` over all four affected units at *this
exact HEAD* four hours ago — 77 RED, no rot — and re-running it would produce the same bytes. What I did
instead is ask what that pass **cannot** see, which is §3.

---

## 3. **`F-r13-1` (HIGH) — coverage is claimed at a granularity coarser than the gate, in three places**

`verify_coverage` (`scripts/mutants.sh:389-535`, `id_evidence` at `:540`) answers *"is every gate in this unit certified by a mutant"*.
**It answers a different question in three different branches, and each answer is measurably too coarse.** One
sentence covers all three: **a mutant's coverage claim is never checked against the gates it actually REDS.**

### 3a. ARM A — the primary branch decides per **FILE**. 17 gates, tree-wide, reported covered by nothing

```sh
id="$(basename "${gate}" | sed 's/_.*//')"                        # :413  g02_…_test.go -> g02
if [ "${id}" != "g" ] && id_evidence "${mut_dir}" "${id}"; then   # :435
  continue # a mutant file prefixed by a gate id that actually identifies a gate — covered   # :436
fi
```

**The id identifies a FILE. A file holds N gates.** One applying `g02-*` mutant `continue`s past the per-GATE
check for **every** top-level `Test` in `g02_only_gates_decide_test.go`. `F-RET-2` (contract row 2026-07-28)
diagnosed exactly this — *"true of the file and false of the gate"* — and `F-vc-1` (2026-07-29) removed the
`gate_count -eq 1` condition so multi-file bare-`g` directories reach the per-gate rule. **Neither touched the
short-circuit above**, so the defect survives wherever a gate filename carries an id.

**MEASURED, not inferred.** `gates/D0/mutants/g02-remove-rule` is the only `g02` mutant and its `.gate` is
`TestG02a_RuleRejectsGatesAndAcceptsCode`. Applied in a throwaway clone of `bff73f6d`:

```
$ sh gates/D0/mutants/g02-remove-rule.sh      apply rc=0
$ go test -tags gate -count=1 -p 1 -v -run 'TestG02' ./gates/D0/
  --- FAIL: TestG02a_RuleRejectsGatesAndAcceptsCode   (0.07s)
  --- PASS: TestG02b_NoSecondGateDirectory            (0.00s)
  --- PASS: TestG02c_JustGatesReadsOnlyGates          (0.00s)

$ sh scripts/mutants.sh --verify-coverage gates/D0
  all gates in gates/D0 have a recorded mutant that still applies
```

**`G0.2b` is the rule that a second gates-shaped directory may not exist** — the defence against the failure
mode `PROMPT-BUILD.md` §3 records as *how a previous attempt died* (a directory called `gate/` appeared,
containing the gate verifying that the builder cannot write gates). **`G0.2c` is `just gates` reads `gates/`
and nothing else.** Both are certified by nothing and both are reported covered.

**The 17, computed tree-wide** (every top-level gate in a file whose id short-circuits, for which no recorded
`.gate` pattern selects it):

| unit | gate | covered off |
|---|---|---|
| `gates/D0` | `TestG02b_NoSecondGateDirectory` | `id=g02` |
| `gates/D0` | `TestG02c_JustGatesReadsOnlyGates` | `id=g02` |
| `gates/D0` | `TestG03b_GateWithoutMutantIsNotDone` | `id=g03` |
| `gates/D0` | `TestG03c_RunnerAppliesMutantsAndAssertsRed` | `id=g03` |
| `gates/D0` | `TestG04b_SuccessMakesItExercised` | `id=g04` |
| `gates/D0` | `TestG04e_UnregisteredIsAbsent` | `id=g04` |
| `gates/D0` | `TestG05d_NamesDeriveFromTheMap` | `id=g05` |
| `gates/L1.2` | `TestG12c_HonestJobRuns` | `id=g12` |
| `gates/L1.3` | `TestG13f_MlxLabelledGenuineServes` | `id=g13e` |
| `gates/L1.3` | `TestG13j_control_DirectBootServesSentinel` | `id=g13j` |
| `gates/L1.3` | `TestG13k_control_ServeableLoadoutReportsUp` | `id=g13k` |
| `gates/L2.2` | `TestG22e_NoChunkWithoutProvenance` | `id=g22` |
| `gates/L2.4` | `TestG24f_ProvenanceStaysAccurate` | `id=g24f` |
| `gates/L2.4` | `TestG24i_InjectionTagged` | `id=g24i` (**and see 3c**) |
| `gates/L2.4` | `TestG24i_ProvenanceRefusesUncitable` | `id=g24i` |
| `gates/L2.4` | `TestG24i_DedupAccumulatesSources` | `id=g24i` |
| `gates/L2.4` | `TestG24i_LocatorPointsInsideSource` | `id=g24i` |

```
$ sh scripts/mutants.sh --verify-coverage gates/D0     all gates … have a recorded mutant that still applies
$ sh scripts/mutants.sh --verify-coverage gates/L1.2   all gates … have a recorded mutant that still applies
$ sh scripts/mutants.sh --verify-coverage gates/L1.3   all gates … have a recorded mutant that still applies
$ sh scripts/mutants.sh --verify-coverage gates/L2.4   all gates … have a recorded mutant that still applies
$ sh scripts/mutants.sh --verify-coverage gates/L2.2   MISSING mutants for: TestG_L22h_MiddleDeletionDetected
                                                       TestG_L22h_TailTruncationDetected TestG_L22h_FullWipeDetected
                                                       TestG_L22h_DropTableDetected TestG_L22h_AnchorDroppedIsHonestLimit
```

**`gates/L2.2` is the whole finding in one directory.** Its bare-`g` file (`g_l22h_…_test.go`) reaches the
per-GATE rule and its five uncertified gates are **reported**. Its id-carrying file (`g22_stores_test.go`)
short-circuits and `TestG22e_NoChunkWithoutProvenance` is **hidden** — same tree, same unit, same run, same
defect, two opposite verdicts decided by whether a filename happens to carry a digit.

**The reviewer's own §1c stands as the control for this reading**: `guard-output` reports nine MISSING and the
reviewer recorded them as a standing gap *because it could see them*. `guard-output`'s files are bare-`g`.
**The 17 above are the same gap in the directories that cannot show it.** Whether each is a genuine hole or a
deliberately-unperturbable anti-vacuity control (the reviewer's §6 argument for `G-STG-w` is a real one, and
at least `TestG13j_control_…`/`TestG13k_control_…` are named *control*) is a **reviewer judgement** — the
point is that in these 17 cases the mechanism never puts the question.

### 3b. ARM B — the per-GATE rule's key is an **unanchored regex**, so a family prefix covers the family

```sh
p="$(head -1 "${gf}")"                                              # :517
if printf '%s\n' "${t}" | grep -Eq "${p%%/*}"; then hit=1; break; fi # :518
```

Tree-wide, exactly one `.gate` in a bare-`g` directory selects more than one gate:
`gates/L2.3/mutants/g-l23p-present-key-reads-absent.gate` = `TestG_L23p_`, which selects **both** `G-L23p`
arms. **MEASURED** in the clone:

```
$ sh gates/L2.3/mutants/g-l23p-present-key-reads-absent.sh   MUTATION APPLIED
$ go test -tags gate -count=1 -p 1 -v -run 'TestG_L23p_' ./gates/L2.3/
  --- FAIL: TestG_L23p_PresenceAndAbsenceAreDistinguished    (0.05s)
  --- PASS: TestG_L23p_ANeverMintedTagIsAbsentWithoutError   (0.00s)
```

The second arm is the **absence** half — *a never-minted tag reads absent **without error*** — and the
mutation makes *everything* read absent, so it is exactly the arm this mutant cannot perturb. It is not in
`gates/L2.3`'s MISSING list (nine names, none of them this one), and no other `.gate` in the directory selects
it. **Certified by a mutation that leaves it green.**

This is `F-RET-2`'s sentence one level further down: the fix moved coverage from the FILE to the GATE, and the
gate is identified by a `-run` pattern, which can name a family.

### 3c. ARM C — a **deterministic** gate certified by a **markdown note**, which is `24MUT-P2` restored

`id_evidence` accepts non-`.sh` evidence. The code says why, and states its premise:

> *"Non-`.sh` evidence (a livegate dir's box-deferred `.md` notes) is unchanged and still counts, exactly as
> `24MUT-P2` left it: there is nothing to apply in a note."*

**The premise is measurably false in this tree.** `gates/L2.4/mutants/g24i-deterministic.md` has **no `.sh`
sibling**, and the file it covers is:

```
gates/L2.4/g24i_deterministic_stages_test.go     //go:build gate        (four top-level gates)
```

`//go:build gate`, not `livegate` — this runs in every `just gates`. Its own header says it exists *because*
four of L2.4's five invariants are observable without the embedder. The note describes two mutants
(`g24i-screen-never-tags`, `g24i-provenance-never-refuses`) as *"verified RED 2026-07-26"*; **neither exists
as a runnable file**, and `apply_all` iterates `"${mut_dir}"/*.sh` (`:1007`), so nothing in that unit's
mutant pass ever touches G24i. `24MUT-P2` is the row that closed *"a DETERMINISTIC gate … certified only by
prose"* — in the **fallback** branch. Here it is in the **primary** branch, over four deterministic
invariants including `InjectionTagged`, which is the injection defence's ingestion half.

### 3d. Fix property — argued, **deliberately not written**

`scripts/` is the builder's file (`24MUT-P6`'s own lane note), so this is a fix I *could* have landed. **I did
not, for the reason the reviewer stated in this round's §3 about `H-r12-2` and was right about**: *a fix
landed before its gate is a gate that learns the shape of the fix.* This function's gate is `G0.3b`, and
`G0.3b` is **itself one of the 17** — the gate for the coverage invariant is certified by nothing, which is
the sharpest possible reason not to change the function under it without the reviewer gating first.

The property, in one sentence: **a mutant covers the gates it makes RED, and nothing else.** Three cheaper
approximations, in increasing cost, each closing a different arm:

1. **Delete the short-circuit; let every directory reach the per-GATE rule** (arm A). The rule already exists,
   already handles multi-file directories since `F-vc-1`, and is the only rule in the function specific enough
   to notice a missing mutant. Cost: 17 gates move from silent to MISSING, which is the correct output and is
   the same shape as `guard-output`'s standing nine.
2. **Require a `.gate` pattern to select exactly one top-level gate, or to have one recorded mutant per gate
   it selects** (arm B). One `grep -c` against the enumeration the function already computes.
3. **Require the evidence to be runnable — `.sh` — in the primary branch too** (arm C), which is
   `24MUT-P2`'s own fix applied to the branch it did not reach. This one has a real cost the reviewer must
   price: it flips the LIVE units whose box-deferred `.md` notes are the honest record of a verdict taken on
   hardware. **`gates/L2.4` is not one of those** — it is deterministic and runs here — so arm C can be
   closed for `gates/L2.4` alone by authoring the two `.sh` mutants the note already names, without touching
   the rule at all. **That is the cheapest true fix in this report and it is the reviewer's pen.**

**What none of them closes**, stated so it is not read as closed: a mutant whose `.gate` selects one gate and
whose mutation happens not to perturb it is still counted — the runner sees RED for the *selection*, and a
selection of one that reds is indistinguishable from a gate that was reached. Only running each selected gate
individually reaches that, and I have not measured what that costs.

---

## 4. `24MUT-P6` — RE-MEASURED LIVE at this HEAD, and it is **not in the reviewer's owed order**

Prover pass 46 recorded it: `gate_tests`' state machine is AST-grade and its **anchor** is `^func Test`, which
is gofmt's rule, not Go's. Re-measured at `bff73f6d` against the **shipped bytes** (the function
eval-extracted from `scripts/mutants.sh`, run over a scratch file outside `gates/`):

```
file:  func TestArmA(t *testing.T) {}      (column 0)
       \tfunc TestArmB(t *testing.T) {}    (one tab, top level, legal Go)

$ gate_tests /tmp/mutp6probe/g_probe_test.go     TestArmA          rc=0
$ go test -list '.*' ./...                       TestArmA  TestArmB
```

**LIVE, byte-unchanged, in the FALSE-COVER direction.** And: `grep -n 24MUT-P6 REPORT-*.md REVIEW-*.md
TODO-*.md` returns **nothing** — the row has never been named in a report or a review, and the reviewer's §5
owed order (`24COST-P7` → `24STAGE-P10`+`H-r12-2` → `24GUARD-P2`+`H-r12-1`+`H-r12-4` → `24COST-P5`/`P6`) does
not contain it. **It is a defect in the mechanism `docs/03` §3 makes load-bearing for *done*, and it is
unscheduled.** §3 is the same mechanism and the same direction, which is the argument for taking them
together rather than as two errands.

---

## 5. What the reviewer was right about

- **`G-BR-f` was reported as vacuous by the reviewer against itself, on its own mutant's first run**, with the
  platform fact (`O_NONBLOCK` reaching the read → `EAGAIN`) measured in a scratch probe rather than reasoned.
  That is the rule this whole regime turns on being applied where it costs the most.
- **`g-br-g`'s separation claim was measured and found FALSE, and the header was corrected in place rather
  than quietly replaced.** Same for `g-br-f`'s prediction. §3 of this report exists because I took that
  seriously: every claim in it is an execution, and the two I expected to be able to reason about
  (`TestG02b`, `TestG_L23p_ANeverMinted…`) I ran instead.
- **`H-r12-2` was accepted as a real finding *and* the decision not to fix it was endorsed.** §3d is that
  ruling applied to my own hands on a file I am allowed to edit.
- **`H-r12-3` was resolved with a decision recorded in the CONTRACT rather than a source comment**, which is
  the right home for a binding statement about what a seam means.

## 6. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-bff73f6d.md` | new — this report |
| `REPORT-COMPLETION.md` | §4k added (the round at `bff73f6d`; `F-r13-1` recorded live and unrowed, `24MUT-P6` re-measured) |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`, no `docs/`, no `OPEN-FINDINGS.md`.** Both `/tmp`
clones were removed. `git diff` on the live tree is empty and `git status --short` is byte-identical to its
state at the start of the pass — the same six untracked files, none of them mine.

## HOLES

- **`H-r13-1` — `F-r13-1` has no row in `OPEN-FINDINGS.md`, and I cannot write one.** It is HIGH-shaped
  (17 gates, three measured arms, one of them the coverage invariant's own gate), it is in the builder's file,
  and the only place it exists is this report. `G0.9` structurally cannot see it: the defect is not a dangling
  citation, it is a finding that was never cited. **Prover or operator pen-stroke.** This is the same class of
  hole that `REPORT-frontier-dry-ad36030.md` recorded as `H-fd-7-is-unrowed` and it is now at least the tenth
  occurrence; repetition is the evidence, not the noise.
- **`H-r13-2` — `24MUT-P6` is `OPEN · BUILDER lane` but is not builder-startable, and the lane label hides
  that.** Its fix property names the gate that must exist first (*"a file whose top-level `func Test` is not
  at column 0, asserted to appear in the enumeration"*), that gate belongs in `gates/D0`, and `gates/D0` is
  the reviewer's pen. A row whose lane says BUILDER and whose first step is REVIEWER work reads as scheduled
  when it is blocked — which is consistent with it never having been named in a report in the four passes
  since it was filed.
- **`H-r13-3` — the `Status` column cannot be read mechanically, and it routed me wrong before I read the
  prose.** Four rows (`23STORE-F3`, `24L24-P1`, `24ZERO-P1`, `24SEAL-P1`) have Status cells that open
  `**OPEN · BUILDER lane …**` and close `**CLOSED …**` in the same cell; `24RET-P1` carries two different
  lanes in one cell. Any mechanical read of the lane — including `PROMPT-BUILD.md` §2's own routing rule —
  gets the wrong answer on all five. `OPEN-FINDINGS.md` is Dave's file and append-only, so I have not touched
  it. **This is `H-r12-6`'s neighbour** (rows 157-160 carry no Status at all, now named a fourth time by the
  reviewer) and it is the same mechanism failing in the other direction: there, absent; here, ambiguous.
- **`H-r13-4` — I did not price fix (1).** §3d's first option moves 17 gates from silent to MISSING, and
  `just mutants` already exits 1, so the *count* is what changes, not the exit code. Whether that is
  acceptable before the 17 are triaged is a scheduling call I am not making: if the reviewer takes the rule
  fix before judging the 17, the next four passes read a larger MISSING list with no way to tell the genuine
  holes from the deliberately-unperturbable controls. **My recommendation, stated so it can be overruled:
  triage the 17 first (they are listed in §3a, the judgement is cheap), then land the rule.**
- **`H-r13-5` — arm B was measured on one instance because there is only one.** `TestG_L23p_` is the sole
  `.gate` pattern in a bare-`g` directory that selects more than one gate today. **That is a fact about this
  tree at this HEAD, not a bound on the defect** — the next family-prefix `.gate` a reviewer writes lands in
  the same hole with no mechanism to notice, and the two BROAD patterns I found in id-carrying directories
  (`gates/L1.3/mutants/g13c-refuse-all.gate`, an explicit two-test alternation) show the shape is one a
  reviewer reaches for naturally.
- **`H-r13-6` — the builder lane is structurally downstream of the reviewer lane with no queue between them.**
  Measure-report-stop is correct whenever the reviewer's newest word is not a gating, and this is the sixth
  such pass. I record it again only because the alternative — starting an ungated unit to have something to
  do — is the failure mode the whole regime exists to prevent.
