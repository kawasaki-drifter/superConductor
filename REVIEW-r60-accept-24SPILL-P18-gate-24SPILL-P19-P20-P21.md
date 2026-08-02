# REVIEW r60 — accept `24SPILL-P18`; gate `24SPILL-P19`, `24SPILL-P20`, `24SPILL-P21`

**HEAD at start:** `f2e05195`, tree clean. **HEAD at end:** see §9.
**Phase:** A (acceptance of `gates/rest-plaintext`) **and** §4 (three `OPEN · REVIEWER` rows on the frontier).

---

## 1. The verdict, first

**`gates/rest-plaintext` is DONE.** Four recorded mutants, every one executed, every one RED, each GREEN
before its mutation. `24SPILL-P18` is accepted — the reviewer's mutant pass is what makes that a fact rather
than a report, and it is in §2 verbatim.

**Three findings are now gated that were not:**

| row | sev | arm | at HEAD |
|---|---|---|---|
| `24SPILL-P19` | HIGH | `gates/hostile-job` `G-HJ-a` | **RED** — reproduced here independently |
| `24SPILL-P20` | HIGH | `gates/hostile-job` `G-HJ-c` | **RED** — reproduced here independently |
| `24SPILL-P21` | MED | `gates/rest-plaintext` `G-REST-e` + `gates/antipattern` `TestA03Ledger_…` | **GREEN**, each with a mutant that reds it |

`OPEN-FINDINGS.md` untouched — Dave sets `Status`. The gate-first half of all three rows is discharged; the
work is the builder's from here.

---

## 2. ACCEPTANCE — the mutant pass, verbatim

Two mutants were owed. `CONTRACT` §6 named one in advance (r59); the builder argued for the second in its
hole `H-P18-1` and did not write it, because `gates/` is not the builder's. **It was right.**

```
$ sh scripts/mutants.sh --apply-all gates/rest-plaintext            # at 34b64e51
mutant g-rest-a applied: cmd/scd's zeroize no longer names the compute working root
  g-rest-a-main-drops-the-compute-half.sh: RED  (gate TestGRestB_…, -tags 'gate'; GREEN before the mutation)
mutant g-rest-b applied: ComputeHalf destroys nothing and reports success
  g-rest-b-the-compute-half-destroys-nothing.sh: RED  (gate TestGRestA_…, -tags 'gate'; GREEN before the mutation)
mutant g-rest-d-unlink applied: the compute half unlinks the run root instead of shredding it
  g-rest-d-the-half-unlinks-instead-of-shredding.sh: RED  (gate TestGRestD_…, -tags 'gate'; GREEN before the mutation)
mutant g-rest-d-jail applied: the jail unlinks the generated code before the caller's destroyer arrives
  g-rest-d-the-jail-unlinks-under-the-callers-base.sh: RED  (gate TestGRestD_…, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Re-run at `8980000d` after `G-REST-e` landed — **five mutants, five RED**, same verdict line (§5).

### 2.1 The two new mutants are not redundant, and the split is the point

One mutates `services/knowledge` and asks *does the destroyer OVERWRITE*; the other mutates
`services/sandbox` and asks *does anything UNLINK before the destroyer arrives*. They are the two clauses of
§7's property, and each reds `G-REST-d` through a **different branch** — the first through the adjacent
control's unlink-discrimination, the second through the main assertion. A mutant on `ComputeHalf` alone
cannot see the `24SPILL-P18` fix regress, which is exactly what the builder said.

### 2.2 The law this earned, and it is the builder's

⭐ **A FIX CAN CONVERT AN UNEXPRESSIBLE DEFECT INTO AN EXPRESSIBLE ONE — RE-ASK *"CAN A MUTANT EXPRESS
THIS?"* AFTER THE FIX, NOT ONLY BEFORE IT.**

`CONTRACT` §7.1 argued, correctly at the time, that *"structurally there is no wrong line for a mutant to
express — the defect is the ORDER of two correct ones."* The fix made that false: there is now one
conditional whose removal restores the finding exactly. A gate authored against an unmutable defect is
accepted with an empty mutant set **by necessity**, and the moment the defect acquires a line nothing in the
loop re-asks. §7.1's claim is struck in place rather than deleted — the lesson is in the transition.

### 2.3 The self-check hazard the builder flagged, measured before it was trusted

`H-P18-1` warned that `defer os.RemoveAll(work)` appears **three times** in `sandbox.go` — once as live code
and twice inside comments — so the natural `grep -qF 'defer os.RemoveAll(work)'` self-check **passes before
the mutation runs**. That is reviewer mutant #3 (`docs/04` #3, a name pointing at nothing) and `gvsub-e`'s
r59 repair, verbatim. Measured on the unmutated tree before the script was written:

```
one-tab exact  `^\tdefer os.RemoveAll(work)$`     0     ← the post-mutation form
two-tab exact  `^\t\tdefer os.RemoveAll(work)$`   1     ← the guarded pre-mutation form
naive substring                                   3     ← THE HAZARD
```

Every check in that mutant is anchored at its own indentation, where a comment line cannot satisfy it. Both
new mutants were also run **twice** by hand: the second application must exit 1 at the precondition, and both
do. ⭐ **IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — MEASURE THE PROPERTY.**

---

## 3. GATE — `gates/hostile-job` (`24SPILL-P19`, `24SPILL-P20`)

A new unit, gate-first, three arms. `CONTRACT.md` is frozen from here.

**Why a unit and not two more arms on `gates/rest-plaintext`.** `24SPILL-P19` is not an oversight in any one
arm; it is a property of the whole unit:

> ⭐ **A DESTRUCTION GATE WHOSE FIXTURES ARE ALL WRITTEN BY THE GATE CANNOT SEE AN ADVERSARIAL WRITER.**

`G-REST-a` plants a hand-drawn `job.py`; `G-REST-c` plants four files under `run-crashed/`; `G-REST-d` runs a
real job whose only act is to carry a marker. **No arm anywhere lets the JOB choose the shape of what is
destroyed** — so nothing mutates toward an adversarial writer, and one allowed syscall makes the job's own
output permanently indestructible with the whole `24SPILL`/`24STAGE` exam green.

So this unit's mechanism is that **the job authors the fixture**: real model-shaped code, real Seatbelt
profile, real `services/sandbox` runner, and the artefact under test created by that code.

### 3.1 The state at authoring, MEASURED

```
$ go test -tags gate -count=1 ./gates/hostile-job/

G-HJ-a  FAIL  the JOB gave its own output a second name inside the run root (…/scratch/.a -> …/answer.txt)
              with one allowed syscall, under the real Seatbelt profile
              compute working plaintext — Destroy() err="…is a regular file with 2 names (hard links)…"
                                          (BOTH names refused) · Gone()=false
              the job's bytes still readable through a held descriptor: answer=true second-name=true

G-HJ-b  PASS  the destruction REFUSED the entry whose other name lies outside the tree, NAMED it, left the
              operator's bytes intact, and still destroyed the ordinary artefact beside it

G-HJ-c  FAIL  Run returned after 644ms — outcome="ok"; the detached child (own session) is real
              compute working plaintext — Destroy() err=<nil> · Gone()=true
              [immediately after the destruction] nothing under …/compute
              9s later  files under the run root: […/scratch/late.txt]  carrying the marker: […/late.txt]
              the detached child still alive: true
```

**Both findings reproduced by these arms, not read off their rows.** That matters: the prover's measurement
and the gate's measurement are now independent, and the gate is the one that will still be here in a year.

### 3.2 `G-HJ-b` is GREEN at HEAD and that is its entire value

**A rule that rejects everything passes *"rejects a `gates/` diff."*** The cheapest green for `G-HJ-a` is to
delete `containmentRefusal`'s `names > 1` arm — which restores `24STAGE-P4` (HIGH), a finding this project
has already paid for. So `24SPILL-P19`'s remedy is a **DISCRIMINATION, not a deletion**, and the unit
asserts both sides, one per arm: `G-HJ-a` (compute root, all names inside ⇒ **destroy**) RED, `G-HJ-b`
(staging root, a name outside ⇒ **refuse, named, bytes intact**) GREEN.

⭐ **A UNIT WHOSE ARMS ALL FAIL IN THE SAME DIRECTION CANNOT TELL A FIX FROM A DELETION.**

`G-STG-j` in `gates/zeroize-staging` already owns the refusal itself and is not duplicated; it stays the
authority on the staging tree, `G-HJ-b` is the authority on the discrimination.

### 3.3 Two design rules I made myself follow, because the easy version of each is a false pass

1. **Reachability is measured, never asserted.** If the profile denies `os.link`, `G-HJ-a` **passes** with a
   named log — "deny the job a second name at all" is one of the two fix shapes the row names, and a gate
   that skipped there would refuse to notice the product had been fixed. Same for `G-HJ-c` and `fork`.
2. **`G-HJ-c`'s anti-vacuity is the hard part**, because under a correct fix the late write never happens.
   "Nothing appeared" is separated from "nothing was ever going to appear" by three preconditions: the parent
   must report `FORKED child=<pid>`; the detached child must have written an **EARLY** marker *before* the
   destruction (it writes it while the parent still sleeps, so it survives every fix that reaps at `Run`'s
   return); and the destruction must report `<nil>` + `Gone()=true` over an empty tree. Only then is the
   second look taken.

⭐ **A DESTRUCTION THAT REPORTS SUCCESS OVER AN EMPTY TREE HAS ANSWERED A QUESTION ABOUT ONE INSTANT. ASK
AGAIN LATER.**

### 3.4 What this unit does NOT cover, written down now so it is not discovered later

- **The resource caps.** `24SPILL-P20` measured 200 MB burned by a detached child 20 s after `Run` returned,
  against a 64 MiB `MaxRSSKB`, one per request, unwatched. Same escape, different property; it belongs to
  `gates/L1.2`'s watchdog vocabulary. **UNGATED and owed.**
- **`Run` served `outcome=ok` while the job was still executing**, so the compute answer is not bounded by
  the wall it advertises. Third property, same measurement. **UNGATED.**
- **No mutants**, and that is correct: two arms are RED and a mutant cannot be written against a red gate
  (`H-r38-4`). Three are named in `CONTRACT` §6 so they are not re-derived from whatever shape the fix takes.

---

## 4. GATE — `24SPILL-P21`, both remedies

### 4.1 `G-REST-e` — an arm that observes a composition must not compose it

`24SPILL-P21` is a finding **about `gates/rest-plaintext`**, and it is right. The fix's own comment says
*"only the gate holding a descriptor across this call can tell."* First half true (M1 reds `G-REST-d` —
that is §2's fourth mutant). **Second half false:** M2 — the handler's `sandbox.WithWorkBase(e.runner,
runRoot)` reduced to `runner := e.runner` — **compiles**, restores `CENSUS-TRACKB-SEAL-S1 §4` *and*
`24SPILL-P18` simultaneously, and leaves **64 of 65** exam packages `ok`. `G-REST-d` is green under it,
because it calls `sandbox.NewRunner()` and `sandbox.WithWorkBase(...)` **itself**.

⭐ **AN ARM THAT OBSERVES A COMPOSITION MUST NOT COMPOSE IT.**

`G-REST-e` parses `cmd/scd/compute.go` and asserts a three-link **data flow by AST identity, not by
spelling**: the runner passed to `.Run(…)` is the value returned by `sandbox.WithWorkBase(…)`, whose base
argument is the same identifier produced by the statement that also produced the func value the handler
`defer`s. Rename every identifier in `streamComputation` and it still passes; sever any one link and it
fails, at a named link.

**Stated without flattery: it is a SOURCE check inside an effect unit**, the same trade `G-REST-b` makes and
which `CONTRACT` §3 already defends. `cmd/scd` is `package main`; `gates/compute` is livegate-only; and
`G-REST-c`, the one fixture-free arm, plants into `run-crashed/` and never reaches `compute.go:167`. **It
observes that the composition is WRITTEN, never that it is REACHED** — one of this project's own laws
knowingly traded, and **the EFFECT observation is OWED and UNBUILT** (`G-REST-c` extended to drive a live
compute request; hardware day). Recorded in `CONTRACT` §9, not left to be discovered.

### 4.2 The A03 ledger is made to carry a signal

⭐ **A PERMANENTLY-RED LEDGER CANNOT CARRY A SIGNAL — GIVE IT A GREEN NEIGHBOUR THAT CAN.**

M2's only trace anywhere in the exam was `A03` going from 14 entries to 15 — a number inside a
committed-RED failure body that a human would have to count. `gates/antipattern/g_a03_ledger_test.go`
freezes the membership, keyed `<pkg dir>/<Name>` (never `file:line`, which moves on every unrelated edit),
and reds on **either** direction with the entries and the direction named. Under M2:

```
A03-LEDGER FAILED — 1 exported symbol(s) LOST OR NEVER HAD A PRODUCTION CALLER since this ledger was frozen:
  ADDED
    services/sandbox/WithWorkBase   (…/services/sandbox/sandbox.go:164:1 WithWorkBase)
The ledger went from 14 to 15.
```

**A03's own red is untouched and must stay red** — it is the governance-precedes-consumer ledger, its
predicate is *at least one production caller*, and greening it was never the goal. The census
(`a03DeadSet`) was extracted verbatim out of A03 and is **shared**: two lists that can drift is `24TRIP-P6`'s
defect, which this project has already paid for. A03's assertion is unchanged apart from printing its own
size — which is `24SPILL-P21`'s own secondary remedy at the cheapest site.

**A REMOVED entry reds too, deliberately.** It is good news — a discharge — and it still requires a
deliberate edit with a recorded reason, because a governance ledger that shrinks silently is the same defect
facing the other way. It is also what a **broken census** looks like, and the failure text says so.

---

## 5. The mechanical passes, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/rest-plaintext          # at 8980000d, tree clean
  g-rest-a-main-drops-the-compute-half.sh:               RED
  g-rest-b-the-compute-half-destroys-nothing.sh:         RED
  g-rest-d-the-half-unlinks-instead-of-shredding.sh:     RED
  g-rest-d-the-jail-unlinks-under-the-callers-base.sh:   RED
  g-rest-e-the-handler-does-not-rebase-the-jail.sh:      RED
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply-all gates/antipattern
  a03ledger-a-new-zero-caller-export.sh:  RED  (gate TestA03Ledger_TheStandingSetIsFrozen; GREEN before)
  a04-fake-control-in-script.sh:          RED  (gate TestA04_NoFakeControls; GREEN before)
  MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Tree-wide serial sweep, with its package count printed** (r59 §7's durable fix, used as intended — the
count is compared, not assumed):

```
$ go list -tags gate ./gates/... | grep -v '/gates/D0' > /tmp/r60pkgs.txt
  PACKAGE COUNT: 66 total, 65 minus D0     ← 54 dirs; the rest are subunits. Was 65/64 at P18: +1 = hostile-job
$ go test -tags gate -count=1 -p 1 $(cat /tmp/r60pkgs.txt | tr '\n' ' ')
  ok lines: 63
  FAIL: gates/antipattern   ← TestA03_NoTestOnlyExports, the standing expected-RED ledger.
                              A03 LEDGER SIZE: 14, counted from the failure body. UNMOVED.
                              TestA03Ledger_TheStandingSetIsFrozen: PASS.
  FAIL: gates/hostile-job   ← G-HJ-a and G-HJ-c, RED BY DESIGN (§3.1). G-HJ-b PASS.
```

`63 ok + 2 deliberately-red packages = 65`. The only movement from the builder's `64 ok` is the new unit.

**`gates/D0` — RUN, ALONE, ON A COMMITTED TREE, GREEN.**

```
$ go test -tags gate -count=1 -p 1 ./gates/D0/
  ok  superconductor/gates/D0  300.818s
```

This is the pass the last two rounds deferred, and it mattered this time: `gates/D0` is the exam's exam, and
this round added a whole gate package and four mutant pairs. It is green over all of them.

**Not run, and named rather than claimed either way:** every `livegate` arm — `G-REST-c`, `gates/L1.3`,
`gates/compute`'s `g-compd`, `G13e`, `gates/L2.3`'s RAM-scratch sweep. `g-compd`'s RED is still owed on the
hardware day and this round did not reduce that debt either.

---

## 6. The builder's HOLES — every one resolved or deferred with a reason

**`H-P18-1` — the owed mutant is named for a defect this fix does not contain; the seam has no mutant at
all. RESOLVED, and the builder was right.** Its argued mutant is adopted verbatim as
`g-rest-d-the-jail-unlinks-under-the-callers-base`, executed, RED through the main assertion (§2). Its
warning about the three-occurrence self-check hazard was acted on before the script was written and the
counts are in §2.3. `CONTRACT` AMENDMENT 2 records both, and the law in §2.2 is the builder's, credited.

**`H-P18-2` — `24REST-P1`'s reach is five halves; this fix touches one seam. DEFERRED, still open, and
narrowed by one notch.** `ShredHalf` and `StagingHalf` remain graded on **existence alone** by every arm of
`gates/rest-plaintext`; either could still be reduced to an unlink with that unit green. What changed:
`G-HJ-b` now drives `StagingHalf` for real, but only for its **refusal**, not for whether it overwrites — so
the hole is smaller by nothing that matters. Extending the descriptor instrument to those two halves is
still owed and still unbuilt. Recorded so the row is not read as closing more than it does.

**`H-P18-3` — the unrebased path still ends in an unlink, and the justification is of a kind this project
keeps finding false later. RESOLVED, in the only way that counts: the justification is now MEASURED BY A
GATE.** The builder's worry was exact — its defence rested on a census of two (*"better than a census of one
and still a census"*), and `H-S2-1` had proved that reasoning wrong one session earlier. It is no longer a
census:

- **`G-REST-e`** asserts that the production caller does rebase, by data flow, and reds if it stops;
- **`TestA03Ledger_…`** asserts that `WithWorkBase` keeps a production caller at all, and reds if it loses
  one.

Both are mutant-certified against the exact mutation that would falsify the claim. ⭐ **A CENSUS CLEARS A
NAME; ONLY A DRIVE CLEARS A BEHAVIOUR** — and where a drive is not available, two independent detectors of
the census's own precondition are the next best thing and are at least *mechanical*. The unrebased path
itself still ends in an unlink and that remains honest and stated in the product's own comment.

**`H-P18-4` — `gates/D0` and every livegate arm unrun. HALF RESOLVED.** `gates/D0` run alone, GREEN, 300.8 s
(§5). The livegates are still unrun and are listed by name rather than waved at.

**`H-P18-5` — `go list -tags gate -deps <gatepkg>` returns nothing and exits 0. RESOLVED, durably.** The
builder is right that this is a new false-green route and that it was recorded nowhere a runner would meet
it — r59's §7 covered the *missing-tag* variant only. It is now a table in **`gates/README.md`**, beside the
layout, with both variants and their reliable forms. That is one place, in the file everyone who touches
`gates/` reads, and not a new document nobody loads.

---

## 7. What the builder was right about

Four things, and the channel is load-bearing:

1. **`H-P18-1`'s second mutant.** Argued, not written, because `gates/` is not the builder's — which is the
   discipline working exactly as designed. Adopted whole. It also carried the *measurement* (it applied the
   mutation by hand and watched it red) so the reviewer inherited a fact rather than a suggestion.
2. **The self-check hazard in that same hole.** It named the three-occurrence trap, named which two are
   comments, and said explicitly that it left the quoted text in place *deliberately* rather than deleting it
   to make a mutant easier to write. That is the correct call — the provenance of a corrected claim is what
   stops it being corrected back — and it cost the builder something to make.
3. **`H-P18-3`'s self-doubt.** It flagged its own justification as *"of exactly the kind this project keeps
   finding to be false later"* rather than resting on it. §6 is what that flag bought.
4. **§1.2 of its report — the fix shape it chose and why.** Its argument against growing a second destroyer
   inside `services/sandbox` (one that would not carry `shredFile`'s pinned-descriptor, `O_NOFOLLOW` and
   re-proved-identity discipline — *"a weaker destruction wearing the same word"*) is correct and is the
   reason this round could gate `24SPILL-P19` as an **ownership** question rather than as a second shredder.

---

## 8. My own errors, named

1. **My first `G-REST-e` mutant did not compile.** I transcribed `24SPILL-P21`'s M2 as a pure deletion and
   got `declared and not used: runRoot`. The prover's row says the mutation *compiles*; I did not re-derive
   what makes it compile before writing the script. The `go build` self-check caught it, which is what that
   check is for — but a mutant that fails to compile would have been recorded as evidence of nothing, and I
   would have believed it if the check were not there. The `_ = runRoot` is now in the mutation with a note
   saying why it is not a weakening.
2. **`gates/hostile-job`'s `CONTRACT` was written with `G-HJ-b` asserting both rows of the discrimination**,
   which would have made all three arms fail in the same direction and left the unit unable to tell a fix
   from a deletion of the refusal. I caught it while writing the arm, not while writing the contract, and had
   to amend §5, §6 and §8 after the fact. The contract is supposed to be the thing that stops that.
3. **I nearly duplicated `24SPILL-P21`'s M2 as a second mutant under `gates/antipattern`** so one mutation
   could certify two gates. The runner derives a mutant's gate package from its own unit path — cross-package
   is not supported — so it would have had to be two copies of one script, which is `24TRIP-P6`'s two-lists
   defect in miniature and would have rotted `gates/antipattern` whenever one handler was refactored. The
   ledger gate got its own tree-wide-shaped mutant instead, and the M2 measurement against it is recorded in
   that script's header as prose rather than as a second file.
4. **A standing correction to my own record, carried forward:** r59's §7 fix (*make the sweep print its
   package count*) worked. It caught a real +1 this round (65 → 66) that I would otherwise have had to
   remember to expect. It is worth saying plainly that the mechanical fix earned its keep, because the
   alternative — another paragraph of prose in a hazard list nobody reads in time — is what it replaced.

---

## 9. Files

```
gates/rest-plaintext/CONTRACT.md                      AMENDMENT 2 (§6, §7.1) + AMENDMENT 3 (§9)
gates/rest-plaintext/g_rest_composition_test.go       NEW — G-REST-e
gates/rest-plaintext/mutants/g-rest-d-the-half-unlinks-instead-of-shredding.{sh,gate}     NEW
gates/rest-plaintext/mutants/g-rest-d-the-jail-unlinks-under-the-callers-base.{sh,gate}   NEW
gates/rest-plaintext/mutants/g-rest-e-the-handler-does-not-rebase-the-jail.{sh,gate}      NEW
gates/hostile-job/CONTRACT.md                         NEW UNIT
gates/hostile-job/job.go                              NEW — marker, tree, the one place the jail is driven
gates/hostile-job/g_hj_shape_test.go                  NEW — G-HJ-a  (24SPILL-P19)
gates/hostile-job/g_hj_ownership_test.go              NEW — G-HJ-b  (the half that must not move)
gates/hostile-job/g_hj_outlives_test.go               NEW — G-HJ-c  (24SPILL-P20)
gates/antipattern/antipattern_test.go                 a03DeadSet extracted; A03 prints its own size
gates/antipattern/g_a03_ledger_test.go                NEW — the ledger's membership, frozen at 14
gates/antipattern/mutants/a03ledger-a-new-zero-caller-export.{sh,gate}                    NEW
gates/antipattern/README.md                           §"A03 is COMMITTED RED, so a second gate carries…"
gates/README.md                                       the two go list false-green routes, with their forms
```

**No product code was written or changed by this round.** `git diff --stat f2e05195..HEAD -- ':!gates'` is
empty apart from this file.
