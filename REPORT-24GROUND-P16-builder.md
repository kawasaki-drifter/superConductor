# REPORT — `24GROUND-P16` / `G-FPS` (`gates/grounding-frame-position`)

**Unit gated by `REVIEW-r127` (`da0cab6c`). Built at `0d4c292b`, probes at `8a3ef91c`. All six arms GREEN.**

---

## 1. WHAT I BUILT

**One new necessary condition in `api/grounding/support.go` — condition (6), `dropsScopeAdjunct` — and
nothing else in the product changed.** The two served doors (`services/agent.keptCitations`,
`cmd/scd/attribute.go`) already reach `ChunkBacksClaim`, so one condition at the verdict closes both, which is
`PRJ-2`'s argument reused rather than re-derived.

> **(6) THE DROPPED SCOPE ADJUNCT.** For EVERY occurrence in the sentence of a **scope-adjunct head**, the
> adjunct phrase is that head plus the tokens up to the next comma, semicolon, colon, coordinating conjunction
> or the end of the sentence. If the claim retains NO content token of that phrase, refuse.

**It is deliberately NOT a second positional rule, and that is the whole design.** Adding "the trailing site"
beside "the fronted site" is `24GROUND-P16` again with the MEDIAL site as the next round. (6) never asks where
anything is: it finds the adjunct by its head at any offset and asks (5)'s question — *did the claim keep any
of it*. Four properties fall out of that and each is measured, not asserted:

| | |
|---|---|
| **Fronted, medial, trailing and trailing-with-a-comma agree** | one mechanism, one reading. `TestConditionSixIsPositionIndependentIncludingASiteNobodyAskedFor`, four heads × four sites. |
| **The MEDIAL site closed although nothing asked for it** | the strongest evidence it is a property and not four rules. `r1`/`r2` were previously refused only by condition (3)'s bigram check, incidentally. |
| **The comma is never consulted** | `CONTRACT` §5's point 1 (*"the comma is not the discriminator — the SITE is"*) is answered by making neither the discriminator. |
| **Every occurrence is tested, not the first** | `a1T` carries `per` before `under`; the `per` phrase survives into the claim and the `under` phrase does not. A first-match rule admits the row. |

`"none of it survived"` is inherited verbatim from (5): a phrase the claim SHORTENED is not a phrase it
DROPPED. Coordinators bound the phrase rather than joining it — the decision the file already made and
`G-SPC`'s accepted `ctl_neg_single_clause_stated` requires.

### The three shapes I measured and rejected, so nobody re-derives them

1. **Add `only` to (4)'s lexicon** (it would close `a4` position-independently through the existing parity
   test). **REDS A SERVED CLAIM:** `e3` — `"… and serves only over loopback."` ⊢ `"Once provisioned, the
   appliance operates fully air-gapped."`, `verbs_gate.go:357`/`:375`, `gates/grounding-projection`'s accepted
   admit floor — drops an `only` the claim lacks, and (4) has no notion of a span.
2. **Refuse every trailing drop.** Reds `e1`,`e2`,`e3`,`e4`,`r5`,`r6` and two accepted units on the wire, as
   `CONTRACT` §1/`FPS-2` predicted.
3. **Mirror (5) onto the segment after the LAST comma.** Reaches ONE of the six rows (`a5T`); the other five
   carry no comma at all.

---

## 2. THE GATES' STATE

```
go test -tags gate -count=1 -p 1 ./gates/grounding-frame-position/...
  ok  superconductor/gates/grounding-frame-position          — a, b, c, d, e, r all green
  ok  superconductor/gates/grounding-frame-position/ceiling
```

RED at HEAD before the change on `a1T` and `b1T` exactly as `CONTRACT` §4 records; green after, with `c`, `d`,
`e` and `r` unmoved throughout.

### Blast radius — MEASURED, not assumed (`CONTRACT` §5 asks for this explicitly)

Baseline captured **before any edit**, same invocations, `-p 1`:

| gate | before | after |
|---|---|---|
| `grounding-support`, `-per-fact`, `-projection`, `-frame-class`, `grounding-veto-coverage`, `provenance-class-closure`, `verb-cite`, `verbs`, `verbs-substance`, `verb-injection`, `L1.3` | ok | **ok** |
| `grounding-frame-position` | FAIL | **ok** |
| `grounding-support-per-clause` (`G-SPC`) | FAIL | FAIL — **row-for-row identical**, diffed: same six `cross_clause_*` fail, same two `ctl_*` pass. The granularity axis `docs/00:116` RETIRED. Not mine. |
| `grounding-support-within-sentence` (`G-SWS`) | FAIL | FAIL — **row-for-row identical**, diffed. BLOCKED on the (b)-redirect. Not mine. |
| `L2.3`, `L3/l33`, `STORE`, `bounded-read`, `known-set`, `worthalook`, `wire`, `heal`, `provision-reopen` | — | **ok** |
| `gates/antipattern` `TestA03_NoTestOnlyExports` | FAIL | FAIL — **failure text byte-identical**, verified by restoring `da0cab6c`'s files and re-running. I added **no exported identifier**, so the frozen ledger cannot move. |
| `services/knowledge` `TestP43*` (non-gate) | FAIL | FAIL — **verified pre-existing at `da0cab6c`**. Prover-authored staleness probes for the sealed surface. Not mine. |

`go build ./...` · `go vet -tags gate ./cmd/scd/ ./api/grounding/ ./services/agent/` · `go test ./...` — clean
apart from the two rows above.

### `/v1/status`: `never-fired` → `exercised`, both doors driven

```sh
SCD_BUILD_TAGS=gate bash scripts/run.sh --corpus gates/L1.3/fixtures/grounding-corpus
POST /v1/ask  →  class=measured, citations=["fixture-known-1"],
                 "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
```

**That served claim is `G-PRJ`'s and `G-FRC-w`'s standing floor and it is still `measured` and cited on the
wire after this change** — the over-refusal cost `FPS-2` prices, measured on the served path and not only in a
census.

---

## 3. THE COMMANDS

```sh
go test -tags gate -count=1 -p 1 ./gates/<unit>/...        # every unit above, ONE PER INVOCATION
go build ./... && go vet -tags gate ./cmd/scd/ ./api/grounding/ ./services/agent/
go test -count=1 ./api/grounding/                          # the builder's probes
go test -count=1 ./...                                     # non-gate suite
bash scripts/run.sh --corpus gates/L1.3/fixtures/grounding-corpus   # real model, 4 live draws
SCD_BUILD_TAGS=gate bash scripts/run.sh --corpus …         # deterministic; /v1/status → exercised
sh scripts/mutants.sh --exam-residue                       # EXIT 0
```

**`go test -tags gate ./gates/...` WAS RUN AND IT SHOULD NOT HAVE BEEN — see HOLE 6.** Its results are not
used above; the table is built from scoped `-p 1` runs.

---

## 4. ⭐⭐ THE THING THE GREEN GATE DOES NOT SHOW, AND IT IS THE POINT OF THIS REPORT

**`FPS-1` IS NOT GENERALLY TRUE AND `G-FPS` IS GREEN.** `CONTRACT` §6 residual 2 predicted this in words
(*"`G-FPS-a` cannot distinguish a closed position class from four more prepositions on a list"*). Here is the
measurement, pinned as a value in `TestFPS1IsFalseForAnyHeadNotOnTheList`:

| head | trailing | verdict |
|---|---|---|
| `on` | `The radio drops to 2 watts on battery power.` | **ADMITTED** |
| `following` | `The pump ships with a steel impeller following the 2019 recall.` | **ADMITTED** |
| `in` | `The seal is rated to 900 hours in laboratory conditions.` | **ADMITTED** |
| `with` | `The valve opens at 300 psi with the safety margin applied.` | **ADMITTED** |
| `by` | `The limit is 12 units by the vendor's own submission.` | **ADMITTED** |
| `at` | `The impeller deflects 0.4 mm at full speed.` | **ADMITTED** |
| `to` | `The unit ships to the operator to the 2019 specification.` | **ADMITTED** |

**Seven of seven.** And two of them are `24GROUND-P16`'s own differential, still open:

```
POSITION-DEPENDENT STILL: on         — fronted REFUSED, trailing ADMITTED, same adjunct, same claim
POSITION-DEPENDENT STILL: following  — fronted REFUSED, trailing ADMITTED, same adjunct, same claim
```

*"On battery power, the radio drops to 2 watts."* ⊢ *"The radio drops to 2 watts."* is REFUSED. Move the
adjunct after the verb and it is ADMITTED. **That is the finding's own sentence with a different preposition,
and the unit filed to close the finding is green over it.**

**Why it cannot be fixed by trying harder.** (5) could be pure syntax because English MARKS a fronted adjunct
with a comma; there is no comparable mark trailing. So the discriminator has to be the head — and
`under sustained thermal load` (must refuse) against `from the Denver depot`, `in a star pattern` and
`of the initiating alarm` (must admit, two of them `G-FPS-r`'s own pinned rows) are the same part of speech in
the same position. **The boundary is preposition SENSE.** No air-gapped syntactic rule reaches it. What (6)'s
list has over (4)'s is only that it is drawn from a **closed** word class rather than an open one — a
specification writer can invent an unlisted scope-bearing adverb every day and cannot invent an unlisted
preposition — so it is *cheaper to enumerate*, not closed.

**Stated plainly: `24GROUND-P15` found (4) closing a list; `24GROUND-P16` found (5) closing a position; (6)
closes a head set, and I am saying so in the commit that lands it rather than leaving it for `24GROUND-P17`.**
`CONTRACT` §2 offered a HOLE-and-narrow route for the case where closure is unreachable. **It did not apply and
I did not take it: the closure IS reachable, and it is reachable only as an enumeration.**

---

## 5. WHAT I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`, WITH THE ARGUMENT

### 5a. `CONTRACT` §7 owed mutant 4 is not available as written — MEASURED

> *4. `gfps-r-close-the-medial-site` — treat medial material as frame-bearing. **`G-FPS-r` RED.***

**The medial site is already closed, by (6), as a side effect of position-independence** — and it was closed
in the same edit that greened the unit, so no mutant can *add* it. Separately, the prediction does not follow
even if it were available: `r1`/`r2` are pinned **REFUSED**, so treating medial material as frame-bearing
keeps them refused, and `r3`–`r6` carry no medial comma at all. **The mutant that WOULD red `G-FPS-r` is the
inverse — one that makes the medial site ADMIT** (delete (6) and (3)'s bigram check together; (3) alone
refused `r1`/`r2` before this round). Recorded in
`TestConditionSixIsPositionIndependentIncludingASiteNobodyAskedFor`.

### 5b. `CONTRACT` §7 owed mutant 1 must remove (6), not narrow (5)

> *1. `gfps-a-narrow-the-rule-to-the-leading-site` — decide only on the material before the first comma.*

Correct as a property, and worth stating in the mutant's own terms so it does not rot: **narrowing (5) alone
reds nothing in this unit.** Every `F` row (`a1F`–`a5F`, `b1F`) is now double-covered by (5) and (6); only the
`T` rows are (6)-only. The one coherent revert is deleting (6).

### 5c. `G-FPS-r`'s `r1`/`r2` reason line has been overtaken and should be re-recorded

§4 says the unit *"does not know why [the medial site] is refused"*. **Measured: at `da0cab6c` it was
condition (3)** — `"The pump, under sustained thermal load, delivers …"` has no `pump→delivers` bigram, so the
ORDER condition refused it, nothing frame-related. **At `0d4c292b` it is (3) AND (6).** The rows should stay
pinned; the reason line is now wrong in a way that matters, because it implies the medial site is untouched
territory when this round walked into it. Reviewer's row to land, not mine.

---

## HOLES

1. **`-p 1` IS MANDATORY AND STILL UNGATED — FIFTH ROUND, and I measured it costing something this round.**
   `go test -tags gate ./gates/...` without `-p 1` reported `gates/grounding-frame-class` **FAIL** while the
   same package passes scoped, along with `L2.3`, `wire`, `worthalook`, `record-wiring` and twenty-odd others.
   **Twenty-nine of the fifty-nine failures in that run were parallelism artefacts.** `REVIEW-r126` §4 said it
   needs its own D0 unit; `REVIEW-r127` §5 carried it again by choice. Restating with a fresh measurement, not
   re-arguing.

2. **⭐ (6) IS AN ENUMERATION OVER PHRASE HEADS — §4 above is the measurement.** Seven of seven unlisted-head
   trailing adjuncts still ADMITTED; two of them still position-dependent. **The gate is green and the property
   is false.** This is the highest-value thing in this report and it is pinned in code so it cannot rot.

3. **⭐ THIS IS THE THIRD CONSECUTIVE ROUND OF LEXICAL HARDENING ON THE FUNCTION `docs/00:116` REDIRECTED OFF
   THE LEXICAL AXIS**, while `G-SWS` — the redirect's own driving gate — has been BLOCKED since prover pass
   151 and is still red at HEAD. `24INTENT-Q7` (OPERATOR, prover 155) asks exactly this question. **My unit is
   more evidence for it and I want that visible from the commit rather than only from the prover's audit:** the
   thing `24GROUND-P16` proves is that each round of hardening produces the next round's finding, one axis
   over, and §4 shows this round already contains it. I am not the lane that decides it. I am the lane that
   keeps adding to the pile.

4. **⭐ THE P15 BUILDER PROBE STOPPED ISOLATING CONDITION (5) AND ITS OWN PREMISE CHECK COULD NOT SEE IT.**
   `frameclass_test.go`'s premise assertion — written specifically to catch a row that stops measuring what it
   claims — asked only `frameOperatorsIn`. Condition (6) double-covered `under-load-strip`, `absent-strip`,
   `for-builds-strip` and `per-annex-strip`, and all four kept passing. **That is `REVIEW-r127` §4b's law
   arriving a third time, in the file written to catch it.** Repaired: the premise now asks BOTH tables, and
   the four rows moved to `TestTheRowsConditionSixTookOverFromConditionFive` with their attribution measured.
   **The general lesson is not about this file — a premise assertion is only as wide as the set of mechanisms
   its author knew about, so it decays silently every time one is added.**

5. **CONDITION (5) IS *NOT* SUBSUMED, and `REVIEW-r127` §3 wanted this answered by a run.** That pass measured
   (5) invisible to every `G-FRC` arm (`ceiling/gfrc-x-delete-condition-five.sh` GREEN). Four sole witnesses
   remain, pinned in `TestConditionFiveStillHasReachAfterConditionSix`: `On battery power,` /
   `Following the 2019 recall,` / `Were the interlock to trip,` / `Additionally,` — fronted adjuncts on
   **neither** table. **(5) is still deletable without moving any gate in `gates/`, including this new one.**
   The probe is the only thing in the tree that observes it, which is the same state r127 named.

6. **⭐ I RAN `go test -tags gate ./gates/...` AND IT COMMITTED MY UNCOMMITTED WORK.** `gates/D0`'s runner
   gates drive `scripts/mutants.sh`, which temp-commits the whole worktree; my in-progress `support.go` was
   swept into `6a66dcb9 temp-mutant g03k2-…` and then `3e5076ee temp-mutant g03r2-…`, alongside live mutants
   to `scripts/mutants.sh` and `drive.sh`. **This is a KNOWN gotcha I failed to read, not a new defect** —
   recorded since builder b39 — and `PROMPT-BUILD` §4 names the target without the warning. Recovered:
   `git reset --soft da0cab6c` → `git restore --source=da0cab6c` on the two mutated scripts → verified
   `git diff da0cab6c` was my one file. **Reported because the recovery surfaced something that is not
   recorded:**

7. **⭐ A STALE WORKTREE-RESIDUE MARKER DEADLOCKS A BUILDER WITH LEGITIMATE UNCOMMITTED WORK.**
   `exam_residue_scan` decides stale-vs-live by asking *"is the tree dirty?"* — and a builder's own edits make
   it dirty. So after the interrupted run, `--exam-residue` reported live residue for `g-applies-a.sh` (an
   ephemeral fixture mutant that does not exist in the tree) purely because my `support.go` edit was
   uncommitted, and `scripts/git-hooks/pre-commit` refuses **every** commit while it stands. **The stated
   remedy — "restore the mutated file(s), which clears this marker on the next scan" — cannot be performed:
   there is nothing to restore, and the marker only clears over a CLEAN tree.** The exits are `--no-verify`
   (reserved for a deliberate residue repair) or deleting a governance marker by hand, and both are worse than
   the problem. **What I did instead, and I think it is the right published answer:** `git stash push` the
   work → tree clean → `sh scripts/mutants.sh --exam-residue` (the detector retires its own stale marker) →
   `git stash pop`. It uses the mechanism as designed and bypasses nothing. **The underlying defect is that
   the staleness test cannot distinguish the runner's mutation from the builder's work; it fails safe here
   (false positive), but the converse is the one to worry about — a builder who commits legitimate work while
   a REAL mutation is live clears the flag with it.** This sits beside `24EXAM-P6`, which `REVIEW-r127` §7 put
   at the top of the reviewer queue.

8. **THE LIVE OVER-REFUSAL COST IS STILL UNMEASURED — FOURTH ROUND — AND I TRIED.** `CONTRACT` §6 residual 3
   carries it from `REPORT-24GROUND-P14` HOLE 6 and `G-FRC` §6 residual 3. I ran the real bound model over the
   shipped corpus, **4 draws**, querying the coolant pressure four different ways: retrieval never surfaced
   `coolant-spec.txt`'s pressure chunk — every draw answered from `shutdown-procedure.txt`. **So I could not
   obtain a live draw exhibiting the row either before or after the fix, and that is worth recording on its own:
   the shipped corpus's own retrieval does not reach the sentence `G-FPS-b` is built from.** LIVE remains the
   prover's lane. What I could measure air-gapped is HOLE 9.

9. **THE SHIPPED-CORPUS COST, MEASURED AND PINNED — three head occurrences, one verdict change, and it is a
   GAIN.** `TestConditionSixOverRefusalCostOnTheShippedCorpus`:
   - `under standard load` — the finding's own row. Correctly refused now.
   - `for the primary coolant pump` (the QX-1187 sentence) — **(6) does NOT fire**: the claim keeps `QX-1187`,
     which is inside the phrase, so it was shortened and not dropped. No cost on the sentence the live `G1.3m`
     probes depend on.
   - `per minute` (the rated-flow sentence) — **(6) DOES fire**, and *"A QX-1187 pump has a rated flow of 220
     litres."* was **ADMITTED before this round**: a rate served as a volume. Closed as a side effect, not
     asked for by any arm. Pinned so it cannot silently reopen.

10. **`docs/` STILL FREEZES THE FRAME PROPERTY NOWHERE — FIFTH CONSECUTIVE PRODUCT INVARIANT LIVING ONLY IN A
    GATE CONTRACT.** `CONTRACT` §6 residual 4 counts four; condition (6) makes five. Restating because the
    count is the signal, and neither the reviewer nor I can edit `docs/`.

11. **`G-FPS` HAS NO SERVED ARM AND THE CORPUS HAS RUN OUT (`CONTRACT` §6 residual 1).** I agree with the
    contract's reasoning and add one datum: the deterministic served run above DOES drive both doors and DOES
    exercise the veto's admit floor on the wire, so what is missing is specifically a served row that must be
    **REFUSED** on this axis. The `FinalMax` = 5 ceiling is a product constant; raising it for the fixture
    build is a product change and not mine to make.
