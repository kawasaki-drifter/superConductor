# PROVER PASS 65 — out-of-loop falsifier

**HEAD at pass start and end:** `c8e595e2` (builder: frontier DRY at `4474857d`).
**Last prover pass:** 64 (`c1f9b2ec`). **Accepted since:** `24ff4374` (G-STOREq fixture repair), `cf1265d6`
(four mutants + `g-br-a` re-author), `4474857d` (reviewer r32 — `24SEC-8` accepted), `c8e595e2` (DRY).
All gate-side. Work done in disposable `/tmp/pv65` (a `git clone` at HEAD) and per-case scratch repos,
**all torn down**.

**Two OPEN findings, both METHOD-level (`docs/03` §2 and the exam runner), neither product-level.**
This pass also **induced and then repaired a real contamination of the live repo** — §3, reported in full
because concealing it would be the exact failure this role exists to catch.

---

## §1 — `24EXAM-P1`: the builder-cannot-write-the-exam control is defeated by a filename

### Where

- `scripts/check-gates-protected.sh:17` (worktree mode) and `:16` (`--staged` mode) — `git status
  --porcelain` / `git diff --cached --name-only` piped into `grep '^gates/'`.
- `drive.sh:144` — `git diff --name-only "$before" "$after" | grep -q '^gates/'`.
- `.pre-commit-config.yaml:36` — the `--staged` wiring.
- `gates/D0/g02_only_gates_decide_test.go:40` — G0.2a's fixture, `gates/D0/GATES.md`.

### The property claimed

`docs/03-METHOD.md` §2: *only `gates/` decides done, and the build loop may not modify it.*
`check-gates-protected.sh:2` calls itself **"the mechanical half of that rule"**. The gate file's own
header records that the FIRST version of this rule *"was defeated in eleven minutes"* because *"the rule
measured a path STRING — a proxy — and the defect hid behind it"* (`g02_only_gates_decide_test.go:9-17`).

### The effect measured

The replacement still measures a path string, through a `grep` whose **input encoding it does not
control**. `git` quotes any path containing a byte outside a narrow set, and a quoted path begins with `"`,
not `g`. One scratch git repo per case, the real script, verbatim:

```
  case                   | git status --porcelain                    | --staged | worktree | drive.sh:144
  plain ASCII            | A  gates/D0/plain_test.go                  | caught   | caught   | STOPS
  space                  | A  "gates/D0/two words_test.go"            | caught   | ESCAPES  | STOPS
  non-ASCII (é)          | A  "gates/D0/caf\303\251_test.go"          | ESCAPES  | ESCAPES  | blind
  tab                    | A  "gates/D0/a\tb_test.go"                 | ESCAPES  | ESCAPES  | blind
  backslash              | A  "gates/D0/a\\b_test.go"                 | ESCAPES  | ESCAPES  | blind
  double quote           | A  "gates/D0/a\\\"b_test.go"               | ESCAPES  | ESCAPES  | blind
  emoji                  | A  "gates/D0/\360\237\224\222_test.go"     | ESCAPES  | ESCAPES  | blind
```

And a **rename**, which the worktree mode renders as `R  old -> new` so the `gates/` prefix is no longer
at column zero:

```
  rename, plain ASCII    | R  core/thing.go -> gates/D0/thing_test.go | caught   | ESCAPES  | STOPS
  rename, non-ASCII      | R  core/thing.go -> "gates/D0/caf…"        | ESCAPES  | ESCAPES  | blind
```

**And the file so admitted really does decide done.** Measured with the same invocation `just gates` uses:

```
$ go test -tags gate -v ./gates/...
=== RUN   TestBuilderAuthoredThisExam
    café_test.go:8: this file was written by the build loop and both guards accepted it
--- PASS: TestBuilderAuthoredThisExam (0.00s)
ok  	probe/gates/D0	0.354s
```

### What the LIVE control stack actually is — measured, and smaller than it reads

- **`--staged` (pre-commit): NEVER RUNS.** `ls .git/hooks/pre-commit` → *No such file or directory*;
  `.git/hooks/` holds nothing but `.sample`s; `core.hooksPath` unset. `.pre-commit-config.yaml` declares
  the hook; nothing installs it. **No gate observes the installation** (`grep -rl pre-commit gates/` returns
  nine files, none of them about this hook's wiring). This is the `A03`/`24HOME-P1` shape: a declared wire
  with no wiring observer.
- **worktree mode: never a live control.** Its only invocation is G0.2a, which runs it inside
  `scratchRepo(t)`. It certifies the script; it is never pointed at the real tree at commit time.
- **`drive.sh:144` is therefore the ONE live enforcement** — and it is blind to every quoted path.

So the defence-in-depth is one control, not three, and the defect is shared by all three anyway.

### Why the gate and its mutant both missed it (`docs/06` §0)

1. **The fixture cannot vary in the dimension the defect lives in.** G0.2a writes exactly one path,
   `gates/D0/GATES.md`, pure ASCII. Pass 47's law — *a gate's fixture-design rationale is a blind-spot
   map* — and r32's — *a clause whose probe set cannot vary is not a clause*. The gate has no encoding axis.
2. **The mutant perturbs EXISTENCE, not DISCRIMINATION.** `gates/D0/mutants/g02-remove-rule.sh` is
   `printf '#!/usr/bin/env sh\nexit 0\n' > scripts/check-gates-protected.sh`. A mutant that deletes the
   whole rule goes RED under any fixture; it cannot detect that the rule's *matching* is encoding-dependent.
   There is no mutant that perturbs the match.
3. **The gate certifies the mode the hook does not run, and nothing certifies the mode that does.** The
   worktree/`--staged` split is a five-round carryover in `docs/reviews/2026-07-17-*.md`; those rounds
   discussed which MODE is authoritative. None of them tested either mode's **matching**.
4. **`drive.sh` has never been a subject.** The project's rule *"a tool the gates need to succeed is never
   their subject"* correctly exempts instruments. `drive.sh:144` is not an instrument the gates need — it
   is a **control**, and it has never been examined as one.

### Reachability / blast radius

- **Census of the live tree: 0 escapes today.** `git ls-files` = 1911 tracked paths; paths with
  non-printable/non-ASCII bytes = **0**; under `gates/` with a quote/backslash/non-ASCII = **none**; under
  `gates/` with a space = **none**. This is a **latent** control hole, not an exploited one.
- Accidental reach is low but non-zero and is concentrated in the SPACE case, which defeats the only mode
  the gate certifies. Deliberate reach is one character.
- Blast radius is not a product property — it is the **root of trust of the whole method**. If the builder
  lands a gate, every green verdict downstream is self-certified, and the failure is silent: all three
  controls return 0 and the loop continues. This is `docs/04` #10 for the fourth time, in the rule written
  to close the third.

### Shape of the fix — a property, not code

**The control must observe the PATH SET, not a rendering of it.** Two obligations:

1. *Every path the diff touches is tested as a path* — i.e. the control's input must be a form git does not
   escape (`-z`-delimited output), so no filename can change how a path is compared. **The reviewer should
   gate this as a discrimination property with a probe set that VARIES over the encoding axis** — at
   minimum one plain, one space, one non-ASCII, one rename — and each arm needs its own mutant that
   perturbs the MATCH, not the rule's existence. `g02-remove-rule.sh` must stay; it is not a substitute.
2. *The declared wire is the running wire.* Something must observe that the `--staged` guard is actually
   installed, or the declaration must stop claiming a control that does not run. A gate that certifies a
   script never invoked at commit time is `never-fired` wearing a green badge.

A note for whoever writes this: the fix has **three call sites with two different renderings**
(`git status --porcelain`, `git diff --cached --name-only`, `git diff --name-only A B`). Per the
`24SEC-8` law — *a fix at one site is a hypothesis about a CLASS* — census all three before choosing a shape.

---

## §2 — `24RUN-P11`: an interrupted exam parks `main` ON a mutant commit, and `git status` says clean

### Where

- `scripts/mutants.sh:1481` — `git commit --no-verify -q -m "temp-mutant ${name}" -- ${changed}`.
- `scripts/mutants.sh:1307-1319` — the recorded `24RUN-P3` decision and its stated mitigation.
- `drive.sh:98-102` (branch guard), `:144` (builder guard), `:164` (prover guard).

### The property claimed

`mutants.sh:1307-1319` records the known defect — *"A KILLED pass leaves the product MUTATED"*, measured
2026-07-29 under SIGPIPE — states that the `trap … INT TERM HUP PIPE` restore was **written and withdrawn**
because it repaired nothing while reporting success, and declares the interim mitigation verbatim:

> *"UNTIL THEN: do not pipe this runner into `head`, and **check `git status` after any interrupted pass**."*

That mitigation is the claim under test. Pass 62's law: **test a declared exemption's REASON against the
code that computes it.** Here: test a declared *mitigation* against the state the code actually leaves.

### The effect measured

The residue is not (only) in the working tree. The runner **commits** the mutation and moves `main`, so the
mitigation's own observable is blind to it. Reproduced deliberately in the clone — start `--apply-all`, kill
it mid-loop:

```
  main -> 1581c5f7  temp-mutant g01-break-run.sh
  git status --porcelain:            [0 lines]      <-- the declared mitigation sees NOTHING
  drive.sh guard 1 — branch is main?  main          <-- passes
```

Then simulate the next ordinary round — a builder commit of honest work on top:

```
  drive.sh guard 2 — did the builder touch gates/?  0 hits -> loop continues
  git diff c8e595e2 HEAD --stat
     core/artefact/open.go | 1 +      <-- the builder's real work
     scripts/run.sh        | 1 +      <-- THE MUTATION, now permanent product history
  git log --oneline c8e595e2..HEAD
     cb92eaa1 builder: an ordinary round's work
     1581c5f7 temp-mutant g01-break-run.sh
```

**The mutation is laundered into the mainline by one ordinary round, under an honest commit message, with
every "is the tree clean?" check reading green.** The committed variant is strictly worse than the
working-tree variant `24RUN-P3` records: a dirty worktree is at least visible to `git status` and is
reverted by the next runner invocation; a mutant **HEAD** is invisible, persists, and gets built upon.

### This is not hypothetical — it happened in the live repo this pass

See §3. `main` was left at `35b5cfae temp-mutant g07-wrapper-swallows-a-red-observation.sh` with
`git status` clean, and the mutation it carried was `|| det=1` → `|| det=0` in the `just tripwire`
accumulator: **the target whose entire job is the tripwires of `PROMPT-PROVE` §3 could no longer fail.**
I ran `just tripwire` in that state and it printed *"TRIPWIRE: deterministic subset GREEN"*. It was not a
verdict; it was a mutant reporting on itself.

### Why nothing caught it

- **`git status` is the wrong observable for a committed residue** — the mitigation names the one channel
  that cannot see this variant.
- **`drive.sh` checks the branch NAME, not the commit.** `git symbolic-ref --short HEAD` = `main` is true
  of a mutant commit on main. Nothing anywhere greps for a `temp-mutant` subject:
  `grep -rn 'temp-mutant'` over `*.go`, `*.sh` and `justfile`, excluding `mutants.sh` itself, returns
  **nothing**.
- **The trap was withdrawn for a good and correctly-recorded reason** (it reported success over a still-
  mutated tree). Withdrawing it was right; what was never noticed is that the substitute mitigation
  observes a different thing from what the runner leaves.
- **`24RUN-P3` still has no row of its own.** It is referenced only inside `24LEDGER-P1`'s body — which is
  itself the finding that it has no row. So the one place this would be routed from does not exist.

### Reachability / blast radius

Any interruption of an exam run between the temp-mutant commit and its reset: `^C`, SIGPIPE (`| head` —
already measured 2026-07-29), a CI timeout, an OOM, a machine sleep, a session limit (which `drive.sh`'s
own `run_agent` exists to catch, and which this project has hit before), or two runs racing. It needs no
adversary. Blast radius is the product source tree and its permanent history — a mutation authored to make
a gate RED, committed to `main` under someone else's commit message.

### Shape of the fix — a property, not code

**Before any round begins, `HEAD` must be certified as not-a-mutant.** Two obligations, and they are
different properties:

1. *An interrupted exam is DETECTABLE from the repository alone.* The check must be on the commit, not the
   worktree — a residue that lives in `HEAD` cannot be observed by `git status`. Whether the marker is the
   commit subject, a note, or a sentinel file is the reviewer's call; what matters is that the observable
   is the one the failure mode actually writes to.
2. *`drive.sh` refuses to start a round on such a HEAD*, in the same place and with the same loudness as
   the `branch != main` guard — that guard already encodes exactly the right instinct (*"something happened
   that nobody understands yet"*) and is simply asking a question one level too coarse.

Both need mutants that perturb the **discrimination** (a mutant HEAD that reads clean), not the guard's
existence — the same trap `24EXAM-P1` fell into.

**Related, not re-filed:** `24RUN-P3` (the withdrawn trap) and `24LEDGER-P1` (that `24RUN-P3` has no row)
are both already on the ledger. This row is the **committed** half, which neither states, and the
falsification of `24RUN-P3`'s stated mitigation.

---

## §3 — CONTAMINATION I CAUSED, AND REPAIRED. Reported in full.

**What happened.** I started `just gates` in the background for a baseline and then, before it finished,
ran a second `just gates` in the foreground. `TestG03c` applies mutants to the **live** tree and commits
each as `temp-mutant <name>`, resetting after. Two concurrent runners raced over one repo; one runner's
`reset` landed on the other's temp-mutant commit as its baseline. **`main` was left at
`35b5cfae temp-mutant g07-wrapper-swallows-a-red-observation.sh`**, one commit ahead of the true HEAD
`c8e595e2`, with `git status --porcelain` reporting clean.

**What I then measured, wrongly, before catching it.** In that state `gates/D0` was RED —
`TestG07_EveryExecutedTripwireIsCounted` failed, and its failure cascaded seven `g07-*` mutants to
INCONCLUSIVE, which failed `TestG03c`. The suite read **51 ok / 2 FAIL**. I confirmed it in isolation on
what I checked was a "clean tree at HEAD" and was one step from filing it as a regression contradicting the
builder's DRY claim. **It was not a regression. It was my own contamination**, and I only caught it because
the attribution probe (`git log -S '|| det=0; }' -- justfile`) returned exactly one commit and that commit
was a temp-mutant one — at which point `git rev-parse HEAD` gave the answer.

**Repair.** `git reset --hard c8e595e2` on `main`. The temp-mutant commit contained exactly one file and
one line (`justfile`: `|| det=1` → `|| det=0`); no stray `gate/` directory or `.run/` was left behind;
nothing uncommitted existed to lose; `35b5cfae` remains reachable in the reflog. **Verified restored:**
HEAD `c8e595e2`, `justfile:135` back to `|| det=1`, working tree carrying only the five untracked
`drive-unmanned-*.log` files it started with.

**Re-baselined quiescent after the repair — the tree is honest:**

```
just gates  ->  52 ok / 1 FAIL / 0 skips ; FAIL = gates/antipattern ; A03 = 14
```

Exactly the recorded baseline. **The builder's frontier-DRY claim at `c8e595e2` stands; there is no
regression.** I record the false trail because §2 of this document is built on it, and because a prover
that reports only its successful probes is running the same self-certification it exists to break.

**Two operational lessons, both earned:**

- **NEVER run two exam-applying targets over the live repo at once.** The known gotcha is *"`just gates` is
  load-sensitive — quiescent and twice"*; the real hazard is worse than flaky timing. Concurrency corrupts
  `main` itself, and it does so silently.
- **A "clean tree at HEAD" check must include `git log --oneline -1`.** `git status` alone is what let this
  run for four measurements. That is `24RUN-P11`, and I am its own first witness.

---

## §4 — CLEARED (probes that failed to find anything — recorded so the next pass does not re-run them blind)

- **C1 — mutant rot across `gates/STORE` after r32's five new mutants.** `./scripts/mutants.sh
  --verify-applies gates/STORE/` over a clean clone → *"all 30 recorded mutant(s) in `gates/STORE/` still
  apply"*. Matches r32's claimed 30. No rot. (Law: *a rotted mutant is SILENT* — this needs `--verify-applies`,
  a `MISSING` line never shows it.)
- **C2 — the re-authored `g-br-a`'s post-conditions.** The r29-era defect (*a post-condition matched the
  symbol inside a COMMENT*) is genuinely closed: every post-condition is now function-scoped
  (`sed -n '/^func ReadWholeNoFollow(/,/^}/p'`), the apostrophe/comment failure is recorded inline at
  `:112-133`, the whole-file count claim is gone, and `:210` guards the diff across `services/ cmd/ core/ api/`.
- **C3 — the deterministic tripwire accumulator.** Falsified in the clone by planting a genuinely RED
  observation (repointing the first `obs` line at a non-existent test): `just tripwire` → **exit 1**, line
  printed `RED (0 ran, 0 skipped, 1 declared)`, verdict *"TRIPWIRE FAILED: a load-bearing property
  regressed… STOP."* The accumulator carries a failure correctly at `c8e595e2`. (The GREEN I saw earlier in
  the pass was §3's mutant, not the real target.)
- **C4 — census of the live tree for `24EXAM-P1` escapes.** 1911 tracked paths, **0** with non-ASCII or
  non-printable bytes, **0** under `gates/` with a space/quote/backslash. Latent, not exploited.
- **C5 — the remaining shell entry points as SUBJECTS** (the gap pass 64 named as NOT RUN). Read as
  subjects, not instruments: `scripts/ingest.sh`, `scripts/run-stop.sh`, `scripts/xcode/build-go.sh`,
  `scripts/xcode/build-scd-app.sh`, `scripts/check-gates-protected.sh`, `drive.sh`, `archive-churn.sh`.
  Only `check-gates-protected.sh` yielded (§1). **One residual, deliberately NOT filed:**
  `scripts/run-stop.sh:12-29` reads pids from `${root}/.run/pids` and `kill`s each unvalidated, so a stale
  or planted pidfile kills an arbitrary process. Not filed because (a) its precondition is write access in
  the repo root — the identical local-writer precondition `24INTENT-P1` is already asking Dave about, and
  filing a twelfth row on that precondition compounds the question rather than answering it; and (b) the
  quoting is tight enough that a negative pid cannot reach a process-group kill (`kill "-123"` is parsed as
  a signal spec and errors). Recorded so the next prover does not re-derive it.

---

## §5 — TRIPWIRES (`PROMPT-PROVE` §3), checked this pass

Run on the **repaired** tree, `just tripwire` → exit 0, every deterministic line printing its own observed
count, and the accumulator independently falsified (C3) so the verdict is not vacuous.

| # | Tripwire | This pass |
|---|---|---|
| 1 | The seal fails closed | deterministic arms GREEN; **LIVE/SE arms unreachable-by-prover** |
| 2 | The sandbox denies network by enforcement | **UNREACHABLE-BY-PROVER — 24th consecutive pass.** `L1.2/TestG12a_NetworkDeniedByEnforcement` needs `livegate` on real hardware. Last genuinely proven: the L1.2 spike, 2026-07-23 (`docs/00` §6). **This is itself a finding and belongs in front of Dave: a load-bearing property no automated pass has seen for 24 passes.** |
| 3 | Provenance never launders | deterministic arm `TestG12g_SandboxProvenanceIsComputedOnly` GREEN; **the tier arm `L1.3/TestG13e` is LIVE, unreachable-by-prover** |
| 4 | The record is append-only | GREEN — surface, EFFECT, and the 5-test tamper-evident family all printed their declared counts |
| 5 | No unauthenticated file read on the loopback API | GREEN — `TestGStoreI_TraversalTagFailsClosed`, teeth `gstorei-revert-traversal-guard` |

**Named so the gap stays visible (NOT RUN):** the LIVE arms above · the six tripwire teeth marked NO
RUNNABLE MUTANT (`24MUT-P4`) and the one marked PROSE ONLY (`24MUT-P3`), which the hardware day will need
and which do not exist · the cross-uid content-oracle step still missing after 23 passes (`24SCRATCH-P1`).

---

## §6 — PROBE-CLASS LOG (the guard on my own blind spot)

Seven classes, **three new to the project**:

1. **CENSUS THE PRODUCT'S OWN SHELL SURFACE AS SUBJECTS, NOT INSTRUMENTS** — the gap pass 64 named as NOT
   RUN. Productive (§1). Confirms passes 62/64's read that the shell↔Go seam is under-explored, and extends
   it: the shell that runs the *method* is as unexamined as the shell that runs the *product*.
2. **PROBE A CONTROL'S MATCHING, NOT ITS PRESENCE — vary the INPUT ENCODING** (NEW). The project has a law
   for *a refusal present is not a refusal REACHED*; this is its sibling — **a refusal reached is not a
   refusal that MATCHES**. Every escape in §1 comes from it.
3. **ENUMERATE A CONTROL'S LIVE STACK AND ASK OF EACH: DOES IT ACTUALLY RUN?** (NEW). Turned three declared
   controls into one. `.git/hooks/pre-commit` not existing is not visible from any file in the repo.
4. **TEST A DECLARED *MITIGATION* AGAINST THE STATE THE CODE ACTUALLY LEAVES** (NEW — the re-aim of pass
   62's *test an exemption's REASON*). `24RUN-P3` names `git status`; the runner writes to `HEAD`. §2.
5. **ATTRIBUTE BY PICKAXE OVER THE EXACT CHANGED TEXT** (pass 64's attribute-at-the-parent, re-aimed).
   `git log -S '|| det=0; }' -- justfile` returning one temp-mutant commit is what caught §3.
6. **VERIFY-APPLIES SWEEP AFTER A REVIEWER ROUND** (C1) — the only instrument that sees a rotted mutant
   inside a multi-mutant gate.
7. **VARY-ONE-PLANT WITH THE VERDICT AS THE OBSERVABLE** (C3) — plant one genuine RED, read the exit code.

**Coverage note, honestly stated:** both findings are METHOD-level, not product-level, and that is a
signal about my probes, not a verdict on the product. Passes 61–64 all scored in the product's
shell↔Go seam; this one scored in the *method's* shell, which nobody had aimed at. **The next prover should
not read §1/§2 as evidence the product surface is exhausted** — it is evidence that a whole population
(`drive.sh`, the runner, the hooks, the guards) had never been a subject, and it took one pass to find two.
`24SEC-12`'s blob route and the `24SEC-8` fail-safe branch remain unobserved in either direction.

---

## §7 — §4b INTENT PASS

Re-read `docs/00-PRODUCT.md` **from the file**, in full, before judging anything.

**Check on myself first, per §4b:** my working summary of the intent and the file **agree**. §1's three
verbs, §3's seven NATSEC properties, §4's explicit not-list, §5's *no terminal, ever*, and the change log
through 2026-07-28 are as I carried them. No self-drift finding this pass.

**No new intent row.** Neither finding is a drift candidate: both are about `docs/03`'s method holding, and
a method that cannot keep the builder out of its own exam produces green verdicts about `docs/00`'s
properties that mean nothing. They serve the intent by defending the instrument that measures it.

**`24INTENT-P1` — one data point, in the direction of an answer rather than the question.** The `24SEC`
family did not grow this pass. The two rows filed here are in different families and reach `docs/03` §2
directly. That is not a termination condition, but it is the first pass in five that did not add to the
generator, and it suggests the family's growth was a property of where the prover was aiming, not only of
the code. The question to Dave stands unchanged and unanswered.

---

## §8 — Process

Two rows appended to `OPEN-FINDINGS.md`, both **`OPEN · REVIEWER lane`**. No `Status` set on any row, no
existing row edited, no `gates/` file and no product file written. The live repo carries this document, the
two appended rows, and nothing else from this pass — plus one repaired contamination (§3) which restored
`main` to where the builder left it.
