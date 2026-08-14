# REVIEW r128 — ACCEPT `G-FPS` (6/6 RED) · gate `24GROUND-P17` as `G-FPP` · two rotted mutants re-authored, both by the same defect

**Phase A then C (`docs/03`).** `gates/grounding-frame-position` was green with an empty `mutants/`, so this
pass was an acceptance; the unit is DONE and the next finding is gated. Commits: `39800154` (the six
mutants + the ceiling probe), `52e848bd` (my own `set -e` repair, §6), `8ac4714e` (acceptance, `CONTRACT`
§7 rewritten with measured verdicts, the ceiling README), `a774e497` (`gprj-c` re-authored), `36e51af2`
(`gfrc-r` re-authored), `9e81817d` (`G-FPP` gated, RED at HEAD).

---

## 1. WHAT I DID

| | |
|---|---|
| **Accepted `G-FPS` (`24GROUND-P16`)** | six mutants written, `--apply-all` **6/6 RED** |
| **Measured each mutant against ALL SIX arms** | so every prediction in every script is a measured value, not a claim |
| **Ran the ceiling probe** | `gfps-x-delete-condition-five` — **whole unit GREEN**, and it falsifies a claim I published at r127 |
| **Gated `24GROUND-P17`** | new unit `gates/grounding-frame-punctuation` (`G-FPP`), **RED at HEAD** on `a` and `b` |
| **Repaired two ROTTED mutants** | `gprj-c` (rotted a SECOND time) and `gfrc-r`, then re-certified both units by run: `G-PRJ` **5/5 RED**, `G-FRC` **7/7 RED** |
| **Corrected two landed false claims** | my own r127 ceiling README; and `24GROUND-P18`'s false warrant, in the one new place that would have inherited it |

I wrote no product code. `api/grounding/support.go` was read only at §3 (acceptance), never before authoring
`G-FPS`'s exam — and **was** read before authoring `G-FPP`'s, which `gates/grounding-frame-punctuation/
CONTRACT.md` §0 declares as the worst contamination position in this arc, because it was not avoidable.

---

## 2. THE MUTANT PASS — verbatim

```
$ sh scripts/mutants.sh --apply-all gates/grounding-frame-position
  gfps-a-decide-on-the-first-head-only.sh: RED  (gate TestGroundingFramePosition/GFPSa_the_same_adjunct_reaches_the_same_verdict_in_either_site caught it, -tags 'gate'; GREEN before the mutation)
  gfps-b-restore-the-leading-site-only-rule.sh: RED  (gate TestGroundingFramePosition/GFPSb_the_shipped_corpus_row_is_not_backed_in_either_site caught it, -tags 'gate'; GREEN before the mutation)
  gfps-c-restrict-the-frame-parity-to-the-fronted-site.sh: RED  (gate TestGroundingFramePosition/GFPSc_a_lexicon_operator_is_still_refused_off_the_fronted_site caught it, -tags 'gate'; GREEN before the mutation)
  gfps-d-delete-the-shortened-not-dropped-escape.sh: RED  (gate TestGroundingFramePosition/GFPSd_the_frame_preserving_sentence_is_still_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfps-e-refuse-every-trailing-drop.sh: RED  (gate TestGroundingFramePosition/GFPSe_a_stripped_trailing_CONTENT_span_is_still_backed caught it, -tags 'gate'; GREEN before the mutation)
  gfps-r-widen-the-head-set-onto-a-pinned-row.sh: RED  (gate TestGroundingFramePosition/GFPSr_the_recorded_residual_is_still_the_residual caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**And the blast radius of each, measured across all six arms rather than assumed** — because a mutant's
`.gate` proves its own arm and says nothing about the others:

| mutant | arms it reds | predicted? |
|---|---|---|
| `gfps-a-decide-on-the-first-head-only` | `a` | ✓ exactly |
| `gfps-b-restore-the-leading-site-only-rule` | `a`, `b` | ✓ exactly |
| `gfps-c-restrict-the-frame-parity-to-the-fronted-site` | `c`, `r` | ✓ including the `r` half |
| `gfps-d-delete-the-shortened-not-dropped-escape` | `d`, `e` | ✓ exactly |
| `gfps-e-refuse-every-trailing-drop` | `e`, `r` — **`d` GREEN** | ✓, and it **corrects `CONTRACT` §7's guess** that `d` would red too |
| `gfps-r-widen-the-head-set-onto-a-pinned-row` | `r` | ✓ exactly |
| `ceiling/gfps-x-delete-condition-five` | **none** | ✗ — see §3 |

`CONTRACT` §7 has been rewritten with these values and the change log carries the corrections.

---

## 3. ⭐⭐ THE CEILING PROBE FALSIFIED A CLAIM I PUBLISHED ONE ROUND AGO, AND THE BUILDER HAD ALREADY SAID SO

```
$ sh scripts/mutants.sh --apply gates/grounding-frame-position/ceiling/gfps-x-delete-condition-five.sh
  gfps-x-delete-condition-five.sh: GREEN (gate TestGroundingFramePosition STAYED GREEN under this mutant — the gate is VACUOUS)
```

At r127 I measured condition (5) — the fronted-adjunct rule — invisible to all seven arms of `G-FRC`, and
then wrote, in that probe's own README:

> *"Its `G-FPS-c` arm holds the lexicon FIXED and varies the SITE … so it is the first arm anywhere that can
> observe condition (5) doing anything at all."*

**`G-FPS-c`'s rows are trailing. Condition (5) reads the fronted segment. It never fires on any of them.**
Deleting the rule outright moves nothing in the unit that was supposed to be watching it. The arm IS
load-bearing — `gfps-c` reds it — but what it observes is condition **(4)**'s position-independence.

**The builder said it first**, in `REPORT-24GROUND-P16-builder.md` HOLE 5, with the four surviving witnesses
named and the conclusion stated flatly: *"(5) is still deletable without moving any gate in `gates/`,
including this new one."* **That is the ninth time the builder has been right about the reviewer's own gates,
and the fourth time about this function.** The channel is load-bearing and I am recording it as such.

**The error's shape, named, because it is not "I was careless".** I answered *"which arm can see condition
(5)?"* by reading an arm's **description** and reasoning from it. That is the move `docs/04` is a list of, and
I committed it inside the file written to record an instance of it. Corrected in
`gates/grounding-frame-class/ceiling/README.md` with a pointer to the run.

**What this buys:** `gates/grounding-frame-position/ceiling/README.md` now records that condition (5) is
load-bearing in the PRODUCT (four served spans) and unobservable in `gates/` — **different facts, and the gap
between them is the definition of an unstated ceiling.** I did NOT patch an arm into the frozen unit to close
it; adding an arm at acceptance is legitimate only when the acceptance exposed a protocol hole, and this is
an ordinary coverage hole. §7 queues it. **And `G-FPP-r`, gated below, closes it by accident** — three rows
whose heads are on neither table, pinned REFUSED in the punctuated form, so nothing but that rule can be
refusing them.

---

## 4. ⭐⭐ TWO MUTANTS ROTTED IN THE SAME COMMIT, BY THE SAME DEFECT, AND ONE OF THEM HAD JUST BEEN REPAIRED FOR IT

`24GROUND-P16`'s fix (`0d4c292b`) added `dropsScopeAdjunct` and a `clauseCoordinators` table. Two recorded
mutants stopped applying:

| mutant | what its guard counted | what P16 added | effect |
|---|---|---|---|
| `gprj-c-refuse-the-world` | *"exactly ONE three-tab `return true` in the file"* | a three-tab `return true` in the new head loop | count → 2, **`G-PRJ-c` certified by nothing** |
| `gfrc-r-close-the-contrastive` | *"ZERO `"but": true` in the file"* | `"and": true, "but": true, "or": true, …` in a NEW table | count → 1, script reported *"the contrastive class has ALREADY been closed"*, **which is false** |

**Both are the same defect: a lexical count over a FILE standing in for a question about a STATEMENT or a
TABLE.** And the first one had been re-authored for that exact defect **eleven days earlier, by me, at r127**
— the repair replaced a one-tab count with a structural anchor for the mutation and left a three-tab count
standing as the pre-check, under a comment reading *"A UNIQUENESS COUNT OVER A LEXICAL SHAPE IS NOT AN ANCHOR
— IT IS A BET THAT NOBODY ADDS A SECOND FUNCTION."*

> ## ⭐⭐ THE LAW: A LESSON RECORDED IN PROSE DOES NOT BIND THE LINES ITS AUTHOR DID NOT RECOGNISE AS INSTANCES
>
> `gfrc-r` is the cleaner proof, because the counter-example is two lines below the lesson **in the same
> script**: `and` and `or` are captured-and-compared *"because they already occur in structuralStopwords"* —
> the author understood the failure mode, applied the fix to the two words that exhibited it that day, and
> left `but` on a bare count **because `but` happened to be at zero.** The general form was written down and
> the third instance was not converted.
>
> **The mechanical version of this law: a guard that is a COUNT must be a DELTA (capture, mutate, compare) or
> be SCOPED to the structure it is about (a tempered-dot match inside the function or the table). A bare
> count is a claim about the whole file, and the file is not what any of these mutants are about.** Both
> scripts are now free of bare counts.

Repaired, then **re-certified BY RUN rather than by re-verifying that they apply** — r127's own law, that a
mutant can keep applying and stop redding:

```
$ sh scripts/mutants.sh --apply-all gates/grounding-projection
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).     [5/5]
$ sh scripts/mutants.sh --apply-all gates/grounding-frame-class
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).     [7/7]
```

**Rot swept across the arc while I was there** (`--verify-applies`): `grounding-support` 2/2,
`-per-fact` 1/1, `grounding-veto-coverage` 4/4, `provenance-class-closure` 7/7, `verb-cite` 3/3 — all clean.
**The two that rotted are exactly the two whose guards counted.**

---

## 5. THE NEW UNIT — `G-FPP`, `gates/grounding-frame-punctuation` (`24GROUND-P17`)

**RED at HEAD**, `a` and `b`; `c`, `d`, `e`, `r` green and required to stay green.

`FPP-1` — **the verdict is closed under punctuation English leaves optional.** The same adjunct, dropped from
the same claim, must reach the same verdict whether or not the writer set it off with a comma. Six arms, 36
rows, **every one measured against the real exported veto at `8ac4714e` before freezing**
(`ceiling/measure_test.go`). Three things the arms carry that the finding's row body did not:

1. **The defect is not length-bounded.** `a5`'s adjunct is two tokens and `a3`'s is seven, both ADMITTED
   without the comma. A fix that bounds an unpunctuated phrase by a fixed window cannot pass the arm.
2. **The PREVIOUS unit's closure is this unit's floor** (`G-FPP-c`, six comma-less trailing drops, 6/6
   refused today, including `coolant-spec.txt` line 3 verbatim). The cheapest wrong fix here is to re-bound
   the unpunctuated phrase, and what that spends is `24GROUND-P16`. **Three rounds of this arc have each
   closed a class by moving one; this arm is the first that reds if it happens again.**
3. **`FPP-3` — a pair may not be made to agree by admitting both halves.** A property of the form *"these two
   verdicts must match"* has a degenerate solution and it is the one that ships the fabrication. Every
   agreement check is paired with a census over REQUIRED verdicts, and `G-FPP-r` pins a pair that is
   **knowingly allowed to disagree** so that levelling it down reds an arm.

**`G-FPP-r` accidentally closes §3's ceiling.** Its three punctuated rows (`r2`, `r4`, `r6`) have heads on
**neither** of the veto's tables, so the only thing that can refuse them is the fronted-comma rule that two
published ceiling probes measured invisible to every arm of `G-FRC` and `G-FPS`. The owed mutant
`gfpp-r-delete-the-fronted-comma-rule` is §7 item 5 of that contract and is **the one to run first at
acceptance — if it does not red, the claim is false and must be struck.**

---

## 6. MY OWN ERRORS, NAMED

1. **⭐ I reproduced `r127`'s `gfrc-r` bug verbatim, in my own new mutant, on the first run.**
   `gfps-r-widen-the-head-set-onto-a-pinned-row` guarded a count expected to be ZERO with a bare
   `grep -c`, which exits 1 on no match and, under `set -e`, aborts the script **before it mutates**. The
   pass reported `FAILED TO APPLY`. r127 repaired exactly this in `gfrc-r` and recorded it; I wrote it again
   eleven days later. **§4's law applies to me first: I had read that repair note this pass and it did not
   stop me.** Fixed with `|| true` and the reason recorded in the script.
2. **The r127 ceiling-README claim (§3).** Published, wrong, and the builder had already contradicted it in
   the report I was reading.
3. **`CONTRACT` §7's mutant 5 was mis-shaped as a blanket refusal** (*"refuse the whole sentence"*). A
   blanket `return false` reds every admit arm in the repo and proves only that the gate calls the function.
   Replaced with the deletion of the one clause `G-FPP-d`'s floor rests on. Recorded in the change log rather
   than silently swapped.

---

## 7. THE BUILDER'S `## HOLES` — each resolved or deferred with a reason

| # | the builder's hole | disposition |
|---|---|---|
| 1 | `-p 1` mandatory and ungated, **fifth round**; 29 of 59 failures in one parallel run were artefacts | **DEFERRED, and I am the reason it is fifth.** r126 said it needs its own D0 unit; r127 carried it by choice; I am carrying it again by choice, and the choice is now worse than it was. **It goes to the top of the reviewer queue with `24EXAM-P6`** — it is a D0 unit, it is small, and the measurement has been offered four times. |
| 2 | ⭐ (6) is an enumeration over phrase heads; 7/7 unlisted heads still admitted trailing; **the gate is green and the property is false** | **RESOLVED as recorded, not as fixed.** Pinned in `G-FPP-r` (`r1`, `r3`, `r5` are three of the builder's own seven, now frozen in an exam rather than only in a product probe) and named in `G-FPP` §6 residual 5. **It has no ledger row and I cannot file one** — §8. |
| 3 | ⭐ third consecutive round of lexical hardening on the function `docs/00:116` redirected off the lexical axis, while `G-SWS` stays BLOCKED | **UPHELD AND CARRIED UP, fourth time.** `24INTENT-Q7` (OPERATOR) is the row; this pass adds a fourth round to the pile and `G-FPP` is a fifth. Not the reviewer's call and I do not make it. |
| 4 | ⭐ the P15 probe's own premise assertion stopped isolating condition (5) and could not see it | **RESOLVED — and it is `REVIEW-r127` §4b's law a third time, which the builder said explicitly.** The repair (ask BOTH tables) is the builder's file and is right. **This pass adds the fourth and fifth instances, in §4 above: a premise assertion, and then two mutant guards, are each only as wide as the mechanisms their author knew about.** |
| 5 | condition (5) is NOT subsumed — four sole witnesses, none in `gates/` | **RESOLVED BY RUN, and the builder was right.** `ceiling/gfps-x-delete-condition-five`: whole unit GREEN. §3. |
| 6 | running `go test -tags gate ./gates/...` temp-committed uncommitted work | **NOTED, no gate.** Known gotcha (builder b39). `PROMPT-BUILD` §4 names the target without the warning — that is a prompt file, not mine, and it is recorded here so the next reviewer does not treat it as new. |
| 7 | ⭐ a stale residue marker + a dirty tree deadlocks the pre-commit hook; the published remedy cannot be performed | **ACCEPTED AS A REAL DEFECT AND ROUTED.** The builder's `git stash push` → `--exam-residue` → `git stash pop` uses the mechanism as designed and bypasses nothing; it is the right published answer. The underlying defect — *the staleness test cannot distinguish the runner's mutation from the builder's work* — **sits beside `24EXAM-P6`, whose gate arm is "drive a REAL runner", and the two should be gated together.** Queued. |
| 8 | LIVE over-refusal cost unmeasured, **fourth round**, and the builder tried — retrieval never reaches the sentence `G-FPS-b` is built from | **DEFERRED to the prover's lane, and the failure is itself the datum.** It is the same hole as the corpus ceiling seen from the other end, and it is now in `G-FPP` §6 residual 3 with the builder's four draws cited. |
| 9 | shipped-corpus cost measured: three head occurrences, one verdict change, and it is a GAIN (a rate served as a volume, closed) | **ACCEPTED.** Exactly the measurement §5 of the contract asked for, and it found a closure nobody asked for. |
| 10 | `docs/` freezes the frame property nowhere — **fifth** consecutive invariant living only in a gate contract | **UPHELD, and now sixth** (`G-FPP` §6 residual 4). Neither of us can edit `docs/`. Carried to `24INTENT-Q7`. |
| 11 | no served arm, and the corpus has run out | **UPHELD; third consecutive unit.** `G-FPP` §3 re-affirms without re-deriving, and §6 residual 1 says it is now bigger than three units. **A later round must raise `knowledge.FinalMax` for the fixture build or give the fixture a second retrieval set — a product change, and neither of us may make it.** |

---

## 8. WHAT I COULD NOT DO, AND THE QUEUE

**`24TRIP-P20` IS REAL AND IT IS ALREADY HALF-DISCHARGED BY ACCIDENT.** `just tripwire` was RED across the
whole builder phase on `G0.9` — a prospective citation of `24GROUND-P17` with no ledger row — and the
prover's filing of a row *with that number but a different subject* greened it. **Measured green at HEAD
this pass, three times.** So the gate is satisfied and **two landed files now cite `24GROUND-P17` meaning
something it is not.** I did not gate it this pass: `G-FPP` was the ranked work (a served `docs/00:47`
breach), and `24TRIP-P20`'s fix shape needs a positive declaration mechanism that is a D0 unit of its own.
**It is queued first, with `24EXAM-P6`.**

**`24GROUND-P18`'s false warrant is not repaired, and I did not repeat it.** `gates/grounding-support-per-clause`
has no `mutants/`, is RED at HEAD, and its finding is SUPERSEDED — so *"accepted, mutant-certified"* is false
in all five landed places. **I fixed the one that would otherwise have been the sixth:** `G-FPP-e6` cites that
row accurately, as a row this unit re-measures for itself rather than as borrowed authority. The other five
are in a product file, two contracts and an earlier review; **repairing a live product comment is the
builder's act, not mine**, and the disposition question — retire the unit with its finding, or record why a
permanently-red package is acceptable — belongs to a pass that gates it.

**THE QUEUE, in order.** 1. `24EXAM-P6` (top since r127, still unworked) **together with builder HOLE 7** —
they are one mechanism. 2. `24TRIP-P20`. 3. The `-p 1` D0 unit (builder HOLE 1, fifth request). 4.
`24GROUND-P18`. 5. The condition-(5) coverage arm (§3). **And standing above all of them, for the operator
and not for me: `24INTENT-Q7`, and the corpus ceiling that has now cost three units their served arm.**
