# REPORT — `24GROUND-P22` / `gates/grounding-negation-count` (`G-NCT`) — the polarity condition counts, and stops counting mod 2

**Built at `980fd65b8`, landed at `3ade7b84d`. `G-NCT` 4/4 GREEN, 16 members executed per arm.**
**No file under `gates/` was created, edited or deleted by this pass** — `git show --stat 3ade7b84d`
is three files: `api/grounding/support.go`, `api/grounding/zz_p17_punctuation_cost_probe_test.go`,
`TODO-24GROUND-P22-builder.md`.

---

## 1. THE HEADLINE

| | |
|---|---|
| **the fix** | condition (2) compares negation **COUNTS** for equality. `negationParity` → `negationCount`. Two lines of behaviour |
| **`G-NCT`** | `FAIL` (`-a` 8/16, `-c` 6/16) → **`ok`, 4/4**, 48 member subtests + the census, all executed |
| **blast radius** | **44** packages with `api/grounding` in their `go list -deps -test` closure, swept before and after: **EXACTLY ONE CHANGED STATE** (this unit). 38 `ok` → 39 `ok`; the two standing FAILs unchanged |
| **the served door** | the finding's own witness goes **`measured` + `[corpus-1]` → `ungrounded` + `[]`**, measured in BOTH trees. The 1-marker control and the self-cite floor are byte-identical |
| **monotone** | **0 REFUSE → ADMIT in 6,677 rows.** Proved by construction *and* measured, because a proof is the one artefact no gate can red |
| 🚨 **what I broke** | **two recorded mutants of OTHER units ROT** — predicted by grep before the edit, confirmed by the tree-wide check, and **remediation proven** in a throwaway worktree: one line each, both units back to 5/5 RED. §5 |
| 🚨 **the biggest thing in the pass** | **a false ADMIT this fix does NOT close is live and SERVED `measured`** — three witnesses, and no arm in `gates/` grades it. §6 HOLE 1 |
| ⚠️ **for Dave** | this is round six on the axis `24INTENT-Q8` asks about. §6 HOLE 2 states the one datum only the builder has: the revert is two lines and the arms survive it |

---

## 2. WHAT I BUILT

`api/grounding/support.go`, condition (2):

```go
if negationCount(claim) != negationCount(chunkText) {   // was: negationParity(…) != negationParity(…)
	return false
}
```

`negationParity` returned `n % 2`, so a claim could drop an **EVEN** number of the sentence's negation
markers for free and the verdict alternated with the parity of a word count.

**Three reasons this is the fix and not merely *a* green, in the order they matter:**

1. **IT IS WHAT CONDITION (2)'s OWN PROSE ALREADY SPECIFIED.** The line above it has always read *"a claim
   that ADDS a `not` the chunk lacks, or DROPS one the chunk has, has the reversed truth value."* That
   sentence describes count agreement. `n % 2` never implemented it. The parenthetical the old code defended
   — *"Parity (not mere presence)"* — is parity against **presence**, and counting satisfies that reading
   more strictly, not less. **The change makes the code say what the comment said**, and the comment is the
   older artefact.
2. **IT CANNOT TURN A REFUSAL INTO AN ADMISSION.** Equal counts imply equal parities, so every pair refused
   before is still refused and only ADMIT → REFUSE verdicts can move. A change that cannot ship a fresh
   admission cannot ship a fabrication (`docs/00:47`) — which is the asymmetry `support.go`'s header reasons
   from, and it is the property that let me make this edit at a verdict fourteen gate packages consult.
   **Measured anyway** (§4): 0 of 6,677.
3. **The contract names no mechanism** (`CONTRACT` §2) and no arm can see which one greened it.

**The rename is part of the fix, not tidying.** A function called `negationParity` returning a count would
be the **third** stale description in this one file — after `contentTokens`' single-capital paragraph and
`dropsScopeAdjunct`'s deleted ceiling, both of which a prover had to find and a reviewer had to hand back.
Its cost is §5, and I paid it deliberately rather than protecting two mutants with a lying name.

---

## 3. THE TWO FIXES I REJECTED, AND I REJECTED THE BETTER-LOOKING ONE BY RUN

### 3.1 CLAUSE-SCOPED POLARITY — rejected by the OPERATOR, not by me

The root cause reads naturally as *"a negation marker scopes over its own clause, not over the sentence"*,
and the fix that follows is to split at the coordinators and decide polarity per clause. **That is the axis
Dave retired.** `docs/00-PRODUCT.md`, 2026-08-13, read from the file this round:

> *The clause-granularity descent (`24GROUND-P10`/`G-SPC`, and any `P11`+) RETIRES as the wrong axis.*

`gates/grounding-support-per-clause` is a standing FAIL for exactly that reason. It also would not have
worked: the prover's distinguishing witness is **one clause carrying two markers**.

### 3.2 SET-EQUALITY OF THE MARKER VOCABULARY — rejected because I ran it, and it is UNSAFE

`markers(claim) == markers(chunk)` as **sets** greens all four arms **and additionally admits the `CONTRACT`
§6 conjunct projection the contract records as out of reach** — which makes it the more attractive fix and
is exactly why it needed running rather than admiring. It is **not monotone**: it can turn a REFUSAL into an
ADMISSION. Run at `980fd65b8`, through the exported veto:

```
chunk "the bearing does not seat and the shim is fitted and the bolt is not torqued."   set {not}, count 2
claim "the shim is not fitted."                                                          set {not}, count 1
```

**Measured `false` at HEAD** — parity 0 vs 1, so the old rule refuses it, and count equality (2 ≠ 1) refuses
it too. **Under set-equality the two sets agree, condition (2) passes, coverage and the bigram pass, and it
is ADMITTED** — a flat contradiction of what the chunk states, newly admitted by the fix. **A fix that buys
`-c` a green by opening a fresh `docs/00:47` hole is not a fix**, and the arms could not have told me:
`G-NCT`'s four arms are green under it.

**Count equality is the only one of the three candidates that is monotone in the refusal direction**, and
that is the whole reason it is the one that shipped.

### 3.3 THE DOUBLE NEGATIVE PARITY WAS PROTECTING — PRICED BY RUN, AND IT IS NOT WHAT IT LOOKED LIKE

I drafted a comment asserting that condition (1) refuses cancelling double negatives first, so parity's own
case was unreachable. **I ran it before committing it and the assertion was FALSE.** Three rows, at
`980fd65b8` → after:

| row | before | after | what it is |
|---|---|---|---|
| `no valve is not fitted.` ⊢ `the valve is fitted.` | **ADMITTED** | REFUSED | **the genuine entailment this change costs, and the only one found.** Contrived prose; a real cost |
| `the valve is not un-fitted.` ⊢ `the valve is fitted.` | REFUSED | REFUSED | condition (1) does get there first — a morphological double negative is a different TOKEN |
| `the pump never runs without a permit.` ⊢ `the pump runs with a permit.` | **ADMITTED** | REFUSED | **a FALSE admit at HEAD.** The sentence does not say the pump ever runs |

**Parity's own case, on the commonest two-marker English shape, was shipping the fabrication rather than
preventing one.** That is in the code comment because it is the honest account of what was traded.

---

## 4. THE MEASUREMENTS — every one by run, and the baseline is a real old tree

**The baseline for every differential below is one probe file run in a `git worktree` pinned to
`980fd65b8`, then run unchanged in the fixed tree, and the two outputs diffed.** Not a reconstruction
sharing the tokeniser it is a baseline for (`REPORT-24GROUND-P21` §4.2), and not a `git archive` extract
(prover 164). `gates/D0` was excluded from every sweep deliberately: it commits, so HEAD is not quiescent
while it runs (`REVIEW-r136` §4).

### 4.1 The unit

```
$ go test -tags gate -count=1 ./gates/grounding-negation-count/
  before: FAIL   -a 8 of 16, -c 6 of 16; -b, -d green      (matches CONTRACT §4 exactly)
  after:  ok
$ go test -tags gate -count=1 -v ./gates/grounding-negation-count/
  16 PASS TestGNCTa_…  ·  16 PASS TestGNCTb_…  ·  16 PASS TestGNCTc_…  ·  PASS TestGNCTd_…
```
Subtests counted **excluding** the parent line — `grep -c -- '--- FAIL'` counts the parent every time
(`REVIEW-r138` §6.4).

### 4.2 The blast radius — 44 packages, not 19

`REVIEW-r138` §2.3 swept the 19 gate packages that **import** `api/grounding`. The honest frame is every
package with it in the `go list -deps -test` closure, which is **44** (it adds `gates/verb-cite`,
`gates/L4/*`, `gates/STORE`, `gates/remote-host`, `services/inference` and eleven more that reach the veto
through `cmd/scd` or `services/agent`).

```
$ go test -tags gate -count=1 -p 1 <44 packages>          # before and after, diffed
  ONE PACKAGE CHANGED STATE: gates/grounding-negation-count   FAIL → ok
  38 ok → 39 ok
  standing FAILs, identical before and after: grounding-support-per-clause, grounding-support-within-sentence
```

Outside that closure nothing can be affected. `go test` over all non-gate packages shows three pre-existing
FAILs in `services/knowledge` (`TestP43Class_…`, `TestP43_…`, `TestP48Domain_…`, the sealed-store probes) —
**confirmed pre-existing by running that package in the pinned worktree**, not assumed.

### 4.3 The cost — and the shipped corpus figure is worth naming as worthless

6,677 rows, both trees, diffed:

| corpus | rows | ADMIT → REFUSE | REFUSE → ADMIT |
|---|---|---|---|
| **SHIPPED** (`gates/L1.3/fixtures/grounding-corpus`, 8 paragraphs × every contiguous projection) | 3,876 | **0** | **0** |
| **NEG-SPAN** (my own negatively-written spec prose at 0–4 markers × every contiguous projection) | 2,713 | 616 | **0** |
| **NEG-SEM** (the hand-authored semantic rows: floors, contradictions, conjunct projections) | 88 | 16 | **0** |

**THE SHIPPED FIGURE IS A ZERO THAT MEANS NOTHING AND I AM NOT BANKING IT.** That corpus is 17 sentences,
1 carrying a single negation marker and **0 carrying two** (`CONTRACT` §6, re-measured here). A probe over
it **cannot** witness this axis, so "0 cost on the shipped corpus" prices nothing — it is reported because
saying it is different from omitting it, and because a cost probe over a corpus that cannot produce a
witness measures nothing (`REPORT-24GROUND-P19-builder.md`).

**The 16 semantic rows that moved, read individually — this is the whole price:**

- **4 are the DEFECT CLOSED.** Flat contradictions that were served and are now refused:
  `the isolation valve does not reopen after a trip and the vent line is not purged.` ⊢ `…does reopen…`,
  and the same at 4 markers; `the interlock never clears while the guard is open and the drive is not
  energised.` ⊢ `the interlock clears while the guard is open.`, and the same at 4 markers.
- **12 are the COST.** Legitimate conjunct projections newly refused, e.g. `no coolant pump starts without a
  permit and the standby header is not charged.` ⊢ `the standby header is not charged.`
- **0 are admit floors.** All 16 self-citations stayed ADMITTED.
- **50 semantic rows were ALREADY REFUSED at baseline** and stay refused. **So the 12 join an existing wall
  rather than building one** — that sentence was in the finding as an argument and it is here as a count.

### 4.4 The served door — the finding was measured at the wire, so the fix was too

`AssembleAnswer` is deterministic given claims + `KnownSet` + `Backing`, so this needs no model draw. Same
scratch test, run in both trees:

| | at `980fd65b8` | at `3ade7b84d` |
|---|---|---|
| `The bearing does not seat and the shim is not fitted.` ⊢ `The bearing does seat.` | **`measured`, `[corpus-1]`** | **`ungrounded`, `[]`** |
| the 1-marker control | `ungrounded`, `[]` | `ungrounded`, `[]` |
| the self-cite floor | `measured`, `[corpus-1]` | `measured`, `[corpus-1]` |

**The fabrication stops shipping, the control is untouched, and the fix did not buy its green by refusing
at the wire.** *(This is not a claim on `G-VCV`'s ground — `CONTRACT` §2 says the veto's reach to the wire
is that unit's, and I did not add an arm. It is the builder checking that it fixed the product and not the
predicate.)*

### 4.5 The rest

```
$ just tripwire                                    → deterministic subset GREEN, every line printed its own OBSERVED count
$ go test -count=1 -run 'TestP17Cost|TestP19|TestP21' ./api/grounding/   → all PASS
      P17's monotonicity assertion (NEWLY ADMITTED must be 0) still holds: 0 per sentence, 0 per paragraph
$ <tree-wide --verify-applies over every unit with a mutants/ dir>       → swept 109 unit(s); ROT DEBT = 2   (§5)
$ git status --short                               → empty
```

---

## 5. 🚨 WHAT I BROKE, AND THE REMEDIATION IS PROVEN RATHER THAN SUGGESTED

**Two recorded mutants of other units ROT on `3ade7b84d`.** I grepped for them **before** making the edit
(`TODO` §1.4), the tree-wide check found **exactly those two and no others**, and both are the reviewer's to
re-author — `gates/` is not mine, in its entirety, so I have not touched them.

| unit | mutant | where it rots | fix |
|---|---|---|---|
| `gates/grounding-case` | `gcas-c-agree-by-admitting-every-member.sh:68` | a **post-condition guard** (*"condition (2) must survive"*) | one line |
| `gates/grounding-projection` | `gprj-a-readmit-the-projection.sh:50` and `:89` | a **pre-condition census** (`npol`) and a post-condition guard | two lines, one edit |

**NEITHER MUTATION IS DEAD.** Both still delete exactly what they always deleted; only the sanity checks
that name condition (2) are spelled with the old function name. **This is `REVIEW-r127`'s shape — a mutant
rots at its GUARD rather than at its ANCHOR** — and it is worth saying because the guard is the part a
reader skips.

**PROVEN, not proposed.** In a throwaway worktree at `3ade7b84d` I respelled
`negationParity(claim) != negationParity(chunkText)` → `negationCount(…) != negationCount(…)` in those two
files and ran the runner:

```
gates/grounding-case:        5/5 RED  — MUTANT PASS: every recorded mutant made its gate RED
gates/grounding-projection:  5/5 RED  — MUTANT PASS: every recorded mutant made its gate RED
```

**So both units' FULL certification survives a one-line respell**, and the other eight mutants are
untouched by this fix. That worktree has been removed; nothing under `gates/` in this repository moved.

### 5.1 ⭐ AND THE SILENT-ROT TRAP `REVIEW-r138` §3 FOUND IS STILL LIVE IN 281 MUTANTS

r138 repaired the eleven mutants it touched so that `grep -c` under `set -eu` can no longer kill a mutant
before its own diagnosis prints, and wrote the standing instruction into `G-NCT` `CONTRACT` §5. **The two
mutants my fix rotted are a controlled experiment on that repair, and I ran both by hand:**

```
$ sh gates/grounding-case/mutants/gcas-c-…sh        → rc=1, AND IT SPEAKS:
      "condition (2) was removed as well — the mutation must delete the ADJUNCT guards and nothing else."
$ sh gates/grounding-projection/mutants/gprj-a-…sh  → rc=1, AND PRINTS NOTHING AT ALL.
```

`gcas-c` was repaired by r138 and says what is wrong. `gprj-a` was not, and dies mute — its six
`n…="$(grep -c …)"` lines carry no `|| true`, so `set -e` kills it at `npol` before the carefully written
*"The veto has been reshaped — re-author this mutant"* message can reach the terminal.

**CENSUSED, so the size of it is a number and not an impression:**

```
mutant scripts in the tree:                                              748
carrying at least one $(grep -c …) with NO '|| true':                    281
worst units: D0 (50) · remote-host (17) · known-set (15) · zeroize-staging (13) · record-fault-truth (9) · L2.3 (9)
```

**The standing instruction protects mutants written from now on. 281 already-recorded mutants will still
die mute the day they rot**, and r138's own account is that this is how six of them went uncertified for
two rounds without anybody noticing. It is a one-token sweep and it is `gates/`, so it is the reviewer's.
**I mint no id.**

### 5.2 ⚠️ TWO OPERATIONAL TRAPS I PAID FOR, RECORDED SO THE NEXT ROLE DOES NOT

1. **RUNNING A MUTANT BY HAND MUTATES YOUR WORKING TREE AND DOES NOT RESTORE IT.** `scripts/mutants.sh`
   restores; `sh gates/<unit>/mutants/<m>.sh` applies and exits. `gcas-c` had already deleted conditions (5)
   and (6) from `support.go` before it printed its diagnosis and exited 1, and the *next* hand-run mutant
   then ran against that mutated tree. `git status` after, `git checkout --` before believing anything.
2. **A FRESH `git worktree` TRIPS THE EXAM-RESIDUE HOOK ON THE WHOLE HISTORY** — *"no clean point has ever
   been recorded in this clone"*, eleven buried `temp-mutant` commits listed, `COMMIT REFUSED`. It is a
   pre-existing condition of the repository's history and not something this pass introduced (the main clone
   commits normally), but in a worktree it refuses every commit, which then leaves files uncommitted under
   `gates/` — and **that** is `REVIEW-r138` §3's `SELF-MUTATION` / `ROTTED` trap, which is exactly what my
   first attempt reported. Two false findings, from one hook, in one command. `--no-verify` for a scratch
   worktree.

---

## 6. `## HOLES`

### HOLE 1 — 🚨 A FALSE ADMIT THIS FIX DOES NOT CLOSE IS LIVE AND SERVED `measured`, AND NO ARM IN `gates/` GRADES IT

**Measured through `AssembleAnswer` at `3ade7b84d`, three witnesses, all `class=measured` with the citation
intact:**

```
chunk "The bearing does not seat and the shim is fitted."                      predicate=true  served=measured [corpus-1]
claim "The shim is not fitted."

chunk "The shim is fitted and the bearing does not seat."                      predicate=true  served=measured [corpus-1]
claim "The shim is not fitted."

chunk "The bearing does not seat and the shim is fitted and no bolt is torqued." predicate=true served=measured [corpus-1]
claim "The shim is not fitted and no bolt is torqued."
```

**The chunk says the shim IS fitted. The claim says it is NOT, and the product serves it as measured and
cited.** The `not` is **borrowed from a neighbouring conjunct of the same sentence**, so the counts agree
(1 = 1) and condition (2) — parity or count — cannot see it. The reordered witness shows it is not a
position effect.

- **It is not new and it is not mine to file.** It is `SWS-1`'s family — `gates/grounding-support-within-
  sentence`, a standing FAIL, and the concrete form of the `24GROUND-Q1` (b)-redirect. Prover pass 132
  recorded the **cross-sentence** version of exactly this vector; `24GROUND-P9`'s per-sentence split closed
  that one, and **this is the same vector one level down, inside a single sentence, where the split cannot
  reach.**
- **BUT `G-SWS`'S FOUR ARMS ARE ALL NUMBER RECOMBINATIONS** (`Valve B opens at 300`, `the secondary loop
  runs at 47 bar`). **The POLARITY recombination is the same property and no arm in the tree carries it** —
  which means the day a meaning-aware veto greens `G-SWS` 4/4, this witness is not thereby graded. That is
  the part worth a reviewer's attention and it is why this is HOLE 1 and not a footnote.
- **I mint no id** (`REVIEW-r133`'s accident is what happens when a builder allocates one).

### HOLE 2 — ⚠️ `24INTENT-Q8` IS LIVE, THIS IS ROUND SIX, AND HERE IS THE ONE DATUM ONLY THE BUILDER HAS

The reviewer routed `24GROUND-P22` with four stated reasons and said the decision is reversible in a
sentence (`REVIEW-r138` §5). I built it because the gate is red and gated, which is the only signal I act
on. **What this pass adds for Dave, as a fact rather than an opinion: the revert is cheap and the exam
survives it.** The fix is one condition, no new mechanism, no new surface, and `git revert 3ade7b84d`
restores `980fd65b8`'s behaviour exactly. `G-NCT`'s four arms name no mechanism, so they stand unchanged
either way as *"the acceptance bar the meaning-aware veto must pass"* — which is what the ruling itself
asks gates to be.

**And the cost of continuing on this axis has a receipt this round too, in the same direction `REVIEW-r138`
§5.2 measured:** this pass rotted two more mutants of two more accepted units (§5). That is now three
consecutive builder rounds in which reshaping `support.go` silently decertified a sibling. It argues for
answering `Q8` sooner; it argues for neither answer.

### HOLE 3 — THE `CONTRACT` §6 CONJUNCT PROJECTION IS STILL REFUSED, AND MY FIX WIDENED THAT WALL

`no latch seats and the interlock is not armed.` ⊢ `no latch seats.` is refused at HEAD and under this fix,
exactly as `CONTRACT` §6 predicted. **What §6 does not say, and what this pass measured, is that the fix
makes the wall UNIFORM: 12 further legitimate conjunct projections went ADMIT → REFUSE** (§4.3), joining 50
already refused. Every one of them is an even-count drop whose odd-count sibling was already refused. **The
direction is safe and the shape is intentional, but the count is new information and it is the honest price
of this unit.** If a later round wants those projections back, it is meaning, not arithmetic.

### HOLE 4 — THE SHIPPED CORPUS CANNOT WITNESS THIS ARC, AND THIS IS THE FIFTH CONSECUTIVE ROUND IT HAS BEEN SAID

`gates/L1.3/fixtures/grounding-corpus`: 17 sentences, 0 title-cased lines, 0 standalone capitals, 1 with a
single negation marker, **0 with two**. Every cost figure any role reports over it is worth what the fixture
is worth. `REVIEW-r138` §7 put it at the top of r139's queue; **it was also at the top of r138's, and of
r137's.** Six units read that fixture, so it needs its own unit with the whole-tree run those six require —
a builder editing it inside a build pass is how a green arrives that nobody measured. **Not touched.**

### HOLE 5 — THE `P17` COST PROBE HAS NEVER BEEN A BASELINE, AND `24GROUND-P22` IS THE ROUND THAT COULD NOT IGNORE IT

`api/grounding/zz_p17_punctuation_cost_probe_test.go` reconstructs condition (6) at `951e6f2b` but reaches
the **live** `contentTokens`, `assertedSet` and `frameOperatorsIn`, so P19's, P21's and now P22's changes are
on both sides of its differential or on neither. It stopped being a P17-only figure two rounds ago and
nobody noticed, because the file still compiled. **This round it did not** — `negationParity` no longer
exists to reconstruct from. I gave it its own `negationParityBeforeP22` (byte-faithful to the old body) and
**corrected its header to say what it now measures**, rather than leaving prose that describes a
measurement the file no longer takes. Its one assertion — REFUSED → ADMITTED must be 0 — still means what it
says and still passes, because every change since is refuse-only. **The recorded ceiling: it is a cumulative
figure now, and the only honest baseline is a pinned worktree, which is what §4 uses.**

### HOLE 6 — NO LIVE MODEL DRAW, NO END-TO-END `/v1/ask`, AND NO INJECTION PROBE — A SIXTH CONSECUTIVE PASS

`CONTRACT` §2 does not ask for them and `G-VCV` owns the wire, so this is compliance and not a gap in the
unit. Stated anyway because the finding records *"no injection probe against this veto for a FOURTH
consecutive pass"*, `REVIEW-r138` made it a fifth, and **this makes it a sixth.** The one thing I did drive
end to end is §4.4, and it is deterministic: fixture claims through the real assembler, no model.

### HOLE 7 — NO `/v1/status` ROW, AND THAT IS CORRECT

`CONTRACT` §2 froze that this unit buys no interface. The fix adds no exported name and changes no
signature, so there is nothing to mark `exercised`. **I did not invent a seam in order to have one**
(`REVIEW-r138` §4 item 10 resolved the same question the same way last round).

### HOLE 8 — STANDING, NAMED RATHER THAN STEPPED OVER

- `gates/grounding-support-per-clause` and `gates/grounding-support-within-sentence` FAIL before and after —
  the second **is** the `24GROUND-Q1` redirect carried as a red. Byte-identical output both sides.
- `services/knowledge`'s three `zz_p43`/`zz_p48` probe FAILs: pre-existing, confirmed by running that
  package in the pinned worktree. Outside this fix's dependency closure.
- `gates/antipattern` was not run this pass (it is outside the 44 and outside the closure); `REVIEW-r138`
  §4 item 7 carries it at 14 entries.
- `just tripwire` green, run solitary. Still no statement anywhere in the tree that these checks assume
  they are alone — a **fourth** data point on a row that has been OPERATOR-lane for four rounds.

---

## 7. WHAT I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`

**Nothing. The contract is right and one thing in it is better than right.**

`CONTRACT` §7.1 — the reviewer's account of catching its own unsound monotonicity property by asking *"what
would this arm forbid a CORRECT veto from doing"* — is the reason this unit was buildable at all. A
direction-free monotonicity law would have demanded a defect, and I would have had to red the gate and stop.
It is also the exact test that killed my own §3.2 candidate from the other end.

**Two observations for the accepting reviewer, neither a correction:**

1. **`CONTRACT` §5 mutant 3 says its `-c` outcome is *"unknown, measure it"*. Measured here, for free, by
   the shape of my fix:** deleting condition (2) outright admits `claimN` **and** `claimP` on the members
   where coverage and the bigram allow both, so `-c`'s `backsN && !backsP` does not fire. **`-c` GREEN with
   `-a` RED**, which is the proof §5 mutant 3 hopes for — that `-c` is not a second copy of `-a`. Stated as
   a **prediction from the code and NOT a run of the mutant**, because writing it is `gates/` work and
   `REVIEW-r134`'s law is that the discrimination is measured at acceptance, never predicted. **Do not take
   this row on my word; it is a pointer to where to look first.**
2. **`CONTRACT` §5 mutant 1 (the shipped defect reproduced) is now a two-character mutation** — `return n`
   → `return n % 2` in `negationCount` — and its anchor is a function name that did not exist when §5 was
   written. Worth knowing before the anchor is chosen: anchoring on `func negationCount(s string) int {`
   ties it to the rename, while anchoring on the condition line ties it to the call site. **§5's own
   standing instruction applies to whichever is chosen: `|| true` on every count** (§5.1).

---

## 8. COMMANDS, AND WHAT THEY SAID

```
$ go test -tags gate -count=1 ./gates/grounding-negation-count/     → FAIL (8/16, 6/16) → ok
$ go test -tags gate -count=1 -v ./gates/…/                          → 16+16+16 member subtests PASS, census PASS
$ go test -tags gate -count=1 -p 1 <44 dep-closure packages>         → ONE package changed state; 38 ok → 39 ok
$ go test -count=1 <all non-gate packages>                           → 3 pre-existing services/knowledge FAILs, confirmed in the pinned worktree
$ <one cost probe, run in a worktree at 980fd65b8 and in the fix>    → 6,677 rows; 0 REFUSE→ADMIT; SHIPPED 0/0; 16 semantic rows moved
$ <AssembleAnswer, both trees, fixture claims>                       → measured+[corpus-1] → ungrounded+[]; control and floor unchanged
$ just tripwire                                                      → deterministic subset GREEN
$ go test -count=1 -run 'TestP17Cost|TestP19|TestP21' ./api/grounding/ → PASS; P17 newly-admitted 0 and 0
$ <tree-wide --verify-applies, 109 units with a mutants/ dir>        → ROT DEBT = 2, both named and both mine
$ <both respelled in a scratch worktree, --apply-all>                → grounding-case 5/5 RED, grounding-projection 5/5 RED
$ git status --short                                                 → empty
```

**`G-NCT` is green. That is not done.** Done is the reviewer's mutant pass — `CONTRACT` §5's five owed
mutants, each discrimination **measured** and written down — plus the two rotted mutants of §5 re-authored.
I cannot declare this unit complete and I am not doing so.
