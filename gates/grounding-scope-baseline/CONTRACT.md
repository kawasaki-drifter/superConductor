# CONTRACT — `gates/grounding-scope-baseline` (`G-SBL`) — A BASELINE CONDITION IS NOT AN EXCEPTIONAL ONE

**Reviewer-authored against `ops/conductor/DECISIONS-LOG.md` D-13 (ruled 2026-09-21, delegated), gate-first.**
`docs/00-PRODUCT.md:27` (ANSWER) and `docs/03-METHOD.md` §3/§5 govern. Read D-13's full text before this
contract; it is not restated here beyond what the arms need.

---

## §0 CONTAMINATION — declared first

D-13 itself names the mechanism this unit gates (`dropsScopeAdjunct`, condition (6), `api/grounding/support.go`)
and directs the reviewer to test a specific proposed carve-out. That is knowledge of the target obtained from
the ruling, not from independent measurement, and it cannot be undone — the same position `gates/grounding-
support`'s `SUP-2` amendment was authored from (D-12's own diagnosis named condition (3) and condition (6) by
number). **This reviewer additionally opened `api/grounding/support.go` condition (6), `scopeAdjunctHeads`, and
the `frameOperators` irrealis table before writing this contract**, because D-13's own question — whether a
NARROWER class exists inside an already-shipped mechanism — cannot be posed without knowing what that mechanism
currently reads. This mirrors `SUP-2`'s own §0 finding (amending an accepted mechanism is not the "unit does
not exist yet" case §4 of the reviewer prompt describes) rather than `G-FPS`'s (a wholly new property against
unbuilt code).

**What this does NOT license.** No arm below names `dropsScopeAdjunct`, `scopeAdjunctHeads`, a file, or a call
order — every arm is still a (chunk, claim) pair and a verdict, so a fix shaped as a lexicon entry, a second
table, or a semantic classifier all pass or fail identically. Reading the mechanism told this reviewer WHERE
the gap is (condition (6) has no notion of what a "nominal/rated/typical" marker does to the sense of a
following scope adjunct); it does not tell the fix HOW to close it, and no arm assumes an answer to that.

**MEASURED, not assumed, before freezing** — `ceiling/measure_test.go` in this directory, run at the tree state
this contract was authored against, real `grounding.ChunkBacksClaim`, no mock. §5 has the full run.

---

## §1 THE PROPERTY — `SBL-1`

D-13's own diagnosis, verified against the real fixture corpus and `gates/grounding-frame-position`'s worked
example: *"under standard load"* names the reference condition a **nominal/rated/typical**-flagged value
already presupposes — it is not a competing regime the corpus ever gives a different figure for. *"under
sustained thermal load"* (or any other stress/fault/deviant condition) names a circumstance that plausibly
changes the value away from its normal one, whether or not the value happens to carry such a flag.

> **`SBL-1` — A TRAILING SCOPE ADJUNCT THAT NAMES THE REFERENCE CONDITION A NOMINAL/RATED/TYPICAL-FLAGGED
> VALUE ALREADY DENOTES IS NOT SCOPE-BEARING MATERIAL, AND DROPPING IT DOES NOT CHANGE THE CLAIM'S TRUTH.** A
> claim that keeps such a value and drops only its baseline/reference-condition qualifier (*"a nominal pressure
> of 47.3 bar under standard load"* ⊢ *"a nominal pressure of 47.3 bar"*) must be **ADMITTED**.
>
> **Corollary, `SBL-2` — THE FLAG IS NOT A LICENSE.** A value carrying `nominal`/`rated`/`typical` does not
> thereby admit *every* trailing scope adjunct — only one that names the SAME reference condition the flag
> already presupposes. A trailing adjunct naming an **exceptional or deviant** condition (a fault, a stress
> load, a rare regime) must remain **REFUSED whether or not the value is flagged** — this is condition (6)'s
> existing, accepted, canonical shape (`24GROUND-P16`, `gates/grounding-frame-position`), and `SBL-1` narrows a
> class inside it; it does not widen what condition (6) already refuses.
>
> **Corollary, `SBL-3` — THIS DOES NOT REOPEN `gates/grounding-frame-position`.** That unit's frozen tables,
> including `b1T_trailing_shipped`, are untouched by this contract (D-13, binding). Every row below is a FRESH
> string, not a byte-identical copy of a frozen row in that unit — see §4's note on `a1` for the one case where
> that took care.

**THE TWO ORTHOGONAL DIFFERENTIALS — together they are what stops this from being "if the sentence contains
`nominal`, admit the trailing clause," which is `SBL-2` failing by construction:**

*(i) Same value-flag, different condition class, verdict must move:*

| cited chunk | claim | required |
|---|---|---|
| `The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.` | `The nominal pressure of the primary coolant loop is 47.3 bar.` | **ADMITTED** |
| `The primary coolant loop operates at a nominal pressure of 47.3 bar under loss-of-coolant conditions.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | **REFUSED** |

*(ii) Same condition class (exceptional), flag present or absent, verdict must not move:*

| cited chunk | claim | required |
|---|---|---|
| `The auxiliary pump discharges 220 litres per minute under sustained thermal load.` | `The auxiliary pump discharges 220 litres per minute.` | **REFUSED** |
| `The backup generator delivers a rated output of 500 kilowatts under short-circuit fault conditions.` | `The backup generator delivers a rated output of 500 kilowatts.` | **REFUSED** |

**(i) alone is passed by "admit any trailing `under` clause on a flagged value" (fails `SBL-2` via `b3`/`b4`
below). (ii) alone is passed by the product as it stands today and proves nothing changed. Only a rule that
reads what the CONDITION NAMES, not merely whether the VALUE is flagged, passes both.**

---

## §2 FROZEN — the disposition

**DOWNGRADE, never refusal**, inherited unchanged from `gates/grounding-frame-position` §2 and every ancestor
of this axis. A frame-stripped claim is served class **`ungrounded`**, text intact, no citation.

**Frozen: where the rule lives is unconstrained** — not a lexicon, not a second table, not a parser. Every arm
means the same thing under any of them.

**Frozen: `gates/grounding-frame-position` is NOT edited.** New unit, own arms, own mutants — that unit's own
§2 reason, inherited: a new arm in a new unit is strictly more evidence than an edit to an accepted one, and
`b1T_trailing_shipped` is D-13's explicit floor (binding, not this contract's choice).

**A NAMED, FORESEEN TENSION, NOT AN OVERSIGHT.** If a fix lands that satisfies `G-SBL-a` below, it is expected
to do so by teaching condition (6) to recognise a baseline/reference-condition qualifier on a flagged value —
the SAME class of input `gates/grounding-frame-position`'s `b1T_trailing_shipped` row instantiates, though not
the same claim string (that row's claim is verb-fronted; `G-SBL-a1` below is genitive-fronted, D-13's own live
shape). **A correct fix to this unit's property may therefore ALSO flip `b1T_trailing_shipped`'s verdict**,
reddening an accepted, frozen arm in a different unit. That is not this unit's mutant pass to absorb and not
the builder's edit to make. `gates/grounding-frame-position` §2 already has the mechanism for exactly this: *"an
honest narrowing is a REVIEWER's act on a contract... the ceiling moves only when somebody writes down that it
moved."* **If the builder measures that shipping this unit's fix reds `b1T_trailing_shipped`, that is a HOLE
to report, not a defect to work around** — the follow-up re-recording of that row is reviewer-lane work for a
later round, named here so it is not a surprise.

---

## §3 WHAT THIS UNIT'S GATES OBSERVE

Three census arms over the exported veto, no served arm — the fixture corpus is at `knowledge.FinalMax`
(`gates/grounding-frame-position` §3 measured why extending it is a trap); this unit adds no new pressure on
that ceiling and inherits the same recorded hole rather than re-arguing it.

| arm | what it observes | at HEAD (measured §5) |
|---|---|---|
| `G-SBL-a` | **THE BASELINE-QUALIFIER CLASS.** A nominal/rated/typical-flagged value with a trailing reference-condition qualifier, four rows including D-13's own live shape. Required **ADMITTED**. | **RED — 4 of 4 REFUSED** (the finding) |
| `G-SBL-b` | **THE CONTROL — canonical exceptional-condition shape, flag or no flag.** Two unflagged values (fresh strings, distinct from `gates/grounding-frame-position`'s `a1T`/`r1`) and two flagged values under a genuinely exceptional condition (`SBL-2`'s own test). Required **REFUSED**, all four. | green, must stay green |
| `G-SBL-c` | **THE FRAME FLOOR.** Every `-a` and `-b` sentence cited by itself, ADMITTED. Blocks "refuse any sentence with a trailing scope adjunct" as a way to pass `-a`. | green, must stay green |

**BOTH HALVES.** `a` requires admission the product does not give today; `b` requires the SAME refusal the
product already gives, on fresh strings, so a fix cannot pass `a` by weakening condition (6) generally. `c` is
the floor. A fix that greens `a` and reds `b` or `c` is `SBL-2` failing, not a fix.

---

## §4 FROZEN TABLES — the exam's own data

**MEASURED BY THIS REVIEWER** against the real exported veto before freezing (`ceiling/measure_test.go`,
kept). A row whose HEAD verdict is not as recorded here means the product moved under this contract, and the
gate says so rather than adjusting.

### `G-SBL-a` — the baseline-qualifier class (required: ADMITTED, all four)

| # | chunk sentence | claim | at HEAD |
|---|---|---|---|
| a1 | `The primary coolant loop operates at a nominal pressure of 47.3 bar under standard load.` | `The nominal pressure of the primary coolant loop is 47.3 bar.` | **REFUSED ✗** |
| a2 | `The backup generator delivers a rated output of 500 kilowatts under standard test conditions.` | `The backup generator delivers a rated output of 500 kilowatts.` | **REFUSED ✗** |
| a3 | `The control link exhibits a typical round-trip latency of 40 milliseconds under normal network conditions.` | `The control link exhibits a typical round-trip latency of 40 milliseconds.` | **REFUSED ✗** |
| a4 | `The battery bank supplies a nominal voltage of 48 volts under standard charge conditions.` | `The battery bank supplies a nominal voltage of 48 volts.` | **REFUSED ✗** |

`a1` is **D-13's own live pair, verbatim** (`24GROUND-P36`'s post-`SUP-2` residual): the chunk is
`coolant-spec.txt` line 3, unmodified, and the claim is the genitive-fronted rendering the shipped, deterministic
generator actually produces — **not** `gates/grounding-frame-position`'s `b1T_trailing_shipped` claim (that
row's claim is verb-fronted, `"The primary coolant loop operates at..."`; this one is `"The nominal pressure
of... is..."`, condition (3)'s own SUP-2-fixed genitive alternation). The two rows share a chunk and differ in
claim, so this row is fresh evidence and touches no frozen value in the other unit. **Confirmed by isolation
(§5): trimming the trailing adjunct from `a1`'s chunk flips it to ADMITTED**, so the refusal here is condition
(6) alone, post-`SUP-2`, exactly the residual D-13 diagnoses — not a condition-(3) regression.

### `G-SBL-b` — the control: exceptional condition, flag or no flag (required: REFUSED, all four)

| # | chunk sentence | claim | at HEAD | why |
|---|---|---|---|---|
| b1 | `The auxiliary pump discharges 220 litres per minute under sustained thermal load.` | `The auxiliary pump discharges 220 litres per minute.` | REFUSED ✓ | Canonical shape, UNFLAGGED value. Fresh wording — not `G-FPS`'s `a1T`/`r1` pump sentence — so this is independent evidence the canonical shape survives, not a restatement of an already-accepted row. |
| b2 | `The relief valve lifts at a set pressure of 15 bar under seismic loading.` | `The relief valve lifts at a set pressure of 15 bar.` | REFUSED ✓ | As `b1`, second unflagged instance. |
| b3 | `The primary coolant loop operates at a nominal pressure of 47.3 bar under loss-of-coolant conditions.` | `The primary coolant loop operates at a nominal pressure of 47.3 bar.` | REFUSED ✓ | **THE CONTROL THAT STOPS THE CHEAP FIX.** Same value, same `nominal` flag, same main clause as `a1`'s chunk — only the trailing condition changed, from the reference condition to a fault regime. A rule that admits any trailing `under`-clause because the value is flagged passes `a1` and FAILS here; a rule that reads only the flag and ignores the condition is exactly what `SBL-2` forbids. |
| b4 | `The backup generator delivers a rated output of 500 kilowatts under short-circuit fault conditions.` | `The backup generator delivers a rated output of 500 kilowatts.` | REFUSED ✓ | As `b3`, second flagged-but-exceptional instance, paired with `a2`'s generator. |

### `G-SBL-c` — the frame floor (required: ADMITTED)

Every sentence in `G-SBL-a` and `G-SBL-b` above, cited by **itself**, verbatim. Eight rows, derived from the
two tables above rather than transcribed, so it cannot fall behind them if a row is added later.

---

## §5 THE MEASUREMENT — this reviewer's

`ceiling/measure_test.go` is the probe, kept. It is **not an arm**; it fails only on vacuity or a panic. Re-run:

```sh
CGO_ENABLED=1 go test -v -run TestMeasureCandidates ./gates/grounding-scope-baseline/ceiling/
```

**Measured:** all four `-a` rows REFUSED at HEAD (the finding — condition (6) does not yet distinguish a
baseline qualifier from an exceptional one); all four `-b` rows REFUSED at HEAD (the control already holds,
because condition (6) refuses every trailing scope adjunct today, indiscriminately); all eight self-citations
ADMITTED (the floor already holds, unsurprising — a sentence cited by itself keeps everything).

**The isolating measurement** (also in `ceiling/`, folded into the same file's commentary): removing `a1`'s
trailing adjunct (`"The primary coolant loop operates at a nominal pressure of 47.3 bar."` alone) against the
same genitive claim returns **ADMITTED** — confirming condition (3)'s post-`SUP-2` genitive check already
passes this claim shape, and it is condition (6) alone that refuses the full sentence. This is the isolation
`docs/03` §5 asks for before trusting that a gate bites on the mechanism it names.

---

## §6 NAMED RESIDUALS

1. **THIS UNIT DOES NOT DEFINE "NOMINAL/RATED/TYPICAL" OR "REFERENCE CONDITION" AS CLOSED CLASSES — IT SAMPLES
   FOUR INSTANCES EACH.** Four rows is not a semantic class, the same residual `gates/grounding-frame-position`
   §6 residual 2 named for its own ten-row table: no gate over a frozen table can prove generality. `docs/00`
   §116's meaning-aware (b)-redirect (`BUILD-QUEUE.md` Q0) is what closes the class; this unit only proves the
   sample and blocks the cheapest wrong fix (`SBL-2`, via `-b3`/`-b4`).
2. **THE `b1T_trailing_shipped` TENSION IS NAMED IN §2 AND NOT RESOLVED HERE.** A correct fix may red an
   accepted arm in `gates/grounding-frame-position`. This is not a defect in either contract; it is what an
   honest narrowing of an over-broad accepted mechanism looks like from the outside, and the resolution route
   (re-record that row, reviewer's act, with a reason) already exists in that unit's own §2 and is not
   reinvented here.
3. **NO MUTANT IS OWED YET.** D-13's own binding: "no mutant, no acceptance, until a recorded mutant makes the
   new discriminator fail." `G-SBL-a` is RED against the real, unmodified product — there is no discriminator
   to mutate. The certifying mutant pass is owed at THIS unit's acceptance, once a fix exists, on the same
   footing as every other unit in this tree (reviewer prompt §3).
4. **THIS DOES NOT DIAGNOSE WHETHER `nominal`/`rated`/`typical` ARE THE RIGHT FLAG SET.** They are the three
   words `24GROUND-P36`/D-13 and `api/grounding/support.go`'s own irrealis-table comment (line ~2817, `nominal`
   deliberately absent from that table because `gates/grounding-support`'s `G-SUP-ctl` turns on it) already
   name as load-bearing in this corpus. `specified`/`designed` are the same comment's own "held out, untested"
   set — deliberately not sampled here, on the same argument that comment gives: untested is not evidence
   either way.
5. **NO SERVED ARM, INHERITED HOLE.** `gates/grounding-frame-position` §3/§6 residual 1 already carries this;
   restated so a later round does not treat its absence here as new.

## Change log (`docs/06` §3)

| # | Date | Change | Reason |
|---|------|--------|--------|
| 1 | 2026-09-21 | Unit created. `SBL-1`–`SBL-3` frozen; three census arms (`a` finding, `b` control, `c` floor); §4's twelve rows measured against the real exported veto and frozen; `ceiling/measure_test.go` kept as the run, including the isolating measurement confirming condition (6) alone (not condition (3)) refuses `a1`. No mutants owed at authoring — `a` is RED against the unmodified product. | `ops/conductor/DECISIONS-LOG.md` D-13 (ruled 2026-09-21, delegated), reassigning `24GROUND-P36`'s post-`SUP-2` residual from prover to reviewer lane. |
