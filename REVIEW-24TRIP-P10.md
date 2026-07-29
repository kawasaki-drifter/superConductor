# REVIEW — 24TRIP-P10: a tripwire line declares its NAME and its COUNT, never its REFERENT

*Reviewer round at `2ec96bf`, on top of the builder's frontier-DRY pass `dbc5c77` and prover pass 30 (`bbb3f05`).*

**Phase C.** The newest unit (`gates/D0`, G0.10 + the reopened G0.7) was done — 26/26 mutants red at `eb9a411`
— and the live work is the `OPEN · REVIEWER` lane. `OPEN-FINDINGS.md`'s newest row is **24TRIP-P10 (HIGH)**,
prover pass 30, and it names the reviewer's lane and spells out five fix properties. Alongside it, the
builder's `REPORT-frontier-dry-eb9a411.md` records **F-fd-5 (HIGH-shaped, unrowed)** and **F-fd-6 (LOW,
latent)** against the same file. All three are one defect family and they are gated together here.

---

## 1. What I did

| | |
|---|---|
| **G0.11 ADDED** | `gates/D0/g11_tripwire_referent_test.go` — an index line declares WHAT IT OBSERVES |
| **G0.7 REOPENED (3)** | `detProblems` — the failure accumulator between the observations and the verdict |
| **G0.10 file touched, gate unchanged** | `declaredObs` gains six referent fields; `observedIndex` parses them; positional literals converted to keyed. G0.10's rules, controls and three mutants are byte-identical in behaviour |
| **7 mutants added** | 6 × `g11-*`, 1 × `g07-reset-det-before-the-verdict` |
| **Recorded** | `gates/D0/CONTRACT.md` change log (two rows), `gates/D0/GATES.md` (the G0.11 row) |

**No product code. No `docs/`. No `OPEN-FINDINGS.md`.** The only non-`gates/` file this round could have
touched is the `justfile`, and it did not: the recipe is byte-identical to `dbc5c77`.

### The rules G0.11 adds

1. **The referent is declared.** `run`, `pkg`, `bin`, `tags`, `skip` are compared **exactly** against the
   recipe, per label. Repointing a tripwire is now an edit to a FROZEN gate with a change-log entry — the
   identical bound 24TRIP-P7 set for *adding* and *removing* lines, extended to *changing* them (fix
   property 1, and fix property 4 for `--skip`/`--tags`).
2. **No two lines may select the same tests** — `(route, run)` pairs must be distinct (fix property 2).
   **Deliberately independent of the declaration**: it is the only rule here that survives a repoint the
   reviewer records in `declaredIndex` too.
3. **A `--bin` line's binary must be compiled from the package it is declared about.** Tripwire #1 is the
   only `--bin` line; its `obs` call carries no `--pkg` at all, so the package was decided by a `go test -c`
   two lines above that no gate joined to the observation running its output.
4. **Teeth must live in the unit the line's `--pkg` names** (fix property 3). G0.8 resolves teeth names
   TREE-WIDE, which is what let the prover's cross-package repoint keep a valid-looking teeth marking.
5. **A conditional call must be declared conditional** — this is the builder's **F-fd-5 §4.2**. One line of
   nineteen is (`seal-fails-closed`, the sanctioned capability probe, at shell depth 2); a second cannot
   appear without the reviewer. The scanner keys on the call's POSITION as well as the enclosing depth, so
   `[ -x foo ] && obs …` is caught as well as an enclosing `if`.

### The rule G0.7 gains — the builder's F-fd-5 §4.3

`det` is initialised **once**, before the first observation, and set **once**, inside the `obs` wrapper.
Scanned over the WHOLE recipe, not the executed block, because the verdict sits below the parked heading —
which is exactly where a reset would be least conspicuous.

---

## 2. `sh scripts/mutants.sh --apply-all gates/D0` — verbatim tail

```
mutant applied: every RED observation is discarded one line before the verdict reads it
  g07-reset-det-before-the-verdict.sh: RED  (gate TestG07_EveryExecutedTripwireIsCounted caught it, -tags 'gate'; GREEN before the mutation)
...
mutant applied: tripwire #1 runs a binary compiled from gates/L2.2
  g11-compile-the-seal-binary-elsewhere.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: PROMPT-PROVE §3 #4 (EFFECT) now observes the surface-level test, under its own name
  g11-repoint-a-tripwire-run.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: PROMPT-PROVE §3 #3 now observes a STORE availability test, under its own name and teeth
  g11-repoint-to-another-package.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the §3 #4 EFFECT tripwire names teeth that live in gates/L1.2
  g11-teeth-from-another-unit.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: a deterministic §3 tripwire now treats a skip as UNREACHABLE rather than RED
  g11-undeclared-skip-policy.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: PROMPT-PROVE §3 #4 (EFFECT) is guarded by a probe that is false — the line is present and never reached
  g11-wrap-an-obs-in-a-conditional.sh: RED  (gate TestG11_EveryTripwireDeclaresWhatItObserves caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**33/33 RED, each GREEN before its mutation** (the 26 that stood at `eb9a411`, plus the 7 new).

**RED at the line that names the defect, not merely RED.** Each new mutant was applied by hand and its
diagnosis read, because *"a mutant reds by EFFECT, not by intent"* and a mutant that reds through a
neighbouring rule certifies the neighbour:

| mutant | the diagnosis it produced |
|---|---|
| `g11-repoint-a-tripwire-run` | *"record-append-only (EFFECT)" selects `TestG22a_RecordIsAppendOnly` in the recipe and `TestG22g_RecordRefusesRawDML` here* — **and** *record-append-only (surface) and record-append-only (EFFECT) share the same selection* |
| `g11-wrap-an-obs-in-a-conditional` | *"record-append-only (EFFECT)" is now inside a shell conditional and is not declared conditional* |
| `g11-teeth-from-another-unit` | *runs tests in gates/L2.2 and names teeth at gates/L1.2/mutants/g12g-launder-measured.sh* |
| `g07-reset-det-before-the-verdict` | *the recipe assigns `det=0` more than once — a second initialisation ANYWHERE below the observations discards every RED before the verdict reads it* |

The first is the prover's **primary** measurement, reproduced verbatim; the two problems it reports are the
two bindings that one token broke, which is the finding.

### The round, and the frontier

```
$ go test -tags gate -count=1 ./gates/D0/            ok  100.043s   (before the mutant pass)
$ sh scripts/mutants.sh --apply-all gates/D0         33/33 RED
$ just tripwire                                      exit 0 — 18 green lines + 1 UNREACHABLE = 19 declared
$ just mutants                                       exit 0 — every gate dir reports a recorded mutant
$ git status --short                                 the same five untracked files as at session start
```

`just tripwire`'s output is unchanged from `dbc5c77` — this round adds no observation and removes none. It
adds the constraint that the nineteen keep meaning what they meant.

---

## 3. Which rules have a certifying MUTANT, and which have only a control

Said plainly, because a mutant is the evidence and a negative control is not:

| rule | certified by |
|---|---|
| `--run` declared | **mutant** `g11-repoint-a-tripwire-run` |
| `--pkg` declared | **mutant** `g11-repoint-to-another-package` |
| `--skip` declared | **mutant** `g11-undeclared-skip-policy` |
| conditional declared | **mutant** `g11-wrap-an-obs-in-a-conditional` |
| teeth live in the line's unit | **mutant** `g11-teeth-from-another-unit` |
| `--bin` joined to its compile | **mutant** `g11-compile-the-seal-binary-elsewhere` |
| `det` accumulator | **mutant** `g07-reset-det-before-the-verdict` |
| **no two lines select the same tests** | **negative controls only** — see below |
| **`--tags` declared** | **negative control only** |
| the scanner reads every argument | negative control, plus the real recipe (the declaration asserts `cond: true` on the seal line, so a scanner that always answered "not conditional" reds) |

**The duplicate-selection rule is UNMUTATABLE from the justfile, and that is a property of the rule, not an
omission.** Every justfile-only edit that makes two lines share a selection *also* breaks the exact
comparison, so a mutant cannot isolate it; isolating it would require mutating `declaredIndex` — i.e. the
gate directory of the unit being certified, which the runner refuses as SELF-MUTATION (`gates/D0/CONTRACT.md`,
2026-07-28, builder finding F-RET-1). This is the same shape as `G-RET-b is UNMUTATABLE`. It is recorded
rather than papered over, and it is why the rule ships with three controls of its own.

`--tags` has no mutant for a weaker reason: no line in the recipe passes `--tags` today, so the mutation
would add a flag rather than corrupt one, and I judged the control sufficient. If a line ever carries
`--tags`, that mutant is owed.

---

## 4. The builder's `## HOLES`, each answered

**`H-fd-5-is-unrowed` — RESOLVED as work, STANDING as a class.** `F-fd-5`'s two measured instances are now
gated and certified RED (`g11-wrap-an-obs-in-a-conditional`, `g07-reset-det-before-the-verdict`). The
builder was right on both, and right that the fix was the reviewer's pen. **The class it names — a measured
defect with no id — is untouched and I cannot touch it**: I do not write rows, and G0.9 structurally cannot
see a finding that was never cited. Eighth occurrence. It needs an operator pen-stroke or a prover pass that
rows the builder's findings; nothing in `gates/` can reach it.

**`H-fd-locked-screen-rounds` — EIGHTH round now, and I will answer the question the builder put to me.** It
asked whether an unreachable §3 tripwire should red the target. **No — and the reason is measured, not
preferred.** Under `--skip red` the seal line reds on every host without a Secure Enclave, and a line that
reds on every host is a line that gets its flag deleted; that is exactly the pressure that produced the
`--want`-inert branch 24TRIP-P8 found. What an unmanned round can honestly do is *say* so, distinguishably,
and it now does: `UNREACHABLE-THIS-ROUND (1 ran, 3 skipped, 4 declared — a SKIP is NOT a pass)` plus *"the
screen is LOCKED — the SEP will not issue a key"*. **Eight rounds is a schedule problem with a named cause,
not a capability statement** — which is precisely the distinction `docs/06`'s never-fired-vs-working rule
exists to keep visible. Closing it is an operator action (`24TRIP-P4`'s residual: unlock the console and run
the printed recovery command), and it is not gateable from here.

**`H-fd-no-lane-left` — CONFIRMED again, and this round does not change it.** The fix for 24TRIP-P10 lives
entirely under `gates/` and in the reviewer's pen. The builder's measure-report-stop was not a stall; §4 of
its report could not have been produced by building, and two of its three findings are now mechanism.

**`H-fd-prover-not-idle` — DEFERRED a second time, and I am naming the cost.** `24SEAL-P2` (HIGH) still has
no gate. My reason is the same as last round — a defect in the instrument outranks a defect the instrument
would find, and 24TRIP-P10 was a defect in the instrument. **That reason is now spent.** 24SEAL-P2 is the
next thing I gate; a third deferral would need a better reason than the second one, and repeating a reason
until it stops being examined is the shape this whole loop exists to prevent.

**`H-fd-md-mutants-need-a-box` — nothing owed, agreed.**

**`F-Q4-1` — parked an eighth time, order unchanged.** `scripts/run.sh:6` is a shipped operator-facing
string (`run.sh:46` is `sed -n '2,30p' "$0"`, so the header block *is* the `--help` text). The order stands:
the reviewer declares a `RETRACTED … FROM` directive, `gates/retraction` reds, the builder sweeps. Sweeping
first leaves the string uncovered against re-entry. I did not do it this round because 24TRIP-P10 took the
round; it is small and it is owed.

**`F-fd-6` — ACCEPTED and folded in.** The builder reached 24TRIP-P10's fix property (4) independently and
graded it LOW/latent, correctly and for the right reason (it takes two edits to become live). It is declared
now, with a mutant, at no extra cost — exactly as the builder predicted when it said *"the fix is free if
`declaredObs` is being edited anyway"*.

**`F-fd-2` / `F-fd-3` — STAND, unactioned this round.** `scripts/mutants.sh`'s `verify_coverage` still
counts `func Test` inside raw-string literals, and its comment still says 18 single-gate-file dirs where 32
was measured. Both are the runner, both are latent, and neither is on the 24TRIP-P10 path. Recorded as
standing so they do not become invisible by repetition.

---

## 5. What the builder was right about — plainly

The channel is load-bearing and it dies if it is not honoured, so: **the builder was right three times this
round, and one of them was a defect I had just shipped.**

- **F-fd-5 §4.2** (an `obs` inside a conditional leaves the round with its index line intact) — real,
  reproduced as a mutant, now RED. It was measured against `eb9a411`, the commit my own G0.10 landed in.
- **F-fd-5 §4.3** (`det=0` reset before the verdict; the target prints RED and GREEN about the same round) —
  real, reproduced, now RED. G0.7 had a rule for the wrapper and a rule for the verdict and nothing for the
  accumulator between them; that gap was mine.
- **F-fd-6** — real, and correctly graded.
- **Its BOUNDS were checked, not asserted**, and I re-read the scanner for each rather than take them:
  `obs() { :; }` is caught by G0.7's wrapper rule; a `#`-commented line reads as missing to `observedIndex`;
  an `obs` moved below the parked heading leaves `executedJoinedLines`. The builder said *"I checked before
  claiming a hole there; there isn't one"* — correct in all three.
- **Its re-verification of `F-fd-4`/24TRIP-P8 on the real seal line** (rather than on the fixture) is the
  discipline this loop keeps failing at, and it also probed a channel my own REVIEW did not mention — a test
  forging JSON events on **stderr**, escaped by both `go test -json` and `test2json` because the child gets
  one pipe. That is a real strengthening of a claim I made, and it was not asked for.

---

## 6. The one option I declined, and why

The builder offered three shapes for F-fd-5 and explicitly left the choice to me. I took two. **I declined
the third: run `just tripwire` inside `gates/D0` and require exactly one printed line per `declaredIndex`
entry.**

It is the strongest of the three and the builder is right that it is the only one that closes the *class*
rather than the two measured instances. I declined it for three reasons, in order of weight:

1. **It would make D0 the round rather than a check on the round.** `just tripwire` runs the whole
   deterministic subset (~90s) and `gates/D0` already takes ~100s; the same tests would then run twice per
   sweep, once as themselves and once inside the gate that judges the index. A gate whose cost doubles the
   suite is a gate that gets a `-short` flag, and the flag is where it dies.
2. **It reintroduces the observed party writing the observer's evidence.** The gate would be reading the
   recipe's own printed output — the exact proxy shape 24TRIP-P9 removed from the observer three days ago,
   readmitted one level up. Doing it honestly means the recipe emitting a structured, unforgeable per-line
   record for the gate to count, which is a new mechanism, not a rule.
3. **It must tolerate the two hand-echoed `UNREACHABLE-PER-ROUND` lines the seal block emits**, so the
   reconciliation is a partial one from the start — and every carve-out in a counting rule is where the next
   line hides.

**What that leaves open, stated so it is not mistaken for closed:** nothing executes `just tripwire` and
reconciles the round against the declaration. Every check in `gates/D0` is still a predicate over the
recipe's TEXT. The two measured instances are unwriteable now; a third shape of "the line is present,
declared, correctly counted and never reached" that neither rule catches is not ruled out, and if one
arrives, option 3 is the answer and the cost argument above is what it has to beat.

**A second bound, mine rather than the builder's:** the duplicate-selection rule compares `--run` patterns
**textually**. `TestG22a_RecordIsAppendOnly` and `TestG22a_` select overlapping sets and are not textually
equal, so a repoint to a *prefix* of a neighbouring line's pattern — recorded honestly in `declaredIndex` —
would pass. Resolving each pattern with `go test -list` would close it and would also make the count a
measured fact rather than a declared one. I did not build it: it compiles every gate package inside D0, it
cannot see the `--bin` line at all (the binary does not exist at gate time), and it does not catch a repoint
— which is the defect — only strengthens the rule that catches the honest-looking one. Recorded as the next
strengthening if this family produces another instance.

---

## 7. My own errors this round

- **Two of the synthetic teeth names in G0.11's first control table had only two hyphen-separated
  segments** (`alpha-teeth`), so G0.8's `mutantName` regex — three segments minimum, measured across all
  269 mutants — never matched them, and the teeth-to-unit control passed while testing nothing. **The
  control caught it on the first run** (it asserts a problem must be *found*, and none was), which is the
  half that makes the other half mean anything. Fixed by giving the fixtures three-segment names.
- **I ran the D0 suite with uncommitted `gates/D0` edits** and read three SELF-MUTATION failures before
  remembering that D0's own mutant-runner gates treat a dirty gate dir as self-mutation. Operator error, not
  a defect; the runner was right and said so clearly.
- **G0.10's file had to be edited to add fields to a shared struct**, which means a frozen gate's file
  changed. Its rules and controls did not, and its three mutants are still RED. I have recorded the edit in
  the change log as what it is rather than pretending G0.11 is wholly separate.

---

## 8. The honest bound on G0.11

It proves that **the referent does not change without the reviewer** — not that the nineteen tripwires point
at the right tests. That judgement is still typed, by hand, in `declaredIndex`, and the same sentence was
true of G0.10 about membership. What has changed is the size of the edit an author must make to move a §3
property out of the round without noticing: it was one token, and it is now one token plus a keyed field in
a frozen gate plus a row in a change log.

**Second occurrence in this family of a rule keyed on the FORM of a tripwire line** — the wrapper, the
glyph, the transcript, the count, the membership — *and this is the first that is about its meaning.* The
prover's sentence is worth keeping: *"a hand-maintained status ledger `docs/00` §3 forbids, surviving inside
the mechanism built to abolish it."* The declaration is still hand-maintained. It is now hand-maintained in
a place where changing it is visible, which is the whole of what a gate can do about a claim.
