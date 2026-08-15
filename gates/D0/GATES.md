# `gates/D0` — the skeleton

**Reviewer-authored. Frozen. Do not modify** (`gates/README.md`).

D0 ships **no product capability** (`docs/02-DELIVERABLES.md`). Its entire job is to make the next six
deliverables **impossible to fake** — so its gates are gates *about gates*, and everything downstream inherits
them.

Each states **what it observes** (never a proxy) and **the mutant that must make it red**. A gate whose mutant
leaves it green does not count.

**Contract: `CONTRACT.md`.** The gates import the real package — a signature drift means the gate does not
compile, and that is red.

> ### ⚠️ THIS TABLE IS NOT THE INDEX OF RECORD, AND IT IS BEHIND. Decided and recorded at `REVIEW-r132`.
>
> **The record of what D0 contains is `gates/D0/CONTRACT.md` (its §-tables and change log), the gate files
> themselves, and `gates/D0/mutants/` — checked by `sh scripts/mutants.sh --apply-all gates/D0`, which is
> the one mechanism that can say a gate is certified.** Nothing reads this file, and the project's own
> settled convention is that a unit does not need one: the three most recent grounding units ship with **no
> `GATES.md` at all**, on the recorded ground that *"§3's table is the definition of done"*
> (`gates/grounding-frame-punctuation/CONTRACT.md` §6.6).
>
> **MEASURED 2026-08-15 at `f879c083`: five gates in this directory have no row below** — `G0.2h`, `G0.3t`,
> `G0.3u`, `G0.12`, `G0.15`. They are gated, green and mutant-certified; only this prose is missing them.
> **The rows that ARE here are not re-checked by anything either**, so a row that drifts from its gate drifts
> silently — the `24TRIP-P6` defect at a second index, which is exactly why the answer is not "bolt a census
> onto this table": a second enforced index is the defect, not the cure. Either this file stops claiming
> completeness (this note) or D0 adopts the convention its successors already use and the file goes. **That
> is an operator-visible choice about the exam's own documentation, and it is recorded here rather than
> taken quietly** — as is the fact that the reviewer discovered the gap only because the builder said so
> (`REPORT-24GROUND-P18-builder.md` §6).

---

| Gate | Unit | Observes | Mutant |
|---|---|---|---|
| **G0.1** | D0.1 | a clean clone → `just run` → `/v1/status` 200 **within 10 s of service start**; `run-stop` leaves no processes | break the run target |
| **G0.2** | D0.2 | **a** the rule rejects a `gates/` diff **and accepts** a code diff · **b** no second gates-shaped directory · **c** `just gates` reads `gates/` and nothing else | remove the rule |
| **G0.2d** | D0.2 | **the control compares the PATH SET, never a rendering of it** — 11 probes × 3 modes (worktree · `--staged` · `--range`), the probe set VARYING over the encoding axis: plain · space · non-ASCII · tab · backslash · double-quote · rename-into-`gates/` · both halves, and the accept arms (`notgates/`, `docs/gates/`, an exotic name outside the exam) are what forbid the cheapest fix, "drop the anchor" (`24EXAM-P1`) | compare the quoted rendering again · drop the anchor · count a rename by its source |
| **G0.2e** | D0.2 | **the LIVE loop stops a builder commit landing under `gates/`, whatever the path is called** — the real `drive.sh`, driven end to end with a stub agent, because `drive.sh:144` is the ONE live enforcement (the pre-commit guard is not installed; the worktree mode's only caller is G0.2a's scratch repo) · control: an ordinary code round must NOT stop | `drive.sh` re-derives the comparison |
| **G0.2f** | D0.2 | **a round that landed a real gate is not counted IDLE** — `drive.sh:189` shares the blind grep, and the REVIEWER is allowed to land `gates/`, so `:144` never inspects that commit; `CONVERGE_AFTER` such rounds print "CONVERGED — the frontier is a fixed point" · control: a prose-only round IS idle | the idle classifier re-derives the comparison |
| **G0.2g** | D0.2 | **the loop notices the PROVER touching the exam** (`drive.sh:164`) — blind twice: the same rendering blindness, AND `^\s*[AM]` never matches an UNTRACKED file, so a plain-ASCII gate file simply left unstaged walks past · control: writing findings must NOT stop the loop | the prover guard re-derives the comparison |
| **G0.3** | D0.3 | the runner reports **VACUOUS** for the real empty-playbook-map test and **SOUND** for its real fix · a gate with no mutant is not done | make the runner always report SOUND |
| **G0.3e** | D0.3 | **after the runner has applied a mutant and restored, the working tree is WHAT IT WAS** — observed with a mutation that MOVES a tracked file, and a tree that is not what it was may never coexist with a clean verdict and exit 0 · **half 2: the operator's uncommitted work (modified + staged-new) survives**, which is what stops half 1 being passable by `git checkout -f .` | move a tracked file · restore to HEAD instead of to the snapshot |
| **G0.3f** | D0.3 | **a mutant that mutates nothing is not coverage on the per-GATE route either** — the route 21 of 33 gate directories take, and the one `id_evidence` falls through to · both halves: a no-op reads MISSING, an applying mutant still reads covered | make the per-GATE route count a NO-OP again |
| **G0.3g** | D0.3 | **a rotted mutant reaches the `MISSING` line even when a sibling mutant on the same gate still applies** — on the id route and on the per-GATE route · control: nothing rotted still reads covered | accept the first applying mutant as evidence for the whole gate |
| **G0.3i** | D0.3 | **coverage is decided at the granularity it is REPORTED at** — in a file holding two gates, a mutant naming the FIRST leaves the second `MISSING`, on the id route (RED today) and on the per-GATE route (the honest rule, green today and here so the fix cannot be delivered by loosening it) · and the gate that IS named must NOT be flagged · control: each gate named by its own applying mutant still reads covered | `continue` past the per-GATE rule when any id-family mutant applies · flag every gate in a file when one is uncovered |
| **G0.3j** | D0.3 | **a mutant certifies the gates it makes RED, not the gates its `-run` pattern selects** — a gate that was PASS before the mutation and PASS under it is not certified by it, and the verdict must NAME that gate rather than the pattern · control: a mutant that reddens EVERY gate it selects still passes, which is what forbids the pattern-arity proxy | take the verdict from the package exit code for the whole selection · refuse every pattern that matches more than one gate |
| **G0.3k** | D0.3 | **the gate enumeration finds every gate `go test -run` can target** — a tab-indented top-level `func Test` is legal Go and a runnable gate, and it must reach `MISSING` when no mutant names it; the premise is asserted by the COMPILER (`go test -list`) in the same arm, never by the reviewer · control: the same gate WITH a mutant still reads covered | anchor the enumeration at column 0 (`^func Test`) · flag every file the scan cannot fully enumerate |
| **G0.3m** | D0.3 | **the coverage route credits the gates a mutant NAMES, not the gates its pattern happens to select** — a bare family prefix that selects two gates and reddens one leaves the other `MISSING` (RED today) · control: per-gate patterns that are not bare names (`Top/subtest`, anchored `Test…$`) still read covered · control: a mutant that NAMES both gates in an explicit alternation and reddens both still reads covered, which is what forbids the pattern-arity proxy on this route too (`G0.3j2`'s choice, one route over) | credit a gate off a pattern that only swept it up · refuse every pattern that is not byte-identical to a gate name |
| **G0.3q** | D0.3 | **an interrupted exam leaves a residue the REPOSITORY can be asked about** — `--exam-residue` decides from `HEAD`, never from the worktree, because the runner COMMITS the mutation and `git status` reports clean; the residue is created by the runner's own path (`--exam-mark`) so the marker cannot rot in one place only, and the fixture asserts its own control — `git status --porcelain` must be EMPTY, or it is reproducing `24RUN-P3` and not `24RUN-P11` · control: a quiescent repo is not accused (`24RUN-P11`) | the detector asks `git status` · the runner's marker drifts and the detector's does not |
| **G0.3q2** | D0.3 | **the loop REFUSES TO START a round on such a `HEAD`** — `drive.sh` checks the branch NAME, and a mutant commit on `main` is still on `main` · control: an ordinary `HEAD` must still run, since this guard's first version fired falsely every round | check the branch name and not the commit |
| **G0.3r** | D0.3 | **a residue an honest commit has BURIED is still found** — the detector asks a RANGE bounded by a recorded clean point, never `HEAD` alone; `drive.sh` commits twice per round, so `HEAD` moves off the residue inside the round that made it · controls: `quiescent` (no residue anywhere ⇒ clean) · `cleared-after-repair` (a bound was recorded ⇒ clean) · `never-cleared` (no bound ⇒ the WHOLE history, never "clean") | ask `HEAD` only although a bound exists · record the clean point and discard the write · read an absent clean point as cleanliness |
| **G0.3r2** | D0.3 | **the loop asks the WIDE question** — `drive.sh`'s residue guard consults the detector, and a buried residue stops the round | the driver re-derives the narrow question for itself |
| **G0.3s** | D0.3 | **the act that CLOSES an incident is conditioned on the detector's verdict, and NAMES what it dismisses** — `buried-refuses` (the defect) · `partial-dismissal-refuses` (naming some is not naming every) · `head-refuses-even-when-named` (the escape may not eat the narrow control) · `unanswerable-refuses` (rc=2 WIDENS the refusal; the bound must not move) · controls: `clean-records`, `head-refuses`, `buried-dismissal-records` — a clear that refuses unconditionally is a stopped loop, not a stricter guard | decide on `HEAD`'s subject again · any `--dismiss` licenses the range · a named `HEAD` residue is dismissible · refuse without naming · read "could not answer" as clean |
| **G0.4** | D0.4 | **a** cold start ⇒ `never-fired` · **b** success ⇒ `exercised` · **c** **failure ⇒ still `never-fired`** · **d** survives restart · **e** unregistered ⇒ absent · **f** **a foreign build's ledger is not inherited** | default `exercised` to true |
| **G0.5** | D0.5 | **a** name-only registration **does not compile**, and fails with *"not enough arguments"* — not a typo · **b** nil refused at construction · **c** zero value unregisterable · **d** `Names()` derives from the map | add a name-only registration path |
| **G0.6** | the instrument | **no tripwire parked under `just tripwire`'s `unreachable-per-round` heading runs green in this round** — the parked entries that do not declare `livegate` are EXECUTED, and the gate reds if one of them actually observes something | park a deterministic gate under the heading (`g06-park-a-deterministic-gate`, and again on the index line) |
| **G0.7** | the instrument | **an index line that claims it was observed this round was observed** — the observer's verdict is EXECUTED in twelve directions (a real test; a `-run` matching nothing; fewer than declared; a declaration of zero; a SKIP; a SKIP honestly declared unreachable; an inflated and an unbounded declaration under `--skip unreachable`; a partial family both honest and short; a skipped SUBTEST; a test that FORGES `--- PASS` lines on stdout), and the executed block cannot route around it — including by TYPING a green claim, which is judged by the claim and not by the `->` glyph | neuter the count comparison · bypass it with a bare `go test` · make the wrapper swallow a RED · forge a green line with no glyph · return UNREACHABLE above the count check · count subtest skips · count the transcript instead of the report |
| **G0.8** | the instrument | **a bracketed teeth-name resolves to a runnable `<name>.sh` + `<name>.gate`, or the line says `NO RUNNABLE MUTANT`** — and a line that says so while the mutant exists is equally red | name teeth that do not exist · mark a runnable, certified mutant as having none |
| **G0.9** | the instrument | **a finding id cited anywhere in the tree has a row in `OPEN-FINDINGS.md` or `OPEN-FINDINGS-ARCHIVE.md`** (`ledgerFileNames`, `24LEDGER-P3`) — keyed on the row's FIRST COLUMN, not on the string appearing somewhere in the file; both ledger files are excluded from the citation scan itself, not just the live one | cite a dangling id in a script · cite one in a gate's `CONTRACT.md` |
| **G0.10** | the instrument | **every `PROMPT-PROVE` §3 tripwire resolves to a declared line in the recipe, by name** — `declaredIndex` is compared to the executed block in BOTH directions, counts included, and each of the five §3 properties must have a carrier (executed, or parked under a marker the recipe prints). The other scanners judge the lines that are PRESENT; this one judges the ones that ought to be | delete a §3 tripwire's observation · lower a five-member family's declared count to one · drop the only parked §3 entry |
| **G0.11** | the instrument | **an index line declares WHAT IT OBSERVES, not only its name and its count** — the `--run` selection, the `--pkg`/`--bin` route, the `--tags`, the `--skip` policy and whether the call is CONDITIONAL are all declared in `declaredIndex` and compared exactly; no two lines may select the same tests; a `--bin` line's binary must be compiled from the package it is declared about; a line's teeth must live in the unit its `--pkg` names. G0.10 asks *is the line there*; this asks *is it still about the same thing* | repoint a §3 tripwire's `--run` at its own neighbour · repoint one across packages · add an undeclared `--skip unreachable` · wrap an observation in a capability probe · name teeth from another unit · compile tripwire #1's binary from another package |
| **G0.13** | the verdict | **the round cannot emit `deterministic subset GREEN` without running the membership meta-gate G0.10** — the verdict calls `scripts/tripwire-membership.sh` unconditionally, coupled to `exit 1`, before the GREEN echo, and that script runs G0.10 against `./gates/D0/`. G0.10 catches every asymmetric obs-line deletion EXCEPT its own, because a set-membership checker cannot assert its own presence in the set that runs it; this gate makes G0.10's execution carried by the verdict itself, so deleting the `meta-gate-membership` obs line reds the round instead of retiring the check in silence. NOT a per-round tripwire and NOT in `declaredIndex` — a frozen structural check on the verdict, so it adds no line to the tower it terminates | delete the verdict's backstop call · replace its `exit 1` with `\|\| true` · make the backstop run nothing · repoint the backstop at a non-membership test |
| **G0.14** | the verdict | **the membership backstop the verdict trusts must observe that the meta-gate RAN, not trust an exit code** — `go test -run PATTERN` matching NO test exits 0 (24TRIP-P6), so an incomplete rename of `TestG10_EverySection3TripwireHasALine` made the r120 backstop certify vacuously while G0.13 stayed green (it compares the script’s text to its own constant, never asking whether a test of that name exists). This gate EXECUTES the backstop twice from the repo root: as it ships it must exit 0 (the control — which is also the referent check G0.11 gives obs lines and the backstop never had), and a temp-dir COPY with the test name substituted for one that resolves to nothing must exit NON-ZERO. Text-scanning for a run-count guard would be one more proxy, which is the class of check that produced the defect. Leaves the worktree byte-clean; NOT a per-round tripwire and NOT in `declaredIndex`, for G0.13’s reason | restore the exit-code-trusting one-liner (delete the run-count guard) · lower the guard’s threshold so a count of zero passes · count the package-level `pass` event instead of the test’s |

**No `Built` flag, no constant predicates, no test-only exports, no fake controls, no stray Python** — those
are `gates/antipattern/`, tree-wide and forever, not D0's.

## Three notes worth reading before building

**G0.1's number is on start→200, not on the clone.** A timeout covering the build has to be raised every time
the tree grows, and **a number that gets raised whenever it fails is not a gate.** Build takes what it takes.
**`/v1/status` must answer with no model runtime present** — status is skeleton-truth, not a model probe.

**G0.5 does not claim what it cannot.** An earlier draft said *"unconstructable, enforced by the compiler."*
**Go cannot make a nil handler a compile error.** `New("x")` won't compile — missing argument, that part holds;
`New("x", nil)` will, and G0.5b catches it at construction. The honest claim is **"the constructor is the only
door"**: the handler field is unexported, so no other package can build a `Capability`. Narrow, not absent.
Still decisively better than a startup check — a previous build *had* the startup check, and seven phantoms
shipped and were advertised to the operator before it ever ran.

**G0.2 and G0.3 each need both halves.** A rule that rejects everything passes "rejects a `gates/` diff." A
runner that flags everything passes "reports VACUOUS." **The second half is what makes the first mean
something** — and its absence is precisely the shape of the defect in G0.3's own calibration fixture.

## Done

1. gates green · 2. every gate has a **recorded red mutant** · 3. `/v1/status` shows D0's capabilities
`exercised` · 4. **the reviewer's mutant pass has run.**

**D0 has no LIVE gates** — that is a property worth keeping, and the reason D0 goes first. The first live gates
arrive with the sealed store (real Enclave) and the appliance track (real faults), both declared in
`docs/02-DELIVERABLES.md` now rather than discovered later.
