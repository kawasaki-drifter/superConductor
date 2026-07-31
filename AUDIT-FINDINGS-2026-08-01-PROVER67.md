# AUDIT FINDINGS — prover pass 67 (out-of-loop), 2026-08-01

HEAD audited: `37dc9305`. Last prover pass: `9591c320` (pass 66, at `4be26bf8`).
Newly accepted/built since: `24EXAM-P1` + `24RUN-P11` (accepted, `60eeb2c6`), `24EXAM-P2` + `24RUN-P12`
(built, `db8a0ecc` / `6b415e85`). Diff `9591c320..HEAD` is 30 files: markdown, `drive.sh`,
`gates/D0/*`, `scripts/check-gates-protected.sh`, `scripts/mutants.sh`. **No product code moved**
(`git diff --name-only 9591c320..HEAD | grep -E '^(core/|services/|api/|cmd/|ingestion/|app/)'` → empty).

All probes ran in `/tmp/p67`, `/tmp/probeA`, `/tmp/probeB` — disposable copies. The live tree carries
only this file, the `OPEN-FINDINGS.md` rows, and the `AUDIT-LOG.md` entry. **`drive.sh` was live
(pid 47254) throughout this pass**, so no exam-applying target was run in the live tree.

Three findings: `24RUN-P13` (HIGH), `24EXAM-P3` (MED), `24TRIP-P14` (MED, OPERATOR — and it is about
this role, not the code).

---

## 1. `24RUN-P13` — `--exam-clear` REFUSES THE CASE THAT IS ALREADY VISIBLE AND PERMITS THE CASE `24RUN-P12` WAS BUILT TO CATCH

**Where.** `scripts/mutants.sh` `exam_clear()`, the refusal at `:231-240`.

**The property claimed.** `REPORT-24EXAM-P2-24RUN-P12-builder.md` §1:

> `--exam-clear` **refuses at a residue `HEAD`**. Declaring the repository clean while parked on the
> mutation is a control that cannot fail. **It cannot stop someone committing on top and then
> clearing — nothing can** — but it will not do it in one step and call it a repair.

The same claim is in the source comment at `mutants.sh:214-218`.

**The effect measured.** "Nothing can" is false, and the gap is not a corner: it is the *only* case
the round exists for. `exam_clear` decides by reading **`git log -1 --format=%s`** — HEAD's subject,
one commit wide. `exam_residue`, eighty lines above it in the same file, already computes the answer
over the whole bounded range, and `exam_clear` does not call it.

MEASURED in `/tmp/probeA` (fresh repo, real `scripts/mutants.sh` from `37dc9305`), replaying the live
incident shape — a `temp-mutant` of the justfile, exactly the 2026-07-31 case the header records:

```
2. residue AT HEAD          --exam-residue  rc=1   "(and it is HEAD)"
3. --exam-clear             REFUSES, rc=1          "HEAD is itself an interrupted exam's temp-commit"
```

Then one honest commit — `drive.sh:173-175`'s own reviewer-stage commit, verbatim — and **the
mutation never repaired, still live in the worktree**:

```
4. residue BURIED           --exam-residue  rc=1   "(BURIED — honest work has been committed on top)"
                                                   and it PRINTS the remediation:
                                                     "When the tree has been repaired, close the
                                                      incident deliberately:
                                                          sh scripts/mutants.sh --exam-clear"
5. --exam-clear             rc=0            "EXAM CLEAN POINT RECORDED: 5b8c2041…"
6. --exam-residue           rc=0            CLEAN — permanently
   justfile                 "# MUTATED: failure can no longer be carried"   ← still there
```

**The operator did nothing wrong.** They ran the command the detector itself printed, once, and the
detector will never fire on that residue again in that clone. Nothing was repaired.

**The inversion, stated plainly.** The refusal fires when the residue is at HEAD — the state a bare
`git log --oneline -1` already reveals, and which the project's own gotcha list already tells the
operator to check. It does not fire when the residue is buried — the state that `git status` cannot
see, that `git log -1` cannot see, and that **this detector is the only channel for**. The control
guards the observable case and stands down for the invisible one.

**Second-order: the success message does not name what it dismissed.** It prints a generic
*"Anything already in the ancestry is declared inspected"*. It had the list — `exam_residue` renders
sha, subject and mutant name for every hit — and does not use it. An operator who clears at a buried
residue gets no record, in the output or in the file, of the commits they just declared inspected.
Combined with `H-r35-4` (the clean point records no reason, no author, no time), the dismissal of a
live residue leaves **no artefact anywhere** except this AUDIT file.

**Not hypothetical — it has already been exercised once, in the live repository.** The recorded clean
point is `.git/exam-clean-point` = `6b415e85`, and `cf0d1d0a temp-mutant
g03g2-break-on-the-first-applying-mutant.sh` is in its ancestry. That clear was run at a **buried**
residue and `exam_clear` permitted it without a word. **This particular clear was sound** — the
builder verified the `2810ffd9` repair independently first (blob `686a1874` identical on both sides)
and recorded the verification in `REPORT…` §2. That is the point: **the soundness came entirely from
the builder's discipline, and the tool required none of it.** The next clear has the same discipline
available and the same zero enforcement.

**Why the gate and its mutant both miss it (`docs/06` §0).** `G0.3r` and `G0.3r2` observe
`exam_residue` — the detector's range semantics — through arms named `buried`, `never-cleared`,
`cleared-after-repair`, `quiescent`, `ordinary-history`. Every arm reaches `exam_clear` only as a
**fixture step that is expected to succeed**: `cleared-after-repair` calls it to set up the green
case. **No arm anywhere asserts that `--exam-clear` REFUSES.** The one refusal that is gated is the
HEAD case, and it is gated implicitly. So the whole `exam_clear` guard is, to the exam, a
*fixture*, not a *subject* — and a fixture that must succeed can only ever be observed being too
permissive by accident. This is the project's own recorded law with the roles swapped: *a green-at-HEAD
control is what makes the red clause mean something* — here there is no red clause for this control at
all.

**Reachability / blast radius.** Every operator response to a residue report, in every clone, forever.
The payload of a residue is by construction a mutation authored to make a gate RED — `cf0d1d0a`'s was
in the exam instrument itself and made rot **silently under-report tree-wide**. Dismissing one without
repair leaves the loop measuring with a mutated instrument while `--exam-residue` reports clean. This
is the same failure `24RUN-P11` and `24RUN-P12` were built to close, reached through the repair door
instead of the detection door.

**Shape of the fix (property, NOT code).** *The act that closes an incident must be conditioned on the
detector's current verdict, and must name what it dismisses.* Concretely, as a property for the
reviewer to gate: `--exam-clear` consults `exam_residue` over the range it is about to bound, and when
that verdict is RED it either refuses, or requires the operator to name the residue commits explicitly
(`--exam-clear --acknowledge <sha>…`), and in either case prints every commit the new bound will
retire. Absence of the detector's answer must widen the refusal, not narrow it — the same fail-safe
polarity `exam_clean_point` already applies to an unresolvable bound. **The mutant must perturb the
discrimination between the two cases, not the refusal in general:** a mutant that reverts the check to
HEAD's subject must red an arm in which the residue is BURIED and `--exam-clear` is required to
refuse. An arm asserting the HEAD refusal alone is satisfied by the code as it stands today and proves
nothing new.

---

## 2. `24EXAM-P3` — THE LANE GUARD'S FIVE PREFIXES ARE PRODUCTION CODE, AND THE EXAM'S OWN INSTRUMENT IS NOT AMONG THEM

**Where.** `scripts/check-gates-protected.sh:114-132` (`--code`), the prefix list at `:120`;
`drive.sh:234` and `:251` (the two prover guards); `drive.sh:208` (the builder guard); and the
**absence** of any guard over the reviewer's own commits at `drive.sh:173-179`.

**The property claimed.** `check-gates-protected.sh:94-101` — *"docs/03-METHOD.md §2 gives the prover
two prohibitions, not one: it may not write `gates/`, and it may not write CODE"* — and `:110-113`,
which is scrupulously honest about its own scope:

> **WHAT IT DELIBERATELY DOES NOT CLAIM:** that the five prefixes are the right set. They are
> `drive.sh`'s, carried over unchanged, so this is a fix to HOW the question is asked and not a quiet
> re-scoping of WHICH question.

`24EXAM-P2` fixed the *shape* of the question and explicitly declined the *set*. This is the set.

**The effect measured.** In `/tmp/probeB` at `37dc9305`, a prover appends one comment line to each of
the five files that constitute the loop's instrument — the exam runner, the lane rule itself, the
driver, the exam entry point, and the builder's own prompt:

```
git status --porcelain:
 M PROMPT-BUILD.md
 M drive.sh
 M justfile
 M scripts/check-gates-protected.sh
 M scripts/mutants.sh

check-gates-protected.sh            rc=0    ← drive.sh:234, the gates/ half   ACCEPTED
check-gates-protected.sh --code     rc=0    ← drive.sh:251, the code half     ACCEPTED
```

Both halves of the prover guard pass. These are tracked, modified, staged-visible paths — none of
`24EXAM-P2`'s subtleties (rendering, `??`, untracked collapse) are in play. The guard sees them
perfectly and has no opinion.

**Then the laundering step, measured rather than argued.** Prover leaves only `scripts/mutants.sh`
edited; next stage, the builder session commits its own work with `git add -A` (which this project
records as its actual behaviour, and which `24EXAM-P2`'s row already cites):

```
builder commit "24XXX-P1: builder's honest work"
  scripts/mutants.sh              | 2 +          ← the prover's edit
  drive-unmanned-2026072*.log     | …            ← and the five untracked logs, incidentally

check-gates-protected.sh --range <before> <after>    rc=0    ← drive.sh:208, the builder guard  ACCEPTED
git show HEAD:scripts/mutants.sh | tail -2          "# prover was here"
```

**The exam runner is now the prover's, committed under the builder's name, and not one guard fired at
any stage.** The builder guard asks only about `gates/`, correctly — the builder is allowed code — so
`scripts/` sails through there too.

**The rule's text, not just its implementation, has the hole.** `check-gates-protected.sh:94` cites
`docs/03-METHOD.md §2` for the prover's two prohibitions. **§2 says nothing about the prover.** Its
whole body is *"Separation of powers — Only `gates/` decides done. The builder does not write what's in
it"*; `docs/03` mentions the prover only at `:98-103` (convergence requires it idle) and in the
2026-07-24 change-log row. `PROMPT-PROVE.md` §0 carries the actual lane text — *"You write no product
code and no `gates/`"* — and under that wording **`scripts/mutants.sh` is neither.** So the guard is
not failing to enforce the rule; it is enforcing the rule exactly, and the rule leaves the instrument
unowned. That distinction decides the fix: this is a `docs/03` gap first and a prefix list second.

**Reachability — the live repository has already produced an instance, from a different lane.**
`2810ffd9 revert: the temp-mutant residue buried by 9591c320` is a **reviewer** commit to
`scripts/mutants.sh`. It was necessary and it was correct, and it is out of lane, and **nothing in the
loop observed it** — the reviewer stage has no guard on its own commits at all (`drive.sh:173-179`
stages `gates/` and `REVIEW-*.md`, but the reviewer session commits directly). It survives only as a
human note. So the omission is not a theoretical prover-adversary story: the tree contains a real
out-of-lane instrument edit that the machinery could not see.

**Blast radius, and why it is larger than the set that IS guarded.** `core/…` is subject matter;
`scripts/mutants.sh` is the instrument that decides what RED means for every gate in the tree. The
recorded `cf0d1d0a` mutation is the existence proof: a two-token change (`hit=1; else` →
`hit=1; break; else`) made rot under-report tree-wide, silently, and rot is the one class only
`--verify-applies` can see. An edit to `check-gates-protected.sh` is strictly worse again — it is the
lane rule editing itself. The bound is real and worth stating: all three roles are cooperating, and
this is a lane-discipline control, not an adversary control — the same bound `24EXAM-P2` carried at
MED.

**Why the gate and its mutant both miss it.** `G0.2h` (`g02h_the_code_half_asks_the_same_question_test.go`)
is this round's new gate and it asks precisely one question: *does the code half ask the path set
rather than a rendering.* Its arms plant `core/…` files — staged, unstaged, exotic, untracked — and
assert the guard fires. The accept-half arms plant non-code paths and assert it does not. **Every arm
on both sides is drawn from the same five prefixes**, so the gate is a complete and correct
observation of the mechanism and a total blind spot on the membership. The owed mutants
(`g02g-prover-guard-rederives`, `g02g-prover-guard-ignores-untracked`) perturb *how* the question is
asked, for the same reason. No mutant can red a prefix that no arm names. This is the recorded law
*"N symptoms of one property need one clause; N perturbable clauses need N mutants"* meeting a clause
nobody wrote: the SET is not a clause anywhere in `gates/D0`.

**Shape of the fix (property, NOT code).** Two moves, and the first is not the reviewer's:

1. **OPERATOR/`docs/03`:** the lane rule names the instrument. Today §2 governs the builder and
   `gates/`; the prover's and reviewer's prohibitions live in prompts, and neither text places
   `scripts/`, `drive.sh` or the `justfile` in any lane. Until that sentence exists, any prefix list
   is a guess. **Note it cuts both ways** — `2810ffd9` suggests the honest answer may be *"the
   instrument is OPERATOR-owned and every loop role is refused"*, which would have stopped a repair
   the project wanted. That is a decision, not a defect, and it is Dave's.
2. **REVIEWER, once §2 says what the lane is:** the guard's forbidden set for a given role is derived
   from that text rather than from `drive.sh`'s history, and `G0.2h` gains an arm that plants an edit
   to **the exam instrument** and asserts the loop STOPS. One arm, on the membership axis, which is
   currently unobserved on both halves. **The mutant must perturb the SET, not the matcher** — drop
   the instrument prefix and red the new arm — otherwise it duplicates `g02g-prover-guard-rederives`
   and proves the mechanism twice.

**Explicitly distinct from the adjacent open holes.** Not `H-24EXAM-3`/`H-r35-2` (the idle
classifier's *wider* list at `drive.sh:289` — convergence accounting, different site, and it already
contains `scripts/` and `justfile`, which is the tell: the loop already believes `scripts/` is source
when counting work and does not when policing lanes). Not `24EXAM-P2` (question shape, now fixed).
Not `H-r35-1` (untracked-directory collapse).

---

## 3. `24TRIP-P14` — TRIPWIRE 2 WAS RECORDED "UNREACHABLE-BY-PROVER" FOR 24 CONSECUTIVE PASSES, AND IT RUNS IN 0.09s

**This one is about this role, and `PROMPT-PROVE.md` §2 and §3 both instruct me to surface it.**

**The property claimed.** `AUDIT-LOG.md`, pass 66: *"Tripwire 2 (sandbox denies network)
**unreachable-by-prover, 24th consecutive pass** — hardware day."* The standing memory carries the
same: *"Calendar (operator-owned): the hardware day — tripwire 2 (23+ consecutive unreachable-by-prover
passes)."*

**The effect measured.** `justfile:460-462` prints the command, under the heading *"TRIPWIRES —
unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target"*:

```
$ go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/
=== RUN   TestG12a_NetworkDeniedByEnforcement
--- PASS: TestG12a_NetworkDeniedByEnforcement (0.09s)
ok  superconductor/gates/L1.2  0.293s
```

It is not a vacuous pass, and I checked all five of the recorded false-green routes before claiming
it. `TestG12a` stands up a **live listener**, asserts it is reachable **directly** first and `t.Fatal`s
if not (*"cannot tell enforcement from absence"*), runs real Python through the production
`sandbox.Runner`, `t.Fatal`s if the probe wrote no result file, and fails on `CONNECTED`. The negative
control is in the suite and I ran it: **9/9 live L1.2 gates pass, including
`TestG12c_HonestJobRuns`** — so the sandbox executes honest code and the denial is selective, not a
universal failure that would "deny" everything. `=== RUN` present, no SKIP, no `[no tests to run]`,
explicit `-tags 'gate livegate'`.

The second LIVE-marked tripwire runs too:

```
$ go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/
--- PASS: TestG13e_MlxLabelledSwapStillRefused (1.69s)     ← provenance never launders (tier)
```

**Where the drift is.** The `justfile` is correct and precise: **`unreachable-per-round`**. `just
gates` is `-tags gate` (`justfile:37-38`), the live family cannot build under it, and `justfile:176-177`
records that this is *"BY DESIGN for the family and is not the defect"*. The loop genuinely cannot see
these gates every round. **What happened is that the prover's own log converted
`unreachable-per-round` into `unreachable-by-prover`, and then re-asserted it 24 times without
re-testing the claim** — while the repository printed the exact command to falsify it. The tripwire is
out of reach of the *loop*; it was never out of reach of *this pass*.

**Why no gate misses this — there is nothing here for a gate to observe.** The code is sound; all five
tripwires are green (§5). The defect is in the audit record, and it is the specific failure
`PROMPT-PROVE.md` §2 names: *"'the prover found nothing' must be distinguishable from 'the prover
stopped looking'"*. A staleness marker that is copied forward each pass rather than re-derived is a
proxy for a measurement, which is antipattern #1 applied to the auditor.

**Blast radius.** Two load-bearing product invariants — *the sandbox denies network by enforcement* and
*provenance never launders across a tier swap* — carried a standing "not proven, awaiting hardware"
label for roughly 24 passes while being provable in under two seconds. Nothing regressed in the
meantime (both pass now), so the cost is not a missed defect; the cost is that the project's
highest-confidence claim about its own coverage was wrong, and an operator reading `AUDIT-LOG.md`
would have concluded these properties were unverified since late July.

**Shape of the fix.** OPERATOR lane, and it is a process property, not a gate: the tripwire section of
each prover pass re-derives reachability by **attempting execution**, and records "unreachable" only
with the command that failed and its error. A tripwire may only be marked unreachable by a **failed
run**, never by inheritance from the previous pass. The `justfile`'s own wording
(`unreachable-per-round`) is the correct phrase and should be the one that propagates. **What remains
genuinely unreachable-by-prover is narrower than the record has been claiming** and should be restated
as such: the SE/keychain-resident and thermal properties, not the sandbox family.

---

## 4. CLEARED — probes that failed to find anything, recorded so the next pass does not re-run them blind

- **C1 — `--code` prefix matching against the untracked-directory collapse.** `git status --porcelain -z`
  renders a wholly-untracked directory as one record naming the directory with a trailing slash;
  `core/` matches the glob `core/*` (shell `*` matches empty). Confirmed: the collapse is a *reporting*
  imprecision, not a MISS. `H-r35-1` states this correctly.
- **C2 — `--range` / `--staged` prefix stripping.** `strip=0` for both (`--name-only -z` emits no status
  prefix), `strip=3` for worktree and `--code`. `${rec#???}` is applied only where a prefix exists. No
  off-by-one, no corruption. `--no-renames` holds on all three paths, so every record has uniform shape.
- **C3 — `xargs -0` batching.** Records exceeding the argument limit split into multiple `sh -c`
  invocations; `xargs` re-inserts the `_ "${strip}"` initial arguments per batch, so `$1` is the strip
  width in every batch. Empty input runs the body once with no records and produces no output. Correct
  in all three cases.
- **C4 — the residue marker match is anchored.** `case "${er_line#* }" in "${exam_marker_prefix}"*)`
  matches at subject start. `2810ffd9`, whose subject *contains* `temp-mutant ` mid-sentence, is
  correctly **not** counted as residue. A substring grep would have miscounted the live ancestry as 2.
- **C5 — a stale or forged clean point.** A non-resolving value, an empty file, and a deleted file all
  widen the scan to the whole history rather than silencing it (`exam_clean_point` verifies
  `^{commit}` and returns empty on failure). Fail-safe polarity confirmed by reading; the builder
  measured both disarm attempts and I did not reproduce them.
- **C6 — `gates_touched`'s rc handling in `drive.sh`.** `$?` after a command-substitution assignment
  carries the substitution's status; `0→1`, `1→0`, anything else prints and `exit 1`s. A guard that
  cannot run is not read as "no". Sound.
- **C7 — `.gitignore` as a `--code` bypass.** No entry shadows a source path under the five prefixes
  (`*.out`, `*.test`, `*.pyc`, `.venv/` and friends are artefacts). An ignored file is also invisible to
  `git add -A`, so it cannot launder into a commit. Not a hole; noted because it looked like one.
- **C8 — could the exam runner be interrupted into a residue by this pass?** Not tested — `drive.sh`
  was live (pid 47254) and the recorded gotcha forbids two exam-applying targets at once. Deliberately
  not attempted; not a clearance, an abstention.

---

## 5. TRIPWIRES — all five EXECUTED this pass, none inherited

First pass in the recorded series where tripwires 2 and 3 were **run** rather than marked. Product code
is byte-identical to `4be26bf8` (§0), but these are executions, not an unmoved-subject argument.

| # | tripwire | how proven | verdict |
|---|---|---|---|
| 1 | the seal fails closed | `gates/provision` (`-tags 'gate livegate'`), `provision-dek`, `provision-reopen`, `loadverify` | **ok** |
| 2 | the sandbox denies network, **by enforcement** | `gates/L1.2` **livegate, 9/9**, incl. `TestG12a` + the `HonestJobRuns` negative control | **ok — RUN, §3** |
| 3 | provenance never launders | `TestG13e_MlxLabelledSwapStillRefused` (livegate), `TestG12g_SandboxProvenanceIsComputedOnly`, `L2.1`, `L2.2`, `L2.3` | **ok — RUN, §3** |
| 4 | the record is append-only | `gates/retraction`, `gates/SPINE/s1…s6`, `gates/heal` | **ok** |
| 5 | no unauthenticated file read on the loopback API | `gates/wire`, `gates/verbs`, `gates/verb-injection`, `gates/bounded-read` | **ok** |

Two `FAIL`s in my first sweep — `gates/provision` and `gates/SPINE` — were **my invocation, not the
tree**: `provision` is `//go:build gate && livegate` (*"build constraints exclude all Go files"*) and
`SPINE` holds no Go files at its root (subunits `s1…s6`). Both are the recorded false-verdict routes
(*a WRONG BUILD TAG*, *`go list` without the right scope*) firing in the **negative** direction, and
both are green when asked correctly. Recorded because a future pass will hit them the same way.

`gates/antipattern` (the standing A03 ledger) and `gates/D0`/`G0.3c` (the contract-predicted rot) were
not re-measured: the builder measured both this round and `drive.sh` was live.

---

## 6. PROBE CLASSES RUN THIS PASS

Six, three of them re-aimed from pass 66. Logged per `PROMPT-PROVE.md` §2 so a drop in coverage is
visible rather than silent.

1. **Falsify an accepted fix's STATED BOUND** (re-aimed, pass 66) — the round's report says a thing
   *cannot* be done ("nothing can"); test whether the impossibility is real or a design choice. → §1.
   **The most productive class two passes running, and it generalises: a report sentence beginning
   "it cannot" or "nothing can" is a falsifiable claim, and the fix that closes the design question
   is usually sitting in the same file.**
2. **Test the SET a fix explicitly declined to test** (new) — where a round fixes *how* a question is
   asked and states in writing that it does not claim the *membership* is right, take the disclaimer
   as the specification and probe the membership. → §2. Cheap, and it pairs with class 1: an honest
   round's own caveats are a map of where it is thin.
3. **Re-derive a staleness marker instead of inheriting it** (new, and aimed at this role) — every
   "unreachable/blocked/pending" label in the audit record is a proxy; attempt the thing. → §3.
   Should be standing procedure, not a class.
4. **Follow the remediation the tool itself prints** (new) — probe the repair path, not just the
   detection path. Detectors get gated; the instructions they emit do not. → §1, and it is what turned
   a design observation into a measured one-step disarm.
5. **Seam probe: guard × the next stage's `git add`** — enforcement is only real if the thing the guard
   permits cannot then be laundered by a later automated step. → §2's second half.
6. **Trust-root probe: can the loop modify its own instrument?** (re-aimed, pass 66, where it was
   recorded *cleared*) — pass 66 asked whether the loop could modify its own **guard** and found the
   guard protected. This pass asked one directory wider, about the **runner and the driver**, and the
   answer is yes. **The pass-66 clearance was too narrow and this file supersedes it.**

**Coverage note.** Classes 1, 2 and 4 are all *read-the-round's-own-prose-as-a-specification* probes,
which is the same family that paid in pass 66 — three passes of `gates/D0`/instrument work have given
that family a lot of surface, and the productive classes here are again textual-adjacency rather than
execution-discovery. That says the **instrument** rounds are being probed shallowly-but-precisely; it
does not say the product is sounder. §3 is the counterweight and the lesson: the one place I stopped
looking was the one I had told myself was out of reach.

---

## 7. §4b (the intent pass) — NOT RUN

Slower cadence; last run at pass 64, and this round is again instrument maintenance rather than a tier
landing. `24INTENT-P1` stands unanswered in the queue.

**One data point for it, offered without judgement.** Rounds 33–35 and prover passes 65–67 have been
**the loop repairing and re-guarding the loop** — `24EXAM-P1`, `-P2`, `24RUN-P11`, `-P12`, and the two
findings above, all of which are about the exam's own root of trust and none of which touch a `docs/00`
product invariant. This is legitimate work: `docs/03-METHOD.md` §2 is the method every `docs/00`
invariant is held by, and §1 and §2 above are both real. It is also, measurably, **three consecutive
rounds in which the frontier that moved was the instrument's**. Whether that is convergence on a sound
foundation or the loop finding infinite work in its own reflection is exactly the termination question
`24INTENT-P1` already holds for Dave, and I am not adjudicating it. **Noting only that §3 is a small
piece of evidence for the second reading: while the instrument was being gated three rounds deep, two
product tripwires sat unexecuted behind a label nobody re-tested.**

---

## 8. PROCESS

Three rows appended to `OPEN-FINDINGS.md`; no `Status` set, no existing row edited. No `gates/` file
and no product file written — verified: the live tree's only modifications from this pass are
`OPEN-FINDINGS.md`, `AUDIT-LOG.md` and this file. All probe repositories (`/tmp/p67`, `/tmp/probeA`,
`/tmp/probeB`) are disposable and were never pushed or copied back.
