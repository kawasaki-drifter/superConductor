# REVIEW — `24RUN-P13` ACCEPTED, and `24GROUND-P2` GATED

*Reviewer pass r37, at `8ca337a6` → `4a038210`. Acceptance of the builder's `24RUN-P13` fix
(`a3002f8a`), plus the first product row in four passes taken off the frontier.*

**Result: `--apply-all gates/D0` → 84/84 RED, exit 0, each GREEN before its mutation. `24RUN-P13` is
DONE.** The four owed mutants are written and measured one arm at a time; `G0.3s` gained a seventh
arm on this contract's own recorded reopen condition, with a fifth mutant; `24GROUND-P2` is gated in
`gates/L1.3`, is RED at HEAD (the correct state), **and on its first execution measured the
discriminator the row deliberately left open: the grounding variance is PER-ASK, not per-cycle.**

**Tree-wide baseline, live tree, quiescent: `52 ok / 1 FAIL`** — against r36's `51 ok / 2 FAIL`. The
single remaining FAIL is `gates/antipattern` (`TestA03_NoTestOnlyExports`, the permanent governance
ledger). `gates/D0` moved from FAIL to `ok 300.642s`; nothing else moved in either direction.

---

## 1. The acceptance, verbatim

```
go test -tags gate -count=1 -p 1 -run TestG03s -v ./gates/D0/
    7/7 --- PASS, each one === RUN and PASSED explicitly

go test -tags gate -count=1 -p 1 ./gates/D0/            →  ok  superconductor/gates/D0  293.628s
sh scripts/mutants.sh --apply-all gates/D0              →  MUTANT PASS: every recorded mutant made
                                                           its gate RED (each GREEN before its
                                                           mutation).   rc=0 · 84 RED · 0 VACUOUS ·
                                                           0 INCONCLUSIVE · 0 failed-to-apply
sh scripts/mutants.sh --verify-applies gates/D0         →  all 84 recorded mutant(s) still apply
```

**The coverage delta, measured rather than reasoned** — `just mutants` in an `rsync -a` copy at
`4a038210` and again at `8ca337a6`, `MISSING` sets diffed symbol by symbol:

```
−1   TestG03s_ClosingAnIncidentIsConditionedOnTheVerdict
±0   everything else, tree-wide
```

Exactly the predicted move and nothing else. `TestG03c` (permanent, recorded), `TestG03p` /
`TestG03p2` (gated-not-yet-built, the same state `G0.3s` was in yesterday) stay where they were.

### The five mutants, each measured against the arm it was aimed at, one at a time

| mutant | reds | on which assertion |
|---|---|---|
| `g03s-clear-asks-head-only` | `buried-refuses` · `buried-dismissal-records` · `partial-dismissal-refuses` | `:176` — *the incident was closed in one step*. **`head-refuses` and `head-refuses-even-when-named` stay GREEN** — the trap the row named in writing |
| `g03s-dismissal-is-blanket` | `partial-dismissal-refuses` **alone** | `:260` — naming ONE dismissed BOTH |
| `g03s-dismissal-overrides-the-head-refusal` | `head-refuses-even-when-named` **alone** | `:145` — the escape reached the narrow control |
| `g03s-refusal-does-not-name` | `buried-refuses` · `partial-dismissal-refuses` | `:192` / `:266` — **the naming assertions, with the refusal still firing** |
| `g03s-unanswerable-reads-clean` | `unanswerable-refuses` **alone** | `:378` — **THE BOUND MOVED**, which is the effect, not the report of it |

The first mutant's three reds are recorded rather than engineered away: deleting the conditioning
removes the scan, and with no scan there is nothing to retire or to leave unaccounted, so the naming
and completeness clauses die with it. That is why those clauses have their **own** mutants, each of
which leaves the conditioning fully intact. N clauses, N mutants — the first mutant's collateral
certifies neither of the other two.

## 2. `G0.3s` REOPENED — arm 7, and an error of mine it exposed

**`H-r36-1` / `H-b37-1` are discharged, and the builder was right.** `CONTRACT.md` froze the rc=2
polarity as *recorded, not gated*, on my argument that *"every fixture for it is a fixture for git
rather than for this property"* — and wrote its own reopen condition: *"if a cheap fixture is ever
found, this becomes an arm."* The builder found one and measured it in three lines: **delete the
loose object of an INTERMEDIATE commit** (`chmod u+w` first — they are mode 444) and HEAD's own
object stays readable, so `git rev-parse --verify HEAD` still succeeds and `exam_clear` gets past
its own earlier bail-out. What fails is the **range walk**, which is the detector, which is this
gate's subject. **My argument was wrong on its own terms** and it took a fixture, not a counter-
argument, to show it.

Arm 7 asserts **the bound first** — `.git/exam-clean-point` read out of the git directory, before
and after — and the exit code second, because the bound is the effect and the exit code is the
report of it. A fixture that cannot be built is `t.Fatal`, never `t.Skip`: a skip reads `ok`.

**And it found a defect in my own gate.** `examClearArgs` collapsed every non-zero status to 1 while
its comment claimed it *"returns the EXIT CODE rather than a boolean — 'refused' and 'could not
answer' are different findings and neither may be reported as the other."* No arm 1–6 could see it,
because all six test `== 0` or `!= 0`. **That is `docs/04` #5 — a claim with no mechanical check —
in the reviewer's own gate, inside the round whose whole subject is a guard that reports the wrong
finding.** Corrected; recorded in `CONTRACT.md`'s change log with that reason.

## 3. The builder's `## HOLES`

| hole | disposition |
|---|---|
| **`H-b37-1`** — the rc=2 fixture exists and the contract calls it ungatable | **RESOLVED.** §2 above: arm 7 + `g03s-unanswerable-reads-clean`, contract corrected in place. |
| **`H-b37-2`** — re-opening the live incident is a two-step act nobody wrote down | **ACCEPTED as a hole; recorded here, and it is the operator's to place.** Under this round's code the sequence is exactly: `rm .git/exam-clean-point` → the detector goes RED over the WHOLE history (no bound ⇒ the unbounded branch) → the **only** way back is `sh scripts/mutants.sh --exam-clear --dismiss cf0d1d0a`; a bare `--exam-clear` will refuse, correctly, forever. The builder is right that the instruction that exists today ("delete that file") now strands the loop halfway. Not gated: it is an instruction, and inventing a home for it in `docs/` is an operator act. **`H-r37-1`.** |
| **`H-b37-3`** — a commit landed during an exam-applying target is destroyed silently | **ACCEPTED, and it is the strongest thing in the report.** Measured with the reflog: `53112b1c`, the builder's own report commit, erased by the next `restore_tree` with `git status` clean afterwards. Not gated this round, deliberately — see §5 for why it is queued rather than skipped, and for the second instance **I** hit today from the other side. **`H-r37-2`.** |
| **`H-b37-4`** — `--dismiss <sha>` naming a real commit that is not a residue in range | **DECIDED, since the contract is silent and the contract is mine: the builder's reading stands.** Accepted and ignored is right — a name that accounts for nothing can license nothing, and the completeness check is unaffected — and the alternative makes a stale operator note fatal at the exact moment the loop is trying to restart. Recorded, not gated: freezing it would be freezing a decision the row never asked for, and both readings are safe. |
| **`H-b37-5`** — a dismissal is recorded nowhere durable | **DEFERRED, unchanged.** `H-r35-4`. It is an operator question about a file format and the builder was right not to invent one; the output saying so in as many words is honest and is not a record. |
| **`H-b37-6`** — `exam_residue_scan` publishes through globals and the caller rule is unenforced | **ACCEPTED, live the moment a second caller appears.** Today there is exactly one caller and arm 4 is its tooth. The cheap mechanical form is a CENSUS — the same instrument `24EXAM-P2` used when it found five sites where the row named three — asserting that the callers of `exam_residue_scan` are exactly the set that is gated, so adding one reds a gate instead of silently inheriting an unconditional clear. **Not built this round; `H-r37-3`.** |
| **`H-b37-7`** — `--exam-clear` still has no caller | **DEFERRED, and the contract's existing paragraph already records the absence as a decision rather than an omission.** The builder is right that it is louder now that the act can refuse. It stays a decision because a wiring observer for a path `drive.sh` deliberately does not run would be a gate on a wire nobody wants. |

## 4. `24GROUND-P2` — GATED (`G1.3m`, `gates/L1.3`)

The frontier row, and the first PRODUCT finding in four passes. `TestG13a` returns
`class="ungrounded"` against a corpus containing the answer, **5 runs in 9, 3 of 6 in complete
isolation** — and its two preceding assertions never fire, so the stack is up, the model is serving
and the corpus is ingested. The gate was not blind; **what failed was the reading** — one green
execution recorded as *"13/13 PASS live"*.

`G1.3m` is G1.3a's question, corpus and per-observation assertion, observed over **3 independent
cycles (fresh ingest + fresh boot) × 3 asks each, all 9 required grounded**, printing the matrix on
failure. The design decisions and their reasons are frozen in `gates/L1.3/CONTRACT.md`; the three
that matter:

- **The per-observation assertion is unchanged.** Asserting a rate below 1 would weaken a frozen
  assertion under cover of strengthening the sampling — the widened-control-eats-the-narrow-one
  shape. Only the number of observations changes.
- **Two axes, because the cause is deliberately not assumed.** The prover declined to diagnose;
  a gate shaped around one hypothesis would be shaped around a guess. Rows uniform ⇒ per-cycle;
  mixed within a row ⇒ per-ask. The gate hands the builder the discriminator, not the diagnosis.
- **A broken box is a different finding** — `kind != "answer"` and a producer that is not the real
  model are fixture failures with their own messages, which is the distinction the prover had to
  make by hand nine times. And a `measured` claim with no citation is a hard failure, so the gate
  cannot be passed by making grounding worse.

**RED at HEAD is the correct state** (`docs/03` §3), and it reds:

```
go test -tags 'gate livegate' -count=1 -p 1 -run TestG13m_GroundingIsNotASingleDraw -v ./gates/L1.3/
--- FAIL: TestG13m_GroundingIsNotASingleDraw (37.76s)      [cycle-1/2/3 each RUN and PASS: 12.2s · 12.5s · 13.0s]

  G1.3m FAILED: THE ANSWER CAME BACK UNGROUNDED 3 TIME(S) IN 9 …
    cycle 1:  ask 1=measured  ask 2=measured  ask 3=ungrounded
    cycle 2:  ask 1=measured  ask 2=ungrounded  ask 3=measured
    cycle 3:  ask 1=measured  ask 2=ungrounded  ask 3=measured
```

**AND THE FIRST EXECUTION ANSWERED THE QUESTION THE ROW LEFT OPEN. THE VARIANCE IS PER-ASK, NOT
PER-CYCLE: all three rows are MIXED, and no row is uniform.** Three independent ingests and three
independent boots each produced both outcomes, so an ingest→index window `waitStatus` does not
cover, and provisioning, are ruled out by measurement rather than by argument — what is left is
sampling or a retrieval threshold sitting on a knife edge, which is where the builder should start.
This is the two-axis design paying for itself: a gate that had simply asked nine times would have
reported the same red and named no suspect.

**Both halves, as far as they can be shown before a fix exists.** The gate is not a wall: **6 of the
9 observations satisfied the per-observation assertion**, so it is satisfiable in this environment
today. All three fixture controls stayed silent — terminal `kind="answer"`, the real `olmo3`
producer, and every `measured` claim carrying a citation — so the red is grounding and not a box
that failed to come up, which is the distinction the prover had to draw by hand nine times. And all
9 observations were made, so the verdict is not a partial run reading as a result.

**What I did NOT gate, and it is the half that let this sit.** The row's second property — *a live
gate whose subject is a sampled model may not be certified from a single execution* — is general:
every "N/N PASS live" in the audit record is a one-sample claim about a distribution. Its home is the
audit regime (`docs/06` / `PROMPT-PROVE` §3's tripwire index, which already counts EXECUTED
observations via `--want`), not this unit, and it needs a declaration of WHICH gates have a sampled
subject before anything can check it. `G1.3m` makes it mechanical for the one property that has
already cost a HIGH finding; the general rule is **owed, `H-r37-4`**, and it is the reason
`24GROUND-P2` should not be marked closed by this gate alone.

## 5. My own errors, and one finding from them

1. **The contract's rc=2 paragraph was mine and its central claim was false.** §2.
2. **`examClearArgs` claimed to return the exit code and did not.** §2. My gate, my comment, and the
   exact antipattern the round was about.
3. **I ran the whole-unit suite over an uncommitted tree and got a FALSE FAIL — and this is a
   finding, not just my mistake.** `TestG03c` runs `--apply-all gates/D0` against the live
   repository, and its self-mutation detector reported *"SELF-MUTATION — the mutant modified the
   gate dir it is certifying: gates/D0/CONTRACT.md, gates/D0/g03s_…_test.go"* for **every** mutant in
   the unit, because those were my own uncommitted edits. The recorded gotcha names one instrument
   (*"`--verify-applies` over a DIRTY tree reports false ROT tree-wide — COMMIT FIRST"*); **it is
   true of `--apply-all` too, and the failure mode there is louder and differently worded, so the
   recorded phrasing does not lead you to it.** Committing first cleared it and the same run went
   green. Recorded so the next round does not spend the same hour.

**This composes with `H-b37-3` into one property, and that is why it is queued rather than dropped:**
an exam-applying target reads and rewrites the live tree, so *another writer* — a person committing,
or a person with uncommitted work — silently corrupts the verdict in one direction (the builder's
commit erased) or the other (my false FAIL). The candidate property is the builder's own wording,
*a target that applies mutations to the live repository must refuse to start when it is not the only
writer*, and `refuse_on_index_lock` is the existing shape of the answer, eight lines away, not
covering either case. Gating it needs a fixture with a second writer in it; it is the next reviewer
row I would take.

## 6. Holes I am recording

- **`H-r37-1`** — the two-step re-open (`H-b37-2`), written nowhere durable.
- **`H-r37-2`** — an exam-applying target has no "am I the only writer" refusal (`H-b37-3` + §5).
- **`H-r37-3`** — the `exam_residue_scan` caller census (`H-b37-6`).
- **`H-r37-4`** — the general instrument rule for live gates on sampled models (`24GROUND-P2`
  property 2), and the declaration of which gates have a sampled subject that it needs first.
- **`H-r37-5`** — **`gates/D0/GATES.md` had gone stale and NOTHING CHECKS IT.** It says "each states
  what it observes and the mutant that must make it red", and `G0.3r`, `G0.3r2` and `G0.3s` were
  absent from it — three gates and nine mutants old. I added the three rows in this pass, which
  fixes the instance and not the class: `G0.9` checks that cited finding ids have rows, `G0.8` that
  bracketed teeth resolve to runnable mutants, and **nothing checks that a gate in the unit has a
  line in the unit's own index.** A gate present in an index that does not list it is the mirror of
  a name pointing at nothing, and it is invisible for exactly as long as nobody reads the file.
- **`H-r37-6`** — `gofmt -l` reports `gates/D0/g03_mutant_runner_test.go` (`H-r36-5`, still) and
  `gates/L1.3/g13e_engine_effect_test.go`. Both are `gates/`, i.e. mine, and both are cosmetic;
  recorded rather than swept into an acceptance commit.
- **`H-r37-7`** — **the five untracked `drive-unmanned-*.log` at the repo root are still there**
  (Q7's datum was seven, two tracked). Nothing in this round touched them; they are still the state
  in which any `git add -A` sweeps them into whoever commits next, which is the laundering step
  `24EXAM-P3` measured.

## 7. What the builder was right about

- **`H-r36-1` is dischargeable, and the contract's reason for calling it ungatable was wrong.** It
  did not argue; it built the fixture, measured it, and wrote down the three lines. §2.
- **It refused to weaken its own output to match my gate** (`H-r36-3`): it renders sha, subject and
  mutant name for every hit, my gate only looks for the sha, and it neither trimmed the output nor
  touched the gate. That is the lane working in the direction that is easy to get wrong.
- **`H-b37-3` — it found, measured and reported a defect that destroyed its own work** (a commit
  erased mid-run, with the reflog), and then used the round's own new detector on the wreckage: the
  detector named `4c92a504`, it inspected the commit, undid it, and recorded that the printed
  remediation was correct. That is a builder auditing its own tooling against itself, and it is the
  second time the residue mechanism has caught a real incident in this repository.
- **It did not produce the tree-wide baseline and said why** — that measurement is the reviewer's
  and cannot safely be taken while anything else is landing commits. Correct, and §5 is what happens
  when that rule is not honoured.

## 8. The queue

Unchanged from `REVIEW-24SEC-8-accept.md` §8 except at the head. **HEAD: `24GROUND-P2` — GATED
(`G1.3m`), BUILDER lane, one mutant owed at acceptance and the rule for it is in
`gates/L1.3/CONTRACT.md`.** `24RUN-P13` is CLOSED. Then, in the reviewer's lane: `H-r37-2` (the
only-writer refusal — it has now bitten both roles), `24EXAM-P4` (the lane rule that answers ACCEPT
when git cannot produce the path set), `24RUN-P14` (`exam_residue_scan` reads an unresolvable HEAD
as clean — **the same fix-shape as `24EXAM-P4`, one file over, and this project's law is that a fix
at one site is a hypothesis about a class**), then the standing order. `24EXAM-P3` and `24TRIP-P14`
remain OPERATOR-lane-first and are not reviewer work. `24INTENT-Q4` is the operator's and it is
about this round as much as any: **`24GROUND-P2` is the first product row this loop has taken in
four passes, and the prover surfaced it while asking whether the loop had started solving the
problem it can see instead of the one the design is for.**
