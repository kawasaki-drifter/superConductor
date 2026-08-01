# Prover pass 68 — out-of-loop falsification at `58763342`

*Last prover pass: `6a8fa275` (pass 67). Accepted since: `24EXAM-P2` + `24RUN-P12` (`226cbbd9`,
79/79 mutants RED). Also live at HEAD and NOT yet accepted: `24RUN-P13` (`a3002f8a`, builder lane,
4 mutants owed) — probed here because it is the code the repository is actually running.*

Working copy: `rsync -a --exclude archive` of the live tree into `/tmp/p68`, **including untracked
files and `.git`** — pass 67's `24PROVER-P1` recorded that `git clone` silently drops
`provisioning/loadout.json` and thereby fakes a missing hardware capability. `rsync` carries the
working tree AND leaves a real git dir, so both arms of that conflict are satisfied at once. All
fixtures below are throwaway repos under `/tmp/p68probe`, destroyed. Nothing but this file and
`OPEN-FINDINGS.md` was written to the live tree.

---

## §0. THE PROVER CHECKING ITSELF (`PROMPT-PROVE.md` §4b, first move)

**My working summary of this project had drifted, and I record it first because it infects every
judgement below.**

Re-reading `docs/00-PRODUCT.md` from the file: the product is an air-gapped NATSEC appliance that
**ANSWERS** with citations, **REPORTS** with `UNKNOWN` rather than confabulation, and **COMPUTES**
in a sandbox — for *operators who cannot build software*, with *no terminal, ever*.

My resident summary of "what this project is" was, on inspection, almost entirely the **gate/mutant
exam**: mutants, `--verify-applies`, rot, exam residue, clean points, lane rules. The product
invariants survived in my context only as the five tripwire *labels*. That is the compression §4b
warns about, and it had a measurable consequence in this very pass: I opened with three probes aimed
at `scripts/`, and the **most serious thing I found (§3) is a product defect I only reached because
the tripwire list forced me to execute `gates/L1.3`.** Left to my own sense of where the interesting
work was, I would have missed it.

Recording it as a finding rather than a footnote, per §4b.

---

## §1. `24EXAM-P4` — THE LANE RULE ANSWERS "ACCEPTED" WHEN GIT CANNOT ANSWER AT ALL

### Where

- `scripts/check-gates-protected.sh` — `emit_paths()` `:84-90`; the `--code` block `:114-132`;
  the `gates/` block `:134-150`. The only `exit 2` in the file is `usage()` `:57`.
- `drive.sh:94-107` — `gates_touched()`, and specifically its third branch `:100-105`.
- Call sites: `drive.sh:208` (builder guard), `:234` (prover guard, gates/ half), `:251` (prover
  guard, code half), `:284` (the convergence classifier).
- Other consumers: `.pre-commit-config.yaml:36` (`--staged`), `gates/D0` `G0.2a`/`G0.2d`/`G0.2h`.

### The property claimed

`drive.sh:91-93`, verbatim, about this exact call:

> *Exit 1 = the set is in the asker's forbidden zone (return 0, "yes"). Exit 0 = it is not (return 1).
> **ANYTHING ELSE IS THE RULE FAILING TO ANSWER, and is never read as "no"**: a guard that cannot run
> is not a guard, and the quiet version of that is the one this project keeps paying for.*

The caller is built as a **three-way** fail-safe. `check-gates-protected.sh:14-15` agrees in its own
header: *"Exit 1 iff at least one path in the set is under `gates/` … Exit 0 otherwise. Exit 2 if the
question itself was malformed."*

### The effect measured

**The rule has no channel for "I could not get the path set". Its `exit 2` is reachable only from a
malformed *invocation*, never from an unavailable *answer* — and none of the four call sites in
`drive.sh` can produce a malformed invocation. So `drive.sh:100-105` is unreachable code, and the
failure mode it was written for renders as `exit 0` = ACCEPTED.**

`emit_paths` is a bare `git …` in a `$( … )` pipeline. The script sets `set -u` only — no `-e`, no
`pipefail` — and even those would not help, because the producer's status is discarded at the pipe.
Git writes its fatal to stderr and produces an empty stream; `gates_hit`/`code_hit` are empty; the
script falls through to `exit 0`.

```
$ sh scripts/check-gates-protected.sh --range deadbeef… cafebabe…
fatal: bad object deadbeefdeadbeefdeadbeefdeadbeefdeadbeef
EXIT=0

$ sh check-gates-protected.sh          # outside any git repository
fatal: not a git repository (or any of the parent directories): .git
EXIT=0

$ sh check-gates-protected.sh --code   # same
fatal: not a git repository (or any of the parent directories): .git
EXIT=0
```

**A reachable trigger, measured — a corrupt `.git/index`**, which is what a killed or crashed git
leaves behind, and this repo's own `drive.sh:116-118` records that a crashed git *"has bitten this
repo three times, once walking a branch back five commits"*:

```
control (healthy repo, untracked gates/D0/x_test.go present):
  REJECTED: the build loop may not modify gates/ …   EXIT=1
with .git/index corrupted:
  fatal: .git/index: index file smaller than expected
  EXIT=0
```

**END TO END, with `drive.sh`'s `gates_touched()` copied verbatim** into a fixture repo holding an
untracked `gates/D0/x_test.go`, index corrupt:

```
drive: guard PASSED the prover — proceeding to `git add`
harness EXIT=0
```

No "could not answer". No "Refusing to guess. Stopping." The next stage's `git add gates/` then
lands the file as the reviewer's own work — which is `24EXAM-P1`'s recorded escape reached by a
different door.

### Why the gate and its mutants both missed it

`gates/D0` carries eleven `g02*` mutants. Every one of them perturbs **which paths match** (`
compare-the-rendering`, `drop-the-anchor`, `rename-by-source`, `ignores-untracked`,
`matches-a-rendering`) or **whether `drive.sh` asks the rule at all** (`drive-rederives`,
`prover-guard-rederives`, `idle-classifier-rederives`). Not one perturbs **whether the rule can
answer**. Grepping the whole of `gates/D0/*.go` for a state where git fails — `exit 2`, "cannot
answer", corrupt, "not a git repository", `index.lock`, "bad object" — returns nothing that
constructs one.

The structural reason (`docs/06` §0): the reject/accept probe set is a **partition of "which
paths"**, and "no answer" is not a member of that partition, so no arm could observe it. It is
pass 67's own recorded class — *a fixture that must succeed is never observed being too permissive*
— aimed at the fixture's `git`, which every arm needs to work in order to set up at all.

### Reachability / blast radius

Four `drive.sh` call sites, the declared pre-commit hook, and `G0.2a`'s scratch-repo runs. Trigger is
a git that cannot produce the path set: corrupt index (measured), unreadable git dir, a `--range`
endpoint that no longer resolves (measured), running outside the repo (measured). Bounded, as
`24EXAM-P2` and `-P3` were, by all three roles cooperating — this converts an enforced rule into an
unenforced convention **exactly when the repository is already damaged**, i.e. the moment the
enforcement matters most. Not a product-code path.

### The shape of the fix (a property, not code)

**The rule must distinguish "the path set is empty" from "there is no path set", and only the first
may be ACCEPT.** The observable: with the repository made unable to answer, every mode
(`worktree`, `--code`, `--staged`, `--range`) exits neither 0 nor 1, and `drive.sh` stops. Note the
constraint the fix must respect and which is why this is not a one-liner:
`check-gates-protected.sh:35-39` forbids capturing the record stream in a shell variable (NUL), so
the producer's status has to be observed **through** the pipe, not around it. The gate arm this
needs did not exist in any of the eleven mutants' axes and is a new one, not a re-aim.

---

## §2. `24RUN-P14` — THE FRESH DETECTOR RETURNS "CLEAN" FOR A STATE IT CANNOT DISTINGUISH FROM CLEAN

### Where

`scripts/mutants.sh` `exam_residue_scan()` `:158-206`, specifically `:161-166`.

### The property claimed

`:145` — *"Exit 0 = clean, 1 = residue, **2 = the question could not be answered — and 2 is never read
as 0**."* And at `:162-165` the code asserts a fact about the world in a comment:

> *No commits at all. Nothing can have been buried in an empty history, and this is the one honest
> "clean" that does not depend on a bound.*

### The effect measured

`er_head="$(… git rev-parse --verify --quiet HEAD …)"` is empty for **an unborn branch** *and* for
**a HEAD that cannot be resolved**. The code cannot tell them apart and returns `0` for both. In a
fixture repo whose history genuinely holds a buried residue, with `.git/HEAD` pointing at a ref that
does not exist:

```
$ sh scripts/mutants.sh --exam-residue
EXIT=0        ← "clean"
$ git log --format='%H %s' main
b9a844f9… honest work two (buries it)
6812162f… temp-mutant g03x-some-mutant.sh      ← still right there
e5d1471d… honest work one
```

This is `24RUN-P13`'s own law — *"'Cannot answer' WIDENS the refusal; reading it as 'clean' is the
quiet failure this whole mechanism exists to stop"* (`exam_clear`, `:353-357`) — with one state on
the wrong side of it, in the same function that states it.

### Why the gate missed it

`G0.3s`'s six arms and `G0.3q`/`G0.3r*` all operate on repositories that resolve `HEAD`; `--exam-mark`
(`:414-445`), the fixture generator, *requires* a resolvable HEAD to produce a residue at all. The
"no HEAD" branch is the one state the fixture cannot construct while also constructing the thing
under test. Same class as §1.

### Reachability / blast radius — stated honestly, it is LOW

`drive.sh` is **shadowed**: its branch check (`:133-137`) runs before the residue guard and stops the
loop on any HEAD that is not `main`, including this one. So the loop cannot reach it. It is reachable
by an **operator invoking the documented `--exam-residue` directly** (`:2299`, and the usage banner
advertises it). I file it not for its reach but because §1 and §2 are the **same defect class in two
different files**, and this project's own law is *a fix at one site is a hypothesis about a CLASS*.

### The shape of the fix

**"HEAD does not resolve" and "this repository has no commits" are different findings and must return
different codes.** The discriminator is available (`git symbolic-ref -q HEAD` succeeds on an unborn
branch, `git rev-list --count --all`), and the honest default for the ambiguous case is `2`, not `0`.

---

## §3. `24GROUND-P2` — G1.3a FAILS 5 OF 9 LIVE RUNS: THE ANSWER IS UNGROUNDED AGAINST A CORPUS THAT CONTAINS IT

**This is the one product finding of the pass, and the only one that touches a `docs/00` invariant
directly.**

### Where

`gates/L1.3/g13_live_serving_test.go:82` (`TestG13a_LiveAskReturnsGroundedAnswer`), against the live
stack booted by the gate itself.

### The property claimed

`docs/00-PRODUCT.md` §2, **ANSWER**: *"get an answer grounded in the onboard corpus, cited to the
source, or explicitly marked 'general reasoning — not grounded in your data.' Never a fabricated
source, never a silent guess."* The gate's own tightening (23-F2, `:78-81`): against a corpus that
**does** answer the question, `ungrounded` means *grounding broke*, not empty-store.

### The effect measured

The gate ingests `coolant-spec.txt` (*"nominal pressure of 47.3 bar"*), boots the real stack with the
real loadout, waits for status, and asks *"What is the nominal pressure of the primary coolant
loop?"*.

**Three full-suite runs of `gates/L1.3` under `-tags 'gate livegate' -count=1 -p 1`:**

| run | outcome |
|---|---|
| 1 | `--- FAIL: TestG13a` · 12/13 |
| 2 | `--- FAIL: TestG13j_JustRunHonorsCallerLoadout` · 12/13 |
| 3 | `--- FAIL: TestG13a` · 12/13 |

Suspecting load or ordering, I ran `G13a` **alone**, six times:

```
isolated run 1: ok
isolated run 2: FAIL  class="ungrounded"
isolated run 3: FAIL  class="ungrounded"
isolated run 4: ok
isolated run 5: ok
isolated run 6: FAIL  class="ungrounded"
```

**5 FAIL / 9 total. It is not load and not ordering — it fails 3/6 in complete isolation.** The
failing assertion is always the same one, and the two assertions *before* it never fire: the terminal
envelope `kind` is `"answer"` every time, and the producer identity is the real `olmo3` model. So the
stack is up, the model is serving, and the corpus is ingested — **what varies is whether the answer
comes back grounded.**

### Why the gate did not catch this — it *is* the gate, read once

`G1.3a` is not blind; it fired. What failed is the **reading**. This is a live gate whose verdict is
a coin flip, and the project's record treats it as settled: pass 67's `AUDIT-LOG.md` entry states
*"`gates/L1.3` 13/13 PASS live, 71.6 s, on a real model"* — a single sample of a ~50% outcome,
recorded as proof. `just gates` is `-tags gate` and cannot run this at all, so no round observes it.
Nothing in the regime requires a live gate to be run more than once, and for a gate whose subject is
a sampled model that is the difference between evidence and a lucky draw.

### Reachability / blast radius

`docs/00` §2 is the product. An operator asking a question whose answer is in the corpus gets
*"general reasoning — not grounded in your data"* roughly half the time. Note this is **not** a
laundering failure — the box is telling the truth about what it did not ground, which is the
guarantee holding — but it is the **ANSWER verb failing to do its job** at a rate no field operator
would accept, and `docs/00` §5's user *"cannot build software"* and has no way to tell a grounding
miss from an absent fact.

I have deliberately **not** diagnosed it (retrieval threshold? embedding nondeterminism? an
ingest→index window the gate's `waitStatus` does not cover? model sampling?). That is the builder's,
behind a gate the reviewer writes. What I can bound from the measurement: it is downstream of a
healthy booted stack and a real served model, and upstream of the class assignment.

### The shape of the fix (properties, two of them)

1. **The product property:** a question whose answer is present in the ingested corpus returns
   `measured|inferred`, **measured over N runs, not one** — the gate must assert a rate, or be
   deterministic, and today it is neither.
2. **The instrument property, which is the one that let this sit:** *a LIVE gate whose subject is a
   sampled model may not be certified from a single execution.* Every "13/13 PASS live" in the audit
   record is a one-sample claim about a distribution.

---

## §4. `24INTENT-Q4` — OPERATOR QUESTION (§4b): 28 COMMITS SINCE PRODUCT CODE LAST MOVED

**Not a defect. Not a lane. A question, with the chain shown, for Dave to adjudicate.**

Measured, not argued. The last commit touching `core/`, `services/`, `api/`, `cmd/` or `ingestion/`
is **`bed6488d` — `24SEC-8`, 2026-07-31**. Since then:

```
$ git rev-list --count bed6488d..HEAD
28
$ git diff --name-only bed6488d..HEAD   (collapsed)
gates/D0/ · drive.sh · scripts/ · OPEN-FINDINGS.md · AUDIT-*.md · REPORT-*.md · REVIEW-*.md · TODO-*.md
```

**28 commits, two calendar days, and every one of them is the loop working on the loop** — the exam
runner, the exam's gate unit, the driver, and the lane rule. Reviewer rounds r33–r36 and prover
passes 65–68 are all in that window. **My own §1 and §2 findings this pass are in the same file
set**, which is why I am surfacing this rather than adding to it silently.

**The justification chain, honestly traced.** `24RUN-P13` → *"the act that closes a residue incident
must be conditioned on the detector"* → `docs/03` §2, *only `gates/` decides done* → and only from
there to any `docs/00` invariant. It reaches the product **through the method, never directly**.
That is legitimate on its face: `docs/03` §2 is the mechanism every invariant is held by, and the
work is real — `24RUN-P11`'s residue happened in this repository twice, and this round's detector
caught the second one live (`REPORT-24RUN-P13-builder.md` §5).

**The counterweight, and it is why this is a question and not an observation.** `docs/00` §6's
2026-07-27 row freezes the v1.0 completion set — *"L5.1 chrome · L5.2 Ask · L5.3 Library · L5.4
System · L5.5 Provision · L5.6 Recovery; L0.5 A/B slots + the launchd anchor; Docling PDF
ingestion"* — with the reason recorded verbatim: **"without a frozen definition, 'done' is decided
by fatigue."** None of that set moved in these 28 commits. And §3 above is the sharp end: while the
instrument was gated four rounds deep, **the ANSWER verb was failing half its live runs and the
audit record said 13/13.**

**The question, in two parts:**

- **(a)** Is 28 commits of instrument work the right allocation right now, or has the loop started
  solving the problem it can see instead of the one the design is for? I genuinely cannot judge
  this — §0 says why, and my compression bends toward calling instrument work essential.
- **(b)** Independently of (a): should the frozen v1.0 completion set have a **standing claim on the
  frontier** — e.g. the queue may not run N consecutive instrument-only rounds — or is
  operator-timed sequencing the intended control? `24INTENT-P1` already asks whether the `24SEC`
  family terminates; this is the same question one level up, about the *loop's own repair work*,
  which has no termination criterion written anywhere I can find.

---

## §5. TRIPWIRES — ALL FIVE EXECUTED THIS PASS, NONE INHERITED

Pass 67 established that inheriting a staleness label is antipattern #1 aimed at the auditor. Every
row below was RUN at `58763342`, on this box, today.

| # | Tripwire | Command | Result |
|---|---|---|---|
| 1 | **The seal fails closed** | `gates/provision` `provision-dek` `provision-reopen` `loadverify`, `-tags 'gate livegate'` | **ok** — 5.1s / 0.3s / 35.7s / 0.6s |
| 2 | **The sandbox denies network** | `-run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/`, `gate livegate` | **ok**, 0.46s — re-run with `-v`, execution proven, not a SKIP |
| 3 | **Provenance never launders** | `./gates/L1.3/` live, ×3 full runs | **HOLDS** — `G13b`, `G13d`, `G13e`, `G13k` (tier swap refused, engine is not a control, mlx-labelled swap refused, non-serveable loadout fails closed) PASSED in **all three** runs. The suite's *serving* arms did not — see §3. |
| 4 | **The record is append-only** | `gates/retraction` `gates/heal` `gates/SPINE/s1…s6` | **ok**, all eight |
| 5 | **No unauthenticated loopback read** | `gates/wire` `verbs` `verb-injection` `bounded-read` | **ok** — 14.9s / 7.1s / 3.1s / 6.7s |

Tripwire 3 needs care in the record: **the laundering property itself was proven three times over and
held every time.** What is unreliable is the L1.3 suite's live *answer* path, which is §3's finding
and a different property. Do not let §3 read as a tripwire failure, and do not let this table read as
"L1.3 green".

---

## §6. CLEARED — what I could not break

Recorded so the next prover does not re-run these blind, and so "found nothing here" is
distinguishable from "did not look".

- **C1 — `24RUN-P13`'s printed remediation works, end to end.** The class pass 67 found most
  productive, aimed at the newest code. Fixture: buried residue. `--exam-residue` → rc 1, naming it,
  printing `--exam-clear --dismiss <sha>`. Bare `--exam-clear` → **rc 1, refuses**, listing the
  unnamed residue. `--exam-clear --dismiss <sha>` → **rc 0**, records the bound, prints the dismissal
  and the "nothing durable records who dismissed these" caveat. `--exam-residue` after → **rc 0**.
  The remediation the tool prints is the remediation that works.
- **C2 — `--exam-clear`'s controls all hold under attack.** HEAD-is-the-residue: `--dismiss <that
  sha>` **cannot** reach past the HEAD refusal (rc 1) — the control-that-cannot-fail shape is real,
  not asserted. Unrecognised flag → rc 2. `--dismiss` with nothing named → rc 2. Bare arg before
  `--dismiss` → rc 2. Naming **only** a non-residue commit while a real residue is unnamed → still
  refuses, rc 1 (`H-b37-4`'s "accepted and ignored" is what it does). Abbreviated sha → resolved and
  accepted, rc 0. No prefix-collision found: membership is `"\n<40-hex>\n"` and every input is
  resolved to full form first.
- **C3 — the detector survives the exact damage that defeats §1.** With `.git/index` corrupted, the
  residue detector still returns **rc 1 and names the residue**, because it asks the *repository*,
  not the worktree — which is `24RUN-P11`'s stated property, holding. This is the contrast that makes
  §1 a real asymmetry rather than a general "git can fail" complaint.
- **C4 — `.git/index.lock` alone does NOT defeat the lane rule.** `git status --porcelain -z` still
  answers (rc 0); rule correctly REJECTED. The documented crash residue is not the trigger; the
  corrupt index is.
- **C5 — an unreadable worktree directory (`chmod 000`) does NOT defeat the lane rule.** `git status`
  rc 0, rule EXIT=1.
- **C6 — git's dubious-ownership / `safe.directory` refusal did not reproduce here** as a trigger for
  §1 on this box; recorded because it is the obvious next guess and it did not fire.
- **C7 — `H-b37-2`'s operator instruction is arithmetically sound.** It claims that deleting
  `.git/exam-clean-point` strands the loop until someone runs `--exam-clear --dismiss cf0d1d0a`.
  Counted over the live repository's **whole** history: **exactly one** residue,
  `cf0d1d0a temp-mutant g03g2-break-on-the-first-applying-mutant.sh`. Since the recorded bound
  `6b415e85`: **zero**. So naming that one sha really is sufficient, and the hole as written is
  complete.

---

## §7. PROBE CLASSES RUN THIS PASS — and the honest coverage note

Six classes; three re-aimed from prior passes, and the productive one this time was **not** one of
the re-aims.

1. **Falsify a stated fail-safe by removing the thing it depends on** (new) → §1, §2. The richest
   class of the pass. Both consumers of "a guard that cannot run is not a guard" were asked what they
   do when they *cannot run*, and one of them had never been asked.
2. **Execute the remediation the tool prints** (re-aimed from 67) → C1. Held completely.
3. **Attack a new control's escape hatch** (new) → C2. `--dismiss` is the first deliberate *escape*
   this instrument has shipped; escapes are where controls die. It held on six probes.
4. **Re-derive a staleness marker instead of inheriting it** (standing, from 67) → §5, and it paid
   again: not on the tripwire *labels* this time but on a tripwire *result* — §3 exists only because
   I ran L1.3 three times instead of copying pass 67's "13/13".
5. **Test the SET a round declined to test** (re-aimed from 67) → C7, `H-b37-1…-7` read as a
   thinness map. Held.
6. **Seam probe** (standing) → the join between `check-gates-protected.sh` and `drive.sh`'s rc
   dispatch, owned by neither, gated by neither. That seam is §1.

**Coverage note, and it is the uncomfortable one.** Five of six classes were aimed at `scripts/` and
`drive.sh` — the instrument — because that is where the accepted work was and, per §0, because that
is what my compressed context thinks this project is. **The most serious finding of the pass (§3) came
from the tripwire checklist, which is the one part of my method that does not depend on my judgement
about where to look.** That is exactly what §2 of my own prompt says the tripwire section is for, and
it is the second consecutive pass (67's §3, this pass's §3) where the mechanical guard out-produced
the reasoned probe selection. If a pass 69 exists, the correction is not another instrument probe: it
is to run the product's live gates *repeatedly* and look at the distribution, which nothing in this
repo currently does.

---

## §8. PROCESS

Four rows appended to `OPEN-FINDINGS.md`. **No `Status` set, no existing row edited.** No `gates/`
file and no product file written — the only live-tree writes are this file and the four appended
rows. `/tmp/p68` and `/tmp/p68probe` are disposable and carry every fixture.
