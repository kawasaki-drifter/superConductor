# REPORT — `24GROUND-P17` / `G-FPP` (`gates/grounding-frame-punctuation`) — the comma was doing the bounding

**Unit selected from `REVIEW-r128` §5.** RED at HEAD on `a` and `b`; **6/6 arms GREEN** at `d1544b04`.
Commits: `f5aab8ef` (the fix), `d1544b04` (the cost probe).

---

## 1. WHAT I BUILT — one bound, in one place

`api/grounding/support.go`, condition (6) `dropsScopeAdjunct`. **Four lines of code inside the existing
extension loop, and 26 lines of comment saying why.**

**THE DEFECT, READ OFF THE CODE RATHER THAN OFF THE ROW BODY.** (6) finds the adjunct by its HEAD at any
offset — that is `24GROUND-P16`'s closure and it is intact — and then runs the phrase *"from it to the next
comma, semicolon, colon, coordinating conjunction or the end of the sentence."* **With no comma there is no
clause break, so the phrase ran to the end of the sentence and swallowed the main clause.** The main clause's
tokens survive into the claim *by definition* — the claim IS the main clause — so (6)'s *"none of it
survived"* test read the whole sentence as **shortened, not dropped**, and admitted. The comma was the only
thing bounding the phrase, which is `FPP-1`'s complaint stated as a mechanism.

**THE FIX.** The phrase now also ends at **the first token the claim RETAINED**, exactly as it already ended
at a coordinator:

```go
if claimSet[clean[j]] {
    break // the claim kept this token, so the material it DROPPED ended before it (24GROUND-P17)
}
```

**It names no punctuation and reads no offset.** `CONTRACT` §2 and the finding both rule out *"also treat the
sentence-initial span as an adjunct"* — `24GROUND-P16` again with the comma as the enumerated variable. This
is not that: the bound reads the **same two inputs (6) already reads** — the head, and what the claim kept —
in the same direction, because a scope adjunct **is** the run of material the claim did not keep. There is no
new table, no new position, no mark consulted.

### ⭐ IT CANNOT TURN A REFUSAL INTO AN ADMISSION, AND THAT IS A PROOF, NOT A HOPE

The bound only ever **shortens** the phrase, and the shorter phrase is a **prefix** of the longer one. If the
long phrase had no surviving token, then there was no token to truncate at — **so the prefix IS the long
phrase**, same tokens, same verdict. Therefore **no row this function refuses today can become admitted.**

That matters because it is what `G-FPP-c` rides on. `CONTRACT` §3 names the cheapest wrong fix — re-bound the
unpunctuated phrase and give back the trailing site `24GROUND-P16` closed — and says `c5` (the shipped
sentence) is what that costs. **This fix cannot make that trade in either direction**, and the same argument
covers every refuse arm of `G-FRC` and `G-FPS`. Only ADMIT rows can move, which is why the floors are where I
put the measurement. **`d1544b04` asserts it rather than assuming it** (§4).

---

## 2. THE GATES' STATE — measured, `-p 1`, one unit per invocation

`REVIEW-r128` §7 hole 1 records `-p 1` as mandatory and ungated for the fifth round. Every figure below is a
scoped single-package run.

```
go test -tags gate -count=1 -p 1 ./gates/grounding-frame-punctuation/     ok    (RED at HEAD on a, b)
```

All six arms **ran** (`-v`, no skips): `GFPPa` · `GFPPb` · `GFPPc` · `GFPPd` · `GFPPe` · `GFPPr`.

**Baseline captured BEFORE any edit, at `951e6f2b`, same invocations:**

| gate | before | after |
|---|---|---|
| `grounding-support`, `-per-fact`, `-projection`, `-frame-class`, `-frame-position`, `grounding-veto-coverage`, `provenance-class-closure`, `verb-cite`, `verbs`, `verbs-substance`, `verb-injection`, `L1.3`, `L2.3`, `wire` | ok | **ok** |
| `grounding-frame-punctuation` | **FAIL** (`a1N`, `b1N`) | **ok** |
| `grounding-support-per-clause` (`G-SPC`) | FAIL | FAIL — **row-for-row identical**, and *not diffed by eye*: I restored HEAD's `support.go`, re-ran, and `diff`ed the two captures. 2 `ctl_*` pass, 6 `cross_clause_*` fail, before and after. Known: `24GROUND-P18`, finding SUPERSEDED, no `mutants/` (`REVIEW-r128` §8). Not mine. |
| `grounding-support-within-sentence` (`G-SWS`) | FAIL | FAIL — **identical, diffed the same way.** BLOCKED on the `docs/00:116` (b)-redirect. Not mine. |
| `gates/antipattern` `TestA03` | FAIL | FAIL — **identical, diffed the same way**, and re-run a SECOND time after adding the probe file of §4, because that file is new and A03 is a census over exports. I added no exported identifier. |
| `services/knowledge` `TestP43*`/`TestP48*` (non-gate) | FAIL | FAIL — pre-existing prover staleness probes. **`services/knowledge` does not import `api/grounding` at all** (`grep -rl`), so my change is not reachable from them. |

`just tripwire` — **GREEN**, deterministic subset, every line printing its own observed count.

### The control: I proved the arm is observing THIS change

Not the report's word for it. I removed the four added lines, re-ran, and got `a1N` and `b1N` red again;
restored them, green. **The two lines are what greens the unit** — nothing ambient did it.

### `/v1/status`: `never-fired` → `exercised`, on the served path

```sh
SCD_BUILD_TAGS=gate bash scripts/run.sh --corpus gates/L1.3/fixtures/grounding-corpus
GET  /v1/status  ->  {"status":"never-fired"}
POST /v1/ask     ->  class=measured, citations=["fixture-known-1"],
                     "Once provisioned, the appliance operates fully air-gapped and serves only over loopback."
GET  /v1/status  ->  {"status":"exercised"}
```

**`G-PRJ`'s and `G-FRC-w`'s standing served floor is still `measured` and cited on the wire after this
change** — the over-refusal counterweight `FPP-2` prices, measured where it ships and not only in a census.

---

## 3. THE COMMANDS

```sh
go test -tags gate -count=1 -p 1 ./gates/<unit>/            # every unit above, ONE PER INVOCATION
go build ./... && go vet ./api/grounding/
go test -count=1 ./api/grounding/                           # the builder's probes
go test -count=1 ./...                                      # non-gate suite
SCD_BUILD_TAGS=gate bash scripts/run.sh --corpus gates/L1.3/fixtures/grounding-corpus
just tripwire                                               # GREEN
sh scripts/mutants.sh --exam-residue                        # EXIT 0, before each commit
```

**I did NOT run `go test -tags gate ./gates/...`.** `REVIEW-r128` §7 hole 6 records that it temp-commits
uncommitted work; the previous builder ran it and said so. `PROMPT-BUILD` §4 still names the target without
the warning. Every figure above is from a scoped run.

---

## 4. ⭐⭐ THE OVER-REFUSAL COST, MEASURED — AND IT IS NOT WHERE THE CONTRACT EXPECTED IT

`CONTRACT` §6 residual 3: *"THE LIVE OVER-REFUSAL COST IS STILL UNMEASURED — FOURTH CONSECUTIVE ROUND."* LIVE
is the prover's lane and retrieval still cannot reach the sentence (§5 hole 4). **The census half I can do, so
I did it**: `api/grounding/zz_p17_punctuation_cost_probe_test.go` (a builder probe — it is not a gate and
certifies nothing) crosses every chunk of the **shipped** corpus with **every contiguous projection of
itself**, and reports the delta.

**It is a differential between two RUNS, not a transcription.** The pre-fix function is reconstructed in the
file, so the numbers are computed, not copied out of a commit message.

**TWO GRANULARITIES, AND ONLY ONE OF THEM PRICES ANYTHING.** The ingester splits the corpus on blank lines, so
what the veto is handed on the wire is a **paragraph**, and `ChunkBacksClaim` ORs over its sentences — a span
one sentence refuses, a neighbour can rescue. A cost measured per sentence is measured somewhere the product
never asks, and it reads high.

| granularity | spans | newly REFUSED | newly ADMITTED |
|---|---|---|---|
| per sentence | 1344 | 10 | **0** |
| **per PARAGRAPH — the shipped chunk** | **3868** | **17 (0.44%)** | **0** |

**The 0 is asserted, not logged.** It is §1's monotonicity proof, and `G-FPP-c` plus the accepted refuse arms
of `G-FRC`/`G-FPS` are claimed safe *by construction* on its strength.

**CORRECTED 2026-09-21 (24CONF-P16, REVIEW-r179, this round's builder pass).** That 0 is no longer
unconditional — it fired. `SBL-1`/`SBL-2` and `SBLF-1`/`SBLF-2` (`gates/grounding-scope-baseline`,
`gates/grounding-scope-baseline-fronted`, D-13/D-14, 2026-09-21) deliberately let a claim that keeps a value
already flagged nominal/rated/typical drop an adjunct that only restates that value's own reference
condition — an intentional, later, already-accepted REFUSED → ADMITTED flip on exactly one named class, not
a fresh defect in this unit's own fix. Measured: 48 of the shipped corpus's contiguous projections move on
exactly this (all substrings of `coolant-spec.txt` line 3, all retaining `nominal`). The claim above is
**reworded, not struck**, per that reconciliation: `G-FPP-c` and the accepted refuse arms of `G-FRC`/`G-FPS`
are safe by construction **outside that one named class**; `zz_p17_punctuation_cost_probe_test.go`'s
`admittedBySBLCarveOut` now recognises it explicitly and keeps failing on anything else.

### ⭐ 15 OF THE 17 ARE NOT THIS AXIS AT ALL, AND I MEASURED WHICH RATHER THAN ASSERTING IT

Every one of the 17 is in ONE paragraph. I deleted `"for"` from `scopeAdjunctHeads` and re-ran:

```
newly refused, per paragraph, with `for` in the table   : 17
newly refused, per paragraph, with `for` removed        :  2   ("load.", "load. The")
```

**So only 2 come from a genuine scope adjunct** (`under standard load`), and both are bare fragments of the
adjunct itself — `load.` is not a claim. **The other 15 all come from `for` in
*"The designation code **for** the primary coolant pump is QX-1187."*, where `for` heads a NOMINAL COMPLEMENT
of "code", not a scope adjunct.** `24GROUND-P16`'s own comment already says the head set approximates
preposition SENSE and cannot reach it; this is that ceiling, and my bound made it *sharper* rather than
introducing it. Before, the phrase ran to the sentence end and any claim keeping any of
{primary, coolant, pump, QX-1187} survived; now a claim that drops `primary` specifically is refused.

**AND THE MOST CLAIM-SHAPED OF THE 15 IS ARGUABLY A GAIN, BY THE WRONG MECHANISM.** The span
`coolant pump is QX-1187.` is now refused. The corpus says the **primary** coolant pump is QX-1187 **and that
the secondary loop uses QX-1190** — so an unqualified *"coolant pump is QX-1187"* over-generalises across the
distinction the corpus is drawing, and the QX-1190 fabrication is the live defect `G-VCV` was built to close.
**Right verdict, wrong reason.** I am not claiming credit for it and it is a hole, not a feature (§5 hole 2).

**No newly-refused span is sentence-shaped.** All 17 are sub-clausal fragments (`pump`, `pump has a`,
`is QX-1187.`, `load. The`). Nothing a model would emit as a claim moved.

---

## 5. `## HOLES`

**1. ⭐⭐ A TOKEN THAT OCCURS IN BOTH THE ADJUNCT AND THE MAIN CLAUSE TRUNCATES THE PHRASE TO NOTHING — a NEW
ceiling, on the UNSAFE side, and NO ARM COVERS IT.**
`Under load the load cell reads 3 N.` ⊢ `The load cell reads 3 N.` — `load` is retained, so the phrase from
`under` is `Under` alone, whose content is empty, and the row is **ADMITTED**. That is a false admit, i.e.
`docs/00:47`'s direction, introduced by my own fix. It needs a lexical collision between the frame and the
main clause, so it is narrow, and it is the same *shape* as (5)'s recorded *"shortened, not dropped"* ceiling
— **but it is not the same ceiling and it must not be read as one.** No row of `§4` has that collision, so
`G-FPP` is green and this is true. **I am naming it in the commit that lands it** rather than leaving it for
`24GROUND-P18` to measure, which is the discipline `24GROUND-P16`'s landing commit set.

**2. ⭐ THE HEAD SET IS DOING WORK IT WAS NOT BUILT FOR, AND MY FIX MADE THAT LOUDER.** §4: 15 of 17 moved
verdicts come from `for` reading a nominal complement as a scope adjunct. The bound is only as good as the
head that starts the phrase, so **sharpening the END of the phrase raises the price of a wrong START.** The
head set is `CONTRACT` §6 residual 5 and `REVIEW-r128` §7 hole 2 — *"it has no ledger row and I cannot file
one"*. This is a **third** independent measurement pointing at it, from a new direction: not "unlisted heads
are missed" (the previous two) but **"listed heads fire where they should not, and this unit's fix amplified
the consequence."** It still has no row.

**3. `G-FPP-a` CANNOT DISTINGUISH MY FIX FROM A PUNCTUATION-STRIPPING HEAD TABLE, AND THE CONTRACT SAYS SO
(§3, §6 residual 2) — BUT THE PROOF IN §1 CAN, AND IT IS IN A COMMENT.** A reviewer checking whether this is a
real closure or the cheap one has to read `support.go`, because the exam does not separate them. The one arm
that WOULD separate them is a row where the adjunct is bounded by neither a comma nor the claim — I could not
construct one that does not also need a parser.

**4. THE LIVE OVER-REFUSAL COST IS STILL UNMEASURED — FIFTH ROUND — and the reason is unchanged and is now
independently confirmed.** Retrieval on the shipped corpus does not surface the `coolant-spec.txt` line 3
sentence that `G-FPS-b` and `G-FPP-b` are built from; the served draw I got (§2) is the `fixture-known-1`
projection floor, which is the same claim every round has drawn. **This is `CONTRACT` §6 residual 1 (the
corpus at `knowledge.FinalMax` = 5, third consecutive unit with no served arm) seen from the other end, and
it is now costing a fifth consecutive measurement.** A later round must raise `FinalMax` for the fixture build
or give the fixture a second retrieval set. **Both are product changes and I did not make one to green a
gate.**

**5. THE `for`-CLUSTER OF §4 IS A REAL VERDICT CHANGE ON THE SHIPPED CORPUS THAT NO GATE ANYWHERE OBSERVES.**
17 spans of the corpus the live `G1.3m` probes ingest changed verdict, and every accepted unit stayed green.
That is not a complaint about any of them — none was built for this — but it means **the only record that
those 17 moved is this report and a probe that certifies nothing.** If the reviewer wants them frozen, that
is an arm, and it is the reviewer's to write.

**6. `-p 1` IS MANDATORY AND UNGATED — SIXTH ROUND.** `REVIEW-r128` §7 hole 1 called it a D0 unit and carried
it by choice for the third time. I obeyed it by hand again. Nothing enforces it.

**7. `docs/` FREEZES THE FRAME PROPERTY NOWHERE — SEVENTH CONSECUTIVE INVARIANT LIVING ONLY IN A GATE
CONTRACT.** `FPP-1` is a `docs/00:47` property and its only statement is `gates/grounding-frame-punctuation/
CONTRACT.md`. Carried to `24INTENT-Q7` (OPERATOR), where it has now been carried four times.

**8. FOURTH CONSECUTIVE ROUND OF LEXICAL/SYNTACTIC HARDENING ON THE FUNCTION `docs/00:116` REDIRECTED OFF
THIS AXIS, while `G-SWS` stays BLOCKED on that redirect.** `P15` closed a list, `P16` a position, `P17` a
phrase boundary. Each was a real defect and each fix is sound; **the sequence is still the shape of a lane
that was redirected.** Not my call, not the reviewer's — `24INTENT-Q7`.

---

## 6. NOTHING I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`

I have no correction to offer. Two observations for the record:

- **`CONTRACT` §3's ⭐ claim about `G-FPP-r` looks sound and I did not disturb it.** `r2`/`r4`/`r6` are
  refused by condition (5), which my change does not touch; the arm is green with the pinned pairs still
  disagreeing (the vacuity check requires it). Mutant `gfpp-r-delete-the-fronted-comma-rule` is still the one
  to run first, and it should still red.
- **`CONTRACT` §7 item 2 (`gfpp-c-spend-the-site-closure`) is the mutant I would most want run**, and §1's
  proof predicts something specific about it: to red `G-FPP-c` a mutant must change how the phrase is FOUND
  or how "dropped" is DECIDED, because bounding alone provably cannot give the trailing site back. If a
  bounding-only mutant reds `c`, the proof is wrong and the comment must be struck.

**I cannot declare this unit done.** `gates/grounding-frame-punctuation/mutants/` is empty; the mutant pass is
what makes green sufficient.
