# PROVER pass 55 — the directory the tree-wide walk does not walk

**HEAD audited:** `0fd08013` (`builder: r20 REPORT`). **Previous prover pass:** 54, at `7753bac9`.
**Method:** disposable clone `/tmp/pv55` at the committed HEAD; a second copy `/tmp/pv55-probe` for the
planted-violation arms. Both removed. The live tree carries only this file, the `OPEN-FINDINGS.md` row and
the `AUDIT-LOG.md` entry.

**Delta since pass 54 is entirely gate-lane** — nine new mutants, two gate test files, four reports. Measured:
`git diff --name-only 111fcac7..HEAD -- '*.go' | grep -v '^gates/'` is **empty over 50 commits**. No product
code has moved since 2026-07-30.

---

## §1 — `24MUT-P13` (MED): `gates/antipattern` is not in the coverage instrument's population, and never has been

### Where

- `justfile:74-86` (`mutants:`) — the walk: `find gates -name 'g*_*.go' -not -path '*/mutants/*' -exec dirname {} \; | sort -u`
- `scripts/mutants.sh:405-444` — `enumerable_or_refuse`'s header, and the measurement it rests on
- `scripts/mutants.sh:446-478` — `enumerable_or_refuse`'s zero-gate-file branch and its diagnostic
- `gates/antipattern/antipattern_test.go`, `gates/antipattern/helpers_test.go` — the two files that match neither glob
- `gates/antipattern/mutants/a04-fake-control-in-script.{sh,gate}` — the one recorded mutant, and a §3 tripwire tooth
- `justfile:202-213` + `just tripwire` lines 12-13 — the tripwire index that DOES declare this unit

### The property claimed

`justfile:74-86`, verbatim: *"**TREE-WIDE** since 2026-07-23. It previously verified `gates/D0` ONLY, so every
other unit's mutant pass rested on pasted terminal output: the mechanism docs/03 §3 makes load-bearing for
*done* was mechanically enforced for one unit out of thirty-three."* And: *"Walks every directory holding gate
files at **ANY depth** … a top-level-only loop would silently re-create a narrower version of the same hole."*

`gates/antipattern/README.md`, verbatim: *"**`docs/04` owns the knowledge. This owns the checks** — mechanical,
tree-wide, every commit, forever."* Its own table names the mutant rule as what catches
*"#9 / #10 vacuous gate · gate measures a proxy — **the mutant rule. That is what it is for.**"*

### The effect measured

**An independent `go/parser` oracle** (built this pass; walks `gates/`, skips `mutants/` and `fixtures/`, takes
top-level `func Test[A-Z0-9]…` declarations only — never `grep '^func Test'`, which matches raw-string
literals) finds **383 gates across 56 directories**, 0 parse failures.

The `just mutants` walk resolves to **54 directories**. Excluding `gates/D0/testdata/observer` — inert to the
Go tool by its own rule, so its four fixture tests are not gates — the gate-bearing set is **55**.

**Exactly one orphan: `gates/antipattern`.** Its gates live in `antipattern_test.go` and `helpers_test.go`;
neither matches the discovery glob `g*_*.go`, so `dirname` never yields the directory.

```
comm -23 <gate-bearing dirs> <just-mutants walk>
  gates/D0/testdata/observer      (testdata — inert to the go tool; CLEARED)
  gates/antipattern               (five gates)
```

The five gates: `TestA01_NoDeclaredButNotRealFlag`, `TestA02_NoConstantPredicate`,
**`TestA03_NoTestOnlyExports`**, `TestA04_NoFakeControls`, `TestA05_PythonZoning`.

**A COMPLETED TREE-WIDE `just mutants` RUN — the figure this project's standing instruction says to diff:**

```
MUTANTS_RC=1     11 MISSING lines / 39 gate names     53 rot-sweep lines     0 refusals
grep -c antipattern <full output>   ->  0
```

**Zero.** Not covered, not `MISSING`, not refused, not counted. The directory is absent from the one target
that decides whether a gate is done.

**And the unit is fully examinable by hand — only the walk misses it:**

```
$ bash scripts/mutants.sh --verify-applies gates/antipattern
all 1 recorded mutant(s) in gates/antipattern still apply                              RC=0

$ bash scripts/mutants.sh --apply gates/antipattern/mutants/a04-fake-control-in-script.sh
  a04-fake-control-in-script.sh: RED  (gate TestA04_NoFakeControls caught it, -tags 'gate';
                                       GREEN before the mutation)

$ bash scripts/mutants.sh --verify-coverage gates/antipattern
mutants: gates/antipattern holds no gate files (g*_test.go) — REFUSING to judge its coverage.
  There are no gate files anywhere beneath it either, so there is nothing here to certify.   RC=2
```

**That last diagnostic is measurably false.** There are five gates and one recorded, still-applying mutant
beneath it. It is also the first thing anyone repairing the walk will read.

### Graded by measurement, and the row is demoted twice on my own evidence

**Are the uncovered gates vacuous?** Not assumed — planted, in `/tmp/pv55-probe`:

| arm | planted | result |
|---|---|---|
| A01 | `type ProbeThing struct { Built bool }` in `api/grounding/probe_a01.go` | **RED** `antipattern_test.go:28` — *"a 'declared but not real' flag exists at [api/grounding/probe_a01.go]"* |
| A02 | exported `func ProbeAlways() bool { return true }` | **RED** — *"exported predicate(s) whose entire body is a constant: probe_a02.go:4:1 ProbeAlways"* |
| A05 | `core/probe_a05.py` | **RED** `antipattern_test.go:253` — *"Python outside ingestion/ and the sandbox"* |

**All three SOUND.** A04's mutant applies and reds. A03 is the expected committed RED (measured this pass:
**14** symbols — the tracked ledger figure, unmoved). **No gate in this unit is vacuous today.** That is why
this row is MED and not HIGH; the opposite grading was available and would have been wrong.

**And the missing mutants for A01/A02/A05 ARE declared** — `just tripwire` line 13, verbatim:

```
antipattern-live-set (A01/A02/A05) -> ./gates/antipattern/ TestA01_…|TestA02_…|TestA05_…
    [a01/a02/a05: NO RUNNABLE MUTANT — teeth proven by hand, REVIEW-24TRIP-P2]  green (3/3 EXECUTED)
```

So they are **not** silently uncovered. `24MUT-P3`'s marker is doing its job. I record this because it removes
the largest half of what this row looked like when I opened it.

### What survives the demotion

**A rot channel with no observer, on a §3 tripwire tooth.** `a04-fake-control-in-script` is named as the teeth
of the `no-fake-controls (A04)` tripwire (`just tripwire` line 12). Three mechanisms could notice it rotting
and none does:

- `just tripwire` observes that the **gate executed** (`green (1/1 EXECUTED this round)`) — not that the
  mutation still lands.
- `G0.8` observes that a named tooth **resolves** to a runnable `.sh`+`.gate` pair — a fact about a filename,
  which is `24TRIP-P13`'s finding exactly.
- `--verify-applies` — the only thing that asks whether a mutation still LANDS, the check built for
  `24STAGE-P5`/`H-p4-5` and measured twice to catch three rots and then six — **never runs on this directory.**

I measured it applies **today**. Nothing in the tree would report the day it stops.

**And the historical failure mode of this exact unit is a silent regression.** `24TRIP-P2` exists because, in
`justfile:202-205`'s own words, *"the antipattern package's whole-package [red] … so `go test
./gates/antipattern/` cannot distinguish A04-green from A04-red — a fake control regressed **SILENTLY for 9
commits** behind that red."* A03's permanent RED masks the other four gates' per-gate outcomes in `just gates`
forever. `24TRIP-P2` repaired the **execution** side of that unit. The **rot/coverage** side was never brought
into the sweep, and this is the same unit and the same mask.

### Why the gate and its mutant both missed it (`docs/06` §0)

`enumerable_or_refuse`'s header carries a measurement, offered as the reason this class cannot bite:

> *"WHY THIS CANNOT FIRE ON THE LOOP'S OWN TARGET, **measured before it was written rather than reasoned**:
> `just mutants` walks `find gates -name 'g*_*.go' …`, which is 54 directories at this HEAD, and **every one of
> them holds at least one `g*_test.go`** (loop run over all 54; zero hits)."*

The measurement is true and it runs in the wrong direction. It verifies that **every walked directory is
judgeable**. It never asks whether **every gate directory is walked**. 54 were checked; 55 exist.

That is `24MUT-P10`'s asymmetry one layer further out, in the same instrument: **fail-safe for a directory that
is walked but cannot be enumerated (it REFUSES), fail-OPEN for a directory that is never walked at all.** The
whole refusal apparatus built for `H-p10-3` and `H-r11-3` — the empty argument, the misspelled unit, the tree
root — sits **downstream of the walk**, and nothing observes the walk's population. `24MUT-P10` was *"the round
asked 'does every mutant still apply' and never asked 'does every gate have one'"*; this is *the round asked
'is every walked directory judgeable' and never asked 'is every gate directory walked'*.

**Three definitions of "gate file" coexist in one instrument** and no check compares them: `g*_*.go` (the
justfile's discovery glob), `g*_test.go` (`verify_coverage`'s and `enumerable_or_refuse`'s judging glob), and
`_test.go` holding a parsed `func TestX` (what `just gates` actually compiles and runs).

**The contrast that shows this is oversight, not policy.** Two other directories hold a Test function outside
the `g*` convention, and **both declare it in the file**:

> `gates/L2.4/live_only_test.go` and `gates/compute/live_only_test.go`, verbatim: *"This file is intentionally
> NOT a `g*_*.go` gate (**no mutant is owed for it — see `just mutants`**)."*

`gates/antipattern` declares no such exemption anywhere — `grep -rn antipattern docs/*.md PROMPT-*.md` filtered
for mutant/coverage/exempt returns **nothing** — and its README declares the opposite posture. The two units
that meant it said so; this one did not.

### Reachability / blast radius

**One live instance, measured tree-wide (54 walked vs 55 gate-bearing).** Bounded today. Nothing in the
mechanism prevents the next: any unit whose gate files are not named `g*_*.go` joins the tree silently, with no
`MISSING` line, no refusal, and no line in the count. The walk has been in this shape since `ca2e0d55`
(2026-07-23) — **the commit whose message closes `21-F2`/`23-F3` as "widen mutant coverage tree-wide"**. The
unit predates it (`283a218e`, 2026-07-17). So the widening that was accepted as closing two HIGH audit findings
left this directory out, and it has been outside every round since — **eight days**.

Reach is the coverage/rot ledger, not the product: no shipped behaviour is wrong, and the five gates run and
report every round.

### Fix shape — a property for the reviewer, not code

**The coverage instrument's population is the set of directories that hold a gate, where a gate is what `just
gates` compiles — a parsed `func TestX` in a `_test.go` under `gates/` — not a filename glob.** Every such
directory is judged, or carries an explicit machine-readable exemption. A directory holding gates that the walk
does not reach is a hard failure, not an absence. Two observable forms, reviewer's choice: red when the walk's
directory set differs from the parsed-gate directory set, or key the walk on the parsed set and let
`enumerable_or_refuse` handle the rest.

**Separably, the diagnostic:** `enumerable_or_refuse`'s zero-gate-file branch must not assert *"there are no
gate files anywhere beneath it either"* without asking something that can see them. It is false for this
directory and it is the sentence the repair will be read against.

**Anti-vacuity arm:** a synthetic gate directory whose only gate file is named `foo_test.go`, holding one
`func TestFoo`, must be reported by `just mutants` — `MISSING` or `REFUSED`, either is honest; absence is not —
and must red on today's walk.

**Controls** (a guard that flags everything is this project's twice-shipped failure): `gates/L2.4` and
`gates/compute`'s declared-exempt `live_only_test.go` must stay green, and `gates/D0/testdata/observer` must
stay green — `testdata` is inert to the Go tool, so its four fixture tests are not gates.

**Second arm, for the rot half:** `gates/antipattern/mutants/a04-fake-control-in-script` must appear in a
tree-wide `--verify-applies` sweep; rot it by hand and `just mutants` must fail.

---

## §3 — The tripwires, executed this pass

`just tripwire` in the clone at `0fd08013`: **`TRIPWIRE_RC=0`, deterministic subset GREEN**, every line
printing its own observed count.

| tripwire | this pass |
|---|---|
| **No unauthenticated file read on the loopback API** | **GREEN** — `STORE/TestGStoreI_TraversalTagFailsClosed`, teeth `gstorei-revert-traversal-guard`, 1/1 executed |
| **The record is append-only** | **GREEN** — surface `G22a` (`g22a-add-delete-method`) and EFFECT `G22g` (`g22g-drop-triggers`), 1/1 each; tamper-evident `G_L22h_` 5/5 (teeth PROSE ONLY, `24MUT-P3`) |
| **Provenance never launders** | **GREEN** on the deterministic half — `L1.2/TestG12g_SandboxProvenanceIsComputedOnly`, teeth `g12g-launder-measured`. The LIVE tier-launder observer `L1.3/TestG13e` is **unreachable-by-prover** (needs real weights). |
| **The seal fails closed** | **MIXED, honestly reported.** Persistent family GREEN: `G_L23j_` 1/1, `G_L23m_` 3/3, `G_L23n_` 2/2. The EPHEMERAL twins are **UNREACHABLE-THIS-ROUND** — 1 ran, 3 skipped of 4 declared, and the target says why: *"the screen is LOCKED — the SEP will not issue a key … NOT a pass."* A SKIP is not a pass and the target does not claim it is. |
| **The sandbox denies network by enforcement** | **UNREACHABLE-BY-PROVER** — `L1.2/TestG12a_NetworkDeniedByEnforcement` is LIVE. Unreachable for many consecutive passes; this remains a load-bearing property no automated pass can see. Its deterministic sibling `G12j_ReadContainedByEnforcement` (read containment) is GREEN, 1/1. |

No tripwire regressed. Two remain hardware-parked and are named rather than counted.

---

## §4b — NOT RUN, deliberately

Pass 53 ran it, re-read `docs/00` from the file, found no drift in its own summary, and produced no row.
Passes 54 and 55 both fall on **the same day** (2026-07-31), and the delta since is gate files, mutants and
reports. Re-running here would measure the same thing three times inside one day — the error `24PLAN-P1`'s
instrument corrects for is measuring drift **per context window rather than per day**. Owed on the next pass
following a production-Go change.

**One measurement for whoever runs it next, recorded as an observation and NOT filed as a row** (§4b's output
is a question for Dave, and I have declared the section not run, so it would be dishonest to file one from it):
**50 commits have landed since `111fcac7` (2026-07-30) with zero changes to any non-gate `.go` file.** Every
round in that span went into the exam and its instrument. That is a fact, not a verdict — it is equally
consistent with "the instrument was the thing that needed hardening" and with drift. It is the kind of thing
§4b exists to adjudicate, and it should be put in front of the frozen `docs/00` next pass rather than reasoned
about from a compressed summary here.

---

## §2 — Cleared, and the probe classes run

### Cleared (probes that found nothing — recorded so the next prover does not re-run them blind)

- **C1 — `gates/D0/testdata/observer`.** Four Test functions outside both globs. `testdata/` is inert to the Go
  tool by its own rule, so they are fixtures, not gates. Correctly invisible. Not a finding.
- **C2 — `gates/L2.4/live_only_test.go`, `gates/compute/live_only_test.go`.** Test functions outside both
  globs, in directories the walk DOES reach. Both are bare `t.Skip` markers asserting nothing, and both
  **declare the exemption in the file**. Honest. Not a finding — and they are the control for §1's arm.
- **C3 — no other enumeration divergence.** Full census of parsed gates against both globs returns exactly the
  eleven entries above and nothing else. `gates/L2.3/g_l23n_plant.go` holds no Test function (it is the cgo
  plant seam) and is correctly not a gate file.
- **C4 — the nine mutants landed this round.** All apply, and the tree-wide `--verify-applies` sweep inside
  `just mutants` reports **53 units, zero rot**. The `MISSING` set is **39**, matching the builder's r20 figure
  exactly — my clone reproduces HEAD's state, so the delta I report is real and not an artefact.
- **C5 — `apply_one`'s new certification block (`scripts/mutants.sh:1288-1327`), read against the empty- and
  absent-transcript directions.** The compile-failure/zero-tests case is caught upstream by the `ran -eq 0`
  backstop (return 4) before any verdict; the lost-baseline case is caught by the `base_green` emptiness
  refusal (return 2); the all-skipped case by the `post_pass`/`post_skip` branch (return 7). I could not find a
  path where an empty transcript silently credits a gate. The r19 fix is sound on the direction I probed.

### Probe classes — NEW this pass

- **CENSUS THE INSTRUMENT'S POPULATION, NOT ITS VERDICTS.** Build an independent oracle for *what is a gate*,
  derive the set of directories holding one, and diff it against the set the automated target actually walks.
  Passes 53/54 censused the attribution relation (which gate has a mutant) and the pattern-arity relation
  (which gates a pattern selects). Nobody had censused **the walk**.
- **READ A GUARD'S OWN JUSTIFYING MEASUREMENT AND CHECK WHICH DIRECTION IT RUNS.** *"Measured before it was
  written rather than reasoned"* is not a measurement of the complement. Here the note proved every walked
  directory is judgeable and was taken as proving every gate directory is walked.
- **DIFF TWO GLOBS THAT NAME THE SAME POPULATION.** Three definitions of "gate file" in one instrument
  (`g*_*.go`, `g*_test.go`, parsed `_test.go`), never compared.
- **GRADE AN ORPHANED UNIT BY PLANTING REAL VIOLATIONS** rather than assuming its gates rotted in the dark.
  Three plants, three REDs — the row demoted from HIGH to MED on my own evidence.
- **USE A DECLARED EXEMPTION AS THE CONTROL.** Find the units that DID declare the same exemption; their
  declaration is what proves the orphan is oversight rather than policy, and it is the anti-vacuity control the
  fix needs.

### Probe classes — REPEATED

Disposable clone at a **committed** HEAD · independent `go/parser` oracle rather than the instrument under
audit · tripwire execution · grade by MEASURING reach and record it when that demotes the row · tree-wide
census before claiming a class · read the failing line, never the exit code.

### NOT RUN, named

- **`--apply-all` tree-wide** — still not run by any pass.
- **The `apply_one` panic/abort direction** — named NOT RUN by pass 54 and still not run. C5 probed the
  *empty-transcript* direction and cleared it; the *abort-mid-selection* direction (a mutation killing the
  binary after gate A fails, leaving gate B unmeasured and silently credited) needs a multi-select pattern, and
  the only one tree-wide is `g13c`, which is livegate.
- **The other four multi-gate tripwire lines** (`24TRIP-P13`) — counted, still not graded.
- **`24SCRATCH-P1`'s cross-uid step — FOURTEENTH consecutive pass reasoned-not-executed.** A missing
  capability, not a to-do.
- **LIVE and unreachable-by-prover:** the sandbox network arm, `G13e`, the ephemeral seal twins (screen-locked
  SEP this round), six of eight `24TRIP-P11` entries, `gates/D0` under `--apply-live`, the `g13c` alternation.
- **The pass-49/50/52 rows, deliberately** — production Go is byte-identical since `111fcac7`, re-measured
  this pass over 50 commits.

---

## Process

One row appended to `OPEN-FINDINGS.md` (`24MUT-P13`, `OPEN · REVIEWER lane`) — routing only; `Status` is
Dave's. No `gates/` file written, no product file written, no existing row touched. Work done in disposable
`/tmp/pv55` and `/tmp/pv55-probe` clones, both verified against the committed HEAD `0fd08013` and removed.
