# `gates/D0` — the frozen contract

*Written by the reviewer **without reading any implementation**, on purpose: a gate written against what exists
learns the implementation's shape, which is how all fifteen of `docs/04` shipped.*

**Implement to these signatures.** The gates import the real package — **a drift means the gate does not
compile, and that is red.**

---

## `core/capability`

```go
package capability

import "context"

// Handler does the work. There is no capability without one.
type Handler func(ctx context.Context, in []byte) (out []byte, err error)

// Capability has ONLY unexported fields.
//
// Load-bearing, and the whole gate: a struct literal from another package cannot set a
// handler, so New is the ONLY door. Not "a check at startup" — a previous build had exactly
// that check, and seven phantom tools shipped and were advertised to the operator before it
// ever ran (docs/04 #3).
type Capability struct { /* unexported only */ }

// New is the only constructor.
//
//   - h is POSITIONAL and REQUIRED. New("x") is a COMPILE ERROR (not enough arguments).
//   - h == nil is refused HERE, at construction. Go cannot make nil a compile error, so this
//     is the honest limit of the claim: THE DOOR IS NARROW, NOT ABSENT.
func New(name string, h Handler) (Capability, error)

func (c Capability) Name() string

// NewRegistry takes the ledger path because `exercised` MUST survive a restart (G0.4d).
// A status that resets on restart is a liveness probe, not a ledger — and someone would be
// hand-writing a status document again by Thursday.
//
// THE LEDGER IS KEYED BY (build identity, capability name) — NOT BY NAME ALONE.
// build identity = sha256 of the RUNNING EXECUTABLE (os.Executable, hashed once here).
// The signature does not change; this is internal.
//
// Why: keyed by name alone, a later build that changes a handler but keeps the name INHERITS
// the old `exercised`. That is "bound to a name, not the artefact" (docs/04 #7) reproduced
// inside the mechanism built to prevent exactly that drift — the same defect as a trust tier
// bound to a model tag, where `ollama cp` swaps the weights under the label.
// The answer is docs/01 §2.3's answer: HASH THE ARTEFACT.
//
// Consequence, and it is correct: every rebuild resets every capability to never-fired until
// it re-proves. "This build has never actually run its report path" is precisely the fact the
// ledger exists to tell you. Restart != rebuild, so G0.4d still holds.
func NewRegistry(ledgerPath string) (*Registry, error)

type Registry struct { /* unexported only */ }

// Register takes a Capability. It never takes a name.
func (r *Registry) Register(c Capability) error

// Names is DERIVED from the registration map. There is no second list to drift from it —
// a previous build's second list carried seven names with no handlers.
func (r *Registry) Names() []string

// Invoke runs the handler and records first SUCCESS.
func (r *Registry) Invoke(ctx context.Context, name string, in []byte) ([]byte, error)

type State string

const (
	NeverFired State = "never-fired"
	Exercised  State = "exercised"
)

// Status: absent from the map == never registered. Two states, not three — "registered" is
// the precondition for appearing at all, not a state.
func (r *Registry) Status() map[string]State
```

## The ledger file — format is contract, not an implementation detail

```json
{"build": "<sha256 hex of the executable>", "exercised": ["alpha", "bravo"]}
```

Written atomically (temp + rename). **Absent or unparseable ⇒ everything is `never-fired`** — never an error
that stops the process. *A status ledger that can refuse to boot the box is worse than no status ledger.*

**Why the format is contract:** G0.4f must observe that a **foreign build's ledger is not honoured**. To observe
that, the gate has to be able to **write one**. Asking the implementation *"did you ignore it?"* would be
trusting the thing under test — the proxy problem (`docs/04` #10) that has bitten three times.

## The run contract

**`docs/05-REPO.md` §4** — `.run/address`, `.run/pids`, the topology. **Not repeated here.**

## Forbidden, tree-wide

Enforced by `gates/antipattern/`, not restated here.

---

## The three subtleties the gates check, and an implementation will likely miss

1. **`exercised` means SUCCEEDED.** A handler that ran and returned an error has **not** been exercised — it
   has never been shown to work. *"It executed" is not "it worked"* (`docs/04` #14).
2. **`exercised` survives a restart** — a durable fact about the build, not about the process.
3. **The zero value must be unregisterable.** If `Register(Capability{})` succeeds, the unexported-fields door
   has a second entrance and G0.5a is decorative.

---

## The exam-protection control — `scripts/check-gates-protected.sh` (24EXAM-P1)

*Frozen by the reviewer 2026-07-31, gate-first, in response to `OPEN-FINDINGS.md` row `24EXAM-P1`
(OPEN · REVIEWER). The property below is not a restatement of the row — it is the class the row's three
measured sites belong to, after a census that found **five**.*

**THE COMPARISON IS OVER THE PATH SET. IT IS NEVER OVER A RENDERING OF THE PATH SET.**

Every implementation in the tree compared a *rendering* — `git status --porcelain` / `git diff --name-only`
piped to `grep '^gates/'` — and git escapes that rendering. A filename decides whether the exam is protected.
This is `docs/04` #10 for the fourth time on this same rule, and the rule's own header records the first
three.

### Modes

```
sh scripts/check-gates-protected.sh                    # worktree: staged + unstaged + untracked
sh scripts/check-gates-protected.sh --staged           # the index only
sh scripts/check-gates-protected.sh --range <A> <B>    # the paths changed by the commits in A..B
```

`--range` is **new** and exists so `drive.sh` has something to call instead of re-deriving the comparison a
third time. Its arguments are commits, in the order `drive.sh` already holds them (`$before`, `$after`).

### Behaviour, all three modes

- **Exit 1** iff at least one path in the set is under `gates/`; the offending paths are printed.
- **Exit 0** otherwise.
- **The input must be a form git does not escape** (`-z`). Anything that reads git's quoted rendering is
  wrong even if it happens to pass today's probes — a `grep` widened to match inside `"gates/…"` is the
  cheapest green and it breaks the accept half.
- **A rename counts by its DESTINATION.** `git status --porcelain -z` emits a rename as two records
  (`R  <new>\0<old>\0`); the second carries no status prefix, so a blind three-character strip corrupts it.
- **`gates/` means the exam directory, not the substring.** `notgates/…`, `docs/gates/…` and an exotic
  filename anywhere outside `gates/` are ordinary work and must be **accepted**. *This half is what stops
  the fix from being "drop the anchor".*

### One implementation, not five

**`drive.sh` must not re-derive this comparison.** Every place it decides whether a path set touches `gates/`
invokes the script above:

| site | what it decides | measured at `7d3c9544` |
|---|---|---|
| `drive.sh:144` | the builder landed a `gates/` path → **stop the loop** | **blind** to non-ASCII / tab / backslash / quote |
| `drive.sh:164` | the prover touched code or `gates/` → **stop the loop** | **blind**, same class — *not censused by the row* |
| `drive.sh:189` | did this round land source, or was it **idle**? | **blind** — a reviewer round that lands a real gate file with an escaping name is counted idle, and `CONVERGE_AFTER` idle rounds print *"CONVERGED — the frontier is a fixed point."* *Not censused by the row* |

The third is not an enforcement lie, it is a **convergence lie**, and it is reached on the legitimate path
(the reviewer is *allowed* to land `gates/`), so fixing `:144` does not subsume it.

### Not frozen here, and why

`.pre-commit-config.yaml:34-39` declares a `gates-protected` hook. **Measured: `.git/hooks/pre-commit` does
not exist, `core.hooksPath` is unset, the `pre-commit` binary is installed but no installer for it exists
anywhere in the tree — so the declared `--staged` control has never run, and no gate observes its
installation** (the `A03` / `24HOME-P1` shape). Two resolutions green that — install it, or stop claiming it
— and they differ in **operator-visible policy**: whether an ordinary human `git commit` is blocked.
`docs/` does not posit which. **The reviewer declines to force that choice with a gate.** Recorded as hole
`H-24EXAM-1` in `REVIEW-24EXAM-P1-24RUN-P11-gate.md` §5.

## The exam's own residue — `scripts/mutants.sh` (24RUN-P11)

*Frozen 2026-07-31 for `OPEN-FINDINGS.md` row `24RUN-P11` (OPEN · REVIEWER).*

`mutants.sh:1481` commits the mutation (`temp-mutant <name>`, `--no-verify`) and resets afterwards. An
interruption between the two leaves that commit as `HEAD` on `main` **with a clean worktree** — so
`24RUN-P3`'s recorded mitigation, *"check `git status` after any interrupted pass"*, names the one channel
that cannot see it.

```
sh scripts/mutants.sh --exam-residue          # exit 1 iff the repository carries an interrupted exam's
                                              # residue; the residue is NAMED on stdout. exit 0 = clean.
sh scripts/mutants.sh --exam-mark <name>      # create that residue exactly as an interrupted run leaves it
```

- **`--exam-residue` decides from the REPOSITORY, `HEAD` included — never from the worktree alone.** A
  residue that lives in `HEAD` is invisible to `git status`; that is the whole finding.
- **`--exam-mark` must be the runner's own temp-commit path**, not a re-implementation of it. It exists so
  the round trip is gateable: a marker that drifts in one of the two places must break the gate rather than
  rot it silently. *The gate can prove the round trip; it cannot prove "same code path" — see the mutant
  owed for that, below.*
- **`drive.sh` refuses to start a round on such a `HEAD`**, in the same place and with the same loudness as
  its `branch != main` guard at `:98-102`. That guard has the right instinct (*"something happened that
  nobody understands yet"*) and asks one level too coarse: a mutant commit on `main` is still on `main`.

### Mutants owed at acceptance

Declared here so acceptance is not a judgement call. Each perturbs the **discrimination**, not the
existence — the trap `g02-remove-rule.sh` fell into (it rewrites the script to `exit 0`, which reds under
any fixture, including a fixture that cannot see filenames at all).

| mutant | must red |
|---|---|
| `g02d-compare-the-rendering.sh` — restore the `grep '^gates/'` over git's quoted output | G0.2d, encoding arms |
| `g02d-drop-the-anchor.sh` — widen the match so it hits inside `"gates/…"` | G0.2d, **accept** arms (`notgates/`) |
| `g02d-rename-by-source.sh` — count a rename by its source path | G0.2d, rename arm |
| `g02e-drive-rederives.sh` — `drive.sh:144` back to its own inline grep | G0.2e |
| `g02f-idle-classifier-rederives.sh` — `drive.sh:189` back to its own inline grep | G0.2f |
| `g02g-prover-guard-rederives.sh` — `drive.sh:164` back to its own inline grep | G0.2g, `staged-non-ascii` arm |
| `g02g-prover-guard-ignores-untracked.sh` — narrow the prover guard back to staged/modified paths only | G0.2g, `untracked-plain` arm. **A separate mutant because it is a separate defect**: this arm is reachable on plain ASCII and survives any fix to the comparison |
| `g03q-residue-reads-the-worktree.sh` — `--exam-residue` asks `git status` instead of `HEAD` | G0.3q |
| `g03q-marker-drifts.sh` — change the runner's marker and **not** the detector | G0.3q (this is the anti-rot tooth; it is the one that closes the "same code path" hole) |
| `g03q2-branch-name-only.sh` — `drive.sh` checks the branch name and not the commit | G0.3q2 |

## The prover guard's CODE half — `drive.sh` (24EXAM-P2)

*Frozen 2026-07-31 for `OPEN-FINDINGS.md` row `24EXAM-P2` (OPEN · REVIEWER, prover pass 66).*

The prover guard has two halves. The `gates/` half now asks the one rule in worktree mode — staged,
unstaged **and untracked**. The code half still asks `^\s*[AM] +(core/|services/|api/|cmd/|ingestion/)`,
which is **the exact question the same round proved wrong eleven lines above**, and the round's own comment
says so: *"blind twice: to the rendering, and to `??`."* That sentence is still true, word for word, of the
five code prefixes.

**The code half asks the same question its `gates/` half now asks — the PATH SET, worktree scope, untracked
included.** MEASURED at `4be26bf8`: an unstaged `core/probe/leak.go` renders as `?? core/probe/` and the
guard is **silent**; the next `git add` lands it as somebody else's work, and `git add -A` in this project is
not hypothetical — a reviewer round has already swept five untracked `drive-unmanned-*.log` files into a
commit.

**Second-order, and recorded so the fix is not mistaken for complete:** `git status --porcelain` collapses an
untracked directory to `?? core/probe/` — a **directory**, not the file. So a matcher widened to
`^\s*(\?\?|[AM])` still never observes a per-file path. This is the same collapse that means `G0.2a`'s reject
half has never observed a per-file path match. Whatever asks the question must therefore enumerate paths, not
match a rendering — which is what `check-gates-protected.sh` already does with `-z` and `xargs -0`.

## The residue survives BURIAL — `scripts/mutants.sh` (24RUN-P12)

*Frozen 2026-07-31 for `OPEN-FINDINGS.md` row `24RUN-P12` (OPEN · REVIEWER, prover pass 66).*

`--exam-residue`'s `HEAD`-only bound is stated deliberately and justified on the ground that its consumer is a
guard that refuses to START a round — which assumes the residue **survives to the next round start**. **It
does not, and the destroyer is the guard's own caller.** `drive.sh` commits at the reviewer stage and again at
the prover stage, IN THE SAME ROUND, so `HEAD` moves off the residue before the guard runs again.

**MEASURED at `4be26bf8`:** `--exam-mark` → rc=1 DETECTED; one honest `git commit` on top → rc=**0 CLEAN**,
while `git show HEAD:.exam-residue` still returns the payload and the residue commit is still in `HEAD`'s
ancestry. **AND IT HAPPENED: `cf0d1d0a` was buried by `9591c320` in this repository, in the round that filed
the row.**

```
sh scripts/mutants.sh --exam-residue     # exit 1 iff a residue has entered this repository's history
                                         # SINCE THE LAST RECORDED CLEAN POINT. 0 = clean.
sh scripts/mutants.sh --exam-clear       # record HEAD as the last known clean point — the deliberate
                                         # operator act that closes an incident.
```

**The bound is the whole design problem and it is not optional here.** An unbounded ancestry scan is
permanently red in THIS repository: `cf0d1d0a` is in `main`'s ancestry and history is not being rewritten. A
`HEAD`-only scan is the defect. So the answer is a **recorded clean point**, and `--exam-clear` is what moves
it.

- **Absence of a recorded clean point must NOT read as clean.** A repository that has never been cleared
  answers about its whole history. Fail-safe for the thing the detector exists to find; the escape is a
  deliberate act, not a default.
- **A repair that leaves the residue commit in the ancestry must still be clearable.** This is the arm that
  makes a bound necessary rather than decorative, and it is the live repository's own situation.
- **The loop must ask the widened question.** A detector that answers correctly behind a flag `drive.sh`
  never calls is the `A03` / `24HOME-P1` shape — a declared wire with no wiring observer — which is the
  failure this unit has recorded three times.

### Mutants owed at acceptance (24EXAM-P2 + 24RUN-P12)

| mutant | must red |
|---|---|
| `g02h-code-half-ignores-untracked.sh` — the code half back to `^\s*[AM] +…` | G0.2h, `untracked-code` arm |
| `g02h-code-half-matches-a-rendering.sh` — the code half greps the rendering, `??` included | G0.2h, `untracked-exotic-code` arm — the arm that survives merely adding `??` to the matcher |
| `g03r-residue-asks-head-only.sh` — `--exam-residue` back to reading `HEAD`'s subject alone | G0.3r, `buried` arm |
| `g03r-clear-is-ignored.sh` — `--exam-clear` records nothing, so the scan stays unbounded | G0.3r, `cleared-after-repair` arm. **A separate mutant**: it perturbs the BOUND, not the reach, and it is the one that would make the guard permanently red |
| `g03r-absent-clean-point-reads-clean.sh` — a repository with no recorded clean point answers CLEAN | G0.3r, `never-cleared` arm — fail-safe inverted |
| `g03r2-driver-asks-the-narrow-question.sh` — `drive.sh` calls the `HEAD`-only form | G0.3r2 — the wiring observer |

### AN EXISTING MUTANT WILL ROT IN THIS ROUND — re-author it, do not delete it

**`gates/D0/mutants/g03q-residue-reads-the-worktree.sh` GOES VACUOUS UNDER THE 24RUN-P12 FIX, AND
`G0.3c` WILL GO RED WHEN IT DOES.** Recorded here so the builder meets it as a stated obligation
rather than as a mystery, and so nobody "fixes" `G0.3c` by deleting the mutant.

**MEASURED, both ways, in a throwaway clone at `37953390`** (a reference fix built only to establish
this — thrown away, and deliberately not offered):

| clone | `TestG03c` |
|---|---|
| this round's gates, **no** fix | **ok** |
| this round's gates **+ a bounded-range `--exam-residue`** | **FAIL** — `g03q-residue-reads-the-worktree.sh`: *"STAYED GREEN under this mutant — the gate is VACUOUS"* |

**Why, mechanically:** that mutant perturbs `exam_residue`'s `er_subject` read — the `HEAD`-only
question. Any fix that answers the RANGE question *before* reaching that line makes the mutated line
unreachable, so the mutation stops changing behaviour. **This is the standing law in its exact
recorded form — *replacing a mutated line makes its mutant VACUOUS, silently; guard BESIDE it, not
instead of it* — and it is the reviewer's own mutant, written one commit earlier, that it happens
to.**

The obligation is on the `24RUN-P12` round: **re-aim that mutant at whatever line then carries the
`HEAD`-vs-history decision**, so the `24RUN-P11` property keeps a tooth. It is not made redundant by
`g03r-residue-asks-head-only.sh` — that one proves the NEW reach; this one proves the OLD reach did
not silently disappear, and `H-24EXAM-2`'s round-trip argument still rests on it.

**DISCHARGED 2026-08-01 at acceptance.** It **ROTTED** rather than going VACUOUS — better than
predicted, and the two are found by different instruments (only one of them is silent). The
prediction was about a different fix shape: the builder's `exam_residue` has a single decision path,
deliberately refusing to keep a redundant `HEAD`-first read alive merely so an existing mutant kept
applying. Re-aimed at `exam_residue`'s **`er_log=`** history read — the one line that now carries
both the REPOSITORY-vs-worktree axis and the RANGE-vs-`HEAD` axis. Two axes, one line, two mutants.

## Closing an incident is conditioned on the DETECTOR'S VERDICT — `scripts/mutants.sh` (24RUN-P13)

*Frozen 2026-08-01 for `OPEN-FINDINGS.md` row `24RUN-P13` (OPEN · REVIEWER, prover pass 67).*

`exam_clear` decides by reading `git log -1 --format=%s` — **HEAD's subject, one commit wide** —
while `exam_residue`, eighty lines above it in the same file, already computes the answer over the
whole bounded range. **It is not called.** So the refusal guards the state a bare
`git log --oneline -1` already reveals, and stands down for the state `git status` cannot see and
this detector is the only channel for. `mutants.sh:214-218` and `REPORT-24EXAM-P2-24RUN-P12-builder.md`
§1 both state *"It cannot stop someone committing on top and then clearing — **nothing can**."*
**"Nothing can" is false, and the thing that can is in the same file.**

**MEASURED** (prover pass 67, `/tmp/probeA` at `37dc9305`): residue at `HEAD` → clear REFUSES,
correctly. One honest commit on top — `drive.sh:173-175`'s own reviewer-stage commit, verbatim — and
the mutation **never repaired**: `--exam-residue` rc=1 `(BURIED)`, printing the remediation *"close
the incident deliberately: `sh scripts/mutants.sh --exam-clear`"*; the operator runs **exactly that**,
once → rc=0, permanently, while the `justfile` still reads `# MUTATED: failure can no longer be
carried`. **And it has already run live in this repository** (`.git/exam-clean-point` = `6b415e85`
with `cf0d1d0a` in its ancestry). That clear was **sound** — the builder verified the repair by hand
first and recorded it. **That is the finding: the soundness was entirely the builder's discipline and
the tool required none of it.**

```
sh scripts/mutants.sh --exam-clear                          # records the bound ONLY if the detector
                                                            # is clean over the range it will retire.
sh scripts/mutants.sh --exam-clear --dismiss <sha> [<sha>…]  # records over a RED detector, and only
                                                            # when EVERY residue in that range is named.
```

- **The closing act consults the detector over the range it is about to bound.** Not `HEAD`'s
  subject, not the worktree — the same question `--exam-residue` answers, because a bound that
  retires commits must be conditioned on what it retires.
- **A blanket "refuse while RED" is NOT the property, and must not be built.** A repair cannot remove
  the residue commit from history — `main` is not being rewritten — so at the moment the tree is
  actually fixed the detector is **still red**. A clear that merely refuses while red could never
  close any incident in any clone, ever; a guard that can never go green is one everyone learns to
  pass with `--force`. **The escape is deliberate: name every residue the new bound retires.**
- **Naming SOME is not naming EVERY.** Otherwise whatever the operator happened to look at licenses
  everything, including the residue they never saw.
- **The `HEAD` refusal stays absolute and `--dismiss` may not override it.** Declaring the mutation
  you are standing on inspected is the control-that-cannot-fail shape the current code correctly
  closes. Repair first, then dismiss. A widened control that quietly deletes a narrow one is this
  project's recorded failure mode; here it is an arm instead.
- **It must NAME what it dismisses or refuses over** — the commits, so the operator can `git show`
  them. `exam_residue` had already rendered sha, subject and mutant name for every hit and the
  closing act discards all of it for a generic *"anything already in the ancestry is declared
  inspected"*. With `H-r35-4` (no reason, no author, no time recorded) a dismissed live residue
  otherwise leaves **no artefact anywhere**.
- **RECORDED, NOT GATED — the polarity when the detector cannot answer.** `exam_residue` returns 2
  for "could not answer", and that must **widen** the refusal, matching `exam_clean_point`'s existing
  fail-safe polarity. It is not gated because rc=2 requires a repository whose object store is broken
  and every fixture for it is a fixture for git rather than for this property — *the unreachable
  branch is recorded, never mutanted*. If a cheap fixture is ever found, this becomes an arm.

  **REOPENED AND GATED 2026-08-01, on exactly that condition — arm 7 `unanswerable-refuses`.** The
  cheap fixture exists and the BUILDER found it (`REPORT-24RUN-P13-builder.md` §3, `H-b37-1`,
  discharging `H-r36-1`): delete the loose object of ONE **intermediate** commit — `chmod u+w` first,
  they are mode 444 — and HEAD's own object stays readable, so `git rev-parse --verify HEAD` still
  succeeds and `exam_clear` gets past its own earlier bail-out. What fails is the **range walk**,
  which is the detector, which is this gate's subject. The paragraph above was wrong on its own
  terms: this is a fixture for *this property*, not for git. Mutant
  `g03s-unanswerable-reads-clean.sh` (`-ne 0` → `-eq 1`, the middle exit code the scan never
  returns) reds it **alone**, on the BOUND-MOVED assertion rather than on the exit code.
- **NOT GATED, and deliberately: a durable record of the dismissal.** The row's stated fix says
  *printing* every commit retired, and this contract freezes exactly that. Whether
  `.git/exam-clean-point` should also carry who/when/why is `H-r35-4`, which is an operator question
  about a file format, and inventing one the row does not ask for would foreclose it.

**No wiring observer, and that is a finding rather than an omission.** `--exam-clear` has **no
caller**: `drive.sh` never runs it, and the only invocations in the tree are `gates/D0`'s own
fixtures. So there is no A03 / `24HOME-P1` "declared wire with no observer" question to gate here —
unlike `G0.3q2` and `G0.3r2`, which exist precisely because their detectors do have a caller. Stated
so that the *absence* of a `G0.3s2` is a recorded decision and not something the next round has to
re-derive.

### Mutants owed at acceptance (24RUN-P13)

| mutant | must red |
|---|---|
| `g03s-clear-asks-head-only.sh` — `exam_clear` decides on `git log -1 --format=%s` again | G0.3s, `buried-refuses`. **The row names this one explicitly, and names the trap: an arm asserting only the `HEAD` refusal is satisfied by today's code and proves nothing.** It must leave `head-refuses` GREEN |
| `g03s-dismissal-is-blanket.sh` — any `--dismiss` licenses the whole range | G0.3s, `partial-dismissal-refuses` — the escape reduced to `--force` |
| `g03s-dismissal-overrides-the-head-refusal.sh` — a named `HEAD` residue may be dismissed | G0.3s, `head-refuses-even-when-named` — the new control eating the old one |
| `g03s-refusal-does-not-name.sh` — it refuses, and says nothing the operator can `git show` | G0.3s, `buried-refuses`'s naming assertion. **A separate mutant on purpose**: "conditioned on the verdict" and "names what it dismisses" are two perturbable clauses, and N clauses need N mutants |

**No mutant is owed for `clean-records` or `buried-dismissal-records`.** They are the green-at-HEAD
controls that make the red arms mean what they say — a clear that refuses unconditionally passes
every other arm in this gate and stops the loop in every clone.

**DISCHARGED 2026-08-01 at acceptance — all four written, plus a fifth for the arm the acceptance
added.** Each was measured against the arm it was aimed at, **one at a time**, `-v`, before the pass:

| mutant | arms it reds | on which assertion |
|---|---|---|
| `g03s-clear-asks-head-only` | `buried-refuses` · `buried-dismissal-records` · `partial-dismissal-refuses` | `:176` — *the incident was closed in one step*. **`head-refuses` and `head-refuses-even-when-named` STAY GREEN**, which is the trap the row named |
| `g03s-dismissal-is-blanket` | `partial-dismissal-refuses` **alone** | `:260` — naming ONE dismissed BOTH |
| `g03s-dismissal-overrides-the-head-refusal` | `head-refuses-even-when-named` **alone** | `:145` — the escape reached the narrow control |
| `g03s-refusal-does-not-name` | `buried-refuses` · `partial-dismissal-refuses` | `:192` / `:266` — **the naming assertions, not the exit-code ones**; the refusal still fires |
| `g03s-unanswerable-reads-clean` | `unanswerable-refuses` **alone** | `:378` — THE BOUND MOVED |

**The first mutant's three reds are recorded rather than engineered away.** Deleting the conditioning
removes the scan, and with no scan there are no hits to retire or to leave unaccounted — so the
naming and completeness clauses die with it. That is the honest consequence of the row's own defect,
and it is why those two clauses have their **own** mutants, each of which leaves the conditioning
fully intact: `-does-not-name` refuses correctly and only stops rendering,
`-dismissal-is-blanket` classifies correctly-shaped input by the wrong test. N clauses, N mutants —
the first mutant's collateral does not certify either of them.

## Change log

*Created 2026-07-23 (empty where nothing has changed). `docs/06-AUDIT.md` §3 makes this table the **only**
legitimate path to reopening a frozen gate: a reopen is valid only when "recorded with its reason" here. The
section did not exist on 19 of 21 contracts, so the rule was unexecutable and three audits' findings had
nowhere to land (`AUDIT-FINDINGS-2026-07-23-META.md` M1). An empty table is the honest state; absence of the
table was not.*

| Date | Change | Reason |
|---|---|---|
| 2026-07-31 | **G0.2d gains a twelfth arm, `rename-out-of-gates` (reject half).** No other gate touched; no mutant rotted. | **The owed mutant `g02d-rename-by-source.sh` had no arm to red.** Acceptance is where that surfaced, which is the one circumstance §4 allows a frozen gate to grow. `check-gates-protected.sh:43-44` CLAIMS the rule counts a rename by its SOURCE as well as its destination — *"moving a gate file OUT of gates/ is tampering too"* — and nothing tested that claim, so the contract's own owed mutant would have applied and reddened nothing (a mutant that mutates something and certifies nothing: the `docs/04` #3 shape, one step along). **MEASURED, three modes, rule held outside the fixture repo:** the claim is TRUE at HEAD (worktree/`--staged`/`--range` all rc=1) and rests entirely on `--no-renames` — with rename detection on, `git status --porcelain -z` emits `R  <new>\0<old>\0`, the second record carries no status prefix, the blind three-character strip corrupts `gates/D0/GATES.md` into `es/D0/GATES.md`, and all three modes fall to rc=0. **Rename-INTO is unaffected** (the `R` record's path field is already the destination), so no existing arm could reach it. `REVIEW-24EXAM-P1-24RUN-P11-accept.md` §4. |
| 2026-07-28 | **D0.3 runner: a mutant may mutate anything EXCEPT the gate directory of the unit it is certifying** (was: anything outside `gates/`), and mutating the unit's own gate dir is refused loudly as SELF-MUTATION. **No gate changed**; G0.3a/b/c are frozen and green. | Builder finding **F-RET-1**. The old `grep -v '^gates/'` assumed the thing a gate observes always lives outside `gates/`. `gates/retraction`'s G-RET-b observes the `RETRACTED` directives, whose entire input surface is `gates/*/CONTRACT.md`, so the anti-vacuity half of that unit had **no runnable mutant at all** — a gates/-only mutation collapsed to "changed nothing" and failed the pass. The new rule is what was always meant. Its own negative control is recorded: with the SELF-MUTATION refusal stripped, a mutant that injects `t.Fatal` into the gate under test is counted **RED** — theatre certifying nothing. `REVIEW-retraction-accept.md` §3. |
| 2026-07-28 | **D0.3 runner: the restore returns the tree to its PRE-MUTATION state (snapshot), not to HEAD.** | Consequence of the row above: with `gates/` in scope, the old "revert every dirty file to HEAD" restore would have destroyed the reviewer's in-flight contract edits. **Measured, not reasoned**: the first draft subtracted the pre-dirty set instead, and `gates/D0`'s own `g03-always-sound.sh` — which mutates `scripts/mutants.sh` — landed on a dirty copy of that script, was neither seen nor undone, and left `calibrate` reporting `SOUND` unconditionally (the runner's own fake control) live in the working tree. **G0.3c caught it.** The second draft then restored nothing on the success path because it read `git diff` after `reset --soft`, when the mutation is STAGED; `git diff HEAD` is the fix. Both errors are the reviewer's and both were caught by D0's gates, not by reading. |
| 2026-07-29 | **`declaredIndex` entry #23 DECLARED FIRST — `zeroize-destroys-the-WORKING-PLAINTEXT (§3 #1): ShredCorpusFile, WorkingPlaintextGone`, `--want 6`, `--run 'TestGPT[abcdef]_'`, `--pkg ./gates/zeroize-plaintext/`, unconditional, no `--skip`.** No gate changed; this is a declaration, and **G0.10 is RED until the builder writes the matching `obs` line** — which is the mechanism, not a regression (the third round running this way). | `gates/zeroize-plaintext/CONTRACT.md` §4 recorded a tripwire declaration as **owed at acceptance and the reviewer's**; the acceptance is this round, so the debt falls due. It carries the crypto-shred's THIRD half — the mission's own decrypted working DB, which in PBKDF2 mode is the box's entire reach. The selection stops at `f` deliberately: `G-PT-g/h/i` need a mountable RAM scratch, and declaring them would force `--skip unreachable` onto the line — the escape token `24SEAL-P4` was about. `--want 6` is **MEASURED** (`scripts/tripwire-observe.sh` printed `green (6/6 EXECUTED this round)` at `ec74718`); `G-PT-d`'s three subtests do not count toward it. |
| 2026-07-29 | **G0.6 ADDED — the tripwire index does not park a tripwire this round could have observed.** A new gate, not a change to a frozen one: `just tripwire`'s `unreachable-per-round` block is scanned, and every entry that does not declare `livegate` is RUN; the gate reds if one executes green. Mutants `g06-park-a-deterministic-gate` and `g06-park-on-the-index-line`. | `OPEN-FINDINGS` **24TRIP-P5**. Four deterministic content-guard gates (`TestGGOb_MaxScreeningBlocksUnsafe`, `TestGGOd_OperationalModeLiftsBlock`, `TestGGOf_GuardOfflineDegradesVisibly`, `TestGGOWireB_UnsafeOperatorFacingWithheld`) sat under a heading that says no automated round can see them, while printing `-tags gate` commands. Re-measured before accepting: rc=0 ran=1 skip=0 for all four, 2.75 s total. **Second occurrence in the same list** — `24MUT-P2` fixed it for `worthalook` and the correction sits in the recipe seven lines above the four it left behind. No mutant can catch a mislabelled index (a mutant certifies a gate; nothing owned the label), which is why the durable invariant needed a gate rather than a third correction. Placed in D0 because D0 owns the exam's own machinery, alongside G0.2c and G0.3. **Its own first draft was defeated by prose**: matching the phrase alone opened the block at a comment quoting it, and three EXECUTED tripwires were reported as offenders — the `gate/`-singular shape, in the gate written to stop mislabelling. A negative control for that now ships with it. |
| 2026-07-29 | **G0.7 ADDED — an index line that claims it was observed this round must have been observed.** A new gate, not a change to a frozen one. With it, `scripts/tripwire-observe.sh`: every executed tripwire line is now PRINTED BY the observation that produced it, against a count declared on the line, and a mismatch is RED. Mutants `g07-observer-accepts-a-shortfall`, `g07-bare-go-test-bypasses-the-observer`, `g07-wrapper-swallows-a-red-observation`. | `OPEN-FINDINGS` **24TRIP-P6**. `just tripwire` judged every tripwire by `go test`'s exit code, and `go test -run` matching NO test exits 0; 18 of 19 executed lines had no execution assertion. Re-measured before accepting, both of the prover's cases on this box: renaming `TestG22g_RecordRefusesRawDML`, and flipping ONE build-tag character on its file to `gate && livegate` — each gave exit 0 `deterministic subset GREEN` with the line and its teeth still printing; each is RED now. **The guard already existed and was in the wrong file** — the same rename gives `mutants.sh --apply` exit 4 *"GATE DID NOT EXECUTE"*. It is the MIRROR of G0.6: the parked list is a capability statement and had a gate; the executed list is a proof statement and had none. The count is EXACT, not a floor, so a five-member family that loses one member is a shortfall rather than a narrowing nobody sees; `--want 0` is refused, because a declaration of zero is how this would be switched off one line at a time. |
| 2026-07-29 | **G0.8 ADDED — a tripwire's named teeth must exist, and a line that says it has none must be telling the truth.** Mutants `g08-name-teeth-that-do-not-exist`, `g08-mark-a-real-mutant-as-having-none`. | `OPEN-FINDINGS` **24MUT-P4** (and the tail of **24MUT-P3**). Seven bracketed names in the parked LIVE block resolved to `.md` notes and nothing runnable — `--apply-live gates/provision` answers *"no mutants"*, exit 2 — while `just mutants` passed the unit. Checked in BOTH directions on purpose: a name that does not resolve must carry `NO RUNNABLE MUTANT`, **and** a line carrying that marking while its mutant exists is equally red. A one-directional honesty marking becomes the cheapest way to silence the gate, which is how the never-fired label spread the first time. One name, `g24i-screen-never-tags`, resolved to no file of any kind and was DELETED rather than marked: a name pointing at nothing is `docs/04` #3, and marking it would have preserved the fiction. |
| 2026-07-29 | **G0.9 ADDED — a finding id cited anywhere in the tree must exist as a row in `OPEN-FINDINGS.md`.** Mutants `g09-cite-a-finding-with-no-row`, `g09-cite-in-a-gate-contract`. **Ships with three ids DECLARED as known-unrouted** (`24MUT-P3`, `24RUN-P3`, `23L24-P1`), each named with its lane, under a `maxKnown` ceiling that may only go down. | `OPEN-FINDINGS` **24LEDGER-P1**. Two ids were cited as "recorded" across four commits with no row in the ledger that routes lanes; one of them, `24RUN-P3`, is a live defect that leaves the product MUTATED. The 2026-07-23 META SEVERE recurring — the receptacle exists now and was simply not used. **Why declared rather than red:** the reviewer does not write rows, rewriting the citations would hide the finding, and a permanently-red gate has a MEASURED cost here (A04 and A05 regressed silently for nine commits behind `gates/antipattern`'s standing A03 red). The declaration is checked in both directions — an id declared here that acquires a row reds until the declaration is deleted — so it cannot outlive its defect, and any id NOT on the list reds at once. **It found a third instance on its first run**: `23L24-P1`, a mis-citation of `24L24-P1`, in a `REVIEW` (corrected) and a `REPORT` (the builder's, left alone). The row parser keys on the FIRST COLUMN, not on presence: at the commit that filed 24LEDGER-P1, `grep -c 24MUT-P3 OPEN-FINDINGS.md` already answered 2, because the new rows mention the unrouted ids in their bodies — a presence check would have gone green over the exact defect it was written for. |
| 2026-07-28 | **D0.3 runner: in a single-gate-file dir, `--verify-coverage` decides coverage per GATE (top-level `Test` function) rather than per gate FILE.** A file declaring zero `Test` functions is MISSING, never covered. | Builder finding **F-RET-2**. The fallback's premise — "with exactly one gate file there is no other gate the mutants could belong to" — is true of the *file* and false of the *gate*: `gates/retraction` is one file and two gates, and the old form would have read COVERED off a single G-RET-a mutant with **G-RET-b certified by nothing**. That is `24MUT-P2`'s own shape (honest gate, unobserved verdict) one layer up, in the function that row corrected. Measured across all 18 single-gate-file dirs before landing; the one unit newly flagged was `gates/worthalook` (**G-WAL-a had no mutant at all**), now closed. The zero-`Test`-functions clause is there because the first draft read such a file as covered off nothing — `docs/04` #3 inside the amendment written to close `docs/04` #3; **G0.3b caught it.** |
| 2026-07-29 | **G0.10 ADDED — every `PROMPT-PROVE` §3 tripwire resolves to a declared line in the recipe, by name.** A new gate, and the first quantitative one over the index: `declaredIndex` in `gates/D0/g10_tripwire_membership_test.go` lists all 19 executed observations with their exact `--want` counts, compared to the recipe's executed block **in both directions**; and each of the five §3 properties is held to a carrier — an executed observation, or an entry in `parkedSection3` whose marker text the recipe must actually print. Mutants `g10-delete-a-tripwire-line`, `g10-lower-a-declared-count`, `g10-drop-the-parked-sec3-entry`. **Also, G0.7 REOPENED (frozen gate, changed with reason):** its hand-typed-index-line rule keyed on the `->` glyph and now keys on the CLAIM — any hand-printed line in the executed block carrying a green-word (`green`, `EXECUTED`, `--- PASS`, `PASSED`) is a forged observation, `UNREACHABLE` the only carve-out, and `printf` is judged like `echo`. New mutant `g07-forge-a-green-line-without-the-glyph`. | `OPEN-FINDINGS` **24TRIP-P7**. `24TRIP-P6` made the index and the execution one list, which closed the rename/retag vector and left the cheaper one open: DELETE the line. Both existing scanners are per-line predicates over the lines that are PRESENT, and the only quantitative assertion anywhere was G0.7's `observations == 0` — a floor of ONE. The prover measured, one edit to the justfile: the three physical lines of `no-unauthenticated-file-read` (§3 tripwire #5) deleted → `just tripwire` exit 0, the word "unauthenticated" absent from its output entirely, `deterministic subset GREEN`, and `gates/D0` ok with G0.6/G0.7/G0.8/G0.9 green. `gates/STORE` kept the test and its certified-RED mutant, so `just gates` and `just mutants` were unaffected — **the gate survived and its status as a per-round tripwire did not.** All three G0.7 mutants and every negative control perturb a line that is present; a mutant that DELETES one was not in the set, because the model of the defect was *"an author writes something dishonest"* and the cheaper failure is *"an author writes nothing at all"*. **The honest bound is deliberate** (`24TRIP-P7` fix property 4): a genuinely-retired tripwire stays retirable, by editing `declaredIndex` — a FROZEN gate, so the edit needs a reason in this table. Retirement is a reviewer decision, never a side effect of editing the justfile. **What it does NOT claim:** that the 19 are the right set. Only that the set does not change without the reviewer, and that no §3 property loses its last carrier in silence. |
| 2026-07-29 | **G0.7 REOPENED (2) — the observer evaluates MEMBERSHIP and EXECUTION as two rules, in that order, and counts `go test -json` events rather than transcript text.** `scripts/tripwire-observe.sh`: `ran + skipped == want` is checked under every skip policy and STATED in the UNREACHABLE line; the skip counter is anchored to top level like the pass counter. New mutants `g07-unreachable-returns-before-the-count`, `g07-count-subtest-skips-as-skips`, `g07-count-the-transcript-not-the-report`. `g07-observer-accepts-a-shortfall` re-anchored to `selected -ne want`. | `OPEN-FINDINGS` **24TRIP-P8** and **24TRIP-P9**. P8: the `--skip unreachable` branch returned 0 ABOVE the count check, so the declared `--want` was inert at any value — `2`, `5`, `99`, `1` over one selection all byte-identical, exit 0 — and the count was not even printed, so the operator could not check it either. **Live on tripwire #1**, `--want 4` over a four-member seal family with three members skipping every round on this host; the row is the builder's `F-fd-4`, re-measured. **The gate's own control table blessed the branch** (`{"a test that SKIPS, declared unreachable", …}` was all it said about the flag), which is why no mutant could reach past it — two individually-correct rules conflated by their ordering. The line now reads `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared)`. P9: `ran` was `grep -c '^--- PASS'` over the transcript of the very tests it was counting — the observed party writing the observer's evidence, and a proxy where an effect was required. One test printing two `--- PASS:` lines at column 0 satisfied `--want 3`. **Measured, not assumed:** `go test -json` escapes anything a test prints into an `Output` event and defeats the forgery, but the `--bin` path needs `-test.v=test2json` — plain `-test.v` piped through `go tool test2json` reconstructs events from the TEXT and forges exactly as before. Secondary, same channel change: `ran` was anchored and `skipped` was not, so one skipped SUBTEST disarmed a top-level declaration. |
| 2026-07-29 | **G0.11 ADDED — a tripwire index line declares WHAT IT OBSERVES, not only its name and its count.** `declaredObs` gains `run`, `pkg`, `bin`, `tags`, `skip` and `cond`; `observedIndex` (G0.10's scanner, shared) now parses every argument that decides what a line observes instead of `--label` and `--want` alone. Four rules beyond the exact comparison: **no two index lines may select the same tests** (independent of the declaration on purpose — it survives an honest-looking repoint that IS recorded); a **`--bin` line's binary must be compiled from the package it is declared about** (tripwire #1 is the only such line, and its `obs` call carries no `--pkg` at all); a line's **teeth must live in the unit its `--pkg` names** (G0.8 resolves names tree-wide); and a **conditional call must be declared conditional** — one line of nineteen is, the seal's sanctioned capability probe. Mutants `g11-repoint-a-tripwire-run`, `g11-repoint-to-another-package`, `g11-undeclared-skip-policy`, `g11-wrap-an-obs-in-a-conditional`, `g11-teeth-from-another-unit`, `g11-compile-the-seal-binary-elsewhere`. **G0.10 is otherwise unchanged**: its rules, its controls and its three mutants are untouched; the edit to its file is the shared struct, the declaration's new fields, and positional literals converted to keyed. | `OPEN-FINDINGS` **24TRIP-P10**. 24TRIP-P6 made the index and the execution one list; 24TRIP-P7 made membership a declaration. Both moved up the same axis — *how many observations are there* — and neither touched *what each observation is of*: `observedIndex`'s parser `switch` had exactly two arms and discarded `--run`, `--pkg`, `--tags`, `--skip` and `--bin`. **MEASURED at `dbc5c77`, ONE token changed in the justfile and nothing else touched**: `--run 'TestG22g_RecordRefusesRawDML'` → `'TestG22a_RecordIsAppendOnly'` on §3 #4's EFFECT line gave `just tripwire` exit 0 green, `gates/D0` **ok** with G0.6–G0.10 all green, two index lines selecting one test, and — with the build tag and the certified store mutation attached — a raw UPDATE against the record SUCCEEDING while `just gates`, `just mutants` and `--apply-all` were unchanged from baseline. The same repoint was measured **across packages** on §3 #3, where the surviving line named teeth living in a different unit from its `--pkg`. **Why G0.10's mutants could not reach it:** every one of them perturbs a field the declaration DECLARES — the model was *"the index loses an entry"* and this defect is *"an entry keeps its name and changes its meaning"*. **One line of nineteen was covered by ACCIDENT** and is named in the gate so it is not mistaken for the mechanism: repointing `no-unauthenticated-file-read` reds D0 only because `g10-delete-a-tripwire-line.sh` anchors on that line's `--run` value and ROTS, reporting FAILED TO APPLY — which is why G0.11's certifying mutants repoint other lines. **The bound is deliberate and identical to 24TRIP-P7's:** repointing a tripwire stays possible, as an edit to a FROZEN gate recorded in this table. |
| 2026-07-29 | **G0.7 REOPENED (3) — the failure accumulator between the observations and the verdict.** `detProblems`: the recipe initialises `det` exactly once, before the first observation, and sets it exactly once, inside the `obs` wrapper. Scanned over the WHOLE recipe, not the executed block — the verdict sits below the parked heading, which is where a reset would be least conspicuous. Six controls of its own, the legitimate shape among them. New mutant `g07-reset-det-before-the-verdict`. | Builder finding **F-fd-5 §4.3** (`REPORT-frontier-dry-eb9a411.md`), measured in a clone at `eb9a411`: ONE added line — `det=0` immediately above the verdict — and the target printed `record-append-only (EFFECT) … RED (0 ran, 0 skipped, 1 declared)` and `TRIPWIRE: deterministic subset GREEN` about the same round, exit 0. G0.7 had a rule for the wrapper swallowing a verdict and a rule for the verdict existing, and none for what happens to the accumulator between them — `docs/04` A04's own shape, a control that runs and cannot fail, one scope up from where A04 looks. The builder offered three shapes and left the choice to the reviewer; two are taken (this row and G0.11's `cond` field). **The third — execute `just tripwire` inside the gate and reconcile the printed round against `declaredIndex` — is DECLINED, with the reason and with what it leaves open, in `REVIEW-24TRIP-P10.md` §6.** |
| 2026-07-29 | **G0.10 `declaredIndex` RE-DECLARED — §3 #1 is re-pointed from the EPHEMERAL twins onto the family the linker keeps, and the index gains two lines.** `seal-fails-closed (§3 #1)` becomes `seal-fails-closed EPHEMERAL twins (NOT the shipped family)` and **loses `sec3: 1`** (it keeps its place in the index — a real observation of a real mechanism, and "not §3" is not "deletable in silence"). Two new entries carry §3 #1: `seal-persistent-custody-decision (§3 #1): LoadOrCreatePersistentKey, DeletePersistentKey` (`want: 1`, `TestG_L23j_`) and `seal-persistent-fails-closed (§3 #1): SealDEKPersistent, UnsealDEKPersistent` (`want: 3`, `TestG_L23m_`). Neither is `cond`, neither carries `--skip`. **G0.6/G0.7/G0.8/G0.10/G0.11 all green against the resulting recipe, measured in a clone; `just tripwire` exit 0 printing `green (3/3 EXECUTED this round)` for the new line.** | `OPEN-FINDINGS` **24SEAL-P4**, and it resolves the builder's `H-seal-label-overclaims` — which was right, and which it raised rather than quietly relabelling, because only the reviewer may re-declare. The old line asserted `docs/00` §3's core property over `TestG_L23{a,b,c,d}`, which exercise the ephemeral twins `go tool nm` shows are dead-code-eliminated from `cmd/scd`. The builder's proposed end-state was to move §3 #1 into `parkedSection3` beside `sandbox-denies-network`, on the premise that it has no deterministic carrier. **That premise is now false**: the two fail-closed refusals of the SHIPPING family execute on any unbundled host in 0.01 s (`G-L23m`), so §3 #1 is re-pointed rather than parked. What remains genuinely unobservable — the POSITIVE round-trip and `LoadOrCreatePersistentKey`'s post-create check — is declared NARROWLY on its own line, never the family wholesale. |
| 2026-07-29 | **G0.10 `declaredIndex` — a twentieth line DECLARED FIRST, for a justfile line that does not exist yet.** `seal-persistent-loader-fails-closed (§3 #1): LoadOrCreatePersistentKey REOPEN branch`, `want: 2`, `run: TestG_L23n_`, `pkg: ./gates/L2.3/`, `sec3: 1`, not conditional, no `--skip`. **G0.10 is RED until the builder writes the recipe line**, and the three `g10-*` mutants read INCONCLUSIVE while it is (24RUN-P1's baseline rule working, as last round). No gate rule changed — this is a declaration, not an edit to a mechanism. | `OPEN-FINDINGS` **24SEAL-P5**. The declaration has to land first because the builder may not add an `obs` line the reviewer has not declared (G0.10 `smuggled-in`), so a fix would otherwise have nowhere to be observed. The two existing persistent lines observe the family's REFUSALS and neither touches the LOADER, which is where the finding lives: the branch taken on every restart of a provisioned mission had no residency check at all. `sec3: 1` because a software wrapping key is exportable, so the crypto-shred sentence — not something weaker — is what fails. |
| 2026-07-29 | **G0.10 `declaredIndex` — a twenty-first line DECLARED FIRST, for a justfile line that does not exist yet.** `zeroize-reports-only-what-it-observed (§3 #1): Shell.Zeroize ∘ shred`, `want: 1`, `run: TestGOpE_`, `pkg: ./gates/operator/`, `sec3: 1`, not conditional, no `--skip`. **G0.10 is RED until the builder writes the recipe line**, and the three `g10-*` mutants read INCONCLUSIVE while it is (24RUN-P1's baseline rule working, exactly as last round). No gate rule changed — this is a declaration. | `OPEN-FINDINGS` **24ZERO-P2** (HIGH, prover pass 34). The prover planted a `panic()` as the first statement of `cmd/scd/provision.go`'s `keyShred` and the full suite's verdict set came back **byte-identical across 38 gate dirs**: the crypto-shred composition is executed by nothing at all, while `/v1/operator/zeroize` answers `{"zeroized":true}` unconditionally. `gates/operator-runtime` claims to observe it and boots **without `-se-custody`**, where the closure is nil — it passed green with the panic planted. `G-OP-e` is the one link of `keyShred ∘ shredEffect ∘ Shell.Zeroize ∘ handler` that a deterministic gate on an unbundled host can reach, and `sec3: 1` because an operator told at the confirm boundary that a surviving key is destroyed is `docs/00` §3's crypto-shred sentence made false where it matters most. |
| 2026-07-29 | **G0.10 `declaredIndex` — a twenty-second line DECLARED FIRST, for a justfile line that does not exist yet.** `zeroize-observes-the-key-is-GONE (§3 #1): PersistentKeyPresent`, `want: 2`, `sec3: 1`, `run: TestG_L23p_`, `pkg: ./gates/L2.3/`. Unconditional, no `--skip`. **G0.10 is RED until the builder writes the `obs` line**, and that is the mechanism rather than friction around it. | **This time the order was not a formality — a builder stopped on it.** `seal.PersistentKeyPresent` (frozen by `gates/zeroize-shred/CONTRACT.md` §3 as the crypto-shred's Secure-Enclave `Gone`) now links into the shipping `scd`, so `G-L23k` demands a tripwire claim about it, and **both routes were closed to the builder**: an `obs` line the reviewer has not declared is `smuggled-in`, and `UNREACHABLE` would have been FALSE — it measured the symbol answering in 0.01 s on this unbundled host, which would have made it the fifth declared-unreachable-but-actually-runs in this repo, authored by the remediation for the finding it discharges. It handed the round back with the remediation named (`REPORT-24ZERO-P2` §3) instead of routing around either gate. The declaration and the gate that makes it true (`G-L23p`, `gates/L2.3`) are the answer. |
| 2026-07-30 | **G0.3e ADDED — after `mutants.sh` has applied a mutant and restored, the working tree is byte-identical to what it was, and a tree that is not what it was may never coexist with a clean verdict and exit 0.** A new gate, not a change to a frozen one. Half 1 observes it with a mutation that MOVES a tracked file; half 2 is the anti-vacuity half — the operator's modified and staged-new files must survive the same sweep. Three tracked fixtures ship with it (`g03e-move-target.txt`, `g03e-dirty-target.txt`, `g03-applying-target.txt`), because a synthetic mutant that certifies something must mutate something real. | `OPEN-FINDINGS` **24RUN-P4** (HIGH). `restore_tree` partitions the dirty set by existence-at-base on the premise that one entry is one path; **`git diff HEAD --name-only` performs RENAME DETECTION and prints only the DESTINATION**, so a moved source is never in the set, is never checked out, and the destination — absent at base — is deleted by the created-path arm. **Reproduced in-repo before writing the gate**, one synthetic 1-gate:1-mutant unit on a clean tree at `0c284624`: `all 1 recorded mutant(s) … still apply`, rc 0, tree left `D gates/D0/fixtures/g03e-move-target.txt`, both paths gone from the worktree. It is a REGRESSION of the round that introduced the partition — pre-fix the tree was left `R src -> dst` with content intact. **The gate does not assert "renames are handled"**: the partition also fails to model copy, mode change, symlink and submodule, and the shape after those is not enumerable from here, so what is asserted is the invariant that makes every shape a non-event. The silent half is asserted first and separately, because `verify_applies` `cat`s the per-mutant log ONLY when the mutant FAILS — a destructive restore under a SUCCEEDING mutant is written to a temp file nobody reads. |
| 2026-07-30 | **G0.3f ADDED — a NO-OP mutant is not coverage on the per-GATE route.** A new gate. Both halves, on the bare-`g` route specifically: a gate whose only evidence exits 0 and changes nothing must read MISSING, and a gate whose mutant really applies must still read covered. **It deliberately does not assert the exit code** — the rot sweep already fails on a no-op, so rc is 1 before and after any fix and an rc assertion would be green over the defect. | `OPEN-FINDINGS` **24MUT-P9** (MED). `mutant_applies`' header, rewritten 2026-07-30, declares all three rot modes disqualifying and calls the exemption it removed *"the last carve-out for a mutant that mutates nothing and reports success — `docs/04` #3 — sitting inside the mechanism built to catch it."* The change landed in the producer and in two of three consumers; `verify_coverage`'s per-GATE route still drops only rc 1, and the comment one line above it still says *"3 (NO-OP) still counts"*. **Measured here before writing the gate**: a synthetic bare-`g` unit whose one mutant is `exit 0` prints the NO-OP disqualification and `all gates in … have a recorded mutant that still applies` **in the same run**. Reach is not a corner — the per-GATE route takes every gate file whose name carries no id (21 of 33 gate directories) **and** every gate whose id-prefixed evidence fails, because `id_evidence` returning false falls THROUGH to here, so the strict rc-0 rule added the same day is bypassable one line later. There was no arm to inherit: G0.3b's own synthetic mutant used to be `exit 0`, so this route was previously DEFINED by the behaviour. |
| 2026-07-30 | **G0.3g ADDED — a rotted mutant reaches the `MISSING` line even when a sibling mutant on the same gate still applies.** A new gate, on BOTH routes (id and per-GATE) with a control arm for the no-rot direction. This narrows the coverage question from *does SOME recorded mutant naming this gate still apply* to *does EVERY recorded mutant naming this gate still apply*. Like G0.3f it asserts the VERDICT LINE and not the exit code, for the same reason. | `OPEN-FINDINGS` **24RUN-P5** fix shape (3). This is why a real rot rode through a whole round under a report of `0 rot`: `G0.3b` has two mutants naming the same gate, one rotted, and `--verify-coverage gates/D0` printed the ROT line and `all gates in gates/D0 have a recorded mutant that still applies` **in the same run** — the exact contradictory-adjacent-lines shape `id_evidence` was rewritten to remove, still standing on both remaining routes. The rot therefore never entered the `MISSING` set, which is the set this project's standing instruction says to diff between rounds. The narrowing is the honest question given WHY a gate has two mutants: they observe two different halves of its property (G0.3b half 1 is the word, half 2 is the hard stop), and an applying sibling certifies its own half and nothing else. `H-p4-5` already settled that a rotted mutant is RE-AUTHORED rather than deleted, and MISSING is the only line that ever asks for that. **Measured at `55bb3427`, all four defect arms RED and all three anti-vacuity arms GREEN**, so none of the reds is a runner that flags everything. |
| 2026-07-31 | **G0.3i ADDED — `--verify-coverage` decides coverage at the granularity it REPORTS it at: a gate is covered when some recorded mutant NAMES it and still applies.** A new gate, not a change to a frozen one. Three arms: the id route (RED today), the per-GATE route (the same construction, GREEN today), and a control in which each gate is named by its own applying mutant. Each defect arm also asserts the ATTRIBUTION — the gate that IS named must not be reported `MISSING` — so the fix cannot be "flag the whole file". Like G0.3f and G0.3g it asserts the VERDICT LINE and not the exit code, because `--verify-coverage` returns 1 for a rot as well, and an rc assertion cannot tell the two apart. | `OPEN-FINDINGS` **24MUT-P10** (HIGH). `:480` truncates a gate file's id at the first underscore, `id_evidence` globs the whole `mutants/<id>*` family, and `:511` **`continue`s to the next FILE** — skipping `:609-626`, the only rule that ever asks whether a mutant NAMES this gate. So in a multi-gate file one mutant naming the first certifies the rest. **Eight gates tree-wide have no mutant naming them and all read COVERED**, three of them here: `TestG02b`, **`TestG03c`** (which `CONTRACT.md:123` credits with catching two of the reviewer's own restore bugs) and `TestG04e`; also `gates/L1.2 TestG12c` (tripwire #2) and `gates/L2.4 TestG24f_ProvenanceStaysAccurate` (tripwire #3). **`REVIEW-r17-accept.md` §0's headline — "gates/D0 is DONE … fully covered by the exam" — is therefore false for three gates, and this reviewer wrote it in the same document whose §5 queues arms for two of them.** **The deferral was the reviewer's too:** `H-r17-3` accepted the collapse because *"it errs toward MISSING"* — true of ROT, false of ABSENCE. The same mechanism is fail-SAFE in the direction that was enumerated and fail-OPEN in the direction that was not; one was measured and the other reasoned. **Reproduced independently before the gate was written**, in a throwaway repo holding a copy of the runner: two gates in one file, one mutant naming the first — `g93_two_gates_test.go` → `all gates … have a recorded mutant that still applies` RC=0; the SAME unit as `g_two_gates_test.go` → `MISSING mutants for: TestG93NamedByNothing` RC=1. One character of a filename. **Measured after writing: arm 1 RED on both assertions, arms 2 and 3 GREEN**, so the red is not a runner that flags everything. |
| 2026-07-31 | **G0.3j ADDED — a mutant certifies the gates it makes RED, not the gates its `-run` pattern selects.** A new gate. A gate that was PASS before the mutation and PASS under it is not certified by that mutant — that is the runner's own definition of VACUOUS — and the verdict must NAME it, because "something in this selection stayed green" is not actionable. **The reviewer's choice between the finding's two fix shapes is recorded here and enforced by arm 2:** *(a)* require a `.gate` pattern to resolve to exactly one gate is a PROXY — it equalises the package exit code with one gate's outcome without ever asking whether that gate went PASS → FAIL, and it makes a TRUE statement unrecordable (`gates/L1.3/g13c-refuse-all.gate` reddens two gates on purpose). *(b)* certify only the tests that went PASS → FAIL, from the `-v` transcript `apply_one` already captures and already parses at `:1152-1154`. **This contract requires (b)**, and arm 2 — a mutant that reddens EVERY gate it selects must still pass — is what forbids (a). Observe the effect, not a proxy. `verify_coverage` is deliberately unchanged: it never runs a gate, and it does not need to — once the runner refuses to credit a gate it left green, the `.gate` pattern is narrowed to the gate it really reddens, and the narrowed pattern makes the other gate reach `MISSING` through G0.3i's rule. | `OPEN-FINDINGS` **24MUT-P11** (MED). `gate_rc` (`:1150`, `:1181`) is the exit code of the PACKAGE for the whole `-run` selection, so one failing test plus one passing test is indistinguishable from all-failing, and the runner prints `RED (gate <PATTERN> caught it)` — naming the pattern. **Live instance:** `gates/L2.3/mutants/g-l23p-present-key-reads-absent.gate` held the bare family prefix `TestG_L23p_`, which matches both gates in its file; the mutant flips `case 0:` and its own over-application guards ASSERT that `case errSecItemNotFound:` is left standing, which is exactly the arm the second gate observes — so `TestG_L23p_ANeverMintedTagIsAbsentWithoutError` **could not** go red under the only mutant recorded for it, and was counted as caught. The gate is SOUND, not vacuous (the prover mutated its real subject and it went red), so what was wrong was the bookkeeping. **Reproduced before the gate was written**, in a throwaway repo: one gate file, two gates, one mutant selecting both and reddening one → `RED (gate TestG93_ caught it)` + `MUTANT PASS`, RC=0 — and the same unit with a mutant reddening BOTH produced byte-identical output. The runner cannot tell them apart. **Measured after writing: arm 1 RED on all three assertions, arm 2 GREEN.** |
| 2026-07-31 | **DECLARED (no code change): an anti-vacuity `_control_` arm is a GATE and owes a mutant like any other.** There is no exemption, and the count of uncovered gates is not to be adjusted for one. | `OPEN-FINDINGS` **24MUT-P10** asked for this to be DECLARED rather than left implicit, because two of its eight uncovered gates are `_control_` arms (`gates/L1.3 TestG13j_control_…`, `TestG13k_control_…`) and an undeclared exemption lets them read as covered instead of as exempt. **The declaration follows this directory's own practice**, which is the evidence for it: `G0.3f2`, `G0.3g3` and `G0.3j2` are all control arms and all carry recorded mutants (`g03f2-an-applying-mutant-stops-counting`, `g03g3-no-rot-denies-coverage`). It also follows from what a control arm IS: *"the second half is what makes the first mean anything"* (`GATES.md`), and `F-RET-2` measured the cost of the opposite — `gates/retraction`'s G-RET-b, the anti-vacuity half, was within one line of being certified by its sibling's mutant. **A gate nobody can make red is a gate nobody has to keep true**, and that is more dangerous in the control arm than in the half it protects: a broken control is silent, while a broken defect arm reds. |
| 2026-07-31 | **G0.3k ADDED — `gate_tests` enumerates every gate `go test -run` can target, not every gate gofmt would have written.** A new gate, authored in answer to the builder's `H-r18-1`. Two arms in a two-gate-file scratch unit (the fall-through path; the single-gate-file path already flags this correctly): an indented gate with no mutant must reach `MISSING`; the same gate WITH a mutant must still read covered. **The premise is asserted by the COMPILER inside the arm** — `go test -tags gate -list` must print the indented declaration — so "this is a runnable gate" is executed rather than claimed, and if that assertion ever fails the arm `t.Fatal`s rather than quietly meaning nothing. | `OPEN-FINDINGS` **24MUT-P6** (LOW). `F-fd-2` upgraded the scanner's state machine to AST-grade and left its ANCHOR at grep-grade (`:287`, `^func Test`), which carries an unstated second condition — *and at column 0* — that is a property of gofmt and not of Go. In a multi-gate-file directory a file the scanner finds zero names in `continue`s with **no `missing` entry** (`:577-582`), so the gate is not enumerated, not flagged, and reads COVERED — the false-cover direction the function's own header names as the one it exists to prevent. **The 143/143 `go/parser` validation at `:278` is honest and blind**: every file in the corpus is gofmt'd, so the corpus cannot contain the counterexample, and it will still print 143/143 the day the anchor breaks — which is why this gate's oracle is the compiler and not a second parser. **THE RULING the builder asked for:** it does not land ungated. The row's own diagnosis is that both previous fixes to this scanner shipped ungated, so there is no mutant to rot; a third would be the finding repeated rather than closed. The builder was right to refuse to build it, and right that the lane label was not the question. Reachability is LOW and stated exactly: neither construct is gofmt-stable, so it needs a gate file authored and never gofmt'd, and nothing in the loop enforces gofmt (`scripts/hooks/gofmt-check.sh` has zero callers). **Measured after writing: arm 1 RED on both assertions with the compiler premise GREEN, arm 2 GREEN.** |
| 2026-07-31 | **G0.3m ADDED — the COVERAGE route credits the gates a mutant NAMES, not the gates its pattern happens to select.** A new gate, not a change to a frozen one. Three arms against a throwaway repo holding a copy of the runner, all invoking exactly what `just mutants` invokes (`--verify-coverage` and nothing else — see the row's last paragraph): **arm 1**, one mutant whose `.gate` holds a bare family prefix selecting two gates and whose mutation reddens one, must not read covered and must put the un-reddened gate on the `MISSING` line; **arm 2**, two mutants naming one gate each in forms that are NOT byte-identical to a gate name — `Top/subtest` (13 in this tree) and anchored `Test…$` (5) — must still read covered; **arm 3**, ONE mutant reddening BOTH gates whose `.gate` NAMES both in an explicit alternation — verbatim `gates/L1.3/mutants/g13c-refuse-all.gate` — must still read covered. **Arm 3 is the fix-shape choice and it is the same choice `G0.3j2` makes one route over:** the property is the gates a pattern NAMES, not the number it matches; *"a `.gate` must select exactly one gate"* fails arm 3 and should, because one mutation really can red two gates and an exam that cannot record a true statement gets routed around. **The finding's "explicit declared opt-out" needed no new syntax — it is already in the tree:** `g13c` writes an alternation of two full gate names; `g-l23p-present-key-reads-absent.gate` wrote one prefix and swept up a second gate by accident. The declaration is the evidence. **What this deliberately does NOT assert** is whether arm 1's *reddened* gate also reaches `MISSING` — that is the one point where two honest fixes (refuse to attribute at all vs attribute from the transcript) disagree, and the false fix the omission might let through, *flag every gate in the file*, is already forbidden by `G0.3i`'s two attribution assertions. Nor the exit code, for G0.3f/G0.3g/G0.3i's reason. **And it does NOT run `--apply-all` first, deliberately:** a fix that credits coverage from a verdict persisted by an earlier certification run would satisfy an arm written that way and would still not move the figure `just mutants` prints. | `OPEN-FINDINGS` **24MUT-P12** (MED), prover pass 54. `24MUT-P11`'s fix landed on `apply_one` — the CERTIFICATION route — and `verify_coverage` was left alone on `G0.3j:53-57`'s argument that *"once the runner refuses to credit a gate it left green, the `.gate` pattern gets narrowed … the two findings compose"*. **That composition's first link is *the runner refuses*, and it is a ritual rather than a mechanism:** `justfile:74-86` (`--verify-coverage`) is the ONLY automated invocation of this runner in the repository — **no `just` target runs `--apply-all` at all** — and `--apply-all` DEFERS livegate mutants (`:1061-1066`), so for a livegate unit the link never closes even by hand. So the two routes reach OPPOSITE VERDICTS on BYTE-IDENTICAL INPUT: on the real `gates/L2.3`, `--apply` prints `NOT CERTIFIED — TestG_L23p_ANeverMintedTagIsAbsentWithoutError … the gate is VACUOUS` while `--verify-coverage` prints nine `MISSING` and RC=0 with that gate absent. **The prover's ONE-BYTE CONTROL is why this is a defect and not an accounting preference:** `.gate` = the exact gate name → 10 MISSING, the second gate LISTED; `.gate` = the bare prefix → 9 MISSING, not listed. *Deleting characters from a `.gate` file moves a gate out of the one set this project's standing instruction says to diff between rounds* — no mutant written, nothing certified, the tracked figure improves. **Reproduced before this gate was written**, in a throwaway repo: two gates, one mutant declaring the bare prefix and mutating only the first gate's subject → `all gates in gates/alpha have a recorded mutant that still applies`, RC=0. **Measured after writing: arm 1 RED on both assertions, arms 2 and 3 GREEN**, so the red is not a runner that flags everything. **Tree-wide blast radius, measured with the reviewer's own `go/parser` oracle and NOT with the instrument under audit (441 `.gate` files with a runnable `.sh`, 442 top-level `\|`-alternatives, 386 gates over 56 unit dirs): ZERO alternatives fail to resolve to exactly one gate.** So the fix this gate demands is predicted to leave the tree-wide `MISSING` set UNCHANGED, and any movement in it is a fact about the fix rather than about the tree. |
| 2026-07-31 | **DECLARED (no code change): `G0.3c` STAYS AS IT IS, STAYS IN THE `MISSING` SET, AND THE COUNT IS NOT TO BE ADJUSTED FOR IT — and `REVIEW-r19-accept.md` §4's proposal to re-point its oracle at a synthetic unit is WITHDRAWN.** §4 measured `G0.3c` uncertifiable in place (a mutant naming it re-enters `--apply-all` without bound; five concurrent runs against one working tree, inner levels' `restore_tree` reverting the outer level's mutation) and that measurement stands. What does not stand is the fix it proposed. **`G0.3c`'s substance was already built three times over, by gates authored AFTER it:** apply → run → RED ⇒ pass and the already-RED/SKIPPING cases are `G0.3d`'s two halves (`g03d-baseline-red-passes`, `g03d-skip-reads-vacuous`); green-under-the-mutant ⇒ VACUOUS and the attribution of the verdict are `G0.3j`/`G0.3j2`; restore is `G0.3e`/`G0.3e2` with four mutants; "`--apply-all` runs every one" is exercised by `G0.3d`, `G0.3i`, `G0.3j` and `G0.3m`, all of which drive multi-mutant units. `G0.3d`'s own header says the operative sentence — *"`G0.3c` … asserts only that `--apply-all gates/D0` EXITS 0, so it is satisfied by exactly the wrong behaviour … a gate whose only oracle is 'the instrument reported success' cannot observe the instrument lying."* So a re-point would have added a FOURTH observer of an already-certified property and, by §4's own warning, deleted the repository's ONLY automated `--apply-all` caller to pay for it. **What `G0.3c` uniquely is, after that subtraction, is the LINK** — not a property of the runner but a property of this repository: *the exam is actually run over its own unit, every round, by `just gates`*. `24MUT-P12` calls the acceptance-time `--apply-all` a ritual precisely because a human performs it; `G0.3c` is the one place it is not, which is what makes it worth keeping and is exactly what makes it unmutable. **NO EXEMPTION MECHANISM WILL BE BUILT FOR IT.** `24MUT-P2` measured what happens when a non-runnable form of evidence is allowed to satisfy the coverage invariant — `--verify-coverage` read COVERED while `--apply-all` found no mutants at all — and an exemption is a hole-puncher aimed at the one figure this project's standing instruction says to diff. A permanent, understood entry in `MISSING` costs a line of prose; an exemption mechanism costs the meaning of the set. **The `24MUT-P12`↔`G0.3c` coupling §4 recorded is therefore dissolved, not discharged: neither waits for the other.** | `REVIEW-r19-accept.md` §4 and `REVIEW-24MUT-P12-gate.md` §3. The error was the reviewer's, in the round before: it proposed re-pointing a gate without reading the headers of the three gates written after it to close holes in it, one of which states this conclusion outright. |
| 2026-07-31 | **G0.3n ADDED — an EMPTY `.gate` beside a runnable `.sh` certifies NOTHING.** A new gate, and the one thing about it that needs recording is that it was **authored AFTER the code it observes, at the `G0.3m` acceptance**, which `docs/03` §3 forbids for a unit's gates and which is stated in the gate's own header rather than glossed. Two arms on `G0.3m`'s fixture, differing from `G0.3m` arm 1 by the contents of one `.gate` file: **arm 1**, a runnable mutant whose `.gate` is empty must be credited to NO gate — no covered verdict, and BOTH gates of the unit on the `MISSING` line; **arm 2**, the control on the same fixture with one bare gate name per mutant, must read covered. The oracle is the printed verdict, never a return code and never a line of the runner — no arm names `alternatives_resolve_to_one`. **What it deliberately does not observe, recorded rather than narrowed silently:** a `.gate` holding only BLANKS is a different input and is not asserted here; an ABSENT `.gate` is already decided by the `.sh`-sibling filter and observed by `G0.3i`. | Builder hole **`H-r21-1`** (`REPORT-r21-runner-builder.md`), not a finding: while building `24MUT-P12` the builder closed a hole nobody had asked it to close (`grep -Eq ""` is true of every gate name, so one empty `.gate` certified an entire unit), recorded it in one paragraph, and wrote *"if the reviewer wants it gated, the arm is one empty file long."* **It is gated because the reviewer MEASURED the cost of not gating it, at this acceptance, in a throwaway clone at `a8202ccb`: with the zero-alternative refusal deleted and nothing else changed, `go test -tags gate ./gates/D0/` is `ok 209.647s` against an `ok 201.100s` baseline — the whole D0 exam is GREEN over the deletion.** A one-line property that no gate in the repository observes is the shape `24MUT-P6` reached a third round in, and the builder's own refusal to take ungated work this round is the same argument aimed at the reviewer. **Certified: `g03n-empty-gate-certifies-the-unit` (RED, arm 1 alone) and `g03n2-refuse-every-declared-pattern` (RED; it also reddens all three `G0.3m` arms — the reviewer predicted two and the measurement corrected it, see `REVIEW-r22-accept.md` §5).** |
| 2026-07-31 | **G0.3p ADDED — one decomposition of a `-run` pattern, and the verdict must not turn on WORD ORDER.** A new gate, authored before any fix exists. Two arms on `G0.3m`'s fixture, differing from each other by the order of two alternatives in one `.gate` file and by nothing else: **arm 1**, a `.gate` reading `A/whole\|B` whose single mutant reddens BOTH gates must put NEITHER on the `MISSING` line and must print the covered verdict — **and `--apply-all` must still certify that same mutant**, which is what forbids reconciliation downwards (make both routes agree by refusing an honest declaration and a TRUE statement becomes unrecordable — `G0.3j2`'s reasoning and `G0.3m` arm 3's); **arm 2**, the same two alternatives in the opposite order must reach the IDENTICAL verdict, compared run-to-run rather than to a constant, so that arm 1 pins WHICH verdict is right and arm 2 pins that both spellings reach it. A runner that flags everything passes arm 2 and fails arm 1. **The oracle is `go test` itself** — the prover executed seven discriminating `-run` patterns and only one rule fits all seven: split the top-level alternation FIRST, then take each alternative's first `/`-segment. The gate asserts the output, never that rule as code. **WHAT IT DELIBERATELY DOES NOT ASSERT: the finding's ARM B** — a `.gate` naming a subtest that does not exist reads COVERED on both automated routes and VACUOUS under `--apply`. `--verify-coverage` cannot know whether a subtest exists without running the gate, and it deliberately runs none, so the honest fixes disagree about the shape and an arm written now would pick a winner by accident. It stays open as the separable half of the finding, recorded in the gate's header. **Measured after writing: both arms RED, the `--apply-all` assertion GREEN (so the two routes really do disagree on byte-identical input), and `G0.3m` arms 1-3 and `G0.3n` arms 1-2 all still GREEN.** `just gates` 51 ok / 2 FAIL (this gate + the A03 ledger); `just mutants` 41 MISSING = 39 + exactly these two arms, 445 mutants swept, 0 ROTTED. | `OPEN-FINDINGS` **24MUT-P14** (MED), prover pass 56. `24MUT-P12`'s fix unified the ENGINE across the pre-pass and the line it guards (*"one engine, one answer"*) and left the DECOMPOSITION split: the pre-pass splits top-level `\|` then takes `%%/*` per alternative; the deciding line takes `%%/*` of the WHOLE pattern and discards every alternative after it. **Measured by the prover on `G0.3m`'s own fixture: `A/whole\|B` → `--verify-coverage` reports `B` MISSING (RC=1) while `--apply` certifies the same mutant RED (RC=0) — `24MUT-P12`'s shape in the other direction, introduced by `24MUT-P12`'s own fix — and swapping the two alternatives flips the coverage verdict to covered.** **WHY THE EXAM MISSED IT, and it is worth more than the fix: the input is arm 3's `\|` written on arm 2's `/` — the intersection of two green controls. X ∧ Y is not proved by an arm for X and an arm for Y.** Reach, from the prover's own census rather than the instrument's: 441 `.gate` files, 13 carry `/`, exactly 1 carries `\|`, the sets are disjoint — 0 live instances, and the trigger for arm 1 is a reviewer OBEYING the new diagnostic (*"NAME every gate it reddens in an explicit alternation"*) on any of the 13 subtested gates. |
| 2026-07-31 | **G0.2d/e/f + G0.3q/q2 ADDED, and two new contract sections above.** No existing gate changed — `g02_only_gates_decide_test.go` is frozen and untouched, so its mutants do not rot. | `OPEN-FINDINGS.md` rows **`24EXAM-P1`** and **`24RUN-P11`** (both HIGH, both OPEN · REVIEWER, prover pass 65). Gate-first: the builder has not seen an implementation of any of this. **Why a new file rather than a clause on G0.2a: G0.2a's fixture cannot reach the defect and no edit to it could.** Measured — `scratchRepo(t)` commits only `seed`, so `gates/` is UNTRACKED, and writing `gates/D0/GATES.md` makes `git status --porcelain` emit the collapsed directory line `?? gates/`. G0.2a's reject half has therefore never observed a per-file path match at all; it passes on a directory, one component above the filename where the whole defect lives. The new gates' fixture tracks `gates/` first, which is what the real repository looks like. (r32: *a clause whose probe set cannot vary is not a clause* — this one could not even reach the axis.) |
| 2026-08-01 | **G0.2h + G0.3r/G0.3r2 ACCEPTED — the six owed mutants written and RED, and the rot the round predicted was DISCHARGED.** `--apply-all gates/D0`: **79/79 RED, each GREEN before its mutation.** `g03q-residue-reads-the-worktree.sh` **ROTTED** rather than going VACUOUS (the section above records why the prediction differed and why ROT is the better outcome) and was **re-aimed at `exam_residue`'s `er_log=` history read** — the one line now carrying both the REPOSITORY-vs-worktree axis and the RANGE-vs-`HEAD` axis. Every mutant was measured against **the arm it was aimed at, one at a time**, before the pass: `g02h-code-half-ignores-untracked` reds both untracked arms and leaves the `staged-code` control green; `g02h-code-half-matches-a-rendering` reds **only** `untracked-exotic-code`; the three `g03r-*` reds are one-to-one with `buried`, `cleared-after-repair`, `never-cleared`; `g03r2-driver-asks-the-narrow-question` reds `buried-residue` and leaves both `G0.3q2` arms green. | acceptance of `OPEN-FINDINGS.md` `24EXAM-P2` + `24RUN-P12`; `REVIEW-24EXAM-P2-24RUN-P12-accept.md` |
| 2026-08-01 | **G0.3s ADDED — the act that CLOSES a residue incident is conditioned on the detector's verdict, and names what it dismisses.** A new gate, authored before any fix exists. Six arms, three RED at HEAD. New contract section above freezes `--exam-clear` and `--exam-clear --dismiss <sha>…`, and records two deliberate non-gatings (the rc=2 polarity, which needs a broken object store to fixture; and a durable record of the dismissal, which is `H-r35-4` and an operator question about a file format). **No `G0.3s2` wiring observer, and that is a recorded decision**: `--exam-clear` has no caller anywhere — `drive.sh` never runs it — so unlike `G0.3q2`/`G0.3r2` there is no wire to observe. | `OPEN-FINDINGS.md` `24RUN-P13` (HIGH, prover pass 67); `REVIEW-24EXAM-P2-24RUN-P12-accept.md` |
| 2026-08-01 | **G0.3r `cleared-after-repair` CHANGED — a FROZEN GATE REOPENED, and this row is the reason.** Its fixture was a **bare** `--exam-clear` over a buried residue; `24RUN-P13`'s entire property is that a bare closing act must **refuse** in exactly that state. **MEASURED in a throwaway clone**: under a reference fix for `24RUN-P13` the bare form refused and took this arm RED — i.e. the two rows' gates collided, and **the builder could not have resolved it, because the file is the reviewer's**. The arm now names the residue (`--dismiss <sha>`), which is what the operator is required to do from here on. **Measured BOTH WAYS, which is what stops a fixture change being decoration:** green at HEAD (the argument is inert today — the dispatch does not forward it) and green under the fix; and all three `g03r-*` mutants still red **exactly** the arm each was aimed at, re-measured one arm at a time after the change. | `OPEN-FINDINGS.md` `24RUN-P13`; `REVIEW-24EXAM-P2-24RUN-P12-accept.md` |
| 2026-08-13 | **G0.12 ADDED — the FROZEN-LEDGER DELTA DETECTOR must itself be a per-round tripwire.** A new gate, not a change to a frozen one; no existing gate touched, `declaredIndex`/G0.10 unchanged and green. `g12_frozen_ledger_carried_test.go` (`package d0`, reuses `observedIndex`/`justRecipe`). Both halves: **Half A (RED at HEAD)** — the executed `tripwire` block must observe `TestA03Ledger_TheStandingSetIsFrozen` on `./gates/antipattern/`, `--want 1`, unconditional, not `--skip unreachable`; read with G0.10's scanner, not a grep. **Half B (teeth, RUN)** — the `-run` selection de-camouflages (A04 greens through the FAIL package, the package is genuinely FAIL, the observer tracks the ledger's own verdict). Certifying mutant owed at acceptance: revert the new `obs` line out of the recipe → G0.12 reds. | `OPEN-FINDINGS.md` `24TRIP-P16` (MED, REVIEWER lane, gate-first), Property 1. The A03 frozen-ledger delta detector — the `24SPILL-P21` meta-tripwire guarding every other tripwire against a silently-removed caller — is observed by nothing per round: `just gates` runs the whole antipattern package (permanently FAIL by design, camouflaging any delta) and `just tripwire` selects "every one but A03" (`grep -c A03Ledger` = 0). MEASURED: a false-positive delta (`./ExtractIngestor`, root-package census blindness — Property 2, `gates/antipattern/g_a03_root_export_credited_test.go`) rode **33 commits** RED-and-unseen while `just tripwire` printed exit 0. This gate is the `24TRIP-P2` de-camouflage the tripwire selection under-reached by one test; `REVIEW-r116-gate-24TRIP-P16-frozen-ledger-camouflage.md`. |
| 2026-08-01 | **G0.3s ACCEPTED — the four owed mutants written and RED, and G0.3s REOPENED to gain a seventh arm, `unanswerable-refuses`.** `--apply-all gates/D0`: see `REVIEW-24RUN-P13-accept.md` §1 for the verbatim result. The reopen is authorised by this contract's own recorded condition — *"if a cheap fixture is ever found, this becomes an arm"* — and the fixture came from the BUILDER (`REPORT-24RUN-P13-builder.md` §3, `H-b37-1`). **Two changes, both recorded here because both are changes to a frozen gate.** (1) **Arm 7 added**: a bound recorded, two commits above it, the loose object of the INTERMEDIATE one deleted; HEAD still resolves, the range walk does not; the closing act must leave the bound where it is and must exit 2 rather than 1. It asserts the BOUND FIRST — the effect in the git directory — and the exit code second. A fixture that cannot be built is `t.Fatal`, never `t.Skip`: a skip reads `ok`. (2) **`examClearArgs` corrected**: it collapsed every non-zero status to 1 while its own comment claimed it returned the exit code, so *"refused"* and *"could not answer"* were the same value to this gate. No arm 1-6 could see it (all six test `== 0` / `!= 0`); arm 7 needs the difference, and needing it is what found it. **That was the reviewer's defect, in the reviewer's own gate, and it is the `docs/04` #5 shape — a claim with no mechanical check — aimed inward.** | `OPEN-FINDINGS.md` `24RUN-P13`; builder holes `H-b37-1` / `H-r36-1`; `REVIEW-24RUN-P13-accept.md` §2 |
| 2026-08-13 (r118) | **`declaredIndex` entry ADDED — `finding-routing-integrity (24LEDGER-P1 meta-gate)`, `--want 1`, `--run 'TestG09_CitedFindingIdsHaveLedgerRows'`, `--pkg ./gates/D0/`, unconditional, no `--skip`, `sec3: 0`** — plus the matching `obs` line in the justfile's `tripwire` recipe. **AND G0.9 CHANGED (frozen gate, changed with reason):** two ids added to `knownUnrouted` (`24GROUND-P11`, `24REC-P20`) and `maxKnown` raised **3 → 5**. No gate LOGIC changed; G0.9's scanner, both-directions check and negative controls are untouched. Mutants: the de-camouflage is certified by `g10-delete-the-finding-routing-observation` (delete the `obs` line → **G0.10** reds, the declaration is now unobserved) and by the pre-existing generic `g10-delete-a-tripwire-line`; G0.9's own teeth remain `g09-cite-a-finding-with-no-row` / `g09-cite-in-a-gate-contract`. | `OPEN-FINDINGS.md` `24TRIP-P17` (MED, REVIEWER lane, gate-first). **The finding-routing integrity gate G0.9 — which discharges `24LEDGER-P1` (HIGH), the watcher that no finding goes unrouted — was itself RED at HEAD AND observed by nothing per round: the exact `24TRIP-P16` camouflage class ONE META-GATE OVER, left behind by that point-fix.** RED because two ids (`24GROUND-P11`, `24REC-P20`) are cited with no row — but both are HYPOTHETICAL self-disqualification devices (REVIEW-r101/r105, and `24GROUND-P11`'s axis is RETIRED by `24GROUND-Q1`), NOT recorded findings, and BOTH are also cited in `REPORT-post-r117-builder.md`, a builder file the reviewer cannot edit — so no reviewer-side citation excision can clear the RED, and filing rows is `24LEDGER-P1`'s escape-hatch trap. **`maxKnown` raised under its own sanctioned exception** (the doctrine permits raising with a reason recorded HERE) — the narrowest fix that clears the false RED without a general "hypothetical" scanner bypass (which would be a permanent blind spot) and WITHOUT foreclosing the OPERATOR fork in `24TRIP-P17` (whether hypothetical ids should be coinable at all): `knownUnrouted` names exactly these two, both-directions-checked, and may only shrink. CAMOUFLAGED because G0.9 lives in gates/D0, avoided per round (a different D0 test temp-commits, `gatesD0-test-makes-commits`); a scoped `-run TestG09` is tree-clean (MEASURED), so it can be a per-round tripwire. **No dedicated carrier gate (a G0.13 like G0.12) was built — see REVIEW-r118 §residual:** the carrier would itself be an unobserved gates/D0 meta-gate and its teeth cannot demonstrate this camouflage's premise without mutating the tree; the structural fix is to observe the D0 meta-gate LAYER per round, recorded there as a hole. `REVIEW-r118-land-24TRIP-P17-finding-routing-camouflage.md`. |
| 2026-08-13 (r119) | **THREE `declaredIndex` entries ADDED — `meta-gate-membership`, `meta-gate-referent`, `meta-gate-carrier` (D0 index-integrity layer, 24TRIP-P17 residual), each `--want 1`, `--pkg ./gates/D0/`, unconditional, no `--skip`, `sec3: 0`, `--run` = `TestG10_EverySection3TripwireHasALine` / `TestG11_EveryTripwireDeclaresWhatItObserves` / `TestG12_FrozenLedgerDeltaDetectorIsCarried`** — plus the three matching `obs` lines in the justfile's `tripwire` recipe. **NO gate LOGIC changed** — G0.10/G0.11/G0.12 are untouched; this only adds `declaredIndex` entries (the sanctioned mechanism: "Adding a tripwire … is an edit HERE as well as in the justfile"). Mutants (each certified RED via `--apply`): `g10-delete-the-membership-observation`, `g10-delete-the-referent-observation`, `g10-delete-the-carrier-observation` — delete each new `obs` line → **G0.10** reds (the declaration is now unobserved). Each new line's `--teeth` names a mutant that reds the meta-gate it observes (`g10-delete-a-tripwire-line`, `g11-repoint-a-tripwire-run`, `g12-delete-the-frozen-ledger-observation`). | `OPEN-FINDINGS.md` `24TRIP-P17` **RESIDUAL** — the OPEN HOLE `REVIEW-r118` §residual recorded. r118 de-camouflaged the ONE gate G0.9 and left the LAYER: G0.10 (membership), G0.11 (referent) and G0.12 (frozen-ledger carrier) — the meta-gates that guard the tripwire index against silent deletion/retag/repoint — were themselves observed by nothing per round (they live in gates/D0, avoided per round because TestG03c temp-commits, `gatesD0-test-makes-commits`). So a SYMMETRIC deletion (an `obs` line + its `declaredIndex` entry) would red G0.10 — but only if G0.10 RAN, and nothing ran it. Each meta-gate is now selected alone by a scoped `-run` (verified tree-clean AND green r119; the full-package objection r118 raised against G0.9's carrier does NOT apply — these are pure `go test`s, and G0.12's antipattern shell-outs commit nothing). **This terminates the camouflage treadmill instead of moving it up a level (why no G0.13 carrier — REVIEW-r118):** G0.10 run per round enforces that every declared line INCLUDING these three observation lines is present, so removing any is caught by the run that still happens; the only silent removal left is a frozen-gate edit to `declaredIndex`, which lands here with a recorded reason. `just tripwire` exit 0 with all four D0 meta-gate lines EXECUTED 1/1, tree-clean (MEASURED). `REVIEW-r119-close-24TRIP-P17-residual-observe-the-meta-gate-layer.md`. |
