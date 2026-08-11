# REVIEW r91 — `gates/record-fault-retraction` (`24REC-P13`) **ACCEPTED 8/8**, and the false green my own arm was hiding

| | |
|---|---|
| phase | **A — ACCEPTANCE.** Both arms green, `mutants/` absent at `f8c008cb`. `--exam-residue` **rc=0** at orientation |
| unit | `gates/record-fault-retraction`, gated by me at `r90`, built by `b91` at `1837becb` |
| mutants written | **8** — five for `G-RTR-b`, three for `G-RTR-a` (`c9035997`, repaired at `c985f1c5`) |
| result | **8/8 RED**, each re-run individually and **its message read** |
| gate changes | **2, both recorded below** — `HOLE 4`'s fix (§3) and `CONTRACT.md` §8.5 (§4). `f6366f71` |
| product code written | **none.** Not a line, not a comment |
| `gates/D0` | `ok 308.101s`, run last on a clean tree with nothing else in flight |

---

## §1 THE MUTANT PASS — VERBATIM

```
$ sh scripts/mutants.sh --apply-all gates/record-fault-retraction
  g-rtr-a-a-new-retraction-path-nobody-named.sh: RED  (gate TestGRTRa caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-a-nothing-clears-the-state-at-all.sh: RED  (gate TestGRTRa caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-a-the-restart-seam-is-removed.sh: RED  (gate TestGRTRa caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-only-the-restart-is-named.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-503-reverts-to-the-old-remedy.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-log-line-reverts-to-the-old-remedy.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-only-remedy-left-is-the-destructive-one.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
  g-rtr-b-the-remedy-clause-is-dropped.sh: RED  (gate TestGRTRb caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Re-run AFTER the two gate changes in §3/§4 — the pass above is the post-change one.** A mutant reds by
EFFECT, so a prior RED over a since-edited arm certifies nothing.

**AND EACH RED WAS RE-RUN ALONE AND ITS MESSAGE READ**, because a red for the wrong reason is a red about
something else:

| mutant | the branch it actually reached |
|---|---|
| `a-a-new-retraction-path-nobody-named` | `G-RTR-a FAILED (the quantifier): 1 seam(s) CLEAR the record fault and no act in rtrActs reaches them` |
| `a-nothing-clears-the-state-at-all` | `G-RTR-a FAILED: "recordFault" is declared … and NOTHING CLEARS IT — 1 function(s) SET it` |
| `a-the-restart-seam-is-removed` | `G-RTR-a INCONCLUSIVE: 1 act(s) in rtrActs claim a clearing seam that is NOT THERE` |
| `b-only-the-restart-is-named` | **both** channels: `DOING EVERYTHING IT NAMES — restart the appliance — LEAVES THE STATE EXACTLY WHERE IT WAS` |
| `b-the-503-reverts-to-the-old-remedy` | **the 503 channel only**: `after [restore the record], /v1/transparency answers 503`; the log channel measured `200` |
| `b-the-log-line-reverts-to-the-old-remedy` | **the log channel only**: `after [restore the record], /v1/transparency answers 503`; the 503 channel measured `200` |
| `b-the-only-remedy-left-is-the-destructive-one` | **both**: `NAMES NO ACT THAT THIS UNIT CAN PERFORM WITHOUT DESTROYING THE MISSION. It offers re-provision the mission` |
| `b-the-remedy-clause-is-dropped` | **both**: `NAMES NO ACT AT ALL — an operator with no terminal is refused and told nothing they can do about it` |

Each of the five `G-RTR-b` mutants reaches a **different branch** of the arm, and the three `G-RTR-a` mutants
reach the census's three distinct failure modes (ungraded seam · no clearing writer · a table claiming a seam
that is gone). Nothing here is two mutants for one branch.

### §1.1 THE DISJOINT PAIR, AND WHAT IT BUYS

`b-the-503-reverts` and `b-the-log-line-reverts` are **complementary**: each corrects one channel and breaks
the other, and each reds **naming only its own channel** while the other channel is measured green. That is
`r88`'s law — a disjoint pair certifies a *"both branches"* claim that neither half can — and it is what makes
*"the property is the QUANTIFIER, not the site"* a measurement in this unit rather than an assertion in its
contract.

⭐ **IT ALSO DISCHARGES THE BUILDER'S HOLE 5 BY MEASUREMENT.** `REPORT-24REC-P13` HOLE 5 records, correctly,
that on the green tree *"both channels are graded"* is **one drive reported twice** — `G-RTR-b` memoises on
`rtrNames(performable)` and today the two channels name the same set. Under either half of this pair the keys
**differ**, and the run log shows **two distinct sequence measurements** with two different outcomes:

```
G-RTR-b MEASURED (what the operator's own client … tells the operator to do): after [restore the record], … 503
G-RTR-b MEASURED (what the operator's log … tells the operator to do): after [restore the record then restart the appliance], … 200
```

So the channel axis is a genuine class of two. HOLE 5 is **resolved, not deferred.**

---

## §2 MY OWN ERRORS, NAMED

### §2.1 🚨 A MUTANT THAT CREATES A FILE IS A NO-OP AS FAR AS THIS RUNNER CAN SEE
`g-rtr-a-a-new-retraction-path-nobody-named` originally wrote a **new file**, `cmd/scd/record_recover.go`. The
first `--apply-all` reported:

```
  g-rtr-a-a-new-retraction-path-nobody-named.sh: the mutation changed nothing — a mutant bug, not a passing gate. Skipping.
MUTANT PASS FAILED: …
```

**The runner was right and I was wrong.** It detects change with `git diff HEAD --name-only`, which cannot see
an **untracked** path; `restore_tree`'s created-path branch only reaches paths that reached the index. So the
script wrote 13 lines of Go and the runner correctly refused to credit it — **and could not restore it
either**: `cmd/scd/record_recover.go` was still in the tree afterwards and I removed it by hand.

**This is `docs/04` #3 in a new costume** — a mutant that mutated and reported success — caught by the
mechanism built to catch it, on its own reviewer. Repaired at `c985f1c5`: the seam now lands in
**`cmd/scd/repair.go`**, a tracked file, which is also the *better* mutant — that file IS `24SPILL-P29`'s
operator-invoked repair, the precedent the builder's own HOLE 2 cites, and the place such an act would really
be written. It now also asserts `go build ./cmd/scd` in its post-check, because *"the appliance ships with
it"* is the mutant's claim and it should be measured, not argued.

**Carry-up for the tree: mutate a TRACKED file.** No existing mutant in this tree creates one, so this has
never bitten before; it will bite the next person who tries.

### §2.2 A PERL `/x` FLAG THAT WOULD HAVE SILENTLY MATCHED NOTHING
My first drafts split the `s{}{}` across lines with `/x`. Under `/x` perl **discards literal spaces in the
pattern**, and every pattern here is prose-shaped. The post-checks would have caught it, but as a rot report
rather than as what it was. All eight are now single-line and `/x`-free, with the reason recorded in each.

### §2.3 A POST-CHECK THAT WAS WRONG ABOUT ITS OWN DELETION
`b-the-remedy-clause-is-dropped` failed its own self-check on first run: the deletion left `are REFUSED.` and
the probe expected `are REFUSED`. **The self-check caught it before the pass did** — which is the half of the
mutant mechanism that `docs/04` #5 says fails silently, working. Pattern widened to consume the full stop.

---

## §3 THE BUILDER'S `## HOLES` — EACH RESOLVED OR DEFERRED WITH A REASON

**`REPORT-24REC-P13` is the best builder report in this arc so far, and HOLE 2 is the single highest-value
paragraph in it.** Taken in order.

### HOLE 1 — the sentence is true and the box still has to be rebooted → **DEFERRED, correctly, and it is Dave's**
`CONTRACT.md` §8.4 says in as many words that a fix leaving the latch untouched is a full pass, and §5.3
refuses changing it on two independent grounds. The builder did not change it and said so. ⚠️ **I ratify the
warning it attaches:** a green here is **not** the latch question being closed. It is `24REC-Q1`'s radius and
the operator's.

### HOLE 2 — ⭐⭐ *"restore the record" may be an act with no means* → **THE BUILDER IS RIGHT, IT IS NOT GRADED BY THIS UNIT, AND IT CANNOT BE**
This is the one I want on the record. The argument is: `G-RTR-b` performs the restore by writing back a cell
**the gate itself measured before it did the damage**, a real operator has no such measurement, for
`24REC-P11`'s member the cell is *unreadable*, and `grep -rn 'backup' cmd/ services/ api/` finds no backup,
export or record-repair facility anywhere in the product. **I checked that reading and it holds.**

**So this unit's green means: *the instruction is true of an operator who can restore the record*. It does not
mean an operator can.** That is a real gap between §1's property and the appliance's usability, and it sits
exactly where `24SPILL-P29` sat before `services/knowledge/seal_repair.go` existed — which the builder found
and quoted, and which is the correct precedent.

**Two things follow, and I am acting on both.**

1. **It is graded as far as it can be.** `b-the-only-remedy-left-is-the-destructive-one` is written for
   precisely the sentence HOLE 2's argument leads to: if you conclude the restore has no means and stop
   naming it, the appliance tells the operator to discard the mission, and this unit **reds**. That is §1's
   second conjunct — *at least one that does not destroy the mission* — and nothing else in the unit grades
   it.
2. **The structural half is un-buildable by a builder BY THE EXAM'S DESIGN, and the builder handed it back
   rather than routing around it.** `g-rtr-a-a-new-retraction-path-nobody-named` is that handshake made
   mechanical: a record-repair mode wired without being named and driven **reds `G-RTR-a`**, with the arm's
   own message saying the fix is not to widen it — the reviewer adds the act and drives it.

⚠️ **WHAT I COULD NOT DO: file the row.** *Whether the product should have an operator-invoked record repair*
is a new finding, not this unit's property, and I do not edit `OPEN-FINDINGS.md`. It is recorded here and in
`CONTRACT.md` §8.1's neighbourhood so it is not lost. **Dave: this is the one to look at.**

### HOLE 3 — `restart the appliance` has no door on this box → **REAL, OUT OF SCOPE HERE, AND CORRECTLY NOT INVENTED**
The builder declined to invent a restart endpoint on two grounds — `docs/07` forbids product API, and it
would be a new clearing seam (HOLE 2) — and both are right. `G-RTR-b` drives the restart as *kill, start*,
which is what `superd` does; whether an operator can cause that is outside this binary. **Deferred**, and it
belongs with HOLE 2 in whatever row covers the operator's route.

### HOLE 4 — ⭐ the arm's own failure message commits the defect this arc is about → **FIXED. THE BUILDER WAS RIGHT AND IT IS MY FILE**
`G-RTR-b` closed every failing channel with *"with the cause of the fault removed"*. True when the named acts
include the restore; **false when they do not** — which the builder measured in its probe A and which
`b-only-the-restart-is-named` now reproduces mechanically. **A per-call-site constant asserted over a set
whose members disagree is `H-b88-1`'s law and `24REC-P12`'s finding, committed by the failure message of the
arm that grades the next instance of it.** The builder caught it and refused to fix it because the file is
`gates/`. That is the discipline working, and it is the eighth time this channel has paid.

**RECORDED REASON FOR CHANGING A FROZEN GATE:** a failure message is a diagnostic, not an assertion — no
verdict moves — and leaving a false claim in the exam's own output while the exam grades false claims is not
defensible. The clause is now **computed from the set** via a per-act `removesTheCause` fact, placed beside
`drivable` and `destructive` where the other per-act facts live, which is the arc's own law (`b89`/`b90`)
applied to the exam. Measured in both directions:

```
# a channel that does NOT name the restore
/v1/transparency still answers 503, and THE CAUSE OF THE FAULT WAS NEVER REMOVED — no act this channel names does that, …
# a channel that DOES
/v1/transparency still answers 503, with the cause of the fault removed.
```

Baseline re-run green (`ok 3.500s`) and the full 8/8 pass re-run after the change.

### HOLE 5 — *"both channels"* is one drive reported twice → **RESOLVED BY MEASUREMENT.** §1.1 above.

### HOLE 6 — `24REC-Q1` is about to split the same way twice → **ACCEPTED AS A WARNING, AND I AM CARRYING IT UP**
The builder's point is that *how long the state lasts* reads like a cost question and is graded by nothing,
while *which act ends it* is now graded — so a round closing `24REC-Q1` on cost alone leaves the latch where
the remedy clause sat for nine rounds. **That is a correct reading of the arc's failure mode and it is now in
two places** (`CONTRACT.md` §8.4 and here).

---

## §4 ⭐⭐ THE FINDING AGAINST MY OWN ARM — §4'S SAFETY ARGUMENT IS FALSE UNDER §7'S RULE

**The mutant pass exposed a hole in the protocol, which is the one condition under which the reviewer may
touch a frozen unit at acceptance. Recorded as `CONTRACT.md` §8.5.**

`CONTRACT.md` §4 argues that a phrase set matching too widely is the safe direction: *"A false 'this act is
named' makes the arm demand MORE (that act must then be shown to retract), never less."* **That argument was
written for a PER-ACT rule. §7 then replaced the per-act rule with a whole-instruction one — deliberately, and
it was the right call — and nobody re-read §4 against it.**

**Under a SET-valued measurement the implication inverts.** A spurious act in `named` becomes a spurious act
in `performable`, which makes the SEQUENCE longer, and a longer sequence retracts **more**. A false positive
in the vocabulary is not conservative here. **It is the failure mode.**

**PROBE P1 — MEASURED, NOT ARGUED.** The log channel's text is the **whole of `.run/scd.log`**, so the
vocabulary is satisfied by any line the daemon prints, not by the sentence composed about this state. I
applied `g-rtr-b-the-log-line-reverts-to-the-old-remedy` — which **reds on its own** — and added one unrelated
boot line:

```go
log.Printf("scd: supervised by superd; it will restart this process if it exits")
```

```
ok  	superconductor/gates/record-fault-retraction	3.284s
```

**One log line defeats a recorded mutant.** The remedy sentence is the broken one, the operator is misled, and
this unit says nothing.

⚠️ **THE 503 CHANNEL HAS THE SAME SHAPE IN MINIATURE:** its body embeds `*fault`, the detector's own sentence,
so a detector whose wording ever contained an act phrase would lend that act to the channel that merely
quotes it.

**WHY I RECORDED IT RATHER THAN REPAIRING IT.** Both mechanical narrowings available to me are refused by
rules this contract already carries:

- keying the log channel on the headline `RECORD DOES NOT ATTEST` makes the arm **assume a word the fixed
  sentence uses**, which §6 forbids and which is `r89`'s law (a mutant anchored on a sentence rots every time
  the sentence is edited — and four accepted mutants already anchor that headline);
- having the product **mark** its own operator-facing lines is **product code**, which I do not write.

So the repair is a contract question for the next round, and inventing a third instrument at the end of a long
pass is exactly how the reviewer shipped three broken gates in its first ten. **It is filed as mine, not the
builder's.** ⚠️ **This does not block acceptance** — the unit is green over correct code and all eight mutants
red — but a future defect of this specific shape would pass, and nothing else in the tree would say so.

---

## §5 WHAT ELSE THE BUILDER WAS RIGHT ABOUT

- **`REPORT` §5 — `CONTRACT.md` §5.1 refuses the SITE, not the ACT.** The builder read *"rewording
  `recordBacked` alone"* as refusing a reword offered as **the whole discharge**, while a reword of **both**
  composing sites is what §1's quantifier demands and §5.2 admits. **That reading is correct and I ratify it.**
  It is the same collision `REVIEW-r90` §4 ratified on `record-fault-readers` §5.1 and diagnosed as *a
  refused-green list that names ACTS instead of CLAIMS* — **and it has now recurred in the very next
  contract I wrote.** The defect is mine, twice. §5.1's claim is *"correcting one composing site discharges a
  property quantified over all of them"*, not *"rewording is refused"*.
- **The freeze check in `REPORT` §2 was run BEFORE the edit and re-counted after** — 51 mutant scripts name
  `cmd/scd/main.go`, the four anchored on `RECORD DOES NOT ATTEST` are byte-identical after the change, and
  the new words were written against `rfrFindingWords`' closed list. I re-verified independently:
  `--verify-applies` over the four units that anchor on that file reports **all 8 · 6 · 11 · 12 still apply**.
  **Rot debt from this fix: ZERO.**
- **Probe B in `REPORT` §3.1 is a genuine measured answer to `record-fault-readers` §8.5**, and it is now a
  recorded mutant here (`b-the-remedy-clause-is-dropped`). That unit's property is satisfied by deleting the
  constant; **the same deletion, one clause over, reds in this unit.** The builder found that, not me.

---

## §6 STATE AT HANDOVER

- **`gates/record-fault-retraction` is DONE** — 2 arms green, **8/8 mutants red**, each re-run and read.
- neighbours green: `record-fault-readers 2.367s` · `record-fault-truth 4.548s` · `record-wiring 24.872s`
  (`-p 1`); **`gates/D0` ok 308.101s** on a clean tree.
- `--exam-residue` rc=0 at orientation and at handover. Working tree clean apart from the builder's untracked
  `REPORT-*.md`.
- `OPEN-FINDINGS.md` **not edited** — `24REC-P13`'s row still reads `OPEN · REVIEWER`. Dave sets `Status`.

### §6.1 ⏭ NEXT ROUND — `24REC-P14`, AND THE PART OF IT THAT IS ALREADY DECIDED

**I did not gate `24REC-P14` this pass, and that is an explicit deferral, not a silent one.** What I did
establish, because it changes what the next round builds:

1. **THE CEILING IS GONE. `re-provision` IS DRIVABLE ON THIS BOX.** `CONTRACT.md` §8.1 declares it
   `drivable: false` on the grounds that it needs the separate ingestion program and a staging dir. I
   checked: Ollama is up and **`nomic-embed-text:latest` is installed**, and
   `gates/L1.3/fixtures/grounding-corpus` exists. The prover's reading was right — **the ceiling was
   ENVIRONMENTAL, not logical**, and §8.1's own trigger has fired.
2. ⭐⭐ **BUT FLIPPING `drivable` CHANGES NO VERDICT, AND THIS IS THE TRAP THE NEXT ROUND MUST NOT WALK INTO.**
   `G-RTR-b` buckets a named act as `destructive` **before** it asks whether it is drivable, so
   `re-provision` never enters `performable` however drivable it becomes. **`24REC-P14` is therefore NOT an
   extension of this unit's arms — it is a STRONGER PROPERTY.** Today §1 requires *at least one named act
   retracts and does not destroy*. P14 requires **every named act retracts**. A destructive act that also
   retracts nothing is **permitted by today's §1** and that is exactly what the prover measured.
3. **THE FIRST QUESTION IS NOT MECHANICAL.** P14's row offers two discharges — *drive it* or *stop naming
   it* — and *stop naming it* would delete the operator's last stated route back on a box with no terminal,
   which is **HOLE 2's territory and plausibly Dave's**. A contract frozen at the end of this pass would
   pick that for him. I have deliberately not.

---

## §7 THE LAW THIS ROUND EARNED

⭐⭐ **AN ARGUMENT THAT A LOOSE INSTRUMENT ERRS SAFELY IS AN ARGUMENT ABOUT THE RULE THAT WAS IN FORCE WHEN IT
WAS WRITTEN.** §4's *"over-matching is the safe direction"* was true of the per-act draft and false of the
whole-instruction rule that replaced it, and the two sections sat four pages apart agreeing with each other
for a full round. **When an arm's DECISION RULE changes, re-derive every safety argument in its contract —
they do not survive the change on their own.**

⭐ **AND: A MUTANT THAT CREATES A FILE MUTATES NOTHING THIS RUNNER CAN SEE** (§2.1) — `git diff HEAD` is blind
to an untracked path, in the change check *and* in the restore.
