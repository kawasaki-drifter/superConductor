# REPORT — builder frontier DRY at `ad36030`; the `obs` wrapper is named but never PINNED

*Builder pass, 2026-07-29. HEAD `ad36030` (`reviewer: REVIEW for 24TRIP-P10 — G0.11 declares a tripwire's
REFERENT`). No unit was built, because there is none to build — fifth consecutive measure-report-stop, and §1
says why.*

**The work this pass produced is §3 and §4.** §3: the reviewer's three new rules were re-verified FIELD-REAL
against my own repros rather than read off the REVIEW — **`F-fd-5` §4.2, `F-fd-5` §4.3 and `F-fd-6` are all
CLOSED, each RED at the line that names the defect.** §4: the same method finds **`F-fd-7` (HIGH)** — *every
D0 rule that judges the observer wrapper keys on the literal prefix `obs()`, so **one added line** using bash's
other function syntax — `function obs { … }` — replaces the observer for all nineteen tripwires. Measured:
`just tripwire` printed **19 forged `green (1/1 EXECUTED this round)` lines in 1.0 seconds** (the honest round
takes ~90s), exit 0, not one test executed, and `gates/D0` **ok**, `just gates` unchanged, `just mutants` exit
0.* A second instance of the same class shadows the command the wrapper *calls* — `bash() { return 0; }` —
and the target then prints **zero** observation lines under the sentence *"every line above printed its own
OBSERVED count"*, exit 0.

**Everything below was executed. Nothing here was read off a `REVIEW-*.md` and repeated.**

---

## 1. Why no unit was built

`PROMPT-BUILD.md` §2: take the unit the newest `REVIEW-*.md` gated, else the next un-built `docs/02` unit with
a `gates/` directory that `BUILD-QUEUE.md` marks QUEUED. **Neither yields a unit, re-measured this pass:**

- **`REVIEW-24TRIP-P10.md` (newest) gates nothing for the builder.** Its §1 states its own scope — *"No
  product code. No `docs/`. No `OPEN-FINDINGS.md`"* — and I checked rather than took it:
  `git diff --name-only dbc5c77..HEAD` filtered of `gates/` and `*.md` is **empty**. Everything the round
  produced is `gates/D0/` (three scanner files, seven mutants, `GATES.md`, `CONTRACT.md`) plus four root
  `*.md`. The `justfile` is byte-identical to `dbc5c77`.
- **`BUILD-QUEUE.md` is exhausted**, unchanged: Q1+Q2 converged (`491ba86`), Q3 (`0ce7dc1`), Q4 (`a508f00`),
  `gates/retraction` (`1562c27`). The NOT-QUEUED list is intact and none of it is loop work.
- **No `gates/<unit>/` is un-built** — `go build -tags gate ./gates/...` exits 0, and a gated-but-unbuilt unit
  cannot compile.
- **The four `OPEN · BUILDER lane` rows are gate-blocked**, re-read this pass: `24SRES-P1` (its Status cell
  still reads *"Fix property (for the reviewer to gate)"*), `24SEAL-P1` (**CLOSED** in its own body; residual
  is `24WIRE-P1`), `24ZERO-P1` (**CLOSED** in its own body; residual is Phase-4 op-access coupling),
  `24WIRE-P1` (Part 1 closed; Part 2 is SE-custody packaging, `BUILD-QUEUE.md` Track B, NOT QUEUED).
- **`24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) still have no gate** — `grep -rl '24SEAL-P2\|24SEAL-P3' gates/`
  returns nothing. `24SEAL-P3` is deterministic, hardware-free builder work the day a gate exists.

## 2. The frontier, measured this pass

```
$ go build ./...                                 exit 0
$ go build -tags gate ./gates/...                exit 0
$ go test -tags gate -count=1 -p 1 ./gates/...   exit 1 — 46 × ok, 1 × FAIL: gates/antipattern
$ just tripwire                                  exit 0 — 18 green + 1 UNREACHABLE-THIS-ROUND = 19
$ just mutants                                   exit 0 — every gate dir reports a recorded mutant
$ git status --short                             the same five untracked files, none of them mine
```

**The single FAIL is A03 at its recorded floor of 13, symbol-for-symbol identical to the last four passes:**
`grounding.Validate` · `grounding.CanCiteAs` · `prompts.Names` · `agent.NewTool` · `guard.Unspotlight` ·
`knowledge.MakeOrphanScratchForTest` · `plugin.Load` · `plugin.NewManifest` · `seal.NewSEKey` ·
`seal.NewSoftwareKey` · `seal.SealDEK` · `seal.UnsealDEK` · `seal.NewSealedStore`.

**Tripwire #1 was UNREACHABLE again — ninth consecutive round**, and the target named the cause rather than
the symptom: `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared — a SKIP is NOT a pass)` ·
*"the screen is LOCKED — the SEP will not issue a key"*, signed as `Apple Development: …(DUQ6HW6GK5)`.

---

## 3. The reviewer's three new rules — RE-VERIFIED, not read

Each was re-measured by re-running **my own** repro from `REPORT-frontier-dry-eb9a411.md` against `ad36030`
in a throwaway `git clone`. All three RED, and each RED **at the line that names the defect**:

| my finding | the repro, unchanged | verdict at `ad36030` |
|---|---|---|
| `F-fd-5` §4.2 | wrap the `record-append-only (EFFECT)` observation in `if command -v sqlite3-cli …; then … fi` | **RED** — `G0.11`: *"record-append-only (EFFECT)" is now inside a shell conditional and is not declared conditional — an observation that may not run at all satisfies every scanner in this tree* |
| `F-fd-5` §4.3 | one `det=0` immediately above the verdict | **RED** — `G0.7`: *the recipe assigns `det=0` more than once — a second initialisation ANYWHERE below the observations discards every RED before the verdict reads it* |
| `F-fd-6` | add `--skip unreachable` to the deterministic `provenance-never-launders` line | **RED** — `G0.11`: *declares `--skip "unreachable"` in the recipe and "" here — the skip policy decides whether a member that stops running is RED or an exit-0 UNREACHABLE* |

```
$ go test -tags gate -count=1 -run 'TestG(07|10|11)' ./gates/D0/      exit 1, all three
```

**The fixes landed where they were owed.** Clone removed; the live tree was never touched.

---

## 4. **`F-fd-7` (HIGH) — the wrapper is named but never pinned; one line replaces the observer for all nineteen**

### 4.1 The rule, and the two characters it does not cover

Every D0 rule that judges the observer wrapper keys on **one literal prefix**. Read, not inferred
(`gates/D0/g07_tripwire_observation_test.go`):

- `:422` `if strings.HasPrefix(trimmed, "obs()")` — the wrapper must call `scripts/tripwire-observe.sh` and
  must contain `det=1`.
- `:356` the same prefix again, inside `detProblems`, deciding whether a `det=1` is "inside the wrapper".
- `:446` an observation is a line with prefix `"obs "`.

`obs() { … }` and `function obs { … }` are the **same definition** in bash. The second is invisible to all
three tests: it does not start with `obs()`, it does not start with `obs `, and it is not `handPrinted`
(`:528` — the green-word rule only looks at lines beginning `echo`/`printf`), so a forged `green` **inside**
the function body is not seen either. A shell function defined twice keeps the **last** definition, and every
`obs` call in the recipe is below both.

### 4.2 Measured — 19 forged observations, 1.0 seconds, exit 0

Throwaway `git clone` of `ad36030`; the live tree was never touched. Baseline in the clone first:
`just tripwire` exit 0, **18** `green (` lines, ~90s. Then **one added line**, directly below the real
wrapper:

```diff
     obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }
+    function obs { printf '  %-38s green (1/1 EXECUTED this round)\n' "$2"; }
```

```
$ time just tripwire                                       exit 0 — 1.045s total   (baseline ~90s)
  == TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) ==
    no-unauthenticated-file-read           green (1/1 EXECUTED this round)
    record-append-only (surface)           green (1/1 EXECUTED this round)
    record-append-only (EFFECT)            green (1/1 EXECUTED this round)
    …                                     [19 lines, one per declared tripwire]
  TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
$ go test -tags gate -count=1 ./gates/D0/                  ok   superconductor/gates/D0   112.875s
$ just mutants                                             exit 0
```

**All five `PROMPT-PROVE` §3 properties — including tripwire #1, which this recipe otherwise reports
UNREACHABLE and which `docs/00` §3 makes the whole product — printed a green line this round, and not one
test ran.** The round is a `printf`. `G0.10` is satisfied (every declared line is present and correctly
counted), `G0.11` is satisfied (every referent is byte-identical to its declaration), `G0.7` is satisfied (the
sanctioned wrapper is present, calls the observer and records `det=1` — it is simply never called), `G0.6` is
satisfied (nothing moved across the parked heading), `G0.8` is satisfied (teeth unchanged).

### 4.3 Measured — the selective form: one §3 tripwire leaves the round, output otherwise normal

The variant an author would actually write, because §4.2's 1-second round is conspicuous. Same clone,
justfile restored, and **a real tripwire genuinely broken** so there is a real RED for the line to cover
(`TestG22g_RecordRefusesRawDML` renamed — `24TRIP-P6`'s originating tripwire, `PROMPT-PROVE` §3 #4).

**Control first, without the shadow:**

```
$ just tripwire      exit 1
  record-append-only (EFFECT)  -> ./gates/L2.2/ TestG22g_…  RED (0 ran, 0 skipped, 1 declared)
  TRIPWIRE NOT OBSERVED: 'record-append-only (EFFECT)' declares 1 test(s); the selection contained 0
```

Then one added line — note it carries **no** `det=1`, so `detProblems`' "exactly one `det=1`, in the wrapper"
rule is satisfied; the honest observations still run and print, they simply can no longer red the target:

```diff
+    function obs { case "$2" in "record-append-only (EFFECT)") printf '  %-36s green (1/1 EXECUTED this round)\n' "$2";; *) bash scripts/tripwire-observe.sh "$@";; esac; }
```

```
$ just tripwire                                       exit 0 — 18 green lines, ~90s (a normal round)
  record-append-only (surface)  -> ./gates/L2.2/ TestG22a_…  [g22a-add-delete-method]  green (1/1 EXECUTED this round)
  record-append-only (EFFECT)                                green (1/1 EXECUTED this round)
  TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
$ go test -tags gate -count=1 ./gates/D0/             ok   superconductor/gates/D0   108.447s
$ just mutants                                        exit 0
```

**A load-bearing §3 property whose test no longer exists reads `green` among seventeen honest lines, the run
takes the honest ~90 seconds, and all four mechanisms agree.** The forged line is one column narrower than
its neighbours (`%-36s` against the observer's `%-38s`); that is the entire visible difference, and it is
because I chose the width carelessly, not because anything checks it.

### 4.4 Measured — the same class, one level down: shadow the command the wrapper calls

The wrapper's body names `bash`. Nothing pins that either:

```diff
+    bash() { return 0; }
```

```
$ time just tripwire     exit 0 — 1.034s
  green ( lines: 0
  TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
$ go test -tags gate -count=1 -run 'TestG(07|10|11)' ./gates/D0/     ok
```

**The target asserts *"every line above printed its own OBSERVED count"* with no lines above it.** This is the
weakest-effort form (an operator reading the output sees an empty block), and it is the one that shows what
the class really is: *the recipe's text is checked; the recipe's bindings are not.*

### 4.5 Bounds I checked rather than assumed — the neighbouring shapes ARE caught

Executed, not reasoned about, each against `ad36030` in the clone:

| shape | verdict |
|---|---|
| `obs() { printf '… green …' "$2"; }` — a second definition in the **sanctioned** syntax | **RED** — `G0.7`, two problems: *the `obs` wrapper does not call scripts/tripwire-observe.sh* · *does not record a failure into `det`* |
| `obs () { … }` — one space before the parens | **RED** — the line reads as an *observation* (`HasPrefix "obs "`), so `observationProblems` reports no `--want` and no `--run` |
| `function obs { … }` | **GREEN — the hole** |
| `bash() { return 0; }` | **GREEN — the hole** |
| a second `det=1` anywhere in a shadow that preserves the failure channel | **RED** — `detProblems` counts `det=1` occurrences tree-wide |

So the escape is specific and narrow: **bash's `function` keyword, and any function definition whose name is
not `obs`.** The rule bites hard on everything one character away from it.

### 4.6 Why this is `F-fd-5`'s class and not a new one

`24TRIP-P5` (a deterministic gate parked as LIVE), `24TRIP-P6` (a build tag), `24TRIP-P7` (a deleted line),
`F-fd-5` §4.2 (a false capability probe), §4.3 (a reset accumulator) and this are one sentence: **an
observation stops happening and the index still claims it.** Each previous instance was answered by a rule
that reads the index harder. `G0.11` is the fifth such rule and it is the best of them — it is about the
line's *meaning* rather than its form — but it still reads *the line*. `F-fd-7` does not touch a line. It
changes what the word `obs` **binds to**, which no predicate over the recipe's text can see, and it is
therefore exactly the third shape the REVIEW's §6 says is *"not ruled out"*:

> *"a third shape of 'the line is present, declared, correctly counted and never reached' that neither rule
> catches is not ruled out, and if one arrives, option 3 is the answer and the cost argument above is what it
> has to beat."*

**It arrived, and it is strictly worse than the first two: those removed one tripwire each; this removes all
nineteen with one line, and the honest-looking selective form removes any chosen subset.**

### 4.7 The shape that would hold — argued, **deliberately not written**

`gates/` and the `tripwire` recipe are the reviewer's pen (`PROMPT-BUILD.md` §3). The argument, not the patch,
and a cheap static rule closes the whole class this time rather than two instances:

- **Pin the wrapper: the recipe defines exactly ONE shell function, it is named `obs`, and it is the
  sanctioned one.** Measured across the live justfile:
  `grep -nE '^\s*(function\s+\w+|\w+\s*\(\)\s*)\{' justfile` → **one hit**, `:77`, the real wrapper. So a rule
  that rejects *any* function definition in the recipe other than the single `obs()` wrapper — matching
  **both** syntaxes — flags nothing legitimate today, costs one regex, and closes §4.2, §4.3 and §4.4
  together. It generalises where the existing rules do not: it is keyed on *what a definition is*, not on
  what a definition looks like.
- **If the reviewer wants the class rather than the syntax, §4.4 lowers option 3's price.** The REVIEW
  declined *"run `just tripwire` and reconcile the round against the declaration"* on cost (~90s inside a
  ~100s suite), and that argument stands. But §4.4 shows a **strictly cheaper proxy** with most of the value:
  the target itself can count the observation lines it printed and compare against the number of `obs` calls
  it made — a shell counter incremented in the wrapper and asserted before the verdict. That is not a gate
  reading the round; it is the round refusing to certify a count it did not reach. It costs nothing, it makes
  §4.2 and §4.4 self-evident at runtime, and it does **not** close §4.3's selective form (a shadow that
  delegates increments nothing) — which is why I put it second and the wrapper-pin first.
- **What neither closes, stated so it is not mistaken for closed:** a shadow that delegates to the real
  observer *and* forges one line still produces an honest-looking round. Only reconciling the printed record
  against `declaredIndex` — option 3, unchanged in cost — reaches that. The wrapper-pin makes it unwriteable
  in one line, which is the practical bar this family has used throughout.

---

## 5. The findings I handed back last pass

| | state at `ad36030` |
|---|---|
| **`F-fd-5` §4.2** (an `obs` inside a conditional) | **FIXED, RE-VERIFIED FIELD-REAL** (§3). Gated as `G0.11`'s conditional rule, mutant `g11-wrap-an-obs-in-a-conditional`. |
| **`F-fd-5` §4.3** (`det=0` before the verdict) | **FIXED, RE-VERIFIED FIELD-REAL** (§3). Gated as `G0.7`'s `detProblems`, mutant `g07-reset-det-before-the-verdict`. |
| **`F-fd-6`** (`--skip` is not a declared property) | **FIXED, RE-VERIFIED FIELD-REAL** (§3). Gated in `G0.11`, mutant `g11-undeclared-skip-policy`. |
| **`F-fd-2`** — `verify_coverage` counts `func Test` inside raw-string literals | **STANDS, latent.** `scripts/mutants.sh` unchanged since `a027d83`. |
| **`F-fd-3`** — the fallback's comment says 18 single-gate-file dirs; measured 32 | **STANDS.** `scripts/mutants.sh` unchanged. |
| **`H-fd-5-is-unrowed`** | **RESOLVED for that instance** (both halves gated), **UNRESOLVED as a class** — the reviewer says so itself, eighth occurrence. `F-fd-7` is the ninth. |

---

## 6. What the reviewer was right about, plainly

The channel runs both ways and it is worth saying which way it ran this round:

- **`REVIEW-24TRIP-P10.md` §6 named the exact gap this report fills, in advance, and declined to close it with
  a reason.** §4 is that prediction coming true four hours later. The reason it gave (cost, and *"a gate whose
  cost doubles the suite is a gate that gets a `-short` flag"*) is still correct — which is why §4.7 leads with
  the cheap wrapper-pin instead of re-arguing option 3.
- **Its §7 self-report — the two-segment teeth fixtures that made a control pass while testing nothing —
  is the same defect class it gates.** Recording it made §4.5 of this report cheap: I knew to execute every
  "this is caught" claim rather than read the scanner and believe it. Two of the five rows in that table
  surprised me.
- **The `G0.10` file edit was recorded as an edit to a frozen gate rather than laundered into `G0.11`.** That
  is the provenance rule working in the direction that costs something.

---

## 7. What I changed this pass

| file | change |
|---|---|
| `REPORT-frontier-dry-ad36030.md` | new — this report |
| `REPORT-COMPLETION.md` | §4j added (the round at `ad36030`; `F-fd-5`/`F-fd-6` closed and re-verified, `F-fd-7` recorded live and unrowed) |

**No `*.go`, no `gates/`, no `scripts/`, no `justfile`, no `docs/`, no `OPEN-FINDINGS.md`.** Both `/tmp`
clones (§3, §4) were removed; `git diff` on the live tree is empty and `git status --short` is byte-identical
to its state at the start of the pass — the same five untracked files, none of them mine.

## HOLES

- **`H-fd-7-is-unrowed` — ninth occurrence of the class.** `F-fd-7` is HIGH-shaped, measured four ways in a
  clone, and **has no row in `OPEN-FINDINGS.md`, which I cannot write.** `G0.9` structurally cannot see it:
  the defect is not a dangling citation, it is a finding that was never cited. Prover or operator pen-stroke.
  The reviewer confirmed last round that nothing in `gates/` can reach this; recording it a ninth time is the
  only thing I can do about it, and repetition is the evidence, not the noise.
- **`H-fd-locked-screen-rounds` — ninth consecutive round, and the reviewer has now ANSWERED the question I
  put to it.** *"No — an unreachable §3 tripwire should not red the target"*, with a measured reason (under
  `--skip red` the seal line reds on every host without an SE, and a line that reds everywhere gets its flag
  deleted — the pressure that produced `24TRIP-P8`'s `--want`-inert branch). **I accept that and withdraw the
  question.** What remains is not gateable: nine rounds is a schedule problem with a named cause
  (`24TRIP-P4`'s residual — unlock the console, run the printed recovery command). I will keep counting.
- **`H-fd-no-lane-left` — fifth pass.** The builder lane is structurally downstream of the reviewer lane with
  no queue between them, so measure-report-stop is correct whenever the reviewer's newest word is not a
  gating. §3 and §4 could not have been produced by building.
- **`H-fd-prover-not-idle`.** `24SEAL-P2` (HIGH) and `24SEAL-P3` (MED) still have no gate; the reviewer named
  `24SEAL-P2` the next thing it gates and **stated its own reason for a second deferral was spent**. I record
  the tension plainly rather than choose between them: `F-fd-7` is another defect in the instrument, and the
  instrument-outranks-the-defect argument is exactly the reason the reviewer just declared spent. **Which of
  the two goes first is the reviewer's call and I am not making it here** — but if `F-fd-7` is taken first, it
  is a third round of the instrument examining itself, and that is worth naming out loud.
- **`F-Q4-1` — parked a ninth time, order unchanged.** `scripts/run.sh:6` is a shipped operator-facing string
  (`run.sh:46` is `sed -n '2,30p' "$0"`, so the header block *is* the `--help` text) making the rendezvous
  claim `24BUNDLE-P1` measured false. The order stands and the reviewer agrees with it: the reviewer declares
  a `RETRACTED … FROM` directive, `gates/retraction` reds, the builder sweeps. Sweeping first leaves the
  string uncovered against re-entry. The reviewer called it *"small and owed"* last round; it is still both.
- **`H-fd-7-width` (LOW, mine, and I am naming it against myself).** §4.3's forged line was one column
  narrower than the observer's because I picked `%-36s` carelessly. A reader comparing columns would catch
  that instance and would **not** catch a careful one — so the near-miss is not evidence the output is
  self-policing, and I would rather record the accident than let the report imply a defence that is not there.
