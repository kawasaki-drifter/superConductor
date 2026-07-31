# Prover pass 66 — out-of-loop falsification of `24EXAM-P1` + `24RUN-P11` (built at `4be26bf8`)

**Subject:** the three commits since prover pass 64/round 4 (`7d3c9544`):
`3ace4455` (reviewer round 5) · `f88c60ec` + `4be26bf8` (`24EXAM-P1` / `24RUN-P11` builder round).

**Method:** `git clone` of the live repo to `/tmp/pv66`, checked out at `4be26bf8` (the last real commit —
see §1, the live `HEAD` is not it). All probes RUN, not read. Clone torn down. The live tree carries only
this file and the two appended `OPEN-FINDINGS.md` rows.

---

## 1. FIRST, AND URGENT — THE LIVE TREE IS IN THE `24RUN-P11` STATE *RIGHT NOW*, AND THIS PASS'S OWN COMMIT WILL BURY IT

This is not a probe result. It is the state of `/Users/dave/code/ai-root/superConductor` as this pass ran.

```
$ git log --oneline -2
cf0d1d0a temp-mutant g03g2-break-on-the-first-applying-mutant.sh     <-- HEAD, on main
4be26bf8 24EXAM-P1 + 24RUN-P11: drive.sh asks the one rule; ...      <-- the last honest commit

$ git status --porcelain --untracked-files=no
                                                    (empty — the worktree is CLEAN)

$ git show HEAD --stat
 scripts/mutants.sh | 2 +-
```

The mutation committed at `HEAD` is **in the exam instrument itself**, `scripts/mutants.sh:1053`:

```diff
-        if [ "$?" -eq 0 ]; then hit=1; else rot=1; fi
+        if [ "$?" -eq 0 ]; then hit=1; break; else rot=1; fi # MUTANT g03g2-break-on-the-first-applying-mutant
```

That `break` stops the per-gate mutant walk at the **first applying** mutant, so a **rotted sibling is never
reached**. Rot detection is precisely what `--verify-applies` exists for, and per the standing law *a rotted
or no-op mutant in a multi-mutant gate never appears in a `MISSING` line — only `--verify-applies` sees it*.
**Any coverage or rot measurement taken against the live tree in this state is invalid**, and it is invalid in
the silent direction: it under-reports rot.

Corroborating facts, measured:

- **`drive.sh` is alive** (`ps`: pid 47244/47254, started 14:52), and **no exam process is running**
  (`mutants.sh` / `go test` absent from `ps`). So the exam was interrupted **while its driver survived**.
- `HEAD` has been parked on this commit from **21:47:46 to at least 21:53:00** — over five minutes — with
  `drive.sh` running an agent the whole time.
- The reflog shows fourteen prior `temp-mutant` commits **each followed by a `reset`**; `HEAD@{0}` is the
  first with no reset after it.
- Untracked exam residue is also left behind at the repo root: `g03g22059954069/` (a synthetic gate dir with
  `g-applies.gate` / `g-rotted.gate`), timestamped 21:47.

**The consequence, and why it is stated here rather than repaired:** `drive.sh:244-246` commits this pass's
findings with `git add OPEN-FINDINGS.md AUDIT-*.md && git commit -m "prover: out-of-loop pass (round n)"`.
That commit lands **on top of `cf0d1d0a`**, at which point `--exam-residue` reports **clean** (measured, §2)
and the mutation to the exam instrument becomes permanent, invisible mainline history. **I do not fix — so I
name it precisely instead:**

```
the residue commit:  cf0d1d0a bb9c14d00179c49552f2f60fdb908c61
the last honest HEAD: 4be26bf8 961c54808bfb51ca7a2a97591931192b
repair (OPERATOR, after inspecting `git show cf0d1d0a`):  git reset --hard 4be26bf8
                                                          rm -rf g03g22059954069/
```

This is `24RUN-P11` reproducing itself in the live repo **on the same day its fix was built and accepted** —
and the fix does not catch it, for the structural reason measured in §2.

---

## 2. FINDING — `24RUN-P12`: the residue detector's window is closed by `drive.sh`'s own next statement, in the same round

**Where:** `scripts/mutants.sh:exam_residue` (the `--exam-residue` detector) × `drive.sh:140-156` (the guard)
× `drive.sh:167-173` and `drive.sh:244-250` (the two in-round commits).

**The property claimed.** `gates/D0/CONTRACT.md` §"The exam's own residue": *"`--exam-residue` decides from
the REPOSITORY, `HEAD` included — never from the worktree alone"*, and *"`drive.sh` refuses to start a round
on such a `HEAD`."* The `HEAD`-only bound is **stated deliberately** in `mutants.sh`:

> *"THE BOUND IS DELIBERATE … this answers about `HEAD` and not about `HEAD`'s ancestors. Once an honest round
> has committed on top, the marker is no longer at `HEAD` and this says clean … its consumer is a guard whose
> job is to refuse to START an unmanned loop. `HEAD` is what that guard needs."*

**The effect measured.** The bound's stated justification assumes the residue *survives to the next round
start*. It does not: **`drive.sh` closes the window itself, automatically, within the same round.** Measured
in `/tmp/pv66` at `4be26bf8`, replaying `drive.sh:167-169` verbatim:

```
STEP 1  sh scripts/mutants.sh --exam-mark g03g2-break-on-the-first-applying-mutant
        EXAM RESIDUE CREATED: 379cb03f  temp-mutant g03g2-break-on-the-first-applying-mutant
STEP 2  sh scripts/mutants.sh --exam-residue        -> rc=1   DETECTED  (the fix works, as built)
        git status --porcelain                      -> (empty)          (git status blind, as claimed)

STEP 3  git add gates/ REVIEW-*.md ; git commit -m "gates: reviewer pass (round 6)"     <-- drive.sh:167-169
        HEAD is now: 6d4a7c4e gates: reviewer pass (round 6)

STEP 4  sh scripts/mutants.sh --exam-residue        -> rc=0   CLEAN — THE GUARD WILL NOT FIRE
STEP 5  git show HEAD:.exam-residue
        an interrupted exam left this behind: g03g2-break-on-the-first-applying-mutant   <-- STILL IN THE TREE
```

So the detector's live window is not "until a human commits". It is **"until `drive.sh`'s next `git commit`,
seconds later, unattended"** — `:167-169` after the reviewer, or `:244-246` after the prover. Both are on the
unconditional path of every round.

**Reachability — the channel that matters, and why `run_agent` does not cover it.** `run_agent`
(`drive.sh:48-69`) is careful: a non-zero `claude` exit, a usage/session-limit banner, or an empty log all
`exit 2` and kill the driver. In *those* cases the residue does survive to a restart and the guard fires
correctly — **that half is sound and I confirmed it by reading the three abort paths.** The uncovered channel
is the one where **the exam is interrupted inside an otherwise-successful agent session**:

- the agent's own tool timeout kills `just gates` / `mutants.sh` mid-`apply_one`, and the agent then writes
  its report and exits **0**;
- the agent aborts its own long-running command and continues;
- **two runs racing** — run A's exam commits the temp-mutant while run B reaches its round-end commit.

The runner's own comment names exactly these (*"^C, SIGPIPE, a CI timeout, a session limit, two runs
racing"*), and of that list only `^C`-to-the-process-group and the session limit kill the driver. **The rest
leave `drive.sh` alive and therefore land inside the blind window.** §1 is an instance of precisely this
channel, in the live repo.

**Why the gate and its mutant both miss it.** `gates/D0`'s `G0.3q` proves the **round trip** —
`--exam-mark` then `--exam-residue` — and `g03q-marker-drifts.sh` is the anti-rot tooth on the marker. Both
observe the detector **in isolation, at the instant the residue is at `HEAD`**. Neither composes the detector
with **`drive.sh`'s control flow**, which is the thing that destroys the precondition. This is the reviewer's
own `H-24EXAM-4` — *"the harness proves `drive.sh` at ROUND scope, not at SESSION scope … a defect that only
appears across rounds is outside what these gates observe"* — **predicting the class**. This finding is the
measured **instance** inside it: the hole says "unobserved", and this says "and here is a reachable defect
living there, with numbers." It is a **seam** defect in the §1 sense: the detector is correct, the driver is
correct, and neither owns the join.

**Blast radius.** The whole point of `24RUN-P11`. A mutation authored to make a gate RED becomes permanent
mainline history under an honest commit message, `git status` stays clean forever, and — as §1 shows — the
mutation can be **in the exam instrument itself**, so the mechanism that would detect it is the thing
mutated. Pass 65 measured the same shape against the `justfile` and got *"TRIPWIRE: deterministic subset
GREEN"* out of a mutated accumulator.

**Shape of the fix — a property for the reviewer, not code.** The observable must be *"has an interrupted
exam's residue entered this repository's history since the last point known to be clean"*, not *"is it at
`HEAD` this instant"*. The reviewer's stated objection to a history scan — *"permanently red the moment such
a commit exists, including after a human has repaired the tree"* — is a real cost and is answered by
**bounding the scan rather than widening it to all history**: a range since a recorded last-known-clean
commit, or a marker the repair clears, or asking the question at round **end** and before each `git commit`
as well as at round start. Which of those, and where the "known clean" point is recorded, is the reviewer's
call. The mutant must perturb the **discrimination** — a residue that an in-round commit has buried must
still be found — and not the guard's existence.

---

## 3. FINDING — `24EXAM-P2`: the prover guard's CODE half is still blind to untracked paths, one line below where that exact defect was fixed for `gates/`

**Where:** `drive.sh:237` —
`prover_code="$(git status --porcelain | grep -E '^\s*[AM] +(core/|services/|api/|cmd/|ingestion/)')"`.

**The property claimed.** `drive.sh:220-243`: *"a prover that lands code or `gates/` is the same violation as
a builder landing `gates/`, and stops the loop loudly."* The builder's own comment at `:221-227` states the
defect it fixed for the `gates/` half:

> *"The old test was `^\s*[AM] +…`, which is blind twice: to the rendering (as everywhere else), and to `??`.
> MEASURED at `7d3c9544`: a prover that writes `gates/D0/plain_test.go` — plain ASCII — and simply does not
> stage it walks past, and the NEXT round's `git add gates/` three stages up lands it as the REVIEWER's own
> work. Fixing the comparison does not fix that; the question was wrong too."*

**The effect measured.** That sentence is still true, word for word, of `core/`, `services/`, `api/`, `cmd/`
and `ingestion/` — the code half was left with the defect the line above it documents. Measured in
`/tmp/pv66` at `4be26bf8`:

```
$ mkdir -p core/probe && printf 'package probe\n' > core/probe/leak.go
$ git status --porcelain
?? core/probe/

$ sh scripts/check-gates-protected.sh                      -> rc=0   (correct: not a gates/ path)
$ drive.sh:237 verbatim                                    -> GUARD SILENT — untracked core/ walks past
$ git add core/ && git status --porcelain
A  core/probe/leak.go                                      (now staged as somebody else's work)
```

The builder's comment says the code half is *"unchanged in what it asks"* — that is an accurate description
of what was done, but what it asks is the question the same round proved wrong. Note the second-order effect:
`git status --porcelain` **collapses the untracked directory to `?? core/probe/`**, so even a widened
`^\s*(\?\?|[AM])` matcher observes a directory, not the file — the same collapse that made `G0.2a`'s reject
half never observe a per-file path match.

**Why the gate and its mutant both miss it.** `G0.2g`
(`gates/D0/g02d_the_control_discriminates_test.go:354`) is *"the loop notices the prover touching the exam"* —
its `untracked-plain` arm plants `gates/D0/plain_test.go`, i.e. **the `gates/` half only**. The two arms that
mention `core/` (`exotic-outside` at `:102`, `ordinary-code` at `:104` and `:265`) assert **`false`** — they
are the accept half, proving `core/café.go` is *not* a `gates/` path, which is correct and is a different
question. **No arm anywhere asserts that the code guard FIRES.** The owed mutant
`g02g-prover-guard-ignores-untracked.sh` narrows *"the prover guard back to staged/modified paths only"* and
must red the `untracked-plain` arm — which is a `gates/` arm, so the mutant is satisfied without the code
half being observed at all. The reviewer's `H-24EXAM-3` records that the *non-`gates/` half of the idle
classifier* is un-gated; this is the *non-`gates/` half of the prover guard*, which is a different site and a
different question — enforcement, not convergence accounting.

**Reachability.** Any prover round that writes a file under `core/` `services/` `api/` `cmd/` `ingestion/`
and does not stage it. The laundering step needs someone to `git add` it later; `git add -A` in this project
is not hypothetical — the reviewer records one that *"briefly swept five untracked `drive-unmanned-*.log`
files into a commit"*. Severity is bounded by the prover being a cooperating role: this is a **control that
cannot enforce its stated rule**, not an active exploit. MED-to-LOW, and it is cheap.

**Shape of the fix.** The prover guard's code half must ask the same question its `gates/` half now asks —
**the path set, worktree scope, untracked included** — and the gate needs an arm that plants an **unstaged**
`core/…` file and asserts the loop **stops**. One arm, on the axis that is currently unobserved.

---

## 4. CLEARED — what I could not break

Recorded so the next prover does not re-run these blind.

- **C1 — `--exam-residue` / `--exam-mark` round trip.** Works exactly as contracted (§2 STEP 1-2): the
  residue is created by the runner's own `exam_temp_commit` path, `git status` is blind to it, and the
  detector names the commit, the subject and the mutant. `--exam-mark` **refuses a dirty tree** with the
  correct reason (it would reproduce `24RUN-P3`, not `24RUN-P11`), and it verifies both that `HEAD` moved
  and that the worktree came back clean. This half is sound.
- **C2 — `check-gates-protected.sh`'s accept half.** `core/café.go`, `core/probe/leak.go` and untracked
  non-`gates/` work are all correctly **accepted** (rc=0). The `-z` / `xargs -0` shape holds: no rendering is
  ever assigned to a shell variable, and the strip is `${rec#???}` rather than a line-oriented `sed`/`cut`.
  I could not get a non-`gates/` path to be rejected, which is the half that stops the fix being
  "drop the anchor".
- **C3 — unrecognised-mode fall-through.** `check-gates-protected.sh:63-75` refuses an unknown mode with
  `usage`/exit 2 rather than silently answering the worktree question, and `drive.sh`'s `gates_touched`
  treats **anything other than 0 or 1 as "the rule failed to answer" and stops** — fail-closed, loudly. I
  tried to make absence render as a verdict here and could not.
- **C4 — the `grep -q` SIGPIPE class.** Both rewritten sites capture into a variable and test `-n` rather
  than piping into `grep -q`, so a producer SIGPIPE under `pipefail` cannot read as "no match". The one
  remaining `grep -q` is `git diff --cached --quiet`, which is not a pipe.
- **C5 — the builder mutating the control itself.** `scripts/check-gates-protected.sh` is not under `gates/`,
  so the exam-protection rule does not protect its own implementation. But rewriting it to `exit 0` reds
  `G0.2d` under every fixture (the `g02-remove-rule.sh` behaviour the contract records), and `gates/D0` is
  reviewer-owned. The trust root closes. **Not** a finding.

## 5. NOT RUN, named so the gap is visible

- **The `gates/D0` suite itself, and `just gates`.** I did not run them, and the reason is §1: **the live
  tree's exam instrument is mutated at `HEAD`**. Measuring coverage or rot against a mutated
  `scripts/mutants.sh` is the "green verdict that never ran" this project already catalogues five routes to;
  running it in the `/tmp` clone is blind (36 ok there vs 52 live, a recorded gotcha). **No baseline count is
  claimed by this pass.** The last trustworthy live baseline remains pass 65's **52 ok / 1 FAIL / 0 skips,
  A03 = 14**, plus the reviewer's expectation that r33's six new `gates/D0` gates read RED until
  `24EXAM-P1`/`24RUN-P11` are accepted.
- **A second concurrent exam.** Deliberately not started — `drive.sh` is live and `24RUN-P11` was *caused* by
  two exam-applying targets running at once.
- **The cross-uid content oracle** (`24SCRATCH-P1`) — still a missing capability, 23rd consecutive pass.

## 6. Tripwires (§3)

**No product code moved this pass.** `git diff 7d3c9544 4be26bf8 --stat` is nine files: two markdown reports,
`drive.sh`, `gates/D0/*`, `scripts/mutants.sh`, `scripts/check-gates-protected.sh`. **Nothing under `core/`,
`services/`, `api/`, `cmd/`, `ingestion/`.** So every tripwire's *subject* is byte-identical to the tree pass
65 proved them against, and no regression can have entered through this round's diff.

| tripwire | this pass |
|---|---|
| 1. the seal fails closed | **subject unmoved**; LIVE arm **unreachable-by-prover** (SE hardware) |
| 2. the sandbox denies network | **unreachable-by-prover, 24th consecutive pass** — hardware day. See §7 |
| 3. provenance never launders | **subject unmoved** since pass 65's measurement |
| 4. the record is append-only | **subject unmoved** since pass 65's measurement |
| 5. no unauthenticated file read on the loopback API | **subject unmoved**; `24SEC-9`/`-10`/`-11`/`-12`/`-13` remain open on the *manifest* half, all filed |

**Stated honestly:** this is an *unmoved-subject* argument, not a re-execution. I could not re-execute,
because the instrument is mutated (§1). That is a consequence of the finding, not a choice, and it is exactly
why §1 is filed as urgent.

## 7. Probe classes run this pass

Five, two of them re-aimed:

1. **Falsify an ACCEPTED fix's *stated bound* by composing it with its consumer's control flow** — re-aimed
   from pass 64's *falsify a routed row's stated fix property*. Pass 64 falsified a fix property **before**
   anyone built it; this falsifies a **deliberately documented limitation** of a fix already built and
   accepted, by measuring that its stated precondition is destroyed by the caller. **Productive — `24RUN-P12`.**
2. **Read the round's own fix comment as a specification and test it one identifier over.** The builder wrote
   down precisely why `^\s*[AM]` is wrong; I applied that sentence to the alternation it was *not* applied
   to. **Productive — `24EXAM-P2`.** This is the cheapest productive class in several passes and it
   generalises: *when a round documents a defect and fixes it at one site, census the siblings in the same
   statement.*
3. **Observe the live repository as a fixture in its own right, before cloning.** Not a probe of the code —
   a probe of the *state*. It found §1, which no probe of `4be26bf8` could have. Worth keeping as a standing
   first move.
4. **Seam probe: detector × driver.** Two units each correct in isolation, joined by neither's gate.
5. **Trust-root probe: can the build loop modify its own guard?** Cleared (C5).

**Coverage note.** The productive classes were both *textual-adjacency* classes — reading what the round
itself wrote down and testing whether it was applied everywhere it is true. That is a sign this unit was
examined at a shallower depth than the `24SEC` family, not that it is sounder; a `gates/D0` round has far
less executable surface than a Go unit, so the classes that pay are different. I did **not** run a
character-encoding probe matrix against `check-gates-protected.sh` — the reviewer ran that one and recorded
in §6 of the gate review that the first matrix was *wrong* because the fixture did not track `gates/`.
Re-running it would have needed a fixture I could not make trustworthy in the live tree's current state.

## 8. §4b — the intent pass

**Not run this pass.** §4b is on a slower cadence and was run at pass 64, which reached `docs/00` §3 directly
for `24SEC-13` and left `24INTENT-P1` (the `24SEC` family's **termination**, not its legitimacy) as the
standing operator question. Nothing this round is a drift candidate: `24EXAM-P1` and `24RUN-P11` both serve
`docs/03-METHOD.md` §2 — *only `gates/` decides done, and the build loop may not modify it* — which is the
method by which every `docs/00` invariant is held, so they are load-bearing scaffolding rather than
accreted capability. **One data point for `24INTENT-P1` though:** this round's work was entirely
**instrument maintenance** — the loop repairing the loop — and §1 shows the instrument breaking itself while
doing so. That is not drift in the `docs/00` sense, but it is a cost that belongs in the termination
question Dave already holds.
